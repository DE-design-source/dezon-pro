import { safeUrl_ } from '../../lib/format.js'

/* Trường hồ sơ nhà cung cấp (dữ liệu công ty 'nccInfo'[tên]) dùng chung cho hộp Tạo / Sửa và tab Giới thiệu (phiếu IT #122, #123).
   loai: 'Supplier' | 'Brand' (Loại tài khoản; '' = chưa phân loại). Tệp đính kèm: [{url, name, at}] như catalogue. */
export const LOAI_NCC = [['Supplier', 'Supplier'], ['Brand', 'Thương hiệu']]
export const s_ = v => String(v == null ? '' : v).trim()
export function loaiOf_(h) {
  const v = s_(h && h.loai).toLowerCase()
  if (v === 'brand' || v === 'thương hiệu') return 'Brand'
  if (v === 'supplier' || v === 'nhà cung cấp') return 'Supplier'
  return ''
}
export const loaiLabel_ = v => (LOAI_NCC.find(r => r[0] === v) || [0, ''])[1]
// Trường liên hệ (N21 cấp 4 'lienHe': không thấy, không ghi)
export const LIEN_HE = ['lienHeTen', 'dienThoai', 'email', 'diaChi', 'mapLink']
export const FILE_KEYS = ['catalogue', 'chinhSach', 'baoGia']
export const isHttp_ = u => /^https?:/i.test(s_(u))
export const normUrl_ = u => (!s_(u) ? '' : isHttp_(u) ? s_(u) : 'https://' + s_(u))
export const hrefOf_ = u => safeUrl_(normUrl_(u))
// Link dezon.vn: chỉ nhận trang trên dezon.vn hoặc tên miền con (shop.dezon.vn), như dzSiteLink của máy chủ
export function isDezon_(u) {
  try { return /(^|\.)dezon\.vn$/i.test(new URL(normUrl_(u)).hostname) } catch (e) { return false }
}
export const arr_ = v => (Array.isArray(v) ? v.filter(x => x && s_(x.url || x)) : [])
export const tags_ = v => (Array.isArray(v) ? v.map(s_).filter(Boolean) : [])
