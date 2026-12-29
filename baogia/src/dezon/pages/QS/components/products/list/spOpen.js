/* Mở đúng sản phẩm từ link thẻ Lark / thông báo (ý định showTab('sanpham', {...}) của qsLink, NotificationBell).
   Hàm thuần, chỉ đọc danh mục đã nạp (danh mục máy chủ trả = sản phẩm còn trong công ty đang xem và được xem):
   spPickOpen_ chọn SP, spOpenPatch_ dựng trạng thái bảng để thấy dòng của SP đó. */
import { spNodeCodeOf_ } from '../../../lib/tree.js'
import { spVarKey_ } from '../../../lib/catalogFilters.js'
import { spKey_, spDataList_, spVarGroups2_, spFltAllow_, SP_FLT_EMPTY } from './spModel.js'

const maN = v => String(v == null ? '' : v).trim().toLowerCase()

/* it = {spId?, spMa?, text?}: spId = id sản phẩm (đúng 1 SP, kể cả biến thể cùng mã); spMa = mã SP (link cũ chỉ có mã);
   text = ô tìm cũ của thông báo (khớp đúng mã trước, không có thì tìm trong tên / mã / thương hiệu / NCC như ô tìm).
   Trả {kind: 'one', p} | {kind: 'many', list} | {kind: 'gone', list: SP khác cùng mã} | {kind: 'none', list: []} */
export function spPickOpen_(products, it) {
  const ds = products || [], x = it || {}
  const id = maN(x.spId)
  const ma = maN(x.spMa != null && x.spMa !== '' ? x.spMa : x.text)
  const cungMa = ma ? ds.filter(p => maN(p.ma) === ma) : []
  if (id) {
    const p = ds.find(q => q && q.recordId != null && maN(q.recordId) === id)
    return p ? { kind: 'one', p } : { kind: 'gone', list: cungMa }
  }
  let list = cungMa
  if (!list.length && !(x.spMa != null && x.spMa !== '') && ma) {
    list = ds.filter(p => ((p.ten || '') + ' ' + (p.ma || '') + ' ' + (p.thuongHieu || '') + ' ' + (p.ncc || '')).toLowerCase().indexOf(ma) >= 0)
  }
  if (list.length === 1) return { kind: 'one', p: list[0] }
  if (list.length > 1) return { kind: 'many', list }
  return { kind: 'none', list: [] }
}

/* Hạng mục để lọc bảng khi mở 1 SP: hạng mục của SP; SP chưa có hạng mục hoặc rơi vào Phần thô (3.1, bảng khác) -> tất cả */
export function spOpenNode_(p) {
  const c = spNodeCodeOf_(p) || ''
  return c === '3.1' || c.indexOf('3.1.') === 0 ? '' : c
}

/* Trạng thái bảng để thấy (các) dòng của list: hạng mục node, ô tìm q, về "Tất cả" (bỏ tab Chưa duyệt / Đã duyệt / Yêu thích / Trùng),
   trang 1, bỏ tick, xổ nhóm biến thể chứa SP (đang Gộp biến thể thì SP con nằm trong nhóm thu gọn).
   Bộ lọc cột (f) do nơi gọi đặt lại bằng SP_FLT_EMPTY(). btOpen: nhóm đang xổ hiện tại */
export function spOpenPatch_(list, node, q, btOpen) {
  const bt = { ...(btOpen || {}) }
  ;(list || []).forEach(p => { const k = spVarKey_(p); if (k) bt[k] = 1 })
  return { node: node || '', q: String(q || ''), view: 'all', page: 1, sel: {}, btOpen: bt }
}

/* Chữ gõ vào ô tìm để thấy SP p: mã (cột Mã SP bị bỏ quyền thì ô tìm không tìm theo mã -> dùng tên) */
export function spOpenQ_(p, anMa) {
  const ma = String((p && p.ma) || '').trim()
  return ma && !anMa ? ma : String((p && p.ten) || '').trim()
}

/* Kiểm tra sản phẩm có nằm trong hạng mục node (gồm hạng mục con) không */
const inNodeScope_ = (pNode, node) => !node || (!!pNode && (pNode === node || pNode.indexOf(node + '.') === 0))

/* Kiểm tra sản phẩm có thoả tab view hiện tại không */
const matchView_ = (p, view) => {
  if (!view || view === 'all') return true
  if (view === 'da') return !!p.daDuyet
  if (view === 'chua') return !p.daDuyet
  if (view === 'fav') return !!p.yeuThich
  return false
}

/* Tính trạng thái bảng cần áp để đưa sản phẩm p vào đúng vị trí hiển thị mà KHÔNG lọc mất danh sách xung quanh.
   curState = { node, q, view, f, sort, per, btOpen }
   opts = { gopBT, hideFlt, colsOf(node, hm), anTim }
   Trả { key, node, nodeChanged, q, view, f, page, btOpen } hoặc null nếu không tìm thấy p trong danh sách. */
export function spLocatePlan_(productsV, p, curState, opts = {}) {
  if (!p) return null
  const ds = productsV || []
  const st = curState || {}
  const targetKey = spKey_(p)
  if (!targetKey) return null
  const curNode = st.node || ''
  const pNode = spOpenNode_(p)
  const nextNode = (curNode === '3.1' || (curNode && !inNodeScope_(pNode, curNode))) ? pNode : curNode
  const nextQ = ''
  let nextView = matchView_(p, st.view) ? (st.view || 'all') : 'all'
  let nextF = st.f || SP_FLT_EMPTY()
  const gopBT = opts.gopBT !== false
  const hideFlt = !!opts.hideFlt
  const anTim = opts.anTim || {}
  const colsOf = typeof opts.colsOf === 'function' ? opts.colsOf : () => []
  const sort = st.sort || { k: '', dir: 'asc' }
  const run = (vw, flt) => spDataList_(
    ds,
    nextQ,
    spFltAllow_({ ...(flt || {}), node: nextNode }, hideFlt),
    vw,
    sort,
    colsOf(nextNode, (flt && flt.hangMuc) || ''),
    anTim,
  )
  let full = run(nextView, nextF)
  if (!full.some(x => spKey_(x) === targetKey)) {
    nextF = SP_FLT_EMPTY()
    full = run(nextView, nextF)
  }
  if (!full.some(x => spKey_(x) === targetKey) && nextView !== 'all') {
    nextView = 'all'
    full = run(nextView, nextF)
  }
  const groups = (nextView === 'trung' || !gopBT)
    ? full.map(x => ({ key: '', head: x, kids: [] }))
    : spVarGroups2_(full)
  const gIdx = groups.findIndex(g => spKey_(g.head) === targetKey || g.kids.some(x => spKey_(x) === targetKey))
  if (gIdx < 0) return null
  const per = Number(st.per) || 0
  const nextPage = per ? Math.floor(gIdx / per) + 1 : 1
  const g = groups[gIdx]
  let nextBtOpen = st.btOpen || {}
  if (spKey_(g.head) !== targetKey && g.key) nextBtOpen = { ...nextBtOpen, [g.key]: 1 }
  return {
    key: targetKey,
    node: nextNode,
    nodeChanged: nextNode !== curNode,
    q: nextQ,
    view: nextView,
    f: nextF,
    page: nextPage,
    btOpen: nextBtOpen,
  }
}

/* Cuộn mượt phần tử el vào giữa khung cuộn wrap, bù hệ số thu phóng zoom và trừ chiều cao đầu bảng dính (nếu có) */
export function scrollToElInWrap_(wrap, el, headSelector) {
  if (!wrap || !el) return
  const wr = wrap.getBoundingClientRect()
  const er = el.getBoundingClientRect()
  const zf = (wrap.offsetWidth ? wr.width / wrap.offsetWidth : 1) || 1
  const head = headSelector ? wrap.querySelector(headSelector) : null
  const headH = head ? head.offsetHeight : 0
  const visH = Math.max(0, wrap.clientHeight - headH)
  const top = wrap.scrollTop + (er.top - wr.top) / zf - headH - Math.max(0, (visH - el.offsetHeight) / 2)
  if (typeof wrap.scrollTo === 'function') wrap.scrollTo({ top: Math.max(0, top), behavior: 'smooth' })
  else wrap.scrollTop = Math.max(0, top)
}
