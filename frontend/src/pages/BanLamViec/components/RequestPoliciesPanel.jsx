/* Cấu hình mẫu bước duyệt gợi ý theo từng loại (chỉ company admin; server kiểm quyền thật).
   Bước = nhãn hiển thị + tài khoản đích danh cùng công ty; người gửi được sửa/xóa/thêm/đổi thứ tự khi gửi phiếu. */
import { useEffect, useMemo, useRef, useState } from 'react'
import Icon from '../../../components/ui/Icon'
import BlvDialog from './BlvDialog'
import { WidgetState } from './BlvParts'
import RequestPeoplePicker from './RequestPeoplePicker'
import { REQUEST_CENTER_TYPES, requestTypeMeta, validateRequestPolicyDraft } from '../model'

function PolicyEditDialog({ type, policy, accounts, onClose, onSave, onReloadPolicies }) {
  const meta = requestTypeMeta(type)
  const [base, setBase] = useState(() => ({ version: policy.version, enabled: policy.enabled, steps: JSON.parse(JSON.stringify(policy.steps || [])) }))
  const [enabled, setEnabled] = useState(policy.enabled)
  const [steps, setSteps] = useState(() => JSON.parse(JSON.stringify(policy.steps || [])))
  const [picked, setPicked] = useState({})
  const [errors, setErrors] = useState({})
  const [submitError, setSubmitError] = useState('')
  const [errCode, setErrCode] = useState('')
  const [busy, setBusy] = useState(false)
  const [conflict, setConflict] = useState(false)
  const [discardAsk, setDiscardAsk] = useState(false)
  const initial = useRef(JSON.stringify({ enabled: policy.enabled, steps: policy.steps || [] })).current
  const dirty = useMemo(() => JSON.stringify({ enabled, steps }) !== initial, [enabled, steps, initial])

  const accountById = useMemo(() => {
    const map = {}
    for (const a of (accounts || [])) if (a && a.id) map[a.id] = a
    for (const [id, a] of Object.entries(picked)) if (!map[id]) map[id] = a
    return map
  }, [accounts, picked])
  const checkAccounts = useMemo(() => Object.values(accountById), [accountById])

  useEffect(() => {
    if (policy.version === base.version && policy.enabled === base.enabled && JSON.stringify(policy.steps || []) === JSON.stringify(base.steps || [])) return
    setBase({ version: policy.version, enabled: policy.enabled, steps: JSON.parse(JSON.stringify(policy.steps || [])) })
    setEnabled(policy.enabled)
    setSteps(JSON.parse(JSON.stringify(policy.steps || [])))
    setConflict(false)
    setSubmitError('')
    setErrCode('')
  }, [policy.version, policy.enabled, policy.steps]) // eslint-disable-line react-hooks/exhaustive-deps

  function updateStep(i, patch) {
    setSteps(prev => prev.map((s, idx) => (idx === i ? { ...s, ...patch } : s)))
    setErrors(prev => {
      const n = { ...prev }
      for (const k of [`step-${i}-label`, `step-${i}-approvers`]) if (k in patch || 'label' in patch || 'approverIds' in patch) delete n[k]
      return n
    })
  }
  function setApprovers(i, list) {
    setPicked(prev => {
      const n = { ...prev }
      for (const a of list) if (a && a.id) n[a.id] = a
      return n
    })
    updateStep(i, { approverIds: list.map(a => a.id) })
  }
  function addStep() {
    if (steps.length >= 10) return
    setSteps(prev => prev.concat([{ label: '', approverIds: [] }]))
  }
  function removeStep(i) {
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
    if (dirty || conflict) setDiscardAsk(true)
    else onClose()
  }
  async function save(e) {
    if (e) e.preventDefault()
    if (busy) return
    const check = validateRequestPolicyDraft({ enabled, steps }, checkAccounts)
    if (!check.ok) { setErrors(check.errors || {}); setSubmitError(check.error || 'Kiểm tra lại cấu hình.'); return }
    setErrors({}); setSubmitError(''); setErrCode(''); setConflict(false)
    setBusy(true)
    try {
      const res = await onSave(type, { enabled: check.value.enabled, steps: check.value.steps, version: base.version })
      if (!res || res.ok) { onClose(); return }
      if (res.kind === 'stale') return
      setErrCode(res.code || '')
      if (res.kind === 'conflict') setConflict(true)
      setSubmitError(res.error || 'Không lưu được cấu hình duyệt.')
    } catch (err) {
      setSubmitError((err && err.message) || 'Không lưu được cấu hình duyệt.')
    } finally {
      setBusy(false)
    }
  }

  const footer = discardAsk ? (
    <>
      <button type="button" className="blv-btn ghost" onClick={() => setDiscardAsk(false)}>Tiếp tục chỉnh</button>
      <button type="button" className="blv-btn danger" onClick={onClose}>Bỏ thay đổi</button>
    </>
  ) : (
    <>
      <button type="button" className="blv-btn ghost" disabled={busy} onClick={requestClose}>Huỷ</button>
      <button type="submit" form={`blv-pol-form-${type}`} className="blv-btn" disabled={busy}>{busy ? 'Đang lưu…' : 'Lưu cấu hình'}</button>
    </>
  )

  return (
    <BlvDialog title={`Cấu hình duyệt — ${meta.title}`} onRequestClose={requestClose} busy={busy} wide footer={footer}>
      <form id={`blv-pol-form-${type}`} className="blv-form blv-pol-form" onSubmit={save} noValidate>
        <label className="blv-pol-enabled">
          <input type="checkbox" checked={enabled} onChange={e => setEnabled(e.target.checked)} />
          <span><strong>Cho phép gửi loại yêu cầu này</strong></span>
        </label>
        <div className="blv-pol-steps-head"><h3 className="blv-card-title">Các bước duyệt gợi ý</h3></div>
        {errors.steps ? <div className="blv-field-err" role="alert">{errors.steps}</div> : null}
        <ol className="blv-chain">
          {steps.map((st, i) => (
            <li key={i} className="blv-chain-step blv-req-step">
              <span className="blv-chain-dot">{i + 1}</span>
              <div className="blv-approver-main">
                <div className="blv-approver-step">
                  <RequestPeoplePicker
                    value={(st.approverIds || []).map(id => accountById[id] || { id, label: id, username: '', department: '' })}
                    disabled={busy} ariaLabel={`Tìm tài khoản duyệt cho bước ${i + 1}`}
                    placeholder={`Người duyệt ${i + 1}`} onChange={list => setApprovers(i, list)} error=""
                  />
                  <input id={`blv-pol-${type}-step-${i}-label`} className="blv-approver-input role" type="text"
                    value={st.label || ''} maxLength={100} placeholder="Vai trò" aria-label={`Nhãn bước ${i + 1}`}
                    aria-invalid={!!errors[`step-${i}-label`]} onChange={e => updateStep(i, { label: e.target.value })} />
                  <div className="blv-approver-tools">
                    <button type="button" className="blv-icon-btn sm" title="Lên trên" aria-label={`Đưa bước ${i + 1} lên`} disabled={i === 0 || busy} onClick={() => moveStep(i, -1)}><Icon name="chevronUp" size={13} /></button>
                    <button type="button" className="blv-icon-btn sm" title="Xuống dưới" aria-label={`Đưa bước ${i + 1} xuống`} disabled={i === steps.length - 1 || busy} onClick={() => moveStep(i, 1)}><Icon name="chevronDown" size={13} /></button>
                    <button type="button" className="blv-icon-btn sm danger" title="Xoá bước" aria-label={`Xoá bước ${i + 1}`} disabled={busy} onClick={() => removeStep(i)}><Icon name="x" size={13} /></button>
                  </div>
                </div>
                {errors[`step-${i}-label`] || errors[`step-${i}-approvers`] ? <div className="blv-step-err" role="alert">{errors[`step-${i}-label`] || errors[`step-${i}-approvers`]}</div> : null}
              </div>
            </li>
          ))}
          {steps.length < 10 ? <li className="blv-chain-step add"><span className="blv-chain-dot"><Icon name="plus" size={12} /></span><button type="button" className="blv-chain-add" disabled={busy} onClick={addStep}>Thêm người duyệt</button></li> : null}
        </ol>
        {submitError ? (
          <div className="blv-alert err" role="alert">
            <span>{submitError}</span>
            {conflict ? (
              <div className="blv-alert-actions">
                <button type="button" className="blv-btn ghost sm" disabled={busy} onClick={() => onReloadPolicies && onReloadPolicies()}>Tải lại cấu hình mới</button>
              </div>
            ) : null}
          </div>
        ) : null}
      </form>
    </BlvDialog>
  )
}

export default function RequestPoliciesPanel({ policies, canConfigure = false, onReload, onSave }) {
  const [editType, setEditType] = useState(null)
  if (!canConfigure) {
    return <div className="blv-card"><WidgetState kind="forbidden" title="Chỉ quản trị công ty được cấu hình duyệt" message="Tài khoản hiện tại không có quyền quản lý cấu hình quy trình duyệt của công ty." /></div>
  }
  if (policies.status === 'loading' || policies.status === 'idle') {
    return <div className="blv-card"><WidgetState kind="loading" message="Đang tải cấu hình quy trình duyệt…" /></div>
  }
  if (policies.status === 'forbidden') {
    return <div className="blv-card"><WidgetState kind="forbidden" title="Không có quyền cấu hình quy trình duyệt" message={(policies.error && policies.error.message) || 'Chỉ quản trị công ty được quản lý cấu hình này.'} /></div>
  }
  if (policies.status === 'error') {
    return <div className="blv-card"><WidgetState kind="error" title="Không tải được cấu hình duyệt" message={(policies.error && policies.error.message) || 'Lỗi kết nối hoặc máy chủ.'} onRetry={onReload} /></div>
  }
  const items = Array.isArray(policies.items) ? policies.items : []
  const byType = new Map(items.map(p => [p.type, p]))
  const editing = editType ? byType.get(editType) : null
  const accounts = policies.accounts || []
  return (
    <div className="blv-tab">
      <section className="blv-card blv-pol-panel" aria-labelledby="blv-pol-title">
        <div className="blv-card-head">
          <div className="blv-card-title-wrap">
            <span className="blv-w-ico tone-finance" aria-hidden="true"><Icon name="shield" size={16} /></span>
            <div>
              <h2 className="blv-card-title" id="blv-pol-title">Cấu hình người duyệt &amp; mẫu bước gợi ý</h2>
            </div>
          </div>
        </div>
        {!accounts.length ? <div className="blv-alert warn" role="status"><span>Chưa có tài khoản cùng công ty nào được cấp quyền Duyệt của Bàn làm việc (hoặc chưa tải được danh bạ).</span></div> : null}
        <div className="blv-pol-list">
          {REQUEST_CENTER_TYPES.map(type => {
            const meta = requestTypeMeta(type)
            const p = byType.get(type) || { type, enabled: false, version: 0, steps: [] }
            const stepSummary = (p.steps || []).map((st, i) => `${i + 1}. ${st.label || 'Chưa đặt nhãn'} (${(st.approverIds || []).length})`).join(' → ')
            return (
              <button key={type} type="button" className="blv-pol-row" data-policy-type={type} onClick={() => setEditType(type)} aria-label={`Cấu hình ${meta.title}`}>
                <span className={`blv-row-ico tone-${meta.tone || 'accent'}`} aria-hidden="true"><Icon name={meta.icon} size={15} /></span>
                <div className="blv-row-main">
                  <div className="blv-row-title">{meta.title}</div>
                  <div className="blv-row-meta">{p.steps && p.steps.length ? `Gợi ý: ${stepSummary}` : 'Chưa có bước duyệt gợi ý'}</div>
                </div>
                <span className={`blv-chip tone-${p.enabled ? 'success' : 'muted'}`}>{p.enabled ? 'Đang bật' : 'Đang tắt'}</span>
                <Icon name="chevron" size={15} />
              </button>
            )
          })}
        </div>
      </section>
      {editing ? (
        <PolicyEditDialog
          key={`${editType}:${editing.version}`}
          type={editType}
          policy={editing}
          accounts={accounts}
          onClose={() => setEditType(null)}
          onSave={onSave}
          onReloadPolicies={onReload}
        />
      ) : null}
    </div>
  )
}
