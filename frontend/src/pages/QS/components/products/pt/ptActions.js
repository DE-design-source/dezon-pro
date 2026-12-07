/* Thao tác trên bảng công tác của Danh sách SP (port PUB/phantho.js:663-719 ctFav_ / ctFavBulk_ / ctDuyet_ / ctDelete_ / ctDuyetBulk_ /
   ctBulkEditRun_ / ctDeleteBulk_; PUB/sanpham.js:1209-1254 ptOvrSave / ptResetOvr_ / ptBulkAdd_, 1309-1323 ptExportXlsx).
   Ghi CSDL qua useCongTac (congTacActions: gọi API, kiểm kết quả, nạp lại cache); chữ thông báo giữ như bản gốc. */
import { congTacActions } from '../../../state/useCongTac'
import { ctOf_, ctKhoa_, ctKhoaXoa_, ctKhoaXoaMsg_, CT_KHOA_SUA_MSG, ptBase_, ptOvrSet_, ctThuTuIn_, ptEdit, ptCanEditF_, ptGiaCsdl_ } from '../../../lib/phantho.js'
import { ptN, ptMoneyN_ } from '../../../lib/format.js'
import { ctExportXlsx } from '../../../api/qsApi'
import { getState } from '../../../state/store'
import { qsToast, qsConfirm } from '../../common/dialogs'
import { setU } from '../list/spStore'
import { ctPatchOf_, CT_BULK_F, ptOvrAll_, ptOvrSave_, ptOvrClear_, ptAddFromLib_ } from './ptCore'
import { ptXlsRows_, ptColLock_ } from './ptModel'
import { setP } from './ptStore'

const msg = e => String((e && e.message) || e)
const isAuth = e => !!(e && e.name === 'QsAuthError')
const clearSel = () => setU({ sel: {} })
const ctIds = rows => rows.map(r => { const c = ctOf_(r.a); return c && c.id }).filter(Boolean)

/* Phần cần gửi khi sửa 1 trường của công tác CSDL (chỉ khoá đổi). Giá dòng 'item' tính lại đúng như ptEdit của Bóc tách:
   Giá cost / CK nhà thầu -> Giá đại lý; gõ Giá đại lý -> tính lại CK nhà thầu; Giá đại lý / %LN mục tiêu -> Đơn giá (MROUND 1000);
   gõ Đơn giá -> tính lại %LN mục tiêu. Khoá bị bỏ quyền sửa không gửi (máy chủ giữ số đang lưu).
   Trả { patch, loi }: loi khác rỗng = không gửi được (CK nhà thầu tính ra ngoài 0..100), %LN tính ra âm gửi rỗng. */
const CT_GIA_K = ['giaNCC', 'ckNT', 'dgnt', 'mkPct', 'dg', 'ckKH']
const CT_TIEN_F = { giaNCC: 1, dgnt: 1, dg: 1 }
const CT_SO_F = { kl: 1, dt: 1, hs: 1, ckNT: 1, mkPct: 1, ckKH: 1 }
const rong_ = v => (v == null ? '' : v)
export function ctEditPatch_(r, f, raw) {
  const c = ctOf_(r.a) || {}
  raw = String(raw == null ? '' : raw).trim()
  if (ctKhoa_(c, f)) return { patch: {}, loi: CT_KHOA_SUA_MSG }   // quyền theo người tạo: trường bị ẩn / bị khoá
  if (r.sec.mode === 'item' && CT_GIA_K.indexOf(f) >= 0) {
    const it = {}
    CT_GIA_K.forEach(k => { it[k] = rong_(c[k]) })
    const truoc = { ...it }
    ptEdit([{ mode: 'item', items: [it] }], 0, 0, f, raw)
    const patch = {}
    CT_GIA_K.forEach(k => {
      if (k === f) patch[k] = it[k]
      else if (String(rong_(it[k])) !== String(truoc[k]) && !ptColLock_(k) && !ctKhoa_(c, k)) patch[k] = it[k]   // ẩn / khoá theo người tạo: không gửi
    })
    return { patch, loi: ptGiaCsdl_(patch, f) }
  }
  const v = CT_TIEN_F[f] ? (raw === '' ? '' : ptMoneyN_(raw)) : (CT_SO_F[f] ? (raw === '' ? '' : ptN(raw)) : raw)
  return { patch: { [f]: v }, loi: '' }
}

export async function ctFav_(id, on) {
  try { await congTacActions.ctFav([id], !!on); qsToast(on ? 'Đã thêm vào công tác yêu thích' : 'Đã bỏ khỏi công tác yêu thích') }
  catch (e) { if (!isAuth(e)) qsToast('Lỗi: ' + msg(e)) }
}
export async function ctFavBulk_(rows, on) {
  const ids = ctIds(rows)
  if (!ids.length) { qsToast('Chỉ đánh dấu được công tác đã lưu trong cơ sở dữ liệu'); return }
  // ctFav nhiều dòng đã tự nạp lại danh sách; 1 dòng thì nạp lại ở đây cho giống bản gốc
  try { await congTacActions.ctFav(ids, !!on); clearSel(); if (ids.length < 2) await congTacActions.ctReload(); qsToast((on ? 'Đã thêm ' : 'Đã bỏ ') + ids.length + ' công tác yêu thích') }
  catch (e) { if (!isAuth(e)) qsToast('Lỗi: ' + msg(e)) }
}
export async function ctDuyet_(id, on) {
  try { await congTacActions.ctDuyet([id], !!on); qsToast(on ? 'Đã duyệt công tác' : 'Đã bỏ duyệt') }
  catch (e) { if (!isAuth(e)) qsToast('Lỗi: ' + msg(e)) }
}
export async function ctDelete_(id, ten, c) {
  if (ctKhoaXoa_(c)) { qsToast(ctKhoaXoaMsg_(c)); return }
  if (!await qsConfirm('Xoá công tác "' + ten + '" khỏi cơ sở dữ liệu?')) return
  try { await congTacActions.ctDelete([id]); qsToast('Đã xoá công tác') }
  catch (e) { if (!isAuth(e)) qsToast('Lỗi: ' + msg(e)) }
}
export async function ctDuyetBulk_(rows, on) {
  const ids = ctIds(rows)
  if (!ids.length) { qsToast('Chỉ duyệt được công tác đã lưu trong cơ sở dữ liệu'); return }
  try { const nD = await congTacActions.ctDuyet(ids, !!on); clearSel(); qsToast((on ? 'Đã duyệt ' : 'Đã bỏ duyệt ') + (nD || ids.length) + ' công tác') }
  catch (e) { if (!isAuth(e)) qsToast('Lỗi: ' + msg(e)) }
}
export async function ctBulkEditRun_(rows, f, val) {
  rows = rows.filter(r => ctOf_(r.a))
  if (!rows.length) { qsToast('Chỉ sửa được công tác đã lưu trong cơ sở dữ liệu'); return }
  const def = CT_BULK_F.filter(x => x[0] === f)[0]; if (!def) return
  val = String(val == null ? '' : val).trim()
  if (val === '') { qsToast('Nhập giá trị mới'); return }
  // trường số / giá chỉ áp cho công tác có trường đó theo kiểu hạng mục
  if (CT_TIEN_F[f] || CT_SO_F[f]) rows = rows.filter(r => ptCanEditF_(r.sec, f))
  if (!rows.length) { qsToast('"' + def[1] + '" không dùng cho các công tác đã chọn'); return }
  if (!await qsConfirm('Đặt "' + def[1] + '" = "' + val + '" cho ' + rows.length + ' công tác đã chọn?')) return
  let ok = 0, err = '', bo = 0, loiBo = ''
  for (let i = 0; i < rows.length; i++) {
    const c = ctOf_(rows[i].a)
    const { patch, loi } = ctEditPatch_(rows[i], f, val)
    if (loi) { bo++; loiBo = loi; continue }
    try { await congTacActions.ctUpdate(c.id, patch); ok++ }
    catch (e) { if (isAuth(e)) return; err = msg(e) }
  }
  clearSel(); await congTacActions.ctReload()
  const boTx = bo ? ('bỏ qua ' + bo + ' công tác (' + loiBo + ')') : ''
  if (ok) qsToast('Đã sửa ' + ok + ' công tác' + (boTx ? ' · ' + boTx : '') + (err ? (' · lỗi: ' + err) : ''))
  else qsToast(err ? ('Lỗi: ' + err + (boTx ? ' · ' + boTx : '')) : ('Không sửa công tác nào: ' + boTx))
}
export async function ctDeleteBulk_(rows) {
  const db = rows.filter(r => ctOf_(r.a))
  if (!db.length) { qsToast('Chỉ xoá được công tác đã lưu trong cơ sở dữ liệu'); return }
  // quyền theo người tạo: công tác có "_an" / "_khoa" định danh không xoá được, bỏ khỏi lần xoá
  const ids = ctIds(db.filter(r => !ctKhoaXoa_(ctOf_(r.a))))
  const bo = db.length - ids.length
  if (!ids.length) { qsToast(ctKhoaXoaMsg_(ctOf_(db[0].a))); return }
  if (!await qsConfirm('Xoá ' + ids.length + ' công tác khỏi cơ sở dữ liệu?' + (bo ? ' Bỏ qua ' + bo + ' công tác do người khác tạo mà bạn chưa được cấp quyền xoá.' : ''))) return
  try { const nX = await congTacActions.ctDelete(ids); clearSel(); qsToast('Đã xoá ' + (nX || ids.length) + ' công tác') }
  catch (e) { if (!isAuth(e)) qsToast('Lỗi: ' + msg(e)) }
}

/* Ô Thứ tự (M5.3): chỉ công tác CSDL; số nguyên không âm, gửi kèm đủ trường (ctPatchOf_). Máy chủ bỏ duyệt khi sửa. */
async function ctThuTuSave_(r, raw) {
  const c = ctOf_(r.a)
  if (!c) { qsToast('Chỉ sửa được thứ tự của công tác đã lưu trong cơ sở dữ liệu'); return false }
  if (ctKhoa_(c, 'thuTu')) { qsToast(CT_KHOA_SUA_MSG); return false }
  const v = ctThuTuIn_(raw)
  if (v === '' || v === null) { qsToast('Thứ tự phải là số nguyên không âm'); return false }
  const patch = ctPatchOf_(c); patch.thuTu = v
  try { await congTacActions.ctUpdate(c.id, patch) }
  catch (x) { if (!isAuth(x)) qsToast('Lỗi lưu: ' + msg(x)); return false }
  qsToast('Đã lưu thứ tự ' + v + ' — thư viện sắp lại theo số này')
  return true
}
/* Sửa 1 ô của bảng ở chế độ Edit (ptOvrSave): công tác CSDL -> lưu thẳng; bản dựng sẵn -> giá sửa tay qs_ptovr.
   Trả true nếu đã lưu, false nếu lỗi (ô trả lại giá trị cũ). */
export async function ptOvrSave(r, e, raw) {
  const f = e.f
  raw = String(raw || '').trim()
  if (f === 'thuTu') return ctThuTuSave_(r, raw)
  const c = ctOf_(r.a)
  if (c) {                                   // công tác trong CSDL -> lưu thẳng, chỉ gửi các khoá đổi
    const { patch, loi } = ctEditPatch_(r, f, raw)
    if (loi) { qsToast(loi); return false }
    try { await congTacActions.ctUpdate(c.id, patch) }
    catch (x) { if (!isAuth(x)) qsToast('Lỗi lưu: ' + msg(x)); return false }
    qsToast('Đã lưu vào cơ sở dữ liệu')
    return true
  }
  const v = e.money ? (raw === '' ? '' : ptMoneyN_(raw)) : (['kl', 'dt', 'hs'].indexOf(f) >= 0 ? (raw === '' ? '' : ptN(raw)) : raw)
  const U = ptOvrAll_()
  const base = ptBase_(r.sec, r.a, f)
  if (v === '' || String(v) === String(base)) ptOvrSet_(U, r.sec, r.a, f, '')   // trùng giá gốc -> bỏ phần sửa
  else ptOvrSet_(U, r.sec, r.a, f, v)
  ptOvrSave_(U)
  setP(s => ({ ovrVer: s.ovrVer + 1 }))
  qsToast('Đã lưu — giá này dùng cho cả thư viện và khi thêm vào bảng')
  return true
}
export async function ptResetOvr_() {
  const n = Object.keys(ptOvrAll_()).length
  if (!n) { qsToast('Chưa có công tác nào bị sửa'); return }
  if (!await qsConfirm('Trả ' + n + ' công tác đã sửa về đúng bảng giá gốc?')) return
  ptOvrClear_()
  setP(s => ({ ovrVer: s.ovrVer + 1 }))
  qsToast('Đã trả về bảng giá gốc')
}
/* ＋ trên 1 dòng / nút "Thêm vào bảng khái toán" của popup (ptAddFromLib không quiet) */
export function ptAddOne_(tpl, r) {
  if (ptAddFromLib_(tpl, [[r.si, r.ii]]) > 0) qsToast('Đã thêm: ' + String(r.a[0]).split('\n')[0])
}
export function ptBulkAdd_(tpl, rows) {
  if (!rows.length) return
  if (ptAddFromLib_(tpl, rows.map(r => [r.si, r.ii])) < 0) return
  clearSel()
  qsToast('Đã thêm ' + rows.length + ' công tác vào bảng khái toán')
}
/* Tải Excel công tác: có chọn -> chỉ dòng đã chọn, không -> cả danh sách đang lọc. Đủ cột như bảng, nhập lại được ở Nhập dữ liệu;
   máy chủ đọc lại công tác CSDL và bỏ cột giá không được xem. */
export async function ptExportXlsx(rowsIn) {
  const rows = ptXlsRows_(rowsIn, getState().projData)
  if (!rows.length) { qsToast('Không có công tác nào để tải'); return }
  try {
    const r = await ctExportXlsx(rows)
    const n = (r && r.rowCount != null) ? r.rowCount : rows.length
    qsToast('Đã tải ' + n + ' công tác ra Excel')
  } catch (e) { if (!isAuth(e)) qsToast('Không tải được Excel: ' + msg(e)) }
}
