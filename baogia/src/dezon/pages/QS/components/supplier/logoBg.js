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
