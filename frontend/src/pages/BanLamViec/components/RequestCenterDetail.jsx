/* Chi tiết phiếu yêu cầu liên phòng (8 loại spec 12): dữ liệu server, timeline thật, quyết định đúng bước active. */
import { useEffect, useRef, useState } from 'react'
import Icon from '../../../components/ui/Icon'
import StatusView from '../../QS/components/common/StatusView'
import {
  REQUEST_CENTER_SCHEMAS, REQUEST_CENTER_STEP_ICON, REQUEST_CENTER_STEP_LABELS, charLen, fmtDateVN, fmtDateTimeVN,
  isValidIsoDate, isValidTimestamp, requestStatusTone, requestTypeMeta,
} from '../model'
import { StatusChip } from './BlvParts'

function fmtVnd(value) {
  const s = String(value == null ? '' : value)
  if (!/^\d+$/.test(s)) return s
  return s.replace(/\B(?=(\d{3})+(?!\d))/g, '.') + ' đ'
}

function initialsOf(name) {
  const words = String(name || '').replace(/\(.*\)/, '').trim().split(/\s+/).filter(Boolean)
  return words.slice(-2).map(w => Array.from(w)[0] || '').join('').toUpperCase() || '?'
}

function formatFieldValue(field, raw) {
  if (raw == null || raw === '') return ''
  const s = typeof raw === 'string' || typeof raw === 'number' ? String(raw) : ''
  if (!s) return ''
  if (field.type === 'date') return isValidIsoDate(s) ? fmtDateVN(s) : s
  if (field.type === 'amount') return fmtVnd(s)
  if (field.type === 'select') {
    const opt = (field.options || []).find(o => o.value === s)
    return opt ? opt.label : s
  }
  return s
}

function BackButton({ onClose, buttonRef, label }) {
  return (
    <button ref={buttonRef} type="button" className="blv-back" onClick={onClose}>
      <Icon name="arrowLeft" size={15} />{label || 'Quay lại danh sách'}
    </button>
  )
}

function RequestDetailBody({ r, onDecide }) {
  const schema = REQUEST_CENTER_SCHEMAS[r.type] || null
  const meta = requestTypeMeta(r.type)
  const typeTitle = r.typeLabel || meta.title
  const title = r.title || typeTitle
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState('')
  const [actionError, setActionError] = useState('')
  const [actionOk, setActionOk] = useState('')
  const activeRef = useRef(null)
  useEffect(() => {
    activeRef.current = ''
    setNote(''); setActionError(''); setActionOk(''); setBusy('')
  }, [r.id])
  const createdOk = isValidTimestamp(r.createdAt)
  const requester = r.requesterName || 'Bạn'
  const canDecide = !!(r.capabilities && r.capabilities.canDecide) && !!r.activeStep
  const finalState = r.status === 'approved' ? 'done' : r.status === 'rejected' ? 'rejected' : r.status === 'pending' ? 'waiting' : null

  const shownFields = []
  if (schema) {
    for (const f of schema.fields) {
      const v = formatFieldValue(f, r.fields && r.fields[f.key])
      if (v) shownFields.push({ label: f.label, value: v })
    }
  }
  const reasonLabel = schema ? schema.reasonLabel : 'Lý do'

  async function decide(decision) {
    if (busy || !onDecide) return
    if (!canDecide) { setActionError('Bạn không phải người được giao xử lý bước hiện tại.'); return }
    const trimmed = note.trim()
    if (charLen(trimmed) > 2000) { setActionError('Ghi chú tối đa 2.000 ký tự.'); return }
    if (decision === 'reject' && !trimmed) { setActionError('Vui lòng nhập lý do từ chối.'); return }
    setBusy(decision); setActionError(''); setActionOk('')
    try {
      const res = await onDecide(r, { decision, note: trimmed })
      if (!res || res.ok) {
        setActionOk(decision === 'approve' ? 'Đã duyệt đề nghị.' : 'Đã từ chối đề nghị.')
        setNote('')
      } else if (res.kind !== 'stale') {
        const baseErr = res.error || 'Không thực hiện được quyết định.'
        const conflictCodes = ['VERSION_CONFLICT', 'REQUEST_ALREADY_RESOLVED', 'STEP_CONFLICT']
        setActionError(res.kind === 'conflict' && conflictCodes.includes(res.code)
          ? `${baseErr} Đã tải lại trạng thái mới; thao tác của bạn chưa được ghi.`
          : baseErr)
      }
    } catch (e) {
      setActionError((e && e.message) || 'Không thực hiện được quyết định.')
    } finally {
      setBusy('')
    }
  }

  return (
    <div className="blv-req-detail blv-req-center-detail">
      <div className={`blv-card blv-req-detail-head tone-${meta.tone || 'accent'}`}>
        <span className={`blv-row-ico tone-${meta.tone || 'accent'}`} aria-hidden="true"><Icon name={meta.icon} size={18} /></span>
        <div className="blv-row-main">
          <div className="blv-req-detail-kicker">{typeTitle} · Mã đơn #{String(r.id)}</div>
          <h2 className="blv-req-detail-title" tabIndex={-1}>{title}</h2>
          <div className="blv-row-meta">
            {createdOk ? `Gửi lúc ${fmtDateTimeVN(r.createdAt)} · giờ VN` : 'Chưa rõ thời điểm gửi'} · Người gửi: {requester}
          </div>
        </div>
        <StatusChip tone={requestStatusTone(r.status)}>{r.statusLabel}</StatusChip>
      </div>

      {actionError && !canDecide ? <div className="blv-alert err" role="alert"><span>{actionError}</span></div> : null}

      <div className="blv-req-detail-grid">
        <section className="blv-card" aria-labelledby="blv-req-center-info-title">
          <h3 className="blv-card-title" id="blv-req-center-info-title">Thông tin đơn</h3>
          <dl className="blv-detail-fields">
            <div><dt>Loại đơn</dt><dd>{typeTitle}</dd></div>
            {shownFields.map(x => <div key={x.label}><dt>{x.label}</dt><dd>{x.value}</dd></div>)}
          </dl>
          {r.reason ? (
            <div className="blv-reason">
              <span>{reasonLabel}</span>
              <p>{r.reason}</p>
            </div>
          ) : null}
        </section>

        <section className="blv-card" aria-labelledby="blv-req-center-progress-title">
          <div className="blv-req-progress-head">
            <h3 className="blv-card-title" id="blv-req-center-progress-title">Luồng phê duyệt</h3>
            {r.steps.length ? <span className="blv-w-sub">{r.steps.filter(s => s.state === 'done').length}/{r.steps.length} bước đã duyệt</span> : null}
          </div>
          {r.steps.length ? (
            <ol className="blv-timeline" aria-label="Các bước xử lý phiếu">
              <li className="blv-timeline-step done blv-timeline-sent" data-step-kind="sent">
                <span className="blv-timeline-dot" aria-hidden="true"><Icon name="send" size={13} stroke={2.2} /></span>
                <div className="blv-timeline-main">
                  <div className="blv-timeline-top">
                    <span className="blv-timeline-order">Tạo đơn</span>
                    {createdOk ? <span className="blv-timeline-time">{fmtDateTimeVN(r.createdAt)} · giờ VN</span> : null}
                  </div>
                  <div className="blv-flow-person">
                    <span className="blv-avatar" aria-hidden="true">{initialsOf(requester)}</span>
                    <span className="blv-flow-value"><strong>{requester}</strong> <em className="blv-flow-role">Người gửi</em></span>
                  </div>
                </div>
              </li>
              {r.steps.map((step, i) => (
                <li key={`${step.stepNo}-${i}`} className={`blv-timeline-step ${step.state}`} data-step-kind="step" data-step-order={step.stepNo} data-step-state={step.state}>
                  <span className="blv-timeline-dot" aria-hidden="true">
                    {step.state === 'done' || step.state === 'rejected'
                      ? <Icon name={REQUEST_CENTER_STEP_ICON[step.state] || 'check'} size={13} stroke={3} />
                      : step.stepNo}
                  </span>
                  <div className="blv-timeline-main">
                    <div className="blv-timeline-top">
                      <span className="blv-timeline-order">Người duyệt {step.stepNo}</span>
                      <span className={`blv-timeline-state ${step.state}`}>{REQUEST_CENTER_STEP_LABELS[step.state] || step.state}</span>
                      {step.decidedAt ? <span className="blv-timeline-time">{isValidTimestamp(step.decidedAt) ? fmtDateTimeVN(step.decidedAt) + ' · giờ VN' : step.decidedAt}</span> : null}
                    </div>
                    {step.approvers.length ? (
                      <div className="blv-flow-person">
                        <span className="blv-avatar icon" aria-hidden="true"><Icon name="user" size={13} /></span>
                        <div className="blv-flow-person-body">
                          <div className="blv-flow-row">
                            <span className="blv-flow-label">Người duyệt được giao</span>
                            <span className="blv-flow-value">{step.approvers.map(a => a.label || a.username || a.id).join(' · ')}{step.label ? <em className="blv-flow-role">{step.label}</em> : null}</span>
                          </div>
                        </div>
                      </div>
                    ) : step.label ? <div className="blv-flow-person"><span className="blv-flow-role-inline">{step.label}</span></div> : null}
                    {step.decidedBy || step.decidedAt || step.note ? (
                      <div className="blv-flow-person">
                        <span className="blv-avatar icon" aria-hidden="true"><Icon name="user" size={13} /></span>
                        <div className="blv-flow-person-body">
                          {step.decidedBy ? (
                            <div className="blv-flow-row"><span className="blv-flow-label">Người xử lý</span><span className="blv-flow-value"><b className="blv-flow-user">{step.decidedBy}</b></span></div>
                          ) : null}
                          {step.note ? (
                            <div className="blv-flow-note">
                              <span className="blv-flow-label">Ý kiến xử lý</span>
                              <p>{step.note}</p>
                            </div>
                          ) : null}
                        </div>
                      </div>
                    ) : null}
                  </div>
                </li>
              ))}
              {finalState ? (
                <li className={`blv-timeline-step ${finalState} blv-timeline-result`} data-step-kind="result" data-step-state={finalState}>
                  <span className="blv-timeline-dot" aria-hidden="true"><Icon name="flag" size={13} stroke={2.2} /></span>
                  <div className="blv-timeline-main">
                    <div className="blv-timeline-top"><span className="blv-timeline-order">{r.status === 'rejected' ? 'Đơn bị từ chối' : 'Hoàn tất'}</span></div>
                    <div className="blv-row-meta">{r.status === 'pending' ? 'Khi tất cả người duyệt đồng ý' : r.statusLabel}</div>
                  </div>
                </li>
              ) : null}
            </ol>
          ) : (
            <p className="blv-hint">Chưa có chi tiết các bước xử lý.</p>
          )}
          {r.timeline && r.timeline.length ? (
            <div className="blv-req-events" aria-labelledby="blv-req-center-events-title">
              <h4 className="blv-req-decision-title" id="blv-req-center-events-title">Lịch sử xử lý</h4>
              <ol className="blv-req-event-list">
                {r.timeline.map((ev, i) => (
                  <li key={`${ev.event}-${ev.stepNo || 0}-${i}`} className="blv-req-event" data-event={ev.event}>
                    <div className="blv-flow-row">
                      <span className="blv-flow-value">
                        {ev.event === 'created' ? 'Tạo phiếu' : ev.event === 'approved' ? `Duyệt đề nghị${ev.stepNo ? ` · bước ${ev.stepNo}` : ''}` : `Từ chối đề nghị${ev.stepNo ? ` · bước ${ev.stepNo}` : ''}`}
                      </span>
                      <span className="blv-flow-label">· {ev.actor.name || ev.actor.id}</span>
                      {isValidTimestamp(ev.at) ? <span className="blv-timeline-time">{fmtDateTimeVN(ev.at)} · giờ VN</span> : null}
                    </div>
                    {ev.note ? <div className="blv-flow-note"><p>{ev.note}</p></div> : null}
                  </li>
                ))}
              </ol>
            </div>
          ) : null}
          {canDecide ? (
            <div className="blv-req-decision" aria-labelledby="blv-req-center-decision-title">
              <h4 className="blv-req-decision-title" id="blv-req-center-decision-title">Xử lý bước hiện tại</h4>
              <label htmlFor={`blv-req-decision-note-${r.id}`}>Ghi chú xử lý (bắt buộc khi từ chối)</label>
              <textarea id={`blv-req-decision-note-${r.id}`} rows={3} maxLength={2000} value={note} onChange={e => setNote(e.target.value)}
                placeholder="Nhập lý do từ chối hoặc ghi chú duyệt (không bắt buộc khi duyệt)" disabled={!!busy} />
              {actionError ? <div className="blv-alert err" role="alert"><span>{actionError}</span></div> : null}
              {actionOk ? <div className="blv-alert success" role="status"><span>{actionOk}</span></div> : null}
              <div className="blv-req-decision-acts">
                <button type="button" className="blv-btn danger" disabled={!!busy} onClick={() => decide('reject')}>{busy === 'reject' ? 'Đang từ chối…' : 'Từ chối đề nghị'}</button>
                <button type="button" className="blv-btn" disabled={!!busy} onClick={() => decide('approve')}>{busy === 'approve' ? 'Đang duyệt…' : 'Duyệt đề nghị'}</button>
              </div>
            </div>
          ) : r.activeStep ? (
            <p className="blv-hint">Bạn chỉ được xem phiếu này.</p>
          ) : null}
        </section>
      </div>
    </div>
  )
}

export default function RequestCenterDetail({ detail, requestId, onClose, onDecide, backLabel }) {
  const backRef = useRef(null)
  useEffect(() => { backRef.current?.focus() }, [requestId])
  const status = detail && detail.status ? detail.status : 'idle'
  const item = status === 'ready' ? detail.item : null
  return (
    <div className="blv-tab blv-req-detail-wrap">
      <BackButton onClose={onClose} buttonRef={backRef} label={backLabel} />
      {status === 'loading' || status === 'idle' ? (
        <div className="blv-card"><StatusView kind="loading" message="Đang tải chi tiết phiếu yêu cầu…" /></div>
      ) : status === 'forbidden' ? (
        <div className="blv-card"><StatusView kind="forbidden" title="Không có quyền xem phiếu này" message={(detail.error && detail.error.message) || 'Bạn không được xem phiếu này trong công ty hiện hành.'} /></div>
      ) : status === 'notfound' ? (
        <div className="blv-card">
          <div className="blv-req-detail-state">
            <Icon name="inbox" size={26} />
            <strong>Phiếu không còn hoặc bạn không được xem</strong>
            <p>Không tìm thấy phiếu hoặc không có quyền xem.</p>
          </div>
        </div>
      ) : status === 'error' || !item ? (
        <div className="blv-card"><StatusView kind="error" title="Không tải được phiếu" message={(detail.error && detail.error.message) || 'Chưa đọc được chi tiết phiếu từ máy chủ.'} onRetry={detail.reload} /></div>
      ) : (
        <RequestDetailBody key={detail.key || requestId || item.id} r={item} onDecide={onDecide} />
      )}
    </div>
  )
}
