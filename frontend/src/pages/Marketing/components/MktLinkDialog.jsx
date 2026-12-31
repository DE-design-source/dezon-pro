/* Hỏi trước khi nối người thêm tay với tài khoản (không hoàn tác được). from = dòng thêm tay, to = dòng tài khoản */
import { useEffect, useRef } from 'react'

export default function MktLinkDialog({ from, to, money, busy, onClose, onConfirm }) {
  const cancelRef = useRef(null)
  useEffect(() => { cancelRef.current.focus() }, [])
  useEffect(() => {
    const onKey = e => { if (e.key === 'Escape') onClose() }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  })

  return (
    <>
      <div className="mk-backdrop on top" onClick={onClose} />
      <div className="mk-dlg on" role="dialog" aria-modal="true" aria-label="Nối với tài khoản">
        <h2>Nối với tài khoản?</h2>
        <p style={{ margin: '0 0 8px' }}><b>{from.name}</b> (thêm tay) → <b>{to.name}</b> ({to.username})</p>
        <p className="mk-small mk-muted" style={{ margin: '0 0 14px' }}>
          Mọi việc và giờ làm đứng tên {from.name} chuyển sang tài khoản này, điểm đi theo. Dòng thêm tay không còn
          {to.id ? '; vị trí, team, trạng thái giữ theo tài khoản' : ''}.
          {money && to.id ? ' Lương: chỉ các tháng trước lần nhập đầu của tài khoản lấy từ dòng thêm tay.' : ''} Không hoàn tác được.
        </p>
        <div className="mk-row">
          <span className="mk-sp" />
          <button ref={cancelRef} type="button" className="mk-btn" disabled={busy} onClick={onClose}>Hủy</button>
          <button type="button" className="mk-btn pri" disabled={busy} onClick={onConfirm}>{busy ? 'Đang chuyển…' : 'Nối'}</button>
        </div>
      </div>
    </>
  )
}
