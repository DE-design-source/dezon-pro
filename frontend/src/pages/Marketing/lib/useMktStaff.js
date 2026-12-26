/* Nhân sự phòng Marketing của công ty đang làm việc (GET /marketing/staff): tải khi mở tab, tải lại ngầm khi quay về cửa sổ.
   scope = tài khoản + công ty: đổi thì tải lại từ đầu, kết quả về trễ bị bỏ. save / add -> Promise, lỗi thì ném ra cho nơi gọi báo. */
import { useCallback, useEffect, useRef, useState } from 'react'
import { isAbort } from '../../QS/api/http'
import { addMktStaff, editMktStaff, linkMktStaff, listMktStaff, setMktAccountStaff } from '../api'

const NONE = { status: 'loading', data: null, error: '', stale: '' }
export const staffKey = s => (s.userId ? 'u' + s.userId : 'n' + s.id)

export function useMktStaff(scope) {
  const [box, setBox] = useState({ scope, ...NONE })
  const running = useRef(null)

  const load = useCallback(quiet => {
    if (running.current) running.current.abort()
    if (!scope) return
    const ctl = new AbortController()
    running.current = ctl
    if (!quiet) setBox({ scope, ...NONE })
    listMktStaff(ctl.signal).then(data => {
      if (running.current === ctl) setBox({ scope, ...NONE, status: 'ready', data })
    }, e => {
      if (running.current !== ctl || isAbort(e)) return
      const msg = e.message || 'Không tải được nhân sự'
      // tải lại ngầm mà lỗi: giữ dữ liệu đang xem và báo là dữ liệu cũ; mất quyền thì bỏ hẳn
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

  /* Ghi xong: thay (hoặc thêm) dòng đó rồi tải lại ngầm; ghi lỗi cũng tải lại để hiện đúng bản ở máy chủ */
  const write = useCallback(p => p.then(x => {
    setBox(b => {
      if (!b.data || b.scope !== scope) return b
      const k = staffKey(x), has = b.data.staff.some(s => staffKey(s) === k)
      return { ...b, data: { ...b.data, staff: has ? b.data.staff.map(s => (staffKey(s) === k ? x : s)) : [...b.data.staff, x] } }
    })
    load(true)
    return x
  }, e => { load(true); throw e }), [scope, load])

  /* s = dòng đang thấy: chưa có id là tài khoản chưa xếp lần nào */
  const save = useCallback((s, patch) => write(s.id ? editMktStaff(s.id, patch, s.updatedAt) : setMktAccountStaff(s.userId, patch)), [write])
  const add = useCallback(body => write(addMktStaff(body)), [write])

  /* dòng thêm tay mất sau khi nối: tải lại cả danh sách */
  const link = useCallback((s, userId) => linkMktStaff(s.id, userId, s.updatedAt).then(r => { load(true); return r }, e => { load(true); throw e }), [load])

  /* tài khoản đã khoá / rời phòng (không còn trong danh sách) còn lương: đặt ngày nghỉ rồi tải lại */
  const retire = useCallback((id, leftDate, updatedAt) => editMktStaff(id, { status: 'left', leftDate }, updatedAt)
    .then(x => { load(true); return x }, e => { load(true); throw e }), [load])

  const cur = box.scope === scope ? box : NONE
  return { status: cur.status, data: cur.data, error: cur.error, stale: cur.stale, reload: load, save, add, link, retire }
}
