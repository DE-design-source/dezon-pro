import { useCallback, useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { listNextSteps, useLeadChange } from '../../customerApi'
import { dueParts } from './NextStepFields'
import './side2.css'

/* H1/N62: danh sách khách đang hoạt động chờ việc tiếp theo (quá hạn / chưa có), trong khối "Việc tiếp theo".
   Nguồn: GET /sales/leads/next-steps (đã lọc phạm vi khách N25 ở máy chủ); bấm 1 dòng mở trang khách đó. */
export default function NextStepsBoard({ leadId }) {
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)
  const [board, setBoard] = useState(null)
  const [err, setErr] = useState('')
  const [loading, setLoading] = useState(false)
  const load = useCallback(() => {
    setLoading(true)
    return listNextSteps({ filter: 'waiting', limit: 50, offset: 0 }).then(r => {
      setBoard(r || { summary: { overdue: 0, missing: 0 }, items: [] })
      setErr('')
      setLoading(false)
    }, e => { setErr((e && e.message) || 'lỗi'); setLoading(false) })
  }, [])
  useEffect(() => { load() }, [load])
  useLeadChange(leadId, ['activities', 'appointments', 'tasks'], () => { load() })
  const sm = (board && board.summary) || { overdue: 0, missing: 0 }
  const items = (board && Array.isArray(board.items)) ? board.items : []
  const total = items.length || sm.overdue + sm.missing
  const grouped = [
    ['Quá hạn', items.filter(x => x.status === 'overdue')],
    ['Chưa có việc tiếp theo', items.filter(x => x.status !== 'overdue')],
  ].filter(g => g[1].length)
  return (
    <div className="cd-board">
      <button type="button" className="cd-board-h" aria-expanded={open} onClick={() => setOpen(v => !v)}>
        <span className="cd-board-t">Khách chờ việc tiếp theo</span>
        {board && !err ? (
          <span className="cd-board-sm">
            {sm.overdue > 0 && <em className="late">Quá hạn {sm.overdue}</em>}
            {sm.missing > 0 && <em className="miss">Chưa có {sm.missing}</em>}
            {!sm.overdue && !sm.missing && <em className="ok">Đã đủ việc</em>}
          </span>
        ) : loading ? <em className="cd-board-load">Đang tải…</em> : null}
        <span className="cd-board-toggle">{open ? 'Thu gọn' : 'Xem'}</span>
      </button>
      {open && (
        <div className="cd-board-b">
          {err && <div className="cd-board-empty err" role="alert">Không tải được danh sách: {err}
            <button type="button" className="cd-next-past" onClick={() => load()}>Thử lại</button></div>}
          {!err && !board && <div className="cd-board-empty">Đang tải danh sách…</div>}
          {!err && board && total === 0 && <div className="cd-board-empty">Tất cả khách đã có việc tiếp theo.</div>}
          {!err && board && grouped.map(([label, list]) => (
            <div key={label} className="cd-board-grp">
              <span className={'cd-board-gl' + (label === 'Quá hạn' ? ' late' : '')}>{label} ({list.length})</span>
              <ul className="cd-board-list">
                {list.map(it => {
                  const due = it.nextDueAt ? dueParts(it.nextDueAt) : null
                  const isCur = String(it.leadId) === String(leadId)
                  return (
                    <li key={it.leadId}>
                      <button type="button" className={'cd-board-i' + (isCur ? ' cur' : '')}
                        title="Mở trang khách hàng" onClick={() => navigate('/kinh-doanh/' + encodeURIComponent(String(it.leadId)))}>
                        <span className="cd-board-main">
                          <b>{it.name || '—'}{isCur ? ' · Đang xem' : ''}</b>
                          <em>{[it.projectName, it.stageLabel].filter(Boolean).join(' · ')}</em>
                          {it.nextStep && (
                            <span>{it.nextStep}{due ? ' · Hạn ' + due.dateShort + ' ' + due.time : ''}</span>
                          )}
                        </span>
                        <span className={'cd-board-tag ' + (it.status === 'overdue' ? 'late' : 'miss')}>
                          {it.status === 'overdue'
                            ? (it.overdueDays > 0 ? 'Quá hạn ' + it.overdueDays + ' ngày' : 'Quá hạn')
                            : 'Chưa có việc tiếp theo'}
                        </span>
                      </button>
                    </li>
                  )
                })}
              </ul>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
