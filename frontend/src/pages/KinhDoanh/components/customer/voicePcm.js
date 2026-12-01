/* Hàm thuần cho "Huấn luyện tư vấn" (useVoiceTraining): đổi tần số mẫu, PCM16 <-> float, base64, ghép mẩu phiên âm thành câu.
   Kiểm bằng `node frontend/scripts/check-voice.mjs`. */
export const IN_RATE = 16000     // micro gửi đi
export const OUT_RATE = 24000    // giọng AI trả về

/* Bộ đổi tần số chạy liên tục: giữ phần dở giữa các khung nên không lệch, không tiếng lách tách ở chỗ nối.
   Giảm tần số: lấy trung bình theo độ rộng (bớt răng cưa); tăng tần số: nội suy thẳng. */
export function createResampler(inRate, outRate = IN_RATE) {
  const step = inRate / outRate
  if (step === 1) return input => input
  if (step > 1) {
    let acc = 0, need = step
    return input => {
      const out = new Float32Array(Math.ceil(input.length / step) + 1)
      let n = 0
      for (let i = 0; i < input.length; i++) {
        let left = 1
        while (left > 0) {
          const take = Math.min(left, need)
          acc += input[i] * take
          need -= take
          left -= take
          if (need <= 1e-9) { out[n++] = acc / step; acc = 0; need = step }
        }
      }
      return out.subarray(0, n)
    }
  }
  let prev = 0, pos = 0
  return input => {
    const len = input.length
    const out = new Float32Array(Math.ceil((len + 1) / step) + 1)
    const at = i => (i < 0 ? prev : input[i])
    let n = 0
    while (pos <= len - 1) {
      const i = Math.floor(pos), f = pos - i
      out[n++] = f ? at(i) * (1 - f) + at(i + 1) * f : at(i)
      pos += step
    }
    if (len) { pos -= len; prev = input[len - 1] }
    return out.subarray(0, n)
  }
}

export function floatToPcm16(input) {
  const out = new Int16Array(input.length)
  for (let i = 0; i < input.length; i++) {
    const x = Math.max(-1, Math.min(1, input[i] || 0))
    out[i] = Math.round(x < 0 ? x * 0x8000 : x * 0x7fff)
  }
  return out
}

// PCM16 -> base64, luôn byte thấp trước (little-endian)
export function pcm16ToBase64(pcm) {
  const view = new DataView(new ArrayBuffer(pcm.length * 2))
  for (let i = 0; i < pcm.length; i++) view.setInt16(i * 2, pcm[i], true)
  const bytes = new Uint8Array(view.buffer)
  let s = ''
  for (let i = 0; i < bytes.length; i += 0x2000) s += String.fromCharCode.apply(null, bytes.subarray(i, i + 0x2000))
  return btoa(s)
}

// base64 PCM16 -> float; byte lẻ cuối bị bỏ, chuỗi hỏng trả mảng rỗng
export function base64ToFloat(b64) {
  let s = ''
  try { s = atob(String(b64 || '').replace(/-/g, '+').replace(/_/g, '/')) } catch { return new Float32Array(0) }
  const out = new Float32Array(s.length >> 1)
  for (let i = 0; i < out.length; i++) {
    const v = s.charCodeAt(i * 2) | (s.charCodeAt(i * 2 + 1) << 8)
    out[i] = (v >= 0x8000 ? v - 0x10000 : v) / 0x8000
  }
  return out
}

export function rateOfMime(mime, fallback = OUT_RATE) {
  const m = /rate=(\d+)/i.exec(String(mime || ''))
  const r = m ? Number(m[1]) : 0
  return r >= 8000 && r <= 96000 ? r : fallback
}

export function rms(input) {
  if (!input.length) return 0
  let sum = 0
  for (let i = 0; i < input.length; i++) sum += input[i] * input[i]
  return Math.sqrt(sum / input.length)
}

// mức âm 0..1 theo nấc 0,05: mức gần như cũ thì ra đúng số cũ, giao diện không vẽ lại
export const levelOf = r => Math.round(Math.min(1, r * 5) * 20) / 20

// "9.5s" -> 9500 (ms); không đọc được -> 0
export const durMs = v => Math.max(0, Math.round((parseFloat(v) || 0) * 1000))

// khung máy chủ (chữ hoặc ArrayBuffer) -> object, hỏng -> null
export function parseFrame(data) {
  try {
    const m = JSON.parse(typeof data === 'string' ? data : new TextDecoder().decode(data))
    return m && typeof m === 'object' ? m : null
  } catch { return null }
}

/* Phiên âm: dòng {k, who: 'nv' | 'kh', t, at (giây), done}; hàm trả mảng mới (không đổi thì trả chính mảng cũ). */
const tidy = t => t.replace(/<noise>/gi, ' ').replace(/\s+/g, ' ').replace(/^\s/, '')

// đóng dòng đang mở; who rỗng = cả hai người
export function closeLines(lines, who) {
  if (!lines.some(l => !l.done && (!who || l.who === who))) return lines
  return lines.map(l => (l.done || (who && l.who !== who) ? l : { ...l, t: l.t.trim(), done: true })).filter(l => l.t)
}

/* nối 1 mẩu chữ: cùng người và dòng còn mở thì nối, đổi người thì đóng dòng cũ rồi mở dòng mới.
   Phiên âm lời nhân viên hay về trễ: khách vừa cất tiếng (<= 1 giây) mà còn mẩu của nhân viên thì nối vào câu trước của nhân viên. */
export function addPiece(lines, who, piece, at, key) {
  const text = String(piece == null ? '' : piece)
  if (!text) return lines
  const n = lines.length
  const last = lines[n - 1], prev = lines[n - 2]
  if (last && last.who === who && !last.done) {
    const t = tidy(last.t + text)
    return t === last.t ? lines : [...lines.slice(0, -1), { ...last, t }]
  }
  const t = tidy(text)
  if (!t.trim()) return lines
  if (who === 'nv' && last && last.who === 'kh' && !last.done && prev && prev.who === 'nv' && at - last.at <= 1) {
    const gap = /^\s/.test(text) ? ' ' : ''
    return [...lines.slice(0, -2), { ...prev, t: (prev.t + gap + t).trim() }, last]
  }
  return [...closeLines(lines), { k: key, who, t, at, done: false }]
}
