import { request } from '../../api/http'

/* Vai trò tuỳ chỉnh (chỉ super): GET /access/roles -> {roles:[{id, name, baseRole, grants, sortOrder, userIds, companyTypes}]} (companyTypes [] = mọi loại công ty) */
export const listRoles = signal => request('GET', '/access/roles', { signal, noLog: true }).then(r => (r && Array.isArray(r.roles) ? r.roles : []))

/* Vai trò tự tạo đang gắn, đọc từ GET /users/:id/access (khoá roleId, roleName; mọi người gọi đều thấy) -> {id, name}, không gắn -> null */
export const roleLinkOf = r => (r && r.roleId != null && r.roleId !== '' ? { id: String(r.roleId), name: String(r.roleName || '') } : null)

// Vai trò đang gắn với tài khoản (userIds chứa id), không có -> null
export const roleOfUser = (roles, id) => (roles || []).find(x => x && Array.isArray(x.userIds) && x.userIds.some(v => String(v) === String(id))) || null
