import { useEffect } from 'react'
import * as api from '../../api/qsApi'
import { getState, setState, useQsStore } from '../../state/store'

/* Số nhỏ ở góc tab Yêu cầu báo giá: số yêu cầu có báo giá mới mà mình chưa mở xem. Đọc lại cùng nhịp với chuông (30 s),
   mở chi tiết yêu cầu thì hết. Không có thông báo chưa đọc nào thì khỏi hỏi máy chủ. */
export default function RfqTabBadge() {
  const ses = useQsStore(s => s.key), seq = useQsStore(s => s.notifSeq)
  const n = useQsStore(s => s.rfqUnread.length)
  useEffect(() => () => setState({ rfqUnread: [] }), [ses])   // đổi tài khoản / công ty đang xem
  useEffect(() => {
    if (!seq) return undefined
    const put = ids => { if (ids.join() !== getState().rfqUnread.join()) setState({ rfqUnread: ids }) }
    if (!getState().notifUnread) { put([]); return undefined }
    const ac = new AbortController()
    api.unreadQuoteRequests(ac.signal).then(r => { if (!ac.signal.aborted) put(((r && r.ids) || []).map(String)) }, () => {})   // lỗi: giữ số cũ, lần sau đọc lại
    return () => ac.abort()
  }, [ses, seq])
  if (!n) return null
  return <span className="qs-top-badge qs-tab-badge" role="img" aria-label={n + ' báo giá mới'} title={n + ' báo giá mới chưa xem'}>{n > 99 ? '99+' : n}</span>
}
