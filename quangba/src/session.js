/* Phiên đăng nhập và quyền của website (rút gọn từ workSession.js + accessService.js của frontend/).
   auth: 'unconfigured' | 'checking' | 'login' | 'unreachable' | 'ready'. Quyền do GET /access/me trả, máy chủ là nơi quyết định. */
import { useSyncExternalStore } from 'react'
import { apiConfigured, isAbort, ping, readToken, writeToken } from './api/http'
import * as api from './api/auth'

const NO_ACCESS = { ready: false, error: '', grants: {}, companyType: null }
let S = { auth: apiConfigured() ? 'checking' : 'unconfigured', me: null, congTy: null, error: '', access: NO_ACCESS }
const subs = new Set()
const set = patch => { S = { ...S, ...patch }; subs.forEach(f => f()) }

let seq = 0   // tăng khi phiên đổi: kết quả của lần kiểm tra / nạp quyền cũ bị bỏ
let curToken = ''   // token của phiên đang hiện
const uidOf = me => (me && me.id != null ? String(me.id) : '')

function toLogin(error = '') {
  seq++
  curToken = ''
  set({ auth: 'login', me: null, congTy: null, error, access: NO_ACCESS })
}
/* Đổi sang tài khoản khác khi các trang đã nạp: tải lại cả trang, vì chúng nhớ hồ sơ, logo của công ty trước trong biến của module */
let lastUid = null
function toReady(me, congTy) {
  if (pages && lastUid && uidOf(me) !== lastUid) { window.location.reload(); return }
  lastUid = uidOf(me)
  const same = S.auth === 'ready' && uidOf(S.me) === uidOf(me)
  set({ auth: 'ready', me, congTy: congTy || null, error: '', access: same ? S.access : NO_ACCESS })
  loadAccess()
}

/* Kiểm tra token đang lưu. Đang có phiên (thẻ khác vừa đăng nhập lại) thì giữ nguyên màn hình tới khi biết là ai:
   cùng tài khoản thì giá đang nhập dở không mất */
async function check() {
  const my = ++seq
  curToken = readToken()
  if (S.auth !== 'ready') set({ auth: 'checking', error: '' })
  try {
    if (!curToken) { await ping(); if (my === seq) toLogin(); return }
    const u = await api.me()
    if (my === seq) toReady(u, u.congTy)
  } catch (e) {
    if (my !== seq || isAbort(e)) return
    // chỉ máy chủ từ chối tài khoản mới bỏ phiên; mất mạng, máy chủ lỗi, gọi quá nhanh thì giữ token để thử lại
    if (e.status >= 400 && e.status < 500 && e.status !== 429) { writeToken(''); toLogin(e.message) }
    else set({ auth: 'unreachable', me: null, congTy: null, access: NO_ACCESS, error: e.status ? 'Máy chủ đang gặp lỗi (' + e.message + '). Thử lại sau ít phút.' : e.message })
  }
}

const REFRESH_MS = 30000
let accessAt = 0
async function loadAccess() {
  const my = seq
  accessAt = Date.now()
  if (S.access.error) set({ access: NO_ACCESS })
  try {
    const r = (await api.myAccess()) || {}
    if (my !== seq) return
    const access = { ready: true, error: '', grants: r.grants || {}, companyType: typeof r.companyType === 'string' ? r.companyType : null }
    if (JSON.stringify(access) !== JSON.stringify(S.access)) set({ access })
  } catch (e) {
    // đã có quyền thì giữ quyền cũ, lần quay lại sau nạp tiếp
    if (my === seq && !isAbort(e) && !S.access.ready) set({ access: { ...NO_ACCESS, error: e.message || 'Không tải được phân quyền' } })
  }
}

export async function login(user, pw) {
  const r = await api.login(String(user).trim(), pw)
  writeToken(r.token)
  curToken = r.token
  seq++
  toReady(r.user, r.congTy)
}

/* Các trang chép từ QS (DezonPages, tải khi mở) có dữ liệu riêng: gửi nốt phần chưa lưu trước khi thu hồi phiên, dọn sau khi token bị xoá */
let pages = null
export const setPagesSession = p => { pages = p }

/* Về màn đăng nhập ngay, không chờ máy chủ: lệnh thu hồi phiên đã mang theo token trước khi token bị xoá */
export async function logout() {
  if (pages) await Promise.resolve(pages.flush()).catch(() => {})
  api.logout().catch(() => {})
  writeToken('')
  toLogin()
  if (pages) pages.sync()
}

/* Thử lại: đã vào được thì chỉ nạp lại quyền, chưa thì kiểm tra lại phiên */
export function retry() { if (S.auth === 'ready') loadAccess(); else check() }

/* Quyền ở tab của module qs; '*' = có ở ít nhất 1 tab. Chưa nạp xong = không */
export function can(tab, action = 'view') {
  if (!S.me) return false
  if (S.me.role === 'super') return true
  const m = S.access.grants.qs || {}
  const ok = t => Array.isArray(m[t]) && m[t].includes(action)
  return tab === '*' ? Object.keys(m).some(ok) : ok(tab)
}

window.addEventListener('qs:noauth', e => toLogin(e.detail.message))
/* Thẻ khác đăng xuất / đăng nhập (sự kiện 'storage' chỉ tới các thẻ KHÁC thẻ vừa ghi) */
window.addEventListener('storage', e => {
  if ((e.key !== 'qs_token' && e.key !== null) || S.auth === 'unconfigured' || readToken() === curToken) return
  if (readToken()) check(); else toLogin()
})
/* Quản trị có thể vừa đổi quyền: quay lại cửa sổ / có mạng lại thì nạp lại, tối đa 30 giây / lần */
const refresh = () => { if (S.auth === 'ready' && Date.now() - accessAt >= REFRESH_MS) loadAccess() }
window.addEventListener('focus', refresh)
window.addEventListener('online', () => { if (S.auth === 'unreachable') check(); else refresh() })

// về lại từ bfcache khi lần kiểm tra trước bị trình duyệt cắt giữa chừng
window.addEventListener('pageshow', e => { if (e.persisted && S.auth === 'checking') check() })

if (S.auth === 'checking') check()

const subscribe = f => { subs.add(f); return () => subs.delete(f) }
export function useSession() {
  const s = useSyncExternalStore(subscribe, () => S)
  return { ...s, login, logout, retry, can }
}
