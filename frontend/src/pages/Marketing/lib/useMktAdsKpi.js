/* KPI, page phụ trách, số lead, thưởng của nhân sự Ads trong một tháng (GET /marketing/ads-kpi): chỉ tải khi có quyền (on), tải lại ngầm khi
   quay về cửa sổ hoặc nhân sự / lương đổi (stamp). Đổi công ty / tháng thì bỏ số cũ. Các lần ghi chạy lần lượt; save -> Promise, lỗi thì tải
   lại rồi ném ra cho nơi gọi báo. */
import { useCallback, useEffect, useRef, useState } from 'react'
import { isAbort } from '../../QS/api/http'
import { getMktAdsKpi, setMktAdsKpi } from '../api'

const NONE = { data: null, error: '' }

export function useMktAdsKpi(scope, month, on, stamp) {
  const key = on && scope ? `${scope}|${month}` : ''
  const [box, setBox] = useState({ key, ...NONE })
  const running = useRef(null)
  const queue = useRef(Promise.resolve())
  const live = useRef(key)
  live.current = key

  const load = useCallback(() => {
    if (running.current) running.current.abort()
    if (!key) { setBox({ key, ...NONE }); return }
    const ctl = new AbortController()
    running.current = ctl
    setBox(b => (b.key === key ? b : { key, ...NONE }))
    getMktAdsKpi(month, ctl.signal).then(data => {
      if (running.current === ctl) setBox({ key, data, error: '' })
    }, e => {
      if (running.current !== ctl || isAbort(e)) return
      // mất quyền thì bỏ hẳn số đang hiện
      setBox(b => ({ key, data: b.key === key && !e.forbidden ? b.data : null, error: e.message || 'Không tải được KPI Ads' }))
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

  /* body = {staffId, key, value, was} */
  const save = useCallback(body => {
    let before
    const p = queue.current.then(() => { before = running.current; return setMktAdsKpi({ ...body, month }) }).then(data => {
      if (live.current !== key) return
      const newer = running.current !== before   // lương vừa đổi trong lúc lưu: bản này có thể còn lương cũ
      if (running.current) running.current.abort()
      setBox({ key, data, error: '' })
      if (newer) load()
    }, e => { if (live.current === key) load(); throw e })
    queue.current = p.catch(() => {})
    return p
  }, [key, month, load])

  const cur = box.key === key ? box : NONE
  return { data: cur.data, error: cur.error, reload: load, save }
}
