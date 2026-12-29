/* Tải file và đường dẫn ảnh (rút gọn từ frontend/src/pages/QS/api/files.js) */
import { API_BASE, authHeaders, isAbort, noAuth, send, QsAbortError, QsApiError, QsUnreachableError } from './http'

export function saveBlob(blob, name) {
  const u = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = u; a.download = name || 'file'
  document.body.appendChild(a); a.click(); a.remove()
  setTimeout(() => URL.revokeObjectURL(u), 4000)
}

/* POST JSON rồi lưu file với tên do NGƯỜI GỌI đặt. path tính từ gốc máy chủ (route /api/v1 phải ghi đủ) */
export async function downloadPost(path, body, fileName, signal) {
  const { res, token, out } = await send(path, { method: 'POST', headers: authHeaders(true), body: JSON.stringify(body || {}), signal })
  if (out()) throw new QsAbortError()
  if (!res.ok) {
    const e = await res.json().catch(() => null)
    if (out()) throw new QsAbortError()
    if (res.status === 401) throw noAuth(token)
    throw new QsApiError((e && e.error) || ('HTTP ' + res.status), res.status)
  }
  let blob
  try { blob = await res.blob() } catch (e) {
    if (isAbort(e) || (signal && signal.aborted)) throw new QsAbortError()
    throw new QsUnreachableError()
  }
  if (out()) throw new QsAbortError()
  saveBlob(blob, fileName || 'file.xlsx')
  const rc = res.headers.get('X-Row-Count')
  return { rowCount: rc == null ? null : Number(rc) }
}

function mediaUrl(v) {
  v = String(v || '').trim()
  if (!v) return ''
  if (/^(data:|blob:)/i.test(v)) return v
  // ô có nhiều link cách nhau dấu phẩy / chấm phẩy -> lấy link đầu
  const nhieu = v.split(/\s*[,;]\s*(?=https?:\/\/|\/files\/)/)
  if (nhieu.length > 1) v = nhieu[0]
  // link Supabase Storage cũ (dự án cũ đã khoá) -> cùng file trong kho /files/<thư mục>/<tên>
  const supa = v.match(/^https?:\/\/[a-z0-9]+\.supabase\.co\/storage\/v1\/object\/public\/products\/([a-z]+)(?:%2F|\/)([^?#]+)/i)
  if (supa) return API_BASE + '/files/' + supa[1] + '/' + supa[2]
  if (/^https?:\/\//i.test(v)) return v
  if (v.indexOf('//') === 0) return 'https:' + v
  if (v.charAt(0) === '/') return API_BASE + v
  if (/^(files|uploads)\//i.test(v)) return API_BASE + '/' + v.replace(/^uploads\//i, 'files/')
  // thiếu http(s):// (vd www.abc.vn/anh.jpg) -> thêm https://
  if (/^(www\.)?[a-z0-9-]+(\.[a-z0-9-]+)+(:\d+)?\//i.test(v)) return 'https://' + v
  return API_BASE + '/media?token=' + encodeURIComponent(v)
}

/* Ảnh sản phẩm: URL tuyệt đối tới máy chủ; link chia sẻ Google Drive (trang xem, không phải ảnh) -> ảnh thu nhỏ của file */
export function imgUrl(v) {
  const u = mediaUrl(v)
  const m = u.match(/^https?:\/\/(?:drive|docs)\.google\.com\/(?:file\/d\/([\w-]{10,})|(?:open|uc)\?(?:[^#]*&)?id=([\w-]{10,}))/i)
  return m ? 'https://drive.google.com/thumbnail?id=' + (m[1] || m[2]) + '&sz=w1000' : u
}
