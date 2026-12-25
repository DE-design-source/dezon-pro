/* Bấm giờ của việc Marketing: nút Bắt đầu / Tạm dừng + bảng các lượt trong ngăn chi tiết, thanh việc đang chạy giờ trên đầu tab Nhiệm vụ */
import { useState } from 'react'
import { DOW, dm, hm } from '../lib/mktEngine'
import { avatarOf, dur } from '../lib/taskModel'
import { pauseRunning } from '../api'
import { Avatar, PauseIcon, PlayIcon } from './MktCommon'

const msOf = s => Math.max(0, (s.endedAt ? new Date(s.endedAt) : new Date()) - new Date(s.startedAt))
const total = list => list.reduce((a, s) => a + msOf(s), 0)
const isMe = (p, username) => !!username && String(p.username).toLowerCase() === username

export function TimerButtons({ detail, username, otherRunning, onAct }) {
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const mine = detail.sessions.filter(s => isMe(s.user, username))
  const running = mine.some(s => !s.endedAt)
  const go = kind => {
    if (busy) return
    setBusy(true)
    setErr('')
    onAct(kind).catch(e => setErr(e.message || 'Không thực hiện được')).finally(() => setBusy(false))
  }
  if (!detail.canWork && !err) return null
  return (
    <div className="mk-row" style={{ marginBottom: 10 }}>
      {detail.canWork && (running
        ? <button type="button" className="mk-btn" disabled={busy} onClick={() => go('pause')}><PauseIcon /> Tạm dừng</button>
        : <button type="button" className="mk-btn pri" disabled={busy} onClick={() => go('start')}><PlayIcon /> {mine.length ? 'Tiếp tục' : 'Bắt đầu làm'}</button>)}
      {detail.canWork && !running && otherRunning && <span className="mk-small mk-muted">Việc bạn đang chạy giờ sẽ tự tạm dừng.</span>}
      {err && <span className="mk-small mk-late" role="alert">{err}</span>}
    </div>
  )
}

export function TimerBox({ detail, username }) {
  const list = detail.sessions
  const mine = list.filter(s => isMe(s.user, username))
  return (
    <div className="mk-box">
      <h3>Bấm giờ · tổng {dur(total(list))}{mine.length ? ` · của tôi ${dur(total(mine))}` : ''}</h3>
      {list.length ? (
        <table className="mk-tbl">
          <tbody>
            {list.slice().reverse().map(s => {
              const p = avatarOf(s.user)
              return (
                <tr key={p.id + s.startedAt}>
                  <td><span className="mk-who"><Avatar id={p.id} staff={[p]} /> {p.name}</span></td>
                  <td>{DOW[new Date(s.startedAt).getDay()]} {dm(new Date(s.startedAt))}</td>
                  <td>{hm(s.startedAt)} – {s.endedAt ? hm(s.endedAt) : <span className="mk-run">đang chạy</span>}</td>
                  <td className="n">{dur(msOf(s))}</td>
                </tr>
              )
            })}
          </tbody>
        </table>
      ) : <p className="mk-small mk-muted" style={{ margin: 0 }}>Chưa ai bấm Bắt đầu.</p>}
    </div>
  )
}

/* running = {taskId, startedAt} của tài khoản đang đăng nhập */
export function NowBar({ running, title, onOpen, onPaused }) {
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const pause = () => {
    if (busy) return
    setBusy(true)
    setErr('')
    pauseRunning(running.taskId).then(onPaused, e => setErr(e.message || 'Không tạm dừng được')).finally(() => setBusy(false))
  }
  return (
    <div className="mk-nowbar">
      <div className="mk-nowr">
        <span className="mk-dot" />
        <b>Đang làm</b>
        <button type="button" className="mk-tt mk-now-open" onClick={() => onOpen(running.taskId)}>{title}</button>
        <span className="mk-run">{dur(msOf(running))}</span>
        <span className="mk-sp" />
        {err && <span className="mk-small mk-late" role="alert">{err}</span>}
        <button type="button" className="mk-btn sm" disabled={busy} onClick={pause}><PauseIcon /> Tạm dừng</button>
      </div>
    </div>
  )
}
