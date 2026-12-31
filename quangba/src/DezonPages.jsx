import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { reportClientError, API_BASE } from './dezon/pages/QS/api/http'
import { useWorkSession, syncToken } from './dezon/services/workSession'
import { QsDataProvider } from './dezon/pages/QS/state/QsData'
import { flushBeforeLogout, getState, HERE, retryBoot, showTab, useQsStore } from './dezon/pages/QS/state/store'
import { retryStats_ } from './dezon/pages/QS/components/project/projectStats'
import { useQsCan } from './dezon/pages/QS/state/qsAccess'
import ModalHost from './dezon/pages/QS/components/common/ModalHost'
import StatusView from './dezon/pages/QS/components/common/StatusView'
import ErrorBoundary from './dezon/pages/QS/components/common/ErrorBoundary'
import DesignerPage from './dezon/pages/QS/components/designer/DesignerPage'
import SupplierPage from './dezon/pages/QS/components/supplier/SupplierPage'
import ProjectGallery from './dezon/pages/QS/components/project/ProjectGallery'
import ProductsTab from './dezon/pages/QS/components/ProductsTab'
import ImportTab from './dezon/pages/QS/components/importer/ImportTab'
import { useDesignerCount } from './dezon/pages/QS/components/designer/useDesignerCount'
import { useSupplierCount } from './dezon/pages/QS/components/supplier/useSupplierCount'
import { useProjectCount } from './dezon/pages/QS/components/project/useProjectCount'
import { useProductCount } from './dezon/pages/QS/components/products/list/useProductCount'
import { useSetNavCount } from './navCounts'
import { setPagesSession } from './session'

/* Bốn trang của website (Đơn vị thiết kế, Nhà cung cấp, Danh sách dự án, Danh sách sản phẩm) và Nhập dữ liệu (mở từ nút Thêm sản phẩm).
   Code chép từ frontend/src vào src/dezon (giữ nguyên cây thư mục), dữ liệu và quyền vẫn do máy chủ chung quyết định.
   Tải khi mở lần đầu (React.lazy ở SitePage); đã mở thì giữ nguyên, ẩn bằng lớp 'an' (base.css) để không mất bộ lọc / phần đang nhập
   và lúc quay lại không phải dựng lại trang; mỗi trang nhớ chỗ đang cuộn riêng.
   Props: tab (khoá trang đang hiện, '' = không hiện trang nào), onTab(khoá) khi bấm link sang trang khác trong 5 trang này */
const PAGES = { dsntk: DesignerPage, dsncc: SupplierPage, dsduan: ProjectGallery, sanpham: ProductsTab, import: ImportTab }
const SYNC_SLOW = 5000
const luuLuc_ = ms => new Date(ms).toLocaleString('vi-VN', { hour: '2-digit', minute: '2-digit', day: '2-digit', month: '2-digit' })

setPagesSession({ flush: flushBeforeLogout, sync: syncToken })

export default function DezonPages({ tab, onTab }) {
  const s = useWorkSession()
  useEffect(() => { syncToken() }, [])
  let body = null
  if (s.auth === 'unreachable') body = <StatusView kind="unreachable" apiUrl={API_BASE} onRetry={s.retry} />
  else if (s.auth !== 'ready') body = <StatusView kind="loading" />
  return (
    <>
      {body ? tab && <div className="qs-scroll qs-scroll-dash">{body}</div> : <QsDataProvider><Panels tab={tab} onTab={onTab} /></QsDataProvider>}
      <ModalHost />
    </>
  )
}

/* Đếm cho thanh đầu trang, chỉ gắn khi dữ liệu nền đã nạp xong */
function NavCounts() {
  useSetNavCount('dsntk', useDesignerCount())
  useSetNavCount('dsncc', useSupplierCount())
  useSetNavCount('dsduan', useProjectCount())
  useSetNavCount('sanpham', useProductCount())
  return null
}

function Panels({ tab, onTab }) {
  const cur = useQsStore(x => x.tab)
  const boot = useQsStore(x => x.boot)
  const bootStep = useQsStore(x => x.bootStep)
  const bootError = useQsStore(x => x.bootError)
  const bootErrorKind = useQsStore(x => x.bootErrorKind)
  const syncing = useQsStore(x => x.syncing)
  const bootOld = useQsStore(x => x.bootOld)
  const visSeq = useQsStore(x => x.visSeq)
  const can = useQsCan()
  const [live, setLive] = useState({})
  useEffect(() => { if (tab) setLive(m => (m[tab] ? m : { ...m, [tab]: 1 })) }, [tab])

  /* Địa chỉ đổi -> store mở trang đó; trang tự gọi showTab (vd bấm vào dự án ở Nhà cung cấp) -> đổi địa chỉ theo */
  const asked = useRef('')
  const cho = useRef({})   // {trang: chỗ đang cuộn}
  useEffect(() => {
    asked.current = tab
    if (tab && getState().tab !== tab) showTab(tab)
  }, [tab])
  useEffect(() => {
    if (!tab || cur === tab || asked.current !== tab || HERE.indexOf(cur) < 0) return
    if (boot === 'ready') { cho.current[cur] = 0; onTab(cur) }   // mở từ link trong trang khác (vd chi tiết 1 dự án): bắt đầu ở đầu trang
    else showTab(tab)   // quyền chưa nạp xong nên store tạm chọn trang khác
  }, [cur, boot])   // eslint-disable-line react-hooks/exhaustive-deps

  /* Khung cuộn dùng chung cho các trang: ghi chỗ đang cuộn của từng trang, quay lại thì trả về đúng chỗ đó trước khi vẽ */
  const cuonRef = useRef(null)
  const dangMo = useRef(tab)
  const ghiCho = useCallback(e => { if (e.target === e.currentTarget) cho.current[dangMo.current] = e.target.scrollTop }, [])
  useLayoutEffect(() => {
    dangMo.current = tab
    const sc = cuonRef.current; if (!sc) return
    const y = cho.current[tab] || 0
    const trang = sc.querySelector(':scope > .wb-panel:not(.an)')
    if (!y && trang && trang.boGiu) trang.boGiu()   // về đầu trang thì bỏ phần giữ chỗ còn sót (ui/truotNut.js)
    sc.style.overflowAnchor = trang && trang.boGiu ? 'none' : ''   // khung cuộn dùng chung, theo trang đang hiện
    sc.scrollTop = y
  }, [tab])

  /* Đang vẽ từ bản đệm, chờ bản mới: chặn gõ phím trên vùng nội dung như trang QS của Dezon Pro */
  const [note, setNote] = useState(false)
  const lock = syncing && !!tab
  useEffect(() => {
    if (!lock) return undefined
    if (document.activeElement && document.activeElement.blur) document.activeElement.blur()
    const block = e => {
      if (e.key === 'F5' || ((e.ctrlKey || e.metaKey) && /^[rRlL]$/.test(e.key))) return
      if (e.target.closest && e.target.closest('.qs-boot-old, .wb-top')) return
      if (!/^(Shift|Control|Alt|Meta)$/.test(e.key)) setNote(true)
      e.preventDefault(); e.stopImmediatePropagation()
    }
    const t = setTimeout(() => setNote(true), SYNC_SLOW)
    window.addEventListener('keydown', block, true)
    return () => { clearTimeout(t); setNote(false); window.removeEventListener('keydown', block, true) }
  }, [lock])

  let status = null
  if (boot === 'error') status = <StatusView kind={bootErrorKind === 'unreachable' ? 'unreachable' : 'error'} apiUrl={API_BASE} message={bootErrorKind === 'unreachable' ? undefined : bootError} onRetry={() => retryBoot()} />
  else if (boot !== 'ready') status = <div className="qs-load-late"><StatusView kind="loading" message={bootStep || 'Đang tải…'} /></div>
  else if (tab && !can(tab)) status = <StatusView kind="empty" icon="lock" title="Chưa được cấp quyền" message="Tài khoản chưa được cấp quyền xem trang này. Liên hệ quản trị công ty để được cấp quyền." />

  return (
    <>
      {tab && lock && note && (!bootOld || bootOld.busy) && <div className="qs-sync-pill" role="status">Đang đồng bộ dữ liệu mới nhất…</div>}
      {tab && bootOld && (
        <div className="qsc-note qs-boot-old" role="alert">
          <span>Số lưu lúc {luuLuc_(bootOld.at)}, chưa cập nhật được. Tạm thời chỉ xem, chưa sửa được.</span>
          <button type="button" className="qsc-btn qsc-note-retry" disabled={bootOld.busy} onClick={() => { retryBoot(); retryStats_() }}>Thử lại</button>
        </div>
      )}
      <div ref={cuonRef} onScroll={ghiCho} className={'qs-scroll qs-scroll-dash wb-scroll' + (syncing ? ' qs-syncing' : '')} aria-busy={syncing || undefined}
        style={tab ? undefined : { display: 'none' }}>
        {boot === 'ready' && <ErrorBoundary resetKey="dem"><NavCounts /></ErrorBoundary>}
        {status}
        {boot === 'ready' && Object.keys(PAGES).map(k => {
          const Page = PAGES[k]
          return (
            <div key={k} className={'wb-panel p-' + k + (tab === k && !status ? '' : ' an')}>
              {(live[k] || tab === k) && can(k) && (
                <ErrorBoundary resetKey={k + '|' + (visSeq[k] || 0)} onError={e => reportClientError(e && e.message, 'render quangba ' + k, k)}><Page /></ErrorBoundary>
              )}
            </div>
          )
        })}
      </div>
    </>
  )
}
