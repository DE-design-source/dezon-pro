/* Dữ liệu mẫu & tiện ích cho trang QS — Bóc tách & Báo giá (qs.html) */

export const QS_TABS = [
  { key: 'overview', label: 'Bảng điều khiển', icon: 'grid' },
  { key: 'breakdown', label: 'Bóc tách', icon: 'layers' },
  { key: 'cost', label: 'Chi phí', icon: 'banknote' },
  { key: 'quote', label: 'Xuất báo giá', icon: 'fileText' },
  { key: 'po', label: 'Mua hàng', icon: 'cart' },
  { key: 'projects', label: 'Dự án', icon: 'scan' },
  { key: 'nhansu', label: 'Cơ cấu phòng ban', icon: 'users' },
]

/* status: doing | draft | done */
export const QS_STATUS = {
  doing: { label: 'Đang bóc', bg: 'var(--finance-tint)', color: 'var(--finance)', bar: 'var(--qs)' },
  draft: { label: 'Bản nháp', bg: 'var(--surface-alt)', color: 'var(--text-muted)', bar: 'var(--text-muted)' },
  done: { label: 'Hoàn tất', bg: 'var(--success-tint)', color: 'var(--success)', bar: 'var(--success)' },
}

export const RECENT_PROJECTS = [
  { name: 'Căn hộ mẫu tầng 1', meta: 'BQL Riverside · 21/09', pct: 65, status: 'doing' },
  { name: 'Nhà mẫu Villa Số 3', meta: 'Anh Quang Huy · 18/09', pct: 40, status: 'doing' },
  { name: 'Căn hộ A1-05 (khách lẻ)', meta: 'Chị Minh Thư · 15/09', pct: 20, status: 'draft' },
  { name: 'Sảnh & hành lang chung', meta: 'BQL Riverside · 08/09', pct: 100, status: 'done' },
]

export const TOP_BRANDS = [
  { name: 'Rạng Đông', value: '1.98tr', pct: 70 },
  { name: 'Hồng Phúc', value: '4.80tr', pct: 95 },
  { name: 'MPE', value: '2.67tr', pct: 55 },
  { name: 'Philips', value: '1.92tr', pct: 40 },
  { name: 'Điện Quang', value: '0.57tr', pct: 15 },
]

export const QS_PROJECTS = [
  { code: 'QS-01', name: 'Căn hộ mẫu tầng 1', client: 'BQL Riverside', phone: '0909 123 456', address: 'Riverside GĐ2, Tòa A', date: '21/09', pct: 65, status: 'doing', goto: 'breakdown' },
  { code: 'QS-02', name: 'Căn hộ A1-05 (khách lẻ)', client: 'Chị Minh Thư', phone: '0912 887 234', address: 'Riverside GĐ2, A1-05', date: '15/09', pct: 20, status: 'draft' },
  { code: 'QS-03', name: 'Sảnh & hành lang chung', client: 'BQL Riverside', phone: '0909 123 456', address: 'Riverside GĐ2, khu chung', date: '08/09', pct: 100, status: 'done' },
  { code: 'QS-04', name: 'Nhà mẫu Villa Số 3', client: 'Anh Quang Huy', phone: '0938 456 789', address: 'Riverside GĐ2, Villa 3', date: '18/09', pct: 40, status: 'doing' },
]

/* ---------- Bóc tách chi phí ---------- */
export const ROOM_NAV = [
  { name: 'Phòng khách', total: '6.34tr' },
  { name: 'Phòng bếp', total: '2.49tr' },
  { name: 'Phòng ngủ master', total: '3.37tr' },
  { name: 'WC master', total: '0.66tr' },
  { name: 'Hành lang & cầu thang', total: '1.90tr' },
]
export const ROOM_BREAKDOWN = [
  { room: 'Phòng khách', total: '6.340.000 đ', highlight: true, items: [
    { name: 'Đèn chùm phòng khách', brand: 'Hồng Phúc', qty: '1', price: '4.800.000', amount: '4.800.000' },
    { name: 'Đèn âm trần Downlight 9W', brand: 'Rạng Đông', qty: '8', price: '145.000', amount: '1.160.000' },
    { name: 'Đèn hắt tủ LED thanh (m)', brand: 'Rạng Đông', qty: '4', price: '95.000', amount: '380.000' },
  ] },
  { room: 'Phòng bếp', total: '2.490.000 đ', items: [
    { name: 'Đèn LED âm trần Spotlight 12W', brand: 'Philips', qty: '6', price: '320.000', amount: '1.920.000' },
    { name: 'Đèn ốp trần nổi tròn 24W', brand: 'Điện Quang', qty: '2', price: '285.000', amount: '570.000' },
  ] },
  { room: 'Phòng ngủ master', total: '3.370.000 đ', items: [
    { name: 'Đèn thả bàn ăn Pendant', brand: 'MPE', qty: '2', price: '1.250.000', amount: '2.500.000' },
    { name: 'Đèn âm trần Downlight 9W', brand: 'Rạng Đông', qty: '6', price: '145.000', amount: '870.000' },
  ] },
]

const QS_COLORS = ['#6D4FC2', '#2F5DA8', '#0E8A82', '#B7791F', '#C0392B', '#1E8E5A']
export function qsColor(s) {
  let h = 0
  for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) % QS_COLORS.length
  return QS_COLORS[Math.abs(h)]
}

/* ---------- Xuất báo giá ---------- */
export const QUOTE_SECTIONS = [
  { title: 'Sảnh chính', items: [
    { name: 'Đèn chùm phòng khách', qty: '2', price: '4.800.000', amount: '9.600.000' },
    { name: 'Đèn âm trần Downlight 9W', qty: '20', price: '145.000', amount: '2.900.000' },
  ] },
  { title: 'Hành lang tầng 1–5', items: [
    { name: 'Đèn cầu thang âm tường', qty: '40', price: '165.000', amount: '6.600.000' },
  ] },
]

/* ---------- Mua hàng ---------- */
export const PO_STATUS = {
  pending: { label: 'Chưa đặt', bg: 'var(--surface-alt)', color: 'var(--text-muted)' },
  ordered: { label: 'Đã đặt', bg: 'var(--primary-tint)', color: 'var(--primary)' },
  received: { label: 'Đã nhận', bg: 'var(--success-tint)', color: 'var(--success)' },
}
export const PURCHASE_ORDERS = [
  { code: 'PO-001', supplier: 'Rạng Đông', items: '3', total: '1.975.000', date: '25/09', status: 'pending' },
  { code: 'PO-002', supplier: 'MPE', items: '2', total: '2.665.000', date: '27/09', status: 'ordered' },
  { code: 'PO-003', supplier: 'Philips', items: '1', total: '1.920.000', date: '18/09', status: 'received' },
  { code: 'PO-004', supplier: 'Hồng Phúc', items: '1', total: '4.800.000', date: '02/10', status: 'pending' },
  { code: 'PO-005', supplier: 'Điện Quang', items: '1', total: '570.000', date: '24/09', status: 'ordered' },
]
