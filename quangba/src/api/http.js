/* Lớp gọi REST /api/v1 của máy chủ Go (rút gọn từ frontend/src/pages/QS/api/http.js).
   - token đọc lại từ localStorage MỖI lần gọi (qs_token, cùng khoá với Dezon Pro);
   - code NOAUTH -> xoá token, phát sự kiện 'qs:noauth', ném QsAuthError;
   - đăng xuất trong lúc chờ -> bỏ kết quả, ném QsAbortError; NOAUTH của token cũ (vừa đăng nhập lại) không xoá phiên mới;
   - có error -> QsApiError(message, status); thân không phải JSON -> 'HTTP <status>'; lỗi mạng -> QsUnreachableError. */

export const API_BASE = (import.meta.env.VITE_API_URL || window.location.origin).trim().replace(/\/+$/, '')
export const apiConfigured = () => !!API_BASE

export class QsApiError extends Error {
  constructor(message, status) {
    super(message)
    this.name = 'QsApiError'
    this.status = status || 0
    this.forbidden = status === 403
  }
}
export class QsAuthError extends QsApiError {
  constructor(message) { super(message || 'Chưa đăng nhập', 401); this.name = 'QsAuthError' }
}
export class QsUnreachableError extends Error {
  constructor() { super('Không kết nối được máy chủ. Kiểm tra mạng rồi thử lại.'); this.name = 'QsUnreachableError' }
}
export class QsAbortError extends Error {
  constructor() { super('Đã huỷ'); this.name = 'QsAbortError' }
}
export class QsNotConfiguredError extends Error {
  constructor() { super('Chưa cấu hình VITE_API_URL'); this.name = 'QsNotConfiguredError' }
}

export const isAbort = e => !!e && (e.name === 'QsAbortError' || e.name === 'AbortError')

export function readToken() { try { return localStorage.getItem('qs_token') || '' } catch (e) { return '' } }
export function writeToken(t) { try { if (t) localStorage.setItem('qs_token', t); else localStorage.removeItem('qs_token') } catch (e) { /* bỏ qua */ } }

/* Không thêm header nào khác: CORS của máy chủ chỉ cho Content-Type và Authorization (cùng x-view-company) */
export function authHeaders(hasBody) {
  const h = {}
  if (hasBody) h['Content-Type'] = 'application/json'
  const t = readToken()
  if (t) h.Authorization = 'Bearer ' + t
  return h
}

/* token: token đã gửi đi. Đã có phiên mới thì chỉ báo thử lại, không đá phiên mới ra */
export function noAuth(token) {
  if (readToken() !== token) return Object.assign(new QsApiError('Phiên đăng nhập vừa thay đổi, hãy thử lại.'), { noLog: true })
  writeToken('')
  window.dispatchEvent(new CustomEvent('qs:noauth', { detail: { message: 'Phiên đã hết, mời đăng nhập lại.' } }))
  return new QsAuthError()
}

/* Trang đang tải lại / rời đi: trình duyệt cắt các fetch đang dở, đó là huỷ chứ không phải mất mạng. pageshow (về từ bfcache) thì bỏ cờ. */
let roiTrang = false
window.addEventListener('pagehide', () => { roiTrang = true })
window.addEventListener('pageshow', () => { roiTrang = false })

/* fetch chung của request() và files.js: lỗi mạng / huỷ thành lớp lỗi ở trên. Trả {res, token, out}; out() = đã đăng xuất từ lúc gửi */
export async function send(url, init) {
  if (!API_BASE) throw new QsNotConfiguredError()
  const token = readToken()
  const out = () => !!token && !readToken()
  try {
    return { res: await fetch(API_BASE + url, init), token, out }
  } catch (e) {
    if (isAbort(e) || (init.signal && init.signal.aborted) || roiTrang || out()) throw new QsAbortError()
    throw new QsUnreachableError()
  }
}

/* request(method, path, {body, query, signal}) -> result (đã bóc {ok,result}) */
export async function request(method, path, opts = {}) {
  const { body, query, signal, noLog } = opts
  const hasBody = body !== undefined && method !== 'GET' && method !== 'HEAD'
  const qs = Object.entries(query || {}).filter(([, v]) => v !== undefined && v !== null && v !== '').map(([k, v]) => enc(k) + '=' + enc(v)).join('&')
  const { res, token, out } = await send('/api/v1' + path + (qs ? '?' + qs : ''), {
    method, headers: authHeaders(hasBody), body: hasBody ? JSON.stringify(body) : undefined, signal,
  })
  let d = null
  try { d = await res.json() } catch (e) {
    if (isAbort(e) || (signal && signal.aborted) || roiTrang) throw new QsAbortError()
  }
  if (out()) throw new QsAbortError()
  if (d && d.code === 'NOAUTH') throw noAuth(token)
  if (!d || typeof d !== 'object' || d.error || !res.ok) {
    const err = new QsApiError(d && d.error ? String(d.error) : 'HTTP ' + res.status, res.status)
    err.src = method + ' ' + path
    if (noLog) err.noLog = true
    throw err
  }
  return d.result === undefined ? null : d.result
}

/* Nhật ký lỗi phía máy: tối đa 20 lỗi / phiên, bỏ trùng theo nội dung, chưa đăng nhập thì thôi. Chỉ gọi từ catch / ErrorBoundary. */
const sentErr = new Set()
export function reportClientError(msg, src, tab) {
  msg = String(msg || '').slice(0, 300)
  if (!msg || sentErr.has(msg) || sentErr.size >= 20 || !readToken() || !API_BASE) return
  sentErr.add(msg)
  request('POST', '/client-errors', { body: { msg, src: src || '', tab: String(tab || '').trim() }, noLog: true }).catch(() => {})
}
/* Chỉ ghi lỗi của lớp API mà KHÔNG nơi gọi nào bắt */
window.addEventListener('unhandledrejection', e => {
  const r = e.reason
  if (r instanceof QsApiError && !r.noLog && r.status !== 401) reportClientError('Promise: ' + r.message, r.src, 'quangba')
})

/* Thăm dò máy chủ khi chưa có token. no-cors: có phản hồi bất kỳ = tới được máy chủ */
export async function ping() { await send('/healthz', { method: 'GET', mode: 'no-cors' }) }

export const enc = v => encodeURIComponent(String(v == null ? '' : v))
