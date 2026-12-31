/* Tab Yêu cầu: 3 vùng Đơn của tôi (mặc định) / Tạo yêu cầu / Trong phạm vi xử lý + Cấu hình duyệt cho admin. */
import { useEffect, useRef, useState } from 'react'
import Icon from '../../../components/ui/Icon'
import StatusView from '../../QS/components/common/StatusView'
import HrRequestList from './HrRequestList'
import HrRequestDetail from './HrRequestDetail'
import RequestCenterDetail from './RequestCenterDetail'
import { RequestInboxPanel, RequestMinePanel } from './RequestCenterPanels'
import RequestPoliciesPanel from './RequestPoliciesPanel'
import ApprovalList from './ApprovalList'
import { ListEmpty, SourceStatus, WidgetState } from './BlvParts'
import {
  HR_REQUEST_STATUSES, HR_REQUEST_VIEWS, REQUEST_CATALOG_GROUPS, REQUEST_CENTER_TYPES, REQUEST_CONFIG_VIEW, REQUEST_CREATE_FORMS,
  WIDGETS, groupSources, requestCatalogState, requestCenterStateFor, sourceStateOf,
} from '../model'

const CATALOG_TONE = {
  leave: 'attendance', late: 'attendance', ot: 'qs',
  attendance_explain: 'attendance', business_trip: 'primary',
  advance: 'finance', reimbursement: 'finance', payment_request: 'finance',
  purchase_request: 'qs', equipment_request: 'primary', resignation: 'finance',
}

function searchKey(value) {
  return String(value || '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/đ/g, 'd').replace(/Đ/g, 'D').toLowerCase()
}

function RequestCatalog({ caps, capsKnown, loading, onCreateHr, onCreateRequest, requestCatalog }) {
  const [query, setQuery] = useState('')
  const centerFor = key => (REQUEST_CENTER_TYPES.includes(key)
    ? requestCenterStateFor(key, requestCatalog.data, requestCatalog.status)
    : undefined)
  const q = searchKey(query.trim())
  const groups = REQUEST_CATALOG_GROUPS
    .map(g => ({ ...g, types: g.types.filter(key => {
      const cfg = REQUEST_CREATE_FORMS[key] || {}
      return !q || searchKey(`${cfg.title || ''} ${cfg.desc || ''}`).includes(q)
    }) }))
    .filter(g => g.types.length)

  return (
    <div className="blv-card blv-req-catalog" aria-labelledby="blv-req-catalog-title" data-center-catalog-status={requestCatalog.status}>
      <div className="blv-card-head">
        <div>
          <h3 id="blv-req-catalog-title">Tạo đơn mới</h3>
        </div>
        <label className="blv-search">
          <Icon name="search" size={14} />
          <input placeholder="Tìm loại đơn..." aria-label="Tìm loại đơn" value={query} onChange={e => setQuery(e.target.value)} />
        </label>
      </div>
      {groups.length === 0 && (
        <div className="blv-empty">
          <Icon name="search" size={22} stroke={1.6} />
          <span>Không tìm thấy loại đơn phù hợp</span>
        </div>
      )}
      {groups.map(g => (
        <div key={g.key} className="blv-form-group" data-group={g.key}>
          <div className="blv-form-group-label">{g.label}</div>
          <div className="blv-form-grid">
            {g.types.map(key => {
              const cfg = REQUEST_CREATE_FORMS[key]
              const item = { key, ...cfg, hrCreate: cfg.hr === true }
              const st = requestCatalogState(item, caps, capsKnown, loading, centerFor(key))
              return (
                <button key={key} type="button" className={`blv-form-card tone-${cfg.tone || 'accent'}`} data-type={key}
                  onClick={() => (cfg.hr ? onCreateHr(key, st) : onCreateRequest(key, st))}>
                  <span className="blv-ico" aria-hidden="true"><Icon name={cfg.icon} size={16} stroke={1.9} /></span>
                  <span className="blv-row-main">
                    <span className="blv-form-title">{cfg.title}</span>
                    <span className="blv-form-desc">{cfg.desc}</span>
                  </span>
                  <span className="blv-form-arrow" aria-hidden="true"><Icon name="arrowRight" size={14} stroke={2.2} /></span>
                </button>
              )
            })}
          </div>
        </div>
      ))}
    </div>
  )
}

function RequestViews({ view, views, onViewChange, onKeyDown }) {
  return (
    <div className="blv-seg blv-req-views" role="tablist" aria-label="Mục Yêu cầu" onKeyDown={onKeyDown}>
      {views.map(v => (
        <button key={v.id} id={'blv-req-view-' + v.id} type="button" role="tab"
          aria-selected={view === v.id} aria-controls="blv-req-panel" tabIndex={view === v.id ? 0 : -1}
          className={view === v.id ? 'active' : ''} onClick={() => onViewChange(v.id)}>
          {v.label}
        </button>
      ))}
    </div>
  )
}

function HistoryPanel({
  overview, hrPage, requestPage, status, hrReadable, hrSource, hrGroup, hrKeys, createdHr, createdCanOpen,
  onStatusChange, onOpenHr, onOpenRequest, headingRef,
}) {
  const ov = overview
  const data = ov.status === 'ready' ? ov.data : null
  const hrListHasCreated = createdHr && hrPage.status === 'ready' && (hrPage.items || []).some(x => String(x.id) === String(createdHr.id))
  const hrItems = hrReadable && hrPage.status === 'ready' ? (hrPage.items || []) : []
  const reqItems = requestPage && requestPage.status === 'ready' ? (requestPage.items || []) : []
  const live = { all: 0, pending: 0, approved: 0, rejected: 0 }
  for (const it of [...hrItems, ...reqItems]) {
    live.all += 1
    if (Object.prototype.hasOwnProperty.call(live, it.status) && it.status !== 'all') live[it.status] += 1
  }
  const countsRef = useRef(null)
  const settled = requestPage && requestPage.status === 'ready' && hrPage && hrPage.status !== 'loading' && hrPage.status !== 'idle'
  if (status === 'all' && settled) countsRef.current = live
  const counts = status === 'all' ? live : (countsRef.current || live)
  const hrEmpty = !hrItems.length
  const hrUnavailable = (hrSource && hrSource.state === 'forbidden') || hrPage.status === 'forbidden'
  return (
    <>
      {createdHr && !hrListHasCreated ? (
        <div className="blv-card blv-created-card">
          <div className="blv-card-head">
            <div>
              <h2 className="blv-card-title">Đã gửi đơn HR</h2>
            </div>
            <span className="blv-chip tone-success">Đã gửi</span>
          </div>
          <HrRequestList items={[createdHr]} onOpen={createdCanOpen ? onOpenHr : undefined} />
        </div>
      ) : null}
      <section className="blv-card blv-history-card" aria-labelledby="blv-req-history-title">
        <div className="blv-card-head">
          <div>
            <h3 id="blv-req-history-title" ref={headingRef} tabIndex={-1}>Lịch sử đơn từ</h3>
            {!hrUnavailable ? <span className="blv-w-sub">{counts.pending || 0} đơn đang chờ duyệt · bấm vào đơn để xem chi tiết</span> : null}
          </div>
          <div className="blv-seg" role="group" aria-label="Lọc trạng thái đơn">
            {HR_REQUEST_STATUSES.map(f => (
              <button key={f.id} type="button" className={status === f.id ? 'active' : ''} aria-pressed={status === f.id}
                onClick={() => onStatusChange(f.id)}>{f.label}{!hrUnavailable ? <span className="blv-seg-count">{counts[f.id] || 0}</span> : null}</button>
            ))}
          </div>
        </div>
        {data ? <SourceStatus overview={data} keys={hrKeys} onRetry={ov.reload} refreshing={ov.refreshing} /> : null}
        {ov.status === 'loading' || ov.status === 'idle' ? (
          <WidgetState kind="loading" message="Đang tải đơn HR…" />
        ) : ov.status === 'forbidden' ? (
          <WidgetState kind="forbidden" title="Không có quyền xem đơn HR" message={ov.error && ov.error.message} />
        ) : ov.status === 'error' || !data ? (
          <WidgetState kind="error" title="Không tải được đơn HR" message={ov.error && ov.error.message} onRetry={ov.reload} />
        ) : !hrReadable ? (
          hrSource && hrSource.state === 'forbidden' ? (
            <p className="blv-hint" role="status">Một phần lịch sử chưa hiển thị do quyền truy cập.</p>
          ) : (
            <WidgetState kind="error" title="Nguồn đơn HR chưa sẵn sàng" message="Chưa đọc được danh sách đơn HR từ nguồn. Bạn vẫn có thể tạo đơn nếu tài khoản được cấp quyền tạo." onRetry={ov.reload} />
          )
        ) : hrPage.status === 'loading' || hrPage.status === 'idle' ? (
          <WidgetState kind="loading" message="Đang tải đơn HR…" />
        ) : hrPage.status === 'forbidden' ? (
          <p className="blv-hint" role="status">Một phần lịch sử chưa hiển thị do quyền truy cập.</p>
        ) : hrPage.status === 'error' ? (
          <WidgetState kind="error" title="Không tải được đơn HR" message={hrPage.error && hrPage.error.message} onRetry={hrPage.reload} />
        ) : hrEmpty ? (
          reqItems.length === 0 ? <ListEmpty completeText={status === 'all' ? 'Chưa có đơn nào trong mục này' : 'Không có đơn nào trong mục này'} group={hrGroup} onRetry={hrPage.reload} /> : null
        ) : (
          <>
            <HrRequestList items={hrItems} onOpen={onOpenHr} />
            {hrPage.moreError ? (
              <div className="blv-alert err" role="alert">
                <span>Không tải thêm được: {hrPage.moreError.message}</span>
                <button type="button" className="blv-btn ghost sm" disabled={hrPage.loadingMore} onClick={hrPage.loadMore}>Thử lại</button>
              </div>
            ) : null}
            {hrPage.nextCursor ? (
              <div className="blv-more">
                <button type="button" className="blv-btn ghost" disabled={hrPage.loadingMore} onClick={hrPage.loadMore}>
                  {hrPage.loadingMore ? 'Đang tải thêm…' : 'Tải thêm'}
                </button>
              </div>
            ) : null}
          </>
        )}
        <RequestMinePanel embedded hideEmpty={hrReadable && hrPage.status === 'ready'} page={requestPage} onOpen={onOpenRequest} onReload={requestPage && requestPage.reload} />
      </section>
    </>
  )
}

function InboxPanel({ overview, queueKeys, queueGroup, queueItems }) {
  const ov = overview
  const data = ov.status === 'ready' ? ov.data : null
  return (
    <div className="blv-card">
      <div className="blv-card-head">
        <div className="blv-card-title-wrap">
          <span className="blv-w-ico tone-finance" aria-hidden="true"><Icon name="shield" size={16} /></span>
          <div>
            <h2 className="blv-card-title" id="blv-approval-queue" tabIndex={-1}>Trong phạm vi xử lý</h2>
          </div>
        </div>
      </div>
      {ov.status === 'loading' || ov.status === 'idle' ? (
        <WidgetState kind="loading" message="Đang tải hàng chờ…" />
      ) : ov.status === 'forbidden' ? (
        <WidgetState kind="forbidden" title="Không có quyền xem hàng chờ" message={(ov.error && ov.error.message) || ''} />
      ) : ov.status === 'error' || !data ? (
        <WidgetState kind="error" title="Không tải được hàng chờ" message={ov.error && ov.error.message} onRetry={ov.reload} />
      ) : (
        <>
          <SourceStatus overview={data} keys={queueKeys} onRetry={ov.reload} refreshing={ov.refreshing} />
          {queueItems.length === 0 ? (
            <ListEmpty completeText="Không có mục nào trong phạm vi xử lý" group={queueGroup} onRetry={ov.reload} />
          ) : (
            <ApprovalList items={queueItems} overview={data} />
          )}
        </>
      )}
    </div>
  )
}

export default function RequestsTab({
  overview, hrPage, detail, detailId, requestPage, requestInbox, requestCatalog, requestPolicies, requestDetail, requestDetailId, detailSource,
  view = 'mine', status = 'all', inboxAllowed = true, caps, canConfigure = false, createdHr,
  onCreateHr, onCreateRequest, onOpenHr, onOpenRequest, onDecideRequest, onPoliciesReload, onPoliciesSave,
  onCloseDetail, onViewChange, onStatusChange,
}) {
  const ov = overview
  const data = ov.status === 'ready' ? ov.data : null
  const hrKeys = WIDGETS.hrRequests.sources
  const hrGroup = groupSources(data, hrKeys)
  const hrSource = data ? sourceStateOf(data, 'hrRequests') : null
  const hrReadable = !!hrSource && hrSource.state === 'ok'
  const queueKeys = WIDGETS.approvals.sources
  const queueGroup = groupSources(data, queueKeys)
  const queueItems = data ? (data.approvals || []).filter(x => sourceStateOf(data, x.source).state === 'ok') : []

  const lastOpened = useRef({ source: '', id: '' })
  const prevDetail = useRef({ source: '', id: '' })
  const restoreFocusRef = useRef(null)
  const headingRef = useRef(null)
  const [announce, setAnnounce] = useState('')
  const visibleViews = HR_REQUEST_VIEWS.filter(v => v.id !== 'catalog' && (v.id !== 'inbox' || inboxAllowed)).concat(canConfigure ? [REQUEST_CONFIG_VIEW] : [])
  const activeView = visibleViews.some(v => v.id === view) ? view : 'mine'
  const activeDetail = (detailSource === 'hr' && detailId) ? { source: 'hr', id: detailId }
    : (detailSource === 'requests' && requestDetailId && (activeView === 'mine' || activeView === 'inbox')) ? { source: 'requests', id: requestDetailId }
      : null
  const activeKey = activeDetail ? `${activeDetail.source}:${activeDetail.id}` : ''

  useEffect(() => {
    const label = (visibleViews.find(v => v.id === activeView) || {}).label || ''
    if (label) setAnnounce('Đang xem ' + label)
  }, [activeView, canConfigure, inboxAllowed]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    const prev = prevDetail.current
    const cur = activeDetail
    prevDetail.current = cur ? { ...cur } : { source: '', id: '' }
    if (!prev.source || cur) return
    const allowedReturn = prev.source === 'hr' ? activeView === 'mine' : (activeView === 'mine' || activeView === 'inbox')
    if (!allowedReturn) return
    restoreFocusRef.current = { source: prev.source, id: lastOpened.current.source === prev.source ? lastOpened.current.id : '', view: activeView }
    lastOpened.current = { source: '', id: '' }
  }, [activeKey, activeView]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    const pending = restoreFocusRef.current
    if (!pending || activeDetail) return undefined
    if (pending.view !== activeView) return undefined
    if (pending.source === 'hr') {
      if (activeView !== 'mine' || (hrReadable && (hrPage.status === 'loading' || hrPage.status === 'idle'))) return undefined
    } else {
      const page = activeView === 'inbox' ? requestInbox : requestPage
      if (!page || page.status === 'loading' || page.status === 'idle') return undefined
    }
    restoreFocusRef.current = null
    let target = null
    if (pending.id) {
      const sel = pending.source === 'hr'
        ? '.blv-history-item[data-request-id]'
        : '.blv-rc-item[data-request-id]'
      const items = document.querySelectorAll(sel)
      for (const el of items) {
        if (el.getAttribute('data-request-id') === pending.id) {
          target = el.querySelector(pending.source === 'hr' ? '.blv-history-row' : '.blv-rc-row')
          break
        }
      }
    }
    if (target) target.focus()
    else if (pending.source === 'hr') headingRef.current?.focus()
    else document.getElementById(activeView === 'inbox' ? 'blv-rc-inbox-title' : 'blv-rc-mine-title')?.focus()
  }, [activeKey, activeView, hrReadable, hrPage.status, hrPage.items, requestPage && requestPage.status, requestPage && requestPage.items, requestInbox && requestInbox.status, requestInbox && requestInbox.items, activeDetail]) // eslint-disable-line react-hooks/exhaustive-deps

  function openHrLocal(id) {
    lastOpened.current = { source: 'hr', id: String(id) }
    onOpenHr(id)
  }
  function openRequestLocal(id) {
    lastOpened.current = { source: 'requests', id: String(id) }
    onOpenRequest(id, activeView === 'inbox' ? 'inbox' : 'mine')
  }

  function onViewKey(e) {
    const idx = visibleViews.findIndex(v => v.id === activeView)
    let ni = null
    if (e.key === 'ArrowRight') ni = (idx + 1) % visibleViews.length
    else if (e.key === 'ArrowLeft') ni = (idx - 1 + visibleViews.length) % visibleViews.length
    else if (e.key === 'Home') ni = 0
    else if (e.key === 'End') ni = visibleViews.length - 1
    if (ni == null) return
    e.preventDefault()
    const id = visibleViews[ni].id
    onViewChange(id)
    requestAnimationFrame(() => document.getElementById('blv-req-view-' + id)?.focus())
  }

  if (activeDetail && activeDetail.source === 'hr') {
    let shownDetail = detail
    if (data && !hrReadable) {
      const forbidden = hrSource && hrSource.state === 'forbidden'
      shownDetail = { status: forbidden ? 'forbidden' : 'error', item: null, error: forbidden ? null : { message: 'Nguồn đơn HR chưa sẵn sàng.' }, reload: ov.reload }
    } else if (ov.status === 'loading' || ov.status === 'idle') {
      shownDetail = { status: 'loading', item: null, error: null }
    } else if (ov.status === 'forbidden') {
      shownDetail = { status: 'forbidden', item: null, error: ov.error }
    } else if (ov.status === 'error' || !data) {
      shownDetail = { status: 'error', item: null, error: ov.error, reload: ov.reload }
    }
    return <HrRequestDetail detail={shownDetail} requestId={detailId} onClose={onCloseDetail} />
  }
  if (activeDetail && activeDetail.source === 'requests') {
    return <RequestCenterDetail detail={requestDetail} requestId={requestDetailId} onClose={onCloseDetail} onDecide={onDecideRequest}
      backLabel={activeView === 'inbox' ? 'Quay lại hộp thư' : 'Quay lại danh sách'} />
  }

  return (
    <div className="blv-tab">
      {ov.refreshError ? (
        <div className="blv-alert warn" role="alert">
          <span>Không tải lại được dữ liệu: {ov.refreshError.message || 'lỗi mạng'}</span>
          <button type="button" className="blv-btn ghost sm" disabled={ov.refreshing} onClick={ov.reload}>{ov.refreshing ? 'Đang tải lại…' : 'Thử lại'}</button>
        </div>
      ) : null}
      <RequestViews view={activeView} views={visibleViews} onViewChange={onViewChange} onKeyDown={onViewKey} />
      <span className="blv-visually-hidden" role="status" aria-live="polite">{announce}</span>
      <div id="blv-req-panel" role="tabpanel" aria-labelledby={'blv-req-view-' + activeView}>
        {activeView === 'mine' ? (
          <>
            <RequestCatalog caps={caps} capsKnown={ov.status === 'ready'} loading={ov.status === 'loading' || ov.status === 'idle'}
              onCreateHr={onCreateHr} onCreateRequest={onCreateRequest} requestCatalog={requestCatalog} />
            <HistoryPanel
              overview={ov} hrPage={hrPage} requestPage={requestPage} status={status} hrReadable={hrReadable} hrSource={hrSource}
              hrGroup={hrGroup} hrKeys={hrKeys} createdHr={createdHr} createdCanOpen={hrReadable}
              onStatusChange={onStatusChange} onOpenHr={openHrLocal} onOpenRequest={openRequestLocal} headingRef={headingRef}
            />
          </>
        ) : null}
        {activeView === 'inbox' ? (
          <>
            <RequestInboxPanel page={requestInbox} onOpen={openRequestLocal} onReload={requestInbox && requestInbox.reload} />
            <InboxPanel overview={ov} queueKeys={queueKeys} queueGroup={queueGroup} queueItems={queueItems} />
          </>
        ) : null}
        {activeView === 'config' ? (
          <RequestPoliciesPanel policies={requestPolicies} canConfigure={canConfigure} onReload={onPoliciesReload} onSave={onPoliciesSave} />
        ) : null}
      </div>
    </div>
  )
}
