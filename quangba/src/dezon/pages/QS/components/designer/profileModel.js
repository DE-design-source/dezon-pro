/* Hàm thuần của tab Profile (hồ sơ năng lực của KTS): profile = [{url, name, at}] trong hồ sơ ntkInfo */
const s_ = v => String(v == null ? '' : v).trim()

/* Link người dùng dán -> địa chỉ http(s) đầy đủ; không phải link web thì '' */
export function linkWeb_(v) {
  const t = s_(v)
  if (!t || /\s/.test(t) || (!/^https?:\/\//i.test(t) && (/^[a-z][a-z0-9+-]*:(?!\d)/i.test(t) || /^[/\\]/.test(t)))) return ''
  try {
    const u = new URL(/^https?:/i.test(t) ? t : 'https://' + t)
    return /^[^.]+(\.[^.]+)+$/.test(u.hostname) && !u.username ? u.href : ''
  } catch (e) { return '' }
}
/* khoá so trùng: bỏ http / https, www, dấu / cuối */
export const khoaUrl_ = v => {
  try { const u = new URL(v); return u.host.replace(/^www\./, '') + u.pathname.replace(/\/+$/, '') + u.search + u.hash } catch (e) { return s_(v) }
}
/* Tên của link: tên file ở cuối đường dẫn, không có thì địa chỉ rút gọn (hai link cùng trang web vẫn phân biệt được) */
export function tenLink_(v) {
  try {
    const u = new URL(v)
    let p = u.pathname
    try { p = decodeURIComponent(p) } catch (e) { /* mã % hỏng: để nguyên */ }
    const cuoi = p.split('/').filter(Boolean).pop() || ''
    return /\.(pdf|xlsx?|pptx?|docx?|png|jpe?g|webp|gif)$/i.test(cuoi) ? cuoi : u.host.replace(/^www\./, '') + p.replace(/\/+$/, '')
  } catch (e) { return s_(v).split(/[?#]/)[0].split('/').pop() || 'Profile' }
}
/* Danh sách đọc từ hồ sơ: bỏ mục hỏng và mục trùng địa chỉ, luôn có tên */
export function sachProfile_(ds) {
  const co = new Set()
  return (Array.isArray(ds) ? ds : []).filter(x => {
    if (!x || typeof x.url !== 'string' || !s_(x.url) || co.has(khoaUrl_(x.url))) return false
    co.add(khoaUrl_(x.url)); return true
  }).map(x => ({ ...x, name: (typeof x.name === 'string' && s_(x.name)) || tenLink_(x.url) }))
}
/* Danh sách hiện ở tab: link ở ô "Hồ sơ năng lực / Behance" đứng đầu (co: true, không xoá ở tab được), rồi các mục đã thêm */
export function profileDs_(h) {
  const list = sachProfile_(h.profile), url = linkWeb_(h.portfolio)
  return url ? [{ url, name: tenLink_(url), co: true }, ...list.filter(x => khoaUrl_(x.url) !== khoaUrl_(url))] : list
}
/* Lưu form lên bản mới nhất cu: chỉ ghi trường người dùng đã đổi so với lúc mở form (goc), phần người khác vừa sửa giữ nguyên */
export function gopHoSo_(cu, goc, moi) {
  const gon = v => JSON.stringify(typeof v === 'string' ? s_(v) : v == null ? '' : v)
  return { ...cu, ...Object.fromEntries(Object.entries(moi).filter(([k, v]) => k !== 'profile' && gon(v) !== gon(goc[k]))) }
}
