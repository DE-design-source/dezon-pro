/* Hàm thuần của tab Bảng báo giá: các cột, dữ liệu xuất Excel */

/* Mọi cột của bảng báo giá, đúng thứ tự hiện (tên và thứ tự theo bảng Bóc tách của QS); bảng và file Excel dùng chung. key trùng trường của dòng hàng máy chủ trả.
   on: cột bên gửi chọn được (true = bật sẵn), không có on = luôn hiện; px: rộng trên màn hình, không có px = co giãn;
   w: rộng cột Excel, không có w = không xuất */
export const SEND_COLS = [
  { key: 'stt', label: 'STT', num: true, px: 52, w: 7 },
  { key: 'floor', label: 'Tầng', on: false, px: 80, w: 12 },
  { key: 'room', label: 'Phòng', on: false, px: 116, w: 18 },
  { key: 'drawingCode', label: 'Mã số bản vẽ', on: false, px: 126, w: 18 },
  { key: 'productType', label: 'Loại sản phẩm', on: false, px: 136, w: 20 },
  { key: 'productCode', label: 'Mã sản phẩm', on: true, px: 104, w: 18 },
  { key: 'productName', label: 'Tên sản phẩm', w: 38 },
  { key: 'brand', label: 'Thương hiệu', on: true, px: 120, w: 18 },
  { key: 'description', label: 'Thông tin chính', on: true, w: 40 },
  { key: 'dimensions', label: 'Thông số thiết kế', on: true, w: 30 },
  { key: 'image', label: 'Hình ảnh', on: true, px: 104 },
  { key: 'unit', label: 'Đơn vị tính', on: true, px: 60, w: 9 },
  { key: 'quantity', label: 'Số lượng', num: true, px: 92, w: 12 },
  { key: 'unitPrice', label: 'Đơn giá', num: true, px: 150, w: 18 },
  { key: 'amount', label: 'Thành tiền', num: true, px: 136, w: 20 },
  { key: 'note', label: 'Ghi chú', w: 34 },
]

/* Cột thông số của danh mục sản phẩm (specColumns máy chủ trả: [{key, label}]); rộng theo độ dài nhãn, nhãn dài xuống 2 dòng */
const specCol = ({ key, label }) => ({ key, label, spec: true, px: Math.min(200, Math.max(110, 28 + Math.ceil(label.length * 9.5))),
  w: Math.min(30, Math.max(14, label.length + 4)) })

/* Cột của 1 yêu cầu d. d.columns = khoá bên gửi đã chọn ([] = bỏ hết cột tuỳ chọn); không có thì lấy các cột bật sẵn.
   d.specColumns đứng ngay sau chỗ của Thông số thiết kế, kể cả khi cột đó không được chọn; tới 3 cột thì co giãn để đọc hết chữ */
export function sheetCols({ columns, specColumns }) {
  const specs = (specColumns || []).map(specCol)
  if (specs.length <= 3) specs.forEach(c => { delete c.px })
  return SEND_COLS.flatMap(c => [
    ...(c.on === undefined || (Array.isArray(columns) ? columns.includes(c.key) : c.on) ? [c] : []),
    ...(c.key === 'dimensions' ? specs : []),
  ])
}

/* Giá trị cột c của dòng hàng x */
export const cellOf = (x, c) => (c.spec ? x.specs && x.specs[c.key] : x[c.key])

/* Cột không cho ẩn: thiếu một trong các cột này thì không báo giá được */
export const LOCKED = ['stt', 'productName', 'quantity', 'unitPrice', 'amount']

/* Mọi cột của bảng: cột của yêu cầu (sent) trước theo đúng thứ tự, thêm các cột bên gửi không gửi (sent = false, chỉ có dữ liệu ở dòng nhà cung
   cấp thêm). locked = không cho ẩn */
export function allCols(d) {
  const sent = new Map(sheetCols(d).map(c => [c.key, c]))
  const specs = [...sent.values()].filter(c => c.spec)
  return SEND_COLS.flatMap(c => [c, ...(c.key === 'dimensions' ? specs : [])]).map(c => ({ ...(sent.get(c.key) || c), sent: sent.has(c.key), locked: LOCKED.includes(c.key) }))
}
/* Cột đang hiện theo cách xem của bảng (gridModel): hide = cột đang ẩn, show = cột không được gửi mà người xem bật thêm */
export const colOn = (c, view) => c.locked || (!view.hide.includes(c.key) && (c.sent || (view.show || []).includes(c.key)))
export function toggleCol(c, view) {
  const on = colOn(c, view), without = l => (l || []).filter(k => k !== c.key)
  return { ...view, hide: on && c.sent ? [...view.hide, c.key] : without(view.hide), show: !on && !c.sent ? [...without(view.show), c.key] : without(view.show) }
}

/* Tình trạng 1 dòng so với yêu cầu, ghi ở file Excel */
export const rowState = r => (r.excluded ? 'Không báo giá' : r.added ? 'Dòng thêm' : r.quantity != null && r.quantity !== r.sentQuantity ? 'Đổi số lượng, yêu cầu ' + String(r.sentQuantity).replace('.', ',') : '')

/* Ba dòng cộng cuối bảng của file Excel và bản in: [[nhãn, số tiền]]; '' = chưa có giá */
export function footRows(sum) {
  const vat = sum.vatErr ? null : sum.vatPct
  return [['Cộng tiền hàng', sum.priced ? sum.subtotal : ''], [vat == null ? 'VAT' : 'VAT ' + String(vat).replace('.', ',') + '%', sum.priced && vat != null ? sum.vatVnd : ''],
    ['Tổng cộng', sum.priced && !sum.vatErr ? sum.total : '']]
}

/* Body cho POST /export/bang: mọi dòng đang nhập theo đúng thứ tự và số thứ tự trên màn hình, gồm dòng thêm và số lượng đang dùng; chưa có giá
   (hoặc sai kiểu) để trống. Dòng cộng nằm trong rows chứ không dùng `tong`: máy chủ ghi `tong` vào 2 cột cuối, số sẽ rơi vào cột Ghi chú.
   Chữ gửi nguyên văn: máy chủ ghi ô kiểu chuỗi, "=..." không thành công thức. Cột Tình trạng chỉ có khi nhà cung cấp đổi so với yêu cầu */
export function exportSheet(d, groups, sum, cols) {
  const out = cols.filter(c => c.w), rows = [], all = groups.flatMap(g => g.rows)
  if (all.some(rowState)) out.push({ key: 'state', label: 'Tình trạng', w: 24 })
  const add = v => rows.push({ cells: out.map(c => cellOf(v, c) ?? '') })
  groups.forEach((g, i) => {
    if (!g.rows.length) return
    if (g.key !== '*') rows.push({ group: roman(i + 1) + '. ' + g.name })
    g.rows.forEach(r => add({ ...r, unitPrice: r.excluded ? '' : r.price, state: rowState(r) }))
  })
  footRows(sum).forEach(([productName, amount]) => add({ productName, amount }))
  return { ten: 'BẢNG BÁO GIÁ' + (d.projectName ? ' - ' + d.projectName : ''), sheet: 'Bang bao gia', dep: true, font: true,
    cols: out.map(c => ({ label: c.label, num: !!c.num && c.key !== 'stt', w: c.w })), rows }
}

const ROMAN = [[100, 'C'], [90, 'XC'], [50, 'L'], [40, 'XL'], [10, 'X'], [9, 'IX'], [5, 'V'], [4, 'IV'], [1, 'I']]
export function roman(n) {
  let r = ''
  ROMAN.forEach(([v, t]) => { while (n >= v) { r += t; n -= v } })
  return r
}

/* Tên file tải về: bỏ ký tự Windows cấm và ký tự điều khiển, cắt ngắn, không kết thúc bằng dấu chấm */
export function exportName(d) {
  const ten = [...String(d.projectName || '').replace(/[<>:"/\\|?*\p{C}]+/gu, ' ').replace(/\s+/g, ' ').trim()].slice(0, 100).join('').replace(/[. ]+$/, '')
  return 'Báo giá' + (ten ? ' - ' + ten : '') + '.xlsx'
}
