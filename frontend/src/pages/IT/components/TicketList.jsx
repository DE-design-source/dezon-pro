import { useEffect, useRef } from 'react'
import { PRIO_LABEL, PRIO_COLOR, categoryOf, isOpenTicket } from '../../../data/itData'
import { CATEGORY, GROUP, Avatars, ownersOf, ageText, dueInfo, creatorNameOf, creatorTitleOf, requesterDiff } from './ticketView'
import { TicketImg } from './TicketPane'
import { mediaUrl } from '../../QS/api/files'

/* Danh sách công việc của bàn xử lý IT (cột giữa, kiểu hàng đợi helpdesk): mỗi yêu cầu 1 dòng gọn 2 tầng
   (mã + nhãn + tiêu đề / người yêu cầu · hạng mục · tạo bao lâu) + bên phải trạng thái, hạn, người phụ trách.
   Có ảnh đính kèm: ảnh đầu tiên thu nhỏ ở đầu dòng (+ số ảnh). Vạch màu bên trái = mức độ. Dòng đang mở ở khung chi tiết được tô; ↑ ↓ đổi dòng (TicketDesk), Enter / bấm để mở. */
export default function TicketList({ tickets = [], selectedId, highlightId, onOpen }) {
  const box = useRef(null)
  // dòng đang chọn luôn nằm trong khung nhìn (khi đổi bằng phím)
  useEffect(() => {
    const el = box.current?.querySelector('.it-wl-row.sel')
    if (!el) return
    el.scrollIntoView({ block: 'nearest' })
    if (box.current.contains(document.activeElement)) el.focus({ preventScroll: true })
  }, [selectedId])

  return (
    <div className="it-wl-list" ref={box} role="listbox" aria-label="Danh sách yêu cầu">
      <div className="it-wl-cols" aria-hidden="true">
        <span>Yêu cầu</span>
        <span className="it-wl-cols-side"><i>Trạng thái</i><i>Hạn</i><i>Phụ trách</i></span>
      </div>
      {tickets.map((t, i) => {
        const g = GROUP[t.status]
        const who = ownersOf(t)
        const due = dueInfo(t)
        const sel = selectedId === t.id
        const open = () => onOpen?.(t)
        const oldRequester = requesterDiff(t)
        const creator = creatorNameOf(t) || t.requester || '—'
        return (
          <div key={t.id} role="option" aria-selected={sel} tabIndex={sel || (!selectedId && i === 0) ? 0 : -1}
            className={`it-wl-row${sel ? ' sel' : ''}${highlightId === t.id ? ' new' : ''}${isOpenTicket(t) ? '' : ' closed'}`}
            style={{ '--p': PRIO_COLOR[t.priority] || 'var(--text-muted)' }} onClick={open}
            onKeyDown={e => { if (e.key === 'Enter') { e.preventDefault(); open() } }}>
            {t.images?.length > 0 && (
              <span className="it-wl-thumb" title={`${t.images.length} ảnh đính kèm`}>
                <TicketImg src={mediaUrl(t.images[0].url)} alt="" lazy />
                {t.images.length > 1 && <small>+{t.images.length - 1}</small>}
              </span>
            )}
            <span className="it-wl-main">
              <span className="it-wl-l1">
                <span className="it-wl-id">#{t.id}</span>
                {!t.received && isOpenTicket(t) && <em className="it-tag new" title="Phòng IT chưa tiếp nhận">Mới</em>}
                {t.reported && <em className="it-tag bug" title="Gửi từ nút Báo lỗi">Báo lỗi</em>}
                <b title={t.issue}>{t.issue}</b>
              </span>
              <span className="it-wl-l2">
                <span title={creatorTitleOf(t)}>{creator}</span>
                {oldRequester && <span style={{ color: 'var(--text-muted)' }} title={`Người yêu cầu cũ: ${oldRequester}`}>Yêu cầu cũ: {oldRequester}</span>}
                <span>{CATEGORY[categoryOf(t)]}</span>
                <span title={`Mức độ: ${PRIO_LABEL[t.priority] || 'Bình thường'}`} className="it-wl-pl">{PRIO_LABEL[t.priority] || 'Bình thường'}</span>
                <span title={t.date ? 'Tạo ngày ' + t.date : undefined}>{ageText(t.createdAt)}</span>
              </span>
            </span>
            <span className="it-wl-side">
              <span className="it-wl-st">{g && <span className="it-pill dot" style={{ '--c': g.color }}>{g.label}</span>}</span>
              <span className="it-wl-due">{due && <span className={`it-due ${due.cls}`} title={`Deadline ${t.deadline}`}>{due.text}</span>}</span>
              <span className="it-wl-asg">{who.length ? <Avatars names={who} title={`Phụ trách: ${who.join(', ')}`} /> : <span className="it-wl-nil" title="Chưa giao người xử lý">Chưa giao</span>}</span>
            </span>
          </div>
        )
      })}
    </div>
  )
}
