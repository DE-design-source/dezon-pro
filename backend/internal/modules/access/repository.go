package access

import (
	"context"

	"qspro-backend/internal/shared/omap"
)

// Repository: kho dữ liệu của phân quyền 3 cấp. Mọi lệnh ghi rõ công ty trong điều kiện (super thao tác công ty bất kỳ).
type Repository interface {
	// UserByID: {id, username, role, perms, cong_ty_id} của 1 tài khoản; nil = không có.
	UserByID(ctx context.Context, id string) (*omap.Map, error)
	// CompanyByID: {id, tinh_nang, phan_loai}; nil = không có.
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

// BrandRepository: kho dữ liệu của mức xem theo thương hiệu (bảng quyen_ncc, migration 0079 / 0093). Tách như OwnerRepository;
// nil = không giới hạn theo thương hiệu (kho giả của module khác).
type BrandRepository interface {
	// BrandScope: dòng {muc_mac_dinh, muc_thuong_hieu} của tài khoản uid trong công ty; nil = chưa có dòng (mặc định view).
	// Database chưa migrate 0093 -> lỗi (thieuCotThuongHieu nhận ra).
	BrandScope(ctx context.Context, congTyID, uid string) (*omap.Map, error)
	// SaveBrandScope: ghi đè (chưa có thì thêm) dòng của tài khoản uid: mức mặc định def + mức riêng levels {"<tên>": "<mức>"}.
	SaveBrandScope(ctx context.Context, congTyID, uid, def string, levels *omap.Map, by, at string) error
	// BrandNames: thương hiệu (thuong_hieu) của mọi sản phẩm trong công ty, có thể lặp / rỗng.
	BrandNames(ctx context.Context, congTyID string) ([]string, error)
	// SharedCatalogCompany: id công ty chính (la_cong_ty_chinh) nếu công ty congTyID được dùng kho sản phẩm chung (dung_sp_dezon); không thì "".
	SharedCatalogCompany(ctx context.Context, congTyID string) (string, error)
	// CreatorBrands: thương hiệu của mọi sản phẩm có người tạo = username (không phân biệt hoa thường) trong các công ty
	// congTyIDs, có thể lặp / rỗng.
	CreatorBrands(ctx context.Context, congTyIDs []string, username string) ([]string, error)
	// CreatorNameInUse: có sản phẩm nào (mọi công ty) có người tạo = username (không phân biệt hoa thường).
	CreatorNameInUse(ctx context.Context, username string) (bool, error)
}

// RoleRepository: kho vai trò tự tạo (bảng phan_quyen_vai_tro, migration 0088; toàn hệ thống, không thuộc công ty) + gỡ phân quyền
// riêng của tài khoản ở 1 công ty. Tách như OwnerRepository; nil = không có vai trò nào (kho giả của module khác).
type RoleRepository interface {
	// Roles: mọi vai trò {id, ten, cap, quyen, thu_tu, loai_cong_ty} theo thu_tu rồi ngày tạo. Database chưa migrate 0088 -> lỗi
	// (thieuBangVaiTro nhận ra); chưa migrate 0094 -> không có loai_cong_ty (= mọi loại công ty).
	Roles(ctx context.Context) ([]*omap.Map, error)
	// RoleByID: vai trò {id, ten, cap, quyen, thu_tu, loai_cong_ty}; nil = không có (id không phải uuid cũng vậy).
	RoleByID(ctx context.Context, id string) (*omap.Map, error)
	// CompanyType: loại công ty (cong_ty.phan_loai, "" = chưa phân loại) của công ty congTyID; ok=false = không có công ty đó.
	CompanyType(ctx context.Context, congTyID string) (loai string, ok bool, err error)
	// InsertRole: thêm vai trò (row gồm ten, cap, quyen, thu_tu, nguoi_tao, ngay_tao, cap_nhat, loai_cong_ty?) -> dòng vừa thêm.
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

// ShareRepository: kho chia sẻ dữ liệu của công ty chính cho công ty khác (bảng chia_se_dezon, migration 0095; dezon_share.go).
// Tách như OwnerRepository; nil = không chia sẻ gì (kho giả của module khác).
type ShareRepository interface {
	// MainCompanyID: id công ty chính (la_cong_ty_chinh); "" = chưa có công ty chính.
	MainCompanyID(ctx context.Context) (string, error)
	// ShareRow: dòng {che_do_du_an, ma_du_an, phan_du_an, muc_mac_dinh, muc_thuong_hieu, noi_sp, muc_noi, hien_bang_dk} của công ty nhận congTyID;
	// nil = chưa có dòng (hoặc database chưa migrate 0095). Chưa migrate 0098: dòng không có noi_sp (coi như mọi nơi hiện); chưa
	// migrate 0099: không có muc_noi (mọi nơi theo mức chung); chưa migrate 0101: không có hien_bang_dk (false).
	ShareRow(ctx context.Context, congTyID string) (*omap.Map, error)
	// SaveShare: ghi đè (chưa có thì thêm) dòng của công ty nhận; row gồm che_do_du_an, ma_du_an, phan_du_an, muc_mac_dinh,
	// muc_thuong_hieu, noi_sp, muc_noi, hien_bang_dk, nguoi_sua, cap_nhat. Database chưa migrate 0095 -> lỗi (thieuBangChiaSe nhận ra); chưa migrate
	// 0098: lưu không kèm noi_sp nếu mọi nơi đều bật, không thì lỗi msgShareNoiMig; chưa migrate 0099: lưu không kèm muc_noi nếu
	// muc_noi rỗng, không thì lỗi msgShareMucNoiMig; chưa migrate 0101: lưu không kèm hien_bang_dk nếu false, không thì lỗi msgShareDashMig.
	SaveShare(ctx context.Context, congTyID string, row *omap.Map) error
	// ProductSuppliers: {nha_cung_cap, thuong_hieu} của mọi sản phẩm trong công ty congTyID.
	ProductSuppliers(ctx context.Context, congTyID string) ([]*omap.Map, error)
	// CompanyProjects: dự án {ma_da, ten_du_an} của công ty congTyID, theo tên rồi mã.
	CompanyProjects(ctx context.Context, congTyID string) ([]*omap.Map, error)
	// BrandNames: thương hiệu (thuong_hieu) của mọi sản phẩm trong công ty, có thể lặp / rỗng (như BrandRepository).
	BrandNames(ctx context.Context, congTyID string) ([]string, error)
}

// SupplierAssignRepository: nhà cung cấp được chỉ định cho từng tài khoản (bảng chi_dinh_ncc, migration 0104; dezon_share_own.go).
// Service dùng ShareRepo nếu nó cài interface này. Database chưa migrate 0104 -> lỗi (thieuBangChiDinh nhận ra).
type SupplierAssignRepository interface {
	// AssignRows: dòng {cong_ty_id, nguoi_dung_id, nha_cung_cap, thuong_hieu_ncc} lưu cho các công ty congTyIDs; uid khác rỗng = chỉ của
	// tài khoản đó. thuong_hieu_ncc (0105, N65): *omap.Map tên nhà cung cấp -> [thương hiệu]; chưa migrate 0105 thì không có khoá.
	AssignRows(ctx context.Context, congTyIDs []string, uid string) ([]*omap.Map, error)
	// AssignUsers: {id, cong_ty_id, role} hiện tại của các tài khoản uids.
	AssignUsers(ctx context.Context, uids []string) ([]*omap.Map, error)
	// SaveAssign: ghi đè (chưa có thì thêm) dòng của tài khoản uid (mỗi tài khoản 1 dòng, kể cả dòng còn ở công ty cũ). brands: giới hạn
	// thương hiệu theo tên nhà cung cấp trong names (nil = không giới hạn, ghi {}); chưa migrate 0105 mà có giới hạn -> lỗi msgAssignBrandMig.
	SaveAssign(ctx context.Context, congTyID, uid string, names []string, brands map[string][]string, by, at string) error
	// DeleteAssign: xoá dòng của tài khoản uid.
	DeleteAssign(ctx context.Context, uid string) error
}

// CompanyModulesRepository: đọc theo lô cho cột Phân hệ ở Quản lý công ty (service_company_modules.go). Tách như OwnerRepository;
// Service dùng Repo nếu nó cài interface này, không thì Postgres khi có DB.
type CompanyModulesRepository interface {
	// AllCompanies: mọi công ty {id, tinh_nang} (như listCongTy: mới tạo trước).
	AllCompanies(ctx context.Context) ([]*omap.Map, error)
	// CompanyCeilingRows: dòng trần công ty {cong_ty_id, quyen} (phan_quyen.tai_khoan_id null) của mọi công ty;
	// database chưa migrate 0052 -> rỗng.
	CompanyCeilingRows(ctx context.Context) ([]*omap.Map, error)
}
