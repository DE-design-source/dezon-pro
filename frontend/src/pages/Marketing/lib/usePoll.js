/* Hỏi lại máy chủ đều đặn để nhiều tài khoản cùng thấy một trạng thái: gọi fn() mỗi ms khi trang đang hiện và ngay khi quay lại trang.
   fn trả Promise; lượt trước chưa xong thì bỏ lượt này. fn rỗng = không hỏi. */
import { useEffect, useRef } from 'react'

export const SYNC_MS = 5000

export function usePoll(fn, ms = SYNC_MS) {
  const cur = useRef(fn)
  cur.current = fn
  useEffect(() => {
    let busy = false
    const go = () => {
      if (busy || document.hidden || !cur.current) return
      busy = true
      Promise.resolve(cur.current()).finally(() => { busy = false })
    }
    const id = setInterval(go, ms)
    document.addEventListener('visibilitychange', go)
    return () => { clearInterval(id); document.removeEventListener('visibilitychange', go) }
  }, [ms])
}
