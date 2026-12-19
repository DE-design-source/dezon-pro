import { request } from '../QS/api/http'

/* Đăng ký tự phục vụ (không cần đăng nhập, máy chủ giới hạn tần suất theo IP: quá nhiều lần -> 429).
   Body {phanLoai, ten, ma, email, sdt, hoTen, username, password}; tạo công ty chờ duyệt + tài khoản Admin,
   trả {username, choDuyet}. Chưa duyệt thì chưa đăng nhập được; super duyệt ở Cài đặt > Công ty. */
export const register = (body, signal) => request('POST', '/auth/register', { body, signal })
