import { useEffect } from 'react'

/* Hộp xác nhận xoá ở giữa màn hình (thay window.confirm): biểu tượng thùng rác đỏ, tên khách hàng, cảnh báo không hoàn tác.
   Enter = Xoá, Esc / bấm nền / Huỷ = đóng. Props: open, name, detail, onCancel(), onConfirm()
   Dùng cho thứ khác khách hàng: title, message (nội dung thay câu mặc định), okLabel; busy = đang xoá (khoá nút, bỏ qua Enter),
   error = câu lỗi hiện trong hộp */
export default function ConfirmDelete({ open, name, detail, onCancel, onConfirm, title, message, okLabel, busy, error }) {
  useEffect(() => {
    if (!open) return undefined
    const k = e => { if (e.key === 'Escape') onCancel(); if (e.key === 'Enter') { e.preventDefault(); if (!busy) onConfirm() } }
    document.addEventListener('keydown', k)
    return () => document.removeEventListener('keydown', k)
  }, [open, onCancel, onConfirm, busy])
  if (!open) return null
  return (
    <div className="kd-del-ov" onClick={e => { if (e.target === e.currentTarget) onCancel() }}>
      <div className="kd-del" role="alertdialog" aria-modal="true" aria-label="Xác nhận xoá" aria-busy={busy ? 'true' : undefined}>
        <span className="ic">
          <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><polyline points="3 6 5 6 21 6" /><path d="M19 6l-.9 14a2 2 0 0 1-2 1.9H7.9a2 2 0 0 1-2-1.9L5 6" /><path d="M10 11v6M14 11v6" /><path d="M9 6V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2" /></svg>
        </span>
        <b>{title || 'Xoá khách hàng?'}</b>
        <p>{message || <>Khách hàng <strong>{name}</strong>{detail ? <> · {detail}</> : null} cùng lịch sử chăm sóc sẽ bị xoá vĩnh viễn. Hành động này không thể hoàn tác.</>}</p>
        {error ? <p className="kd-del-err" role="alert">{error}</p> : null}
        <div className="bt">
          <button type="button" disabled={busy} onClick={onCancel}>Huỷ</button>
          <button type="button" className="danger" autoFocus disabled={busy} onClick={onConfirm}>{busy ? 'Đang xoá…' : okLabel || 'Xoá khách hàng'}</button>
        </div>
      </div>
    </div>
  )
}
