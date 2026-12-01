import { useCallback, useEffect, useRef, useState } from 'react'
import useDictation from './useDictation'
import { OUT_RATE, addPiece, base64ToFloat, closeLines, createResampler, durMs, floatToPcm16, levelOf, parseFrame, pcm16ToBase64, rateOfMime, rms } from './voicePcm'

/* Huấn luyện tư vấn: nhân viên nói chuyện bằng giọng với AI đóng vai khách (Gemini Live), trình duyệt nối thẳng bằng token tạm.
   prepare() gọi ngay trong cử chỉ bấm: mở AudioContext, xin micro (lỗi: status 'error' và promise bị từ chối kèm câu tiếng Việt;
   bị stop() / reset() / rời khối giữa chừng: lỗi có cancelled = true). Gọi API lấy session bị lỗi thì gọi reset() để trả micro.
   start(session): nối phiên, "khách" nói trước. reset(): về 'idle', xoá lines.
   stop(): dừng hẳn, giữ lines ('ended'; chưa nối được lần nào thì 'idle'; đang 'error' thì giữ nguyên).
   Rớt mạng / máy chủ báo sắp ngắt: nối lại bằng handle (status 'connecting', đồng hồ đứng), tối đa 3 lần liền, không gửi lại kickoff.
   Âm thanh, token chỉ nằm trong bộ nhớ; rời khối là tắt micro, AudioContext, WebSocket. */
const W = typeof window !== 'undefined' ? window : {}
const AC = W.AudioContext || W.webkitAudioContext
const SUPPORTED = !!(AC && W.AudioWorkletNode && W.WebSocket && typeof navigator !== 'undefined' &&
  navigator.mediaDevices && navigator.mediaDevices.getUserMedia)

const SETUP_MS = 15000
const RETRY_SETUP_MS = 8000
const RETRY_WAIT = [0, 1000, 2500]   // chờ trước mỗi lần nối lại
const STABLE_MS = 20000              // nối lại xong sống đủ lâu thì tính lại số lần nối
const HOLD_FRAMES = 50               // đang nối lại: giữ tối đa 5 giây tiếng nhân viên để gửi bù
const VOICE_RMS = 0.015
const VOICE_HOLD = 450               // ms im lặng mới coi là nhân viên thôi nói
const TICK_MS = 80

// gom micro thành khung 100ms
const WORKLET = `class P extends AudioWorkletProcessor {
  constructor() { super(); this.b = new Float32Array(Math.round(sampleRate / 10)); this.n = 0 }
  process(inputs) {
    const ch = inputs[0] && inputs[0][0]
    if (!ch) return true
    for (let i = 0; i < ch.length; i++) {
      this.b[this.n++] = ch[i]
      if (this.n === this.b.length) {
        const out = this.b
        this.b = new Float32Array(out.length); this.n = 0
        this.port.postMessage(out, [out.buffer])
      }
    }
    return true
  }
}
registerProcessor('dz-mic', P)`

const noSupportText = () => (W.isSecureContext === false
  ? 'Trang chưa chạy bằng https nên trình duyệt không cho dùng micro. Hãy mở bằng địa chỉ https.'
  : 'Trình duyệt này chưa hỗ trợ luyện nói bằng giọng, hãy dùng Chrome hoặc Edge bản mới.')
const micText = e => {
  const n = e && e.name
  if (n === 'NotAllowedError' || n === 'SecurityError') return 'Trình duyệt đang chặn micro: bấm biểu tượng ổ khoá trên thanh địa chỉ, cho phép Micro rồi thử lại.'
  if (n === 'NotFoundError' || n === 'OverconstrainedError') return 'Không tìm thấy micro trên máy, hãy cắm micro hoặc tai nghe rồi thử lại.'
  if (n === 'NotReadableError' || n === 'AbortError') return 'Micro đang bận (ứng dụng khác đang giữ), tắt ứng dụng đó rồi thử lại.'
  return 'Không mở được micro' + (n ? ' (' + n + ')' : '') + '.'
}
// câu báo khi kết nối đứt; không đưa nguyên văn máy chủ trả về ra màn hình
const closeText = (ev, wasLive) => {
  const why = String((ev && ev.reason) || '')
  if (typeof navigator !== 'undefined' && navigator.onLine === false) return 'Mất kết nối mạng, kiểm tra mạng rồi thử lại.'
  if (/quota|exhausted|rate limit|billing/i.test(why)) return 'Dịch vụ giọng nói AI đã hết lượt, thử lại sau.'
  if (/expired|token|unauthenticated|permission/i.test(why)) return 'Phiên luyện tập đã hết hạn hoặc không hợp lệ, hãy bắt đầu lại.'
  if (ev && ev.timeout) return 'Máy chủ giọng nói AI không phản hồi, kiểm tra mạng rồi thử lại.'
  return (wasLive ? 'Mất kết nối với máy chủ giọng nói AI, không nối lại được' : 'Không kết nối được máy chủ giọng nói AI') +
    (ev && ev.code && ev.code !== 1005 && ev.code !== 1006 ? ' (mã ' + ev.code + ')' : '') + '. Hãy thử lại.'
}
const now = () => Date.now()
const quiet = fn => { try { const r = fn(); if (r && r.catch) r.catch(() => {}) } catch { /* bỏ qua */ } }

let active = null    // khối luyện nói đang giữ micro (cả trang chỉ 1)
let seq = 0

export default function useVoiceTraining() {
  const [status, setStatusState] = useState('idle')
  const [error, setError] = useState(SUPPORTED ? '' : noSupportText())
  const [speaking, setSpeaking] = useState('')
  const [level, setLevel] = useState(0)
  const [muted, setMuted] = useState(false)
  const [lines, setLinesState] = useState([])
  const [seconds, setSeconds] = useState(0)
  // chỉ để giành micro của nhận giọng (Live, Hỏi AI, form chăm sóc) qua cơ chế chung của useDictation, không nghe chữ
  const dict = useDictation(() => {})
  const s = useRef({
    status: 'idle', rig: null, session: null, conn: null, timers: {}, ticker: 0, handle: '', tries: 0, kicked: false,
    generating: false, cut: false, leaving: false, muted: false, hold: [], lines: [], acc: 0, liveAt: 0, micRms: 0, voiceAt: 0, alive: true,
  }).current

  const setStatus = v => { s.status = v; setStatusState(v) }
  const setLines = v => { if (v !== s.lines) { s.lines = v; setLinesState(v) } }
  const elapsed = () => s.acc + (s.liveAt ? (now() - s.liveAt) / 1000 : 0)
  const pauseClock = () => { s.acc = elapsed(); s.liveAt = 0 }
  const clear = k => { clearTimeout(s.timers[k]); delete s.timers[k] }
  const later = (k, fn, ms) => { clear(k); s.timers[k] = setTimeout(() => { delete s.timers[k]; fn() }, ms) }

  /* ---- phát giọng khách ---- */
  const stopPlay = () => {
    const rig = s.rig
    if (!rig) return
    rig.sources.forEach(src => { src.onended = null; quiet(() => src.stop()); quiet(() => src.disconnect()) })
    rig.sources.clear()
    rig.next = 0
  }
  const play = (data, mime) => {
    const rig = s.rig
    const f = base64ToFloat(data)
    if (!rig || !rig.gain || !f.length) return
    const ctx = rig.play
    const buf = ctx.createBuffer(1, f.length, rateOfMime(mime))
    buf.copyToChannel(f, 0)
    const src = ctx.createBufferSource()
    src.buffer = buf
    src.connect(rig.gain)
    // hàng đợi cạn thì chừa 60ms đệm, còn hàng thì nối đúng mép khung trước
    const at = rig.next > ctx.currentTime ? rig.next : ctx.currentTime + 0.06
    src.onended = () => { rig.sources.delete(src); quiet(() => src.disconnect()) }
    rig.sources.add(src)
    rig.next = at + buf.duration
    src.start(at)
  }

  /* ---- micro ---- */
  const send = obj => {
    const c = s.conn
    if (!c || !c.ready || c.ws.readyState !== 1) return
    quiet(() => c.ws.send(JSON.stringify(obj)))
  }
  const sendAudio = data => send({ realtimeInput: { audio: { data, mimeType: 'audio/pcm;rate=16000' } } })
  const onMic = (rig, block) => {
    if (s.rig !== rig || s.muted) return
    s.micRms = rms(block)
    if (s.micRms > VOICE_RMS) s.voiceAt = now()
    const f = rig.resample(block)
    if (!s.kicked || !f.length) return      // chưa vào cuộc gọi
    const data = pcm16ToBase64(floatToPcm16(f))
    if (s.conn && s.conn.ready) {
      if (s.conn.ws.bufferedAmount < 1e6) sendAudio(data)   // mạng nghẽn: bỏ bớt, không dồn trễ
    } else {
      s.hold.push(data)
      if (s.hold.length > HOLD_FRAMES) s.hold.shift()
    }
  }

  const closeRig = rig => {
    rig.dead = true
    if (rig.node) { rig.node.port.onmessage = null; quiet(() => rig.node.disconnect()) }
    if (rig.src) quiet(() => rig.src.disconnect())
    if (rig.stream) rig.stream.getTracks().forEach(t => { t.onended = null; quiet(() => t.stop()) })
    ;[rig.cap, rig.play].forEach(c => { if (c && c.state !== 'closed') quiet(() => c.close()) })
  }

  /* ---- dọn ---- */
  const dropConn = () => {
    const c = s.conn
    s.conn = null
    clear('setup')
    if (!c) return
    c.ws.onopen = null; c.ws.onmessage = null; c.ws.onclose = null
    quiet(() => c.ws.close())
  }
  const teardown = () => {
    Object.keys(s.timers).forEach(clear)
    clearInterval(s.ticker)
    s.ticker = 0
    pauseClock()
    dropConn()
    stopPlay()
    if (s.rig) closeRig(s.rig)
    s.rig = null
    s.session = null
    s.handle = ''; s.hold = []; s.kicked = false; s.generating = false; s.cut = false; s.leaving = false
    s.micRms = 0; s.voiceAt = 0
    if (active === s) active = null
  }
  const finish = (st, err) => {
    teardown()
    if (!s.alive) return
    setLines(closeLines(s.lines))
    setSeconds(Math.floor(s.acc))
    setSpeaking(''); setLevel(0)
    setError(err || '')
    setStatus(st)
  }
  const fail = text => finish('error', text)
  s.halt = () => finish(s.kicked ? 'ended' : 'idle')

  /* ---- nhịp: đồng hồ, mức âm, ai đang nói ---- */
  const tick = () => {
    const rig = s.rig
    if (!rig || s.status !== 'live') return
    const sec = elapsed()
    const max = Number(s.session.maxSec) || 900
    if (sec >= max) { s.acc = max; s.liveAt = 0; finish('ended'); return }
    setSeconds(Math.floor(sec))
    if (s.tries && now() - s.liveAt > STABLE_MS) s.tries = 0
    if (rig.cap.state !== 'running') quiet(() => rig.cap.resume())
    if (rig.play.state !== 'running') quiet(() => rig.play.resume())
    const kh = rig.sources.size > 0 && rig.next > rig.play.currentTime
    const nv = !s.muted && now() - s.voiceAt < VOICE_HOLD
    let r = s.muted ? 0 : s.micRms
    if (kh) { rig.analyser.getFloatTimeDomainData(rig.wave); r = rms(rig.wave) }
    setSpeaking(kh ? 'kh' : nv ? 'nv' : '')
    setLevel(levelOf(r))
  }

  /* ---- kết nối ---- */
  const reconnect = ev => {
    clear('leave')
    s.leaving = false
    dropConn()
    if (!s.kicked || !s.handle || s.tries >= RETRY_WAIT.length) { fail(closeText(ev, s.kicked)); return }
    pauseClock()
    s.generating = false; s.cut = false
    setLines(closeLines(s.lines))
    setSpeaking(''); setLevel(0)
    setStatus('connecting')
    later('retry', () => connect(s.handle), RETRY_WAIT[s.tries++])
  }
  const lost = (conn, ev) => { if (s.conn === conn) reconnect(ev) }
  // máy chủ báo sắp ngắt: khách đang nói thì đợi hết lượt (không quá hạn còn lại) rồi mới nối lại
  const leave = left => {
    if (!s.handle) return      // chưa có gì để nối lại: dùng tới khi bị ngắt
    s.leaving = true
    later('leave', () => reconnect(null), s.generating ? Math.max(0, left - 1500) : 0)
  }
  const onLive = conn => {
    conn.ready = true
    clear('setup')
    if (!s.kicked) {
      s.kicked = true
      const text = String(s.session.kickoff || '')
      if (text) send({ clientContent: { turns: [{ role: 'user', parts: [{ text }] }], turnComplete: true } })
    }
    const hold = s.hold
    s.hold = []
    hold.forEach(sendAudio)
    s.liveAt = now()
    if (!s.ticker) s.ticker = setInterval(tick, TICK_MS)
    setStatus('live')
  }
  const onContent = c => {
    const at = Math.floor(elapsed())
    const piece = (who, x) => { if (x && x.text) setLines(addPiece(s.lines, who, x.text, at, 'v' + now() + '-' + (++seq))) }
    piece('nv', c.inputTranscription)
    piece('kh', c.outputTranscription)
    if (c.interrupted) {
      // nhân viên ngắt lời: im ngay; dòng của nhân viên để mở vì đang nói tiếp
      stopPlay()
      s.generating = false
      s.cut = true
      setLines(closeLines(s.lines, 'kh'))
    } else {
      const parts = (c.modelTurn && c.modelTurn.parts) || []
      parts.forEach(p => {
        const d = p && p.inlineData
        if (!d || !d.data || (d.mimeType && !/^audio\//i.test(d.mimeType))) return
        s.generating = true
        play(d.data, d.mimeType)
      })
    }
    if (c.generationComplete) s.generating = false
    if (c.turnComplete) {
      s.generating = false
      setLines(closeLines(s.lines, s.cut ? 'kh' : ''))
      s.cut = false
    }
    // chờ thêm 1 nhịp để nhận handle mới của lượt vừa xong
    if (s.leaving && (c.turnComplete || c.interrupted)) later('leave', () => reconnect(null), 400)
  }
  const onMessage = (conn, m) => {
    if (s.conn !== conn || !m) return
    if (m.setupComplete && !conn.ready) onLive(conn)
    const up = m.sessionResumptionUpdate
    if (up && up.resumable && up.newHandle) s.handle = String(up.newHandle)
    if (m.serverContent) onContent(m.serverContent)
    if (m.goAway) leave(durMs(m.goAway.timeLeft))
  }
  const connect = handle => {
    const ses = s.session
    if (!ses || !s.rig) return
    let ws
    try {
      ws = new WebSocket(ses.wsUrl + (ses.wsUrl.includes('?') ? '&' : '?') + 'access_token=' + encodeURIComponent(ses.token))
    } catch { fail(closeText(null, s.kicked)); return }
    ws.binaryType = 'arraybuffer'
    const conn = { ws, ready: false, chain: Promise.resolve() }
    s.conn = conn
    later('setup', () => lost(conn, { timeout: true }), s.kicked ? RETRY_SETUP_MS : SETUP_MS)
    ws.onopen = () => {
      const model = String(ses.model || '')
      const setup = { model: model.startsWith('models/') ? model : 'models/' + model }
      if (handle) setup.sessionResumption = { handle }
      quiet(() => ws.send(JSON.stringify({ setup })))
    }
    // xếp hàng để khung Blob (đọc bất đồng bộ) không chạy sau khung đến muộn hơn
    ws.onmessage = e => {
      const d = e.data
      conn.chain = conn.chain.then(async () => {
        const raw = d && typeof d.arrayBuffer === 'function' ? await d.arrayBuffer() : d
        onMessage(conn, parseFrame(raw))
      }).catch(() => {})
    }
    // xử lý hết khung đã nhận (handle, câu cuối) rồi mới tính chuyện đứt kết nối
    ws.onclose = e => { const ev = { code: e.code, reason: e.reason }; conn.chain.then(() => lost(conn, ev)) }
  }

  /* ---- mở micro + bộ phát ---- */
  const openRig = async rig => {
    const check = () => {
      if (!rig.dead) return
      const e = new Error('Đã huỷ.')
      e.cancelled = true
      throw e
    }
    if (!rig.cap || !rig.play) throw new Error('Trình duyệt không mở được thiết bị âm thanh, đóng bớt thẻ khác rồi thử lại.')
    // chưa được cấp quyền micro thì không khối nào đang ghi: không cần giành (tránh hỏi quyền 2 lần)
    let perm = 'granted'
    try { perm = (await navigator.permissions.query({ name: 'microphone' })).state } catch { /* trình duyệt không cho hỏi */ }
    check()
    if (perm === 'granted' && dict.supported) { dict.start(); dict.abort() }
    try {
      rig.stream = await navigator.mediaDevices.getUserMedia({ audio: { echoCancellation: true, noiseSuppression: true, autoGainControl: true } })
    } catch (e) { check(); throw new Error(micText(e)) }
    check()
    rig.stream.getAudioTracks().forEach(t => {
      t.enabled = !s.muted
      t.onended = () => { if (s.rig === rig) fail('Micro bị rút hoặc bị tắt giữa chừng, nội dung đã nói vẫn được giữ.') }
    })
    const url = URL.createObjectURL(new Blob([WORKLET], { type: 'application/javascript' }))
    try {
      await rig.cap.audioWorklet.addModule(url)
    } catch { check(); throw new Error('Trình duyệt không khởi động được bộ thu giọng nói, tải lại trang rồi thử lại.') } finally { URL.revokeObjectURL(url) }
    check()
    try {
      rig.resample = createResampler(rig.cap.sampleRate)
      rig.src = rig.cap.createMediaStreamSource(rig.stream)
      rig.node = new AudioWorkletNode(rig.cap, 'dz-mic', { numberOfInputs: 1, numberOfOutputs: 1, channelCount: 1, channelCountMode: 'explicit' })
      rig.node.port.onmessage = e => onMic(rig, e.data)
      const mute = rig.cap.createGain()     // nối ra loa ở mức 0: có nơi nhận thì worklet mới chạy
      mute.gain.value = 0
      rig.src.connect(rig.node)
      rig.node.connect(mute)
      mute.connect(rig.cap.destination)
      rig.analyser = rig.play.createAnalyser()
      rig.analyser.fftSize = 1024
      rig.wave = new Float32Array(rig.analyser.fftSize)
      rig.gain = rig.play.createGain()
      rig.gain.connect(rig.analyser)
      rig.analyser.connect(rig.play.destination)
    } catch { throw new Error('Không khởi động được bộ thu / phát âm thanh, tải lại trang rồi thử lại.') }
  }

  /* ---- lệnh cho giao diện ---- */
  const prepare = useCallback(() => {
    if (s.rig) return s.rig.ready
    if (!SUPPORTED) {
      fail(noSupportText())
      const no = Promise.reject(new Error(noSupportText()))
      no.catch(() => {})
      return no
    }
    if (active && active !== s) active.halt()
    active = s
    const rig = { sources: new Set(), next: 0, dead: false }
    s.rig = rig
    s.muted = false
    setMuted(false); setError(''); setStatus('connecting')
    // tạo + đánh thức AudioContext ngay trong cử chỉ bấm, trước mọi await
    try {
      rig.cap = new AC()
      try { rig.play = new AC({ sampleRate: OUT_RATE }) } catch { rig.play = new AC() }
      quiet(() => rig.cap.resume())
      quiet(() => rig.play.resume())
    } catch { /* openRig báo lỗi */ }
    rig.ready = openRig(rig).catch(e => {
      if (s.rig === rig) fail(e.message)
      else closeRig(rig)
      throw e
    })
    rig.ready.catch(() => {})
    return rig.ready
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  const start = useCallback(async session => {
    if (s.session || !s.alive) return
    if (!session || !session.token || !/^wss?:\/\//i.test(String(session.wsUrl || ''))) {
      fail('Máy chủ chưa trả đủ thông tin phiên luyện tập, hãy thử lại.')
      return
    }
    const ready = prepare()      // đã prepare() trước đó thì dùng lại
    if (!s.rig) return
    s.session = session
    s.acc = 0; s.liveAt = 0; s.tries = 0
    setLines([]); setSeconds(0)
    try { await ready } catch { return }
    if (s.session === session && !s.conn) connect('')
  }, [prepare]) // eslint-disable-line react-hooks/exhaustive-deps

  const stop = useCallback(() => {
    if (s.status === 'live' || s.status === 'connecting') s.halt()
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  const reset = useCallback(() => {
    teardown()
    s.acc = 0; s.tries = 0; s.muted = false
    setLines([]); setSeconds(0); setMuted(false); setSpeaking(''); setLevel(0)
    setError(SUPPORTED ? '' : noSupportText())
    setStatus('idle')
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  const toggleMute = useCallback(() => {
    if (!s.rig) return
    const m = !s.muted
    s.muted = m
    s.micRms = 0; s.voiceAt = 0; s.hold = []
    if (s.rig.stream) s.rig.stream.getAudioTracks().forEach(t => { t.enabled = !m })
    if (m) send({ realtimeInput: { audioStreamEnd: true } })
    setMuted(m)
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  // StrictMode gắn khối 2 lần: lần gỡ giả cũng dọn sạch, lần gắn lại bật cờ sống và về 'idle'
  useEffect(() => {
    s.alive = true
    if (s.status === 'live' || s.status === 'connecting') setStatus('idle')
    return () => { s.alive = false; teardown() }
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  return { supported: SUPPORTED, status, error, speaking, level, muted, toggleMute, lines, seconds, start, prepare, stop, reset }
}
