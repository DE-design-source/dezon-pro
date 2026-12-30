import { money, pctIn_ } from '../lib/format.js'

/* Hàm thuần của trang Báo giá (nhà cung cấp): trạng thái, đọc số người dùng gõ. Biểu mẫu Bảng báo giá ở takeoff/quoteForm.js */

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
/* Số lượng: 1250 · 1.250 · 1.250,5 · 12,5 · 0.5 · 1,250.5 (dán từ Excel tiếng Anh), tối đa 3 số lẻ. "1,250" là 1,25 như tkNum_ của Bóc tách */
const QTY = [/^(\d+)$/, /^(\d+),(\d+)$/, /^(\d+)\.(\d{1,2})$/, /^(0)\.(\d+)$/, /^([1-9]\d{0,2}(?:\.\d{3})+)(?:,(\d+))?$/, /^([1-9]\d{0,2}(?:,\d{3})+)\.(\d+)$/, /^([1-9]\d{0,2}(?:,\d{3}){2,})$/]
const MAX_QTY = 999999999
export function readQty(raw) {
  const t = String(raw == null ? '' : raw).replace(/\s+/g, '')
  if (!t) return { v: null, err: 'Nhập số lượng' }
  const m = QTY.map(r => r.exec(t)).find(Boolean)
  if (!m) return { v: null, err: 'Số lượng chưa đúng, ví dụ 12,5' }
  const le = (m[2] || '').replace(/0+$/, '')
  if (le.length > 3) return { v: null, err: 'Số lượng tối đa 3 số lẻ' }
  const v = Number(m[1].replace(/[.,]/g, '') + '.' + (le || '0'))
  return !v ? { v: null, err: 'Số lượng phải lớn hơn 0' } : v > MAX_QTY ? { v: null, err: 'Số lượng quá lớn' } : { v, err: '' }
}
export const qtyText = v => (v == null || v === '' ? '' : (Number(v) || 0).toLocaleString('vi-VN', { maximumFractionDigits: 3 }))
export const priceText = v => (v == null ? '' : money(v))
export const pctText = v => (v == null ? '' : String(v).replace('.', ','))
