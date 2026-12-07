/* Mở đúng sản phẩm từ link thẻ Lark / thông báo (ý định showTab('sanpham', {...}) của qsLink, NotificationBell).
   Hàm thuần, chỉ đọc danh mục đã nạp (danh mục máy chủ trả = sản phẩm còn trong công ty đang xem và được xem):
   spPickOpen_ chọn SP, spOpenPatch_ dựng trạng thái bảng để thấy dòng của SP đó. */
import { spNodeCodeOf_ } from '../../../lib/tree.js'
import { spVarKey_ } from '../../../lib/catalogFilters.js'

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
