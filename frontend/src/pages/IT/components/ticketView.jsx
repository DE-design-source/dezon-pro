/* Hàm thuần + mảnh giao diện nhỏ dùng chung cho bảng / danh sách / hộp chi tiết yêu cầu IT */
import { TICKET_GROUPS, TICKET_CATEGORIES, IT_STAGES, isOpenTicket } from '../../../data/itData'

export const CATEGORY = Object.fromEntries(TICKET_CATEGORIES)
export const GROUP = Object.fromEntries(TICKET_GROUPS.map(([key, label, color]) => [key, { label, color }]))
export const norm = t => t.normalize('NFD').replace(/[̀-ͯ]/g, '').replace(/đ/gi, 'd').toLowerCase()
export const initials = n => String(n || '').trim().split(/\s+/).slice(-2).map(w => w[0]).join('').toUpperCase()
const AV_COLORS = ['#2E7DD6', '#0E9F9A', '#8B3FD9', '#D9822B', '#C2185B', '#1E8E5A']
export const avColor = n => AV_COLORS[[...String(n)].reduce((s, c) => s + c.charCodeAt(0), 0) % AV_COLORS.length]

export const Svg = ({ size = 14, sw = 2, children }) => <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={sw} strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">{children}</svg>

/* Chồng ảnh đại diện (tối đa 3 + "+n") */
export function Avatars({ names, title, max = 3 }) {
  return (
    <span className="it-avs" title={title}>
      {names.slice(0, max).map(p => <i key={p} className="it-av" style={{ background: avColor(p) }}>{initials(p)}</i>)}
      {names.length > max && <i className="it-av more">+{names.length - max}</i>}
    </span>
  )
}

/* Mới nhất trước */
export const sortTickets = list => [...list].sort((a, b) => String(b.createdAt || '').localeCompare(String(a.createdAt || '')) || b.id - a.id)
/* Tìm theo mã, nội dung, người yêu cầu, người tạo (bỏ dấu) */
export function searchTickets(list, q) {
  const term = norm(String(q || '').trim())
  return term ? list.filter(t => norm(`#${t.id} ${t.issue || ''} ${t.requester || ''} ${t.requesterUsername || ''} ${t.createdByName || ''} ${t.createdByUsername || ''} ${t.createdByDepartment || ''} ${t.desc || ''}`).includes(term)) : list
}

/* Tên người tạo để hiển thị + tooltip đầy đủ (tên · username · phòng ban) */
export const creatorNameOf = t => t.createdByName || t.createdByUsername || ''
export const creatorTitleOf = t => {
  const name = t.createdByName || t.createdByUsername || 'Không rõ'
  const extra = [t.createdByUsername && t.createdByUsername !== name ? t.createdByUsername : '', t.createdByDepartment].filter(Boolean).join(' · ')
  return `Người tạo: ${name}${extra ? ' (' + extra + ')' : ''}`
}
/* Người tạo khác người yêu cầu (cần hiện thêm "Tạo bởi ..." ở danh sách / thẻ) */
export const creatorDiff = t => {
  const c = creatorNameOf(t)
  const r = String(t.requester || '').trim()
  return !!c && c.trim().toLowerCase() !== r.toLowerCase() ? c : ''
}
/* Người phụ trách: vai trò "thực thi", không có thì người được giao */
export const ownersOf = t => t.roles?.find(r => /thực thi/i.test(r.label))?.people || [t.assignee].filter(Boolean)

/* Công việc xong / tổng (không tính việc đã hủy) */
export function taskCount(t) {
  const k = Object.fromEntries((t.stages || IT_STAGES).map(s => [s.key, s]))
  const live = (t.tasks || []).filter(x => !k[x.stage]?.closed)
  return { done: live.filter(x => k[x.stage]?.done).length, total: live.length }
}

/* deadline dd/mm/yyyy -> Date (0 giờ), sai định dạng -> null */
export function deadlineDate(v) {
  const m = /^(\d{1,2})\/(\d{1,2})\/(\d{4})$/.exec(String(v || '').trim())
  return m ? new Date(+m[3], +m[2] - 1, +m[1]) : null
}
const today0 = () => { const d = new Date(); d.setHours(0, 0, 0, 0); return d }
/* Đang mở mà đã qua deadline */
export const isLateTicket = t => { const d = deadlineDate(t.deadline); return !!d && d < today0() && isOpenTicket(t) }
/* Xong từ thứ Hai tuần này (lấy lần cập nhật cuối làm lúc xong: máy chủ không lưu riêng ngày xong) */
export function doneThisWeek(t) {
  if (t.status !== 'hoanthanh') return false
  const w = today0(); w.setDate(w.getDate() - ((w.getDay() + 6) % 7))
  return new Date(t.updatedAt || t.createdAt).getTime() >= w.getTime()
}

/* Tài khoản có trong vai trò "thực thi" (hoặc mọi vai trò nếu không có vai trò thực thi) */
export function isMine(t, username) {
  if (!username) return false
  const rs = t.roles || []
  const ex = rs.filter(r => /thực thi/i.test(r.label))
  return (ex.length ? ex : rs).some(r => (r.peopleUsers || []).some(p => p.username === username))
}
export const unassigned = t => !ownersOf(t).length

/* "vừa xong" / "15 phút" / "3 giờ" / "2 ngày" trước */
export function ageText(iso) {
  const ms = Date.now() - new Date(iso).getTime()
  if (!(ms >= 0)) return ''
  const m = Math.floor(ms / 60000)
  return m < 1 ? 'vừa xong' : m < 60 ? m + ' phút trước' : m < 1440 ? Math.floor(m / 60) + ' giờ trước' : Math.floor(m / 1440) + ' ngày trước'
}
/* Hạn xử lý của yêu cầu đang mở: {text, cls: 'late' | 'soon' | ''} ; không có hạn / đã xong -> null */
export function dueInfo(t) {
  const d = deadlineDate(t.deadline)
  if (!d || !isOpenTicket(t)) return null
  const n = Math.round((d - today0()) / 864e5)
  if (n < 0) return { text: `Quá hạn ${-n} ngày`, cls: 'late' }
  if (n === 0) return { text: 'Hạn hôm nay', cls: 'soon' }
  if (n <= 2) return { text: `Còn ${n} ngày`, cls: 'soon' }
  return { text: 'Hạn ' + t.deadline.slice(0, 5), cls: '' }
}
