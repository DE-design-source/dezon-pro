package contracts

import "context"

// ProjectSupplierWriter: đọc / thêm nhà cung cấp của dự án (khoá nccThem, nccDezon trong du_an_data). Cài ở module projects;
// takeoff dùng khi duyệt phiếu nhà cung cấp xin thêm nhà cung cấp vào dự án được chia sẻ (N68).
type ProjectSupplierWriter interface {
	// ProjectSupplierNames: tên nhà cung cấp đang có của dự án maDA (nccThem + nccDezon trong du_an_data) dưới ctx (ngữ cảnh công ty sở hữu dự án).
	ProjectSupplierNames(ctx context.Context, maDA any) ([]string, error)
	// AddProjectSupplier: thêm {ten, at} vào nccThem của dự án maDA dưới ctx; đã có (không phân biệt hoa thường) thì không làm gì, trả nil. Dự án không có -> apperr DAMat 404.
	AddProjectSupplier(ctx context.Context, maDA any, ten string) error
}
