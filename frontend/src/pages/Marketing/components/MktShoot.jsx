/* Phần riêng của loại Buổi quay trong ngăn chi tiết: khối Buổi quay (giờ, địa điểm, thiết bị mang theo), khung báo đã hủy, hộp hỏi lý do hủy.
   Giờ và địa điểm do Head sửa như các ô thông tin khác (lib/useTaskEdit); thiết bị do người của việc hoặc Head chọn (kind shoot-equipment). */
import { useEffect, useRef, useState } from 'react'
import { dm, hm } from '../lib/mktEngine'
import { avatarOf } from '../lib/taskModel'

export const CANCEL_REASONS = [
  'Mưa lớn, công trình không quay được',
  'Chủ nhà dời lịch sang tuần sau',
  'Diễn viên báo bận đột xuất',
  'Công trình chưa hoàn thiện hạng mục cần quay',
]

/* detail.shoot = {time, place, equipment: [mã], options: [{id, name, qty}]}; locked: không sửa được giờ, địa điểm; canPick: chọn thiết bị được;
   onPick(danh sách mã mới) -> Promise */
export function ShootBox({ detail, edit, locked, canPick, onPick }) {
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const alive = useRef(false)
  useEffect(() => { alive.current = true; return () => { alive.current = false } }, [])
  const { equipment, options } = detail.shoot
  const toggle = (id, on) => {
    if (busy) return
    setBusy(true)
    setErr('')
    onPick(on ? [...equipment, id] : equipment.filter(x => x !== id))
      .catch(e => { if (alive.current) setErr(e.message || 'Không lưu được thiết bị') })
      .finally(() => { if (alive.current) setBusy(false) })
  }
  return (
    <div className="mk-box">
      <h3>Buổi quay</h3>
      <div className="mk-meta" style={{ margin: 0 }}>
        <fieldset className="mk-meta-fs" disabled={locked}>
          <span>Giờ</span>
          <input
            type="time" aria-label="Giờ quay" value={edit.val('shootTime')}
            onChange={e => edit.type('shootTime', e.target.value)} onBlur={() => edit.commit('shootTime')}
          />
          <span>Địa điểm</span>
          <input
            type="text" maxLength={300} aria-label="Địa điểm quay" placeholder="Công trình, studio…" value={edit.val('shootPlace')}
            onChange={e => edit.type('shootPlace', e.target.value)} onBlur={() => edit.commit('shootPlace')}
          />
        </fieldset>
        <span>Thiết bị mang theo</span>
        <div className="mk-chips">
          {options.map(o => (
            <label key={o.id}>
              <input type="checkbox" checked={equipment.includes(o.id)} disabled={!canPick || busy} onChange={e => toggle(o.id, e.target.checked)} />
              {o.name}{o.qty > 1 && ` ×${o.qty}`}
            </label>
          ))}
          {!options.length && <span className="mk-small mk-muted">Chưa có thiết bị nào đánh dấu dùng khi quay (tab Nhân sự & thiết lập).</span>}
        </div>
      </div>
      {err && <p className="mk-small mk-late" role="alert" style={{ margin: '8px 0 0' }}>{err}</p>}
    </div>
  )
}

/* Khung đầu ngăn khi buổi quay đã hủy; detail.cancel = {reason, by, at} */
export function CancelBanner({ cancel }) {
  const by = avatarOf(cancel.by)
  const at = new Date(cancel.at)
  return (
    <div className="mk-box mk-box-cancel">
      <b className="mk-late">Buổi quay đã hủy</b>
      <p className="mk-small" style={{ margin: '4px 0 0' }}>Lý do: {cancel.reason}</p>
      <p className="mk-small mk-muted" style={{ margin: '2px 0 0' }}>{by.name} hủy lúc {dm(at)} {hm(at)}</p>
    </div>
  )
}

/* Hộp hỏi lý do hủy: chọn lý do có sẵn hoặc ghi lý do khác; onConfirm(lý do) -> Promise, lỗi thì hộp vẫn mở */
export function CancelShootDialog({ task, onClose, onConfirm }) {
  const [pick, setPick] = useState('')
  const [more, setMore] = useState('')
  const [err, setErr] = useState('')
  const [sending, setSending] = useState(false)
  const ref = useRef(null)
  const sendRef = useRef(false)
  const alive = useRef(false)
  useEffect(() => { alive.current = true; ref.current.focus(); return () => { alive.current = false } }, [])
  const close = () => { if (!sendRef.current) onClose() }
  useEffect(() => {
    const onKey = e => { if (e.key === 'Escape' && !e.isComposing) close() }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  })
  const submit = e => {
    e.preventDefault()
    if (sendRef.current) return
    const x = more.trim()
    const reason = pick === 'khac' || !pick ? x : x ? `${pick}. ${x}` : pick
    if (!reason) { setErr('Cần chọn hoặc ghi lý do hủy'); ref.current.focus(); return }
    sendRef.current = true
    setSending(true)
    setErr('')
    onConfirm(reason).then(onClose, ex => {
      sendRef.current = false
      if (!alive.current) return
      setSending(false)
      setErr(ex.message || 'Không hủy được buổi quay')
    })
  }
  return (
    <>
      <div className="mk-backdrop on top" onClick={close} />
      <div className="mk-dlg on" role="dialog" aria-modal="true" aria-label="Hủy buổi quay">
        <h2>Hủy buổi quay?</h2>
        <p style={{ margin: '0 0 8px' }}>
          <b>{task.title}</b>
          <br />
          <span className="mk-small mk-muted">{dm(task.deadline)} · {task.shoot.time}{task.shoot.place ? ` · ${task.shoot.place}` : ''}</span>
        </p>
        <form onSubmit={submit}>
          <label>
            Lý do hủy (bắt buộc)
            <select ref={ref} value={pick} disabled={sending} onChange={e => { setErr(''); setPick(e.target.value) }}>
              <option value="">Chọn lý do…</option>
              {CANCEL_REASONS.map(r => <option key={r} value={r}>{r}</option>)}
              <option value="khac">Lý do khác</option>
            </select>
          </label>
          <textarea
            rows={2} maxLength={900} aria-label="Ghi rõ thêm" placeholder="Ghi rõ thêm (bắt buộc nếu chọn Lý do khác)" value={more} disabled={sending}
            onChange={e => { setErr(''); setMore(e.target.value) }}
          />
          <p className="mk-small mk-muted" style={{ margin: 0 }}>
            Người của việc nhận thông báo. Booking đã nhập vẫn tính vào phát sinh; xóa trong task nếu không mất tiền.
          </p>
          {err && <p className="mk-small mk-late" role="alert" style={{ margin: 0 }}>{err}</p>}
          <div className="mk-row">
            <span className="mk-sp" />
            <button type="button" className="mk-btn" disabled={sending} onClick={close}>Không hủy</button>
            <button type="submit" className="mk-btn bad" disabled={sending}>{sending ? 'Đang hủy…' : 'Hủy buổi quay'}</button>
          </div>
        </form>
      </div>
    </>
  )
}
