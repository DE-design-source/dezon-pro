/* Chấm công tuần của chính mình: chỉ hiển thị giờ vào/ra đã ghi nhận, ngày thiếu không suy ra nghỉ/vắng. */
import { ATTENDANCE_DOW, fmtDateVN, fmtTimeVN, parseIsoDate, weekOfIso } from '../model'

export default function AttendanceWeek({ attendance, today }) {
  if (!attendance || typeof attendance !== 'object') return null
  const byDate = {}
  for (const d of Array.isArray(attendance.days) ? attendance.days : []) if (d && d.date) byDate[d.date] = d
  const weekFrom = parseIsoDate(attendance.from) ? attendance.from : (today || '')
  const week = weekOfIso(weekFrom)
  const dates = week.days.length ? week.days : []
  return (
    <div className="blv-week" role="list" aria-label="Chấm công trong tuần">
      {dates.map((date, i) => {
        const rec = byDate[date]
        const hasIn = rec && rec.firstInAt
        const hasOut = rec && rec.lastOutAt
        return (
          <div key={date} className={`blv-day${rec ? ' has' : ''}`} role="listitem"
            aria-label={`${ATTENDANCE_DOW[i]} ${fmtDateVN(date)}: ${rec ? (hasIn ? 'vào ' + fmtTimeVN(rec.firstInAt) : 'chưa có giờ vào') + (hasOut ? ', ra ' + fmtTimeVN(rec.lastOutAt) : '') : 'chưa có dữ liệu chấm công'}`}>
            <span className="blv-day-name">{ATTENDANCE_DOW[i]}</span>
            <span className="blv-day-date">{fmtDateVN(date).slice(0, 5)}</span>
            <span className="blv-day-time">{hasIn ? fmtTimeVN(rec.firstInAt) : '—'}</span>
            <span className="blv-day-time sub">{hasOut ? fmtTimeVN(rec.lastOutAt) : rec ? '—' : 'Chưa có'}</span>
          </div>
        )
      })}
    </div>
  )
}
