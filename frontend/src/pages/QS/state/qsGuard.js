/* Ghi dữ liệu QS có kiểm quyền N21 (state/qsAccess.js) trước khi gọi store: bị chặn thì không vẽ lạc quan, không gọi máy chủ.
   - Dòng bóc tách: thêm = create, sửa / đổi chỗ = edit, xoá = delete, theo tab đang mở (lineTab: tab không có thao tác đó -> Bóc tách).
     Bị chặn: báo 1 dòng, trả giá trị "không làm gì" như store (null / 0 / []).
   - Dự án / bản nháp: tạo / nhân bản / xoá theo tab Dự án; sửa thông tin (VAT, tầng, hạng mục tự tạo, tiến độ...) theo tab đang mở
     như dòng, tab không có Sửa -> Dự án. Bị chặn thì ném lỗi tiếng Việt (nơi gọi đã bắt lỗi và báo như lỗi máy chủ).
   - Sửa dòng còn kiểm từng cột (mục nhỏ của quyền, lib/itemCols.js): đổi giá trị của trường mà cột bị bỏ quyền sửa ở tab đó
     -> không ghi, báo tên cột; trường bị bỏ mà giá trị không đổi thì bỏ khỏi gói gửi (không ghi đè số máy chủ đang che). */
import * as S from './store'
import { denyQs, lineTab, qsCan } from './qsAccess'
import { colDenied } from '../lib/itemCols.js'
import { COLS, NUM_COL, TXT_COL } from '../lib/columns.js'

const lineDeny = action => denyQs(lineTab(action), action)

/* Trường của dòng -> các cột sửa được trường đó (giá bán còn sửa qua markup / margin / lợi nhuận; bảng Dự án chỉ có cột Giá bán) */
const FIELD_COL = { moTa: 'moTa' }
;[TXT_COL, NUM_COL].forEach(m => Object.keys(m).forEach(c => { FIELD_COL[m[c]] = c }))
const BAN_COLS = ['donGia', 'markup', 'margin', 'lnVnd']
function colsOfField(tab, f) {
  if (f === 'donGiaBan') return tab === 'duan' ? ['donGia'] : BAN_COLS
  if (f === 'giamGiaNcc') return tab === 'muahang' ? ['giamGiaNcc'] : []
  return FIELD_COL[f] ? [FIELD_COL[f]] : []
}
const colLabel = k => (COLS.filter(c => c[0] === k)[0] || [k, k === 'giamGiaNcc' ? 'Giảm giá NCC' : k])[1]
/* Các trường trong fields (đối tượng hoặc mảng tên) mà cột bị bỏ quyền sửa ở tab đang mở */
export function lineFieldsDenied(fields, tab = lineTab('edit')) {
  return (Array.isArray(fields) ? fields : Object.keys(fields || {})).filter(f => {
    const cs = colsOfField(tab, f)
    return cs.length > 0 && cs.every(c => colDenied(tab, c))
  })
}
let colMsgAt = 0
/* Báo các cột không được sửa (gộp các lần báo liền nhau); trả true khi có cột bị chặn */
export function denyLineFields(fields, viec) {
  const ds = lineFieldsDenied(fields)
  if (!ds.length) return false
  const now = Date.now()
  if (now - colMsgAt > 2000) {
    const ten = ds.map(f => colLabel(colsOfField(lineTab('edit'), f)[0])).join(', ')
    S.toast((viec ? viec + ': b' : 'B') + 'ạn chưa được cấp quyền Sửa cột ' + ten)
  }
  colMsgAt = now
  return true
}
const sameVal = (a, b) => (typeof a === 'number' || typeof b === 'number' ? (Number(a) || 0) === (Number(b) || 0) : String(a == null ? '' : a) === String(b == null ? '' : b))
function lineFields(id, fields) {
  const ds = lineFieldsDenied(fields)
  if (!ds.length) return fields
  const l = S.lineOf_(id) || {}
  const doi = ds.filter(f => !sameVal(l[f], fields[f]))
  if (doi.length) { denyLineFields(doi); return null }
  const out = { ...fields }
  ds.forEach(f => { delete out[f] })
  return Object.keys(out).length ? out : null
}

export const addLine = (prod, soLuong, temp) => (lineDeny('create') ? Promise.resolve(null) : S.addLine(prod, soLuong, temp))
export const addBlankLine = opts => (lineDeny('create') ? Promise.resolve(null) : S.addBlankLine(opts))
export function updateLine(id, fields) {
  if (lineDeny('edit')) return Promise.resolve(null)
  const f = lineFields(id, fields)
  return f ? S.updateLine(id, f) : Promise.resolve(null)
}
export const deleteLines = (ids, opts) => (lineDeny('delete') ? Promise.resolve(0) : S.deleteLines(ids, opts))
export const moveLine = (dragId, floor, targetId, before) => (lineDeny('edit') ? Promise.resolve([]) : S.moveLine(dragId, floor, targetId, before))
export const reorderLines = arr => (lineDeny('edit') ? Promise.resolve([]) : S.reorderLines(arr))
/* Hoàn tác / làm lại thêm-xoá dòng: cần cả quyền thêm và xoá */
export function histRunAddDel(e, dir) {
  if (lineDeny('create') || lineDeny('delete')) return Promise.resolve(e)
  return S.histRunAddDel(e, dir)
}

const ACT_VN = { create: 'Thêm', edit: 'Sửa', delete: 'Xoá' }
const TAB_VN = { duan: 'Dự án', boc: 'Bóc tách', chiphi: 'Chi phí', export: 'Xuất báo giá', muahang: 'Mua hàng' }
function projGate(action) {
  const t = action === 'edit' ? lineTab('edit', 'duan') : 'duan'
  if (qsCan(t, action)) return null
  return Promise.reject(new Error('Bạn chưa được cấp quyền ' + ACT_VN[action] + ' ở QS > ' + (TAB_VN[t] || t)))
}
export const createProject = d => projGate('create') || S.createProject(d)
export const updateProject = (maDA, fields) => projGate('edit') || S.updateProject(maDA, fields)
export const deleteProject = maDA => projGate('delete') || S.deleteProject(maDA)
export const duplicateProject = (maDA, opts) => projGate('create') || S.duplicateProject(maDA, opts)
