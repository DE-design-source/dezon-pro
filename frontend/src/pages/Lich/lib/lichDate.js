/* Ngày giờ của trang Lịch: ngày dạng ISO YYYY-MM-DD theo giờ địa phương, tuần bắt đầu Chủ nhật (cột CN..T7).
   Giờ dạng "HH:MM" (cho phép "24:00" làm giờ kết thúc), đổi qua lại phút và px của lưới theo DAYCOL_ROW_HEIGHT. */
import { DAYCOL_ROW_HEIGHT, GRID_START } from '../../../data/lichData'

const DOW_SHORT = ['CN', 'T2', 'T3', 'T4', 'T5', 'T6', 'T7']
const pad = n => String(n).padStart(2, '0')

export function toISO(d) {
  return d.getFullYear() + '-' + pad(d.getMonth() + 1) + '-' + pad(d.getDate())
}

export function parseISO(s) {
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(s || '')
  return m ? new Date(+m[1], +m[2] - 1, +m[3]) : new Date(NaN)
}

export const todayISO = () => toISO(new Date())

export function addDays(iso, n) {
  const d = parseISO(iso)
  d.setDate(d.getDate() + n)
  return toISO(d)
}

/* Cộng tháng, giữ số ngày (tháng thiếu ngày thì lấy ngày cuối tháng) */
export function addMonths(iso, n) {
  const d = parseISO(iso)
  const day = d.getDate()
  const t = new Date(d.getFullYear(), d.getMonth() + n, 1)
  const last = new Date(t.getFullYear(), t.getMonth() + 1, 0).getDate()
  t.setDate(Math.min(day, last))
  return toISO(t)
}

/* Số ngày từ a tới b (b - a) */
export function diffDays(a, b) {
  return Math.round((parseISO(b) - parseISO(a)) / 86400000)
}

export function weekStart(iso) {
  const d = parseISO(iso)
  d.setDate(d.getDate() - d.getDay())
  return toISO(d)
}

export function weekDays(iso) {
  const s = weekStart(iso)
  return Array.from({ length: 7 }, (_, i) => addDays(s, i))
}

/* 6 hàng x 7 ngày, bắt đầu Chủ nhật của tuần chứa ngày 1 */
export function monthGrid(iso) {
  const d = parseISO(iso)
  const s = weekStart(toISO(new Date(d.getFullYear(), d.getMonth(), 1)))
  return Array.from({ length: 42 }, (_, i) => addDays(s, i))
}

export const sameMonth = (a, b) => String(a || '').slice(0, 7) === String(b || '').slice(0, 7)

export function fmtDayMonth(iso) {
  const d = parseISO(iso)
  return pad(d.getDate()) + '/' + pad(d.getMonth() + 1)
}

export const dowShort = iso => DOW_SHORT[parseISO(iso).getDay()] || ''

export function monthTitle(iso) {
  const d = parseISO(iso)
  return { main: 'Tháng ' + (d.getMonth() + 1), year: ' ' + d.getFullYear() }
}

export function hmToMin(hm) {
  const m = /^(\d{1,2}):(\d{2})$/.exec(hm || '')
  return m ? +m[1] * 60 + +m[2] : 0
}

export function minToHM(min) {
  const v = Math.max(0, Math.min(24 * 60, Math.round(min)))
  return pad(Math.floor(v / 60)) + ':' + pad(v % 60)
}

export const minToTop = min => (min - GRID_START * 60) / 60 * DAYCOL_ROW_HEIGHT
export const topToMin = px => Math.round(px / DAYCOL_ROW_HEIGHT * 60) + GRID_START * 60
