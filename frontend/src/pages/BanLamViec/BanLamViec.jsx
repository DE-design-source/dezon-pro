import { useCallback, useEffect, useRef, useState } from 'react'
import { useLocation, useNavigate, useSearchParams } from 'react-router-dom'
import './BanLamViec.css'
import { useTheme } from '../../hooks/useTheme'
import { useWorkSession } from '../../services/workSession'
import { useAccess } from '../../services/accessService'
import { useQsStore } from '../QS/state/store'
import { fullUrl } from '../../services/companyPath'
import SidebarToggle from '../../components/ui/SidebarToggle'
import NotifBell from '../../components/ui/NotifBell'
import Icon from '../../components/ui/Icon'
import StatusView from '../QS/components/common/StatusView'
import DatePicker from '../../components/ui/DatePicker'
import * as api from './api'
import {
  DEFAULT_WIDGETS, HR_CREATE_TYPES, HR_REQUEST_SOURCE, HR_REQUEST_STATUS_IDS, REQUEST_CENTER_SOURCE, REQUEST_CENTER_TYPES, REQUEST_CONFIG_VIEW, REQUEST_CREATE_FORMS, SALES_QUICK_WRITE_ENABLED, TABS, TAB_IDS, WIDGETS, addDaysIso, buildTodoPatch, canConfigureRequestPolicies, defaultPrefs,
  effectiveWidgets, errorInfo, fmtDateVN, groupSources, hrErrorMessage, normalizePrefs, normalizeRequestView, prefsSupported, requestCenterErrorMessage, requestViewIds, safeInternalPath, sourceStateOf, todayVN, validateCenterRequestId, validateHrRequestId,
  validatePrefsValue, validateRangeParams, weekOfIso, widgetAllowed,
} from './model'
import { useDepartments, useHrRequestDetail, useHrRequestsPage, useOverview, useRequestCatalog, useRequestDetail, useRequestInbox, useRequestMine, useRequestPolicies, useTodosPage } from './hooks/useWorkbenchData'
import OverviewTab from './components/OverviewTab'
import TasksTab from './components/TasksTab'
import RequestsTab from './components/RequestsTab'
import SummaryStrip from './components/SummaryStrip'
import TodoFormDialog from './components/TodoFormDialog'
import TodoDeleteDialog from './components/TodoDeleteDialog'
import RequestFormDialog from './components/RequestFormDialog'
import PrefsDialog from './components/PrefsDialog'

function greetingName(me) {
  const n = me && (me.hoTen || me.username || me.name)
  return n ? String(n).trim() : 'bạn'
}

export default function BanLamViec() {
  const session = useWorkSession()
  const access = useAccess()
  const { theme, toggleTheme } = useTheme()
  const viewAs = useQsStore(x => x.viewAs)
  const navigate = useNavigate()
  const location = useLocation()
  const [params, setParams] = useSearchParams()

  const me = session.me
  const uid = me && me.id != null ? String(me.id) : ''

  /* ---------- URL: tab + khoảng ngày, chuẩn hóa giá trị sai rõ ràng ---------- */
  const rawTab = params.get('tab')
  const tab = rawTab != null && TAB_IDS.includes(rawTab) ? rawTab : 'overview'
  const rawView = params.get('view')
  const rawStatus = params.get('status')
  const rawSource = params.get('source')
  const rawRequest = params.get('request')
  const scrollRef = useRef(null)
  const tabTarget = useRef(null)
  const rangeCheck = validateRangeParams(params.get('from') || '', params.get('to') || '')
  const currentWeek = weekOfIso(todayVN())
  const range = rangeCheck.ok && rangeCheck.explicit ? { from: rangeCheck.from, to: rangeCheck.to } : { from: currentWeek.from, to: currentWeek.to }
  const rangeKey = `${range.from}|${range.to}`
  const [queryNotice, setQueryNotice] = useState('')

  useEffect(() => {
    const msgs = []
    const next = new URLSearchParams(params)
    let changed = false
    if (rawTab === 'agenda') {
      msgs.push('Mục Lịch đã được bỏ khỏi Bàn làm việc; đã quay về Tổng quan.')
      next.set('tab', 'overview')
      changed = true
    } else if (rawTab != null && !TAB_IDS.includes(rawTab)) {
      msgs.push('Đường dẫn có tab không hợp lệ; đã quay về Tổng quan.')
      next.set('tab', 'overview')
      changed = true
    }
    if (!rangeCheck.ok) {
      msgs.push(`${rangeCheck.error} Đã dùng tuần này.`)
      next.delete('from'); next.delete('to')
      changed = true
    }
    if (changed) {
      setQueryNotice(msgs.join(' '))
      setParams(next, { replace: true })
    }
  }, [location.search]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    const id = tabTarget.current
    tabTarget.current = null
    if (scrollRef.current) scrollRef.current.scrollTop = 0
    if (!id) return
    const target = document.getElementById(id)
    target?.focus({ preventScroll: true })
    if (id === 'blv-approval-queue') target?.scrollIntoView({ block: 'start' })
  }, [tab])

  const effCompany = me && me.role === 'super'
    ? String(viewAs || me.congTyId || '')
    : String((session.congTy && session.congTy.id) || (me && me.congTyId) || '')
  const grantsSig = access.ready ? JSON.stringify(access.grants || {}) : 'pending'
  const sessionKey = `${uid}|${me ? me.role || '' : ''}|${me && (me.mod || me.dev) ? 'm' : ''}|${effCompany}|${grantsSig}`
  const ctxKey = `${sessionKey}|${rangeKey}`
  const ctxRef = useRef(ctxKey)
  ctxRef.current = ctxKey

  /* ---------- Dữ liệu theo ngữ cảnh ---------- */
  const ov = useOverview({ ctxKey, from: range.from, to: range.to })
  const data = ov.status === 'ready' ? ov.data : null
  const caps = (data && data.capabilities) || {}
  const prefsOk = prefsSupported(caps)
  const lostAccess = ov.status === 'forbidden' || (ov.status === 'error' && ov.error && ov.error.kind === 'auth')
  const hrReadable = !!(data && sourceStateOf(data, 'hrRequests').state === 'ok')
  const canConfigure = canConfigureRequestPolicies(me)
  const viewIds = requestViewIds(canConfigure)
  /* Đơn liên phòng cho phép người được giao duyệt vào hộp thư mà không cần quyền hàng chờ cũ. */
  const inboxAllowed = true
  const baseView = rawView !== 'catalog' && viewIds.includes(rawView) ? rawView : 'mine'
  const status = HR_REQUEST_STATUS_IDS.includes(rawStatus) ? rawStatus : 'all'
  const view = baseView === 'inbox' && data && !inboxAllowed ? 'mine' : baseView
  const hrDetailId = rawSource === HR_REQUEST_SOURCE ? validateHrRequestId(rawRequest) : ''
  const requestDetailIdRaw = rawSource === REQUEST_CENTER_SOURCE ? validateCenterRequestId(rawRequest) : ''
  const detailSource = hrDetailId && view === 'mine' ? HR_REQUEST_SOURCE
    : requestDetailIdRaw && (view === 'mine' || view === 'inbox') ? REQUEST_CENTER_SOURCE : ''
  const detailId = detailSource === HR_REQUEST_SOURCE ? hrDetailId : ''
  const requestDetailId = detailSource === REQUEST_CENTER_SOURCE ? requestDetailIdRaw : ''
  const [taskSection, setTaskSection] = useState('assigned')
  const [todosFilter, setTodosFilter] = useState('open')
  const todosPage = useTodosPage({ ctxKey, status: todosFilter, active: !!data && tab === 'tasks' && taskSection === 'personal' })
  const requestsActive = !!me && tab === 'requests' && !lostAccess
  const hrPage = useHrRequestsPage({ ctxKey, status, active: !!data && hrReadable && tab === 'requests' && view === 'mine' && !detailSource })
  const hrDetailReq = useHrRequestDetail({ ctxKey, id: detailId, active: !!data && hrReadable && tab === 'requests' && view === 'mine' && !!detailId })
  const requestCatalog = useRequestCatalog({ ctxKey: sessionKey, active: requestsActive })
  const requestPolicies = useRequestPolicies({ ctxKey: sessionKey, active: requestsActive && view === 'config' && canConfigure })
  const requestPage = useRequestMine({ ctxKey, status, active: requestsActive && view === 'mine' && !detailSource })
  const inboxForOverview = !!me && tab === 'overview' && !lostAccess
  const requestInbox = useRequestInbox({ ctxKey, active: (requestsActive && view === 'inbox' && !detailSource) || inboxForOverview })
  const requestDetailReq = useRequestDetail({ ctxKey, id: requestDetailId, active: requestsActive && !!requestDetailId && (view === 'mine' || view === 'inbox') })

  /* URL view/status/chi tiết đơn: chuẩn hóa an toàn, giữ mặc định mine/all, không tự bịa nguồn. */
  useEffect(() => {
    if (tab !== 'requests') return
    const msgs = []
    const next = new URLSearchParams(params)
    let changed = false
    if (rawView === 'catalog') {
      next.set('view', 'mine')
      changed = true
    } else if (rawView === REQUEST_CONFIG_VIEW.id && !canConfigure) {
      msgs.push('Chỉ quản trị công ty được cấu hình duyệt; đã quay về Đơn của tôi.')
      next.set('view', 'mine')
      changed = true
    } else if (rawView != null && !viewIds.includes(rawView)) {
      msgs.push('Mục hiển thị không hợp lệ; đã quay về Đơn của tôi.')
      next.set('view', 'mine')
      changed = true
    }
    if (rawStatus != null && !HR_REQUEST_STATUS_IDS.includes(rawStatus)) {
      msgs.push('Bộ lọc trạng thái không hợp lệ; đã dùng Tất cả.')
      next.set('status', 'all')
      changed = true
    }
    if (rawSource != null || rawRequest != null) {
      const targetView = next.get('view') || 'mine'
      const hrId = rawSource === HR_REQUEST_SOURCE ? validateHrRequestId(rawRequest) : ''
      const centerId = rawSource === REQUEST_CENTER_SOURCE ? validateCenterRequestId(rawRequest) : ''
      const okHr = !!hrId && targetView === 'mine'
      const okCenter = !!centerId && (targetView === 'mine' || targetView === 'inbox')
      if (okHr || okCenter) {
        const id = okHr ? hrId : centerId
        if (rawRequest !== id) { next.set('request', id); changed = true }
      } else {
        msgs.push('Đường dẫn chi tiết phiếu không hợp lệ; đã quay về danh sách.')
        if (rawSource != null) { next.delete('source'); changed = true }
        if (rawRequest != null) { next.delete('request'); changed = true }
      }
    }
    if (changed) {
      if (msgs.length) setQueryNotice(msgs.join(' '))
      setParams(next, { replace: true })
    }
  }, [location.search, tab, data, canConfigure, viewIds.join(',')]) // eslint-disable-line react-hooks/exhaustive-deps

  /* ---------- Tùy chọn hiển thị (Auth) ---------- */
  const savedPrefs = me && me.uiPrefs && me.uiPrefs.workbench != null ? me.uiPrefs.workbench : null
  const serverPrefKey = JSON.stringify(savedPrefs)
  const [prefs, setPrefs] = useState(() => normalizePrefs(savedPrefs))
  const [hasSavedPrefs, setHasSavedPrefs] = useState(() => savedPrefs != null)
  useEffect(() => {
    setPrefs(normalizePrefs(me && me.uiPrefs && me.uiPrefs.workbench))
    setHasSavedPrefs(me && me.uiPrefs && me.uiPrefs.workbench != null)
  }, [uid, serverPrefKey]) // eslint-disable-line react-hooks/exhaustive-deps

  /* ---------- Trạng thái hộp thoại / thông báo ---------- */
  const [todoDialog, setTodoDialog] = useState(null)
  const [deleteTodo, setDeleteTodo] = useState(null)
  const [requestDialog, setRequestDialog] = useState(null)
  const [prefsDialog, setPrefsDialog] = useState(null)
  const [todoBusy, setTodoBusy] = useState({})
  const [salesBusyId, setSalesBusyId] = useState('')
  const [notifBusyId, setNotifBusyId] = useState('')
  const [notifAllBusy, setNotifAllBusy] = useState(false)
  const [lastCreatedHr, setLastCreatedHr] = useState(null)
  const [notice, setNotice] = useState(null)
  const [toast, setToast] = useState(null)
  const toastTimer = useRef(null)
  const [rangeError, setRangeError] = useState('')
  const [rangeOpen, setRangeOpen] = useState(false)
  const rangeButton = useRef(null)
  const rangeAnchor = useRef(null)
  useEffect(() => {
    if (!rangeOpen) return undefined
    const outside = e => { if (!rangeAnchor.current?.contains(e.target)) setRangeOpen(false) }
    const escape = e => { if (e.key === 'Escape' && !e.defaultPrevented && !e.target.closest('.dp-pop')) { setRangeOpen(false); rangeButton.current?.focus() } }
    document.addEventListener('mousedown', outside)
    document.addEventListener('keydown', escape)
    return () => { document.removeEventListener('mousedown', outside); document.removeEventListener('keydown', escape) }
  }, [rangeOpen])

  const showToast = useCallback((text, kind = 'success') => {
    setToast({ text, kind })
    clearTimeout(toastTimer.current)
    toastTimer.current = setTimeout(() => setToast(null), 4200)
  }, [])
  useEffect(() => () => clearTimeout(toastTimer.current), [])

  const todayFallback = todayVN()
  const [rangeDraft, setRangeDraft] = useState({ from: range.from, to: range.to })
  useEffect(() => {
    const f = range.from
    const t = range.to
    setRangeDraft({ from: f, to: t })
    setRangeError('')
  }, [rangeKey, data && data.range && data.range.from, data && data.range && data.range.to]) // eslint-disable-line react-hooks/exhaustive-deps

  /* Đổi phiên / công ty / quyền / khoảng: bỏ mọi kết quả cũ, đóng hộp thoại và xóa lựa chọn của ngữ cảnh trước. */
  const firstCtx = useRef(true)
  useEffect(() => {
    if (firstCtx.current) { firstCtx.current = false; return }
    setTodoDialog(null); setDeleteTodo(null); setRequestDialog(null); setPrefsDialog(null)
    setLastCreatedHr(null); setNotice(null); setToast(null)
    setTodoBusy({}); setSalesBusyId(''); setNotifBusyId(''); setNotifAllBusy(false)
    setTaskSection('assigned'); setTodosFilter('open'); setRangeError('')
  }, [ctxKey])

  /* Phòng ban theo actor + công ty hiệu lực + quyền thực; đổi ngữ cảnh sẽ huỷ request cũ. */
  const departments = useDepartments({ ctxKey: sessionKey, active: !!me && (access.ready || !!access.error) && access.can('banlamviec', 'main') && !lostAccess })
  /* Công tắc tắt server trả 403 FORBIDDEN kèm thông điệp "tạm tắt": báo đúng trạng thái tạm tắt, không nhãn "không có quyền". */
  const wbDisabled = ov.status === 'forbidden' && !!(ov.error && typeof ov.error.message === 'string' && /tạm tắt/i.test(ov.error.message))
  useEffect(() => {
    if (!lostAccess) return
    setTodoDialog(null); setDeleteTodo(null); setRequestDialog(null); setPrefsDialog(null)
    setLastCreatedHr(null); setNotice(null); setToast(null)
    setTodoBusy({}); setSalesBusyId(''); setNotifBusyId(''); setNotifAllBusy(false)
  }, [lostAccess, ctxKey])

  /* Capability bị thu hồi trên overview/catalog mới: đóng ngay hộp thoại/tác vụ tương ứng. */
  useEffect(() => {
    if (!data) return
    const c = data.capabilities || {}
    if (todoDialog && ((todoDialog.mode === 'create' && !c.todoCreate) || (todoDialog.mode === 'edit' && !c.todoEdit))) setTodoDialog(null)
    if (deleteTodo && !c.todoDelete) setDeleteTodo(null)
  }, [data, todoDialog, deleteTodo])

  const forbiddenRef = useRef('')
  useEffect(() => {
    if (ov.status !== 'forbidden') return
    const sig = ctxKey + '|' + ((ov.error && ov.error.message) || '')
    if (forbiddenRef.current === sig) return
    forbiddenRef.current = sig
    access.reload()
  }, [ov.status, ov.error, ctxKey, access.reload]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    const onSync = e => {
      if (e && e.detail && e.detail.source === 'workbench') return
      ov.reload()
    }
    window.addEventListener('dezon:notifications-changed', onSync)
    return () => window.removeEventListener('dezon:notifications-changed', onSync)
  }, [ov.reload])

  /* ---------- Điều hướng / URL ---------- */
  function goTab(next, opts) {
    const nextTab = TAB_IDS.includes(next) ? next : 'overview'
    if (nextTab === 'tasks' && opts && opts.section) setTaskSection(opts.section)
    const np = new URLSearchParams(params)
    np.set('tab', nextTab)
    if (nextTab === 'requests') {
      if (opts && viewIds.includes(opts.view)) {
        const target = opts.view === 'inbox' && data && !inboxAllowed ? 'mine' : opts.view
        np.set('view', target)
      }
      if (opts && HR_REQUEST_STATUS_IDS.includes(opts.status)) np.set('status', opts.status)
      if (opts && (opts.view || opts.status)) { np.delete('source'); np.delete('request') }
    } else {
      np.delete('view'); np.delete('status'); np.delete('source'); np.delete('request')
    }
    if (!rangeCheck.ok) { np.delete('from'); np.delete('to') }
    setQueryNotice('')
    setParams(np)
  }
  function openFromOverview(next, opts) {
    tabTarget.current = opts?.anchor || 'blv-tab-' + next
    goTab(next, opts)
  }
  function openHrDetail(rawId) {
    const raw = rawId && typeof rawId === 'object' ? rawId.id : rawId
    const id = validateHrRequestId(String(raw == null ? '' : raw))
    if (!id) return
    const np = new URLSearchParams(params)
    np.set('tab', 'requests')
    np.set('view', 'mine')
    np.set('source', HR_REQUEST_SOURCE)
    np.set('request', id)
    if (rawStatus != null && !HR_REQUEST_STATUS_IDS.includes(rawStatus)) np.set('status', 'all')
    setQueryNotice('')
    setParams(np)
  }
  function openRequestDetail(rawId, fromView = 'mine') {
    const id = validateCenterRequestId(String(rawId == null ? '' : rawId))
    if (!id) return
    const np = new URLSearchParams(params)
    np.set('tab', 'requests')
    np.set('view', fromView === 'inbox' ? 'inbox' : 'mine')
    np.set('source', REQUEST_CENTER_SOURCE)
    np.set('request', id)
    if (rawStatus != null && !HR_REQUEST_STATUS_IDS.includes(rawStatus)) np.set('status', 'all')
    setQueryNotice('')
    setParams(np)
  }
  function closeDetail() {
    const np = new URLSearchParams(params)
    np.set('tab', 'requests')
    const curView = rawView && viewIds.includes(rawView) ? rawView : (rawSource === REQUEST_CENTER_SOURCE ? (view === 'inbox' ? 'inbox' : 'mine') : 'mine')
    np.set('view', curView === 'inbox' ? 'inbox' : (curView === 'config' ? 'config' : 'mine'))
    np.delete('source'); np.delete('request')
    setQueryNotice('')
    setParams(np, { replace: true })
  }
  function changeRequestView(nextView) {
    if (!viewIds.includes(nextView)) return
    if (nextView === 'inbox' && data && !inboxAllowed) return
    const np = new URLSearchParams(params)
    np.set('tab', 'requests')
    np.set('view', nextView)
    np.delete('source'); np.delete('request')
    if (rawStatus != null && !HR_REQUEST_STATUS_IDS.includes(rawStatus)) np.set('status', 'all')
    setQueryNotice('')
    setParams(np)
  }
  function changeRequestStatus(nextStatus) {
    if (!HR_REQUEST_STATUS_IDS.includes(nextStatus)) return
    const np = new URLSearchParams(params)
    np.set('tab', 'requests')
    np.set('view', 'mine')
    np.set('status', nextStatus)
    np.delete('source'); np.delete('request')
    setQueryNotice('')
    setParams(np)
  }
  function onTabKey(e) {
    const idx = TABS.findIndex(t => t.id === tab)
    let ni = null
    if (e.key === 'ArrowRight') ni = (idx + 1) % TABS.length
    else if (e.key === 'ArrowLeft') ni = (idx - 1 + TABS.length) % TABS.length
    else if (e.key === 'Home') ni = 0
    else if (e.key === 'End') ni = TABS.length - 1
    if (ni == null) return
    e.preventDefault()
    const id = TABS[ni].id
    goTab(id)
    requestAnimationFrame(() => { const el = document.getElementById('blv-tab-' + id); if (el) el.focus() })
  }
  function applyRange(from = rangeDraft.from, to = rangeDraft.to, close = true) {
    if (!from && !to) { resetRange(); return }
    const check = validateRangeParams(from, to)
    if (!check.ok || !from || !to) {
      setRangeError(check.error || 'Chọn đủ từ ngày và đến ngày.')
      return
    }
    const np = new URLSearchParams(params)
    np.set('tab', tab)
    np.set('from', check.from); np.set('to', check.to)
    setRangeDraft({ from: check.from, to: check.to })
    setRangeError(''); setQueryNotice('')
    setParams(np)
    if (close && rangeOpen) closeRange()
  }
  function resetRange() {
    const np = new URLSearchParams(params)
    np.set('tab', tab)
    np.delete('from'); np.delete('to')
    setRangeDraft({ from: currentWeek.from, to: currentWeek.to })
    setRangeError(''); setQueryNotice('')
    setParams(np)
    closeRange()
  }
  function closeRange() {
    setRangeOpen(false)
    rangeButton.current?.focus()
  }
  async function copyLink() {
    const sp = new URLSearchParams()
    sp.set('tab', tab)
    if (rangeCheck.explicit) { sp.set('from', range.from); sp.set('to', range.to) }
    if (tab === 'requests') {
      if (rawView && viewIds.includes(rawView)) sp.set('view', rawView)
      if (rawStatus && HR_REQUEST_STATUS_IDS.includes(rawStatus)) sp.set('status', rawStatus)
      if (detailSource === HR_REQUEST_SOURCE && detailId) { sp.set('view', 'mine'); sp.set('source', HR_REQUEST_SOURCE); sp.set('request', detailId) }
      else if (detailSource === REQUEST_CENTER_SOURCE && requestDetailId) {
        sp.set('view', view === 'inbox' ? 'inbox' : 'mine')
        sp.set('source', REQUEST_CENTER_SOURCE); sp.set('request', requestDetailId)
      }
    }
    const url = fullUrl('/ban-lam-viec?' + sp.toString())
    try {
      if (!navigator.clipboard || !navigator.clipboard.writeText) throw new Error('no clipboard')
      await navigator.clipboard.writeText(url)
      showToast('Đã sao chép liên kết Bàn làm việc')
    } catch (e) {
      setNotice({ kind: 'warn', text: 'Không sao chép được tự động. Liên kết: ' + url })
    }
  }

  /* ---------- Lỗi thao tác chung ---------- */
  async function failAction(e, captured, reloads = {}) {
    if (ctxRef.current !== captured) return null
    const info = errorInfo(e)
    if (info.kind === 'auth' || info.kind === 'abort') return info
    if (info.kind === 'forbidden') access.reload()
    let text = info.message || 'Không thực hiện được thao tác.'
    if (info.kind === 'forbidden') text = 'Tài khoản không còn quyền thực hiện thao tác này. Đã cập nhật lại quyền.'
    else if (info.kind === 'notfound') text = 'Mục này không còn tồn tại hoặc bạn không được xem. Đã tải lại dữ liệu.'
    else if (info.kind === 'conflict') text = info.message || 'Dữ liệu đã thay đổi ở nơi khác. Đã tải lại trạng thái mới.'
    else if (info.uncertain) text = 'Chưa rõ kết quả lưu (mất phản hồi/quá thời gian chờ). Đã tải lại dữ liệu để đối soát; kiểm tra trước khi thử lại.'
    setNotice({ kind: info.kind === 'forbidden' || (info.kind === 'error' && !info.uncertain) ? 'error' : 'warn', text })
    const jobs = [ov.reload()]
    if (reloads.todos) jobs.push(todosPage.reload())
    if (reloads.hr) jobs.push(hrPage.reload())
    await Promise.allSettled(jobs)
    return info
  }

  /* ---------- Việc cá nhân ---------- */
  async function handleTodoToggle(todo) {
    const captured = ctxRef.current
    const id = String(todo.id)
    if (!todo || !caps.todoEdit || todoBusy[id]) return
    setTodoBusy(prev => ({ ...prev, [id]: true }))
    const targetDone = !todo.done
    try {
      await api.updateTodo(id, { version: todo.version, done: targetDone })
      if (ctxRef.current !== captured) return
      showToast(targetDone ? 'Đã đánh dấu hoàn thành' : 'Đã mở lại việc')
      await Promise.allSettled([ov.reload(), todosPage.reload()])
    } catch (e) {
      await failAction(e, captured, { todos: true })
    } finally {
      if (ctxRef.current === captured) setTodoBusy(prev => { const n = { ...prev }; delete n[id]; return n })
    }
  }

  async function handleTodoSubmit(values, meta) {
    const captured = ctxRef.current
    const base = meta && meta.base
    if (base ? !caps.todoEdit : !caps.todoCreate) return { ok: false, kind: 'forbidden', error: 'Tài khoản không còn quyền với việc cá nhân.' }
    if (!base) {
      try {
        await api.createTodo(values)
        if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
        showToast('Đã thêm việc cá nhân')
        await Promise.allSettled([ov.reload(), todosPage.reload()])
        return { ok: true }
      } catch (e) {
        if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
        const info = errorInfo(e)
        if (info.kind === 'auth' || info.kind === 'abort') return { ok: false, kind: 'stale' }
        if (info.kind === 'forbidden') {
          access.reload()
          await Promise.allSettled([ov.reload(), todosPage.reload()])
          if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
        }
        if (info.uncertain) {
          let reconciled = true
          try { await api.listTodos({ status: 'open', limit: 10 }) } catch (re) { reconciled = false }
          await Promise.allSettled([ov.reload(), todosPage.reload()])
          if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
          return {
            ok: false, kind: 'uncertain',
            error: reconciled
              ? 'Chưa rõ kết quả lưu. Đã tải lại danh sách để đối soát; hãy kiểm tra danh sách trước khi gửi lại (tránh tạo trùng).'
              : 'Chưa rõ kết quả lưu và chưa đối soát được danh sách. Kiểm tra kết nối trước khi gửi lại.',
          }
        }
        return { ok: false, kind: info.kind, error: info.kind === 'forbidden' ? 'Tài khoản không còn quyền tạo việc cá nhân.' : info.message }
      }
    }
    const p = buildTodoPatch(base, values)
    if (!p.ok) return { ok: false, kind: 'invalid', errors: p.errors, error: p.error }
    if (!p.changed) return { ok: true }
    try {
      await api.updateTodo(base.id, p.patch)
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      showToast('Đã lưu việc cá nhân')
      await Promise.allSettled([ov.reload(), todosPage.reload()])
      return { ok: true }
    } catch (e) {
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      const info = errorInfo(e)
      if (info.kind === 'auth' || info.kind === 'abort') return { ok: false, kind: 'stale' }
      if (info.kind === 'forbidden') access.reload()
      let latest = null
      if (info.kind === 'conflict') {
        try {
          const r = await api.listTodos({ status: 'all', limit: 100 })
          const items = r && Array.isArray(r.items) ? r.items : []
          latest = items.find(x => String(x.id) === String(base.id)) || null
        } catch (re) { latest = null }
      }
      if (info.uncertain || info.kind === 'conflict' || info.kind === 'notfound' || info.kind === 'forbidden') await Promise.allSettled([ov.reload(), todosPage.reload()])
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      let msg = info.message || 'Không lưu được việc cá nhân.'
      if (info.kind === 'forbidden') msg = 'Tài khoản không còn quyền sửa việc cá nhân. Đã cập nhật lại quyền; bản nhập vẫn được giữ.'
      else if (info.kind === 'notfound') msg = 'Việc không còn tồn tại hoặc bạn không được xem. Bản nhập vẫn được giữ; hãy đóng và thêm việc mới nếu cần.'
      else if (info.kind === 'conflict' && !latest) msg = 'Việc đã thay đổi ở nơi khác. Đã tải lại danh sách; bản nhập vẫn được giữ và chưa ghi đè.'
      else if (info.uncertain) msg = 'Chưa rõ kết quả lưu. Đã tải lại danh sách để đối soát; bản nhập vẫn được giữ và chưa tự gửi lại.'
      return { ok: false, kind: info.kind, code: info.code, error: msg, latest }
    }
  }

  async function handleTodoDelete(todo) {
    if (!todo || !caps.todoDelete) return { ok: false, close: true, kind: 'forbidden' }
    const captured = ctxRef.current
    try {
      await api.deleteTodo(todo.id, todo.version)
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      showToast('Đã xóa việc cá nhân')
      await Promise.allSettled([ov.reload(), todosPage.reload()])
      return { ok: true }
    } catch (e) {
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      const info = errorInfo(e)
      if (info.kind === 'auth' || info.kind === 'abort') return { ok: false, close: true }
      if (info.kind === 'forbidden') access.reload()
      let text = info.message || 'Không xóa được việc cá nhân.'
      if (info.kind === 'conflict') text = 'Việc đã thay đổi ở nơi khác. Đã tải lại danh sách; hãy xác nhận lại nếu vẫn muốn xóa.'
      else if (info.kind === 'notfound') text = 'Việc không còn tồn tại hoặc bạn không được xem. Đã tải lại danh sách.'
      else if (info.uncertain) text = 'Chưa rõ kết quả xóa. Đã tải lại danh sách để đối soát; kiểm tra trước khi thực hiện lại.'
      else if (info.kind === 'forbidden') text = 'Tài khoản không còn quyền xóa việc cá nhân. Đã cập nhật lại quyền.'
      setNotice({ kind: info.kind === 'forbidden' || (info.kind === 'error' && !info.uncertain) ? 'error' : 'warn', text })
      await Promise.allSettled([ov.reload(), todosPage.reload()])
      return { ok: false, close: true }
    }
  }

  /* ---------- Đơn HR ---------- */
  async function handleHrSubmit(body) {
    if (!caps.hrRequestCreate) return { ok: false, kind: 'forbidden', error: 'Tài khoản không còn quyền tạo đơn HR.' }
    const captured = ctxRef.current
    try {
      const res = await api.createHrRequest(body)
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      if (res && typeof res === 'object') setLastCreatedHr({ record: res, ctx: captured })
      showToast('Đã gửi đơn HR')
      const np = new URLSearchParams(params)
      np.set('tab', 'requests')
      np.set('view', 'mine')
      np.set('status', 'all')
      np.delete('source'); np.delete('request')
      setParams(np)
      await Promise.allSettled([ov.reload(), hrPage.reload()])
      return { ok: true }
    } catch (e) {
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      const info = errorInfo(e)
      if (info.kind === 'auth' || info.kind === 'abort') return { ok: false, kind: 'stale' }
      if (info.kind === 'forbidden') {
        access.reload()
        await Promise.allSettled([ov.reload(), hrPage.reload()])
        if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      }
      if (info.uncertain) {
        let reconcileNote = ''
        try { await api.listHrRequests({ limit: 25 }) } catch (re) {
          const ri = errorInfo(re)
          reconcileNote = ri.kind === 'forbidden' ? 'forbidden' : 'failed'
        }
        await Promise.allSettled([ov.reload(), hrPage.reload()])
        if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
        let msg = 'Chưa rõ kết quả gửi đơn (mất phản hồi/quá thời gian). Đã đối soát danh sách; bạn có thể gửi lại an toàn bằng cùng mã chống trùng.'
        if (reconcileNote === 'forbidden') msg = 'Chưa rõ kết quả gửi đơn. Bạn không có quyền xem danh sách để đối soát; vẫn có thể gửi lại an toàn bằng cùng mã chống trùng.'
        else if (reconcileNote === 'failed') msg = 'Chưa rõ kết quả gửi đơn và chưa đối soát được danh sách. Kiểm tra kết nối rồi gửi lại bằng cùng mã chống trùng.'
        return { ok: false, kind: 'uncertain', code: info.code, error: msg }
      }
      if (info.kind === 'conflict') await Promise.allSettled([ov.reload(), hrPage.reload()])
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      return { ok: false, kind: info.kind === 'invalid' ? 'invalid' : 'error', code: info.code, error: hrErrorMessage(info) }
    }
  }

  /* ---------- Một form tạo đơn duy nhất cho 11 loại: HR (3) + liên phòng (8) ---------- */
  async function handleCreateSubmit(payload) {
    if (!payload || typeof payload.type !== 'string') return { ok: false, kind: 'invalid', code: 'INVALID_INPUT', error: 'Loại đơn không hợp lệ.' }
    if (HR_CREATE_TYPES.includes(payload.type)) return handleHrSubmit(payload)
    return handleRequestSubmit(payload)
  }

  /* ---------- Phiếu yêu cầu liên phòng (spec 12; nguồn requests) ---------- */
  async function handleRequestSubmit(payload) {
    const captured = ctxRef.current
    const type = payload && payload.type
    if (!REQUEST_CENTER_TYPES.includes(type)) return { ok: false, kind: 'invalid', code: 'INVALID_INPUT', error: 'Loại yêu cầu không hợp lệ.' }
    const cap = requestCatalog.data && requestCatalog.data[type]
    if (!cap || cap.canSubmit !== true) {
      requestCatalog.reload()
      return { ok: false, kind: 'notconfigured', code: 'POLICY_NOT_CONFIGURED', error: requestCenterErrorMessage({ status: 409, code: 'POLICY_NOT_CONFIGURED' }) }
    }
    try {
      const res = await api.createRequest(payload)
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      const item = normalizeRequestView(res)
      showToast('Đã gửi phiếu yêu cầu')
      setRequestDialog(null)
      if (item && item.id) {
        const np = new URLSearchParams(params)
        np.set('tab', 'requests')
        np.set('view', 'mine')
        np.set('source', REQUEST_CENTER_SOURCE)
        np.set('request', item.id)
        if (rawStatus != null && !HR_REQUEST_STATUS_IDS.includes(rawStatus)) np.set('status', 'all')
        setQueryNotice('')
        setParams(np)
      }
      await Promise.allSettled([requestPage.reload(), requestInbox.reload(), requestCatalog.reload()])
      return { ok: true }
    } catch (e) {
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      const info = errorInfo(e)
      if (info.kind === 'auth' || info.kind === 'abort') return { ok: false, kind: 'stale' }
      if (info.code === 'POLICY_NOT_CONFIGURED') {
        requestCatalog.reload()
        return { ok: false, kind: 'notconfigured', code: info.code, error: requestCenterErrorMessage(e) }
      }
      if (info.kind === 'forbidden') {
        access.reload()
        await Promise.allSettled([requestCatalog.reload(), requestPage.reload()])
        if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
        return { ok: false, kind: 'error', code: info.code || 'FORBIDDEN', error: requestCenterErrorMessage(e) }
      }
      if (info.uncertain) {
        let reconciled = true
        try { await api.listMyRequests({ status: 'all', limit: 25 }) } catch (re) { reconciled = false }
        await Promise.allSettled([requestPage.reload(), requestInbox.reload(), requestCatalog.reload()])
        if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
        return {
          ok: false, kind: 'uncertain', code: info.code,
          error: reconciled
            ? 'Chưa rõ kết quả gửi phiếu (mất phản hồi/quá thời gian). Đã tải lại danh sách để đối soát; bấm gửi lại an toàn bằng cùng mã chống trùng nếu phiếu chưa xuất hiện.'
            : 'Chưa rõ kết quả gửi phiếu và chưa đối soát được danh sách. Kiểm tra kết nối rồi gửi lại bằng cùng mã chống trùng.',
        }
      }
      if (info.kind === 'conflict') await Promise.allSettled([requestPage.reload(), requestCatalog.reload()])
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      return { ok: false, kind: info.kind === 'invalid' ? 'invalid' : info.kind, code: info.code, error: requestCenterErrorMessage(e) }
    }
  }

  async function handleRequestDecide(item, body) {
    if (!item || !item.id) return { ok: false, kind: 'stale' }
    if (!item.capabilities || !item.capabilities.canDecide) return { ok: false, kind: 'forbidden', error: 'Bạn không phải người được giao xử lý bước hiện tại.' }
    const captured = ctxRef.current
    const decision = body && body.decision
    if (decision !== 'approve' && decision !== 'reject') return { ok: false, kind: 'invalid', error: 'Quyết định không hợp lệ.' }
    const note = typeof body.note === 'string' ? body.note.trim() : ''
    if (decision === 'reject' && !note) return { ok: false, kind: 'invalid', error: 'Vui lòng nhập lý do từ chối.' }
    const reqBody = { version: item.version, decision }
    if (note) reqBody.note = note
    try {
      await api.decideRequest(item.id, reqBody)
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      showToast(decision === 'approve' ? 'Đã duyệt đề nghị' : 'Đã từ chối đề nghị')
      await Promise.allSettled([requestDetailReq.reload(), requestInbox.reload(), requestPage.reload(), requestCatalog.reload()])
      return { ok: true }
    } catch (e) {
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      const info = errorInfo(e)
      if (info.kind === 'auth' || info.kind === 'abort') return { ok: false, kind: 'stale' }
      if (info.kind === 'forbidden') access.reload()
      if (info.kind === 'conflict' || info.kind === 'notfound' || info.uncertain || info.kind === 'forbidden') {
        await Promise.allSettled([requestDetailReq.reload(), requestInbox.reload(), requestPage.reload()])
      }
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      if (info.uncertain) {
        return { ok: false, kind: 'uncertain', code: info.code, error: 'Chưa rõ kết quả xử lý phiếu (mất phản hồi/quá thời gian). Đã tải lại trạng thái mới nhất; kiểm tra trước khi thao tác lại.' }
      }
      return { ok: false, kind: info.kind, code: info.code, error: requestCenterErrorMessage(e) }
    }
  }

  async function handlePoliciesSave(type, body) {
    if (!canConfigure) return { ok: false, kind: 'forbidden', error: 'Chỉ quản trị công ty được cấu hình duyệt.' }
    const captured = ctxRef.current
    try {
      await api.updateRequestPolicy(type, body)
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      showToast('Đã lưu cấu hình duyệt')
      await Promise.allSettled([requestPolicies.reload(), requestCatalog.reload()])
      return { ok: true }
    } catch (e) {
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      const info = errorInfo(e)
      if (info.kind === 'auth' || info.kind === 'abort') return { ok: false, kind: 'stale' }
      if (info.kind === 'forbidden') {
        access.reload()
        await Promise.allSettled([requestPolicies.reload(), requestCatalog.reload()])
        if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      }
      if (info.uncertain) {
        return { ok: false, kind: 'uncertain', code: info.code, error: 'Chưa rõ kết quả lưu cấu hình (mất phản hồi/quá thời gian). Chưa tự gửi lại; hãy kiểm tra hoặc tải lại cấu hình trước khi thử lại.' }
      }
      return { ok: false, kind: info.kind, code: info.code, error: info.kind === 'conflict' ? 'Cấu hình đã được thay đổi ở nơi khác. Hãy tải lại cấu hình mới trước khi lưu để không ghi đè.' : requestCenterErrorMessage(e) }
    }
  }

  /* ---------- Sales quick-write (chỉ khi nguồn bật canComplete) ---------- */
  async function handleSalesComplete(task) {
    if (!SALES_QUICK_WRITE_ENABLED || !task || task.source !== 'sales' || !task.canComplete) return
    const captured = ctxRef.current
    const key = task.source + ':' + task.sourceId
    if (salesBusyId) return
    setSalesBusyId(key)
    const target = task.done === true ? false : true
    try {
      await api.completeSalesTask(task.sourceId, target)
      if (ctxRef.current !== captured) return
      showToast(target ? 'Đã hoàn tất công việc' : 'Đã mở lại công việc')
      await ov.reload()
    } catch (e) {
      await failAction(e, captured)
    } finally {
      if (ctxRef.current === captured) setSalesBusyId('')
    }
  }

  /* ---------- Thông báo ---------- */
  async function handleNotifRead(n) {
    if (!n || n.isRead) return
    const captured = ctxRef.current
    if (notifBusyId) return
    setNotifBusyId(String(n.id))
    try {
      await api.markNotificationRead(n.id)
      if (ctxRef.current !== captured) return
      showToast('Đã đánh dấu đọc thông báo')
      await ov.reload()
      window.dispatchEvent(new CustomEvent('dezon:notifications-changed', { detail: { source: 'workbench' } }))
    } catch (e) {
      await failAction(e, captured)
    } finally {
      if (ctxRef.current === captured) setNotifBusyId('')
    }
  }
  async function handleNotifReadAll() {
    const captured = ctxRef.current
    if (notifAllBusy) return
    setNotifAllBusy(true)
    try {
      await api.markAllNotificationsRead()
      if (ctxRef.current !== captured) return
      showToast('Đã đánh dấu đọc tất cả thông báo')
      await ov.reload()
      window.dispatchEvent(new CustomEvent('dezon:notifications-changed', { detail: { source: 'workbench' } }))
    } catch (e) {
      await failAction(e, captured)
    } finally {
      if (ctxRef.current === captured) setNotifAllBusy(false)
    }
  }
  function handleNotifOpen(n, dest) {
    const path = dest && safeInternalPath(dest.path)
    if (!path) return
    if (n && !n.isRead) {
      api.markNotificationRead(n.id).then(() => {
        window.dispatchEvent(new CustomEvent('dezon:notifications-changed', { detail: { source: 'workbench' } }))
      }, () => {})
    }
    navigate(path)
  }

  /* ---------- Tùy chọn hiển thị ---------- */
  async function handlePrefsSave(value) {
    if (!prefsOk) return { ok: false, kind: 'unsupported', error: 'Chưa hỗ trợ lưu tùy chọn hiển thị.' }
    const captured = ctxRef.current
    try {
      const res = await api.setWorkbenchPrefs(value)
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      if (value === null) setPrefs(defaultPrefs())
      else {
        const ret = res && res.uiPrefs && res.uiPrefs.workbench
        const raw = ret != null ? ret : value
        const check = validatePrefsValue(raw)
        setPrefs(check.ok ? check.value : normalizePrefs(raw))
      }
      setHasSavedPrefs(value !== null)
      showToast(value === null ? 'Đã đặt lại bố cục mặc định' : 'Đã lưu tùy chọn hiển thị')
      return { ok: true }
    } catch (e) {
      if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      const info = errorInfo(e)
      if (info.kind === 'forbidden') {
        access.reload()
        await Promise.allSettled([ov.reload()])
        if (ctxRef.current !== captured) return { ok: false, kind: 'stale' }
      }
      return { ok: false, kind: info.kind, error: info.message || 'Không lưu được tùy chọn hiển thị.' }
    }
  }

  if (!me || !access.can('banlamviec', 'main')) {
    return (
      <div className="blv-page">
        <div className="blv-scroll">
          <StatusView kind="forbidden" title="Chưa được cấp quyền Bàn làm việc" message="Tài khoản chưa được cấp quyền xem Bàn làm việc (banlamviec/main). Nhờ quản trị viên cấp quyền." onRetry={access.reload} />
        </div>
      </div>
    )
  }

  const allowedIds = data ? DEFAULT_WIDGETS.filter(id => widgetAllowed(data, id)) : DEFAULT_WIDGETS
  const today = data?.today || todayFallback
  const from = range.from
  const to = range.to
  const rangeLabel = from === to ? fmtDateVN(from) : `${fmtDateVN(from)} – ${fmtDateVN(to)}`
  const shortRangeLabel = from === to ? fmtDateVN(from).slice(0, 5) : `${fmtDateVN(from).slice(0, 5)} – ${fmtDateVN(to).slice(0, 5)}`
  const showOverview = tab === 'overview'
  const canAddTodo = showOverview && caps.todoCreate && effectiveWidgets(prefs, allowedIds).includes('todos')
  const openTodo = () => setTodoDialog({ mode: 'create', todo: null, ctx: ctxKey })
  const busy = todoBusy

  return (
    <div className="blv-page">
      <header className="blv-header">
        <SidebarToggle path="/ban-lam-viec" className="blv-header-icon" />
        <h1 className="blv-header-title">Bàn làm việc</h1>
        <div className="hdr-tabs" role="tablist" aria-label="Các mục Bàn làm việc" onKeyDown={onTabKey}>
          {TABS.map(t => (
            <button key={t.id} id={'blv-tab-' + t.id} type="button" role="tab" aria-controls={'blv-panel-' + t.id}
              aria-selected={tab === t.id} tabIndex={tab === t.id ? 0 : -1}
              className={`hdr-tab${tab === t.id ? ' active' : ''}`} onClick={() => goTab(t.id)}>{t.label}</button>
          ))}
        </div>
        <div className="blv-header-actions">
          <button type="button" className="blv-icon-btn" title="Tải lại dữ liệu" aria-label="Tải lại dữ liệu" disabled={ov.refreshing} onClick={ov.reload}>
            <Icon name="refresh" size={16} className={ov.refreshing ? 'blv-spin' : undefined} />
          </button>
          <button type="button" className="blv-btn ghost blv-settings" aria-label="Tùy chỉnh" disabled={!data} title={data && !prefsOk ? 'Lưu tùy chọn hiển thị chưa sẵn sàng' : 'Tùy chỉnh'} onClick={() => setPrefsDialog({ ctx: ctxKey })}><Icon name="sliders" size={16} /><span>Tùy chỉnh</span></button>
          <button type="button" className="blv-icon-btn" title="Sao chép liên kết" aria-label="Sao chép liên kết" onClick={copyLink}><Icon name="link" size={16} /></button>
          <NotifBell />
          <button type="button" className="blv-icon-btn" title={theme === 'dark' ? 'Chuyển giao diện sáng' : 'Chuyển giao diện tối'}
            aria-label="Chuyển giao diện sáng / tối" onClick={toggleTheme}>
            <Icon name={theme === 'dark' ? 'sun' : 'moon'} size={16} />
          </button>
        </div>
      </header>

      <div className="blv-scroll" ref={scrollRef}>
        {queryNotice ? (
          <div className="blv-alert warn" role="alert">
            <span>{queryNotice}</span>
            <button type="button" className="blv-btn ghost sm" onClick={() => setQueryNotice('')}>Đóng</button>
          </div>
        ) : null}
        {notice ? (
          <div className={`blv-alert ${notice.kind}`} role={notice.kind === 'error' ? 'alert' : 'status'}>
            <span>{notice.text}</span>
            <button type="button" className="blv-btn ghost sm" onClick={() => setNotice(null)}>Đóng</button>
          </div>
        ) : null}

        {!wbDisabled ? (
          <div className="blv-context">
            <div className={`blv-context-head${showOverview ? ' overview' : ''}`}>
              <div className="blv-context-title">
                <h2>Xin chào, {greetingName(me)}</h2>
              </div>
              <div className="blv-context-actions">
                <div className="blv-range-anchor" ref={rangeAnchor}>
                <div className="blv-week-picker" role="group" aria-label="Chọn tuần">
                <button type="button" className="blv-week-arrow" aria-label="Tuần trước" onClick={() => { const w = weekOfIso(addDaysIso(weekOfIso(from).from, -7)); applyRange(w.from, w.to) }}><Icon name="arrowLeft" size={15} /></button>
                <button ref={rangeButton} type="button" className="blv-btn ghost blv-period"
                  aria-label={`Khoảng ngày: ${rangeLabel}`} aria-expanded={rangeOpen} aria-controls="blv-range-panel"
                  onClick={() => setRangeOpen(open => !open)}>
                  <Icon name="calendar" size={16} />
                  <span className="blv-period-full">{rangeLabel}</span><span className="blv-period-short">{shortRangeLabel}</span>
                  <Icon name={rangeOpen ? 'chevronUp' : 'chevronDown'} size={14} />
                </button>
                <button type="button" className="blv-week-arrow" aria-label="Tuần sau" onClick={() => { const w = weekOfIso(addDaysIso(weekOfIso(from).from, 7)); applyRange(w.from, w.to) }}><Icon name="chevronRight" size={15} /></button>
                </div>
            <div id="blv-range-panel" className="blv-range-panel" hidden={!rangeOpen} role="group" aria-label="Chọn khoảng ngày">
              {rangeOpen ? (
                <>
                  <div className="blv-range-fields">
                    <div className="blv-range-field">
                      <span>Từ ngày</span>
                      <DatePicker value={rangeDraft.from} onChange={v => { if (v) applyRange(v, v > rangeDraft.to ? v : rangeDraft.to, false) }} ariaLabel="Từ ngày" />
                    </div>
                    <div className="blv-range-field">
                      <span>Đến ngày</span>
                      <DatePicker value={rangeDraft.to} onChange={v => { if (v) applyRange(v < rangeDraft.from ? v : rangeDraft.from, v, false) }} ariaLabel="Đến ngày" />
                    </div>
                    <div className="blv-range-actions">
                      <button type="button" className="blv-btn ghost" onClick={() => applyRange(today, today)}>Hôm nay</button>
                      <button type="button" className="blv-btn ghost" onClick={resetRange}>Tuần này</button>
                    </div>
                  </div>
                  {rangeError ? <div className="blv-field-err" role="alert">{rangeError}</div> : null}
                </>
              ) : null}
            </div>
                </div>
                {canAddTodo ? (
                  <button type="button" className="blv-btn blv-add" onClick={openTodo}>
                    <Icon name="plus" size={16} />Thêm việc
                  </button>
                ) : null}
              </div>
              {ov.refreshing ? <span className="blv-visually-hidden" role="status">Đang tải lại dữ liệu…</span> : null}
            </div>

          </div>
        ) : null}

        <main className="blv-main" id={'blv-panel-' + tab} role="tabpanel" aria-labelledby={'blv-tab-' + tab}>
          {wbDisabled ? (
            <div className="blv-tab">
              <StatusView kind="forbidden" title="Bàn làm việc đang tạm tắt" message="Quản trị viên đang tạm tắt Bàn làm việc. Các trang nghiệp vụ khác vẫn hoạt động bình thường." onRetry={ov.reload} />
            </div>
          ) : null}
          {!wbDisabled && tab === 'overview' ? (
            <>
              {data ? <SummaryStrip data={data} requestInbox={requestInbox} /> : null}
              <OverviewTab key={ctxKey}
                overview={ov} prefs={prefs} caps={caps} busy={busy} requestInbox={requestInbox}
                salesBusyId={salesBusyId} notifBusyId={notifBusyId} notifAllBusy={notifAllBusy}
                onTodoToggle={handleTodoToggle} onTodoEdit={t => setTodoDialog({ mode: 'edit', todo: t, ctx: ctxKey })}
                onTodoDelete={t => setDeleteTodo({ todo: t, ctx: ctxKey })}
                onHrCreate={() => setRequestDialog({ ctx: ctxKey, type: 'leave', blockedNotice: caps.hrRequestCreate ? '' : 'Tài khoản chưa thể gửi đơn HR tại Workbench lúc này.' })}
                onOpenHr={openHrDetail}
                onNotifRead={handleNotifRead} onNotifReadAll={handleNotifReadAll} onNotifOpen={handleNotifOpen}
                onSalesComplete={handleSalesComplete} onGoTab={openFromOverview} onOpenPrefs={() => setPrefsDialog({ ctx: ctxKey })}
              />
            </>
          ) : null}
          {!wbDisabled && tab === 'tasks' ? (
            <TasksTab
              overview={ov} taskSection={taskSection} setTaskSection={setTaskSection}
              todosFilter={todosFilter} setTodosFilter={setTodosFilter} todosPage={todosPage}
              caps={caps} todoBusy={busy} salesBusyId={salesBusyId} onSalesComplete={handleSalesComplete}
              onTodoToggle={handleTodoToggle} onTodoEdit={t => setTodoDialog({ mode: 'edit', todo: t, ctx: ctxKey })}
              onTodoDelete={t => setDeleteTodo({ todo: t, ctx: ctxKey })} onTodoCreate={openTodo}
            />
          ) : null}
          {!wbDisabled && tab === 'requests' ? (
            <RequestsTab key={ctxKey} overview={ov} hrPage={hrPage} detail={hrDetailReq} detailId={detailId}
              detailSource={detailSource} requestDetail={requestDetailReq} requestDetailId={requestDetailId}
              requestPage={requestPage} requestInbox={requestInbox} requestCatalog={requestCatalog} requestPolicies={requestPolicies}
              view={view} status={status} inboxAllowed={inboxAllowed} caps={caps} canConfigure={canConfigure}
              createdHr={lastCreatedHr && lastCreatedHr.ctx === ctxKey ? lastCreatedHr.record : null}
              onCreateHr={(type, st) => {
                const typ = type || 'leave'
                if (!HR_CREATE_TYPES.includes(typ)) return
                const blocked = st && st.canLaunch === false ? (st.note || '') : (caps.hrRequestCreate ? '' : 'Tài khoản chưa thể gửi đơn HR tại Workbench lúc này.')
                setRequestDialog({ ctx: ctxKey, type: typ, blockedNotice: blocked })
              }} onHrReload={hrPage.reload}
              onCreateRequest={(type, st) => {
                if (!REQUEST_CENTER_TYPES.includes(type)) return
                setRequestDialog({ ctx: ctxKey, type, blockedNotice: st && st.canLaunch === false ? (st.note || '') : '' })
              }}
              onOpenHr={openHrDetail} onOpenRequest={openRequestDetail} onCloseDetail={closeDetail}
              onDecideRequest={handleRequestDecide}
              onPoliciesReload={requestPolicies.reload} onPoliciesSave={handlePoliciesSave}
              onViewChange={changeRequestView} onStatusChange={changeRequestStatus} />
          ) : null}
        </main>
      </div>

      {todoDialog && todoDialog.ctx === ctxKey ? (
        <TodoFormDialog
          key={`${todoDialog.mode}:${todoDialog.todo ? todoDialog.todo.id : 'new'}`}
          mode={todoDialog.mode} todo={todoDialog.todo}
          departments={departments.items} departmentsStatus={departments.status} departmentsError={departments.error}
          onReloadDepartments={departments.reload}
          onClose={() => setTodoDialog(null)} onSubmit={handleTodoSubmit}
        />
      ) : null}
      {deleteTodo && deleteTodo.ctx === ctxKey ? (
        <TodoDeleteDialog todo={deleteTodo.todo} onClose={() => setDeleteTodo(null)} onConfirm={handleTodoDelete} />
      ) : null}
      {requestDialog && requestDialog.ctx === ctxKey && REQUEST_CREATE_FORMS[requestDialog.type] ? (
        <RequestFormDialog key={requestDialog.type} type={requestDialog.type} currentUserId={uid}
          currentUserName={me ? (me.hoTen || me.username || me.name || '') : ''} blockedNotice={requestDialog.blockedNotice || ''}
          onClose={() => setRequestDialog(null)} onSubmit={handleCreateSubmit} />
      ) : null}
      {prefsDialog && prefsDialog.ctx === ctxKey ? (
        <PrefsDialog prefs={prefs} allowedIds={allowedIds} supported={prefsOk} hasSavedPrefs={hasSavedPrefs} onClose={() => setPrefsDialog(null)} onSave={handlePrefsSave} />
      ) : null}
      {toast ? <div className={`blv-toast ${toast.kind}`} role="status" aria-live="polite">{toast.text}</div> : null}
    </div>
  )
}
