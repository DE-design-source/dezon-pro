/* REST /api/v1/calendar (backend/internal/modules/calendar). Trả nguyên result của máy chủ. */
import { request, enc } from '../QS/api/http'

export const listEvents = (from, to, signal) => request('GET', '/calendar/events', { query: { from, to }, signal })
export const createEvent = body => request('POST', '/calendar/events', { body })
export const updateEvent = (id, patch) => request('PATCH', '/calendar/events/' + enc(id), { body: patch })
export const deleteEvent = id => request('DELETE', '/calendar/events/' + enc(id))
export const respondEvent = (id, response) => request('PUT', '/calendar/events/' + enc(id) + '/response', { body: { response } })
/* Máy chủ nhận tối đa 20 người mỗi lần: chia lô rồi gộp kết quả */
const BUSY_MAX = 20
export const busy = async (from, to, userIds, signal) => {
  const ids = [...new Set((userIds || []).map(String).filter(Boolean))]
  const lots = []
  for (let i = 0; i < ids.length; i += BUSY_MAX) lots.push(ids.slice(i, i + BUSY_MAX))
  if (lots.length <= 1) return request('GET', '/calendar/busy', { query: { from, to, users: ids.join(',') }, signal })
  const rs = await Promise.all(lots.map(lot => request('GET', '/calendar/busy', { query: { from, to, users: lot.join(',') }, signal })))
  return { busy: rs.flatMap(r => (r && r.busy) || []) }
}
export const people = signal => request('GET', '/calendar/people', { signal })
/* Việc của tôi (Kinh doanh + Dự án) hạn trong [from, to] + việc quá hạn chưa xong; id có tiền tố nguồn ("sales-12") */
export const listTasks = (from, to, signal) => request('GET', '/calendar/tasks', { query: { from, to }, signal })
export const setTaskDone = (id, done) => request('PUT', '/calendar/tasks/' + enc(id) + '/done', { body: { done: !!done } })
