import { useEffect, useRef, useState } from 'react'
import { liveSuggest, listLiveSuggestions, emitLeadChange, useLeadChange } from '../../customerApi'
import { setCoach, clearCoach, useLiveCoach } from './liveCoachStore'

/* "AI gợi ý trực tiếp" khi Live: trong lúc nói chuyện, gửi đoạn hội thoại gần nhất cho máy chủ
   (POST /sales/leads/:id/live-suggest; model nhanh, nhận dần từng câu: câu đầu < 1 giây; đọc kèm dữ liệu khách + kiến thức bán hàng)
   để gợi ý cho nhân viên: trả lời câu khách vừa hỏi, câu nên hỏi tiếp, thông tin còn thiếu. Máy chủ lưu từng lượt gợi ý (tắt Live không mất).
   - CdLiveCoach (trong khối Live, cột phụ): chỉ gọi máy chủ, không vẽ gì; không rõ ai nói nên gửi who "?".
   - LiveCoachCards (cột chính, ngay trên Chỉ số đánh giá): các ô gợi ý to để nhân viên đọc và nói theo.
   Hai phần nói chuyện qua liveCoachStore. Mục tiêu: nói xong là có câu gợi ý đầu tiên ngay (~1 giây), và CHỈ đổi gợi ý khi đã nói xong: chữ ngừng đổi
   QUIET_MS (kể cả chữ đang nhận dạng dở, không chờ trình duyệt chốt câu) thì gửi; chưa có câu nào mà có người nói tiếp thì huỷ lượt đó
   (gợi ý đang hiện giữ nguyên), đợi nói xong gửi lại; đã hiện câu đầu thì để AI viết nốt lượt đó. Trình duyệt chốt câu (chữ gần như không đổi) không tính là nói tiếp.
   Bấm Gợi ý ngay thì không bị huỷ. Không tách được giọng nhân viên / khách lúc nói nên áp dụng cho cả hai. */

const AUTO_KEY = 'kd-live-coach-auto'
const QUIET_MS = 280
const GAP_MS = 400     // khoảng cách tối thiểu giữa 2 lần gửi
const FIX_CHARS = 12    // trình duyệt chốt câu sửa lệch không quá chừng này ký tự: vẫn là câu cũ
const HIST_MAX = 20     // số lượt gợi ý cũ giữ lại bên dưới
const MIN_INTERIM = 6    // chữ đang nhận dạng ngắn hơn thì chưa gửi
const readAuto = () => { try { return localStorage.getItem(AUTO_KEY) !== '0' } catch { return true } }
const hms = iso => { const d = new Date(iso); return isNaN(d) ? '' : [d.getHours(), d.getMinutes(), d.getSeconds()].map(n => String(n).padStart(2, '0')).join(':') }
/* Dấu nhận biết nội dung: chỉ theo chữ, để lúc trình duyệt chốt câu (chữ không đổi) không gửi lại */
const sigOf = ls => ls.map(x => x.t).join(' ').toLowerCase().replace(/[\s.,!?…]+/g, ' ').trim()

/* Cuộn tới ô gợi ý (bấm Live / Đang Live) */
export function scrollToCoach() {
  const el = document.querySelector('.cd2 .cd-ai-live-w')
  if (el && el.scrollIntoView) el.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

export default function CdLiveCoach({ leadId, lines: saved, elapsed, interim }) {
  const mid = String(interim || '').trim()
  const lines = mid && (saved.length || mid.length >= MIN_INTERIM) ? [...saved, { t: mid, at: elapsed }] : saved
  const [auto, setAuto] = useState(readAuto)
  const [res, setRes] = useState(null)
  const [old, setOld] = useState([])   // các lượt gợi ý trước, mới nhất đứng đầu
  const resRef = useRef(null)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const [ms, setMs] = useState(0)   // lần gợi ý gần nhất mất bao lâu
  const seq = useRef(0)
  const ctl = useRef(null)
  const lastAt = useRef(0)          // lúc gửi yêu cầu gần nhất
  const sentSig = useRef('')        // hội thoại đã gửi (không gửi lại khi chưa có gì mới)
  const shown = useRef(false)       // lượt đang chờ đã hiện câu đầu
  const manual = useRef(false)      // lượt đang chờ do bấm Gợi ý ngay (không huỷ khi có người nói)
  const lastSig = useRef('')        // nội dung lần trước
  const prevMid = useRef('')        // chữ đang nhận dạng lần trước
  const endAt = useRef(0)           // lúc chữ đổi gần nhất (người nói còn nói)
  const [speaking, setSpeaking] = useState(false)   // đang có người nói, đợi nói xong
  const elapsedRef = useRef(elapsed)
  elapsedRef.current = elapsed
  const linesRef = useRef(lines)
  linesRef.current = lines
  const autoRef = useRef(auto)
  autoRef.current = auto

  const ask = byHand => {
    const ls = linesRef.current
    if (!ls.length) return
    if (ctl.current) ctl.current.abort()
    const c = new AbortController()
    ctl.current = c
    const n = ++seq.current
    lastAt.current = Date.now()
    sentSig.current = sigOf(ls)
    manual.current = byHand === true
    shown.current = false
    let retry = false
    setBusy(true); setErr(''); setSpeaking(false)
    // hiện kết quả: lần đầu của lượt thì đẩy lượt trước xuống danh sách cũ
    const show = r => {
      if (!shown.current) {
        shown.current = true
        const prev = resRef.current
        if (prev) setOld(o => [prev, ...o].slice(0, HIST_MAX))
        setMs(Date.now() - lastAt.current)
      }
      resRef.current = r
      setRes(r)
    }
    liveSuggest(leadId, ls.slice(-60).map(({ t, at }) => ({ who: '?', t, at })), elapsedRef.current, c.signal,
      p => { if (n === seq.current) show({ ...p, at: new Date().toISOString(), writing: true }) })
      .then(r => { if (n !== seq.current) return
        show(r)
      })
      .catch(e => {
        if (n !== seq.current || (e && e.name === 'QsAbortError')) return
        if (e && e.status === 429) { retry = true; return }
        setErr((e && e.message) || 'Không lấy được gợi ý')
      })
      .finally(() => {
        if (n !== seq.current) return
        if (resRef.current && resRef.current.writing) { resRef.current = { ...resRef.current, writing: false }; setRes(resRef.current) }   // đứt giữa chừng: giữ các câu đã có
        setBusy(false); ctl.current = null; manual.current = false
        // máy chủ báo quá nhanh, hoặc có câu mới trong lúc chờ lượt bấm tay: gửi lại khi đã nói xong
        if (autoRef.current && (retry || sigOf(linesRef.current) !== sentSig.current)) later(n)
      })
  }
  const askRef = useRef(ask)
  askRef.current = ask
  const due = () => Math.max(0, endAt.current + QUIET_MS - Date.now(), lastAt.current + GAP_MS - Date.now())
  const later = n => setTimeout(() => {
    if (n !== seq.current || ctl.current) return
    if (due() > 0) later(n)
    else askRef.current()
  }, Math.max(50, due()))

  // tự gợi ý: chữ ngừng đổi QUIET_MS mới gửi; đang chờ AI mà có người nói tiếp -> huỷ lượt đó, đợi nói xong
  const s = sigOf(lines)
  useEffect(() => {
    const before = lastSig.current
    lastSig.current = s
    const closed = !mid && !!prevMid.current && Math.abs(s.length - before.length) <= FIX_CHARS   // trình duyệt chốt câu
    prevMid.current = mid
    if (!closed) endAt.current = Date.now()
    if (closed && sentSig.current === before) { sentSig.current = s; return undefined }   // câu này đã gửi rồi
    if (!auto || !lines.length || s === sentSig.current) { setSpeaking(false); return undefined }
    if (ctl.current) {
      if (manual.current || shown.current) return undefined
      ctl.current.abort(); ctl.current = null; seq.current++
      setBusy(false)
    }
    setSpeaking(true)
    const t = setTimeout(() => { if (!ctl.current) askRef.current() }, due())
    return () => clearTimeout(t)
  }, [auto, s]) // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => { prevMid.current = mid }, [mid])

  const toggleAuto = () => setAuto(v => { const n = !v; try { localStorage.setItem(AUTO_KEY, n ? '1' : '0') } catch { /* bỏ qua */ } return n })
  // đưa trạng thái lên store cho phần Gợi ý của khối AI
  useEffect(() => {
    setCoach(leadId, { res, old, ms, busy, speaking, err, auto, canAsk: lines.length > 0, ask: () => askRef.current(true), toggleAuto })
  }, [leadId, res, old, ms, busy, speaking, err, auto, lines.length > 0]) // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => () => { seq.current++; if (ctl.current) ctl.current.abort(); clearCoach(leadId); emitLeadChange(leadId, 'coach') }, [leadId])

  return null
}

const cardsOf = r => [
  ...(r.answers || []).map(x => ({ kind: 'ans', title: x.q ? 'Khách hỏi: ' + x.q : '', body: x.a })),
  ...(r.ask || []).map(q => ({ kind: 'ask', title: '', body: q })),
].slice(0, 3)
const BLANK = { kind: 'wait', title: '', body: '' }
const Cards = ({ r, cls }) => (
  <div className={'cd-ai-ideas cd-ai-live-cards' + (cls || '')}>
    {(r.writing ? [...cardsOf(r), BLANK, BLANK].slice(0, 3) : cardsOf(r)).map((x, i) => (
      <div key={i} className={'cd-ai-idea cd-ai-live-card ' + x.kind}>
        <span className="cd-ai-live-k">{x.kind === 'wait' ? '…' : x.kind === 'ans' ? 'Trả lời khách' : 'Câu nên hỏi'}</span>
        {x.title && <span className="cd-ai-idea-d">{x.title}</span>}
        <span className="cd-ai-idea-t">{x.body}</span>
      </div>
    ))}
  </div>
)

/* Giờ của 1 lượt cũ: khác hôm nay thì kèm ngày */
const whenOf = iso => {
  const d = new Date(iso)
  if (isNaN(d)) return ''
  const p = x => String(x).padStart(2, '0')
  return (d.toDateString() === new Date().toDateString() ? '' : p(d.getDate()) + '/' + p(d.getMonth() + 1) + ' ') + hms(iso)
}

/* Ô gợi ý ngay trên Chỉ số đánh giá. Đang Live: lượt mới nhất trên cùng, luôn đủ 3 ô (trả lời khách trước, rồi câu nên hỏi; máy chủ
   bù cho đủ), các lượt cũ đẩy xuống dưới (mờ hơn, cuộn bên trong để không đẩy trang dài mãi), gồm cả các lượt đã lưu của lần Live trước.
   Không Live: hiện các lượt đã lưu (thu gọn được); chưa có lượt nào thì ẩn. */
export function LiveCoachCards({ leadId, live }) {
  const c = useLiveCoach(leadId)
  const listRef = useRef(null)
  const [saved, setSaved] = useState([])
  const [shut, setShut] = useState(false)
  const load = () => listLiveSuggestions(leadId).then(setSaved, () => { /* lỗi tải: giữ danh sách đang có */ })
  useEffect(() => { setSaved([]); load() }, [leadId]) // eslint-disable-line react-hooks/exhaustive-deps
  useLeadChange(leadId, ['coach'], load)
  const r = live && c ? c.res : null
  const session = live && c ? c.old || [] : []
  const ids = new Set([r, ...session].filter(x => x && x.id != null).map(x => String(x.id)))
  const old = [...session, ...saved.filter(x => !ids.has(String(x.id)))]
  const top = session.length
  useEffect(() => { if (listRef.current) listRef.current.scrollTop = 0 }, [top])
  if (!live && !old.length) return null
  return (
    <div className={'cd-ai cd-ai-live-w' + (live ? '' : ' saved')} aria-live={live ? 'polite' : 'off'}>
      <div className="cd-ai-ideas-h">
        <span className="cd-ai-cap cd-ai-live-cap">{live && <i aria-hidden="true" />}{live ? 'Gợi ý trực tiếp khi Live' + (r && r.stage ? ' · ' + r.stage : '') : 'Gợi ý khi Live đã lưu (' + old.length + ')'}</span>
        {live ? (
          <span className="cd-ai-live-act">
            <span className="cd-ai-live-at">{!c ? '' : c.speaking ? 'Đang nghe…' : c.busy ? 'AI đang nghĩ…' : r ? 'Cập nhật ' + hms(r.at) + (c.ms ? ' (' + (c.ms / 1000).toFixed(1).replace('.', ',') + ' giây)' : '') : ''}</span>
            <label className="cd-live-coach-auto"><input type="checkbox" checked={!!(c && c.auto)} onChange={() => c && c.toggleAuto && c.toggleAuto()} />Tự gợi ý</label>
            <button type="button" className="cd-ai-btn sm" disabled={!c || c.busy || !c.canAsk} onClick={() => c && c.ask && c.ask()}>{c && c.busy ? 'Đang nghĩ…' : 'Gợi ý ngay'}</button>
          </span>
        ) : <button type="button" className="cd-link-btn" aria-expanded={!shut} onClick={() => setShut(v => !v)}>{shut ? 'Mở' : 'Thu gọn'}</button>}
      </div>
      {live && c && c.err && <span className="cd-ai-errtext">{c.err}</span>}
      {r && r.insight && <div className="cd-ai-live-ins">{r.insight}</div>}
      {live && (r ? <Cards r={r} cls={' new' + (c.busy && !r.writing ? ' busy' : '')} />
        : <span className="cd-ai-none">{c && c.busy ? 'AI đang nghĩ…' : 'Nói xong, AI gợi ý ở đây.'}</span>)}
      {r && r.missing && r.missing.length > 0 && (
        <div className="cd-live-coach-miss"><b>Còn thiếu:</b>{r.missing.map((x, i) => <span key={i}>{x}</span>)}</div>
      )}
      {old.length > 0 && (live || !shut) && (
        <div className="cd-ai-live-old" ref={listRef} aria-live="off" aria-label="Gợi ý trước đó">
          {old.map((o, i) => (
            <div key={o.id != null ? 'i' + o.id : (o.at || '') + '-' + (old.length - i)} className="cd-ai-live-oldi">
              <span className="cd-ai-live-oldt">{whenOf(o.at)}{o.stage ? ' · ' + o.stage : ''}</span>
              <Cards r={o} />
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
