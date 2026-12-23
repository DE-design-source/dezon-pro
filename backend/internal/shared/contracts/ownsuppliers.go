package contracts

import "context"

// OwnSupplierNamer: nhà cung cấp của chính người đang đăng nhập, gom như tab Nhà cung cấp: (a) thương hiệu của sản phẩm thuộc công ty
// (sản phẩm không có thương hiệu bị bỏ; không lấy cột nha_cung_cap) + (b) thương hiệu của dòng kho chung Dezon được chỉ định cho tài
// khoản (DezonShare.OwnProductOf), trống thì nhà cung cấp; chỉ khi công ty được dùng kho chung. Cài ở module materials (N68).
type OwnSupplierNamer interface {
	// OwnSupplierNames: tên khác rỗng theo (a) + (b), đã bỏ trùng (gộp khoảng trắng, không phân biệt hoa thường), xếp A-Z tiếng
	// Việt. Không có công ty -> rỗng.
	OwnSupplierNames(ctx context.Context) ([]string, error)
}
