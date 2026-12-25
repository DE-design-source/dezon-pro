/* Chuông của trang Marketing, cùng nguồn với chuông các trang khác (GET /notifications). userId rỗng = chưa đăng nhập, không hỏi máy chủ.
   unread: số chưa đọc, hỏi lại mỗi 30 giây; open: khung đang mở -> tải 30 thông báo mới nhất.
   list = {st: 'loading' / 'ready' / 'error', items: [{id, kind, title, body, refId, read, at}], err}; read(n): đánh dấu đã đọc; retry: tải lại. */
import { useCallback, useEffect, useState } from 'react'
import { isAbort } from '../../QS/api/http'
import { notifCount, notifList, notifRead } from '../../QS/api/qsApi'

const POLL_MS = 30000
const LOADING = { st: 'loading', items: [], err: '' }

export function useNotifs(userId, open) {
  const [unread, setUnread] = useState(0)
  const [list, setList] = useState(LOADING)
  const [seq, setSeq] = useState(0)

  const count = useCallback(signal => notifCount(signal).then(c => setUnread((c && c.unread) || 0), () => {}), [])
  useEffect(() => {
    setUnread(0)
    if (!userId) return undefined
    const ctl = new AbortController()
    count(ctl.signal)
    const t = setInterval(() => count(ctl.signal), POLL_MS)
    return () => { ctl.abort(); clearInterval(t) }
  }, [userId, count])

  useEffect(() => {
    if (!open || !userId) return undefined
    const ctl = new AbortController()
    setList(LOADING)
    count(ctl.signal)
    notifList(30, ctl.signal).then(items => setList({ st: 'ready', items: items || [], err: '' }),
      e => { if (!isAbort(e)) setList({ ...LOADING, st: 'error', err: e.message || 'lỗi không rõ' }) })
    return () => ctl.abort()
  }, [open, userId, seq, count])

  const read = n => { if (!n.read) notifRead(n.id).then(() => count(), () => {}) }
  return { unread, list, read, retry: () => setSeq(s => s + 1) }
}
