/* Khối Chờ xử lý ở Tổng quan: hàng chờ đã qua cổng nguồn và scope ở server, mở hồ sơ nguồn theo quyền được cấp. */
import Icon from '../../../components/ui/Icon'
import ApprovalList from './ApprovalList'
import { ListEmpty, WidgetCard, WidgetSources, WidgetState } from './BlvParts'
import { OVERVIEW_PREVIEW_LIMIT, WIDGETS, groupSources, sortRequestsOldestFirst, sourceStateOf } from '../model'

export default function ApprovalsWidget({ overview, requestInbox, onGoRequests, refreshing, onRetry }) {
  const keys = WIDGETS.approvals.sources
  const g = groupSources(overview, keys)
  const items = (overview.approvals || []).filter(x => sourceStateOf(overview, x.source).state === 'ok')
  const inboxReady = !!requestInbox && requestInbox.status === 'ready'
  const inboxLoading = !!requestInbox && (requestInbox.status === 'loading' || requestInbox.status === 'idle')
  const requestItems = inboxReady && Array.isArray(requestInbox.items) ? sortRequestsOldestFirst(requestInbox.items) : []
  const shownItems = items.slice(0, OVERVIEW_PREVIEW_LIMIT)
  const shownRequests = requestItems.slice(0, OVERVIEW_PREVIEW_LIMIT)
  return (
    <WidgetCard
      id="approvals"
      title="Chờ xử lý"
      icon="shield"
      tone="finance"
      actions={<button type="button" className="blv-link" onClick={onGoRequests}>Xem yêu cầu <Icon name="chevron" size={14} /></button>}
      footer={<WidgetSources overview={overview} keys={keys} onRetry={onRetry} refreshing={refreshing} />}
    >
      {items.length === 0 && requestItems.length === 0 ? (
        inboxLoading ? (
          <WidgetState kind="loading" message="Đang tải mục chờ xử lý…" />
        ) : (
          <ListEmpty completeText="Không có mục nào chờ xử lý" group={g} onRetry={onRetry} />
        )
      ) : (
        <ApprovalList items={shownItems} requestItems={shownRequests} overview={overview} />
      )}
    </WidgetCard>
  )
}
