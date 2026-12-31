/* Màu nền của logo: vẽ ảnh nhỏ 32x32, lấy màu phổ biến nhất trên viền ảnh -> 'rgb(r,g,b)'.
   Viền đa số trong suốt -> '#fff'; canvas lỗi / ảnh khác nguồn không đọc được điểm ảnh -> ''. Nhớ kết quả theo src */
const N = 32
const cache = new Map()

export function logoBg_(img) {
  const src = img && (img.currentSrc || img.src)
  if (!src) return ''
  if (cache.has(src)) return cache.get(src)
  let out = ''
  try {
    const c = document.createElement('canvas')
    c.width = N; c.height = N
    const g = c.getContext('2d', { willReadFrequently: true })
    g.drawImage(img, 0, 0, N, N)
    const d = g.getImageData(0, 0, N, N).data
    const buckets = new Map()
    let total = 0, clear = 0
    for (let y = 0; y < N; y++) {
      for (let x = 0; x < N; x++) {
        if (y !== 0 && y !== N - 1 && x !== 0 && x !== N - 1) continue
        const i = (y * N + x) * 4
        total++
        if (d[i + 3] < 128) { clear++; continue }
        const k = ((d[i] >> 4) << 8) | ((d[i + 1] >> 4) << 4) | (d[i + 2] >> 4)
        const b = buckets.get(k) || { n: 0, r: 0, g: 0, b: 0 }
        b.n++; b.r += d[i]; b.g += d[i + 1]; b.b += d[i + 2]
        buckets.set(k, b)
      }
    }
    if (clear * 2 >= total) out = '#fff'
    else {
      let best = null
      buckets.forEach(b => { if (!best || b.n > best.n) best = b })
      if (best) out = 'rgb(' + Math.round(best.r / best.n) + ',' + Math.round(best.g / best.n) + ',' + Math.round(best.b / best.n) + ')'
    }
  } catch (e) {
    out = ''
  }
  cache.set(src, out)
  return out
}

/* Đặt logo vào khung tròn: tìm phần nét (điểm ảnh khác màu nền), phóng / thu và dời ảnh để vòng tròn bao phần nét vừa trong khung,
   chỉ phần nền bị khung che. Ảnh chụp / nền loang (viền không đều màu) gần vuông: phủ kín khung.
   phuAnh: ảnh chụp chữ nhật (cạnh dài tới 1,85 lần cạnh ngắn, viền loang) cũng phủ kín khung - dùng cho logo studio.
   Trả style theo % của khung; không đọc được điểm ảnh -> {} (giữ cỡ mặc định trong CSS: nằm trọn trong vòng tròn) */
const M = 96, VUA = 43   // cạnh ảnh đo · bán kính phần nét (% bề ngang khung)
const tronCache = new Map()
export function logoTron_(img, phuAnh) {
  const src = img && (img.currentSrc || img.src)
  if (!src) return {}
  const khoa = (phuAnh ? 'anh|' : '') + src
  if (tronCache.has(khoa)) return tronCache.get(khoa)
  let out = {}
  try {
    const w0 = img.naturalWidth || 1, h0 = img.naturalHeight || 1, z = M / Math.max(w0, h0)
    const w = Math.max(1, Math.round(w0 * z)), h = Math.max(1, Math.round(h0 * z))
    const c = document.createElement('canvas'); c.width = w; c.height = h
    const g = c.getContext('2d', { willReadFrequently: true })
    const bg = logoBg_(img)
    g.fillStyle = bg || '#fff'; g.fillRect(0, 0, w, h)
    const b = g.getImageData(0, 0, 1, 1).data
    g.drawImage(img, 0, 0, w, h)
    const d = g.getImageData(0, 0, w, h).data
    const pts = []
    let x0 = w, x1 = -1, y0 = h, y1 = -1, vien = 0, vienNet = 0
    for (let y = 0; y < h; y++) {
      for (let x = 0; x < w; x++) {
        const i = (y * w + x) * 4
        const net = Math.abs(d[i] - b[0]) + Math.abs(d[i + 1] - b[1]) + Math.abs(d[i + 2] - b[2]) > 60
        if (!x || !y || x === w - 1 || y === h - 1) { vien++; if (net) vienNet++ }
        if (!net) continue
        pts.push(x, y)
        if (x < x0) x0 = x; if (x > x1) x1 = x; if (y < y0) y0 = y; if (y > y1) y1 = y
      }
    }
    const dat = (k, cx, cy) => ({ width: w * k + '%', height: h * k + '%', left: 50 - cx * k + '%', top: 50 - cy * k + '%', objectFit: 'fill' })
    const vuong = Math.abs(w / h - 1) <= 0.3
    if (vuong ? vienNet > vien * 0.4 : phuAnh && vienNet > vien * 0.33 && Math.max(w, h) <= Math.min(w, h) * 1.85) out = dat(100 / Math.min(w, h), w / 2, h / 2)
    else if (pts.length) {
      const cx = (x0 + x1 + 1) / 2, cy = (y0 + y1 + 1) / 2
      let r = 0
      for (let i = 0; i < pts.length; i += 2) r = Math.max(r, Math.hypot(pts[i] + 0.5 - cx, pts[i + 1] + 0.5 - cy))
      out = dat(Math.min(VUA / Math.max(r, 1), 300 / Math.max(w, h)), cx, cy)
    }
  } catch (e) {
    out = {}
  }
  tronCache.set(khoa, out)
  return out
}
