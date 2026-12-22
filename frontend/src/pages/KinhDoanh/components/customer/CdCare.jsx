import { useEffect, useRef, useState, useMemo } from 'react'
import { newestFirst } from '../../utils'
import { INTERACTION_TYPES, OUTCOMES } from '../CustomerPage'
import { emitLeadChange, fixDictation } from '../../customerApi'
import './care.css'
import './care2.css'
import useDictation from './useDictation'
import useAudioRecorder from './useAudioRecorder'
import NextStepFields, { defaultNextDue, dueParts, nextStepRequired, toNextStepPayload, validateNextStep } from './NextStepFields'

const FIX_MAX = 10 << 20   // byte, như dictMaxAudio của máy chủ
const FIX_WAIT = 20000     // ms: lưu khi AI chưa chỉnh xong thì chờ tối đa chừng này rồi lưu bản nháp
let fixOff = false         // máy chủ chưa cấu hình AI (503): không ghi âm kèm nữa

/* Khối "Cập nhật chăm sóc" của trang khách hàng dạng dashboard: tab lọc theo loại, ẩn / hiện log hệ thống,
   đếm tương tác + số ngày chưa liên hệ, ô ghi nhận nhanh, form đầy đủ (loại lấy theo nút Gọi điện / Ghi chú của ô nhanh) và dòng thời gian chăm sóc.
   Dữ liệu = lịch sử chăm sóc (/sales/leads/:id/activities) do KinhDoanh.jsx tải, ghi qua onAddInteraction. */

export const Ic = ({ d, size = 15 }) => (
  <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d={d} /></svg>
)
export const IC_EDIT = 'M17 3a2.85 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z'
export const IC_X = 'M18 6 6 18M6 6l12 12'
export const IC_PLUS = 'M12 5v14M5 12h14'
export const IC_CAL = 'M8 2v4M16 2v4M3 10h18M5 4h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2z'
export const pad2 = n => String(n).padStart(2, '0')
export const todayIso = () => { const d = new Date(); return d.getFullYear() + '-' + pad2(d.getMonth() + 1) + '-' + pad2(d.getDate()) }
export const fmtD = iso => (iso ? String(iso).slice(0, 10).split('-').reverse().join('/') : '')
export const fmtDM = iso => (iso ? String(iso).slice(0, 10).split('-').reverse().slice(0, 2).join('/') : '')
const utc = iso => { const [y, m, d] = String(iso).slice(0, 10).split('-').map(Number); return Date.UTC(y, (m || 1) - 1, d || 1) }
/* số ngày từ a tới b (b - a), theo lịch */
export const daysBetween = (a, b) => Math.round((utc(b) - utc(a)) / 86400000)
/* Mức "chưa tương tác" của ô đếm: số ngày từ lần liên hệ gần nhất xếp vào Dưới 1 / 3 / 5 / 7 / 10 / 14 ngày, từ 14 ngày trở lên là "Từ 14 ngày";
   màu: dưới 3 ngày xanh, dưới 7 ngày vàng, từ 7 ngày đỏ */
const GAP_MUC = [1, 3, 5, 7, 10, 14]
export const gapMucOf = gap => {
  const n = GAP_MUC.find(x => gap < x)
  return { nhan: n ? 'Dưới ' + n + ' ngày' : 'Từ 14 ngày', cls: gap < 3 ? 'ok' : gap < 7 ? 'mid' : 'warn' }
}
const THU = ['CN', 'Thứ 2', 'Thứ 3', 'Thứ 4', 'Thứ 5', 'Thứ 6', 'Thứ 7']
export const weekdayOf = iso => { const [y, m, d] = String(iso).slice(0, 10).split('-').map(Number); return THU[new Date(y, m - 1, d).getDay()] }
/* Người liên quan của khách hàng (khi khối cha chưa truyền people) */
export function peopleOf(lead, me, people) {
  if (Array.isArray(people) && people.length) return people
  const l = lead || {}
  return [...new Set([me, l.manager, l.creator, ...(l.assignees || []).map(x => x && x.name)].map(x => String(x || '').trim()).filter(Boolean))]
}
/* Log hệ thống: ghi chú tự sinh khi phân công / chuyển giai đoạn, hoặc người viết là "Hệ thống" */
export const isSystemEntry = x => !!x && (String(x.by || '').trim() === 'Hệ thống'
  || (x.type === 'note' && /^(Phân công|Chuyển giai đoạn)/.test(String(x.title || '').trim())))

const OTHER = ['meeting', 'site', 'zalo', 'email', 'quote']
const TABS = [['all', 'Tất cả'], ['call', 'Gọi điện'], ['note', 'Ghi chú'], ['other', 'Khác']]
const SYS_IC = 'M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z'
/* nội dung nhiều hơn 6 dòng (vd bản ghi Live): thu gọn, bấm Xem hết */
const isLong = t => String(t).split('\n').length > 6
const inTab = (x, tab, sub) => tab === 'all' || (tab === 'other' ? (sub ? x.type === sub : OTHER.indexOf(x.type) >= 0) : x.type === tab)

const IC_TRASH = 'M3 6h18M19 6l-.9 14a2 2 0 0 1-2 1.9H7.9a2 2 0 0 1-2-1.9L5 6M10 11v6M14 11v6M9 6V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2'

/* readOnly (N21: không có quyền Sửa): chỉ xem lịch sử, ẩn ô ghi nhận nhanh / form ghi nhận.
   onDeleteInteraction(x) (có quyền Xoá): nút thùng rác ở mỗi ghi nhận không phải log hệ thống; KinhDoanh.jsx hỏi lại rồi xoá */
export default function CdCare({ lead, me, interactions, onAddInteraction, onDeleteInteraction, readOnly }) {
  const all = useMemo(() => (Array.isArray(interactions) ? interactions.slice().sort(newestFirst) : []), [interactions])   // mới nhất trên cùng
  const [tab, setTab] = useState('all')
  const [sub, setSub] = useState('')            // tab Khác: lọc thêm 1 loại (meeting / site / zalo / email / quote)
  const [showSys, setShowSys] = useState(false)
  const [expand, setExpand] = useState(false)
  const [q, setQ] = useState('')
  const [qType, setQType] = useState('call')
  const [form, setForm] = useState(null)        // form đầy đủ đang mở (null = đóng)
  const [formErr, setFormErr] = useState({})    // lỗi bước tiếp theo / hạn chót hiển thị trong form
  const [open, setOpen] = useState({})          // nội dung dài (vd bản ghi Live) đang mở hết: {id: true}
  const pending = useRef(false)
  const leadId = lead ? lead.id : ''
  /* Ghi âm -> chữ (nút micro): câu nói xong được nối vào ô Nội dung trao đổi của form (đang mở) hoặc ô ghi nhận nhanh */
  const joinTxt = (a, b) => (a && a.trim() ? a.replace(/\s+$/, '') + ' ' + b : b)
  // nội dung mới nhất của form, giữ ngoài state: câu nói cuối về ngay trước lúc lưu (React chưa kịp vẽ lại) vẫn được lưu
  const contentRef = useRef('')
  const openRef = useRef(false)
  openRef.current = !!form
  const putContent = c => { contentRef.current = c; setForm(f => (f ? { ...f, content: c } : f)) }
  const dict = useDictation(text => {
    if (!openRef.current) return
    putContent(joinTxt(contentRef.current, text))
    if (ses.current) ses.current.parts.push(text)
  })
  /* Trình duyệt chỉ nhận giọng theo tiếng Việt nên từ tiếng Anh chen giữa câu bị viết sai ("con xép"): mỗi lượt bấm micro ghi âm
     song song, dừng thì gửi đoạn ghi âm + chữ của lượt đó cho AI (POST /sales/dictation) chỉnh chính tả, rồi thay đúng đoạn chữ
     đó trong ô nội dung (người dùng đã sửa tay đoạn đó thì giữ nguyên). AI lỗi / chưa cấu hình: giữ chữ của trình duyệt. */
  const rec = useAudioRecorder()
  const ses = useRef(null)          // lượt nghe đang chạy: {parts: câu đã nối vào ô nội dung, p: promise lúc kết thúc}
  const fixRef = useRef(null)       // promise chỉnh chính tả đang chạy
  const ctlRef = useRef(null)
  const [fixing, setFixing] = useState(false)
  const [fixErr, setFixErr] = useState('')
  const [saving, setSaving] = useState(false)
  const savingRef = useRef(false)
  const formRef = useRef(null)
  formRef.current = form
  const micStart = () => {
    setFixErr('')
    if (ses.current && ses.current.p) ses.current = null   // lượt trước đang kết thúc: bỏ phần chỉnh của lượt đó
    if (!ses.current && dict.supported) {
      ses.current = { parts: [], p: null }
      rec.discard()
      if (!fixOff && rec.supported) rec.start()
    }
    dict.start()
  }
  const micCancel = () => {
    ses.current = null
    rec.discard()
    if (ctlRef.current) ctlRef.current.abort()
    ctlRef.current = null; fixRef.current = null
    setFixing(false)
  }
  // kết thúc lượt nghe (bấm dừng, Enter, lưu, trình duyệt tự tắt micro): lấy câu đang nói dở, gửi AI chỉnh
  const finish = () => {
    const sx = ses.current
    if (!sx) return fixRef.current || Promise.resolve()
    if (sx.p) return sx.p
    dict.stop()
    sx.p = (async () => {
      const blob = await rec.stop()
      if (ses.current !== sx) return
      const p = dict.takePending()
      if (p && openRef.current) { putContent(joinTxt(contentRef.current, p)); sx.parts.push(p) }
      ses.current = null
      rec.discard()
      const draft = sx.parts.join(' ')
      if (!draft.trim() || !blob || !blob.size || blob.size > FIX_MAX || fixOff) return
      const ctl = new AbortController()
      ctlRef.current = ctl
      setFixing(true)
      try {
        const r = await fixDictation({ audio: blob, text: draft }, ctl.signal)
        const t = r && String(r.text || '').trim()
        const c = contentRef.current
        const at = c.lastIndexOf(draft)
        if (ctlRef.current === ctl && t && at >= 0 && openRef.current) putContent(c.slice(0, at) + t + c.slice(at + draft.length))
      } catch (e) {
        if (e && e.status === 503) fixOff = true
        else if (ctlRef.current === ctl && !ctl.signal.aborted) setFixErr('Chưa chỉnh được chính tả bằng AI (' + (e && e.message ? e.message : 'lỗi') + '), giữ nguyên chữ đã nhận.')
      } finally {
        if (ctlRef.current === ctl) { ctlRef.current = null; setFixing(false) }
      }
    })()
    fixRef.current = sx.p
    sx.p.finally(() => { if (fixRef.current === sx.p) fixRef.current = null })
    return sx.p
  }
  const micStop = () => { finish() }
  const micToggle = () => (dict.listening ? micStop() : micStart())
  // trình duyệt tự tắt micro (lỗi, khối khác giành micro): vẫn chỉnh phần đã nghe
  useEffect(() => { if (!dict.listening && ses.current && !ses.current.p) finish() }, [dict.listening]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => { setTab('all'); setSub(''); setExpand(false); setQ(''); setForm(null); setFormErr({}); dict.stop(); micCancel() }, [leadId]) // eslint-disable-line react-hooks/exhaustive-deps
  // đóng form thì tắt micro
  useEffect(() => { if (!form) { dict.stop(); micCancel(); setFormErr({}) } }, [!form]) // eslint-disable-line react-hooks/exhaustive-deps
  /* Bàn phím khi ghi âm, không cần chuột: Enter lần 1 dừng ghi âm, Enter lần 2 lưu tương tác.
     Shift + Enter vẫn xuống dòng; gõ phím khác sau khi dừng thì Enter trở lại như thường. */
  const [recDone, setRecDone] = useState(false)  // vừa dừng ghi âm bằng Enter: Enter tiếp theo sẽ lưu
  const keyRef = useRef(null)
  const formEl = useRef(null)
  useEffect(() => { if (dict.listening || !form) setRecDone(false) }, [dict.listening, form])
  useEffect(() => {
    if (!form) return undefined
    const k = e => {
      const s = keyRef.current
      if (!s || (!s.listening && !s.recDone)) return
      // chỉ nhận phím khi đang đứng trong form (hoặc chưa đứng ở ô nào); ô nhập khác trên trang giữ Enter như thường
      const t = e.target
      const inForm = formEl.current && t instanceof Node && formEl.current.contains(t)
      if (!inForm && t !== document.body && t !== document.documentElement) { if (s.recDone) setRecDone(false); return }
      if (e.key !== 'Enter') {
        if (s.recDone && !['Shift', 'Control', 'Alt', 'Meta', 'Tab', 'CapsLock'].includes(e.key)) setRecDone(false)
        return
      }
      if (e.shiftKey || e.ctrlKey || e.altKey || e.metaKey || e.isComposing || e.keyCode === 229) return
      if (document.querySelector('[role=dialog], [role=alertdialog]')) return
      // đang đứng ở nút khác nút micro (Hủy, Kết quả, Lưu): để nút tự chạy
      const btn = t instanceof Element ? t.closest('button') : null
      if (btn && !btn.classList.contains('cd-care-mic')) { if (s.recDone) setRecDone(false); return }
      e.preventDefault(); e.stopPropagation()
      if (e.repeat) return
      if (s.listening) { s.stop(); setRecDone(true) } else { setRecDone(false); s.save() }
    }
    window.addEventListener('keydown', k, true)
    return () => window.removeEventListener('keydown', k, true)
  }, [form])
  // lịch sử chăm sóc đổi sau khi ghi -> báo các khối khác (chấm điểm, AI) tải lại
  const sig = all.length + ':' + (all[0] ? all[0].id : '')
  useEffect(() => { if (pending.current) { pending.current = false; emitLeadChange(leadId, 'activities') } }, [sig, leadId])
  // Esc khi đang mở form: đóng form, không quay lại danh sách khách hàng
  useEffect(() => {
    if (!form) return undefined
    const k = e => {
      if (e.key !== 'Escape' || document.querySelector('[role=dialog], [role=alertdialog]')) return
      e.preventDefault(); e.stopPropagation(); setForm(null)
    }
    window.addEventListener('keydown', k, true)
    return () => window.removeEventListener('keydown', k, true)
  }, [form])
  if (!lead) return null

  const base = all.filter(x => showSys || !isSystemEntry(x))
  const real = all.filter(x => !isSystemEntry(x))
  const cnt = t => base.filter(x => inTab(x, t, '')).length
  const shown = base.filter(x => inTab(x, tab, sub))
  const list = expand ? shown : shown.slice(0, 2)
  const lastDate = real.reduce((m, x) => (x.date && String(x.date) > m ? String(x.date).slice(0, 10) : m), '')
  const today = todayIso()
  const gap = lastDate ? Math.max(0, daysBetween(lastDate, today)) : null
  const gapMuc = gap === null ? null : gapMucOf(gap)
  // undefined = lịch sử đang tải, null = tải lỗi (KinhDoanh.jsx): không hiện số 0 / "Chưa có" khi chưa đọc được
  const ready = Array.isArray(interactions)
  const subCounts = OTHER.map(k => [k, base.filter(x => x.type === k).length]).filter(x => x[1])

  const pickTab = t => { setTab(t); setSub(''); if (t === 'call' || t === 'note') setQType(t) }
  const submit = x => {
    pending.current = true
    const p = onAddInteraction({ ...x, id: 'i' + Date.now(), by: me || '' })
    return p && typeof p.then === 'function' ? p : Promise.resolve(true)
  }
  /* Ghi nhanh (H1/N62): mở form đầy đủ đã điền sẵn nội dung để chọn Bước tiếp theo + Hạn chót bắt buộc rồi mới lưu. */
  const quick = () => {
    const t = q.trim()
    if (!t) return
    const first = t.split('\n')[0].trim()
    const title = first.length > 60 ? first.slice(0, 57).trimEnd() + '…' : first
    const content = t === title ? '' : t
    contentRef.current = content
    openRef.current = true
    setFormErr({})
    setForm({ type: qType, date: today, title, content, outcome: '', next: defaultNextDue() })
    setQ('')
  }
  const openForm = () => {
    contentRef.current = q.trim()
    openRef.current = true
    setFormErr({})
    setForm({ type: qType, date: today, title: '', content: contentRef.current, outcome: 'good', next: defaultNextDue() })
  }
  const saveForm = async () => {
    if (!form || savingRef.current) return
    if (!form.title.trim() && !form.content.trim()) return
    const required = nextStepRequired(lead && lead.stage)
    const preErr = validateNextStep(form.next, required)
    if (preErr.step || preErr.due) { setFormErr(preErr); return }
    // đang ghi âm / vừa dừng: chờ AI chỉnh chính tả xong (tối đa FIX_WAIT) rồi mới lưu; không ghi âm kèm thì lấy luôn câu đang nói dở
    const wait = ses.current || fixRef.current
    if (wait) {
      savingRef.current = true
      setSaving(true)
      await Promise.race([finish(), new Promise(r => setTimeout(r, FIX_WAIT))])
      savingRef.current = false
      setSaving(false)
      if (!openRef.current) return
    } else {
      dict.stop()
      const p = dict.takePending()
      if (p) contentRef.current = joinTxt(contentRef.current, p)
    }
    micCancel()
    const f = formRef.current
    const content = contentRef.current.trim()
    if (!f || (!f.title.trim() && !content)) return
    const errs = validateNextStep(f.next, required)
    if (errs.step || errs.due) { setFormErr(errs); return }
    const payload = toNextStepPayload(f.next, required)
    const { next: _next, ...rest } = f
    const ok = await submit({ ...rest, ...payload, title: f.title.trim() || INTERACTION_TYPES[f.type].label, content })
    if (ok === false) return
    setForm(null); setQ(''); setFormErr({})
  }
  keyRef.current = { listening: dict.listening, recDone, stop: micStop, save: saveForm }

  return (
    <section className="cd-cc cd-care" aria-label="Cập nhật chăm sóc">
      <div className="cd-cc-h">
        <h3 className="cd-cc-t">Cập nhật chăm sóc</h3>
        <div className="cd-cseg" role="tablist" aria-label="Lọc theo loại tương tác">
          {TABS.filter(([k]) => k !== 'other' || cnt('other') || tab === 'other').map(([k, lab]) => (
            <button key={k} type="button" role="tab" aria-selected={tab === k} className={tab === k ? 'on' : ''} onClick={() => pickTab(k)}>{lab}{ready ? ' (' + cnt(k) + ')' : ''}</button>
          ))}
        </div>
        <label className="cd-care-sys"><input type="checkbox" checked={showSys} onChange={e => setShowSys(e.target.checked)} />Log hệ thống</label>
      </div>
      {tab === 'other' && subCounts.length > 0 && (
        <div className="cd-care-sub">
          <button type="button" className={!sub ? 'on' : ''} onClick={() => setSub('')}>Tất cả loại khác</button>
          {subCounts.map(([k, n]) => (
            <button key={k} type="button" className={sub === k ? 'on' : ''} style={{ '--c': INTERACTION_TYPES[k].color }} onClick={() => setSub(k)}>
              <Ic d={INTERACTION_TYPES[k].icon} size={12} />{INTERACTION_TYPES[k].label} ({n})
            </button>
          ))}
        </div>
      )}

      <div className="cd-care-stats">
        <div className={ready ? undefined : 'wait'}><b>{ready ? real.length : '-'}</b><span>tương tác</span></div>
        {!ready ? (
          <div className="wait"><b>{interactions === null ? 'Không tải được' : 'Đang tải...'}</b><span>liên hệ gần nhất</span></div>
        ) : gap === null ? (
          <div className="warn"><b>Chưa có</b><span>chưa liên hệ lần nào</span></div>
        ) : (
          <div className={gapMuc.cls} title={'Liên hệ gần nhất: ' + fmtD(lastDate) + (gap > 0 ? ' (' + gap + ' ngày trước)' : ' (hôm nay)')}>
            <b>{gapMuc.nhan}</b><span>{gap > 0 ? 'chưa tương tác · từ ' + fmtDM(lastDate) : 'liên hệ gần nhất · hôm nay'}</span>
          </div>
        )}
      </div>

      {!form && !readOnly && (
        <div className="cd-care-quick">
          <span className="cd-care-qt" role="group" aria-label="Loại ghi nhận nhanh">
            {['call', 'note'].map(k => (
              <button key={k} type="button" className={qType === k ? 'on' : ''} title={INTERACTION_TYPES[k].label} aria-pressed={qType === k} onClick={() => setQType(k)}>
                <Ic d={INTERACTION_TYPES[k].icon} size={14} />
              </button>
            ))}
          </span>
          <input value={q} placeholder="Báo cáo" aria-label="Báo cáo tương tác mới" title="Báo cáo tương tác mới"
            onChange={e => setQ(e.target.value)} onKeyDown={e => { if (e.key === 'Enter' && !e.nativeEvent.isComposing) { e.preventDefault(); quick() } }} />
          <button type="button" className="cd-care-mic" disabled={!dict.supported}
            title={dict.supported ? 'Ghi âm: bấm rồi nói, lời nói chuyển thành chữ trong ô Nội dung trao đổi' : 'Trình duyệt này chưa hỗ trợ ghi âm thành chữ (dùng Chrome / Edge)'}
            aria-label="Ghi âm thành chữ" onClick={() => { openForm(); micStart() }}>
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect x="9" y="2" width="6" height="12" rx="3" /><path d="M5 10a7 7 0 0 0 14 0" /><path d="M12 17v4" /></svg>
          </button>
          <button type="button" className="cd-care-more" onClick={openForm} title="Mở form đầy đủ: ngày, kết quả, hẹn chăm sóc tiếp">Chi tiết</button>
          <button type="button" className="cd-cbtn-or" disabled={!q.trim()} onClick={quick}>+ Ghi nhận</button>
        </div>
      )}

      {form && !readOnly && (
        <div className="cd-care-form" data-cd-busy="1" ref={formEl}>
          <b className="cd-care-form-t">Ghi nhận tương tác mới</b>
          <div className="cd-care-types" role="group" aria-label="Loại hoạt động">
            {Object.entries(INTERACTION_TYPES).map(([k, t]) => (
              <button key={k} type="button" className={form.type === k ? 'on' : ''} style={{ '--c': t.color }} aria-pressed={form.type === k}
                title={'Loại: ' + t.label} onClick={() => setForm(f => (f ? { ...f, type: k } : f))}>
                <Ic d={t.icon} size={13} />{t.label}
              </button>
            ))}
          </div>
          <div className="cd-care-grid">
            <label><span>Ngày</span><input type="date" value={form.date} onChange={e => setForm({ ...form, date: e.target.value })} /></label>
            <label><span>Tiêu đề</span><input autoFocus value={form.title} placeholder={INTERACTION_TYPES[form.type].label} onChange={e => setForm({ ...form, title: e.target.value })} /></label>
            <div className="full cd-care-dict">
              <span className="cd-care-dict-h">
                <label htmlFor={'cd-care-content-' + leadId}>Nội dung trao đổi</label>
                <button type="button" className={'cd-care-mic' + (dict.listening ? ' on' : '')} disabled={!dict.supported} aria-pressed={dict.listening}
                  title={!dict.supported ? 'Trình duyệt này chưa hỗ trợ ghi âm thành chữ (dùng Chrome / Edge)' : dict.listening ? 'Đang nghe - nhấn Enter hoặc bấm để dừng' : 'Ghi âm: bấm rồi nói, lời nói chuyển thành chữ'}
                  onClick={micToggle}>
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect x="9" y="2" width="6" height="12" rx="3" /><path d="M5 10a7 7 0 0 0 14 0" /><path d="M12 17v4" /></svg>
                  {dict.listening ? 'Đang nghe… Enter để dừng' : 'Ghi âm'}
                </button>
              </span>
              <textarea id={'cd-care-content-' + leadId} rows={3} value={form.content} placeholder="Khách hỏi gì, đã tư vấn gì, phản hồi của khách… (hoặc bấm Ghi âm rồi nói)" onChange={e => { contentRef.current = e.target.value; setForm({ ...form, content: e.target.value }) }} />
              {dict.listening && dict.interim ? <em className="cd-care-interim">{dict.interim}</em> : null}
              {recDone && !dict.listening && (form.title.trim() || form.content.trim()) ? <em className="cd-care-interim">Đã dừng ghi âm. Nhấn Enter lần nữa để lưu tương tác.</em> : null}
              {fixing && !dict.listening ? <em className="cd-care-interim">AI đang chỉnh chính tả đoạn vừa đọc…</em> : null}
              {dict.error ? <em className="cd-care-dict-err" role="alert">{dict.error}</em> : null}
              {fixErr && !dict.error ? <em className="cd-care-dict-err" role="alert">{fixErr}</em> : null}
            </div>
            <div className="full"><span>Kết quả</span>
              <div className="cd-care-outs">{Object.entries(OUTCOMES).map(([k, [lab, c]]) => (
                <button key={k} type="button" className={form.outcome === k ? 'on' : ''} style={{ '--c': c }} onClick={() => setForm({ ...form, outcome: form.outcome === k ? '' : k })}>{lab}</button>
              ))}</div>
            </div>
            <div className="full cd-care-next">
              <NextStepFields value={form.next} required={nextStepRequired(lead && lead.stage)} errors={formErr} idPrefix="cd-care-ns"
                onChange={next => { setForm(f => (f ? { ...f, next } : f)); if (formErr.step || formErr.due) setFormErr({}) }} />
            </div>
          </div>
          <div className="cd-care-foot">
            <button type="button" className="cd-cbtn" onClick={() => setForm(null)}>Hủy</button>
            <button type="button" className="cd-cbtn-or" disabled={saving || (!form.title.trim() && !form.content.trim())} onClick={saveForm}>{saving ? 'Đang chỉnh chính tả…' : 'Lưu tương tác'}</button>
          </div>
        </div>
      )}

      {!ready ? (
        <div className="cd-care-empty">
          <span>{interactions === null ? 'Không tải được lịch sử chăm sóc. Mở lại khách hàng để thử lại.' : 'Đang tải lịch sử chăm sóc...'}</span>
        </div>
      ) : shown.length === 0 ? (
        <div className="cd-care-empty">
          <b>Chưa có tương tác nào{tab !== 'all' ? ' thuộc loại này' : ''}</b>
          <span>Ghi lại cuộc gọi, tin nhắn, buổi gặp… để cả nhóm theo dõi quá trình chăm sóc khách hàng.</span>
          {!form && !readOnly && <button type="button" className="cd-cbtn-or" onClick={openForm}><Ic d={IC_PLUS} size={13} />Ghi nhận tương tác đầu tiên</button>}
        </div>
      ) : (
        <ol className="cd-tl">
          {list.map(x => {
            const sys = isSystemEntry(x)
            const t = INTERACTION_TYPES[x.type] || INTERACTION_TYPES.note
            const o = OUTCOMES[x.outcome]
            const nextStep = x.nextStep || x.nextNote || ''
            const dueIso = x.nextDueAt || (x.next ? String(x.next).slice(0, 10) + 'T09:00:00+07:00' : '')
            const due = dueIso ? dueParts(dueIso) : null
            return (
              <li key={x.id} className={'cd-tl-i' + (sys ? ' sys' : '')} style={{ '--c': sys ? '#98A2B3' : t.color }}>
                <div className="cd-tl-rail"><span className="cd-tl-ic" title={sys ? 'Log hệ thống' : t.label}><Ic d={sys ? SYS_IC : t.icon} size={14} /></span><i /></div>
                <div className="cd-tl-b">
                  <div className="cd-tl-top">
                    <b>{x.title}</b>
                    {!sys && <span className="cd-tl-type">{t.label}</span>}
                    {!sys && onDeleteInteraction && (
                      <button type="button" className="cd-tl-del" title={'Xoá ghi nhận ' + (x.title || '')} aria-label={'Xoá ghi nhận ' + (x.title || '')}
                        onClick={() => onDeleteInteraction(x)}><Ic d={IC_TRASH} size={14} /></button>
                    )}
                  </div>
                  <div className="cd-tl-meta">
                    {o && <em className="cd-tl-out" style={{ '--o': o[1] }}>{o[0]}</em>}
                    <span className="cd-tl-date">{fmtD(x.date)}</span>
                  </div>
                  {x.content && <p className={isLong(x.content) && !open[x.id] ? 'clip' : undefined}>{x.content}</p>}
                  {x.content && isLong(x.content) && (
                    <button type="button" className="cd-tl-more" onClick={() => setOpen(m => ({ ...m, [x.id]: !m[x.id] }))}>{open[x.id] ? 'Thu gọn' : 'Xem hết'}</button>
                  )}
                  <div className="cd-tl-by">
                    {x.by}
                    {(nextStep || due) && (
                      <span className="cd-tl-next" title={due ? 'Hạn ' + due.label : undefined}>
                        {x.by ? ' · ' : ''}Bước tiếp theo: {nextStep || '—'}{due ? ' · Hạn ' + due.dateShort + ' ' + due.time : ''}
                      </span>
                    )}
                  </div>
                </div>
              </li>
            )
          })}
        </ol>
      )}
      {shown.length > 2 && (
        <button type="button" className="cd-cbtn cd-care-tog" aria-expanded={expand} onClick={() => setExpand(v => !v)}>
          {expand ? 'Thu gọn' : 'Mở rộng (+' + (shown.length - 2) + ')'}
        </button>
      )}
    </section>
  )
}
