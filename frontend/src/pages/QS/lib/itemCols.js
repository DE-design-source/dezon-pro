/* Cột theo mục nhỏ của quyền (cấp 4): khoá mục = khoá cột (items trong backend access/catalog.json).
   allowedCols(tab, keys) -> các khoá cột được xem ở tab (stt, ten luôn hiện);
   colEditable(tab, key) -> được sửa cột này ở tab (ten, stt theo quyền tab, không có mục riêng);
   colDenied(tab, key) -> riêng cột này bị bỏ quyền xem / sửa (không có Xem / Sửa ở tab thì không tính: tab tự chặn như cũ);
   openQsTab() -> khoá tab QS đang mở (thành phần dùng chung không được truyền tab). */
import { qsCan, qsItem, qsTabOf } from '../state/qsAccess'
import { getState } from '../state/store'

const ALWAYS = { stt: 1, ten: 1 }

export function allowedCols(tab, keys) {
  return (keys || []).filter(k => ALWAYS[k] || qsItem(tab, k))
}

export const openQsTab = () => qsTabOf(getState().tab)

export function colEditable(tab, key) {
  return ALWAYS[key] ? true : qsItem(tab, key, 'edit')
}

export function colDenied(tab, key) {
  if (ALWAYS[key]) return false
  return (qsCan(tab) && !qsItem(tab, key)) || (qsCan(tab, 'edit') && !qsItem(tab, key, 'edit'))
}
