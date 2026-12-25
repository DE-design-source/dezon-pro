/* Ngăn chi tiết task: các bước trạng thái, bấm giờ, sản phẩm gửi duyệt và thông tin việc (sửa tại chỗ).
   task = dòng trong danh sách (hiện ngay), box = chi tiết tải riêng (lib/useMktTask), asking = đang hỏi bỏ phần chưa lưu ('nop' / 'sua'),
   lead = được giao / duyệt việc, onSoon = báo phần chỉ có giao diện (MktTaskExtras). Bố cục giữ theo bản mẫu, không đổi. */
import { useEffect, useRef, useState } from 'react'
import { isAbort } from '../../QS/api/http'
import { listMktMembers } from '../api'
import { FLOW, ST, TEAMN } from '../lib/mktEngine'
import { avatarOf, isMine } from '../lib/taskModel'
import { useTaskEdit } from '../lib/useTaskEdit'
import MktSubmit from './MktSubmit'
import { ChatBox, CostBox, HistoryBox, PostButtons, ResultBox, ReviewButtons } from './MktTaskExtras'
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

function Detail({ row, box, pages, types, pointsOf, username, userId, lead, asking, onDirty, onClose, onKeep, onDrop, onAskDelete, onSoon }) {
  const detail = box.data
  const task = detail || row
  const edit = useTaskEdit(task, box.edit, v => onDirty('sua', v))
  const page = pages.find(p => p.id === task.page) || { name: task.page }
  const cur = FLOW.indexOf(task.status === 'fix' ? 'doing' : task.status)
  const mine = isMine(task, username)
  const owner = lead || (!!userId && task.createdBy === userId)
  const onlyContent = !!task.contentBy && String(task.contentBy.username).toLowerCase() === username
    && !task.assignees.some(p => String(p.username).toLowerCase() === username)

  const [people, setPeople] = useState({ list: [], error: '' })
  const loadPeople = signal => listMktMembers(signal).then(
    list => setPeople({ list, error: '' }),
    e => { if (!isAbort(e)) setPeople({ list: [], error: e.message || 'lỗi không rõ' }) },
  )
  useEffect(() => {
    const ctl = new AbortController()
    loadPeople(ctl.signal)
    return () => ctl.abort()
  }, [])

  const [chat, setChat] = useState('')
  const [hint, setHint] = useState('Nhắn trong task, gõ @Tên để gọi…')
  const chatRef = useRef(null)
  const giveBack = () => {
    if (chat.trim()) { onSoon(); return }
    setHint('Ghi lý do cần sửa vào đây rồi bấm Trả lại sửa')
    chatRef.current.focus()
  }

  return (
    <aside className="mk-dr on" aria-label="Chi tiết task">
      <div className="mk-row">
        <span className="mk-small mk-muted">{TEAMN[page.team] ? `${TEAMN[page.team]} · ` : ''}T{task.id}</span>
        <span className="mk-sp" />
        {owner && <button type="button" className="mk-btn sm bad" onClick={() => onAskDelete(task)}>Xóa task</button>}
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

      <div className="mk-row" style={{ marginBottom: 10 }}>
        {detail && <TimerButtons detail={detail} username={username} onAct={box.act} />}
        {detail && detail.canWork && onlyContent && (
          <button type="button" className="mk-btn ok" disabled={!detail.sessions.some(s => String(s.user.username).toLowerCase() === username)} onClick={onSoon}>
            Xong phần content
          </button>
        )}
        {lead && task.status === 'review' && <ReviewButtons onApprove={onSoon} onReturn={giveBack} />}
        {task.status === 'approved' && (mine || lead) && <PostButtons onSoon={onSoon} />}
      </div>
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
          {task.status === 'posted' && <ResultBox />}
          <ChatBox
            people={people.list.filter(p => String(p.username).toLowerCase() !== username).map(avatarOf)}
            text={chat} setText={setChat} hint={hint} inputRef={chatRef} onSoon={onSoon}
          />
        </div>
        <div className="mk-dr-col">
          <MktTaskFields
            task={task} edit={edit} pages={pages} types={types} pointsOf={pointsOf}
            people={people} onLoadPeople={loadPeople} onSoon={onSoon}
          />
          {detail && <TimerBox detail={detail} username={username} />}
          <CostBox canAdd={owner || mine} onSoon={onSoon} />
          <HistoryBox />
        </div>
      </div>
    </aside>
  )
}

export default function MktTaskDrawer({ task, ...rest }) {
  if (!task) return <aside className="mk-dr" aria-label="Chi tiết task" />
  return <Detail key={task.id} row={task} {...rest} />
}
