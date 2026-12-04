package paintcolors

import (
	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/response"
	"qspro-backend/internal/shared/validator"
)

// RegisterRPC: chỉ khai route REST "chỉ bản Go" (không có hàm /api/:fn).
func (s *Service) RegisterRPC(reg *rpc.Registry) {
	reg.RegisterGoRoute(rpc.GoRoute{Name: "paintColorsList", Method: "GET", Path: "/paint-colors", Perm: rpc.Login, Tag: "Bảng màu sơn",
		Summary: "Màu sơn của công ty theo hãng, xếp theo mã màu: {colors: [{code, effect, name, hex, r, g, b, c, m, y, k, status}], brands}",
		Fields:  []rpc.GoField{{Name: "brand", In: "query", Desc: "Hãng (vd Dulux); bỏ trống = mọi hãng"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "paintColorsImport", Method: "POST", Path: "/paint-colors/import", Perm: rpc.Admin, Tag: "Bảng màu sơn",
		Summary: "Nhập bảng màu của 1 hãng (thay toàn bộ màu của hãng đó trong công ty): {brand, count, duplicates}",
		Fields: []rpc.GoField{{Name: "brand", In: "body", Required: true, Desc: "Hãng"},
			{Name: "colors", In: "body", Type: "array", Required: true,
				Desc: "[{code, effect, name, originalName, r, g, b, hex, c, m, y, k, status}], tối đa 20000 dòng"}}})
}

// RegisterRoutes: REST /api/v1/paint-colors, khớp từng GoRoute ở trên.
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	g := v1.Group("/paint-colors")
	g.GET("", middleware.RequireLogin(), func(c *gin.Context) {
		r, err := s.List(c.Request.Context(), actor.FromGin(c), c.Query("brand"))
		response.Result(c, r, err)
	})
	g.POST("/import", middleware.RequireAdmin(), func(c *gin.Context) {
		body, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.Import(c.Request.Context(), actor.FromGin(c), body)
		response.Result(c, r, err)
	})
}
