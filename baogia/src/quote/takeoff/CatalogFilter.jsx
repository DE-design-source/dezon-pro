import { useEffect, useRef } from 'react'
import Icon from './CatalogIcon'
import { FILTER_NONE } from './CatalogModel'

const flip = (list, v) => (list.includes(v) ? list.filter(x => x !== v) : [...list, v])

/* Bảng Bộ lọc mở cạnh phải cột danh mục, khung của Bộ lọc ở Bóc tách. Bấm ngoài hoặc Esc thì đóng.
   Props: nodes, brands, types ([[tên, số]]), value ({nodes, brands, types, fav}), onChange, anchorRef (nút mở), onClose */
export default function CatalogFilter({ nodes, brands, types, value, onChange, anchorRef, onClose }) {
  const ref = useRef(null)
  const close = useRef(onClose)
  close.current = onClose
  useEffect(() => {
    const down = e => {
      if (!ref.current.contains(e.target) && !(anchorRef.current && anchorRef.current.contains(e.target))) close.current()
    }
    const key = e => { if (e.key === 'Escape') { close.current(); if (anchorRef.current) anchorRef.current.focus() } }
    document.addEventListener('mousedown', down)
    document.addEventListener('keydown', key)
    return () => { document.removeEventListener('mousedown', down); document.removeEventListener('keydown', key) }
  }, [anchorRef])

  const section = (title, k, opts, none) => opts.length > 0 && (
    <div className="qs-bd-mod" role="group" aria-label={title}>
      <div className="qs-bd-mod-h">{title}</div>
      <div className="qs-bd-fchips bgt-cat-chips">
        {opts.map(([v, n]) => {
          const on = value[k].includes(v)
          return <button key={v} type="button" className={'qs-bd-fchip' + (on ? ' on' : '')} aria-pressed={on} onClick={() => onChange({ ...value, [k]: flip(value[k], v) })}>{v || none}<small>{n}</small></button>
        })}
      </div>
    </div>
  )
  return (
    <div className="qs-bd-pop" ref={ref} role="dialog" aria-label="Bộ lọc danh mục">
      <div className="qs-bd-pop-head">
        <span>Bộ lọc</span>
        <button type="button" className="qs-bd-pop-close" title="Đóng bộ lọc" aria-label="Đóng bộ lọc" onClick={onClose}><Icon name="x" size={18} /></button>
      </div>
      <div className="qs-bd-pop-body">
        <div className="qs-bd-pop-filters">
          {section('Hạng mục', 'nodes', nodes, 'Chưa xếp hạng mục')}
          {section('Thương hiệu', 'brands', brands, 'Chưa ghi thương hiệu')}
          {section('Loại sản phẩm', 'types', types, 'Chưa phân loại')}
        </div>
      </div>
      <div className="qs-bd-pop-foot">
        <button type="button" className="qs-modal-btn" onClick={() => onChange(FILTER_NONE)}>Xoá lọc</button>
        <button type="button" className="qs-modal-btn primary" onClick={onClose}>Xong</button>
      </div>
    </div>
  )
}
