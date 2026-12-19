package settings

import (
	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/response"
)

// RegisterRPC: không có hàm /api/:fn, chỉ khai route chỉ bản Go.
func (s *Service) RegisterRPC(reg *rpc.Registry) {
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "getSystemDefaults", Method: "GET", Path: "/system-defaults", Perm: rpc.Login, Tag: "Hệ thống",
		Summary: "Cài đặt mặc định toàn hệ thống do Siêu quản trị viên lưu -> {appearance, general, display, updatedAt, updatedBy} " +
			"(mục chưa lưu = null; database chưa migrate 0047 -> toàn null); thêm newCompany {tinhNang, gioiHanUser} khi đã đặt gói công ty mới",
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "saveSystemDefault", Method: "PUT", Path: "/system-defaults/:section", Perm: rpc.Super, Tag: "Hệ thống",
		Summary: "Lưu cài đặt mặc định 1 mục cho toàn hệ thống (chỉ Siêu quản trị viên) -> {ok}; value null / bỏ trống = xoá mặc định của mục",
		Fields: []rpc.GoField{
			{Name: "section", In: "path", Type: "string", Required: true, Desc: "appearance | general | display | newCompany | companyTypes"},
			{Name: "value", In: "body", Type: "object", Desc: "object mặc định của mục (tối đa 64 KB JSON); null = xoá"},
		},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "settingsCompanyTypes", Method: "GET", Path: "/company-types", Perm: rpc.Public, Tag: "Hệ thống",
		Summary: "Hạng mục công ty (phân loại người dùng) cho trang Đăng ký / Quản trị Dezon Pro -> {groups: [{key, ten, items: [{key, ten, custom}]}], " +
			"them: [{key, ten, nhom}], sua: {key: {ten, nhom}}}; hạng mục có sẵn (tên / nhóm sau khi super đổi) + hạng mục super tự thêm (mục mặc định companyTypes)",
	})
}

// RegisterRoutes: REST dưới /api/v1/system-defaults và GET /api/v1/company-types (công khai).
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	g := v1.Group("/system-defaults")
	g.GET("", middleware.RequireLogin(), func(c *gin.Context) {
		r, err := s.GetDefaultsFor(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.PUT("/:section", middleware.RequireSuper(), func(c *gin.Context) {
		r, err := s.SaveDefault(c.Request.Context(), actor.FromGin(c), c.Param("section"), middleware.BodyMap(c).Val("value"))
		response.Result(c, r, err)
	})
	v1.GET("/company-types", func(c *gin.Context) {
		r, err := s.CompanyTypes(c.Request.Context())
		response.Result(c, r, err)
	})
}
