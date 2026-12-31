import { onList, useQsStore } from '../../state/store'
import { useQsCan } from '../../state/qsAccess'

/* Tổng số dự án của trang Dự án cho thanh đầu trang (navCounts.js); null = chưa biết / không có quyền xem.
   Danh sách dự án đã nạp cùng dữ liệu nền (store) nên không gọi thêm máy chủ */
let ds = null, n = 0
const dem_ = ps => { if (ps !== ds) { ds = ps; n = (ps || []).filter(onList).length } return n }
export function useProjectCount() {
  const can = useQsCan()
  const tong = useQsStore(s => (s.boot === 'ready' ? dem_(s.projects) : null))
  return can('dsduan') ? tong : null
}
