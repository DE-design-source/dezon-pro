import { request, enc } from './http'

/* Báo giá của nhà cung cấp (N73, contract: backend/docs/API.md nhóm supplier-quotes). Máy chủ chỉ trả yêu cầu gửi cho công ty của phiên. */
const path = id => '/supplier-quotes/' + enc(id)

export const listQuotes = signal => request('GET', '/supplier-quotes', { signal })
export const getQuote = (id, signal) => request('GET', path(id), { signal })
export const markViewed = id => request('POST', path(id) + '/view', { body: {} })
/* d = {version, submit, items: [{id, unitPrice | null, note, quantity | null (= số bên gửi), excluded}], addedItems, removedItems: [mã dòng tự thêm],
   vatPct, deliveryNote, validUntil, note}; dựng ở quote/takeoff/quoteForm.js bodyOf */
export const saveQuote = (id, d) => request('PUT', path(id), { body: d })
export const declineQuote = (id, version, reason) => request('POST', path(id) + '/decline', { body: { version, reason } })
