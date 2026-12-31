/* Tab Tổng quan: dựng widget theo thứ tự tùy chọn + quyền nguồn; giữ khối đã tải khi thử lại. */
import StatusView from '../../QS/components/common/StatusView'
import Icon from '../../../components/ui/Icon'
import TasksWidget from './TasksWidget'
import TodosWidget from './TodosWidget'
import ApprovalsWidget from './ApprovalsWidget'
import HrRequestsWidget from './HrRequestsWidget'
import HrAttendanceWidget from './HrAttendanceWidget'
import NotificationsWidget from './NotificationsWidget'
import { WidgetCard, WidgetState } from './BlvParts'
import { DEFAULT_WIDGETS, effectiveWidgets, widgetAllowed, widgetColumns } from '../model'

function OriginalOverviewCards({ kind }) {
  if (kind === 'missions') return (
    <WidgetCard id="missions" icon="target" tone="finance" title="Nhiệm vụ của tôi" sub="Hoàn thành để tích điểm đổi quà">
      <div className="blv-points">
        <div className="blv-points-main">
          <div className="blv-points-num">— <span>điểm</span></div>
          <div className="blv-points-bar" aria-hidden="true" />
          <div className="blv-points-cap">Chưa có dữ liệu điểm thưởng</div>
        </div>
        <button type="button" className="blv-btn ghost" disabled><Icon name="gift" size={14} />Đổi quà</button>
      </div>
      <div className="blv-list-empty"><Icon name="inbox" size={18} /><div><strong>Chưa có dữ liệu nhiệm vụ</strong></div></div>
    </WidgetCard>
  )
  if (kind === 'leave') return (
    <WidgetCard id="leave" icon="sun" tone="finance" title="Ngày phép" sub="Thông tin nghỉ phép">
      <div className="blv-leave-summary">
        <div className="blv-leave-ring"><strong>—</strong><span>còn lại</span></div>
        <div className="blv-leave-legend">
          <div><span>Còn lại</span><strong>—</strong></div>
          <div><span>Đã dùng</span><strong>—</strong></div>
          <div><span>Chờ duyệt</span><strong>—</strong></div>
        </div>
      </div>
      <span className="blv-w-sub">Chưa có dữ liệu ngày phép</span>
    </WidgetCard>
  )
  return (
    <WidgetCard id="otherStats" icon="grid" tone="qs" title="Thông số khác" sub="Truy cập nhanh">
      <div className="blv-overview-stats">
        {['Dự án đang tham gia', 'Điểm KPI quý này', 'Tin nhắn chưa đọc', 'Đơn mua hàng chờ duyệt'].map(label => (
          <div key={label}><span>{label}</span><strong>—</strong></div>
        ))}
      </div>
      <span className="blv-w-sub">Chưa có dữ liệu tổng hợp</span>
    </WidgetCard>
  )
}

export default function OverviewTab({
  overview, prefs, caps, busy, salesBusyId, notifBusyId, notifAllBusy, requestInbox,
  onTodoToggle, onTodoEdit, onTodoDelete, onHrCreate, onOpenHr,
  onNotifRead, onNotifReadAll, onNotifOpen, onSalesComplete, onGoTab, onOpenPrefs,
}) {
  const { status, data, error, refreshing, refreshError, reload } = overview

  if (status === 'loading' || status === 'idle') {
    return <div className="blv-tab"><WidgetState kind="loading" message="Đang tải Bàn làm việc…" /></div>
  }
  if (status === 'forbidden') {
    return <div className="blv-tab"><StatusView kind="forbidden" title="Không có quyền xem Bàn làm việc" message={error && error.message} onRetry={reload} /></div>
  }
  if (status === 'error' || !data) {
    return <div className="blv-tab"><StatusView kind="error" title="Không tải được Bàn làm việc" message={error && error.message} onRetry={reload} /></div>
  }

  const inboxActive = !!requestInbox && (requestInbox.status === 'ready' || requestInbox.status === 'loading' || requestInbox.status === 'idle')
  const allowed = DEFAULT_WIDGETS.filter(id => widgetAllowed(data, id) || (id === 'approvals' && inboxActive))
  const visible = effectiveWidgets(prefs, allowed)
  const columns = widgetColumns(prefs, allowed)
  const common = { overview: data, refreshing, onRetry: reload }
  const retry = reload

  return (
    <div className="blv-tab">
      {refreshError ? (
        <div className="blv-alert warn" role="alert">
          <span>Không tải lại được dữ liệu: {refreshError.message || 'lỗi mạng'} Các khối đã tải trước đó vẫn được giữ.</span>
          <button type="button" className="blv-btn ghost sm" disabled={refreshing} onClick={retry}>{refreshing ? 'Đang tải lại…' : 'Thử lại'}</button>
        </div>
      ) : null}

      {visible.length === 0 ? (
        <WidgetState kind="empty" title="Chưa có khối nào để hiển thị" message="Bạn đã ẩn tất cả khối hoặc chưa được cấp quyền xem nguồn dữ liệu nào.">
          <button type="button" className="blv-btn" onClick={onOpenPrefs}>Mở tùy chọn hiển thị</button>
        </WidgetState>
      ) : (
        <div className="blv-grid">
          {columns.map((column, index) => <div className="blv-grid-column" key={index}>
          {column.map(id => {
            if (id === 'missions' || id === 'leave' || id === 'otherStats') {
              return <OriginalOverviewCards key={id} kind={id} />
            }
            if (id === 'tasks') {
              return <TasksWidget key={id} {...common} salesBusyId={salesBusyId} onCompleteSales={onSalesComplete} onGoTasks={section => onGoTab('tasks', { section })} />
            }
            if (id === 'todos') {
              return (
                <TodosWidget key={id} {...common} caps={caps} busy={busy}
                  onToggle={onTodoToggle} onEdit={onTodoEdit} onDelete={onTodoDelete}
                  onGoPersonal={() => onGoTab('tasks', { section: 'personal' })} />
              )
            }
            if (id === 'approvals') {
              return <ApprovalsWidget key={id} {...common} requestInbox={requestInbox} onGoRequests={() => onGoTab('requests', { anchor: 'blv-approval-queue', view: 'inbox' })} />
            }
            if (id === 'hrRequests') {
              return <HrRequestsWidget key={id} {...common} caps={caps} onCreate={onHrCreate} onOpen={onOpenHr} onGoRequests={() => onGoTab('requests')} />
            }
            if (id === 'hrAttendance') {
              return <HrAttendanceWidget key={id} {...common} />
            }
            if (id === 'notifications') {
              return (
                <NotificationsWidget key={id} {...common} busyId={notifBusyId} allBusy={notifAllBusy}
                  onRead={onNotifRead} onReadAll={onNotifReadAll} onOpen={onNotifOpen} />
              )
            }
            return null
          })}
          </div>)}
        </div>
      )}
    </div>
  )
}
