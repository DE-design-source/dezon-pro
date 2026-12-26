/* Hộp hỏi trước khi xoá một dòng thiết bị / phần mềm. Esc hoặc bấm nền = Hủy; con trỏ đặt ở Hủy để Enter không xoá nhầm */
import { useEffect, useRef } from 'react'

export default function ConfirmRemove({ name, note, onClose, onConfirm }) {
  const ref = useRef(null)
  useEffect(() => { ref.current.focus() }, [])
  useEffect(() => {
    const onKey = e => { if (e.key === 'Escape') onClose() }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [onClose])

  return (
    <>
      <div className="mk-backdrop top on" onClick={onClose} />
      <div className="mk-dlg on" role="dialog" aria-modal="true" aria-label={`Xóa ${name}`}>
        <h2>Xóa {name}?</h2>
        <p className="mk-small mk-muted">{note}</p>
        <div className="mk-row">
          <span className="mk-sp" />
          <button ref={ref} type="button" className="mk-btn" onClick={onClose}>Hủy</button>
          <button type="button" className="mk-btn bad" onClick={onConfirm}>Xóa</button>
        </div>
      </div>
    </>
  )
}
