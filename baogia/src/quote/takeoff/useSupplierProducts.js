/* Danh mục để thêm vào Bảng báo giá, như khung danh mục của Bóc tách (CatalogPanel.jsx): sản phẩm của công ty mình + kho chung Dezon được chia sẻ.
   GET /products (máy chủ cắt theo phạm vi và quyền) rồi cắt tiếp theo mức thương hiệu ở nơi "boc" (GET /dezon-share/mine); dòng kho chung phải
   đã duyệt. Trang Danh sách sản phẩm cắt theo nơi "sanpham" nên có thể ít hơn.
   Giữ ở module để mở yêu cầu khác không phải tải lại; đổi tài khoản thì bỏ. */
import { useCallback, useEffect, useMemo, useSyncExternalStore } from 'react'
import { QsApiError, isAbort, request } from '../../api/http'
import { useSession } from '../../session'
import { qsToast } from '../../ui/dialogs'
import { cutRows, dezonNoiOf, placeCfg } from '../../dezon/pages/QS/lib/dezonPlace'
import { spBocOk_ } from '../../dezon/pages/QS/lib/catalogFilters'
import { catKey } from './CatalogModel'

export { lineKey, productKey, productToLine } from './CatalogModel'

const FRESH_MS = 60000
const NONE = { uid: '', products: null, loading: false, error: null }
const NO_ROWS = []
let S = NONE
let at = 0, ac = null
const subs = new Set()
const set = patch => { S = { ...S, ...patch }; subs.forEach(f => f()) }
const subscribe = f => { subs.add(f); return () => subs.delete(f) }

async function load(uid) {
  if (S.uid !== uid) { if (ac) ac.abort(); S = { ...NONE, uid } } else if (S.loading) return
  const my = ac = new AbortController()
  set({ loading: true, error: null })
  try {
    const [rows, noi] = await Promise.all([
      request('GET', '/products', { signal: my.signal }),
      // chưa đọc được mức thương hiệu thì hiện phần máy chủ đã cắt, như Bóc tách
      request('GET', '/dezon-share/mine', { signal: my.signal }).then(dezonNoiOf, e => { if (isAbort(e)) throw e; return null }),
    ])
    if (my !== ac) return
    at = Date.now()
    set({ loading: false, products: cutRows((rows || []).filter(p => !p.spChung || spBocOk_(p)), placeCfg(noi, 'boc')) })
  } catch (e) {
    if (my !== ac) return
    if (isAbort(e)) set({ loading: false })
    else if (S.products) { set({ loading: false }); qsToast('Chưa tải lại được danh mục: ' + e.message) }
    else set({ loading: false, error: e })
  }
}

const mark = (k, on) => set({ products: (S.products || []).map(p => (catKey(p) === k ? { ...p, yeuThich: on } : p)) })
/* Bật / tắt yêu thích (lưu trên máy chủ, chung với trang Danh sách sản phẩm); lỗi thì trả lại như cũ */
export async function toggleFavorite(p) {
  const k = catKey(p), on = !p.yeuThich, uid = S.uid
  if (!k) return
  mark(k, on)
  try {
    const r = await request('POST', '/product-favorites', { body: { keys: [k], on } })
    if (r && r.ok === 0 && r.errors && r.errors.length) throw new QsApiError(r.errors[0].error)
    qsToast(on ? 'Đã thêm vào sản phẩm yêu thích' : 'Đã bỏ khỏi sản phẩm yêu thích')
  } catch (e) {
    if (S.uid !== uid) return
    mark(k, !on)
    if (!isAbort(e)) qsToast(e.message)
  }
}

/* {products, loading, error, retry}. loading = đang tải (kể cả tải lại khi đã có danh mục); error = Error của lần tải đầu,
   error.forbidden = tài khoản không được xem Danh sách sản phẩm. retry() = tải lại */
export function useSupplierProducts() {
  const { me, access, can } = useSession()
  const s = useSyncExternalStore(subscribe, () => S)
  const uid = me ? String(me.id) : ''
  const known = !!me && (access.ready || me.role === 'super')
  const ok = known && can('sanpham')
  useEffect(() => { if (uid && ok && (S.uid !== uid || !S.products || Date.now() - at > FRESH_MS)) load(uid) }, [uid, ok])
  const retry = useCallback(() => { if (uid && ok) load(uid) }, [uid, ok])
  const mine = s.uid === uid ? s : NONE
  const denied = useMemo(() => (known && !ok ? new QsApiError('Tài khoản chưa được cấp quyền xem Danh sách sản phẩm.', 403) : null), [known, ok])
  const error = denied || mine.error
  const rows = (!denied && mine.products) || NO_ROWS
  return { products: rows, loading: !error && (mine.loading || !mine.products), error, retry }
}
