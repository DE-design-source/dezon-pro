/* Cột gửi cho nhà cung cấp: cột cơ bản (rfqModel.SEND_COLS) + cột thông số của danh mục sản phẩm (khoá "sp." + tên cột, máy chủ quyết định
   danh sách). Giá trị ở đây chỉ để xem trước; lúc gửi máy chủ tự đọc lại từ danh mục. Cột: {key, label, group ('' = cơ bản), field} */
import { storage } from '../../../../services/storageService'
import * as api from '../../api/qsApi'
import { getState, setState } from '../../state/store'
import { itemDeny_ } from '../products/list/spItems'
import { spColVal_ } from '../products/list/spModel'
import { SEND_COLS, SEND_COLS_DEF } from './rfqModel'

export const COLS_MAX = 40   // máy chủ: "Mỗi yêu cầu gửi tối đa 40 cột", không tính Sản phẩm và Số lượng
export const NAME = 'productName'
export const QTY = 'quantity'
export const BASE_COLS = SEND_COLS.map(([key, label, field]) => ({ key, label, group: '', field }))
export const isSpec = k => String(k).indexOf('sp.') === 0
const text = v => String(v == null ? '' : v).trim()

/* Phản hồi GET /quote-requests/columns -> danh mục cột: cơ bản trước, thông số theo thứ tự máy chủ. Cột bị bỏ quyền xem không có trong phản hồi */
export const catalogOf = list => {
  const ds = (list || []).filter(Boolean)
  return BASE_COLS.filter(b => ds.some(c => c.key === b.key)).concat(ds.filter(c => isSpec(c.key)))
}
/* Không tải được danh mục: cột cơ bản theo quyền mục nhỏ của Bóc tách ở client (loai, tang không có mục riêng) */
export const baseByRight = () => BASE_COLS.filter(c => !itemDeny_('boc', c.field))

/* Các cột nhà cung cấp thấy, đúng thứ tự: thông số đứng sau Thông số thiết kế; Sản phẩm và Số lượng luôn có. cols = các cột đã chọn */
export function headsOf(cols) {
  const base = cols.filter(c => !c.group), at = BASE_COLS.findIndex(c => c.key === 'dimensions')
  const truoc = base.filter(c => BASE_COLS.indexOf(c) <= at), dau = truoc.filter(c => c.key === 'image' || c.key === 'productCode')
  return [...dau, { key: NAME, label: 'Sản phẩm', field: 'ten' }, ...truoc.filter(c => dau.indexOf(c) < 0), ...cols.filter(c => c.group),
    ...base.filter(c => BASE_COLS.indexOf(c) > at), { key: QTY, label: 'Số lượng', field: 'soLuong' }]
}

/* Giá trị từng cột của từng dòng: Map(lineId -> {khoá: chữ}), ô trống không có khoá. Tìm sản phẩm như máy chủ (fillSpecs):
   có extra.spId thì đúng sản phẩm đó, không thấy thì trống; không có thì theo mã SP và chỉ lấy khi mọi SP cùng mã cho cùng giá trị */
export function valuesOf(lines, catalog, products) {
  const byId = new Map(), byMa = new Map(), out = new Map()
  ;(products || []).forEach(p => {
    if (text(p.recordId)) byId.set(String(p.recordId), p)
    const ma = text(p.ma).toLowerCase()
    if (ma) { if (byMa.has(ma)) byMa.get(ma).push(p); else byMa.set(ma, [p]) }
  })
  lines.forEach(l => {
    const id = text(l.extra && l.extra.spId), ds = id ? [byId.get(id)].filter(Boolean) : byMa.get(text(l.maSP).toLowerCase()) || []
    const o = {}
    catalog.forEach(c => {
      if (!c.group) { const v = text(l[c.field]); if (v) o[c.key] = v; return }
      if (!ds.length) return
      const col = c.key.slice(3), v = text(spColVal_(ds[0], col))
      if (v && ds.every(p => text(spColVal_(p, col)) === v)) o[c.key] = v
    })
    out.set(l.lineId, o)
  })
  return out
}
/* Ngành của cột theo mã hạng mục của dòng (lib/tree.js): dòng chưa gắn sản phẩm vẫn bày đủ cột của ngành đó */
const NODE_GROUP = [['3.2.2', 'Sơn nước'], ['3.2.4', 'Gạch ốp lát'], ['3.2.5', 'Thiết bị vệ sinh'], ['3.2.6.1', 'Thiết bị đèn'],
  ['3.2.6.2', 'Công tắc - ổ cắm'], ['3.2.6.3', 'Công tắc - ổ cắm'], ['3.2.7', 'Điện lạnh'], ['3.2.8.2', 'Cửa nội thất']]
export const groupsOf = lines => {
  const r = new Set(['Thông số chung'])
  lines.forEach(l => NODE_GROUP.forEach(([code, g]) => { if ((l.nhom + '.').indexOf(code + '.') === 0) r.add(g) }))
  return r
}
/* Số dòng có dữ liệu theo từng cột: {khoá: n} */
export function countOf(lines, values) {
  const n = {}
  lines.forEach(l => { Object.keys(values.get(l.lineId) || {}).forEach(k => { n[k] = (n[k] || 0) + 1 }) })
  return n
}

/* Cột đã chọn ở lần gửi trước: theo tài khoản (users.ui_prefs.rfqCols), dự phòng trên máy này */
const PREF = 'rfqCols'
const userOf = me => String((me || {}).username || '').toLowerCase()
const localKey = me => 'rfq-send-cols-' + userOf(me)
export function savedCols() {
  const me = getState().me, pref = me && me.uiPrefs && me.uiPrefs[PREF]
  const v = Array.isArray(pref) ? pref : storage.get(localKey(me))
  if (!Array.isArray(v)) return SEND_COLS_DEF
  const r = v.filter(k => isSpec(k) || BASE_COLS.some(c => c.key === k)).slice(0, COLS_MAX)
  return r.length || !v.length ? r : SEND_COLS_DEF
}
export async function saveCols(keys) {
  const me = getState().me
  storage.set(localKey(me), keys)
  try {
    const r = await api.setMyPref(PREF, keys), cur = getState().me
    if (cur && userOf(cur) === userOf(me)) setState({ me: { ...cur, uiPrefs: (r && r.uiPrefs) || { ...(cur.uiPrefs || {}), [PREF]: keys } } })
  } catch { /* chưa lưu được theo tài khoản: đã có bản trên máy này */ }
}
