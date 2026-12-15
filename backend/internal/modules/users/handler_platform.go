package users

import (
	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/response"
)

// Route chỉ bản Go của cấp hệ thống "Quản trị Dezon Pro" (service_platform.go): super và Mod, chỉ super gọi; kèm route quản trị
// công ty xếp nhân viên vào nhóm quyền phòng ban.
func (s *Service) registerPlatformRPC(reg *rpc.Registry) {
	mod := []rpc.GoField{
		{Name: "hoTen", In: "body", Type: "string", Desc: "Họ tên"},
		{Name: "email", In: "body", Type: "string", Desc: "Email đăng nhập, có thể để trống"},
		{Name: "roleId", In: "body", Type: "string", Required: true, Desc: "id vai trò tự tạo cấp Nhân viên"},
		{Name: "allCompanies", In: "body", Type: "boolean", Desc: "true = mọi công ty, kể cả công ty tạo sau"},
		{Name: "companyIds", In: "body", Type: "array", Desc: "id các công ty được giao (bắt buộc khi allCompanies khác true)"},
	}
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "usersPlatform", Method: "GET", Path: "/users/platform", Perm: rpc.Super, Tag: "Tài khoản",
		Summary: "Tài khoản cấp hệ thống -> {admins: [quản trị hệ thống], mods: [Mod + roleId, allCompanies, companyIds]}",
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "usersCreateMod", Method: "POST", Path: "/users/platform", Perm: rpc.Super, Tag: "Tài khoản",
		Summary: "Tạo tài khoản Mod của Dezon Pro (đuôi .dezonpro), làm việc ở các công ty được giao -> {user}",
		Fields: append([]rpc.GoField{
			{Name: "username", In: "body", Type: "string", Required: true, Desc: "Tên đăng nhập; máy chủ nối đuôi .dezonpro"},
			{Name: "password", In: "body", Type: "string", Required: true, Desc: "Mật khẩu, tối thiểu 4 ký tự"},
		}, mod...),
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "usersUpdateMod", Method: "PUT", Path: "/users/:id/platform", Perm: rpc.Super, Tag: "Tài khoản",
		Summary: "Sửa Mod: họ tên, email, vai trò, công ty được giao (thay cả danh sách) -> {user}",
		Fields:  append([]rpc.GoField{{Name: "id", In: "path", Type: "string", Required: true, Desc: "id tài khoản Mod"}}, mod...),
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "usersDepartmentRole", Method: "PUT", Path: "/users/:id/department-role", Perm: rpc.Admin, Tag: "Tài khoản",
		Summary: "Quản trị công ty xếp nhân viên vào nhóm quyền phòng ban do Dezon Pro đặt -> {user}",
		Fields: []rpc.GoField{
			{Name: "id", In: "path", Type: "string", Required: true, Desc: "id nhân viên cùng công ty"},
			{Name: "roleId", In: "body", Type: "string", Desc: "id vai trò tự tạo cấp Nhân viên; null = bỏ nhóm quyền"},
		},
	})
}

func (s *Service) registerPlatformRoutes(v1 *gin.RouterGroup) {
	v1.GET("/users/platform", middleware.RequireSuper(), func(c *gin.Context) {
		r, err := s.Platform(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	v1.POST("/users/platform", middleware.RequireSuper(), func(c *gin.Context) {
		r, err := s.CreateMod(c.Request.Context(), actor.FromGin(c), bodyMap(c))
		response.Result(c, r, err)
	})
	v1.PUT("/users/:id/platform", middleware.RequireSuper(), func(c *gin.Context) {
		r, err := s.UpdateMod(c.Request.Context(), actor.FromGin(c), c.Param("id"), bodyMap(c))
		response.Result(c, r, err)
	})
	v1.PUT("/users/:id/department-role", middleware.RequireAdmin(), func(c *gin.Context) {
		r, err := s.SetDepartmentRole(c.Request.Context(), actor.FromGin(c), c.Param("id"), bodyMap(c))
		response.Result(c, r, err)
	})
}
