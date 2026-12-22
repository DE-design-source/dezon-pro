import { useEffect, useId, useRef } from 'react'
import DatePicker from '../../../../components/ui/DatePicker'
import './nextstep.css'

/* H1/N62: cụm "Bước tiếp theo *" + "Hạn chót *" dùng chung cho Cập nhật chăm sóc, hộp hoàn thành task và Live.
   Gợi ý chuẩn + cho gõ tự do (tối đa 200 ký tự); hạn chót = ngày + giờ (giờ VN). Giá trị: {step, date, time}. */

export const NEXT_STEPS = ['Gửi phương án 3D', 'Gửi báo giá', 'Gọi lại', 'Hẹn khảo sát', 'Hẹn gặp khách', 'Chốt hợp đồng', 'Chăm sóc sau']
const TERMINAL_STAGES = ['khong-tham-gia', 'truot-thau', 'spam']
const THU = ['CN', 'T2', 'T3', 'T4', 'T5', 'T6', 'T7']
const pad2 = n => String(n).padStart(2, '0')

export const nextStepRequired = stage => TERMINAL_STAGES.indexOf(String(stage || '')) < 0

export function tomorrowIso() {
  const d = new Date(Date.now() + 7 * 3600 * 1000 + 86400000)
  return d.getUTCFullYear() + '-' + pad2(d.getUTCMonth() + 1) + '-' + pad2(d.getUTCDate())
}

export function defaultNextDue() {
  return { step: '', date: tomorrowIso(), time: '09:00' }
}

const dueMs = (date, time) => Date.parse(String(date || '') + 'T' + String(time || '09:00') + ':00+07:00')

export function validateNextStep(v, required) {
  const out = { step: '', due: '' }
  const step = String((v && v.step) || '').trim()
  const date = String((v && v.date) || '').trim()
  const time = String((v && v.time) || '09:00').trim() || '09:00'
  if (!required && !step) return out
  if (!step) out.step = 'Vui lòng chọn hoặc nhập bước tiếp theo'
  if (!date) out.due = 'Vui lòng chọn hạn chót'
  else if (!/^\d{4}-\d{2}-\d{2}$/.test(date) || !/^([01]\d|2[0-3]):[0-5]\d$/.test(time)) out.due = 'Hạn chót bước tiếp theo không hợp lệ'
  else if (isNaN(dueMs(date, time)) || dueMs(date, time) <= Date.now()) out.due = 'Hạn chót phải sau thời điểm hiện tại'
  return out
}

export function toNextStepPayload(v, required = true) {
  const step = String((v && v.step) || '').trim()
  if (!required && !step) return { nextStep: '', nextDueAt: '' }
  const date = String((v && v.date) || '').trim()
  const time = String((v && v.time) || '09:00').trim() || '09:00'
  return { nextStep: step, nextDueAt: date ? date + 'T' + time + ':00+07:00' : '' }
}

/* Mốc hạn chót -> giờ hiển thị Việt Nam không phụ thuộc múi giờ máy: {ms, date, dateShort, time, weekday, label} */
export function dueParts(iso) {
  const s = String(iso || '').trim()
  if (!s) return null
  let ms
  if (/^\d{4}-\d{2}-\d{2}$/.test(s)) ms = Date.parse(s + 'T09:00:00+07:00')
  else ms = Date.parse(s)
  if (isNaN(ms)) return null
  const d = new Date(ms + 7 * 3600 * 1000)
  const date = d.getUTCFullYear() + '-' + pad2(d.getUTCMonth() + 1) + '-' + pad2(d.getUTCDate())
  const dateShort = pad2(d.getUTCDate()) + '/' + pad2(d.getUTCMonth() + 1)
  const time = pad2(d.getUTCHours()) + ':' + pad2(d.getUTCMinutes())
  const weekday = THU[d.getUTCDay()]
  return { ms, date, dateShort, time, weekday, label: weekday + ' ' + dateShort + ' ' + time }
}

export function formatDueDateTime(iso) {
  const p = dueParts(iso)
  return p ? p.label : ''
}

export function isDueOverdue(iso, now = Date.now()) {
  const p = dueParts(iso)
  return !!p && p.ms < now
}

/* Số ngày quá hạn theo lịch giờ VN (0 = quá hạn trong hôm nay) */
export function overdueDaysOf(iso, now = Date.now()) {
  const p = dueParts(iso)
  if (!p || p.ms >= now) return 0
  const d = new Date(now + 7 * 3600 * 1000)
  const today = Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate())
  const [y, m, dd] = p.date.split('-').map(Number)
  return Math.max(0, Math.round((today - Date.UTC(y, m - 1, dd)) / 86400000))
}

export default function NextStepFields({ value, onChange, errors, required = true, compact = false, idPrefix = 'cd-ns' }) {
  const autoId = useId()
  const base = idPrefix + '-' + autoId.replace(/[^a-zA-Z0-9_-]/g, '')
  const stepId = base + '-step'
  const dueId = base + '-due'
  const listId = base + '-list'
  const inputRef = useRef(null)
  const val = value || {}
  const errs = errors || {}
  const cur = String(val.step || '').trim()
  const custom = !!cur && NEXT_STEPS.indexOf(cur) < 0
  const set = p => onChange({ ...val, ...p })
  return (
    <div className={'cd-ns' + (compact ? ' compact' : '')}>
      <div className="cd-ns-f">
        <label className="cd-ns-l" htmlFor={stepId}>Bước tiếp theo{required && <em aria-hidden="true">*</em>}</label>
        <div className="cd-ns-chips" role="group" aria-label="Gợi ý bước tiếp theo">
          {NEXT_STEPS.map(s => (
            <button key={s} type="button" className={cur === s ? 'on' : ''} aria-pressed={cur === s}
              onClick={() => set({ step: s })}>{s}</button>
          ))}
          <button type="button" className={custom ? 'on' : ''} aria-pressed={custom}
            onClick={() => { if (inputRef.current) inputRef.current.focus() }}>Khác…</button>
        </div>
        <input ref={inputRef} id={stepId} className={'cd-ns-in' + (errs.step ? ' bad' : '')} list={listId} maxLength={200}
          value={val.step || ''} placeholder="Chọn gợi ý hoặc gõ bước tiếp theo" autoComplete="off"
          aria-required={required || undefined} aria-invalid={errs.step ? true : undefined}
          onChange={e => set({ step: e.target.value })} />
        <datalist id={listId}>{NEXT_STEPS.map(s => <option key={s} value={s} />)}</datalist>
        {errs.step && <em className="cd-ns-err" role="alert">{errs.step}</em>}
      </div>
      <div className="cd-ns-f">
        <span className="cd-ns-l" id={dueId}>Hạn chót{required && <em aria-hidden="true">*</em>}</span>
        <div className="cd-ns-due" role="group" aria-labelledby={dueId}>
          <DatePicker value={val.date || ''} onChange={v => set({ date: v || '' })} min={todayVnForPicker()} ariaLabel="Ngày hạn chót" />
          <label className="cd-ns-time">
            <span className="cd-ns-sr">Giờ hạn chót</span>
            <input type="time" value={val.time || '09:00'} aria-label="Giờ hạn chót"
              onChange={e => set({ time: e.target.value || '09:00' })} />
          </label>
        </div>
        <span className={'cd-ns-prev' + (errs.due ? ' bad' : '')} aria-live="polite">
          {val.date ? 'Hạn: ' + formatDueDateTime(val.date + 'T' + (val.time || '09:00') + ':00+07:00') : 'Chưa chọn ngày'}
        </span>
        {errs.due && <em className="cd-ns-err" role="alert">{errs.due}</em>}
      </div>
    </div>
  )
}

function todayVnForPicker() {
  const d = new Date(Date.now() + 7 * 3600 * 1000)
  return d.getUTCFullYear() + '-' + pad2(d.getUTCMonth() + 1) + '-' + pad2(d.getUTCDate())
}

/* Hộp thoại dùng chung khi tick xong task cuối (CdTasks): yêu cầu bước tiếp theo + hạn trước khi hoàn thành task. */
export function NextStepDialog({ title = 'Tạo việc tiếp theo', intro, value, onChange, errors, err, busy, confirmLabel = 'Lưu & hoàn thành task', onCancel, onConfirm }) {
  useEffect(() => {
    const k = e => { if (e.key === 'Escape' && !busy) { e.preventDefault(); e.stopPropagation(); onCancel() } }
    document.addEventListener('keydown', k, true)
    return () => document.removeEventListener('keydown', k, true)
  }, [busy, onCancel])
  const required = true
  return (
    <div className="cd-ns-ov" onMouseDown={e => { if (e.target === e.currentTarget && !busy) onCancel() }}>
      <div className="cd-ns-dlg" role="dialog" aria-modal="true" aria-label={title}>
        <div className="cd-ns-dlg-h">
          <b>{title}</b>
          <button type="button" className="cd-ns-dlg-x" title="Đóng" aria-label="Đóng" disabled={busy} onClick={onCancel}>×</button>
        </div>
        {intro && <p className="cd-ns-dlg-i">{intro}</p>}
        <NextStepFields value={value} onChange={onChange} errors={errors} required={required} compact idPrefix="cd-task-ns" />
        {err && <em className="cd-ns-err" role="alert">{err}</em>}
        <div className="cd-ns-dlg-ft">
          <button type="button" className="cd-cbtn" disabled={busy} onClick={onCancel}>Hủy</button>
          <button type="button" className="cd-cbtn-or" disabled={busy} onClick={onConfirm}>{busy ? 'Đang lưu…' : confirmLabel}</button>
        </div>
      </div>
    </div>
  )
}
