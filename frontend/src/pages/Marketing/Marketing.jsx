import { useEffect, useMemo, useRef, useState } from 'react'
import './Marketing.css'
import { useTheme } from '../../hooks/useTheme'
import { MAIN_TABS } from '../../data/marketingData'
import { usePageTabsHidden, useTabFallback } from '../../hooks/usePageTabs'
import AdsSpendTab from './components/AdsSpendTab'
import Dezbot, { loadAiPanelWidth } from './components/Dezbot'
import { useAccess } from '../../services/accessService'
import { useWorkSession } from '../../services/workSession'
import { isMktAdmin, listMktAccounts } from './api'
import SidebarToggle from '../../components/ui/SidebarToggle'
import {
  PAL, PG, UI0, active, applyCustom, addD, allowedTabsForRole, appendLog, appendNotify, applyReal,
  cOf, dur, fullOf, loadMktState, nameOf, openSes, parseDate, pauseTaskInList,
  people, saveMktState, startTaskInList, workMs, ymd,
} from './lib/mktEngine'
import { BellIcon, PauseIcon, PlayIcon } from './components/MktCommon'
import MktTasksTab from './components/MktTasksTab'
import MktPerfTab from './components/MktPerfTab'
import MktCostTab from './components/MktCostTab'
import MktStaffTab from './components/MktStaffTab'
import MktTaskDrawer from './components/MktTaskDrawer'
import {
  CancelShootDialog, CreateTaskDialog, DeleteTaskDialog, NotifPopover, UndoToast,
} from './components/MktModals'

/* Nhớ tab đang mở trong phiên (sessionStorage 'mk-nav-shell'), giữ nguyên cấu trúc cũ của Marketing.jsx */
const NAV_KEY = 'mk-nav-shell'
const readMkNav = () => { try { const v = JSON.parse(sessionStorage.getItem(NAV_KEY) || 'null'); return v && typeof v === 'object' && !Array.isArray(v) ? v : {} } catch { return {} } }
const writeMkNav = v => { try { sessionStorage.setItem(NAV_KEY, JSON.stringify(v)) } catch { /* bỏ qua */ } }
function navInit() {
  const v = readMkNav()
  const panel = typeof v.panel === 'string' && MAIN_TABS.some(t => t.id === v.panel) ? v.panel : 'tasks'
  return { panel }
}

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
  const [popOpen, setPopOpen] = useState(false)
  const [createModal, setCreateModal] = useState({ open: false, type: undefined })
  const [cancelTask, setCancelTask] = useState(null)
  const [deleteTask, setDeleteTask] = useState(null)
  const [toast, setToast] = useState(null)

  const toastTimer = useRef(null)
  const lastDelRef = useRef(null)
  const bellRef = useRef(null)
  const popWrapRef = useRef(null)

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
  const tabOk = id => !isBuiltIn(id) || (
    (id === 'perf' || id === 'cost' ? true : mk(id, 'view')) &&
    allowedByRole.includes(id)
  )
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

  /* ---- Đóng modal / popover / drawer bằng phím Esc & bấm ra ngoài ---- */
  useEffect(() => {
    const onKey = e => {
      if (e.key !== 'Escape') return
      if (addingTab) { setAddingTab(false); setNewTabName(''); return }
      if (createModal.open) { setCreateModal({ open: false, type: undefined }); return }
      if (cancelTask) { setCancelTask(null); return }
      if (deleteTask) { setDeleteTask(null); return }
      if (popOpen) { setPopOpen(false); return }
      if (state.ui.open) setState(prev => ({ ...prev, ui: { ...prev.ui, open: null } }))
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [addingTab, createModal.open, cancelTask, deleteTask, popOpen, state.ui.open])

  useEffect(() => {
    if (!popOpen) return undefined
    const onDocClick = e => {
      if (popWrapRef.current?.contains(e.target) || bellRef.current?.contains(e.target)) return
      setPopOpen(false)
    }
    document.addEventListener('mousedown', onDocClick)
    return () => document.removeEventListener('mousedown', onDocClick)
  }, [popOpen])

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
  const updateTask = (taskId, fn) => setState(prev => ({ ...prev, tasks: prev.tasks.map(t => (t.id === taskId ? fn(t) : t)) }))
  const handleQuickStart = taskId => setState(prev => ({ ...prev, tasks: startTaskInList(prev.tasks, taskId, prev.ui.me) }))
  const handleQuickPause = taskId => setState(prev => ({ ...prev, tasks: pauseTaskInList(prev.tasks, taskId, prev.ui.me) }))

  /* Page / loại thêm từ hộp Tạo task: gắn ngay vào danh sách dùng chung rồi lưu trong state.custom */
  const handleAddPage = ({ name, team, code }) => {
    const pg = { id: 'cp' + Date.now().toString(36), name, team, code }
    applyCustom({ custom: { pages: [pg] } })
    setState(prev => ({ ...prev, custom: { ...(prev.custom || {}), pages: [...((prev.custom || {}).pages || []), pg] } }))
    return pg.id
  }
  const handleAddType = ({ name, pts }) => {
    const ty = { id: 'ct' + Date.now().toString(36), name }
    applyCustom({ custom: { types: [ty] } })
    setState(prev => ({
      ...prev,
      custom: { ...(prev.custom || {}), types: [...((prev.custom || {}).types || []), ty] },
      settings: { ...prev.settings, k: { ...prev.settings.k, [ty.id]: pts } },
    }))
    return ty.id
  }

  const handleCreateTask = ({ title, page, type, who, dl, pubD, pubT, shootTime, place, desc }) => {
    const p = PG[page]
    setState(prev => {
      const id = 'T' + (prev.seq || 1000)
      const t = {
        id, team: p.team, page: p.id, type, title, who: [who], dl, st: 'todo',
        created: Date.now(), by: prev.ui.me, desc, ses: [], returns: 0, stars: 0,
        res: null, costs: [], cm: [], log: [], draft: [], draftCap: '', prod: [],
      }
      if (type === 'quay') t.shoot = { time: shootTime || '09:00', place: place || '', equip: [] }
      else t.pub = { d: pubD || ymd(addD(parseDate(dl), 1)), time: pubT || '19:30' }
      appendLog(t, prev.ui.me, `đã tạo task và giao cho ${nameOf(who, prev.staff)}`)
      let notes = appendNotify(prev.notes, prev.ui.me, prev.staff, who, `giao cho bạn "${title}"`, id)
      const c = cOf(t)
      if (c) notes = appendNotify(notes, prev.ui.me, prev.staff, c, `tạo task mới "${title}"`, id)
      return {
        ...prev,
        seq: (prev.seq || 1000) + 1,
        tasks: [...prev.tasks, t],
        notes,
        ui: { ...prev.ui, open: id, list: p.team },
      }
    })
    setCreateModal({ open: false, type: undefined })
  }

  const handleConfirmCancel = (taskId, reason) => {
    const now = Date.now()
    setState(prev => {
      const target = prev.tasks.find(x => x.id === taskId)
      if (!target) return prev
      const updated = {
        ...target,
        st: 'cancel',
        ses: target.ses.map(x => (x.by === prev.ui.me && !x.e ? { ...x, e: now } : x)),
        cancel: { reason, by: prev.ui.me, at: now },
      }
      appendLog(updated, prev.ui.me, `hủy buổi quay: ${reason}`)
      let notes = prev.notes
      people(updated).forEach(w => { notes = appendNotify(notes, prev.ui.me, prev.staff, w, `hủy buổi quay "${updated.title}": ${reason}`, updated.id) })
      return { ...prev, tasks: prev.tasks.map(x => (x.id === taskId ? updated : x)), notes }
    })
    setCancelTask(null)
  }

  const handleConfirmDelete = taskId => {
    setState(prev => {
      const i = prev.tasks.findIndex(x => x.id === taskId)
      if (i < 0) return prev
      const t = prev.tasks[i]
      lastDelRef.current = { t, i }
      const nextTasks = prev.tasks.slice()
      nextTasks.splice(i, 1)
      let notes = prev.notes
      people(t).forEach(w => { notes = appendNotify(notes, prev.ui.me, prev.staff, w, `đã xóa task "${t.title}"`, null) })
      clearTimeout(toastTimer.current)
      setToast({ msg: `Đã xóa "${t.title}"`, canUndo: true })
      toastTimer.current = setTimeout(() => { setToast(null); lastDelRef.current = null }, 10000)
      return { ...prev, tasks: nextTasks, notes, ui: { ...prev.ui, open: null } }
    })
    setDeleteTask(null)
  }

  const handleUndoDelete = () => {
    const x = lastDelRef.current
    if (!x) return
    clearTimeout(toastTimer.current)
    setToast(null)
    lastDelRef.current = null
    setState(prev => {
      const next = prev.tasks.slice()
      next.splice(Math.min(x.i, next.length), 0, x.t)
      return { ...prev, tasks: next, ui: { ...prev.ui, open: x.t.id } }
    })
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

  const openTask = state.ui.open ? state.tasks.find(x => x.id === state.ui.open) || null : null
  const unreadCount = state.notes.filter(n => n.to === state.ui.me && !n.read).length
  const running = state.tasks.filter(t => openSes(t, state.ui.me))
  const paused = state.tasks
    .filter(t => !openSes(t, state.ui.me) && t.ses.some(x => x.by === state.ui.me) && ['doing', 'fix'].includes(t.st) && t.type !== 'quay')
    .sort((a, b) => (
      Math.max(...b.ses.filter(x => x.by === state.ui.me).map(x => x.e || 0)) -
      Math.max(...a.ses.filter(x => x.by === state.ui.me).map(x => x.e || 0))
    ))

  const showHiddenChips = hiddenTabs.length > 0 && editingTabs
  const inArtifactTab = ARTIFACT_TABS.has(panel) && tabOk(panel)
  const hasMask = Boolean(openTask || createModal.open || cancelTask || deleteTask)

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
            <span className="mk-bellw" ref={bellRef}>
              
            </span>
          </>
        )}

        {isAdminAcc && <button onClick={() => setCreateModal({ open: true, type: undefined })} style={{ display: 'flex', alignItems: 'center', gap: 6, border: 'none', cursor: 'pointer', background: 'var(--marketing)', color: '#fff', padding: '8px 14px', borderRadius: 9, fontSize: 12.5, fontWeight: 600, fontFamily: 'inherit', whiteSpace: 'nowrap' }}>
          {plusIcon(14, '#fff')}
          Tạo task
        </button>}
        <button type="button" className="mk-hdr-bell" aria-label="Thông báo" onClick={() => setPopOpen(o => !o)}>
                <BellIcon size={16} />
              </button>
              {unreadCount > 0 && <b>{unreadCount}</b>}
        <button title="Chuyển giao diện sáng/tối" onClick={toggleTheme} style={{ width: 34, height: 34, borderRadius: 9, border: '1px solid var(--border)', background: 'var(--surface-alt)', color: 'var(--text-muted)', display: 'flex', alignItems: 'center', justifyContent: 'center', cursor: 'pointer', flex: 'none' }}>
          {theme === 'dark'
            ? <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><circle cx="12" cy="12" r="4" /><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" /></svg>
            : <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79Z" /></svg>}
        </button>
      </div>

      {/* ---------- Thanh bấm giờ & ghi chú demo (chỉ hiện ở các tab artifact, không đụng tab Chi tiêu quảng cáo) ---------- */}
      {inArtifactTab && (running.length > 0 || paused.length > 0) && (
        <div className="mk-nowbar">
          {running.length > 0 ? running.map(t => (
            <div key={t.id} className="mk-nowr">
              <span className="mk-dot" />
              <b>Đang làm</b>
              <span className="mk-tt" onClick={() => patchUi({ open: t.id })}>{t.title}</span>
              <span className="mk-run">{dur(workMs(t, state.ui.me))}</span>
              <span className="mk-muted mk-small">giờ công của bạn</span>
              <span className="mk-sp" />
              <button type="button" className="mk-btn sm" onClick={() => handleQuickPause(t.id)}><PauseIcon /> Tạm dừng</button>
              {t.type !== 'quay' && (
                <button type="button" className="mk-btn sm ok" onClick={() => patchUi({ open: t.id })}>✓ Hoàn thành</button>
              )}
            </div>
          )) : (
            <div className="mk-nowr">
              <b className="mk-muted">Chưa bấm giờ task nào</b>
              <span className="mk-sp" />
            </div>
          )}
          {paused.length > 0 && (
            <div className="mk-nowr mk-small">
              <span className="mk-muted">Đang tạm dừng:</span>
              {paused.slice(0, 4).map(t => (
                <button key={t.id} type="button" className="mk-chipb" title="Tiếp tục" onClick={() => handleQuickStart(t.id)}>
                  <PlayIcon size={10} /> {t.title.length > 38 ? `${t.title.slice(0, 36)}…` : t.title} · {dur(workMs(t, state.ui.me))}
                </button>
              ))}
              {paused.length > 4 && <span className="mk-muted">+{paused.length - 4}</span>}
            </div>
          )}
        </div>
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
            state={state}
            isHead={isHead}
            onPatchUi={patchUi}
            onOpenTask={id => patchUi({ open: id, star: 4 })}
            onQuickStart={handleQuickStart}
            onQuickPause={handleQuickPause}
          />
        )}
        {show('perf') && (
          <MktPerfTab
            state={state}
            isHead={isHead}
            onPatchUi={patchUi}
            onUpdateKpi={(pageId, ty, val) => setState(prev => ({
              ...prev,
              settings: { ...prev.settings, kpi: { ...prev.settings.kpi, [pageId]: { ...prev.settings.kpi[pageId], [ty]: val } } },
            }))}
            onUpdateTeamQuay={(team, val) => setState(prev => ({
              ...prev,
              settings: { ...prev.settings, teamQuay: { ...(prev.settings.teamQuay || {}), [team]: val } },
            }))}
          />
        )}
        <AdsSpendTab visible={show('ads')} perm={{ create: mk('ads', 'create'), edit: mk('ads', 'edit'), delete: mk('ads', 'delete'), export: mk('ads', 'export') }} />
        {show('cost') && <MktCostTab state={state} onPatchUi={patchUi} />}
        {show('staff') && <MktStaffTab state={state} onPatchUi={patchUi} onUpdateState={setState} />}
        {/* Tab tuỳ chỉnh do người dùng thêm */}
        {tabs.filter(t => t.custom).map(t => (
          <div key={t.id} style={{ display: panel === t.id ? 'flex' : 'none', flexDirection: 'column', gap: 16 }}>
            <div style={{ background: 'var(--surface)', border: '1px dashed var(--border)', borderRadius: 14, padding: 40, textAlign: 'center', color: 'var(--text-muted)', fontSize: 13 }}>
              Tab &quot;{t.panelName}&quot; chưa có nội dung — đây là tab tuỳ chỉnh do bạn thêm vào menu.
            </div>
          </div>
        ))}
      </div>

      {/* ---------- Ngăn chi tiết, hộp thoại, thông báo ---------- */}
      <div
        className={`mk-backdrop${hasMask ? ' on' : ''}`}
        onClick={() => {
          setCreateModal({ open: false, type: undefined })
          setCancelTask(null)
          setDeleteTask(null)
          patchUi({ open: null })
        }}
      />

      <MktTaskDrawer
        state={state}
        task={openTask}
        isHead={isHead}
        onClose={() => patchUi({ open: null })}
        onUpdateTask={updateTask}
        onUpdateState={setState}
        onQuickStart={handleQuickStart}
        onQuickPause={handleQuickPause}
        onAskCancel={t => setCancelTask(t)}
        onAskDelete={t => setDeleteTask(t)}
        onSetStar={star => patchUi({ star })}
      />

      <CreateTaskDialog
        open={createModal.open}
        initialType={createModal.type}
        staff={realStaff || state.staff}
        me={me}
        onClose={() => setCreateModal({ open: false, type: undefined })}
        onCreate={handleCreateTask}
        onAddPage={isAdminAcc ? handleAddPage : undefined}
        onAddType={isAdminAcc ? handleAddType : undefined}
      />
      <CancelShootDialog
        task={cancelTask}
        onClose={() => setCancelTask(null)}
        onConfirm={handleConfirmCancel}
      />
      <DeleteTaskDialog
        task={deleteTask}
        onClose={() => setDeleteTask(null)}
        onConfirm={handleConfirmDelete}
      />

      <div ref={popWrapRef}>
        <NotifPopover
          open={popOpen}
          notes={state.notes}
          meId={state.ui.me}
          onPick={idx => {
            setPopOpen(false)
            setState(prev => {
              const target = prev.notes[idx]
              const notes = prev.notes.map((n, i) => (i === idx ? { ...n, read: true } : n))
              return { ...prev, notes, ui: target?.task ? { ...prev.ui, open: target.task } : prev.ui }
            })
          }}
        />
      </div>

      <UndoToast toast={toast} onUndo={handleUndoDelete} />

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
