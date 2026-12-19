import { CT_FEATURES } from '../admin/adminUtil'
import { ctType } from '../../lib/companyTypes'

/* Cấp hệ thống "Quản trị Dezon Pro" (PlatformCard): hằng và hàm thuần dùng chung */

// Đuôi tên đăng nhập của tài khoản cấp hệ thống (máy chủ: users.platformMa)
export const PLATFORM_MA = 'dezonpro'

/* Phòng ban gợi ý khi đặt nhóm quyền lần đầu: tab được xem, tạo, sửa điền sẵn (catalog.json), người đặt xem lại rồi mới lưu */
const CHUNG = { newsfeed: '*', chat: '*', banlamviec: '*', lich: '*', wiki: '*' }
export const DEPARTMENTS = [
  { name: 'Marketing', modules: { ...CHUNG, marketing: ['campaigns', 'catalog', 'quote', 'tasks', 'ads'] } },
  { name: 'Kinh doanh', modules: { ...CHUNG, kinhdoanh: ['overview', 'pipeline', 'design-board', 'construction-board', 'tasks'], qs: ['dash', 'export', 'duan', 'dsduan'] } },
  { name: 'QS', modules: { ...CHUNG, qs: ['dash', 'boc', 'chiphi', 'export', 'duan', 'sanpham', 'import', 'dsduan', 'dsncc', 'dsntk'] } },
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

/* Trần quyền (grants) của công ty mới thuộc hạng mục loai: trần riêng của loại; null = theo gói tính năng (trần quyền chung đã bỏ) */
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

/* Tính năng riêng theo loại (hộp TypeFeatureDlg): theoLoai[loai].tinhNang (phân hệ) và .dungSpDezon (kho SP Dezon, boolean;
   thiếu = không đặt riêng, công ty mới không dùng kho SP Dezon) */
export const hasTypeFeat = (sys, loai) => { const t = typeOf(sys, loai); return !!t && (t.tinhNang != null || t.dungSpDezon != null) }
export function newCompanySp(sys, loai) { const t = typeOf(sys, loai); return !!t && t.dungSpDezon === true }

/* Chia sẻ Dezon mặc định theo loại (hộp TypeShareDlg): theoLoai[loai].chiaSe, cùng dạng thân PUT /companies/:id/dezon-share; null = chưa đặt */
export function newCompanyShare(sys, loai) { const t = typeOf(sys, loai); return t && isObj(t.chiaSe) ? t.chiaSe : null }
export const hasTypeShare = (sys, loai) => !!newCompanyShare(sys, loai)

/* Giới hạn người dùng của gói chung (newCompany.gioiHanUser), 0 = chưa đặt */
export function ncLimit(nc) { const n = nc ? Math.round(Number(nc.gioiHanUser)) : 0; return n > 0 ? n : 0 }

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

/* Bản đang lưu của theoLoai[loai] (object, có thể rỗng) */
export function typeNc(nc, loai) { const tl = isObj(nc) && isObj(nc.theoLoai) ? nc.theoLoai : {}; return isObj(tl[loai]) ? tl[loai] : {} }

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
