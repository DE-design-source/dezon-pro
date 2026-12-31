/* Hàm thuần tính thang trục, định dạng số liệu và hình học cho biểu đồ thống kê Dezbot (SVG thuần, không phụ thuộc React). */

export const CHART_PALETTE = [
  'var(--dash-bar-2)',
  'var(--attendance)',
  'var(--finance)',
  'var(--qs)',
  'var(--success)',
  'var(--danger)',
  'var(--dash-bar)',
  'var(--primary)',
]
export const CHART_OTHER = 'var(--text-muted)'

export function seriesColor(idx) {
  return CHART_PALETTE[Math.abs(idx) % CHART_PALETTE.length]
}

function niceStep(range, tickCount) {
  const safeRange = range > 0 ? range : 1
  const raw = safeRange / Math.max(1, tickCount)
  const exp = Math.floor(Math.log10(raw))
  const mag = Math.pow(10, exp)
  const norm = raw / mag
  let nice = 10
  if (norm <= 1) nice = 1
  else if (norm <= 2) nice = 2
  else if (norm <= 2.5) nice = 2.5
  else if (norm <= 5) nice = 5
  return nice * mag
}

/* niceScale: tính min, max và danh sách ticks tròn đẹp cho trục Y (hỗ trợ cả dãy toàn dương, có số âm, và toàn 0). */
export function niceScale(minVal, maxVal, tickCount = 4) {
  const loIn = Number.isFinite(minVal) ? minVal : 0
  const hiIn = Number.isFinite(maxVal) ? maxVal : 0
  let lo = Math.min(0, loIn)
  let hi = Math.max(0, hiIn)

  if (lo === 0 && hi === 0) {
    return { min: 0, max: 4, ticks: [0, 1, 2, 3, 4] }
  }
  if (lo === hi) {
    if (hi > 0) lo = 0
    else hi = 0
  }

  const step = niceStep(hi - lo, tickCount)
  const min = Math.floor(lo / step) * step
  let max = Math.ceil(hi / step) * step
  if (max === min) max = min + step

  const ticks = []
  const count = Math.round((max - min) / step)
  for (let i = 0; i <= count; i++) {
    const v = min + i * step
    // Khử sai số dấu phẩy động rất nhỏ quanh 0
    ticks.push(Math.abs(v) < step * 1e-9 ? 0 : Number(v.toPrecision(12)))
  }
  return { min, max, ticks }
}

function fmtVi(val, maxDigits = 1) {
  return Number(val || 0).toLocaleString('vi-VN', {
    minimumFractionDigits: 0,
    maximumFractionDigits: maxDigits,
  })
}

/* fmtCompact: nhãn ngắn trên trục Y / đỉnh cột (1,2 tỷ · 12,5 tr · 45,2k · 18,5%). */
export function fmtCompact(val, unit = '') {
  const n = Number(val)
  if (!Number.isFinite(n)) return '0'
  const u = String(unit || '').trim()
  const abs = Math.abs(n)
  if (u === '%') return `${fmtVi(n, 1)}%`
  if (abs >= 1e9) return `${fmtVi(n / 1e9, abs >= 1e10 ? 1 : 2)} tỷ`
  if (abs >= 1e6) return `${fmtVi(n / 1e6, abs >= 1e7 ? 1 : 2)} tr`
  if (abs >= 1e3) return `${fmtVi(n / 1e3, abs >= 1e4 ? 0 : 1)}k`
  return fmtVi(n, Number.isInteger(n) ? 0 : 2)
}

/* fmtFull: số liệu đầy đủ kèm đơn vị cho thanh đọc chi tiết và chú thích. */
export function fmtFull(val, unit = '') {
  const n = Number(val)
  if (!Number.isFinite(n)) return '0'
  const u = String(unit || '').trim()
  const s = fmtVi(n, Number.isInteger(n) ? 0 : 2)
  if (!u) return s
  if (u === '%') return `${s}%`
  return `${s} ${u}`
}

export function truncLabel(text, maxLen = 14) {
  const s = String(text == null ? '' : text).trim()
  if (s.length <= maxLen) return s
  return s.slice(0, Math.max(1, maxLen - 1)).trimEnd() + '…'
}

/* chartCanPie: chỉ vẽ biểu đồ tròn khi có đúng 1 chuỗi, không bị cắt thiếu dữ liệu, mọi giá trị hữu hạn không âm và tổng > 0. */
export function chartCanPie(chart) {
  if (!chart || chart.truncated || !Array.isArray(chart.series) || chart.series.length !== 1) return false
  const vals = chart.series[0]?.values
  if (!Array.isArray(vals) || vals.length === 0) return false
  let sum = 0
  for (const v of vals) {
    const n = Number(v)
    if (!Number.isFinite(n) || n < 0) return false
    sum += n
  }
  return sum > 0
}

/* buildPieSlices: chia lát donut, giữ chỉ số gốc idx (hoặc -1 cho lát "Khác" gộp khi > maxSlices hoặc backend đã gộp groupedOther). */
export function buildPieSlices(labels, values, maxSlices = 7, groupedOther = 0) {
  const preGrouped = Number(groupedOther) > 0 && labels.length > 0 ? Number(groupedOther) : 0
  const namedEnd = preGrouped > 0 ? labels.length - 1 : labels.length
  const items = []
  for (let i = 0; i < namedEnd; i++) {
    const v = Number(values[i])
    if (!Number.isFinite(v) || v <= 0) continue
    items.push({ idx: i, label: String(labels[i] ?? `Mục ${i + 1}`), value: v })
  }
  const otherRaw = preGrouped > 0 ? Number(values[labels.length - 1]) : 0
  const otherVal = Number.isFinite(otherRaw) && otherRaw > 0 ? otherRaw : 0
  const total = items.reduce((s, it) => s + it.value, 0) + otherVal
  if (!total) return { total: 0, slices: [] }

  let chosen = items
  if (preGrouped > 0) {
    if (items.length > maxSlices - 1) {
      const sorted = [...items].sort((a, b) => b.value - a.value)
      const head = sorted.slice(0, maxSlices - 1)
      const restItems = sorted.slice(maxSlices - 1)
      const restVal = restItems.reduce((s, it) => s + it.value, 0) + otherVal
      chosen = restVal > 0
        ? [...head, { idx: -1, label: 'Khác', value: restVal, restCount: restItems.length + preGrouped, isOther: true }]
        : head
    } else if (otherVal > 0) {
      chosen = [...items, { idx: -1, label: 'Khác', value: otherVal, restCount: preGrouped, isOther: true }]
    }
  } else if (items.length > maxSlices) {
    const sorted = [...items].sort((a, b) => b.value - a.value)
    const head = sorted.slice(0, maxSlices - 1)
    const restVal = sorted.slice(maxSlices - 1).reduce((s, it) => s + it.value, 0)
    const restItems = sorted.slice(maxSlices - 1)
    chosen = restVal > 0
      ? [...head, { idx: -1, label: 'Khác', value: restVal, restCount: restItems.length, isOther: true }]
      : head
  }

  const single = chosen.length === 1
  let acc = 0
  const slices = chosen.map((it, i) => {
    const pct = (it.value / total) * 100
    const startAngle = (acc / total) * 360
    acc += it.value
    const endAngle = (acc / total) * 360
    return {
      ...it,
      pct,
      startAngle,
      endAngle,
      fullCircle: single,
      color: it.isOther ? CHART_OTHER : seriesColor(i),
    }
  })
  return { total, slices }
}

function polarToCartesian(cx, cy, r, angleDeg) {
  const rad = ((angleDeg - 90) * Math.PI) / 180
  return { x: cx + r * Math.cos(rad), y: cy + r * Math.sin(rad) }
}

/* donutArcPath: sinh chuỗi d SVG cho lát hình vành khăn (không dùng khi fullCircle = true). */
export function donutArcPath(cx, cy, rOuter, rInner, startDeg, endDeg) {
  const sweep = Math.min(359.999, Math.max(0, endDeg - startDeg))
  const e = startDeg + sweep
  const p1 = polarToCartesian(cx, cy, rOuter, e)
  const p2 = polarToCartesian(cx, cy, rOuter, startDeg)
  const p3 = polarToCartesian(cx, cy, rInner, startDeg)
  const p4 = polarToCartesian(cx, cy, rInner, e)
  const largeArc = sweep > 180 ? 1 : 0
  return [
    `M ${p1.x.toFixed(2)} ${p1.y.toFixed(2)}`,
    `A ${rOuter} ${rOuter} 0 ${largeArc} 0 ${p2.x.toFixed(2)} ${p2.y.toFixed(2)}`,
    `L ${p3.x.toFixed(2)} ${p3.y.toFixed(2)}`,
    `A ${rInner} ${rInner} 0 ${largeArc} 1 ${p4.x.toFixed(2)} ${p4.y.toFixed(2)}`,
    'Z',
  ].join(' ')
}
