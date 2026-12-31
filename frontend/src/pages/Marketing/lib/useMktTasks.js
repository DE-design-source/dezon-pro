/* Việc Marketing của công ty đang làm việc: tải khi có quyền xem, tải lại ngầm mỗi vài giây (usePoll) và khi quay về cửa sổ.
   scope = tài khoản + công ty: đổi thì tải lại từ đầu, kết quả về trễ của công ty cũ bị bỏ.
   reload(quiet) -> Promise {data} hoặc {error} của lượt tải mới nhất. */
import { useCallback, useEffect, useRef, useState } from 'react'
import { isAbort } from '../../QS/api/http'
import { listMktTasks } from '../api'
import { usePoll } from './usePoll'

const NONE = { status: 'loading', data: null, error: '', stale: '' }

export function useMktTasks(scope) {
  const [box, setBox] = useState({ scope, ...NONE })
  const running = useRef(null)
  const latest = useRef(null)   // lượt tải mới nhất: lượt bị thay thì chờ theo lượt này

  const load = useCallback(quiet => {
    if (running.current) running.current.abort()
    if (!scope) return Promise.resolve({ error: '' })
    const ctl = new AbortController()
    running.current = ctl
    if (!quiet) setBox({ scope, ...NONE })
    const p = listMktTasks(ctl.signal).then(data => {
      if (running.current !== ctl) return running.current ? latest.current : { error: '' }
      // tải ngầm mà không có gì đổi: giữ nguyên, khỏi vẽ lại cả trang
      setBox(b => (b.scope === scope && b.data && !b.stale && JSON.stringify(b.data) === JSON.stringify(data) ? b : { scope, ...NONE, status: 'ready', data }))
      return { data }
    }, e => {
      if (running.current !== ctl) return running.current ? latest.current : { error: '' }
      if (isAbort(e)) return { error: '' }
      const msg = e.message || 'Không tải được danh sách việc'
      // tải lại ngầm mà lỗi mạng: giữ dữ liệu đang xem và báo là dữ liệu cũ; mất quyền thì bỏ hẳn
      setBox(b => (quiet && b.data && b.scope === scope && !e.forbidden ? { ...b, stale: msg } : { scope, ...NONE, status: 'error', error: msg }))
      return { error: msg }
    })
    latest.current = p
    return p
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

  usePoll(scope && box.scope === scope && box.data ? () => load(true) : null)

  /* Việc vừa tạo / vừa đổi: hiện ngay rồi tải lại ngầm để có cả việc của người khác */
  const changed = useCallback(task => {
    setBox(b => (b.data && b.scope === scope ? { ...b, data: { ...b.data, tasks: [task, ...b.data.tasks.filter(t => t.id !== task.id)] } } : b))
    load(true)
  }, [scope, load])

  const removed = useCallback(id => {
    setBox(b => (b.data && b.scope === scope ? {
      ...b, data: { ...b.data, tasks: b.data.tasks.filter(t => t.id !== id), running: b.data.running && b.data.running.taskId === id ? null : b.data.running },
    } : b))
    load(true)
  }, [scope, load])

  /* Page / loại vừa thêm: key = 'pages' | 'types' */
  const added = useCallback((key, x) => {
    setBox(b => (b.data && b.scope === scope ? { ...b, data: { ...b.data, [key]: [...b.data[key].filter(y => y.id !== x.id), x] } } : b))
    load(true)
  }, [scope, load])

  const cur = box.scope === scope ? box : NONE
  return { status: cur.status, data: cur.data, error: cur.error, stale: cur.stale, reload: load, changed, removed, added }
}
