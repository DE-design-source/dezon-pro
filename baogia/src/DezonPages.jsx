import { useEffect, useRef, useState } from 'react'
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
import { setPagesSession } from './session'

/* Năm trang của QS chạy ngay trong app Báo giá: Đơn vị thiết kế, Nhà cung cấp, Danh sách dự án, Danh sách sản phẩm, Nhập dữ liệu.
   Code chép từ frontend/src vào src/dezon (giữ nguyên cây thư mục), dữ liệu và quyền vẫn do máy chủ chung quyết định.
   Tải khi mở lần đầu (React.lazy ở QuotePage); đã mở thì giữ nguyên, ẩn bằng display để không mất bộ lọc / phần đang nhập.
   Props: tab (khoá trang đang hiện, '' = đang ở phần Báo giá), onTab(khoá) khi bấm link sang trang khác trong 5 trang này */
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
  useEffect(() => {
    asked.current = tab
    if (tab && getState().tab !== tab) showTab(tab)
  }, [tab])
  useEffect(() => {
    if (!tab || cur === tab || asked.current !== tab || HERE.indexOf(cur) < 0) return
    if (boot === 'ready') onTab(cur)
    else showTab(tab)   // quyền chưa nạp xong nên store tạm chọn trang khác
  }, [cur, boot])   // eslint-disable-line react-hooks/exhaustive-deps

  /* Đang vẽ từ bản đệm, chờ bản mới: chặn gõ phím trên vùng nội dung như trang QS của Dezon Pro */
  const [note, setNote] = useState(false)
  const lock = syncing && !!tab
  useEffect(() => {
    if (!lock) return undefined
    if (document.activeElement && document.activeElement.blur) document.activeElement.blur()
    const block = e => {
      if (e.key === 'F5' || ((e.ctrlKey || e.metaKey) && /^[rRlL]$/.test(e.key))) return
      if (e.target.closest && e.target.closest('.qs-boot-old, .qs-topbar')) return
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

  const sp = tab === 'sanpham'
  return (
    <>
      {tab && lock && note && (!bootOld || bootOld.busy) && <div className="qs-sync-pill" role="status">Đang đồng bộ dữ liệu mới nhất…</div>}
      {tab && bootOld && (
        <div className="qsc-note qs-boot-old" role="alert">
          <span>Số lưu lúc {luuLuc_(bootOld.at)}, chưa cập nhật được. Tạm thời chỉ xem, chưa sửa được.</span>
          <button type="button" className="qsc-btn qsc-note-retry" disabled={bootOld.busy} onClick={() => { retryBoot(); retryStats_() }}>Thử lại</button>
        </div>
      )}
      <div className={'qs-scroll' + (sp ? '' : ' qs-scroll-dash') + (syncing ? ' qs-syncing' : '')} aria-busy={syncing || undefined}
        style={{ ...(sp ? { padding: 12 } : null), ...(tab ? null : { display: 'none' }) }}>
        {status}
        {boot === 'ready' && Object.keys(PAGES).map(k => {
          const Page = PAGES[k]
          return (
            <div key={k} style={{ display: tab === k && !status ? 'flex' : 'none', flexDirection: 'column', gap: k === 'import' ? 10 : 0 }}>
              {(live[k] || tab === k) && can(k) && (
                <ErrorBoundary resetKey={k + '|' + (visSeq[k] || 0)} onError={e => reportClientError(e && e.message, 'render baogia ' + k, k)}><Page /></ErrorBoundary>
              )}
            </div>
          )
        })}
      </div>
    </>
  )
}
