/* Gọi máy chủ cho trang Marketing. Tài khoản phòng Marketing: GET /api/v1/it/staff (mọi tài khoản đăng nhập có công ty gọi được,
   chỉ tài khoản đang hoạt động) rồi lọc phòng ban = Marketing / MKT. Trả [{id: 'u:<username>', username, name, ab, pos, role, acc}]:
   role theo vai trò trong trang (admin, subadmin, super -> 'head' duyệt và tạo task; staff -> 'prod'), acc = vai trò tài khoản. */
import { enc, request } from '../QS/api/http'
import { adminListUsers } from '../QS/api/qsApi'

const ADMIN_ROLES = ['admin', 'subadmin', 'super']
export const isMktAdmin = role => ADMIN_ROLES.includes(role)
const bd = v => String(v || '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').trim().toLowerCase()
export const isMktDept = v => { const d = bd(v); return /(^|[^a-z])mkt([^a-z]|$)/.test(d) || d.includes('marketing') }
const abOf = n => { const w = String(n || '').trim().split(/\s+/).filter(Boolean); return w.length > 1 ? (w[w.length - 2][0] + w[w.length - 1][0]).toUpperCase() : (w[0] || '?').slice(0, 2) }

/* Super xem một công ty mà it/staff báo lỗi: đọc GET /users (quyền quản lý tài khoản), lọc đúng công ty ctId.
   Chưa chọn công ty thì báo lỗi lên để trang dùng nhân sự mẫu, không trộn tài khoản của nhiều công ty */
const fromUsers = ctId => adminListUsers().then(r => (Array.isArray(r) ? r : (r && r.users) || [])
  .filter(u => u && u.active !== false && u.role !== 'super' && String(u.congTyId || '') === String(ctId))
  .map(u => ({ username: u.username, name: u.hoTen, department: u.phongBan, role: u.role })))

export const listMktAccounts = ({ admin, ctId } = {}) => request('GET', '/it/staff').then(r => r.staff || [],
  e => { if (admin && ctId) return fromUsers(ctId); throw e })
  .then(l => l.filter(s => s && s.username && isMktDept(s.department)).map(s => {
    const name = s.name || s.username
    const adm = isMktAdmin(s.role)
    return { id: 'u:' + String(s.username).toLowerCase(), username: s.username, name, ab: abOf(name), pos: adm ? 'Admin' : 'Nhân viên', role: adm ? 'head' : 'prod', acc: s.role }
  }))

/* Việc Marketing (module marketing của máy chủ, tab Nhiệm vụ): mọi việc của công ty -> {tasks, pages, types, canCreate, running};
   canCreate = head (chỉ head tạo việc, máy chủ kiểm lại), running = việc tôi đang bấm giờ. */
export const listMktTasks = signal => request('GET', '/marketing/tasks', { signal })
/* Người giao việc được -> {members: tài khoản [{id, username, name}], ctvs: cộng tác viên không có tài khoản, cùng dạng, id 's:…', username rỗng} */
export const listMktMembers = signal => request('GET', '/marketing/members', { signal })
  .then(r => ({ members: r.members || [], ctvs: (r.ctvs || []).map(c => ({ ...c, username: '', ctv: true })) }))
export const createMktTask = body => request('POST', '/marketing/tasks', { body })
/* Chi tiết việc = việc + {sessions, submissions (kèm review), canWork, canSubmit (gồm quản trị viên), post, comments, history, costs, canAddCost}; kind: start / pause / submit (body {lastVersion, items, caption, note}) / content-done / comments ({text}) / costs ({label, amount}),
   head: approve ({lastVersion, stars}) / return ({lastVersion, reason}) / status ({status, updatedAt} + stars / reason / url theo trạng thái mới), head hoặc người của việc: post ({url}) */
export const getMktTask = id => request('GET', `/marketing/tasks/${id}`)
/* Head xoá việc (updatedAt của bản đang thấy, việc đã đổi sau đó -> 409); hoàn tác trong 30 giây -> chi tiết việc */
export const deleteMktTask = (id, updatedAt) => request('DELETE', `/marketing/tasks/${id}?updatedAt=${enc(updatedAt)}`)
export const restoreMktTask = id => request('POST', `/marketing/tasks/${id}/restore`)
/* Head thêm page {name, team, code} / loại việc {name, points} của công ty; trùng tên -> 409 */
export const addMktPage = body => request('POST', '/marketing/pages', { body })
export const addMktType = body => request('POST', '/marketing/types', { body })
/* patch: chỉ các khoá muốn đổi; updatedAt của bản đang thấy, việc đã đổi sau đó thì máy chủ trả 409 */
export const editMktTask = (id, patch, updatedAt) => request('PATCH', `/marketing/tasks/${id}`, { body: { ...patch, updatedAt } })
export const removeMktCost = (id, costId) => request('DELETE', `/marketing/tasks/${id}/costs/${costId}`)
export const workMktTask = (id, kind, body) => request('POST', `/marketing/tasks/${id}/${kind}`, { body })
/* Tab Nhân sự & thiết lập -> {staff: [{id (null = tài khoản chưa xếp), userId, username, name, position, team, status, trialEnd, leftDate, updatedAt}],
   positions: [{id, name, role}], canEdit, canLink, canMoney}. Sửa: patch chỉ gồm khoá muốn đổi, bản đang thấy đã cũ thì máy chủ trả 409 */
/* Chi phí theo page (chỉ tài khoản quản trị) và Hiệu suất trong kỳ, ngày YYYY-MM-DD tính cả hai đầu */
export const getMktCosts = (from, to, signal) => request('GET', `/marketing/costs?from=${enc(from)}&to=${enc(to)}`, { signal })
export const getMktPerf = (from, to, signal) => request('GET', `/marketing/performance?from=${enc(from)}&to=${enc(to)}`, { signal })
/* KPI tháng, điểm quy đổi đang áp dụng tháng này -> {month, points, pages: [{id, name, team, post, video, long}], shoots: [{team, kpi}], canEdit}.
   Head sửa một ô {kind, subject, type, value, was, month}; was, month = số và tháng đang thấy, máy chủ đã khác -> 409 */
export const getMktTargets = signal => request('GET', '/marketing/targets', { signal })
export const setMktTarget = body => request('PATCH', '/marketing/targets', { body })
/* Người viết content của mỗi team -> {teams: [{team, userId, name, available}], members: [{id, username, name}], canEdit}.
   Head chọn {team, userId ('' = bỏ chọn), was = mã đang thấy}, máy chủ đã khác -> 409 */
export const getMktWriters = signal => request('GET', '/marketing/team-writers', { signal })
export const setMktWriter = body => request('PATCH', '/marketing/team-writers', { body })
export const listMktStaff = signal => request('GET', '/marketing/staff', { signal })
export const addMktStaff = body => request('POST', '/marketing/staff', { body })
export const editMktStaff = (id, patch, updatedAt) => request('PATCH', `/marketing/staff/${id}`, { body: { ...patch, updatedAt } })
/* Lương, giá job của tháng YYYY-MM (chỉ quản trị) -> {month, items: [{staffId, kind: month / job, amount, left}],
   former: [{staffId, name, position, kind, amount, leftDate, updatedAt}] (tài khoản đã khoá / rời phòng), total}. Nhập: body {staffId hoặc userId (tài khoản
   chưa có dòng), month, amount, kind, was} */
export const listMktSalaries = (month, signal) => request('GET', `/marketing/salaries?month=${enc(month)}`, { signal })
export const setMktSalary = body => request('PUT', '/marketing/salaries', { body })
/* KPI nhân sự Ads của tháng YYYY-MM (chỉ quản trị) -> {month, staff: [{staffId, name, base, min, moc, atMoc, start, h1, h2, pages: [khoá page],
   leads, baseDue, bonus}], pages: [{id, name}]}; base, leads, baseDue, bonus null = chưa có số. Sửa: body {staffId, month, key, value, was} */
export const getMktAdsKpi = (month, signal) => request('GET', `/marketing/ads-kpi?month=${enc(month)}`, { signal })
export const setMktAdsKpi = body => request('PUT', '/marketing/ads-kpi', { body })
/* Thiết bị, phần mềm đang dùng ở tháng YYYY-MM và giờ chuẩn -> {month, equipment: [{id, name, qty, price, years, shoot, monthly, updatedAt}],
   software: [{id, name, price, cycle: month / year, monthly, updatedAt}], hours: {post, video, long, quay}, canEdit}. Thêm, sửa, xoá áp dụng từ
   tháng đó và trả lại cả danh sách; bản đang thấy (updatedAt, was) đã cũ thì máy chủ trả 409 */
export const listMktItems = (month, signal) => request('GET', `/marketing/items?month=${enc(month)}`, { signal })
export const addMktItem = body => request('POST', '/marketing/items', { body })
export const editMktItem = (id, body) => request('PATCH', `/marketing/items/${id}`, { body })
export const removeMktItem = (id, month, updatedAt) => request('DELETE', `/marketing/items/${id}?month=${enc(month)}&updatedAt=${enc(updatedAt)}`)
export const setMktHour = body => request('PATCH', '/marketing/standard-hours', { body })
/* Head nối người thêm tay (dòng id) với tài khoản: việc, giờ làm chuyển theo, không hoàn tác được -> {tasks: số việc đã chuyển} */
export const linkMktStaff = (id, userId, updatedAt) => request('POST', `/marketing/staff/${id}/link`, { body: { userId, updatedAt } })
export const setMktAccountStaff = (userId, patch) => request('PUT', `/marketing/staff/accounts/${enc(userId)}`, { body: patch })
