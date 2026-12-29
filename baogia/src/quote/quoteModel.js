import { money, pctIn_ } from '../lib/format.js'

/* Hàm thuần của trang Báo giá (nhà cung cấp): trạng thái, đọc số người dùng gõ, cộng tiền, biểu mẫu <-> dữ liệu máy chủ */

export const FILTERS = [['', 'Tất cả'], ['sent', 'Chờ báo giá'], ['quoted', 'Đã gửi báo giá'], ['chosen', 'Được chọn'], ['rejected', 'Đã đóng']]

/* Nhãn trạng thái theo góc nhìn nhà cung cấp: [chữ, kiểu màu] */
export function statusOf(r) {
  if (r.status === 'quoted') return ['Đã gửi báo giá', 'info']
  if (r.status === 'chosen') return ['Được chọn', 'ok']
  if (r.status === 'rejected') return r.closedBy === 'supplier' ? ['Bạn đã từ chối', 'no'] : ['Không được chọn', 'no']
  return r.pricedCount > 0 ? ['Đang soạn', 'wait'] : ['Chờ báo giá', 'wait']
}
export const isOpen = r => r.status === 'sent' || r.status === 'quoted'

const MAX_PRICE = 999999999999
/* Các cách viết tiền nhận được: 1250000 · 1.250.000 hoặc 1,250,000 (dấu ngăn nghìn đủ nhóm 3 số) · thêm phần lẻ 1-2 số: 1.250.000,50 ·
   1,250,000.50 (dán từ Excel tiếng Anh) · 1250000,5 */
const GROUPED = /^[1-9]\d{0,2}([.,])\d{3}(?:\1\d{3})*(?:(?!\1)[.,](\d{1,2}))?$/
const PLAIN = /^(\d+)$|^([1-9]\d{3,})[.,](\d{1,2})$/
/* Đơn giá người dùng gõ -> {v: số nguyên | null, err}. Trống = chưa báo giá (khác 0 đồng). Kiểu viết khác ở trên ("1.5", "0,5",
   "1.250,000") thì báo lỗi chứ không đoán: đoán sai là gửi đi đơn giá lệch hàng nghìn lần */
export function readPrice(raw) {
  let t = String(raw == null ? '' : raw).trim().replace(/\s*(vnđ|vnd|đồng|đ|₫)$/i, '').replace(/\s+/g, '')
  if (!t) return { v: null, err: '' }
  if (!/^\d[\d.,]*$/.test(t)) return { v: null, err: 'Nhập số tiền, ví dụ 1.250.000' }
  t = t.replace(/[.,]+$/, '')   // đang gõ dở: "1.250,"
  const g = GROUPED.exec(t), p = !g && PLAIN.exec(t)
  if (!g && !p) return { v: null, err: 'Không rõ số tiền, nhập đủ số như 1.250.000' }
  const le = (g ? g[2] : p[3]) || ''
  const nguyen = g ? (le ? t.slice(0, -le.length - 1) : t).replace(/[.,]/g, '') : p[1] || p[2]
  const n = Math.round(Number(nguyen + '.' + (le || '0')))
  return n > MAX_PRICE ? { v: null, err: 'Đơn giá quá lớn' } : { v: n, err: '' }
}
export function readVat(raw) {
  const t = String(raw == null ? '' : raw).replace('%', '').trim()
  if (!t) return { v: null, err: '' }
  const n = pctIn_(t)
  return n == null || n < 0 || n > 100 ? { v: null, err: 'VAT từ 0 đến 100' } : { v: Math.round(n * 100) / 100, err: '' }
}
export const priceText = v => (v == null ? '' : money(v))
const pctText = v => (v == null ? '' : String(v).replace('.', ','))

export function formOf(d) {
  const prices = {}, notes = {}
  d.items.forEach(x => { prices[x.id] = priceText(x.unitPrice); notes[x.id] = x.note || '' })
  return { prices, notes, vat: pctText(d.vatPct), deliveryNote: d.deliveryNote || '', validUntil: d.validUntil || '', note: d.note || '' }
}
/* Giá trị của 1 ô để so (1250000 và 1.250.000 là một) */
const priceKey = v => { const p = readPrice(v); return p.err ? 'sai:' + v : p.v }
const vatKey = v => { const p = readVat(v); return p.err ? 'sai:' + v : p.v }
const textKey = v => String(v || '').trim()
const sig = (d, f) => JSON.stringify([d.items.map(x => [priceKey(f.prices[x.id]), textKey(f.notes[x.id])]),
  vatKey(f.vat), textKey(f.deliveryNote), f.validUntil, textKey(f.note)])
export const isDirty = (d, f) => sig(d, f) !== sig(d, formOf(d))

/* Bản trên máy chủ đổi từ old sang now trong lúc đang nhập f: ô người dùng đã sửa thì giữ, ô chưa đụng tới lấy theo bản mới (không thì lần
   lưu sau ghi đè giá người cùng công ty vừa lưu). -> {form, clash: tên các ô mà cả hai bên cùng sửa, khác nhau} */
export function mergeForm(old, f, now) {
  const base = formOf(old), next = formOf(now), clash = []
  const pick = (key, b, mine, n, name) => {
    if (mine === undefined || key(mine) === key(b)) return n
    if (key(n) !== key(b) && key(n) !== key(mine)) clash.push(name)
    return mine
  }
  const form = { ...next, prices: {}, notes: {} }
  now.items.forEach((x, i) => {
    const name = x.productName || 'dòng ' + (i + 1)
    form.prices[x.id] = pick(priceKey, base.prices[x.id], f.prices[x.id], next.prices[x.id], 'Đơn giá ' + name)
    form.notes[x.id] = pick(textKey, base.notes[x.id], f.notes[x.id], next.notes[x.id], 'Ghi chú ' + name)
  })
  form.vat = pick(vatKey, base.vat, f.vat, next.vat, 'VAT')
  form.deliveryNote = pick(textKey, base.deliveryNote, f.deliveryNote, next.deliveryNote, 'Thời gian giao hàng')
  form.validUntil = pick(textKey, base.validUntil, f.validUntil, next.validUntil, 'Báo giá có hiệu lực đến')
  form.note = pick(textKey, base.note, f.note, next.note, 'Ghi chú chung')
  return { form, clash }
}

/* Tổng tạm tính trên màn hình, cùng cách làm tròn với máy chủ (máy chủ tính lại khi lưu) */
export function totals(d, f) {
  let subtotal = 0, priced = 0, bad = 0
  const amount = {}
  d.items.forEach(x => {
    const p = readPrice(f.prices[x.id])
    if (p.err) { bad++; return }
    if (p.v == null) return
    priced++
    amount[x.id] = Math.round((Number(x.quantity) || 0) * p.v)
    subtotal += amount[x.id]
  })
  const vat = readVat(f.vat)
  const total = Math.round(subtotal * (1 + (vat.v || 0) / 100))
  return { amount, subtotal, priced, bad, vatErr: vat.err, vatVnd: total - subtotal, total }
}

export const bodyOf = (d, f, submit) => ({
  version: d.version, submit,
  items: d.items.map(x => ({ id: x.id, unitPrice: readPrice(f.prices[x.id]).v, note: f.notes[x.id].trim() })),
  vatPct: readVat(f.vat).v, deliveryNote: f.deliveryNote.trim(), validUntil: f.validUntil || null, note: f.note.trim(),
})
