/* Thao tác ghi của tab Xuất báo giá - port PUB/baogia.js, chạy trên store QS:
     bgOptSet_ 1055 · bgToggle 32 · bgMauDat_ 533-537 · bgNoiBoDat_ 1020 · coverTaySet_ 1063 · coverAutoFill 868-873
     coverEdit / coverDel / coverAddBig / coverAddSmall / coverReload / coverSave 48-62 · coverInfo 34
     areaLoad_ / areaSave_ / areaSet_ / areaApply_ 76-100 · bgChot_ 1203-1215 · printDoc 699-715 · doExport 884-925
     bgOrgEdit_ 1161-1176 · bgDotSet_ / bgDotAdd_ / bgDotDel_ 1127-1130 · bgColDrop 345-350 · bgHistDiff_ 1265-1287
   Dữ liệu ghi đúng khoá bản gốc (D8): projData bgCfg / bgHist / bgOrg / area, tờ bìa {stt, hangMuc, moTa, chiPhi}. */
import * as api from '../../api/qsApi'
import { saveBase64 } from '../../api/files'
import { getState, syncProj, isAdminRole_ } from '../../state/store'
import { updateProject as storeUpdateProject } from '../../state/qsGuard'
import { denyQs, qsCan, qsItem } from '../../state/qsAccess'
import { allowedCols, lineVisible, visibleLines } from '../../lib/itemCols.js'
import { projDataSet_ } from '../../state/projData'
import { qsToast as toast, qsConfirm, qsAsk } from '../common/dialogs'
import { money, esc, pctIn_ } from '../../lib/format.js'
import { donGiaCK_, ttBan_ } from '../../lib/calc.js'
import { nodeName } from '../../lib/tree.js'
import {
  bgOptSet_ as bgOptNew_, bgToggleAn_, bgMauDat_ as bgMauChon_, coverTayMap_, bgOpt_, coverEditVal_, coverAddBig_, coverAddSmall_,
  coverCosts, coverHasChild, areaSetVal_, areaCompute_, areaApplyFields_, bgChot_ as bgChotNew_, bgTong_, bgVatParts_, computeQuoteLocal,
  bgSelCodes_, bgPTSecs_, bgAn_, bgSub_, bgOrg_, bgHist_, bgHistAnTong_, bgTongKetData_, bgSoLaiOn_, vatOf_, bgLines_, fmtVN_,
} from '../../lib/quote.js'
import { exportBaoGiaOpts, logoXuat_ } from './quoteApi'
import {
  getQ, setQ, setCoverRows, coverLuu_, coverCancelPending, coverVeBanLuu_, coverBatDauGhi_, coverLanGhi_, coverLanDang_, setColOrder,
} from './quoteState'
import { freshModel } from './quoteModel'
import { bgDocCols_, bgExportCols_, bgBia_, bgColHm_, bgExportColsOf_, bgCoverParts_, bgNhaThau_ } from './docModel'
import { bgDocCss_, printCss_, bgChu_, bgFontHref_, fitA4_ } from './docCss'

const curNow = () => getState().cur
const pdNow = () => getState().projData || {}
/* Phân quyền N21: QS > Xuất báo giá > Sửa (cấu hình, tờ bìa, diện tích, chốt phiên bản) / Xuất (Excel, In / PDF) */
const noEdit = () => denyQs('export', 'edit')
const noExport = () => denyQs('export', 'export')

/* ---- Cấu hình báo giá theo dự án (projData.bgCfg) ---- */
/* bgCfg của bản nháp đang mở (chưa gộp mặc định công ty) */
export function bgCfgRaw() { return pdNow().bgCfg }
export function bgOptSet(k, v) { if (noEdit()) return; projDataSet_('bgCfg', bgOptNew_(pdNow().bgCfg, k, v)) }
/* Ghi nhiều khoá bgCfg trong 1 lần ({khoá: giá trị}, null = xoá khoá) */
export function bgOptSetMany(m) { if (noEdit()) return; projDataSet_('bgCfg', Object.keys(m).reduce((c, k) => bgOptNew_(c, k, m[k]), pdNow().bgCfg)) }
export function bgToggle(stt) { bgOptSet('an', bgToggleAn_(pdNow().bgCfg, stt)) }
/* trả false khi màu quá nhạt (ô chọn màu phải về lại màu cũ) */
export function bgMauDat(m) {
  const r = bgMauChon_(m)
  if (r.msg) { toast(r.msg); return false }
  bgOptSet('mau', r.value)
  return true
}
export function bgNoiBoDat(on) {
  if (!qsItem('export', 'noibo')) return
  bgOptSet('noiBo', !!on)
  toast(on ? 'Báo giá sẽ in kèm cột nội bộ (giá vốn / lợi nhuận)' : 'Đã ẩn cột nội bộ khỏi báo giá')
}
export function coverTaySet(stt, on) { bgOptSet('tay', coverTayMap_(pdNow().bgCfg, stt, on)) }
export function coverAutoFill() {
  const q = getQ()
  if (!q.cover.rows.length) { toast('Chưa có tờ bìa. Bấm ↻ Nạp mẫu trước.'); return }
  const n = Object.keys(bgOpt_(pdNow().bgCfg).tay).length
  bgOptSet('tay', {})
  toast(n ? ('Đã bỏ ' + n + ' số sửa tay — tờ bìa lấy lại số từ bóc tách') : 'Tờ bìa đang lấy đúng số từ bóc tách')
}
export function bgDotSet(i, j, v) {
  const d = bgOpt_(pdNow().bgCfg).dot.map(x => x.slice()); if (!d[i]) return
  d[i][j] = j === 1 ? (pctIn_(v) || 0) : String(v || '')
  bgOptSet('dot', d)
}
export function bgDotAdd() { const d = bgOpt_(pdNow().bgCfg).dot.map(x => x.slice()); d.push(['Đợt ' + (d.length + 1), 0]); bgOptSet('dot', d) }
export function bgDotDel(i) { const d = bgOpt_(pdNow().bgCfg).dot.map(x => x.slice()); d.splice(i, 1); bgOptSet('dot', d) }

/* ---- Tờ bìa ---- */
function coverRowsOfCur() {
  const q = getQ(); const c = curNow()
  return c && q.cover.maDA === c.maDA ? q.cover.rows : null
}
/* "Sửa tay" bật do sửa chi phí, chờ kết quả lưu: {maDA, ds: [{stt, cu: trạng thái trước khi sửa, lan: lần ghi đầu tiên chứa sửa
   này}]}. Lần ghi `lan` thành công -> chốt các mục lan <= nó (máy chủ đã có số). Lần ghi lỗi mà không còn sửa mới chờ ghi
   -> ô quay về số đã lưu trên máy chủ (coverVeBanLuu_) và trả nhãn tay / tự cộng về như trước khi sửa, CHỈ cho các mục thuộc
   đúng lần ghi lỗi (tu < lan của mục <= lan): mục đã nằm trong lần ghi trước còn đang gửi / đã thành công thì để lần đó quyết. */
let tayCu = { maDA: '', ds: [] }
function coverLuuXong_(ma, ok, lan, conCho, tu = 0) {
  if (tayCu.maDA !== ma || (conCho && !ok)) return // lỗi mà còn sửa chờ ghi: lần ghi sau gửi lại trọn bảng, nó quyết
  const thuoc = x => x.lan <= lan && x.lan > tu
  const xong = tayCu.ds.filter(thuoc)
  tayCu.ds = tayCu.ds.filter(x => !thuoc(x))
  if (ok || !xong.length || !curNow() || curNow().maDA !== ma) return
  let tay = bgOpt_(pdNow().bgCfg).tay; let doi = false
  for (let i = xong.length - 1; i >= 0; i--) { // đi ngược: cùng stt sửa nhiều lần thì trạng thái trước lần sửa ĐẦU thắng
    const x = xong[i]
    if (!!tay[x.stt] !== x.cu) { tay = coverTayMap_({ tay }, x.stt, x.cu); doi = true }
  }
  if (doi) bgOptSet('tay', tay)
}
export function coverEdit(i, field, value) {
  if (noEdit()) return
  const rows = coverRowsOfCur(); if (!rows || !rows[i]) return
  const ma = curNow().maDA
  const nr = rows.slice(); const c = { ...nr[i] }
  c[field] = coverEditVal_(field, value)
  nr[i] = c
  setCoverRows(ma, nr)
  if (field === 'chiPhi') {
    if (tayCu.maDA !== ma) tayCu = { maDA: ma, ds: [] }
    const lan = coverLanGhi_() + 1 // sửa này đi cùng lần ghi kế tiếp
    if (!tayCu.ds.some(x => x.stt === c.stt && x.lan === lan)) tayCu.ds.push({ stt: c.stt, cu: !!bgOpt_(pdNow().bgCfg).tay[c.stt], lan })
    coverTaySet(c.stt, true)
  }
  coverLuu_(coverLuuXong_)
}
export function coverDel(i) {
  if (noEdit()) return
  const rows = coverRowsOfCur(); if (!rows) return
  const nr = rows.slice(); nr.splice(i, 1)
  setCoverRows(curNow().maDA, nr); coverLuu_(coverLuuXong_)
}
export function coverAddBig() {
  if (noEdit()) return
  const rows = coverRowsOfCur(); if (!rows) return
  setCoverRows(curNow().maDA, rows.concat([coverAddBig_(rows)])); coverLuu_(coverLuuXong_)
}
export function coverAddSmall() {
  if (noEdit()) return
  const rows = coverRowsOfCur(); if (!rows) return
  setCoverRows(curNow().maDA, rows.concat([coverAddSmall_(rows)])); coverLuu_(coverLuuXong_)
}
export async function coverReload() {
  if (noEdit()) return
  const ma = curNow() && curNow().maDA; if (!ma) return
  try {
    const cv = (await api.buildCoverFromTemplate(ma)) || []
    if (!curNow() || curNow().maDA !== ma) return
    setCoverRows(ma, cv); toast('Đã nạp mẫu + tự cộng chi phí')
  } catch (e) { toast('Lỗi: ' + e.message) }
}
export async function coverSave() {
  if (noEdit()) return
  const ma = curNow() && curNow().maDA; if (!ma) return
  const rows = coverRowsOfCur() || []
  coverCancelPending()
  // lần tự lưu đang gửi (nếu có) tự quyết các mục của nó; nút Lưu lỗi chỉ hoàn tác mục sửa sau lần đó
  const dang = coverLanDang_(); const lan = coverBatDauGhi_()
  try {
    const cv = await api.saveCover(ma, rows)
    coverLuuXong_(ma, true, lan, false)
    if (!curNow() || curNow().maDA !== ma) return
    setCoverRows(ma, cv || rows); toast('Đã lưu tờ bìa')
  } catch (e) { toast('Lỗi: ' + e.message); coverLuuXong_(ma, false, lan, false, dang); coverVeBanLuu_(ma) }
}
/* Ô thông tin dự án trên tờ bìa (maBaoGia, khachHang, quyMo, tongDT, nhuCau, dtBaoGia, phanKhuc) */
export function coverInfo(field, value) {
  if (noEdit()) return
  const c = curNow(); if (!c) return
  // lỗi: báo rồi ném tiếp để ô nhập giữ chữ vừa gõ (bản gốc không vẽ lại khi lỗi)
  return storeUpdateProject(c.maDA, { [field]: value }).catch(e => { toast('Lỗi: ' + e.message); throw e })
}

/* ---- Bảng tính diện tích (projData.area, dự phòng localStorage qs_area_<maDA>) ---- */
export function areaLoad_(pd) {
  const c = curNow(); if (!c) return {}
  let d = (pd || pdNow()).area
  if (!d || typeof d !== 'object') { try { d = JSON.parse(localStorage.getItem('qs_area_' + c.maDA) || '{}') || {} } catch (e) { d = {} } }
  return d
}
export function areaSet(k, field, val) {
  if (noEdit()) return
  const c = curNow(); if (!c) return
  const d = areaSetVal_(areaLoad_(), k, field, val)
  try { localStorage.setItem('qs_area_' + c.maDA, JSON.stringify(d)) } catch (e) { /* bỏ qua */ }
  projDataSet_('area', d)
}
export function areaApply() {
  const c = curNow(); if (!c) return
  if (noEdit()) return
  const a = areaCompute_(areaLoad_()); const f = areaApplyFields_(a)
  syncProj({ ...c, ...f })
  api.updateProject(c.maDA, f).then(p => { if (p) syncProj(p) }).catch(e => toast('Lỗi: ' + e.message))
  toast('Đã áp DT báo giá ' + a.dtBaoGia + ' m² · DT sử dụng ' + a.dtSuDung + ' m² vào tờ bìa')
}

/* ---- Phiên bản ---- */
/* lyDo: 'chot' | 'pdf' | 'excel'. Trùng nội dung bản cuối thì không lưu thêm. */
export function bgChot(lyDo) {
  if (lyDo === 'chot' && noEdit()) return null
  if (lyDo !== 'chot' && !qsCan('export', 'edit')) return null   // chỉ có quyền Xuất: xuất được nhưng không ghi lịch sử phiên bản
  const m = freshModel()
  const c = m.ctx.cur; if (!c) return null
  // số của phiên bản tính trên bản đủ dữ liệu (m.full), cùng nguồn với bản chụp m.sn (quyền theo hạng mục không làm lệch phiên bản)
  const q = bgTong_(computeQuoteLocal(false, m.full).subtotal, m.full.bgCfg, c.vat, bgVatParts_(m.full))
  const me = getState().me
  const r = bgChotNew_(m.hist, m.sn, c, q, lyDo, (me && (me.hoTen || me.username)) || '')
  if (r.trung) {
    if (lyDo === 'chot') toast('Nội dung chưa đổi so với v' + r.v.ver + ' — không cần chốt thêm')
    return r.v
  }
  projDataSet_('bgHist', r.hist)
  if (lyDo === 'chot') toast('Đã chốt ' + r.v.ma + ' · v' + r.v.ver)
  return r.v
}

/* ---- In / PDF: cửa sổ riêng, CSS tài liệu đã đổi tên, ảnh URL tuyệt đối ---- */
export function printDoc(pages, css) {
  const c = curNow(); if (!c) { toast('Chưa chọn dự án'); return }
  if (noExport()) return
  if (!Array.isArray(pages)) {          // mỗi lần in nội dung mới = 1 phiên bản
    bgChot('pdf')
    const m = freshModel()
    pages = m.pages(); css = bgDocCss_(m.mau, bgChu_(m.ctx.bgCfg))
  }
  // .qsd-to = 1 tờ giấy (printCss_): trang tự thu nhỏ khi giấy máy in nhỏ hơn khổ chọn
  const html = pages.map(pg => '<div class="qsd-to">' + pg.html + '</div>').join('')
  const fm = css ? null : freshModel()
  const pcss = printCss_(css || bgDocCss_(fm.mau, bgChu_(fm.ctx.bgCfg)), bgChu_((pdNow() || {}).bgCfg).kho)
  /* font báo giá (Montserrat / font Google) nạp trong cửa sổ in; chờ font tải xong mới in */
  const bgCfg = (pdNow() || {}).bgCfg
  const bia = bgBia_(bgCfg)
  /* + font chữ logo (chế độ Chỉ tên) nếu khác font báo giá */
  const hrefs = [bgFontHref_(bgChu_(bgCfg).font), bia.logo === 'tao' && bia.taoKieu === 'chu' && bia.lcFont ? bgFontHref_(bia.lcFont) : null,
    bia.tdFont1 ? bgFontHref_(bia.tdFont1) : null, bia.tdHm && bia.tdFont2 ? bgFontHref_(bia.tdFont2) : null,
    ...['ttkFont', 'ttvFont'].map(k => (bgChu_(bgCfg)[k] ? bgFontHref_(bgChu_(bgCfg)[k]) : null))]
    .filter((h, i, a) => h && a.indexOf(h) === i)
  const w = window.open('', '_blank'); if (!w) { toast('Cho phép popup để in/PDF'); return }
  w.document.write('<!doctype html><title>Báo giá — ' + esc(c.ten || '') + '</title>' + hrefs.map(h => '<link rel="stylesheet" href="' + esc(h) + '">').join('') + '<style>' + pcss + '</style><div class="qsd-doc">' + html + '</div>')
  w.document.close()
  // mỗi trang đúng 1 tờ theo khổ in: thu nhỏ trang nhiều chữ cho vừa (cùng cách bản xem trước) rồi mới in
  const go = () => { try { fitA4_(w.document.querySelector('.qsd-doc'), null) } catch (e) { /* bỏ qua */ } w.focus(); w.print() }
  setTimeout(() => { try { w.document.fonts.ready.then(go, go) } catch (e) { go() } }, 400)
}

/* ---- Xuất Excel (doExport 'xlsx'); 'pdf' = printDoc. Trả 'gia' khi người dùng muốn cập nhật giá trước. ---- */
let dangXuat = false
export async function doExport(fmt, lech) {
  if (noExport()) return null
  const c0 = curNow(); if (!c0) { toast('Chưa chọn dự án'); return null }
  /* File xuất lấy giá ĐANG LƯU TRÊN DÒNG: danh mục đã đổi giá mà dòng chưa cập nhật thì hỏi trước */
  if (lech && lech.length) {
    const tl = await qsConfirm({ title: lech.length + ' dòng đang dùng giá cũ', ok: 'Vẫn xuất', huy: 'Để tôi cập nhật trước',
      note: 'Danh mục sản phẩm đã đổi giá nhưng các dòng dưới đây trong dự án vẫn giữ giá lúc thêm. Xuất bây giờ thì file ra GIÁ CŨ.',
      dong: lech.slice(0, 30).map(x => (x.l.ten || '') + (qsItem('export', 'giaNCC') ? ': ' + money(x.cu) + ' → ' + money(x.von) : '')) })
    if (!tl) return 'gia'
  }
  if (dangXuat) { toast('Đang xuất, vui lòng chờ…'); return null }
  if (fmt === 'pdf') { toast('Đang mở bản in…'); printDoc(); return null }
  const ma0 = c0.maDA
  dangXuat = true; setQ({ exporting: true })
  try {
    let m = freshModel()
    const cols = m.ctx && exportCols_(m)
    /* hạng mục đã chọn mà bị ẩn (quyền theo hạng mục) nhưng có mục con được xem: gửi mã hạng mục của các dòng xem được bên dưới */
    const nodes = [], dongXem = m.ctx.lines || []
    bgSelCodes_(m.ctx).forEach(k => {
      if (lineVisible('export', k)) { if (nodes.indexOf(k) < 0) nodes.push(k); return }
      dongXem.forEach(l => { const c = String(l.nhom || ''); if ((c === k || c.indexOf(k + '.') === 0) && nodes.indexOf(c) < 0) nodes.push(c) })
    })
    // Phần thô gửi kèm để file Excel có sheet "3.1 Phần thô"; giá nhà thầu chỉ gửi khi bật "xuất kèm cột nội bộ"
    let pt = bgPTSecs_(m.ctx)
    if (!bgNhaThau_(m.ctx.bgCfg)) pt = pt.map(sec => ({ ...sec, items: sec.items.map(it => { const o = { ...it }; delete o.dgnt; delete o.ttnt; return o }) }))
    // file Excel đọc tờ bìa ĐÃ LƯU -> lưu đúng số đang hiện (kể cả số tự cộng từ bóc tách) trước khi xuất.
    // Lưu trọn tờ bìa với số tính trên bản đủ dữ liệu (m.full): quyền theo hạng mục không làm mất mục / đổi số đã lưu
    const rows = m.full.cover || []
    let chiPhiBia = null
    if (rows.length && !qsCan('export', 'edit')) {
      // chỉ có quyền Xuất: không lưu tờ bìa (máy chủ trả 403), gửi số mục lá đang hiện kèm lệnh xuất
      const cc = coverCosts(m.full)
      chiPhiBia = {}
      rows.forEach(r => { if (!coverHasChild(rows, r.stt) && !cc.an[r.stt]) chiPhiBia[r.stt] = cc.cost[r.stt] })
    } else if (rows.length) {
      const cc = coverCosts(m.full)
      const nr = rows.map(r => (coverHasChild(rows, r.stt) || cc.an[r.stt] ? r : { ...r, chiPhi: cc.cost[r.stt] }))   // mục bị ẩn chi phí: gửi nguyên (máy chủ giữ số đang lưu)
      coverCancelPending()
      // như coverSave: lưu lỗi -> hoàn tác nhãn tay của mục thuộc lần này, ô về bản đã lưu, rồi ném tiếp để báo lỗi
      const dang = coverLanDang_(); const lan = coverBatDauGhi_()
      let cv
      try { cv = await api.saveCover(ma0, nr) } catch (e) { coverLuuXong_(ma0, false, lan, false, dang); coverVeBanLuu_(ma0); throw e }
      coverLuuXong_(ma0, true, lan, false)
      if (!curNow() || curNow().maDA !== ma0) { toast('Đã đổi dự án trong lúc xuất — huỷ lần xuất này'); return null }
      setCoverRows(ma0, cv || nr)
      m = freshModel()
    }
    const anMap = bgAn_(m.ctx.bgCfg)
    // mục tờ bìa của hạng mục bị ẩn (quyền theo hạng mục): máy chủ đã bỏ khi đọc / dựng tờ bìa (quotations/cover_scope.go), không gửi thêm
    const an = Object.keys(anMap).filter(k => anMap[k])
    const o = bgOpt_(m.ctx.bgCfg)
    const t = bgTong_(bgSub_(m.ctx), m.ctx.bgCfg, m.ctx.cur.vat, bgVatParts_(m.ctx))
    const tong = [['Cộng (chưa VAT)', t.sub]]
    if (t.ck) tong.push(['Chiết khấu' + (o.ckKieu === 'pct' ? ' ' + o.ck + '%' : ''), -t.ck], ['Sau chiết khấu', t.sau])
    tong.push(['VAT ' + t.vatNhan, t.vat], ['TỔNG THANH TOÁN', t.total])
    /* opts (M8.1, M8.2, M8.3): bố cục tờ bìa, công ty, tổng kết lấy đúng từ các hàm của bản xem trước (bgOrg_, bgTongKetData_
       trên cùng tổng t) nên chữ / số trong Excel trùng trang in */
    const org = bgOrg_(m.ctx.congTy, m.ctx.bgOrg)
    const opts = {
      coverMau: m.ui.coverMau === 'm1' ? 'm1' : 'm2',
      org: { ten: org.ten, logo: logoXuat_(org.logo), lines: org.lines },
      tongKet: bgTongKetData_(t, m.ctx.bgCfg, getState().me),
      soLai: bgSoLaiOn_(m.ctx.bgCfg),   // đánh số lại liên tục các mục đang hiện trên tờ bìa (coverSoLai_)
    }
    /* VAT theo hạng mục: khối tổng tờ bìa (cùng số với bản xem trước) + % của từng hạng mục cho sheet hạng mục */
    const CP = bgCoverParts_(coverCosts(m.ctx), m.ctx, 'm2')
    if (CP.T) opts.vatBia = { nhan: CP.T.vatNhan, vat: CP.T.vat, ck: CP.T.ck || 0, ckNhan: o.ckKieu === 'pct' ? o.ck + '%' : '', sau: CP.T.sau, tong: CP.T.total }
    if (chiPhiBia) opts.chiPhiBia = chiPhiBia
    /* dòng mã như bản in (docModel t3); xuất xong mới chốt phiên bản nên nội dung mới ghi sẵn "đã chốt" khi tài khoản được chốt */
    const v = m.ver
    if (v) opts.ma = [v.ma, v.trung || !qsCan('export', 'edit') ? v.nhan : 'v' + v.ver + ' (đã chốt)', 'Ngày ' + fmtVN_(o.ngay)].filter(Boolean).join(' · ')
    opts.tenHm = {}
    bgLines_(m.ctx).forEach(l => { const k = String(l.nhom || '').trim(); const ten = k && nodeName(k); if (ten) opts.tenHm[k] = ten })
    const vatHm = {}
    bgLines_(m.ctx).forEach(l => { const k = String(l.nhom || '').trim(); if (k && vatHm[k] == null) vatHm[k] = vatOf_(m.ctx, k) })
    opts.vatHm = vatHm
    /* cột riêng từng hạng mục (bgCfg.colHm): {mã hạng mục: cột Excel của hạng mục đó} - máy chủ dùng cho sheet của hạng mục */
    const hm = bgColHm_(m.ctx.bgCfg)
    const hmXem = Object.keys(hm).filter(code => lineVisible('export', code))   // không gửi cột riêng của hạng mục bị ẩn
    if (hmXem.length) { opts.colsHm = {}; hmXem.forEach(code => { opts.colsHm[code] = bgExportColsOf_(m.ctx, m.ui, code) }) }
    const r = await exportBaoGiaOpts(ma0, cols, 'xlsx', nodes, pt, an, tong, org.ten, opts)
    saveBase64(r)
    if (curNow() && curNow().maDA === ma0) bgChot('excel')       // chỉ ghi phiên bản khi file đã xuất xong
    toast('Đã xuất Excel · ' + cols.length + ' cột' + (nodes.length ? (' · ' + nodes.length + ' hạng mục') : '') + (pt.length ? ' · kèm phần thô' : ''))
    return r
  } catch (e) {
    toast('Lỗi: ' + e.message)
    return null
  } finally { dangXuat = false; setQ({ exporting: false }) }
}
/* bgExportCols_: cột của file = chip cột đang bật của Bóc tách (bỏ cột nội bộ khi chưa bật "xuất kèm") */
function exportCols_(m) { return bgExportCols_(m.ctx, m.ui) }

/* ---- Thông tin công ty trên báo giá (projData.bgOrg, lưu theo công ty) ---- */
export async function bgOrgEdit() {
  const S = getState()
  if (!isAdminRole_(S.me)) { toast('Chỉ Admin sửa được thông tin công ty trên báo giá'); return }
  const o = (S.projData && S.projData.bgOrg) || {}; const ct = S.congTy || {}
  const r = await qsAsk({ title: 'Thông tin công ty trên báo giá', ok: 'Lưu', required: false,
    note: 'Áp dụng cho mọi báo giá của công ty. Ô nào để trống thì không in.', fields: [
      { key: 'ten', label: 'Tên hiển thị', value: o.ten || ct.ten || '' },
      { key: 'logo', label: 'Link logo (để trống = logo của công ty)', value: o.logo || '', placeholder: ct.logoUrl || 'https://…' },
      { key: 'diaChi', label: 'Địa chỉ', value: o.diaChi || '' },
      { key: 'sdt', label: 'Điện thoại', value: o.sdt || ct.sdt || '' },
      { key: 'email', label: 'Email', value: o.email || ct.email || '' },
      { key: 'web', label: 'Website', value: o.web || '' },
      { key: 'xuong', label: 'Dòng thêm (xưởng, MST…)', value: o.xuong || '' }] })
  if (!r) return
  const v = {}
  ;['ten', 'logo', 'diaChi', 'sdt', 'email', 'web', 'xuong'].forEach(k => { const x = String(r[k] == null ? '' : r[k]).trim(); if (x) v[k] = x })
  projDataSet_('bgOrg', v); toast('Đã lưu — áp dụng cho mọi báo giá của công ty')
}

/* ---- Kéo đổi chỗ cột trên trang xem trước (bgColDrop) ---- */
export function bgColDrop(from, k) {
  if (!from || from === k) return
  const m = freshModel()
  const ord = bgDocCols_(m.ctx, m.ui).map(c => c[0]).filter(x => x !== from)
  let i = ord.indexOf(k); if (i < 0) i = ord.length
  ord.splice(i, 0, from)
  // cột không được xem (quyền mục nhỏ, hoặc bị bỏ ở mọi hạng mục đang xuất) giữ chỗ trong thứ tự đã lưu
  const cu = getQ().bgColOrder || []
  const anHm = bgDocCols_(m.ctx, m.ui, []).map(c => c[0]).filter(x => ord.indexOf(x) < 0 && x !== from)
  setColOrder(ord.concat(cu.filter(x => ord.indexOf(x) < 0 && (!allowedCols('export', [x]).length || anHm.indexOf(x) >= 0))))
}

/* ---- So sánh 1 phiên bản với hiện tại (bgHistDiff_) ---- */
export function bgHistDiff(ver) {
  const S = getState()
  const v = bgHist_(S.projData).filter(x => x.ver === ver)[0]; if (!v || !v.snap) return
  const m = freshModel()
  const cu = m.sn
  // tổng so với v.tong (tính trên đủ dữ liệu) -> cùng nguồn m.full; danh sách dòng chỉ gồm hạng mục xem được
  const cq = bgTong_(computeQuoteLocal(false, m.full).subtotal, m.full.bgCfg, m.full.cur.vat, bgVatParts_(m.full))
  // chỉ so các cột được xem ở tab Xuất báo giá (quyền mục nhỏ)
  const okSl = qsItem('export', 'soLuong'), okDg = qsItem('export', 'donGiaCK'), okTT = qsItem('export', 'thanhTien')
  const tienL = l => (okTT ? ' — ' + money(ttBan_(l)) + ' đ' : '')
  const key = l => l.lineId || ((l.maSP || '') + '|' + (l.ten || '') + '|' + (l.tang || ''))
  const A = {}; const B = {}
  visibleLines('export', v.snap.lines).forEach(l => { A[key(l)] = l }); visibleLines('export', cu.lines).forEach(l => { B[key(l)] = l })
  const them = []; const bo = []; const doi = []
  Object.keys(B).forEach(k => {
    if (!A[k]) them.push(B[k])
    else {
      const a = A[k]; const b = B[k]; const ds = []
      if (okSl && (Number(a.soLuong) || 0) !== (Number(b.soLuong) || 0)) ds.push('SL ' + (a.soLuong || 0) + ' → ' + (b.soLuong || 0))
      if (okDg && donGiaCK_(a) !== donGiaCK_(b)) ds.push('đơn giá ' + money(donGiaCK_(a)) + ' → ' + money(donGiaCK_(b)))
      if (ds.length) doi.push({ l: b, ds, tien: ttBan_(b) - ttBan_(a) })
    }
  })
  Object.keys(A).forEach(k => { if (!B[k]) bo.push(A[k]) })
  const dong = [].concat(
    them.map(l => '＋ ' + (l.ten || '') + tienL(l)),
    bo.map(l => '－ ' + (l.ten || '') + tienL(l)),
    doi.map(x => '± ' + (x.l.ten || '') + ': ' + x.ds.join(', ') + (okTT ? ' (' + (x.tien > 0 ? '+' : '') + money(x.tien) + ' đ)' : '')))
  // tổng phiên bản bị ẩn theo người tạo (_an): không hiện tổng và chênh lệch (tránh suy ra giá dòng bị ẩn)
  const an = bgHistAnTong_(v)
  const d = cq.total - v.tong
  qsConfirm({ chiBao: true, nguyHiem: false, title: 'v' + v.ver + ' → hiện tại' + (an ? '' : ': ' + (d > 0 ? '+' : '') + money(d) + ' đ'),
    note: (an ? 'Không hiện tổng v' + v.ver + ' (có dòng bạn chưa được cấp quyền xem giá)' : 'Tổng v' + v.ver + ': ' + money(v.tong) + ' đ')
      + ' · hiện tại: ' + money(cq.total) + ' đ\n'
      + them.length + ' dòng thêm · ' + bo.length + ' dòng bỏ · ' + doi.length + ' dòng đổi số lượng / giá'
      + (dong.length ? '' : '\nKhông khác nhau về dòng hàng (có thể khác tờ bìa / điều khoản).'),
    dong })
}

