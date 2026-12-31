/* Định dạng số dùng chung trong tab Hiệu suất */
export const dec = v => (v == null ? '—' : v.toLocaleString('vi-VN', { maximumFractionDigits: 1 }))
