/* Chi tiết 1 việc đang mở (GET /marketing/tasks/:id): giờ làm, các bản nộp, được thao tác hay không. Tải lại ngầm khi quay về cửa sổ.
   act(kind, body): bắt đầu / tạm dừng / nộp; edit(patch): sửa các khoá của việc; settled(): chờ các thao tác đang chạy xong. Kết quả (chi tiết việc) thay luôn chi tiết đang hiện và báo onChanged để danh sách cập nhật theo;
   việc đã bị người khác đổi (409) thì gọi onStale.
   Kết quả về trễ (đổi việc, có lượt gọi mới hơn) bị bỏ. */
import { useCallback, useEffect, useRef, useState } from 'react'
import { isAbort } from '../../QS/api/http'
import { editMktTask, getMktTask, workMktTask } from '../api'

const NONE = { data: null, error: '' }

export function useMktTask(id, updatedAt, onChanged, onStale) {
  const [box, setBox] = useState({ id: null, ...NONE })
  const seq = useRef(0)
  const cur = useRef(id)
  cur.current = id
  const at = useRef({})   // mã việc -> updatedAt mới nhất đã thấy
  const tail = useRef(Promise.resolve())

  const load = useCallback(quiet => {
    const my = ++seq.current
    if (!id) return Promise.resolve()
    if (!quiet) setBox({ id, ...NONE })
    return getMktTask(id).then(data => {
      if (my !== seq.current) return
      at.current[id] = data.updatedAt
      setBox({ id, data, error: '' })
    }, e => {
      if (my !== seq.current || isAbort(e)) return
      setBox(b => (quiet && b.id === id && b.data && !e.forbidden && e.status !== 404 ? b : { id, data: null, error: e.message || 'Không tải được việc' }))
    })
  }, [id])

  useEffect(() => {
    load(false)
    const onFocus = () => load(true)
    window.addEventListener('focus', onFocus)
    return () => { window.removeEventListener('focus', onFocus); seq.current++ }
  }, [load])

  /* Thao tác chạy lần lượt: lần sau dùng thời điểm (updatedAt) của lần trước, sửa liền hai ô không tự báo trùng */
  const run = fn => {
    const p = tail.current.then(async () => {
      const my = ++seq.current
      try {
        const data = await fn()
        at.current[id] = data.updatedAt
        if (cur.current === id) { seq.current++; setBox({ id, data, error: '' }) }
        onChanged(data)
        return data
      } catch (e) {
        // bản đang xem đã cũ: tải lại để người dùng thấy thay đổi, câu báo do nơi gọi hiện
        if (e.status === 409) onStale()
        if (my === seq.current && cur.current === id) await load(true)
        throw e
      }
    })
    tail.current = p.catch(() => {})
    return p
  }
  const act = (kind, body) => run(() => workMktTask(id, kind, body))
  const edit = patch => run(() => editMktTask(id, patch, at.current[id] || updatedAt))
  const settled = () => tail.current

  const now = box.id === id ? box : NONE
  return { data: now.data, error: now.error, reload: load, act, edit, settled }
}
