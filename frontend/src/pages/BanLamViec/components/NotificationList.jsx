/* Bấm cả dòng để mở đích đã được server xác minh. */
import { fmtDateTimeVN, sanitizeDestination } from '../model'

export default function NotificationList({ items, busyId, onRead, onOpen }) {
  return (
    <div className="blv-list">
      {(items || []).map(n => {
        const busy = busyId === String(n.id)
        const dest = sanitizeDestination(n.destination)
        const content = <><span className="blv-notice-dot" aria-hidden="true" /><span className="blv-row-main"><span className="blv-row-title">{n.title || '(không có tiêu đề)'}</span><span className="blv-row-meta">{fmtDateTimeVN(n.createdAt)}{n.isRead ? ' · Đã đọc' : ' · Chưa đọc'}</span></span></>
        return (
          <div key={n.id} className={`blv-row blv-notice-row${n.isRead ? '' : ' unread'}`}>
            {dest ? <button type="button" className="blv-notice-open" onClick={() => onOpen && onOpen(n, dest)}>{content}</button> : <div className="blv-notice-open unavailable">{content}</div>}
            {!n.isRead ? <button type="button" className="blv-btn ghost sm" disabled={busy || !!busyId} aria-label={`Đánh dấu đã đọc: ${n.title || ''}`} onClick={() => onRead && onRead(n)}>{busy ? 'Đang lưu…' : 'Đã đọc'}</button> : null}
          </div>
        )
      })}
    </div>
  )
}
