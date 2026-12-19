package contracts

import (
	"context"

	"qspro-backend/internal/shared/actor"
)

// CustomRoleReader - chủ: access (vai trò tự tạo, bảng phan_quyen_vai_tro). Gọi từ users khi tạo / chuyển tài khoản theo vai trò.
//
//   - CustomRoleBase: cấp gốc (admin | subadmin | staff) của vai trò roleID; ok=false khi không có vai trò đó. Lỗi database trả nguyên.
type CustomRoleReader interface {
	CustomRoleBase(ctx context.Context, roleID string) (base string, ok bool, err error)
}

// StaffRoleChecker - chủ: access. Gọi từ users khi quản trị công ty xếp nhân viên vào nhóm quyền phòng ban (vai trò tự tạo cấp Nhân viên).
//
//   - CheckStaffRole: quyền của vai trò roleID trong phạm vi công ty của a không vượt quyền của a (super luôn được), không thì 403;
//     vai trò không dùng cho loại công ty của a (super bỏ qua) -> 400.
type StaffRoleChecker interface {
	CheckStaffRole(ctx context.Context, a *actor.Actor, roleID string) error
}

// RoleCompanyChecker - chủ: access. Gọi từ users khi gắn tài khoản vào vai trò tự tạo ở một công ty (super tạo / kéo thả tài khoản,
// quản trị công ty xếp nhóm quyền phòng ban), kể cả khi kéo tài khoản sang công ty khác mà vẫn giữ vai trò.
//
//   - CheckRoleCompany: loại của công ty companyID (cong_ty.phan_loai) thuộc danh sách loại công ty của vai trò roleID (rỗng = mọi
//     loại), không thì 400. roleID / companyID rỗng hoặc công ty không có -> nil; vai trò không có -> 404.
type RoleCompanyChecker interface {
	CheckRoleCompany(ctx context.Context, roleID, companyID string) error
}

// UserAccessDropper - chủ: access. Gọi từ users khi tài khoản rời một công ty (kéo sang công ty khác / sang "Chưa thuộc công ty"):
// xoá phân quyền riêng của tài khoản ở công ty cũ (phan_quyen, phan_quyen_chu, quyen_ncc theo (companyID, userID)) để dòng cũ
// không nằm lại rồi có hiệu lực lại khi tài khoản quay về. companyID rỗng thì không làm gì.
type UserAccessDropper interface {
	DropUserAccess(ctx context.Context, companyID, userID any) error
}
