/* Gửi yêu cầu báo giá (N73): hằng và hàm thuần dùng chung của tab.
   Trạng thái do máy chủ quyết định; movesOf / canMove chỉ để giao diện báo sớm:
     sent -> rejected · quoted -> chosen, rejected · chosen -> quoted (bỏ chọn) · rejected do bên gửi đóng -> mở lại
     (đã có báo giá thì về quoted, chưa thì về sent). Nhà cung cấp tự từ chối thì bên gửi không mở lại được. */
import { money, qbNorm_ } from '../../lib/format.js'
import { nodeName } from '../../lib/tree.js'
import { imgUrl } from '../../api/files'

export const TAB = 'guibaogia'
export const COLS = [
  { key: 'sent', label: 'Đã gửi', color: 'var(--dash-accent)' },
  { key: 'quoted', label: 'Đã báo giá', color: 'var(--finance)' },
  { key: 'chosen', label: 'Đã chọn', color: 'var(--success)' },
  { key: 'rejected', label: 'Từ chối', color: 'var(--danger)' },
]
export const colOf = key => COLS.find(c => c.key === key) || COLS[0]

export const bySupplier = c => c.closedBy === 'supplier'
/* Trạng thái bên gửi được chuyển tới từ thẻ c */
export function movesOf(c) {
  if (!c) return []
  if (c.status === 'sent') return ['rejected']
  if (c.status === 'quoted') return ['chosen', 'rejected']
  if (c.status === 'chosen') return ['quoted']
  if (c.status === 'rejected' && !bySupplier(c)) return [c.quotedAt ? 'quoted' : 'sent']
  return []
}
export const canMove = (c, to) => movesOf(c).indexOf(to) >= 0
export const canDelete = c => !!c && (c.status === 'sent' || c.status === 'rejected')

/* Số tiền: null = chưa có / không được xem, khác với 0 */
export const vnd = n => (n == null ? '—' : money(n) + ' đ')
export const firstImg = v => imgUrl(String(v || '').split('\n')[0].trim())
export const has = (text, q) => qbNorm_(text).indexOf(q) >= 0
export const errMsg = e => String((e && e.message) || e || 'Lỗi không rõ')

/* Mã hạng mục theo từng số ("3.2.10" sau "3.2.9"); mã chữ và dòng chưa có hạng mục đứng cuối */
export function codeCmp(a, b) {
  const x = String(a || '~').split('.'), y = String(b || '~').split('.')
  for (let i = 0; i < Math.max(x.length, y.length); i++) {
    if (x[i] === undefined) return -1
    if (y[i] === undefined) return 1
    const m = Number(x[i]), n = Number(y[i])
    if (isNaN(m) !== isNaN(n)) return isNaN(m) ? 1 : -1
    if (!isNaN(m) && m !== n) return m - n
    if (isNaN(m) && x[i] !== y[i]) return x[i] < y[i] ? -1 : 1
  }
  return 0
}
/* Gom theo hạng mục: [{code, name, list}] theo thứ tự cây, giữ thứ tự dòng trong nhóm */
export function groupByCode(list, codeKey) {
  const m = new Map()
  ;(list || []).forEach(x => {
    const c = String(x[codeKey] || '')
    if (!m.has(c)) m.set(c, [])
    m.get(c).push(x)
  })
  return [...m.keys()].sort(codeCmp).map(c => ({ code: c, name: c ? nodeName(c) : 'Chưa có hạng mục', list: m.get(c) }))
}

/* Gom các dòng của 1 hạng mục theo sub (loại sản phẩm): [{name, list}], theo tên, dòng không rõ loại đứng cuối. subOf(dòng) -> tên sub hoặc '' */
export const NO_SUB = 'Chưa phân loại'
export function groupBySub(list, subOf) {
  const m = new Map()
  list.forEach(x => {
    const k = String(subOf(x) || '').trim() || NO_SUB
    if (!m.has(k)) m.set(k, [])
    m.get(k).push(x)
  })
  return [...m.keys()].sort((a, b) => (a === NO_SUB) - (b === NO_SUB) || a.localeCompare(b, 'vi')).map(name => ({ name, list: m.get(name) }))
}

/* Cột bên gửi chọn cho nhà cung cấp thấy, theo thứ tự hiện: [khoá máy chủ, tên cột, trường của dòng bóc tách, bật sẵn].
   Tên sản phẩm và Số lượng luôn gửi. Khớp sentCols của máy chủ (backend quoterequests/model.go) và baogia/src/quote/sheetModel.js */
export const SEND_COLS = [
  ['image', 'Ảnh', 'hinhAnh', true], ['productCode', 'Mã SP', 'maSP', true], ['brand', 'Thương hiệu', 'thuongHieu', true],
  ['productType', 'Loại sản phẩm', 'loai', false], ['description', 'Thông tin chính', 'moTa', true], ['dimensions', 'Thông số thiết kế', 'kichThuoc', true],
  ['floor', 'Tầng', 'tang', false], ['room', 'Phòng', 'khuVuc', false], ['drawingCode', 'Mã số bản vẽ', 'maBanVe', false], ['unit', 'ĐVT', 'dvt', true],
]
export const SEND_COLS_DEF = SEND_COLS.filter(c => c[3]).map(c => c[0])

/* Hôm nay theo giờ máy, dạng YYYY-MM-DD (min của ô chọn hạn trả lời) */
export function todayIso() {
  const d = new Date(), p = n => String(n).padStart(2, '0')
  return d.getFullYear() + '-' + p(d.getMonth() + 1) + '-' + p(d.getDate())
}
/* Giới hạn của máy chủ (backend quoterequests/model.go) */
export const MSG_MAX = 2000
export const REASON_MAX = 500
export const LINES_MAX = 1000
export const SUPS_MAX = 50
