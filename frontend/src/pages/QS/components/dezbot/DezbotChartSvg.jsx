import {
  buildPieSlices,
  donutArcPath,
  fmtCompact,
  niceScale,
  seriesColor,
  truncLabel,
} from './chartFormat'

function chartBounds(series) {
  let minVal = Infinity
  let maxVal = -Infinity
  for (const sr of series) {
    for (const raw of sr.values || []) {
      const n = Number(raw)
      if (!Number.isFinite(n)) continue
      if (n < minVal) minVal = n
      if (n > maxVal) maxVal = n
    }
  }
  if (minVal === Infinity) return { minVal: 0, maxVal: 0 }
  return { minVal, maxVal }
}

function handleKey(idx, onHover, onLeave) {
  return e => {
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault()
      onHover(idx)
    } else if (e.key === 'Escape') {
      onLeave()
    }
  }
}

/* Biểu đồ cột (đơn hoặc nhóm nhiều chuỗi, hỗ trợ giá trị âm qua trục 0). */
export function BarChartSvg({ chart, big = false, activeIdx = null, onHover, onLeave }) {
  const labels = chart.labels || []
  const series = chart.series || []
  const unit = chart.unit || ''
  const n = labels.length
  const sCount = series.length
  if (!n || !sCount) return null

  const maxLbLen = Math.max(0, ...labels.map(lb => String(lb || '').length))
  const rotate = n > 4 || maxLbLen > (big ? 14 : 9)
  const W = big ? 640 : 340
  const padL = big ? 58 : 46
  const padR = big ? 18 : 12
  const padT = big ? 24 : 20
  const padB = rotate ? (big ? 68 : 60) : (big ? 36 : 30)
  const H = (big ? 300 : 196) + (rotate ? 16 : 0)
  const plotW = W - padL - padR
  const plotH = H - padT - padB

  const { minVal, maxVal } = chartBounds(series)
  const scale = niceScale(minVal, maxVal, 4)
  const range = scale.max - scale.min || 1
  const yOf = v => padT + ((scale.max - v) / range) * plotH
  const zeroY = yOf(0)
  const slotW = plotW / n
  const innerPad = Math.max(2, slotW * (sCount > 1 ? 0.14 : 0.22))
  const groupW = Math.max(4, slotW - innerPad * 2)
  const barGap = sCount > 1 ? Math.min(4, groupW * 0.08) : 0
  const barW = Math.max(2, (groupW - barGap * (sCount - 1)) / sCount)
  const showVals = sCount === 1 && n <= (big ? 12 : 7)
  const xMaxChars = rotate ? (big ? 16 : 12) : (big ? 14 : 9)
  const tickStep = n > (big ? 16 : 10) ? Math.ceil(n / (big ? 12 : 8)) : 1

  return (
    <svg
      className="qs-ai-ch-svg"
      viewBox={`0 0 ${W} ${H}`}
      role="img"
      aria-label={`Biểu đồ cột: ${chart.title || ''}`}
      onMouseLeave={onLeave}
    >
      {scale.ticks.map(tk => {
        const y = yOf(tk)
        const isZero = tk === 0
        return (
          <g key={tk}>
            <line
              x1={padL}
              y1={y}
              x2={W - padR}
              y2={y}
              stroke={isZero ? 'var(--border)' : 'var(--border)'}
              strokeWidth={isZero ? 1.4 : 1}
              strokeDasharray={isZero ? undefined : '3 3'}
            />
            <text
              x={padL - 6}
              y={y + 3.5}
              textAnchor="end"
              fontSize={big ? 11 : 10}
              fill="var(--text-muted)"
            >
              {fmtCompact(tk, unit)}
            </text>
          </g>
        )
      })}

      {labels.map((lb, i) => {
        const slotX = padL + i * slotW
        const cx = slotX + slotW / 2
        const active = activeIdx === i
        const showLabel = i % tickStep === 0 || i === n - 1 || active
        return (
          <g
            key={i}
            className="qs-ai-ch-hit"
            tabIndex={0}
            role="button"
            aria-label={String(lb)}
            onMouseEnter={() => onHover(i)}
            onFocus={() => onHover(i)}
            onBlur={onLeave}
            onClick={() => onHover(i)}
            onKeyDown={handleKey(i, onHover, onLeave)}
          >
            <rect
              x={slotX}
              y={padT}
              width={slotW}
              height={plotH}
              fill="var(--dash-accent-tint)"
              fillOpacity={active ? 0.55 : 0}
              rx={4}
            />
            {series.map((sr, si) => {
              const raw = Number(sr.values?.[i])
              const val = Number.isFinite(raw) ? raw : 0
              const yVal = yOf(val)
              const top = Math.min(yVal, zeroY)
              const bh = Math.max(val === 0 ? 0 : 2, Math.abs(zeroY - yVal))
              const bx = slotX + innerPad + si * (barW + barGap)
              const fill = sCount === 1 && val < 0 ? 'var(--danger)' : seriesColor(si)
              const opacity = activeIdx === null || active ? 1 : 0.42
              return (
                <g key={si}>
                  <rect
                    x={bx}
                    y={top}
                    width={barW}
                    height={bh}
                    rx={Math.min(4, barW / 2)}
                    fill={fill}
                    fillOpacity={opacity}
                  />
                  {showVals && val !== 0 && (
                    <text
                      x={bx + barW / 2}
                      y={val >= 0 ? top - 4 : top + bh + 11}
                      textAnchor="middle"
                      fontSize={big ? 11 : 10}
                      fontWeight={active ? 700 : 500}
                      fill={active ? 'var(--text)' : 'var(--text-muted)'}
                    >
                      {fmtCompact(val, unit)}
                    </text>
                  )}
                </g>
              )
            })}
            {showLabel && (
              <text
                x={cx}
                y={padT + plotH + (rotate ? 12 : 16)}
                textAnchor={rotate ? 'end' : 'middle'}
                transform={rotate ? `rotate(-28 ${cx} ${padT + plotH + 12})` : undefined}
                fontSize={big ? 11 : 10}
                fontWeight={active ? 700 : 400}
                fill={active ? 'var(--text)' : 'var(--text-muted)'}
              >
                {truncLabel(lb, xMaxChars)}
              </text>
            )}
          </g>
        )
      })}
    </svg>
  )
}

/* Biểu đồ tròn (donut SVG; xử lý riêng 1 lát 100% bằng <circle> để tránh cung suy biến). */
export function PieChartSvg({ chart, big = false, activeSliceKey = null, onHoverSlice, onLeave }) {
  const labels = chart.labels || []
  const values = chart.series?.[0]?.values || []
  const unit = chart.unit || ''
  const { total, slices } = buildPieSlices(labels, values, 7, Number(chart.groupedOther) || 0)
  if (!total || !slices.length) return null

  const size = big ? 240 : 184
  const cx = size / 2
  const cy = size / 2
  const rOuterBase = big ? 96 : 74
  const rInner = big ? 58 : 44
  const activeSlice = activeSliceKey !== null
    ? slices.find(s => (s.isOther ? 'other' : s.idx) === activeSliceKey)
    : null

  return (
    <svg
      className="qs-ai-ch-svg qs-ai-ch-pie-svg"
      viewBox={`0 0 ${size} ${size}`}
      role="img"
      aria-label={`Biểu đồ tròn: ${chart.title || ''}`}
      onMouseLeave={onLeave}
    >
      {slices.map(sl => {
        const key = sl.isOther ? 'other' : sl.idx
        const active = activeSliceKey === key
        const dimmed = activeSliceKey !== null && !active
        const rOuter = active ? rOuterBase + 5 : rOuterBase
        const midR = (rOuter + rInner) / 2
        const strokeW = rOuter - rInner
        return (
          <g
            key={String(key)}
            className="qs-ai-ch-hit"
            tabIndex={0}
            role="button"
            aria-label={`${sl.label}: ${fmtCompact(sl.value, unit)}`}
            onMouseEnter={() => onHoverSlice(key, sl)}
            onFocus={() => onHoverSlice(key, sl)}
            onBlur={onLeave}
            onClick={() => onHoverSlice(key, sl)}
            onKeyDown={e => {
              if (e.key === 'Enter' || e.key === ' ') {
                e.preventDefault()
                onHoverSlice(key, sl)
              } else if (e.key === 'Escape') {
                onLeave()
              }
            }}
          >
            {sl.fullCircle ? (
              <circle
                cx={cx}
                cy={cy}
                r={midR}
                fill="none"
                stroke={sl.color}
                strokeWidth={strokeW}
                strokeOpacity={dimmed ? 0.38 : 1}
              />
            ) : (
              <path
                d={donutArcPath(cx, cy, rOuter, rInner, sl.startAngle, sl.endAngle)}
                fill={sl.color}
                fillOpacity={dimmed ? 0.38 : 1}
                stroke="var(--surface)"
                strokeWidth={2}
              />
            )}
          </g>
        )
      })}
      <text
        x={cx}
        y={cy - 4}
        textAnchor="middle"
        fontSize={big ? 18 : 15}
        fontWeight={700}
        fill="var(--text)"
      >
        {activeSlice ? `${activeSlice.pct.toFixed(1).replace('.', ',')}%` : fmtCompact(total, unit)}
      </text>
      <text
        x={cx}
        y={cy + 14}
        textAnchor="middle"
        fontSize={big ? 11 : 10}
        fill="var(--text-muted)"
      >
        {activeSlice ? fmtCompact(activeSlice.value, unit) : (unit && unit !== '%' ? truncLabel('Tổng', 10) : 'Tổng')}
      </text>
    </svg>
  )
}

/* Biểu đồ đường (hỗ trợ nhiều chuỗi, vùng mờ khi 1 chuỗi, an toàn khi chỉ có 1 điểm dữ liệu). */
export function LineChartSvg({ chart, big = false, activeIdx = null, onHover, onLeave }) {
  const labels = chart.labels || []
  const series = chart.series || []
  const unit = chart.unit || ''
  const n = labels.length
  const sCount = series.length
  if (!n || !sCount) return null

  const maxLbLen = Math.max(0, ...labels.map(lb => String(lb || '').length))
  const rotate = n > 5 || maxLbLen > (big ? 14 : 9)
  const W = big ? 640 : 340
  const padL = big ? 58 : 46
  const padR = big ? 20 : 14
  const padT = big ? 22 : 18
  const padB = rotate ? (big ? 68 : 60) : (big ? 36 : 30)
  const H = (big ? 300 : 196) + (rotate ? 16 : 0)
  const plotW = W - padL - padR
  const plotH = H - padT - padB

  const { minVal, maxVal } = chartBounds(series)
  const scale = niceScale(minVal, maxVal, 4)
  const range = scale.max - scale.min || 1
  const yOf = v => padT + ((scale.max - v) / range) * plotH
  const xOf = i => (n === 1 ? padL + plotW / 2 : padL + (i / (n - 1)) * plotW)
  const hitW = n === 1 ? plotW : plotW / (n - 1)
  const xMaxChars = rotate ? (big ? 16 : 12) : (big ? 14 : 9)
  const tickStep = n > (big ? 12 : 6) ? Math.ceil(n / (big ? 10 : 5)) : 1
  const baseLineY = yOf(Math.max(scale.min, 0))

  return (
    <svg
      className="qs-ai-ch-svg"
      viewBox={`0 0 ${W} ${H}`}
      role="img"
      aria-label={`Biểu đồ đường: ${chart.title || ''}`}
      onMouseLeave={onLeave}
    >
      {scale.ticks.map(tk => {
        const y = yOf(tk)
        return (
          <g key={tk}>
            <line
              x1={padL}
              y1={y}
              x2={W - padR}
              y2={y}
              stroke="var(--border)"
              strokeWidth={tk === 0 ? 1.4 : 1}
              strokeDasharray={tk === 0 ? undefined : '3 3'}
            />
            <text
              x={padL - 6}
              y={y + 3.5}
              textAnchor="end"
              fontSize={big ? 11 : 10}
              fill="var(--text-muted)"
            >
              {fmtCompact(tk, unit)}
            </text>
          </g>
        )
      })}

      {activeIdx !== null && activeIdx >= 0 && activeIdx < n && (
        <line
          x1={xOf(activeIdx)}
          y1={padT}
          x2={xOf(activeIdx)}
          y2={padT + plotH}
          stroke="var(--dash-accent-border)"
          strokeWidth={1.2}
          strokeDasharray="3 3"
        />
      )}

      {series.map((sr, si) => {
        const color = seriesColor(si)
        const pts = labels.map((_, i) => {
          const raw = Number(sr.values?.[i])
          const val = Number.isFinite(raw) ? raw : 0
          return { x: xOf(i), y: yOf(val), val }
        })
        const lineD = pts.map((p, i) => `${i ? 'L' : 'M'} ${p.x.toFixed(2)} ${p.y.toFixed(2)}`).join(' ')
        const areaD = n > 1
          ? `${lineD} L ${pts[n - 1].x.toFixed(2)} ${baseLineY.toFixed(2)} L ${pts[0].x.toFixed(2)} ${baseLineY.toFixed(2)} Z`
          : ''
        return (
          <g key={si}>
            {sCount === 1 && areaD && (
              <path d={areaD} fill={color} fillOpacity={0.12} />
            )}
            {n > 1 && (
              <path
                d={lineD}
                fill="none"
                stroke={color}
                strokeWidth={2.2}
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            )}
            {pts.map((p, i) => {
              const active = activeIdx === i
              const showDot = active || n <= (big ? 16 : 10)
              if (!showDot) return null
              return (
                <circle
                  key={i}
                  cx={p.x}
                  cy={p.y}
                  r={active ? 5 : 3}
                  fill={active ? color : 'var(--surface)'}
                  stroke={color}
                  strokeWidth={2}
                />
              )
            })}
          </g>
        )
      })}

      {labels.map((lb, i) => {
        const cx = xOf(i)
        const active = activeIdx === i
        const showLabel = i % tickStep === 0 || i === n - 1 || active
        const hx = n === 1 ? padL : Math.max(padL, cx - hitW / 2)
        const hw = n === 1 ? plotW : Math.min(W - padR - hx, hitW)
        return (
          <g
            key={i}
            className="qs-ai-ch-hit"
            tabIndex={0}
            role="button"
            aria-label={String(lb)}
            onMouseEnter={() => onHover(i)}
            onFocus={() => onHover(i)}
            onBlur={onLeave}
            onClick={() => onHover(i)}
            onKeyDown={handleKey(i, onHover, onLeave)}
          >
            <rect x={hx} y={padT} width={Math.max(4, hw)} height={plotH} fill="var(--surface)" fillOpacity={0} />
            {showLabel && (
              <text
                x={cx}
                y={padT + plotH + (rotate ? 12 : 16)}
                textAnchor={rotate ? 'end' : 'middle'}
                transform={rotate ? `rotate(-28 ${cx} ${padT + plotH + 12})` : undefined}
                fontSize={big ? 11 : 10}
                fontWeight={active ? 700 : 400}
                fill={active ? 'var(--text)' : 'var(--text-muted)'}
              >
                {truncLabel(lb, xMaxChars)}
              </text>
            )}
          </g>
        )
      })}
    </svg>
  )
}
