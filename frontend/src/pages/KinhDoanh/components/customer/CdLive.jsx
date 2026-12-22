import { useEffect, useRef, useState } from 'react'
import { createRecording, emitLeadChange } from '../../customerApi'
import useDictation from './useDictation'
import useAudioRecorder from './useAudioRecorder'
import CdLiveCoach, { scrollToCoach } from './CdLiveCoach'
import NextStepFields, { defaultNextDue, nextStepRequired, toNextStepPayload, validateNextStep } from './NextStepFields'
import './live.css'

/* Khối "Live" (cột phụ trang khách hàng, mở bằng nút Live ở đầu phần AI): ghi lại cuộc trò chuyện nhân viên - khách thành chữ.
   Bản gọn: chỉ còn đồng hồ, Tạm dừng / Tiếp tục, Huỷ, Kết thúc & lưu; ô gợi ý của AI nằm trên Chỉ số đánh giá.
   Giọng nói -> chữ bằng Web Speech API của trình duyệt (useDictation, Chrome / Edge, vi-VN), không hiện chữ lên màn hình; máy không
   tách được ai nói nên mọi câu ghi "nv", AI nghe lại bản ghi âm rồi tách lời Nhân viên / Khách sau khi lưu (gợi ý lúc nói gửi "?").
   Nhân viên cần báo khách cuộc trò chuyện được ghi âm (chữ nhắc ở title nhãn LIVE).
   Bản ghi dở lưu tạm ở localStorage theo khách + người ghi (kd-live:<id>:<người ghi>; người khác mở thì không thấy, không xoá mất):
   tải lại trang / lỡ rời trang vẫn còn, mở lại thì tạm dừng. Đang tải bản ghi lên thì không lưu tạm / không mở lại bản ghi dở đó.
   Song song trình duyệt ghi âm (useAudioRecorder, chạy / tạm dừng theo micro nhận giọng). Bản ghi dở mở lại sau khi tải trang
   không còn âm thanh cũ nên không ghi âm nữa (audioComplete=false, máy chủ tách người nói từ chữ).
   "Kết thúc & lưu" gửi âm thanh + các câu lên máy chủ (createRecording): máy chủ tạo 1 mục Cập nhật chăm sóc (Gặp mặt / Gọi điện)
   rồi nhờ AI nghe lại, tách lời Nhân viên / Khách (khối "Hội thoại đã ghi"). Gửi lỗi: báo ngay trong khối, giữ bản ghi để thử lại. */

const KEY = (id, me) => 'kd-live:' + id + ':' + String(me || '').trim()
const MERGE_GAP = 3       // giây: câu liền sát nhau gộp 1 dòng, ngừng lâu hơn có thể đã đổi người nói
const MERGE_MAX = 1500    // ký tự tối đa của 1 dòng gộp (máy chủ cắt ở 2000)
const uploading = new Set()   // khoá bản ghi đang tải lên (còn khi rời trang khách rồi quay lại)
export function readLiveDraft(id, me) {
  if (uploading.has(KEY(id, me))) return null
  try {
    const d = JSON.parse(localStorage.getItem(KEY(id, me)) || 'null')
    if (!d || !Array.isArray(d.lines) || !d.lines.length) return null
    return d
  } catch { return null }
}
const writeDraft = (id, me, d) => { try { localStorage.setItem(KEY(id, me), JSON.stringify(d)) } catch { /* bỏ qua */ } }
const dropDraft = (id, me) => { try { localStorage.removeItem(KEY(id, me)) } catch { /* bỏ qua */ } }

const pad = n => String(n).padStart(2, '0')
const clock = s => { s = Math.max(0, Math.floor(s)); return (s >= 3600 ? Math.floor(s / 3600) + ':' : '') + pad(Math.floor(s / 60) % 60) + ':' + pad(s % 60) }
const now = () => Date.now()
let seq = 0
const newKey = () => 'l' + now() + '-' + (++seq)

const IcMic = () => (
  <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
    <path d="M12 2a3 3 0 0 0-3 3v7a3 3 0 0 0 6 0V5a3 3 0 0 0-3-3zM19 10v2a7 7 0 0 1-14 0v-2M12 19v3" />
  </svg>
)

const MAX_AUDIO = 20000000   // byte, giới hạn máy chủ nhận

/* readOnly (N21: không có quyền Sửa): không hiện khối, không bật micro / không lưu bản ghi (createRecording cần quyền Thêm) */
export default function CdLive(props) {
  return props.readOnly ? null : <LiveBody {...props} />
}

function LiveBody({ lead, me, onClose }) {
  const id = lead && lead.id
  const meName = String(me || '').trim()
  const draft = useRef(readLiveDraft(id, meName)).current
  const [lines, setLines] = useState(draft ? draft.lines : [])       // [{k, who: 'nv' | 'kh', t, at, end (giây)}]
  const [acc, setAcc] = useState(draft ? Number(draft.acc) || 0 : 0)  // số giây đã ghi xong (không tính lúc tạm dừng)
  const [runAt, setRunAt] = useState(0)                               // mốc bắt đầu đoạn đang nghe (0 = đang dừng)
  const [, tick] = useState(0)
  const kind = draft && draft.kind === 'call' ? 'call' : 'meeting'
  const [saving, setSaving] = useState(false)
  const [saveErr, setSaveErr] = useState('')
  const [askNext, setAskNext] = useState(false)
  const [next, setNext] = useState(defaultNextDue)
  const [nextErr, setNextErr] = useState({})
  const [restored, setRestored] = useState(!!draft)
  const brk = useRef(!!draft)          // câu kế tiếp luôn sang dòng mới (sau khi tạm dừng / mở lại bản ghi dở)
  const secRef = useRef(0)

  const elapsed = acc + (runAt ? (now() - runAt) / 1000 : 0)
  secRef.current = elapsed

  /* nối câu t vào danh sách: liền sát câu trước thì gộp, không thì dòng mới */
  const join = (ls, t, sec, fresh) => {
    const last = ls[ls.length - 1]
    if (last && !fresh && last.who === 'nv' && last.t.length + 1 + t.length <= MERGE_MAX && sec - (last.end != null ? last.end : last.at) <= MERGE_GAP) {
      return [...ls.slice(0, -1), { ...last, t: last.t + ' ' + t, end: sec }]
    }
    return [...ls, { k: newKey(), who: 'nv', t, at: sec, end: sec }]
  }
  const dict = useDictation(text => {
    const t = String(text || '').trim()
    if (!t) return
    const sec = Math.floor(secRef.current), fresh = brk.current
    brk.current = false
    setLines(ls => join(ls, t, sec, fresh))
  })

  // ghi âm chạy theo micro nhận giọng (bấm Tạm dừng / Tiếp tục, micro Hỏi AI giành micro, lỗi nhận giọng đều kéo theo)
  const audio = useAudioRecorder()
  const recOn = !draft && audio.supported
  const blobRef = useRef(null)          // âm thanh đã chốt ở lần lưu trước (gửi lỗi -> thử lại vẫn gửi lại)
  const gap = useRef(false)             // có lúc đang nghe mà không ghi âm được -> âm thanh không đủ cả cuộc trò chuyện
  const closed = useRef(false)
  const alive = useRef(true)
  useEffect(() => { alive.current = true; return () => { alive.current = false } }, [])
  useEffect(() => {
    if (!recOn || closed.current) return
    if (dict.listening) { if (!audio.ended) audio.start() } else audio.pause()
  }, [dict.listening]) // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    if (recOn && dict.listening && (audio.error || audio.ended)) gap.current = true
  }, [recOn, dict.listening, audio.error, audio.ended])

  // đồng hồ: chỉ chạy khi micro đang nghe (trình duyệt tự dừng do lỗi cũng dừng đồng hồ)
  const runRef = useRef(0)
  useEffect(() => {
    if (dict.listening) { if (!runRef.current) runRef.current = now() } else if (runRef.current) {
      const r = runRef.current
      runRef.current = 0
      setAcc(a => a + (now() - r) / 1000)
    }
    setRunAt(runRef.current)
  }, [dict.listening])
  useEffect(() => {
    if (!runAt) return undefined
    const t = setInterval(() => tick(x => x + 1), 1000)
    return () => clearInterval(t)
  }, [runAt])

  // bấm Live -> bắt đầu nghe ngay và nhảy tới ô gợi ý; có bản ghi dở thì để tạm dừng cho người dùng xem lại
  // (chờ 1 nhịp: React StrictMode gắn khối 2 lần thì lần đầu bị huỷ trước khi bật micro, micro chỉ bật 1 lần)
  useEffect(() => {
    if (draft) return undefined
    const t = setTimeout(() => {
      if (dict.supported) dict.start()
      scrollToCoach()
    }, 0)
    return () => clearTimeout(t)
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  // lưu tạm bản ghi dở: khi đổi nội dung + mỗi 5 giây lúc đang ghi (giữ cả thời gian đang chạy), khi rời / đóng trang
  const snap = useRef(null)
  snap.current = { lines, kind, owner: meName }
  const persist = () => {
    const s = snap.current
    if (closed.current || id == null || uploading.has(KEY(id, meName))) return
    if (s.lines.length) writeDraft(id, meName, { ...s, acc: Math.floor(secRef.current), at: now() })
    else dropDraft(id, meName)
  }
  const bucket = Math.floor(elapsed / 5)
  useEffect(() => { if (!saving) persist() }, [id, lines, saving, bucket, acc]) // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    window.addEventListener('pagehide', persist)
    return () => { window.removeEventListener('pagehide', persist); persist() }
  }, [id]) // eslint-disable-line react-hooks/exhaustive-deps

  if (!lead) return null
  const listening = dict.listening
  /* chỉ báo khi micro không thu được gì (chưa mở được / không có tiếng) */
  const h = dict.heard
  const t = now()
  const micWarn = !listening || h.text ? '' : !h.audio ? (t - h.since > 5000 ? 'Chưa mở được micro' : '')
    : !h.sound && t - h.since > 6000 ? 'Micro chưa có tiếng' : ''
  const khName = String(lead.name || '').trim()
  const hasAudio = recOn && (audio.bytes > 0 || !!blobRef.current)   // có âm thanh chưa lưu (kể cả khi chưa nhận ra chữ nào)
  const busy = listening || saving || (recOn && audio.bytes > 0)

  const toggle = () => {
    if (!listening) brk.current = true
    setRestored(false)
    dict.toggle()
  }

  const cancel = () => {
    if ((lines.length || hasAudio) && !window.confirm('Bỏ bản ghi này? Nội dung chưa lưu sẽ mất.')) return
    dict.abort()
    audio.discard()
    blobRef.current = null
    closed.current = true
    dropDraft(id, meName)
    onClose()
  }
  const finish = async extra => {
    if (saving) return
    // câu đang nhận dạng dở lúc bấm: lấy luôn phần đang hiện rồi bỏ phiên nhận giọng (không chờ trình duyệt trả câu muộn);
    // vừa Tạm dừng mà trình duyệt chưa trả câu cuối: lấy phần đang chờ của phiên đã dừng (phiên đó không trả câu nữa)
    const tail = listening ? String(dict.interim || '').trim() : dict.takePending()
    const sec = Math.floor(secRef.current)
    let all = lines
    if (tail) all = join(all, tail, sec, brk.current)
    if (!all.length && !hasAudio) return
    brk.current = true
    dict.abort()
    if (all !== lines) setLines(all)
    setSaving(true)
    setSaveErr('')
    let blob = blobRef.current
    if (!blob && recOn) {
      try { blob = await audio.stop() } catch { blob = null }
      blobRef.current = blob
    }
    if (blob && blob.size > MAX_AUDIO) blob = null
    const meta = {
      kind, durationSec: sec, staffName: meName, customerName: khName,
      liveLines: all.map(x => ({ who: x.who, t: x.t, at: x.at })),
      audioComplete: !!blob && !gap.current && !audio.capped,
      nextStep: (extra && extra.nextStep) || '', nextDueAt: (extra && extra.nextDueAt) || '',
    }
    const upKey = KEY(id, meName)
    uploading.add(upKey)
    try {
      await createRecording(id, { audio: blob || null, meta })
    } catch (e) {
      setSaving(false)
      setSaveErr((e && e.message) || 'Không tải được bản ghi lên máy chủ, thử lại.')
      return
    } finally {
      uploading.delete(upKey)
    }
    setSaving(false)
    closed.current = true
    blobRef.current = null
    dropDraft(id, meName)
    emitLeadChange(id, 'recordings')
    emitLeadChange(id, 'activities')
    if (alive.current) onClose()      // đã rời khối lúc đang tải: không đóng khối Live mới mở lại của khách này
  }

  /* H1/N62: lưu hội thoại Live cũng là ghi nhận chăm sóc -> khách đang hoạt động phải chọn bước tiếp theo + hạn chót. */
  const requestFinish = () => {
    if (saving) return
    const required = nextStepRequired(lead && lead.stage)
    if (required && !String(next.step || '').trim()) { setNextErr({}); setAskNext(true); return }
    const errs = validateNextStep(next, required)
    if (errs.step || errs.due) { setNextErr(errs); setAskNext(true); return }
    setNextErr({})
    finish(toNextStepPayload(next, required))
  }
  const confirmNext = () => {
    const required = nextStepRequired(lead && lead.stage)
    const errs = validateNextStep(next, required)
    if (errs.step || errs.due) { setNextErr(errs); return }
    setAskNext(false); setNextErr({})
    finish(toNextStepPayload(next, required))
  }

  return (
    <section className={'cd-card cd-live' + (listening ? ' rec' : '')} aria-label="Ghi lại cuộc trò chuyện (Live)" data-cd-busy={busy ? '' : undefined}>
      <div className="cd-card-h">
        <span className="cd-live-t" title="Nhớ báo khách biết cuộc trò chuyện đang được ghi âm"><i className="cd-live-dot" aria-hidden="true" />LIVE<em>{listening ? 'Đang ghi' : saving ? 'Đang lưu' : 'Tạm dừng'}</em></span>
        <span className="cd-live-clock" title="Thời gian đã ghi">{clock(elapsed)}</span>
      </div>

      {!dict.supported && <p className="cd-live-warn">Trình duyệt này chưa hỗ trợ, hãy dùng Chrome hoặc Edge.</p>}
      {dict.supported && dict.error && <p className="cd-live-warn" role="alert">{dict.error}</p>}
      {micWarn && <p className="cd-live-warn" role="status" title="Kiểm tra quyền micro ở thanh địa chỉ, micro đang chọn và không bị tắt tiếng">{micWarn}</p>}
      {restored && <p className="cd-live-note">Có bản ghi dở chưa lưu.</p>}
      {recOn && audio.error && <p className="cd-live-warn" role="status">{audio.error}</p>}
      {recOn && audio.notice && <p className="cd-live-note" role="status">{audio.notice}</p>}
      {saveErr && <p className="cd-live-warn" role="alert">Chưa lưu được: {saveErr.replace(/[.\s]+$/, '')}. Bấm Kết thúc & lưu để thử lại.</p>}

      <CdLiveCoach leadId={id} lines={lines} elapsed={elapsed} interim={listening ? dict.interim : ''} />

      {askNext && (
        <div className="cd-live-next" role="group" aria-label="Bước tiếp theo trước khi lưu">
          <div className="cd-live-next-h">
            <b>Chọn bước tiếp theo trước khi lưu</b>
            <span>Khách đang hoạt động: cần bước kế tiếp + hạn chót (ngày, giờ).</span>
          </div>
          <NextStepFields value={next} required compact idPrefix="cd-live-ns"
            onChange={v => { setNext(v); if (nextErr.step || nextErr.due) setNextErr({}) }}
            errors={nextErr} />
          <div className="cd-live-next-ft">
            <button type="button" className="cd-cbtn" disabled={saving} onClick={() => { setAskNext(false); setNextErr({}) }}>Huỷ</button>
            <button type="button" className="cd-live-save" disabled={saving} onClick={confirmNext}>{saving ? 'Đang tải bản ghi…' : 'Lưu bản ghi'}</button>
          </div>
        </div>
      )}

      <div className="cd-live-foot">
        {dict.supported && <button type="button" className={'cd-live-mic' + (listening ? ' on' : '')} disabled={saving} onClick={toggle}><IcMic />{listening ? 'Tạm dừng' : lines.length || acc ? 'Tiếp tục' : 'Bắt đầu'}</button>}
        <button type="button" className="cd-cbtn" disabled={saving} onClick={cancel}>Huỷ</button>
        <button type="button" className="cd-live-save" disabled={(!lines.length && !(listening && dict.interim) && !hasAudio) || saving} onClick={requestFinish}
          title={!lines.length && !hasAudio ? 'Chưa có gì để lưu' : 'Lưu vào Cập nhật chăm sóc, AI tách lời Nhân viên / Khách'}>
          {saving ? 'Đang tải bản ghi…' : 'Kết thúc & lưu'}
        </button>
      </div>
    </section>
  )
}
