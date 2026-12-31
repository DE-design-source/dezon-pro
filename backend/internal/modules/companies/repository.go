package companies

import (
	"context"

	"qspro-backend/internal/shared/omap"
)

// Repository: những truy vấn service cần. Mọi truy vấn đều noScope như bên Node (A:96-208).
type Repository interface {
	// ProbeShareCol: đọc thử cột dung_sp_dezon (A:96).
	ProbeShareCol(ctx context.Context) error
	CongTyByID(ctx context.Context, id any) ([]*omap.Map, error)
	// KhoaCongTy (chỉ bản Go): như CongTyByID nhưng khoá dòng tới hết transaction.
	KhoaCongTy(ctx context.Context, id any) ([]*omap.Map, error)
	CongTyByMa(ctx context.Context, ma string) ([]*omap.Map, error)
	// ListCongTy: order ngay_tao.desc, limit 500 (A:115).
	ListCongTy(ctx context.Context) ([]*omap.Map, error)
	// UserRefs: id, cong_ty_id, active (+ role, chỉ bản Go: không đếm super) của mọi tài khoản, limit 5000 (A:116).
	UserRefs(ctx context.Context) ([]*omap.Map, error)
	// UserIDsByName: kiểm tra trùng tên đăng nhập (A:143).
	UserIDsByName(ctx context.Context, username string) ([]*omap.Map, error)
	// UsersOfCongTy: order created_at.asc, limit 500 (A:159-160).
	UsersOfCongTy(ctx context.Context, congTyID any) ([]*omap.Map, error)
	// SuperUsersOfCongTy (chỉ bản Go): tối đa 1 tài khoản role super của công ty, để chặn xoá công ty đang chứa super.
	SuperUsersOfCongTy(ctx context.Context, congTyID any) ([]*omap.Map, error)
	// TenUsersOfCongTy (chỉ bản Go): id, username, role của mọi tài khoản thuộc công ty (không giới hạn số dòng) - đổi đuôi tên khi đổi mã.
	TenUsersOfCongTy(ctx context.Context, congTyID any) ([]*omap.Map, error)
	// UsersByNames (chỉ bản Go): id, username, ho_ten của các tài khoản (mọi công ty) có tên nằm trong danh sách.
	UsersByNames(ctx context.Context, names []string) ([]*omap.Map, error)
	// DoiTenUser (chỉ bản Go): đổi username của tài khoản id.
	DoiTenUser(ctx context.Context, id any, username string) error
	// LaCongTyChinh (chỉ bản Go): công ty id có cờ la_cong_ty_chinh (migration 0087) không, để chặn xoá công ty chính.
	LaCongTyChinh(ctx context.Context, id any) (bool, error)
	// CongTyTheoLoai (chỉ bản Go): mọi công ty có phan_loai = loai, mới nhất trước, không giới hạn số dòng.
	CongTyTheoLoai(ctx context.Context, loai string) ([]*omap.Map, error)
	// TaiKhoanCuaCacCongTy (chỉ bản Go): id, cong_ty_id, username, ho_ten, role, active của mọi tài khoản thuộc các công ty ids, cũ nhất trước.
	TaiKhoanCuaCacCongTy(ctx context.Context, ids []any) ([]*omap.Map, error)
	// SanPhamCuaCacCongTy (chỉ bản Go): cong_ty_id, da_duyet của mọi sản phẩm riêng của các công ty ids, không giới hạn số dòng.
	SanPhamCuaCacCongTy(ctx context.Context, ids []any) ([]*omap.Map, error)
	// BanChepDezon (chỉ bản Go): cong_ty_id, nha_cung_cap, thuong_hieu của mỗi sản phẩm ở kho công ty chính là bản chép (duyet_dezon.ma_dezon) sản phẩm do
	// chính một trong các công ty ids tạo; mỗi (công ty, bản chép) một dòng.
	BanChepDezon(ctx context.Context, ids []any) ([]*omap.Map, error)
	InsertCongTy(ctx context.Context, row *omap.Map) ([]*omap.Map, error)
	UpdateCongTy(ctx context.Context, id any, patch *omap.Map) ([]*omap.Map, error)
	// UpdateCongTyCho (chỉ bản Go, migration 0092): ghi patch chỉ khi công ty id đang chờ duyệt (trang_thai_dk = pending) -> dòng đã ghi.
	UpdateCongTyCho(ctx context.Context, id any, patch *omap.Map) ([]*omap.Map, error)
	// RemoveTenantRows: xoá dòng của 1 bảng theo bộ lọc cong_ty_id (A:206).
	RemoveTenantRows(ctx context.Context, table, filter string) error
	RemoveCongTy(ctx context.Context, id any) error

	// Nhắc gia hạn (M17.3, chỉ bản Go).
	// CongTyCanNhac: công ty active (khác false) có han_dung trong [tu, den], noScope, không giới hạn số dòng.
	CongTyCanNhac(ctx context.Context, tu, den string) ([]*omap.Map, error)
	// NhanMocNhac: UPDATE có điều kiện ghi nhac_moc = moc, nhac_lan_cuoi = ngay khi mốc đang null / ngoài tập mốc / lớn hơn moc;
	// true = dòng này giành được mốc (tiến trình khác đã giành thì false). Chống gửi trùng kể cả nhiều tiến trình.
	NhanMocNhac(ctx context.Context, id any, moc int, ngay string) (bool, error)
	// TraMocNhac: trả lại giá trị cũ khi không gửi được thông báo nào (chỉ khi mốc vẫn là moc / ngay vừa giành).
	TraMocNhac(ctx context.Context, id any, moc int, ngay string, mocCu, ngayCu any) error
	// ChenThongBao: chèn 1 dòng notifications trong phạm vi công ty của ctx, TRẢ lỗi (contracts.Notifier nuốt lỗi chèn).
	ChenThongBao(ctx context.Context, row *omap.Map) error
}
