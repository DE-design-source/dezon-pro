/* Sự kiện lịch trong khoảng [from, to] (YYYY-MM-DD) từ máy chủ.
   useCalendar(from, to) -> { events, loading, error, reload, create(body), update(ev, patch), remove(ev), respond(ev, response) }
   events = object sự kiện của máy chủ (sự kiện lặp lại đã trải ra từng lần: cùng id, khác occurrence).
   update / remove lạc quan rồi hoàn lại + ném lỗi khi máy chủ lỗi; lịch hẹn Kinh doanh (source 'sales') chỉ sửa ở trang Kinh doanh. */
import { useCallback, useEffect, useRef, useState } from 'react'
import { isAbort } from '../QS/api/http'
import { listEvents, createEvent, updateEvent, deleteEvent, respondEvent } from './api'
import { addDays, diffDays, toISO, hmToMin } from './lib/lichDate'
import { CAL_COLOR_VARS } from '../../data/lichData'

const SALES_LOCKED = 'Lịch hẹn Kinh doanh chỉ sửa được ở trang Kinh doanh'

/* Ngày hiển thị của 1 sự kiện (lần lặp lại hoặc ngày gốc) */
export const evDay = ev => (ev && (ev.occurrence || ev.date)) || ''
/* Sự kiện đã qua (để làm mờ): ngày trước hôm nay, hoặc hôm nay mà đã hết giờ kết thúc; cả ngày thì qua khi sang ngày sau */
export function isPast(ev, now) {
  const day = evDay(ev), today = toISO(now)
  if (!day || day !== today) return !!day && day < today
  if (ev.allDay || !ev.start) return false
  const end = ev.end ? hmToMin(ev.end) : hmToMin(ev.start) + 60
  return end <= now.getHours() * 60 + now.getMinutes()
}
/* Khoá duy nhất trên lưới (sự kiện lặp lại có nhiều lần cùng id) */
export const evKey = ev => String(ev.id) + '|' + evDay(ev)
const isRecurring = ev => !!ev && !!ev.recur && ev.recur !== 'none'

/* Màu của sự kiện: màu riêng, không có thì theo lịch */
export function eventColor(ev) {
  if (ev && ev.source === 'sales') return CAL_COLOR_VARS.sales[0]
  if (ev && ev.color) return ev.color
  return (CAL_COLOR_VARS[ev && ev.calendar] || CAL_COLOR_VARS.me)[0]
}

const errMsg = (e, fallback) => (e && e.message) || fallback

export function useCalendar(from, to) {
  const [events, setEvents] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)
  const [tick, setTick] = useState(0)
  const silent = useRef(false)
  const evRef = useRef(events)
  evRef.current = events
  /* Theo từng sự kiện: bản (updatedAt) mới nhất đã biết, hàng đợi PATCH (gửi lần lượt), số lần sửa đang chờ */
  const verRef = useRef(new Map())
  const queueRef = useRef(new Map())
  const pendingRef = useRef(new Map())

  useEffect(() => {
    if (!from || !to) return undefined
    const ac = new AbortController()
    if (!silent.current) { setLoading(true); setError(null) }
    silent.current = false
    listEvents(from, to, ac.signal).then(
      r => {
        if (ac.signal.aborted) return
        const list = (r && r.events) || []
        list.forEach(ev => { if (!pendingRef.current.get(ev.id)) verRef.current.set(ev.id, ev.updatedAt) })
        setEvents(list)
        setError(null)
        setLoading(false)
      },
      e => {
        if (ac.signal.aborted || isAbort(e)) return
        setError(errMsg(e, 'Không tải được lịch'))
        setLoading(false)
      },
    )
    return () => ac.abort()
  }, [from, to, tick])

  const reload = useCallback(() => setTick(t => t + 1), [])
  /* Tải lại không hiện "Đang tải" (sau khi ghi, để có đủ các lần lặp lại / khách mời mới) */
  const refresh = useCallback(() => { silent.current = true; setTick(t => t + 1) }, [])

  const create = useCallback(async body => {
    const ev = await createEvent(body)
    if (ev && ev.id != null && !isRecurring(ev)) setEvents(list => [...list.filter(x => x.id !== ev.id), ev])
    else refresh()
    return ev
  }, [refresh])

  const update = useCallback(async (ev, patch) => {
    if (!ev || ev.source === 'sales') throw new Error(SALES_LOCKED)
    const body = { ...patch }
    /* Lần lặp lại: dời cả chuỗi đúng số ngày đã dời lần này (áp lên sự kiện gốc) */
    if (patch.date && isRecurring(ev) && ev.occurrence && ev.date) body.date = addDays(ev.date, diffDays(ev.occurrence, patch.date))
    const id = ev.id
    const old = evRef.current.filter(x => x.id === id)
    const pending = pendingRef.current
    const hadPrior = (pending.get(id) || 0) > 0
    pending.set(id, (pending.get(id) || 0) + 1)
    const day = evDay(ev)
    setEvents(list => list.map(x => {
      if (x.id !== ev.id) return x
      if (isRecurring(ev)) {
        const { date, ...rest } = patch
        return evDay(x) === day ? { ...x, ...rest, ...(date ? { occurrence: date } : {}) } : { ...x, ...rest }
      }
      return { ...x, ...patch, ...(patch.date ? { occurrence: patch.date } : {}) }
    }))
    /* Gửi sau khi lần sửa trước của cùng sự kiện xong, kèm bản mới nhất máy chủ trả về (không tự gây 409) */
    const send = () => {
      const v = verRef.current.has(id) ? verRef.current.get(id) : ev.updatedAt
      return updateEvent(id, { version: v, ...body })
    }
    const prev = queueRef.current.get(id) || Promise.resolve()
    const call = prev.then(send, send)
    const tail = call.then(() => {}, () => {})
    queueRef.current.set(id, tail)
    try {
      const res = await call
      if (res && res.updatedAt) verRef.current.set(id, res.updatedAt)
      if (res && res.id != null && !isRecurring(ev) && !isRecurring(res)) setEvents(list => list.map(x => (x.id === id ? res : x)))
      else refresh()
      return res
    } catch (e) {
      /* Chỉ hoàn ảnh chụp khi không có lần sửa nào khác chen vào; có thì lấy lại bản đúng từ máy chủ */
      if (!hadPrior && pending.get(id) === 1) setEvents(list => [...list.filter(x => x.id !== id), ...old])
      else refresh()
      throw e
    } finally {
      const n = (pending.get(id) || 1) - 1
      if (n > 0) pending.set(id, n)
      else pending.delete(id)
      if (queueRef.current.get(id) === tail) queueRef.current.delete(id)
    }
  }, [refresh])

  const remove = useCallback(async ev => {
    if (!ev || ev.source === 'sales') throw new Error(SALES_LOCKED)
    const old = evRef.current.filter(x => x.id === ev.id)
    setEvents(list => list.filter(x => x.id !== ev.id))
    try {
      return await deleteEvent(ev.id)
    } catch (e) {
      setEvents(list => [...list.filter(x => x.id !== ev.id), ...old])
      throw e
    }
  }, [])

  const respond = useCallback(async (ev, response) => {
    if (!ev || ev.source === 'sales') throw new Error(SALES_LOCKED)
    const old = evRef.current.filter(x => x.id === ev.id)
    setEvents(list => list.map(x => (x.id === ev.id ? { ...x, myResponse: response } : x)))
    try {
      const res = await respondEvent(ev.id, response)
      if (res && Array.isArray(res.guests)) {
        setEvents(list => list.map(x => (x.id === ev.id ? { ...x, guests: res.guests, myResponse: res.myResponse ?? response, updatedAt: res.updatedAt ?? x.updatedAt } : x)))
      }
      return res
    } catch (e) {
      setEvents(list => [...list.filter(x => x.id !== ev.id), ...old])
      throw e
    }
  }, [])

  return { events, loading, error, reload, create, update, remove, respond }
}
