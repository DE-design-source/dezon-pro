package access

import (
	"context"

	"qspro-backend/internal/shared/omap"
)

// Repository: kho dữ liệu của phân quyền 3 cấp. Mọi lệnh ghi rõ công ty trong điều kiện (super thao tác công ty bất kỳ).
type Repository interface {
	// UserByID: {id, username, role, perms, cong_ty_id} của 1 tài khoản; nil = không có.
	UserByID(ctx context.Context, id string) (*omap.Map, error)
	// CompanyByID: {id, tinh_nang}; nil = không có.
	CompanyByID(ctx context.Context, id string) (*omap.Map, error)
	// GrantRow: dòng phan_quyen {quyen, nguoi_cap, nguoi_sua, cap_nhat} của công ty (uid "" = trần công ty) hoặc của 1 tài khoản;
	// nil = chưa có (hoặc database chưa migrate 0052).
	GrantRow(ctx context.Context, congTyID, uid string) (*omap.Map, error)
	// SaveGrant: ghi đè (chưa có thì thêm) dòng phan_quyen; row gồm quyen, nguoi_cap, nguoi_sua, cap_nhat.
	SaveGrant(ctx context.Context, congTyID, uid string, row *omap.Map) error
	// GrantsBy: dòng phan_quyen {tai_khoan_id, quyen} của tài khoản trong công ty do tài khoản by cấp (nguoi_cap = by);
	// database chưa migrate 0052 -> rỗng.
	GrantsBy(ctx context.Context, congTyID, by string) ([]*omap.Map, error)
	// DeleteGrant: xoá dòng (về cách cũ).
	DeleteGrant(ctx context.Context, congTyID, uid string) error
}

// OwnerRepository: kho dữ liệu của quyền theo người tạo (bảng phan_quyen_chu, migration 0078). Tách khỏi Repository để kho giả
// của module khác (chỉ cài Repository) không phải đổi; nil = không có luật nào.
type OwnerRepository interface {
	// OwnerGrants: dòng {chu_id, muc_bo} của người xem viewerID trong công ty (thứ tự lưu); database chưa migrate 0078 -> rỗng.
	OwnerGrants(ctx context.Context, congTyID, viewerID string) ([]*omap.Map, error)
	// UsersByIDs: tài khoản {id, username, ho_ten} theo danh sách id (mọi công ty).
	UsersByIDs(ctx context.Context, ids []string) ([]*omap.Map, error)
	// ReplaceOwnerGrants: thay toàn bộ dòng của người xem viewerID trong công ty bằng rows {chu_id, muc_bo} (1 transaction).
	ReplaceOwnerGrants(ctx context.Context, congTyID, viewerID string, rows []*omap.Map, by, at string) error
	// OwnerGrantsByOwner: dòng {nguoi_xem_id, muc_bo} có chủ là tài khoản ownerID (mọi công ty); database chưa migrate 0078 -> rỗng.
	OwnerGrantsByOwner(ctx context.Context, ownerID string) ([]*omap.Map, error)
}

// SupplierRepository: kho dữ liệu của giá theo nhà cung cấp (bảng quyen_ncc, migration 0079). Tách như OwnerRepository;
// nil = không giới hạn theo nhà cung cấp (kho giả của module khác).
type SupplierRepository interface {
	// SupplierScope: dòng {tat_ca_ncc, ds_ncc, tai_khoan_ncc} của tài khoản uid trong công ty; nil = chưa có dòng (chưa mở nhà cung cấp nào).
	// Database chưa migrate 0079 -> lỗi (thieuBangNcc nhận ra).
	SupplierScope(ctx context.Context, congTyID, uid string) (*omap.Map, error)
	// SaveSupplierScope: ghi đè (chưa có thì thêm) dòng của tài khoản uid; seller = tài khoản nhà cung cấp (migration 0084).
	SaveSupplierScope(ctx context.Context, congTyID, uid string, all, seller bool, suppliers []string, by, at string) error
	// SupplierNames: nhà cung cấp (nha_cung_cap) của mọi sản phẩm trong công ty, có thể lặp / rỗng.
	SupplierNames(ctx context.Context, congTyID string) ([]string, error)
	// SharedCatalogCompany: id công ty chính (la_cong_ty_chinh) nếu công ty congTyID được dùng kho sản phẩm chung (dung_sp_dezon); không thì "".
	SharedCatalogCompany(ctx context.Context, congTyID string) (string, error)
	// CreatorSuppliers: nhà cung cấp của mọi sản phẩm có người tạo = username (không phân biệt hoa thường) trong các công ty
	// congTyIDs, có thể lặp / rỗng.
	CreatorSuppliers(ctx context.Context, congTyIDs []string, username string) ([]string, error)
	// CreatorNameInUse: có sản phẩm nào (mọi công ty) có người tạo = username (không phân biệt hoa thường).
	CreatorNameInUse(ctx context.Context, username string) (bool, error)
}

// RoleRepository: kho vai trò tự tạo (bảng phan_quyen_vai_tro, migration 0088; toàn hệ thống, không thuộc công ty) + gỡ phân quyền
// riêng của tài khoản ở 1 công ty. Tách như OwnerRepository; nil = không có vai trò nào (kho giả của module khác).
type RoleRepository interface {
	// Roles: mọi vai trò {id, ten, cap, quyen, thu_tu} theo thu_tu rồi ngày tạo. Database chưa migrate 0088 -> lỗi (thieuBangVaiTro nhận ra).
	Roles(ctx context.Context) ([]*omap.Map, error)
	// RoleByID: vai trò {id, ten, cap, quyen, thu_tu}; nil = không có (id không phải uuid cũng vậy).
	RoleByID(ctx context.Context, id string) (*omap.Map, error)
	// InsertRole: thêm vai trò (row gồm ten, cap, quyen, thu_tu, nguoi_tao, ngay_tao, cap_nhat) -> dòng vừa thêm.
	InsertRole(ctx context.Context, row *omap.Map) (*omap.Map, error)
	// UpdateRole: ghi các cột của patch -> dòng sau khi ghi; nil = không có.
	UpdateRole(ctx context.Context, id string, patch *omap.Map) (*omap.Map, error)
	// DeleteRole: xoá vai trò; false = không có. Còn tài khoản gắn vai trò -> lỗi 23503 (khoá ngoại ON DELETE RESTRICT).
	DeleteRole(ctx context.Context, id string) (bool, error)
	// RoleUsers: tài khoản {id, vai_tro_id} (mọi công ty) đang gắn vai trò roleID; roleID "" = mọi vai trò.
	RoleUsers(ctx context.Context, roleID string) ([]*omap.Map, error)
	// DropUserAccess: xoá phân quyền riêng của tài khoản uid ở công ty congTyID (phan_quyen, phan_quyen_chu theo người xem,
	// quyen_ncc) trong 1 transaction.
	DropUserAccess(ctx context.Context, congTyID, uid string) error
}
