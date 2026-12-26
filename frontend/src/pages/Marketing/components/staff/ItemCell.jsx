/* Ô sửa tại chỗ của bảng thiết bị, phần mềm: lưu khi rời ô hoặc nhấn Enter, Esc bỏ chữ đang gõ. kind: text / num / money (đồng, tự chấm
   phân nghìn). seen = mốc của dòng; onSave(giá trị mới, mốc lúc bắt đầu gõ) -> Promise, lỗi thì trả về giá trị ở máy chủ và báo qua say. */
import { useRef, useState } from 'react'

const BAD = { text: 'Chưa nhập tên.', num: 'Số không hợp lệ.', money: 'Số tiền phải là số nguyên từ 1 đến 10 tỷ.' }
const group = n => n.toLocaleString('vi-VN')
const digits = s => s.replace(/[.\s]/g, '')

function read(kind, draft) {
  if (kind === 'text') return draft.trim().split(/\s+/).join(' ') || null
  const s = kind === 'money' ? digits(draft) : draft.trim()
  if (!s || (kind === 'money' && !/^\d+$/.test(s))) return null
  const n = Number(s)
  return Number.isFinite(n) && n > 0 && !(kind === 'money' && n > 1e10) ? n : null
}

export default function ItemCell({ kind = 'text', value, seen, label, className, onSave, say, ...rest }) {
  const [draft, setDraft] = useState(null)   // null = đang hiện giá trị của máy chủ
  const [busy, setBusy] = useState(false)
  const start = useRef(seen)

  const commit = () => {
    if (draft == null || busy) return
    const v = read(kind, draft)
    if (v == null) { setDraft(null); say(`${BAD[kind]} Đã trả về giá trị cũ.`); return }
    if (v === value) { setDraft(null); return }
    setBusy(true)
    onSave(v, start.current)
      .catch(e => say(e.message || 'Chưa lưu được, thử lại.'))
      .finally(() => { setBusy(false); setDraft(null) })
  }

  return (
    <input
      {...rest} type={kind === 'num' ? 'number' : 'text'} inputMode={kind === 'money' ? 'numeric' : undefined} aria-label={label} className={className}
      value={draft ?? (kind === 'money' ? group(value) : value)} readOnly={busy} aria-busy={busy}
      onChange={e => {
        if (draft == null) start.current = seen
        const { value: v, selectionEnd } = e.target
        // chỉ chấm lại phân nghìn khi đang gõ ở cuối, để con trỏ không nhảy
        setDraft(kind === 'money' && selectionEnd === v.length && /^\d+$/.test(digits(v)) ? group(Number(digits(v))) : v)
      }}
      onBlur={commit}
      onKeyDown={e => {
        if (e.key === 'Enter' && !e.nativeEvent.isComposing) commit()
        else if (e.key === 'Escape' && !busy) setDraft(null)
      }}
    />
  )
}
