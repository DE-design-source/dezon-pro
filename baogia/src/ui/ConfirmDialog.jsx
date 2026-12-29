import { useEffect, useRef } from 'react'
import Icon from './Icon'
import { MrootPortal } from './Mroot'

/* Hộp xác nhận / báo lỗi. Mở qua qsConfirm()/qsAlert() (dialogs.js).
   Props: opts = {title, note, ok, huy, nguyHiem, chiBao}; onDone(bool).
   Esc / bấm ra ngoài = false, Enter = true; nút đồng ý được focus sẵn. */
export default function ConfirmDialog({ opts, onDone }) {
  const o = opts || {}
  const okRef = useRef(null)
  const doneRef = useRef(onDone)
  doneRef.current = onDone

  useEffect(() => {
    const key = e => {
      if (e.key === 'Escape') doneRef.current(false)
      if (e.key === 'Enter') { e.preventDefault(); doneRef.current(true) }
    }
    document.addEventListener('keydown', key)
    if (okRef.current) okRef.current.focus()
    return () => document.removeEventListener('keydown', key)
  }, [])

  return (
    <MrootPortal>
      <div className="qsc-ov" onClick={e => { if (e.target === e.currentTarget) onDone(false) }}>
        <div className={`qsc-dlg qsc-xn${o.nguyHiem ? ' red' : ''}`} role="alertdialog" aria-modal="true">
          <div className="qsc-xn-h">
            <Icon name={o.nguyHiem ? 'trash' : 'bell'} size={18} className="qsc-ico" />
            <h3>{o.title || 'Xác nhận'}</h3>
          </div>
          {o.note ? <div className="qsc-xn-note">{String(o.note)}</div> : null}
          <div className="qsc-xn-f">
            {!o.chiBao && <button type="button" className="qsc-btn" onClick={() => onDone(false)}>{o.huy || 'Huỷ'}</button>}
            <button type="button" ref={okRef} className={`qsc-btn ${o.nguyHiem ? 'red' : 'blue'}`} onClick={() => onDone(true)}>
              {o.ok || (o.chiBao ? 'Đã hiểu' : 'Đồng ý')}
            </button>
          </div>
        </div>
      </div>
    </MrootPortal>
  )
}
