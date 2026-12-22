/* REST /api/v1/sales (backend/internal/modules/sales). Máy chủ lưu giá trị bằng đồng (valueVnd); giao diện làm việc với
   value (tỷ, = giá trị ước tính khách nhập) và type (loại công trình + quy mô) như dữ liệu mẫu cũ. */
import { request, enc } from '../QS/api/http'

export function fromServer(l) {
  return {
    ...l,
    value: (Number(l.valueVnd) || 0) / 1e9,
    type: l.scale ? `${l.projectType || 'Chưa xác định'} (${l.scale})` : (l.projectType || 'Chưa xác định'),
  }
}

/* Khoá giao diện -> thân request (bỏ khoá chỉ để hiển thị) */
export function toServer(d) {
  const out = { ...d }
  if ('value' in out) { out.valueVnd = Math.round((Number(out.value) || 0) * 1e9); delete out.value }
  for (const k of ['id', 'type', 'quote', 'createdAt', 'wonAt', 'updatedAt']) delete out[k]
  return out
}

// ct (tuỳ chọn): công ty xem riêng cho request này (x-view-company, chỉ super) - hộp tài khoản mở từ hộp sửa công ty
export const listLeads = ct => request('GET', '/sales/leads', { viewAs: ct }).then(r => (r.leads || []).map(fromServer))
export const createLead = d => request('POST', '/sales/leads', { body: toServer(d) }).then(fromServer)
export const updateLead = (id, d) => request('PATCH', '/sales/leads/' + enc(id), { body: toServer(d) }).then(fromServer)
// sửa ngày tạo (yyyy-mm-dd) - toServer bỏ createdAt nên gửi riêng
export const setLeadCreatedAt = (id, day) => request('PATCH', '/sales/leads/' + enc(id), { body: { createdAt: day } }).then(fromServer)
export const deleteLead = id => request('DELETE', '/sales/leads/' + enc(id))
/* Tài khoản đang hoạt động của công ty để giao phụ trách: [{username, name, department, role, sales}] (sales = vào được Kinh doanh) */
export const listStaff = () => request('GET', '/sales/staff').then(r => r.staff || [])
/* Phạm vi khách được thấy của 1 tài khoản (N25): {userId, restricted, leadIds, updatedAt, updatedBy}; restricted=false = thấy tất cả */
export const getLeadScope = (userId, signal, quiet, ct) => request('GET', '/sales/lead-scopes/' + enc(userId), { signal, noLog: !!quiet, viewAs: ct })
export const setLeadScope = (userId, d, ct) => request('PUT', '/sales/lead-scopes/' + enc(userId), { body: d, viewAs: ct })
export const listActivities =id => request('GET', '/sales/leads/' + enc(id) + '/activities')
export const addActivity = (id, a) => request('POST', '/sales/leads/' + enc(id) + '/activities', { body: a })
export const deleteActivity = (id, actId) => request('DELETE', '/sales/leads/' + enc(id) + '/activities/' + enc(actId))
