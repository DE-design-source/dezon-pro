/* Ngăn chi tiết task: các bước trạng thái, bấm giờ, sản phẩm gửi duyệt và thông tin việc (sửa tại chỗ).
   task = dòng trong danh sách (hiện ngay), box = chi tiết tải riêng (lib/useMktTask), asking = đang hỏi bỏ phần chưa lưu ('nop' / 'sua') */
import { useEffect, useRef } from 'react'
import { FLOW, ST, TEAMN } from '../lib/mktEngine'
import { useTaskEdit } from '../lib/useTaskEdit'
import MktSubmit from './MktSubmit'
import MktTaskFields from './MktTaskFields'
import { TimerBox, TimerButtons } from './MktTimer'

/* Còn phần chưa lưu mà đóng: hỏi lại, cuộn tới để thấy dù đang ở cuối ngăn */
function AskClose({ asking, onKeep, onDrop }) {
  const ref = useRef(null)
  useEffect(() => { ref.current.scrollIntoView({ block: 'nearest' }); ref.current.querySelector('button').focus() }, [])
  return (
    <div ref={ref} className="mk-row" role="alert" style={{ marginTop: 12 }}>
      <span>{asking === 'nop' ? 'Bỏ sản phẩm đang soạn, chưa nộp?' : 'Bỏ thay đổi chưa lưu được?'}</span>
      <button type="button" className="mk-btn sm" onClick={onKeep}>{asking === 'nop' ? 'Soạn tiếp' : 'Sửa tiếp'}</button>
      <button type="button" className="mk-btn sm bad" onClick={onDrop}>Bỏ và đóng</button>
    </div>
  )
}

function Detail({ row, box, pages, types, pointsOf, username, running, asking, onDirty, onClose, onKeep, onDrop }) {
  const detail = box.data
  const task = detail || row
  const edit = useTaskEdit(task, box.edit, v => onDirty('sua', v))
  const page = pages.find(p => p.id === task.page) || { name: task.page }
  const cur = FLOW.indexOf(task.status === 'fix' ? 'doing' : task.status)

  return (
    <aside className="mk-dr on" aria-label="Chi tiết task">
      <div className="mk-row">
        <span className="mk-small mk-muted">{TEAMN[page.team] ? `${TEAMN[page.team]} · ` : ''}T{task.id}</span>
        <span className="mk-sp" />
        <button type="button" className="mk-btn sm" onClick={onClose}>Đóng</button>
      </div>
      {asking && <AskClose asking={asking} onKeep={onKeep} onDrop={onDrop} />}
      <input
        className="mk-ti" type="text" aria-label="Tên task" maxLength={300} value={edit.val('title')}
        onChange={e => edit.type('title', e.target.value)} onBlur={() => edit.commit('title')}
        onKeyDown={e => { if (e.key === 'Enter' && !e.nativeEvent.isComposing) e.currentTarget.blur() }}
      />
      {edit.err && (
        <div className="mk-row mk-small" role="alert">
          <span className="mk-late">{edit.err}</span>
          {edit.retry && <button type="button" className="mk-btn sm" onClick={edit.retry}>Lưu lại</button>}
        </div>
      )}

      <div className="mk-steps">
        {FLOW.map((s, i) => {
          const fix = task.status === 'fix' && s === 'doing'
          return <span key={s} className={fix ? 'x' : i < cur ? 'd' : i === cur ? 'c' : ''}>{fix ? ST.fix : ST[s]}</span>
        })}
      </div>

      {detail && <TimerButtons detail={detail} username={username} otherRunning={!!running && running.taskId !== row.id} onAct={box.act} />}
      <div className="mk-dr-cols">
        <div className="mk-dr-col">
          {detail && <MktSubmit detail={detail} onAct={box.act} onDirty={v => onDirty('nop', v)} />}
          {!detail && !box.error && <div className="mk-box mk-muted" role="status">Đang tải giờ làm và sản phẩm…</div>}
          {!detail && box.error && (
            <div className="mk-box mk-row" role="alert">
              <span className="mk-late">Không tải được giờ làm và sản phẩm: {box.error}</span>
              <button type="button" className="mk-btn sm" onClick={() => box.reload(false)}>Thử lại</button>
            </div>
          )}
        </div>
        <div className="mk-dr-col">
          <MktTaskFields task={task} edit={edit} pages={pages} types={types} pointsOf={pointsOf} />
          {detail && <TimerBox detail={detail} username={username} />}
        </div>
      </div>
    </aside>
  )
}

export default function MktTaskDrawer({ task, ...rest }) {
  if (!task) return <aside className="mk-dr" aria-label="Chi tiết task" />
  return <Detail key={task.id} row={task} {...rest} />
}
