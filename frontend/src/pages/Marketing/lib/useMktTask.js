/* Chi tiết 1 việc đang mở (GET /marketing/tasks/:id): giờ làm, các bản nộp, được thao tác hay không. Tải lại ngầm mỗi vài giây (usePoll) và khi quay về cửa sổ.
   act(kind, body, updatedAt đang thấy): bắt đầu / tạm dừng / nộp / duyệt / đổi trạng thái (có updatedAt thì máy chủ so bản cũ), acting = đang chạy; edit(patch): sửa các khoá của việc; remove(updatedAt đang thấy): xoá việc; removeCost(mã khoản): xoá khoản phát sinh; settled(): chờ các thao tác đang chạy xong. Kết quả (chi tiết việc) thay luôn chi tiết đang hiện và báo onChanged để danh sách cập nhật theo;
   việc đã bị người khác đổi (409) hoặc xoá (404) thì gọi onStale.
   Kết quả về trễ (đổi việc, có lượt gọi mới hơn) bị bỏ. */
import { useCallback, useEffect, useRef, useState } from 'react'
import { isAbort } from '../../QS/api/http'
import { deleteMktTask, editMktTask, getMktTask, removeMktCost, workMktTask } from '../api'
import { usePoll } from './usePoll'

const NONE = { data: null, error: '' }
export const GONE = 'Việc này vừa bị xóa'

export function useMktTask(id, updatedAt, onChanged, onStale) {
  const [box, setBox] = useState({ id: null, ...NONE })
  const seq = useRef(0)
  const cur = useRef(id)
  cur.current = id
  const at = useRef({})   // mã việc -> updatedAt mới nhất đã thấy
  const tail = useRef(Promise.resolve())
  const moved = useRef({})   // 'mã việc|updatedAt' -> updatedAt sau lần sửa của chính mình
  const stale = useRef(onStale)
  stale.current = onStale

  const load = useCallback(quiet => {
    const my = ++seq.current
    if (!id) return Promise.resolve()
    if (!quiet) { delete at.current[id]; setBox({ id, ...NONE }) }   // mở lại: tính từ bản ở danh sách, việc có thể vừa đổi bằng kéo thẻ
    return getMktTask(id).then(data => {
      if (my !== seq.current) return
      at.current[id] = data.updatedAt
      setBox(b => (b.id === id && b.data && !b.error && JSON.stringify(b.data) === JSON.stringify(data) ? b : { id, data, error: '' }))
    }, e => {
      if (my !== seq.current || isAbort(e)) return
      if (e.status === 404) stale.current()   // đã bị xoá: tải lại danh sách để ngăn này đóng
      setBox(b => (quiet && b.id === id && b.data && !e.forbidden && e.status !== 404 ? b : { id, data: null, error: e.message || 'Không tải được việc' }))
    })
  }, [id])

  useEffect(() => {
    load(false)
    const onFocus = () => load(true)
    window.addEventListener('focus', onFocus)
    return () => { window.removeEventListener('focus', onFocus); seq.current++ }
  }, [load])

  /* Chi tiết và danh sách lệch nhau: bên nào cũ thì tải lại bên đó (kéo thẻ rồi mở ngay, người khác vừa đổi). Không tải lại chi tiết khi nó
     mới hơn: danh sách vẫn cũ thì sẽ lặp mãi. Thao tác của ngăn này đang chạy thì tự cập nhật cả hai. */
  const pending = useRef({})   // mã việc -> số thao tác đang chạy
  useEffect(() => {
    if (pending.current[id] || box.id !== id || !box.data) return
    const ahead = Date.parse(box.data.updatedAt) - Date.parse(updatedAt)
    if (ahead < 0) load(true)
    else if (ahead > 0) stale.current()
  }, [updatedAt, box.data])   // eslint-disable-line react-hooks/exhaustive-deps

  usePoll(id && box.id === id && box.data ? () => (pending.current[id] ? null : load(true)) : null)

  /* Thao tác chạy lần lượt: lần sau dùng thời điểm (updatedAt) của lần trước, sửa liền hai ô không tự báo trùng */
  const run = fn => {
    pending.current[id] = (pending.current[id] || 0) + 1
    const p = tail.current.then(async () => {
      const my = ++seq.current
      try {
        const data = await fn()
        at.current[id] = data.updatedAt
        if (cur.current === id) { seq.current++; setBox({ id, data, error: '' }) }
        onChanged(data)
        return data
      } catch (e) {
        if (e.status === 404) e.message = GONE
        // bản đang xem đã cũ: tải lại để người dùng thấy thay đổi, câu báo do nơi gọi hiện
        // mất phản hồi: có thể máy chủ đã ghi, danh sách cũng phải tải lại
        if (e.status === 409 || e.status === 404 || !e.status || e.status >= 500) onStale()
        if (my === seq.current && cur.current === id) await load(true)
        throw e
      } finally { pending.current[id]-- }
    })
    tail.current = p.catch(() => {})
    return p
  }
  /* Ghi nhận lần sửa của chính mình đẩy updatedAt từ was lên; sửa mà không đổi gì thì mốc giữ nguyên */
  const step = (was, data) => { if (data.updatedAt !== was) moved.current[`${id}|${was}`] = data.updatedAt; return data }
  /* seen = updatedAt của bản người dùng thấy lúc bấm. Chỉ lần sửa của chính mình được đẩy mốc này lên; mọi thay đổi khác, kể cả đã tải
     ngầm về, thì máy chủ trả 409 */
  const mine = seen => {
    let v = seen
    while (moved.current[`${id}|${v}`]) v = moved.current[`${id}|${v}`]
    return v
  }
  const edit = patch => run(async () => {
    const was = at.current[id] || updatedAt
    return step(was, await editMktTask(id, patch, was))
  })
  const [acting, setActing] = useState([])   // mã việc của các thao tác act đang chạy
  const act = (kind, body, seen) => {
    setActing(l => [...l, id])
    return run(async () => {
      if (!seen) return workMktTask(id, kind, body)
      const was = mine(seen)
      return step(was, await workMktTask(id, kind, { ...body, updatedAt: was }))
    }).finally(() => setActing(l => { const i = l.indexOf(id); return l.filter((_, k) => k !== i) }))
  }
  const remove = seen => {
    const p = tail.current.then(() => deleteMktTask(id, mine(seen))).catch(async e => {
      if (e.status === 404) e.message = GONE
      if (e.status === 409 || e.status === 404) onStale()
      if (e.status === 409 && cur.current === id) await load(true)
      throw e
    })
    tail.current = p.catch(() => {})
    return p
  }
  const removeCost = costId => run(() => removeMktCost(id, costId))
  const settled = () => tail.current

  const now = box.id === id ? box : NONE
  return { data: now.data, error: now.error, reload: load, act, acting: acting.includes(id), edit, remove, removeCost, settled }
}
