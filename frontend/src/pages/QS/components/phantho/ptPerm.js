/* Quyền mục nhỏ của bảng Phần thô (đề mục 3.1, tab Bóc tách): cột giá / lợi nhuận -> mục pt* trong danh mục quyền (access/catalog.json).
   ptColOk(k) được xem cột · ptColDenied(k) bị bỏ xem hoặc bỏ sửa · ptFieldDenied(f) theo trường của dòng (dg, up, dgnt, lnPct)
   ptColsOk() các cột PT_COLS được xem · ptMapOk(m) bỏ cột không được xem khỏi map cột (đếm, so khớp bộ cột). Cột đã lưu giữ nguyên. */
import { qsItem } from '../../state/qsAccess'
import { colDenied } from '../../lib/itemCols.js'
import { qsToast as toast } from '../common/dialogs'
import { PT_COLS } from './ptModel'

const ITEM = { dgnt: 'ptDgnt', ttnt: 'ptTtnt', lnvnd: 'ptLnvnd', margin: 'ptMargin', markup: 'ptMarkup', dg: 'ptDg', tt: 'ptTt' }
const FIELD = { dg: 'dg', up: 'dg', dgnt: 'dgnt', lnPct: 'margin' }

export const ptColOk = k => !ITEM[k] || qsItem('boc', ITEM[k])
export const ptColDenied = k => !!ITEM[k] && colDenied('boc', ITEM[k])
export const ptFieldDenied = f => !!FIELD[f] && ptColDenied(FIELD[f])
export const ptColsOk = () => PT_COLS.filter(c => ptColOk(c[0]))
export function ptMapOk(m) {
  const o = {}
  Object.keys(m || {}).forEach(k => { if (ptColOk(k)) o[k] = m[k] })
  return o
}
/* Trường bị bỏ quyền sửa: báo 1 dòng, trả true */
export function ptDenyField(f) {
  if (!ptFieldDenied(f)) return false
  toast('Bạn chưa được cấp quyền sửa cột này của bảng Phần thô')
  return true
}
