import { useState } from 'react'
import { Link } from 'react-router-dom'
import { evDay, evKey, isPast, useCalendar } from '../../Lich/useCalendar'
import { addDays, toISO } from '../../Lich/lib/lichDate'
import NewsEventEditor from './NewsEventEditor'
import NewsDialog from './NewsDialog'
import NewsIcon from './NewsIcon'

const sampleEvents = [
  { offset: 0, tag: 'Kỹ thuật', dept: 'Công nghệ & BIM', title: 'Hướng dẫn và chia sẻ công cụ thiết kế', meta: '15:00 · Phòng họp', description: 'Hướng dẫn quy trình phối hợp thiết kế và trao đổi về công cụ BIM nội bộ.' },
  { offset: 2, tag: 'Lịch nghỉ', dept: 'Nhân sự & Hành chính', title: 'Lịch nghỉ nội bộ', meta: 'Toàn công ty · Cả ngày', description: 'Các nhóm cập nhật người phụ trách thay và kiểm tra lịch trực trước kỳ nghỉ.' },
  { offset: 5, tag: 'Họp duyệt', dept: 'Ban Giám đốc', title: 'Họp khởi động dự án mới', meta: '09:30 · Phòng họp lớn', description: 'Thống nhất mốc triển khai và đầu mối phối hợp giữa các bộ phận.' },
  { offset: 8, tag: 'Dự án', dept: 'Đấu thầu & Dự án', title: 'Cập nhật tiến độ công trình', meta: '14:00 · Ban dự án', description: 'Rà soát tiến độ trong tuần và các hạng mục cần hỗ trợ.' },
]

function dateLabel(day) {
  return {
    date: day.slice(8) + '/' + day.slice(5, 7),
    day: new Date(day + 'T12:00').toLocaleDateString('vi-VN', { weekday: 'long' }),
  }
}

function demoEvents() {
  const today = toISO(new Date())
  return sampleEvents.map(event => ({ ...event, ...dateLabel(addDays(today, event.offset)) }))
}

function EventsList({ events }) {
  const [selectedId, setSelectedId] = useState(null)
  const selected = events.find(event => (event.id ?? event.date) === selectedId)
  return <>
    {events.map(event => (
      <button type="button" className="db-event db-event-button" key={event.id ?? event.date}
        onClick={() => setSelectedId(event.id ?? event.date)}>
        <span className="db-event-date"><strong>{event.date}</strong><span>{event.day}</span></span>
        <span className="db-event-detail">
          {event.tag && <span className="db-event-category"><b>{event.tag}</b>{event.dept && <span> · {event.dept}</span>}</span>}
          <strong>{event.title}</strong>
          {event.meta && <small>{event.meta}</small>}
        </span>
      </button>
    ))}
    {selected && <NewsDialog title="Chi tiết sự kiện" onClose={() => setSelectedId(null)}>
      <div className="db-event-modal">
        <div className="db-event-hero"><span className="db-event-hero-icon"><NewsIcon name="calendar" size={24} /></span><div><span>{selected.tag || 'Sự kiện'}</span><h3>{selected.title}</h3></div></div>
        <div className="db-event-info"><div><span className="db-event-info-icon"><NewsIcon name="calendar" size={19} /></span><p><strong>Thời gian &amp; địa điểm</strong><span>{selected.day} · {selected.date}{selected.meta ? ` · ${selected.meta}` : ''}</span></p></div>
          {selected.dept && <div><span className="db-event-info-icon"><NewsIcon name="groups" size={19} /></span><p><strong>Đơn vị phụ trách</strong><span>{selected.dept}</span></p></div>}</div>
        {selected.description && <div className="db-event-description"><strong>Giới thiệu</strong><p>{selected.description}</p></div>}
      </div>
    </NewsDialog>}
  </>
}

function UpcomingEvents({ revision }) {
  const now = new Date()
  const today = toISO(now)
  const { events, loading, error, reload } = useCalendar(today, addDays(today, 29))
  if (loading) return <p className="db-events-note" role="status">Đang tải lịch…</p>
  if (error) return <div className="db-events-note" role="status">Không tải được lịch. <button type="button" className="db-calendar-link" onClick={reload}>Thử lại</button></div>

  const upcoming = events.filter(event => !isPast(event, now))
    .sort((a, b) => evDay(a).localeCompare(evDay(b)) || (a.start || '').localeCompare(b.start || ''))
    .slice(0, 4)
    .map(event => {
      const day = evDay(event)
      return {
        id: evKey(event),
        ...dateLabel(day),
        title: event.title,
        description: event.description,
        meta: [event.allDay ? 'Cả ngày' : event.start, event.room || event.place].filter(Boolean).join(' · '),
      }
    })

  return (
    <>
      {upcoming.length ? <EventsList events={upcoming} /> : <p className="db-events-note">Chưa có sự kiện trong 30 ngày tới.</p>}
      <Link to="/lich" className="db-calendar-link">Mở lịch</Link>
    </>
  )
}

export default function NewsEvents({ preview, enabled, canCreate, open, onOpen, onClose, mockEvents = [], onAddMock }) {
  const [revision, setRevision] = useState(0)
  const newEvents = mockEvents.map(event => ({ ...event, ...dateLabel(event.date), meta: [event.start, event.room].filter(Boolean).join(' · ') }))

  return (
    <aside className="db-events" aria-labelledby="db-events-title">
      <div className="db-events-heading"><h2 id="db-events-title">Lịch nghỉ &amp; Sự kiện</h2>{canCreate && <button type="button" className="db-add-event" aria-label="Tạo sự kiện" onClick={onOpen}><NewsIcon name="calendar" size={17} /> Tạo</button>}</div>
      {preview ? <><p className="db-events-note">Lịch minh họa</p><EventsList events={[...newEvents, ...demoEvents()]} /></> : enabled ? <UpcomingEvents key={revision} revision={revision} /> : <p className="db-events-note">Lịch chỉ hiển thị khi bạn có quyền xem.</p>}
      {open && <NewsEventEditor preview={preview} onClose={onClose} onCreated={event => {
        if (preview) onAddMock(event)
        else setRevision(value => value + 1)
        onClose()
      }} />}
    </aside>
  )
}
