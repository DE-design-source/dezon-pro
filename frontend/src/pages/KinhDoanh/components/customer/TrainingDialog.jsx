import { forwardRef, useEffect, useImperativeHandle, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { getTrainingOptions, startTraining } from '../../customerApi'
import Icon from '../../../../components/ui/Icon'
import useVoiceTraining from './useVoiceTraining'
import TrainingReview from './TrainingReview'
import { TrainingTalk, TrainingPicker, IcHeadset, DEF_SEL, DEF_LABEL, nvSpoke } from './TrainingTalk'
import './training.css'

/* Hộp "Huấn luyện tư vấn": AI đóng vai khách (theo dữ liệu khách), nhân viên luyện nói; xong AI chấm điểm. Không lưu gì.
   Bấm nút là vào vai và nói chuyện NGAY: CdAi gọi ref.open(nút) ngay trong cú bấm (xin micro phải nằm trong thao tác người dùng).
   Đặt ở CustomerDashboard, không đặt trong CdAi: CdAi dựng lại cả khối khi tải lại phân tích, buổi đang nói sẽ bị cắt.
   Dựng vào .kd-page vì .cd là container query (position:fixed bên trong bị lệch) mà vẫn cần biến màu của trang.
   Esc / bấm nền / X lúc đang luyện hoặc chưa chấm xong phải hỏi lại. */

const DEF_MAX = 540        // máy chủ trả maxSec thật khi mở phiên
const FAST_MS = 2200       // máy chủ báo bấm quá nhanh: chờ rồi tự gọi lại 1 lần
const isFast = e => !!e && e.status === 429 && /quá nhanh/i.test(e.message || '')   // 429 khác (hết lượt trong ngày) hiện thẳng
const wait = ms => new Promise(r => setTimeout(r, ms))
const FOCUSABLE = 'button:not(:disabled), input:not(:disabled), summary, [tabindex="0"]'

const TrainingDialog = forwardRef(function TrainingDialog({ lead }, ref) {
  const voice = useVoiceTraining()
  const [phase, setPhase] = useState('')         // '' đóng | 'talk' | 'review'
  const [host, setHost] = useState(null)
  const [sel, setSel] = useState(DEF_SEL)        // {scenario, voice} của phiên này
  const [label, setLabel] = useState(DEF_LABEL)
  const [maxSec, setMaxSec] = useState(DEF_MAX)
  const [opening, setOpening] = useState(false)
  const [err, setErr] = useState('')             // không mở được phiên / chưa nói câu nào
  const [draft, setDraft] = useState(null)       // đang mở danh sách "Đổi tình huống"
  const [opts, setOpts] = useState({ data: null, err: '', busy: false })
  const [ask, setAsk] = useState('')             // '' | 'close' | 'switch' | 'restart'
  const [ending, setEnding] = useState(false)    // đã bấm kết thúc, chờ câu cuối
  const [done, setDone] = useState([])           // hội thoại đã chốt, đưa sang chấm
  const [pending, setPending] = useState(false)  // đang chấm hoặc chấm lỗi
  const boxRef = useRef(null)
  const seq = useRef(0)      // tăng khi đóng / mở phiên khác: kết quả về trễ bị bỏ
  const endingRef = useRef(false)
  const startAc = useRef(null)
  const optAc = useRef(null)
  const downOnBg = useRef(false)
  const customer = String((lead && lead.name) || '').trim() || 'Khách hàng'
  const spoke = nvSpoke(voice.lines)
  const closing = ending || voice.status === 'ending'
  const talking = phase === 'talk' && !err && !opening && (voice.status === 'live' || closing || voice.lines.length > 0)
  const guard = talking || (phase === 'review' && pending)

  function drop() {
    seq.current++
    endingRef.current = false
    if (startAc.current) startAc.current.abort()
  }
  useEffect(() => () => {
    drop()
    if (optAc.current) optAc.current.abort()
  }, [])

  /* Mở phiên mới: PHẢI gọi thẳng trong cú bấm (voice.prepare() xin micro + mở loa trước mọi await) */
  async function begin(next, nextLabel) {
    drop()
    const my = seq.current
    voice.reset()
    const mic = voice.prepare()
    const ac = new AbortController()
    startAc.current = ac
    setSel(next); setLabel(nextLabel); setPhase('talk')
    setOpening(true); setEnding(false); setErr(''); setDraft(null); setAsk(''); setPending(false)
    try {
      await mic
      if (seq.current !== my) return
      const call = () => startTraining(lead.id, next, ac.signal)
      const s = await call().catch(async e => {
        if (!isFast(e)) throw e
        await wait(FAST_MS)
        if (seq.current === my) return call()
        return null
      })
      if (seq.current !== my) return
      if (!s || !s.token) throw new Error('Máy chủ chưa trả phiên luyện, bấm Thử lại')
      if (s.scenario && s.scenario.label) setLabel(s.scenario.label)
      setMaxSec(Number(s.maxSec) || DEF_MAX)
      setOpening(false)
      voice.start(s)
    } catch (e) {
      if (seq.current !== my) return
      voice.reset()
      setOpening(false)
      setErr((e && e.message) || 'Không bắt đầu được buổi luyện')
    }
  }
  const restart = () => begin(sel, label)
  // còn lời thoại / chưa chấm xong mà bắt đầu lại thì hỏi; chưa nói câu nào thì không có gì để mất
  const losing = phase === 'review' ? pending : voice.lines.length > 0 && !(err && !spoke)
  function tryRestart() { if (losing) setAsk('restart'); else restart() }
  useImperativeHandle(ref, () => ({
    open(el) {
      const h = el.closest('.kd-page')
      if (!h || phase) return
      setHost(h)
      begin(DEF_SEL, DEF_LABEL)
    },
  }))

  /* stop() chờ nốt câu cuối (status 'ending') rồi trả hội thoại đã chốt */
  const linesRef = useRef(voice.lines)
  linesRef.current = voice.lines
  async function finish() {
    if (endingRef.current) return
    endingRef.current = true
    const my = seq.current
    setAsk(''); setDraft(null); setEnding(true)
    const r = await Promise.resolve(voice.stop()).catch(() => null)
    if (seq.current !== my) return
    endingRef.current = false
    const lines = Array.isArray(r) ? r : linesRef.current
    setEnding(false); setAsk(''); setDraft(null)
    if (!nvSpoke(lines)) {
      setErr('Bạn chưa nói câu nào nên chưa chấm được. Kiểm tra micro rồi thử lại.')
      return
    }
    setDone(lines); setPending(true); setPhase('review')
  }
  const finishRef = useRef(finish)
  finishRef.current = finish
  useEffect(() => {   // hết giờ: tự sang chấm điểm
    if (phase === 'talk' && !opening && !err && voice.status === 'ended') finishRef.current()
  }, [phase, opening, err, voice.status])

  function leave() {
    drop()
    voice.reset()
    setAsk(''); setDraft(null); setErr(''); setOpening(false); setEnding(false); setPending(false); setPhase('')
  }
  function tryClose() { if (guard) setAsk('close'); else leave() }
  useEffect(() => { if (!guard) setAsk('') }, [guard])
  useEffect(() => {
    if (!guard) return undefined
    const h = e => { e.preventDefault(); e.returnValue = '' }
    window.addEventListener('beforeunload', h)
    return () => window.removeEventListener('beforeunload', h)
  }, [guard])

  /* ---- Đổi tình huống: danh sách chỉ nạp khi mở, lỗi nạp không ảnh hưởng buổi đang luyện ---- */
  function loadOpts() {
    if (optAc.current) optAc.current.abort()
    const ac = new AbortController()
    optAc.current = ac
    setOpts({ data: null, err: '', busy: true })
    getTrainingOptions(ac.signal).then(
      r => { if (!ac.signal.aborted) setOpts({ data: r || {}, err: '', busy: false }) },
      e => { if (!ac.signal.aborted) setOpts({ data: null, err: (e && e.message) || 'Không tải được danh sách tình huống', busy: false }) },
    )
  }
  function openPick() {
    setDraft(sel)
    if (!opts.data && !opts.busy) loadOpts()
  }
  function applyPick(force) {
    if (!force && losing) { setAsk('switch'); return }
    const sc = ((opts.data && opts.data.scenarios) || []).find(x => x.id === draft.scenario)
    begin(draft, sc ? sc.label : DEF_LABEL)
  }

  /* ---- Focus + bàn phím ---- */
  const open = !!phase
  useEffect(() => {   // đóng hộp thì trả focus về nút đã mở (khối AI có thể đã dựng lại nút)
    if (!open) return undefined
    const opener = document.activeElement
    if (boxRef.current) boxRef.current.focus()
    return () => {
      const to = opener && opener !== document.body && opener.isConnected ? opener : document.querySelector('.cd2 .cd-tr-btn')
      if (to) to.focus()
    }
  }, [open])
  const picking = !!draft
  useEffect(() => {
    const box = boxRef.current
    if (!box) return
    const top = box.querySelector('.cd-tr-ask') || box.querySelector('.cd-tr-pick')
    const act = document.activeElement
    if (top) { if (!top.contains(act)) top.querySelector('button').focus() }
    else if (!box.contains(act) || act.disabled) box.focus()
  }, [phase, ask, picking, opening, ending, voice.status])
  const onKey = useRef(null)
  onKey.current = e => {
    const box = boxRef.current
    if (!box || (e.target !== document.body && !box.contains(e.target))) return
    if (e.key === 'Escape') {
      e.preventDefault()
      e.stopPropagation()
      if (ask) setAsk('')
      else if (draft) setDraft(null)
      else tryClose()
      return
    }
    if (e.key !== 'Tab') return
    const root = box.querySelector('.cd-tr-ask') || box.querySelector('.cd-tr-pick') || box
    const all = [...root.querySelectorAll(FOCUSABLE)].filter(x => x.getClientRects().length && (x.type !== 'radio' || x.checked))
    const act = document.activeElement
    if (!all.length) { e.preventDefault(); box.focus(); return }
    const edge = e.shiftKey ? all[0] : all[all.length - 1]
    if (act === box || !root.contains(act) || act === edge) {
      e.preventDefault()
      const to = e.shiftKey ? all[all.length - 1] : all[0]
      to.focus()
    }
  }
  useEffect(() => {
    if (!open) return undefined
    const k = e => onKey.current(e)
    document.addEventListener('keydown', k, true)
    return () => document.removeEventListener('keydown', k, true)
  }, [open])

  if (!open || !host) return null
  const review = phase === 'review'
  const askText = ask === 'switch'
    ? { t: 'Đổi tình huống?', d: 'Đổi tình huống thì hội thoại với ' + customer + ' bị bỏ và không được chấm điểm.', no: 'Luyện tiếp', yes: 'Đổi tình huống' }
    : ask === 'restart'
      ? { t: review ? 'Luyện lại khi chưa có kết quả?' : 'Bắt đầu lại từ đầu?', d: 'Bắt đầu lại thì hội thoại với ' + customer + ' bị bỏ và không được chấm điểm.', no: 'Ở lại', yes: review ? 'Luyện lại' : 'Bắt đầu lại' }
    : review
      ? { t: 'Đóng khi chưa có kết quả?', d: 'Buổi luyện với ' + customer + ' chưa chấm xong. Đóng bây giờ thì hội thoại và điểm bị bỏ.', no: 'Ở lại', yes: 'Đóng' }
      : { t: 'Thoát buổi luyện?', d: 'Buổi luyện với ' + customer + ' đang diễn ra. Thoát bây giờ thì hội thoại bị bỏ và không được chấm điểm.', no: 'Luyện tiếp', yes: 'Thoát, không chấm' }
  return createPortal(
    <div className="cd-tr-ov" onMouseDown={e => { downOnBg.current = e.target === e.currentTarget }}
      onClick={e => { if (e.target === e.currentTarget && downOnBg.current && !ask && !draft) tryClose() }}>
      <div className="cd-tr-box" role="dialog" aria-modal="true" aria-label={'Huấn luyện tư vấn với ' + customer} tabIndex={-1} ref={boxRef}>
        <div className="cd-tr-top">
          <span className="cd-tr-ic"><IcHeadset size={16} /></span>
          <div className="cd-tr-ttl">
            <span>{review ? 'Kết quả luyện với khách:' : 'Đang nói chuyện với khách:'}</span>
            <b title={customer}>{customer}</b>
          </div>
          <span className="cd-tr-chip" title={'Tình huống: ' + label}>{label}</span>
          {!review && <button type="button" className="cd-tr-chg" disabled={closing} onClick={openPick}><Icon name="sliders" size={12} />Đổi tình huống</button>}
          <button type="button" className="cd-tr-x" title="Đóng (Esc)" aria-label="Đóng huấn luyện tư vấn" onClick={tryClose}><Icon name="x" size={14} /></button>
        </div>
        {review
          ? <TrainingReview leadId={lead.id} customer={customer} scenario={sel.scenario} label={label} lines={done} seconds={voice.seconds}
            onPending={setPending} onAgain={tryRestart} onClose={tryClose} />
          : <TrainingTalk voice={voice} opening={opening} closing={closing} err={err} maxSec={maxSec} customer={customer} onFinish={finish} onRetry={tryRestart} />}
        {draft && <TrainingPicker draft={draft} opts={opts} onChange={setDraft} onRetry={loadOpts} onCancel={() => setDraft(null)} onApply={() => applyPick(false)} />}
        {ask && (
          <div className="cd-tr-askov">
            <div className="cd-tr-ask" role="alertdialog" aria-modal="true" aria-label={askText.t}>
              <b>{askText.t}</b>
              <p>{askText.d}</p>
              <div>
                <button type="button" className="cd-tr-b" onClick={() => setAsk('')}>{askText.no}</button>
                <button type="button" className="cd-tr-b red" onClick={() => { if (ask === 'switch' && draft) applyPick(true); else if (ask === 'restart') restart(); else leave() }}>{askText.yes}</button>
              </div>
            </div>
          </div>
        )}
      </div>
    </div>,
    host,
  )
})

export default TrainingDialog
