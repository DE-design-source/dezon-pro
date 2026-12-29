import { useEffect, useRef, useState } from 'react'
import Icon from './Icon'

/* Nút tài khoản ở đầu trang: bấm mở bảng nhỏ có tên, công ty và Đăng xuất. Cùng cỡ với nút chuông.
   Props: name, company, onSignOut */
export default function UserMenu({ name, company, onSignOut }) {
  const [open, setOpen] = useState(false)
  const box = useRef(null)
  const btn = useRef(null)

  useEffect(() => {
    if (!open) return undefined
    const out = e => { if (box.current && !box.current.contains(e.target)) setOpen(false) }
    const esc = e => { if (e.key === 'Escape') { setOpen(false); btn.current.focus() } }
    document.addEventListener('mousedown', out)
    document.addEventListener('keydown', esc)
    return () => { document.removeEventListener('mousedown', out); document.removeEventListener('keydown', esc) }
  }, [open])

  return (
    <div className="bgn-user" ref={box}>
      <button type="button" ref={btn} className={'qs-top-btn icon' + (open ? ' on' : '')} title={'Tài khoản ' + name} aria-label={'Tài khoản ' + name} aria-expanded={open} onClick={() => setOpen(o => !o)}>
        <Icon name="user" size={15} />
      </button>
      {open && (
        <div className="bgn-user-dd">
          <div className="who"><b>{name}</b>{company && <small>{company}</small>}</div>
          <button type="button" onClick={() => { setOpen(false); onSignOut() }}><Icon name="logOut" size={15} />Đăng xuất</button>
        </div>
      )}
    </div>
  )
}
