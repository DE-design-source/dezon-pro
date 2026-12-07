/* Hàm thuần dùng chung cho danh sách / bảng yêu cầu IT (TicketList, TicketBoard) */
import { TICKET_GROUPS, TICKET_CATEGORIES, IT_STAGES } from '../../../data/itData'

export const CATEGORY = Object.fromEntries(TICKET_CATEGORIES)
export const GROUP = Object.fromEntries(TICKET_GROUPS.map(([key, label, color]) => [key, { label, color }]))
// createdAt / updatedAt: thời điểm ISO của máy chủ
export const fmtDay = v => { const d = new Date(v); return isNaN(d) ? '' : d.toLocaleDateString('vi-VN', { day: '2-digit', month: '2-digit', year: 'numeric' }) }
export const norm = t => t.normalize('NFD').replace(/[̀-ͯ]/g, '').replace(/đ/gi, 'd').toLowerCase()
export const initials = n => String(n || '').trim().split(/\s+/).slice(-2).map(w => w[0]).join('').toUpperCase()
const AV_COLORS = ['#2E7DD6', '#0E9F9A', '#8B3FD9', '#D9822B', '#C2185B', '#1E8E5A']
export const avColor = n => AV_COLORS[[...String(n)].reduce((s, c) => s + c.charCodeAt(0), 0) % AV_COLORS.length]

/* Mới nhất trước */
export const sortTickets = list => [...list].sort((a, b) => String(b.createdAt || '').localeCompare(String(a.createdAt || '')) || b.id - a.id)
/* Tìm theo mã, nội dung, người yêu cầu (bỏ dấu) */
export function searchTickets(list, q) {
  const term = norm(String(q || '').trim())
  return term ? list.filter(t => norm(`#${t.id} ${t.issue || ''} ${t.requester || ''}`).includes(term)) : list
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
