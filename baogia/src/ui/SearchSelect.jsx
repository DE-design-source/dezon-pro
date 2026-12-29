import { useEffect, useRef, useState } from 'react'
import Icon from './Icon'
import { qbNorm_ } from '../lib/format'

/* Ô chọn 1 giá trị, gõ để tìm (không phân biệt hoa thường / dấu): ↑ ↓ chọn, Enter lấy, Esc đóng.
   Props: value, options [[giá trị, nhãn]], onChange(v), className, noteOf(v) = chữ phụ ở cuối dòng, chỉ để xem */
export default function SearchSelect({ value, options, onChange, className, noteOf }) {
  const [open, setOpen] = useState(false)
  const [q, setQ] = useState('')
  const [hi, setHi] = useState(0)
  const box = useRef(null)
  const inp = useRef(null)
  const listRef = useRef(null)
  useEffect(() => {
    if (!open) return undefined
    const down = e => { if (box.current && !box.current.contains(e.target)) { setOpen(false); setQ('') } }
    document.addEventListener('mousedown', down)
    return () => document.removeEventListener('mousedown', down)
  }, [open])
  const nq = qbNorm_(q.trim())
  const rows = nq ? options.filter(o => qbNorm_(o[1]).includes(nq)) : options
  const cur = Math.min(Math.max(hi, 0), rows.length - 1)
  useEffect(() => {   // giữ dòng đang sáng trong khung khi dùng phím mũi tên
    const el = listRef.current && listRef.current.children[cur]
    if (el) el.scrollIntoView({ block: 'nearest' })
  }, [cur, open])
  const pick = v => { onChange(v); setOpen(false); setQ(''); if (inp.current) inp.current.blur() }
  function key(e) {
    if (e.key === 'ArrowDown') { e.preventDefault(); if (!open) setOpen(true); setHi(Math.min(rows.length - 1, cur + 1)) }
    else if (e.key === 'ArrowUp') { e.preventDefault(); setHi(Math.max(0, cur - 1)) }
    else if (e.key === 'Enter') { e.preventDefault(); if (open && rows[cur]) pick(rows[cur][0]) }
    else if (e.key === 'Escape' && open) { e.stopPropagation(); setOpen(false); setQ('') }
  }
  const sel = options.find(o => o[0] === value)
  const label = sel ? sel[1] : value || ''
  return (
    <div className={'qsc-ss' + (open ? ' open' : '') + (value ? ' has' : '') + (className ? ' ' + className : '')} ref={box}>
      <div className="qsc-ss-in" onMouseDown={e => { if (e.target !== inp.current) { e.preventDefault(); if (inp.current) inp.current.focus() } }}>
        <Icon name="search" size={13} />
        <input ref={inp} value={open ? q : label} placeholder={label || 'Chọn - gõ để tìm'}
          onFocus={() => { setOpen(true); setHi(0) }} onChange={e => { setQ(e.target.value); setOpen(true); setHi(0) }} onKeyDown={key} />
        <Icon name="chevronDown" size={13} />
      </div>
      {open && (
        <div className="qsc-ss-pop">
          <div className="qsc-ss-list" role="listbox" ref={listRef}>
            {rows.map(([v, lb], i) => {
              const on = v === value
              return (
                <button key={v} type="button" role="option" aria-selected={on} className={(i === cur ? 'hi' : '') + (on ? ' on' : '')}
                  onMouseEnter={() => setHi(i)} onMouseDown={e => e.preventDefault()} onClick={() => pick(v)}>
                  <span>{lb}</span>{noteOf ? <small className="nt">{noteOf(v)}</small> : null}{on && <Icon name="check" size={12} />}
                </button>
              )
            })}
            {!rows.length && <div className="none">Không có kết quả khớp "{q.trim()}"</div>}
          </div>
        </div>
      )}
    </div>
  )
}
