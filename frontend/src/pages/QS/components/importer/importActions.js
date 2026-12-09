/* Phần còn lại của nghiệp vụ tab Nhập dữ liệu (port PUB/nhap.js): đổi ngành hàng, combo trong form, chữ xem trước biến thể,
   nhập hàng loạt từ file Excel. Spec ngành là tham số specs = {VS_SPEC, SON_SPEC, CT_SPEC, DL_SPEC}. */
import * as api from '../../api/qsApi'
import { qsToast, qsConfirm } from '../common/dialogs'
import { coSpec_, specNganh_, nganhCuaSP_, giaErr_ } from '../../lib/productFields'
import { impGet, impSet, impForm, emptyForm_, pendingAdd_, waitUploads_, bulkCleared_ } from './importStore'
import { pendNganhLoai_, pendFormOf_, pendItemData_, ghiDs_, ndOfNganh_ } from './importLogic'
import { getState } from '../../state/store'
import { qbNorm_, tkNum_ } from '../../lib/format'
import { readB64_ } from './imgUpload'
import { impDeny, impHideLabel, impStripProd_ } from '../products/list/spItems'

const toast = qsToast

/* ===== Đổi ngành hàng (impSetLoai -> renderImport, nhap.js:721, 808-814): form vẽ lại trống;
   đang sửa 1 dòng chờ thì chỉ giữ chế độ sửa khi dòng đó đúng ngành mới (nạp lại dữ liệu dòng). Phần thô không đụng form SP. ===== */
export function impSetLoai_(v, specs) {
  if (v === 'pt') { impSet(s => ({ loai: v, bulk: bulkCleared_(s.bulk) })); return }
  const st = impGet()
  const it = st.pendEdit ? (st.pending || []).filter(x => x.uid === st.pendEdit)[0] : null
  if (it && pendNganhLoai_(it) === v) impSet(s => ({ loai: v, form: pendFormOf_(it, v, specs), bulk: bulkCleared_(s.bulk) }))
  else impSet(s => ({ loai: v, pendEdit: null, form: emptyForm_(), bulk: bulkCleared_(s.bulk) }))
}
/* Huỷ sửa dòng chờ (pendingEditCancel_) và Xoá form (renderImport) đều dựng lại form trống */
export function pendingEditCancel_() { impSet(s => ({ pendEdit: null, form: emptyForm_(), bulk: bulkCleared_(s.bulk) })) }

/* ===== COMBO trong form (impCbAdd_ / impCbDel_ / impCbSL_ / impCbSearch_, nhap.js:767-807; cbLbl_ sanpham.js:2029-2032) ===== */
export function cbLbl_(p, specs) {
  const ng = nganhCuaSP_(p, specs), SP = coSpec_(ng) ? specNganh_(ng, specs) : null
  return coSpec_(ng)
    ? [(SP && SP.chuanHM(p.hangMuc)) || p.hangMuc, p.mauSac].filter(Boolean).join(' · ')
    : [p.congSuat, p.nhietDo].filter(Boolean).join(' · ')
}
export function impCbAdd_(p) {
  const cb = impGet().form.combo || []
  if (cb.some(x => String(x.recordId) === String(p.recordId))) { toast('Sản phẩm này đã có trong combo'); return false }
  const x = { recordId: p.recordId, ma: p.ma, ten: p.ten, hinhAnh: p.hinhAnh, donGiaBan: p.donGiaBan, comboSL: 1 }
  if (p.pendUid) x.pendUid = p.pendUid
  impForm(f => ({ combo: (f.combo || []).concat(x) }))
  return true
}
/* Phiếu #110: dòng "Chờ lưu" (chưa vào Database) cũng chọn làm đi kèm được -> dạng giống SP, recordId tạm 'pend:<uid>';
   khi bấm Thêm sản phẩm, pendingCommitRun_ đổi sang id thật sau khi các dòng đã lưu. Bỏ dòng đang sửa (không tự đi kèm chính nó). */
export function cbPend_(pending, pendEdit) {
  return (pending || []).filter(it => it.uid !== pendEdit).map(it => {
    const d = pendItemData_(it), ng = pendNganhLoai_(it)
    return { recordId: 'pend:' + it.uid, pendUid: it.uid, ten: (it.ten || '') + (it.bienThe ? ' (' + it.bienThe + ')' : ''), ma: it.ma || '',
      thuongHieu: it.thuongHieu || '', hinhAnh: it.hinhAnh || '', hangMuc: d['HẠNG MỤC'] || '', nganh: ng === 'sp' ? '' : ng,
      donGiaBan: tkNum_(d['GIÁ BÁN LẺ']) || 0, daDuyet: false }
  })
}
export function impCbDel_(i) { impForm(f => ({ combo: (f.combo || []).filter((x, k) => k !== i) })) }
export function impCbSL_(i, v) { impForm(f => ({ combo: (f.combo || []).map((x, k) => (k === i ? { ...x, comboSL: Math.max(1, Number(v) || 1) } : x)) })) }
/* Gợi ý: gõ chữ -> tìm theo tên / mã / thương hiệu (cùng ngành lên trước); ô trống + vệ sinh -> các hạng mục "kem" của hạng mục
   đang chọn. Trả null khi không hiện hộp gợi ý, ngược lại {tieuDe, hit}. */
export function impCbSearch_(q, loai, hmVal, combo, products, specs) {
  q = String(q || '').trim().toLowerCase()
  const ng = coSpec_(loai) ? loai : 'den', chon = {}
  ;(combo || []).forEach(x => { chon[String(x.recordId)] = 1 })
  let hit, tieuDe = ''
  if (!q) {
    const VS = specs && specs.VS_SPEC, h = (ng === 'vs' && VS) ? VS.hmOf(hmVal || '') : null
    if (!h || !h.kem.length) return null
    hit = (products || []).filter(p => !chon[String(p.recordId)] && nganhCuaSP_(p, specs) === 'vs' && h.kem.indexOf(VS.chuanHM(p.hangMuc)) >= 0).slice(0, 8)
    tieuDe = 'Gợi ý đi kèm: ' + h.kem.join(', ')
  } else {
    hit = (products || []).filter(p => !chon[String(p.recordId)] && ((p.ten || '') + ' ' + (p.ma || '') + ' ' + (p.thuongHieu || '')).toLowerCase().indexOf(q) >= 0)
    hit.sort((a, b) => (nganhCuaSP_(a, specs) === ng ? 0 : 1) - (nganhCuaSP_(b, specs) === ng ? 0 : 1))
    hit = hit.slice(0, 8)
  }
  return { tieuDe, hit }
}

/* ===== NHẬP HÀNG LOẠT TỪ FILE (impPick / impShow / impVsCheck_ / impCommit, nhap.js:1147-1296) =====
   impGet().bulk = {products (dòng đọc từ file, sửa thẳng p._raw như bản gốc), headers, nganh, res, msg, ver, fileSeq} */
function bulkSet_(patch) { impSet(s => ({ bulk: { ...s.bulk, ...(typeof patch === 'function' ? patch(s.bulk) : patch) } })) }
export function bulkBump_() { bulkSet_(b => ({ ver: (b.ver || 0) + 1 })) }
export function impSpec_(nganh, specs) { return specNganh_(coSpec_(nganh) ? nganh : 'vs', specs) }
/* Kiểm tra 1 dòng theo hạng mục của nó -> {hm, loi:[...], na:{nhãn:1}, thieu:{nhãn:1}} */
export function impVsCheck_(p, nganh, specs) {
  const SP = impSpec_(nganh, specs)
  const raw = p._raw || {}, out = { hm: SP ? SP.chuanHM(raw['HẠNG MỤC']) : '', loi: [], na: {}, thieu: {} }
  if (!SP) { out.loi.push('Không tải được thông số ngành'); return out }
  const hm = out.hm
  if (!hm) { out.loi.push(raw['HẠNG MỤC'] ? ('Hạng mục "' + raw['HẠNG MỤC'] + '" không hợp lệ') : 'Chưa có hạng mục'); return out }
  const cho = SP.labelsOf(hm)
  Object.keys(SP.METRIC).forEach(lb => { if (cho.indexOf(lb) < 0) out.na[lb] = 1 })
  SP.HM[hm].req.forEach(lb => { if (!String(raw[lb] || '').trim()) { out.thieu[lb] = 1; out.loi.push('thiếu ' + SP.METRIC[lb][1]) } })
  const giaLoi = giaErr_(raw); if (giaLoi) { out.loi.push(giaLoi); out.thieu[/^Giá/.test(giaLoi) ? 'GIÁ BÁN LẺ' : 'CHIẾT KHẤU ĐẠI LÝ (%)'] = 1 }
  return out
}
/* Ô Excel định dạng % đọc ra số thập phân (60% -> 0,6): cả cột đều trong khoảng 0-1 và có số lẻ -> nhân 100 (phiếu IT #47).
   Có dòng > 1 thì file đang ghi thẳng số %, giữ nguyên. Trả true nếu đã đổi. */
const CK_LB = 'CHIẾT KHẤU ĐẠI LÝ (%)'
export function ckTile_(products) {
  const rows = products.filter(p => p._raw && String(p._raw[CK_LB] == null ? '' : p._raw[CK_LB]).trim() && !/%/.test(String(p._raw[CK_LB])))
  const num = p => Number(String(p._raw[CK_LB]).trim().replace(',', '.'))
  if (!rows.length || !rows.every(p => num(p) >= 0 && num(p) <= 1) || !rows.some(p => num(p) > 0 && num(p) < 1)) return false
  rows.forEach(p => { p._raw[CK_LB] = String(Math.round(num(p) * 10000) / 100) })
  return true
}
export async function impParseFile_(f, specs) {
  const ext = (f.name.split('.').pop() || '').toLowerCase()
  bulkSet_({ products: [], headers: [], res: null, msg: { kind: 'wait', text: 'Đang đọc file "' + f.name + '"…' } })
  let b64
  try { b64 = String(await readB64_(f)).split(',')[1] } catch (e) { bulkSet_({ msg: { kind: 'err', text: 'Không đọc được file.' } }); return }
  try {
    const l0 = impGet().loai
    let nganh = coSpec_(l0) ? l0 : ''
    const res = await api.importParse(b64, ext, nganh)
    // File vệ sinh / sơn nước / công tắc mà ô Ngành hàng đang để Thiết bị đèn -> tự nhận theo cột HẠNG MỤC
    if (!nganh && specs && specs.VS_SPEC) {
      const ps = res.products || [], hmRaw = p => (p._raw || {})['HẠNG MỤC'] || p.hangMuc
      // Sơn test (son2) trùng tên hạng mục với Sơn nước: file có cột thông số riêng của son2 thì nhận son2, không để SON_SPEC thắng
      const S1 = specs.SON_SPEC, S2 = specs.SON2_SPEC, nk = s => qbNorm_(s).replace(/\s+/g, ' ').trim()
      const rieng2 = S1 && S2 ? Object.keys(S2.METRIC || {}).filter(lb => !(S1.METRIC || {})[lb]).map(nk) : []
      const laSon2 = rieng2.length > 0 && (res.headers || []).some(h => rieng2.indexOf(nk(h)) >= 0)
      const doan = [laSon2 ? ['son2', S2, 'SƠN NƯỚC TEST', 'Sơn nước test'] : null, ['vs', specs.VS_SPEC, 'THIẾT BỊ VỆ SINH', 'Thiết bị vệ sinh'], ['son', specs.SON_SPEC, 'SƠN NƯỚC', 'Sơn nước'], ['ct', specs.CT_SPEC, 'CÔNG TẮC - Ổ CẮM', 'Công tắc - ổ cắm'], ['dl', specs.DL_SPEC, 'ĐIỆN LẠNH', 'Điện lạnh'], ['gach', specs.GACH_SPEC, 'GẠCH ỐP LÁT', 'Gạch ốp lát']]
        .filter(x => x && x[1] && ps.length && ps.filter(p => x[1].chuanHM(hmRaw(p)) || (x[1].laChung && x[1].laChung(hmRaw(p)))).length * 2 >= ps.length)[0]
      if (doan) {
        nganh = doan[0]
        ps.forEach(p => { p._nganh = doan[0] })
        impSetLoai_(doan[0], specs)
        bulkSet_(b => ({ fileSeq: (b.fileSeq || 0) + 1 }))     // renderImport của bản gốc dựng lại ô chọn file
        toast('File là ' + doan[2] + ' (theo cột Hạng mục) — đã tự chuyển ngành hàng sang ' + doan[3])
      }
    }
    // cột giá bị bỏ quyền (mục nhỏ): không đọc từ file
    const products = (res.products || []).map(impStripProd_)
    const headers = (res.headers || []).filter(h => !impHideLabel(h))
    // Ảnh KHÔNG lấy từ file: người dùng tự tải ảnh chính / chi tiết cho từng SP sau khi đọc file
    products.forEach(p => { p.hinhAnh = '' })
    if (ckTile_(products)) toast('Cột chiết khấu trong file là dạng phần trăm (0,6 = 60%) — đã đổi về số %')
    if (!res.count) {
      bulkSet_({ products, headers, nganh, res, msg: { kind: 'err', text: 'Không đọc được sản phẩm nào (kiểm tra cột Tên sản phẩm).' } })
      return
    }
    bulkSet_(b => ({ products, headers, nganh, res, msg: null, ver: (b.ver || 0) + 1 }))
  } catch (e) { bulkSet_({ msg: { kind: 'err', text: 'Lỗi đọc file: ' + e.message } }) }
}
/* Bỏ các dòng khỏi bảng xem trước (chưa vào danh sách chờ, chưa vào Database); hết dòng thì đóng bảng (phiếu IT #56) */
export function impRemoveRows_(list) {
  const bo = new Set(list)
  bulkSet_(b => {
    const products = (b.products || []).filter(p => !bo.has(p))
    return products.length ? { products } : { products: [], headers: [], res: null, msg: null, fileSeq: (b.fileSeq || 0) + 1 }
  })
}
/* Dòng chưa đủ dữ liệu: lỗi thông số theo ngành, thiếu tên / mã / giá, hoặc chưa có ảnh chính */
export function impThieu_(p, nganh, specs) {
  const raw = p._raw || {}, co = k => String(raw[k] == null ? '' : raw[k]).trim()
  if (coSpec_(nganh) && impVsCheck_(p, nganh, specs).loi.length) return true
  return !(co('TÊN SẢN PHẨM') || p.ten) || !(co('MÃ SẢN PHẨM') || p.ma) || !co('GIÁ BÁN LẺ') || !p.hinhAnh
}
/* Dòng chờ lưu dưới dạng dòng của bảng nhập file: dòng nhập file giữ nguyên, dòng nhập form dựng từ data (nhãn DB) */
function pendAsRow_(it) {
  if (it.kind === 'file' && it.prod) return it.prod
  const d = Object.assign({}, it.data || {})
  const anh = String(d['ẢNH SẢN PHẨM'] || it.hinhAnh || '')
  delete d['ẢNH SẢN PHẨM']
  return { _raw: d, ten: it.ten || d['TÊN SẢN PHẨM'] || '', ma: it.ma || d['MÃ SẢN PHẨM'] || '', thuongHieu: d['THƯƠNG HIỆU'] || '', ncc: d['NHÀ CUNG CẤP'] || '',
    hangMuc: d['HẠNG MỤC'] || '', gia: d['GIÁ BÁN LẺ'] || '', dvt: d['ĐƠN VỊ TÍNH'] || '', hinhAnh: anh }
}
const pendNganh_ = it => String((it.kind === 'file' ? it.nganh : (it.nganh || (it.data || {})['NGÀNH HÀNG'])) || 'den')
/* Dòng chờ còn thiếu thông tin (tên, mã, giá bán lẻ, ảnh, thông số bắt buộc của hạng mục) - phiếu IT #57 */
export function pendThieu_(it, specs) { const ng = pendNganh_(it); return impThieu_(pendAsRow_(it), ng === 'den' ? '' : ng, specs) }
/* Đẩy các dòng chờ đã chọn về bảng "Nhập hàng loạt từ file" để sửa nhiều dòng cùng lúc / tải ảnh (phiếu IT #58 #59):
   bỏ khỏi danh sách chờ, nối vào bảng đang mở (cùng ngành). Combo / ghi danh riêng từng dòng không mang theo (bảng dùng ghi danh cả lô). */
export async function pendingToBulk_(uids) {
  const chon = new Set(uids || [])
  const ds = (impGet().pending || []).filter(x => chon.has(x.uid))
  if (!ds.length) { toast('Chưa chọn sản phẩm nào'); return false }
  const ngs = [...new Set(ds.map(pendNganh_))]
  if (ngs.length > 1) { toast('Các sản phẩm đã chọn thuộc nhiều ngành hàng — chọn sản phẩm cùng 1 ngành rồi đưa về bảng'); return false }
  const b = impGet().bulk || {}, ng = ngs[0] === 'den' ? '' : ngs[0]
  if ((b.products || []).length && String(b.nganh || '') !== ng) { toast('Bảng nhập hàng loạt đang có sản phẩm ngành khác — đưa bảng đó vào danh sách chờ hoặc xoá trước'); return false }
  const mat = ds.filter(x => (x.combo && x.combo.length) || x.ghi).length
  if (mat && !await qsConfirm(mat + ' sản phẩm có combo / ghi danh dự án riêng — đưa về bảng sẽ bỏ phần này (bảng dùng "Ghi danh cả lô"). Tiếp tục?')) return false
  const rows = ds.map(it => { const p = pendAsRow_(it); if (ng) p._nganh = ng; return p })
  const heads = [...(b.headers || [])]
  rows.forEach(p => Object.keys(p._raw || {}).forEach(h => { if (h !== 'NGÀNH HÀNG' && heads.indexOf(h) < 0) heads.push(h) }))
  const products = (b.products || []).concat(rows)
  impSet(s => ({ pending: (s.pending || []).filter(x => !chon.has(x.uid)), pendEdit: chon.has(s.pendEdit) ? null : s.pendEdit }))
  bulkSet_(x => ({ products, headers: heads, nganh: ng, res: { count: products.length, headers: heads }, msg: null, ver: (x.ver || 0) + 1 }))
  toast('Đã đưa ' + rows.length + ' sản phẩm về bảng Nhập hàng loạt — sửa xong bấm "Đưa vào danh sách chờ"')
  return true
}
export function impImgs_(p) { return String(p.hinhAnh || '').split('\n').map(s => s.trim()).filter(Boolean) }
export async function impCommitBulk_(setBtn) {
  const b = impGet().bulk, ps = b.products || []
  if (!ps.length) { toast('Chưa có dữ liệu'); return }
  if ((impGet().imgUploading || 0) > 0) {
    toast('Đang tải ảnh lên, đợi chút…')
    setBtn(true, '⏳ Đợi tải ảnh…')
    try { await waitUploads_(20000) } finally { setBtn(false, '') }
  }
  const missing = ps.filter(p => !p.hinhAnh).length
  if (missing > 0 && !await qsConfirm('Còn ' + missing + ' sản phẩm CHƯA có ảnh.\nBạn nên bấm ô ＋ ở cột Ảnh để tải hình cho từng SP.\n\nVẫn tiếp tục?')) return
  // KHÔNG lưu ngay: đưa cả lô vào danh sách CHỜ LƯU — bấm "Thêm sản phẩm" ở panel phải mới ghi vào Database
  const ng = coSpec_(b.nganh) ? b.nganh : ''
  // Ghi danh CẢ LÔ vào các dự án đã chọn ở khối nhập file (mỗi SP số lượng như nhau)
  const g = impDeny('ghi') ? {} : (b.ghi || {}), maDAs = ghiDs_(g, getState().cur)
  if (g.on && !maDAs.length) { toast('Đã tick "Thêm vào dự án" nhưng chưa chọn dự án nào'); return }
  const ghi = g.on ? { maDAs, qty: Math.max(1, Number(g.qty) || 1), prod: { nhom: ndOfNganh_(ng) } } : null
  pendingAdd_(ps.map(p => {
    if (ng) p._nganh = ng   // máy chủ đóng dấu ngành + lọc thông số theo hạng mục
    return Object.assign({ kind: 'file', prod: p, ten: p.ten, ma: p.ma, thuongHieu: p.thuongHieu, ncc: p.ncc, hinhAnh: p.hinhAnh, nganh: ng || 'den' }, ghi ? { ghi } : {})
  }))
  toast('Đã đưa ' + ps.length + ' sản phẩm vào danh sách chờ — bấm "Thêm sản phẩm" để lưu vào Database')
  bulkSet_(x => ({ products: [], headers: [], res: null, msg: null, fileSeq: (x.fileSeq || 0) + 1 }))
}
