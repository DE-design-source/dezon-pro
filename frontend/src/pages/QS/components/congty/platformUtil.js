import { CT_FEATURES } from '../admin/adminUtil'
import { expandGrants, legacyCompanySet } from '../admin/accessUtil'
import { ctType } from '../../lib/companyTypes'
import * as api from '../../api/qsApi'
import { qsToast, qsAsk } from '../common/dialogs'
import { saveSysDefault, getSysDefaults } from '../../../../services/systemDefaultsService'

/* Cấp hệ thống "Quản trị Dezon Pro" (PlatformCard): hằng và hàm thuần dùng chung */

// Đuôi tên đăng nhập của tài khoản cấp hệ thống (máy chủ: users.platformMa)
export const PLATFORM_MA = 'dezonpro'

/* Phòng ban gợi ý khi đặt nhóm quyền lần đầu: tab được xem, tạo, sửa điền sẵn (catalog.json), người đặt xem lại rồi mới lưu */
const CHUNG = { newsfeed: '*', chat: '*', banlamviec: '*', lich: '*', wiki: '*' }
export const DEPARTMENTS = [
  { name: 'Marketing', modules: { ...CHUNG, marketing: ['campaigns', 'catalog', 'quote', 'tasks', 'ads'] } },
  { name: 'Kinh doanh', modules: { ...CHUNG, kinhdoanh: ['overview', 'pipeline', 'design-board', 'construction-board', 'tasks'], qs: ['dash', 'export', 'duan', 'dsduan'] } },
  { name: 'QS', modules: { ...CHUNG, qs: ['dash', 'boc', 'guibaogia', 'chiphi', 'export', 'duan', 'sanpham', 'import', 'dsduan', 'dsncc', 'dsntk'] } },
  { name: 'Mua hàng', modules: { ...CHUNG, muahang: ['main'], qs: ['dash', 'muahang', 'sanpham', 'dsncc', 'duan', 'dsduan'] } },
]

/* Gói của công ty tạo mới: mục newCompany của mặc định hệ thống
   {tinhNang, gioiHanUser, theoLoai: {<hạng mục>: {tinhNang, gioiHanUser, quyen?}}}.
   loai = hạng mục (lib/companyTypes.js): có gói riêng thì dùng, không thì gói chung; chưa đặt gì -> đủ tính năng, 10 người dùng.
   theoLoai[loai] chỉ có quyen (trần quyền riêng, AccessDefDlg) thì chưa phải gói riêng */
const isObj = x => !!x && typeof x === 'object' && !Array.isArray(x)
const typeOf = (sys, loai) => {
  const tl = loai && sys && sys.newCompany && sys.newCompany.theoLoai
  return tl && isObj(tl[loai]) ? tl[loai] : null
}
const isPkg = t => !!t && (t.tinhNang != null || t.gioiHanUser != null)

export function newCompanyPkg(sys, loai) {
  const nc = sys && sys.newCompany
  const t = typeOf(sys, loai)
  const v = isPkg(t) ? t : nc
  const all = CT_FEATURES.map(f => f[0])
  const tn = v && Array.isArray(v.tinhNang) ? all.filter(k => v.tinhNang.indexOf(k) >= 0) : []
  const n = v ? Math.round(Number(v.gioiHanUser)) : 0
  return { tinhNang: tn.length ? tn : all, gioiHanUser: n > 0 ? n : 10 }
}

/* Hạng mục đã có gói riêng (tính năng / giới hạn người dùng) */
export const hasTypePkg = (sys, loai) => isPkg(typeOf(sys, loai))

/* Trần quyền (grants) của công ty mới thuộc hạng mục loai: trần riêng của loại; null = mặc định chung (trần quyền chung đã bỏ) */
export function newCompanyQuyen(sys, loai) {
  const t = typeOf(sys, loai)
  return t && isObj(t.quyen) ? t.quyen : null
}

/* Hạng mục đã có trần quyền riêng */
export const hasTypeQuyen = (sys, loai) => { const t = typeOf(sys, loai); return !!t && isObj(t.quyen) }

/* Trần quyền riêng theo loại đang lưu {<hạng mục>: grants}: lưu gói (PkgDlg) giữ nguyên phần này */
export function typeQuyenMap(nc) {
  const out = {}
  const tl = nc && isObj(nc.theoLoai) ? nc.theoLoai : {}
  Object.keys(tl).forEach(k => { if (isObj(tl[k]) && isObj(tl[k].quyen)) out[k] = tl[k].quyen })
  return out
}

/* Kho SP Dezon theo loại (công tắc ở hộp TypeShareDlg): theoLoai[loai].dungSpDezon, boolean; thiếu = công ty mới không dùng kho SP Dezon */
export function newCompanySp(sys, loai) { const t = typeOf(sys, loai); return !!t && t.dungSpDezon === true }

/* Chia sẻ Dezon mặc định theo loại (hộp TypeShareDlg): theoLoai[loai].chiaSe, cùng dạng thân PUT /companies/:id/dezon-share; null = chưa đặt */
export function newCompanyShare(sys, loai) { const t = typeOf(sys, loai); return t && isObj(t.chiaSe) ? t.chiaSe : null }
export const hasTypeShare = (sys, loai) => !!newCompanyShare(sys, loai)

/* Patch bỏ danh sách phân hệ riêng cũ của loại (theoLoai[loai].tinhNang, hộp Tính năng công ty mới đã bỏ 2026-12-21: phân hệ suy từ trần
   quyền), kèm giới hạn người dùng đã chép từ gói chung lúc lưu danh sách đó */
export function dropTypeFeat(nc, loai) {
  const lim = nc ? Math.round(Number(nc.gioiHanUser)) : 0
  const patch = { tinhNang: undefined }
  if (lim > 0 && Math.round(Number(typeNc(nc, loai).gioiHanUser)) === lim) patch.gioiHanUser = undefined
  return patch
}

/* newCompany sau khi đổi các khoá của theoLoai[loai] theo patch ({khoá: giá trị}, undefined = xoá khoá); giữ mọi khoá khác.
   theoLoai[loai] / theoLoai rỗng thì bỏ; trả null khi newCompany rỗng (saveSysDefault(null) = xoá mục) */
export function patchTypeNc(nc, loai, patch) {
  const v = { ...(isObj(nc) ? nc : {}) }
  const tl = { ...(isObj(v.theoLoai) ? v.theoLoai : {}) }
  const t = { ...(isObj(tl[loai]) ? tl[loai] : {}) }
  Object.keys(patch).forEach(k => { if (patch[k] === undefined) delete t[k]; else t[k] = patch[k] })
  if (Object.keys(t).length) tl[loai] = t
  else delete tl[loai]
  if (Object.keys(tl).length) v.theoLoai = tl
  else delete v.theoLoai
  return Object.keys(v).length ? v : null
}

/* Tập quyền hiệu lực của công ty mới loại loai: own = có trần riêng (expandGrants trần riêng), không thì quyền mặc định chung (phân hệ của gói) */
export function typeQuyenAcc(sys, loai, cat) {
  if (hasTypeQuyen(sys, loai)) return { own: true, acc: expandGrants(newCompanyQuyen(sys, loai), cat) }
  return { own: false, acc: legacyCompanySet(newCompanyPkg(sys, loai).tinhNang, cat) }
}

/* newCompany sau khi đặt trần quyền riêng của loai (g = grants; null = bỏ trần riêng, loại dùng quyền mặc định chung);
   bỏ khoá trần quyền chung cũ (newCompany.quyen) và danh sách phân hệ riêng cũ của loại */
export function withTypeQuyen(nc, loai, g) {
  const v0 = { ...(isObj(nc) ? nc : {}) }
  delete v0.quyen
  return patchTypeNc(v0, loai, { ...dropTypeFeat(v0, loai), quyen: g || undefined })
}

/* Bỏ trần quyền riêng của loai: công ty mới loại này dùng quyền mặc định chung; công ty đang có không đổi. Lỗi ném ra */
export async function clearTypeQuyen(loai) {
  await saveSysDefault('newCompany', withTypeQuyen(getSysDefaults().newCompany, loai, null))
}

/* Bản đang lưu của theoLoai[loai] (object, có thể rỗng) */
function typeNc(nc, loai) { const tl = isObj(nc) && isObj(nc.theoLoai) ? nc.theoLoai : {}; return isObj(tl[loai]) ? tl[loai] : {} }

/* Nhóm quyền phòng ban = vai trò tự tạo cấp Nhân viên */
export const staffRoles = roles => (roles || []).filter(r => r.baseRole === 'staff')

/* Loại công ty áp dụng của vai trò tự tạo (companyTypes, migration 0094): [] = mọi loại, kể cả công ty chưa phân loại */
export const roleTypes = r => (r && Array.isArray(r.companyTypes) ? r.companyTypes : [])

/* Vai trò dùng được cho công ty thuộc loại loai (phanLoai, '' = chưa phân loại); máy chủ cũng chặn khi gắn tài khoản */
export const roleFits = (r, loai) => { const t = roleTypes(r); return !t.length || (!!loai && t.indexOf(loai) >= 0) }

/* Tên các loại áp dụng; khoá không còn trong danh mục thì hiện nguyên khoá */
export const roleTypeNames = r => roleTypes(r).map(k => { const t = ctType(k); return t ? t.ten : k })

/* Nhãn ngắn: "Mọi loại", "Nhà cung cấp", "Nhà cung cấp +2" */
export function roleTypesShort(r) {
  const n = roleTypeNames(r)
  return !n.length ? 'Mọi loại' : n[0] + (n.length > 1 ? ' +' + (n.length - 1) : '')
}

/* Câu lỗi khi máy chủ không trả câu tiếng Việt (chỉ có mã HTTP) */
const pwErr = e => {
  const m = (e && e.message) || ''
  return !m || /^HTTP \d+$/.test(m) ? 'Máy chủ không đặt được mật khẩu' + (m ? ' (' + m + ')' : '') + '. Vui lòng thử lại.' : m
}

/* Hỏi mật khẩu mới (gõ 2 lần) rồi đặt lại cho tài khoản u = {id, username} (ct: công ty của tài khoản, super gửi x-view-company).
   Kiểm độ dài, khớp và lỗi máy chủ ngay trong hộp; hộp chỉ đóng khi máy chủ đã đặt xong */
export async function resetPwAsk(u, ct) {
  const name = (u && u.username) || ''
  const ok = await qsAsk({
    title: 'Đặt lại mật khẩu',
    note: name ? 'Tài khoản ' + name : '',
    fields: [
      { key: 'pw', label: 'Mật khẩu mới (≥4 ký tự)', type: 'password' },
      { key: 'pw2', label: 'Nhập lại mật khẩu mới', type: 'password' },
    ],
    confirmText: 'Đặt lại',
    check: v => (v.pw.length < 4 ? 'Mật khẩu phải từ 4 ký tự.' : v.pw !== v.pw2 ? 'Hai lần nhập mật khẩu không khớp.' : ''),
    submit: v => api.adminSetPassword(u.id, v.pw, undefined, ct).catch(e => { throw new Error(pwErr(e)) }),
  })
  if (ok) qsToast(name ? 'Đã đặt lại mật khẩu của ' + name : 'Đã đặt lại mật khẩu')
}
