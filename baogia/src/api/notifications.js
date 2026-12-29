import { request, enc } from './http'

/* Thông báo của người đang đăng nhập (GET /notifications, dùng chung với Dezon Pro). Trang này chỉ quan tâm yêu cầu báo giá gửi cho nhà cung cấp */
const KINDS = ['rfq_new', 'rfq_chosen', 'rfq_closed']

/* Máy chủ không lọc được theo loại: lấy tối đa cho phép (100 thông báo mới nhất) rồi lọc ở đây */
export const quoteNotifs = signal => request('GET', '/notifications?limit=100', { signal })
  .then(r => (r || []).filter(n => KINDS.includes(n.kind)))
export const notifRead = id => request('POST', '/notifications/' + enc(id) + '/read', { body: {} })
