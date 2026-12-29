/* Head đổi trạng thái việc (kéo thẻ ở bảng, bấm bước ở ngăn chi tiết). move(việc, trạng thái mới, link đang gõ): Cần sửa, Đã duyệt, Đã đăng
   thì hỏi thêm (ask, vẽ bằng MktStatusDialog); việc đã đăng không có link (nhập từ Lark) rời Đã đăng thì luôn hỏi vì mất ngày cũ; còn lại gửi luôn. moves: {mã việc: cột hiện tạm} khi đang hỏi / đang gửi; huỷ hoặc lỗi thì
   thẻ về cột cũ. Máy chủ so updatedAt của bản Head đang thấy lúc kéo / bấm. */
import { useRef, useState } from 'react'
import { getMktTask, workMktTask } from '../api'
import { isShoot, starsOf } from './taskModel'
import { GONE } from './useMktTask'

/* Việc d đang lưu đúng nội dung của lần gửi body */
const saved = (d, body) => {
  if (body.status === 'posted') return !!d.post && d.post.url === body.url
  if (body.status === 'fix') return d.history[0].text.endsWith(`: ${body.reason}`)
  return !body.stars || starsOf(d) === body.stars
}

const ASKS = ['fix', 'approved', 'posted']
export const leavesLark = task => !!task.postedNoLink && task.status === 'posted'

export function useMktStatus({ me /* mã tài khoản */, openId, taskBox, box, say }) {
  const [ask, setAsk] = useState(null)   // {task, next, url}
  const [moves, setMoves] = useState({})
  const busy = useRef({})
  const tried = useRef({})   // mã việc -> trạng thái đã gửi mà mất phản hồi: có thể máy chủ đã ghi

  const show = (id, next) => setMoves(m => { const n = { ...m }; if (next) n[id] = next; else delete n[id]; return n })
  const send = (task, body) => {
    if (busy.current[task.id]) return Promise.reject(new Error('Đang đổi trạng thái việc này'))
    busy.current[task.id] = true
    show(task.id, body.status)
    const p = openId === task.id
      ? taskBox.act('status', body, task.updatedAt)
      : workMktTask(task.id, 'status', { ...body, updatedAt: task.updatedAt }).then(d => { box.changed(d); return d }, e => {
        if (e.status === 404) e.message = GONE
        box.reload(true)
        throw e
      })
    return p.catch(async e => {
      const lost = !e.status || e.status >= 500
      if (lost) tried.current[task.id] = body.status
      if (!(lost || e.status === 409) || tried.current[task.id] !== body.status) throw e
      const d = await getMktTask(task.id).catch(() => null)
      const h = d && d.history[0]
      if (!h || d.status !== body.status || h.by.id !== me || !h.text.startsWith('đổi trạng thái')) throw e
      box.changed(d)   // chính lần gửi trước đã ghi xong
      if (!saved(d, body)) throw Object.assign(new Error('Lần gửi trước đã lưu rồi, với nội dung trước khi sửa. Đóng hộp này để xem lại việc'), { status: 409 })
      return d
    }).then(d => {
      delete tried.current[task.id]
      if (d.missed && d.missed.length) say(`Đã gửi, nhưng ${d.missed.join(', ')} không nhận được thông báo`)
    }).finally(() => { delete busy.current[task.id]; show(task.id) })
  }
  const move = (task, next, url = '') => {
    if (task.status === next || busy.current[task.id] || ask) return
    // buổi quay: hỏi lý do khi trả lại, hỏi sao khi duyệt buổi đã nộp video; Đã quay xong từ Sắp quay / Đang quay thì gửi luôn
    const asks = isShoot(task) ? next === 'fix' || (next === 'approved' && ['review', 'fix'].includes(task.status))
      : ASKS.includes(next) || leavesLark(task)
    if (asks) { setAsk({ task, next, url }); show(task.id, next); return }
    send(task, { status: next }).catch(e => say(e.message || 'Không đổi được trạng thái'))
  }
  const cancel = () => { if (ask) show(ask.task.id); setAsk(null) }
  /* Lỗi: hộp hỏi vẫn mở để giữ chữ đang gõ, thẻ về cột cũ */
  const confirm = more => send(ask.task, { status: ask.next, ...more }).then(() => setAsk(null))
  return { ask, moves, move, cancel, confirm }
}
