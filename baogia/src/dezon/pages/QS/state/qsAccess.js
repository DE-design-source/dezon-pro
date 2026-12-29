/* Phân quyền 3 cấp (N21) cho trang QS: can('qs', tab, thao tác) của services/accessService.js, quy đổi tab của trang QS.
   - Trang phụ dùng chung quyền tab: Danh sách dự án / Đơn vị thiết kế -> Dự án, Nhà cung cấp -> Danh sách sản phẩm (như canTab cũ).
   - Không nạp được /access/me (máy chủ cũ, lỗi mạng): xem / xuất theo quyền cũ canTab, thao tác ghi (thêm / sửa / xoá / duyệt)
     coi như chưa có (nút ẩn / khoá); máy chủ vẫn là nơi quyết định.
   - Duyệt sản phẩm (M14.6) và duyệt sửa dự án không thuộc ma trận này.
   useQsCan() -> (tab, action = 'view') => bool (vẽ lại khi quyền đổi); qsCan(tab, action) dùng ngoài React;
   denyQs(tab, action) báo "chưa được cấp quyền" (gộp các lần báo trùng) và trả true khi bị chặn.
   - Dự án đang mở là dự án của Dezon được chia sẻ (store isSharedRO): mọi thao tác ghi trên dữ liệu dự án (Bóc tách, Chi phí,
     Xuất báo giá, Mua hàng, Dự án) tính như không có quyền, kể cả mục nhỏ / hạng mục; riêng Thêm ở tab Dự án (tạo dự án mới) giữ nguyên. */
import { useEffect, useMemo } from 'react'
import { can as accCan, canCat as accCanCat, canCatItem as accCanCatItem, canItem as accCanItem, getAccess, hasCats as accHasCats, loadAccessCatalog, useAccess } from '../../../services/accessService'
import { canTab, getState, isSharedProj, isSharedRO, PERM_TABS, sharedPart, SHARE_RO_MSG, toast, useQsStore } from './store'

// Quyền cũ (chưa nạp được quyền thực): trang phụ dùng chung quyền tab như tabAlias của store
const TAB_OF = { dsduan: 'duan', dsntk: 'duan', dsncc: 'sanpham', guibaogia: 'boc' }
export const qsTabOf = tab => TAB_OF[tab] || tab
const EXTRA_LABEL = { dsduan: 'Danh sách dự án', dsncc: 'Nhà cung cấp', dsntk: 'Đơn vị thiết kế', guibaogia: 'Yêu cầu báo giá' }
/* Dùng chung quyền cũ với tab của dự án nhưng không thuộc dự án đang mở: không khoá theo dự án Dezon chỉ xem, báo thiếu quyền đúng tên tab */
const NOT_PROJ = { guibaogia: 1 }

const ACTION_LABEL = { view: 'Xem', create: 'Thêm', edit: 'Sửa', delete: 'Xoá', approve: 'Duyệt', export: 'Xuất' }
const tabLabel = t => { const x = PERM_TABS.find(p => p[0] === t); return x ? x[1] : (EXTRA_LABEL[t] || t) }

const RO_TABS = { boc: 1, chiphi: 1, export: 1, muahang: 1, duan: 1 }
const RO_ACTS = { create: 1, edit: 1, delete: 1, approve: 1 }
/* Chưa nạp được quyền thực: chỉ xem / xuất theo canTab, thao tác ghi coi như chưa có */
const offlineCan = (tab, action) => !RO_ACTS[action] && !!canTab(qsTabOf(tab))
/* Thao tác ghi bị chặn vì dự án đang mở là dự án Dezon chỉ xem */
export function sharedDeny(tab, action) {
  const t = qsTabOf(tab)
  if (NOT_PROJ[tab] || !RO_ACTS[action] || !RO_TABS[t] || (t === 'duan' && action === 'create')) return false
  return isSharedRO()
}

export function qsCan(tab, action = 'view') {
  return !sharedDeny(tab, action) && qsCanOwn(tab, action)
}
/* Quyền theo bảng quyền, không xét dự án đang mở (sửa / xoá một dự án KHÁC dự án đang mở: qsGuard tự kiểm dự án đó) */
export function qsCanOwn(tab, action = 'view') {
  const a = getAccess()
  if (!a.ready && a.error) return offlineCan(tab, action)
  return !!accCan('qs', tab, action)
}

/* Dự án đang mở là dự án được chia sẻ (Dezon, dự án chung) không kèm giá bán / giá vốn: các cột và số liệu giá đó ẩn hẳn ở các tab của
   dự án như khi bị bỏ quyền (máy chủ đã đặt 0 + "_an"), không để cột trống hay tổng 0 đ */
const VON_ITEMS = ['giaNCC', 'chietKhau', 'giaDaiLy', 'lnPct', 'markup', 'margin', 'lnVnd', 'kpiVon', 'kpiLoiNhuan', 'kpiBien', 'overview', 'bienMucTieu',
  'compare', 'lnQuick', 'priceSync', 'noibo', 'ptDgnt', 'ptTtnt', 'ptLnvnd', 'ptMargin', 'ptMarkup']
const GIA_ITEMS = ['donGia', 'ckKhach', 'donGiaCK', 'thanhTien', 'lnPct', 'markup', 'margin', 'lnVnd', 'kpiBan', 'kpiCk', 'kpiChuaVat', 'kpiVat', 'kpiTong',
  'kpiLoiNhuan', 'kpiBien', 'statBan', 'statVat', 'statTong', 'ptDg', 'ptTt']
function sharedItemOff(tab, item) {
  const cur = getState().cur
  if (NOT_PROJ[tab] || !isSharedProj(cur) || !RO_TABS[qsTabOf(tab)]) return false
  return (!sharedPart(cur, 'von') && VON_ITEMS.indexOf(item) >= 0) || (!sharedPart(cur, 'gia') && GIA_ITEMS.indexOf(item) >= 0)
}
/* Dấu vết phần được chia sẻ của dự án đang mở: đổi thì tính lại quyền mục nhỏ */
const shareSig_ = s => (isSharedProj(s.cur) ? 'x' + (sharedPart(s.cur, 'gia') ? 'g' : '') + (sharedPart(s.cur, 'von') ? 'v' : '') : '')

/* Mục nhỏ của tab QS (cột, số liệu, khối; khoá = items trong backend access/catalog.json). useQsItem() -> (tab, item, action) => bool, vẽ lại khi quyền đổi */
export function qsItem(tab, item, action = 'view') {
  if (sharedDeny(tab, action) || sharedItemOff(tab, item)) return false
  const a = getAccess()
  if (!a.ready && a.error) return offlineCan(tab, action)
  return !!accCanItem('qs', tab, item, action)
}
export function useQsItem() {
  const a = useAccess()
  const ro = useQsStore(shareSig_)
  // hàm mới mỗi khi quyền (hoặc dự án Dezon chỉ xem) đổi, không đổi thì giữ nguyên: dùng làm deps của useMemo / useEffect được
  return useMemo(() => (tab, item, action = 'view') => qsItem(tab, item, action), [a.grants, a.ready, a.error, ro])   // eslint-disable-line react-hooks/exhaustive-deps
}

/* Quyền theo hạng mục (tab boc / chiphi / export; code = line.nhom, con theo cha): qsCat = xem được dòng; qsCatItem = cột item được
   action ở dòng đó; qsHasCats = tab có đặt giới hạn theo hạng mục không. useQsCat() vẽ lại khi quyền đổi. */
export function qsCat(tab, code) {
  const a = getAccess()
  if (!a.ready && a.error) return !!canTab(qsTabOf(tab))
  return !!accCanCat('qs', tab, code)
}
export function qsCatItem(tab, code, item, action = 'view') {
  if (sharedDeny(tab, action) || sharedItemOff(tab, item)) return false
  const a = getAccess()
  if (!a.ready && a.error) return offlineCan(tab, action)
  return !!accCanCatItem('qs', tab, code, item, action)
}
export function qsHasCats(tab) {
  const a = getAccess()
  return !!a.ready && accHasCats('qs', tab)
}
export function useQsCat() {
  const a = useAccess()
  const ro = useQsStore(shareSig_)
  return useMemo(() => ({ cat: qsCat, catItem: qsCatItem, has: qsHasCats, sig: a.grants, ro }), [a.grants, a.ready, a.error, ro])   // eslint-disable-line react-hooks/exhaustive-deps
}

/* Thao tác tab hỗ trợ (danh mục máy chủ, nạp 1 lần); chưa nạp xong = null */
let support = null
function loadSupport() {
  if (support) return
  loadAccessCatalog().then(c => {
    const m = ((c && c.modules) || []).find(x => x.key === 'qs')
    const out = {}
    if (m) (m.tabs || []).forEach(t => { out[t.key] = t.actions || [] })
    support = out
  }, () => { /* thử lại lần sau */ })
}
const supports = (tab, action) => !!(support && support[tab] && support[tab].indexOf(action) >= 0)

/* Thao tác trên dòng bóc tách (thêm / sửa / xoá / đổi chỗ) tính theo tab đang mở khi tab đó có thao tác này,
   ngược lại theo tab fallback (mặc định Bóc tách: vd thêm SP vào dự án từ Danh sách sản phẩm).
   Danh mục chưa nạp xong: tab đang mở có quyền thao tác này thì tính theo tab đó (không tự rơi về Bóc tách). */
const LINE_TABS = { boc: 1, chiphi: 1, export: 1, muahang: 1, duan: 1 }
export function lineTab(action, fallback = 'boc') {
  loadSupport()
  const t = qsTabOf(getState().tab)
  if (!LINE_TABS[t]) return fallback
  if (!support) return qsCan(t, action) ? t : fallback
  return supports(t, action) ? t : fallback
}

let lastMsg = ''
let lastAt = 0
export function denyQs(tab, action) {
  if (qsCan(tab, action)) return false
  const t = NOT_PROJ[tab] ? tab : qsTabOf(tab)
  const msg = sharedDeny(tab, action) && qsCanOwn(tab, action) ? SHARE_RO_MSG : 'Bạn chưa được cấp quyền ' + (ACTION_LABEL[action] || action) + ' ở QS > ' + tabLabel(t)
  const now = Date.now()
  if (msg !== lastMsg || now - lastAt > 2000) toast(msg)
  lastMsg = msg
  lastAt = now
  return true
}

export function useQsCan() {
  const acc = useAccess()   // vẽ lại khi quyền / phiên đổi
  useQsStore(shareSig_)   // vẽ lại khi mở / rời dự án Dezon chỉ xem
  useEffect(() => { if (acc.ready) loadSupport() }, [acc.ready])
  return qsCan
}
