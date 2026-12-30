import { useRef, useState } from 'react'
import { isLocked } from './gridModel'
import { colCls, pinAt, pinCls } from './GridRow'
import ToolIcon from './ToolIcon'

/* Hàng tiêu đề: bấm chọn cả cột, nút phễu lọc / sắp xếp, kéo mép phải đổi rộng (bấm đúp: về rộng mặc định), kéo tiêu đề sang chỗ khác để đổi thứ tự cột.
   Props: cols, pins (pinPlan), w ({khoá: px}), marks (khoá cột đang lọc / sắp xếp), sort, onSelect(i, shift), onFilter(col, nút), onWidth(khoá, px | null), onMove(khoá, khoá đích, đứng trước) */
export default function GridHead({ cols, pins, w, marks, sort, onSelect, onFilter, onWidth, onMove }) {
  const row = useRef(null)
  const [drop, setDrop] = useState(null)

  const drag = (e, move, up) => {
    const end = ev => { document.removeEventListener('mousemove', move, true); document.removeEventListener('mouseup', end, true); up(ev) }
    document.addEventListener('mousemove', move, true)
    document.addEventListener('mouseup', end, true)
  }
  function resize(e, key) {
    if (e.button) return
    e.preventDefault(); e.stopPropagation()
    const th = e.currentTarget.closest('th'), scale = th.getBoundingClientRect().width / th.offsetWidth || 1, x0 = e.clientX, w0 = w[key]
    drag(e, ev => { if (Math.abs(ev.clientX - x0) > 2) onWidth(key, Math.max(60, Math.min(900, Math.round(w0 + (ev.clientX - x0) / scale)))) }, () => {})
  }
  function move(e, c) {
    if (e.button || isLocked(c)) return
    const x0 = e.clientX
    let to = null, on = false
    drag(e, ev => {
      if (!on && Math.abs(ev.clientX - x0) < 6) return
      on = true
      const el = document.elementFromPoint(ev.clientX, ev.clientY), th = el && el.closest('th[data-ck]')
      to = null
      if (th && row.current.contains(th) && th.dataset.ck !== c.key && th.dataset.ck !== 'stt') {
        const r = th.getBoundingClientRect()
        to = { key: th.dataset.ck, before: ev.clientX < r.left + r.width / 2 }
      }
      setDrop({ from: c.key, ...to })
    }, () => { setDrop(null); if (to) onMove(c.key, to.key, to.before) })
  }
  const dropCls = k => (!drop ? '' : k === drop.from ? ' bgt-moving' : k === drop.key ? (drop.before ? ' bgt-dropl' : ' bgt-dropr') : '')
  return (
    <thead>
      <tr className="qs-bd-labels" ref={row}>
        {cols.map((c, i) => (
          <th key={c.key} data-ck={c.key} style={pinAt(pins, i)} className={colCls(c) + pinCls(pins, i) + (marks.has(c.key) ? ' bgt-mark' : '') + dropCls(c.key)} aria-sort={sort && sort.key === c.key ? (sort.dir > 0 ? 'ascending' : 'descending') : undefined}
            onMouseDown={e => { onSelect(i, e); move(e, c) }}>
            <span className="qs-tk-thlbl" title={c.label}>{c.label}</span>
            {c.key !== 'image' && (
              <button type="button" className="bgt-thf" title={'Lọc / sắp xếp cột ' + c.label} aria-label={'Lọc / sắp xếp cột ' + c.label} onMouseDown={e => e.stopPropagation()} onClick={e => onFilter(c, e.currentTarget)}>
                <ToolIcon name={sort && sort.key === c.key ? (sort.dir > 0 ? 'sortAsc' : 'sortDesc') : 'filter'} size={12} /></button>
            )}
            <span className="bgt-rsz" title="Kéo để đổi độ rộng cột, bấm đúp để về mặc định" onMouseDown={e => resize(e, c.key)} onDoubleClick={e => { e.stopPropagation(); onWidth(c.key, null) }} />
          </th>
        ))}
      </tr>
    </thead>
  )
}
