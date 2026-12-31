package contracts

import "context"

// CompanyTypeNcc: cong_ty.phan_loai của công ty nhà cung cấp (BuiltinCompanyTypes).
const CompanyTypeNcc = "ncc"

// CompanyTyper - chủ: access. Loại công ty (cong_ty.phan_loai, đã cắt khoảng trắng, "" = chưa phân loại) của công ty congTyID,
// đọc thẳng theo id (không theo công ty của phiên); ok = false khi không có công ty đó. Nơi dùng: takeoff (N67, ghi danh sản phẩm
// của nhà cung cấp vào dự án được chia sẻ phải chờ duyệt).
type CompanyTyper interface {
	CompanyType(ctx context.Context, congTyID any) (loai string, ok bool, err error)
}
