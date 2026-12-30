/* Phần tính (không React, không fetch) của cột danh mục ở Bảng báo giá.
   Nhóm biến thể, tên hiển thị, nhãn biến thể chép từ dezon/pages/QS/lib/catalogFilters.js (spVarKey_, spGroupVariants_, spTenDay_, catVarLbl_). */
import { qbNorm_ } from '../../lib/format.js'
import { chuanNode_, nodeName, spNodeCodeOf_ } from '../../dezon/pages/QS/lib/tree.js'

const str = v => String(v == null ? '' : v).trim()
const norm = v => str(v).toLowerCase().replace(/\s+/g, ' ')

/* Khoá 1 sản phẩm trong danh mục (dùng cho yêu thích, như catCbKey_) */
export const catKey = p => str(p && (p.recordId || p.ma))
export const typeOf = p => str(p.hangMuc || p.nhom)

/* Hạng mục của cây Bóc tách, vd "Thiết bị đèn" */
const nodes = new WeakMap()
export function codeOf(p) {
  let c = nodes.get(p)
  if (c === undefined) { c = chuanNode_(spNodeCodeOf_(p)); nodes.set(p, c) }
  return c
}
export const nodeOf = p => (codeOf(p) ? nodeName(codeOf(p)) : '')
/* Loại chi tiết của danh mục (hangMuc, "Đèn âm trần") -> mã trong cây; loại nằm ở nhiều hạng mục thì bỏ */
export function typeCodes(products) {
  const m = new Map()
  products.forEach(p => { const t = norm(typeOf(p)), c = codeOf(p); if (t && c) m.set(t, m.has(t) && m.get(t) !== c ? '' : c) })
  return m
}
/* Sản phẩm thuộc hạng mục đang có trong yêu cầu đứng trước, còn lại giữ thứ tự */
export function askedFirst(products, rows) {
  const names = new Set(products.map(nodeOf)), codes = new Set(rows.map(r => norm(r.productCode)).filter(Boolean))
  const on = new Set(rows.map(r => str(r.productType)).filter(t => names.has(t)))
  products.forEach(p => { if (codes.has(norm(p.ma))) on.add(nodeOf(p)) })
  on.delete('')
  return on.size ? [...products.filter(p => on.has(nodeOf(p))), ...products.filter(p => !on.has(nodeOf(p)))] : products
}

/* Giá bán lẻ (đồng, số nguyên); bị ẩn theo quyền, chưa có hoặc bằng 0 -> null */
const hid = (o, k) => !!o && Array.isArray(o._an) && o._an.includes(k)
export const priceHidden = p => hid(p, 'giaBanLe') || hid(p.raw, 'gia_ban_le')
export function priceOf(p) {
  const n = Math.round(Number(p.giaBanLe))
  return !priceHidden(p) && n > 0 ? n : null
}

/* Sản phẩm -> dòng thêm vào bảng (khoá của addedItems). Loại sản phẩm ghi theo hạng mục của cây như dòng của bên gửi */
export function productToLine(p) {
  return {
    productCode: str(p.ma), productName: str(p.ten), brand: str(p.thuongHieu), description: str(p.moTa), dimensions: str(p.kichThuoc || p.size),
    image: str(p.hinhAnh), unit: str(p.dvt), productType: nodeOf(p) || typeOf(p), unitPrice: priceOf(p),
  }
}

/* Khoá so dòng của bảng với sản phẩm: các biến thể thường trùng mã và tên nên so thêm thông tin chính, thông số.
   Người dùng sửa một trong các ô đó thì dòng không còn là sản phẩm gốc. */
export const lineKey = l => [l.productCode, l.productName, l.description, l.dimensions].map(norm).join('|')
const keys = new WeakMap()
export function productKey(p) {
  let k = keys.get(p)
  if (k === undefined) { k = lineKey(productToLine(p)); keys.set(p, k) }
  return k
}

/* ---------- Biến thể ---------- */
const son2 = p => norm(p.nganh) === 'son2'
function varKey(p) {
  const ma = norm(p.ma)
  const k = norm(p.nhomBT) || (ma && p.thuongHieu ? ma + '|' + norm(p.thuongHieu) : ma) || norm(p.ten)
  return k && son2(p) ? k + '|son2' : k
}
const num1 = v => { const m = str(v).match(/-?\d+(?:[.,]\d+)?/); return m ? parseFloat(m[0].replace(',', '.')) : -1 }
const byVar = (x, y) => num1(x.congSuat) - num1(y.congSuat) || num1(x.nhietDo) - num1(y.nhietDo) || num1(x.gocChieu) - num1(y.gocChieu)
  || str(x.mauSac).localeCompare(str(y.mauSac), 'vi')

/* [{no, key, p, kids}]: mỗi thẻ là 1 sản phẩm, các biến thể còn lại nằm trong kids; no đếm cả biến thể như Bóc tách */
export function groupVariants(list) {
  const bag = new Map()
  list.forEach((p, i) => {
    const k = varKey(p) || '#' + i
    if (bag.has(k)) bag.get(k).push(p); else bag.set(k, [p])
  })
  let no = 1
  return [...bag].map(([key, g]) => {
    if (g.length > 1) g.sort(byVar)
    const out = { no, key, p: g[0], kids: g.slice(1) }
    no += g.length
    return out
  })
}

/* Tên - màu - kích thước, phần đã có trong tên thì không lặp */
export function fullName(p) {
  const ten = str(p.ten), low = norm(ten)
  return [ten, ...[str(p.mauSac), str(p.kichThuocVS)].filter(v => v && !low.includes(norm(v)))].join(' - ') || 'Sản phẩm chưa có tên'
}
/* Dòng biến thể ngay dưới thẻ: cùng tên với sản phẩm chính thì chỉ ghi phần thông số, tên dài bị cắt sẽ không phân biệt được */
export function kidName(x, p) {
  const parts = [x.congSuat, x.nhietDo, x.gocChieu, x.mauSac, x.kichThuocVS].map(str).filter(Boolean)
  return parts.length && norm(x.ten) === norm(p.ten) ? parts.join(' · ') : fullName(x)
}
/* Chip thông số nhanh trên thẻ: [{t, k}], k = chip nhấn màu */
export const specChips = p => [[p.congSuat], [p.nhietDo, true], [p.cri ? 'CRI ' + p.cri : ''], [p.gocChieu]]
  .map(([t, k]) => ({ t: str(t), k: !!k })).filter(x => x.t)

/* ---------- Tìm, lọc ---------- */
const texts = new WeakMap()
function textOf(p) {
  let t = texts.get(p)
  if (t === undefined) { t = qbNorm_([p.ten, p.ma, p.thuongHieu, p.mauSac, p.kichThuocVS, p.congSuat, p.nhietDo].map(str).join(' ')); texts.set(p, t) }
  return t
}
export const FILTER_NONE = { nodes: [], brands: [], types: [], fav: false }
export function filterProducts(products, q, f) {
  const words = qbNorm_(q).split(/\s+/).filter(Boolean)
  return products.filter(p => (!f.fav || p.yeuThich) && (!f.nodes.length || f.nodes.includes(nodeOf(p))) && (!f.brands.length || f.brands.includes(str(p.thuongHieu)))
    && (!f.types.length || f.types.includes(typeOf(p))) && words.every(w => textOf(p).includes(w)))
}
/* Giá trị khác nhau kèm số sản phẩm: [[tên, số]] xếp theo tên; '' = sản phẩm chưa ghi */
function countBy(products, get) {
  const m = new Map()
  products.forEach(p => { const v = get(p); m.set(v, (m.get(v) || 0) + 1) })
  return [...m].sort((a, b) => (a[0] ? 0 : 1) - (b[0] ? 0 : 1) || a[0].localeCompare(b[0], 'vi'))
}
export const nodeOptions = products => countBy(products, nodeOf)
export const brandOptions = products => countBy(products, p => str(p.thuongHieu))
export const typeOptions = products => countBy(products, typeOf)
