import { CT_FEATURES } from '../admin/adminUtil'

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

/* Gói của công ty tạo mới: mục newCompany của mặc định hệ thống {tinhNang, gioiHanUser, theoLoai: {<hạng mục>: {tinhNang, gioiHanUser}}}.
   loai = hạng mục (lib/companyTypes.js): có gói riêng thì dùng, không thì gói chung; chưa đặt gì -> đủ tính năng, 10 người dùng */
export function newCompanyPkg(sys, loai) {
  const nc = sys && sys.newCompany
  const v = (loai && nc && nc.theoLoai && nc.theoLoai[loai]) || nc
  const all = CT_FEATURES.map(f => f[0])
  const tn = v && Array.isArray(v.tinhNang) ? all.filter(k => v.tinhNang.indexOf(k) >= 0) : []
  const n = v ? Math.round(Number(v.gioiHanUser)) : 0
  return { tinhNang: tn.length ? tn : all, gioiHanUser: n > 0 ? n : 10 }
}

/* Hạng mục đã có gói riêng */
export const hasTypePkg = (sys, loai) => !!(sys && sys.newCompany && sys.newCompany.theoLoai && sys.newCompany.theoLoai[loai])

/* Nhóm quyền phòng ban = vai trò tự tạo cấp Nhân viên */
export const staffRoles = roles => (roles || []).filter(r => r.baseRole === 'staff')
