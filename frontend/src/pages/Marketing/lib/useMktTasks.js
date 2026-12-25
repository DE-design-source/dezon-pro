/* Việc Marketing của công ty đang làm việc: tải khi có quyền xem, tải lại ngầm khi quay về cửa sổ.
   scope = tài khoản + công ty: đổi thì tải lại từ đầu, kết quả về trễ của công ty cũ bị bỏ. */
import { useCallback, useEffect, useRef, useState } from 'react'
import { isAbort } from '../../QS/api/http'
import { listMktTasks } from '../api'

const NONE = { status: 'loading', data: null, error: '', stale: '' }

export function useMktTasks(scope) {
  const [box, setBox] = useState({ scope, ...NONE })
  const running = useRef(null)

  const load = useCallback(quiet => {
    if (running.current) running.current.abort()
    if (!scope) return
    const ctl = new AbortController()
    running.current = ctl
    if (!quiet) setBox({ scope, ...NONE })
    listMktTasks(ctl.signal).then(data => {
      if (running.current === ctl) setBox({ scope, ...NONE, status: 'ready', data })
    }, e => {
      if (running.current !== ctl || isAbort(e)) return
      const msg = e.message || 'Không tải được danh sách việc'
      // tải lại ngầm mà lỗi mạng: giữ dữ liệu đang xem và báo là dữ liệu cũ; mất quyền thì bỏ hẳn
      setBox(b => (quiet && b.data && b.scope === scope && !e.forbidden ? { ...b, stale: msg } : { scope, ...NONE, status: 'error', error: msg }))
    })
  }, [scope])

  useEffect(() => {
    load(false)
    const onFocus = () => load(true)
    window.addEventListener('focus', onFocus)
    return () => {
      window.removeEventListener('focus', onFocus)
      if (running.current) running.current.abort()
      running.current = null
    }
  }, [load])

  /* Việc vừa tạo / vừa đổi: hiện ngay rồi tải lại ngầm để có cả việc của người khác */
  const changed = useCallback(task => {
    setBox(b => (b.data && b.scope === scope ? { ...b, data: { ...b.data, tasks: [task, ...b.data.tasks.filter(t => t.id !== task.id)] } } : b))
    load(true)
  }, [scope, load])

  const cur = box.scope === scope ? box : NONE
  return { status: cur.status, data: cur.data, error: cur.error, stale: cur.stale, reload: load, changed }
}
