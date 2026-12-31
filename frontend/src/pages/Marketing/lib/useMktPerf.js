/* Hiệu suất Marketing của công ty đang làm việc trong kỳ from..to (GET /marketing/performance, hoặc hàm cố định khác, như chi phí): tải khi mở tab hoặc đổi kỳ, tải lại ngầm khi
   quay về cửa sổ. scope = tài khoản + công ty ('' = chưa tải được). Đổi scope hay kỳ thì tải lại từ đầu, kết quả về trễ bị bỏ. */
import { useCallback, useEffect, useRef, useState } from 'react'
import { isAbort } from '../../QS/api/http'
import { getMktPerf } from '../api'

const NONE = { status: 'loading', data: null, error: '', stale: '' }

export function useMktPerf(scope, from, to, getData = getMktPerf) {
  const key = scope && `${scope}|${from}|${to}`
  const [box, setBox] = useState({ key, ...NONE })
  const running = useRef(null)
  const latest = useRef(null) // lượt tải của kỳ hiện tại: nơi gọi giữ hàm cũ vẫn không ghi đè kỳ mới

  const load = useCallback(quiet => {
    if (running.current) running.current.abort()
    if (!key) return
    const ctl = new AbortController()
    running.current = ctl
    if (!quiet) setBox({ key, ...NONE })
    getData(from, to, ctl.signal).then(data => {
      if (running.current === ctl) setBox({ key, ...NONE, status: 'ready', data })
    }, e => {
      if (running.current !== ctl || isAbort(e)) return
      const msg = e.message || 'Không tải được dữ liệu'
      // tải lại ngầm mà lỗi: giữ số đang xem và báo là số cũ; mất quyền thì bỏ hẳn
      setBox(b => (quiet && b.data && b.key === key && !e.forbidden ? { ...b, stale: msg } : { key, ...NONE, status: 'error', error: msg }))
    })
  }, [key, from, to, getData])

  useEffect(() => {
    latest.current = load
    load(false)
    const onFocus = () => load(true)
    window.addEventListener('focus', onFocus)
    return () => {
      window.removeEventListener('focus', onFocus)
      if (running.current) running.current.abort()
      running.current = null
      latest.current = null
    }
  }, [load])

  const reload = useCallback(quiet => { if (latest.current) latest.current(quiet) }, [])

  const cur = box.key === key ? box : NONE
  return { status: cur.status, data: cur.data, error: cur.error, stale: cur.stale, reload }
}
