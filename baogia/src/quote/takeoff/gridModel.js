import { money, qbNorm_ } from '../../lib/format.js'
import { priceText, readPrice } from '../quoteModel.js'
import { LOCKED } from '../sheetModel.js'

/* Hàm thuần của bảng báo giá dựng theo bảng Bóc tách (QuoteGrid.jsx): cách xem, rộng cột, chữ của ô, đọc / ghép vùng chép từ Excel */

/* ---- Cách xem, riêng từng người, nhớ ở trình duyệt theo mã yêu cầu ----
   hide / order: khoá cột · widths {khoá: px} cột tự đặt rộng · sort {key, dir: 1 | -1} · filters {khoá cột: giá trị} ·
   rows: khoá dòng theo thứ tự tự xếp (quoteForm.rowOrder), rỗng = mặc định ·
   fmt {khoá dòng: {khoá cột: {b, i, u, color, bg, align, nowrap}}} · compact: hàng gọn · frozen: ghim các cột đầu */
const NONE = [], EMPTY = {}
export const DEFAULT_VIEW = { fontSize: 12, zoom: 100, hide: NONE, order: NONE, rows: NONE, widths: EMPTY, sort: null, filters: EMPTY, fmt: EMPTY, compact: false, frozen: true }
const isObj = v => !!v && typeof v === 'object' && !Array.isArray(v)
const between = (v, a, b, d) => (Number(v) >= a && Number(v) <= b ? Number(v) : d)
export function normView(v) {
  v = isObj(v) ? v : EMPTY
  return {
    ...v, fontSize: between(v.fontSize, 9, 20, 12), zoom: between(v.zoom, 30, 150, 100), hide: Array.isArray(v.hide) ? v.hide : NONE, order: Array.isArray(v.order) ? v.order : NONE, rows: Array.isArray(v.rows) ? v.rows : NONE,
    widths: isObj(v.widths) ? v.widths : EMPTY, sort: isObj(v.sort) && v.sort.key ? v.sort : null, filters: isObj(v.filters) ? v.filters : EMPTY,
    fmt: isObj(v.fmt) ? v.fmt : EMPTY, compact: v.compact === true, frozen: v.frozen !== false,
  }
}
const viewKey = id => 'bgt_view:' + id
export function readView(id) {
  try { return normView(JSON.parse(localStorage.getItem(viewKey(id)) || 'null')) } catch (e) { return DEFAULT_VIEW }   // dữ liệu hỏng: dùng mặc định
}
export function writeView(id, v) {
  try { localStorage.setItem(viewKey(id), JSON.stringify(v)) } catch (e) { /* trình duyệt chặn lưu: chỉ dùng cho lần này */ }
}

/* ---- Cột ---- */
export const isLocked = c => !!c.locked || LOCKED.includes(c.key)
/* Cột theo thứ tự người dùng xếp; cột chưa có trong order đứng ngay sau cột liền trước nó ở thứ tự gốc */
export function orderCols(all, order) {
  const by = new Map(all.map(c => [c.key, c])), out = order.filter(k => by.has(k)).map(k => by.get(k)), on = new Set(out)
  all.forEach((c, i) => {
    if (on.has(c)) return
    out.splice(i ? out.indexOf(all[i - 1]) + 1 : 0, 0, c)
    on.add(c)
  })
  return out
}
export const shownCols = (all, view) => orderCols(all, view.order).filter(c => isLocked(c) || !view.hide.includes(c.key))

/* Rộng gốc (px bố cục, vùng QS thu phóng .75) ở cỡ chữ mặc định */
const W = { stt: 86, image: 144, productCode: 122, productName: 300, brand: 150, productType: 170, description: 300, dimensions: 220, floor: 120, room: 140, drawingCode: 130,
  unit: 92, quantity: 132, unitPrice: 176, amount: 178, note: 250 }
const FIX = ['stt', 'image', 'productCode', 'unit', 'quantity', 'unitPrice', 'amount']   // không giãn theo khung
/* Tiêu đề in hoa xếp tối đa 3 dòng, từ dài nhất không bị cắt, chừa chỗ nút lọc */
const labelW = label => { const ws = String(label || '').split(/\s+/).map(w => w.length); return Math.max(...ws, (ws.reduce((a, b) => a + b, 0) + ws.length) / 2.6) * 14 + 38 }

/* -> {w: {khoá: px}, total, natural}. k = hệ số cỡ chữ (1 = mặc định), avail = chỗ trống: còn thừa thì giãn đều các cột chữ */
export function colWidths(cols, widths, k, avail) {
  const w = {}
  cols.forEach(c => { w[c.key] = widths[c.key] || Math.round(Math.max((W[c.key] || 150) * Math.max(1, k), c.key === 'stt' ? 0 : labelW(c.label) * k)) })
  const sum = () => cols.reduce((n, c) => n + w[c.key], 0)
  const natural = sum()
  if (natural < avail) {
    let flex = cols.filter(c => !widths[c.key] && !FIX.includes(c.key))
    if (!flex.length) flex = cols.filter(c => c.key === 'productName')
    const cur = flex.reduce((n, c) => n + w[c.key], 0), add = avail - natural
    flex.forEach(c => { w[c.key] += add * w[c.key] / cur })
  }
  return { w, natural, total: sum() }
}
/* Cột ghim bên trái, liền nhau từ STT như bảng Bóc tách (tkColumns): tới cột Tên sản phẩm nếu phần ghim không quá 40% khung, không thì STT + cột kế;
   khung hẹp quá thì chỉ STT. -> [chỗ dừng của từng cột ghim, px] */
export function pinPlan(cols, w, avail, frozen) {
  if (!avail || !frozen) return []
  const wide = n => cols.slice(0, n).reduce((t, c) => t + w[c.key], 0), name = cols.findIndex(c => c.key === 'productName') + 1
  const n = wide(name) <= avail * .4 ? name : wide(2) <= avail * .5 ? 2 : 1
  return cols.slice(0, n).map((c, i) => wide(i))
}

/* ---- Ô ---- */
const FIELD = { unitPrice: 'price', quantity: 'qty', note: 'note' }
const ADDED = ['productName', 'productCode', 'brand', 'description', 'dimensions', 'unit', 'productType', 'floor', 'room', 'drawingCode']
const MULTI = ['description', 'dimensions', 'note']
export const NUMS = ['quantity', 'unitPrice', 'amount']
/* Tên trường gửi cho onEdit; '' = ô không sửa được */
export function fieldOf(row, key, ro) {
  if (ro || !row) return ''
  if (row.excluded) return key === 'note' ? 'note' : ''   // không báo giá vẫn ghi được lý do
  return FIELD[key] || (row.added && ADDED.includes(key) ? key : '')
}
export const valOf = (row, c) => (c.spec ? row.specs && row.specs[c.key] : row[c.key])
const str = v => String(v == null ? '' : v)
export const qtyView = v => (v == null ? '' : Number(v).toLocaleString('vi-VN', { maximumFractionDigits: 3 }))
/* Khoá các cột có ô sai của dòng */
export const errCols = r => [r.nameErr && 'productName', r.qtyErr && 'quantity', r.priceErr && 'unitPrice', ...Object.keys(r.long || {})].filter(Boolean)
/* Chữ lúc mở ô ra sửa */
export function editText(row, key) {
  if (key === 'unitPrice') return str(row.priceRaw)
  if (key === 'quantity') return str(row.qtyRaw)
  return str(row[key])
}
/* Chữ hiện trong ô, dùng cho lọc, tìm, in */
export function cellText(row, c) {
  if (c.key === 'unitPrice') return row.excluded ? 'Không báo giá' : row.priceErr ? str(row.priceRaw) : priceText(row.price)
  if (c.key === 'amount') return row.excluded || row.amount == null ? '' : money(row.amount)
  if (c.key === 'quantity') return row.qtyErr ? str(row.qtyRaw) : qtyView(row.quantity)
  if (c.key === 'image') return ''
  return str(valOf(row, c))
}
/* Chữ khi chép: số để trần (Excel hiểu là số), phần lẻ của số lượng dùng dấu phẩy */
export function copyText(row, c) {
  if (c.key === 'unitPrice') return row.excluded ? '' : row.priceErr ? str(row.priceRaw) : str(row.price)
  if (c.key === 'amount') return row.excluded ? '' : str(row.amount)
  if (c.key === 'quantity') return row.qtyErr ? str(row.qtyRaw) : str(row.quantity).replace('.', ',')
  return cellText(row, c)
}
export const numOf = (row, key) => { const v = key === 'quantity' ? row.quantity : key === 'unitPrice' ? row.price : key === 'amount' ? row.amount : null; return row.excluded || v == null ? null : Number(v) }

/* Chữ vừa gõ / dán -> giá trị gửi cho onEdit. Đơn giá rõ thì viết lại 1.250.000, không rõ thì giữ nguyên chữ để báo lỗi (không đoán số) */
export function cleanValue(field, text) {
  if (field === 'price') { const p = readPrice(text); return p.err ? str(text).trim() : priceText(p.v) }
  if (MULTI.includes(field)) return str(text).replace(/\s+$/, '')
  return str(text).replace(/\s*\n\s*/g, ' ').trim()
}

/* ---- Lọc, sắp xếp ---- */
export const norm = t => qbNorm_(t).trim()
export function passes(row, cols, filters, words) {
  if (cols.some(c => filters[c.key] !== undefined && cellText(row, c) !== filters[c.key])) return false
  if (!words.length) return true
  const text = qbNorm_(cols.map(c => cellText(row, c)).join('\n'))
  return words.every(w => text.includes(w))
}
export function compareRows(c, dir) {
  const num = NUMS.includes(c.key)
  return (x, y) => {
    const a = num ? numOf(x, c.key) : cellText(x, c), b = num ? numOf(y, c.key) : cellText(y, c)
    const ea = a == null || a === '', eb = b == null || b === ''
    if (ea || eb) return ea - eb   // ô trống luôn ở cuối
    return dir * (num ? a - b : a.localeCompare(b, 'vi', { numeric: true }))
  }
}

/* ---- Vùng chép từ Excel: ô có xuống dòng / tab bên trong được bọc "..." ---- */
export function parseTable(text) {
  const rows = [[]], src = str(text).replace(/\r\n?/g, '\n')
  let cell = '', quoted = false
  const end = () => { rows[rows.length - 1].push(cell); cell = '' }
  for (let i = 0; i < src.length; i++) {
    const ch = src[i]
    if (quoted) {
      if (ch !== '"') cell += ch
      else if (src[i + 1] === '"') { cell += '"'; i++ } else quoted = false
    } else if (ch === '"' && !cell && /"(?=[\t\n]|$)/.test(src.slice(i + 1))) quoted = true
    else if (ch === '\t') end()
    else if (ch === '\n') { end(); rows.push([]) } else cell += ch
  }
  end()
  if (rows.length > 1 && rows[rows.length - 1].length === 1 && !rows[rows.length - 1][0]) rows.pop()
  return rows
}
export const formatTable = m => m.map(r => r.map(v => (/["\n\t]/.test(v) ? '"' + v.replace(/"/g, '""') + '"' : v)).join('\t')).join('\n')

/* ---- In ---- */
const esc = s => str(s).replace(/[&<>"]/g, ch => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[ch])).replace(/\n/g, '<br>')
const WIDE = ['productName', 'description', 'dimensions']   // cột chữ dài, không để bị bóp hẹp
/* Bề ngang vùng in của A4 nằm ngang, lề 10mm (px) */
export const PRINT_W = 1047
/* parts: [{no, name, sum, list}] · foot: [[nhãn, số]] các dòng cộng cuối bảng · state(r): tình trạng dòng so với yêu cầu · head: màu đầu bảng */
export function printHtml({ title, cols, parts, foot, state, head }) {
  const cs = cols.filter(c => c.key !== 'image')
  if (parts.some(g => g.list.some(state))) cs.push({ key: 'state', label: 'Tình trạng' })
  const cls = c => (NUMS.includes(c.key) ? ' class="n"' : '')
  const tr = (cells, k) => '<tr' + (k ? ' class="' + k + '"' : '') + '>' + cells.join('') + '</tr>'
  const line = (name, sum, no, k) => tr(cs.map(c => '<td' + cls(c) + '>' + esc(c.key === 'stt' ? no : c.key === 'productName' ? name : c.key === 'amount' ? sum : '') + '</td>'), k)
  const body = parts.map(g => line(g.name, g.sum, g.no, 'g') + g.list.map(r => tr(cs.map(c => '<td' + cls(c) + '>' + esc(c.key === 'state' ? state(r) : cellText(r, c)) + '</td>'))).join('')).join('')
  return '<!doctype html><html lang="vi"><head><meta charset="utf-8"><title>' + esc(title) + '</title><style>body{font:11px Arial,sans-serif;margin:0;width:' + PRINT_W + 'px}h3{margin:0 0 10px}'
    + 'table{border-collapse:collapse;width:100%}th,td{border:1px solid silver;padding:4px 6px;vertical-align:middle;text-align:left}th{background:' + head + ';color:white;text-align:center}'
    + '.w{min-width:150px}.n{text-align:right;white-space:nowrap}.g td{background:whitesmoke;font-weight:bold}.t td{font-weight:bold}thead{display:table-header-group}tr{break-inside:avoid}'
    + '*{-webkit-print-color-adjust:exact;print-color-adjust:exact}@page{size:landscape;margin:10mm}</style></head><body><h3>' + esc(title) + '</h3><table><thead>'
    + tr(cs.map(c => '<th' + (WIDE.includes(c.key) ? ' class="w"' : '') + '>' + esc(c.label) + '</th>')) + '</thead><tbody>' + body + foot.map(([name, sum]) => line(name, sum, '', 't')).join('') + '</tbody></table></body></html>'
}
