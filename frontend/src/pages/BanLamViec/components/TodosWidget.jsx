/* Khối Việc cá nhân ở Tổng quan — tạo/sửa/xóa theo capability server, chỉ hiện việc đang mở. */
import Icon from '../../../components/ui/Icon'
import TodoList from './TodoList'
import { ListEmpty, WidgetCard, WidgetSources } from './BlvParts'
import { OVERVIEW_PREVIEW_LIMIT, WIDGETS, groupSources, sourceStateOf } from '../model'

export default function TodosWidget({ overview, caps, busy, onToggle, onEdit, onDelete, onGoPersonal, refreshing, onRetry }) {
  const keys = WIDGETS.todos.sources
  const g = groupSources(overview, keys)
  const items = sourceStateOf(overview, 'todos').state === 'ok' ? (overview.todos || []) : []
  return (
    <WidgetCard
      id="todos"
      title="Việc cá nhân"
      icon="checkCircle"
      tone="success"
      actions={<button type="button" className="blv-link" onClick={onGoPersonal} aria-label="Xem tất cả việc cá nhân">Xem tất cả <Icon name="chevron" size={14} /></button>}
      footer={<WidgetSources overview={overview} keys={keys} onRetry={onRetry} refreshing={refreshing} />}
    >
      {items.length === 0 ? (
        <ListEmpty completeText="Chưa có việc cá nhân nào" group={g} onRetry={onRetry} />
      ) : (
        <TodoList items={items.slice(0, OVERVIEW_PREVIEW_LIMIT)} caps={caps} busy={busy} onToggle={onToggle} onEdit={onEdit} onDelete={onDelete} />
      )}
    </WidgetCard>
  )
}
