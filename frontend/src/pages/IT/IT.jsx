import { useCallback, useEffect, useRef, useState } from 'react'
import { useLocation, useNavigate, useSearchParams } from 'react-router-dom'
import './IT.css'
import { useTheme } from '../../hooks/useTheme'
import { TICKET_GROUPS, IT_STAGES, IT_FLOW_TEMPLATES, statusFromTasks, moveTicketStatus } from '../../data/itData'
import { listTickets, createTicket as apiCreateTicket, updateTicket, listStaff, fileToDataUrl, rolesToServer } from './api'
import FlowBoard from '../../components/kanban/FlowBoard'
import NotifBell from '../../components/ui/NotifBell'
import SidebarToggle from '../../components/ui/SidebarToggle'
import Dezbot, { loadAiPanelWidth } from './components/Dezbot'
import { useAccess } from '../../services/accessService'
import TicketDesk from './components/TicketDesk'
import CreateTicketModal from './components/CreateTicketModal'
import { StatusSwitch } from './components/TicketPane'
import TicketRequestView from './components/TicketRequestView'
import ItConfirm from './components/ItConfirm'

const GROUP = Object.fromEntries(TICKET_GROUPS.map(([k, l, c]) => [k, { label: l, color: c }]))
const POLL_MS = 30000 // hỏi lại danh sách (phiếu Báo lỗi mới, thay đổi của người khác)
const SAVE_DELAY = 400 // gộp các lần sửa bảng liên tiếp thành 1 lệnh gửi
const errMsg = e => (e && e.message) || 'Lỗi không xác định'
/* Bảng xử lý bắt đầu trống: IT tự thêm công việc (không còn dựng sẵn công việc mẫu theo hạng mục, 2026-11-16) */
const tasksOf = t => t.tasks || []
const stagesOf = t => t.stages || IT_STAGES
/* % công việc xong (không tính việc đã hủy) */
function progressOf(tasks, stages) {
  const k = Object.fromEntries(stages.map(s => [s.key, s]))
  const live = tasks.filter(x => !k[x.stage]?.closed)
  return live.length ? Math.round(live.filter(x => k[x.stage]?.done).length / live.length * 100) : 0
}
/* Tài khoản -> người trên bảng xử lý (FlowBoard: name, role, dept) */
const roleLabel = e => (e.dev ? 'Dev' : e.mod ? 'Mod' : e.role === 'admin' ? 'Admin' : e.role === 'super' ? 'Super Admin' : e.role === 'subadmin' ? 'Admin phụ (cũ)' : e.it ? 'Phòng IT' : 'Nhân viên')
/* Màn rộng >= min: phương án B dùng 2 cột; hẹp hơn tự chuyển về phương án A (tab) */
function useWideScreen(minWidth) {
  const [wide, setWide] = useState(() => typeof window !== 'undefined' && window.innerWidth >= minWidth)
  useEffect(() => {
    const mq = window.matchMedia(`(min-width:${minWidth}px)`)
    const on = () => setWide(mq.matches)
    on()
    mq.addEventListener('change', on)
    return () => mq.removeEventListener('change', on)
  }, [minWidth])
  return wide
}

export default function IT() {
  const { theme, toggleTheme } = useTheme()
  const [params, setParams] = useSearchParams()
  const navigate = useNavigate()
  const loc = useLocation()
  const [aiOpen, setAiOpen] = useState(false)
  const [aiWidth, setAiWidth] = useState(loadAiPanelWidth)
  const [aiResizing, setAiResizing] = useState(false)
  // trang IT chỉ còn bàn xử lý yêu cầu (tab main); không được xem theo phân quyền 3 cấp (N21, module it) thì báo chưa có quyền
  const { can } = useAccess()
  const noTab = !can('it', 'main')

  const [tickets, setTicketsState] = useState([])
  const ticketsRef = useRef([])
  const setTickets = useCallback(next => {
    const v = typeof next === 'function' ? next(ticketsRef.current) : next
    ticketsRef.current = v
    setTicketsState(v)
  }, [])
  const [canManageSrv, setCanManage] = useState(false)
  const canManage = canManageSrv && can('it', 'main', 'edit') // máy chủ (phòng IT) + N21 Sửa ở Bảng điều khiển
  const canCreate = can('it', 'main', 'create')
  const [load, setLoad] = useState({ state: 'loading', error: '' }) // loading | ready | error
  const [staff, setStaff] = useState([])
  const [createOpen, setCreateOpen] = useState(false)
  const [toast, setToast] = useState(null)
  const toastTimer = useRef(null)
  const [newId, setNewId] = useState(null)
  const [boardRev, setBoardRev] = useState(0) // tăng để dựng lại bảng (trả quy trình về như cũ)
  const [commentRev, setCommentRev] = useState(0) // tăng khi có thông báo bình luận: khung chi tiết tải lại bình luận
  const [closeAsk, setCloseAsk] = useState(null) // {id, plan}: hỏi lại trước khi chuyển yêu cầu sang Đóng
  const pending = useRef({}) // id -> {patch, prev, timer}: lệnh sửa chờ gửi
  const inflight = useRef({}) // id -> số lệnh đang gửi
  const loaded = useRef(false)

  const showToast = useCallback((msg, ms = 3500) => {
    setToast(msg)
    clearTimeout(toastTimer.current)
    toastTimer.current = setTimeout(() => setToast(null), ms)
  }, [])
  useEffect(() => () => clearTimeout(toastTimer.current), [])

  /* Tải danh sách; yêu cầu đang chờ / đang lưu giữ bản trên máy để không bị bản cũ của máy chủ đè */
  const reload = useCallback(async (initial = false) => {
    if (initial) setLoad({ state: 'loading', error: '' })
    try {
      const r = await listTickets()
      const local = Object.fromEntries(ticketsRef.current.map(t => [t.id, t]))
      const merged = r.tickets.map(t => ((pending.current[t.id] || inflight.current[t.id]) && local[t.id] ? local[t.id] : t))
      if (loaded.current) {
        const added = merged.filter(t => !local[t.id])
        if (added.length) setNewId(added[0].id)
      }
      loaded.current = true
      setTickets(merged)
      setCanManage(r.canManage)
      setLoad({ state: 'ready', error: '' })
    } catch (e) {
      if (initial || !loaded.current) setLoad({ state: 'error', error: errMsg(e) })
    }
  }, [setTickets])

  useEffect(() => {
    reload(true)
    listStaff().then(setStaff).catch(() => setStaff([]))
    const tick = () => { if (!document.hidden && loaded.current) reload() }
    const iv = setInterval(tick, POLL_MS)
    window.addEventListener('focus', tick)
    return () => { clearInterval(iv); window.removeEventListener('focus', tick) }
  }, [reload])
  // rời trang: gửi nốt các lệnh đang chờ
  useEffect(() => () => { Object.keys(pending.current).forEach(id => flushRef.current?.(id)) }, [])

  const boardPeople = staff.map(e => ({ name: e.name, role: roleLabel(e), dept: e.department || 'Khác' }))
  const boardDepts = [...new Set(boardPeople.map(p => p.dept))]
  /* URL /it?ticket=<id> là nguồn sự thật duy nhất cho yêu cầu đang mở */
  const ticketParam = params.get('ticket') || ''
  const boardTicket = ticketParam ? tickets.find(t => String(t.id) === ticketParam) : null
  /* Phương án bố cục trang yêu cầu: a = tab Yêu cầu | Công việc, b = 2 cột Yêu cầu | Công việc, c = kanban + drawer */
  const layoutRaw = params.get('layout') || ''
  const layout = layoutRaw === 'b' || layoutRaw === 'c' ? layoutRaw : 'a'
  const wide = useWideScreen(1440)
  const effLayout = layout === 'b' && !wide ? 'a' : layout
  const layoutSuffix = layout === 'b' || layout === 'c' ? `&layout=${layout}` : ''
  const [tabA, setTabA] = useState('request')
  const [drawerOpen, setDrawerOpen] = useState(true)
  const changeLayout = useCallback(v => {
    setParams(prev => {
      const n = new URLSearchParams(prev)
      if (v === 'a') n.delete('layout')
      else n.set('layout', v)
      return n
    }, { replace: true })
  }, [setParams])
  useEffect(() => { setTabA('request'); setDrawerOpen(true) }, [ticketParam, effLayout])

  const patchLocal = (id, patch) => setTickets(prev => prev.map(x => (x.id === id ? { ...x, ...patch } : x)))

  /* Gửi lệnh sửa đang chờ của 1 yêu cầu. Lỗi: báo + trả yêu cầu về như trước đợt sửa */
  const flush = useCallback(id => {
    const p = pending.current[id]
    if (!p) return
    clearTimeout(p.timer)
    delete pending.current[id]
    inflight.current[id] = (inflight.current[id] || 0) + 1
    updateTicket(id, p.patch)
      .then(t => {
        inflight.current[id]--
        if (!pending.current[id] && !inflight.current[id]) setTickets(prev => prev.map(x => (x.id === t.id ? t : x)))
      })
      .catch(e => {
        inflight.current[id]--
        const q = pending.current[id]
        if (q) { clearTimeout(q.timer); delete pending.current[id] }
        setTickets(prev => prev.map(x => (x.id === p.prev.id ? p.prev : x)))
        setBoardRev(n => n + 1)
        showToast('Không lưu được thay đổi: ' + errMsg(e), 5000)
      })
  }, [setTickets, showToast])
  const flushRef = useRef(flush)
  flushRef.current = flush

  function queueSave(t, patch) {
    const p = pending.current[t.id] || { patch: {}, prev: t }
    clearTimeout(p.timer)
    p.patch = { ...p.patch, ...patch }
    p.timer = setTimeout(() => flush(t.id), SAVE_DELAY)
    pending.current[t.id] = p
  }

  const readOnly = () => { showToast(canManageSrv ? 'Tài khoản chưa được cấp quyền sửa yêu cầu IT' : 'Chỉ phòng IT cập nhật được tiến độ'); setBoardRev(n => n + 1) }

  // Công việc thay đổi -> trạng thái + tiến độ yêu cầu theo bảng; giao diện đổi ngay, gửi máy chủ sau SAVE_DELAY
  function changeTasksOf(ticketId, fn) {
    if (!canManage) { readOnly(); return }
    const t = ticketsRef.current.find(x => x.id === ticketId)
    if (!t) return
    const stages = stagesOf(t)
    const tasks = fn(tasksOf(t))
    const status = statusFromTasks(tasks, stages, t.status)
    const progress = progressOf(tasks, stages)
    patchLocal(t.id, { tasks, status, progress })
    queueSave(t, { tasks, status, progress })
  }
  const changeTasks = fn => { if (boardTicket) changeTasksOf(boardTicket.id, fn) }
  function changeStages(stages) {
    if (!canManage) { readOnly(); return }
    const t = ticketsRef.current.find(x => boardTicket && x.id === boardTicket.id)
    if (!t) return
    const tasks = tasksOf(t)
    const status = statusFromTasks(tasks, stages, t.status)
    const patch = status !== t.status ? { stages, status, progress: progressOf(tasks, stages) } : { stages }
    patchLocal(t.id, patch)
    queueSave(t, patch)
  }

  /* Đổi trạng thái bằng kéo thẻ sang cột khác (hoặc ô Trạng thái ở hộp chi tiết): dời công việc cho khớp cột đích
     (moveTicketStatus), giao diện đổi ngay, lưu qua queueSave; lỗi lưu thì flush trả về + báo. Sang Đóng phải hỏi lại. */
  function moveTicket(id, to, confirmed = false) {
    if (!canManage) { readOnly(); return }
    const t = ticketsRef.current.find(x => x.id === id)
    if (!t || t.status === to || !GROUP[to]) return
    const plan = moveTicketStatus(t, to, stagesOf(t))
    if (plan.error) { showToast(plan.error, 5000); return }
    if (to === 'dong' && !confirmed) { setCloseAsk({ id, plan }); return }
    const patch = plan.tasks ? { tasks: plan.tasks, status: plan.status, progress: plan.progress } : { status: plan.status, progress: plan.progress }
    patchLocal(t.id, patch)
    queueSave(t, patch)
    showToast(`Đã chuyển #${t.id} sang ${GROUP[to].label}` + (plan.moved ? ` · ${plan.moved} công việc sang "${plan.stage.label}"` : ''))
  }
  const closeAskTicket = closeAsk && tickets.find(t => t.id === closeAsk.id)
  const cancelClose = useCallback(() => setCloseAsk(null), [])

  /* Bấm yêu cầu = mở thẳng bảng xử lý (URL /it?ticket=<id>); IT mở = đã tiếp nhận (đánh dấu khi boardTicket xuất hiện) */
  const openTicket = useCallback(t => {
    if (!t) return
    const target = String(t.id)
    if (ticketParam === target) return
    navigate({ pathname: '/it', search: `?ticket=${encodeURIComponent(target)}${layoutSuffix}` }, { state: { itFromList: true } })
  }, [navigate, ticketParam, layoutSuffix])
  const closeBoard = useCallback(() => {
    if (loc.state && loc.state.itFromList) navigate(-1)
    else navigate('/it', { replace: true })
  }, [loc.state, navigate])

  const receivedTried = useRef(new Set())
  const markReceived = useCallback(t => {
    if (!canManage || !t || t.received || receivedTried.current.has(t.id)) return
    receivedTried.current.add(t.id)
    patchLocal(t.id, { received: true })
    updateTicket(t.id, { received: true }).catch(() => {
      receivedTried.current.delete(t.id)
      patchLocal(t.id, { received: false })
    })
  }, [canManage]) // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    if (boardTicket) markReceived(boardTicket)
  }, [boardTicket && boardTicket.id, markReceived]) // eslint-disable-line react-hooks/exhaustive-deps

  /* URL ticket không hợp lệ / không tìm thấy / yêu cầu bị xoá khi đang mở: toast + về lại danh sách */
  useEffect(() => {
    if (load.state !== 'ready' || !ticketParam) return
    const ok = /^[1-9]\d*$/.test(ticketParam) && ticketsRef.current.some(t => String(t.id) === ticketParam)
    if (!ok) {
      showToast(`Không tìm thấy yêu cầu #${ticketParam} hoặc bạn không có quyền xem`)
      navigate('/it', { replace: true })
    }
  }, [ticketParam, load.state, tickets, navigate, showToast])

  /* Thông báo it_* trên chuông: mở yêu cầu + cập nhật URL (push để Back về danh sách) */
  function onNotif(n) {
    if (!/^it_/.test((n && n.kind) || '') || n.refId == null) return false
    if (n.kind === 'it_comment') setCommentRev(x => x + 1)
    const target = String(n.refId)
    const go = () => {
      if (ticketParam !== target) navigate({ pathname: '/it', search: `?ticket=${encodeURIComponent(target)}${layoutSuffix}` }, { state: { itFromList: true } })
    }
    const t = ticketsRef.current.find(x => String(x.id) === target)
    if (t) { go(); return true }
    reload().then(() => {
      const u = ticketsRef.current.find(x => String(x.id) === target)
      if (u) go()
      else {
        showToast(`Không tìm thấy yêu cầu #${n.refId}`)
        if (ticketParam) navigate('/it', { replace: true })
      }
    })
    return true
  }

  async function createTicket(data) {
    const images = await Promise.all(data.images.map(async im => ({ name: im.name, data: await fileToDataUrl(im.file) })))
    const t = await apiCreateTicket({
      title: data.issue, desc: data.desc, priority: data.priority, category: data.category,
      deadline: data.deadline || '', roles: rolesToServer(data.roles), images, source: 'manual',
    })
    data.images.forEach(im => { try { URL.revokeObjectURL(im.url) } catch { /* bỏ qua */ } })
    setTickets(prev => [t, ...prev.filter(x => x.id !== t.id)])
    setCreateOpen(false)
    setNewId(t.id)
    navigate({ pathname: '/it', search: `?ticket=${encodeURIComponent(t.id)}${layoutSuffix}` }, { state: { itFromList: true } })
    const notified = [...new Set(data.roles.flatMap(r => r.people))]
    showToast(`Đã tạo yêu cầu #${t.id}${notified.length ? ` · đã gửi thông báo tới ${notified.join(', ')}` : ''}`)
  }

  const boardStages = boardTicket ? stagesOf(boardTicket) : []
  const boardTasks = boardTicket ? tasksOf(boardTicket) : []
  const boardStageByKey = Object.fromEntries(boardStages.map(s => [s.key, s]))
  const boardLive = boardTasks.filter(x => !boardStageByKey[x.stage]?.closed)

  return (
    <div
      className={`it-page${aiOpen ? ' it-ai-open' : ''}${aiResizing ? ' it-ai-resizing' : ''}`}
      style={{ '--ai-panel-width': `${aiWidth}px` }}
    >
      <div className="it-header">
        <SidebarToggle className="it-header-icon">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect x="2" y="4" width="20" height="14" rx="2" /><line x1="8" y1="21" x2="16" y2="21" /><line x1="12" y1="17" x2="12" y2="21" /></svg>
        </SidebarToggle>
        <span className="it-header-name">IT</span>
        <span className="it-header-sub">Bàn xử lý yêu cầu</span>
        <NotifBell onOpen={onNotif} />
        <button className="it-theme-toggle" title={theme === 'dark' ? 'Chuyển giao diện sáng' : 'Chuyển giao diện tối'} aria-label="Chuyển giao diện sáng / tối" onClick={toggleTheme}>
          {theme === 'dark'
            ? <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><circle cx="12" cy="12" r="4" /><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" /></svg>
            : <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79Z" /></svg>}
        </button>
      </div>

      {noTab && (
        <div className="it-scroll it-z">
          <div className="it-state">
            <span className="it-state-ic"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect x="3" y="11" width="18" height="11" rx="2" /><path d="M7 11V7a5 5 0 0 1 10 0v4" /></svg></span>
            <b>Chưa có quyền xem trang IT</b>
            <span>Nhờ quản trị viên cấp quyền cho tài khoản này.</span>
          </div>
        </div>
      )}
      {/* Bảng điều khiển = bàn xử lý yêu cầu: hàng đợi | danh sách / bảng; bấm yêu cầu mở thẳng bảng xử lý */}
      <div className="it-scroll it-z it-fill" style={noTab || boardTicket ? { display: 'none' } : undefined}>
        {load.state === 'loading' && <div className="it-state"><b>Đang tải danh sách yêu cầu…</b></div>}
        {load.state === 'error' && (
          <div className="it-state err">
            <span className="it-state-ic"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><circle cx="12" cy="12" r="9" /><path d="M12 8v5M12 16h.01" /></svg></span>
            <b>Không tải được danh sách yêu cầu</b>
            <span>{load.error}. Kiểm tra kết nối mạng rồi thử lại.</span>
            <button type="button" className="it-btn" onClick={() => reload(true)}>Thử lại</button>
          </div>
        )}
        {load.state === 'ready' && (
          <TicketDesk tickets={tickets} canManage={canManageSrv} selectedId={null} highlightId={newId} onOpen={openTicket}
            onMove={canManage ? moveTicket : undefined} onCreate={canCreate ? () => setCreateOpen(true) : undefined} />
        )}
      </div>

      {boardTicket && can('it', 'main') && (
        <FlowBoard
          key={boardTicket.id + ':' + boardRev}
          open
          variant="page"
          backLabel="Danh sách yêu cầu"
          onClose={closeBoard}
          accent="var(--dash-accent)"
          kicker={`Yêu cầu #${boardTicket.id} · ${boardTicket.createdByName || 'Không rõ'}${canManage ? '' : ' · chỉ xem'}`}
          title={boardTicket.issue}
          itemNoun="công việc"
          codePrefix={`#${boardTicket.id}`}
          codeSep="."
          stages={boardStages}
          onStagesChange={changeStages}
          templates={IT_FLOW_TEMPLATES}
          people={boardPeople}
          depts={boardDepts}
          items={boardTasks}
          onItemsChange={changeTasks}
          className={effLayout === 'b' ? 'it-fb-split' : ''}
          columnMin={effLayout === 'b' ? 230 : 250}
          headerExtra={(
            <div className="fb-extra">
              <StatusSwitch ticket={boardTicket} onMove={canManage ? to => moveTicket(boardTicket.id, to) : undefined} />
              {effLayout === 'c' && !drawerOpen && (
                <button type="button" className="fb-btn" onClick={() => setDrawerOpen(true)} title="Mở thông tin & bình luận">Yêu cầu</button>
              )}
            </div>
          )}
          tabs={effLayout === 'a' ? [{ key: 'request', label: 'Yêu cầu' }, { key: 'work', label: 'Công việc', badge: `${boardLive.length}` }] : undefined}
          tab={effLayout === 'a' ? tabA : undefined}
          onTab={effLayout === 'a' ? setTabA : undefined}
          pane={effLayout === 'a' ? <TicketRequestView ticket={boardTicket} commentRev={commentRev} mode="split" /> : undefined}
          paneVisible={effLayout !== 'a' || tabA === 'request'}
          side={effLayout === 'b' ? <div className="it-rq-side"><TicketRequestView ticket={boardTicket} commentRev={commentRev} mode="tabs" /></div> : undefined}
          drawer={effLayout === 'c' && drawerOpen ? <TicketRequestView ticket={boardTicket} commentRev={commentRev} mode="tabs" onClose={() => setDrawerOpen(false)} /> : undefined}
        />
      )}
      {closeAskTicket && <div className="it-z">
        <ItConfirm title={`Đóng yêu cầu #${closeAskTicket.id}?`} okLabel="Đóng yêu cầu" danger onCancel={cancelClose}
          onOk={() => { setCloseAsk(null); moveTicket(closeAskTicket.id, 'dong', true) }}>
          Yêu cầu <b>#{closeAskTicket.id} "{closeAskTicket.issue}"</b> sẽ chuyển sang Đóng (huỷ, không xử lý tiếp).
          {closeAsk.plan.moved > 0 && <small>{closeAsk.plan.moved} công việc trên bảng xử lý sẽ chuyển sang công đoạn "{closeAsk.plan.stage.label}".</small>}
        </ItConfirm>
      </div>}
      {import.meta.env.DEV && boardTicket && can('it', 'main') && (
        <div className="it-layout-dev" role="group" aria-label="Phương án bố cục (chỉ hiện khi chạy dev)">
          <span>Bố cục thử</span>
          {[['a', 'A · Tab'], ['b', 'B · 2 cột'], ['c', 'C · Drawer']].map(([k, label]) => (
            <button type="button" key={k} className={layout === k ? 'on' : ''} onClick={() => changeLayout(k)}>{label}</button>
          ))}
        </div>
      )}
      <CreateTicketModal open={createOpen} staff={staff} onClose={() => setCreateOpen(false)} onCreate={createTicket} />
      {toast && <div className="it-toast" role="status">{toast}</div>}

      <Dezbot
        open={aiOpen}
        tickets={tickets}
        canManage={canManage}
        onOpen={() => setAiOpen(true)}
        onClose={() => setAiOpen(false)}
        onResize={setAiWidth}
        onResizingChange={setAiResizing}
      />
    </div>
  )
}
