package contracts

import (
	"context"

	"qspro-backend/internal/shared/actor"
)

// MainSupplier: 1 nhà cung cấp ghi trên sản phẩm của kho công ty chính (Dezon): tên, số sản phẩm, các thương hiệu.
type MainSupplier struct {
	Ten        string
	SoSp       int
	ThuongHieu []string
	// SoSpHieu: thương hiệu (cách viết như ThuongHieu) -> số sản phẩm của nhà cung cấp này (N65); sản phẩm không ghi thương hiệu không tính.
	SoSpHieu map[string]int
}

// SupplierAssigner: nhà cung cấp trong kho công ty chính được chỉ định cho TỪNG TÀI KHOẢN của công ty nhà cung cấp (bảng
// user_dezon_suppliers, migration 0104). Tài khoản đó xem đủ sản phẩm ghi các tên này (DezonShare.OwnNcc) dù trần của loại công ty
// đóng; không sao chép; tài khoản khác cùng công ty không thấy theo. Module access cài, module companies dùng.
type SupplierAssigner interface {
	// OwnSuppliers: id công ty -> id tài khoản -> tên nhà cung cấp được chỉ định. Chỉ gồm tài khoản đang thuộc công ty đó; tài khoản
	// chưa có chỉ định, công ty không có tài khoản nào được chỉ định thì không có khoá.
	OwnSuppliers(ctx context.Context, companyIDs []string) (map[string]map[string][]string, error)
	// SetOwnSuppliers thay cả danh sách của tài khoản userID thuộc công ty companyID (không thuộc -> 404) và trả danh sách đã lưu, xếp
	// theo tên. Tên khác rỗng, phải có trong kho công ty chính, ghi theo đúng cách viết trong kho, bỏ trùng, tối đa 200. onlyOwn = công
	// ty trước đó chưa dùng kho Dezon: mọi thứ khác của công ty lưu là ẩn (ghi đè cấu hình đang có, nên gọi SAU DezonShareSetter). Danh
	// sách rỗng chỉ xoá chỉ định của tài khoản, bỏ qua onlyOwn: nơi gọi không được bật companies.dung_sp_dezon khi rỗng. Chạy trong
	// transaction của nơi gọi, không đụng companies.dung_sp_dezon.
	SetOwnSuppliers(ctx context.Context, a *actor.Actor, companyID, userID string, names []string, onlyOwn bool) ([]string, error)
	// MainSuppliers: nhà cung cấp của kho công ty chính, sắp theo tên; sản phẩm chưa ghi nhà cung cấp không tính.
	MainSuppliers(ctx context.Context) ([]MainSupplier, error)
	// OwnSupplierBrands (N65): như OwnSuppliers nhưng cho giới hạn thương hiệu: id công ty -> id tài khoản -> tên nhà cung cấp (như
	// OwnSuppliers trả) -> thương hiệu được chỉ định, viết như trong kho, xếp theo tên. Chỉ gồm nhà cung cấp CÓ giới hạn; không có khoá =
	// mọi thương hiệu. Cùng điều kiện tài khoản với OwnSuppliers.
	OwnSupplierBrands(ctx context.Context, companyIDs []string) (map[string]map[string]map[string][]string, error)
	// SetOwnSupplierBrands (N65): như SetOwnSuppliers, kèm brands = tên nhà cung cấp -> thương hiệu được chỉ định (nil / thiếu khoá =
	// mọi thương hiệu). Khoá phải là một tên trong names, thương hiệu phải có trên sản phẩm của nhà cung cấp đó trong kho công ty chính,
	// danh sách rỗng hoặc tên lạ -> 400; chọn đủ mọi thương hiệu = không giới hạn (không lưu khoá). Trả names và brands đã lưu (viết như
	// trong kho, chỉ khoá có giới hạn). SetOwnSuppliers = SetOwnSupplierBrands với brands nil.
	SetOwnSupplierBrands(ctx context.Context, a *actor.Actor, companyID, userID string, names []string, brands map[string][]string, onlyOwn bool) ([]string, map[string][]string, error)
}
