/* Thiết bị, phần mềm của một tháng và giờ chuẩn (GET /marketing/items): tải khi mở tab, tải lại ngầm khi quay về cửa sổ. Đổi công ty / tháng
   thì bỏ số cũ, kết quả về trễ bị bỏ. Các lần ghi chạy lần lượt; add / edit / remove / setHour -> Promise, lỗi thì tải lại rồi ném ra cho nơi gọi báo. */
import { useCallback, useEffect, useRef, useState } from 'react'
import { isAbort } from '../../QS/api/http'
import { addMktItem, editMktItem, listMktItems, removeMktItem, setMktHour } from '../api'

const NONE = { data: null, error: '' }
const stampOf = (data, id) => ([...data.equipment, ...data.software].find(x => x.id === id) || {}).updatedAt

export function useMktItems(scope, month) {
  const key = scope ? `${scope}|${month}` : ''
  const [box, setBox] = useState({ key, ...NONE })
  const running = useRef(null)
  const queue = useRef(Promise.resolve())
  const mine = useRef(new Map())   // `mã|mốc cũ` -> mốc sau lần ghi của chính tôi: sửa liền hai ô của một dòng không tự báo trùng
  const live = useRef(key)
  live.current = key

  const load = useCallback(() => {
    if (running.current) running.current.abort()
    if (!key) { setBox({ key, ...NONE }); return }
    const ctl = new AbortController()
    running.current = ctl
    setBox(b => (b.key === key ? b : { key, ...NONE }))
    listMktItems(month, ctl.signal).then(data => {
      if (running.current === ctl) setBox({ key, data, error: '' })
    }, e => {
      if (running.current !== ctl || isAbort(e)) return
      // mất quyền thì bỏ hẳn số đang hiện
      setBox(b => ({ key, data: b.key === key && !e.forbidden ? b.data : null, error: e.message || 'Không tải được thiết bị, phần mềm' }))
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
  }, [load])

  /* call() -> Promise; next(dữ liệu đang hiện, kết quả) -> dữ liệu mới */
  const write = useCallback((call, next) => {
    const p = queue.current.then(call).then(r => {
      if (live.current !== key) return
      if (running.current) running.current.abort()
      setBox(b => ({ key, data: next(b.key === key ? b.data : null, r), error: '' }))
    }, e => { if (live.current === key) load(); throw e })
    queue.current = p.catch(() => {})
    return p
  }, [key, load])

  const latest = (id, seen) => {
    let at = seen
    while (mine.current.has(`${id}|${at}`)) at = mine.current.get(`${id}|${at}`)
    return at
  }
  const add = useCallback(body => write(() => addMktItem({ ...body, month }), (_, r) => r), [write, month])
  /* seen = updatedAt của dòng lúc bắt đầu sửa */
  const edit = useCallback((id, patch, seen) => write(() => {
    const at = latest(id, seen)
    return editMktItem(id, { ...patch, month, updatedAt: at }).then(r => {
      const now = stampOf(r, id)
      if (now && now !== at) mine.current.set(`${id}|${at}`, now)
      return r
    })
  }, (_, r) => r), [write, month])
  const remove = useCallback((id, seen) => write(() => removeMktItem(id, month, latest(id, seen)), (_, r) => r), [write, month])
  const setHour = useCallback((type, value, was) => write(() => setMktHour({ type, value, was }),
    (d, r) => d && { ...d, hours: { ...d.hours, [r.type]: r.value } }), [write])

  const cur = box.key === key ? box : NONE
  return { data: cur.data, error: cur.error, reload: load, add, edit, remove, setHour }
}
