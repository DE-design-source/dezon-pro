import { useEffect, useRef, useState } from 'react'
import QsIcon from '../common/QsIcon'
import { CT_GROUPS, ctTypeTen } from '../../lib/companyTypes'

/* Ô chọn hạng mục công ty có nút "+" ở mỗi nhóm (ô <select> không đặt được nút): value = khoá hạng mục, onPick(khoá),
   onAdd(khoá nhóm) (tuỳ chọn) mở form thêm loại vào nhóm đó, note(khoá) = chữ phụ sau tên (vd "trần riêng"). Đóng bằng Esc / bấm ra ngoài.
   onEdit(khoá) (tuỳ chọn): nút sửa ở mỗi dòng; onDel(khoá) (tuỳ chọn): nút xoá, chỉ ở loại tự thêm. */
export default function TypePicker({ value, onPick, onAdd, onEdit, onDel, note, disabled }) {
  const [open, setOpen] = useState(false)
  const box = useRef(null)
  useEffect(() => {
    if (!open) return undefined
    const out = e => { if (box.current && !box.current.contains(e.target)) setOpen(false) }
    const esc = e => { if (e.key === 'Escape') { e.stopPropagation(); setOpen(false) } }
    document.addEventListener('mousedown', out)
    document.addEventListener('keydown', esc, true)
    return () => { document.removeEventListener('mousedown', out); document.removeEventListener('keydown', esc, true) }
  }, [open])
  return (
    <div className="qsco-tp" ref={box}>
      <button type="button" className={'qsco-tp-btn' + (open ? ' on' : '')} disabled={disabled} aria-haspopup="listbox" aria-expanded={open}
        onClick={() => setOpen(o => !o)}>
        <span>{ctTypeTen(value)}</span><QsIcon name="down" size={12} />
      </button>
      {open ? (
        <div className="qsco-tp-list" role="listbox">
          {CT_GROUPS.map(g => (
            <div key={g.key} className="qsco-tp-grp">
              <div className="qsco-tp-g">
                <span>{g.ten}</span>
                {onAdd ? (
                  <button type="button" className="qsco-tp-add" title={'Thêm loại vào nhóm ' + g.ten} aria-label={'Thêm loại vào nhóm ' + g.ten}
                    onClick={() => { setOpen(false); onAdd(g.key) }}><QsIcon name="plus" size={11} /></button>
                ) : null}
              </div>
              {g.items.map(([k, ten, custom]) => (
                <div key={k} className={'qsco-tp-r' + (k === value ? ' on' : '')}>
                  <button type="button" role="option" aria-selected={k === value} className={'qsco-tp-i' + (k === value ? ' on' : '')}
                    onClick={() => { setOpen(false); onPick(k) }}>
                    <span>{ten}</span>{note && note(k) ? <i>{note(k)}</i> : null}
                  </button>
                  {onEdit ? (
                    <button type="button" className="qsco-tp-ic" title={'Sửa loại ' + ten} aria-label={'Sửa loại ' + ten}
                      onClick={e => { e.stopPropagation(); setOpen(false); onEdit(k) }}><QsIcon name="edit" size={12} /></button>
                  ) : null}
                  {onDel && custom ? (
                    <button type="button" className="qsco-tp-ic del" title={'Xoá loại ' + ten} aria-label={'Xoá loại ' + ten}
                      onClick={e => { e.stopPropagation(); setOpen(false); onDel(k) }}><QsIcon name="trash" size={12} /></button>
                  ) : null}
                </div>
              ))}
            </div>
          ))}
        </div>
      ) : null}
    </div>
  )
}
