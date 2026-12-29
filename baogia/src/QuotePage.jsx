import { lazy, Suspense, useCallback, useEffect, useRef, useState } from 'react'
import { useLocation, useNavigate, useNavigationType, useSearchParams } from 'react-router-dom'
import { useTheme } from './theme'
import { can, isSupplier, logout, retry, useSession } from './session'
import { reportClientError } from './api/http'
import Icon from './ui/Icon'
import NotifBell from './ui/NotifBell'
import UserMenu from './ui/UserMenu'
import ModalHost from './ui/ModalHost'
import StatusView from './ui/StatusView'
import ErrorBoundary from './ui/ErrorBoundary'
import { useFitLevel } from './ui/useFitLevel'
import { qsCloseDialogs, qsConfirm } from './ui/dialogs'
import QuoteList from './quote/QuoteList'
import QuoteDetail from './quote/QuoteDetail'
import QuoteSheetPick from './quote/QuoteSheetPick'

/* Trang Báo giá của nhà cung cấp: nhận yêu cầu báo giá do công ty khác gửi, nhập giá và gửi lại.
   /?id=<id> mở thẳng Bảng báo giá của yêu cầu đó (thông báo rfq_*); /?tab=bang để trang tự chọn yêu cầu; /?tab=<khoá PAGES> mở trang đó.
   Lớp gốc .qs-page để có đủ biến màu, thu phóng và lớp hộp thoại. */
/* Các trang chép từ QS (DezonPages.jsx), nặng nên chỉ tải khi mở */
const DezonPages = lazy(() => import('./DezonPages'))
const PAGES = [
  ['dsntk', 'Đơn vị thiết kế', 'edit'], ['dsncc', 'Nhà cung cấp', 'building'], ['dsduan', 'Danh sách dự án', 'grid'],
  ['sanpham', 'Danh sách sản phẩm', 'listLines'], ['import', 'Nhập dữ liệu', 'upload'],
]

const TABS = [['dash', 'Bảng điều khiển', 'gauge'], ['bang', 'Bảng báo giá', 'receipt']]
const isPage = t => PAGES.some(([k]) => k === t)
const urlOf = id => (id ? '/?id=' + encodeURIComponent(id) : '/')
const query = id => (id ? { id } : {})

export default function QuotePage() {
  const { theme, toggleTheme } = useTheme()
  const { me, congTy, access } = useSession()
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const urlId = params.get('id') || ''
  const askTab = params.get('tab') || ''
  const urlTab = urlId || askTab === 'bang' ? 'bang' : isPage(askTab) ? askTab : 'dash'
  const [openId, setOpenId] = useState(urlId)
  const [tab, setTab] = useState(urlTab)   // tab đang hiện: theo địa chỉ, trừ lúc đang hỏi "Bỏ thay đổi" thì đứng yên
  const [reload, setReload] = useState(0)   // tăng = nạp lại yêu cầu đang mở từ đầu
  const [view, setView] = useState({ status: '', q: '' })
  const topRef = useRef(null)
  useFitLevel(topRef, 4, '.qs-tabs-row')

  /* Đang nhập dở: hỏi trước khi rời yêu cầu đang mở */
  const dirty = useRef(false)
  /* Nút Lùi của trình duyệt sang trang khác gỡ trang này ngay, không kịp hỏi. Nên khi bắt đầu nhập thì thêm 1 mục lịch sử cùng địa chỉ
     (state.bgnGuard): bấm Lùi chỉ rơi về mục trước đó, vẫn ở yêu cầu này, lúc đó mới hỏi (hiệu ứng theo location bên dưới). */
  const loc = useLocation()
  const navType = useNavigationType()
  const guarded = !!(loc.state && loc.state.bgnGuard)
  const guard = () => setParams(query(openId), { state: { bgnGuard: true } })
  const cur = useRef({})
  cur.current = { guarded, guard, urlTab }
  const onDirty = useCallback(v => {
    dirty.current = v
    if (v && !cur.current.guarded) cur.current.guard()
  }, [])
  const leave = useCallback(async go => {
    if (dirty.current && !(await qsConfirm({
      title: 'Bỏ các thay đổi chưa lưu?', note: 'Giá và ghi chú vừa nhập chưa được lưu, rời đi sẽ mất.', ok: 'Bỏ thay đổi', huy: 'Ở lại', nguyHiem: true,
    }))) return false
    dirty.current = false
    if (go) go()
    return true
  }, [])

  /* Yêu cầu đang mở theo ?id=; đổi địa chỉ (kể cả nút Lùi) khi đang nhập dở mà chọn ở lại thì trả địa chỉ về như cũ */
  useEffect(() => {
    if (urlId === openId) return undefined
    let live = true
    leave().then(ok => {
      // địa chỉ đổi tiếp trong lúc hỏi: phần đã đồng ý bỏ vẫn phải mất thật, không để biểu mẫu còn giá mà hết cảnh báo
      if (!live) { if (ok) setReload(x => x + 1); return }
      if (ok) { setOpenId(urlId); setTab(cur.current.urlTab) } else guard()
    })
    return () => { live = false }
  }, [urlId, openId])   // eslint-disable-line react-hooks/exhaustive-deps

  /* Vừa lùi khỏi mục canh: chưa lưu thì đặt lại mục canh rồi hỏi, đồng ý mới lùi thật; đã lưu thì lùi tiếp luôn.
     Chưa mở yêu cầu nào thì đổi địa chỉ chỉ là đổi tab */
  const last = useRef(null)
  const asking = useRef(false)
  useEffect(() => {
    const was = last.current
    last.current = { key: loc.key, guarded, urlId }
    if (!was || was.key === loc.key || urlId !== openId) return
    const back = was.guarded && !guarded && navType === 'POP' && was.urlId === urlId
    if (!dirty.current || guarded) {
      setTab(urlTab)
      if (back) navigate(-1)
      return
    }
    guard()
    if (!back || asking.current) return
    asking.current = true
    // nạp lại biểu mẫu trước khi lùi: phía sau không còn trang nào thì vẫn ở đây, và phần đã đồng ý bỏ phải mất thật
    leave(() => { setReload(x => x + 1); navigate(-2) }).finally(() => { asking.current = false })
  }, [loc.key])   // eslint-disable-line react-hooks/exhaustive-deps

  /* Bấm link rời trang hoặc đóng thẻ trình duyệt khi đang nhập dở */
  useEffect(() => {
    const click = e => {
      if (!dirty.current || e.button || e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return
      const a = e.target.closest && e.target.closest('a[href]')
      const u = a && a.target !== '_blank' && !a.hasAttribute('download') && new URL(a.href)   // link tải file không rời trang
      if (!u || u.origin !== window.location.origin) return
      e.preventDefault(); e.stopPropagation()
      leave(() => navigate(u.pathname + u.search + u.hash))
    }
    const unload = e => { if (dirty.current) { e.preventDefault(); e.returnValue = '' } }
    document.addEventListener('click', click, true)
    window.addEventListener('beforeunload', unload)
    return () => { document.removeEventListener('click', click, true); window.removeEventListener('beforeunload', unload) }
  }, [navigate, leave])
  useEffect(() => () => qsCloseDialogs(), [])

  const isSuper = !!me && me.role === 'super'
  /* Mở yêu cầu khác / về danh sách: hỏi trước khi đổi địa chỉ, chọn ở lại thì lịch sử trình duyệt không thêm mục nào */
  const open = id => { if (id !== openId) leave(() => setParams(query(id))) }
  /* Bảng điều khiển = về danh sách, đang nhập dở thì hỏi. Sang Bảng báo giá thì thêm mục lịch sử để nút Lùi về lại danh sách */
  const goTab = t => {
    if (t === tab) return
    if (t !== 'dash') leave(() => setParams({ tab: t }))
    else if (openId) open('')
    else setParams({}, { replace: tab === 'bang' })
  }
  const openNotif = n => {
    const id = n.refId != null ? String(n.refId) : ''
    // thông báo của chính yêu cầu đang mở: địa chỉ không đổi nên phải tự nạp lại
    leave(() => { if (id && id === openId) setReload(x => x + 1); else navigate(urlOf(id)) })
  }
  /* Đang nhập dở thì hỏi trước. Bỏ địa chỉ của yêu cầu đang mở để người đăng nhập sau không rơi vào yêu cầu của người trước */
  const signOut = () => leave(() => { navigate('/', { replace: true }); logout() })

  const outBtn = <div className="qsc-state-actions"><button type="button" className="qsc-btn" onClick={signOut}><Icon name="logOut" size={14} />Đăng xuất</button></div>
  const page = isPage(tab) ? tab : ''
  const [pagesOn, setPagesOn] = useState(false)   // đã mở một trang thì giữ luôn, không mất bộ lọc / phần đang nhập
  useEffect(() => { if (page) setPagesOn(true) }, [page])
  let allowed = false
  let body
  if (!me || (!isSuper && !access.ready && !access.error)) body = <StatusView kind="loading" message="Đang tải phân quyền…" />
  else if (!isSuper && !access.ready) body = <StatusView kind="error" title="Chưa tải được phân quyền" message={access.error} onRetry={retry}>{outBtn}</StatusView>
  else if (!isSupplier()) {
    body = <StatusView kind="empty" icon="lock" title="Trang dành cho nhà cung cấp" message="Trang Báo giá chỉ dùng cho tài khoản của công ty nhà cung cấp. Để gửi yêu cầu báo giá, mở Dezon Pro, trang QS, tab Yêu cầu báo giá.">{outBtn}</StatusView>
  } else if (page) {
    allowed = can(page)
    if (!allowed) body = <StatusView kind="empty" icon="lock" title="Chưa được cấp quyền" message="Tài khoản chưa được cấp quyền xem trang này. Liên hệ quản trị công ty để được cấp quyền." />
  } else if (!can('guibaogia')) {
    body = <StatusView kind="empty" icon="lock" title="Chưa được cấp quyền" message="Tài khoản chưa được cấp quyền xem yêu cầu báo giá. Liên hệ quản trị công ty để được cấp quyền.">{outBtn}</StatusView>
  } else {
    body = (
      <ErrorBoundary resetKey={openId} onError={e => reportClientError(e && e.message, 'render baogia', 'baogia')}>
        {openId
          ? <QuoteDetail key={openId + ':' + reload} id={openId} canEdit={can('guibaogia', 'edit')} canExport={can('*', 'export')}
            track={!isSuper} onDirty={onDirty} onBack={() => open('')} onPick={open} />
          : tab === 'bang' ? <QuoteSheetPick onPick={id => setParams(query(id), { replace: true })} />
            : <QuoteList view={view} setView={setView} canEdit={can('guibaogia', 'edit')} onOpen={open} />}
      </ErrorBoundary>
    )
  }

  const mau = congTy && congTy.mauChinh
  const brand = mau ? { '--primary': mau, '--blue': mau, '--dash-accent': mau } : undefined
  const pages = me && isSupplier() ? PAGES.filter(([k]) => can(k)) : []
  const padVar = page === 'sanpham' ? { '--qs-pad-t': '12px', '--qs-pad-b': '12px' } : null
  const name = me ? me.hoTen || me.username || '' : ''

  return (
    <div className="qs-page bgn-page" style={{ ...brand, ...padVar }}>
      <div className="qs-topbar" ref={topRef}>
        <span className="qs-hdr-icon"><Icon name="receipt" size={21} /></span>
        <span className="qs-hdr-title">Báo giá</span>
        <div className="qs-tabs-row">
          {TABS.map(([k, label, icon]) => (
            <button type="button" key={k} className={'qs-tab' + (tab === k ? ' active' : '')} title={label} aria-label={label} aria-current={tab === k ? 'page' : undefined} onClick={() => goTab(k)}>
              <Icon name={icon} size={18} className="qs-tab-ic" /><span className="qs-tab-t">{label}</span>
            </button>
          ))}
        </div>
        <div className="qs-top-actions">
          {pages.map(([k, label, icon]) => (
            <button type="button" key={k} className={'qs-top-btn' + (k === 'import' ? ' primary' : '') + (tab === k ? ' on' : '')} title={label} aria-label={label} aria-current={tab === k ? 'page' : undefined} onClick={() => goTab(k)}>
              <Icon name={icon} size={14} /><span>{label}</span>
            </button>
          ))}
          <button type="button" className="qs-top-btn icon" title="Chuyển giao diện sáng/tối" aria-label="Chuyển giao diện sáng/tối" onClick={toggleTheme}><Icon name={theme === 'dark' ? 'sun' : 'moon'} size={15} /></button>
          {me && <NotifBell onOpen={openNotif} />}
          {me && <UserMenu name={name} company={congTy && congTy.ten} onSignOut={signOut} />}
        </div>
      </div>
      {body && <div className="qs-scroll qs-scroll-dash bgn-scroll">{body}</div>}
      {(allowed || (pagesOn && me)) && (
        <ErrorBoundary resetKey={page} onError={e => reportClientError(e && e.message, 'tai trang baogia', page)}>
          <Suspense fallback={page ? <div className="qs-scroll qs-scroll-dash"><StatusView kind="loading" /></div> : null}>
            <DezonPages tab={allowed ? page : ''} onTab={goTab} />
          </Suspense>
        </ErrorBoundary>
      )}
      <ModalHost />
    </div>
  )
}
