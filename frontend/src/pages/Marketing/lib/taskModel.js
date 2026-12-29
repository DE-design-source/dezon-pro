/* Việc Marketing đọc từ máy chủ (GET /marketing/tasks): lọc, sắp xếp, nhóm cho tab Nhiệm vụ.
   Việc: {id, title, page, type, status, deadline, publishDate, publishTime, assignees: [{id, username, name}], contentBy, ...} */
import { FLEX, PAL, ST, addD, dm, monday, parseDate, todayDate, ymd } from './mktEngine'

export const bd = v => String(v || '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/đ/gi, 'd').toLowerCase()
/* Người không có tài khoản (cộng tác viên): mã 's:…' */
export const isGuest = p => String(p.id || '').startsWith('s:')
const keyOf = p => p.id || 'x:' + p.name
const FINISHED = ['approved', 'posted']

/* Người {id, username, name} -> dạng Avatar cần {id, name, ab, c} */
export function avatarOf(p) {
  const w = String(p.name || '').trim().split(/\s+/).filter(Boolean)
  const ab = w.length > 1 ? w[w.length - 2][0] + w[w.length - 1][0] : (w[0] || '?').slice(0, 2)
  const sum = [...keyOf(p)].reduce((a, ch) => (a * 31 + ch.charCodeAt(0)) % 9973, 0)
  return { id: keyOf(p), name: p.name, ab: ab.toUpperCase(), c: PAL[sum % PAL.length] }
}

/* Người làm + người viết content, mỗi người 1 lần */
export function peopleOf(t) {
  const out = []
  ;[...t.assignees, t.contentBy].forEach(p => {
    if (p && !out.some(x => x.id === keyOf(p))) out.push(avatarOf(p))
  })
  return out
}

/* Thời lượng: "38 giây" (chưa đủ 1 phút), "45 phút", "2g05" */
export const dur = ms => {
  if (ms >= 1000 && ms < 6e4) return `${Math.floor(ms / 1000)} giây`
  const m = Math.floor(ms / 6e4)
  return m < 60 ? `${m} phút` : `${Math.floor(m / 60)}g${m % 60 ? String(m % 60).padStart(2, '0') : ''}`
}
/* Đồng hồ đang chạy: "00:38", "45:07", "2:05:09" */
export const clock = ms => {
  const s = Math.floor(ms / 1000)
  const h = Math.floor(s / 3600)
  const two = n => String(n).padStart(2, '0')
  return `${h ? h + ':' : ''}${two(Math.floor(s / 60) % 60)}:${two(s % 60)}`
}
export const fsz = b => (!b ? '' : b >= 1e6 ? (b / 1e6).toLocaleString('vi-VN', { maximumFractionDigits: 1 }) + ' MB' : Math.max(1, Math.round(b / 1e3)) + ' KB')
/* Mục của bản nộp hiện kiểu gì: link, ảnh, video, file khác */
export const itemKind = x => (x.kind === 'link' ? 'link' : /\.(png|jpe?g|webp|gif)$/i.test(x.name) ? 'img' : /\.(mp4|mov|m4v)$/i.test(x.name) ? 'video' : 'file')

export const isMine = (t, username) => !!username && [...t.assignees, t.contentBy].some(p => p && String(p.username).toLowerCase() === username)

/* Số sao của bản nộp mới nhất, 0 = bản đó chưa được duyệt (hoặc chưa tải / chưa có bản nào) */
export const starsOf = detail => (detail && detail.submissions.length && detail.submissions[detail.submissions.length - 1].review?.stars) || 0

/* Tách nội dung trao đổi thành [{text, at}]: at = đoạn @tên máy chủ báo đã gọi trúng (labels), đứng riêng thành từ (như matchName ở máy chủ) */
export function splitMentions(text, labels) {
  const word = /[\p{L}\p{N}_]/u
  const ended = i => !word.test(text[i] || ' ') && !(/[.-]/.test(text[i] || ' ') && word.test(text[i + 1] || ' '))
  const byLen = [...labels].sort((a, b) => b.length - a.length)
  const out = []
  let from = 0
  for (let i = text.indexOf('@'); i >= 0; i = text.indexOf('@', i + 1)) {
    if (i && word.test(text[i - 1])) continue
    const hit = byLen.find(l => text.startsWith(l, i) && ended(i + l.length))
    if (!hit) continue
    if (i > from) out.push({ text: text.slice(from, i), at: false })
    out.push({ text: hit, at: true })
    from = i + hit.length
    i = from - 1
  }
  if (from < text.length) out.push({ text: text.slice(from), at: false })
  return out
}

/* Giờ làm của việc: {ms: mọi người, open: có người đang chạy, any: đã từng bấm giờ, myMs, myLastAt} tính tới lúc này.
   Danh sách có sẵn work; việc vừa đổi (chi tiết) thì cộng từ sessions. */
export function workOf(t, username) {
  const now = Date.now()
  const ms = s => Math.max(0, (s.endedAt ? new Date(s.endedAt) : now) - new Date(s.startedAt))
  if (t.sessions) {
    const mine = t.sessions.filter(s => !!username && String(s.user.username).toLowerCase() === username)
    const ends = mine.map(s => s.endedAt).filter(Boolean).sort()
    return {
      ms: t.sessions.reduce((a, s) => a + ms(s), 0), open: t.sessions.some(s => !s.endedAt), any: t.sessions.length > 0,
      myMs: mine.reduce((a, s) => a + ms(s), 0), myLastAt: ends[ends.length - 1] || null,
    }
  }
  const w = t.work || { doneMs: 0, openAt: [], myMs: 0, myLastAt: null }
  return {
    ms: w.openAt.reduce((a, x) => a + ms({ startedAt: x }), w.doneMs), open: w.openAt.length > 0, any: w.openAt.length > 0 || w.doneMs > 0,
    myMs: w.myMs + (t.runningAt ? ms({ startedAt: t.runningAt }) : 0), myLastAt: w.myLastAt,
  }
}
/* Đang bấm giờ được (người của việc, việc chưa gửi duyệt) */
export const canTime = (t, username) => isMine(t, username) && ['todo', 'doing', 'fix'].includes(t.status)
/* Việc tôi đã bấm giờ rồi tạm dừng, mới dừng trước */
export const pausedOf = (tasks, username, runningId) => tasks
  .filter(t => t.id !== runningId && ['doing', 'fix'].includes(t.status) && isMine(t, username) && workOf(t, username).myLastAt)
  .sort((a, b) => new Date(workOf(b, username).myLastAt) - new Date(workOf(a, username).myLastAt))

/* Đổi trạng thái được không: approve = tài khoản quản trị (canApprove ở máy chủ) thì mọi trạng thái; người của việc / người giao việc chỉ
   qua lại tới Chờ duyệt, việc đã duyệt thì không. Khớp SetTaskStatus ở máy chủ. */
const STAFF_TO = ['todo', 'doing', 'review']
/* Buổi quay: Sắp quay, Đang quay, Chờ duyệt (nộp video), Cần sửa, Đã quay xong; nhân viên tới Chờ duyệt bằng nộp video, Head đổi được mọi bước
   trừ Đã đăng; Đã hủy đổi bằng nút Hủy / Khôi phục lịch quay */
export const isShoot = t => t.type === 'quay'
/* Người hợp với page (p.team từ /marketing/members): cùng team với page, team ALL (Head, media làm cho mọi team), hoặc chưa có team ở Nhân sự.
   Page chọn linh hoạt (FLEX) hoặc chưa biết page thì hợp với mọi người */
export const fitsPage = (p, page) => !page || FLEX.includes(page.id) || !p.team || p.team === 'ALL' || p.team === page.team
const SHOOT_TO = ['todo', 'doing']
const SHOOT_HEAD = [...SHOOT_TO, 'review', 'fix', 'approved']
export const canMove = (t, username, { create, approve }) => (isShoot(t) && t.status === 'cancel' ? false
  : approve || ((create || isMine(t, username)) && [...STAFF_TO, 'fix'].includes(t.status)))
export const canMoveTo = (t, next, username, can) => next !== 'cancel' && canMove(t, username, can)
  && (isShoot(t) ? (can.approve ? SHOOT_HEAD : SHOOT_TO).includes(next) : can.approve || STAFF_TO.includes(next))
/* Các bước và tên bước của buổi quay (khớp shootStatus ở máy chủ) */
export const SHOOT_FLOW = ['todo', 'doing', 'review', 'approved']
export const SHOOT_ST = { todo: 'Sắp quay', doing: 'Đang quay', review: 'Chờ duyệt', fix: 'Cần sửa', approved: 'Đã quay xong', cancel: 'Đã hủy' }
export const ONLY_ADMIN = 'Chỉ tài khoản quản trị được duyệt. Bạn chuyển được tới Chờ duyệt'

/* Trễ hạn: qua deadline mà chưa gửi duyệt */
export const isLate = t => ['todo', 'doing', 'fix'].includes(t.status) && t.deadline < ymd(todayDate())

/* Các danh sách của tab: [khoá, nhãn, điều kiện]. username (chữ thường) = người đang xem; approve = được duyệt: thêm Chờ tôi duyệt */
export function taskLists(username, approve, pages) {
  const team = Object.fromEntries(pages.map(p => [p.id, p.team]))
  return [
    ['mine', 'Việc của tôi', t => isMine(t, username) && t.status !== 'posted'],
    ...(approve ? [['review', 'Chờ tôi duyệt', t => t.status === 'review']] : []),
    ['BRANDS', 'Team BRANDS', t => team[t.page] === 'BRANDS'],
    ['THAU', 'Team THẦU', t => team[t.page] === 'THAU'],
    ['done', 'Đã hoàn thành', t => FINISHED.includes(t.status)],
  ]
}

/* Lọc theo page + tên (bỏ dấu), deadline mới trước, cùng ngày thì việc tạo sau đứng trước */
export function filterTasks(tasks, { page, q }) {
  const s = bd(q).trim()
  return tasks.filter(t => (!page || t.page === page) && (!s || bd(t.title).includes(s)))
    .sort((a, b) => (a.deadline === b.deadline ? b.id - a.id : a.deadline < b.deadline ? 1 : -1))
}

/* Nhóm cho kiểu Danh sách: 'week' (tuần này, các tuần sau, rồi các tuần trước), 'page', 'st' -> [[nhãn, việc]] */
export function groupTasks(tasks, by, pageName) {
  const m0 = monday(todayDate())
  const groups = new Map()
  tasks.forEach(t => {
    let label, rank = 0
    if (by === 'page') label = pageName(t.page)
    else if (by === 'st') { label = ST[t.status] || t.status; rank = Object.keys(ST).indexOf(t.status) }
    else {
      const m = monday(parseDate(t.deadline))
      const w = Math.round((m - m0) / 6048e5)
      label = `Tuần ${dm(m)} – ${dm(addD(m, 5))}${w === 0 ? ' · tuần này' : w === 1 ? ' · tuần sau' : w === -1 ? ' · tuần trước' : ''}`
      rank = w >= 0 ? w : 1e6 - w
      // khoá gồm cả năm: hai tuần cùng ngày / tháng của hai năm không gộp chung
      if (m.getFullYear() !== m0.getFullYear()) label += ` · ${m.getFullYear()}`
    }
    if (!groups.has(label)) groups.set(label, { rank, list: [] })
    groups.get(label).list.push(t)
  })
  const out = [...groups]
  if (by !== 'page') out.sort((a, b) => a[1].rank - b[1].rank)
  return out.map(([label, g]) => [label, g.list])
}
