/* KPI tháng và điểm quy đổi của công ty đang làm việc (GET /marketing/targets), dùng chung cho tab Hiệu suất và Nhân sự & thiết lập.
   scope = tài khoản + công ty ('' = chưa tải); đổi scope thì tải lại từ đầu, kết quả về trễ bị bỏ. save -> Promise, lỗi thì ném ra cho nơi gọi báo. */
import { useCallback, useEffect, useRef, useState } from 'react'
import { isAbort } from '../../QS/api/http'
import { getMktTargets, setMktTarget } from '../api'

const NONE = { status: 'loading', data: null, error: '', stale: '' }

export function useMktTargets(scope) {
  const [box, setBox] = useState({ scope, ...NONE })
  const running = useRef(null)
  const latest = useRef(null) // lượt tải của công ty hiện tại: nơi gọi giữ hàm cũ vẫn không ghi đè công ty mới

  const load = useCallback(quiet => {
    if (running.current) running.current.abort()
    if (!scope) return
    const ctl = new AbortController()
    running.current = ctl
    if (!quiet) setBox({ scope, ...NONE })
    getMktTargets(ctl.signal).then(data => {
      if (running.current === ctl) setBox({ scope, ...NONE, status: 'ready', data })
    }, e => {
      if (running.current !== ctl || isAbort(e)) return
      const msg = e.message || 'Không tải được KPI'
      // tải lại ngầm mà lỗi: giữ số đang xem và báo là số cũ; mất quyền thì bỏ hẳn
      setBox(b => (quiet && b.data && b.scope === scope && !e.forbidden ? { ...b, stale: msg } : { scope, ...NONE, status: 'error', error: msg }))
    })
  }, [scope])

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

  /* Hiện ngay bản máy chủ vừa trả rồi tải lại ngầm: nhiều ô lưu cùng lúc thì lượt tải sau cùng là bản đúng. Lỗi cũng tải lại để thấy số mới */
  const save = useCallback(body => setMktTarget(body).then(data => {
    setBox(b => (b.scope === scope && b.data ? { ...b, data } : b))
    reload(true)
  }, e => {
    reload(true)
    throw e
  }), [scope, reload])

  const cur = box.scope === scope ? box : NONE
  return { status: cur.status, data: cur.data, error: cur.error, stale: cur.stale, reload, save }
}
