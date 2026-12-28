/* Bảng Kanban 6 cột của tab Nhiệm vụ (thêm cột Đã hủy khi có buổi quay bị hủy). canDrag(việc): kéo được thẻ; canDrop(việc, cột): thả được vào cột;
   thả vào cột không được phép thì báo onRefuse();
   moves = {mã việc: cột hiện tạm} khi đang hỏi thêm / đang gửi (lib/useMktStatus). */
import { useRef, useState } from 'react'
import { ST, dm } from '../lib/mktEngine'
import { isLate } from '../lib/taskModel'

const COLS = ['todo', 'doing', 'review', 'fix', 'approved', 'posted']
const KB_MAX = 40

export default function MktBoard({ tasks, moves, opens, onOpenTask, onMove, canDrag, canDrop, onRefuse, renderPeople }) {
  const [drag, setDrag] = useState(null)   // mã việc đang kéo
  const [over, setOver] = useState('')
  const held = useRef(null)   // việc như lúc bắt đầu kéo: danh sách tải ngầm giữa chừng thì máy chủ vẫn so với bản này
  const end = () => { held.current = null; setDrag(null); setOver('') }
  const drop = c => {
    const t = held.current
    end()
    if (!t || t.status === c) return
    if (canDrop(t, c)) onMove(t, c)
    else onRefuse()
  }
  const cols = tasks.some(t => (moves[t.id] || t.status) === 'cancel') ? [...COLS, 'cancel'] : COLS
  return (
    <div className="mk-kb" style={cols.length > COLS.length ? { gridTemplateColumns: `repeat(${cols.length}, minmax(220px, 1fr))` } : undefined}>
      {cols.map(c => {
        const cs = tasks.filter(t => (moves[t.id] || t.status) === c)
        const zone = {
          onDragOver: e => { if (!held.current) return; e.preventDefault(); e.dataTransfer.dropEffect = 'move'; if (over !== c && canDrop(held.current, c)) setOver(c) },
          onDragLeave: e => { if (!e.currentTarget.contains(e.relatedTarget)) setOver(o => (o === c ? '' : o)) },
          onDrop: e => { if (!held.current) return; e.preventDefault(); drop(c) },
        }
        return (
          <div key={c} className={drag && over === c ? 'over' : undefined} {...zone}>
            <h3>
              <span>{ST[c]}</span>
              <small className="mk-muted">{cs.length}</small>
            </h3>
            {cs.slice(0, KB_MAX).map(t => (
              <div
                key={t.id} className={`mk-kc${drag === t.id ? ' drag' : ''}`} {...opens(() => onOpenTask(t.id))}
                draggable={canDrag(t) && !moves[t.id] ? true : undefined}
                onDragStart={e => { held.current = t; e.dataTransfer.effectAllowed = 'move'; e.dataTransfer.setData('text/plain', t.title); setDrag(t.id) }}
                onDragEnd={end}
              >
                <div>{t.title}</div>
                <div className="mk-row">
                  {renderPeople(t)}
                  <span className="mk-sp" />
                  <span className={isLate(t) ? 'mk-late' : undefined}>{dm(t.deadline)}</span>
                </div>
              </div>
            ))}
            {cs.length > KB_MAX && <p className="mk-kb-more">+{cs.length - KB_MAX} task khác</p>}
          </div>
        )
      })}
    </div>
  )
}
