/* Màu sơn của dòng Bóc tách (bảng màu hãng, GET /paint-colors): hàm thuần, không import gì (chạy được bằng node,
   frontend/scripts/check-paint-color.mjs).
   Dòng lưu màu ở line.extra.mau = {ma, ten, hieuUng, hex, r, g, b, c, m, y, k, hang} (hex không có '#', c/m/y/k là phần 0..1).
   Họ màu (Trắng, Đỏ, Cam...) tính ở máy khách từ RGB qua HSL. */

export const MAU_KEYS = ['maMau', 'mau', 'hieuUng', 'tenMau']
export const MAU_K = { maMau: 1, mau: 1, hieuUng: 1, tenMau: 1 }
/* Đề mục "Sơn nước" (ngành son2) và các mục con (gồm mã cũ 3.2.2.1) */
export const MAU_NODE = '3.2.2'
export const mauNode = code => { const c = String(code || ''); return c === MAU_NODE || c.indexOf(MAU_NODE + '.') === 0 }

/* Họ màu theo thứ tự hiện trên dải chip */
export const MAU_HO = [['trang', 'Trắng'], ['do', 'Đỏ'], ['cam', 'Cam'], ['vang', 'Vàng'], ['chanh', 'Vàng chanh'], ['la', 'Xanh lá'],
  ['ngoc', 'Xanh ngọc'], ['duong', 'Xanh dương'], ['tim', 'Tím'], ['xam', 'Xám'], ['be', 'Be / Nâu']]

const n255 = v => { const x = Math.round(Number(v)); return x >= 0 && x <= 255 ? x : 0 }
/* Bảng màu có vài màu thiếu RGB (hex "", r/g/b null): coi là "chưa có mã màu", vẫn chọn được */
const so255 = v => v !== null && v !== undefined && v !== '' && Number.isFinite(Number(v)) && Number(v) >= 0 && Number(v) <= 255
export const coRgb = m => !!m && so255(m.r) && so255(m.g) && so255(m.b)
/* RGB 0..255 -> {h: 0..360, s, l, c: 0..1} (c = độ đậm màu = max - min) */
export function hsl(r, g, b) {
  const R = n255(r) / 255, G = n255(g) / 255, B = n255(b) / 255
  const mx = Math.max(R, G, B), mn = Math.min(R, G, B), c = mx - mn, l = (mx + mn) / 2
  let h = 0
  if (c > 0) {
    if (mx === R) h = ((G - B) / c) % 6
    else if (mx === G) h = (B - R) / c + 2
    else h = (R - G) / c + 4
    h *= 60
    if (h < 0) h += 360
  }
  const s = c === 0 ? 0 : c / (1 - Math.abs(2 * l - 1))
  return { h, s, l, c }
}

/* Họ màu của 1 màu: ít sắc + sáng = Trắng, ít sắc = Xám, gam nóng nhạt / tối = Be / Nâu, còn lại theo vùng sắc độ.
   Thiếu RGB -> '' (không thuộc họ nào, chỉ hiện ở "Tất cả") */
export function mauHo(r, g, b) {
  if (!coRgb({ r, g, b })) return ''
  const { h, l, c } = hsl(r, g, b)
  if (c < 0.07) return l >= 0.85 ? 'trang' : 'xam'
  if (l >= 0.9 && c < 0.16) return 'trang'
  if (l < 0.2 && c < 0.15) return 'xam'
  if (h >= 10 && h < 65 && (c < 0.22 || (l < 0.38 && c < 0.45))) return 'be'
  if (h >= 330 || h < 12) return 'do'
  if (h < 40) return 'cam'
  if (h < 56) return 'vang'
  if (h < 80) return 'chanh'
  if (h < 160) return 'la'
  if (h < 195) return 'ngoc'
  if (h < 255) return 'duong'
  return 'tim'
}

const h2 = v => n255(v).toString(16).padStart(2, '0')
/* Mã HEX 6 ký tự viết hoa, không '#'; sai định dạng thì dựng lại từ RGB; thiếu cả hai -> '' (màu chưa có mã) */
export function hexOf(m) {
  const x = String((m && m.hex) || '').replace(/^#/, '').trim()
  if (/^[0-9a-fA-F]{6}$/.test(x)) return x.toUpperCase()
  return coRgb(m) ? (h2(m.r) + h2(m.g) + h2(m.b)).toUpperCase() : ''
}
/* Nền ô màu (style nội tuyến); màu chưa có mã -> null (ô gạch chéo) */
export const swatchBg = m => { const h = hexOf(m); return h ? '#' + h : null }
const pct = v => { if (v === null || v === undefined || v === '') return '?'; const x = Number(v); return Number.isFinite(x) ? Math.round((x <= 1 ? x * 100 : x)) : '?' }

/* Chú thích khi rê chuột lên ô Màu: "CMYK 0 · 3 · 11 · 5 · RGB 242, 236, 222 · HEX #F2ECDE" */
export function mauTip(m) {
  if (!m) return ''
  const head = [m.ma, m.ten].filter(Boolean).join(' · ')
  const hex = hexOf(m)
  const so = !hex && !coRgb(m) ? 'Chưa có mã màu (CMYK · RGB · HEX) trong bảng màu hãng'
    : 'CMYK ' + [m.c, m.m, m.y, m.k].map(pct).join(' · ') + ' · RGB ' + (coRgb(m) ? [m.r, m.g, m.b].map(n255).join(', ') : '?') + ' · HEX ' + (hex ? '#' + hex : '?')
  return head ? head + '\n' + so : so
}

const num = v => (v === null || v === undefined || v === '' || !Number.isFinite(Number(v)) ? null : Number(v))
/* Màu của bảng màu hãng -> giá trị lưu ở extra.mau (số thiếu giữ null) */
export function mauFromColor(x, hang) {
  return { ma: String(x.code || ''), ten: String(x.name || ''), hieuUng: String(x.effect || ''), hex: hexOf(x),
    r: so255(x.r) ? n255(x.r) : null, g: so255(x.g) ? n255(x.g) : null, b: so255(x.b) ? n255(x.b) : null,
    c: num(x.c), m: num(x.m), y: num(x.y), k: num(x.k),
    hang: String(hang || '') }
}

/* Màu đang lưu của dòng; chưa chọn -> null */
export function lineMau(l) {
  const m = l && l.extra && l.extra.mau
  return m && typeof m === 'object' && (m.ma || m.hex) ? m : null
}
/* Chữ của 4 cột màu (ô, tìm, lọc, sao chép, xuất Excel); cột Màu ra mã HEX */
export function mauText(l, k) {
  const m = lineMau(l)
  if (!m) return ''
  if (k === 'maMau') return String(m.ma || '')
  if (k === 'mau') { const h = hexOf(m); return h ? '#' + h : '' }
  if (k === 'hieuUng') return String(m.hieuUng || '')
  if (k === 'tenMau') return String(m.ten || '')
  return ''
}
