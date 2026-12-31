/* Danh sách đơn HR của tôi: nút mở chi tiết, mini-steps thật từ order/state, không lộ tên/ghi chú. */
import Icon from '../../../components/ui/Icon'
import { HR_PROGRESS_FALLBACK, HR_STATUS_LABELS, HR_STEP_ICON, HR_STEP_LABELS, HR_TYPES, LEAVE_KINDS, fmtHistoryStamp, hrRequestProgress, roleShort } from '../model'

const TYPE_ICON = { leave: 'calendar', late: 'logIn', ot: 'moon' }
const TYPE_TONE = { leave: 'attendance', late: 'attendance', ot: 'qs' }

export function hrTypeLabel(type) { return (HR_TYPES.find(x => x.id === type) || { label: type || 'Đơn HR' }).label }
export function hrLeaveLabel(kind) { return (LEAVE_KINDS.find(x => x.id === kind) || { label: kind || '' }).label }
export function hrStatusLabel(status) { return HR_STATUS_LABELS[status] || 'Chưa rõ trạng thái' }

export function MiniRequestSteps({ request }) {
  const p = hrRequestProgress(request)
  if (!p.available) return <span className="blv-mini-empty">{HR_PROGRESS_FALLBACK}</span>
  const tip = p.steps.map(step => `Bước ${step.order}${step.assigneeRole ? ' · ' + step.assigneeRole : ''}${step.assigneeName ? ' · ' + step.assigneeName : ''} — ${HR_STEP_LABELS[step.state] || step.state}`).join('\n')
  return (
    <div className="blv-steps" role="list" aria-label="Tiến trình xử lý đơn" title={tip}>
      {p.steps.map((step, i) => (
        <div key={`${step.order}-${i}`} role="listitem" className={`blv-step ${step.state}`} data-step-order={step.order} data-step-state={step.state}
          title={`Bước ${step.order}${step.assigneeRole ? ' · ' + step.assigneeRole : ''}${step.assigneeName ? ' · ' + step.assigneeName : ''} — ${HR_STEP_LABELS[step.state] || step.state}`}>
          {i > 0 && <span className="blv-step-line" aria-hidden="true" />}
          <span className="blv-step-dot" aria-hidden="true">
            {step.state === 'done' || step.state === 'rejected'
              ? <Icon name={HR_STEP_ICON[step.state]} size={10} stroke={3.2} />
              : step.order}
          </span>
          <span className="blv-step-label">{roleShort(step.assigneeRole || step.assigneeName || `Bước ${step.order}`)}</span>
        </div>
      ))}
    </div>
  )
}

function RequestRow({ r, onOpen, showProgress }) {
  const title = r.title || hrTypeLabel(r.type)
  const stamp = fmtHistoryStamp(r.createdAt)
  const meta = [stamp ? `Gửi ${stamp}` : '', r.reason || ''].filter(Boolean).join(' · ')
  const statusCls = r.status === 'approved' ? 'approved' : r.status === 'rejected' ? 'rejected' : (r.status === 'unknown' || r.status === 'cancelled') ? 'cancelled' : 'pending'
  const statusText = r.status === 'approved' ? 'Đã duyệt' : r.status === 'rejected' ? 'Từ chối' : (r.status === 'unknown' || r.status === 'cancelled') ? (r.status === 'cancelled' ? 'Đã huỷ' : 'Chưa rõ') : 'Chờ duyệt'
  const content = (
    <>
      <span className={`blv-ico tone-${TYPE_TONE[r.type] || 'accent'}`} aria-hidden="true"><Icon name={TYPE_ICON[r.type] || 'fileText'} size={15} stroke={1.9} /></span>
      <span className="blv-row-main">
        <span className="blv-row-title">{title}</span>
        <span className="blv-row-meta">{meta}</span>
      </span>
      {showProgress ? <MiniRequestSteps request={r} /> : null}
      <span className={`blv-status ${statusCls}`}>{statusText}</span>
      {onOpen ? <span className="blv-chev" aria-hidden="true"><Icon name="chevron" size={15} /></span> : null}
    </>
  )
  return (
    <div className="blv-history-item" data-request-id={r.id}>
      {onOpen ? (
        <button type="button" className="blv-request blv-history-row blv-hr-row" data-request-id={r.id} title="Xem chi tiết đơn" onClick={() => onOpen(r.id)}>
          {content}
        </button>
      ) : (
        <div className="blv-request blv-history-row blv-hr-row">{content}</div>
      )}
    </div>
  )
}

export default function HrRequestList({ items, onOpen, showProgress = true }) {
  return (
    <div className="blv-list blv-history-list">
      {(items || []).map(r => <RequestRow key={r.id} r={r} onOpen={onOpen} showProgress={showProgress} />)}
    </div>
  )
}
