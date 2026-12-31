/* Lương, giá job của một tháng (GET /marketing/salaries): chỉ tải khi có quyền (on), tải lại ngầm khi quay về cửa sổ hoặc
   danh sách nhân sự đổi (stamp). Đổi công ty / tháng thì bỏ số cũ, kết quả về trễ bị bỏ. save -> Promise, lỗi thì ném ra cho nơi gọi báo. */
import { useCallback, useEffect, useRef, useState } from 'react'
import { isAbort } from '../../QS/api/http'
import { listMktSalaries, setMktSalary } from '../api'

const NONE = { data: null, error: '' }

export function useMktSalary(scope, month, on, stamp) {
  const key = on && scope ? `${scope}|${month}` : ''
  const [box, setBox] = useState({ key, ...NONE })
  const running = useRef(null)
  const live = useRef(key)
  live.current = key

  const load = useCallback(() => {
    if (running.current) running.current.abort()
    if (!key) { setBox({ key, ...NONE }); return }
    const ctl = new AbortController()
    running.current = ctl
    setBox(b => (b.key === key ? b : { key, ...NONE }))
    listMktSalaries(month, ctl.signal).then(data => {
      if (running.current === ctl) setBox({ key, data, error: '' })
    }, e => {
      if (running.current !== ctl || isAbort(e)) return
      // mất quyền thì bỏ hẳn số đang hiện
      setBox(b => ({ key, data: b.key === key && !e.forbidden ? b.data : null, error: e.message || 'Không tải được lương' }))
    })
  }, [key, month])

  useEffect(() => {
    load()
    window.addEventListener('focus', load)
    return () => {
      window.removeEventListener('focus', load)
      if (running.current) running.current.abort()
      running.current = null
    }
  }, [load, stamp])

  /* body = {staffId hoặc userId, amount, kind, was}; ghi lỗi (vd 409) thì tải lại để hiện đúng số ở máy chủ */
  const save = useCallback(body => setMktSalary({ ...body, month }).then(data => {
    if (live.current !== key) return
    if (running.current) running.current.abort()
    setBox({ key, data, error: '' })
  }, e => { if (live.current === key) load(); throw e }), [key, month, load])

  const cur = box.key === key ? box : NONE
  return { data: cur.data, error: cur.error, reload: load, save }
}
