import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import './Lich.css'
import { useTheme } from '../../hooks/useTheme'
import { CAL_DOW, EVENT_COLORS } from '../../data/lichData'
import CalSidebar from './components/CalSidebar'
import WeekView from './components/WeekView'
import MonthView from './components/MonthView'
import CreateEventModal from './components/CreateEventModal'
import QuickCreatePopover from './components/QuickCreatePopover'
import EventDetailPopover from './components/EventDetailPopover'
import SyncStatus from './components/SyncStatus'
import Dezbot, { loadAiPanelWidth } from './components/Dezbot'
import { useAccess } from '../../services/accessService'
import { useWorkSession } from '../../services/workSession'
import { isAbort } from '../QS/api/http'
import { busy as fetchBusy } from './api'
import { useCalendar, evDay, evKey } from './useCalendar'
import { addDays, addMonths, fmtDayMonth, monthGrid, monthTitle, parseISO, sameMonth, toISO, weekDays } from './lib/lichDate'

const VIEWS = [['day', 'Ngày'], ['week', 'Tuần'], ['month', 'Tháng']]

/* Trạng thái ô đánh dấu ban đầu ở sidebar (khoá = calendar của sự kiện; invited = sự kiện được mời; 'u:<id>' = đồng nghiệp) */
const INITIAL_CHECKED = { me: true, qs: true, finance: true, project: true, hr: true, sales: true, invited: true }
/* Màu khối bận của đồng nghiệp theo thứ tự thêm (bỏ ô "Theo lịch") */
const COLLEAGUE_COLORS = EVENT_COLORS.filter(c => c.color).map(c => c.color)

/* Phân quyền 3 cấp (N21, module lich, tab main): không được xem thì không mở trang */
export default function Lich() {
  const { can } = useAccess()
  if (!can('lich', 'main')) {
    return <div className="lc-page"><div style={{ padding: 24, color: 'var(--text-muted)', fontSize: 13 }}>Tài khoản chưa được cấp quyền xem Lịch. Nhờ quản trị viên cấp quyền.</div></div>
  }
  return <LichPage />
}

/* Giờ thật, cập nhật mỗi phút (vạch giờ hiện tại, ngày hôm nay) */
function useNow() {
  const [now, setNow] = useState(() => new Date())
  useEffect(() => {
    let iv = null
    const t = setTimeout(() => { setNow(new Date()); iv = setInterval(() => setNow(new Date()), 60000) }, 60000 - Date.now() % 60000)
    return () => { clearTimeout(t); if (iv) clearInterval(iv) }
  }, [])
  return now
}

function LichPage() {
  const { can } = useAccess()
  const { me } = useWorkSession()
  const { theme, toggleTheme } = useTheme()
  const [aiOpen, setAiOpen] = useState(false)
  const [aiWidth, setAiWidth] = useState(loadAiPanelWidth)
  const [aiResizing, setAiResizing] = useState(false)

  const now = useNow()
  const today = toISO(now)
  const [view, setView] = useState('week')
  const [anchor, setAnchor] = useState(today)
  const [checked, setChecked] = useState(INITIAL_CHECKED)
  const [colleagues, setColleagues] = useState([]) // [{id, name, color}]
  const [busyList, setBusyList] = useState([])
  const [notice, setNotice] = useState('')
  const [modalOpen, setModalOpen] = useState(false)
  const [detailSel, setDetailSel] = useState(null) // {ev, rect}
  const [quick, setQuick] = useState(null)   // tạo nhanh từ chỗ trống: {seq, date, top, height, rect, title}
  const [preset, setPreset] = useState(null) // dữ liệu mang sang form đầy đủ ("Tùy chọn khác")
  const [editEv, setEditEv] = useState(null) // sự kiện đang sửa bằng form đầy đủ (nút Sửa ở hộp chi tiết)
  const quickSeq = useRef(0)
  const closeQuick = useCallback(() => setQuick(null), [])
  const popRef = useRef(null)

  /* Ngày đang hiện + khoảng tải từ máy chủ (dạng Ngày tải cả tuần để đổi ngày trong tuần không phải tải lại) */
  const weekList = useMemo(() => weekDays(anchor), [anchor])
  const monthList = useMemo(() => monthGrid(anchor), [anchor])
  const days = view === 'day' ? [anchor] : weekList
  const [from, to] = view === 'month' ? [monthList[0], monthList[41]] : [weekList[0], weekList[6]]
  const { events, loading, error, reload, create, update, remove, respond } = useCalendar(from, to)

  /* Lọc theo sidebar: ô của lịch, sự kiện được mời (không phải mình tạo) theo ô "Được mời" */
  const shown = useMemo(() => events.filter(ev => {
    const cal = ev.source === 'sales' ? 'sales' : (ev.calendar || 'me')
    if (checked[cal] === false) return false
    if (ev.source !== 'sales' && !ev.mine && !checked.invited) return false
    return true
  }), [events, checked])
  const visibleDays = view === 'month' ? monthList.filter(d => sameMonth(d, anchor)) : days
  const emptyRange = !loading && !error && !shown.some(ev => visibleDays.includes(evDay(ev)))

  /* Khối bận của đồng nghiệp đang theo dõi (chỉ khung giờ, không có nội dung) */
  const busyIds = colleagues.map(c => c.id).join(',')
  useEffect(() => {
    if (!busyIds) { setBusyList([]); return undefined }
    const ac = new AbortController()
    fetchBusy(from, to, busyIds.split(','), ac.signal).then(
      r => { if (!ac.signal.aborted) setBusyList((r && r.busy) || []) },
      e => { if (!ac.signal.aborted && !isAbort(e)) setNotice('Không tải được lịch bận của đồng nghiệp: ' + (e.message || 'lỗi không rõ')) },
    )
    return () => ac.abort()
  }, [busyIds, from, to])
  const busyShown = useMemo(() => busyList
    .map((b, i) => {
      const c = colleagues.find(x => String(x.id) === String(b.userId))
      return c && checked['u:' + c.id] !== false ? { ...b, key: 'b' + i, color: c.color, name: c.name } : null
    })
    .filter(Boolean), [busyList, colleagues, checked])

  /* Bấm chuột ra ngoài popover (và không phải vào sự kiện) thì đóng chi tiết */
  useEffect(() => {
    if (!detailSel) return undefined
    function onDown(e) {
      if (popRef.current && !popRef.current.contains(e.target) && !e.target.closest('.lc-cal-event, .lc-cmc-chip')) setDetailSel(null)
    }
    document.addEventListener('mousedown', onDown)
    return () => document.removeEventListener('mousedown', onDown)
  }, [detailSel])

  /* Chi tiết luôn lấy bản mới nhất của sự kiện (sau khi trả lời / sửa) */
  const detail = useMemo(() => {
    if (!detailSel) return null
    const k = evKey(detailSel.ev)
    return { ev: events.find(x => evKey(x) === k) || detailSel.ev, rect: detailSel.rect }
  }, [detailSel, events])

  function toggleCal(key) {
    setChecked(prev => ({ ...prev, [key]: prev[key] === false }))
  }

  function addColleague(p) {
    if (!p || colleagues.some(c => c.id === p.id)) return
    const color = COLLEAGUE_COLORS[colleagues.length % COLLEAGUE_COLORS.length]
    setColleagues(list => [...list, { id: p.id, name: p.name, color }])
    setChecked(prev => ({ ...prev, ['u:' + p.id]: true }))
  }
  function removeColleague(id) {
    setColleagues(list => list.filter(c => c.id !== id))
  }

  /* Kéo thả trên lưới: lưu khi thả chuột; lỗi thì useCalendar đã trả sự kiện về chỗ cũ */
  function moveEvent(ev, patch) {
    update(ev, { ...patch, version: ev.updatedAt }).catch(e => setNotice(e.message || 'Không lưu được thay đổi'))
  }

  function openDetail(ev, rect) {
    setQuick(null)
    setDetailSel({ ev, rect })
  }

  function gotoDay(iso) { setAnchor(iso); setView('day') }

  /* Trước / Sau / Hôm nay cho cả 3 dạng xem */
  const step = n => setAnchor(a => (view === 'day' ? addDays(a, n) : view === 'week' ? addDays(a, 7 * n) : addMonths(a, n)))

  /* Tiêu đề kiểu lịch macOS: phần chính đậm + năm nhạt; dạng Ngày có thêm dòng thứ */
  let title
  if (view === 'day') {
    const d = parseISO(anchor)
    title = { main: d.getDate() + ' tháng ' + (d.getMonth() + 1), year: ', ' + d.getFullYear(), sub: CAL_DOW[d.getDay()] }
  } else if (view === 'week') {
    const a = monthTitle(weekList[0]), b = monthTitle(weekList[6])
    title = a.year === b.year
      ? { main: a.main === b.main ? a.main : a.main + ' – ' + b.main.replace('Tháng ', ''), year: a.year }
      : { main: a.main + a.year + ' – ' + b.main, year: b.year }
    title.sub = fmtDayMonth(weekList[0]) + ' – ' + fmtDayMonth(weekList[6])
  } else {
    title = { ...monthTitle(anchor), sub: '' }
  }

  const canCreate = can('lich', 'main', 'create')
  const meName = me ? (me.hoTen || me.name || me.username || '') : ''

  return (
    <div
      className={`lc-page${aiOpen ? ' lc-ai-open' : ''}${aiResizing ? ' lc-ai-resizing' : ''}`}
      style={{ '--ai-panel-width': `${aiWidth}px` }}
    >
      {/* HEADER */}
      <div style={{ height: 64, flex: 'none', borderBottom: '1px solid var(--border)', display: 'flex', alignItems: 'center', padding: '0 var(--page-gutter)', boxSizing: 'border-box', background: 'var(--surface)', gap: 12 }}>
        <div style={{ width: 30, height: 30, borderRadius: 8, background: 'var(--primary-tint)', color: 'var(--primary)', display: 'flex', alignItems: 'center', justifyContent: 'center', flex: 'none' }}>
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect x="3" y="4" width="18" height="18" rx="2" ry="2" /><line x1="16" y1="2" x2="16" y2="6" /><line x1="8" y1="2" x2="8" y2="6" /><line x1="3" y1="10" x2="21" y2="10" /></svg>
        </div>
        <span style={{ fontSize: 14.5, fontWeight: 700 }}>Lịch</span>
        <div style={{ flex: 1 }} />
        <SyncStatus />
        <button title="Chuyển giao diện sáng/tối" onClick={toggleTheme} style={{ width: 34, height: 34, borderRadius: 9, border: '1px solid var(--border)', background: 'var(--surface-alt)', color: 'var(--text-muted)', display: 'flex', alignItems: 'center', justifyContent: 'center', cursor: 'pointer' }}>
          {theme === 'dark'
            ? <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" style={{ display: 'block' }}><circle cx="12" cy="12" r="4" /><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" /></svg>
            : <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" style={{ display: 'block' }}><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79Z" /></svg>}
        </button>
      </div>

      <div style={{ flex: 1, padding: 'var(--page-gutter) var(--page-gutter) 22px', boxSizing: 'border-box', overflow: 'hidden', display: 'flex', flexDirection: 'column', gap: 14, minHeight: 0 }}>

        {/* BODY: 1 khung cửa sổ kiểu lịch macOS — sidebar nền mờ bên trái, thanh công cụ + lưới bên phải */}
        <div className="lc-cal-window">
          <CalSidebar checkedMap={checked} onToggle={toggleCal} colleagues={colleagues} onAddColleague={addColleague} onRemoveColleague={removeColleague}
            meId={me && me.id} meName={meName} anchor={anchor} today={today} visibleDays={days} onPickDate={setAnchor}
            range={{ from, to }} events={events} eventsLoading={loading} eventsError={error} onReloadEvents={reload} />
          <div className="lc-cal-main">
            <div className="lc-cal-toolbar">
              <div className="lc-cal-title">
                <div><b>{title.main}</b>{title.year}</div>
                {title.sub && <span>{title.sub}</span>}
              </div>
              <div className="lc-cal-view-toggle">
                {VIEWS.map(([k, l]) => (
                  <button key={k} className={`lc-cal-view-btn${view === k ? ' active' : ''}`} onClick={() => setView(k)}>{l}</button>
                ))}
              </div>
              <div className="lc-cal-toolbar-r">
                <div className="lc-cal-nav">
                  <button className="lc-cal-icon-btn" title="Trước" aria-label="Trước" onClick={() => step(-1)}><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round"><path d="M15 18l-6-6 6-6" /></svg></button>
                  <button className="lc-cal-today-btn" onClick={() => setAnchor(today)}>Hôm nay</button>
                  <button className="lc-cal-icon-btn" title="Sau" aria-label="Sau" onClick={() => step(1)}><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round"><path d="M9 18l6-6-6-6" /></svg></button>
                </div>
                {canCreate && (
                  <button className="lc-cal-create-btn" onClick={() => { setPreset(null); setModalOpen(true) }}>
                    <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.6" strokeLinecap="round" strokeLinejoin="round"><line x1="12" y1="5" x2="12" y2="19" /><line x1="5" y1="12" x2="19" y2="12" /></svg>
                    Tạo sự kiện
                  </button>
                )}
              </div>
            </div>

            {/* Trạng thái tải: đang tải / lỗi + Thử lại / rỗng; thông báo lỗi khi lưu */}
            {(loading || error || emptyRange || notice) && (
              <div className="lc-cal-status">
                {loading && <span className="lc-cal-status-load">Đang tải lịch...</span>}
                {!loading && error && (
                  <span className="lc-cal-status-err">Không tải được lịch: {error}
                    <button type="button" className="lc-cal-status-btn" onClick={reload}>Thử lại</button>
                  </span>
                )}
                {emptyRange && !notice && (
                  <span>{canCreate ? 'Chưa có sự kiện trong khoảng này. Bấm vào chỗ trống trên lưới hoặc nút Tạo sự kiện để thêm.' : 'Chưa có sự kiện trong khoảng này.'}</span>
                )}
                {notice && (
                  <span className="lc-cal-status-err">{notice}
                    <button type="button" className="lc-cal-status-x" title="Đóng thông báo" aria-label="Đóng thông báo" onClick={() => setNotice('')}>×</button>
                  </span>
                )}
              </div>
            )}

            <WeekView hidden={view === 'month'} days={days} today={today} now={now} events={shown} busy={busyShown}
              onMove={can('lich', 'main', 'edit') ? moveEvent : null} onOpenDetail={openDetail} onGotoDay={gotoDay}
              draft={quick} onDraftChange={patch => setQuick(q => (q ? { ...q, ...patch } : q))}
              onSlotSelect={canCreate ? slot => { setDetailSel(null); setQuick({ ...slot, seq: ++quickSeq.current, title: '' }) } : null} />
            <MonthView hidden={view !== 'month'} days={monthList} anchor={anchor} today={today} now={now} events={shown} onGotoDay={gotoDay} onOpenDetail={openDetail} />
          </div>
        </div>
      </div>

      <CreateEventModal open={modalOpen} onClose={() => { setModalOpen(false); setPreset(null); setEditEv(null) }} onCreate={create} preset={preset}
        editEvent={editEv} onUpdate={(ev, patch) => update(ev, patch)} defaultDate={visibleDays.includes(today) ? today : anchor} />
      {quick && (
        <QuickCreatePopover
          key={quick.seq} slot={quick}
          onChange={patch => setQuick(q => (q ? { ...q, ...patch } : q))}
          onClose={closeQuick}
          onSave={body => create(body).then(ev => { setQuick(null); return ev })}
          onMore={p => { setQuick(null); setPreset(p); setModalOpen(true) }}
        />
      )}
      <EventDetailPopover ref={popRef} detail={detail} onClose={() => setDetailSel(null)}
        onDelete={can('lich', 'main', 'delete') ? ev => remove(ev).then(() => setDetailSel(null)) : null}
        onRespond={(ev, r) => respond(ev, r)}
        onEdit={ev => { setDetailSel(null); setQuick(null); setPreset(null); setEditEv(ev); setModalOpen(true) }}
        canEdit={can('lich', 'main', 'edit')} />

      <Dezbot
        open={aiOpen}
        onToggle={() => setAiOpen(o => !o)}
        onClose={() => setAiOpen(false)}
        onResize={setAiWidth}
        onResizingChange={setAiResizing}
      />
    </div>
  )
}
