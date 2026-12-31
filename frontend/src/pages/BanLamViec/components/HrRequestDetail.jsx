/* Trang chi tiết một đơn HR trong Workbench: GET detail độc lập, chỉ hiển thị trường/bước server cho phép. */
import { useEffect, useRef } from 'react'
import Icon from '../../../components/ui/Icon'
import StatusView from '../../QS/components/common/StatusView'
import { HR_PROGRESS_FALLBACK, HR_STEP_ICON, HR_STEP_LABELS, REQUEST_FORM_PREVIEW, fmtDateVN, fmtDateTimeVN, hrRequestProgress, hrRequesterName, isValidIsoDate, isValidTimestamp } from '../model'
import { DestLink, StatusChip } from './BlvParts'
import { hrLeaveLabel, hrStatusLabel, hrTypeLabel } from './HrRequestList'

const TYPE_ICON = { leave: 'calendar', late: 'logIn', ot: 'moon' }
const TYPE_TONE = { leave: 'attendance', late: 'attendance', ot: 'qs' }
const FINAL_STATE = {
  approved: { state: 'done', label: 'Đã duyệt' },
  rejected: { state: 'rejected', label: 'Đã từ chối' },
  pending: { state: 'waiting', label: 'Đang chờ xử lý' },
}
const statusTone = s => (s === 'approved' ? 'success' : s === 'rejected' ? 'danger' : s === 'unknown' ? 'muted' : 'finance')

function initialsOf(name) {
  const words = String(name || '').replace(/\(.*\)/, '').trim().split(/\s+/).filter(Boolean)
  if (!words.length) return '?'
  return words.slice(-2).map(w => Array.from(w)[0] || '').join('').toUpperCase() || '?'
}

function FlowLabel({ children }) { return <span className="blv-flow-label">{children}</span> }

function StepPeople({ step }) {
  const processed = step.state === 'done' || step.state === 'rejected'
  const hasAssignee = !!(step.assigneeName || step.assigneeRole)
  const hasHandler = !!(step.handledBy || step.handledAt || step.note)
  if (!hasAssignee && !processed && !hasHandler) {
    return <div className="blv-flow-person"><span className="blv-avatar icon" aria-hidden="true"><Icon name="user" size={13} /></span><div className="blv-flow-person-body"><div className="blv-flow-fallback">Chưa có thông tin người xử lý</div></div></div>
  }
  return (
    <div className="blv-flow-person">
      <span className={`blv-avatar${step.assigneeName ? '' : ' icon'}`} aria-hidden="true">
        {step.assigneeName ? initialsOf(step.assigneeName) : <Icon name="user" size={13} />}
      </span>
      <div className="blv-flow-person-body">
        {hasAssignee ? (
          <div className="blv-flow-row">
            <FlowLabel>Người/bộ phận dự kiến</FlowLabel>
            <span className="blv-flow-value">
              {step.assigneeName ? <strong>{step.assigneeName}</strong> : null}
              {step.assigneeName && step.assigneeRole ? <span className="blv-flow-sep"> · </span> : null}
              {step.assigneeRole ? <span className="blv-flow-role-inline">{step.assigneeRole}</span> : null}
            </span>
          </div>
        ) : null}
        {processed ? (
          <div className="blv-flow-actual">
            {step.handledBy ? (
              <div className="blv-flow-row">
                <FlowLabel>Người xử lý</FlowLabel>
                <span className="blv-flow-value"><b className="blv-flow-user">{step.handledBy}</b></span>
              </div>
            ) : (
              <div className="blv-flow-row">
                <FlowLabel>Người xử lý</FlowLabel>
                <span className="blv-flow-fallback">Chưa có thông tin người xử lý</span>
              </div>
            )}
            {step.note ? (
              <div className="blv-flow-note">
                <FlowLabel>Ý kiến xử lý</FlowLabel>
                <p>{step.note}</p>
              </div>
            ) : null}
          </div>
        ) : null}
      </div>
    </div>
  )
}

function BackButton({ onClose, buttonRef }) {
  return (
    <button ref={buttonRef} type="button" className="blv-back" onClick={onClose}>
      <Icon name="arrowLeft" size={15} />Quay lại lịch sử
    </button>
  )
}

function DetailBody({ r }) {
  const progress = hrRequestProgress(r)
  const statusLabel = hrStatusLabel(r.status)
  const final = FINAL_STATE[r.status] || null
  const typeLabel = hrTypeLabel(r.type)
  const from = isValidIsoDate(r.from) ? fmtDateVN(r.from) : ''
  const to = isValidIsoDate(r.to) && r.to !== r.from ? fmtDateVN(r.to) : ''
  const createdOk = isValidTimestamp(r.createdAt)
  const requesterName = hrRequesterName(r)
  const requesterLabel = requesterName || 'Bạn'
  const reasonLabel = (REQUEST_FORM_PREVIEW[r.type] && REQUEST_FORM_PREVIEW[r.type].reasonLabel) || 'Lý do'

  return (
    <div className="blv-req-detail">
      <div className={`blv-card blv-req-detail-head tone-${TYPE_TONE[r.type] || 'accent'}`}>
        <span className={`blv-row-ico tone-${TYPE_TONE[r.type] || 'accent'}`} aria-hidden="true"><Icon name={TYPE_ICON[r.type] || 'fileText'} size={18} /></span>
        <div className="blv-row-main">
          <div className="blv-req-detail-kicker">{typeLabel} · Mã đơn #{String(r.id)}</div>
          <h2 className="blv-req-detail-title" tabIndex={-1}>{r.title || typeLabel}</h2>
          <div className="blv-row-meta">
            {createdOk ? `Gửi lúc ${fmtDateTimeVN(r.createdAt)}` : 'Chưa rõ thời điểm gửi'} · Người gửi: {requesterLabel}
          </div>
        </div>
        <StatusChip tone={statusTone(r.status)}>{statusLabel}</StatusChip>
      </div>

      <div className="blv-req-detail-grid">
        <section className="blv-card" aria-labelledby="blv-req-info-title">
          <h3 className="blv-card-title" id="blv-req-info-title">Thông tin đơn</h3>
          <dl className="blv-detail-fields">
            <div><dt>Loại đơn</dt><dd>{typeLabel}</dd></div>
            {from ? <div><dt>Thời gian</dt><dd>{from}{to ? ` – ${to}` : ''}</dd></div> : null}
            {r.type === 'leave' && r.leaveKind ? <div><dt>Loại nghỉ</dt><dd>{hrLeaveLabel(r.leaveKind)}</dd></div> : null}
            {r.days != null ? <div><dt>Số ngày</dt><dd>{r.days}</dd></div> : null}
            {r.hours != null ? <div><dt>Số giờ</dt><dd>{r.hours}</dd></div> : null}
          </dl>
          {typeof r.reason === 'string' && r.reason ? (
            <div className="blv-reason">
              <span>{reasonLabel}</span>
              <p>{r.reason}</p>
            </div>
          ) : null}
        </section>

        <section className="blv-card" aria-labelledby="blv-req-progress-title">
          <div className="blv-req-progress-head">
            <h3 className="blv-card-title" id="blv-req-progress-title">Luồng phê duyệt</h3>
            {progress.available ? <span className="blv-w-sub">{progress.doneCount}/{progress.total} bước đã duyệt</span> : null}
          </div>
          <ol className="blv-timeline" aria-label="Các bước xử lý đơn">
            <li className="blv-timeline-step done blv-timeline-sent" data-step-kind="sent">
              <span className="blv-timeline-dot" aria-hidden="true"><Icon name="send" size={13} stroke={2.2} /></span>
              <div className="blv-timeline-main">
                <div className="blv-timeline-top">
                  <span className="blv-timeline-order">Tạo đơn</span>
                  {createdOk ? <span className="blv-timeline-time">{fmtDateTimeVN(r.createdAt)}</span> : null}
                </div>
                <div className="blv-flow-person">
                  <span className="blv-avatar" aria-hidden="true">{initialsOf(requesterLabel)}</span>
                  <div className="blv-flow-person-body">
                    <div className="blv-flow-row">
                      <span className="blv-flow-value"><strong>{requesterLabel}</strong> <em className="blv-flow-role">Người gửi</em></span>
                    </div>
                  </div>
                </div>
              </div>
            </li>
            {progress.steps.map((step, i) => (
              <li key={`${step.order}-${i}`} className={`blv-timeline-step ${step.state}`} data-step-kind="step" data-step-order={step.order} data-step-state={step.state}>
                <span className="blv-timeline-dot" aria-hidden="true">
                  {step.state === 'done' || step.state === 'rejected'
                    ? <Icon name={HR_STEP_ICON[step.state]} size={13} stroke={3} />
                    : step.order}
                </span>
                <div className="blv-timeline-main">
                  <div className="blv-timeline-top">
                    <span className="blv-timeline-order">Người duyệt {step.order}</span>
                    <span className={`blv-timeline-state ${step.state}`}>{HR_STEP_LABELS[step.state]}</span>
                    {step.handledAt ? <span className="blv-timeline-time">{step.handledAt} · giờ VN</span> : null}
                  </div>
                  <StepPeople step={step} />
                </div>
              </li>
            ))}
            {final ? (
              <li className={`blv-timeline-step ${final.state} blv-timeline-result`} data-step-kind="result" data-step-state={final.state}>
                <span className="blv-timeline-dot" aria-hidden="true"><Icon name="flag" size={13} stroke={2.2} /></span>
                <div className="blv-timeline-main">
                  <div className="blv-timeline-top">
                    <span className="blv-timeline-order">{r.status === 'rejected' ? 'Đơn bị từ chối' : 'Hoàn tất'}</span>
                  </div>
                  <div className="blv-row-meta">{r.status === 'pending' ? 'Khi tất cả người duyệt đồng ý' : final.label}</div>
                </div>
              </li>
            ) : null}
          </ol>
          {!progress.available ? (
            <p className="blv-hint blv-req-progress-unavailable">{HR_PROGRESS_FALLBACK}; chỉ hiển thị trạng thái tổng: <strong>{statusLabel}</strong>.</p>
          ) : null}
          {!final ? <p className="blv-hint">Chưa rõ kết quả xử lý từ nguồn.</p> : null}
          {r.destination ? (
            <div className="blv-detail-source">
              <DestLink dest={r.destination} className="blv-btn ghost sm" />
            </div>
          ) : null}
        </section>
      </div>
    </div>
  )
}

export default function HrRequestDetail({ detail, requestId, onClose }) {
  const backRef = useRef(null)
  useEffect(() => { backRef.current?.focus() }, [requestId])

  const status = detail && detail.status ? detail.status : 'idle'
  const loading = status === 'loading' || status === 'idle'
  const item = status === 'ready' ? detail.item : null

  return (
    <div className="blv-tab blv-req-detail-wrap">
      <BackButton onClose={onClose} buttonRef={backRef} />
      {loading ? (
        <div className="blv-card"><StatusView kind="loading" message="Đang tải chi tiết đơn HR…" /></div>
      ) : status === 'forbidden' ? (
        <div className="blv-card"><StatusView kind="forbidden" title="Không có quyền xem đơn này" message={(detail.error && detail.error.message) || 'Bạn không được xem chi tiết đơn này trong công ty hiện hành.'} /></div>
      ) : status === 'notfound' ? (
        <div className="blv-card">
          <div className="blv-req-detail-state">
            <Icon name="inbox" size={26} />
            <strong>Đơn không còn hoặc bạn không được xem</strong>
            <p>Không tìm thấy đơn hoặc không có quyền xem.</p>
          </div>
        </div>
      ) : status === 'error' || !item ? (
        <div className="blv-card"><StatusView kind="error" title="Không tải được đơn" message={(detail.error && detail.error.message) || 'Chưa đọc được chi tiết đơn từ nguồn.'} onRetry={detail.reload} /></div>
      ) : (
        <DetailBody r={item} />
      )}
    </div>
  )
}
