/* Cột theo mục nhỏ của quyền (cấp 4): khoá mục = khoá cột (items trong backend access/catalog.json).
   allowedCols(tab, keys) -> các khoá cột được xem ở tab (stt, ten luôn hiện);
   colEditable(tab, key) -> được sửa cột này ở tab (ten, stt theo quyền tab, không có mục riêng);
   colDenied(tab, key) -> riêng cột này bị bỏ quyền xem / sửa (không có Xem / Sửa ở tab thì không tính: tab tự chặn như cũ);
   openQsTab() -> khoá tab QS đang mở (thành phần dùng chung không được truyền tab). */
import { qsCan, qsCat, qsCatItem, qsHasCats, qsItem, qsTabOf } from '../state/qsAccess'
import { getState } from '../state/store'

const ALWAYS = { stt: 1, ten: 1 }

export function allowedCols(tab, keys) {
  return (keys || []).filter(k => ALWAYS[k] || qsItem(tab, k))
}

export const openQsTab = () => qsTabOf(getState().tab)

export function colEditable(tab, key) {
  return ALWAYS[key] ? true : qsItem(tab, key, 'edit')
}

/* Theo hạng mục của dòng (nhom = line.nhom; tab boc / chiphi / export, con theo cha):
   lineVisible(tab, nhom) -> dòng xem được; visibleLines(tab, lines) -> bỏ dòng thuộc hạng mục bị ẩn;
   colOkAt(tab, key, nhom) -> ô cột key của dòng xem được; colEditableAt(tab, key, nhom) -> ô sửa được;
   anyColAt(tab, key, codes) -> cột còn xem được ở ít nhất 1 hạng mục trong codes (cột bị bỏ ở mọi hạng mục đang hiện thì ẩn cả cột).
   % lợi nhuận (lnPct) ở hạng mục bị bỏ xem Giá bán lẻ (giaNCC, bỏ riêng theo hạng mục) tính như bị bỏ xem và sửa: Giá bán = Giá bán lẻ x (1 + %LN) làm lộ
   giá bán lẻ (như catView / catLnLocked của takeoff/cat_scope.go). */
const lnKin = (tab, key, nhom) => key === 'lnPct' && qsItem(tab, 'giaNCC') && !qsCatItem(tab, nhom, 'giaNCC')
export const lineVisible = (tab, nhom) => !qsHasCats(tab) || qsCat(tab, nhom)
export function visibleLines(tab, lines) {
  const l = lines || []
  return qsHasCats(tab) ? l.filter(x => qsCat(tab, x && x.nhom)) : l
}
export function colOkAt(tab, key, nhom) {
  if (!qsHasCats(tab)) return true
  return ALWAYS[key] ? qsCat(tab, nhom) : qsCatItem(tab, nhom, key) && !lnKin(tab, key, nhom)
}
export function colEditableAt(tab, key, nhom) {
  if (!colEditable(tab, key)) return false
  if (!qsHasCats(tab)) return true
  return ALWAYS[key] ? qsCat(tab, nhom) : qsCatItem(tab, nhom, key, 'edit') && !lnKin(tab, key, nhom)
}
export function anyColAt(tab, key, codes) {
  if (!qsHasCats(tab) || ALWAYS[key] || !codes || !codes.length) return true
  for (const c of codes || []) if (qsCatItem(tab, c, key) && !lnKin(tab, key, c)) return true
  return false
}

export function colDenied(tab, key) {
  if (ALWAYS[key]) return false
  return (qsCan(tab) && !qsItem(tab, key)) || (qsCan(tab, 'edit') && !qsItem(tab, key, 'edit'))
}
