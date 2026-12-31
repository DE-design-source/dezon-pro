/* Ô nhập lương / giá job, tham số KPI Ads (name = tên số trong câu báo): lưu khi rời ô hoặc nhấn Enter, Esc bỏ số đang gõ. amount null = chưa nhập; xoá trắng ô đang có số = 0.
   onSave(số mới, số đã thấy lúc bắt đầu gõ) -> Promise; lỗi thì trả về số ở máy chủ và báo qua say. */
import { useRef, useState } from 'react'
import { tkNum_ } from '../../../QS/lib/format'

const MAX = 1e10
/* số nguyên, phân nghìn bằng dấu chấm hoặc dấu cách */
const PLAIN = /^(\d+|\d{1,3}([. ]\d{3})+)$/
const shown = n => (n == null ? '' : n.toLocaleString('vi-VN'))

export default function SalaryInput({ amount, name = 'Lương', label, className = 'mk-set-pay', onSave, say }) {
  const [draft, setDraft] = useState(null) // null = đang hiện số của máy chủ
  const [busy, setBusy] = useState(false)
  const was = useRef(amount)

  const commit = () => {
    if (draft == null || busy) return
    const text = draft.trim() || (was.current ? '0' : '')
    if (!text) { setDraft(null); return }
    const n = PLAIN.test(text) ? tkNum_(text) : NaN
    if (!(n <= MAX)) {
      setDraft(null)
      say(`${name} phải là số nguyên từ 0 đến 10 tỷ. Đã trả về số cũ.`)
      return
    }
    if (n === was.current) { setDraft(null); return }
    setBusy(true)
    onSave(n, was.current)
      .catch(e => say(e.message || 'Chưa lưu được, thử lại.'))
      .finally(() => { setBusy(false); setDraft(null) })
  }

  return (
    <input
      type="text" inputMode="numeric" aria-label={label} className={className} placeholder="Chưa nhập"
      value={draft ?? shown(amount)} readOnly={busy} aria-busy={busy}
      onChange={e => {
        if (draft == null) was.current = amount
        setDraft(e.target.value)
      }}
      onBlur={commit}
      onKeyDown={e => {
        if (e.key === 'Enter') commit()
        else if (e.key === 'Escape' && !busy) setDraft(null)
      }}
    />
  )
}
