/* Cột "Hạng mục" (hmSp) + "Key Product Info" (kpi) của Bóc tách: đọc sống từ SP gốc trong danh mục (extra.spId, không có thì
   theo mã SP), nên dòng cũ cũng có. Key Product Info theo SON2_SPEC.KPI (file "sơn nước v2.xlsx"); SP ngành khác để trống. */
import { getState } from '../../../state/store.js'
import { COL_EXT } from '../../../lib/columns.js'
import { spSon2_ } from '../../../lib/catalogFilters.js'

let SRC = null
let BY_ID = null
let BY_MA = null
function spOf(l) {
  const ds = getState().products || []
  if (ds !== SRC) {
    SRC = ds; BY_ID = new Map(); BY_MA = new Map()
    ds.forEach(p => {
      if (p.recordId != null && p.recordId !== '') BY_ID.set(String(p.recordId), p)
      const ma = String(p.ma || '').trim()
      if (ma) BY_MA.set(ma, (BY_MA.get(ma) || []).concat(p))
    })
  }
  const id = l && l.extra && l.extra.spId
  return (id && BY_ID.get(String(id))) || null
}
/* Dòng cũ không có spId: các SP cùng mã (nhiều dung tích, màu); chỉ lấy khi không phải đoán biến thể */
function spTheoMa(l) {
  const p = spOf(l)
  return p ? [p] : BY_MA.get(String((l && l.maSP) || '').trim()) || []
}
const spec = () => (typeof window !== 'undefined' && window.SON2_SPEC) || null
const val = (p, SP, lb) => { const m = SP.METRIC[lb]; const v = m && p.raw ? p.raw[m[0]] : ''; return v == null ? '' : String(v).trim() }

export function hmSpText(l) {
  const ds = spTheoMa(l), p = ds[0]
  if (!p || ds.some(x => x.hangMuc !== p.hangMuc)) return ''
  const SP = spec()
  return String((SP && spSon2_(p) && SP.chuanHM(p.hangMuc)) || p.hangMuc || '')
}
export function kpiText(l) {
  const ds = spTheoMa(l), p = ds.length === 1 ? ds[0] : null; const SP = spec()
  if (!p || !SP || !SP.KPI || !spSon2_(p)) return ''
  const co = SP.labelsOf(p.hangMuc)
  const out = []
  SP.KPI.forEach(lb => {
    if (lb === '@HẠNG MỤC') { const h = SP.chuanHM(p.hangMuc) || p.hangMuc; if (h) out.push('Hạng mục: ' + h); return }
    if (co.indexOf(lb) < 0) return
    const v = val(p, SP, lb)
    if (v) out.push(SP.METRIC[lb][1] + ': ' + v)
  })
  return out.join('\n')
}
COL_EXT.hmSp = hmSpText
COL_EXT.kpi = kpiText

/* Dòng của SP Sơn nước: "Thông tin chính" (moTa) và "Thông số kỹ thuật" (kichThuoc) dẫn từ dữ liệu SP (file v2: "DẪN TỪ FILE NHẬP DATA"),
   luôn hiện bản mới nhất của SP và không sửa trên dòng. Dòng không gắn spId giữ chữ đã lưu, vẫn sửa được.
   null = không phải dòng / cột này */
export function son2Live(l, k) {
  if (k !== 'moTa' && k !== 'kichThuoc') return null
  const p = spOf(l)
  if (!p || !spSon2_(p)) return null
  if (k === 'moTa') return String(p.moTa || '')
  const SP = spec()
  return SP && SP.TSKT_BT ? tsktBT(p, SP) : String(p.kichThuoc || '')
}
/* Bóc tách chỉ hiện SON2_SPEC.TSKT_BT (đơn vị theo DV); thông tin SP, báo giá vẫn dùng p.kichThuoc đủ trường */
function tsktBT(p, SP) {
  const co = SP.labelsOf(p.hangMuc)
  const out = []
  SP.TSKT_BT.forEach(lb => {
    if (co.indexOf(lb) < 0) return
    const v = val(p, SP, lb)
    if (!v) return
    const u = SP.DV[lb] ? val(p, SP, SP.DV[lb]) : ''
    out.push(SP.METRIC[lb][1] + ': ' + v + (u ? ' ' + u : ''))
  })
  return out.join('\n')
}
COL_EXT.live = son2Live
