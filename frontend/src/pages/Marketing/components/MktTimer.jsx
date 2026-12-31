/* Bấm giờ của việc Marketing: nút Bắt đầu / Tạm dừng + bảng các lượt trong ngăn chi tiết, thanh bấm giờ trên đầu các tab */
import { useEffect, useState } from 'react'
import { DOW, dm, hm } from '../lib/mktEngine'
import { avatarOf, clock, dur, workOf } from '../lib/taskModel'
import { Avatar, PauseIcon, PlayIcon } from './MktCommon'

const msOf = s => Math.max(0, (s.endedAt ? new Date(s.endedAt) : new Date()) - new Date(s.startedAt))
const total = list => list.reduce((a, s) => a + msOf(s), 0)
const isMe = (p, username) => !!username && String(p.username).toLowerCase() === username

/* Giờ đang chạy, tự vẽ lại mỗi giây. get() -> số ms tính tới lúc này */
export function LiveClock({ get }) {
  const [, setTick] = useState(0)
  useEffect(() => {
    const id = setInterval(() => setTick(t => t + 1), 1000)
    return () => clearInterval(id)
  }, [])
  return <span className="mk-run">{clock(get())}</span>
}
/* Tổng giờ của các lượt: còn lượt chưa dừng thì chạy theo giây */
const Total = ({ list }) => (list.some(s => !s.endedAt) ? <LiveClock get={() => total(list)} /> : dur(total(list)))

export function TimerButtons({ detail, username, onAct }) {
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
  return (
    <>
      {detail.canWork && (running
        ? <button type="button" className="mk-btn" disabled={busy} onClick={() => go('pause')}><PauseIcon /> Tạm dừng</button>
        : <button type="button" className="mk-btn pri" disabled={busy} onClick={() => go('start')}><PlayIcon /> {mine.length ? 'Tiếp tục' : 'Bắt đầu làm'}</button>)}
      {err && <span className="mk-small mk-late" role="alert">{err}</span>}
    </>
  )
}

export function TimerBox({ detail, username }) {
  const list = detail.sessions
  const mine = list.filter(s => isMe(s.user, username))
  return (
    <div className="mk-box">
      <h3>Bấm giờ · tổng <Total list={list} />{mine.length > 0 && <> · của tôi <Total list={mine} /></>}</h3>
      {list.length ? (
        <table className="mk-tbl">
          <tbody>
            {list.slice().reverse().map(s => {
              const p = avatarOf(s.user)
              return (
                <tr key={p.id + s.startedAt}>
                  <td><Avatar id={p.id} staff={[p]} /> {p.name}</td>
                  <td>{DOW[new Date(s.startedAt).getDay()]} {dm(new Date(s.startedAt))}</td>
                  <td>{hm(s.startedAt)} – {s.endedAt ? hm(s.endedAt) : <span className="mk-run">đang chạy</span>}</td>
                  <td className="n"><Total list={[s]} /></td>
                </tr>
              )
            })}
          </tbody>
        </table>
      ) : <p className="mk-small mk-muted" style={{ margin: 0 }}>Chưa ai bấm Bắt đầu.</p>}
    </div>
  )
}

/* running = việc tài khoản đang đăng nhập đang bấm giờ (hoặc null), paused = các việc đang tạm dừng, mới dừng trước */
export function NowBar({ running, paused, username, onOpen, onStart, onPause }) {
  if (!running && !paused.length) return null
  return (
    <div className="mk-nowbar">
      {running ? (
        <div className="mk-nowr">
          <span className="mk-dot" />
          <b>Đang làm</b>
          <button type="button" className="mk-tt mk-now-open" onClick={() => onOpen(running.id)}>{running.title}</button>
          <LiveClock get={() => workOf(running, username).myMs} />
          <span className="mk-muted mk-small">giờ công của bạn</span>
          <span className="mk-sp" />
          <button type="button" className="mk-btn sm" onClick={() => onPause(running.id)}><PauseIcon /> Tạm dừng</button>
          <button type="button" className="mk-btn sm ok" onClick={() => onOpen(running.id)}>✓ Hoàn thành</button>
        </div>
      ) : (
        <div className="mk-nowr">
          <b className="mk-muted">Chưa bấm giờ task nào</b>
          <span className="mk-sp" />
        </div>
      )}
      {paused.length > 0 && (
        <div className="mk-nowr mk-small">
          <span className="mk-muted">Đang tạm dừng:</span>
          {paused.slice(0, 4).map(t => (
            <button key={t.id} type="button" className="mk-chipb" title="Tiếp tục" onClick={() => onStart(t.id)}>
              <PlayIcon size={10} /> {t.title.length > 38 ? `${t.title.slice(0, 36)}…` : t.title} · {dur(workOf(t, username).myMs)}
            </button>
          ))}
          {paused.length > 4 && <span className="mk-muted">+{paused.length - 4}</span>}
        </div>
      )}
    </div>
  )
}
