/* Ô số KPI / điểm: lưu khi rời ô hoặc nhấn Enter, Esc bỏ số đang gõ. onSave(số mới, số đã thấy lúc bắt đầu gõ) -> Promise;
   lỗi thì trả về số ở máy chủ và báo qua say. half = nhận bội số 0,5, không thì chỉ số nguyên; name = tên số trong câu báo */
import { useRef, useState } from 'react'

const MAX = 1000

export default function MktNumCell({ value, half, name = half ? 'Điểm' : 'KPI', label, className, disabled, onSave, say }) {
  const [draft, setDraft] = useState(null) // null = đang hiện số của máy chủ
  const [busy, setBusy] = useState(false)
  const was = useRef(value)

  const commit = () => {
    if (draft == null || busy) return
    const n = draft.trim() === '' ? NaN : Number(draft)
    if (!(n >= 0 && n <= MAX) || (half ? n * 2 : n) % 1 !== 0) {
      setDraft(null)
      say(half ? `${name} phải từ 0 đến 1000, lẻ tới 0,5. Đã trả về số cũ.` : `${name} phải là số nguyên từ 0 đến 1000. Đã trả về số cũ.`)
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
      type="number" min="0" max={MAX} step={half ? 0.5 : 1} aria-label={label} className={className}
      value={draft ?? value} disabled={disabled} readOnly={busy} aria-busy={busy}
      onChange={e => {
        if (draft == null) was.current = value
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
