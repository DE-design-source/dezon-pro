import { useEffect, useMemo, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { CAL_COLOR_VARS, CAL_OPTIONS } from '../../../data/lichData'
import { usePeople } from '../usePeople'
import ChatPane from './LichChatPane'
import { addMonths, diffDays, dowShort, fmtDayMonth, monthGrid, monthTitle, parseISO, sameMonth } from '../lib/lichDate'
import { listTasks, setTaskDone } from '../api'
import { evDay } from '../useCalendar'
import { isAbort } from '../../QS/api/http'
import { mediaUrl } from '../../QS/api/files'
import { safeUrl_ } from '../../QS/lib/format'

const TABS = [['lich', 'Lịch'], ['nhiemvu', 'Nhiệm vụ'], ['chat', 'Chat'], ['taileu', 'Tài liệu']]
const DOW = ['CN', 'T2', 'T3', 'T4', 'T5', 'T6', 'T7']
/* Lịch nhóm có dữ liệu thật (khoá calendar của sự kiện) + lịch hẹn Kinh doanh + sự kiện được mời */
const GROUP_CALS = [
  ...CAL_OPTIONS.filter(([k]) => k !== 'me').map(([key, label]) => ({ key, label, color: CAL_COLOR_VARS[key][0] })),
  { key: 'sales', label: 'Lịch hẹn Kinh doanh', color: CAL_COLOR_VARS.sales[0], tag: 'Kinh doanh' },
]
const INVITED = { key: 'invited', label: 'Được mời', color: 'var(--text-muted)' }
/* Sidebar kiểu lịch macOS trên nền mờ; mỗi khối là 1 module có viền (.lc-side-card) */
const noteStyle = { fontSize: 10.5, color: 'var(--text-muted)', padding: '0 2px' }
const linkStyle = { color: 'var(--primary)', fontWeight: 600 }
const norm = s => String(s || '').normalize('NFD').replace(/[̀-ͯ]/g, '').replace(/đ/gi, 'd').toLowerCase()

/* Một dòng lịch có ô đánh dấu (bật/tắt hiển thị sự kiện của lịch đó) */
function CalRow({ color, checked, onToggle, label, tag, onRemove }) {
  return (
    <div className="lc-cal-list-row">
      <div className={`lc-cal-list-dot${checked ? ' checked' : ''}`} style={{ '--dot-c': color }} onClick={onToggle}
        role="checkbox" aria-checked={!!checked} aria-label={label} tabIndex={0}
        onKeyDown={e => { if (e.key === ' ' || e.key === 'Enter') { e.preventDefault(); onToggle() } }} />
      <span className="lc-cal-list-lbl" onClick={onToggle}>{label}</span>
      {tag && <span className="lc-cal-list-tag">{tag}</span>}
      {onRemove && <button type="button" className="lc-cal-list-x" title={'Bỏ theo dõi ' + label} aria-label={'Bỏ theo dõi ' + label} onClick={onRemove}>×</button>}
    </div>
  )
}

const DocIcon = () => (
  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" /><polyline points="14 2 14 8 20 8" /></svg>
)

const errText = (e, fallback) => (e && e.message) || fallback
const dayLabel = (iso, today) => (iso === today ? 'Hôm nay' : dowShort(iso) + ', ' + fmtDayMonth(iso))
const SRC_LABEL = { sales: 'Kinh doanh', delivery: 'Dự án' }
/* Bấm tên việc: Kinh doanh mở đúng khách; Quản lý dự án chưa có đường dẫn mở thẳng 1 dự án nên mở trang */
const taskLink = t => (t.source === 'sales' ? '/kinh-doanh' + (t.contextId ? '?lead=' + encodeURIComponent(t.contextId) : '') : '/du-an')
/* Nhóm: Quá hạn (chưa xong), rồi theo ngày hạn tăng dần, cuối cùng Không có hạn; trong nhóm việc chưa xong lên trước */
function groupTasks(tasks, today) {
  const late = [], byDay = new Map(), noDue = []
  tasks.forEach(t => {
    if (t.overdue && !t.done) late.push(t)
    else if (!t.due) noDue.push(t)
    else { if (!byDay.has(t.due)) byDay.set(t.due, []); byDay.get(t.due).push(t) }
  })
  const doneLast = list => [...list].sort((a, b) => Number(!!a.done) - Number(!!b.done))
  const out = []
  if (late.length) out.push({ key: 'late', label: 'Quá hạn', late: true, items: [...late].sort((a, b) => (a.due < b.due ? -1 : a.due > b.due ? 1 : 0)) })
  ;[...byDay.keys()].sort().forEach(d => out.push({ key: d, label: dayLabel(d, today), items: doneLast(byDay.get(d)) }))
  if (noDue.length) out.push({ key: 'none', label: 'Không có hạn', items: doneLast(noDue) })
  return out
}

/* Tab Nhiệm vụ: việc của tôi ở Kinh doanh + Quản lý dự án (GET /calendar/tasks), tải khi tab được mở và khi đổi tuần / tháng */
function TasksPane({ active, range, today, rangeWord }) {
  const from = range && range.from, to = range && range.to
  const [tasks, setTasks] = useState([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [tick, setTick] = useState(0)
  const [busyIds, setBusyIds] = useState({})
  const [actErr, setActErr] = useState('')
  const loaded = useRef('')
  useEffect(() => {
    const key = from + '|' + to + '|' + tick
    if (!active || !from || !to || loaded.current === key) return undefined
    const ac = new AbortController()
    setLoading(true)
    setError('')
    setActErr('')
    listTasks(from, to, ac.signal).then(
      r => {
        if (ac.signal.aborted) return
        loaded.current = key
        setTasks((r && r.tasks) || [])
        setLoading(false)
      },
      e => {
        if (ac.signal.aborted || isAbort(e)) return
        setError(errText(e, 'Không tải được nhiệm vụ'))
        setLoading(false)
      },
    )
    return () => ac.abort()
  }, [active, from, to, tick])

  const patch = (id, p) => setTasks(list => list.map(x => (x.id === id ? { ...x, ...p } : x)))
  async function toggle(t) {
    if (busyIds[t.id]) return
    const done = !t.done
    setActErr('')
    setBusyIds(b => ({ ...b, [t.id]: true }))
    patch(t.id, { done, overdue: !done && !!t.due && t.due < today })
    try {
      await setTaskDone(t.id, done)
    } catch (e) {
      patch(t.id, { done: t.done, overdue: t.overdue })
      setActErr(errText(e, 'Không cập nhật được việc "' + t.title + '". Thử lại sau.'))
    } finally {
      setBusyIds(b => { const n = { ...b }; delete n[t.id]; return n })
    }
  }

  const open = tasks.filter(t => !t.done).length
  /* Chưa tải xong khoảng đang xem (kể cả khung hình trước khi effect chạy): coi là đang tải, không hiện "không có việc" */
  const waiting = loading || (!error && loaded.current !== from + '|' + to + '|' + tick)
  let body
  if (waiting) body = <div className="lc-side-msg">Đang tải nhiệm vụ...</div>
  else if (error) {
    body = (
      <div className="lc-side-msg err">Không tải được nhiệm vụ: {error}
        <button type="button" className="lc-cal-status-btn" onClick={() => setTick(n => n + 1)}>Thử lại</button>
      </div>
    )
  } else if (!tasks.length) body = <div className="lc-side-msg">Không có việc nào hạn trong {rangeWord} này và không có việc quá hạn. Việc được giao ở Kinh doanh, Quản lý dự án sẽ hiện ở đây.</div>
  else {
    body = groupTasks(tasks, today).map(g => (
      <div key={g.key}>
        <div className={`lc-side-grp${g.late ? ' late' : ''}`}>{g.label} <span>{g.items.length}</span></div>
        {g.items.map(t => {
          const src = SRC_LABEL[t.source] || t.source
          return (
            <div key={t.id} className={`lc-mini-task-row${t.done ? ' done' : ''}`} title={t.note || undefined}>
              <input type="checkbox" checked={!!t.done} disabled={!!busyIds[t.id]} onChange={() => toggle(t)}
                aria-label={(t.done ? 'Đánh dấu chưa xong: ' : 'Đánh dấu xong: ') + t.title} />
              <div className="lc-txt">
                <Link className="lc-task-name" to={taskLink(t)} title={'Mở ' + (t.context || src)}>{t.title}</Link>
                <span className="lc-meta">{src}{t.context ? ' · ' + t.context : ''}</span>
              </div>
              {t.due && <span className={`lc-task-due${t.overdue && !t.done ? ' late' : ''}`}>{fmtDayMonth(t.due)}</span>}
            </div>
          )
        })}
      </div>
    ))
  }
  return (
    <>
      <div className="lc-side-card">
        <div className="lc-side-card-h">
          <span>Nhiệm vụ của tôi{!waiting && !error && tasks.length ? ' (' + open + ' chưa xong)' : ''}</span>
          <button type="button" className="lc-side-card-btn" title="Tải lại nhiệm vụ" aria-label="Tải lại nhiệm vụ" disabled={waiting} onClick={() => setTick(n => n + 1)}>
            <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round"><path d="M21 12a9 9 0 1 1-3-6.7L21 8" /><path d="M21 3v5h-5" /></svg>
          </button>
        </div>
        {actErr && <div className="lc-side-msg err">{actErr}</div>}
        {body}
      </div>
      <div style={noteStyle}>Việc bạn tạo hoặc được giao, hạn trong {rangeWord} đang xem, cộng việc quá hạn chưa xong. Mở <Link to="/kinh-doanh" style={linkStyle}>Kinh doanh</Link> · <Link to="/du-an" style={linkStyle}>Quản lý dự án</Link>.</div>
    </>
  )
}

const fmtSize = n => (!(n > 0) ? '' : n < 1048576 ? Math.max(1, Math.round(n / 1024)) + ' KB' : (Math.round(n / 104857.6) / 10).toLocaleString('vi-VN') + ' MB')
/* Tab Tài liệu: tệp đính kèm của các sự kiện đang tải, nhóm theo sự kiện (sự kiện lặp lại chỉ hiện 1 lần, ngày gần nhất) */
function DocsPane({ events, loading, error, onRetry, rangeWord }) {
  const groups = useMemo(() => {
    const byId = new Map()
    ;(events || []).forEach(ev => {
      const files = (ev.attachments || []).map(f => ({ ...f, href: safeUrl_(mediaUrl(f.url)) })).filter(f => f.href && f.href !== '#')
      if (!files.length) return
      const day = evDay(ev), cur = byId.get(ev.id)
      if (!cur || day < cur.day) byId.set(ev.id, { id: ev.id, title: ev.title || '(Không có tiêu đề)', day, start: ev.allDay ? '' : ev.start || '', files })
    })
    return [...byId.values()].sort((a, b) => (a.day + a.start < b.day + b.start ? -1 : a.day + a.start > b.day + b.start ? 1 : 0))
  }, [events])

  let body
  if (loading) body = <div className="lc-side-msg">Đang tải lịch...</div>
  else if (error) {
    body = (
      <div className="lc-side-msg err">Không tải được lịch: {error}
        {onRetry && <button type="button" className="lc-cal-status-btn" onClick={onRetry}>Thử lại</button>}
      </div>
    )
  } else if (!groups.length) body = <div className="lc-side-msg">Chưa có tài liệu đính kèm trong {rangeWord} này. Đính kèm khi tạo / sửa sự kiện.</div>
  else {
    body = groups.map(g => (
      <div key={g.id}>
        <div className="lc-side-grp" title={g.title}>{g.title} <span>{g.day ? dayLabel(g.day, '') + (g.start ? ' ' + g.start : '') : ''}</span></div>
        {g.files.map((f, i) => (
          <a key={i} className="lc-mini-doc-row" href={f.href} target="_blank" rel="noopener noreferrer" title={'Mở ' + f.name}>
            <span className="lc-ic"><DocIcon /></span>
            <div className="lc-txt"><div className="lc-name">{f.name || 'Tệp đính kèm'}</div>{f.size > 0 && <div className="lc-meta">{fmtSize(f.size)}</div>}</div>
          </a>
        ))}
      </div>
    ))
  }
  return (
    <>
      <div className="lc-side-card">
        <div className="lc-side-card-h"><span>Tài liệu gắn với sự kiện</span></div>
        {body}
      </div>
      <div style={noteStyle}>Tài liệu chung của công ty xem tại <Link to="/wiki" style={linkStyle}>Wiki / Tài liệu</Link>.</div>
    </>
  )
}

/* Độ rộng sidebar: kéo vạch mép phải để đổi, nhớ ở localStorage lc_side_w */
const SIDE_LS = 'lc_side_w'
const SIDE_DEF = 320, SIDE_MIN = 240, SIDE_MAX = 520
function readSide() {
  try { const v = Number(localStorage.getItem(SIDE_LS)); return v >= SIDE_MIN && v <= SIDE_MAX ? v : SIDE_DEF } catch { return SIDE_DEF }
}
function saveSide(w) { try { localStorage.setItem(SIDE_LS, String(w)) } catch { /* bỏ qua */ } }

/*
 * checkedMap: {me, qs, finance, project, hr, sales, invited, 'u:<userId>'} -> bật / tắt; onToggle(key).
 * colleagues: đồng nghiệp đang theo dõi [{id, name, color}] (chọn từ usePeople, hiện khối "Bận" trên lưới).
 * Lịch nhỏ theo tháng thật: bấm ngày -> onPickDate(iso); visibleDays = các ngày đang hiện trên lưới (tô nền).
 * range {from, to}: khoảng đang tải (tab Nhiệm vụ); events + eventsLoading / eventsError / onReloadEvents: sự kiện đang tải (tab Tài liệu).
 */
export default function CalSidebar({ checkedMap, onToggle, colleagues, onAddColleague, onRemoveColleague, meId, meName, anchor, today, visibleDays = [], onPickDate,
  range, events, eventsLoading, eventsError, onReloadEvents }) {
  const [tab, setTab] = useState('lich')
  const rangeWord = range && range.from && range.to && diffDays(range.from, range.to) > 7 ? 'tháng' : 'tuần'
  const { people, loading: peopleLoading, error: peopleError } = usePeople()
  /* Ô tìm: gợi ý đồng nghiệp chưa theo dõi + lịch nhóm đang tắt; gõ chữ thì lọc luôn danh sách bên dưới */
  const [q, setQ] = useState('')
  const [findOpen, setFindOpen] = useState(false)
  const term = norm(q.trim())
  const match = s => !term || norm(s).includes(term)
  const available = people.filter(p => String(p.id) !== String(meId) && !colleagues.some(c => c.id === p.id))
  const hits = [
    ...available.filter(p => match(p.name) || match(p.email)).map(p => ({ key: 'p:' + p.id, kind: 'person', label: p.name, sub: p.email, color: 'var(--text-muted)', p })),
    ...[...GROUP_CALS, INVITED].filter(f => !checkedMap[f.key] && match(f.label)).map(f => ({ key: 'c:' + f.key, kind: 'cal', label: f.label, color: f.color, f })),
  ].slice(0, 8)
  function pickHit(h) {
    if (h.kind === 'person') onAddColleague(h.p)
    else onToggle(h.f.key)
    setQ('')
    setFindOpen(false)
  }

  /* Lịch nhỏ: tháng đang xem theo ngày đang chọn, ‹ › đổi tháng riêng */
  const [mini, setMini] = useState(anchor)
  useEffect(() => { setMini(anchor) }, [anchor])
  const miniTitle = monthTitle(mini)

  const [sideW, setSideW] = useState(readSide)
  const drag = useRef(null)
  const [dragging, setDragging] = useState(false)
  function rzDown(e) {
    e.preventDefault()
    drag.current = { x: e.clientX, w: sideW }
    setDragging(true)
    e.currentTarget.setPointerCapture(e.pointerId)
  }
  function rzMove(e) {
    const d = drag.current
    if (d) setSideW(Math.min(SIDE_MAX, Math.max(SIDE_MIN, Math.round(d.w + e.clientX - d.x))))
  }
  function rzUp() {
    if (!drag.current) return
    drag.current = null
    setDragging(false)
    setSideW(w => { saveSide(w); return w })
  }

  let findBody
  if (hits.length) {
    findBody = hits.map(h => (
      <button key={h.key} type="button" onClick={() => pickHit(h)}>
        <i style={{ background: h.color }} />
        <span>{h.label}</span>
        <em>{h.kind === 'person' ? 'Đồng nghiệp' : 'Lịch nhóm'}</em>
      </button>
    ))
  } else if (peopleLoading) findBody = <div className="lc-cal-find-none">Đang tải danh sách đồng nghiệp...</div>
  else if (peopleError) findBody = <div className="lc-cal-find-none">Không tải được danh sách đồng nghiệp: {peopleError}</div>
  else findBody = <div className="lc-cal-find-none">{q ? 'Không tìm thấy' : 'Đã thêm hết'}</div>

  return (
    <div className="lc-cal-side" style={{ '--lc-side-w': sideW + 'px' }}>
      <span className={`lc-side-rz${dragging ? ' on' : ''}`} role="separator" aria-orientation="vertical" aria-label="Độ rộng khung bên trái"
        title="Kéo để đổi độ rộng · nhấp đúp: mặc định"
        onPointerDown={rzDown} onPointerMove={rzMove} onPointerUp={rzUp} onPointerCancel={rzUp}
        onDoubleClick={() => { setSideW(SIDE_DEF); saveSide(SIDE_DEF) }} />
      <div className="lc-cal-sidebar-tabs">
        {TABS.map(([key, label]) => (
          <button key={key} className={`lc-cal-sidebar-tab${tab === key ? ' active' : ''}`} type="button" onClick={() => setTab(key)}>{label}</button>
        ))}
      </div>

      {/* Tab Lịch: danh sách lịch ở trên, lịch nhỏ dưới đáy (như macOS) */}
      <div className={`lc-cal-sidebar-pane${tab === 'lich' ? ' active' : ''}`} style={{ gap: 14 }}>
        {/* 1 module: ô tìm (theo dõi đồng nghiệp / bật lịch nhóm) + danh sách lịch, cuộn trong khung thấp */}
        <div className="lc-side-card lc-cal-lists grow">
          <div className="lc-cal-find" onBlur={e => { if (!e.currentTarget.contains(e.relatedTarget)) setFindOpen(false) }}>
            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2"><circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" /></svg>
            <input value={q} placeholder="Theo dõi đồng nghiệp hoặc lịch nhóm..." aria-label="Tìm đồng nghiệp hoặc lịch nhóm"
              onFocus={() => setFindOpen(true)} onChange={e => { setQ(e.target.value); setFindOpen(true) }}
              onKeyDown={e => { if (e.key === 'Escape') { setQ(''); setFindOpen(false) } else if (e.key === 'Enter' && hits[0]) pickHit(hits[0]) }} />
            {q && <button type="button" className="lc-cal-find-x" title="Xoá" aria-label="Xoá ô tìm" onClick={() => setQ('')}>✕</button>}
            {findOpen && (
              <div className="lc-cal-find-pop">
                {findBody}
                <div className="lc-cal-find-note">Lịch đồng nghiệp chỉ hiện khung giờ bận, không hiện nội dung sự kiện.</div>
              </div>
            )}
          </div>
          <div className="lc-cal-lists-body">
            <div className="lc-side-h">Lịch của tôi</div>
            {match(meName || 'Lịch của tôi') && <CalRow color={CAL_COLOR_VARS.me[0]} checked={checkedMap.me} onToggle={() => onToggle('me')} label={meName || 'Lịch của tôi'} />}
            {match(INVITED.label) && <CalRow color={INVITED.color} checked={checkedMap.invited} onToggle={() => onToggle('invited')} label={INVITED.label} />}
            <div className="lc-side-h" style={{ marginTop: 8 }}>Lịch nhóm</div>
            {GROUP_CALS.filter(f => match(f.label)).map(f => (
              <CalRow key={f.key} color={f.color} checked={checkedMap[f.key]} onToggle={() => onToggle(f.key)} label={f.label} tag={f.tag} />
            ))}
            {colleagues.length > 0 && <div className="lc-side-h" style={{ marginTop: 8 }}>Đồng nghiệp</div>}
            {colleagues.filter(c => match(c.name)).map(c => (
              <CalRow key={c.id} color={c.color} checked={checkedMap['u:' + c.id] !== false} onToggle={() => onToggle('u:' + c.id)} label={c.name} tag="Lịch bận"
                onRemove={() => onRemoveColleague(c.id)} />
            ))}
          </div>
        </div>

        <div className="lc-mini-cal lc-side-card grow">
          <div className="lc-mini-cal-h lc-mini-cal-nav">
            <span><b>{miniTitle.main}</b>{miniTitle.year}</span>
            <button type="button" title="Tháng trước" aria-label="Tháng trước" onClick={() => setMini(m => addMonths(m, -1))}>
              <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round"><path d="M15 18l-6-6 6-6" /></svg>
            </button>
            <button type="button" title="Tháng sau" aria-label="Tháng sau" onClick={() => setMini(m => addMonths(m, 1))}>
              <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round"><path d="M9 18l6-6-6-6" /></svg>
            </button>
          </div>
          <div className="lc-mini-cal-grid" style={{ marginBottom: 2 }}>
            {DOW.map(d => <div key={d} className="lc-mini-cal-dow">{d}</div>)}
          </div>
          <div className="lc-mini-cal-grid">
            {monthGrid(mini).map(d => {
              const cls = d === today ? ' today' : visibleDays.includes(d) ? ' in-week' : ''
              return (
                <button type="button" key={d} className={`lc-mini-cal-day${sameMonth(d, mini) ? '' : ' muted'}${cls}${d === anchor ? ' picked' : ''}`}
                  title={'Đi tới ngày ' + parseISO(d).getDate() + '/' + (parseISO(d).getMonth() + 1)} onClick={() => onPickDate(d)}>
                  {parseISO(d).getDate()}
                </button>
              )
            })}
          </div>
        </div>
      </div>

      {/* Tab Nhiệm vụ */}
      <div className={`lc-cal-sidebar-pane${tab === 'nhiemvu' ? ' active' : ''}`}>
        <TasksPane active={tab === 'nhiemvu'} range={range} today={today} rangeWord={rangeWord} />
      </div>

      {/* Tab Chat */}
      <div className={`lc-cal-sidebar-pane${tab === 'chat' ? ' active' : ''}`}>
        <ChatPane active={tab === 'chat'} />
      </div>

      {/* Tab Tài liệu */}
      <div className={`lc-cal-sidebar-pane${tab === 'taileu' ? ' active' : ''}`}>
        <DocsPane events={events} loading={eventsLoading} error={eventsError} onRetry={onReloadEvents} rangeWord={rangeWord} />
      </div>
    </div>
  )
}
