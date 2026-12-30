package quoterequests

import (
	"context"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/response"
	"qspro-backend/internal/shared/validator"
)

const (
	tagSender   = "Gửi yêu cầu báo giá"
	tagSupplier = "Báo giá của nhà cung cấp"
)

// RegisterRPC: khai các route chỉ bản Go.
func (s *Service) RegisterRPC(reg *rpc.Registry) {
	id := rpc.GoField{Name: "id", In: "path", Required: true, Desc: "Mã yêu cầu báo giá"}
	ver := rpc.GoField{Name: "version", In: "body", Type: "number", Required: true, Desc: "Phiên bản đang thấy, cũ -> 409"}
	for _, g := range []rpc.GoRoute{
		{Name: "qrList", Method: "GET", Path: "/quote-requests", Tag: tagSender, Summary: "Yêu cầu báo giá của công ty, mới trước -> {requests}"},
		{Name: "qrSuppliers", Method: "GET", Path: "/quote-requests/suppliers", Tag: tagSender,
			Summary: "Công ty nhà cung cấp đang hoạt động để chọn người nhận -> {suppliers: [{id, name, accounts}]}"},
		{Name: "qrColumns", Method: "GET", Path: "/quote-requests/columns", Tag: tagSender,
			Summary: "Cột chọn được khi gửi: của dòng bóc tách (group rỗng) và thông số sản phẩm (group = ngành) -> {columns: [{key, label, group}]}"},
		{Name: "qrUnread", Method: "GET", Path: "/quote-requests/unread", Tag: tagSender, Summary: "Yêu cầu có báo giá mới mà người đang đăng nhập chưa mở xem -> {ids}"},
		{Name: "qrCreate", Method: "POST", Path: "/quote-requests", Tag: tagSender, Summary: "Gửi dòng bóc tách của 1 dự án cho các nhà cung cấp, mỗi nhà cung cấp một danh sách riêng (groups) hoặc chung danh sách (lineIds + supplierIds) -> {requests}",
			Fields: []rpc.GoField{{Name: "projectCode", In: "body", Type: "string", Required: true, Desc: "Mã dự án của công ty"},
				{Name: "groups", In: "body", Type: "array", Desc: "[{supplierId, lineIds, message}] dòng riêng của từng nhà cung cấp, tối đa 50 nhà cung cấp và 1000 dòng khác nhau; " +
					"message = lời nhắn riêng, tối đa 2000 ký tự, không gửi / null = dùng message chung, \"\" = không nhắn; " +
					"không gửi kèm lineIds, supplierIds"},
				{Name: "lineIds", In: "body", Type: "array", Desc: "Khi không có groups: mã dòng bóc tách gửi cho mọi nhà cung cấp, tối đa 1000"},
				{Name: "supplierIds", In: "body", Type: "array", Desc: "Khi không có groups: mã công ty nhà cung cấp, tối đa 50"},
				{Name: "message", In: "body", Type: "string", Desc: "Lời nhắn chung, tối đa 2000 ký tự"},
				{Name: "deadline", In: "body", Type: "string", Desc: "Hạn báo giá YYYY-MM-DD, trống = không hạn"},
				{Name: "columns", In: "body", Type: "array", Desc: "Cột nhà cung cấp thấy ngoài tên và số lượng, tối đa 40, khoá theo GET /quote-requests/columns " +
					"(sp.* = thông số sản phẩm, máy chủ tự đọc từ danh mục). Không gửi = image, productCode, brand, description, dimensions, unit; [] = chỉ tên và số lượng"},
				{Name: "priceKind", In: "body", Type: "string", Desc: "Gửi kèm đơn giá của dự án để nhà cung cấp sửa: retail (giá bán lẻ), dealer (giá đại lý), sale (đơn giá bán). Không gửi / null / rỗng = không gửi giá"}}},
		{Name: "qrGet", Method: "GET", Path: "/quote-requests/:id", Tag: tagSender, Summary: "Chi tiết 1 yêu cầu kèm dòng hàng và giá đã báo", Fields: []rpc.GoField{id}},
		{Name: "qrView", Method: "POST", Path: "/quote-requests/:id/view", Tag: tagSender, Summary: "Đã mở xem yêu cầu: thông báo báo giá của nó thành đã đọc -> {id}",
			Fields: []rpc.GoField{id}},
		{Name: "qrUpdate", Method: "PATCH", Path: "/quote-requests/:id", Tag: tagSender, Summary: "Chọn, từ chối, mở lại hoặc sửa hạn / lời nhắn -> thẻ",
			Fields: []rpc.GoField{id, ver, {Name: "status", In: "body", Type: "string", Desc: "sent / quoted / chosen / rejected"},
				{Name: "reason", In: "body", Type: "string", Desc: "Lý do từ chối, tối đa 500 ký tự"},
				{Name: "deadline", In: "body", Type: "string", Desc: "YYYY-MM-DD hoặc null"}, {Name: "message", In: "body", Type: "string"}}},
		{Name: "qrDelete", Method: "DELETE", Path: "/quote-requests/:id", Tag: tagSender, Summary: "Xoá yêu cầu Đã gửi hoặc Từ chối -> {id}",
			Fields: []rpc.GoField{id, {Name: "version", In: "query", Type: "number", Required: true, Desc: "Phiên bản đang thấy, cũ -> 409"}}},
		{Name: "sqList", Method: "GET", Path: "/supplier-quotes", Tag: tagSupplier, Summary: "Yêu cầu báo giá gửi cho công ty nhà cung cấp của phiên -> {requests}"},
		{Name: "sqGet", Method: "GET", Path: "/supplier-quotes/:id", Tag: tagSupplier, Summary: "Chi tiết 1 yêu cầu kèm dòng hàng", Fields: []rpc.GoField{id}},
		{Name: "sqView", Method: "POST", Path: "/supplier-quotes/:id/view", Tag: tagSupplier, Summary: "Ghi giờ mở yêu cầu lần đầu -> {viewedAt}", Fields: []rpc.GoField{id}},
		{Name: "sqSave", Method: "PUT", Path: "/supplier-quotes/:id", Tag: tagSupplier, Summary: "Lưu nháp hoặc gửi báo giá: đơn giá, số lượng, thêm / bỏ dòng (dòng bóc tách của bên gửi không đổi) -> chi tiết",
			Fields: []rpc.GoField{id, ver, {Name: "submit", In: "body", Type: "boolean", Required: true, Desc: "true = gửi báo giá, false = lưu nháp"},
				{Name: "items", In: "body", Type: "array", Desc: "Dòng đang có: [{id, unitPrice (số nguyên đồng hoặc null), note, quantity (> 0, tối đa 3 số lẻ; null = số bên gửi yêu cầu), excluded (true = không báo giá dòng này)}]; " +
					"khoá không gửi giữ nguyên. Dòng do nhà cung cấp thêm sửa được cả các khoá nội dung như addedItems"},
				{Name: "addedItems", In: "body", Type: "array", Desc: "Dòng nhà cung cấp thêm, xếp sau các dòng đang có, tối đa 500 dòng mỗi yêu cầu: [{productName (bắt buộc), productCode, brand, description, dimensions, " +
					"image (/files/... hoặc http, https), unit, productType, floor, room, drawingCode, quantity (> 0), unitPrice, note}]"},
				{Name: "removedItems", In: "body", Type: "array", Desc: "Mã dòng do nhà cung cấp thêm cần xoá; mã dòng của bên gửi -> 400"},
				{Name: "vatPct", In: "body", Type: "number", Desc: "0-100 hoặc null"}, {Name: "deliveryNote", In: "body", Type: "string"},
				{Name: "validUntil", In: "body", Type: "string", Desc: "YYYY-MM-DD hoặc null"}, {Name: "note", In: "body", Type: "string"}}},
		{Name: "sqDecline", Method: "POST", Path: "/supplier-quotes/:id/decline", Tag: tagSupplier, Summary: "Từ chối báo giá -> chi tiết",
			Fields: []rpc.GoField{id, ver, {Name: "reason", In: "body", Type: "string", Required: true, Desc: "Lý do, tối đa 500 ký tự"}}},
	} {
		g.Perm = rpc.Login
		reg.RegisterGoRoute(g)
	}
}

// RegisterRoutes: gắn route gin tương ứng; quyền chi tiết kiểm trong service.
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	type (
		plain  func(ctx context.Context, a *actor.Actor) (*omap.Map, error)
		byID   func(ctx context.Context, a *actor.Actor, id string) (*omap.Map, error)
		byBody func(ctx context.Context, a *actor.Actor, id string, body *omap.Map) (*omap.Map, error)
	)
	list := func(f plain) gin.HandlerFunc {
		return func(c *gin.Context) {
			r, err := f(c.Request.Context(), actor.FromGin(c))
			response.Result(c, r, err)
		}
	}
	one := func(f byID) gin.HandlerFunc {
		return func(c *gin.Context) {
			r, err := f(c.Request.Context(), actor.FromGin(c), c.Param("id"))
			response.Result(c, r, err)
		}
	}
	write := func(f byBody) gin.HandlerFunc {
		return func(c *gin.Context) {
			b, err := validator.Body(c)
			if err != nil {
				response.Error(c, err)
				return
			}
			r, err := f(c.Request.Context(), actor.FromGin(c), c.Param("id"), b)
			response.Result(c, r, err)
		}
	}

	g := v1.Group("/quote-requests", middleware.RequireLogin())
	g.GET("", list(s.List))
	g.GET("/suppliers", list(s.Suppliers))
	g.GET("/columns", list(s.Columns))
	g.GET("/unread", list(s.Unread))
	g.POST("", write(func(ctx context.Context, a *actor.Actor, _ string, b *omap.Map) (*omap.Map, error) {
		return s.Create(ctx, a, b)
	}))
	g.GET("/:id", one(s.Get))
	g.POST("/:id/view", one(s.View))
	g.PATCH("/:id", write(s.Update))
	g.DELETE("/:id", func(c *gin.Context) {
		r, err := s.Delete(c.Request.Context(), actor.FromGin(c), c.Param("id"), c.Query("version"))
		response.Result(c, r, err)
	})

	q := v1.Group("/supplier-quotes", middleware.RequireLogin())
	q.GET("", list(s.SupplierList))
	q.GET("/:id", one(s.SupplierGet))
	q.POST("/:id/view", one(s.SupplierView))
	q.PUT("/:id", write(s.SupplierSave))
	q.POST("/:id/decline", write(s.SupplierDecline))
}
