import { useRef, useState } from 'react'
import { norm } from './gridModel'
import ToolIcon from './ToolIcon'
import ToolPop from './ToolPop'

const FLOORS = ['TẦNG HẦM', 'TẦNG LỬNG', 'TẦNG TRỆT', 'TẦNG 1', 'TẦNG 2', 'TẦNG 3', 'TẦNG 4', 'TẦNG 5', 'SÂN THƯỢNG', 'TẦNG MÁI', 'TUM THANG']

/* Nút "Tầng" kèm hộp chọn nhanh như GroupAdder bên Bóc tách. names: nhóm đã có (bấm thì chuyển sang nhóm đó) */
export default function ToolAddGroup({ names, onAdd }) {
  const btn = useRef(null)
  const [open, setOpen] = useState(false)
  const [text, setText] = useState('')
  const has = new Set(names.map(norm))
  const add = () => { const n = text.trim(); if (n) { onAdd(n); setText('') } }
  return (
    <>
      <button type="button" ref={btn} className={'qs-bd-add-group' + (open ? ' on' : '')} title="Thêm tầng / nhóm" aria-label="Thêm tầng / nhóm" aria-expanded={open} onClick={() => setOpen(o => !o)}><ToolIcon name="plusCircle" size={16} />Tầng</button>
      {open && (
        <ToolPop anchor={btn.current} width={430} className="bgt-adder" label="Thêm tầng / nhóm" onClose={() => setOpen(false)}>
          <div className="qs-bd-adder-chips">
            {FLOORS.map(n => { const on = has.has(norm(n)); return (
              <button type="button" key={n} className={'qs-bd-adder-chip' + (on ? ' has' : '')} title={on ? 'Đã có trong bảng, bấm để thêm sản phẩm vào đây' : 'Thêm vào bảng'} onClick={() => onAdd(n)}><ToolIcon name={on ? 'check' : 'plus'} size={12} />{n}</button>
            ) })}
          </div>
          <div className="qs-bd-adder-custom">
            <input autoFocus value={text} maxLength={100} placeholder="Tên tầng khác..." aria-label="Tên tầng khác" onChange={e => setText(e.target.value)} onKeyDown={e => { if (e.key === 'Enter') add() }} />
            <button type="button" onClick={add}><ToolIcon name="plus" size={14} />Thêm</button>
          </div>
          <p className="qs-bd-adder-hint">Nhóm chỉ được lưu khi có ít nhất 1 dòng.</p>
        </ToolPop>
      )}
    </>
  )
}
