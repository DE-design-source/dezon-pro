import { useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import './Marketing.css'
import { useTheme } from '../../hooks/useTheme'
import { MAIN_TABS } from '../../data/marketingData'
import { usePageTabsHidden, useTabFallback } from '../../hooks/usePageTabs'
import AdsSpendTab from './components/AdsSpendTab'
import Dezbot, { loadAiPanelWidth } from './components/Dezbot'
import { useAccess } from '../../services/accessService'
import { useWorkSession } from '../../services/workSession'
import { readViewAs } from '../QS/api/http'
import { getMktTask, isMktAdmin, listMktAccounts, restoreMktTask, workMktTask } from './api'
import SidebarToggle from '../../components/ui/SidebarToggle'
import { notifPath } from '../../components/ui/NotifBell'
import {
  K, PAL, UI0, active, allowedTabsForRole, applyReal, fullOf, loadMktState, saveMktState,
} from './lib/mktEngine'
import { useMktTasks } from './lib/useMktTasks'
import { GONE, useMktTask } from './lib/useMktTask'
import { useMktStatus } from './lib/useMktStatus'
import { useNotifs } from './lib/useNotifs'
import { ONLY_ADMIN, pausedOf } from './lib/taskModel'
import { BellIcon } from './components/MktCommon'
import MktTasksTab from './components/MktTasksTab'
import MktPerfTab from './components/MktPerfTab'
import MktCostTab from './components/MktCostTab'
import MktStaffTab from './components/MktStaffTab'
import MktTaskDrawer from './components/MktTaskDrawer'
import MktStatusDialog from './components/MktStatusDialog'
import { NowBar } from './components/MktTimer'
import { CreateTaskDialog, DeleteTaskDialog, NotifPopover, Toast } from './components/MktModals'

/* Nhớ tab đang mở trong phiên (sessionStorage 'mk-nav-shell'), giữ nguyên cấu trúc cũ của Marketing.jsx */
const NAV_KEY = 'mk-nav-shell'
const readMkNav = () => { try { const v = JSON.parse(sessionStorage.getItem(NAV_KEY) || 'null'); return v && typeof v === 'object' && !Array.isArray(v) ? v : {} } catch { return {} } }
const writeMkNav = v => { try { sessionStorage.setItem(NAV_KEY, JSON.stringify(v)) } catch { /* bỏ qua */ } }
function navInit() {
  const v = readMkNav()
  const panel = typeof v.panel === 'string' && MAIN_TABS.some(t => t.id === v.panel) ? v.panel : 'tasks'
  return { panel }
}

const NO_TASK = 'Không tìm thấy việc này, có thể đã bị xoá hoặc bạn không có quyền xem'
const ARTIFACT_TABS = new Set(['tasks', 'perf', 'cost', 'staff'])

const plusIcon = (size, stroke = 'currentColor') => (
  <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke={stroke} strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round"><line x1="12" y1="5" x2="12" y2="19" /><line x1="5" y1="12" x2="19" y2="12" /></svg>
)

/* Ô nhập đổi tên tab (renameMktTab): tự focus + bôi đen khi xuất hiện */
function TabRenameInput({ value, onChange, onCommit }) {
  const ref = useRef(null)
  useEffect(() => { ref.current.focus(); ref.current.select() }, [])
  return (
    <input
      ref={ref}
      type="text"
      value={value}
      onChange={e => onChange(e.target.value)}
      onClick={e => e.stopPropagation()}
      onKeyDown={e => { if (e.key === 'Enter' || e.key === 'Escape') onCommit() }}
      onBlur={onCommit}
      style={{ width: 110, fontSize: 13, fontFamily: 'inherit', border: '1px solid var(--marketing)', borderRadius: 6, padding: '3px 6px', background: 'var(--surface)', color: 'var(--text)' }}
    />
  )
}

export default function Marketing() {
  const { theme, toggleTheme } = useTheme()

  /* ---- Dữ liệu artifact (nhiệm vụ, hiệu suất, chi phí, nhân sự & thiết lập) ---- */
  const [state, setState] = useState(() => {
    const s = loadMktState()
    return { ...s, ui: { ...UI0, ...(s.ui || {}) } }
  })
  const [, setTick] = useState(0)
  const [creating, setCreating] = useState(false)
  const [openId, setOpenId] = useState(null)
  const [deleting, setDeleting] = useState(null)
  const [popOpen, setPopOpen] = useState(false)
  const bellRef = useRef(null)
  const popRef = useRef(null)
  const [toast, setToast] = useState('')
  const toastTimer = useRef(null)
  const say = msg => {
    clearTimeout(toastTimer.current)
    setToast(msg)
    toastTimer.current = setTimeout(() => setToast(''), 4000)
  }
  const [undos, setUndos] = useState([])   // việc vừa xoá còn hoàn tác được: {id, title, at (lúc xoá)}
  const undoTimers = useRef({})
  const holdUndo = (x, ms) => {
    clearTimeout(undoTimers.current[x.id])
    setUndos(l => [...l.filter(y => y.id !== x.id), x])
    undoTimers.current[x.id] = setTimeout(() => setUndos(l => l.filter(y => y.id !== x.id)), ms)
  }
  // phần khôi phục theo bản mẫu mà máy chủ chưa có
  const soon = () => say('Phần này mới có giao diện, chưa lưu được')
  const [askClose, setAskClose] = useState('')   // đóng ngăn chi tiết khi còn phần chưa lưu: 'nop' = sản phẩm đang soạn, 'duyet' = lý do trả lại / link bài, 'sua' = thông tin việc
  const dirty = useRef({})
  const openRef = useRef(null)
  openRef.current = openId

  useEffect(() => { saveMktState(state) }, [state])
  useEffect(() => {
    const id = setInterval(() => setTick(t => t + 1), 30000)
    return () => clearInterval(id)
  }, [])

  /* ---- Tab chính / chỉnh sửa menu (giữ nguyên hành vi của Marketing.jsx gốc) ---- */
  const customTabCounter = useRef(1)
  const [tabs, setTabs] = useState(MAIN_TABS)
  const [nav0] = useState(navInit)
  const [panel, setPanel] = useState(nav0.panel)
  const [editingTabs, setEditingTabs] = useState(false)
  const [hiddenTabs, setHiddenTabs] = useState([])
  const [renaming, setRenaming] = useState(null)
  const [addingTab, setAddingTab] = useState(false)
  const [newTabName, setNewTabName] = useState('')
  const newTabRef = useRef(null)

  useEffect(() => { writeMkNav({ panel }) }, [panel])
  useEffect(() => { if (addingTab) newTabRef.current?.focus() }, [addingTab])

  /* ---- Dezbot (giữ nguyên component có sẵn) ---- */
  const [aiOpen, setAiOpen] = useState(false)
  const [aiWidth, setAiWidth] = useState(loadAiPanelWidth)
  const [aiResizing, setAiResizing] = useState(false)

  /* ---- Phân quyền 3 cấp + vai trò xem của artifact ---- */
  const acc = useAccess()
  const mk = (t, a) => acc.can('marketing', t, a)
  /* Tài khoản thật: chỉ admin (admin, subadmin, super) thấy ô Xem với vai trò và nút Tạo task. Danh sách người trong ô chọn
     và Người thực hiện = tài khoản phòng Marketing của công ty; chưa tải được (super chưa chọn công ty, lỗi) thì dùng nhân sự mẫu. */
  const ss = useWorkSession()
  const acct = ss.auth === 'ready' ? ss.me : null
  const isAdminAcc = !!acct && isMktAdmin(acct.role)
  const myId = acct ? 'u:' + String(acct.username || '').toLowerCase() : ''
  const [mktAcc, setMktAcc] = useState(null)
  useEffect(() => {
    if (!acct) return undefined
    let off = false
    listMktAccounts({ admin: isAdminAcc, ctId: ss.congTy && ss.congTy.id }).then(l => { if (!off) setMktAcc(l) }, () => { if (!off) setMktAcc(null) })
    return () => { off = true }
  }, [acct && acct.id, ss.congTy && ss.congTy.id])   // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    if (!mktAcc) return
    setState(prev => {
      const have = new Set(prev.staff.map(x => x.id))
      // tài khoản thật đã rời phòng / khoá / thuộc công ty khác: bỏ khỏi danh sách (task cũ vẫn giữ id)
      const staff = prev.staff.filter(x => !x.real || mktAcc.some(a => a.id === x.id)).map(x => {
        const a = mktAcc.find(y => y.id === x.id)
        return a && (x.name !== a.name || x.role !== a.role) ? { ...x, name: a.name, full: a.name, ab: a.ab, role: a.role } : x
      })
      mktAcc.forEach((a, i) => {
        if (!have.has(a.id)) staff.push({ id: a.id, name: a.name, full: a.name, ab: a.ab, pos: a.pos, team: 'ALL', role: a.role, sal: 0, hist: {}, does: '', c: PAL[i % PAL.length], real: true })
      })
      const inList = id => mktAcc.some(a => a.id === id)
      const meId = isAdminAcc && inList(prev.ui.me) ? prev.ui.me : myId
      const same = staff.length === prev.staff.length && staff.every((x, i) => x === prev.staff[i]) && meId === prev.ui.me
      return same ? prev : { ...prev, staff, ui: { ...prev.ui, me: meId, open: meId === prev.ui.me ? prev.ui.open : null } }
    })
  }, [mktAcc, myId, isAdminAcc])
  // nhân viên: luôn xem bằng chính tài khoản, kể cả khi danh sách chưa tải xong hoặc tải lỗi (không dùng ui.me cũ trong trình duyệt)
  useEffect(() => {
    if (acct && !isAdminAcc && myId) setState(prev => (prev.ui.me === myId ? prev : { ...prev, ui: { ...prev.ui, me: myId, open: null } }))
  }, [acct && acct.id, isAdminAcc, myId])   // eslint-disable-line react-hooks/exhaustive-deps
  const realStaff = mktAcc ? state.staff.filter(x => mktAcc.some(a => a.id === x.id)) : null
  // tài khoản không thuộc phòng Marketing: không rơi về nhân sự mẫu đầu tiên (Head), xem như chính mình với vai trò theo tài khoản
  const selfOf = role => ({ id: myId, name: acct.hoTen || acct.username, full: acct.hoTen || acct.username, pos: role === 'head' ? 'Admin' : 'Nhân viên', role, team: 'ALL' })
  const me = acct && !isAdminAcc
    ? { ...(state.staff.find(s => s.id === myId) || selfOf('prod')), role: 'prod' }
    : state.staff.find(s => s.id === state.ui.me) || (mktAcc && acct ? selfOf('head') : state.staff[0])
  const isHead = me?.role === 'head'
  const allowedByRole = allowedTabsForRole(me?.role)

  const tabLabel = id => (tabs.find(t => t.id === id) || { label: id }).label
  const isBuiltIn = id => MAIN_TABS.some(t => t.id === id)
  // Nhân sự & thiết lập: máy chủ cho người có ô Tạo của Nhiệm vụ hoặc người có ô Xem của tab; vai trò chỉ lọc khi quản trị đang "Xem với vai trò"
  const staffOk = (mk('staff', 'view') || (mk('tasks', 'view') && mk('tasks', 'create'))) && (!isAdminAcc || allowedByRole.includes('staff'))
  const tabOk = id => !isBuiltIn(id) || (id === 'staff' ? staffOk :
    (id === 'cost' ? true : mk(id === 'perf' ? 'tasks' : id, 'view')) &&
    allowedByRole.includes(id)
  )
  /* ---- Việc thật của tab Nhiệm vụ: máy chủ trả canCreate = có ô Tạo ở phân quyền ---- */
  // công ty đang làm việc như máy chủ hiểu: "Xem như" trước, rồi công ty của tài khoản (ss.congTy rỗng khi super xem công ty khác)
  const coId = acct ? readViewAs() || acct.congTyId || '' : ''
  const needCompany = !!acct && !coId
  const canTasks = !!acct && acc.ready && mk('tasks', 'view') && !needCompany
  const box = useMktTasks(canTasks ? `${acct.id}|${coId}` : '')
  const canCreate = canTasks && !!box.data && box.data.canCreate
  const canApprove = canTasks && !!box.data && box.data.canApprove   // duyệt, trả lại: chỉ tài khoản quản trị
  /* Việc mở từ deep link có thể nằm ngoài danh sách đã tải (cap 2000): giữ bản chi tiết đã xác thực theo ID. */
  const [extraTask, setExtraTask] = useState(null)
  const openTask = (openId && box.data && box.data.tasks.find(t => t.id === openId)) || (openId && extraTask && extraTask.id === openId ? extraTask : null)
  const taskBox = useMktTask(openTask ? openTask.id : null, openTask ? openTask.updatedAt : '', box.changed, () => {
    if (extraTask && extraTask.id === openId) { setExtraTask(null); say(GONE) }
    box.reload(true)
  })
  const loginName = myId.slice(2)
  const status = useMktStatus({ me: acct ? acct.id : '', openId: openTask ? openTask.id : null, taskBox, box, say })
  const running = (canTasks && box.data && box.data.running) || null
  // điểm đang áp dụng tháng này ở máy chủ; Buổi quay chưa có ở máy chủ nên lấy bản trong trình duyệt
  const pointsOf = id => {
    const t = ((box.data && box.data.types) || []).find(x => x.id === id)
    return t && t.points != null ? t.points : K(state, id)
  }
  const runRow = running && box.data.tasks.find(t => t.id === running.taskId)
  const runTask = runRow ? { ...runRow, runningAt: running.startedAt } : null
  const paused = canTasks && box.data ? pausedOf(box.data.tasks, loginName, running && running.taskId) : []
  // bấm giờ nhanh ở danh sách và thanh bấm giờ
  const working = useRef(false)
  const quickWork = (id, kind) => {
    if (working.current) return
    working.current = true
    workMktTask(id, kind).then(box.changed, e => { say(e.message || 'Không thực hiện được'); box.reload(true) })
      .finally(() => { working.current = false })
  }
  /* ---- Xoá việc, hoàn tác; việc đang mở bị người khác xoá thì đóng ngăn ---- */
  const tried = useRef({})   // mã việc -> việc đã gửi lệnh xoá mà mất phản hồi: có thể máy chủ đã xoá
  const deleteTask = () => {
    const { id, title, updatedAt } = deleting
    const x = tried.current[id] || { id, title, at: Date.now() }   // gửi lại thì tính từ lần gửi đầu
    setDeleting(null)
    if (id !== openId) return
    taskBox.remove(updatedAt).then(() => {
      box.removed(id)
      if (openRef.current === id) { nextId.current = null; dropTask() }
      delete tried.current[id]
      holdUndo({ id, title, at: Date.now() }, 10000)
    }, e => {
      if (!e.status || e.status >= 500) { tried.current[id] = x; box.reload(true) }
      if (e.status !== 404 || !tried.current[id]) say(e.message || 'Không xóa được')
    })
  }
  const undoDelete = x => {
    clearTimeout(undoTimers.current[x.id])
    setUndos(l => l.filter(y => y.id !== x.id))
    restoreMktTask(x.id).then(t => { delete tried.current[x.id]; box.changed(t); say('Đã hoàn tác') }, e => {
      say(`Không hoàn tác được: ${e.message || 'lỗi không rõ'}`)
      // mất mạng, máy chủ lỗi: máy chủ còn nhận trong 30 giây từ lúc xoá, để bấm lại được
      const left = x.at + 28000 - Date.now()
      if (![403, 404, 409].includes(e.status) && left > 0) holdUndo(x, left)
    })
  }
  useEffect(() => { setDeleting(null) }, [openId])
  const gone = !!openId && box.status === 'ready' && !openTask
  useEffect(() => {
    if (!gone) return
    const mine = tried.current[openId]
    nextId.current = null
    dropTask()
    if (mine && Date.now() - mine.at < 28000) holdUndo(mine, Math.min(10000, mine.at + 28000 - Date.now()))
    else say(GONE)
  }, [gone])   // eslint-disable-line react-hooks/exhaustive-deps

  const nextId = useRef(null)   // việc mở tiếp khi ngăn đang mở đóng xong (bấm thông báo lúc còn phần chưa lưu)
  const dropTask = () => { dirty.current = {}; setAskClose(''); setOpenId(nextId.current); nextId.current = null }
  const closing = useRef(0)
  const closeTask = async (next = null) => {
    const my = ++closing.current
    nextId.current = next
    if (dirty.current.nop) { setAskClose('nop'); return }
    if (dirty.current.duyet) { setAskClose('duyet'); return }
    // chữ đang gõ lưu khi rời ô: rời ô rồi chờ lưu xong, quá 3 giây thì hỏi
    if (document.activeElement && document.activeElement.closest('.mk-dr')) document.activeElement.blur()
    if (dirty.current.sua) await Promise.race([taskBox.settled(), new Promise(r => setTimeout(r, 3000))])
    if (my !== closing.current || openRef.current !== openId) return
    const left = ['nop', 'duyet', 'sua'].find(k => dirty.current[k])   // trong lúc chờ có thể đã gõ tiếp ô khác
    if (left) setAskClose(left)
    else dropTask()
  }

  /* ---- Chuông và /marketing?task=<mã> (chuông trang khác): sang tab Nhiệm vụ, mở đúng việc ---- */
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const notifs = useNotifs(acct ? acct.id : '', popOpen)
  const showing = useRef(0)
  const showTask = async raw => {
    const id = Number(raw)
    const valid = /^[1-9][0-9]{0,14}$/.test(String(raw || ''))
    const my = ++showing.current
    const has = d => !!d && d.tasks.some(t => t.id === id)
    let error = ''
    let loaded = null
    if (tabOk('tasks')) goToTab('tasks')
    if (!canTasks) {
      say(needCompany ? 'Chọn công ty (Xem như công ty) để xem việc Marketing.' : 'Bạn không có quyền xem việc Marketing')
      return
    }
    if (!valid) error = NO_TASK
    else if (box.data && has(box.data)) {
      box.reload(true)
      if (openId === id) taskBox.reload(true)
    } else {
      const r = await box.reload(!!box.data)
      // trong lúc chờ đã bấm thông báo khác hoặc tự mở / đóng việc: theo lần bấm sau
      if (my !== showing.current || openRef.current !== openId) return
      if (r.data && has(r.data)) {
        // vừa tải lại danh sách và có việc
      } else {
        /* Ngoài danh sách giới hạn hoặc danh sách lỗi: xác thực qua API nguồn tra theo ID. */
        try {
          const detail = await getMktTask(id)
          if (my !== showing.current || openRef.current !== openId) return
          if (detail && detail.id === id) loaded = detail
          else error = NO_TASK
        } catch (e) {
          if (my !== showing.current || openRef.current !== openId) return
          error = e.status === 404 ? NO_TASK : e.status === 403 ? 'Bạn không có quyền xem việc này' : `Không mở được việc: ${e.message || 'lỗi kết nối'}`
        }
      }
    }
    if (my !== showing.current || openRef.current !== openId) return
    if (error) say(error)
    else {
      setExtraTask(loaded && loaded.id === id ? loaded : null)
      if (openId && openId !== id && Object.values(dirty.current).some(Boolean)) closeTask(id)
      else setOpenId(id)
    }
  }
  const pickNotif = n => {
    setPopOpen(false)
    notifs.read(n)
    if (/^mk_/.test(n.kind || '') && n.refId) showTask(n.refId)
    else navigate(notifPath(n))
  }
  const linked = params.get('task')
  const linkReady = !!acct && acc.ready && (!canTasks || box.status === 'ready' || box.status === 'error')
  useEffect(() => {
    if (!linked || !linkReady) return
    setParams(p => { const n = new URLSearchParams(p); n.delete('task'); return n }, { replace: true })
    showTask(linked)
  }, [linked, linkReady])   // eslint-disable-line react-hooks/exhaustive-deps
  const denied = MAIN_TABS.map(t => t.id).filter(id => !tabOk(id))
  const noTab = acc.ready && denied.length === MAIN_TABS.length && !tabs.some(t => t.custom && !t.hidden)
  const show = id => panel === id && tabOk(id)

  const tabHiddenUser = usePageTabsHidden('/marketing')
  const deniedKey = denied.join(',')
  const tabHidden = useMemo(
    () => (deniedKey ? [...tabHiddenUser, ...deniedKey.split(',')] : tabHiddenUser),
    [tabHiddenUser, deniedKey],
  )
  useTabFallback(tabHidden, panel, tabs.filter(t => !t.hidden).map(t => t.id), id => setPanel(id))

  /* ---- Đóng ngăn chi tiết bằng phím Esc (hộp Tạo task tự nghe Esc để hỏi lại khi đang nhập dở) ---- */
  useEffect(() => {
    const onKey = e => {
      if (e.key !== 'Escape') return
      if (addingTab) { setAddingTab(false); setNewTabName(''); return }
      if (popOpen) { setPopOpen(false); return }
      if (deleting) { setDeleting(null); return }
      if (status.ask) return   // hộp đổi trạng thái tự nghe Esc
      // lịch đang mở thì Esc chỉ đóng lịch
      if (creating || document.querySelector('.mk-dr .dp-pop')) return
      if (askClose) setAskClose('')
      else closeTask()
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  })
  useEffect(() => {
    if (!popOpen) return undefined
    const onDown = e => { if (!popRef.current.contains(e.target) && !bellRef.current.contains(e.target)) setPopOpen(false) }
    document.addEventListener('mousedown', onDown)
    return () => document.removeEventListener('mousedown', onDown)
  }, [popOpen])
  useEffect(() => () => { clearTimeout(toastTimer.current); Object.values(undoTimers.current).forEach(clearTimeout) }, [])

  /* ---- Chuyển tab / chỉnh sửa menu ---- */
  function goToTab(name) {
    setPanel(name)
    setState(prev => ({ ...prev, ui: { ...prev.ui, tab: name, salShow: false } }))
  }
  function handleTabClick(t) {
    if (editingTabs) {
      if (!renaming || renaming.id !== t.id) setRenaming({ id: t.id, value: t.label })
      return
    }
    goToTab(t.id)
  }
  function commitRename() {
    if (!renaming) return
    const val = renaming.value.trim() || tabLabel(renaming.id)
    setTabs(prev => prev.map(t => (t.id === renaming.id ? { ...t, label: val } : t)))
    setRenaming(null)
  }
  function removeTab(tabId) {
    const visible = tabs.filter(t => !t.hidden)
    if (visible.length <= 1) return
    const wasActive = panel === tabId
    setTabs(prev => prev.map(t => (t.id === tabId ? { ...t, hidden: true } : t)))
    setHiddenTabs(prev => [...prev, tabId])
    if (renaming && renaming.id === tabId) setRenaming(null)
    if (wasActive) {
      const next = visible.find(t => t.id !== tabId)
      if (next) goToTab(next.id)
    }
  }
  function restoreTab(tabId) {
    setTabs(prev => prev.map(t => (t.id === tabId ? { ...t, hidden: false } : t)))
    setHiddenTabs(prev => prev.filter(id => id !== tabId))
  }
  function commitAddTab() {
    const name = newTabName.trim()
    setAddingTab(false)
    setNewTabName('')
    if (!name) return
    const id = 'custom' + (customTabCounter.current++)
    setTabs(prev => [...prev, { id, label: name, custom: true, panelName: name }])
    goToTab(id)
  }

  /* ---- Hành động nghiệp vụ của artifact ---- */
  const patchUi = patch => setState(prev => ({ ...prev, ui: { ...prev.ui, ...patch } }))
  const handleCreated = task => {
    const page = box.data.pages.find(p => p.id === task.page)
    box.changed(task)
    setCreating(false)
    if (tabOk('tasks')) setPanel('tasks')
    patchUi({ tab: 'tasks', taskList: page ? page.team : 'mine', fp: '', q: '' })
    setOpenId(task.id)
  }

  const handleResetReal = () => {
    setState(prev => {
      const cloned = JSON.parse(JSON.stringify(prev))
      cloned.realV = 0
      applyReal(cloned)
      cloned.ui = { ...prev.ui, open: null }
      return cloned
    })
  }

  const showHiddenChips = hiddenTabs.length > 0 && editingTabs
  const inArtifactTab = ARTIFACT_TABS.has(panel) && tabOk(panel)

  return (
    <div
      className={`mk-page${aiOpen ? ' mk-ai-open' : ''}${aiResizing ? ' mk-ai-resizing' : ''}`}
      style={{ '--ai-panel-width': `${aiWidth}px` }}
    >
      {/* ---------- Header (giữ nguyên khung gốc của dự án) ---------- */}
      <div style={{ height: 64, flex: 'none', borderBottom: '1px solid var(--border)', display: 'flex', alignItems: 'center', padding: '0 var(--page-gutter)', boxSizing: 'border-box', background: 'var(--surface)', gap: 12 }}>
        <SidebarToggle className="mk-hdr-ico">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="m3 11 18-5v12L3 14v-3z" /><path d="M11.6 16.8a3 3 0 1 1-5.8-1.6" /></svg>
        </SidebarToggle>
        <span style={{ fontSize: 14.5, fontWeight: 700 }}>Marketing</span>
        <div className="hdr-tabs plain">
          <div className={`mk-tab-list${editingTabs ? ' editing' : ''}`} style={{ display: 'flex', alignItems: 'center', gap: 4, flex: 1, minWidth: 0, overflowX: 'auto' }}>
            {tabs.map(t => (
              <button
                key={t.id}
                className={`mk-tab${panel === t.id ? ' active' : ''}`}
                style={t.hidden || tabHidden.indexOf(t.id) >= 0 ? { display: 'none' } : undefined}
                onClick={() => handleTabClick(t)}
              >
                {renaming && renaming.id === t.id
                  ? <TabRenameInput value={renaming.value} onChange={v => setRenaming({ id: t.id, value: v })} onCommit={commitRename} />
                  : t.label}
                <span className="mk-tab-remove" title="Ẩn tab này" onClick={e => { e.stopPropagation(); removeTab(t.id) }}>×</span>
              </button>
            ))}
          </div>
          <span style={{ display: showHiddenChips ? 'flex' : 'none', alignItems: 'center', gap: 6, marginRight: 8 }}>
            {showHiddenChips && hiddenTabs.map(id => (
              <span className="mk-hidden-tab-chip" key={id} onClick={() => restoreTab(id)}>
                {tabLabel(id)}
                <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.6" strokeLinecap="round" strokeLinejoin="round"><line x1="12" y1="5" x2="12" y2="19" /><line x1="5" y1="12" x2="19" y2="12" /></svg>
              </span>
            ))}
          </span>
          {editingTabs && addingTab && (
            <input
              ref={newTabRef}
              type="text"
              placeholder="Tên tab mới..."
              value={newTabName}
              onChange={e => setNewTabName(e.target.value)}
              onKeyDown={e => {
                if (e.key === 'Enter') commitAddTab()
                else if (e.key === 'Escape') { setAddingTab(false); setNewTabName('') }
              }}
              onBlur={commitAddTab}
              style={{ width: 120, fontSize: 12.5, fontFamily: 'inherit', border: '1px solid var(--marketing)', borderRadius: 6, padding: '4px 8px', background: 'var(--surface)', color: 'var(--text)', marginRight: 6 }}
            />
          )}
          <button className="mk-tab-add-btn" title="Thêm tab mới" style={{ display: editingTabs ? 'flex' : 'none' }} onClick={() => setAddingTab(true)}>
            {plusIcon(14)}
          </button>
          {/* <button className={`mk-edit-tabs-btn${editingTabs ? ' active' : ''}`} title="Chỉnh sửa menu — thêm hoặc bớt tab" onClick={() => setEditingTabs(v => !v)}>
            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round"><path d="M12 20h9" /><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4Z" /></svg>
            <span>{editingTabs ? 'Xong' : 'Chỉnh sửa menu'}</span>
          </button> */}
        </div>

        {inArtifactTab && (
          <>
            {isAdminAcc && <select
              className="mk-role-sel"
              aria-label="Xem với vai trò"
              value={state.ui.me}
              onChange={e => patchUi({ me: e.target.value, open: null, salShow: false })}
            >
              {(realStaff || state.staff.filter(s => active(s) || s.id === state.ui.me)).map(s => (
                <option key={s.id} value={s.id}>{fullOf(s)} · {s.pos}</option>
              ))}
              {realStaff && acct && !realStaff.some(s => s.id === myId) && <option value={myId}>{acct.hoTen || acct.username} · Tôi</option>}
            </select>}
            <span className="mk-bellw" />
          </>
        )}

        {canCreate && <button onClick={() => { setOpenId(null); setCreating(true) }} style={{ display: 'flex', alignItems: 'center', gap: 6, border: 'none', cursor: 'pointer', background: 'var(--marketing)', color: '#fff', padding: '8px 14px', borderRadius: 9, fontSize: 12.5, fontWeight: 600, fontFamily: 'inherit', whiteSpace: 'nowrap' }}>
          {plusIcon(14, '#fff')}
          Tạo task
        </button>}
        <span className="mk-bellw">
          <button ref={bellRef} type="button" className="mk-hdr-bell" aria-label={notifs.unread ? `Thông báo, ${notifs.unread} chưa đọc` : 'Thông báo'} onClick={() => setPopOpen(o => !o)}>
            <BellIcon size={16} />
          </button>
          {notifs.unread > 0 && <b aria-hidden="true">{notifs.unread > 99 ? '99+' : notifs.unread}</b>}
        </span>
        <button title="Chuyển giao diện sáng/tối" onClick={toggleTheme} style={{ width: 34, height: 34, borderRadius: 9, border: '1px solid var(--border)', background: 'var(--surface-alt)', color: 'var(--text-muted)', display: 'flex', alignItems: 'center', justifyContent: 'center', cursor: 'pointer', flex: 'none' }}>
          {theme === 'dark'
            ? <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><circle cx="12" cy="12" r="4" /><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" /></svg>
            : <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79Z" /></svg>}
        </button>
      </div>

      {/* ---------- Thanh bấm giờ (không hiện ở tab Chi tiêu quảng cáo) ---------- */}
      {inArtifactTab && (
        <NowBar
          running={runTask} paused={paused} username={loginName} onOpen={setOpenId}
          onStart={id => quickWork(id, 'start')} onPause={id => quickWork(id, 'pause')}
        />
      )}

      {/* {inArtifactTab && (
        <div className="mk-note">
          <span>
            Số thật đến 17/12/2026: task và lịch quay lấy từ Lark, chi tiêu ads và lead lấy từ Dezon Pro. Thao tác được lưu trong trình duyệt này.
          </span>
          <button type="button" className="mk-btn sm" onClick={handleResetReal}>Nạp lại số thật</button>
        </div>
      )} */}

      {/* ---------- Vùng nội dung gốc của Marketing.jsx ---------- */}
      <div style={{ flex: 1, padding: 'var(--page-gutter)', boxSizing: 'border-box', overflowY: 'auto', overflowX: 'hidden' }}>
        {noTab && (
          <div style={{ background: 'var(--surface)', border: '1px dashed var(--border)', borderRadius: 14, padding: 40, textAlign: 'center', color: 'var(--text-muted)', fontSize: 13 }}>
            Tài khoản chưa được cấp quyền xem tab nào của Marketing. Nhờ quản trị viên cấp quyền.
          </div>
        )}
        {show('tasks') && (
          <MktTasksTab
            box={box}
            ui={state.ui}
            username={String(state.ui.me || '').startsWith('u:') ? state.ui.me.slice(2) : loginName}
            me={loginName}
            needCompany={needCompany}
            accessError={acct && !acc.ready ? acc.error : ''}
            onRetryAccess={acc.reload}
            onPatchUi={patchUi}
            onOpenTask={setOpenId}
            onStart={id => quickWork(id, 'start')}
            onPause={id => quickWork(id, 'pause')}
            moves={status.moves}
            onMove={status.move}
            onRefuse={() => say(ONLY_ADMIN)}
          />
        )}
        {show('perf') && (
          <MktPerfTab
            ui={state.ui}
            scope={acct && acc.ready && !needCompany ? `${acct.id}|${coId}` : ''}
            needCompany={needCompany}
            accessError={acct && !acc.ready ? acc.error : ''}
            onRetryAccess={acc.reload}
            viewAs={isAdminAcc && !isHead && me ? String(me.id).replace(/^u:/, '') : ''}
            say={say}
            onPatchUi={patchUi}
          />
        )}
        <AdsSpendTab visible={show('ads')} perm={{ create: mk('ads', 'create'), edit: mk('ads', 'edit'), delete: mk('ads', 'delete'), export: mk('ads', 'export') }} />
        {show('cost') && (
          <MktCostTab
            ui={state.ui}
            scope={acct && acc.ready && !needCompany ? `${acct.id}|${coId}` : ''}
            needCompany={needCompany}
            accessError={acct && !acc.ready ? acc.error : ''}
            onRetryAccess={acc.reload}
            onPatchUi={patchUi}
          />
        )}
        {show('staff') && (
          <MktStaffTab
            state={state}
            scope={acct && acc.ready && !needCompany ? `${acct.id}|${coId}` : ''}
            needCompany={needCompany}
            accessError={acct && !acc.ready ? acc.error : ''}
            onRetryAccess={acc.reload}
            say={say}
            onUpdateState={setState}
            onPointsSaved={() => box.reload(true)}
          />
        )}
        {/* Tab tuỳ chỉnh do người dùng thêm */}
        {tabs.filter(t => t.custom).map(t => (
          <div key={t.id} style={{ display: panel === t.id ? 'flex' : 'none', flexDirection: 'column', gap: 16 }}>
            <div style={{ background: 'var(--surface)', border: '1px dashed var(--border)', borderRadius: 14, padding: 40, textAlign: 'center', color: 'var(--text-muted)', fontSize: 13 }}>
              Tab &quot;{t.panelName}&quot; chưa có nội dung — đây là tab tuỳ chỉnh do bạn thêm vào menu.
            </div>
          </div>
        ))}
      </div>

      {/* ---------- Ngăn chi tiết, hộp Tạo task ---------- */}
      <div className={`mk-backdrop${openTask ? ' on' : ''}`} onClick={() => (deleting ? setDeleting(null) : closeTask())} />
      <MktTaskDrawer
        task={openTask}
        box={taskBox}
        pages={(box.data && box.data.pages) || []}
        types={(box.data && box.data.types) || []}
        pointsOf={pointsOf}
        username={loginName}
        userId={acct ? acct.id : ''}
        head={canCreate}
        approve={canApprove}
        asking={askClose}
        onDirty={(k, v) => { dirty.current[k] = v; if (!v) setAskClose(a => (a === k ? '' : a)) }}
        onClose={() => closeTask()}
        onKeep={() => setAskClose('')}
        onDrop={dropTask}
        onAskDelete={setDeleting}
        onMove={status.move}
        moving={!!openTask && !!status.moves[openTask.id]}
        onSoon={soon}
        onSay={say}
      />
      {deleting && <DeleteTaskDialog task={deleting} onClose={() => setDeleting(null)} onConfirm={deleteTask} />}
      {status.ask && <MktStatusDialog ask={status.ask} onCancel={status.cancel} onConfirm={status.confirm} />}
      {creating && canCreate && (
        <CreateTaskDialog
          pages={box.data.pages} types={box.data.types}
          posOf={u => ((realStaff || []).find(s => s.id === 'u:' + String(u).toLowerCase()) || {}).pos}
          onClose={() => setCreating(false)} onCreated={handleCreated} onAdded={box.added} onStale={() => box.reload(true)}
        />
      )}
      {popOpen && <div ref={popRef}><NotifPopover list={notifs.list} onPick={pickNotif} onRetry={notifs.retry} /></div>}
      {(toast || undos.length > 0) && <Toast msg={toast} undos={undos} onUndo={undoDelete} />}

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
