/* Người viết content của mỗi team (GET /marketing/team-writers). scope = tài khoản + công ty ('' = chưa tải); đổi scope thì tải lại từ đầu,
   kết quả về trễ bị bỏ. save -> Promise, lỗi thì tải lại rồi ném ra cho nơi gọi báo. */
import { useCallback, useEffect, useRef, useState } from 'react'
import { isAbort } from '../../QS/api/http'
import { getMktWriters, setMktWriter } from '../api'

const NONE = { status: 'loading', data: null, error: '' }

export function useMktWriters(scope) {
  const [box, setBox] = useState({ scope, ...NONE })
  const running = useRef(null)

  const load = useCallback(quiet => {
    if (running.current) running.current.abort()
    if (!scope) return
    const ctl = new AbortController()
    running.current = ctl
    if (!quiet) setBox({ scope, ...NONE })
    getMktWriters(ctl.signal).then(data => {
      if (running.current === ctl) setBox({ scope, ...NONE, status: 'ready', data })
    }, e => {
      if (running.current !== ctl || isAbort(e)) return
      const msg = e.message || 'Không tải được content theo team'
      setBox(b => (quiet && b.data && b.scope === scope && !e.forbidden ? b : { scope, ...NONE, status: 'error', error: msg }))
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

  const save = useCallback(body => setMktWriter(body).then(data => {
    setBox(b => (b.scope === scope ? { scope, ...NONE, status: 'ready', data } : b))
  }, e => {
    load(true)
    throw e
  }), [scope, load])

  const cur = box.scope === scope ? box : NONE
  return { status: cur.status, data: cur.data, error: cur.error, reload: load, save }
}
