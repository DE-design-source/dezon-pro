/* Tab Nhiệm vụ: việc thật của công ty (lib/useMktTasks), danh sách bên trái, tìm / lọc / nhóm, chế độ Danh sách và Kanban 6 cột */
import { DOW, ST, dm, parseDate } from '../lib/mktEngine'
import { filterTasks, groupTasks, isLate, peopleOf, taskLists } from '../lib/taskModel'
import { AvatarStack, StatusPill } from './MktCommon'

const COLS = ['todo', 'doing', 'review', 'fix', 'approved', 'posted']
const KB_MAX = 40

/* Dòng / thẻ mở chi tiết bằng chuột hoặc phím Enter */
const opens = fn => ({ tabIndex: 0, onClick: fn, onKeyDown: e => { if (e.key === 'Enter' && e.target === e.currentTarget) fn() } })

function People({ task }) {
  const list = peopleOf(task)
  return <AvatarStack ids={list.map(p => p.id)} staff={list} />
}

export default function MktTasksTab({ box, ui, username, needCompany, accessError, onRetryAccess, onPatchUi, onOpenTask, onCreate }) {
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

  const { tasks, pages, types, canCreate } = box.data
  const pageName = id => (pages.find(p => p.id === id) || { name: id }).name
  const typeName = id => (types.find(t => t.id === id) || { name: id }).name
  const lists = taskLists(username, canCreate, pages)
  // khoá riêng (không dùng ui.list của bản mẫu còn trong trình duyệt): lần đầu mở là Việc của tôi
  const cur = lists.find(l => l[0] === ui.taskList) || lists[0]
  const page = pages.some(p => p.id === ui.fp) ? ui.fp : ''
  const vm = ui.vm || 'kb'
  const grp = ui.grp || 'week'
  const shown = filterTasks(tasks.filter(cur[2]), { page, q: ui.q })

  const renderBoard = () => (
    <div className="mk-kb">
      {COLS.map(c => {
        const cs = shown.filter(t => t.status === c)
        return (
          <div key={c}>
            <h3>
              <span>{ST[c]}</span>
              <small className="mk-muted">{cs.length}</small>
            </h3>
            {cs.slice(0, KB_MAX).map(t => (
              <div key={t.id} className="mk-kc" {...opens(() => onOpenTask(t.id))}>
                <div>{t.title}</div>
                <div className="mk-row">
                  <People task={t} />
                  <span className="mk-sp" />
                  <span className={isLate(t) ? 'mk-late' : undefined}>{dm(t.deadline)}</span>
                </div>
              </div>
            ))}
            {cs.length > KB_MAX && <p className="mk-small mk-muted">+{cs.length - KB_MAX} task khác, xem ở kiểu Danh sách</p>}
          </div>
        )
      })}
    </div>
  )

  const renderList = () => groupTasks(shown, grp, pageName).map(([label, items]) => {
    const collapsed = !!ui.collapsed?.[label]
    return (
      <div key={label} className="mk-grp">
        <button
          type="button"
          aria-expanded={!collapsed}
          onClick={() => onPatchUi({ collapsed: { ...(ui.collapsed || {}), [label]: !collapsed } })}
        >
          <span>{collapsed ? '▸' : '▾'} {label}</span>
          <small>{items.length}</small>
        </button>
        {!collapsed && (
          <div className="mk-card mk-scroll">
            <table className="mk-tbl mk-stack mk-task-tbl">
              <colgroup>
                <col className="mk-col-task" />
                <col className="mk-col-st" />
                <col className="mk-col-who" />
                <col className="mk-col-dl" />
              </colgroup>
              <thead>
                <tr>
                  <th>Task</th>
                  <th>Trạng thái</th>
                  <th>Người làm</th>
                  <th>Deadline</th>
                </tr>
              </thead>
              <tbody>
                {items.map(t => (
                  <tr key={t.id} className="click" {...opens(() => onOpenTask(t.id))}>
                    <td data-l="Task">
                      <div className="mk-tt">
                        {t.title}
                        <small>{pageName(t.page)} · {typeName(t.type)}</small>
                      </div>
                    </td>
                    <td data-l="Trạng thái"><StatusPill task={{ type: t.type, st: t.status }} /></td>
                    <td data-l="Người làm"><People task={t} /></td>
                    <td data-l="Deadline" className={isLate(t) ? 'mk-dl mk-late' : 'mk-dl'}>
                      {DOW[parseDate(t.deadline).getDay()]} {dm(t.deadline)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    )
  })

  const renderBody = () => {
    if (!tasks.length) {
      return (
        <div className="mk-card mk-empty">
          <p style={{ margin: canCreate ? '0 0 12px' : 0 }}>
            {canCreate ? 'Chưa có việc nào. Tạo việc đầu tiên và giao cho người trong phòng Marketing.' : 'Chưa có việc nào. Việc lead giao sẽ hiện ở đây.'}
          </p>
          {canCreate && <button type="button" className="mk-btn pri" onClick={onCreate}>Tạo task</button>}
        </div>
      )
    }
    if (!shown.length) {
      const filtered = page || (ui.q || '').trim()
      return (
        <div className="mk-card mk-empty">
          <p style={{ margin: filtered ? '0 0 12px' : 0 }}>{filtered ? 'Không có việc nào khớp bộ lọc.' : `Không có việc nào trong "${cur[1]}".`}</p>
          {filtered && <button type="button" className="mk-btn" onClick={() => onPatchUi({ fp: '', q: '' })}>Bỏ lọc</button>}
        </div>
      )
    }
    return vm === 'kb' ? renderBoard() : renderList()
  }

  return (
    <section className="mk-view">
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
