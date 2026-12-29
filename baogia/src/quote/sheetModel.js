import { qbNorm_ } from '../lib/format.js'
import { priceText, readPrice, readVat } from './quoteModel.js'

/* Hàm thuần của tab Bảng báo giá: lọc dòng, dán đơn giá từ Excel, dữ liệu xuất Excel */

export const ROW_FILTERS = [['', 'Tất cả'], ['missing', 'Chưa có giá'], ['priced', 'Đã có giá']]

/* Mọi cột của bảng báo giá, đúng thứ tự hiện; QuoteSheet và file Excel dùng chung. key trùng trường của dòng hàng máy chủ trả.
   on: cột bên gửi chọn được (true = bật sẵn), không có on = luôn hiện; px: rộng trên màn hình, không có px = co giãn;
   w: rộng cột Excel, không có w = không xuất; find: tên trong chữ gợi ý ô tìm, không có find = không tìm theo cột này */
export const SEND_COLS = [
  { key: 'stt', label: 'STT', num: true, px: 40, w: 7 },
  { key: 'image', label: 'Ảnh', on: true, px: 54 },
  { key: 'productCode', label: 'Mã SP', on: true, px: 104, w: 18, find: 'mã' },
  { key: 'productName', label: 'Sản phẩm', w: 38, find: 'tên' },
  { key: 'brand', label: 'Thương hiệu', on: true, px: 120, w: 18, find: 'thương hiệu' },
  { key: 'productType', label: 'Loại sản phẩm', on: false, px: 136, w: 20, find: 'loại' },
  { key: 'description', label: 'Thông tin chính', on: true, w: 40 },
  { key: 'dimensions', label: 'Thông số thiết kế', on: true, w: 30 },
  { key: 'floor', label: 'Tầng', on: false, px: 80, w: 12, find: 'tầng' },
  { key: 'room', label: 'Phòng', on: false, px: 116, w: 18, find: 'phòng' },
  { key: 'drawingCode', label: 'Mã số bản vẽ', on: false, px: 126, w: 18, find: 'mã bản vẽ' },
  { key: 'unit', label: 'ĐVT', on: true, px: 60, w: 9 },
  { key: 'quantity', label: 'Số lượng', num: true, px: 92, w: 12 },
  { key: 'unitPrice', label: 'Đơn giá (đ)', num: true, px: 126, w: 18 },
  { key: 'amount', label: 'Thành tiền (đ)', num: true, px: 136, w: 20 },
  { key: 'note', label: 'Ghi chú', w: 34 },
]

/* Cột thông số của danh mục sản phẩm (specColumns máy chủ trả: [{key, label}]); rộng theo độ dài nhãn, nhãn dài xuống 2 dòng */
const specCol = ({ key, label }) => ({ key, label, spec: true, find: 'thông số', px: Math.min(200, Math.max(110, 28 + Math.ceil(label.length * 9.5))),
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

/* Cột dùng để tìm dòng: đang hiện và có ít nhất 1 dòng có dữ liệu (tên sản phẩm luôn có) */
export const findCols = (cols, items) => cols.filter(c => c.find && (c.key === 'productName' || items.some(x => cellOf(x, c))))

/* id các dòng khớp bộ lọc và ô tìm, giữ thứ tự gốc. Đơn giá sai kiểu tính là chưa có giá; tìm theo từng từ, bỏ dấu, trong các cột finds */
export function visibleIds(items, form, filter, q, finds) {
  const words = qbNorm_(q).split(/\s+/).filter(Boolean)
  return items.filter(x => {
    if (filter && (readPrice(form.prices[x.id]).v != null) !== (filter === 'priced')) return false
    const text = qbNorm_(finds.map(c => cellOf(x, c)).filter(Boolean).join(' '))
    return words.every(w => text.includes(w))
  }).map(x => x.id)
}

/* 1 ô của vùng chép từ Excel: ô có xuống dòng bên trong được bọc "..." (dấu " trong ô viết đôi), không phải dòng mới */
const CELL = /(?:"((?:[^"]|"")*)"(?=[\t\n]|$)|([^\t\n]*))(\t|\n|$)/g

/* Cột đầu của từng dòng dán; ô trống ở giữa giữ chỗ, dòng trống cuối bỏ. null = chỉ 1 giá trị, để trình duyệt tự dán */
export function pasteLines(text) {
  const rows = [[]]
  for (const m of String(text || '').replace(/\r\n?/g, '\n').matchAll(CELL)) {
    rows[rows.length - 1].push((m[1] == null ? m[2] : m[1].replace(/""/g, '"')).trim())
    if (!m[3]) break
    if (m[3] === '\n') rows.push([])
  }
  while (rows.length && rows[rows.length - 1].every(c => !c)) rows.pop()
  return !rows.length || (rows.length === 1 && rows[0].length === 1) ? null : rows.map(r => r[0])
}

/* Điền các giá trị dán từ dòng startId xuống theo các dòng đang hiện, ô trống bỏ qua (giữ giá đang có).
   filled: số ô đã điền, gồm cả bad ô sai kiểu (giữ nguyên chữ để người dùng sửa); extra: số giá trị dư, không còn dòng để điền */
export function fillDown(ids, startId, lines) {
  const prices = {}, at = ids.indexOf(startId)
  let filled = 0, extra = 0, bad = 0
  lines.forEach((raw, i) => {
    const p = readPrice(raw)
    if (!p.err && p.v == null) return
    if (at < 0 || at + i >= ids.length) { extra++; return }
    prices[ids[at + i]] = p.err ? raw : priceText(p.v)
    filled++
    if (p.err) bad++
  })
  return { prices, filled, extra, bad }
}

/* Body cho POST /export/bang: mọi dòng theo giá đang nhập, chưa có giá (hoặc sai kiểu) để trống. Dòng cộng nằm trong rows chứ không dùng `tong`:
   máy chủ ghi `tong` vào 2 cột cuối, số sẽ rơi vào cột Ghi chú. Chữ gửi nguyên văn: máy chủ ghi ô kiểu chuỗi, "=..." không thành công thức */
export function exportBody(d, form, sum) {
  const cols = sheetCols(d).filter(c => c.w), rows = []
  const add = v => rows.push({ cells: cols.map(c => cellOf(v, c) ?? '') })
  d.items.forEach((x, i) => add({ ...x, stt: i + 1, quantity: Number(x.quantity) || 0, unitPrice: readPrice(form.prices[x.id]).v,
    amount: sum.amount[x.id], note: form.notes[x.id] }))
  const vat = readVat(form.vat)
  const foot = (productName, amount) => add({ productName, amount })
  foot('Cộng tiền hàng', sum.priced ? sum.subtotal : '')
  foot(vat.v == null ? 'VAT' : 'VAT ' + String(vat.v).replace('.', ',') + '%', sum.priced && vat.v != null ? sum.vatVnd : '')
  foot('Tổng cộng', sum.priced && !vat.err ? sum.total : '')
  return { ten: 'BẢNG BÁO GIÁ' + (d.projectName ? ' - ' + d.projectName : ''), sheet: 'Bang bao gia', dep: true, font: true,
    cols: cols.map(c => ({ label: c.label, num: !!c.num, w: c.w })), rows }
}

/* Tên file tải về: bỏ ký tự Windows cấm và ký tự điều khiển, cắt ngắn, không kết thúc bằng dấu chấm */
export function exportName(d) {
  const ten = [...String(d.projectName || '').replace(/[<>:"/\\|?*\p{C}]+/gu, ' ').replace(/\s+/g, ' ').trim()].slice(0, 100).join('').replace(/[. ]+$/, '')
  return 'Báo giá' + (ten ? ' - ' + ten : '') + '.xlsx'
}
