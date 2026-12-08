import { EVENT_COLORS } from '../../../data/lichData'

/* Bảng màu avatar lấy từ màu sự kiện (bỏ "Theo lịch" và "Xám"); xám dành cho khách bên ngoài */
export const EXTERNAL_COLOR = (EVENT_COLORS.find(c => c.title === 'Xám') || {}).color || 'var(--text-muted)'
const PALETTE = EVENT_COLORS.map(c => c.color).filter(c => c && c !== EXTERNAL_COLOR)

/* Màu cố định theo mã tài khoản (hoặc tên), cùng người luôn cùng màu */
export function personColor(key) {
  const s = String(key || '')
  let h = 0
  for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) >>> 0
  return PALETTE[h % PALETTE.length]
}

const initials = name => String(name || '?').trim().split(/\s+/).filter(Boolean).map(w => w[0]).slice(0, 2).join('').toUpperCase()

/* Avatar của một người: có person.avatar (đường dẫn ảnh) thì hiện ảnh, không thì hiện chữ viết tắt trên nền màu */
export default function Avatar({ person, className = 'lc-avatar', children, ...rest }) {
  return (
    <span className={className} style={{ background: person.color || personColor(person.userId || person.name) }} {...rest}>
      {person.avatar ? <img className="lc-avatar-img" src={person.avatar} alt={person.name} /> : initials(person.name)}
      {children}
    </span>
  )
}
