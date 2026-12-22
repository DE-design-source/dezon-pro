import { useEffect, useRef, useState } from 'react'
import { getStageSuggestion, advanceStage, listTasks, addTask, emitLeadChange, useLeadChange } from '../../customerApi'
import './stage-suggestion.css'

/* H2/N63: khối "Gợi ý chuyển bước" cho khách hàng đang hoạt động.
   Dữ liệu checklist lấy từ máy chủ (/sales/leads/:id/stage-suggestion), không hardcode ở FE:
   - mục loai='auto': máy chủ tính từ dữ liệu khách, met=true thì tích sẵn và khoá;
   - mục loai='manual': người dùng tích xác nhận (gửi checklistAck khi chuyển bước).
   Ẩn hoàn toàn khi khách ở bước cuối / giai đoạn kết thúc (nextStage rỗng), nextStage='giao-ns'
   (giữ luồng StaffRequestModal cũ) hoặc không có checklist.
   readOnly (N21: không có quyền Sửa): chỉ xem trạng thái + checklist, ẩn nút chuyển/nhắc. */

const pad2 = n => String(n).padStart(2, '0')
/* Ngày hôm nay + n ngày theo giờ Việt Nam (UTC+7), dạng yyyy-mm-dd */
const vnDayPlus = n => {
  const vn = new Date(Date.now() + 7 * 3600000)
  const d = new Date(Date.UTC(vn.getUTCFullYear(), vn.getUTCMonth(), vn.getUTCDate() + n))
  return d.getUTCFullYear() + '-' + pad2(d.getUTCMonth() + 1) + '-' + pad2(d.getUTCDate())
}
const remindSeen = key => {
  try { return sessionStorage.getItem(key) === '1' } catch (e) { return false }
}
const markRemind = key => {
  try { sessionStorage.setItem(key, '1') } catch (e) { /* bỏ qua */ }
}

export default function StageSuggestion({ lead, readOnly, onAdvance, onSuggestion }) {
  const leadId = lead && lead.id != null ? lead.id : ''
  const leadStage = lead ? String(lead.stage || '') : ''
  const [sug, setSug] = useState(null)
  const [loading, setLoading] = useState(!!leadId)
  const [loadErr, setLoadErr] = useState('')
  const [tick, setTick] = useState(0)
  const [note, setNote] = useState('')
  const [ack, setAck] = useState({ key: '', map: {} })
  const [advBusy, setAdvBusy] = useState(false)
  const [advErr, setAdvErr] = useState('')
  const [remindBusy, setRemindBusy] = useState(false)
  const [remindErr, setRemindErr] = useState('')
  const [remindNotice, setRemindNotice] = useState('')
  const [remindHiddenKey, setRemindHiddenKey] = useState('')
  const onSuggestionRef = useRef(onSuggestion)
  onSuggestionRef.current = onSuggestion

  /* Hoạt động / lịch hẹn / điểm đổi -> tính lại các mục tự động (không xoá mục người dùng đã tích) */
  useLeadChange(leadId, ['activities', 'appointments', 'score'], () => setTick(t => t + 1))

  useEffect(() => {
    if (!leadId) {
      setSug(null); setLoading(false); setLoadErr('')
      if (onSuggestionRef.current) onSuggestionRef.current(null)
      return undefined
    }
    let alive = true
    setLoading(true)
    setLoadErr('')
    getStageSuggestion(leadId).then(s => {
      if (!alive) return
      setSug(s || null)
      setLoading(false)
      if (onSuggestionRef.current) onSuggestionRef.current(s || null)
    }, e => {
      if (!alive) return
      setSug(null)
      setLoading(false)
      setLoadErr('Không tải được gợi ý chuyển bước: ' + ((e && e.message) || e))
      if (onSuggestionRef.current) onSuggestionRef.current(null)
    })
    return () => { alive = false }
  }, [leadId, leadStage, tick])

  if (loading && !sug) return <div className="cd-sg-state" role="status">Đang kiểm tra điều kiện chuyển bước…</div>
  if (loadErr && !sug) return <div className="cd-sg-state err" role="status">{loadErr}</div>

  const checklist = Array.isArray(sug && sug.checklist) ? sug.checklist : []
  const nextStage = sug && sug.nextStage ? String(sug.nextStage) : ''
  const nextLabel = (sug && sug.nextLabel) || nextStage
  const currentLabel = (sug && (sug.currentLabel || sug.currentStage)) || leadStage
  const visible = !!sug && !!nextStage && nextStage !== 'giao-ns' && checklist.length > 0
  if (!visible) return null

  const sugKey = leadId + ':' + String(sug.currentStage || '') + ':' + nextStage
  const remindKey = 'kd-h2-remind:' + leadId + ':' + String(sug.currentStage || '') + ':' + nextStage
  const hiddenByRemind = remindHiddenKey === remindKey || remindSeen(remindKey)
  if (hiddenByRemind) return null

  const acked = ack.key === sugKey ? ack.map : {}
  const toggle = key => {
    if (readOnly) return
    setAck(a => {
      const base = a.key === sugKey ? a.map : {}
      const map = { ...base }
      if (map[key]) delete map[key]
      else map[key] = true
      return { key: sugKey, map }
    })
  }
  const items = checklist.map(it => {
    const isAuto = it.loai === 'auto'
    return { ...it, isAuto, checked: isAuto ? !!it.met : !!acked[it.key] }
  })
  const missingRequired = items.filter(it => it.required && !it.checked)
  const allRequiredMet = missingRequired.length === 0
  const title = allRequiredMet
    ? 'Khách đã đủ điều kiện sang bước ' + nextLabel
    : 'Còn thiếu ' + missingRequired.length + ' điều kiện để sang ' + nextLabel
  const hint = 'Mục có * phải đạt thì nút chuyển bước mới bật. Sau khi chuyển sẽ mở phiếu bàn giao nếu có.'

  const doAdvance = async () => {
    if (readOnly || advBusy || !allRequiredMet || !sug || !nextStage) return
    setAdvErr('')
    setAdvBusy(true)
    try {
      const checklistAck = items.filter(it => !it.isAuto && it.checked).map(it => it.key)
      const body = { toStage: nextStage, checklistAck, note: note.trim() }
      if (onAdvance) {
        await onAdvance(body)
      } else {
        const res = await advanceStage(leadId, body)
        if (res && res.suggestion) {
          setSug(res.suggestion)
          if (onSuggestionRef.current) onSuggestionRef.current(res.suggestion)
        } else {
          setTick(t => t + 1)
        }
      }
      setNote('')
      setAck({ key: '', map: {} })
    } catch (e) {
      setAdvErr((e && e.message) || 'Không chuyển được bước')
    } finally {
      setAdvBusy(false)
    }
  }

  const doRemind = async () => {
    if (readOnly || remindBusy || !sug || !nextStage) return
    setRemindErr('')
    setRemindNotice('')
    setRemindBusy(true)
    const taskTitle = 'Nhắc chuyển bước: ' + nextLabel
    try {
      const tasks = await listTasks(leadId)
      const dup = (Array.isArray(tasks) ? tasks : []).some(t => !t.done && String(t.title || '').trim() === taskTitle)
      if (dup) {
        setRemindNotice('Đã có nhắc')
        return
      }
      const missingTxt = missingRequired.length
        ? ' (còn thiếu: ' + missingRequired.map(it => it.label).join(', ') + ')'
        : ''
      await addTask(leadId, {
        title: taskTitle,
        dueDate: vnDayPlus(3),
        note: 'Khách chưa đủ điều kiện chuyển sang ' + nextLabel + missingTxt,
        assignees: [],
        done: false,
      })
      emitLeadChange(leadId, 'tasks')
      markRemind(remindKey)
      setRemindHiddenKey(remindKey)
    } catch (e) {
      setRemindErr('Không tạo được nhắc: ' + ((e && e.message) || e))
    } finally {
      setRemindBusy(false)
    }
  }

  return (
    <section id="cd-stage-suggestion" className="cd-card cd-sg-panel" aria-label="Gợi ý chuyển bước">
      <div className="cd-sg-h">
        <div className="cd-sg-h-main">
          <span className="cd-sg-eyebrow">Gợi ý chuyển bước</span>
          <h3 className={'cd-sg-title ' + (allRequiredMet ? 'ok' : 'warn')}>{title}</h3>
          <p className="cd-sg-sub">Chuyển từ {currentLabel || 'bước hiện tại'} sang {nextLabel}.</p>
        </div>
        <span className={'cd-sg-badge ' + (allRequiredMet ? 'ok' : 'warn')}>
          {allRequiredMet ? 'Đủ điều kiện' : 'Chưa đủ điều kiện'}
        </span>
      </div>

      <div className="cd-sg-list" role="group" aria-label="Danh sách điều kiện chuyển bước">
        {items.map(it => {
          const locked = it.isAuto || !!readOnly || advBusy
          const inpId = 'cd-sg-' + String(it.key || '').replace(/[^a-zA-Z0-9_-]/g, '_')
          const aria = it.label + (it.required ? ' (bắt buộc)' : ' (không bắt buộc)') + (it.isAuto ? ' - tự động' : '')
          return (
            <label key={it.key} htmlFor={inpId}
              className={'cd-sg-item' + (it.isAuto ? ' auto' : '') + (it.checked ? ' met' : '') + (readOnly ? ' ro' : '')}>
              <input id={inpId} type="checkbox" className="cd-sg-chk" checked={it.checked} disabled={locked}
                onChange={() => { if (!locked) toggle(it.key) }} aria-label={aria} />
              <span className="cd-sg-body">
                <span className="cd-sg-lbl">
                  {it.label}
                  {it.required
                    ? <span className="cd-sg-req" aria-hidden="true"> *</span>
                    : <span className="cd-sg-opt"> (không bắt buộc)</span>}
                </span>
                <span className="cd-sg-meta">
                  {it.isAuto && <span className="cd-sg-tag auto">Tự động</span>}
                  {it.isAuto && it.checked && <span className="cd-sg-tag ok">Đã đạt</span>}
                </span>
                {it.evidence && <span className="cd-sg-ev">{it.evidence}</span>}
                {it.isAuto && !it.checked && !it.evidence && <span className="cd-sg-ev missing">Chưa ghi nhận tự động</span>}
              </span>
            </label>
          )
        })}
      </div>

      {!readOnly && (
        <label className="cd-sg-note" htmlFor="cd-sg-note">
          <span className="cd-sg-note-t">
            <span>Ghi chú chuyển bước (tuỳ chọn)</span>
            <span className="cd-sg-note-c">{note.length}/1000</span>
          </span>
          <textarea id="cd-sg-note" className="cd-sg-ta" rows={2} maxLength={1000} value={note}
            disabled={advBusy} placeholder="VD: Khách đã trao đổi concept, hẹn gửi 3D…"
            onChange={e => setNote(e.target.value)} />
        </label>
      )}

      {advErr && <p className="cd-sg-err" role="alert">{advErr}</p>}
      {remindErr && <p className="cd-sg-err" role="alert">{remindErr}</p>}
      {remindNotice && <p className="cd-sg-ok" role="status">{remindNotice}</p>}

      {!readOnly && (
        <div className="cd-sg-actions">
          <button type="button" className="cd-btn cd-btn-pri cd-sg-go"
            disabled={!allRequiredMet || advBusy}
            title={allRequiredMet ? 'Chuyển khách sang bước ' + nextLabel : 'Mục có * phải đạt thì nút chuyển bước mới bật'}
            onClick={doAdvance}>
            {advBusy ? 'Đang chuyển…' : 'Chuyển sang ' + nextLabel}
          </button>
          <button type="button" className="cd-btn cd-sg-remind"
            disabled={remindBusy || advBusy}
            title="Tạo task nhắc sau 3 ngày và ẩn gợi ý trong phiên này"
            onClick={doRemind}>
            {remindBusy ? 'Đang tạo nhắc…' : 'Ghi nhận & nhắc sau 3 ngày'}
          </button>
        </div>
      )}

      <p className="cd-sg-hint">{hint}</p>
    </section>
  )
}
