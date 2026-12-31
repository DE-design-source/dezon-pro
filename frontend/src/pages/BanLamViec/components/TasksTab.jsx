/* Tab Công việc: Phụ trách, Theo dõi (từ overview theo nguồn) và Cá nhân (todo phân trang từ route riêng). */
import Icon from '../../../components/ui/Icon'
import StatusView from '../../QS/components/common/StatusView'
import TaskList from './TaskList'
import TodoList from './TodoList'
import { ListEmpty, SourceStatus, WidgetState } from './BlvParts'
import { TODO_STATUS, WIDGETS, groupSources, sourceStateOf } from '../model'

const SECTIONS = [
  { id: 'assigned', label: 'Phụ trách' },
  { id: 'created', label: 'Theo dõi' },
  { id: 'personal', label: 'Cá nhân' },
]

export default function TasksTab({
  overview, taskSection, setTaskSection, todosFilter, setTodosFilter,
  todosPage, caps, todoBusy, salesBusyId, onSalesComplete,
  onTodoToggle, onTodoEdit, onTodoDelete, onTodoCreate,
}) {
  const { status, data, error, refreshing, refreshError, reload } = overview

  if (status === 'loading' || status === 'idle') return <div className="blv-tab"><WidgetState kind="loading" message="Đang tải công việc…" /></div>
  if (status === 'forbidden') return <div className="blv-tab"><StatusView kind="forbidden" title="Không có quyền xem công việc" message={error && error.message} onRetry={reload} /></div>
  if (status === 'error' || !data) return <div className="blv-tab"><StatusView kind="error" title="Không tải được công việc" message={error && error.message} onRetry={reload} /></div>

  const keys = WIDGETS.tasks.sources
  const g = groupSources(data, keys)
  const tasks = (data.tasks || []).filter(t => sourceStateOf(data, t.source).state === 'ok')
  const shown = taskSection === 'created' ? tasks.filter(t => t.relation === 'created') : tasks.filter(t => t.relation !== 'created')

  const todoKeys = WIDGETS.todos.sources
  const todoGroup = groupSources(data, todoKeys)

  return (
    <div className="blv-tab">
      {refreshError ? (
        <div className="blv-alert warn" role="alert">
          <span>Không tải lại được dữ liệu: {refreshError.message || 'lỗi mạng'}</span>
          <button type="button" className="blv-btn ghost sm" disabled={refreshing} onClick={reload}>{refreshing ? 'Đang tải lại…' : 'Thử lại'}</button>
        </div>
      ) : null}
      <div className="blv-card">
        <div className="blv-card-head">
          {taskSection === 'personal' ? (
            <div className="blv-seg" role="group" aria-label="Lọc việc cá nhân">
              {TODO_STATUS.map(f => (
                <button key={f.id} type="button" className={todosFilter === f.id ? 'active' : ''} aria-pressed={todosFilter === f.id}
                  onClick={() => setTodosFilter(f.id)}>{f.label}</button>
              ))}
            </div>
          ) : <div className="blv-card-title-wrap">
            <span className="blv-w-ico tone-accent"><Icon name="list" size={16} /></span>
            <div>
              <h2 className="blv-card-title">Công việc</h2>
            </div>
          </div>}
          <div className="blv-toolbar-right blv-task-head-actions">
          <div className="blv-seg" role="tablist" aria-label="Nhóm công việc">
            {SECTIONS.map(s => (
              <button key={s.id} type="button" role="tab" aria-selected={taskSection === s.id}
                className={taskSection === s.id ? 'active' : ''} onClick={() => setTaskSection(s.id)}>{s.label}</button>
            ))}
          </div>
          {taskSection === 'personal' && caps && caps.todoCreate ? (
            <button type="button" className="blv-btn sm" onClick={onTodoCreate}><Icon name="plus" size={14} stroke={2.4} />Thêm việc</button>
          ) : null}
          </div>
        </div>

        {taskSection === 'personal' ? (
          <>
            <SourceStatus overview={data} keys={todoKeys} onRetry={reload} refreshing={refreshing} />

            {todosPage.status === 'loading' || todosPage.status === 'idle' ? (
              <WidgetState kind="loading" message="Đang tải việc cá nhân…" />
            ) : todosPage.status === 'forbidden' ? (
              <WidgetState kind="forbidden" title="Không có quyền xem việc cá nhân" message={(todosPage.error && todosPage.error.message) || ''} />
            ) : todosPage.status === 'error' ? (
              <WidgetState kind="error" title="Không tải được việc cá nhân" message={todosPage.error && todosPage.error.message} onRetry={todosPage.reload} />
            ) : todosPage.items.length === 0 ? (
              <ListEmpty completeText="Chưa có việc cá nhân nào" group={todoGroup} onRetry={todosPage.reload} />
            ) : (
              <>
                <TodoList items={todosPage.items} caps={caps} busy={todoBusy} onToggle={onTodoToggle} onEdit={onTodoEdit} onDelete={onTodoDelete} />
                {todosPage.moreError ? (
                  <div className="blv-alert err" role="alert">
                    <span>Không tải thêm được: {todosPage.moreError.message}</span>
                    <button type="button" className="blv-btn ghost sm" disabled={todosPage.loadingMore} onClick={todosPage.loadMore}>Thử lại</button>
                  </div>
                ) : null}
                {todosPage.nextCursor ? (
                  <div className="blv-more">
                    <button type="button" className="blv-btn ghost" disabled={todosPage.loadingMore} onClick={todosPage.loadMore}>
                      {todosPage.loadingMore ? 'Đang tải thêm…' : 'Tải thêm'}
                    </button>
                  </div>
                ) : <p className="blv-empty-line">Đã tải hết danh sách hiện tại.</p>}
              </>
            )}
          </>
        ) : (
          <>
            <SourceStatus overview={data} keys={keys} onRetry={reload} refreshing={refreshing} />
            {shown.length === 0 ? (
              <ListEmpty completeText={taskSection === 'assigned' ? 'Chưa có việc bạn phụ trách' : 'Chưa có việc bạn theo dõi'} group={g} onRetry={reload} />
            ) : (
              <TaskList tasks={shown} today={data.today} busyId={salesBusyId} onCompleteSales={onSalesComplete} />
            )}
          </>
        )}
      </div>
    </div>
  )
}
