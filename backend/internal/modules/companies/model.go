package companies

// tenantTablesOrder = Object.keys(supa.TENANT_TABLES) bỏ "users" rồi nối "users" vào cuối (A:204).
// database.TenantTables là map của Go (không giữ thứ tự) nên thứ tự của Node (supa.js:34-40) chép lại ở đây;
// test TestTenantTablesOrder giữ cho danh sách này khớp với map đó.
var tenantTablesOrder = []string{
	"du_an", "db_bao_gia", "khai_toan", "db_san_pham", "db_san_pham_history",
	"don_mua_hang", "chi_tiet_mua_hang", "notifications", "delete_requests",
	"audit_log", "sp_combo", "sp_yeu_thich", "cong_tac",
	"de_xuat", "chi_tiet_de_xuat_ck", "chi_tiet_de_xuat_tt", "cong_tac_history",
	"du_an_data", "cai_dat_cong_ty", "kd_goi_y_live", "kd_dang_ky_thau", "kd_ghi_am", "kd_cham_soc", "kd_cham_diem", "kd_lich_hen", "kd_nhiem_vu_kh", "kd_goi_y", "kd_khach_hang",
	"tk_binh_luan", "tk_cong_viec", "tk_giai_doan", "tk_thau_phu", "tk_thanh_vien", "tk_du_an",
	"hr_kiem_nhiem", "hr_lich_ngay", "hr_lich_tuan", "hr_cham_cong", "hr_don_tu", "hr_dieu_chinh_luong", "hr_dinh_phi", "hr_danh_gia", "hr_ghi_danh", "hr_ung_vien", "hr_tin_tuyen", "hr_jd", "hr_muc_tieu", "hr_nhan_vien", "hr_ca", "hr_don_vi",
	"hr_cau_hinh_luong", "hr_ky_luong", "hr_bao_mat", "hr_khoa_hoc", "hr_lo_trinh", "hr_dia_diem",
	"yeu_cau_sua_du_an", "it_binh_luan", "it_yeu_cau", "it_thiet_bi", "phan_quyen", "phan_quyen_chu", "quyen_ncc", "kd_pham_vi_khach", "kenh_lark", "mb_thu_vien", "mb_mau", "nhap_cho", "mau_son", "du_an_history",
	"lich_khach_moi", "lich_su_kien",
	"users",
}

// Thông báo lỗi - nguyên văn của server/auth.js.
const (
	msgListSuper   = "Chỉ quản trị hệ thống mới xem được"
	msgCreateSuper = "Chỉ quản trị hệ thống mới tạo được công ty"
	msgDeleteSuper = "Chỉ quản trị hệ thống mới xoá được công ty"
	msgSuperOnly   = "Chỉ quản trị hệ thống"
	msgNoTen       = "Chưa nhập tên công ty"
	msgNoPerm      = "Không có quyền"
	msgOwnOnly     = "Chỉ sửa được công ty của bạn"
	msgNotFound    = "Không tìm thấy công ty"
	msgMauChinh    = "Màu chính phải dạng #RRGGBB" // chỉ bản Go (M17.2)
	msgNoShareCol  = `Chưa bật được kho SP chung: cơ sở dữ liệu thiếu cột dung_sp_dezon. Hãy chạy "npm run migrate" rồi khởi động lại server.`
)
