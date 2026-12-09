import { useEffect, useRef } from 'react'
import './ItConfirm.css'

/* Hộp xác nhận của trang IT (trang không có ModalHost của QS nên không dùng qsConfirm).
   Esc / bấm nền = Huỷ; bắt Esc ở pha capture để không đóng luôn hộp chi tiết phía sau. */
export default function ItConfirm({ title, children, okLabel = 'Đồng ý', cancelLabel = 'Huỷ', danger, onOk, onCancel }) {
  const okRef = useRef(null)
  useEffect(() => {
    okRef.current?.focus()
    const key = e => { if (e.key === 'Escape') { e.stopPropagation(); onCancel() } }
    document.addEventListener('keydown', key, true)
    return () => document.removeEventListener('keydown', key, true)
  }, [onCancel])
  return (
    <div className="it-cf-ov" onMouseDown={e => { if (e.target === e.currentTarget) onCancel() }}>
      <div className="it-cf" role="alertdialog" aria-modal="true" aria-labelledby="it-cf-title" aria-describedby="it-cf-msg">
        <h3 id="it-cf-title">{title}</h3>
        <div id="it-cf-msg" className="it-cf-msg">{children}</div>
        <div className="it-cf-foot">
          <button type="button" className="it-btn" onClick={onCancel}>{cancelLabel}</button>
          <button type="button" ref={okRef} className={`it-btn ${danger ? 'danger' : 'primary'}`} onClick={onOk}>{okLabel}</button>
        </div>
      </div>
    </div>
  )
}
