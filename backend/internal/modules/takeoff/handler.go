package takeoff

import (
	"context"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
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
	// Route chỉ bản Go (N67, service_enroll_requests.go, migration 0108): nhà cung cấp ghi danh sản phẩm vào dự án Dezon được chia sẻ /
	// dự án chung của công ty khác = phiếu chờ duyệt; chỉ super duyệt
	reg.RegisterGoRoute(rpc.GoRoute{Name: "takeoffEnrollRequest", Method: "POST", Path: "/projects/:id/enroll-requests", Perm: rpc.Login,
		Tag: "Bóc tách", Summary: "Nhà cung cấp gửi duyệt ghi danh 1 sản phẩm vào dự án được chia sẻ -> {request}; không phải nhà cung cấp 403, dự án của mình 400, đang chờ 409",
		Fields: []rpc.GoField{{Name: "id", In: "path", Desc: "Mã dự án (maDA) được chia sẻ"},
			{Name: "product", In: "body", Type: "object", Desc: "Sản phẩm như POST /projects/:id/lines (bắt buộc ma)"},
			{Name: "soLuong", In: "body", Type: "number", Desc: "Số lượng (bỏ trống / <= 0 = 1)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "takeoffEnrollRequests", Method: "GET", Path: "/enroll-requests", Perm: rpc.Login,
		Tag: "Bóc tách", Summary: "Phiếu ghi danh sản phẩm vào dự án, mới nhất trước (tối đa 500) -> {requests}; super xem mọi công ty (x-view-company: 1 công ty), người khác: công ty mình",
		Fields: []rpc.GoField{{Name: "status", In: "query", Desc: "pending (mặc định) | approved | rejected | all"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "takeoffEnrollResolve", Method: "POST", Path: "/enroll-requests/:rid/resolve", Perm: rpc.Super,
		Tag: "Bóc tách", Summary: "Super duyệt (thêm dòng vào bóc tách của dự án đích) / từ chối phiếu ghi danh -> {request}; đã xử lý 409, dự án không còn 404",
		Fields: []rpc.GoField{{Name: "rid", In: "path", Desc: "Mã phiếu"},
			{Name: "approve", In: "body", Type: "boolean", Desc: "true = duyệt, false = từ chối"},
			{Name: "lyDo", In: "body", Desc: "Lý do (bắt buộc khi từ chối, tối đa 500 ký tự)"}}})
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
	p.POST("/:id/enroll-requests", s.accMW("create", "QS", accLines), func(c *gin.Context) {
		b := readAddLineBody(c)
		r, err := s.EnrollRequestFor(c.Request.Context(), actor.FromGin(c), c.Param("id"), b.Product, b.SoLuong)
		response.Result(c, r, err)
	})
	e := v1.Group("/enroll-requests")
	e.GET("", middleware.RequireLogin(), s.accMW("view", "QS", accLines), func(c *gin.Context) {
		r, err := s.EnrollRequests(c.Request.Context(), actor.FromGin(c), c.Query("status"))
		response.Result(c, r, err)
	})
	e.POST("/:rid/resolve", middleware.RequireSuper(), func(c *gin.Context) {
		b := middleware.Body(c)
		r, err := s.EnrollResolve(c.Request.Context(), actor.FromGin(c), c.Param("rid"), jsval.Get(b, "approve"), jsval.Get(b, "lyDo"))
		response.Result(c, r, err)
	})
}
