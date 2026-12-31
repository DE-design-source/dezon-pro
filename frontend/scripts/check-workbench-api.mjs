// Kiểm lớp API FE của Bàn làm việc qua fetch giả: endpoint phòng ban, body todo, lỗi 403, huỷ request.
// Chạy: node frontend/scripts/check-workbench-api.mjs
import assert from 'node:assert/strict'
import { createServer } from 'vite'
import { dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = dirname(dirname(fileURLToPath(import.meta.url)))
process.env.VITE_API_URL = 'http://api.test'
const store = new Map([['qs_token', 'tok-1'], ['qs_viewAs', 'ct-b']])
globalThis.localStorage = {
  getItem: k => (store.has(k) ? store.get(k) : null),
  setItem: (k, v) => { store.set(k, String(v)) },
  removeItem: k => { store.delete(k) },
}

const calls = []
let nextReply = null
globalThis.fetch = async (url, init) => {
  calls.push({ url, init })
  if (nextReply === 'hang') {
    return new Promise((_, reject) => {
      const abort = () => reject(Object.assign(new Error('aborted'), { name: 'AbortError' }))
      if (init.signal.aborted) abort()
      else init.signal.addEventListener('abort', abort, { once: true })
    })
  }
  const reply = nextReply || { status: 200, body: { ok: true, result: null } }
  const text = JSON.stringify(reply.body)
  return {
    status: reply.status,
    ok: reply.status >= 200 && reply.status < 300,
    headers: { get: () => null },
    json: async () => JSON.parse(text),
  }
}

const server = await createServer({
  root,
  server: { middlewareMode: true },
  appType: 'custom',
  logLevel: 'error',
})
try {
  const api = await server.ssrLoadModule('/src/pages/BanLamViec/api.js')

  // 1) GET /workbench/departments: đúng path/header, giữ ID bigint dạng chuỗi
  nextReply = { status: 200, body: { ok: true, result: { items: [{ id: '9007199254740993', name: 'Phòng A' }] } } }
  const ac = new AbortController()
  const deps = await api.listDepartments(ac.signal)
  assert.deepEqual(deps, { items: [{ id: '9007199254740993', name: 'Phòng A' }] })
  assert.equal(calls.at(-1).url, 'http://api.test/api/v1/workbench/departments')
  assert.equal(calls.at(-1).init.method, 'GET')
  assert.equal(calls.at(-1).init.headers.Authorization, 'Bearer tok-1')
  assert.equal(calls.at(-1).init.headers['x-view-company'], 'ct-b')
  assert.equal(calls.at(-1).init.body, undefined)
  assert.equal(calls.at(-1).init.signal, ac.signal)

  // 2) 403 giữ nguyên status/code để hook phân biệt không có quyền
  nextReply = { status: 403, body: { error: 'Chưa thể đọc phòng ban', code: 'FORBIDDEN' } }
  await assert.rejects(() => api.listDepartments(new AbortController().signal), e => e.status === 403 && e.code === 'FORBIDDEN')

  // 3) POST/PATCH todo: departmentId chuỗi/null, version CAS, ID việc bigint trong URL
  nextReply = { status: 200, body: { ok: true, result: { id: '9007199254740993', department: { id: '9007199254740993', name: 'Phòng A' } } } }
  await api.createTodo({ title: 'Việc A', note: '', dueDate: null, priority: 'med', departmentId: '9007199254740993' })
  const post = calls.at(-1)
  assert.equal(post.url, 'http://api.test/api/v1/workbench/todos')
  assert.equal(post.init.method, 'POST')
  assert.equal(post.init.headers['Content-Type'], 'application/json')
  assert.equal(post.init.headers['x-view-company'], 'ct-b')
  assert.deepEqual(JSON.parse(post.init.body), { title: 'Việc A', note: '', dueDate: null, priority: 'med', departmentId: '9007199254740993' })

  await api.updateTodo('9007199254740993', { version: 4, departmentId: null })
  const patch = calls.at(-1)
  assert.equal(patch.url, 'http://api.test/api/v1/workbench/todos/9007199254740993')
  assert.equal(patch.init.method, 'PATCH')
  assert.deepEqual(JSON.parse(patch.init.body), { version: 4, departmentId: null })

  // 4) Lịch sử HR: filter status server-side + detail theo ID chuỗi, không đọc list
  nextReply = { status: 200, body: { ok: true, result: { items: [], nextCursor: null } } }
  const acList = new AbortController()
  await api.listHrRequests({ status: 'pending', limit: 25, cursor: 'next-2' }, acList.signal)
  const hrList = calls.at(-1)
  assert.equal(hrList.url, 'http://api.test/api/v1/workbench/hr/requests?status=pending&limit=25&cursor=next-2')
  assert.equal(hrList.init.method, 'GET')
  assert.equal(hrList.init.signal, acList.signal)
  assert.equal(hrList.init.headers['x-view-company'], 'ct-b')

  nextReply = { status: 200, body: { ok: true, result: { id: '9007199254740993', progressState: 'available', steps: [{ order: 1, state: 'done' }] } } }
  const acDetail = new AbortController()
  const detail = await api.getHrRequest('9007199254740993', acDetail.signal)
  assert.equal(detail.id, '9007199254740993')
  assert.equal(calls.at(-1).url, 'http://api.test/api/v1/workbench/hr/requests/9007199254740993')
  assert.equal(calls.at(-1).init.method, 'GET')
  assert.equal(calls.at(-1).init.signal, acDetail.signal)

  nextReply = { status: 404, body: { error: 'Đơn không còn hoặc bạn không được xem', code: 'NOT_FOUND' } }
  await assert.rejects(() => api.getHrRequest('7', new AbortController().signal), e => e.status === 404 && e.code === 'NOT_FOUND')

  // 5a) Trung tâm yêu cầu liên phòng (spec 12/13): đúng path/method/query/body, giữ lỗi code
  nextReply = { status: 200, body: { ok: true, result: { types: [] } } }
  await api.getRequestCatalog(new AbortController().signal)
  assert.equal(calls.at(-1).url, 'http://api.test/api/v1/workbench/requests/catalog')
  assert.equal(calls.at(-1).init.method, 'GET')

  nextReply = { status: 200, body: { ok: true, result: { items: [], nextCursor: null } } }
  await api.searchRequestAccounts({ q: 'ky thuat', limit: 20, cursor: 'ac1' }, new AbortController().signal)
  assert.equal(calls.at(-1).url, 'http://api.test/api/v1/workbench/requests/accounts?q=ky%20thuat&limit=20&cursor=ac1')
  assert.equal(calls.at(-1).init.method, 'GET')

  nextReply = { status: 200, body: { ok: true, result: { type: 'advance', version: 2, steps: [] } } }
  await api.getRequestTemplate('advance', new AbortController().signal)
  assert.equal(calls.at(-1).url, 'http://api.test/api/v1/workbench/requests/templates/advance')
  assert.equal(calls.at(-1).init.method, 'GET')

  nextReply = { status: 200, body: { ok: true, result: { types: [], accounts: [] } } }
  await api.getRequestPolicies(new AbortController().signal)
  assert.equal(calls.at(-1).url, 'http://api.test/api/v1/workbench/requests/policies')
  assert.equal(calls.at(-1).init.method, 'GET')

  nextReply = { status: 200, body: { ok: true, result: { type: 'advance', version: 1 } } }
  const polBody = { enabled: true, steps: [{ label: 'Quản lý', approverIds: ['u1'] }], version: 0 }
  await api.updateRequestPolicy('advance', polBody)
  assert.equal(calls.at(-1).url, 'http://api.test/api/v1/workbench/requests/policies/advance')
  assert.equal(calls.at(-1).init.method, 'PUT')
  assert.deepEqual(JSON.parse(calls.at(-1).init.body), polBody)
  assert.equal(calls.at(-1).init.headers['x-view-company'], 'ct-b')

  nextReply = { status: 200, body: { ok: true, result: { items: [], nextCursor: null } } }
  await api.listMyRequests({ status: 'pending', limit: 25, cursor: 'c1' }, new AbortController().signal)
  assert.equal(calls.at(-1).url, 'http://api.test/api/v1/workbench/requests/mine?status=pending&limit=25&cursor=c1')

  await api.listInboxRequests({ limit: 25, cursor: 'c2' }, new AbortController().signal)
  assert.equal(calls.at(-1).url, 'http://api.test/api/v1/workbench/requests/inbox?limit=25&cursor=c2')

  nextReply = { status: 200, body: { ok: true, result: { id: '101' } } }
  await api.getRequestDetail('101', new AbortController().signal)
  assert.equal(calls.at(-1).url, 'http://api.test/api/v1/workbench/requests/101')
  assert.equal(calls.at(-1).init.method, 'GET')

  const createBody = { type: 'advance', fields: { from: '2026-12-31', amount: '5000000' }, reason: 'Tạm ứng', idempotencyKey: '2f6c6e0e-6c9b-4d6e-8f4e-2f1d7b7e6a11', steps: [{ label: 'Quản lý', approverIds: ['11111111-1111-4111-8111-111111111111'] }] }
  await api.createRequest(createBody)
  assert.equal(calls.at(-1).url, 'http://api.test/api/v1/workbench/requests')
  assert.equal(calls.at(-1).init.method, 'POST')
  assert.deepEqual(JSON.parse(calls.at(-1).init.body), createBody)

  const decideBody = { version: 1, decision: 'reject', note: 'Thiếu hồ sơ' }
  await api.decideRequest('101', decideBody)
  assert.equal(calls.at(-1).url, 'http://api.test/api/v1/workbench/requests/101/decision')
  assert.equal(calls.at(-1).init.method, 'POST')
  assert.deepEqual(JSON.parse(calls.at(-1).init.body), decideBody)

  nextReply = { status: 409, body: { error: 'Chưa cấu hình quy trình duyệt cho loại yêu cầu này', code: 'POLICY_NOT_CONFIGURED' } }
  await assert.rejects(() => api.createRequest(createBody), e => e.status === 409 && e.code === 'POLICY_NOT_CONFIGURED')

  // 5) Huỷ request cũ: signal truyền tới fetch và ném QsAbortError
  nextReply = 'hang'
  const ac2 = new AbortController()
  const pending = api.listDepartments(ac2.signal)
  ac2.abort()
  await assert.rejects(() => pending, e => e.name === 'QsAbortError')
  console.log('check-workbench-api: ok')
} finally {
  await server.close()
}
