import { useState } from 'react'

/* Ô "Người sửa lỗi" của hộp Báo lỗi (BugReport.jsx): chọn nhiều người từ GET /api/v1/it/staff, tìm bỏ dấu.
   staff = {list: [{username, name, department, role, it}], loading, error}; value = [{name, username}]; trống = phòng IT tự phân công */
const norm = t => String(t || '').normalize('NFD').replace(/[̀-ͯ]/g, '').replace(/đ/gi, 'd').toLowerCase()
const deptOf = e => e.department || (e.it ? 'Phòng IT' : 'Chưa có phòng ban')

export default function BugAssignee({ staff, value, onChange, onRetry, disabled }) {
  const [q, setQ] = useState('')
  const [open, setOpen] = useState(false)
  const [hi, setHi] = useState(0)
  const picked = new Set(value.map(p => p.username))
  const t = norm(q.trim())
  const list = staff.list
    .filter(e => !picked.has(e.username) && (!t || norm(`${e.name} ${e.username} ${e.department || ''}`).includes(t)))
    .sort((a, b) => (b.it ? 1 : 0) - (a.it ? 1 : 0))
  const add = e => { if (!e) return; onChange([...value, { name: e.name || e.username, username: e.username }]); setQ(''); setHi(0) }
  const drop = u => onChange(value.filter(p => p.username !== u))
  const keyDown = e => {
    if (e.key === 'ArrowDown') { e.preventDefault(); setOpen(true); setHi(h => Math.min(h + 1, list.length - 1)) }
    else if (e.key === 'ArrowUp') { e.preventDefault(); setHi(h => Math.max(h - 1, 0)) }
    else if (e.key === 'Enter') { e.preventDefault(); if (open) add(list[hi]) }
    else if (e.key === 'Escape' && open) { e.preventDefault(); e.stopPropagation(); setOpen(false) }
    else if (e.key === 'Backspace' && !q && value.length) drop(value[value.length - 1].username)
  }
  let note = ''
  if (staff.loading && !staff.list.length) note = 'Đang tải danh sách nhân sự…'
  else if (!staff.error && !staff.list.length) note = 'Chưa có nhân sự nào để chọn.'
  else if (!staff.error && !list.length) note = value.length && !t ? 'Đã chọn hết nhân sự.' : 'Không tìm thấy người phù hợp.'

  return (
    <div className="bgr-pick">
      {value.length > 0 && (
        <div className="bgr-pick-sel">
          {value.map(p => (
            <span key={p.username} className="bgr-pchip">{p.name}
              <button type="button" onClick={() => drop(p.username)} disabled={disabled} title={'Bỏ ' + p.name} aria-label={'Bỏ ' + p.name}>×</button>
            </span>
          ))}
        </div>
      )}
      <input value={q} disabled={disabled} placeholder={value.length ? '+ Thêm người' : 'Để trống: phòng IT tự phân công'}
        role="combobox" aria-expanded={open} aria-label="Tìm người sửa lỗi"
        onFocus={() => setOpen(true)} onBlur={() => setOpen(false)}
        onChange={e => { setQ(e.target.value); setOpen(true); setHi(0) }} onKeyDown={keyDown} />
      {open && (
        <div className="bgr-pick-list" role="listbox" onMouseDown={e => e.preventDefault()}>
          {staff.error && (
            <div className="bgr-pick-note err">{staff.error} <button type="button" onClick={onRetry}>Thử lại</button></div>
          )}
          {note && <div className="bgr-pick-note">{note}</div>}
          {list.map((e, i) => (
            <button type="button" key={e.username} role="option" aria-selected={i === hi} className={i === hi ? 'hi' : ''}
              onMouseEnter={() => setHi(i)} onClick={() => add(e)}>
              <b>{e.name || e.username}{e.it && <i>IT</i>}</b>
              <em>{deptOf(e)} · {e.username}</em>
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
