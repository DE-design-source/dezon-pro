/* Tạo đơn cho cả 11 loại theo đúng mẫu prototype gốc (DonTuModal/DONTU_CONFIG):
   - Field/nhãn/option đúng mẫu gốc (10 loại) + Đề nghị thôi việc cùng bố cục.
   - Chuỗi duyệt giống prototype cho tất cả: mặc định 1 dòng trống "Người duyệt 1" / "Vai trò",
     thêm/xóa/đổi thứ tự bước, chọn người duyệt thật từ danh bạ được cấp quyền Duyệt. */
import { useMemo, useRef, useState } from 'react'
import DatePicker from '../../../components/ui/DatePicker'
import Icon from '../../../components/ui/Icon'
import BlvDialog from './BlvDialog'
import RequestPeoplePicker from './RequestPeoplePicker'
import { REQUEST_CREATE_FORMS, uuidV4, validateRequestFormDraft } from '../model'

const MAX_APPROVERS = 6
const ROLE_SUGGESTIONS = ['Quản lý trực tiếp', 'Nhân sự (HR)', 'Kế toán trưởng', 'Trưởng phòng mua hàng', 'Phòng IT', 'Chỉ huy trưởng', 'Giám đốc']

function initialForm(cfg) {
  const out = { reason: '' }
  for (const f of cfg.fields || []) {
    const dv = typeof f.def === 'function' ? f.def() : f.def
    out[f.key] = dv != null ? dv : (f.type === 'select' && f.options && f.options.length ? f.options[0].value : '')
  }
  return out
}

function blankStep() { return { label: '', approvers: [] } }
function fmtMoneyInput(v) {
  const digits = String(v == null ? '' : v).replace(/\D/g, '')
  return digits ? digits.replace(/\B(?=(\d{3})+(?!\d))/g, '.') : ''
}

export default function RequestFormDialog({ type, onClose, onSubmit, currentUserId = '', currentUserName = '', blockedNotice = '' }) {
  const formCfg = REQUEST_CREATE_FORMS[type]
  const initial = useRef(initialForm(formCfg)).current
  const [form, setForm] = useState(initial)
  const [key, setKey] = useState(() => uuidV4())
  const [steps, setSteps] = useState(() => [blankStep()])
  const [initialSteps] = useState(() => [blankStep()])
  const [errors, setErrors] = useState({})
  const [submitError, setSubmitError] = useState('')
  const [errorCode, setErrorCode] = useState('')
  const [busy, setBusy] = useState(false)
  const [uncertain, setUncertain] = useState(false)
  const [discardAsk, setDiscardAsk] = useState(false)

  const dirtyFields = useMemo(() => Object.keys(initial).some(k => String(initial[k]) !== String(form[k])), [initial, form])
  const dirtySteps = useMemo(() => JSON.stringify(steps) !== JSON.stringify(initialSteps), [steps, initialSteps])
  const dirty = dirtyFields || dirtySteps

  function setField(k, v) {
    setForm(prev => ({ ...prev, [k]: v }))
    if (errors[k]) setErrors(prev => { const n = { ...prev }; delete n[k]; return n })
  }

  function clearStepError(i) {
    setErrors(prev => {
      const a = `step-${i}-label`
      const b = `step-${i}-approvers`
      if (!(a in prev) && !(b in prev) && !('steps' in prev)) return prev
      const n = { ...prev }
      delete n[a]; delete n[b]; delete n.steps
      return n
    })
  }

  function updateStep(i, patch) {
    setSteps(prev => prev.map((s, idx) => (idx === i ? { ...s, ...patch } : s)))
    clearStepError(i)
  }
  function addStep() {
    if (steps.length >= MAX_APPROVERS) return
    setSteps(prev => prev.concat([blankStep()]))
    setErrors(prev => { const n = { ...prev }; delete n.steps; return n })
  }
  function removeStep(i) {
    if (steps.length <= 1) return
    setSteps(prev => prev.filter((_, idx) => idx !== i))
    setErrors({})
  }
  function moveStep(i, dir) {
    const j = i + dir
    if (j < 0 || j >= steps.length) return
    setSteps(prev => {
      const n = prev.slice()
      ;[n[i], n[j]] = [n[j], n[i]]
      return n
    })
    setErrors({})
  }

  function requestClose() {
    if (busy) return
    if (dirty || uncertain || submitError) setDiscardAsk(true)
    else onClose()
  }
  function useNewKey() {
    setKey(uuidV4())
    setErrorCode('')
    setSubmitError('')
    setUncertain(false)
  }

  async function submit(e) {
    if (e) e.preventDefault()
    if (busy) return
    if (blockedNotice) { setSubmitError(blockedNotice); return }
    const draft = { ...form, steps: steps.map(st => ({ label: st.label, approverIds: (st.approvers || []).map(a => a.id) })) }
    const check = validateRequestFormDraft(type, draft, key, { selfId: currentUserId, requireSteps: true })
    if (!check.ok) {
      const errs = check.errors || {}
      setErrors(errs)
      const mapped = new Set([...(formCfg.fields || []).map(f => f.key), 'reason', 'steps'])
      for (let i = 0; i < steps.length; i++) { mapped.add(`step-${i}-label`); mapped.add(`step-${i}-approvers`) }
      const unshown = Object.keys(errs).filter(k => !mapped.has(k))
      setSubmitError(unshown.length ? (errs[unshown[0]] || '') : '')
      return
    }
    setErrors({}); setSubmitError(''); setErrorCode('')
    setBusy(true)
    try {
      const res = await onSubmit(check.payload)
      if (!res || res.ok) { onClose(); return }
      if (res.kind === 'stale') return
      setErrorCode(res.code || '')
      if (res.kind === 'uncertain') setUncertain(true)
      if (res.errors) setErrors(res.errors)
      setSubmitError(res.error || 'Không gửi được đơn.')
    } catch (err) {
      setUncertain(true)
      setSubmitError((err && err.message) || 'Chưa rõ kết quả gửi đơn. Hãy kiểm tra danh sách trước khi thử lại.')
    } finally {
      setBusy(false)
    }
  }

  const submitDisabled = busy || !!blockedNotice
  const footer = discardAsk ? (
    <>
      <span className="blv-discard-text">{uncertain ? 'Đóng khi chưa xác nhận kết quả gửi đơn?' : 'Bỏ nội dung đang nhập?'}</span>
      <button type="button" className="blv-btn ghost" onClick={() => setDiscardAsk(false)}>Tiếp tục nhập</button>
      <button type="button" className="blv-btn danger" onClick={onClose}>Bỏ thay đổi</button>
    </>
  ) : (
    <>
      <button type="button" className="blv-btn ghost" disabled={busy} onClick={requestClose}>Hủy</button>
      <button type="submit" form="blv-req-form" className="blv-btn" disabled={submitDisabled} title={blockedNotice || ''}>
        {busy ? 'Đang gửi…' : uncertain ? 'Gửi lại cùng mã' : <><Icon name="send" size={13} stroke={2.2} />Gửi đơn</>}
      </button>
    </>
  )

  return (
    <BlvDialog
      title={`Tạo đơn — ${formCfg.title}`}
      subtitle={formCfg.desc}
      icon={formCfg.icon}
      tone={formCfg.tone}
      variant="req-form"
      wide
      onRequestClose={requestClose}
      busy={busy}
      footer={footer}
    >
      <form id="blv-req-form" className="blv-req-form" onSubmit={submit} noValidate>
        <div className="blv-modal-fields">
          {(formCfg.fields || []).map(field => {
            const id = `blv-req-${type}-${field.key}`
            const full = field.type === 'text' || field.type === 'textarea'
            return (
              <div key={field.key} className={`blv-modal-field${full ? ' full' : ''}`}>
                <label htmlFor={field.type === 'date' ? undefined : id}>{field.label}</label>
                {field.type === 'date' ? (
                  <DatePicker value={form[field.key] || ''} onChange={v => setField(field.key, v || '')} ariaLabel={field.label} />
                ) : field.type === 'time' ? (
                  <input id={id} type="time" value={form[field.key] || ''} aria-invalid={!!errors[field.key]} onChange={e => setField(field.key, e.target.value)} />
                ) : field.type === 'select' ? (
                  <select id={id} value={form[field.key] || ''} aria-invalid={!!errors[field.key]} onChange={e => setField(field.key, e.target.value)}>
                    {(field.options || []).map(o => <option key={o.value} value={o.value}>{o.label}</option>)}
                  </select>
                ) : field.type === 'textarea' ? (
                  <textarea id={id} rows={3} value={form[field.key] || ''} placeholder={field.placeholder || ''} aria-invalid={!!errors[field.key]}
                    onChange={e => setField(field.key, e.target.value)} />
                ) : field.type === 'amount' ? (
                  <input id={id} type="text" inputMode="numeric" value={fmtMoneyInput(form[field.key])} placeholder={field.placeholder || 'VD: 3.000.000'}
                    aria-invalid={!!errors[field.key]} onChange={e => setField(field.key, e.target.value.replace(/[^\d]/g, ''))} />
                ) : (
                  <input id={id} type="text" value={form[field.key] || ''} placeholder={field.placeholder || ''} aria-invalid={!!errors[field.key]}
                    onChange={e => setField(field.key, e.target.value)} />
                )}
                {errors[field.key] ? <div className="blv-field-err">{errors[field.key]}</div> : null}
              </div>
            )
          })}
          <div className="blv-modal-field full">
            <label htmlFor={`blv-req-${type}-reason`}>{formCfg.reasonLabel}{formCfg.reasonRequired === false ? ' (không bắt buộc)' : ''}</label>
            <textarea id={`blv-req-${type}-reason`} rows={3} value={form.reason || ''} placeholder={formCfg.reasonPlaceholder || 'Nhập nội dung...'}
              maxLength={2000} aria-invalid={!!errors.reason} onChange={e => setField('reason', e.target.value)} />
            {errors.reason ? <div className="blv-field-err">{errors.reason}</div> : null}
          </div>
        </div>

        <div className="blv-modal-field blv-req-chain-field">
          <label>Luồng phê duyệt <span className="blv-req-chain-sub">— đơn được chuyển lần lượt theo thứ tự</span></label>
          <ol className="blv-chain">
            <li className="blv-chain-step me">
              <span className="blv-chain-dot"><Icon name="send" size={11} stroke={2.4} /></span>
              <div className="blv-chain-me"><b>{currentUserName || 'Bạn'}</b><span>Tạo đơn</span></div>
            </li>
            {steps.map((st, i) => (
              <li key={i} className="blv-chain-step blv-req-step" data-step-index={i}>
                <span className="blv-chain-dot">{i + 1}</span>
                <div className="blv-approver-main">
                  <div className="blv-approver-step">
                    <RequestPeoplePicker
                      value={st.approvers}
                      excludeIds={currentUserId ? [currentUserId] : []}
                      disabled={busy}
                      maxSelected={formCfg.hr ? 1 : 0}
                      ariaLabel={`Tìm người duyệt cho bước ${i + 1}`}
                      placeholder={`Người duyệt ${i + 1}`}
                      onChange={next => updateStep(i, { approvers: next })}
                      error=""
                    />
                    <input
                      id={`blv-req-${type}-step-${i}-label`}
                      className="blv-approver-input role"
                      type="text"
                      value={st.label}
                      maxLength={100}
                      placeholder="Vai trò"
                      list="blvRoleSuggestions"
                      aria-label={`Nhãn bước ${i + 1}`}
                      onChange={e => updateStep(i, { label: e.target.value })}
                    />
                    <div className="blv-approver-tools">
                      <button type="button" className="blv-icon-btn sm" title="Lên trên" aria-label={`Đưa bước ${i + 1} lên`} disabled={i === 0 || busy} onClick={() => moveStep(i, -1)}>
                        <Icon name="chevronUp" size={13} stroke={2.4} />
                      </button>
                      <button type="button" className="blv-icon-btn sm" title="Xuống dưới" aria-label={`Đưa bước ${i + 1} xuống`} disabled={i === steps.length - 1 || busy} onClick={() => moveStep(i, 1)}>
                        <Icon name="chevronDown" size={13} stroke={2.4} />
                      </button>
                      <button type="button" className="blv-icon-btn sm danger" title="Bỏ người duyệt này" aria-label={`Xoá bước ${i + 1}`} disabled={busy || steps.length <= 1} onClick={() => removeStep(i)}>
                        <Icon name="x" size={13} stroke={2.4} />
                      </button>
                    </div>
                  </div>
                  {errors[`step-${i}-label`] || errors[`step-${i}-approvers`] ? (
                    <div className="blv-step-err" role="alert">{errors[`step-${i}-label`] || errors[`step-${i}-approvers`]}</div>
                  ) : null}
                </div>
              </li>
            ))}
            {steps.length < MAX_APPROVERS ? (
              <li className="blv-chain-step add">
                <span className="blv-chain-dot"><Icon name="plus" size={12} stroke={2.6} /></span>
                <button type="button" className="blv-chain-add" disabled={busy} onClick={addStep}>Thêm người duyệt</button>
              </li>
            ) : null}
          </ol>
          <datalist id="blvRoleSuggestions">{ROLE_SUGGESTIONS.map(r => <option key={r} value={r} />)}</datalist>
          {blockedNotice ? <div className="blv-req-inline blv-req-blocked" role="status">{blockedNotice}</div> : null}
          {errors.steps ? <div className="blv-modal-error" role="alert">{errors.steps}</div> : null}
        </div>

        {submitError ? (
          <div className="blv-modal-error" role="alert">
            <span>{submitError}</span>
            {errorCode === 'IDEMPOTENCY_EXPIRED' || errorCode === 'IDEMPOTENCY_CONFLICT' ? (
              <button type="button" className="blv-btn ghost sm" onClick={useNewKey}>Dùng mã mới cho ý định mới</button>
            ) : null}
          </div>
        ) : null}
      </form>
    </BlvDialog>
  )
}
