/* Xác nhận xóa việc cá nhân — hỏi rõ tên việc và hậu quả; xóa có điều kiện version. */
import { useState } from 'react'
import BlvDialog from './BlvDialog'
import { fmtDateVN } from '../model'

export default function TodoDeleteDialog({ todo, onClose, onConfirm }) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function doDelete() {
    if (busy) return
    setBusy(true); setError('')
    try {
      const res = await onConfirm(todo)
      if (!res || res.ok || res.close) { onClose(); return }
      setError(res.error || 'Không xóa được việc cá nhân.')
    } catch (e) {
      setError((e && e.message) || 'Không xóa được việc cá nhân.')
    } finally {
      setBusy(false)
    }
  }

  const footer = (
    <>
      <button type="button" className="blv-btn ghost" disabled={busy} onClick={onClose}>Huỷ</button>
      <button type="button" className="blv-btn danger" disabled={busy} onClick={doDelete}>{busy ? 'Đang xóa…' : 'Xóa'}</button>
    </>
  )

  return (
    <BlvDialog title="Xóa việc cá nhân?" onRequestClose={() => { if (!busy) onClose() }} busy={busy} footer={footer}>
      <p className="blv-dlg-text">Xóa vĩnh viễn việc <b>{todo.title}</b>{todo.dueDate ? ` (hạn ${fmtDateVN(todo.dueDate)})` : ''}? Không thể khôi phục sau khi xóa.</p>
      {error ? <div className="blv-alert err" role="alert">{error}</div> : null}
    </BlvDialog>
  )
}
