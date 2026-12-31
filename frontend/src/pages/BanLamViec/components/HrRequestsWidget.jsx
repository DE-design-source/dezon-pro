/* Khối Đơn HR của tôi ở Tổng quan. */
import Icon from '../../../components/ui/Icon'
import HrRequestList from './HrRequestList'
import { ListEmpty, WidgetCard, WidgetSources } from './BlvParts'
import { OVERVIEW_PREVIEW_LIMIT, WIDGETS, groupSources, sourceStateOf } from '../model'

export default function HrRequestsWidget({ overview, caps, onCreate, onOpen, onGoRequests, refreshing, onRetry }) {
  const keys = WIDGETS.hrRequests.sources
  const g = groupSources(overview, keys)
  const items = sourceStateOf(overview, 'hrRequests').state === 'ok' ? (overview.hrRequests || []) : []
  return (
    <WidgetCard
      id="hrRequests"
      title="Đơn HR của tôi"
      icon="fileText"
      tone="accent"
      actions={<>
        {caps?.hrRequestCreate ? <button type="button" className="blv-btn sm" onClick={onCreate}><Icon name="plus" size={14} />Tạo đơn</button> : null}
        <button type="button" className="blv-link" onClick={onGoRequests} aria-label="Xem tất cả đơn HR">Xem tất cả <Icon name="chevron" size={14} /></button>
      </>}
      footer={<WidgetSources overview={overview} keys={keys} onRetry={onRetry} refreshing={refreshing} includeDestinations={false} />}
    >
      {items.length === 0 ? (
        <ListEmpty completeText="Chưa có đơn HR nào" group={g} onRetry={onRetry} />
      ) : (
        <HrRequestList items={items.slice(0, OVERVIEW_PREVIEW_LIMIT)} onOpen={onOpen} showProgress={false} />
      )}
    </WidgetCard>
  )
}
