/* Ngăn chi tiết task: các bước trạng thái, bấm giờ, sản phẩm gửi duyệt, mô tả và thông tin việc.
   task = dòng trong danh sách (hiện ngay), box = chi tiết tải riêng (lib/useMktTask).
   Tên và các trường ở cột phải là ô khoá: việc chưa sửa được sau khi tạo */
import { useEffect, useRef } from 'react'
import { fmtDate } from '../../QS/lib/format'
import { FLOW, ST, TEAMN } from '../lib/mktEngine'
import { avatarOf } from '../lib/taskModel'
import { Avatar } from './MktCommon'
import MktSubmit from './MktSubmit'
import { TimerBox, TimerButtons } from './MktTimer'

function Person({ person }) {
  const p = avatarOf(person)
  return <span className="mk-who"><Avatar id={p.id} staff={[p]} /> {p.name}</span>
}

/* Đang soạn dở mà đóng: hỏi lại, cuộn tới để thấy dù đang ở cuối ngăn */
function AskClose({ onKeep, onDrop }) {
  const ref = useRef(null)
  useEffect(() => { ref.current.scrollIntoView({ block: 'nearest' }); ref.current.querySelector('button').focus() }, [])
  return (
    <div ref={ref} className="mk-row" role="alert" style={{ marginTop: 12 }}>
      <span>Bỏ sản phẩm đang soạn, chưa nộp?</span>
      <button type="button" className="mk-btn sm" onClick={onKeep}>Soạn tiếp</button>
      <button type="button" className="mk-btn sm bad" onClick={onDrop}>Bỏ và đóng</button>
    </div>
  )
}

export default function MktTaskDrawer({ task: row, box, pages, types, points, username, running, asking, onDirty, onClose, onKeep, onDrop }) {
  if (!row) return <aside className="mk-dr" aria-label="Chi tiết task" />

  const detail = box.data
  const task = detail || row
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
      {asking && <AskClose onKeep={onKeep} onDrop={onDrop} />}
      <input className="mk-ti" type="text" aria-label="Tên task" disabled value={task.title} />

      <div className="mk-steps">
        {FLOW.map((s, i) => {
          const fix = task.status === 'fix' && s === 'doing'
          return <span key={s} className={fix ? 'x' : i < cur ? 'd' : i === cur ? 'c' : ''}>{fix ? ST.fix : ST[s]}</span>
        })}
      </div>

      {detail && <TimerButtons key={`gio-${row.id}`} detail={detail} username={username} otherRunning={!!running && running.taskId !== row.id} onAct={box.act} />}
      <div className="mk-dr-cols">
        <div className="mk-dr-col">
          {detail && <MktSubmit key={`nop-${row.id}`} detail={detail} onAct={box.act} onDirty={onDirty} />}
          {!detail && !box.error && <div className="mk-box mk-muted" role="status">Đang tải giờ làm và sản phẩm…</div>}
          {!detail && box.error && (
            <div className="mk-box mk-row" role="alert">
              <span className="mk-late">Không tải được giờ làm và sản phẩm: {box.error}</span>
              <button type="button" className="mk-btn sm" onClick={() => box.reload(false)}>Thử lại</button>
            </div>
          )}
        </div>
        <div className="mk-dr-col">
          <div className="mk-meta">
            <span>Page</span>
            <select disabled aria-label="Page"><option>{page.name}</option></select>
            <span>Loại</span>
            <select disabled aria-label="Loại"><option>{type.name}{points ? ` · ${points} điểm` : ''}</option></select>
            <span>Người thực hiện</span>
            <div className="mk-chips">
              {task.assignees.map(p => <label key={p.id || p.name}><input type="checkbox" disabled checked readOnly />{p.name}</label>)}
            </div>
            <span>Content</span>
            <div>{task.contentBy ? <Person person={task.contentBy} /> : '—'}</div>
            <span>Deadline gửi duyệt</span>
            <input type="text" disabled aria-label="Deadline gửi duyệt" value={fmtDate(task.deadline)} />
            {task.publishDate && (
              <>
                <span>Lịch đăng</span>
                <div className="mk-row">
                  <input type="text" disabled aria-label="Ngày đăng" value={fmtDate(task.publishDate)} />
                  <input type="time" disabled aria-label="Giờ đăng" value={task.publishTime || ''} />
                </div>
              </>
            )}
            <span>Người giao</span>
            <div><Person person={{ id: task.createdBy, name: task.createdByName }} /></div>
            <span>Mô tả</span>
            <textarea rows={3} disabled aria-label="Mô tả" value={task.description || ''} />
          </div>
          {detail && <TimerBox detail={detail} username={username} />}
        </div>
      </div>
    </aside>
  )
}
