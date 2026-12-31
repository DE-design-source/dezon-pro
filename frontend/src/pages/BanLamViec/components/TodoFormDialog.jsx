/* Tạo / sửa việc cá nhân: kiểm validation theo contract, giữ bản nhập khi lỗi/409, không tự ghi đè bản mới. */
import { useMemo, useState } from 'react'
import DatePicker from '../../../components/ui/DatePicker'
import BlvDialog from './BlvDialog'
import { buildTodoPatch, PRIORITY_LABELS, todoDepartment, validateTodoDraft } from '../model'

const PRIORITIES = ['high', 'med', 'low']
function draftOf(todo) {
  const dept = todoDepartment(todo)
  return {
    title: (todo && todo.title) || '',
    note: (todo && todo.note) || '',
    dueDate: (todo && todo.dueDate) || '',
    priority: (todo && todo.priority) || 'med',
    departmentId: dept ? dept.id : '',
  }
}

function departmentHint(status, listCount, hasCurrent) {
  if (status === 'loading' || status === 'idle') return 'Đang tải danh mục phòng ban… Bạn vẫn có thể lưu việc không kèm phòng ban.'
  if (status === 'forbidden') return 'Bạn không có quyền xem danh mục phòng ban; bạn vẫn có thể lưu việc không kèm phòng ban.'
  if (status === 'error') return 'Không tải được danh mục phòng ban; bạn vẫn có thể lưu việc không kèm phòng ban.'
  if (!listCount && !hasCurrent) return 'Công ty hiện hành chưa có phòng ban nào để chọn; bạn vẫn có thể lưu việc không kèm phòng ban.'
  if (!listCount && hasCurrent) return 'Danh mục phòng ban hiện trống; phòng ban đang gắn với việc vẫn được giữ nguyên nếu bạn không thay đổi.'
  return 'Phòng ban chỉ dùng để phân loại việc; không giao việc, không đổi người sở hữu/quyền và không gửi thông báo.'
}

export default function TodoFormDialog({
  mode, todo, departments = [], departmentsStatus = 'ready', onReloadDepartments, onClose, onSubmit,
}) {
  const isEdit = mode === 'edit'
  const [base, setBase] = useState(isEdit ? todo : null)
  const [form, setForm] = useState(() => draftOf(isEdit ? todo : null))
  const [errors, setErrors] = useState({})
  const [submitError, setSubmitError] = useState('')
  const [busy, setBusy] = useState(false)
  const [uncertain, setUncertain] = useState(false)
  const [latest, setLatest] = useState(null)
  const [discardAsk, setDiscardAsk] = useState(false)

  const dirty = useMemo(() => {
    if (!isEdit) return !!(form.title || form.note || form.dueDate || form.priority !== 'med' || form.departmentId)
    if (!base) return true
    const p = buildTodoPatch(base, form)
    return !p.ok || p.changed
  }, [isEdit, base, form])

  const currentDept = isEdit && base ? todoDepartment(base) : null
  const departmentOptions = useMemo(() => {
    const out = []
    const seen = new Set()
    for (const d of Array.isArray(departments) ? departments : []) {
      if (!d || d.id == null) continue
      const id = String(d.id).trim()
      const name = d.name != null ? String(d.name).trim() : ''
      if (!id || !name || seen.has(id)) continue
      seen.add(id)
      out.push({ id, name })
    }
    if (currentDept && !seen.has(currentDept.id)) out.unshift(currentDept)
    return out
  }, [departments, currentDept])
  const hasDepartmentOptions = departmentOptions.length > 0
  const selectDisabled = !hasDepartmentOptions
  const emptyOptionLabel = currentDept || departmentsStatus === 'ready'
    ? (hasDepartmentOptions ? 'Không chọn phòng ban' : 'Chưa có phòng ban')
    : departmentsStatus === 'forbidden'
      ? 'Không có quyền chọn phòng ban'
      : departmentsStatus === 'error'
        ? 'Không tải được phòng ban'
        : 'Đang tải phòng ban…'
  const deptHint = departmentHint(departmentsStatus, Array.isArray(departments) ? departments.length : 0, !!currentDept)

  function setField(key, val) {
    setForm(prev => ({ ...prev, [key]: val }))
    if (errors[key]) setErrors(prev => { const n = { ...prev }; delete n[key]; return n })
  }
  function requestClose() {
    if (busy) return
    if (dirty || uncertain || latest) setDiscardAsk(true)
    else onClose()
  }
  function useLatest() {
    if (!latest) return
    setBase(latest)
    setForm(draftOf(latest))
    setLatest(null)
    setSubmitError('')
    setErrors({})
    setUncertain(false)
  }

  async function submit(e) {
    if (e) e.preventDefault()
    if (busy) return
    const check = validateTodoDraft(form)
    if (!check.ok) { setErrors(check.errors || {}); setSubmitError(check.error || 'Kiểm tra lại thông tin.'); return }
    if (isEdit && base) {
      const p = buildTodoPatch(base, check.values)
      if (p.ok && !p.changed) { onClose(); return }
    }
    setErrors({})
    setSubmitError('')
    setBusy(true)
    try {
      const res = await onSubmit(check.values, { base })
      if (!res || res.ok) { onClose(); return }
      if (res.kind === 'conflict' && res.latest) {
        setLatest(res.latest)
        setSubmitError(res.error || 'Việc đã được sửa ở nơi khác. Bản nhập của bạn vẫn được giữ; hãy chọn xem bản mới nhất trước khi lưu.')
      } else if (res.kind === 'uncertain') {
        setUncertain(true)
        setSubmitError(res.error || 'Chưa rõ kết quả lưu. Đã tải lại danh sách để đối soát; kiểm tra trước khi gửi lại.')
      } else if (res.kind !== 'stale') {
        setSubmitError(res.error || 'Không lưu được việc cá nhân.')
        if (res.errors) setErrors(res.errors)
      }
    } catch (err) {
      setUncertain(true)
      setSubmitError((err && err.message) || 'Chưa rõ kết quả lưu. Hãy kiểm tra lại danh sách trước khi thử lại.')
    } finally {
      setBusy(false)
    }
  }

  const footer = discardAsk ? (
    <>
      <span className="blv-discard-text">Bỏ nội dung đang nhập?</span>
      <button type="button" className="blv-btn ghost" onClick={() => setDiscardAsk(false)}>Tiếp tục nhập</button>
      <button type="button" className="blv-btn danger" onClick={onClose}>Bỏ thay đổi</button>
    </>
  ) : (
    <>
      <button type="button" className="blv-btn ghost" disabled={busy} onClick={requestClose}>Huỷ</button>
      <button type="submit" form="blv-todo-form" className="blv-btn" disabled={busy}>
        {busy ? 'Đang lưu…' : uncertain ? 'Gửi lại' : isEdit ? 'Lưu thay đổi' : 'Thêm việc'}
      </button>
    </>
  )

  return (
    <BlvDialog title={isEdit ? 'Sửa việc cá nhân' : 'Thêm việc cá nhân'} onRequestClose={requestClose} busy={busy} footer={footer}>
      <form id="blv-todo-form" className="blv-form" onSubmit={submit} noValidate>
        <div className="blv-field">
          <label htmlFor="blv-todo-title">Tên việc</label>
          <input id="blv-todo-title" type="text" value={form.title} placeholder="Ví dụ: Gửi báo giá cho khách"
            aria-invalid={!!errors.title} aria-describedby={errors.title ? 'blv-todo-title-err' : undefined}
            onChange={e => setField('title', e.target.value)} />
          {errors.title ? <div id="blv-todo-title-err" className="blv-field-err">{errors.title}</div> : null}
        </div>
        <div className="blv-field">
          <label htmlFor="blv-todo-note">Ghi chú</label>
          <textarea id="blv-todo-note" rows={3} value={form.note} placeholder="Không bắt buộc"
            aria-invalid={!!errors.note} onChange={e => setField('note', e.target.value)} />
          {errors.note ? <div className="blv-field-err">{errors.note}</div> : null}
        </div>
        <div className="blv-form-grid">
          <div className="blv-field">
            <label>Hạn hoàn thành</label>
            <DatePicker value={form.dueDate} onChange={v => setField('dueDate', v || '')} clearable ariaLabel="Hạn hoàn thành" />
            {errors.dueDate ? <div className="blv-field-err">{errors.dueDate}</div> : null}
          </div>
          <div className="blv-field">
            <label htmlFor="blv-todo-prio">Mức ưu tiên</label>
            <select id="blv-todo-prio" value={form.priority} onChange={e => setField('priority', e.target.value)}>
              {PRIORITIES.map(p => <option key={p} value={p}>{PRIORITY_LABELS[p]}</option>)}
            </select>
            {errors.priority ? <div className="blv-field-err">{errors.priority}</div> : null}
          </div>
        </div>
        <div className="blv-field">
          <label htmlFor="blv-todo-department">Phòng ban (không bắt buộc)</label>
          <select id="blv-todo-department" value={form.departmentId} disabled={selectDisabled}
            aria-describedby={isEdit && !currentDept ? 'blv-todo-department-hint blv-todo-department-hidden' : 'blv-todo-department-hint'}
            onChange={e => setField('departmentId', e.target.value)}>
            <option value="">{emptyOptionLabel}</option>
            {departmentOptions.map(d => (
              <option key={d.id} value={d.id}>{d.name}</option>
            ))}
          </select>
          <div id="blv-todo-department-hint" className="blv-hint">
            <span>{deptHint}</span>
            {departmentsStatus === 'error' && onReloadDepartments ? (
              <button type="button" className="blv-link plain" onClick={onReloadDepartments}>Thử lại</button>
            ) : null}
          </div>
          {isEdit && !currentDept ? (
            <div id="blv-todo-department-hidden" className="blv-hint">
              Phòng ban hiện tại không hiển thị (chưa gắn, đã bị xóa hoặc bạn không còn quyền xem). Nếu không chọn phòng ban mới, liên kết hiện có (nếu có) sẽ được giữ nguyên.
            </div>
          ) : null}
        </div>
        {submitError ? (
          <div className="blv-alert err" role="alert">
            <span>{submitError}</span>
            {latest ? (
              <div className="blv-alert-actions">
                <span className="blv-muted">Bản mới nhất: phiên bản {latest.version} · {(latest.title || '').slice(0, 80)}</span>
                <button type="button" className="blv-btn ghost sm" onClick={useLatest}>Dùng bản mới nhất</button>
              </div>
            ) : null}
          </div>
        ) : null}
      </form>
    </BlvDialog>
  )
}
