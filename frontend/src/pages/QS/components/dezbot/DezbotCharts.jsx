import { useEffect, useMemo, useState } from 'react'
import { MrootPortal } from '../common/Mroot'
import QsIcon from '../common/QsIcon'
import { BarChartSvg, LineChartSvg, PieChartSvg } from './DezbotChartSvg'
import { buildPieSlices, chartCanPie, fmtFull, seriesColor } from './chartFormat'
import './DezbotChart.css'

const TYPE_OPTIONS = [
  ['bar', 'Cột'],
  ['pie', 'Tròn'],
  ['line', 'Đường'],
]

function TypeIcon({ type }) {
  const common = { fill: 'none', stroke: 'currentColor', strokeWidth: 2, strokeLinecap: 'round', strokeLinejoin: 'round' }
  if (type === 'pie') {
    return (
      <svg width="13" height="13" viewBox="0 0 24 24" aria-hidden="true">
        <circle cx="12" cy="12" r="8" {...common} />
        <path d="M12 4v8l5.6 5.6" {...common} />
      </svg>
    )
  }
  if (type === 'line') {
    return (
      <svg width="13" height="13" viewBox="0 0 24 24" aria-hidden="true">
        <path d="M4 19h16M4 15l5-5 4 3 7-7" {...common} />
      </svg>
    )
  }
  return (
    <svg width="13" height="13" viewBox="0 0 24 24" aria-hidden="true">
      <path d="M4 19h16M7 19v-7M12 19V6M17 19v-4" {...common} />
    </svg>
  )
}

function ExpandIcon() {
  return (
    <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M15 3h6v6M9 21H3v-6M21 3l-7 7M3 21l7-7" />
    </svg>
  )
}

function ChartBody({ chart, viewType, big, activeIdx, activeSliceKey, onHover, onHoverSlice, onLeave, pieData }) {
  const unit = chart.unit || ''
  const series = chart.series || []
  const labels = chart.labels || []

  let readout = null
  if (viewType === 'pie') {
    const activeSl = activeSliceKey !== null
      ? pieData.slices.find(s => (s.isOther ? 'other' : s.idx) === activeSliceKey)
      : null
    if (activeSl) {
      readout = (
        <div className="qs-ai-ch-readout active">
          <span className="qs-ai-ch-rlabel">{activeSl.isOther ? `Khác (${activeSl.restCount} mục)` : activeSl.label}</span>
          <span className="qs-ai-ch-rvals">
            <span className="qs-ai-ch-rval">
              <i style={{ background: activeSl.color }} />
              <b>{fmtFull(activeSl.value, unit)}</b>
              <em>{activeSl.pct.toFixed(1).replace('.', ',')}%</em>
            </span>
          </span>
        </div>
      )
    } else {
      readout = (
        <div className="qs-ai-ch-readout">
          <span className="qs-ai-ch-hint">Tổng: <b>{fmtFull(pieData.total, unit)}</b></span>
          <span className="qs-ai-ch-hint">Rê chuột để xem tỷ lệ</span>
        </div>
      )
    }
  } else if (activeIdx !== null && activeIdx >= 0 && activeIdx < labels.length) {
    readout = (
      <div className="qs-ai-ch-readout active">
        <span className="qs-ai-ch-rlabel">{labels[activeIdx]}</span>
        <span className="qs-ai-ch-rvals">
          {series.map((sr, si) => (
            <span key={si} className="qs-ai-ch-rval">
              <i style={{ background: seriesColor(si) }} />
              {series.length > 1 && <span>{sr.name}:</span>}
              <b>{fmtFull(sr.values?.[activeIdx], unit)}</b>
            </span>
          ))}
        </span>
      </div>
    )
  } else {
    const singleSum = series.length === 1 && series[0].values.every(v => Number.isFinite(Number(v)) && Number(v) >= 0)
      ? series[0].values.reduce((s, v) => s + Number(v), 0)
      : null
    readout = (
      <div className="qs-ai-ch-readout">
        <span className="qs-ai-ch-hint">
          {chart.truncated
            ? `Hiển thị ${labels.length}/${chart.totalPoints || labels.length} mục`
            : singleSum !== null ? <>Tổng: <b>{fmtFull(singleSum, unit)}</b></> : `${labels.length} mục · ${series.length} chuỗi`}
        </span>
        <span className="qs-ai-ch-hint">Rê chuột để xem chi tiết</span>
      </div>
    )
  }

  return (
    <>
      {readout}
      {viewType === 'pie' ? (
        <div className={`qs-ai-ch-pie-wrap${big ? ' big' : ''}`}>
          <div className="qs-ai-ch-plot qs-ai-ch-pie-plot">
            <PieChartSvg
              chart={chart}
              big={big}
              activeSliceKey={activeSliceKey}
              onHoverSlice={onHoverSlice}
              onLeave={onLeave}
            />
          </div>
          <div className="qs-ai-ch-pie-lg" role="list">
            {pieData.slices.map(sl => {
              const key = sl.isOther ? 'other' : sl.idx
              const active = activeSliceKey === key
              return (
                <button
                  key={String(key)}
                  type="button"
                  className={`qs-ai-ch-pie-row${active ? ' on' : ''}`}
                  onMouseEnter={() => onHoverSlice(key, sl)}
                  onMouseLeave={onLeave}
                  onFocus={() => onHoverSlice(key, sl)}
                  onBlur={onLeave}
                  onClick={() => onHoverSlice(key, sl)}
                >
                  <i style={{ background: sl.color }} />
                  <span className="qs-ai-ch-pie-nm" title={sl.label}>
                    {sl.isOther ? `Khác (${sl.restCount})` : sl.label}
                  </span>
                  <b>{fmtFull(sl.value, unit)}</b>
                  <small>{sl.pct.toFixed(1).replace('.', ',')}%</small>
                </button>
              )
            })}
          </div>
        </div>
      ) : (
        <>
          <div className="qs-ai-ch-plot">
            {viewType === 'line' ? (
              <LineChartSvg chart={chart} big={big} activeIdx={activeIdx} onHover={onHover} onLeave={onLeave} />
            ) : (
              <BarChartSvg chart={chart} big={big} activeIdx={activeIdx} onHover={onHover} onLeave={onLeave} />
            )}
          </div>
          {(series.length > 1 || unit) && (
            <div className="qs-ai-ch-legend">
              {series.length > 1 && series.map((sr, si) => (
                <span key={si} className="qs-ai-ch-lg-item">
                  <i style={{ background: seriesColor(si) }} />
                  {sr.name}
                </span>
              ))}
              {unit && <span className="qs-ai-ch-unit">Đơn vị: {unit}</span>}
            </div>
          )}
        </>
      )}
      {chart.note && <div className="qs-ai-ch-note" role="note">{chart.note}</div>}
    </>
  )
}

function ChartCard({ chart }) {
  const canPie = useMemo(() => chartCanPie(chart), [chart])
  const initialType = chart.type === 'pie' && canPie ? 'pie' : (chart.type === 'line' ? 'line' : 'bar')
  const [viewType, setViewType] = useState(initialType)
  const [activeIdx, setActiveIdx] = useState(null)
  const [activeSliceKey, setActiveSliceKey] = useState(null)
  const [expanded, setExpanded] = useState(false)

  const pieData = useMemo(
    () => (canPie ? buildPieSlices(chart.labels || [], chart.series?.[0]?.values || [], 7, Number(chart.groupedOther) || 0) : { total: 0, slices: [] }),
    [canPie, chart],
  )

  useEffect(() => {
    setViewType(initialType)
    setActiveIdx(null)
    setActiveSliceKey(null)
  }, [initialType, chart.id])

  useEffect(() => {
    if (!expanded) return
    const onKey = e => {
      if (e.key === 'Escape') setExpanded(false)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [expanded])

  const changeType = next => {
    if (next === 'pie' && !canPie) return
    setViewType(next)
    setActiveIdx(null)
    setActiveSliceKey(null)
  }

  const clearHover = () => {
    setActiveIdx(null)
    setActiveSliceKey(null)
  }

  const renderControls = (inModal = false) => (
    <div className="qs-ai-ch-actions">
      <div className="qs-ai-ch-sw" role="group" aria-label="Chọn dạng biểu đồ">
        {TYPE_OPTIONS.map(([k, lb]) => {
          const disabled = k === 'pie' && !canPie
          return (
            <button
              key={k}
              type="button"
              className={`qs-ai-ch-sw-btn${viewType === k ? ' on' : ''}`}
              disabled={disabled}
              aria-pressed={viewType === k}
              title={disabled ? 'Biểu đồ tròn chỉ dùng cho 1 chuỗi số liệu không âm có tổng > 0' : `Biểu đồ ${lb.toLowerCase()}`}
              onClick={() => changeType(k)}
            >
              <TypeIcon type={k} />
              {inModal && <span>{lb}</span>}
            </button>
          )
        })}
      </div>
      {!inModal && (
        <button
          type="button"
          className="qs-ai-ch-ext"
          title="Mở rộng biểu đồ"
          aria-label="Mở rộng biểu đồ"
          onClick={() => setExpanded(true)}
        >
          <ExpandIcon />
        </button>
      )}
    </div>
  )

  return (
    <div className="qs-ai-ch-card" role="figure" aria-label={chart.title}>
      <div className="qs-ai-ch-head">
        <div className="qs-ai-ch-titles">
          <b className="qs-ai-ch-title">{chart.title}</b>
          {chart.subtitle && <span className="qs-ai-ch-sub">{chart.subtitle}</span>}
        </div>
        {renderControls(false)}
      </div>

      <ChartBody
        chart={chart}
        viewType={viewType}
        big={false}
        activeIdx={activeIdx}
        activeSliceKey={activeSliceKey}
        onHover={setActiveIdx}
        onHoverSlice={key => setActiveSliceKey(key)}
        onLeave={clearHover}
        pieData={pieData}
      />

      {expanded && (
        <MrootPortal>
          <div className="qs-ai-ch-ov" role="presentation" onClick={e => { if (e.target === e.currentTarget) setExpanded(false) }}>
            <div className="qs-ai-ch-dlg" role="dialog" aria-modal="true" aria-label={chart.title}>
              <div className="qs-ai-ch-dlg-head">
                <div className="qs-ai-ch-titles">
                  <b className="qs-ai-ch-dlg-title">{chart.title}</b>
                  {chart.subtitle && <span className="qs-ai-ch-dlg-sub">{chart.subtitle}</span>}
                </div>
                <div className="qs-ai-ch-dlg-right">
                  {renderControls(true)}
                  <button type="button" className="qs-ai-ch-dlg-close" aria-label="Đóng" onClick={() => setExpanded(false)}>
                    <QsIcon name="x" size={14} stroke={2.4} />
                  </button>
                </div>
              </div>
              <div className="qs-ai-ch-dlg-body">
                <ChartBody
                  chart={chart}
                  viewType={viewType}
                  big
                  activeIdx={activeIdx}
                  activeSliceKey={activeSliceKey}
                  onHover={setActiveIdx}
                  onHoverSlice={key => setActiveSliceKey(key)}
                  onLeave={clearHover}
                  pieData={pieData}
                />
              </div>
            </div>
          </div>
        </MrootPortal>
      )}
    </div>
  )
}

export default function DezbotCharts({ charts }) {
  if (!Array.isArray(charts) || !charts.length) return null
  return (
    <div className="qs-ai-ch-list" role="group" aria-label="Biểu đồ thống kê">
      {charts.map((ch, i) => (
        <ChartCard key={ch.id || `${ch.title || 'ch'}-${i}`} chart={ch} />
      ))}
    </div>
  )
}
