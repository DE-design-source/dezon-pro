import { useEffect, useRef, useState } from 'react'
import { HOUR_LABELS, DAYCOL_ROW_HEIGHT, GRID_HEIGHT, GRID_START } from '../../../data/lichData'
import { dowShort, hmToMin, minToHM, minToTop, topToMin, parseISO } from '../lib/lichDate'
import { eventColor, evDay, evKey, isPast } from '../useCalendar'

const DRAG_THRESHOLD = 4
const SNAP_PX = 20 // bước 30 phút
const COMPACT_MAX_H = 20
const DAY_MIN = 24 * 60

const snap = v => Math.round(v / SNAP_PX) * SNAP_PX
const isTimed = ev => !ev.allDay && !!ev.start
const isWeekend = iso => { const d = parseISO(iso).getDay(); return d === 0 || d === 6 }

/* Phút bắt đầu / kết thúc của sự kiện có giờ (thiếu giờ kết thúc thì coi như 1 giờ) */
function spanOf(ev) {
  const s = hmToMin(ev.start)
  let e = ev.end ? hmToMin(ev.end) : s + 60
  if (!(e > s)) e = s + 30
  return [s, Math.min(DAY_MIN, e)]
}
function placeOf(ev) {
  const [s, e] = spanOf(ev)
  const top = minToTop(s)
  return { top, height: Math.max(SNAP_PX, minToTop(e) - top) }
}

/* Xếp các sự kiện trùng giờ trong một ngày thành các cột song song để không che chữ nhau */
function layoutOverlaps(items) {
  const sorted = [...items].sort((a, b) => a.top - b.top || b.height - a.height)
  const out = {}
  let cluster = [], colEnds = [], clusterEnd = -1
  const flush = () => {
    cluster.forEach(c => { out[c.key] = { col: c.col, cols: colEnds.length } })
    cluster = []; colEnds = []
  }
  sorted.forEach(it => {
    if (it.top >= clusterEnd) flush()
    let col = colEnds.findIndex(end => end <= it.top)
    if (col === -1) { col = colEnds.length; colEnds.push(0) }
    colEnds[col] = it.top + it.height
    cluster.push({ key: it.key, col })
    clusterEnd = Math.max(clusterEnd, it.top + it.height)
  })
  flush()
  return out
}

function overlapStyle(pos) {
  if (!pos || pos.cols < 2) return {}
  const w = `(100% - 8px) / ${pos.cols}`
  return { left: `calc(4px + ${w} * ${pos.col})`, right: 'auto', width: `calc(${w} - 2px)` }
}

const durLabel = dur => (dur >= 60 ? Math.floor(dur / 60) + ' giờ' + (dur % 60 ? ' ' + (dur % 60) + ' phút' : '') : dur + ' phút')

/*
 * Lưới Tuần / Ngày. days = mảng ngày ISO đang hiện (7 ngày hoặc 1 ngày), events = sự kiện máy chủ (đã lọc theo sidebar),
 * busy = khối bận của đồng nghiệp [{key, date, start, end, allDay, color, name}].
 * Kéo thả / kéo mép chỉ đổi vị trí trên màn hình; thả chuột mới gọi onMove(ev, {date, start, end}). Chỉ sự kiện canEdit kéo được.
 * draft = khối "Sự kiện mới" đang tạo nhanh {date, top, height, title}; onSlotSelect({date, top, height, rect}) khi bấm / kéo chỗ trống.
 */
export default function WeekView({ hidden, days, today, now, events, busy = [], onMove, onOpenDetail, onGotoDay, draft, onSlotSelect, onDraftChange }) {
  const colRefs = useRef([])
  const scrollRef = useRef(null)
  /* Lưới 24h: mở ra cuộn sẵn tới 7:00 (giờ làm việc), như lịch macOS */
  useEffect(() => {
    if (!hidden && scrollRef.current) scrollRef.current.scrollTop = (7 - GRID_START) * DAYCOL_ROW_HEIGHT
  }, [hidden])
  const [drag, setDrag] = useState(null) // sự kiện đang kéo: {key, date, top, height}
  const [dropIdx, setDropIdx] = useState(-1)
  const [tooltip, setTooltip] = useState(null)
  const [sel, setSel] = useState(null) // khung giờ đang kéo chọn trên chỗ trống: {date, top, height}

  const colIndexAt = clientX => {
    for (let i = 0; i < days.length; i++) {
      const c = colRefs.current[i]
      if (!c) continue
      const r = c.getBoundingClientRect()
      if (clientX >= r.left && clientX < r.right) return i
    }
    return -1
  }
  const scaleOf = el => GRID_HEIGHT / (el.getBoundingClientRect().height || GRID_HEIGHT) // px màn hình (có zoom) -> px của lưới

  /* ---- Bấm / kéo vào chỗ trống để tạo sự kiện (mặc định 30 phút, kéo để chọn dài hơn) ---- */
  function startSelect(e, date) {
    if (!onSlotSelect || e.button !== 0 || e.target.closest('.lc-cal-event')) return
    e.preventDefault()
    const col = e.currentTarget
    const r = col.getBoundingClientRect()
    const scale = scaleOf(col)
    const yAt = clientY => Math.max(0, Math.min(GRID_HEIGHT - 1, (clientY - r.top) * scale))
    const a = Math.floor(yAt(e.clientY) / SNAP_PX) * SNAP_PX
    let cur = { date, top: a, height: SNAP_PX }
    setSel(cur)
    function onMoveSel(me) {
      const b = Math.floor(yAt(me.clientY) / SNAP_PX) * SNAP_PX
      cur = { date, top: Math.min(a, b), height: Math.abs(b - a) + SNAP_PX }
      setSel(cur)
    }
    function onUp() {
      document.removeEventListener('mousemove', onMoveSel)
      document.removeEventListener('mouseup', onUp)
      setSel(null)
      const rect = { left: r.left, right: r.right, top: r.top + cur.top / scale, bottom: r.top + (cur.top + cur.height) / scale }
      onSlotSelect({ ...cur, rect })
    }
    document.addEventListener('mousemove', onMoveSel)
    document.addEventListener('mouseup', onUp)
  }
  const shownDraft = sel || draft

  /* ---- Khối "Sự kiện mới" đang tạo nhanh: kéo mép trên / dưới để giãn giờ, kéo thân để dời giờ / sang ngày khác ---- */
  function editDraft(e, mode) {
    if (!draft || !onDraftChange || e.button !== 0) return
    e.preventDefault()
    e.stopPropagation()
    const col0 = colRefs.current[days.indexOf(draft.date)]
    if (!col0) return
    const scale = scaleOf(col0)
    const startY = e.clientY
    const top0 = draft.top, bottom0 = draft.top + draft.height
    let moved = false
    function onMoveDraft(me) {
      const dy = (me.clientY - startY) * scale
      if (!moved && Math.abs(me.clientY - startY) < DRAG_THRESHOLD && Math.abs(me.clientX - e.clientX) < DRAG_THRESHOLD) return
      moved = true
      let patch
      if (mode === 'top') {
        const top = Math.max(0, Math.min(bottom0 - SNAP_PX, snap(top0 + dy)))
        patch = { top, height: bottom0 - top }
      } else if (mode === 'bottom') {
        patch = { height: Math.max(top0 + SNAP_PX, Math.min(GRID_HEIGHT, snap(bottom0 + dy))) - top0 }
      } else {
        const h = bottom0 - top0
        patch = { top: Math.max(0, Math.min(GRID_HEIGHT - h, snap(top0 + dy))) }
        const i = colIndexAt(me.clientX)
        if (i !== -1) patch.date = days[i]
      }
      onDraftChange(patch)
      const t = patch.top != null ? patch.top : top0
      const b = t + (patch.height != null ? patch.height : (mode === 'move' ? bottom0 - top0 : bottom0 - t))
      setTooltip({ text: minToHM(topToMin(t)) + '–' + minToHM(topToMin(b)), x: me.clientX + 16, y: me.clientY - 12 })
    }
    function onUp() {
      document.removeEventListener('mousemove', onMoveDraft)
      document.removeEventListener('mouseup', onUp)
      document.body.style.cursor = ''
      setTooltip(null)
    }
    document.body.style.cursor = mode === 'move' ? 'grabbing' : 'ns-resize'
    document.addEventListener('mousemove', onMoveDraft)
    document.addEventListener('mouseup', onUp)
  }

  /* ---- Kéo thả sự kiện để đổi ngày/giờ; bấm (không kéo) thì mở chi tiết ---- */
  function startDrag(e, ev, pos) {
    if (e.button !== 0) return
    e.preventDefault()
    const el = e.currentTarget
    const movable = !!onMove && !!ev.canEdit
    const startX = e.clientX, startY = e.clientY
    const scale = scaleOf(el.parentElement)
    const [s0, e0] = spanOf(ev)
    const dur = e0 - s0
    const day0 = evDay(ev)
    let cur = null

    function onMoveDrag(me) {
      if (!cur && (!movable || (Math.abs(me.clientX - startX) < DRAG_THRESHOLD && Math.abs(me.clientY - startY) < DRAG_THRESHOLD))) return
      const top = Math.max(0, Math.min(GRID_HEIGHT - pos.height, snap(pos.top + (me.clientY - startY) * scale)))
      const i = colIndexAt(me.clientX)
      setDropIdx(i)
      cur = { key: evKey(ev), date: i !== -1 ? days[i] : (cur ? cur.date : day0), top, height: pos.height }
      setDrag(cur)
      const sm = topToMin(top)
      setTooltip({ text: dowShort(cur.date) + ' · ' + minToHM(sm) + '–' + minToHM(Math.min(DAY_MIN, sm + dur)), x: me.clientX + 16, y: me.clientY - 12 })
    }
    function onUp() {
      document.removeEventListener('mousemove', onMoveDrag)
      document.removeEventListener('mouseup', onUp)
      setTooltip(null)
      setDropIdx(-1)
      setDrag(null)
      if (!cur) { onOpenDetail(ev, el.getBoundingClientRect()); return }
      const sm = topToMin(cur.top)
      const start = minToHM(sm), end = minToHM(Math.min(DAY_MIN, sm + dur))
      if (cur.date !== day0 || start !== ev.start || end !== ev.end) onMove(ev, { date: cur.date, start, end })
    }
    document.addEventListener('mousemove', onMoveDrag)
    document.addEventListener('mouseup', onUp)
  }

  /* ---- Kéo mép trên/dưới sự kiện để đổi giờ bắt đầu / kết thúc ---- */
  function startResize(e, ev, pos, edge) {
    if (e.button !== 0) return
    e.preventDefault()
    e.stopPropagation()
    const startY = e.clientY
    const scale = scaleOf(e.currentTarget.parentElement.parentElement)
    const startTop = pos.top
    const startBottom = pos.top + pos.height
    const day0 = evDay(ev)
    let cur = null

    function onMoveRz(me) {
      const dy = (me.clientY - startY) * scale
      if (!cur && Math.abs(me.clientY - startY) < DRAG_THRESHOLD) return
      let top = startTop, bottom = startBottom
      if (edge === 'top') top = Math.max(0, Math.min(startBottom - SNAP_PX, snap(startTop + dy)))
      else bottom = Math.max(startTop + SNAP_PX, Math.min(GRID_HEIGHT, snap(startBottom + dy)))
      cur = { key: evKey(ev), date: day0, top, height: bottom - top }
      setDrag(cur)
      const sm = topToMin(top), em = topToMin(bottom)
      setTooltip({ text: minToHM(sm) + '–' + minToHM(em) + ' · ' + durLabel(em - sm), x: me.clientX + 16, y: me.clientY - 12 })
    }
    function onUp() {
      document.removeEventListener('mousemove', onMoveRz)
      document.removeEventListener('mouseup', onUp)
      document.body.style.cursor = ''
      setTooltip(null)
      setDrag(null)
      if (!cur) return
      const start = minToHM(topToMin(cur.top)), end = minToHM(topToMin(cur.top + cur.height))
      if (start !== ev.start || end !== ev.end) onMove(ev, { date: day0, start, end })
    }
    document.body.style.cursor = 'ns-resize'
    document.addEventListener('mousemove', onMoveRz)
    document.addEventListener('mouseup', onUp)
  }

  const cols = `repeat(${days.length},1fr)`
  const allDayEvents = events.filter(ev => !isTimed(ev) && days.includes(evDay(ev)))
  const allDayBusy = busy.filter(b => (b.allDay || !b.start) && days.includes(b.date))
  const timed = events.filter(isTimed)

  /* vạch giờ hiện tại theo giờ thật — nhãn giờ trùng chỗ thì ẩn, như lịch macOS */
  const nowMin = now.getHours() * 60 + now.getMinutes()
  const nowTop = Math.round(minToTop(nowMin))
  const showNow = days.includes(today)

  return (
    <div className="lc-cal-wk" style={{ display: hidden ? 'none' : 'flex' }}>
      <div className="lc-cal-wk-head">
        <div className="lc-cal-gutter" />
        <div className="lc-cal-wk-days" style={{ gridTemplateColumns: cols }}>
          {days.map(d => (
            <button type="button" key={d} className={`lc-cal-wk-day${d === today ? ' today' : ''}${isWeekend(d) ? ' weekend' : ''}`}
              title={onGotoDay && days.length > 1 ? 'Xem ngày ' + parseISO(d).getDate() : undefined}
              onClick={onGotoDay && days.length > 1 ? () => onGotoDay(d) : undefined}>
              <span className="lc-dow">{dowShort(d)}</span>
              <span className="lc-num">{parseISO(d).getDate()}</span>
            </button>
          ))}
        </div>
      </div>

      {(allDayEvents.length > 0 || allDayBusy.length > 0) && (
        <div className="lc-cal-wk-allday">
          <div className="lc-cal-gutter lc-cal-allday-lbl">Cả ngày</div>
          <div className="lc-cal-wk-days" style={{ gridTemplateColumns: cols }}>
            {days.map(d => (
              <div key={d} className="lc-cal-allday-col">
                {allDayEvents.filter(ev => evDay(ev) === d).map(ev => (
                  <button type="button" key={evKey(ev)} className={`lc-cal-event lc-cal-allday-chip${isPast(ev, now) ? ' past' : ''}`} data-evkey={evKey(ev)} style={{ '--ev-c': eventColor(ev) }}
                    onClick={e => onOpenDetail(ev, e.currentTarget.getBoundingClientRect())}>
                    <span className="lc-t">{ev.title}</span>
                    {ev.source === 'sales' && <span className="lc-cal-ev-tag">Kinh doanh</span>}
                  </button>
                ))}
                {allDayBusy.filter(b => b.date === d).map(b => (
                  <div key={b.key} className="lc-cal-busy-chip" style={{ '--ev-c': b.color }} title={'Bận cả ngày · ' + b.name}>Bận · {b.name}</div>
                ))}
              </div>
            ))}
          </div>
        </div>
      )}

      <div className="lc-cal-wk-scroll" ref={scrollRef}>
        <div className="lc-cal-gutter lc-cal-hours" style={{ height: GRID_HEIGHT }}>
          {HOUR_LABELS.filter(([top]) => !showNow || Math.abs(top + 6 - nowTop) > 14).map(([top, label]) => {
            const [h, ap] = label.split(' ')
            return <div key={label} className="lc-hr" style={{ top }}>{h}<small>{ap}</small></div>
          })}
          {showNow && <div className="lc-now-pill" style={{ top: nowTop }}>{minToHM(nowMin)}</div>}
        </div>
        <div className="lc-cal-wk-grid" style={{ gridTemplateColumns: cols, height: GRID_HEIGHT }}>
          {/* vạch giờ hiện tại */}
          {showNow && <div className="lc-now-line" style={{ top: nowTop }} />}

          {days.map((d, i) => {
            const items = timed
              .filter(ev => evDay(ev) === d && !(drag && drag.key === evKey(ev)))
              .map(ev => ({ ev, key: evKey(ev), ...placeOf(ev) }))
            if (drag && drag.date === d) {
              const ev = timed.find(x => evKey(x) === drag.key)
              if (ev) items.push({ ev, key: drag.key, top: drag.top, height: drag.height })
            }
            const overlaps = layoutOverlaps(items)
            const dayBusy = busy.filter(b => b.date === d && !b.allDay && b.start)
            return (
              <div
                key={d}
                ref={el => { colRefs.current[i] = el }}
                className={`lc-cal-daycol${dropIdx === i ? ' drop-target' : ''}${isWeekend(d) ? ' weekend' : ''}${d === today ? ' today' : ''}`}
                data-date={d}
                onMouseDown={e => startSelect(e, d)}
              >
                {d === today && <div className="lc-now-today" style={{ top: nowTop }} />}
                {dayBusy.map(b => {
                  const p = placeOf(b)
                  return (
                    <div key={b.key} className={`lc-cal-busy${p.height <= COMPACT_MAX_H ? ' compact' : ''}`} style={{ '--ev-c': b.color, top: p.top + 'px', height: p.height + 'px' }}>
                      <span>Bận · {b.name}</span>
                    </div>
                  )
                })}
                {shownDraft && shownDraft.date === d && (
                  <div className={`lc-cal-event lc-draft${shownDraft.height <= COMPACT_MAX_H ? ' compact' : ''}`} style={{ '--ev-c': 'var(--primary)', top: shownDraft.top + 'px', height: shownDraft.height + 'px', cursor: sel ? 'default' : 'grab' }}
                    title={sel ? undefined : 'Kéo để dời giờ, kéo mép trên / dưới để đổi thời lượng'}
                    onMouseDown={e => editDraft(e, 'move')}>
                    <div className="lc-t">{(shownDraft.title || '').trim() || 'Sự kiện mới'}</div>
                    <div className="lc-s">{minToHM(topToMin(shownDraft.top))} - {minToHM(topToMin(shownDraft.top + shownDraft.height))}</div>
                    {!sel && <>
                      <div className="lc-cal-resize top" title="Kéo để đổi giờ bắt đầu" onMouseDown={e => editDraft(e, 'top')} />
                      <div className="lc-cal-resize bottom" title="Kéo để đổi giờ kết thúc" onMouseDown={e => editDraft(e, 'bottom')} />
                    </>}
                  </div>
                )}
                {items.map(({ ev, key, top, height }) => {
                  const compact = height <= COMPACT_MAX_H
                  const movable = !!onMove && !!ev.canEdit
                  const dragging = drag && drag.key === key
                  const sm = dragging ? topToMin(top) : hmToMin(ev.start)
                  const em = dragging ? topToMin(top + height) : spanOf(ev)[1]
                  const sub = compact ? minToHM(sm) : minToHM(sm) + ' - ' + minToHM(em) + (ev.room ? ' · ' + ev.room : ev.place ? ' · ' + ev.place : '')
                  return (
                    <div
                      key={key}
                      data-evkey={key}
                      className={`lc-cal-event${compact ? ' compact' : ''}${dragging ? ' dragging' : ''}${ev.source === 'sales' ? ' sales' : ''}${!dragging && isPast(ev, now) ? ' past' : ''}`}
                      data-cal={ev.calendar}
                      title={ev.title}
                      style={{ '--ev-c': eventColor(ev), top: top + 'px', height: height + 'px', ...overlapStyle(overlaps[key]), cursor: movable ? 'grab' : 'pointer' }}
                      onMouseDown={e => startDrag(e, ev, { top, height })}
                    >
                      <div className="lc-t">{ev.source === 'sales' && <span className="lc-cal-ev-tag">Kinh doanh</span>}{ev.title}</div>
                      <div className="lc-s">{sub}</div>
                      {movable && <>
                        <div className="lc-cal-resize top" title="Kéo để đổi giờ bắt đầu" onMouseDown={e => startResize(e, ev, { top, height }, 'top')} />
                        <div className="lc-cal-resize bottom" title="Kéo để đổi giờ kết thúc" onMouseDown={e => startResize(e, ev, { top, height }, 'bottom')} />
                      </>}
                    </div>
                  )
                })}
              </div>
            )
          })}

          {/* đường kẻ giờ */}
          <div className="lc-cal-hourlines" />
        </div>
      </div>

      {tooltip && <div className="lc-cal-drag-tooltip" style={{ left: tooltip.x + 'px', top: tooltip.y + 'px' }}>{tooltip.text}</div>}
    </div>
  )
}
