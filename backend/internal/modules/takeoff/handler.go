package takeoff

import (
	"context"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/response"
)

// RegisterRPC: 6 hàm /api/:fn của module. Chỉ saveLineAsProduct thuộc ACTOR_FNS (index.js:127) và đi qua cửa ngõ kiểm quyền;
// addLine đi qua AddLineGated (chỉ bản Go, M14.6: chặn sản phẩm chưa duyệt). Hàm ghi bọc accRPC (N21, access_gate.go);
// các hàm ...For áp quyền mục nhỏ (item_scope.go), dùng chung cho rpc và REST.
func (s *Service) RegisterRPC(reg *rpc.Registry) {
	reg.Register("getLines", rpc.Login, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		return s.GetLinesFor(ctx, a, args.ArgU(0))
	})
	reg.Register("addLine", rpc.Login, s.accRPC("create", "QS", accLines, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		return s.AddLineFor(ctx, a, args.ArgU(0), args.ArgU(1), args.ArgU(2))
	}))
	reg.Register("addBlankLine", rpc.Login, s.accRPC("create", "QS", accLines, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		return s.AddBlankLineFor(ctx, a, args.ArgU(0), args.ArgU(1))
	}))
	reg.Register("updateLine", rpc.Login, s.accRPC("edit", "QS", accLines, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		return s.UpdateLineFor(ctx, a, args.ArgU(0), args.ArgU(1))
	}))
	reg.Register("deleteLine", rpc.Login, s.accRPC("delete", "QS", accLines, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		return s.DeleteLineFor(ctx, a, args.ArgU(0))
	}))
	reg.Register("saveLineAsProduct", rpc.Login, s.accRPC("create", "QS", accLineProduct, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		return s.SaveLineAsProductFor(ctx, a, args.ArgU(0))
	}))
}

// RegisterRoutes: REST /api/v1 (PORTING_MAP mục A). /projects/:id là mã dự án, /lines/:id là id dòng.
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	p := v1.Group("/projects", middleware.RequireLogin())
	p.GET("/:id/lines", func(c *gin.Context) {
		r, err := s.GetLinesFor(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	p.POST("/:id/lines", s.accMW("create", "QS", accLines), func(c *gin.Context) {
		b := readAddLineBody(c)
		r, err := s.AddLineFor(c.Request.Context(), actor.FromGin(c), c.Param("id"), b.Product, b.SoLuong)
		response.Result(c, r, err)
	})
	p.POST("/:id/lines/blank", s.accMW("create", "QS", accLines), func(c *gin.Context) {
		r, err := s.AddBlankLineFor(c.Request.Context(), actor.FromGin(c), c.Param("id"), middleware.Body(c))
		response.Result(c, r, err)
	})
	l := v1.Group("/lines", middleware.RequireLogin())
	l.PATCH("/:id", s.accMW("edit", "QS", accLines), func(c *gin.Context) {
		r, err := s.UpdateLineFor(c.Request.Context(), actor.FromGin(c), c.Param("id"), middleware.Body(c))
		response.Result(c, r, err)
	})
	l.DELETE("/:id", s.accMW("delete", "QS", accLines), func(c *gin.Context) {
		r, err := s.DeleteLineFor(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	l.POST("/save-as-product", s.accMW("create", "QS", accLineProduct), func(c *gin.Context) {
		r, err := s.SaveLineAsProductFor(c.Request.Context(), actor.FromGin(c), middleware.Body(c))
		response.Result(c, r, err)
	})
}
