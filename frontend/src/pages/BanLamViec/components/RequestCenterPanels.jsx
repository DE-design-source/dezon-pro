/* Danh sách phiếu yêu cầu liên phòng: Đơn của tôi + Cần tôi xử lý (spec 12), phân trang/filter server-side. */
import Icon from '../../../components/ui/Icon'
import { WidgetState } from './BlvParts'
import { REQUEST_CENTER_STEP_LABELS, fmtHistoryStamp, isValidTimestamp, requestTypeMeta, roleShort, sortRequestsOldestFirst } from '../model'

function MiniCenterSteps({ steps }) {
  if (!Array.isArray(steps) || !steps.length) return null
  return (
    <div className="blv-rc-mini blv-steps" role="list" aria-label="Tiến trình xử lý phiếu">
      {steps.map((s, i) => {
        const full = s.label || `Bước ${s.stepNo}`
        const names = (s.approvers || []).map(a => a.label || a.username || a.id).filter(Boolean).join(', ')
        const tip = `Bước ${s.stepNo}${s.label ? ` · ${s.label}` : ''}${names ? ` · ${names}` : ''} — ${REQUEST_CENTER_STEP_LABELS[s.state] || s.state}`
        return (
          <div key={`${s.stepNo}-${i}`} role="listitem" className={`blv-step ${s.state}`} title={tip}
            data-step-no={s.stepNo} data-step-state={s.state}>
            {i > 0 && <span className="blv-step-line" aria-hidden="true" />}
            <span className="blv-step-dot" aria-hidden="true">
              {s.state === 'done' ? <Icon name="check" size={10} stroke={3.2} /> : s.state === 'rejected' ? <Icon name="x" size={10} stroke={3.2} /> : s.stepNo}
            </span>
            <span className="blv-step-label">{roleShort(full)}</span>
          </div>
        )
      })}
    </div>
  )
}

const ROW_STATUS = {
  pending: { cls: 'pending', label: 'Chờ duyệt' },
  approved: { cls: 'approved', label: 'Đã duyệt' },
  rejected: { cls: 'rejected', label: 'Từ chối' },
  cancelled: { cls: 'cancelled', label: 'Đã huỷ' },
}

function RequestRow({ r, onOpen, showStep }) {
  const meta = requestTypeMeta(r.type)
  const typeTitle = r.typeLabel || meta.title
  const title = r.title || typeTitle
  const createdOk = isValidTimestamp(r.createdAt)
  const stamp = fmtHistoryStamp(r.createdAt)
  const metaText = [createdOk && stamp ? `Gửi ${stamp}` : '', r.reason || ''].filter(Boolean).join(' · ')
  const st = ROW_STATUS[r.status] || { cls: 'cancelled', label: r.statusLabel || 'Chưa rõ' }
  return (
    <div className="blv-rc-item" data-request-id={r.id} data-request-source="requests">
      <button type="button" className="blv-request blv-rc-row" data-request-id={r.id} title="Xem chi tiết phiếu" onClick={() => onOpen && onOpen(r.id)}>
        <span className={`blv-ico tone-${meta.tone || 'accent'}`} aria-hidden="true"><Icon name={meta.icon} size={15} stroke={1.9} /></span>
        <span className="blv-row-main">
          <span className="blv-row-title">{title}</span>
          <span className="blv-row-meta">{metaText}</span>
        </span>
        {showStep !== false ? <MiniCenterSteps steps={r.steps} /> : null}
        <span className={`blv-status ${st.cls}`}>{st.label}</span>
        <span className="blv-chev" aria-hidden="true"><Icon name="chevron" size={15} /></span>
      </button>
    </div>
  )
}

function PanelBody({ page, onOpen, onReload, emptyComplete, emptyPartial, showStep, hideEmpty = false }) {
  const p = page || {}
  const items = Array.isArray(p.items) ? p.items : []
  if (p.status === 'loading' || p.status === 'idle') {
    return <WidgetState kind="loading" message="Đang tải phiếu yêu cầu…" />
  }
  if (p.status === 'forbidden') {
    return <WidgetState kind="forbidden" title="Không có quyền xem phiếu yêu cầu" message={(p.error && p.error.message) || ''} />
  }
  if (p.status === 'error') {
    return <WidgetState kind="error" title="Không tải được phiếu yêu cầu" message={(p.error && p.error.message) || 'Lỗi kết nối hoặc máy chủ.'} onRetry={onReload} />
  }
  if (items.length === 0) {
    if (hideEmpty) return null
    return (
      <div className="blv-list-empty">
        <Icon name="inbox" size={18} />
        <div>
          <strong>{emptyComplete}</strong>
          {emptyPartial ? <p>{emptyPartial}</p> : null}
        </div>
      </div>
    )
  }
  return (
    <>
      <div className="blv-list blv-rc-list">
        {items.map(r => <RequestRow key={r.id} r={r} onOpen={onOpen} showStep={showStep} />)}
      </div>
      {p.moreError ? (
        <div className="blv-alert err" role="alert">
          <span>Không tải thêm được: {p.moreError.message}</span>
          <button type="button" className="blv-btn ghost sm" disabled={p.loadingMore} onClick={p.loadMore}>Thử lại</button>
        </div>
      ) : null}
      {p.nextCursor ? (
        <div className="blv-more">
          <button type="button" className="blv-btn ghost" disabled={p.loadingMore} onClick={p.loadMore}>
            {p.loadingMore ? 'Đang tải thêm…' : 'Tải thêm'}
          </button>
        </div>
      ) : null}
    </>
  )
}

function RequestPanel({ title, sub, headingId, page, onOpen, onReload, emptyComplete, emptyPartial, showStep }) {
  return (
    <section className="blv-card blv-rc-panel" aria-labelledby={headingId}>
      <div className="blv-card-head">
        <div className="blv-card-title-wrap">
          <span className="blv-w-ico tone-accent" aria-hidden="true"><Icon name="fileText" size={16} /></span>
          <div>
            <h2 className="blv-card-title" id={headingId} tabIndex={-1}>{title}</h2>
            {sub ? <p className="blv-card-sub">{sub}</p> : null}
          </div>
        </div>
      </div>
      <PanelBody page={page} onOpen={onOpen} onReload={onReload} emptyComplete={emptyComplete} emptyPartial={emptyPartial} showStep={showStep} />
    </section>
  )
}

export function RequestMinePanel({ page, onOpen, onReload, embedded = false, hideEmpty = false }) {
  if (embedded) {
    return (
      <div className="blv-rc-panel blv-rc-embedded">
        <h2 id="blv-rc-mine-title" className="blv-visually-hidden" tabIndex={-1}>Phiếu yêu cầu liên phòng</h2>
        <PanelBody page={page} onOpen={onOpen} onReload={onReload} hideEmpty={hideEmpty} emptyComplete="Chưa có phiếu yêu cầu nào" />
      </div>
    )
  }
  return (
    <RequestPanel
      title="Phiếu yêu cầu liên phòng"
      headingId="blv-rc-mine-title"
      page={page}
      onOpen={onOpen}
      onReload={onReload}
      emptyComplete="Chưa có phiếu yêu cầu nào"
    />
  )
}

export function RequestInboxPanel({ page, onOpen, onReload }) {
  return (
    <RequestPanel
      title="Phiếu yêu cầu cần tôi xử lý"
      headingId="blv-rc-inbox-title"
      page={page}
      onOpen={onOpen}
      onReload={onReload}
      emptyComplete="Không có phiếu nào đang chờ bạn xử lý"
      showStep
    />
  )
}
