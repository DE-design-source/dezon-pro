/* Thao tác trên dự án / bản nháp dùng chung cho Bảng điều khiển, băng dự án (#pcard) và hộp Thông tin dự án.
   Port: pickProject / removeProject / projInfoModal / renameDraft / rnSave_ / draftNameEdit_ / addDraftForCur /
   saveProjectShared / saveDraftInfo / saveProgress (PUB/app.js:2160-2349) · doCreate (app.js:450-462) ·
   dezonSet_ / addDraft / removeProjectGroup / dupDo_ (PUB/dash.js:21-39, 92-112, 129-140).
   Hộp thoại riêng của phần này (Thông tin dự án, Nhân bản, Đổi tên, Tạo dự án) mở qua openProjDlg(); <ProjectDialogs/> vẽ. */
import { useSyncExternalStore } from 'react'
import * as api from '../../api/qsApi'
import { uploadRaw } from '../../api/files'
import { getState, selectProject, showTab, reloadProjects, isSharedMa, ownProjs, SHARE_RO_MSG } from '../../state/store'
import { createProject, updateProject, deleteProject, duplicateProject } from '../../state/qsGuard'
import { denyQs, qsCanOwn } from '../../state/qsAccess'
import { itemOff } from './itemAccess'
import { qsToast as toast, qsConfirm, qsAsk } from '../common/dialogs'
import { projectGroups, projGroupOf_, currentGroup, addDraftPayload_, dezonHost_, dezonUrl_, sameNameGroups_, projNameKey_ } from '../../lib/dashModel.js'

/* ---------- Hộp thoại của phần dự án: {kind: 'info'|'dup'|'rename'|'create', maDA} hoặc null ---------- */
let dlg = null
const subs = new Set()
function emit(v) { dlg = v; subs.forEach(fn => fn()) }
/* Phân quyền N21 (QS > Dự án): tạo / nhân bản = Thêm, đổi tên = Sửa; bị chặn thì báo và không mở hộp thoại */
const DLG_ACT = { create: 'create', dup: 'create', rename: 'edit' }
const noDuan = a => denyQs('duan', a)
/* Thao tác trên dự án maDA (không nhất thiết là dự án đang mở): dự án chung (Dezon, công ty khác) chỉ xem -> báo và chặn;
   dự án của mình xét quyền QS > Dự án, không xét dự án đang mở (đang mở dự án Dezon vẫn sửa được dự án của mình) */
function noProj(a, maDA) {
  if (isSharedMa(maDA)) { toast(SHARE_RO_MSG); return true }
  return qsCanOwn('duan', a) ? false : noDuan(a)
}
/* Cả nhóm bản nháp của dự án mã key có bản nháp của Dezon (nhóm theo tên có thể lẫn): chặn như noProj */
const noGroup = (a, g) => (g && g.drafts.some(d => isSharedMa(d.maDA)) ? noProj(a, g.drafts.find(d => isSharedMa(d.maDA)).maDA) : noProj(a))
export function openProjDlg(kind, maDA) { if (DLG_ACT[kind] && noProj(DLG_ACT[kind], maDA)) return; emit({ kind, maDA: maDA || '', id: Date.now() }) }
export function closeProjDlg(kind) { if (dlg && (!kind || dlg.kind === kind)) emit(null) }
export function useProjDlg() {
  return useSyncExternalStore(fn => { subs.add(fn); return () => subs.delete(fn) }, () => dlg, () => dlg)
}

/* Phiếu IT #82: tên mới trùng / gần giống dự án đã có -> hỏi trước (cùng tên = thành thêm 1 bản nháp của dự án đó).
   except = tên cũ của chính dự án khi đổi tên. true = được lưu tiếp */
async function confirmName_(ten, except) {
  const same = sameNameGroups_(ownProjs(getState().projects), ten, except)
  const gs = same.exact ? [same.exact] : same.similar
  if (!gs.length) return true
  return qsConfirm((same.exact ? 'Đã có dự án cùng tên "' + same.exact.name + '" (' + same.exact.drafts.length + ' bản nháp).'
    : 'Đã có dự án tên gần giống:\n' + gs.slice(0, 5).map(g => '- ' + g.name).join('\n')) +
    '\n\n' + (except != null ? 'Vẫn đổi tên thành "' : 'Vẫn lưu "') + String(ten).trim() + '"?')
}

const errMsg = e => (e && e.message) || String(e)
const isAuth = e => e && e.name === 'QsAuthError'

/* Nút "Dùng": mở bản nháp rồi sang Bóc tách */
export async function pickProject(maDA) {
  if (!(await selectProject(maDA))) return
  showTab('boc')
}

/* Popup Thông tin dự án: mở bản nháp đó trước (như projInfoModal) */
export async function projInfoModal(maDA) {
  if (itemOff('duan', 'info')) { toast('Bạn chưa được cấp quyền Xem ở QS > Dự án > Thông tin dự án'); return }   // N21 cấp 4
  if (!(await selectProject(maDA))) return
  openProjDlg('info', maDA)
}

/* Chip link bài dự án trên dezon.vn */
export async function dezonSet_(maDA) {
  if (noProj('edit', maDA)) return
  maDA = String(maDA || '')
  const S = getState()
  const p = (S.projects || []).filter(x => x.maDA === maDA)[0] || ((S.cur && S.cur.maDA === maDA) ? S.cur : null)
  if (!p) { toast('Không tìm thấy dự án'); return }
  let v = await qsAsk({
    title: 'Link bài dự án trên dezon.vn', label: 'Dán link (để trống = bỏ link)', required: false,
    value: p.linkDezon || 'https://dezon.vn/', placeholder: 'https://dezon.vn/du-an/…', ok: 'Lưu link',
  })
  if (v == null) return
  v = String(v && v.v != null ? v.v : v).trim()
  if (v && !/^https?:\/\//i.test(v)) v = 'https://' + v
  if (v && !/(^|\.)dezon\.vn$/i.test(dezonHost_(v)) && !(await qsConfirm('Link này không thuộc dezon.vn:\n' + v + '\n\nVẫn lưu?'))) return
  try {
    await updateProject(maDA, { linkDezon: v })
    toast(v ? 'Đã gắn link Dezon cho dự án' : 'Đã bỏ link Dezon')
  } catch (e) { if (!isAuth(e)) toast('Lỗi lưu link: ' + errMsg(e)) }
}

/* Thêm 1 bản nháp cho dự án có bản nháp mã key (nút "Thêm bản nháp" trên thẻ dự án) */
export async function addDraft(key) {
  const g = projGroupOf_(ownProjs(getState().projects), key)
  if (noGroup('create', g)) return
  if (!g) { toast('Không tìm thấy dự án này — bấm F5 tải lại trang'); return }
  try {
    await createProject(addDraftPayload_(g))
    toast('Đã thêm bản nháp mới cho "' + g.name + '"')
  } catch (e) { if (!isAuth(e)) toast('Lỗi thêm bản nháp: ' + errMsg(e)) }
}

/* Thêm bản nháp cho dự án đang mở (trong hộp Thông tin dự án) */
export async function addDraftForCur() {
  const S = getState()
  if (noProj('create', S.cur && S.cur.maDA)) return
  const gr = currentGroup(ownProjs(S.projects), S.cur); if (!gr) return
  try {
    await createProject({ ten: gr.name, khachHang: S.cur.khachHang, sdt: S.cur.sdt, diaChi: S.cur.diaChi, vat: Number(S.cur.vat) || 0 })
    toast('Đã thêm bản nháp mới')
  } catch (e) { if (!isAuth(e)) toast('Lỗi: ' + errMsg(e)) }
}

/* Xoá 1 bản nháp */
export async function removeProject(maDA) {
  if (noProj('delete', maDA)) return
  if (!(await qsConfirm('Xoá bản nháp này?'))) return
  try { await deleteProject(maDA) } catch (e) { if (!isAuth(e)) toast('Lỗi xoá bản nháp: ' + errMsg(e)); return }
  closeProjDlg()
  toast('Đã xoá bản nháp')
}

/* Xoá NHANH cả dự án (mọi bản nháp): nút thùng rác ở góc thẻ dự án */
export async function removeProjectGroup(key) {
  const g = projGroupOf_(ownProjs(getState().projects), key)
  if (noGroup('delete', g)) return
  if (!g) { toast('Không tìm thấy dự án này — bấm F5 tải lại trang'); return }
  const n = g.drafts.length
  if (!(await qsConfirm('Xoá cả dự án "' + g.name + '" cùng ' + n + ' bản nháp?\n\nToàn bộ hạng mục đã bóc trong các bản nháp này sẽ mất và KHÔNG khôi phục được.'))) return
  const loi = []
  for (let i = 0; i < g.drafts.length; i++) {
    try { await api.deleteProject(g.drafts[i].maDA) } catch (e) {
      if (isAuth(e)) return
      loi.push(g.drafts[i].maDA + ': ' + errMsg(e))
    }
  }
  closeProjDlg()
  await reloadProjects()   // bản đang mở bị xoá -> mở dự án đầu danh sách (như projReload_)
  toast(loi.length ? ('Xoá xong ' + (n - loi.length) + '/' + n + ' bản — lỗi: ' + loi[0]) : ('Đã xoá dự án "' + g.name + '" (' + n + ' bản nháp)'))
}

/* Đổi tên bản nháp (hộp Đổi tên: tên trống = bỏ tên tuỳ chỉnh) -> true nếu đã lưu */
export async function renameDraftSave(maDA, name) {
  if (noProj('edit', maDA)) return false
  try {
    await updateProject(maDA, { tenBanNhap: name })
    toast('Đã đổi tên bản nháp')
    return true
  } catch (e) { if (!isAuth(e)) toast('Lỗi: ' + errMsg(e)); return false }
}

/* Nhân bản bản nháp; mở luôn bản mới. Ném lỗi để hộp Nhân bản bật lại nút */
export async function duplicateDraft(maDA, opts) {
  if (noProj('create', maDA)) return
  await duplicateProject(maDA, opts)
  toast('Đã nhân bản (' + ((getState().lines || []).length) + ' hạng mục)')
}

/* Hộp "Tạo dự án mới": form {name, client, phone, address, link, vat} -> true nếu đã tạo */
export async function createFromForm(form) {
  if (noDuan('create')) return false
  const ten = String(form.name || '').trim()
  if (!ten) { toast('Nhập tên dự án'); return false }
  if (!(await confirmName_(ten))) return false
  const link = String(form.link || '').trim()
  try {
    await createProject({
      ten, khachHang: form.client || '', sdt: form.phone || '', diaChi: form.address || '',
      linkDezon: link ? dezonUrl_(link) : '', vat: Number(form.vat) || 0,
    })
    toast('Đã tạo bản nháp')
    return true
  } catch (e) { if (!isAuth(e)) toast('Lỗi: ' + errMsg(e)); return false }
}

/* Hỏi form "Tạo dự án mới" (#mCreate, doCreate app.js:450-461) rồi tạo + mở luôn dự án. Trả Project, huỷ / lỗi -> null.
   Dùng ở ô chọn dự án của Danh sách sản phẩm (ProjPanel) và khối Ghi danh vào dự án của Nhập dữ liệu. */
export async function askCreateProject() {
  if (noDuan('create')) return
  const r = await qsAsk({
    title: 'Tạo dự án mới', ok: 'Lưu dự án', required: false,   // chỉ Tên bắt buộc, kiểm ngay dưới
    fields: [
      { key: 'ten', label: 'Tên dự án *', placeholder: 'VD: Nhà phố anh Thành' },
      { key: 'khachHang', label: 'Khách hàng' },
      { key: 'sdt', label: 'Số điện thoại' },
      { key: 'diaChi', label: 'Địa chỉ' },
      { key: 'linkDezon', label: 'Link dự án trên Dezon (tuỳ chọn)', placeholder: 'https://dezon.vn/…' },
      { key: 'vat', label: 'VAT (%)', type: 'number', value: '0' },
    ],
  })
  if (!r) return null
  const ten = String(r.ten || '').trim()
  if (!ten) { toast('Nhập tên dự án'); return null }
  if (!(await confirmName_(ten))) return null
  try {
    const link = String(r.linkDezon || '').trim()
    const p = await createProject({ ten, khachHang: r.khachHang || '', sdt: r.sdt || '', diaChi: r.diaChi || '',
      linkDezon: link ? dezonUrl_(link) : '', vat: Number(r.vat) || 0 })
    toast('Đã tạo bản nháp')
    return p
  } catch (e) { if (!isAuth(e)) toast('Lỗi: ' + errMsg(e)); return null }
}

/* Trang "Nhập dự án" (Danh sách dự án): đủ trường như trang chi tiết -> dự án vừa nhập, null nếu lỗi / thiếu tên.
   Khác "Tạo dự án" của Bảng điều khiển: chỉ thêm vào danh sách, KHÔNG mở thành dự án đang làm (cur giữ nguyên).
   opts.open (nút "Tạo BOQ từ Dezon Pro"): tạo như Bảng điều khiển - mở luôn thành dự án đang làm */
const formFields_ = f => {
  const t = k => String(f[k] || '').trim()
  const link = t('linkDezon')
  return {
    ten: t('ten'), kienTrucSu: t('kienTrucSu'), studio: t('studio'),
    nhomThietKe: t('nhomThietKe'), nhiepAnhGia: t('nhiepAnhGia'), nhaThauThiCong: t('nhaThauThiCong'), namHoanThien: t('namHoanThien'),
    khachHang: t('khachHang'), sdt: t('sdt'), diaChi: t('diaChi'), linkDezon: link ? dezonUrl_(link) : '',
    loaiHinh: t('loaiHinh'), phanKhuc: t('phanKhuc'), nenTang: t('nenTang'), quyMo: t('quyMo'), tongDT: t('tongDT'), dtBaoGia: t('dtBaoGia'), maBaoGia: t('maBaoGia'),
    trangThai: t('trangThai'), tienDo: Number(f.tienDo) || 0, vat: Number(f.vat) || 0,
    nhuCau: t('nhuCau'), hienTrang: t('hienTrang'), ghiChu: t('ghiChu'), gioiThieu: t('gioiThieu'),
  }
}
export async function importProjectForm(f, opts) {
  if (noDuan('create')) return
  const d = formFields_(f)
  if (!d.ten) { toast('Nhập tên dự án'); return null }
  try {
    let p
    if (opts && opts.open) p = await createProject(d)
    else { p = await api.createProject(d); await reloadProjects() }
    toast((opts && opts.open ? 'Đã tạo dự án "' : 'Đã nhập dự án "') + d.ten + '"')
    return p
  } catch (e) { if (!isAuth(e)) toast('Lỗi: ' + errMsg(e)); return null }
}

/* Đính file BOQ (PDF / Excel) vào dữ liệu 'boqFiles' của dự án vừa tạo (cùng dạng tab BOQ của trang chi tiết) */
export async function attachBoqFiles(maDA, files) {
  if (noProj('edit', maDA)) return
  const added = []
  for (const x of files) {
    try { const r = await uploadRaw(x); if (r && r.url) added.push({ url: r.url, name: x.name, at: new Date().toISOString() }) } catch (e) { toast('Tải "' + x.name + '" lỗi: ' + errMsg(e)) }
  }
  if (!added.length) return
  try { await api.setProjData(maDA, 'boqFiles', added); toast('Đã đính ' + added.length + ' file BOQ') } catch (e) { if (!isAuth(e)) toast('Lỗi lưu file BOQ: ' + errMsg(e)) }
}

/* Ảnh dự án chọn ở trang Nhập dự án (phiếu IT #51): tải lên kho tệp rồi ghi vào dữ liệu 'anhDuAn' của dự án vừa tạo */
export async function attachProjImages(maDA, files) {
  if (noProj('edit', maDA)) return
  const urls = []
  for (const x of files) {
    try { const r = await uploadRaw(x); if (r && r.url) urls.push(r.url) } catch (e) { toast('Tải ảnh "' + x.name + '" lỗi: ' + errMsg(e)) }
  }
  if (!urls.length) return
  try { await api.setProjData(maDA, 'anhDuAn', urls); toast('Đã lưu ' + urls.length + ' ảnh dự án') } catch (e) { if (!isAuth(e)) toast('Lỗi lưu ảnh dự án: ' + errMsg(e)) }
}

/* Trang chi tiết "Sửa thông tin" (migration 0037): người duyệt lưu thẳng, người khác gửi yêu cầu chờ duyệt.
   -> kết quả của máy chủ ({applied, project} | {pending, id}) hoặc null nếu lỗi / không đổi gì.
   drop = khoá không gửi (trường người dùng không được xem, N21 cấp 4): máy chủ giữ nguyên giá trị đang có */
export async function editProjectForm(p, f, lyDo, drop) {
  if (noProj('edit', p.maDA)) return null
  const d = formFields_(f)
  ;(drop || []).forEach(k => { delete d[k] })
  if (!d.ten) { toast('Nhập tên dự án'); return null }
  try {
    const r = await api.requestProjectEdit(p.maDA, d, lyDo)
    if (r && r.applied) { await reloadProjects(); toast('Đã lưu thông tin dự án') }
    else toast('Đã gửi yêu cầu sửa - chờ Admin / người có quyền duyệt')
    return r || {}
  } catch (e) { if (!isAuth(e)) toast(errMsg(e)); return null }
}

/* Duyệt / từ chối 1 phiếu yêu cầu sửa; duyệt xong tải lại danh sách dự án để trang chi tiết hiện thông tin mới */
export async function resolveProjectEdit(id, approve, lyDo) {
  try {
    await api.resolveProjectEditRequest(id, approve, lyDo)
    if (approve) await reloadProjects()
    toast(approve ? 'Đã duyệt - thông tin dự án đã cập nhật' : 'Đã từ chối yêu cầu sửa')
    return true
  } catch (e) { if (!isAuth(e)) toast('Lỗi: ' + errMsg(e)); return false }
}

/* Lưu thông tin dự án -> áp cho MỌI bản nháp cùng nhóm. kienTrucSu (cột chỉ bản Go, migration 0036) chỉ gửi khi khác giá trị
   đang có, như hienTrang ở saveDraftInfo */
export async function saveProjectShared(f) {
  if (noDuan('edit')) return false
  const shared = { ten: f.ten, khachHang: f.khachHang, sdt: f.sdt, diaChi: f.diaChi, linkDezon: String(f.linkDezon || '').trim() }
  if (f.sdt === undefined) delete shared.sdt   // không được xem Điện thoại khách hàng (N21 cấp 4): không gửi
  const cu0 = getState().cur
  if (f.kienTrucSu != null && String(f.kienTrucSu).trim() !== String((cu0 && cu0.kienTrucSu) || '')) shared.kienTrucSu = String(f.kienTrucSu).trim()
  if (shared.linkDezon && !/^https?:\/\//i.test(shared.linkDezon)) shared.linkDezon = 'https://' + shared.linkDezon
  if (shared.linkDezon && !/(^|\.)dezon\.vn$/i.test(dezonHost_(shared.linkDezon))
    && !(await qsConfirm('Link này không thuộc dezon.vn:\n' + shared.linkDezon + '\n\nVẫn lưu?'))) return false
  const S = getState()
  if (!shared.linkDezon && !(S.cur && S.cur.linkDezon)) delete shared.linkDezon   // không đụng cột khi không có link
  const gr = currentGroup(ownProjs(S.projects), S.cur); if (!gr) return false
  if (projNameKey_(shared.ten) !== projNameKey_(gr.name) && !(await confirmName_(shared.ten, gr.name))) return false
  const ds = gr.drafts.filter(d => !isSharedMa(d.maDA))   // bản nháp của Dezon cùng tên (chỉ xem) không ghi
  try {
    for (let i = 0; i < ds.length; i++) await updateProject(ds[i].maDA, shared)
    toast('Đã lưu thông tin dự án (' + ds.length + ' bản nháp)')
    return true
  } catch (e) { if (!isAuth(e)) toast('Lỗi: ' + errMsg(e)); return false }
}

/* Lưu thông tin của riêng bản nháp đang mở. hienTrang (M8.3, cột chỉ bản Go) chỉ gửi khi khác giá trị đang có (cu = dự án
   lúc mở form): máy chủ chỉ ghi cột này khi có khoá, nên lưu bản nháp không đụng tới nó khi người dùng không sửa. */
export async function saveDraftInfo(f, cu) {
  if (noDuan('edit')) return false
  const S = getState(); if (!S.cur) return false
  const data = {
    tenBanNhap: f.tenBanNhap, trangThai: f.trangThai, vat: Number(f.vat) || 0, maBaoGia: f.maBaoGia, quyMo: f.quyMo,
    tongDT: f.tongDT, dtBaoGia: f.dtBaoGia, nhuCau: f.nhuCau, phanKhuc: f.phanKhuc, ghiChu: f.ghiChu,
  }
  if (f.vat === undefined) delete data.vat   // không được sửa VAT (N21 cấp 4): không gửi
  if (f.hienTrang != null && String(f.hienTrang) !== String((cu && cu.hienTrang) || '')) data.hienTrang = String(f.hienTrang)
  try { await updateProject(S.cur.maDA, data); toast('Đã lưu bản nháp'); return true } catch (e) { if (!isAuth(e)) toast('Lỗi: ' + errMsg(e)); return false }
}

export async function saveProgress(v) {
  if (noDuan('edit')) return
  const S = getState(); if (!S.cur) return
  v = Number(v) || 0
  try { await updateProject(S.cur.maDA, { tienDo: v }); toast('Đã cập nhật tiến độ ' + v + '%') } catch (e) { if (!isAuth(e)) toast('Lỗi: ' + errMsg(e)) }
}

/* Nhóm bản nháp chứa maDA + vị trí của nó (đặt tên "Bản nháp N") */
export function draftIndexOf_(projects, maDA) {
  const gr = projectGroups(ownProjs(projects)).filter(g => g.drafts.some(d => d.maDA === maDA))[0]
  return gr ? gr.drafts.findIndex(d => d.maDA === maDA) : 0
}
