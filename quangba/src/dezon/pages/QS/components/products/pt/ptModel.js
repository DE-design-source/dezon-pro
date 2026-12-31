/* Danh sách SP ở chế độ "3.1 Phần thô" - phần không vẽ (port PUB/sanpham.js:1144-1471, 769-781).
   Bảng liệt kê THƯ VIỆN CÔNG TÁC thay cho sản phẩm; nguồn dữ liệu = PT_TEMPLATE (ptTpl_), cột / lọc / tải Excel riêng. */
import { ptLoaiGop_, ctOf_, ctAn_, ctKhoa_, ptVal_, ptLibDg_, ptOvrDaSua_, ptDaCo_, ptCanEditF_, ptDgCK_, ptMkPct_, ptMoTaTu_, ptMoTaHien_ } from '../../../lib/phantho.js'
import { spNorm_, ptN, ptR2 } from '../../../lib/format.js'
import { lsJson_, ptInfo_ } from './ptCore'
import { ptHide, ptLock } from '../list/spItems'

/* Cột của bảng công tác: {k, label, cls, e: ô sửa {f trường, num, money, ct = chỉ công tác CSDL}} (spPTCols_, sanpham.js:1166-1198).
   Cùng cột, nhãn, thứ tự với bảng Phần thô của Bóc tách (phantho/ptModel PT_COLS), ở cấp thư viện (giá 1 đơn vị, không thành tiền);
   sau đó là các cột riêng của thư viện. Khoá cũ (nhom, kl, dgnt, dg, gc...) giữ nguyên để bộ cột đã lưu không hỏng. */
export const PT_COLS = [
  { k: 'stt', label: 'STT', cls: 'ct' },
  { k: 'thumb', label: 'Ảnh', cls: 'thumbcol' },
  { k: 'duyet', label: 'Trạng thái', cls: 'ct' },
  { k: 'maSP', label: 'Mã sản phẩm', cls: '', e: { f: 'maSP', ct: 1 } },
  { k: 'nhom', label: 'Dòng sản phẩm', cls: '', e: { f: 'hangMuc', ct: 1 } },
  { k: 'ten', label: 'Tên sản phẩm', cls: 'sp-name' },
  { k: 'moTa', label: 'Mô tả', cls: '' },
  { k: 'ncc', label: 'Nhà cung cấp / nhà thầu', cls: '', e: { f: 'ncc', ct: 1 } },
  { k: 'dvt', label: 'Đơn vị tính', cls: 'ct', e: { f: 'dvt' } },
  { k: 'kl', label: 'Khối lượng', cls: 'num', e: { f: 'kl', num: 1 } },
  { k: 'giaNCC', label: 'Giá cost nhà thầu', cls: 'num sp-price qsppt-von', e: { f: 'giaNCC', num: 1, money: 1, ct: 1 } },
  { k: 'ckNT', label: 'Chiết khấu của nhà thầu (%)', cls: 'num qsppt-von', e: { f: 'ckNT', num: 1, ct: 1 } },
  { k: 'dgnt', label: 'Giá đại lý (giá Dezon)', cls: 'num sp-price qsppt-von', e: { f: 'dgnt', num: 1, money: 1 } },
  { k: 'mkPct', label: 'Lợi nhuận/giá vốn mục tiêu (%)', cls: 'num', e: { f: 'mkPct', num: 1, ct: 1 } },
  { k: 'dg', label: 'Đơn giá (Dezon)', cls: 'num sp-price sp-hl', e: { f: 'dg', num: 1, money: 1 } },
  { k: 'ckKH', label: 'Chiết khấu cho khách hàng (%)', cls: 'num', e: { f: 'ckKH', num: 1, ct: 1 } },
  { k: 'dgCK', label: 'Đơn giá (sau chiết khấu)', cls: 'num sp-price sp-hl' },
  { k: 'markup', label: 'LN sau CK/giá vốn - Markup (%)', cls: 'num' },
  { k: 'margin', label: 'LN sau CK/giá bán - Margin (%)', cls: 'num' },
  { k: 'lnvnd', label: 'Lợi nhuận (VND)', cls: 'num' },
  { k: 'gc', label: 'Ghi chú', cls: '', e: { f: 'gc' } },
  { k: 'loai', label: 'Loại báo giá', cls: 'ct' },
  { k: 'soHM', label: 'Số hạng mục', cls: 'ct' },
  { k: 'dt', label: 'Diện tích mẫu', cls: 'num', e: { f: 'dt', num: 1 } },
  { k: 'hs', label: 'Hệ số', cls: 'num', e: { f: 'hs', num: 1 } },
  // M5.3: thứ tự trong thư viện (cùng loại báo giá), chỉ công tác CSDL sửa được
  { k: 'thuTu', label: 'Thứ tự', cls: 'num', e: { f: 'thuTu', num: 1, ct: 1 } },
  { k: 'phamVi', label: 'Phạm vi', cls: '' },
]
export const PT_SPDEFW = { stt: 52, thumb: 56, duyet: 120, maSP: 130, nhom: 170, ten: 300, moTa: 340, ncc: 170, dvt: 84, kl: 104,
  giaNCC: 136, ckNT: 136, dgnt: 150, mkPct: 150, dg: 140, ckKH: 136, dgCK: 146, markup: 156, margin: 156, lnvnd: 124, gc: 240,
  loai: 126, soHM: 96, dt: 112, hs: 80, thuTu: 84, phamVi: 260 }
export const ptColW_ = (w, k) => (w && w[k]) || PT_SPDEFW[k] || 124
const PT_ON0 = ['thumb', 'duyet', 'maSP', 'nhom', 'moTa', 'ncc', 'dvt', 'dgnt', 'dg', 'dgCK', 'loai']
export const PT_CO_BAN = ['thumb', 'maSP', 'dvt', 'dg', 'dgCK']

/* Quyền mục nhỏ (ptDgnt / ptDg của QS > Danh sách sản phẩm): cột phía giá vốn theo Giá đại lý, cột phía giá bán theo Đơn giá,
   lợi nhuận cần cả hai. Sửa giá vốn làm đổi Đơn giá (và ngược lại) nên khoá sửa xét cả hai phía. */
const PT_HIDE = { giaNCC: ['dgnt'], ckNT: ['dgnt'], dgnt: ['dgnt'], mkPct: ['dgnt'], dg: ['dg'], ckKH: ['dg'], dgCK: ['dg'],
  markup: ['dgnt', 'dg'], margin: ['dgnt', 'dg'], lnvnd: ['dgnt', 'dg'] }
const PT_LOCK = { giaNCC: ['dgnt', 'dg'], ckNT: ['dgnt', 'dg'], dgnt: ['dgnt', 'dg'], mkPct: ['dgnt', 'dg'], dg: ['dg'], ckKH: ['dg'] }
export const ptColHide_ = k => (PT_HIDE[k] || []).some(ptHide)
export const ptColLock_ = k => ptColHide_(k) || (PT_LOCK[k] || []).some(ptLock)
/* Quyền theo người tạo: máy chủ liệt kê đúng từng khoá bị ẩn trong "_an" của công tác CSDL. Ô k ẩn khi một khoá nó hiện / tính từ
   bị ẩn (PT_AN); khoá sửa khi sửa ô k làm đổi một khoá bị ẩn (PT_AN_LOCK: Giá cost / CK nhà thầu -> Giá đại lý -> Đơn giá, %LN <-> Đơn giá) */
const PT_AN_LN = ['dgnt', 'dg', 'ckKH']
const PT_AN = { giaNCC: ['giaNCC'], ckNT: ['ckNT'], dgnt: ['dgnt'], mkPct: ['mkPct'], dg: ['dg'], ckKH: ['ckKH'], dgCK: ['dg', 'ckKH'],
  markup: PT_AN_LN, margin: PT_AN_LN, lnvnd: PT_AN_LN }
const PT_AN_LOCK = { giaNCC: ['dgnt', 'dg'], ckNT: ['dgnt', 'dg'], dgnt: ['ckNT', 'dg'], mkPct: ['dg'], dg: ['mkPct'] }
const ctAnF_ = (r, fs) => { const c = ctOf_(r.a); return !!c && (fs || []).some(f => ctAn_(c, f)) }
export const ptRowHid_ = (r, k) => ctAnF_(r, PT_AN[k])
/* Khoá sửa cả khi khoá đó (hoặc khoá sửa ô làm đổi) bị máy chủ khoá theo người tạo ("_khoa"; có "_an" thì cả tên / đơn vị / mã) */
const ctKhoaF_ = (r, fs) => { const c = ctOf_(r.a); return !!c && (fs || []).some(f => ctKhoa_(c, f)) }
const ptRowLock_ = (r, k, f) => ctKhoaF_(r, PT_AN[k]) || ctKhoaF_(r, PT_AN_LOCK[k]) || ctKhoaF_(r, [f])

/* thứ tự + độ rộng + cột hiện của BẢNG CÔNG TÁC, lưu riêng ở qs_ptcolcfg (ptOrder2_, sanpham.js:769-781).
   v2 = bộ cột theo Bóc tách; bộ lưu trước đó: chưa từng kéo đổi chỗ thì theo thứ tự mới, đã đổi chỗ thì giữ và chèn cột mới
   sau cột đứng trước nó; cột mới mặc định mở thì bật, cột cũ giữ đúng lựa chọn. */
const PT_CFG_V = 2
const PT_OLD_ORDER = ['stt', 'thumb', 'duyet', 'ten', 'loai', 'nhom', 'dvt', 'kl', 'dt', 'hs', 'dgnt', 'dg', 'gc', 'thuTu']
function ptOrderUp_(saved) {
  const all = PT_COLS.map(c => c.k)
  const cu = saved.filter(k => PT_OLD_ORDER.indexOf(k) >= 0)
  PT_OLD_ORDER.forEach(k => { if (cu.indexOf(k) < 0) cu.push(k) })
  if (cu.join() === PT_OLD_ORDER.join()) return all
  const o = saved.filter(k => all.indexOf(k) >= 0)
  all.forEach((k, i) => {
    if (o.indexOf(k) >= 0) return
    let p = i - 1
    while (p >= 0 && o.indexOf(all[p]) < 0) p--
    o.splice(p >= 0 ? o.indexOf(all[p]) + 1 : 0, 0, k)
  })
  return o
}
export function ptCfgLoad_() {
  const all = PT_COLS.map(c => c.k)
  const j = lsJson_('qs_ptcolcfg', null)
  const cu = !!j && !(j.v >= PT_CFG_V)
  let order = (j && j.order) || null
  const w = (j && j.w) || {}
  let on = (j && j.on) || null
  if (!order) order = all.slice()
  else if (cu) order = ptOrderUp_(order)
  if (!on) { on = {}; PT_ON0.forEach(k => { on[k] = 1 }) }
  else if (cu) { on = { ...on }; PT_ON0.forEach(k => { if (PT_OLD_ORDER.indexOf(k) < 0) on[k] = 1 }) }
  return { order: ptOrderFix_(order), w, on }
}
export function ptOrderFix_(order) {
  const all = PT_COLS.map(c => c.k)
  const o = (order || []).slice(), co = {}
  o.forEach(k => { co[k] = 1 })
  all.forEach(k => { if (!co[k]) { if (k === 'stt') o.unshift(k); else o.push(k) } })
  return o.filter(k => all.indexOf(k) >= 0)
}
/* spSaveCols_ nhánh Phần thô: đang Edit thì lưu bộ cột thật (onBak) */
export function ptCfgSave_(cfg) {
  try { localStorage.setItem('qs_ptcolcfg', JSON.stringify({ v: PT_CFG_V, order: cfg.order, w: cfg.w || {}, on: (cfg.edit && cfg.onBak) || cfg.on || {} })) } catch (e) { /* bỏ qua */ }
}
export const ptColOn_ = (on, k) => (k === 'ten' || k === 'stt') ? true : !!(on && on[k])
export function ptColList_(order) { const by = {}; PT_COLS.forEach(c => { by[c.k] = c }); return order.map(k => by[k]).filter(Boolean) }
export function ptVisCols_(order, on) { return ptColList_(order).filter(c => ptColOn_(on, c.k)) }
/* COLSET.sp khi đang ở Phần thô (app.js:1658-1664): keys = cột trừ stt/ten, mặc định = bộ cột mở sẵn */
export function ptColset_(colList) {
  const keys = () => colList.map(c => c.k).filter(k => k !== 'stt' && k !== 'ten')
  const macdinh = () => keys().filter(k => PT_ON0.indexOf(k) >= 0)
  return { ten: 'Danh sách SP', pref: 'spCols', luon: 'ten', keys, macdinh }
}

/* Giá 1 đơn vị của công tác theo công thức Bóc tách (lib/phantho.js): Đơn giá sau CK = Đơn giá × (1 − CK khách);
   %LN/giá vốn chưa lưu thì suy từ Đơn giá và Giá đại lý; lợi nhuận = Đơn giá sau CK − Giá đại lý. Chỉ dòng kiểu 'item' có giá vốn. */
const CT_GIA_K = ['giaNCC', 'ckNT', 'dgnt', 'mkPct', 'dg', 'ckKH']
export function ptGia_(r, ovr) {
  const sec = r.sec, a = r.a, item = sec.mode === 'item'
  const g = f => ptVal_(sec, a, f, ovr)
  const it = { giaNCC: g('giaNCC'), ckNT: g('ckNT'), dgnt: g('dgnt'), mkPct: g('mkPct'), dg: ptLibDg_(sec, a, ovr), ckKH: g('ckKH') }
  // giá ẩn theo người tạo: trống theo từng khoá máy chủ ẩn (không tính lợi nhuận / %LN / đơn giá sau CK từ số 0)
  const c = ctOf_(a), an = k => ctAn_(c, k)
  CT_GIA_K.forEach(k => { if (an(k)) it[k] = '' })
  if (!item) return { item, ...it, mk: null, dgCK: null, ln: null, markup: null, margin: null }
  const nt = ptN(it.dgnt), dgCK = (ptN(it.dg) && !an('ckKH')) ? ptDgCK_(it) : null
  const coMk = !an('mkPct') && ((it.mkPct != null && it.mkPct !== '') || (!!nt && !an('dg')))
  const ln = (nt && dgCK) ? dgCK - nt : null
  return { item, ...it, mk: coMk ? ptMkPct_(it) : null, dgCK, ln,
    markup: ln != null ? ln / nt * 100 : null, margin: ln != null ? ln / dgCK * 100 : null }
}
/* Phần trăm hiện trên bảng: dấu phẩy, 1 chữ số lẻ (29,8%) */
export const ptPctVn_ = x => (Math.round((Number(x) || 0) * 10) / 10).toLocaleString('vi-VN') + '%'
/* Cột Mô tả = các việc trong Thông số kỹ thuật (bỏ dòng "## ..."), đánh số 1. 2. như Bóc tách */
export const ptMoTa_ = ts => ptMoTaHien_(ptMoTaTu_(ts))

/* Mỗi dòng = 1 công tác của thư viện (spPTAll_, sanpham.js:1342-1355) */
export function spPTAll_(tpl, ovr) {
  const out = []
  tpl.forEach((sec, si) => {
    if (sec.an) return                       // bản dựng sẵn đã được thay bằng dữ liệu CSDL
    ;(sec.items || []).forEach((a, ii) => {
      const c = ctOf_(a), anDg = ctAn_(c, 'dg'), anNt = ctAn_(c, 'dgnt')   // giá ẩn theo người tạo: trống
      out.push({ si, ii, sec, a, loai: sec.loai || 'kt_chitiet', r: sec.r || '', mode: sec.mode,
        nhom: String(sec.t).split('\n')[0], ten: String(a[0]),
        dvt: ptVal_(sec, a, 'dvt', ovr), dg: anDg ? '' : ptLibDg_(sec, a, ovr), dgnt: anNt ? '' : ptVal_(sec, a, 'dgnt', ovr),
        kl: ptVal_(sec, a, 'kl', ovr), dt: ptVal_(sec, a, 'dt', ovr), hs: ptVal_(sec, a, 'hs', ovr), gc: ptVal_(sec, a, 'gc', ovr),
        maSP: String(ptVal_(sec, a, 'maSP', ovr) || ''), ncc: String(ptVal_(sec, a, 'ncc', ovr) || ''),
        daSua: ptOvrDaSua_(ovr, sec, a) })
    })
  })
  return out
}
/* Lọc theo khung nhìn, bộ lọc công tác, ô tìm (spPTList_, sanpham.js:1356-1375) */
export function spPTList_(all, q, f, view, phanTho) {
  f = f || {}
  q = spNorm_(q || ''); view = view || 'all'
  const mn = Number(f.min) || 0, mx = Number(f.max) || 0
  return all.filter(r => {
    if (view === '__chua') { const c1 = ctOf_(r.a); if (!c1 || c1.daDuyet) return false }
    else if (view === '__da') { const c2 = ctOf_(r.a); if (!c2 || !c2.daDuyet) return false }
    else if (view === '__fav') { const c3 = ctOf_(r.a); if (!c3 || !c3.yeuThich) return false }
    if (f.ptLoai && ptLoaiGop_(r.loai) !== ptLoaiGop_(f.ptLoai)) return false
    if (f.ptNhom && r.nhom !== f.ptNhom) return false
    if (f.ptDvt && r.dvt !== f.ptDvt) return false
    if (f.ptSua === '1' && !r.daSua) return false
    if (f.ptDa === '1' && !ptDaCo_(r.sec, r.a, phanTho)) return false
    if (f.ptDa === '0' && ptDaCo_(r.sec, r.a, phanTho)) return false
    if (mn && r.dg < mn) return false
    if (mx && r.dg > mx) return false
    if (q && spNorm_(r.ten + ' ' + r.nhom + ' ' + r.gc + ' ' + r.dvt + ' ' + (r.maSP || '') + ' ' + (r.ncc || '')).indexOf(q) < 0) return false
    return true
  })
}
export const ptSelKey_ = r => 'pt|' + r.si + '|' + r.ii
/* Sắp xếp theo 1 cột (bấm đầu cột / menu cột như bảng sản phẩm): số so số, chữ so theo tiếng Việt; cột không có giá trị để so thì giữ thứ tự */
export const PT_KHONG_SORT = { stt: 1, thumb: 1, moTa: 1 }
const PT_SORT_SO = { kl: 1, giaNCC: 1, ckNT: 1, dgnt: 1, mkPct: 1, dg: 1, ckKH: 1, dgCK: 1, markup: 1, margin: 1, lnvnd: 1, dt: 1, hs: 1, thuTu: 1 }
function ptSortVal_(r, k, ovr) {
  const c = ctOf_(r.a)
  switch (k) {
    case 'ten': case 'nhom': case 'dvt': case 'gc': case 'maSP': case 'ncc': case 'loai': case 'kl': case 'dt': case 'hs': case 'dgnt': case 'dg': return r[k]
    case 'duyet': return c ? (c.daDuyet ? 2 : 1) : 0
    case 'soHM': return String(r.r || '')
    case 'thuTu': return c ? (Number(c.thuTu) || 0) : 0
    case 'phamVi': return c ? String(c.phamVi || '') : ''
    case 'giaNCC': case 'ckNT': case 'ckKH': return ctAn_(c, k) ? '' : ptVal_(r.sec, r.a, k, ovr)
    case 'mkPct': case 'dgCK': case 'markup': case 'margin': { const g = ptGia_(r, ovr); return g[k === 'mkPct' ? 'mk' : k] }
    case 'lnvnd': return ptGia_(r, ovr).ln
    default: return ''
  }
}
export function ptSort_(rows, sort, ovr) {
  const k = sort && sort.k
  if (!k || PT_KHONG_SORT[k]) return rows
  const dir = sort.dir === 'desc' ? -1 : 1, so = !!PT_SORT_SO[k]
  return rows.map(r => ({ r, v: ptSortVal_(r, k, ovr) })).sort((x, y) => {
    if (so) return ((ptN(x.v) || 0) - (ptN(y.v) || 0)) * dir
    return String(x.v == null ? '' : x.v).localeCompare(String(y.v == null ? '' : y.v), 'vi', { numeric: true }) * dir
  }).map(x => x.r)
}
/* 4 khung nhìn như Thiết bị đèn (spPTTabs_, sanpham.js:1377-1392) */
export function ptTabs_(all) {
  const db = all.filter(r => ctOf_(r.a))
  const chua = db.filter(r => !ctOf_(r.a).daDuyet).length
  const da = db.filter(r => ctOf_(r.a).daDuyet).length
  const fav = db.filter(r => ctOf_(r.a).yeuThich).length
  return [['all', 'Tất cả', all.length], ['__chua', 'Chưa duyệt', chua], ['__da', 'Đã duyệt', da], ['__fav', '★ Yêu thích', fav]]
}
export const PT_FLT_KEYS = ['ptLoai', 'ptDvt', 'ptNhom', 'ptDa', 'ptSua', 'min', 'max']
export function ptFltCount_(f) { f = f || {}; let n = 0; PT_FLT_KEYS.forEach(k => { if (f[k]) n++ }); return n }
/* Dòng gửi POST /api/v1/work-items/export: công tác CSDL chỉ gửi id (máy chủ đọc lại, cắt giá theo quyền);
   công tác dựng sẵn gửi giá trị đang dùng (đã áp giá sửa tay), khoá như ctSave. Giá bị bỏ quyền xem không gửi. */
export function ptXlsRows_(rows, projData) {
  const hNt = ptHide('dgnt'), hDg = ptHide('dg')
  return rows.map(r => {
    const c = ctOf_(r.a)
    if (c) return { id: c.id }
    const inf = ptInfo_(r.ten, projData), item = r.mode === 'item', dien = !item && r.mode !== 'none'
    return { loai: r.loai, mode: r.mode, maNhom: r.r, hangMuc: r.nhom, ten: r.ten, maSP: r.maSP, ncc: r.ncc, dvt: r.dvt,
      kl: item ? r.kl : '', dt: dien ? r.dt : '', hs: dien ? r.hs : '', dgnt: (item && !hNt) ? r.dgnt : '', dg: hDg ? '' : r.dg,
      gc: r.gc, thongSo: inf.ts, phamVi: inf.pv, hinhAnh: inf.anh }
  })
}
/* Ô sửa được ở chế độ Edit (spCellEditable_ nhánh Phần thô): cột e.ct chỉ công tác CSDL; trường giá theo kiểu hạng mục (ptCanEditF_) */
export function ptCellEditable_(c, r) {
  if (!c.e || ptColLock_(c.k) || ptRowLock_(r, c.k, c.e.f)) return false
  const f = c.e.f
  if (c.e.ct && !ctOf_(r.a)) return false
  return f === 'thuTu' || f === 'hangMuc' || ptCanEditF_(r.sec, f)
}
/* Giá trị đang có của 1 ô sửa được: Thứ tự / Dòng sản phẩm lấy từ công tác CSDL, %LN mục tiêu chưa lưu thì số suy ra, còn lại theo ptVal_ */
export function ptCellVal_(r, f, ovr) {
  const c = ctOf_(r.a)
  if (f === 'thuTu') return c ? (Number(c.thuTu) || 0) : ''
  if (f === 'hangMuc') return c ? String(c.hangMuc || '') : r.nhom
  if (f === 'mkPct') { const mk = ptGia_(r, ovr).mk; return mk == null ? '' : ptR2(mk) }
  return ptVal_(r.sec, r.a, f, ovr)
}
/* Ảnh đầu của công tác: bản CSDL lấy hinhAnh, bản dựng sẵn lấy ptInfo (ptAnh_ / ptAnh1_) */
export function ptAnh1Raw_(r, info) {
  const c = ctOf_(r.a)
  const s = c ? String(c.hinhAnh || '') : String((info || {}).anh || '')
  return s.split(/[\n,]/).map(x => x.trim()).filter(Boolean)[0] || ''
}
