import { useEffect, useId, useState } from 'react'
import { extractScope } from '../../customerApi'
import { noDau } from '../../utils'
import { useKdMap, saveKdOptions } from '../ShortlistSelect'
import './scope.css'

/* H3/N64: khối "Phạm vi công việc" + AI tách số liệu từ ghi chú.
   - Chọn chip Phạm vi lưu ngay; ghi chú nội bộ ghi "chưa làm nội thất" thì hỏi lại khi chọn phạm vi có nội thất.
   - AI chỉ trả đề xuất (Ngân sách, Khởi công dự kiến, Diện tích sàn, Đất); sale sửa nếu cần rồi bấm Xác nhận từng ô mới lưu.
   - Dùng chung kiểu dáng với ScopeFields trong LeadModal; màu theo --cd-* nên tự đổi sáng / tối. */

export const SCOPE_OPTIONS = [
  { key: 'thiet-ke-kien-truc', label: 'Thiết kế kiến trúc' },
  { key: 'thiet-ke-noi-that', label: 'Thiết kế nội thất' },
  { key: 'thi-cong-phan-tho', label: 'Thi công phần thô' },
  { key: 'thi-cong-hoan-thien-co-ban', label: 'Thi công hoàn thiện cơ bản' },
  { key: 'thi-cong-noi-that', label: 'Thi công nội thất' },
  { key: 'cung-cap-do-roi', label: 'Cung cấp đồ rời' },
  { key: 'tron-goi', label: 'Trọn gói' },
  { key: 'noi-that', label: 'Nội thất' },
  { key: 'khac', label: 'Khác…' },
]

export const SCOPE_LABEL = Object.fromEntries(SCOPE_OPTIONS.map(o => [o.key, o.label]))

export const scopeLabel = key => SCOPE_LABEL[String(key)] || String(key || '')

/* Chuẩn hoá danh sách key: bỏ trùng, chỉ giữ key chuẩn, xếp theo thứ tự SCOPE_OPTIONS */
export function normalizeScope(keys) {
  const set = new Set((Array.isArray(keys) ? keys : []).map(String))
  return SCOPE_OPTIONS.map(o => o.key).filter(k => set.has(k))
}

export function toggleScope(keys, key) {
  const cur = normalizeScope(keys)
  return normalizeScope(cur.indexOf(key) >= 0 ? cur.filter(k => k !== key) : cur.concat([key]))
}

/* Số kiểu VN: 165,6 -> "165,6"; 1000 -> "1.000" */
export function fmtArea(n) {
  const v = Number(n)
  if (!Number.isFinite(v)) return ''
  return v.toLocaleString('vi-VN', { maximumFractionDigits: 2 })
}

export const fmtAreaInput = fmtArea

/* Đọc ô Diện tích sàn: chấp nhận dấu phẩy hoặc chấm thập phân, bỏ khoảng trắng; rỗng -> null.
   Trả {ok, value} hoặc {ok:false, error}. */
export function parseAreaInput(raw) {
  const s = String(raw == null ? '' : raw).trim().replace(/\s+/g, '')
  if (!s) return { ok: true, value: null }
  let norm = ''
  if (s.indexOf(',') >= 0) {
    if ((s.match(/,/g) || []).length > 1) return { ok: false, error: 'Diện tích sàn không hợp lệ' }
    norm = s.replace(/\./g, '').replace(',', '.')
  } else if (s.indexOf('.') >= 0) {
    if (/^\d+\.\d+$/.test(s)) {
      /* 1.000: dấu chấm nghìn kiểu VN; 0.500 / 165.6: dấu chấm thập phân */
      norm = !/^0\./.test(s) && /^\d{1,3}\.\d{3}$/.test(s) ? s.replace(/\./g, '') : s
    } else if (/^\d{1,3}(\.\d{3})+$/.test(s)) {
      norm = s.replace(/\./g, '')
    } else {
      return { ok: false, error: 'Diện tích sàn không hợp lệ' }
    }
  } else {
    norm = s
  }
  if (!/^\d+(?:\.\d+)?$/.test(norm)) return { ok: false, error: 'Diện tích sàn không hợp lệ' }
  const n = Number(norm)
  if (!Number.isFinite(n) || n < 0 || n > 1000000) return { ok: false, error: 'Diện tích sàn phải từ 0 đến 1.000.000 m²' }
  return { ok: true, value: Math.round(n * 100) / 100 }
}

/* Dữ liệu gửi PATCH / POST: workScope (key chuẩn, đúng thứ tự), workScopeNote (trimmed),
   floorAreaM2 (số hoặc null), dimensions (trimmed, ≤ 100). Trả {payload} hoặc {error, field}. */
export function buildScopePayload({ workScope, workScopeNote, floorArea, dimensions }) {
  const scope = normalizeScope(workScope)
  const note = String(workScopeNote == null ? '' : workScopeNote).trim()
  if (note.length > 300) return { error: 'Mô tả phạm vi Khác tối đa 300 ký tự', field: 'workScopeNote' }
  const area = parseAreaInput(floorArea)
  if (!area.ok) return { error: area.error, field: 'floorAreaM2' }
  const dims = String(dimensions == null ? '' : dimensions).trim()
  if (dims.length > 100) return { error: 'Kích thước tối đa 100 ký tự', field: 'dimensions' }
  return {
    payload: {
      workScope: scope,
      workScopeNote: note,
      floorAreaM2: area.value,
      dimensions: dims,
    },
  }
}

/* Ghi chú nội bộ còn số liệu đo (m²/m2, D x R, hoặc "diện tích/kích thước ... số") */
export function notesHasMeasure(notes) {
  const t = String(notes || '')
    .replace(/<[^>]*>/g, ' ')
    .replace(/&nbsp;/gi, ' ')
    .replace(/[*_~`>#]/g, ' ')
    .toLowerCase()
  return /(?:\d+(?:[.,]\d+)?\s*(?:m2|m²|mét\s*vuông))|(?:\d+(?:[.,]\d+)?\s*[x×]\s*\d+(?:[.,]\d+)?)|(?:(?:diện tích|kích thước|dài|rộng|quy mô)\s*[:=]?\s*\d)/.test(t)
}

const isNoteDataWarning = w => /(?:ghi chú|note)/i.test(w) && /(?:số liệu|chứa số|số liệu đo)/i.test(w)

const FROM_LABEL = {
  note: 'Ghi chú nội bộ',
  notes: 'Ghi chú nội bộ',
  concept: 'Concept',
  concept_note: 'Concept',
  scale: 'Quy mô',
  scale_note: 'Quy mô',
  activity: 'Chăm sóc',
  activities: 'Chăm sóc',
  categories: 'Hạng mục',
}
const fromLabel = f => FROM_LABEL[String(f || '').toLowerCase()] || String(f || 'Nguồn')

const pad2 = n => String(n).padStart(2, '0')
const fmtD = iso => {
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(String(iso || ''))
  return m ? m[3] + '/' + m[2] + '/' + m[1] : String(iso || '')
}
const validIsoDate = (y, m, d) => {
  if (!(y >= 1900 && y <= 2200 && m >= 1 && m <= 12 && d >= 1 && d <= 31)) return ''
  const dt = new Date(y, m - 1, d)
  if (dt.getFullYear() !== y || dt.getMonth() !== m - 1 || dt.getDate() !== d) return ''
  return y + '-' + pad2(m) + '-' + pad2(d)
}

function fmtBudgetVnd(v) {
  const n = Number(v)
  if (!Number.isFinite(n) || n <= 0) return ''
  if (n >= 1e9) return (n / 1e9).toLocaleString('vi-VN', { maximumFractionDigits: 2 }) + ' tỷ'
  if (n >= 1e6) return (n / 1e6).toLocaleString('vi-VN', { maximumFractionDigits: 2 }) + ' triệu'
  return Math.round(n).toLocaleString('vi-VN') + ' đ'
}

function parseBudgetInput(raw) {
  let s = String(raw == null ? '' : raw).trim().toLowerCase().replace(/\s+/g, ' ')
  if (!s) return { error: 'Chưa nhập ngân sách' }
  s = s.replace(/\s*(?:vnđ|vnd|đồng|đ)$/i, '').trim()
  const parseNum = x => {
    let t = String(x || '').trim().replace(/\s/g, '')
    if (/^\d{1,3}(?:\.\d{3})+$/.test(t) || /^\d{1,3}(?:,\d{3})+$/.test(t)) t = t.replace(/[.,]/g, '')
    else t = t.replace(',', '.')
    const n = Number(t)
    return Number.isFinite(n) ? n : NaN
  }
  const m = /^(\d+(?:[.,]\d+)?)\s*(tỷ|tỉ|ty|ti|triệu|trieu)(?:\s*(\d+(?:[.,]\d+)?)\s*(triệu|trieu))?$/.exec(s)
  let val = NaN
  if (m) {
    const f = parseNum(m[1])
    const u = noDau(m[2])
    val = f * (u === 'trieu' ? 1e6 : 1e9)
    if (m[3]) val += parseNum(m[3]) * 1e6
  } else if (/^[\d.,]+$/.test(s)) {
    val = parseNum(s)
  } else {
    return { error: 'Ngân sách không hợp lệ (VD: 2 tỷ, 500 triệu)' }
  }
  if (!Number.isFinite(val) || val <= 0 || val > 1e17) return { error: 'Ngân sách không hợp lệ (tối đa 100.000.000 tỷ)' }
  return { value: Math.round(val) }
}

function parseDateInput(raw) {
  const s = String(raw == null ? '' : raw).trim()
  if (!s) return { error: 'Chưa nhập ngày khởi công' }
  let m = /^(\d{4})-(\d{1,2})-(\d{1,2})$/.exec(s)
  if (m) {
    const iso = validIsoDate(Number(m[1]), Number(m[2]), Number(m[3]))
    return iso ? { value: iso } : { error: 'Ngày khởi công không hợp lệ (dd/mm/yyyy)' }
  }
  m = /^(\d{1,2})[/\-.](\d{1,2})[/\-.](\d{4})$/.exec(s)
  if (m) {
    const iso = validIsoDate(Number(m[3]), Number(m[2]), Number(m[1]))
    return iso ? { value: iso } : { error: 'Ngày khởi công không hợp lệ (dd/mm/yyyy)' }
  }
  return { error: 'Ngày khởi công không hợp lệ (dd/mm/yyyy)' }
}

function parseFloorAreaText(raw) {
  const s = String(raw == null ? '' : raw).trim()
  if (!s) return { error: 'Chưa nhập diện tích sàn' }
  const t = s.replace(/\s*(?:m²|m2|mét\s*vuông|met\s*vuong)\s*$/i, '').trim()
  const r = parseAreaInput(t)
  if (!r.ok) return { error: r.error }
  if (r.value == null) return { error: 'Chưa nhập diện tích sàn' }
  return { value: r.value }
}

function parseNumText(x) {
  const t = String(x == null ? '' : x).trim().replace(/\s/g, '')
  if (!t) return NaN
  let s = t
  if (/^\d{1,3}(?:\.\d{3})+$/.test(s) || /^\d{1,3}(?:,\d{3})+$/.test(s)) s = s.replace(/[.,]/g, '')
  else s = s.replace(',', '.')
  const n = Number(s)
  return Number.isFinite(n) ? n : NaN
}

function parseLandText(raw) {
  const s = String(raw == null ? '' : raw).trim()
  if (!s) return { error: 'Chưa nhập thông tin đất' }
  const t = s.replace(/×/g, 'x')
  const dm = /(\d+(?:[.,]\d+)?)\s*m?\s*x\s*(\d+(?:[.,]\d+)?)\s*m?/i.exec(t)
  const am = /(\d+(?:[.,]\d+)?)\s*(?:m²|m2|mét\s*vuông|met\s*vuong)/i.exec(t)
  let dai = NaN, rong = NaN, area = NaN
  if (dm) {
    dai = parseNumText(dm[1])
    rong = parseNumText(dm[2])
    if (!(dai > 0 && rong > 0 && dai <= 10000 && rong <= 10000)) return { error: 'Kích thước đất không hợp lệ' }
  }
  if (am) {
    area = parseNumText(am[1])
    if (!(area > 0 && area <= 1000000)) return { error: 'Diện tích đất không hợp lệ' }
  }
  if (!dm && !am) return { error: 'Thông tin đất không hợp lệ (VD: 4,6 × 15 m (69 m²))' }
  if (dai > 0 && rong > 0 && !(area > 0)) area = Math.round(dai * rong * 100) / 100
  const dimsText = dai > 0 && rong > 0 ? fmtArea(dai) + ' x ' + fmtArea(rong) + ' m' : ''
  return {
    land: { area: area > 0 ? area : null, dai: dai > 0 ? dai : null, rong: rong > 0 ? rong : null },
    dimsText,
  }
}

function fmtLand(land, dims) {
  const l = land || {}
  const hasDim = l.dai != null || l.rong != null
  const dimTxt = hasDim ? [l.dai != null ? fmtArea(l.dai) : '?', l.rong != null ? fmtArea(l.rong) : '?'].join(' × ') + ' m' : ''
  const areaTxt = l.area ? fmtArea(l.area) + ' m²' : ''
  if (dimTxt && areaTxt) return dimTxt + ' (' + areaTxt + ')'
  return dimTxt || areaTxt || String(dims || '').trim()
}

function normLandProp(v) {
  if (!v || typeof v !== 'object') return null
  const num = x => {
    const n = Number(x)
    return Number.isFinite(n) && n > 0 ? n : null
  }
  const area = num(v.area), dai = num(v.dai), rong = num(v.rong)
  if (area == null && dai == null && rong == null) return null
  return { area, dai, rong }
}

const NO_INTERIOR_RE = /(?:^|\s)(?:chua|khong|ko|chang)\s+(?:(?:lam|thi\s*cong|co|nhan|can|quan\s*tam)\s+)?noi\s+that/
const INTERIOR_SCOPE_KEYS = ['thiet-ke-noi-that', 'thi-cong-noi-that', 'noi-that', 'cung-cap-do-roi', 'tron-goi']
const notesSayNoInterior = l => {
  const txt = [l && l.notes, l && l.concept, l && l.workScopeNote]
    .map(s => String(s || '').replace(/<[^>]*>/g, ' '))
    .join(' ')
  return NO_INTERIOR_RE.test(noDau(txt))
}

/* Bộ ô Phạm vi + Diện tích sàn (controlled), dùng chung chế độ sửa và LeadModal.
   errors: {workScope, workScopeNote, floorAreaM2, dimensions}; extras: node chèn thêm theo từng ô (evidence / diff). */
export function ScopeFields({
  workScope = [], onWorkScopeChange,
  workScopeNote = '', onWorkScopeNoteChange,
  floorArea = '', onFloorAreaChange,
  dimensions = '', onDimensionsChange,
  idPrefix = 'sc', errors = null, disabled = false, extras = null, className = '',
}) {
  const autoId = useId()
  const base = (idPrefix || 'sc') + '-' + autoId.replace(/[^a-zA-Z0-9_-]/g, '')
  const errs = errors || {}
  const picked = normalizeScope(workScope)
  const hasOther = picked.indexOf('khac') >= 0
  const scopeLbId = base + '-scopeLb'
  const noteId = base + '-scopeNote'
  const areaId = base + '-area'
  const dimsId = base + '-dims'
  const extra = extras || {}
  return (
    <div className={'sc-fields' + (className ? ' ' + className : '')}>
      <div className="sc-field">
        <span className="sc-label" id={scopeLbId}>Phạm vi công việc</span>
        <div className="sc-chips" role="group" aria-labelledby={scopeLbId}>
          {SCOPE_OPTIONS.map(o => {
            const on = picked.indexOf(o.key) >= 0
            return (
              <button key={o.key} type="button" className={'sc-chip' + (on ? ' on' : '')}
                aria-pressed={on} disabled={disabled}
                onClick={() => { if (onWorkScopeChange) onWorkScopeChange(toggleScope(picked, o.key)) }}>
                {o.label}
              </button>
            )
          })}
        </div>
        {hasOther ? (
          <div className="sc-note-wrap">
            <label className="sc-sublabel" htmlFor={noteId}>Mô tả phạm vi Khác</label>
            <input id={noteId} className="sc-input" type="text" maxLength={300} value={workScopeNote}
              placeholder="VD: Cải tạo sân vườn, làm mái che…" disabled={disabled}
              aria-invalid={errs.workScopeNote ? true : undefined}
              onChange={e => { if (onWorkScopeNoteChange) onWorkScopeNoteChange(e.target.value) }} />
          </div>
        ) : null}
        {extra.workScope ? <div className="sc-extra">{extra.workScope}</div> : null}
        {errs.workScope ? <span className="sc-err" role="alert">{errs.workScope}</span> : null}
        {errs.workScopeNote ? <span className="sc-err" role="alert">{errs.workScopeNote}</span> : null}
      </div>
      <div className="sc-grid">
        <div className="sc-field">
          <label className="sc-label" htmlFor={areaId}>Diện tích sàn (m²)</label>
          <input id={areaId} className="sc-input" type="text" inputMode="decimal" autoComplete="off"
            placeholder="VD: 165,6" value={floorArea} disabled={disabled}
            aria-invalid={errs.floorAreaM2 ? true : undefined}
            onChange={e => { if (onFloorAreaChange) onFloorAreaChange(e.target.value) }} />
          {extra.floorAreaM2 ? <div className="sc-extra">{extra.floorAreaM2}</div> : null}
          {errs.floorAreaM2 ? <span className="sc-err" role="alert">{errs.floorAreaM2}</span> : null}
        </div>
        <div className="sc-field">
          <label className="sc-label" htmlFor={dimsId}>Kích thước</label>
          <input id={dimsId} className="sc-input" type="text" maxLength={100} autoComplete="off"
            placeholder="VD: 4.6 x 18 m" value={dimensions} disabled={disabled}
            aria-invalid={errs.dimensions ? true : undefined}
            onChange={e => { if (onDimensionsChange) onDimensionsChange(e.target.value) }} />
          {extra.dimensions ? <div className="sc-extra">{extra.dimensions}</div> : null}
          {errs.dimensions ? <span className="sc-err" role="alert">{errs.dimensions}</span> : null}
        </div>
      </div>
    </div>
  )
}

const FIELD_ROWS = [
  { key: 'budget', label: 'Ngân sách', ev: ['budgetVnd'], placeholder: 'VD: 2 tỷ' },
  { key: 'startDate', label: 'Khởi công dự kiến', ev: ['startDate'], placeholder: 'dd/mm/yyyy' },
  { key: 'floorArea', label: 'Diện tích sàn', ev: ['floorAreaM2'], placeholder: 'VD: 165,6' },
  { key: 'land', label: 'Đất', ev: ['land', 'dimensions'], placeholder: 'VD: 4,6 × 15 m (69 m²)' },
]

function evidenceFor(proposal, key) {
  if (!proposal || !Array.isArray(proposal.evidence)) return []
  const row = FIELD_ROWS.find(r => r.key === key)
  const fields = row ? row.ev : []
  return proposal.evidence.filter(ev => {
    const f = String((ev && ev.field) || '')
    return fields.some(x => f === x || (x === 'land' && f.indexOf('land') === 0))
  }).slice(0, 2)
}

export default function ScopeBlock({ lead: l, readOnly, onPatch }) {
  const timelineMap = useKdMap('timeline')
  const landMap = useKdMap('land')
  const [aiBusy, setAiBusy] = useState(false)
  const [aiErr, setAiErr] = useState('')
  const [proposal, setProposal] = useState(null)
  const [editing, setEditing] = useState(null)          // { key, value }
  const [confirmed, setConfirmed] = useState({})       // key -> true (lần xác nhận trong phiên)
  const [fieldErr, setFieldErr] = useState({})         // key -> câu lỗi
  const [actionErr, setActionErr] = useState('')
  const [savingScope, setSavingScope] = useState(false)
  const [savingField, setSavingField] = useState('')
  const [pendingScope, setPendingScope] = useState(null) // key đang chờ xác nhận "chưa làm nội thất"
  const [noteDraft, setNoteDraft] = useState(String((l && l.workScopeNote) || ''))
  const [noteSaving, setNoteSaving] = useState(false)
  const [noteErr, setNoteErr] = useState('')

  const lid = l ? String(l.id) : ''
  useEffect(() => { setNoteDraft(String((l && l.workScopeNote) || '')) }, [lid, l && l.workScopeNote]) // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    setProposal(null); setAiErr(''); setActionErr(''); setEditing(null)
    setConfirmed({}); setFieldErr({}); setPendingScope(null); setNoteErr('')
  }, [lid])

  if (!l) return null
  const canEdit = !readOnly && typeof onPatch === 'function'
  const picked = normalizeScope(l.workScope)
  const scopeNote = String(l.workScopeNote || '').trim()
  const hasOther = picked.indexOf('khac') >= 0
  const curArea = l.floorAreaM2 != null && l.floorAreaM2 !== '' && Number.isFinite(Number(l.floorAreaM2)) ? Number(l.floorAreaM2) : null
  const dims = String(l.dimensions || '').trim()
  const tl = timelineMap[lid] || {}
  const land = landMap[lid] || {}

  const currentValues = {
    budget: Number(l.value) > 0 ? fmtBudgetVnd(Math.round(Number(l.value) * 1e9)) : '',
    startDate: tl.start ? fmtD(tl.start) : '',
    floorArea: curArea != null ? fmtArea(curArea) + ' m²' : '',
    land: fmtLand(land, dims),
  }

  async function commitScope(nextScope) {
    if (!canEdit || savingScope) return false
    setActionErr('')
    setSavingScope(true)
    try {
      const saved = await Promise.resolve(onPatch({ workScope: normalizeScope(nextScope) }))
      if (saved === null || saved === undefined) {
        setActionErr('Không lưu được phạm vi công việc. Vui lòng thử lại.')
        return false
      }
      return true
    } catch (e) {
      setActionErr('Không lưu được phạm vi công việc: ' + ((e && e.message) || String(e || 'lỗi không xác định')))
      return false
    } finally {
      setSavingScope(false)
    }
  }

  function toggleChip(key) {
    if (!canEdit || savingScope) return
    const on = picked.indexOf(key) >= 0
    if (on) {
      setPendingScope(null)
      commitScope(toggleScope(picked, key))
      return
    }
    const conflict = notesSayNoInterior(l) && INTERIOR_SCOPE_KEYS.indexOf(key) >= 0 &&
      !picked.some(k => INTERIOR_SCOPE_KEYS.indexOf(k) >= 0)
    if (conflict) { setPendingScope(key); return }
    setPendingScope(null)
    commitScope(toggleScope(picked, key))
  }

  async function acceptPendingScope() {
    const key = pendingScope
    if (!key || savingScope) return
    const ok = await commitScope(toggleScope(picked, key))
    if (ok) setPendingScope(null)
  }

  async function commitNote() {
    if (!canEdit || noteSaving) return
    const next = String(noteDraft || '').trim()
    if (next === scopeNote) { setNoteErr(''); return }
    if (next.length > 300) { setNoteErr('Mô tả phạm vi Khác tối đa 300 ký tự'); return }
    setNoteErr('')
    setNoteSaving(true)
    try {
      const saved = await Promise.resolve(onPatch({ workScopeNote: next }))
      if (saved === null || saved === undefined) setNoteErr('Không lưu được mô tả phạm vi. Vui lòng thử lại.')
    } catch (e) {
      setNoteErr('Không lưu được mô tả phạm vi: ' + ((e && e.message) || String(e || 'lỗi không xác định')))
    } finally {
      setNoteSaving(false)
    }
  }

  async function runAi() {
    if (aiBusy || !canEdit) return
    setAiErr('')
    setActionErr('')
    setFieldErr({})
    setEditing(null)
    setConfirmed({})
    setAiBusy(true)
    try {
      const res = await extractScope(l.id, { includeActivities: true })
      const sg = (res && res.suggestion) || {}
      const warnings = (Array.isArray(sg.warnings) ? sg.warnings : []).map(String).filter(Boolean).filter(w => !isNoteDataWarning(w))

      const budgetNum = sg.budgetVnd != null && sg.budgetVnd !== '' && Number.isFinite(Number(sg.budgetVnd)) && Number(sg.budgetVnd) > 0 ? Number(sg.budgetVnd) : null
      const startIso = /^\d{4}-\d{2}-\d{2}$/.test(String(sg.startDate || '')) ? String(sg.startDate) : ''
      const areaNum = sg.floorAreaM2 != null && sg.floorAreaM2 !== '' && Number.isFinite(Number(sg.floorAreaM2)) && Number(sg.floorAreaM2) >= 0 ? Number(sg.floorAreaM2) : null
      const landProp = normLandProp(sg.land)
      const rawDims = String(sg.dimensions || '').trim()
      const landDisplay = landProp || rawDims ? fmtLand(landProp, rawDims) : ''

      const found = {
        budget: budgetNum != null,
        startDate: !!startIso,
        floorArea: areaNum != null,
        land: !!(landProp || rawDims),
      }
      const values = {
        budget: found.budget ? fmtBudgetVnd(budgetNum) : currentValues.budget,
        startDate: found.startDate ? fmtD(startIso) : currentValues.startDate,
        floorArea: found.floorArea ? fmtArea(areaNum) + ' m²' : currentValues.floorArea,
        land: found.land ? landDisplay : currentValues.land,
      }
      const scopeSugg = normalizeScope(sg.workScope)
      if (!found.budget && !found.startDate && !found.floorArea && !found.land &&
        scopeSugg.join('|') === picked.join('|') && !warnings.length) {
        warnings.push('Không tìm thấy số liệu mới từ ghi chú / tương tác.')
      }
      const evidence = (Array.isArray(sg.evidence) ? sg.evidence : []).filter(ev => ev && typeof ev === 'object' && String(ev.text || '').trim())
      setProposal({
        engine: (res && res.engine) || '',
        model: (res && res.model) || '',
        warnings,
        evidence,
        scope: scopeSugg,
        values,
        found,
      })
    } catch (e) {
      setAiErr('Không tách được số liệu: ' + ((e && e.message) || String(e || 'lỗi không xác định')))
    } finally {
      setAiBusy(false)
    }
  }

  function startEditField(key) {
    if (!canEdit) return
    const cur = proposal && proposal.found && proposal.found[key] ? proposal.values[key] : currentValues[key]
    setEditing({ key, value: cur || '' })
    setFieldErr(e => ({ ...e, [key]: '' }))
    setActionErr('')
  }

  async function confirmField(key) {
    if (!canEdit || savingField) return
    const raw = editing && editing.key === key
      ? editing.value
      : (proposal && proposal.found && proposal.found[key] ? proposal.values[key] : currentValues[key])
    let parsed
    if (key === 'budget') parsed = parseBudgetInput(raw)
    else if (key === 'startDate') parsed = parseDateInput(raw)
    else if (key === 'floorArea') parsed = parseFloorAreaText(raw)
    else parsed = parseLandText(raw)
    if (parsed.error) {
      setFieldErr(e => ({ ...e, [key]: parsed.error }))
      return
    }
    setFieldErr(e => ({ ...e, [key]: '' }))
    setActionErr('')
    setSavingField(key)
    try {
      if (key === 'budget') {
        const saved = await Promise.resolve(onPatch({ value: parsed.value / 1e9 }))
        if (saved === null || saved === undefined) throw new Error('Không lưu được ngân sách. Vui lòng thử lại.')
      } else if (key === 'startDate') {
        await saveKdOptions('timeline', { ...timelineMap, [lid]: { ...tl, start: parsed.value } })
      } else if (key === 'floorArea') {
        const saved = await Promise.resolve(onPatch({ floorAreaM2: parsed.value }))
        if (saved === null || saved === undefined) throw new Error('Không lưu được diện tích sàn. Vui lòng thử lại.')
      } else {
        const base = { ...(landMap[lid] || {}) }
        delete base.area; delete base.dai; delete base.rong
        if (parsed.land.area != null) base.area = parsed.land.area
        if (parsed.land.dai != null) base.dai = parsed.land.dai
        if (parsed.land.rong != null) base.rong = parsed.land.rong
        base.src = 'ai'
        if (parsed.dimsText && parsed.dimsText !== dims) {
          const saved = await Promise.resolve(onPatch({ dimensions: parsed.dimsText }))
          if (saved === null || saved === undefined) throw new Error('Không lưu được thông tin đất. Vui lòng thử lại.')
        }
        await saveKdOptions('land', { ...landMap, [lid]: base })
      }
      const nextDisplay = key === 'budget'
        ? fmtBudgetVnd(parsed.value)
        : key === 'startDate'
          ? fmtD(parsed.value)
          : key === 'floorArea'
            ? fmtArea(parsed.value) + ' m²'
            : fmtLand(parsed.land, parsed.dimsText)
      if (proposal) setProposal(p => (p ? { ...p, values: { ...p.values, [key]: nextDisplay } } : p))
      setConfirmed(c => ({ ...c, [key]: true }))
      setEditing(null)
    } catch (e) {
      setFieldErr(errs => ({ ...errs, [key]: (e && e.message) || 'Không lưu được. Vui lòng thử lại.' }))
    } finally {
      setSavingField('')
    }
  }

  const engineText = (() => {
    if (!proposal) return ''
    const eng = String(proposal.engine || '').toLowerCase()
    const base = eng === 'gemini' ? 'Đề xuất bởi AI' : eng === 'rules' ? 'Theo quy tắc' : 'Đề xuất'
    return proposal.model ? base + ' · ' + proposal.model : base
  })()
  const suggestionScope = proposal ? normalizeScope(proposal.scope) : []
  const showScopeSugg = !!(proposal && suggestionScope.length && suggestionScope.join('|') !== picked.join('|'))
  const scopeValueLabel = list => (list.length ? list.map(scopeLabel).join(' · ') : 'Chưa chọn')

  return (
    <section className="cd-scope" aria-label="Phạm vi công việc">
      <div className="cd-scope-card">
        <div className="cd-scope-h">
          <div className="cd-scope-titlewrap">
            <span className="cd-scope-title">Phạm vi công việc</span>
            <span className="cd-scope-sub">Hồ sơ và form sửa khách hàng cùng đọc từ ô này</span>
          </div>
        </div>
        <div className="sc-chips" role="group" aria-label="Chọn phạm vi công việc">
          {SCOPE_OPTIONS.map(o => {
            const on = picked.indexOf(o.key) >= 0
            return (
              <button key={o.key} type="button" className={'sc-chip' + (on ? ' on' : '')}
                aria-pressed={on} disabled={!canEdit || savingScope}
                onClick={() => toggleChip(o.key)}>
                {on ? '✓ ' : '+ '}{o.label}
              </button>
            )
          })}
        </div>
        {hasOther ? (
          <div className="sc-note-wrap">
            <label className="sc-sublabel" htmlFor={'cd-scope-note-' + lid}>Mô tả phạm vi Khác</label>
            <div className="cd-scope-note-row">
              <input id={'cd-scope-note-' + lid} className="sc-input" type="text" maxLength={300} value={noteDraft}
                placeholder="VD: Cải tạo sân vườn, làm mái che…" disabled={!canEdit || noteSaving}
                onChange={e => { setNoteDraft(e.target.value); if (noteErr) setNoteErr('') }}
                onBlur={commitNote}
                onKeyDown={e => { if (e.key === 'Enter') { e.preventDefault(); e.currentTarget.blur() } }} />
              {noteSaving ? <span className="cd-scope-saving">Đang lưu…</span> : null}
            </div>
            {noteErr ? <span className="sc-err" role="alert">{noteErr}</span> : null}
          </div>
        ) : null}
        {showScopeSugg && canEdit ? (
          <div className="cd-scope-sugg">
            <span>AI gợi ý phạm vi: <b>{scopeValueLabel(suggestionScope)}</b></span>
            <button type="button" className="cd-btn sm" disabled={savingScope}
              onClick={() => commitScope(suggestionScope)}>Áp dụng gợi ý</button>
          </div>
        ) : null}
        {pendingScope ? (
          <div role="alert" className="cd-scope-warn">
            <span>Hồ sơ đang ghi “chưa làm nội thất”. Khách đã đổi ý?</span>
            <div className="cd-scope-warn-acts">
              <button type="button" className="cd-scope-warn-yes" onClick={acceptPendingScope} disabled={savingScope}>Đúng, thêm vào</button>
              <button type="button" className="cd-btn sm" onClick={() => setPendingScope(null)} disabled={savingScope}>Không</button>
            </div>
          </div>
        ) : null}
        {actionErr ? <div className="cd-scope-err" role="alert">{actionErr}</div> : null}
      </div>

      <div className="cd-scope-card">
        <div className="cd-scope-h">
          <div className="cd-scope-titlewrap">
            <span className="cd-scope-title">{readOnly ? 'Số liệu hồ sơ' : 'AI tách số liệu từ ghi chú'}</span>
            <span className="cd-scope-sub">Điền vào ô, sale bấm xác nhận</span>
          </div>
          {!readOnly ? (
            <div className="cd-scope-acts">
              <button type="button" className="cd-btn sm cd-scope-ai" onClick={runAi} disabled={aiBusy || !canEdit} aria-busy={aiBusy || undefined}>
                {aiBusy ? 'Đang tách số liệu…' : 'AI tách số liệu'}
              </button>
            </div>
          ) : null}
        </div>
        {aiErr ? <div className="cd-scope-err" role="alert">{aiErr}</div> : null}
        {proposal ? (
          <>
            <div className="cd-scope-prop-meta">
              <span className="cd-scope-prop-note">Chưa lưu tự động — kiểm tra rồi bấm Xác nhận từng ô</span>
              <span className="cd-scope-engine">{engineText}</span>
            </div>
            {proposal.warnings.length ? (
              <ul className="cd-scope-warns">
                {proposal.warnings.map((w, i) => <li key={i}>{w}</li>)}
              </ul>
            ) : null}
          </>
        ) : null}
        <div className="cd-scope-rows">
          {FIELD_ROWS.map(f => {
            const hasProp = !!(proposal && proposal.found && proposal.found[f.key])
            const val = proposal
              ? (proposal.values[f.key] != null ? proposal.values[f.key] : '')
              : currentValues[f.key]
            const isEditing = !!(editing && editing.key === f.key)
            const isOk = !!confirmed[f.key] && !isEditing
            const evs = hasProp ? evidenceFor(proposal, f.key) : []
            return (
              <div className="cd-scope-fitem" key={f.key}>
                <div className="cd-scope-frow">
                  <span className="cd-scope-fk">{f.label}</span>
                  {isEditing ? (
                    <input className="cd-scope-finput" autoFocus aria-label={f.label} value={editing.value}
                      placeholder={f.placeholder}
                      onChange={e => setEditing(x => (x ? { ...x, value: e.target.value } : x))}
                      onKeyDown={e => {
                        if (e.key === 'Escape') { setEditing(null); setFieldErr(errs => ({ ...errs, [f.key]: '' })) }
                        if (e.key === 'Enter') { e.preventDefault(); confirmField(f.key) }
                      }} />
                  ) : (
                    <button type="button" className={'cd-scope-fv' + (val ? '' : ' empty')}
                      title={canEdit ? 'Bấm để sửa' : undefined} disabled={!canEdit}
                      onClick={() => startEditField(f.key)}>{val || '—'}</button>
                  )}
                  {hasProp ? <span className="cd-scope-badge-ai">AI</span> : <span className="cd-scope-badge-sp" />}
                  {canEdit ? (
                    isOk ? (
                      <span className="cd-scope-ok">✓ Đã xác nhận</span>
                    ) : (hasProp || isEditing) ? (
                      <button type="button" className="cd-btn sm cd-scope-confirm"
                        disabled={savingField === f.key || !String(isEditing ? editing.value : val).trim()}
                        onClick={() => confirmField(f.key)}>
                        {savingField === f.key ? 'Đang lưu…' : 'Xác nhận'}
                      </button>
                    ) : val ? (
                      <button type="button" className="cd-btn sm" onClick={() => startEditField(f.key)}>Sửa</button>
                    ) : <span className="cd-scope-badge-sp" />
                  ) : null}
                </div>
                {fieldErr[f.key] ? <div className="sc-err" role="alert">{fieldErr[f.key]}</div> : null}
                {evs.length ? (
                  <div className="cd-scope-fev">
                    {evs.map((ev, i) => (
                      <span key={i}><q>{String(ev.text || '')}</q> <em>{fromLabel(ev.from)}</em></span>
                    ))}
                  </div>
                ) : null}
              </div>
            )
          })}
        </div>
      </div>
    </section>
  )
}
