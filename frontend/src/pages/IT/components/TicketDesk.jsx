import { useMemo, useState } from 'react'
import './TicketDesk.css'
import { TICKET_GROUPS, TICKET_CATEGORIES, categoryOf, isOpenTicket } from '../../../data/itData'
import { getSession } from '../../../services/workSession'
import { Svg, searchTickets, sortTickets, isMine, unassigned, isLateTicket, deadlineDate } from './ticketView'
import TicketList from './TicketList'
import KanbanBoard from './KanbanBoard'
import DeskStats from './DeskStats'

/* Hàng đợi (kiểu helpdesk): [khoá, nhãn, lọc(t, username), chỉ phòng IT thấy] */
const QUEUES = [
  ['open', 'Đang mở', t => isOpenTicket(t)],
  ['mine', 'Giao cho tôi', (t, u) => isOpenTicket(t) && isMine(t, u), true],
  ['unassigned', 'Chưa giao', t => isOpenTicket(t) && unassigned(t), true],
  ['unread', 'Chưa tiếp nhận', t => isOpenTicket(t) && !t.received, true],
  ['late', 'Quá hạn', isLateTicket],
  ['urgent', 'Khẩn cấp', t => isOpenTicket(t) && t.priority === 'urgent'],
  ['sent', 'Tôi đã gửi', (t, u) => !!u && t.requesterUsername === u],
]
const ST_ORDER = ['moi', 'dangxuly', 'chodoi', 'hoanthanh', 'dong']
const STATUS_Q = ST_ORDER.map(k => TICKET_GROUPS.find(g => g[0] === k)).filter(Boolean)
  .map(([k, label, color]) => ['st:' + k, label, t => t.status === k, false, color])
const ALL_Q = ['all', 'Tất cả yêu cầu', () => true]
const PRIO_RANK = { urgent: 0, high: 1, medium: 2, low: 3 }
const SORTS = [
  ['new', 'Mới tạo trước', sortTickets],
  ['due', 'Hạn gần nhất', l => [...l].sort((a, b) => (deadlineDate(a.deadline)?.getTime() ?? Infinity) - (deadlineDate(b.deadline)?.getTime() ?? Infinity) || b.id - a.id)],
  ['prio', 'Mức độ cao trước', l => [...l].sort((a, b) => (PRIO_RANK[a.priority] ?? 2) - (PRIO_RANK[b.priority] ?? 2) || b.id - a.id)],
  ['upd', 'Cập nhật gần nhất', l => [...l].sort((a, b) => String(b.updatedAt || b.createdAt || '').localeCompare(String(a.updatedAt || a.createdAt || '')))],
]
const VIEW_KEY = 'dezon.it.ticketView:'
const readView = u => { try { return localStorage.getItem(VIEW_KEY + u) === 'board' ? 'board' : 'list' } catch { return 'list' } }

/* Bàn xử lý yêu cầu IT: cột trái hàng đợi (số đếm) → cột giữa danh sách / bảng theo trạng thái → cột phải khung chi tiết (pane).
   Chọn yêu cầu không rời danh sách; ↑ ↓ trong danh sách chuyển sang yêu cầu trước / sau. */
export default function TicketDesk({ tickets, canManage, selectedId, highlightId, pane, onOpen, onMove, onCreate }) {
  const me = getSession().me?.username || ''
  const [queue, setQueue] = useState(canManage ? 'open' : 'sent')
  const [q, setQ] = useState('')
  const [cat, setCat] = useState('')
  const [sort, setSort] = useState('new')
  const [view, setViewState] = useState(() => readView(me))
  const setView = v => { setViewState(v); try { localStorage.setItem(VIEW_KEY + me, v) } catch { /* bỏ qua */ } }

  const queues = QUEUES.filter(x => canManage || !x[3])
  const qDef = [...queues, ...STATUS_Q, ALL_Q].find(x => x[0] === queue) || queues[0]
  const counts = useMemo(() => Object.fromEntries([...QUEUES, ...STATUS_Q, ALL_Q].map(([k, , f]) => [k, tickets.filter(t => f(t, me)).length])), [tickets, me])
  const shown = useMemo(() => {
    const base = searchTickets(tickets.filter(t => qDef[2](t, me) && (!cat || categoryOf(t) === cat)), q)
    return (SORTS.find(s => s[0] === sort) || SORTS[0])[2](base)
  }, [tickets, qDef, me, cat, q, sort])
  const filtered = !!(q || cat)

  // ↑ ↓: chuyển yêu cầu đang mở trong danh sách
  const onListKey = e => {
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return
    e.preventDefault()
    const i = shown.findIndex(t => t.id === selectedId)
    const t = shown[i < 0 ? 0 : Math.max(0, Math.min(shown.length - 1, i + (e.key === 'ArrowDown' ? 1 : -1)))]
    if (t && t.id !== selectedId) onOpen(t)
  }
  const qBtn = ([k, label, , , color]) => (
    <button key={k} type="button" className={`it-dk-q${queue === k ? ' on' : ''}${k === 'late' && counts.late ? ' warn' : ''}`} aria-pressed={queue === k} onClick={() => setQueue(k)}>
      {color ? <i style={{ '--c': color }} /> : <QIcon k={k} />}
      <span>{label}</span>
      <small>{counts[k]}</small>
    </button>
  )

  return (
    <>
    <DeskStats tickets={tickets} counts={counts} queue={queue} onQueue={setQueue} canManage={canManage} />
    <div className={`it-dk${pane ? ' has-pane' : ''}${view === 'board' ? ' board' : ''}`}>
      <nav className="it-dk-rail" aria-label="Hàng đợi yêu cầu">
        {onCreate && (
          <button type="button" className="it-btn primary it-dk-new" onClick={onCreate}>
            <Svg size={14} sw={2.6}><line x1="12" y1="5" x2="12" y2="19" /><line x1="5" y1="12" x2="19" y2="12" /></Svg>Tạo yêu cầu
          </button>
        )}
        <div className="it-dk-rail-h">Hàng đợi</div>
        {queues.map(qBtn)}
        <div className="it-dk-rail-h">Theo trạng thái</div>
        {STATUS_Q.map(qBtn)}
        {qBtn(ALL_Q)}
      </nav>

      <section className="it-dk-main">
        <div className="it-dk-head">
          <h2>{qDef[1]}</h2>
          <span className="it-dk-n">{shown.length}{filtered ? ` / ${counts[qDef[0]]}` : ''}</span>
          <div className="it-dk-seg" role="group" aria-label="Kiểu xem">
            <button type="button" className={view === 'list' ? 'on' : ''} aria-pressed={view === 'list'} onClick={() => setView('list')} title="Danh sách">
              <Svg size={14}><line x1="8" y1="6" x2="21" y2="6" /><line x1="8" y1="12" x2="21" y2="12" /><line x1="8" y1="18" x2="21" y2="18" /><line x1="3" y1="6" x2="3.01" y2="6" /><line x1="3" y1="12" x2="3.01" y2="12" /><line x1="3" y1="18" x2="3.01" y2="18" /></Svg>Danh sách
            </button>
            <button type="button" className={view === 'board' ? 'on' : ''} aria-pressed={view === 'board'} onClick={() => setView('board')} title="Bảng theo trạng thái (kéo thẻ để đổi trạng thái)">
              <Svg size={14}><rect x="3" y="3" width="7" height="18" rx="1" /><rect x="14" y="3" width="7" height="11" rx="1" /></Svg>Bảng
            </button>
          </div>
        </div>
        <div className="it-dk-tools">
          <label className="it-search">
            <Svg size={14}><circle cx="11" cy="11" r="7" /><line x1="21" y1="21" x2="16.65" y2="16.65" /></Svg>
            <input value={q} onChange={e => setQ(e.target.value)} placeholder="Tìm mã, tiêu đề, người yêu cầu…" aria-label="Tìm yêu cầu" />
            {q && <button type="button" onClick={() => setQ('')} aria-label="Xoá ô tìm">✕</button>}
          </label>
          <select className={`it-sel${cat ? ' on' : ''}`} value={cat} onChange={e => setCat(e.target.value)} aria-label="Lọc theo hạng mục">
            <option value="">Mọi hạng mục</option>
            {TICKET_CATEGORIES.map(([k, l]) => <option key={k} value={k}>{l}</option>)}
          </select>
          {view === 'list' && (
            <select className="it-sel" value={sort} onChange={e => setSort(e.target.value)} aria-label="Sắp xếp">
              {SORTS.map(([k, l]) => <option key={k} value={k}>{l}</option>)}
            </select>
          )}
        </div>

        {!tickets.length ? (
          <div className="it-state">
            <span className="it-state-ic"><QIcon k="open" size={22} /></span>
            <b>Chưa có yêu cầu nào</b>
            <span>Bấm Tạo yêu cầu khi cần phòng IT hỗ trợ, hoặc dùng nút Báo lỗi trên mọi trang.</span>
          </div>
        ) : !shown.length ? (
          <div className="it-state">
            <b>{filtered ? 'Không có yêu cầu khớp ô tìm / hạng mục' : `Hàng đợi "${qDef[1]}" đang trống`}</b>
            {filtered
              ? <button type="button" className="it-btn" onClick={() => { setQ(''); setCat('') }}>Xoá lọc</button>
              : queue !== 'all' && <button type="button" className="it-btn" onClick={() => setQueue('all')}>Xem tất cả yêu cầu</button>}
          </div>
        ) : view === 'board' ? (
          <KanbanBoard tickets={shown} selectedId={selectedId} highlightId={highlightId} onOpen={onOpen} onMove={onMove} />
        ) : (
          <div className="it-dk-listwrap" onKeyDown={onListKey}>
            <TicketList tickets={shown} selectedId={selectedId} highlightId={highlightId} onOpen={onOpen} />
          </div>
        )}
      </section>

      {pane ? (
        <div className="it-dk-pane">{pane}</div>
      ) : view === 'list' && tickets.length > 0 && (
        <div className="it-dk-pane it-dk-empty">
          <span className="it-state-ic"><Svg size={22}><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" /><path d="M14 2v6h6M9 13h6M9 17h4" /></Svg></span>
          <b>Chọn một yêu cầu để xem và xử lý</b>
          <span>Dùng phím ↑ ↓ trong danh sách để chuyển nhanh giữa các yêu cầu.</span>
        </div>
      )}
    </div>
    </>
  )
}

function QIcon({ k, size = 15 }) {
  const P = {
    open: <><path d="M22 12h-6l-2 3h-4l-2-3H2" /><path d="M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z" /></>,
    mine: <><circle cx="12" cy="8" r="4" /><path d="M4 21a8 8 0 0 1 16 0" /></>,
    unassigned: <><circle cx="9" cy="8" r="4" /><path d="M1 21a8 8 0 0 1 13.5-5.8M17 14v6M14 17h6" /></>,
    unread: <><circle cx="12" cy="12" r="9" /><circle cx="12" cy="12" r="3" /></>,
    late: <><circle cx="12" cy="12" r="9" /><path d="M12 7v5l3 2" /></>,
    urgent: <><path d="M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z" /><path d="M12 9v4M12 17h.01" /></>,
    sent: <><path d="m22 2-7 20-4-9-9-4z" /><path d="M22 2 11 13" /></>,
    all: <><rect x="3" y="3" width="7" height="7" rx="1" /><rect x="14" y="3" width="7" height="7" rx="1" /><rect x="3" y="14" width="7" height="7" rx="1" /><rect x="14" y="14" width="7" height="7" rx="1" /></>,
  }
  return <Svg size={size}>{P[k] || P.all}</Svg>
}
