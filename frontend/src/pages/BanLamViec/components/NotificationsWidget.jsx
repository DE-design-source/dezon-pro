/* Khối Thông báo: đọc / đọc tất cả qua API nguồn rồi đồng bộ lại chuông; không tự suy công ty từ nội dung. */
import NotificationList from './NotificationList'
import { ListEmpty, WidgetCard, WidgetSources } from './BlvParts'
import { groupSources, sourceStateOf } from '../model'

export default function NotificationsWidget({ overview, busyId, allBusy, onRead, onReadAll, onOpen, refreshing, onRetry }) {
  const keys = ['notifications']
  const g = groupSources(overview, keys)
  const st = sourceStateOf(overview, 'notifications')
  const items = overview.notifications || []
  const hasUnread = items.some(n => !n.isRead)
  return (
    <WidgetCard
      id="notifications"
      title="Thông báo"
      icon="bell"
      tone="finance"
      actions={st.state === 'ok' ? (
        <button type="button" className="blv-btn ghost sm" disabled={!hasUnread || !onReadAll || allBusy} onClick={onReadAll}>
          {allBusy ? 'Đang lưu…' : 'Đọc tất cả'}
        </button>
      ) : null}
      footer={<WidgetSources overview={overview} keys={keys} onRetry={onRetry} refreshing={refreshing} />}
    >
      {st.state !== 'ok' ? (
        <ListEmpty group={g} onRetry={onRetry} />
      ) : items.length === 0 ? (
        <ListEmpty completeText="Chưa có thông báo nào" group={g} onRetry={onRetry} />
      ) : (
        <NotificationList items={items} busyId={busyId} onRead={onRead} onOpen={onOpen} />
      )}
    </WidgetCard>
  )
}
