package contracts

import "context"

// NewCompanyPkg: gói của công ty mới theo hạng mục, đặt ở "Quản trị Dezon Pro" (mặc định hệ thống, mục newCompany).
// TinhNang rỗng = đủ tính năng; GioiHanUser <= 0 = mặc định 10; Quyen nil = chưa đặt trần quyền (theo tính năng công ty).
// DungSpDezon nil = chưa đặt (không dùng kho SP Dezon); ChiaSe nil = chưa đặt chia sẻ dữ liệu Dezon (dạng thân PUT dezon-share).
type NewCompanyPkg struct {
	TinhNang    []string
	GioiHanUser int
	Quyen       any
	DungSpDezon *bool
	ChiaSe      any
}

// NewCompanyDefaulter - chủ: settings. Đọc gói công ty mới cho hạng mục loai (cong_ty.phan_loai):
// newCompany.theoLoai[loai] có thì dùng gói đó, không thì gói chung newCompany; trần quyền: chỉ theoLoai[loai].quyen
// (không có = nil, không đặt trần); dungSpDezon / chiaSe: theoLoai[loai] có thì lấy, không thì gốc newCompany, không có = nil.
// Chưa đặt gì / chưa có bảng -> NewCompanyPkg{} và nil.
type NewCompanyDefaulter interface {
	NewCompanyPkg(ctx context.Context, loai string) (NewCompanyPkg, error)
}

// CompanyCeilingSetter - chủ: access. Đặt trần quyền của 1 công ty do hệ thống (không có người đăng nhập, vd lúc
// đăng ký tự phục vụ). grants cùng dạng PUT /companies/:id/access; nil = không đặt gì. Chạy trong Tx của ctx nếu có.
type CompanyCeilingSetter interface {
	SetCompanyCeiling(ctx context.Context, companyID any, grants any) error
	// CeilingFeatures: khoá tính năng công ty (cong_ty.tinh_nang) suy từ trần quyền grants; không có khoá nào -> rỗng.
	CeilingFeatures(grants any) []string
}

// CompanyType: một hạng mục (phân loại người dùng) của công ty: Key lưu ở cong_ty.phan_loai, Nhom = khoá nhóm (CompanyTypeGroups).
type CompanyType struct {
	Key, Ten, Nhom string
}

// CompanyTypeGroups: nhóm hạng mục {khoá, tên}, đúng thứ tự hiển thị (khớp CT_GROUPS của frontend/src/pages/QS/lib/companyTypes.js).
var CompanyTypeGroups = [][2]string{{"to-chuc", "Tổ chức"}, {"ca-nhan", "Cá nhân"}, {"end-user", "Người dùng cuối"}}

// BuiltinCompanyTypes: hạng mục có sẵn (tên / nhóm mặc định; không xoá, không đổi khoá được). Super đổi tên / nhóm (companyTypes.sua)
// và thêm hạng mục khác (companyTypes.them) ở mục mặc định hệ thống companyTypes (settings/service_companytypes.go).
var BuiltinCompanyTypes = []CompanyType{
	{"ncc", "Nhà cung cấp", "to-chuc"}, {"xay-dung", "Công ty xây dựng", "to-chuc"}, {"thiet-ke", "Công ty thiết kế", "to-chuc"},
	{"tk-xd", "Công ty thiết kế xây dựng", "to-chuc"}, {"cty-khac", "Công ty (khác)", "to-chuc"},
	{"kts", "Kiến trúc sư", "ca-nhan"}, {"ntk", "Nhà thiết kế", "ca-nhan"}, {"qs", "QS (Nhân viên dự toán)", "ca-nhan"},
	{"khach", "Khách mua hàng", "end-user"},
}

// IsBuiltinCompanyType: key là hạng mục có sẵn.
func IsBuiltinCompanyType(key string) bool {
	for _, t := range BuiltinCompanyTypes {
		if t.Key == key {
			return true
		}
	}
	return false
}

// CompanyTypeChecker - chủ: settings (tuỳ chọn, cài cùng NewCompanyDefaulter): key là hạng mục do super tự thêm.
type CompanyTypeChecker interface {
	CustomCompanyType(ctx context.Context, key string) (bool, error)
}
