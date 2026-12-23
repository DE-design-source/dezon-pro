import { useEffect, useRef, useState } from 'react'
import './KanbanBoard.css'
import { TICKET_GROUPS, PRIO_LABEL, PRIO_COLOR, categoryOf, isOpenTicket } from '../../../data/itData'
import { mediaUrl } from '../../QS/api/files'
import { CATEGORY, Avatars, Svg, ownersOf, taskCount, dueInfo, creatorNameOf, creatorTitleOf, creatorDiff } from './ticketView'

/* Thứ tự cột theo dòng xử lý (Mở → Đang làm → Chờ → Xong → Đóng) */
const ORDER = ['moi', 'dangxuly', 'chodoi', 'hoanthanh', 'dong']
const COLS = ORDER.map(k => TICKET_GROUPS.find(g => g[0] === k)).filter(Boolean)
  .concat(TICKET_GROUPS.filter(g => !ORDER.includes(g[0])))
const KNOWN = new Set(COLS.map(g => g[0]))

const EDGE = 48 // px sát mép cột / bảng thì tự cuộn khi đang kéo
const STEP = 14 // px cuộn tối đa mỗi khung hình
/* Tốc độ cuộn khi con trỏ ở gần mép [lo, hi]: âm = về đầu, dương = về cuối */
const edgeSpeed = (p, lo, hi) => (p < lo + EDGE ? -Math.ceil(STEP * (lo + EDGE - p) / EDGE) : p > hi - EDGE ? Math.ceil(STEP * (p - hi + EDGE) / EDGE) : 0)

/* Kiểu xem Bảng của bàn xử lý IT: yêu cầu xếp thành cột theo trạng thái (kiểu Trello), bấm thẻ mở khung chi tiết bên phải.
   tickets đã lọc theo hàng đợi / tìm ở TicketDesk. onMove(id, trạng thái) (chỉ người sửa được yêu cầu IT): kéo thẻ sang cột khác
   để đổi trạng thái (HTML5 drag and drop); IT.jsx dời công việc cho khớp cột rồi lưu. */
export default function KanbanBoard({ tickets, selectedId, highlightId, onOpen, onMove }) {
  const [drag, setDrag] = useState(null) // {id, from}: thẻ đang kéo
  const [over, setOver] = useState(null) // cột đích đang rê vào
  const boardRef = useRef(null)
  const dragRef = useRef(null) // {id, from, x, y, raf}
  const colOf = t => (KNOWN.has(t.status) ? t.status : 'moi')
  const canDrag = !!onMove

  /* Đang kéo: con trỏ gần mép trái / phải bảng thì cuộn ngang, gần mép trên / dưới cột thì cuộn cột đó */
  const endLoop = d => { cancelAnimationFrame(d.raf); d.raf = 0; d.dead = true; document.removeEventListener('dragover', d.track) }
  const stopDrag = () => {
    const d = dragRef.current
    if (d) endLoop(d)
    dragRef.current = null
    setDrag(null)
    setOver(null)
  }
  useEffect(() => () => { const d = dragRef.current; if (d) endLoop(d) }, [])
  const startDrag = (e, t) => {
    if (dragRef.current) endLoop(dragRef.current) // lượt kéo trước chưa nhận dragend (thẻ bị dựng lại): dọn trước
    const d = { id: t.id, from: colOf(t), x: -1, y: -1, raf: 0 }
    /* Thẻ đổi cột giữa lúc kéo (lưu lỗi trả về, tải lại) thì React gỡ node cũ: dragend chỉ phát trên node đã gỡ, không tới
       React. Nghe thẳng trên node để vẫn dọn được. */
    e.currentTarget.addEventListener('dragend', () => { if (dragRef.current === d) stopDrag() }, { once: true })
    d.track = ev => { // dragover ở mọi nơi: nhớ vị trí con trỏ; ra ngoài bảng thì bỏ sáng cột đích
      d.x = ev.clientX; d.y = ev.clientY
      if (!boardRef.current?.contains(ev.target)) setOver(null)
    }
    const tick = () => {
      const b = boardRef.current
      if (b && d.x >= 0) {
        const r = b.getBoundingClientRect()
        if (d.y >= r.top && d.y <= r.bottom) b.scrollLeft += edgeSpeed(d.x, r.left, r.right)
        for (const body of b.querySelectorAll('.it-tb-col-body')) {
          const c = body.getBoundingClientRect()
          if (d.x >= c.left && d.x <= c.right && d.y >= c.top - EDGE && d.y <= c.bottom + EDGE) body.scrollTop += edgeSpeed(d.y, c.top, c.bottom)
        }
      }
      if (!d.dead) d.raf = requestAnimationFrame(tick)
    }
    dragRef.current = d
    document.addEventListener('dragover', d.track)
    d.raf = requestAnimationFrame(tick)
    e.dataTransfer.effectAllowed = 'move'
    e.dataTransfer.setData('text/plain', '#' + t.id)
    setTimeout(() => { if (dragRef.current === d) setDrag({ id: t.id, from: d.from }) }, 0) // để ảnh kéo chụp thẻ chưa mờ
  }
  const colAt = e => {
    const el = e.target.closest?.('[data-col]')
    return el ? el.getAttribute('data-col') : null
  }
  const onDragOver = e => {
    const d = dragRef.current
    if (!d) return
    const key = colAt(e)
    if (key && key !== d.from) {
      e.preventDefault()
      e.dataTransfer.dropEffect = 'move'
      if (over !== key) setOver(key)
    } else if (over) setOver(null)
  }
  const onDrop = e => {
    const d = dragRef.current
    const key = colAt(e)
    e.preventDefault()
    stopDrag()
    if (d && key && key !== d.from) onMove(d.id, key)
  }

  return (
        <div className={`it-tb-board${drag ? ' dragging' : ''}`} ref={boardRef}
          onDragOver={canDrag ? onDragOver : undefined} onDrop={canDrag ? onDrop : undefined}>
          {COLS.map(([key, label, color]) => {
            const items = tickets.filter(t => colOf(t) === key)
            return (
              <div key={key} data-col={key} className={`it-tb-col${over === key ? ' drop' : ''}`} style={{ '--c': color }}
                aria-label={drag && key !== drag.from ? `Thả vào cột ${label} để chuyển yêu cầu #${drag.id} sang ${label}` : undefined}>
                <div className="it-tb-col-head">
                  <i />
                  <span>{label}</span>
                  <small>{items.length}</small>
                </div>
                <div className="it-tb-col-body">
                  {items.length === 0 && <div className="it-tb-col-empty">{drag && key !== drag.from ? 'Thả vào đây' : 'Không có yêu cầu'}</div>}
                  {items.map(t => <TicketCard key={t.id} t={t} isNew={highlightId === t.id} isSel={selectedId === t.id} onOpen={onOpen}
                    dragging={drag?.id === t.id} onDragStart={canDrag ? e => startDrag(e, t) : undefined} onDragEnd={canDrag ? stopDrag : undefined} />)}
                </div>
              </div>
            )
          })}
        </div>
  )
}

function TicketCard({ t, isNew, isSel, onOpen, dragging, onDragStart, onDragEnd }) {
  const img = t.images?.[0]
  const cover = img ? mediaUrl(img.url) : ''
  const [badCover, setBadCover] = useState('') // ảnh bìa tải lỗi: bỏ hẳn khung bìa, số ảnh vẫn hiện ở dòng dưới
  const owners = ownersOf(t)
  const { done, total } = taskCount(t)
  const pct = Math.max(0, Math.min(100, Math.round(t.progress || 0)))
  const due = dueInfo(t)
  const open = () => onOpen?.(t)
  const onKey = e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); open() } }

  return (
    <div className={`it-tb-card${isNew ? ' new' : ''}${isSel ? ' sel' : ''}${dragging ? ' dragging' : ''}`} role="button" tabIndex={0} onClick={open} onKeyDown={onKey}
      aria-label={`Mở yêu cầu #${t.id}: ${t.issue}`}
      draggable={!!onDragStart} onDragStart={onDragStart} onDragEnd={onDragEnd}
      title={onDragStart ? 'Bấm để mở · kéo sang cột khác để đổi trạng thái' : undefined}>
      {cover && badCover !== cover && (
        <div className="it-tb-cover">
          <img src={cover} alt={img.name || ''} loading="lazy" draggable={false} onError={() => setBadCover(cover)} />
          {t.images.length > 1 && <span>+{t.images.length - 1} ảnh</span>}
        </div>
      )}
      <div className="it-tb-top">
        <span className="it-tb-id">#{t.id}</span>
        {t.reported && <em className="it-tag bug" title="Gửi từ nút Báo lỗi">Báo lỗi</em>}
        {!t.received && isOpenTicket(t) && <em className="it-tag new" title="Phòng IT chưa tiếp nhận">Mới</em>}
        <span className="it-pill it-tb-prio" style={{ '--c': PRIO_COLOR[t.priority] || 'var(--text-muted)' }}>{PRIO_LABEL[t.priority] || 'Bình thường'}</span>
      </div>
      <b className="it-tb-title" title={t.issue}>{t.issue}</b>
      <span className="it-tb-cat">{CATEGORY[categoryOf(t)]}</span>
      {(total > 0 || pct > 0) && (
        <div className="it-tb-prog" title={`Tiến độ ${pct}%`}>
          <span className="it-tb-bar"><i className={pct >= 100 ? 'full' : ''} style={{ width: pct + '%' }} /></span>
          <span className="it-tb-pct">{pct}%</span>
        </div>
      )}
      <div className="it-tb-foot">
        <span className="it-tb-meta">
          {total > 0 && (
            <span className={done === total ? 'ok' : ''} title={`${done}/${total} công việc xong`}>
              <Svg size={13}><path d="M9 11l3 3L22 4" /><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11" /></Svg>{done}/{total}
            </span>
          )}
          {due && (
            <span className={due.cls} title={`Deadline ${t.deadline}`}>
              <Svg size={13}><circle cx="12" cy="12" r="9" /><path d="M12 7v5l3 2" /></Svg>{due.text}
            </span>
          )}
          {t.images?.length > 0 && (
            <span title={`${t.images.length} ảnh đính kèm`}>
              <Svg size={13}><rect x="3" y="5" width="18" height="14" rx="2" /><circle cx="9" cy="10" r="2" /><path d="m21 17-5-5-9 7" /></Svg>{t.images.length}
            </span>
          )}
        </span>
        {owners.length > 0
          ? <Avatars names={owners} title={`Phụ trách: ${owners.join(', ')}`} />
          : <span className="it-tb-nil">Chưa giao</span>}
      </div>
      <span className="it-tb-req" title={`Người yêu cầu: ${t.requester || '—'} · ${creatorTitleOf(t)}`}>
        {t.requester || '—'} · {t.date}
        {creatorDiff(t) && <> · Tạo bởi {creatorNameOf(t)}</>}
      </span>
    </div>
  )
}
