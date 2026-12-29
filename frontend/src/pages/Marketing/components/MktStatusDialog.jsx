/* Hộp hỏi khi Head chuyển việc sang Cần sửa (lý do), Đã duyệt / Đã quay xong (số sao, chỉ khi có bản nộp), Đã đăng (link bài), hoặc đưa việc nhập từ Lark
   (đã đăng, không có link) ra khỏi Đã đăng.
   ask = {task, next, url} của lib/useMktStatus; onConfirm(phần thêm) -> Promise, lỗi thì hộp vẫn mở và giữ chữ đang gõ. */
import { useEffect, useRef, useState } from 'react'
import { getMktTask } from '../api'
import { ST } from '../lib/mktEngine'
import { SHOOT_ST, isShoot, starsOf } from '../lib/taskModel'
import { leavesLark } from '../lib/useMktStatus'
import { Stars } from './MktTaskExtras'

const OK = { fix: 'Trả lại sửa', approved: 'Duyệt', posted: 'Đã đăng' }

export default function MktStatusDialog({ ask, onCancel, onConfirm }) {
  const { task, next } = ask
  const to = (isShoot(task) ? SHOOT_ST : ST)[next]
  const [text, setText] = useState(next === 'posted' ? ask.url : '')
  const [detail, setDetail] = useState(task.submissions ? task : null)   // null = chưa biết các bản nộp (kéo thẻ ở bảng)
  const versions = detail ? detail.submissions.length : null
  const [picked, setStar] = useState(0)
  const star = picked || starsOf(detail) || 4   // bản đã chấm thì giữ điểm cũ, Head muốn đổi mới đổi
  const [err, setErr] = useState('')
  const [lost, setLost] = useState(false)   // việc đã bị đổi / xoá: gửi lại không được nữa
  const typed = next === 'fix' || next === 'posted'   // có ô gõ chữ để đặt con trỏ, không thì đặt vào hộp
  const [sending, setSending] = useState(false)
  const [asking, setAsking] = useState(false)
  const ref = useRef(null)
  const alive = useRef(false)
  const sendRef = useRef(false)

  const load = () => {
    setErr('')
    getMktTask(task.id).then(
      d => { if (alive.current) setDetail(d) },
      e => { if (alive.current) setErr(e.message || 'Không tải được việc') },
    )
  }
  useEffect(() => {
    alive.current = true
    ref.current.focus()
    if (next === 'approved' && versions === null) load()
    return () => { alive.current = false }
  }, [])   // eslint-disable-line react-hooks/exhaustive-deps

  const waiting = next === 'approved' && versions === null
  const dirty = !!text.trim() && text !== ask.url
  const close = () => {
    if (sendRef.current) return
    if (dirty && !asking) setAsking(true)
    else onCancel()
  }
  useEffect(() => {
    const onKey = e => { if (e.key === 'Escape' && !e.isComposing) { if (asking) setAsking(false); else close() } }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  })

  const submit = e => {
    e.preventDefault()
    if (sendRef.current || waiting || lost) return
    const v = text.trim()
    if (next === 'fix' && !v) { setErr('Cần ghi lý do trả lại'); ref.current.focus(); return }
    if (next === 'posted' && !/^https?:\/\/[^\s/?#]+\S*$/i.test(v)) { setErr('Cần link bài đã đăng, bắt đầu bằng http:// hoặc https://'); ref.current.focus(); return }
    sendRef.current = true
    setSending(true)
    setErr('')
    setAsking(false)
    onConfirm(next === 'fix' ? { reason: v } : next === 'posted' ? { url: v } : next === 'approved' && versions ? { stars: star } : {}).catch(ex => {
      sendRef.current = false
      if (!alive.current) return
      setSending(false)
      setErr(ex.message || 'Không đổi được trạng thái')
      setLost(ex.status === 404 || ex.status === 409)
    })
  }

  return (
    <>
      <div className="mk-backdrop on top" onClick={close} />
      <div ref={typed ? undefined : ref} tabIndex={-1} className="mk-dlg on" role="dialog" aria-modal="true" aria-label={`Chuyển sang ${to}`}>
        <h2>Chuyển sang {to}</h2>
        <p style={{ margin: '0 0 8px' }}><b>{task.title}</b></p>
        <form onSubmit={submit}>
          {leavesLark(task) && (
            <p className="mk-small mk-late" style={{ margin: '0 0 8px' }}>
              Việc nhập từ Lark, không có link bài. Đưa ra khỏi Đã đăng thì mất ngày đăng{next === 'approved' ? '' : ' và ngày hoàn thành'} cũ,
              không lấy lại được; điểm và số bài có thể chuyển sang kỳ khác.
            </p>
          )}
          {next === 'fix' && (
            <label>
              Lý do cần sửa, hiện ở khung Trao đổi
              <textarea ref={ref} rows={3} maxLength={1000} disabled={sending} value={text} onChange={e => { setText(e.target.value); setErr('') }} />
            </label>
          )}
          {next === 'posted' && (
            <label>
              Link bài đã đăng
              <input ref={ref} type="text" maxLength={2000} placeholder="https://" disabled={sending} value={text} onChange={e => { setText(e.target.value); setErr('') }} />
            </label>
          )}
          {waiting && !err && <p className="mk-small mk-muted" role="status" style={{ margin: 0 }}>Đang tải sản phẩm của việc…</p>}
          {next === 'approved' && versions > 0 && (
            <div className="mk-row"><span className="mk-small mk-muted">Chấm sao cho bản v{versions}</span><Stars value={star} onChange={setStar} /></div>
          )}
          {next === 'approved' && versions === 0 && (
            <p className="mk-small mk-muted" style={{ margin: 0 }}>Việc chưa có sản phẩm gửi duyệt nên duyệt không chấm sao.</p>
          )}
          {err && (
            <div className="mk-row mk-small" role="alert">
              <span className="mk-late">{err}</span>
              {waiting && <button type="button" className="mk-btn sm" onClick={load}>Thử lại</button>}
            </div>
          )}
          {asking && (
            <div className="mk-row" role="alert">
              <span>Bỏ chữ đang gõ?</span>
              <button type="button" className="mk-btn sm" onClick={() => setAsking(false)}>Gõ tiếp</button>
              <button type="button" className="mk-btn sm bad" onClick={onCancel}>Bỏ và đóng</button>
            </div>
          )}
          <div className="mk-row">
            <span className="mk-sp" />
            <button type="button" className="mk-btn" disabled={sending} onClick={onCancel}>Hủy</button>
            <button type="submit" className="mk-btn pri" disabled={sending || waiting || lost}>{sending ? 'Đang lưu…' : OK[next] || 'Vẫn chuyển'}</button>
          </div>
        </form>
      </div>
    </>
  )
}
