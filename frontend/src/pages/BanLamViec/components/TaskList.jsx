/* Danh sách công việc từ nguồn (Sales, Delivery, Marketing, IT) — chỉ mở hồ sơ hoặc hoàn tất khi nguồn cho phép. */
import { Link } from 'react-router-dom'
import Icon from '../../../components/ui/Icon'
import { SALES_QUICK_WRITE_ENABLED, TASK_SOURCE_LABELS, fmtDateVN, sanitizeDestination } from '../model'
import { StatusChip } from './BlvParts'

const SOURCE_ICON = { sales: 'trendUp', delivery: 'layers', marketing: 'send', it: 'laptop' }
const SOURCE_TONE = { sales: 'accent', delivery: 'attendance', marketing: 'finance', it: 'success' }

export default function TaskList({ tasks, today, busyId, onCompleteSales }) {
  return (
    <div className="blv-list">
      {(tasks || []).map(task => {
        const key = task.source + ':' + task.sourceId
        const busy = busyId === key || busyId === task.sourceId
        const overdue = !!(task.dueDate && today && task.dueDate < today && task.done === false)
        const dest = sanitizeDestination(task.destination)
        const content = <>
          <span className={`blv-row-ico tone-${SOURCE_TONE[task.source] || 'accent'}`}><Icon name={SOURCE_ICON[task.source] || 'list'} size={15} /></span>
          <span className="blv-row-main"><span className="blv-row-title">{task.title || '(không có tiêu đề)'}</span>
            <span className="blv-row-meta">{TASK_SOURCE_LABELS[task.source] || task.source}{task.statusLabel ? ' · ' + task.statusLabel : ''}{task.dueDate ? ' · Hạn ' + fmtDateVN(task.dueDate) : ' · Không có hạn'}</span></span>
          {overdue ? <StatusChip tone="danger">Quá hạn</StatusChip> : null}
          {dest ? <Icon name="chevron" size={15} /> : null}
        </>
        return (
          <div key={key} className={`blv-row blv-task-row${task.done === true ? ' done' : ''}`}>
            {dest ? <Link to={dest.path} className="blv-task-open">{content}</Link> : <div className="blv-task-open">{content}</div>}
            {task.source === 'sales' && task.canComplete && SALES_QUICK_WRITE_ENABLED && onCompleteSales ? (
              <button type="button" className="blv-btn ghost sm" disabled={busy} aria-label={(task.done === true ? 'Mở lại: ' : 'Hoàn tất: ') + (task.title || '')} onClick={() => onCompleteSales(task)}>{busy ? 'Đang lưu…' : task.done === true ? 'Mở lại' : 'Hoàn tất'}</button>
            ) : null}
          </div>
        )
      })}
    </div>
  )
}
