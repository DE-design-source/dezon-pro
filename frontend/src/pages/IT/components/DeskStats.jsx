import { TICKET_GROUPS, TICKET_CATEGORIES, categoryOf, isOpenTicket } from '../../../data/itData'

const pct = (a, b) => (b ? Math.round((a / b) * 1000) / 10 : 0)
const fmtPct = n => n.toLocaleString('vi-VN') + '%'
/* Thứ Hai 00:00 cách tuần này n tuần */
const weekStart = n => { const d = new Date(); d.setHours(0, 0, 0, 0); d.setDate(d.getDate() - ((d.getDay() + 6) % 7) - 7 * n); return d.getTime() }
/* Xong trong [from, to): lấy lần cập nhật cuối làm lúc xong (máy chủ không lưu riêng ngày xong) */
const doneIn = (list, from, to) => list.filter(t => {
  if (t.status !== 'hoanthanh') return false
  const at = new Date(t.updatedAt || t.createdAt).getTime()
  return at >= from && at < to
}).length

/* Băng navy đầu bàn xử lý IT (bảng điều khiển): số liệu tổng, bấm ô số để mở hàng đợi tương ứng */
export default function DeskStats({ tickets, counts, queue, onQueue, canManage }) {
  const total = tickets.length
  const open = tickets.filter(isOpenTicket).length
  const w0 = weekStart(0)
  const doneWeek = doneIn(tickets, w0, Infinity)
  const diff = doneWeek - doneIn(tickets, weekStart(1), w0)
  const high = tickets.filter(t => isOpenTicket(t) && t.priority === 'high').length
  const byStatus = TICKET_GROUPS.map(([k, l, c]) => ({ k, l, c, n: tickets.filter(t => t.status === k).length })).filter(x => x.n)
  const cats = TICKET_CATEGORIES.map(([k, l]) => ({ l, n: tickets.filter(t => categoryOf(t) === k).length })).filter(x => x.n).sort((a, b) => b.n - a.n)
  const cell = (k, label, n, sub, warn) => (
    <button key={k} type="button" className={`it-ds-c${queue === k ? ' on' : ''}${warn && n ? ' warn' : ''}`} aria-pressed={queue === k} onClick={() => onQueue(k)}>
      <span className="it-ds-l">{label}</span>
      <b>{n}</b>
      {sub && <small>{sub}</small>}
    </button>
  )

  return (
    <div className="it-ds" aria-label="Số liệu yêu cầu IT">
      {cell('open', 'Đang mở', open, `/ ${total} yêu cầu`)}
      {cell('st:hoanthanh', 'Xong tuần này', doneWeek, diff === 0 ? 'bằng tuần trước' : `${diff > 0 ? '+' : ''}${diff} so với tuần trước`)}
      {cell('urgent', 'Khẩn cấp', counts.urgent, high ? `+${high} quan trọng` : '', true)}
      {cell('late', 'Quá hạn', counts.late, '', true)}
      {canManage && cell('unread', 'Chưa tiếp nhận', counts.unread)}
      <div className="it-ds-split">
        <span className="it-ds-l">Phân bổ theo trạng thái</span>
        <div className="it-ds-bar">{byStatus.map(s => <i key={s.k} title={`${s.l}: ${s.n}`} style={{ width: pct(s.n, total) + '%', background: s.c }} />)}</div>
        <small>Đang mở {fmtPct(pct(open, total))} · <em>Đã xong {fmtPct(pct(counts['st:hoanthanh'], total))}</em></small>
      </div>
      <div className="it-ds-cats">
        <span className="it-ds-l">Theo hạng mục</span>
        <div>{cats.length ? cats.slice(0, 3).map(c => <span key={c.l} className="it-ds-chip">{c.l}<b>{c.n}</b></span>) : <small>Chưa có yêu cầu</small>}</div>
      </div>
    </div>
  )
}
