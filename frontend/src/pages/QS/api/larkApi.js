import { request, enc } from './http'

/* Kênh thông báo Lark theo lịch (N26, chỉ super): REST /api/v1/lark-channels (chỉ bản Go). */
const base = '/lark-channels'

export const listLarkChannels = (companyId, signal) => request('GET', base, { query: { companyId }, signal })
export const createLarkChannel = body => request('POST', base, { body })
export const updateLarkChannel = (id, body) => request('PATCH', base + '/' + enc(id), { body })
export const deleteLarkChannel = id => request('DELETE', base + '/' + enc(id))
// range = {from, to} (ISO có múi giờ): khoảng tự chọn; bỏ trống = từ lần gửi trước tới bây giờ
const rangeBody = range => (range && range.from ? { from: range.from, to: range.to } : {})
export const previewLarkChannel = (id, signal, range) => request('POST', base + '/' + enc(id) + '/preview', { body: rangeBody(range), signal })
// Gửi thật không gắn signal: rời tab giữa chừng thì máy chủ vẫn gửi xong
export const sendLarkChannel = (id, range) => request('POST', base + '/' + enc(id) + '/send', { body: rangeBody(range) })
