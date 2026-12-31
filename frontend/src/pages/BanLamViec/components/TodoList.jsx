/* Danh sách việc cá nhân — dùng ở widget Tổng quan và tab Công việc. */
import Icon from '../../../components/ui/Icon'
import { PRIORITY_LABELS, fmtDateVN, todoDepartment } from '../model'
import { PriorityChip } from './BlvParts'

export default function TodoList({ items, caps, busy, onToggle, onEdit, onDelete }) {
  const canEdit = !!(caps && caps.todoEdit)
  const canDelete = !!(caps && caps.todoDelete)
  return (
    <div className="blv-list">
      {(items || []).map(todo => {
        const isBusy = !!(busy && busy[todo.id])
        const title = todo.title || '(không có tên)'
        return (
          <div key={todo.id} className={`blv-row blv-todo-row${todo.done ? ' done' : ''}`}>
            {canEdit ? (
              <button type="button" className={`blv-check${todo.done ? ' on' : ''}`} aria-pressed={!!todo.done}
                aria-label={(todo.done ? 'Mở lại việc: ' : 'Đánh dấu hoàn thành: ') + title}
                title={todo.done ? 'Mở lại việc' : 'Đánh dấu hoàn thành'}
                disabled={isBusy} onClick={() => onToggle && onToggle(todo)}>
                <Icon name="check" size={11} stroke={3} />
              </button>
            ) : (
              <span className={`blv-check static${todo.done ? ' on' : ''}`} aria-hidden="true"><Icon name="check" size={11} stroke={3} /></span>
            )}
            <div className="blv-row-main">
                    <div className="blv-row-title">{title}</div>
              <div className="blv-row-meta">
                {todo.dueDate ? `Hạn ${fmtDateVN(todo.dueDate)}` : 'Không có hạn'}
                {(() => { const dept = todoDepartment(todo); return dept ? ` · Phòng ban: ${dept.name}` : '' })()}
                {todo.note ? <span className="blv-note-inline" title={todo.note}> · {todo.note}</span> : null}
              </div>
            </div>
            <PriorityChip priority={todo.priority} />
            {(canEdit || canDelete) ? (
              <div className="blv-row-actions">
                {canEdit ? (
                  <button type="button" className="blv-icon-btn sm" title={`Sửa việc: ${title}`} aria-label={`Sửa việc: ${title}`}
                    disabled={isBusy} onClick={() => onEdit && onEdit(todo)}>
                    <Icon name="edit" size={15} />
                  </button>
                ) : null}
                {canDelete ? (
                  <button type="button" className="blv-icon-btn sm danger" title={`Xóa việc: ${title}`} aria-label={`Xóa việc: ${title}`}
                    disabled={isBusy} onClick={() => onDelete && onDelete(todo)}>
                    <Icon name="trash" size={15} />
                  </button>
                ) : null}
              </div>
            ) : null}
          </div>
        )
      })}
    </div>
  )
}
