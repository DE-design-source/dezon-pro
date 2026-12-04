/* Quyền mục nhỏ của bảng Phần thô (đề mục 3.1, tab Bóc tách): cột giá / lợi nhuận -> mục pt* trong danh mục quyền (access/catalog.json).
   ptColOk(k) được xem cột · ptColDenied(k) bị bỏ xem hoặc bỏ sửa · ptFieldDenied(f) theo trường của dòng (dg, up, dgnt, lnPct, giaNCC, ckNT, mkPct, ckKH)
   ptColsOk() các cột PT_COLS được xem · ptMapOk(m) bỏ cột không được xem khỏi map cột (đếm, so khớp bộ cột). Cột đã lưu giữ nguyên. */
import { qsItem } from '../../state/qsAccess'
import { colDenied } from '../../lib/itemCols.js'
import { qsToast as toast } from '../common/dialogs'
import { PT_COLS } from './ptModel'

/* Cột giá cost / CK nhà thầu / %LN mục tiêu lộ giá nhà thầu: theo Đơn giá (nhà thầu) (máy chủ cắt cùng nhóm "pt"); thành tiền giá cost
   cần cả Thành tiền (nhà thầu); %LN mục tiêu cần cả Lợi nhuận/giá vốn. Thành tiền (nhà thầu), Markup, Margin, Lợi nhuận suy ra giá vốn nên
   cần cả Đơn giá (nhà thầu). CK khách, đơn giá sau CK theo Đơn giá. Nhiều mục = cần đủ. */
const ITEM = { giaNCC: 'ptDgnt', ttCost: ['ptDgnt', 'ptTtnt'], ckNT: 'ptDgnt', dgnt: 'ptDgnt', ttnt: ['ptTtnt', 'ptDgnt'],
  mkPct: ['ptDgnt', 'ptMarkup'], ckKH: 'ptDg', dgCK: 'ptDg', lnvnd: ['ptLnvnd', 'ptDgnt'], margin: ['ptMargin', 'ptDgnt'],
  markup: ['ptMarkup', 'ptDgnt'], dg: 'ptDg', tt: 'ptTt' }
// trường của dòng -> các cột phải sửa được (sửa giá cost / CK nhà thầu / Giá đại lý / %LN mục tiêu làm đổi cả Đơn giá)
const FIELD = { dg: ['dg'], up: ['dg'], dgnt: ['dgnt', 'dg'], lnPct: ['margin'], giaNCC: ['giaNCC', 'dg'], ckNT: ['ckNT', 'dg'],
  mkPct: ['mkPct', 'dg'], ckKH: ['ckKH'] }
const items = k => [].concat(ITEM[k] || [])

export const ptColOk = k => items(k).every(i => qsItem('boc', i))
export const ptColDenied = k => items(k).some(i => colDenied('boc', i))
export const ptFieldDenied = f => (FIELD[f] || []).some(ptColDenied)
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
