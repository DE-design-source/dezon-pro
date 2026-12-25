/* Ngăn chi tiết task (chỉ xem): các bước trạng thái, mô tả, page, loại, người làm, content, deadline, lịch đăng, người tạo */
import { DOW, FLOW, ST, TEAMN, dm, hm, parseDate } from '../lib/mktEngine'
import { isLate, peopleOf } from '../lib/taskModel'
import { Avatar } from './MktCommon'

const day = iso => `${DOW[parseDate(iso).getDay()]} ${dm(iso)}/${iso.slice(0, 4)}`

function Person({ task, person }) {
  const list = peopleOf(task)
  const p = list.find(x => x.id === (person.id || 'x:' + person.name))
  return <span className="mk-who"><Avatar id={p.id} staff={list} /> {person.name}</span>
}

export default function MktTaskDrawer({ task, pages, types, onClose }) {
  if (!task) return <aside className="mk-dr" aria-label="Chi tiết task" />

  const page = pages.find(p => p.id === task.page) || { name: task.page }
  const type = types.find(t => t.id === task.type) || { name: task.type }
  const cur = FLOW.indexOf(task.status === 'fix' ? 'doing' : task.status)

  return (
    <aside className="mk-dr on" aria-label="Chi tiết task">
      <div className="mk-row">
        <span className="mk-small mk-muted">{TEAMN[page.team] ? `${TEAMN[page.team]} · ` : ''}T{task.id}</span>
        <span className="mk-sp" />
        <button type="button" className="mk-btn sm" onClick={onClose}>Đóng</button>
      </div>
      <h2 className="mk-dr-t">{task.title}</h2>

      <div className="mk-steps">
        {FLOW.map((s, i) => {
          const fix = task.status === 'fix' && s === 'doing'
          return <span key={s} className={fix ? 'x' : i < cur ? 'd' : i === cur ? 'c' : ''}>{fix ? ST.fix : ST[s]}</span>
        })}
      </div>

      <div className="mk-dr-cols">
        <div className="mk-dr-col">
          <div className="mk-box">
            <h3>Mô tả / brief</h3>
            {task.description
              ? <p className="mk-desc">{task.description}</p>
              : <p className="mk-small mk-muted" style={{ margin: 0 }}>Chưa có mô tả.</p>}
          </div>
        </div>
        <div className="mk-dr-col">
          <div className="mk-meta">
            <span>Page</span>
            <div>{page.name}</div>
            <span>Loại</span>
            <div>{type.name}</div>
            <span>Người làm</span>
            <div className="mk-row">{task.assignees.map(p => <Person key={p.id || p.name} task={task} person={p} />)}</div>
            <span>Content</span>
            <div>{task.contentBy ? <Person task={task} person={task.contentBy} /> : <span className="mk-muted">Không cần</span>}</div>
            <span>Deadline gửi duyệt</span>
            <div className={isLate(task) ? 'mk-late' : undefined}>{day(task.deadline)}{isLate(task) ? ' · trễ hạn' : ''}</div>
            <span>Lịch đăng</span>
            <div>{task.publishDate ? `${day(task.publishDate)}${task.publishTime ? ` · ${task.publishTime}` : ''}` : <span className="mk-muted">Chưa đặt</span>}</div>
            <span>Người tạo</span>
            <div>{task.createdByName} <span className="mk-small mk-muted">{dm(new Date(task.createdAt))} {hm(task.createdAt)}</span></div>
          </div>
        </div>
      </div>
    </aside>
  )
}
