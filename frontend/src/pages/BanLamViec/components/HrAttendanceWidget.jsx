/* Khối Chấm công tuần: chỉ giờ vào/ra của chính tài khoản, không suy ra nghỉ/vắng cho ngày thiếu. */
import AttendanceWeek from './AttendanceWeek'
import { WidgetCard, WidgetSources, WidgetState } from './BlvParts'
import { groupSources, sourceStateOf } from '../model'

export default function HrAttendanceWidget({ overview, refreshing, onRetry }) {
  const keys = ['hrAttendance']
  const g = groupSources(overview, keys)
  const st = sourceStateOf(overview, 'hrAttendance')
  const att = overview.attendance && typeof overview.attendance === 'object' ? overview.attendance : null
  return (
    <WidgetCard
      id="hrAttendance"
      title="Chấm công tuần này"
      icon="clock"
      tone="attendance"
      footer={<WidgetSources overview={overview} keys={keys} onRetry={onRetry} refreshing={refreshing} includeDestinations={false} />}
    >
      {st.state !== 'ok' ? (
        g.errorKeys.length ? <WidgetState kind="error" title="Không tải được chấm công" message="Nguồn chấm công đang lỗi hoặc chưa sẵn sàng." onRetry={onRetry} />
          : <WidgetState kind="forbidden" title="Không có quyền xem chấm công" message="Bạn không được xem dữ liệu chấm công." />
      ) : !att ? (
        <WidgetState kind="error" title="Không đọc được dữ liệu chấm công" message="Nguồn chấm công chưa trả dữ liệu tuần này." onRetry={onRetry} />
      ) : (
        <>
          <AttendanceWeek attendance={att} today={overview.today} />
          <div className="blv-attendance-stats" aria-label="Tổng hợp chấm công tháng">
            {['Đủ giờ', 'Đi trễ', 'Về sớm', 'Nghỉ không phép'].map(label => (
              <div key={label}><strong aria-hidden="true">—</strong><span>{label}</span></div>
            ))}
          </div>
          <span className="blv-w-sub">Chưa có dữ liệu tổng hợp tháng</span>
          {!Array.isArray(att.days) || att.days.length === 0 ? <p className="blv-empty-line">Chưa có giờ nào được ghi nhận trong tuần này.</p> : null}
        </>
      )}
    </WidgetCard>
  )
}
