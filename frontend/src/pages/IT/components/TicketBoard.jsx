import { useEffect, useRef, useState } from 'react'
import './TicketBoard.css'
import { TICKET_GROUPS, PRIO_LABEL, PRIO_COLOR, categoryOf, isOpenTicket } from '../../../data/itData'
import { mediaUrl } from '../../QS/api/files'
import { getSession } from '../../../services/workSession'
import { CATEGORY, initials, avColor, sortTickets, searchTickets, ownersOf, taskCount, deadlineDate } from './ticketView'
import TicketList from './TicketList'

/* Thứ tự cột theo dòng xử lý (Mở → Đang làm → Chờ → Xong → Đóng) */
const ORDER = ['moi', 'dangxuly', 'chodoi', 'hoanthanh', 'dong']
const COLS = ORDER.map(k => TICKET_GROUPS.find(g => g[0] === k)).filter(Boolean)
  .concat(TICKET_GROUPS.filter(g => !ORDER.includes(g[0])))
const KNOWN = new Set(COLS.map(g => g[0]))
const VIEW_KEY = 'dezon.it.ticketView:'
const viewKey = () => VIEW_KEY + (getSession().me?.username || '')
function loadView() {
  try { return localStorage.getItem(viewKey()) === 'list' ? 'list' : 'board' } catch { return 'board' }
}

const Svg = ({ size = 14, sw = 2, children }) => <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={sw} strokeLinecap="round" strokeLinejoin="round">{children}</svg>

const EDGE = 48 // px sát mép cột / bảng thì tự cuộn khi đang kéo
const STEP = 14 // px cuộn tối đa mỗi khung hình
/* Tốc độ cuộn khi con trỏ ở gần mép [lo, hi]: âm = về đầu, dương = về cuối */
const edgeSpeed = (p, lo, hi) => (p < lo + EDGE ? -Math.ceil(STEP * (lo + EDGE - p) / EDGE) : p > hi - EDGE ? Math.ceil(STEP * (p - hi + EDGE) / EDGE) : 0)

/* Bảng điều khiển IT: yêu cầu xếp thành cột theo trạng thái (kiểu Trello), bấm thẻ mở hộp chi tiết.
   onMove(id, trạng thái) (chỉ người sửa được yêu cầu IT): kéo thẻ sang cột khác để đổi trạng thái (HTML5 drag and drop,
   chỉ khi xem Tất cả); IT.jsx dời công việc cho khớp cột rồi lưu. Dải "Bảng | Danh sách" giữ dạng danh sách cũ. */
export default function TicketBoard({ tickets = [], title = 'Danh sách yêu cầu', highlightId, onOpen, onMove, onCreate }) {
  const [view, setViewState] = useState(loadView)
  const [status, setStatus] = useState('all')
  const [q, setQ] = useState('')
  const [drag, setDrag] = useState(null) // {id, from}: thẻ đang kéo
  const [over, setOver] = useState(null) // cột đích đang rê vào
  const boardRef = useRef(null)
  const dragRef = useRef(null) // {id, from, x, y, raf}
  const setView = v => {
    setViewState(v)
    try { localStorage.setItem(viewKey(), v) } catch { /* trình duyệt chặn lưu: chỉ nhớ trong phiên */ }
  }

  const searched = searchTickets(sortTickets(tickets), q)
  const colOf = t => (KNOWN.has(t.status) ? t.status : 'moi')
  const count = key => (key === 'all' ? searched.length : searched.filter(t => colOf(t) === key).length)
  const list = status === 'all' ? searched : searched.filter(t => colOf(t) === status)
  const filtered = !!q.trim() || status !== 'all'
  const emptyText = !tickets.length
    ? 'Chưa có yêu cầu nào' + (onCreate ? ' · bấm Tạo yêu cầu để gửi phòng IT' : '')
    : 'Không có yêu cầu phù hợp với bộ lọc'
  const clear = () => { setQ(''); setStatus('all') }
  const cols = status === 'all' ? COLS : COLS.filter(g => g[0] === status)
  const canDrag = !!onMove && status === 'all' && view === 'board'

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
    <section className={`it-tl it-tb${view === 'list' ? ' list' : ''}`}>
      {/* Thiếu chỗ (CSS @container): dải lọc + ô tìm xuống dòng 2, rồi nút kiểu xem / Tạo yêu cầu co còn icon */}
      <div className="it-tl-head it-tb-head">
        <span className="it-tl-hic"><Svg size={16}><path d="M9 11l3 3L22 4" /><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11" /></Svg></span>
        <h2>{title}</h2>
        <span className="it-tl-count">{tickets.length}</span>
        <div className="it-tl-seg it-tb-view" role="group" aria-label="Kiểu xem">
          <button className={view === 'board' ? 'on' : ''} aria-pressed={view === 'board'} onClick={() => setView('board')} title="Xem dạng bảng theo trạng thái">
            <Svg size={13}><rect x="3" y="4" width="5" height="16" rx="1" /><rect x="10" y="4" width="5" height="11" rx="1" /><rect x="17" y="4" width="4" height="7" rx="1" /></Svg><span>Bảng</span>
          </button>
          <button className={view === 'list' ? 'on' : ''} aria-pressed={view === 'list'} onClick={() => setView('list')} title="Xem dạng danh sách">
            <Svg size={13}><line x1="8" y1="6" x2="21" y2="6" /><line x1="8" y1="12" x2="21" y2="12" /><line x1="8" y1="18" x2="21" y2="18" /><line x1="3" y1="6" x2="3.01" y2="6" /><line x1="3" y1="12" x2="3.01" y2="12" /><line x1="3" y1="18" x2="3.01" y2="18" /></Svg><span>Danh sách</span>
          </button>
        </div>
        <div className="it-tb-tools">
          <div className="it-tl-seg it-tb-filter" role="group" aria-label="Lọc theo trạng thái">
            <button className={status === 'all' ? 'on' : ''} aria-pressed={status === 'all'} onClick={() => setStatus('all')}>Tất cả <small>{count('all')}</small></button>
            {COLS.map(([key, label, color]) => (
              <button key={key} className={status === key ? 'on' : ''} aria-pressed={status === key} onClick={() => setStatus(key)}>
                <i style={{ background: color }} />{label} <small>{count(key)}</small>
              </button>
            ))}
          </div>
          <label className="it-tl-search">
            <Svg><circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" /></Svg>
            <input placeholder="Tìm mã, nội dung, người yêu cầu..." value={q} onChange={e => setQ(e.target.value)} aria-label="Tìm yêu cầu" />
          </label>
        </div>
        {onCreate && (
          <button className="it-tl-create" onClick={onCreate} title="Tạo yêu cầu hỗ trợ mới">
            <Svg size={13} sw={2.6}><line x1="12" y1="5" x2="12" y2="19" /><line x1="5" y1="12" x2="19" y2="12" /></Svg>
            <span>Tạo yêu cầu</span>
          </button>
        )}
      </div>

      {view === 'list' ? (
        <TicketList embedded tickets={list} highlightId={highlightId} onOpen={onOpen} emptyText={emptyText} />
      ) : !list.length ? (
        <div className="it-tb-none">
          <span className="it-tb-none-ic"><Svg size={22}><rect x="3" y="4" width="5" height="16" rx="1" /><rect x="10" y="4" width="5" height="11" rx="1" /><rect x="17" y="4" width="4" height="7" rx="1" /></Svg></span>
          <b>{emptyText}</b>
          {filtered && tickets.length > 0 && <button className="it-tb-btn" onClick={clear}>Xoá bộ lọc</button>}
          {!tickets.length && onCreate && <button className="it-tb-btn primary" onClick={onCreate}>Tạo yêu cầu</button>}
        </div>
      ) : (
        <div className={`it-tb-board${drag ? ' dragging' : ''}`} ref={boardRef}
          onDragOver={canDrag ? onDragOver : undefined} onDrop={canDrag ? onDrop : undefined}>
          {cols.map(([key, label, color]) => {
            const items = list.filter(t => colOf(t) === key)
            return (
              <div key={key} data-col={key} className={`it-tb-col${over === key ? ' drop' : ''}`} style={{ '--c': color }}
                aria-label={drag && key !== drag.from ? `Thả vào cột ${label} để chuyển yêu cầu #${drag.id} sang ${label}` : undefined}>
                <div className="it-tb-col-head">
                  <i />
                  <span>{label}</span>
                  <small>{items.length}</small>
                </div>
                <div className="it-tb-col-body">
                  {items.length === 0 && <div className="it-tb-col-empty">Không có yêu cầu</div>}
                  {items.map(t => <TicketCard key={t.id} t={t} isNew={highlightId === t.id} onOpen={onOpen}
                    dragging={drag?.id === t.id} onDragStart={canDrag ? e => startDrag(e, t) : undefined} onDragEnd={canDrag ? stopDrag : undefined} />)}
                </div>
              </div>
            )
          })}
        </div>
      )}
    </section>
  )
}

function TicketCard({ t, isNew, onOpen, dragging, onDragStart, onDragEnd }) {
  const img = t.images?.[0]
  const cover = img ? mediaUrl(img.url) : ''
  const [badCover, setBadCover] = useState('') // ảnh bìa tải lỗi: bỏ hẳn khung bìa, số ảnh vẫn hiện ở dòng dưới
  const owners = ownersOf(t)
  const { done, total } = taskCount(t)
  const pct = Math.max(0, Math.min(100, Math.round(t.progress || 0)))
  const dl = deadlineDate(t.deadline)
  const today = new Date(); today.setHours(0, 0, 0, 0)
  const over = !!dl && dl < today && isOpenTicket(t)
  const open = () => onOpen?.(t)
  const onKey = e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); open() } }

  return (
    <div className={`it-tb-card${isNew ? ' new' : ''}${dragging ? ' dragging' : ''}`} role="button" tabIndex={0} onClick={open} onKeyDown={onKey}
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
        {t.reported && <em className="it-tb-tag bug" title="Gửi từ nút Báo lỗi">Báo lỗi</em>}
        {!t.received && isOpenTicket(t) && <em className="it-tb-tag new" title="Phòng IT chưa tiếp nhận">Mới</em>}
      </div>
      <b className="it-tb-title" title={t.issue}>{t.issue}</b>
      <div className="it-tb-chips">
        <span className="it-tb-prio" style={{ '--c': PRIO_COLOR[t.priority] }}>{PRIO_LABEL[t.priority] || 'Bình thường'}</span>
        <span className="it-tb-cat">{CATEGORY[categoryOf(t)]}</span>
      </div>
      {(total > 0 || pct > 0) && (
        <div className="it-tb-prog" title={`Tiến độ ${pct}%`}>
          <span className="it-tb-bar"><i style={{ width: pct + '%' }} /></span>
          <span className="it-tb-pct">{pct}%</span>
        </div>
      )}
      <div className="it-tb-meta">
        {total > 0 && (
          <span className={done === total ? 'ok' : ''} title={`${done}/${total} công việc xong`}>
            <Svg size={12}><path d="M9 11l3 3L22 4" /><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11" /></Svg>{done}/{total}
          </span>
        )}
        {t.deadline && (
          <span className={over ? 'over' : ''} title={over ? `Quá hạn (deadline ${t.deadline})` : `Deadline ${t.deadline}`}>
            <Svg size={12}><circle cx="12" cy="12" r="9" /><path d="M12 7v5l3 2" /></Svg>{t.deadline}
          </span>
        )}
        {t.images?.length > 0 && (
          <span title={`${t.images.length} ảnh đính kèm`}>
            <Svg size={12}><rect x="3" y="5" width="18" height="14" rx="2" /><circle cx="9" cy="10" r="2" /><path d="m21 17-5-5-9 7" /></Svg>{t.images.length}
          </span>
        )}
      </div>
      <div className="it-tb-foot">
        <span className="it-tb-req" title={`Người yêu cầu: ${t.requester || '—'}`}>
          <i style={{ background: avColor(t.requester) }}>{initials(t.requester)}</i>
          <span>{t.requester || '—'}</span>
        </span>
        {owners.length > 0
          ? <span className="it-tb-avs" title={`Phụ trách: ${owners.join(', ')}`}>{owners.slice(0, 3).map(p => <i key={p} style={{ background: avColor(p) }}>{initials(p)}</i>)}{owners.length > 3 && <i className="more">+{owners.length - 3}</i>}</span>
          : <span className="it-tb-nil">Chưa giao</span>}
      </div>
    </div>
  )
}
