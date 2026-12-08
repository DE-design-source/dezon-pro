/* Tài khoản đang hoạt động của công ty (chọn khách mời, theo dõi đồng nghiệp): gọi people() 1 lần mỗi phiên.
   usePeople() -> { people: [{id, name, email}], loading, error } */
import { useEffect, useState } from 'react'
import { people as fetchPeople } from './api'
import { readViewAs } from '../QS/api/http'

let cache = null
let pending = null
let gen = 0      // tăng khi đổi phiên: kết quả của lần tải cũ về trễ thì bỏ
let cacheCo = '' // công ty của bản đang nạp (super "xem như" công ty khác thì tải lại)

function reset() { cache = null; pending = null; gen++ }
/* Đổi phiên (đăng nhập tài khoản khác, đăng xuất) thì bỏ bản đã nạp */
if (typeof window !== 'undefined') window.addEventListener('dezon:auth', reset)

function load() {
  const co = readViewAs() || ''
  if (co !== cacheCo) { reset(); cacheCo = co }
  if (!pending) {
    const g = gen
    pending = fetchPeople().then(
      r => { const list = (r && r.people) || []; if (g === gen) cache = list; return list },
      e => { if (g === gen) pending = null; throw e },
    )
  }
  return pending
}

export function usePeople() {
  const [st, setSt] = useState(() => (cache ? { people: cache, loading: false, error: '' } : { people: [], loading: true, error: '' }))
  useEffect(() => {
    if (cache && (readViewAs() || '') === cacheCo) { setSt(s => (s.people === cache ? s : { people: cache, loading: false, error: '' })); return undefined }
    let alive = true
    load().then(
      list => { if (alive) setSt({ people: list, loading: false, error: '' }) },
      e => { if (alive) setSt({ people: [], loading: false, error: (e && e.message) || 'Không tải được danh sách đồng nghiệp' }) },
    )
    return () => { alive = false }
  }, [])
  return st
}
