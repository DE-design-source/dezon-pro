/* Khối Công việc cần làm ở Tổng quan: tách Phụ trách / Theo dõi, chỉ chứa dữ liệu từ nguồn ok. */
import { useId, useState } from 'react'
import Icon from '../../../components/ui/Icon'
import TaskList from './TaskList'
import { ListEmpty, WidgetCard, WidgetSources } from './BlvParts'
import { OVERVIEW_PREVIEW_LIMIT, WIDGETS, groupSources, sourceStateOf } from '../model'

export default function TasksWidget({ overview, salesBusyId, onCompleteSales, onGoTasks, refreshing, onRetry }) {
  const [selected, setSelected] = useState(null)
  const tabsId = useId()
  const keys = WIDGETS.tasks.sources
  const g = groupSources(overview, keys)
  const tasks = (overview.tasks || []).filter(t => sourceStateOf(overview, t.source).state === 'ok')
  const assigned = tasks.filter(t => t.relation !== 'created')
  const created = tasks.filter(t => t.relation === 'created')
  const seg = selected || (assigned.length === 0 && created.length > 0 ? 'created' : 'assigned')
  const shown = seg === 'assigned' ? assigned : created
  const segments = [
    { id: 'assigned', label: 'Phụ trách', count: assigned.length },
    { id: 'created', label: 'Theo dõi', count: created.length },
  ]
  const selectByKey = e => {
    const next = e.key === 'Home' ? 'assigned' : e.key === 'End' ? 'created'
      : e.key === 'ArrowLeft' || e.key === 'ArrowRight' ? (seg === 'assigned' ? 'created' : 'assigned') : null
    if (!next) return
    e.preventDefault()
    setSelected(next)
    document.getElementById(`${tabsId}-${next}`)?.focus()
  }

  return (
    <WidgetCard
      id="tasks"
      title="Công việc cần làm"
      icon="list"
      tone="accent"
      actions={<button type="button" className="blv-link" onClick={() => onGoTasks(seg)}>Xem công việc <Icon name="chevron" size={14} /></button>}
      footer={<WidgetSources overview={overview} keys={keys} onRetry={onRetry} refreshing={refreshing} includeDestinations={false} />}
    >
      <>
          <div className="blv-seg" role="tablist" aria-label="Nhóm công việc" onKeyDown={selectByKey}>
            {segments.map(s => (
              <button key={s.id} id={`${tabsId}-${s.id}`} type="button" role="tab" aria-selected={seg === s.id}
                aria-controls={`${tabsId}-list`} tabIndex={seg === s.id ? 0 : -1}
                className={seg === s.id ? 'active' : ''} onClick={() => setSelected(s.id)}>
                {s.label}{s.count > 0 || g.emptySafe ? <span className="blv-seg-count">{s.count}</span> : null}
              </button>
            ))}
          </div>
          <div id={`${tabsId}-list`} className="blv-preview" role="tabpanel" aria-labelledby={`${tabsId}-${seg}`}>
            {shown.length === 0 ? (
              <ListEmpty completeText={seg === 'assigned' ? 'Chưa có việc bạn phụ trách' : 'Chưa có việc bạn theo dõi'} group={g} onRetry={onRetry} />
            ) : (
              <TaskList tasks={shown.slice(0, OVERVIEW_PREVIEW_LIMIT)} today={overview.today} busyId={salesBusyId} onCompleteSales={onCompleteSales} />
            )}
          </div>
      </>
    </WidgetCard>
  )
}
