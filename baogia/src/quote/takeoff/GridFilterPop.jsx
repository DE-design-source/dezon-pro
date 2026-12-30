import { useMemo, useState } from 'react'
import { money } from '../../lib/format'
import ToolIcon from './ToolIcon'
import ToolPop from './ToolPop'
import { NUMS, cellText, norm } from './gridModel'

/* Lọc / sắp xếp 1 cột, mở từ nút phễu ở tiêu đề (như ColFilterPop bên Bóc tách).
   Props: anchor, col, rows, value (giá trị đang lọc, undefined = không lọc), sorted, onSort(dir | 0), onFilter(giá trị | undefined), onHide (null = cột không ẩn được), onClose */
export default function GridFilterPop({ anchor, col, rows, value, sorted, onSort, onFilter, onHide, onClose }) {
  const [q, setQ] = useState('')
  const vals = useMemo(() => {
    const n = new Map()
    if (col.key !== 'stt') rows.forEach(r => { const v = cellText(r, col); n.set(v, (n.get(v) || 0) + 1) })
    const num = NUMS.includes(col.key), raw = v => Number(String(v).replace(/\./g, '').replace(',', '.'))
    return [...n].sort(([a], [b]) => !a - !b || (num ? raw(a) - raw(b) : 0) || a.localeCompare(b, 'vi', { numeric: true }))
  }, [rows, col])
  const run = fn => () => { onClose(); fn() }
  const Item = ({ icon, onClick, children }) => <button type="button" className="bgt-fpa" onClick={run(onClick)}><ToolIcon name={icon} size={15} />{children}</button>
  const list = vals.filter(([v]) => norm(v).includes(norm(q)))
  return (
    <ToolPop anchor={anchor} width={280} label={'Lọc cột ' + col.label} onClose={onClose}>
      <div className="bgt-fhdr">{col.label}</div>
      {Item({ icon: 'sortAsc', onClick: () => onSort(1), children: 'Sắp xếp tăng dần' })}
      {Item({ icon: 'sortDesc', onClick: () => onSort(-1), children: 'Sắp xếp giảm dần' })}
      {sorted && Item({ icon: 'x', onClick: () => onSort(0), children: 'Bỏ sắp xếp' })}
      {onHide && Item({ icon: 'minus', onClick: onHide, children: 'Ẩn cột này' })}
      {col.key !== 'stt' && <>
        <div className="bgt-fsep" />
        <div className="bgt-fhdr sm">Lọc giá trị</div>
        <input className="bgt-fsearch" autoFocus placeholder="Tìm giá trị…" aria-label={'Tìm giá trị trong cột ' + col.label} value={q} onChange={e => setQ(e.target.value)} />
        <div className="bgt-fitems">
          <button type="button" className={'bgt-fi all' + (value === undefined ? ' on' : '')} onClick={run(() => onFilter(undefined))}>Tất cả ({money(rows.length)})</button>
          {list.map(([v, n]) => <button type="button" key={v} className={'bgt-fi' + (value === v ? ' on' : '')} onClick={run(() => onFilter(v))}>{v || '(trống)'} <span>({n})</span></button>)}
          {!list.length && <div className="bgt-fnone">Không có giá trị phù hợp</div>}
        </div>
      </>}
    </ToolPop>
  )
}
