import { request } from '../QS/api/http'

/* Đăng ký tự phục vụ (không cần đăng nhập): tạo công ty theo phân loại + tài khoản Admin của công ty đó.
   Máy chủ chưa có route này (làm sau khi duyệt giao diện). */
export const register = (body, signal) => request('POST', '/auth/register', { body, signal })
