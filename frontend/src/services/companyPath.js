/* Đường dẫn theo công ty (2026-12-10): mọi trang nằm dưới /<mã công ty>/..., vd /decox/qs, /dezon/cai-dat.
   main.jsx đặt basename của router = companyBase() nên navigate('/qs') / <Link to="/qs"> tự có tiền tố.
   Code ngoài router (history.pushState, window.open, link sao chép, URL đầy đủ) phải bọc withBase() / fullUrl().
   ROUTE_SEGS: đoạn đầu của các route trong App.jsx - đoạn đầu không thuộc danh sách này coi là mã công ty.
   Máy chủ cấm đặt mã công ty trùng các đoạn này (companies, mã dành riêng). Thêm route mới ở App.jsx thì thêm vào đây. */
export const ROUTE_SEGS = [
  'qs-pro', 'chat', 'marketing', 'kinh-doanh', 'du-an', 'quan-ly-thiet-ke', 'gantt', 'nhiem-vu', 'cham-cong',
  'cham-cong-mobile', 'tai-chinh', 'qs', 'bim', 'mua-hang', 'wiki', 'lich', 'ban-lam-viec', 'san-xuat', 'it', 'rd', 'cai-dat',
  'dang-ky',
]

/* Tiền tố của cấp hệ thống "Quản trị Dezon Pro": quản trị hệ thống không xem riêng công ty nào -> /admin/... (mã công ty 'admin' bị cấm) */
export const PLATFORM_CODE = 'admin'

let base = ''

/* code: mã công ty (cong_ty.ma); rỗng = không có tiền tố (chưa đăng nhập, tài khoản chưa có công ty) */
export function setCompanyBase(code) { base = code ? '/' + code : '' }

/* Mã công ty dùng được làm tiền tố đường dẫn; '' = không dùng tiền tố. Công ty CŨ (tạo trước khi máy chủ chặn mã dành riêng)
   có mã trùng đoạn route (vd 'it', 'qs', 'chat') thì splitPath không nhận ra là mã -> URL bị nối /it/it/... mãi;
   mã có ký tự không an toàn cho đường dẫn (/, ?, #, %, khoảng trắng, dấu chấm...) cũng bỏ tiền tố. */
export function usableCode(code) {
  const c = String(code == null ? '' : code)
  if (!c || ROUTE_SEGS.indexOf(c) >= 0) return ''
  return /^[A-Za-z0-9_-]+$/.test(c) ? c : ''
}

/* '' hoặc '/<mã>' */
export function companyBase() { return base }

/* Tách đường dẫn trình duyệt: {slug: mã công ty trên URL hoặc '', rest: phần còn lại bắt đầu bằng '/'} */
export function splitPath(pathname) {
  const p = pathname || '/'
  const m = /^\/([^/]+)(\/.*)?$/.exec(p)
  if (!m) return { slug: '', rest: '/' }
  // URL gõ tay / link hỏng có "%" lẻ (vd /%E0/qs): decodeURIComponent ném lỗi -> dùng nguyên chuỗi thô, không làm sập app
  let seg = m[1]
  try { seg = decodeURIComponent(m[1]) } catch (e) { seg = m[1] }
  if (ROUTE_SEGS.indexOf(seg) >= 0 || seg.indexOf('.') >= 0) return { slug: '', rest: p }
  return { slug: seg, rest: m[2] || '/' }
}

/* Đường dẫn trong app ('/chat?u=1') -> có tiền tố công ty ('/decox/chat?u=1'); đã có tiền tố hoặc không phải đường dẫn gốc thì giữ */
export function withBase(path) {
  const s = String(path || '/')
  if (!base || s[0] !== '/' || s.startsWith('//')) return s
  if (s === base || s.startsWith(base + '/') || s.startsWith(base + '?') || s.startsWith(base + '#')) return s
  return base + s
}

/* Đường dẫn lưu trong dữ liệu (vd '/decox/qs', '/qs') -> path cho <Link> (bỏ tiền tố công ty vì router tự thêm basename) */
export function linkPath(path) {
  const s = String(path || '')
  return s ? (splitPath(s).rest || '/') : ''
}

/* URL đầy đủ để sao chép / gửi đi: origin + withBase(path) */
export function fullUrl(path) { return window.location.origin + withBase(path) }
