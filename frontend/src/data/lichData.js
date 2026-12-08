/* Hằng số trang Lịch (lưới giờ, màu lịch, phòng họp). Sự kiện và người lấy từ máy chủ (pages/Lich/api.js) */

/* Màu theo từng lịch: [màu chính, màu nền nhạt] (giống CAL_COLOR_VARS) */
export const CAL_COLOR_VARS = {
  me: ['var(--primary)', 'var(--primary-tint)'],
  qs: ['var(--qs)', 'var(--qs-tint)'],
  finance: ['var(--finance)', 'var(--finance-tint)'],
  project: ['var(--attendance)', 'var(--attendance-tint)'],
  hr: ['var(--success)', 'var(--success-tint)'],
  /* lịch hẹn Kinh doanh (đọc từ trang Kinh doanh): cam đỏ, khác các lịch nội bộ */
  sales: ['color-mix(in srgb, var(--finance) 45%, var(--danger))', 'color-mix(in srgb, var(--finance-tint) 50%, var(--danger-tint))'],
}

export const DAYCOL_ROW_HEIGHT = 40 // px mỗi giờ
export const GRID_START = 0 // lưới đủ 24 giờ: 0:00 - 24:00
export const GRID_HEIGHT = 24 * DAYCOL_ROW_HEIGHT

/* Người đang đăng nhập (chủ sự kiện). avatar = đường dẫn ảnh, để trống thì hiện chữ viết tắt */
export const CURRENT_USER = { name: 'Chu Quang Thành', color: 'var(--primary)', avatar: '' }

export const CAL_DOW = ['Chủ nhật', 'Thứ Hai', 'Thứ Ba', 'Thứ Tư', 'Thứ Năm', 'Thứ Sáu', 'Thứ Bảy']

/* Nhãn giờ ở cột bên trái lưới tuần/ngày: [top px, nhãn] */
export const HOUR_LABELS = Array.from({ length: 24 - GRID_START }, (_, i) => {
  const h = GRID_START + i
  return [i * DAYCOL_ROW_HEIGHT - 6, (h % 12 || 12) + (h < 12 ? ' SA' : ' CH')]
})

/* Màu sự kiện trong modal tạo sự kiện ('' = theo lịch) */
export const EVENT_COLORS = [
  { color: '', dot: 'var(--primary)', title: 'Theo lịch' },
  { color: '#C0392B', title: 'Đỏ' },
  { color: '#B7791F', title: 'Cam' },
  { color: '#D4AC0D', title: 'Vàng' },
  { color: '#1E8E5A', title: 'Xanh lá' },
  { color: '#0E8A82', title: 'Ngọc lam' },
  { color: '#2F5DA8', title: 'Xanh dương' },
  { color: '#6D4FC2', title: 'Tím' },
  { color: '#8892A6', title: 'Xám' },
]

export const CAL_OPTIONS = [
  ['me', 'Lịch của tôi'], ['qs', 'Lịch QS'], ['finance', 'Lịch Tài chính'], ['project', 'Lịch Dự án'], ['hr', 'Lịch nhân sự'],
]

/* ---- Hàm tiện ích (giống script trong lich.html) ---- */
export function decHourToLabel(h) {
  const hh = Math.floor(h)
  const mm = Math.round((h - hh) * 60)
  return (hh < 10 ? '0' : '') + hh + ':' + (mm < 10 ? '0' : '') + mm
}

export function timeToDecimalHour(str) {
  const parts = str.split(':')
  return parseInt(parts[0], 10) + parseInt(parts[1], 10) / 60
}

export function randCode() {
  return Math.random().toString(36).slice(2, 5) + '-' + Math.random().toString(36).slice(2, 6) + '-' + Math.random().toString(36).slice(2, 5)
}
