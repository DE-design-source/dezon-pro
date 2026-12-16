package purchasing

import (
	"context"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/response"
	"qspro-backend/internal/shared/validator"
)

// RegisterRPC: 11 hàm /api/:fn + 1 route chỉ bản Go (getMyDeXuat). getPurchaseOrders và getDeXuatList không thuộc ACTOR_FNS; 6 hàm duyệt thuộc ADMIN_FNS (I:118-135).
// Phân quyền 3 cấp (N21, access_gate.go): hàm của nhân viên + 2 hàm duyệt bọc accRPC (tab Mua hàng của QS hoặc trang Mua hàng);
// 4 hàm đọc danh sách / chi tiết của admin giữ nguyên (tab Quản trị luôn gọi, công ty tắt Mua hàng vẫn ra danh sách rỗng).
func (s *Service) RegisterRPC(reg *rpc.Registry) {
	reg.Register("sendPurchaseRequest", rpc.Login, s.accRPC("create", "Mua hàng", accMua, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		return s.SendPurchaseRequestGated(ctx, a, args.ArgU(0))
	}))
	reg.Register("getPurchaseOrders", rpc.Login, s.accRPC("view", "Mua hàng", accMua, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		r, err := s.GetPurchaseOrders(ctx, args.ArgU(0))
		return s.giaFor(ctx, a, r, err)
	}))
	reg.Register("setPurchaseStatus", rpc.Login, s.accRPC("edit", "Mua hàng", accMua, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		return s.SetPurchaseStatus(ctx, a, args.ArgU(0), args.ArgU(1))
	}))
	reg.Register("getDeXuatList", rpc.Login, s.accRPC("view", "Mua hàng", accMua, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		r, err := s.GetDeXuatList(ctx, args.ArgU(0))
		return s.giaFor(ctx, a, r, err)
	}))
	reg.Register("sendDeXuat", rpc.Login, s.accRPC("create", "Mua hàng", accMua, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		return s.SendDeXuatGated(ctx, a, args.ArgU(0))
	}))
	reg.Register("listPurchaseRequests", rpc.Admin, func(ctx context.Context, a *actor.Actor, _ rpc.Args) (any, error) {
		r, err := s.ListPurchaseRequests(ctx, a)
		return s.giaFor(ctx, a, r, err)
	})
	reg.Register("getPurchaseOrder", rpc.Admin, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		r, err := s.GetPurchaseOrder(ctx, a, args.ArgU(0))
		return s.giaFor(ctx, a, r, err)
	})
	reg.Register("resolvePurchaseRequest", rpc.Admin, s.accRPC("approve", "Mua hàng", accMua, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		return s.ResolvePurchaseRequest(ctx, a, args.ArgU(0), args.ArgU(1))
	}))
	reg.Register("listDeXuat", rpc.Admin, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		r, err := s.ListDeXuat(ctx, a, args.ArgU(0))
		return s.giaFor(ctx, a, r, err)
	})
	reg.Register("getDeXuat", rpc.Admin, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		r, err := s.GetDeXuat(ctx, a, args.ArgU(0))
		return s.giaFor(ctx, a, r, err)
	})
	reg.Register("resolveDeXuat", rpc.Admin, s.accRPC("approve", "Mua hàng", accMua, func(ctx context.Context, a *actor.Actor, args rpc.Args) (any, error) {
		return s.ResolveDeXuat(ctx, a, args.ArgU(0), args.ArgU(1))
	}))
	reg.RegisterGoRoute(rpc.GoRoute{Name: "getMyDeXuat", Method: "GET", Path: "/my-proposals/:code", Perm: rpc.Login,
		Tag: "Mua hàng", Summary: "Chi tiết phiếu đề xuất của chính mình (admin / super: mọi phiếu của công ty)",
		Fields: []rpc.GoField{{Name: "code", In: "path", Desc: "Mã phiếu đề xuất (CK-... / TT-...)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "purchaseOverview", Method: "GET", Path: "/purchase-overview", Perm: rpc.Login,
		Tag: "Mua hàng", Summary: "Mọi đơn mua hàng và phiếu đề xuất của công ty kèm chi tiết, đọc gộp 1 lần (đơn có thêm maDA)"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "supplierOrders", Method: "GET", Path: "/supplier-orders", Perm: rpc.Login,
		Tag: "Mua hàng", Summary: "Quản lý đơn hàng: đơn mua hàng gửi tới nhà cung cấp (tài khoản NCC: chỉ NCC của mình; admin: mọi đơn) kèm đã trả, công nợ, tổng hợp"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "supplierOrder", Method: "GET", Path: "/supplier-orders/:code", Perm: rpc.Login,
		Tag: "Mua hàng", Summary: "Chi tiết 1 đơn ở Quản lý đơn hàng: dòng sản phẩm + các lần thanh toán",
		Fields: []rpc.GoField{{Name: "code", In: "path", Desc: "Mã đơn (MH-...)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "supplierOrderStatus", Method: "PATCH", Path: "/supplier-orders/:code/status", Perm: rpc.Login,
		Tag: "Mua hàng", Summary: "Nhà cung cấp / admin đổi trạng thái xử lý đơn (Mới, Đã xác nhận, Đang giao, Đã giao, Huỷ)",
		Fields: []rpc.GoField{{Name: "code", In: "path", Desc: "Mã đơn (MH-...)"}, {Name: "status", In: "body", Desc: "Trạng thái mới"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "supplierOrderPay", Method: "POST", Path: "/supplier-orders/:code/payments", Perm: rpc.Login,
		Tag: "Mua hàng", Summary: "Ghi nhận 1 lần thanh toán của đơn (không vượt công nợ còn lại)",
		Fields: []rpc.GoField{{Name: "code", In: "path", Desc: "Mã đơn (MH-...)"}, {Name: "amount", In: "body", Desc: "Số tiền (VND, > 0)"},
			{Name: "date", In: "body", Desc: "Ngày thanh toán YYYY-MM-DD (trống = hôm nay)"}, {Name: "note", In: "body", Desc: "Ghi chú, tối đa 500 ký tự"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "supplierOrderPayDelete", Method: "DELETE", Path: "/supplier-orders/:code/payments/:pid", Perm: rpc.Login,
		Tag: "Mua hàng", Summary: "Xoá 1 lần thanh toán ghi nhầm",
		Fields: []rpc.GoField{{Name: "code", In: "path", Desc: "Mã đơn (MH-...)"}, {Name: "pid", In: "path", Desc: "Id lần thanh toán"}}})
}

// RegisterRoutes: REST /api/v1 (PORTING_MAP mục A), gọi đúng các phương thức mà cổng rpc gọi.
// :id là mã dự án (cùng tên tham số với module projects / takeoff), :code là mã đơn / mã phiếu.
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	login, admin := middleware.RequireLogin(), middleware.RequireAdmin()

	p := v1.Group("/projects", login)
	p.GET("/:id/purchase-orders", s.accMW("view", "Mua hàng", accMua), func(c *gin.Context) {
		r, err := s.GetPurchaseOrders(c.Request.Context(), c.Param("id"))
		out, err := s.giaFor(c.Request.Context(), actor.FromGin(c), r, err)
		response.Result(c, out, err)
	})
	p.GET("/:id/proposals", s.accMW("view", "Mua hàng", accMua), func(c *gin.Context) {
		r, err := s.GetDeXuatList(c.Request.Context(), c.Param("id"))
		out, err := s.giaFor(c.Request.Context(), actor.FromGin(c), r, err)
		response.Result(c, out, err)
	})

	po := v1.Group("/purchase-orders")
	po.POST("", login, s.accMW("create", "Mua hàng", accMua), func(c *gin.Context) {
		r, err := s.SendPurchaseRequestGated(c.Request.Context(), actor.FromGin(c), middleware.Body(c))
		response.Result(c, r, err)
	})
	po.GET("", admin, func(c *gin.Context) {
		r, err := s.ListPurchaseRequests(c.Request.Context(), actor.FromGin(c))
		out, err := s.giaFor(c.Request.Context(), actor.FromGin(c), r, err)
		response.Result(c, out, err)
	})
	po.GET("/:code", admin, func(c *gin.Context) {
		r, err := s.GetPurchaseOrder(c.Request.Context(), actor.FromGin(c), c.Param("code"))
		out, err := s.giaFor(c.Request.Context(), actor.FromGin(c), r, err)
		response.Result(c, out, err)
	})
	po.PATCH("/:code/status", login, s.accMW("edit", "Mua hàng", accMua), func(c *gin.Context) {
		r, err := s.SetPurchaseStatus(c.Request.Context(), actor.FromGin(c), c.Param("code"), bodyKey(c, "status"))
		response.Result(c, r, err)
	})
	po.POST("/:code/resolve", admin, s.accMW("approve", "Mua hàng", accMua), func(c *gin.Context) {
		r, err := s.ResolvePurchaseRequest(c.Request.Context(), actor.FromGin(c), c.Param("code"), bodyKey(c, "approve"))
		response.Result(c, r, err)
	})

	// route chỉ bản Go (M13.1), khai ở RegisterRPC
	v1.GET("/my-proposals/:code", login, s.accMW("view", "Mua hàng", accMua), func(c *gin.Context) {
		r, err := s.GetMyDeXuat(c.Request.Context(), actor.FromGin(c), c.Param("code"))
		out, err := s.giaFor(c.Request.Context(), actor.FromGin(c), r, err)
		response.Result(c, out, err)
	})

	v1.GET("/purchase-overview", login, s.accMW("view", "Mua hàng", accMua), func(c *gin.Context) {
		r, err := s.PurchaseOverview(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})

	dx := v1.Group("/proposals")
	dx.POST("", login, s.accMW("create", "Mua hàng", accMua), func(c *gin.Context) {
		r, err := s.SendDeXuatGated(c.Request.Context(), actor.FromGin(c), middleware.Body(c))
		response.Result(c, r, err)
	})
	dx.GET("", admin, func(c *gin.Context) {
		r, err := s.ListDeXuat(c.Request.Context(), actor.FromGin(c), validator.Query(c, "loai"))
		out, err := s.giaFor(c.Request.Context(), actor.FromGin(c), r, err)
		response.Result(c, out, err)
	})
	dx.GET("/:code", admin, func(c *gin.Context) {
		r, err := s.GetDeXuat(c.Request.Context(), actor.FromGin(c), c.Param("code"))
		out, err := s.giaFor(c.Request.Context(), actor.FromGin(c), r, err)
		response.Result(c, out, err)
	})
	dx.POST("/:code/resolve", admin, s.accMW("approve", "Mua hàng", accMua), func(c *gin.Context) {
		r, err := s.ResolveDeXuat(c.Request.Context(), actor.FromGin(c), c.Param("code"), bodyKey(c, "approve"))
		response.Result(c, r, err)
	})

	// Quản lý đơn hàng (phiếu IT #116, #117, service_supplier_orders.go): quyền kiểm trong service (tài khoản NCC hoặc admin)
	so := v1.Group("/supplier-orders", login)
	so.GET("", func(c *gin.Context) {
		r, err := s.SupplierOrders(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	so.GET("/:code", func(c *gin.Context) {
		r, err := s.SupplierOrder(c.Request.Context(), actor.FromGin(c), c.Param("code"))
		response.Result(c, r, err)
	})
	so.PATCH("/:code/status", func(c *gin.Context) {
		r, err := s.SetSupplierOrderStatus(c.Request.Context(), actor.FromGin(c), c.Param("code"), bodyKey(c, "status"))
		response.Result(c, r, err)
	})
	so.POST("/:code/payments", func(c *gin.Context) {
		r, err := s.AddSupplierPayment(c.Request.Context(), actor.FromGin(c), c.Param("code"), middleware.Body(c))
		response.Result(c, r, err)
	})
	so.DELETE("/:code/payments/:pid", func(c *gin.Context) {
		r, err := s.DeleteSupplierPayment(c.Request.Context(), actor.FromGin(c), c.Param("code"), c.Param("pid"))
		response.Result(c, r, err)
	})
}
