import { useState } from 'react'
import { createEvent } from '../../Lich/api'
import { todayISO } from '../../Lich/lib/lichDate'
import NewsDialog from './NewsDialog'

export default function NewsEventEditor({ preview, onClose, onCreated }) {
  const [title, setTitle] = useState('')
  const [date, setDate] = useState(todayISO)
  const [start, setStart] = useState('09:00')
  const [end, setEnd] = useState('10:00')
  const [room, setRoom] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function submit(event) {
    event.preventDefault()
    if (busy) return
    if (end <= start) { setError('Giờ kết thúc phải sau giờ bắt đầu.'); return }
    setBusy(true)
    setError('')
    const body = { title: title.trim(), date, start, end, room: room.trim(), calendar: 'me', recur: 'none', allDay: false }
    try {
      const result = preview ? { ...body, id: crypto.randomUUID() } : await createEvent(body)
      onCreated(result)
    } catch (err) {
      setError(err.message || 'Không tạo được sự kiện. Hãy thử lại.')
      setBusy(false)
    }
  }

  return <NewsDialog title="Tạo sự kiện" onClose={() => { if (!busy) onClose() }}>
    <form className="db-event-form" onSubmit={submit}>
      <label>Tên sự kiện<input required maxLength={300} value={title} onChange={event => setTitle(event.target.value)} /></label>
      <label>Ngày<input required type="date" value={date} onChange={event => setDate(event.target.value)} /></label>
      <div className="db-event-times">
        <label>Bắt đầu<input required type="time" value={start} onChange={event => setStart(event.target.value)} /></label>
        <label>Kết thúc<input required type="time" value={end} onChange={event => setEnd(event.target.value)} /></label>
      </div>
      <label>Địa điểm<input maxLength={200} value={room} onChange={event => setRoom(event.target.value)} /></label>
      {preview && <p className="db-events-note">Sự kiện minh họa trong phiên này.</p>}
      {error && <p role="alert" className="db-compose-error">{error}</p>}
      <button type="submit" className="db-compose-submit" disabled={busy || !title.trim()}>{busy ? 'Đang tạo…' : 'Tạo sự kiện'}</button>
    </form>
  </NewsDialog>
}
