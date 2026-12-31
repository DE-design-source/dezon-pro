import { useQsStore } from '../../../state/store'
import { useQsCan } from '../../../state/qsAccess'
import { cutRows, placeCfg } from '../../../lib/dezonPlace.js'

/* Tổng số sản phẩm cho thanh đầu trang (navCounts.js); null = chưa biết (chưa nạp xong, lỗi, không có quyền).
   Danh mục đã nạp sẵn lúc mở trang (store.products) nên chỉ đếm, không gọi API; cắt theo nơi như ProductList (cutRows nhớ kết quả) */
export function useProductCount() {
  const can = useQsCan()
  const ok = can('sanpham')
  return useQsStore(s => (ok && s.boot === 'ready' && (s.products.length || !s.syncing) ? cutRows(s.products, cfgOf_(s.dezonNoi)).length : null))
}

/* placeCfg trả đối tượng mới mỗi lần: giữ bản cuối để cutRows dùng lại kết quả đã nhớ */
let noi0, cfg0
function cfgOf_(noi) {
  if (noi !== noi0) { noi0 = noi; cfg0 = placeCfg(noi, 'sanpham') }
  return cfg0
}
