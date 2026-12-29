/* Nghiệp vụ tab Nhập dữ liệu (port nguyên văn PUB/nhap.js): bộ trường theo ngành, lưu form vào danh sách chờ (tdSave),
   sửa dòng chờ (pendItemData_ / pendFillForm_), biến thể (bảng VariantTable, lib/variants.js), lưu danh sách chờ vào Database (pendingCommit_),
   đồng bộ danh sách "vừa nhập" sau khi sửa (impSyncSession_). Spec ngành là tham số specs = {VS_SPEC, SON_SPEC, SON2_SPEC, CT_SPEC, DL_SPEC, GACH_SPEC, CUA_SPEC}. Sơn nước = ngành son2 (mã cũ 'son' đổi qua chuanNganh_). */
import * as api from '../../api/qsApi'
import { getState, subscribe, reloadProducts, reloadLines } from '../../state/store'
import { denyQs } from '../../state/qsAccess'
import { qsToast, qsConfirm, qsAlert } from '../common/dialogs'
import { chuanNganh_, coSpec_, specNganh_, groupsOfNganh_, flat_, IMP_TRUC, impGon_, giaErr_, CB_NG, ngUI_, ngDB_, hmOfNg_ } from '../../lib/productFields'
import { tkNum_ } from '../../lib/format'
import { varCols_, varRowCo_, varRowLb_ } from '../../lib/variants'
import { nodeName, ctNodeOf_, spNodeCodeOf_, ctCbHm_, CT_CB_NODE, CUA_NG, CUA_NODE } from '../../lib/tree'
import { impDeny, impHideLabel, impStrip_, impStripProd_ } from '../products/list/spItems'
import { enrollMa_, ghiProjs_ } from '../products/list/spActions'
import { impGet, impSet, emptyForm_, pendingAdd_, pendUid_, sessionAdd_, waitUploads_, nowIsoClient_, bulkCleared_ } from './importStore'

const toast = qsToast

/* Ngành giao diện -> ngành của bộ thông số (CB - tủ điện 'cb' dùng chung thông số, cột và file mẫu của ct) */
export function ngSp_(loai) { return chuanNganh_(ngDB_(loai || '')) }
/* Ngành giao diện của 1 dòng chờ / dòng file theo ngành lưu + hạng mục: ct mà hạng mục thuộc nhóm CB -> 'cb' */
export function ngDong_(n, hm) { return n === 'ct' ? ngUI_({ nganh: n, hangMuc: hm }) : n }
/* Ngành đang chọn -> bộ nhóm trường (impGroups_); 'sp' = đèn. ct / cb: ô Hạng mục chỉ gồm hạng mục của ngành đó (groupsOfNganh_ lọc theo hmOfNg_) */
export function impGroups_(loai, specs) { return groupsOfNganh_(coSpec_(loai) ? chuanNganh_(loai) : 'den', specs || {}) }
export function impFlat_(loai, specs) { return flat_(impGroups_(loai, specs)) }

/* vsApplyHM_ (PUB/nhap.js:261-278) ở dạng tính toán: hạng mục -> {SPEC, hm, cho} — ô thông số nào hiện, thứ tự, dấu *, gợi ý chọn */
export function vsApply_(hmRaw, loai, specs) {
  if (!specs || !specs.SON_SPEC) return { SPEC: null, hm: '', cho: [] }
  const SON = specNganh_('son2', specs)   // Sơn nước
  const SPEC = chuanNganh_(loai) === 'son2' || SON.chuanHM(hmRaw) ? SON : (specs.CT_SPEC.chuanHM(hmRaw) ? specs.CT_SPEC
    : (specs.DL_SPEC && specs.DL_SPEC.chuanHM(hmRaw) ? specs.DL_SPEC
      : (specs.GACH_SPEC && specs.GACH_SPEC.chuanHM(hmRaw) ? specs.GACH_SPEC
        : (specs.CUA_SPEC && specs.CUA_SPEC.chuanHM(hmRaw) ? specs.CUA_SPEC : specNganh_(ngSp_(loai), specs)))))
  const hm = SPEC.chuanHM(hmRaw)
  return { SPEC, hm, cho: hm ? SPEC.labelsOf(hm) : [] }
}

/* Giá đại lý tự tính = Giá bán lẻ × (1 − %CK) (dbCalcDaiLy, nhap.js:280-284) */
export function dbCalcDaiLy_(vals) {
  const g = Number(vals['GIÁ BÁN LẺ']) || 0, ck = Number(vals['CHIẾT KHẤU ĐẠI LÝ (%)']) || 0
  return g > 0 && ck >= 0 && ck <= 100 ? Math.round(g * (1 - ck / 100)) : ''
}


/* "Xoá form" / form mới (renderImport) */
export function resetForm_() { impSet(s => ({ form: emptyForm_(), bulk: bulkCleared_(s.bulk) })) }

/* ===== Dòng chờ -> dữ liệu form (pendItemData_ / pendNganhLoai_, nhap.js:540-549) ===== */
export function pendItemData_(it) {
  if (it.kind === 'form') return Object.assign({}, it.data)
  const d = Object.assign({}, (it.prod && it.prod._raw) || {}), p = it.prod || {}
  const fill = (k, v) => { if (!String(d[k] || '').trim() && v) d[k] = v }
  fill('TÊN SẢN PHẨM', p.ten); fill('MÃ SẢN PHẨM', p.ma); fill('THƯƠNG HIỆU', p.thuongHieu); fill('NHÀ CUNG CẤP', p.ncc)
  fill('HẠNG MỤC', p.hangMuc); fill('GIÁ BÁN LẺ', p.gia ? String(p.gia) : ''); fill('ĐƠN VỊ TÍNH', p.dvt)
  if (p.hinhAnh) d['ẢNH SẢN PHẨM'] = p.hinhAnh
  return d
}
export function pendNganhLoai_(it) { const d = pendItemData_(it), n = ngSp_(it.nganh || d['NGÀNH HÀNG']); return coSpec_(n) ? ngDong_(n, d['HẠNG MỤC']) : 'sp' }

/* pendFillForm_ (nhap.js:560-578): nạp dòng chờ vào form */
export function pendFormOf_(it, loai, specs) {
  const d = pendItemData_(it), form = emptyForm_(), vals = {}
  impFlat_(loai, specs).forEach(f => {
    let v = d[f[0]]
    if (f[0] === 'HẠNG MỤC' && coSpec_(ngSp_(loai))) { const SP = specNganh_(ngSp_(loai), specs); v = (SP && SP.chuanHM(v)) || v }
    if (v != null && v !== '' && f[2] === 'num') v = tkNum_(v)   // "1.200.000" / "12,5" -> ô kiểu số nhận được
    if (v != null && v !== '') {
      // ô chọn hạng mục: giá trị ngoài danh sách thì ô hiện trống, như <select> của bản gốc
      if (f[2] === 'hm' && (f[4] || []).indexOf(String(v)) < 0) return
      vals[f[0]] = String(v)
    }
  })
  form.vals = vals
  form.combo = (it.combo || []).map(x => Object.assign({}, x))
  const imgs = String(d['ẢNH SẢN PHẨM'] || it.hinhAnh || '').split('\n').map(x => x.trim()).filter(Boolean)
  form.imgMain = imgs[0] || ''; form.imgList = imgs.slice(1)
  if (it.ghi) form.ghi = { on: true, ds: (it.ghi.maDAs || [it.ghi.maDA]).filter(Boolean), qty: String(it.ghi.qty) }
  return form
}

/* Đề mục ghi danh theo NGÀNH: sơn nước (son2, mã cũ son) 3.2.2, công tắc 3.2.6.2 (hạng mục CB / tủ điện 3.2.6.3), CB - tủ điện 3.2.6.3,
   điện lạnh 3.2.7, gạch 3.2.4, cửa nội thất (cửa + phụ kiện cửa) 3.2.8.2, vệ sinh 3.2.5, đèn 3.2.6.1 */
export function ndOfNganh_(ng, hm) { return ng === CB_NG ? CT_CB_NODE : chuanNganh_(ng) === 'son2' ? '3.2.2' : (ng === 'ct' ? ctNodeOf_(hm) : (ng === 'dl' ? '3.2.7' : (ng === 'gach' ? '3.2.4' : (ng === CUA_NG ? CUA_NODE : (ng === 'vs' ? '3.2.5' : '3.2.6.1'))))) }
/* Dự án ghi danh của form: ghi.ds; chưa chọn lần nào (null) = dự án đang mở (dự án chung chỉ khi là nhà cung cấp: gửi duyệt, N67) */
export function ghiDs_(g, cur) { return (g.ds == null ? (cur && cur.maDA && ghiProjs_([cur]).length ? [cur.maDA] : []) : g.ds).filter(Boolean) }

/* ===== tdSave (nhap.js:1332-1401): form -> danh sách chờ ===== */
export async function tdSave_(specs, setBtn) {
  const st = impGet(), F = st.form, ngIn = ngSp_(st.loai), laVS = coSpec_(ngIn), SPEC = laVS ? specNganh_(ngIn, specs) : null
  const data = {}
  if (laVS && !SPEC) { toast('Không tải được thông số ngành'); return }
  const hmVS = laVS ? SPEC.chuanHM(F.vals['HẠNG MỤC'] || '') : ''
  impFlat_(st.loai, specs).forEach(f => {   // bộ trường theo ngành giao diện: 'cb' có thông số CB (SỐ CỰC...) mà bộ 'ct' không có
    if (f[2] === 'calc') return              // ô tự tính, bị bỏ trước khi lưu
    if (impHideLabel(f[0])) return           // trường giá bị bỏ quyền (mục nhỏ): không gửi
    if (laVS && f[6] === 'vs' && SPEC.labelsOf(hmVS).indexOf(f[0]) < 0) return   // thông số của hạng mục khác
    const v = String(F.vals[f[0]] || '').trim(); if (v) data[f[0]] = v
  })
  data['NGÀNH HÀNG'] = laVS ? ngIn : 'den'   // đóng dấu ngành -> SP về đúng đề mục trên cây
  // Thương hiệu / NCC gõ khác hoa-thường / khoảng trắng so với giá trị đã có -> dùng đúng chính tả đã có (đồng bộ dữ liệu)
  ;[['THƯƠNG HIỆU', 'thuongHieu'], ['NHÀ CUNG CẤP', 'ncc']].forEach(([lb, pk]) => {
    const k = String(data[lb] || '').normalize('NFC').toLowerCase().replace(/\s+/g, ' ').trim(); if (!k) return
    const m = (getState().products || []).find(p => String(p[pk] || '').normalize('NFC').toLowerCase().replace(/\s+/g, ' ').trim() === k)
    if (m) data[lb] = String(m[pk]).trim()
  })
  const ten = String(data['TÊN SẢN PHẨM'] || '').trim(); if (!ten) { toast('Nhập Tên sản phẩm'); return }
  const giaLoi = giaErr_(data); if (giaLoi) { toast(giaLoi); return }
  // biến thể dạng bảng (VariantTable): mỗi dòng có nội dung = 1 sản phẩm
  const vCols = varCols_(ngIn, SPEC, hmVS), vRows = impDeny('variants') ? [] : (F.varRows || []).filter(varRowCo_)
  if (vRows.some(r => tkNum_(r.gia) < 0)) { toast('Giá bán lẻ của biến thể không được âm'); return }
  if (laVS) {
    const hmTuDien = !hmVS && String(F.vals['HẠNG MỤC'] || '').trim()   // "Khác — tự điền": không có bộ thông số, bỏ kiểm bắt buộc
    if (!hmVS && !hmTuDien) { toast('Chọn Hạng mục ' + (ngIn === 'son2' ? 'sơn nước' : (st.loai === CB_NG ? 'CB - tủ điện' : ngIn === 'ct' ? 'công tắc - ổ cắm' : (ngIn === 'dl' ? 'điện lạnh' : (ngIn === 'gach' ? 'gạch ốp lát' : (ngIn === CUA_NG ? 'cửa nội thất (Cửa nội thất / Phụ kiện cửa)' : 'thiết bị vệ sinh')))))); return }
    // ngành CB - tủ điện chỉ nhận hạng mục nhóm CB; hạng mục khác (kể cả tự điền) sẽ lưu thành SP công tắc - ổ cắm
    if (st.loai === CB_NG && !(hmVS && ctCbHm_(hmVS))) { toast('Ngành CB - tủ điện chỉ nhận hạng mục ' + (hmOfNg_(CB_NG, specs) || []).join(' / ') + ' — chọn lại Hạng mục hoặc đổi ngành hàng'); return }
    let thieu = hmVS ? SPEC.HM[hmVS].req.filter(lb => !data[lb]) : []
    // trục biến thể điền đủ ở MỌI dòng của bảng Biến thể thì không tính là thiếu
    if (vRows.length) thieu = thieu.filter(lb => !vRows.every(r => String((r.v || {})[lb] || '').trim()))
    if (thieu.length) { toast(hmVS + ' cần nhập: ' + thieu.map(lb => SPEC.METRIC[lb][1]).join(', ')); return }
  }
  // thiếu trường có dấu * -> hỏi trước; không đồng ý thì giữ nguyên mọi thứ đã nhập trong form (phiếu IT #40)
  const thieuCo = impFlat_(st.loai, specs).filter(f => f[3] && f[2] !== 'calc' && f[6] !== 'vs' && f[0] !== 'ĐƠN VỊ TÍNH' && f[0] !== 'TRẠNG THÁI' && !data[f[0]]
    && !(vRows.length && vRows.every(r => (f[0] === 'MÃ SẢN PHẨM' ? String(r.ma || '').trim() : f[0] === 'GIÁ BÁN LẺ' ? tkNum_(r.gia) > 0 : String((r.v || {})[f[0]] || '').trim()))))
  if (thieuCo.length && !await qsConfirm('Sản phẩm "' + ten + '" còn thiếu ' + thieuCo.length + ' trường bắt buộc (*): ' + thieuCo.map(f => f[1]).join(', ') + '. Vẫn đưa vào danh sách chờ? Bấm Huỷ để nhập tiếp, thông tin đã nhập được giữ nguyên.')) return
  delete data['GIÁ ĐẠI LÝ']
  // cửa nội thất bán theo bộ (cánh + khung bao), phụ kiện cửa theo cái
  if (!data['ĐƠN VỊ TÍNH']) data['ĐƠN VỊ TÍNH'] = (ngIn === 'son2' ? 'Thùng' : (ngIn === CUA_NG && hmVS === 'Cửa nội thất' ? 'Bộ' : 'Cái'))
  if (!data['TRẠNG THÁI']) data['TRẠNG THÁI'] = 'Đang kinh doanh'
  setBtn(true, '')
  try {
    if ((impGet().imgUploading || 0) > 0) { setBtn(true, '⏳ Đợi tải ảnh…'); await waitUploads_(15000) }
    const F2 = impGet().form
    const imgs = [F2.imgMain].concat(F2.imgList || []).filter(Boolean).filter(v => v.indexOf('data:') !== 0)   // bỏ ảnh tạm chưa tải xong
    if (imgs.length) data['ẢNH SẢN PHẨM'] = imgs.join('\n')
    const meta = { thuongHieu: data['THƯƠNG HIỆU'] || '', ncc: data['NHÀ CUNG CẤP'] || '', hinhAnh: data['ẢNH SẢN PHẨM'] || '', nganh: data['NGÀNH HÀNG'] }
    const items = []
    if (vRows.length) {
      if (vRows.some(r => String(r.anh || '').indexOf('data:') === 0)) { toast('Đợi ảnh biến thể tải lên xong rồi bấm lại'); return }
      // BIẾN THỂ: 1 sản phẩm cho mỗi dòng; ô trục / mã / giá / ảnh để trống = theo giá trị chung ở trên
      vRows.forEach(r => {
        const d2 = Object.assign({}, data)
        vCols.forEach(c => { const x = String((r.v || {})[c.lb] || '').trim(); if (x) d2[c.lb] = x })
        if (String(r.ma || '').trim()) d2['MÃ SẢN PHẨM'] = String(r.ma).trim()
        if (tkNum_(r.gia) > 0 && !impDeny('giaBanLe')) d2['GIÁ BÁN LẺ'] = String(tkNum_(r.gia))
        if (r.anh) d2['ẢNH SẢN PHẨM'] = [r.anh].concat(imgs.filter(x => x !== r.anh)).join('\n')
        const bt = varRowLb_(r, vCols) || d2['MÃ SẢN PHẨM'] || ''
        items.push(Object.assign({ kind: 'form', data: d2, ten, bienThe: bt, ma: d2['MÃ SẢN PHẨM'] || '' }, meta, { hinhAnh: d2['ẢNH SẢN PHẨM'] || '' }))
      })
    } else items.push(Object.assign({ kind: 'form', data, ten, ma: data['MÃ SẢN PHẨM'] || '' }, meta))
    const cbo = impDeny('combo') ? [] : (F2.combo || []).map(x => Object.assign({}, x))
    if (cbo.length) items.forEach(x => { x.combo = cbo })          // mỗi biến thể cùng bộ đi kèm
    const g = impDeny('ghi') ? { ...F2.ghi, on: false } : F2.ghi, cur = getState().cur
    const maDAs = ghiDs_(g, cur)
    // Tick ghi danh mà chưa chọn dự án -> báo ngay
    if (g.on && !maDAs.length) { toast('Đã tick "Thêm vào dự án" nhưng chưa chọn dự án — chọn dự án ở ô bên cạnh'); return 'focusProj' }
    if (g.on && maDAs.length) {
      const gia = Number(data['GIÁ BÁN LẺ']) || 0, qty = Math.max(1, Number(g.qty) || 1)
      // Đề mục theo NGÀNH đang nhập: sơn 3.2.2, công tắc 3.2.6.2 (CB / tủ điện 3.2.6.3), điện lạnh 3.2.7, gạch 3.2.4, vệ sinh 3.2.5, đèn 3.2.6.1
      const ndGhi = ndOfNganh_(st.loai === CB_NG ? CB_NG : ngIn, hmVS)
      items[0].ghi = { maDA: maDAs[0], maDAs, qty, prod: { ten, ma: data['MÃ SẢN PHẨM'] || '', thuongHieu: data['THƯƠNG HIỆU'] || '', ncc: data['NHÀ CUNG CẤP'] || '',
        moTa: data['MÔ TẢ'] || '', kichThuoc: data['KÍCH THƯỚC'] || data['KÍCH THƯỚC PHỦ BÌ'] || '', dvt: data['ĐƠN VỊ TÍNH'] || 'Cái', hinhAnh: data['ẢNH SẢN PHẨM'] || '',
        donGiaVon: gia, donGiaBan: gia, nhom: ndGhi, hangMuc: nodeName(ndGhi), loai: nodeName(ndGhi), tang: '', extra: { nganh: data['DÒNG SẢN PHẨM'] || '' } } }
    }
    const st2 = impGet(), dangSua = st2.pendEdit, viTri = (st2.pending || []).map(x => x.uid).indexOf(dangSua)
    if (dangSua && viTri >= 0) {
      // SỬA: thay đúng dòng đang sửa (giữ vị trí); dòng đầu giữ uid cũ để combo của SP khác trỏ tới nó không bị đứt
      items.forEach((x, i) => { x.uid = i ? pendUid_() : dangSua })
      const p = st2.pending.slice(); p.splice(viTri, 1, ...items)
      impSet(s => ({ pending: p, pendEdit: null, form: emptyForm_(), bulk: bulkCleared_(s.bulk) }))
      toast('Đã cập nhật "' + ten + '" trong danh sách chờ')
    } else {
      impSet({ pendEdit: null })
      pendingAdd_(items)
      impSet(s => ({ form: emptyForm_(), bulk: bulkCleared_(s.bulk) }))
      toast('Đã đưa ' + (items.length > 1 ? (items.length + ' biến thể của ') : '') + '"' + ten + '" vào danh sách chờ — bấm "Thêm sản phẩm" để lưu vào Database')
    }
    return 'ok'
  } finally { setBtn(false, '') }
}

/* Dự án đã chọn để ghi danh của form: ghi.maDAs (chọn nhiều); bản cũ ghi.maDA (null = dự án đang mở) */
export function ghiMaDAs_(g, cur) {
  if (Array.isArray(g.maDAs)) return g.maDAs
  const m = g.maDA == null ? ((cur && cur.maDA) || '') : g.maDA
  return m ? [m] : []
}

/* ===== DANH SÁCH CHỜ (nhap.js:532-559, 587-663) ===== */
export async function pendingDel_(it) {
  if (!await qsConfirm('Xoá "' + it.ten + '" khỏi danh sách chờ?\n(Sản phẩm chưa được lưu vào Database nên sẽ mất hẳn.)')) return
  const st = impGet(), j = st.pending.indexOf(it); if (j < 0) return
  const p = st.pending.slice(); p.splice(j, 1)
  if (st.pendEdit === it.uid) impSet(s => ({ pending: p, pendEdit: null, form: emptyForm_(), bulk: bulkCleared_(s.bulk) }))
  else impSet({ pending: p })
}
export async function pendingEdit_(it, specs) {
  const st = impGet()
  if (st.committing) { toast('Đang lưu vào Database — đợi xong rồi sửa'); return false }
  if (st.pendEdit && st.pendEdit !== it.uid && !await qsConfirm('Đang sửa một sản phẩm khác — bỏ các thay đổi chưa cập nhật?')) return false
  const loai = pendNganhLoai_(it)
  impSet(s => ({ pendEdit: it.uid, loai, form: pendFormOf_(it, loai, specs), bulk: bulkCleared_(s.bulk) }))
  toast('Đã mở "' + it.ten + '" trong form — sửa xong bấm "Cập nhật vào danh sách chờ"')
  return true
}

/* Trùng mã + thông số biến thể với SP đã có -> máy chủ sẽ cập nhật đè (impTrungSP_, nhap.js:601-608) */
export function impTrungSP_(it, products) {
  const o = it.data || it.prod || {}, ma = String(o['MÃ SẢN PHẨM'] || o.ma || it.ma || '').trim(); if (!ma) return null
  return (products || []).filter(p => {
    if (String(p.ma || '').trim().toLowerCase() !== ma.toLowerCase() || p.spChung) return false
    // phiếu IT #19: khác thương hiệu / NCC (cả hai bên đều có) = sản phẩm riêng, máy chủ tạo mới, không đè
    const khac = (a, b) => { a = nTen_(a); b = nTen_(b); return !!a && !!b && a !== b }
    if (khac(o['THƯƠNG HIỆU'] != null ? o['THƯƠNG HIỆU'] : o.thuongHieu, p.thuongHieu)
      || khac(o['NHÀ CUNG CẤP'] != null ? o['NHÀ CUNG CẤP'] : o.ncc, p.ncc)) return false
    return IMP_TRUC.every(t => {
      let v = o[t[0]]; if (v == null) v = o[t[1]]
      if (v == null || v === '') return true   // ô bỏ trống: không tính khác
      return impGon_(v) === impGon_(p.raw && p.raw[t[2]])
    })
  })[0] || null
}

/* uids (tuỳ chọn, phiếu IT #57): chỉ lưu các dòng đã tích; dòng không tích vẫn nằm trong danh sách chờ để sửa / bổ sung tiếp */
export async function pendingCommit_(uids) {
  if (denyQs('import', 'create')) return            // N21: QS > Nhập dữ liệu > Thêm
  const st = impGet()
  if (st.committing) return                          // đang lưu -> bỏ qua lần bấm thứ 2
  const chon = uids && uids.length ? new Set(uids) : null
  const ds = (st.pending || []).filter(x => !chon || chon.has(x.uid)); if (!ds.length) { toast('Chưa có sản phẩm nào chờ lưu'); return }
  // phiếu #110: combo trỏ tới dòng Chờ lưu chưa tích -> lưu kèm dòng đó để gắn được combo (vòng for đi cả dòng vừa thêm)
  const co = new Set(ds.map(x => x.uid))
  for (let k = 0; k < ds.length; k++) (ds[k].combo || []).forEach(c => {
    const p = c.pendUid && !co.has(c.pendUid) ? (st.pending || []).filter(x => x.uid === c.pendUid)[0] : null
    if (p) { co.add(p.uid); ds.push(p) }
  })
  if (st.pendEdit && !await qsConfirm('Bạn đang sửa 1 sản phẩm trong form nhưng chưa bấm "Cập nhật".\nLưu luôn bản CŨ của sản phẩm đó?')) return
  if (impGet().pendEdit) impSet(s => ({ pendEdit: null, form: emptyForm_(), bulk: bulkCleared_(s.bulk) }))
  impSet({ committing: true, commitText: '' })
  try { await pendingCommitRun_(ds) } finally { impSet({ committing: false, commitText: '' }) }
}

/* Dòng nhập file vừa lưu (máy chủ không trả id): tìm lại SP theo tên (bỏ khác biệt hoa thường / khoảng trắng) + mã nếu có
   + thương hiệu / NCC nếu có; nhiều SP khớp thì lấy bản mới nhất (id lớn nhất). Trước đây chỉ tìm khi có mã và tên khớp từng ký tự
   -> dòng không có mã không được ghi danh vào dự án (phiếu IT #68) */
const nTen_ = v => String(v == null ? '' : v).replace(/\s+/g, ' ').trim().toLowerCase()
function timSpVuaLuu_(products, g) {
  const ten = nTen_(g.ten), ma = nTen_(g.ma), th = nTen_(g.thuongHieu), ncc = nTen_(g.ncc)
  if (!ten && !ma) return null
  const hit = (products || []).filter(x => (!ten || nTen_(x.ten) === ten) && (!ma || nTen_(x.ma) === ma)
    && (!th || !nTen_(x.thuongHieu) || nTen_(x.thuongHieu) === th) && (!ncc || !nTen_(x.ncc) || nTen_(x.ncc) === ncc))
  return hit.sort((a, b) => (Number(b.recordId) || 0) - (Number(a.recordId) || 0))[0] || null
}

async function pendingCommitRun_(ds) {
  const trung = ds.map(it => { const p = impTrungSP_(it, getState().products); return p ? (it.ten + ' (mã ' + p.ma + ')') : null }).filter(Boolean)
  if (trung.length && !await qsConfirm({ title: trung.length + ' sản phẩm đã có sẵn', ok: 'Vẫn lưu (cập nhật đè)', huy: 'Xem lại',
    note: 'Trùng mã + thông số với sản phẩm đã có trong Database — lưu sẽ CẬP NHẬT ĐÈ lên sản phẩm cũ. Muốn tạo sản phẩm riêng thì đổi mã, hoặc đổi màu / kích thước / công suất để thành biến thể.',
    dong: trung })) return
  impSet({ commitText: '⏳ Đang lưu 0/' + ds.length + '…' })
  let ok = 0, loi = 0, ghiN = 0, guiN = 0
  const guiDA = new Set()   // dự án đã gửi duyệt ghi danh (khác nhau); guiN = số lượt SP x dự án
  const conLai = [], ghiDs = [], cbDs = [], fileXong = [], idCua = {}   // idCua: uid dòng chờ -> id SP đã lưu (combo trỏ dòng chờ)
  const form = ds.filter(x => x.kind === 'form'), file = ds.filter(x => x.kind === 'file')
  for (let k = 0; k < form.length; k++) {
    const it = form[k]
    try {
      const rs = await api.saveDbProduct(impStrip_(it.data)); ok++
      if (rs && rs.id != null) idCua[it.uid] = String(rs.id)
      if (it.combo && it.combo.length && rs && rs.id) cbDs.push({ it, id: String(rs.id) })   // ghi combo sau khi mọi dòng đã lưu
      sessionAdd_({ ten: it.ten + (it.bienThe ? ' (' + it.bienThe + ')' : ''), ma: it.ma, thuongHieu: it.thuongHieu, ncc: it.ncc, hinhAnh: it.hinhAnh })
      // ghi danh vào dự án: để dành, chạy sau khi tải lại danh mục (lấy đúng SP vừa lưu)
      if (it.ghi) ghiDs.push({ ghi: it.ghi, rid: (rs && rs.id != null) ? String(rs.id) : '', ten: it.ten })
    } catch (e) { loi++; it.loi = String(e.message || '').slice(0, 160); conLai.push(it) }
    impSet({ commitText: '⏳ Đang lưu ' + (k + 1) + '/' + ds.length + '…' })
  }
  if (file.length) {
    try {
      const r = await api.importCommit(file.map(x => impStripProd_(x.prod)))
      // Lỗi trả theo CHỈ SỐ dòng (i) — 2 biến thể cùng tên không bị báo lỗi lẫn nhau
      const bad = {}; ((r && r.errors) || []).forEach(e => { if (e.i != null) bad[e.i] = e.error })
      file.forEach((it, fi) => {
        if (bad[fi] != null) { loi++; it.loi = String(bad[fi]).slice(0, 160); conLai.push(it) }
        else {
          ok++; fileXong.push(it); sessionAdd_({ ten: it.ten, ma: it.ma, thuongHieu: it.thuongHieu, ncc: it.ncc, hinhAnh: it.hinhAnh })
          if (it.ghi) ghiDs.push({ ghi: it.ghi, rid: '', ten: it.ten, ma: it.ma, thuongHieu: it.thuongHieu, ncc: it.ncc })   // dòng nhập file: tìm SP sau khi tải lại (timSpVuaLuu_)
        }
      })
    } catch (e) { file.forEach(it => { loi++; it.loi = String(e.message || '').slice(0, 160); conLai.push(it) }) }
  }
  // Chỉ bỏ những dòng đã lưu xong — dòng thêm/sửa TRONG LÚC đang lưu vẫn giữ lại
  const xong = {}; ds.forEach(x => { if (conLai.indexOf(x) < 0) xong[x.uid] = 1 })
  impSet(s => ({ pending: (s.pending || []).filter(x => !xong[x.uid]).map(x => ({ ...x })) }))
  await comboGhi_(cbDs, idCua, fileXong)
  // dòng chờ còn lại / form đang nhập có combo trỏ tới dòng vừa lưu -> đổi sang id thật (lần lưu sau vẫn gắn được)
  const doi = cb => (cb || []).map(c => { if (!c.pendUid || !idCua[c.pendUid]) return c; const { pendUid, ...r } = c; return { ...r, recordId: idCua[pendUid] } })
  impSet(s => ({ pending: (s.pending || []).map(x => (x.combo ? { ...x, combo: doi(x.combo) } : x)), form: { ...s.form, combo: doi(s.form.combo) } }))
  await reloadProducts()
  // Ghi danh vào dự án — SAU khi danh mục đã tải lại: dòng trong dự án có đủ thông số / ảnh của SP vừa lưu
  for (let gi = 0; gi < ghiDs.length; gi++) {
    const g = ghiDs[gi]
    let pr = g.ghi.prod
    const real = g.rid ? (getState().products || []).filter(x => String(x.recordId || '') === g.rid)[0] : timSpVuaLuu_(getState().products, g)
    // ngành ct: đề mục theo hạng mục của SP vừa lưu (CB / tủ điện 3.2.6.3), lô nhập file chỉ biết ngành
    const nd = (real && real.nganh === 'ct' && spNodeCodeOf_(real)) || String(pr.nhom || '3.2.6.1')
    if (!g.rid && !real) { toast('Lưu "' + g.ten + '" OK nhưng chưa tìm thấy SP để ghi danh dự án — thêm tay ở Danh sách sản phẩm'); continue }
    if (real) pr = Object.assign({}, real, { nhom: nd, hangMuc: nodeName(nd), loai: nodeName(nd), tang: '', extra: { nganh: real.nhom || '' } })
    // ghi danh vào từng dự án đã chọn (chọn nhiều ở bảng Ghi danh vào nhiều dự án); bản cũ chỉ có maDA.
    // Tài khoản nhà cung cấp + dự án chung (N67): gửi phiếu chờ Super Admin duyệt (cùng object sản phẩm), không ghi thẳng
    const dsDA = g.ghi.maDAs && g.ghi.maDAs.length ? g.ghi.maDAs : [g.ghi.maDA]
    for (const ma of dsDA) {
      if (enrollMa_(ma)) {
        try { await api.requestEnroll(ma, pr, g.ghi.qty); guiN++; guiDA.add(ma) } catch (e5) { toast('Lưu "' + g.ten + '" OK nhưng gửi duyệt ghi danh lỗi: ' + e5.message) }
        continue
      }
      try {
        await api.addLine(ma, pr, g.ghi.qty); ghiN++
        const cur = getState().cur
        if (cur && cur.maDA === ma) await reloadLines()
      } catch (e3) { toast('Lưu "' + g.ten + '" OK nhưng ghi danh dự án lỗi: ' + e3.message) }
    }
  }
  const msg = 'Đã lưu ' + ok + ' sản phẩm vào Database' + (ghiN ? (' · ghi danh ' + ghiN + ' vào dự án') : '') + (guiN ? (' · đã gửi duyệt ghi danh vào ' + guiDA.size + ' dự án' + (guiN > guiDA.size ? ' (' + guiN + ' lượt)' : '')) : '')
  const baoLoi = () => qsAlert({ title: loi + ' sản phẩm chưa lưu được', ok: 'Đã hiểu',
    note: msg + '.\nCác dòng dưới đây vẫn nằm trong danh sách chờ (nhãn "Lỗi") — sửa rồi bấm Thêm sản phẩm lại.',
    dong: conLai.map(x => (x.ten || '(không tên)') + ' — ' + x.loi) })
  // Hết phiên giữa lúc lưu: bản gốc để màn đăng nhập nằm TRÊN hộp báo; ở đây hộp báo (.qs-mroot) sẽ che nút Đăng nhập
  // -> đợi đăng nhập lại rồi mới hiện; đăng xuất thì bỏ (bản gốc tải lại trang)
  if (loi && getState().auth === 'login') afterLogin_(baoLoi)
  else if (loi) await baoLoi()
  else toast(msg)
}
/* Ghi combo của các SP vừa lưu; đi kèm là dòng Chờ lưu -> đổi sang id thật (dòng form: id máy chủ trả; dòng nhập file: tìm lại
   sau khi tải danh mục). Dòng đi kèm chưa lưu được (lỗi, đã xoá khỏi danh sách chờ) -> bỏ khỏi combo và báo. */
async function comboGhi_(cbDs, idCua, fileXong) {
  if (!cbDs.length) return
  if (fileXong.length && cbDs.some(j => j.it.combo.some(x => x.pendUid && !idCua[x.pendUid]))) {
    await reloadProducts()
    fileXong.forEach(it => { const p = timSpVuaLuu_(getState().products, it); if (p) idCua[it.uid] = String(p.recordId) })
  }
  for (const { it, id } of cbDs) {
    const thieu = [], items = []
    it.combo.forEach(x => {
      const kid = x.pendUid ? idCua[x.pendUid] : x.recordId
      if (kid) items.push({ id: kid, soLuong: Number(x.comboSL) || 1 }); else thieu.push(x.ten || '(không tên)')
    })
    if (thieu.length) toast('Combo của "' + it.ten + '": chưa gắn ' + thieu.join(', ') + ' vì sản phẩm đó chưa lưu được — gắn lại ở Danh sách sản phẩm')
    if (!items.length) continue
    try { await api.setCombo(id, items) } catch (e4) { toast('Lưu "' + it.ten + '" OK nhưng combo lỗi: ' + e4.message) }
  }
}
function afterLogin_(fn) {
  const off = subscribe(() => {
    const q = getState()
    if (!q.me) { off(); return }
    if (q.auth === 'ready') { off(); fn() }
  })
}

/* Sau khi lưu ở modal Sửa: cập nhật lại dòng trong panel phiên cho khớp dữ liệu mới (impSyncSession_, nhap.js:676-692) */
export function impSyncSession_(key) {
  const ds = impGet().sessionAdded || []; if (!ds.length || !key) return
  const k = String(key).trim().toLowerCase()
  const p = (getState().products || []).filter(x => String(x.ma || '').trim().toLowerCase() === k || String(x.recordId || '') === String(key))[0]
  if (!p) return
  const pm = String(p.ma || '').trim().toLowerCase()
  impSet({ sessionAdded: ds.map(s => {
    if (String(s.ma || '').trim().toLowerCase() !== pm) return s
    return { ...s, ten: s.nhieuBienThe ? s.ten : (p.ten || s.ten), thuongHieu: p.thuongHieu || s.thuongHieu, hinhAnh: p.hinhAnh || s.hinhAnh, capNhat: nowIsoClient_() }
  }) })
}

/* impEditSession_ (nhap.js:667-674): tìm SP theo mã trong danh mục -> trả SP để mở modal Cập nhật sản phẩm */
export async function impFindSessionProduct_(s) {
  if (!s || !s.ma) return null
  if (!(getState().products || []).length) await reloadProducts()
  const ma = String(s.ma).trim().toLowerCase()
  const p = (getState().products || []).filter(x => String(x.ma || '').trim().toLowerCase() === ma)[0]
  if (!p) { toast('Không tìm thấy "' + s.ma + '" trong danh mục — có thể đã bị xoá'); return null }
  return p
}
