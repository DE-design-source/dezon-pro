package users

import (
	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/response"
)

// Route chỉ bản Go xếp tài khoản vào công ty / vai trò (2026-12-14, tab Công ty): chỉ super. Gắn thẳng trên /api/v1 với
// RequireSuper (không qua group /users có RequireStaffManager: nhân viên phải nhận 403 "Chỉ quản trị hệ thống" như Perm Super).
func (s *Service) registerPlacementRPC(reg *rpc.Registry) {
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "usersUnassigned", Method: "GET", Path: "/users/unassigned", Perm: rpc.Super, Tag: "Tài khoản",
		Summary: "Tài khoản chưa thuộc công ty nào (không gồm quản trị hệ thống) -> {users: [tài khoản]}",
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "usersCreatePlaced", Method: "POST", Path: "/users/placed", Perm: rpc.Super, Tag: "Tài khoản",
		Summary: "Tạo tài khoản ở 1 công ty (hoặc chưa thuộc công ty) với vai trò cấp hoặc vai trò tự tạo -> {user}",
		Fields: []rpc.GoField{
			{Name: "username", In: "body", Type: "string", Required: true, Desc: "Tên đăng nhập; có công ty thì máy chủ nối đuôi .<mã công ty>"},
			{Name: "password", In: "body", Type: "string", Required: true, Desc: "Mật khẩu, tối thiểu 4 ký tự"},
			{Name: "hoTen", In: "body", Type: "string", Desc: "Họ tên"},
			{Name: "email", In: "body", Type: "string", Desc: "Email, không trùng tài khoản khác trong công ty"},
			{Name: "congTyId", In: "body", Type: "string", Desc: "id công ty; null = chưa thuộc công ty"},
			{Name: "role", In: "body", Type: "string", Desc: "admin | subadmin | staff (bỏ qua khi có roleId)"},
			{Name: "roleId", In: "body", Type: "string", Desc: "id vai trò tự tạo; có thì vai trò = cấp gốc của vai trò đó"},
		},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "usersPlacement", Method: "PUT", Path: "/users/:id/placement", Perm: rpc.Super, Tag: "Tài khoản",
		Summary: "Kéo thả tài khoản sang công ty / vai trò khác (đổi đuôi tên đăng nhập theo mã công ty) -> {user}",
		Fields: []rpc.GoField{
			{Name: "id", In: "path", Type: "string", Required: true, Desc: "id tài khoản (không phải quản trị hệ thống)"},
			{Name: "congTyId", In: "body", Type: "string", Desc: "id công ty đích; null = chưa thuộc công ty"},
			{Name: "role", In: "body", Type: "string", Desc: "admin | subadmin | staff (bỏ qua khi có roleId)"},
			{Name: "roleId", In: "body", Type: "string", Desc: "id vai trò tự tạo; null = không theo vai trò tự tạo"},
		},
	})
}

func (s *Service) registerPlacementRoutes(v1 *gin.RouterGroup) {
	v1.GET("/users/unassigned", middleware.RequireSuper(), func(c *gin.Context) {
		r, err := s.UnassignedUsers(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	v1.POST("/users/placed", middleware.RequireSuper(), func(c *gin.Context) {
		r, err := s.CreatePlaced(c.Request.Context(), actor.FromGin(c), bodyMap(c))
		response.Result(c, r, err)
	})
	v1.PUT("/users/:id/placement", middleware.RequireSuper(), func(c *gin.Context) {
		r, err := s.Placement(c.Request.Context(), actor.FromGin(c), c.Param("id"), bodyMap(c))
		response.Result(c, r, err)
	})
}
