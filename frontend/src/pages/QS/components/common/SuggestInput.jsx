import { useLayoutEffect, useRef, useState } from 'react'
import { qbNorm_ } from '../../lib/format.js'
import './common.css'

/* Ô gõ tự do có danh sách gợi ý (thay <input list> + <datalist>: khung gợi ý của trình duyệt không chỉnh được màu, thanh cuộn).
   Khác SearchSelect: giữ nguyên chữ người dùng gõ, không bắt chọn trong danh sách. Mở ra thấy đủ danh sách, gõ thì lọc
   (không phân biệt hoa thường / dấu); ↑ ↓ chọn, Enter lấy dòng đang sáng, Esc đóng. Thiếu chỗ phía dưới thì mở lên trên.
   Props: value, onChange(chuỗi), options (mảng chuỗi), onBlur; còn lại (placeholder, className...) chuyển cho <input>. */
export default function SuggestInput({ value, onChange, options, onBlur, ...rest }) {
  const [open, setOpen] = useState(false)
  const [typed, setTyped] = useState(false)   // đã gõ từ lúc mở: mới lọc theo chữ trong ô
  const [hi, setHi] = useState(-1)
  const [up, setUp] = useState(false)
  const inp = useRef(null)
  const pop = useRef(null)
  const list = useRef(null)
  const val = value == null ? '' : String(value)
  const nq = typed ? qbNorm_(val.trim()) : ''
  const all = options || []
  const rows = !open ? [] : (nq ? all.filter(o => qbNorm_(o).indexOf(nq) >= 0) : all)
  const show = open && rows.length > 0

  useLayoutEffect(() => {
    if (!show) return
    const r = inp.current.getBoundingClientRect(), h = pop.current.getBoundingClientRect().height + 8
    let top = 0, bot = window.innerHeight
    for (let p = inp.current.parentElement; p; p = p.parentElement) {
      if (/auto|scroll/.test(getComputedStyle(p).overflowY)) { const b = p.getBoundingClientRect(); top = Math.max(top, b.top); bot = Math.min(bot, b.bottom); break }
    }
    setUp(r.bottom + h > bot && r.top - h >= top)
  }, [show, rows.length])
  useLayoutEffect(() => {   // cuộn riêng khung gợi ý, không kéo theo cả trang
    const box = list.current, el = box && box.children[hi]
    if (!el) return
    if (el.offsetTop < box.scrollTop) box.scrollTop = el.offsetTop
    else if (el.offsetTop + el.offsetHeight > box.scrollTop + box.clientHeight) box.scrollTop = el.offsetTop + el.offsetHeight - box.clientHeight
  }, [hi, show])

  const moRa = () => { if (!open) { setTyped(false); setHi(all.indexOf(val)); setOpen(true) } }
  const pick = v => { onChange(v); setOpen(false) }
  function key(e) {
    if (e.nativeEvent.isComposing) return
    if (e.key === 'ArrowDown') { e.preventDefault(); if (!open) moRa(); else setHi(Math.min(rows.length - 1, hi + 1)) }
    else if (e.key === 'ArrowUp' && show) { e.preventDefault(); setHi(Math.max(0, hi - 1)) }
    else if (e.key === 'Enter' && show && rows[hi] !== undefined) { e.preventDefault(); pick(rows[hi]) }
    else if (e.key === 'Escape' && show) { e.stopPropagation(); setOpen(false) }
  }
  return (
    <div className={'qsc-ss qsc-sg' + (show ? ' open' : '') + (up ? ' up' : '')}>
      <input {...rest} ref={inp} value={val} autoComplete="off" role="combobox" aria-expanded={show} aria-autocomplete="list"
        onFocus={moRa} onClick={moRa} onKeyDown={key}
        onChange={e => { onChange(e.target.value); setTyped(true); setHi(-1); setOpen(true) }}
        onBlur={e => { setOpen(false); if (onBlur) onBlur(e) }} />
      {show && (
        <div className="qsc-ss-pop" ref={pop} onMouseDown={e => e.preventDefault()}>
          <div className="qsc-ss-list" role="listbox" ref={list}>
            {rows.map((o, i) => (
              <button key={o} type="button" role="option" tabIndex={-1} title={o} aria-selected={o === val}
                className={(i === hi ? 'hi' : '') + (o === val ? ' on' : '')} onMouseMove={() => { if (hi !== i) setHi(i) }} onClick={() => pick(o)}><span>{o}</span></button>
            ))}
          </div>
        </div>
      )}
    </div>
  )
}
