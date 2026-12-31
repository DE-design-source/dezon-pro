/* Gọi REST /api/v1 của Bàn làm việc qua request dùng chung (token, VITE_API_URL, xử lý NOAUTH, mã lỗi). */
import { request, enc } from '../QS/api/http'
import { SALES_QUICK_WRITE_ENABLED } from './model'

const WRITE_TIMEOUT_MS = 20000

/* Lệnh ghi có hạn chờ: quá hạn là kết quả chưa rõ (có thể máy chủ đã ghi), không tự gửi lại. */
async function write(method, path, opts = {}) {
  const ac = new AbortController()
  let timedOut = false
  const timer = setTimeout(() => { timedOut = true; ac.abort() }, WRITE_TIMEOUT_MS)
  try {
    return await request(method, path, { ...opts, signal: ac.signal })
  } catch (e) {
    if (timedOut) {
      const err = new Error('Máy chủ chưa phản hồi sau 20 giây. Kết quả có thể chưa được xác nhận.')
      err.name = 'WorkbenchTimeoutError'
      err.uncertain = true
      throw err
    }
    throw e
  } finally {
    clearTimeout(timer)
  }
}

export const getOverview = (params, signal) => request('GET', '/workbench/overview', { query: params || {}, signal })

export const listDepartments = signal => request('GET', '/workbench/departments', { signal })
export const listTodos = (params, signal) => request('GET', '/workbench/todos', { query: params || {}, signal })
export const createTodo = body => write('POST', '/workbench/todos', { body })
export const updateTodo = (id, body) => write('PATCH', '/workbench/todos/' + enc(id), { body })
export const deleteTodo = (id, version) => write('DELETE', '/workbench/todos/' + enc(id), { query: { version } })

export const listHrRequests = (params, signal) => request('GET', '/workbench/hr/requests', { query: params || {}, signal })
export const getHrRequest = (id, signal) => request('GET', '/workbench/hr/requests/' + enc(id), { signal })
export const createHrRequest = body => write('POST', '/workbench/hr/requests', { body })

/* Trung tâm yêu cầu liên phòng (spec 12; chờ chốt DTO ở 13-request-api-contract.md). */
export const getRequestCatalog = signal => request('GET', '/workbench/requests/catalog', { signal })
export const searchRequestAccounts = (params, signal) => request('GET', '/workbench/requests/accounts', { query: params || {}, signal })
export const getRequestTemplate = (type, signal) => request('GET', '/workbench/requests/templates/' + enc(type), { signal })
export const getRequestPolicies = signal => request('GET', '/workbench/requests/policies', { signal })
export const updateRequestPolicy = (type, body) => write('PUT', '/workbench/requests/policies/' + enc(type), { body })
export const listMyRequests = (params, signal) => request('GET', '/workbench/requests/mine', { query: params || {}, signal })
export const listInboxRequests = (params, signal) => request('GET', '/workbench/requests/inbox', { query: params || {}, signal })
export const getRequestDetail = (id, signal) => request('GET', '/workbench/requests/' + enc(id), { signal })
export const createRequest = body => write('POST', '/workbench/requests', { body })
export const decideRequest = (id, body) => write('POST', '/workbench/requests/' + enc(id) + '/decision', { body })

export const markNotificationRead = id => write('POST', '/notifications/' + enc(id) + '/read', { body: {} })
export const markAllNotificationsRead = () => write('POST', '/notifications/read-all', { body: {} })

export const setWorkbenchPrefs = value => write('PUT', '/auth/me/prefs/workbench', { body: { value } })

/* Sales quick-write tắt cho tới khi nguồn có hợp đồng CAS/version và FE gửi version theo hợp đồng đó. */
export const completeSalesTask = (id, done) => {
  if (!SALES_QUICK_WRITE_ENABLED) {
    const err = new Error('Chưa hỗ trợ hoàn tất nhanh Sales khi thiếu kiểm phiên bản.')
    err.code = 'SALES_QUICK_WRITE_DISABLED'
    return Promise.reject(err)
  }
  return write('PATCH', '/sales/tasks/' + enc(id), { body: { done: !!done } })
}
