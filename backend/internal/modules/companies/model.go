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
	"lich_khach_moi", "lich_su_kien", "mod_cong_ty", "chia_se_dezon", "pham_vi_san_pham", "duyet_dezon", "chi_dinh_ncc", "yeu_cau_ghi_danh", "mk_lich_su", "mk_phat_sinh", "mk_trao_doi", "mk_ban_nop", "mk_phien_lam", "mk_cong_viec_nguoi", "mk_cong_viec", "mk_trang", "mk_loai_viec", "mk_luong", "mk_kpi_ads", "mk_nhan_su", "mk_chi_tieu", "mk_content_nhom", "mk_vat_dung_thang", "mk_vat_dung", "mk_gio_chuan",
	"nf_thanh_vien_nhom", "nf_yeu_cau_nhom", "nf_bai_viet_media", "nf_an_bai", "nf_binh_luan_media", "nf_cam_xuc_binh_luan", "nf_cam_xuc_bai", "nf_luu_bai", "nf_theo_doi", "nf_bao_cao", "nf_idempotency", "nf_outbox", "nf_binh_luan", "nf_bai_viet", "nf_media", "nf_nhom",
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
	// chỉ bản Go: mọi tài khoản thuộc một công ty (migration 0086)
	msgCtRequired = "Tài khoản phải thuộc một công ty — chọn công ty rồi tạo lại."
	msgCoSuper    = "Công ty này đang chứa tài khoản quản trị hệ thống — chuyển tài khoản đó sang công ty khác trước khi xoá."
	// chỉ bản Go: công ty chính (cong_ty.la_cong_ty_chinh, migration 0087)
	msgCongTyChinh = "Đây là công ty chính của hệ thống — không xoá được."
	msgNoShareCol  = `Chưa bật được kho SP chung: cơ sở dữ liệu thiếu cột dung_sp_dezon. Hãy chạy "npm run migrate" rồi khởi động lại server.`
	// chỉ bản Go (2026-12-10): mã công ty là tiền tố đường dẫn (/<mã>/qs) nên không được trùng đoạn đầu route của app / máy chủ.
	// Câu đầy đủ: msgMaDanhRiengA + mã + msgMaDanhRiengB.
	msgMaDanhRiengA = `Mã công ty "`
	msgMaDanhRiengB = `" trùng tên trang của hệ thống — chọn mã khác.`
	// chỉ bản Go (2026-12-10): đổi mã công ty đổi đuôi tên đăng nhập; tên mới trùng tài khoản khác thì từ chối (409).
	// Câu đầy đủ: msgDoiMaTrungTenA + danh sách tên ("a.x", "b.x") + msgDoiMaTrungTenB.
	msgDoiMaTrungTenA = "Không đổi được mã công ty: tên đăng nhập "
	msgDoiMaTrungTenB = " đã có người dùng — đổi tên các tài khoản đó trước."
)

// maDanhRieng (chỉ bản Go, 2026-12-10): mã công ty không được dùng vì trùng đoạn đầu đường dẫn của app hay máy chủ.
// Nhóm 1 = ROUTE_SEGS của frontend/src/services/companyPath.js (thêm route mới ở App.jsx thì thêm cả ở đây);
// nhóm 2 = đường dẫn máy chủ / tên dành sẵn.
var maDanhRieng = func() map[string]bool {
	m := map[string]bool{}
	for _, k := range []string{
		"qs-pro", "chat", "marketing", "kinh-doanh", "du-an", "quan-ly-thiet-ke", "gantt", "nhiem-vu", "cham-cong",
		"cham-cong-mobile", "tai-chinh", "qs", "bim", "mua-hang", "wiki", "lich", "ban-lam-viec", "san-xuat", "it", "rd", "cai-dat", "dang-ky",
		"api", "files", "media", "export", "upload", "healthz", "api-docs", "assets", "static", "login", "dang-nhap", "public", "favicon",
		"admin", "dezonpro", // /admin = đường dẫn cấp hệ thống; .dezonpro = đuôi tên đăng nhập của tài khoản Dezon Pro
	} {
		m[k] = true
	}
	return m
}()
