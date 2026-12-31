/* Tab Nhiệm vụ: việc thật của công ty (lib/useMktTasks), danh sách bên trái, tìm / lọc / nhóm, chế độ Danh sách và Kanban 6 cột */
import { canMove, canMoveTo, filterTasks, groupTasks, peopleOf, taskLists } from '../lib/taskModel'
import MktBoard from './MktBoard'
import { AvatarStack } from './MktCommon'
import TaskList from './tasks/TaskList'
import './tasks/tasks.css'

/* Dòng / thẻ mở chi tiết bằng chuột hoặc phím Enter */
const opens = fn => ({ tabIndex: 0, onClick: fn, onKeyDown: e => { if (e.key === 'Enter' && e.target === e.currentTarget) fn() } })

function People({ task }) {
  const list = peopleOf(task)
  return <AvatarStack ids={list.map(p => p.id)} staff={list} />
}

/* username = người đang xem (ô Xem với vai trò), me = tài khoản đang đăng nhập: chỉ me bấm giờ được;
   moves, onMove: lib/useMktStatus; nhân viên kéo thẻ được tới Chờ duyệt, quản trị kéo được mọi cột; onRefuse: thả vào cột không được phép */
export default function MktTasksTab({ box, ui, username, me, needCompany, accessError, onRetryAccess, onPatchUi, onOpenTask, onStart, onPause, moves, onMove, onRefuse }) {
  if (needCompany) return <div className="mk-card mk-empty">Chọn công ty (Xem như công ty) để xem việc Marketing.</div>
  if (accessError) {
    return (
      <div className="mk-card mk-empty" role="alert">
        <p style={{ margin: '0 0 12px' }}>Không tải được phân quyền: {accessError}</p>
        <button type="button" className="mk-btn" onClick={onRetryAccess}>Thử lại</button>
      </div>
    )
  }
  if (box.status === 'loading') return <div className="mk-card mk-empty" role="status">Đang tải việc…</div>
  if (box.status === 'error') {
    return (
      <div className="mk-card mk-empty" role="alert">
        <p style={{ margin: '0 0 12px' }}>Không tải được danh sách việc: {box.error}</p>
        <button type="button" className="mk-btn" onClick={() => box.reload(false)}>Thử lại</button>
      </div>
    )
  }

  const { tasks, pages, types, canCreate, canApprove, running } = box.data
  const can = { create: canCreate, approve: canApprove }
  const runId = running && running.taskId
  const pageName = id => (pages.find(p => p.id === id) || { name: id }).name
  const typeName = id => (types.find(t => t.id === id) || { name: id }).name
  const lists = taskLists(username, canApprove, pages)
  // khoá riêng (không dùng ui.list của bản mẫu còn trong trình duyệt): lần đầu mở là Việc của tôi
  const cur = lists.find(l => l[0] === ui.taskList) || lists[0]
  const page = pages.some(p => p.id === ui.fp) ? ui.fp : ''
  const vm = ui.vm || 'kb'
  const grp = ui.grp || 'week'
  const shown = filterTasks(tasks.filter(cur[2]), { page, q: ui.q })

  const renderBody = () => {
    if (vm === 'kb') {
      return (
        <MktBoard
          tasks={shown} moves={moves} opens={opens} onOpenTask={onOpenTask} onMove={onMove}
          canDrag={t => canMove(t, me, can)} canDrop={(t, c) => canMoveTo(t, c, me, can)} onRefuse={onRefuse}
          renderPeople={t => <People task={t} />}
        />
      )
    }
    if (!shown.length) return <div className="mk-card mk-muted mk-tasks-none">Không có task nào ở đây.</div>
    return (
      <TaskList
        groups={groupTasks(shown, grp, pageName)} grp={grp} collapsed={ui.collapsed}
        onToggle={(label, next) => onPatchUi({ collapsed: { ...(ui.collapsed || {}), [label]: next } })}
        me={me} runId={runId} pageName={pageName} typeName={typeName} opens={opens}
        renderPeople={t => <People task={t} />} onOpenTask={onOpenTask} onStart={onStart} onPause={onPause}
      />
    )
  }

  return (
    <section className="mk-view mk-tasks">
      <div className="mk-row" style={{ marginBottom: 12 }}>
        <div className="mk-seg" role="group" aria-label="Danh sách">
          {lists.map(([key, label, fn]) => (
            <button key={key} type="button" className={cur[0] === key ? 'on' : undefined} onClick={() => onPatchUi({ taskList: key })}>
              {label}
              <small>{tasks.filter(fn).length}</small>
            </button>
          ))}
        </div>

        <select className="mk-filter-sel" aria-label="Lọc page" value={page} onChange={e => onPatchUi({ fp: e.target.value })}>
          <option value="">Mọi page</option>
          {pages.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
        </select>
        <select className="mk-filter-sel" aria-label="Nhóm theo" value={grp} onChange={e => onPatchUi({ grp: e.target.value })}>
          <option value="week">Nhóm theo tuần</option>
          <option value="page">Nhóm theo page</option>
          <option value="st">Nhóm theo trạng thái</option>
        </select>
        <input
          type="text"
          placeholder="Tìm task…"
          aria-label="Tìm task"
          value={ui.q || ''}
          onChange={e => onPatchUi({ q: e.target.value })}
          style={{ flex: '1 1 180px' }}
        />
        <div className="mk-seg">
          <button type="button" className={vm === 'kb' ? 'on' : undefined} onClick={() => onPatchUi({ vm: 'kb' })}>Bảng</button>
          <button type="button" className={vm === 'list' ? 'on' : undefined} onClick={() => onPatchUi({ vm: 'list' })}>Danh sách</button>
        </div>
      </div>
      {box.stale && (
        <div className="mk-row mk-small" role="status" style={{ marginBottom: 12 }}>
          <span className="mk-late">Chưa cập nhật được, đang hiện dữ liệu cũ: {box.stale}</span>
          <button type="button" className="mk-btn sm" onClick={() => box.reload(true)}>Thử lại</button>
        </div>
      )}
      {renderBody()}
    </section>
  )
}
