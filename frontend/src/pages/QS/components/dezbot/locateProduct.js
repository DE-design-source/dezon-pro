import { getState, showTab, canTab, reloadProducts, setNode, setHmNode } from '../../state/store'
import { qsCan, qsItem } from '../../state/qsAccess'
import { lineVisible } from '../../lib/itemCols.js'
import { spBocOk_ } from '../../lib/catalogFilters.js'
import { placeCfg, cutRow } from '../../lib/dezonPlace.js'
import { qsToast } from '../common/dialogs'
import { spKey_ } from '../products/list/spModel'
import { spOpenNode_ } from '../products/list/spOpen'

/* Điều hướng khi người dùng bấm vào sản phẩm trong khung chat Dezbot, theo tab đang mở:
   - Bóc tách: di chuyển cột danh mục bên trái tới sản phẩm (không xem được ở đó thì mở Danh sách sản phẩm và báo lý do).
   - Danh sách sản phẩm và các tab khác: chuyển đúng hạng mục / trang / xổ biến thể trong Danh sách sản phẩm, cuộn & highlight.
   Công tác: ở Danh sách sản phẩm chỉ có bảng Phần thô (3.1); công tác hạng mục khác nằm ở cột danh mục Bóc tách.
   Trả true khi đã phát lệnh điều hướng, false khi không tìm thấy hoặc không có quyền xem. */
const norm = v => String(v == null ? '' : v).trim().toLowerCase()

export function findLiveProductCard(products, card) {
  if (!card) return null
  const ds = products || []
  const id = norm(card.recordId)
  if (id) {
    const p = ds.find(x => x && x.recordId != null && norm(x.recordId) === id)
    if (p) return p
  }
  const key = String(card.key || '').trim()
  if (key) {
    const p = ds.find(x => x && spKey_(x) === key)
    if (p) return p
  }
  const ma = norm(card.ma)
  if (ma) {
    const hits = ds.filter(x => x && norm(x.ma) === ma)
    if (hits.length === 1) return hits[0]
  }
  return null
}

function canOpenInBoc(live, st) {
  const nd = spOpenNode_(live)
  return !!(
    nd
    && qsCan('boc', 'view')
    && canTab('boc')
    && qsItem('boc', 'catalog')
    && spBocOk_(live)
    && lineVisible('boc', nd)
    && cutRow(live, placeCfg(st.dezonNoi, 'boc')) !== null
  )
}

export async function locateProduct(card) {
  if (!card || (!card.key && !card.recordId && !card.ma && !card.ctId)) return false
  if (card.loai === 'congTac' || card.ctId) {
    const nd = String(card.maHangMuc || '3.1')
    const isPt = nd === '3.1' || nd.startsWith('3.1.')
    const canSpCt = canTab('sanpham') && qsCan('sanpham', 'view')
    const stayInSp = getState().tab === 'sanpham' && isPt && canSpCt
    if (!stayInSp && canTab('boc') && qsCan('boc', 'view') && lineVisible('boc', nd)) {
      setNode(nd)
      setHmNode(nd, 'boc')
      showTab('boc', { openCatalog: true })
      return true
    }
    if (canSpCt) {
      setHmNode('3.1', 'sp')
      showTab('sanpham')
      return true
    }
    qsToast('Bạn không có quyền xem công tác này')
    return false
  }
  const st0 = getState()
  if (st0.boot !== 'ready') {
    qsToast('Danh mục sản phẩm đang tải, thử lại sau giây lát')
    return false
  }
  let live = findLiveProductCard(st0.products, card)
  if (!live && !st0.syncing) {
    await reloadProducts()
    live = findLiveProductCard(getState().products, card)
  }
  if (!live) {
    qsToast('Không tìm thấy sản phẩm trong danh mục hiện tại (có thể đã bị xoá hoặc bạn không có quyền xem)')
    return false
  }
  const st = getState()
  const key = spKey_(live)
  const nd = spOpenNode_(live)
  const seq = Date.now()

  if (st.tab === 'boc' && canOpenInBoc(live, st)) {
    showTab('boc', { locateSp: { key, node: nd, seq } })
    return true
  }

  const canSp = canTab('sanpham') && qsCan('sanpham', 'view')
  if (!canSp) {
    if (canOpenInBoc(live, st)) {
      showTab('boc', { locateSp: { key, node: nd, seq } })
      return true
    }
    qsToast('Bạn không có quyền xem Danh sách sản phẩm')
    return false
  }

  if (cutRow(live, placeCfg(st.dezonNoi, 'sanpham')) === null) {
    if (canOpenInBoc(live, st)) {
      showTab('boc', { locateSp: { key, node: nd, seq } })
      return true
    }
    qsToast('Sản phẩm này đang bị ẩn trong Danh sách sản phẩm theo cấu hình chia sẻ Dezon')
    return false
  }

  if (st.tab === 'boc') qsToast('Sản phẩm này không có trong cột danh mục Bóc tách nên mở ở Danh sách sản phẩm')
  showTab('sanpham', {
    locateSp: true,
    spId: live.recordId != null ? String(live.recordId) : '',
    spKey: key,
    spMa: live.ma || '',
    seq,
  })
  return true
}
