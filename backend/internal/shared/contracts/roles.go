package contracts

import "context"

// CustomRoleReader - chủ: access (vai trò tự tạo, bảng phan_quyen_vai_tro). Gọi từ users khi tạo / chuyển tài khoản theo vai trò.
//
//   - CustomRoleBase: cấp gốc (admin | subadmin | staff) của vai trò roleID; ok=false khi không có vai trò đó. Lỗi database trả nguyên.
type CustomRoleReader interface {
	CustomRoleBase(ctx context.Context, roleID string) (base string, ok bool, err error)
}

// UserAccessDropper - chủ: access. Gọi từ users khi tài khoản rời một công ty (kéo sang công ty khác / sang "Chưa thuộc công ty"):
// xoá phân quyền riêng của tài khoản ở công ty cũ (phan_quyen, phan_quyen_chu, quyen_ncc theo (companyID, userID)) để dòng cũ
// không nằm lại rồi có hiệu lực lại khi tài khoản quay về. companyID rỗng thì không làm gì.
type UserAccessDropper interface {
	DropUserAccess(ctx context.Context, companyID, userID any) error
}
