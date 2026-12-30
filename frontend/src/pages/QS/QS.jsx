import { useEffect, useRef, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import './QS.css'
import { useTheme } from '../../hooks/useTheme'
import { usePageTabsHidden, useTabFallback } from '../../hooks/usePageTabs'
import Icon from '../../components/ui/Icon'
import SidebarToggle from '../../components/ui/SidebarToggle'
import OverviewTab from './components/OverviewTab'
import ProjectsTab from './components/ProjectsTab'
import BreakdownTab from './components/BreakdownTab'
import ProductsTab from './components/ProductsTab'
import CostTab from './components/CostTab'
import QuoteTab from './components/QuoteTab'
import PurchaseTab from './components/PurchaseTab'
import QuoteRequestTab from './components/rfq/QuoteRequestTab'
import RfqTabBadge from './components/rfq/RfqTabBadge'
import { nccSession_ } from './components/products/list/spActions'
import Dezbot, { loadAiPanelWidth } from './components/Dezbot'
import ImportTab from './components/importer/ImportTab'
import PCard from './components/project/PCard'
import ProjectGallery from './components/project/ProjectGallery'
import SupplierPage from './components/supplier/SupplierPage'
import DesignerPage from './components/designer/DesignerPage'
import QuickBar from './components/project/QuickBar'
import NotificationBell from './components/notifications/NotificationBell'
import ModalHost from './components/common/ModalHost'
import LarkItemsDialog from './components/lark/LarkItemsDialog'
import { LarkChangesHost } from './components/lark/LarkChangesDialog'
import ExpiryBanner from './components/common/ExpiryBanner'
import UpdateBanner from './components/common/UpdateBanner'
import StatusView from './components/common/StatusView'
import ErrorBoundary from './components/common/ErrorBoundary'
import { QsDataProvider } from './state/QsData'
import { useQsStore, showTab, retryBoot, canTab as legacyCanTab, viewAsNcc_ } from './state/store'
import { openQsLink, cancelQsLinks, linkKind } from './state/qsLink'
import { useQsCan } from './state/qsAccess'
import { retryStats_ } from './components/project/projectStats'
import { useQsSession } from './session/QsSession'
import { API_BASE, apiConfigured, reportClientError } from './api/http'
import DevSheetProbe from './state/DevSheetProbe'
import { useFitLevel } from './components/common/useFitLevel'

/* Tab chính, đúng thứ tự + mã tab của bản gốc (PUB/index.html:6580-6587); quyền xem theo phân quyền N21 (state/qsAccess.js useQsCan).
   icon: chỉ hiện khi thanh đầu trang thiếu chỗ (tab chỉ còn biểu tượng, data-fit 3 trong QS.css) */
const TABS = [
  { key: 'dash', label: 'Bảng điều khiển', icon: 'gauge' },
  { key: 'boc', label: 'Bóc tách', icon: 'layers' },
  { key: 'guibaogia', label: 'Yêu cầu báo giá', icon: 'send' },
  { key: 'chiphi', label: 'Chi phí', icon: 'banknote' },
  { key: 'export', label: 'Xuất báo giá', icon: 'fileText' },
  { key: 'muahang', label: 'Mua hàng', icon: 'cart' },
  { key: 'duan', label: 'Dự án', icon: 'folder' },
]
/* Băng dự án ẩn ở trang không thuộc 1 dự án và ở Bảng điều khiển (PUB/app.js:350-353) */
const NO_PCARD = { dash: 1, guibaogia: 1, sanpham: 1, import: 1, dsduan: 1, dsncc: 1, dsntk: 1 }
/* Công ty / Admin đã chuyển sang trang Cài đặt (QsSettingsPanels): tab của store còn trỏ tới đó thì /qs về tab đầu tiên được phép */
const SETTINGS_TABS = { admin: 1, congty: 1 }
const QB_TABS = { boc: 1, chiphi: 1, duan: 1, muahang: 1 }
/* Thứ tự chọn tab thay thế khi tab đang mở không còn quyền xem */
const FALLBACK_TABS = ['dash', 'boc', 'guibaogia', 'chiphi', 'export', 'muahang', 'duan', 'sanpham', 'import', 'dsduan', 'dsncc', 'dsntk']

const SYNC_SLOW = 5000
const luuLuc_ = ms => { const d = new Date(ms), p = n => String(n).padStart(2, '0'); return p(d.getHours()) + ':' + p(d.getMinutes()) + ' ' + p(d.getDate()) + '/' + p(d.getMonth() + 1) }

/* Hướng bố cục và khoảng cách của từng tab (giống style inline của các .qs-panel trong bản HTML) */
const PANEL_LAYOUT = {
  dash: { flexDirection: 'column', gap: 16, minHeight: '100%' },   // = khoảng cách giữa các khối trong Bảng điều khiển (dashboard.css); cao hết màn hình
  duan: { flexDirection: 'column', gap: 8, minHeight: '100%' },
  /* PCard nằm trên panel trong .qs-scroll: panel lấy phần còn lại (flex) để vừa khít màn hình như #v-boc (requests/1-1B.txt) */
  boc: { flexDirection: 'column', gap: 10, flex: '1 1 0', minHeight: 560 },
  guibaogia: { flexDirection: 'column', gap: 12, flex: '1 1 0', minHeight: 560 },   // Gửi yêu cầu báo giá: bảng Kanban vừa khít màn hình, từng cột tự cuộn
  chiphi: { flexDirection: 'column', gap: 8, minHeight: '100%' },
  sanpham: { flexDirection: 'row', gap: 16, minHeight: 0 },
  dsduan: { flexDirection: 'column', gap: 0 },   // Danh sách dự án (ProjectGallery)
  dsncc: { flexDirection: 'column', gap: 0 },    // Nhà cung cấp (SupplierPage)
  dsntk: { flexDirection: 'column', gap: 0 },    // Nhà thiết kế (DesignerPage)
  /* không min-height:100%: chế độ "Xem trước & Xuất" tự vừa đáy .qs-scroll (bgVpApply_), min-height làm trang cuộn dư (requests/2-2B.txt) */
  export: { flexDirection: 'column', gap: 8 },
  muahang: { flexDirection: 'column', gap: 8 },
  import: { flexDirection: 'column', gap: 10 },
}


export default function QS() {
  return (
    <QsDataProvider>
      <QsRoot />
    </QsDataProvider>
  )
}

function QsRoot() {
  const { theme, toggleTheme } = useTheme()
  const session = useQsSession()
  const tab = useQsStore(s => s.tab)
  const boot = useQsStore(s => s.boot)
  const bootStep = useQsStore(s => s.bootStep)
  const bootError = useQsStore(s => s.bootError)
  const bootErrorKind = useQsStore(s => s.bootErrorKind)
  /* Vẽ từ bản đệm, đang chờ bản mới (store.js boot()): chặn bấm / gõ / phím tắt trên vùng nội dung để không thao tác nào
     dựa trên dữ liệu cũ (thường dưới 1-2 s); chỉ chuyển trang / F5 vẫn được */
  const syncing = useQsStore(s => s.syncing)
  const bootOld = useQsStore(s => s.bootOld)   // tải bản mới lỗi: vẫn xem bản đệm, vẫn khoá, có dải báo + Thử lại
  /* Đồng bộ bình thường thì không báo gì; chỉ hiện nhãn khi người dùng bấm / gõ vào vùng đang khoá hoặc chờ quá SYNC_SLOW */
  const [syncNote, setSyncNote] = useState(false)
  useEffect(() => {
    if (!syncing) return undefined
    if (document.activeElement && document.activeElement.blur) document.activeElement.blur()
    const block = e => {
      if (e.key === 'F5' || ((e.ctrlKey || e.metaKey) && /^[rRlL]$/.test(e.key))) return
      if (e.target.closest && e.target.closest('.qs-boot-old')) return
      if (!/^(Shift|Control|Alt|Meta)$/.test(e.key)) setSyncNote(true)
      e.preventDefault(); e.stopImmediatePropagation()
    }
    const t = setTimeout(() => setSyncNote(true), SYNC_SLOW)
    window.addEventListener('keydown', block, true)
    return () => { clearTimeout(t); setSyncNote(false); window.removeEventListener('keydown', block, true) }
  }, [syncing])
  const visSeq = useQsStore(s => s.visSeq)
  /* Panel chưa mở lần nào thì chưa mount lúc đang nạp / đồng bộ: mỗi lần store đổi (dự án, SP, dòng, projData...) mọi panel
     đang mount đều vẽ lại, các panel ẩn tốn ~4 s với 1.400 dự án / 4.000 SP. Bóc tách luôn mount (đặt ngữ cảnh VAT dùng chung,
     tkVatCtx_). Đồng bộ xong thì mount dần từng panel còn lại lúc rảnh, như cũ: panel luôn mount, ẩn bằng display, giữ trạng thái;
     đã mount thì không gỡ */
  const [livePanels, setLivePanels] = useState(() => ({ boc: 1 }))
  const settled = boot === 'ready' && !syncing
  useEffect(() => { setLivePanels(m => (m[tab] ? m : { ...m, [tab]: 1 })) }, [tab])
  useEffect(() => {
    const next = settled && Object.keys(PANEL_LAYOUT).find(k => !livePanels[k])
    if (!next) return undefined
    const ric = window.requestIdleCallback || (f => setTimeout(f, 50))
    const cic = window.cancelIdleCallback || clearTimeout
    const id = ric(() => setLivePanels(m => ({ ...m, [next]: 1 })), { timeout: 2000 })
    return () => cic(id)
  }, [settled, livePanels])
  const curMa = useQsStore(s => (s.cur ? s.cur.maDA : ''))
  const [aiOpen, setAiOpen] = useState(false)
  const [aiWidth, setAiWidth] = useState(loadAiPanelWidth)
  const [aiResizing, setAiResizing] = useState(false)
  /* Thanh đầu trang thiếu chỗ (cửa sổ hẹp / phóng to) thì gọn dần: 1 = khoảng cách vừa, 2 = siết sát, 3 = nút bên phải chỉ còn biểu tượng, 4 = tab chỉ còn biểu tượng */
  const topRef = useRef(null)
  useFitLevel(topRef, 4, '.qs-tabs-row')

  const configured = apiConfigured()
  const auth = configured ? session.auth : 'unconfigured'
  const ready = auth === 'ready'
  const me = session.me
  /* Quyền xem tab theo N21 (Module QS > Tab > Xem); showTab của store vẫn kiểm canTab cũ nên tab chỉ hiện khi cả hai cho phép */
  const qsCan = useQsCan()
  /* Công ty nhà cung cấp trả lời ở trang Báo giá (/bao-gia), không gửi yêu cầu: máy chủ trả 403 nên ẩn tab (kể cả super đang xem như) */
  useQsStore(s => s.viewAsCt)
  const nccCt = nccSession_() || !!viewAsNcc_()
  const can = t => !!me && !(t === 'guibaogia' && nccCt) && qsCan(t, 'view') && legacyCanTab(t, me, session.congTy)
  // tab ẩn ở Cài đặt > Hiển thị (chỉ ẩn khỏi thanh tab); tab đang mở bị ẩn thì sang tab được phép + hiện đầu tiên
  const tabHidden = usePageTabsHidden('/qs')
  useTabFallback(tabHidden, tab, me ? TABS.filter(t => can(t.key)).map(t => t.key) : [], showTab)

  useEffect(() => { if (SETTINGS_TABS[tab]) showTab(session.firstAllowedTab() || 'dash') }, [tab, me])   // eslint-disable-line react-hooks/exhaustive-deps
  /* Tab đang mở bị thu hồi quyền xem (N21) -> sang tab đầu tiên còn được xem; không còn tab nào thì vùng nội dung báo không có quyền */
  const tabOk = !me || SETTINGS_TABS[tab] || can(tab)
  const firstOk = me ? FALLBACK_TABS.find(t => can(t)) : null
  useEffect(() => { if (!tabOk && firstOk) showTab(firstOk) }, [tabOk, firstOk])   // eslint-disable-line react-hooks/exhaustive-deps

  /* Link trong thẻ Lark (backend larkreport/card.go): ?da=<mã dự án>&tab=<tab> mở dự án ở tab đó, ?sp=<mã SP>&spid=<id SP> mở
     hộp chi tiết đúng sản phẩm (link cũ chỉ có sp), ?ncc=<tên> tìm sản phẩm của nhà cung ứng, ?da=..&tab=export&ver=<số> mở bản xem
     phiên bản báo giá đó (QuoteTab); chỉ có ?tab=<tab> (từ app Báo giá) thì mở tab đó; kèm &cf=<giây>&ct=<giây> thì mở xong
     hiện hộp Nội dung cập nhật (<LarkChangesHost/>). Áp 1 lần khi dữ liệu đã nạp xong;
     openQsLink còn chờ quyền thực và dự án mở xong, sau đó mới xoá tham số khỏi địa chỉ (chỉ khi địa chỉ chưa đổi sang link khác
     và trang QS còn mở: setParams sau khi rời trang sẽ kéo người dùng về /qs).
     Chờ cả lúc vẽ từ bản đệm (syncing): bản mới về sẽ thay danh sách dự án và đặt lại dự án đang mở (store.js boot()).
     linkDone / larkDone: chuỗi tham số đã xử lý, để effect chạy lại (đổi phụ thuộc) không mở hai lần.
     Rời trang thì huỷ lần mở đang chờ (cancelQsLinks) và quên linkDone: StrictMode gỡ rồi gắn lại thì mở lại đúng một lần */
  const [params, setParams] = useSearchParams()
  const linkDone = useRef('')
  const larkDone = useRef('')
  const mounted = useRef(false)
  useEffect(() => {
    mounted.current = true
    return () => { mounted.current = false; linkDone.current = ''; cancelQsLinks() }
  }, [])
  const dataReady = boot === 'ready' && !syncing
  useEffect(() => {
    const LINK_KEYS = ['da', 'sp', 'spid', 'ncc', 'tab', 'cf', 'ct', 'ver', 'po', 'dx']
    const keyOf = q => LINK_KEYS.map(x => q.get(x) || '').join('\u0001')
    const k = keyOf(params)
    if (!linkKind(params)) { linkDone.current = ''; return }
    if (!dataReady || !me || linkDone.current === k) return
    linkDone.current = k
    const p = new URLSearchParams(params)
    /* Đọc địa chỉ lúc gọi (setParams(q => ...) nhận tham số của lần vẽ cũ): đã sang link khác thì không xoá */
    const clear = () => {
      if (!mounted.current) return
      const q = new URLSearchParams(window.location.search)
      if (keyOf(q) !== k) return
      LINK_KEYS.forEach(x => q.delete(x))
      setParams(q, { replace: true })
    }
    if (!openQsLink(p, clear)) clear()
  }, [dataReady, me, params])   // eslint-disable-line react-hooks/exhaustive-deps
  /* ?rfq=<id>: thông báo nhà cung cấp đã trả lời bấm ở trang khác (components/ui/NotifBell) -> mở đúng yêu cầu ở tab Gửi yêu cầu báo giá */
  useEffect(() => {
    const id = params.get('rfq')
    if (!id || !dataReady || !me) return
    showTab('guibaogia', { rfqId: id })
    setParams(q => { const n = new URLSearchParams(q); n.delete('rfq'); return n }, { replace: true })
  }, [dataReady, me, params])   // eslint-disable-line react-hooks/exhaustive-deps
  /* Nút "Xem tất cả N mục" của thẻ Lark: ?lark=<khoá>&from=<giây>&to=<giây> mở hộp liệt kê đủ mục của phần đó */
  const [larkView, setLarkView] = useState(null)
  useEffect(() => {
    const k = ['lark', 'from', 'to'].map(x => params.get(x) || '').join('\u0001')
    if (!params.get('lark')) { larkDone.current = ''; return }
    if (!dataReady || !me || larkDone.current === k) return
    larkDone.current = k
    setLarkView({ id: Date.now(), lkey: params.get('lark'), from: params.get('from') || '', to: params.get('to') || '' })
    setParams(q => { const n = new URLSearchParams(q); ['lark', 'from', 'to'].forEach(x => n.delete(x)); return n }, { replace: true })
  }, [dataReady, me, params])   // eslint-disable-line react-hooks/exhaustive-deps

  const loading = configured && (auth === 'init' || auth === 'checking' || (ready && (boot === 'idle' || boot === 'loading')))
  /* Màu chính công ty (PUB/app.js:2512 đặt --blue); màu nhấn của QS clone là --dash-accent nên đặt cả biến này, chỉ trong .qs-page */
  const mau = session.congTy && session.congTy.mauChinh
  const brand = mau ? { '--primary': mau, '--blue': mau, '--dash-accent': mau } : null

  const panel = key => ({ display: tab === key ? 'flex' : 'none', ...PANEL_LAYOUT[key] })
  /* Panel lỗi được vẽ lại khi panel đó hiện lại (visSeq) hoặc đổi dự án; PCard / QuickBar thì theo tab (requests/0-F-C.txt) */
  const guard = (key, el) => (
    <ErrorBoundary resetKey={key + '|' + (PANEL_LAYOUT[key] ? (visSeq[key] || 0) : tab) + '|' + curMa} onError={e => reportClientError(e && e.message, 'render ' + key, key)}>{el}</ErrorBoundary>
  )

  let body = null
  if (auth === 'unconfigured') body = <StatusView kind="notConfigured" />
  else if (auth === 'unreachable' || (ready && boot === 'error' && bootErrorKind === 'unreachable'))
    body = <StatusView kind="unreachable" apiUrl={API_BASE} onRetry={() => (auth === 'unreachable' ? session.retry() : retryBoot())} />
  else if (ready && boot === 'error') body = <StatusView kind="error" message={bootError} onRetry={() => retryBoot()} />
  /* Đang xác thực / tải dữ liệu: 1 dòng "Đang tải…" trong vùng nội dung (bỏ màn chờ phủ kín kiểu intro, 2026-11-16) */
  else if (loading) body = <div className="qs-load-late"><StatusView kind="loading" message={bootStep || 'Đang tải…'} /></div>
  else if (me && !tabOk && !firstOk) body = <StatusView kind="empty" icon="lock" title="Chưa được cấp quyền" message="Tài khoản chưa được cấp quyền xem phần nào của QS. Liên hệ quản trị công ty để được cấp quyền." />
  else if (me) {
    body = (
      <>
        {/* Dải nhắc gia hạn cho admin (M17.3): tự ẩn khi không phải admin hoặc hạn dùng còn > 30 ngày */}
        {guard('expiry', <ExpiryBanner />)}
        {!NO_PCARD[tab] && guard('pcard', <PCard />)}
        {QB_TABS[tab] && guard('qbar', <QuickBar tab={tab} />)}
        {/* Các tab luôn được mount (ẩn bằng display) để giữ trạng thái bộ lọc, giống bản HTML */}
        <div style={panel('dash')}>{(tab === 'dash' || livePanels.dash) && guard('dash', <OverviewTab />)}</div>
        <div style={panel('duan')}>{(tab === 'duan' || livePanels.duan) && guard('duan', <ProjectsTab />)}</div>
        <div style={panel('boc')}>{(tab === 'boc' || livePanels.boc) && guard('boc', <BreakdownTab />)}</div>
        <div style={panel('guibaogia')}>{(tab === 'guibaogia' || livePanels.guibaogia) && guard('guibaogia', <QuoteRequestTab />)}</div>
        <div style={panel('chiphi')}>{(tab === 'chiphi' || livePanels.chiphi) && guard('chiphi', <CostTab />)}</div>
        <div style={panel('sanpham')}>{(tab === 'sanpham' || livePanels.sanpham) && guard('sanpham', <ProductsTab />)}</div>
        <div style={panel('dsduan')}>{(tab === 'dsduan' || livePanels.dsduan) && guard('dsduan', <ProjectGallery />)}</div>
        <div style={panel('dsncc')}>{(tab === 'dsncc' || livePanels.dsncc) && guard('dsncc', <SupplierPage />)}</div>
        <div style={panel('dsntk')}>{(tab === 'dsntk' || livePanels.dsntk) && guard('dsntk', <DesignerPage />)}</div>
        <div style={panel('export')}>{(tab === 'export' || livePanels.export) && guard('export', <QuoteTab />)}</div>
        <div style={panel('muahang')}>{(tab === 'muahang' || livePanels.muahang) && guard('muahang', <PurchaseTab />)}</div>
        <div style={panel('import')}>{(tab === 'import' || livePanels.import) && guard('import', <ImportTab />)}</div>
      </>
    )
  }

  return (
    <div
      className={`qs-page${aiOpen ? ' qs-ai-open' : ''}${aiResizing ? ' qs-ai-resizing' : ''}`}
      /* lề trên / dưới của .qs-scroll theo tab (px trước zoom): Dezbot đặt đúng mép thẻ nội dung để cao bằng nhau (MarkUp 2026-11-12 18:04) */
      /* vùng đang khoá không nhận chuột: bấm vào đó rơi xuống khung trang này */
      onPointerDown={syncing ? e => { if (e.target === e.currentTarget) setSyncNote(true) } : undefined}
      style={{ '--ai-panel-width': `${aiWidth}px`, ...brand, ...(tab === 'boc' || tab === 'guibaogia' || tab === 'export' || tab === 'sanpham' ? { '--qs-pad-t': '12px', '--qs-pad-b': '12px' } : tab === 'dash' ? { '--qs-pad-t': '16px', '--qs-pad-b': '16px' } : null) }}
    >
      <div className="qs-topbar" ref={topRef}>
        {/* đầu trang giống các trang khác (vd. Tài chính): ô biểu tượng + tên trang | vạch | các tab */}
        <SidebarToggle className="qs-hdr-icon">
          <svg width="21" height="21" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M9 5H7a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V7a2 2 0 0 0-2-2h-2" /><rect x="9" y="3" width="6" height="4" rx="1" /><path d="M9 14l2 2 4-4" /></svg>
        </SidebarToggle>
        <span className="qs-hdr-title">QS</span>
        <div className="qs-tabs-row">
          {me && TABS.filter(t => can(t.key) && tabHidden.indexOf(t.key) < 0).map(t => (
            <button key={t.key} className={`qs-tab${tab === t.key ? ' active' : ''}`} title={t.label} onClick={() => showTab(t.key)}>
              <Icon name={t.icon} size={18} className="qs-tab-ic" /><span className="qs-tab-t">{t.label}</span>{ready && t.key === 'guibaogia' && <RfqTabBadge />}
            </button>
          ))}
        </div>
        <div className="qs-top-actions">
          {can('dsntk') && <button className={`qs-top-btn${tab === 'dsntk' ? ' on' : ''}`} title="Đơn vị thiết kế (kiến trúc sư, studio)" onClick={() => showTab('dsntk')}><Icon name="edit" size={14} /><span>Đơn vị thiết kế</span></button>}
          {can('dsncc') && <button className={`qs-top-btn${tab === 'dsncc' ? ' on' : ''}`} title="Nhà cung cấp" onClick={() => showTab('dsncc')}><Icon name="building" size={14} /><span>Nhà cung cấp</span></button>}
          {can('dsduan') && <button className={`qs-top-btn${tab === 'dsduan' ? ' on' : ''}`} title="Danh sách dự án" onClick={() => showTab('dsduan')}><Icon name="grid" size={14} /><span>Danh sách dự án</span></button>}
          {can('sanpham') && <button className={`qs-top-btn${tab === 'sanpham' ? ' on' : ''}`} title="Danh sách sản phẩm" onClick={() => showTab('sanpham')}><Icon name="listLines" size={14} /><span>Danh sách sản phẩm</span></button>}
          {can('import') && <button className={`qs-top-btn primary${tab === 'import' ? ' on' : ''}`} title="Nhập dữ liệu" onClick={() => showTab('import')}><Icon name="upload" size={14} /><span>Nhập dữ liệu</span></button>}
          <button className="qs-top-btn icon" title="Chuyển giao diện sáng/tối" onClick={toggleTheme}>
            <Icon name={theme === 'dark' ? 'sun' : 'moon'} size={15} />
          </button>
          {ready && <NotificationBell />}
        </div>
      </div>

      {syncing && syncNote && (!bootOld || bootOld.busy) && <div className="qs-sync-pill" role="status">Đang đồng bộ dữ liệu mới nhất…</div>}
      {bootOld && (
        <div className="qsc-note qs-boot-old" role="alert">
          <span>Số lưu lúc {luuLuc_(bootOld.at)}, chưa cập nhật được. Tạm thời chỉ xem, chưa sửa được.</span>
          <button type="button" className="qsc-btn qsc-note-retry" disabled={bootOld.busy} onClick={() => { retryBoot(); retryStats_() }}>Thử lại</button>
        </div>
      )}
      <div className={`qs-scroll${tab === 'sanpham' ? '' : ' qs-scroll-dash'}${tab === 'dash' ? ' qs-scroll-home' : ''}${syncing ? ' qs-syncing' : ''}`} aria-busy={syncing || undefined} style={tab === 'boc' || tab === 'guibaogia' || tab === 'export' ? { display: 'flex', flexDirection: 'column', gap: 12, padding: 12 } : (tab === 'sanpham' ? { padding: 12 } : undefined)}>
        {body}
      </div>

      <ModalHost />
      {me && <LarkChangesHost />}
      {me && larkView && <LarkItemsDialog key={larkView.id} lkey={larkView.lkey} from={larkView.from} to={larkView.to} onClose={() => setLarkView(null)} />}
      {/* Dải nhắc "Đã có bản cập nhật mới" (M1.1): hiện cả ở màn đăng nhập như bản gốc */}
      <UpdateBanner />
      {import.meta.env.DEV && ready && <DevSheetProbe />}

      <Dezbot
        open={aiOpen}
        onToggle={() => setAiOpen(o => !o)}
        onClose={() => setAiOpen(false)}
        onResize={setAiWidth}
        onResizingChange={setAiResizing}
        canAsk={ready && !!me}
      />

      {/* Đăng nhập: màn chung của ứng dụng (components/layout/AppGate.jsx), QS không còn thẻ đăng nhập riêng */}
    </div>
  )
}
