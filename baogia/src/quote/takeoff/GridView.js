import { useCallback, useState } from 'react'
import { normView, readView, writeView } from './gridModel'

/* Cách xem bảng của người dùng (gridModel DEFAULT_VIEW), nhớ trên máy này theo mã yêu cầu. setView nhận bản mới hoặc hàm(bản cũ) như useState.
   Đổi yêu cầu thì dựng lại component (key theo mã), như QuotePage đang làm */
export function useGridView(id) {
  const [view, set] = useState(() => readView(id))
  const setView = useCallback(v => set(old => {
    const next = normView(typeof v === 'function' ? v(old) : v)
    writeView(id, next)
    return next
  }), [id])
  return [view, setView]
}
