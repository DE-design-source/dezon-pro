package requests

import (
	"net/url"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/response"
)

const tag = "Yêu cầu"

func (s *Service) RegisterRPC(reg *rpc.Registry) {
	reg.RegisterGoRoute(rpc.GoRoute{Name: "workbenchRequestsCatalog", Method: "GET", Path: "/workbench/requests/catalog",
		Perm: rpc.Login, Tag: tag, Summary: "8 loại yêu cầu và capability configured/canSubmit theo tenant/actor"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "workbenchRequestAccounts", Method: "GET", Path: "/workbench/requests/accounts",
		Perm: rpc.Login, Tag: tag, Summary: "Danh bạ tối thiểu tài khoản active cùng công ty để chọn người duyệt",
		Fields: []rpc.GoField{
			{Name: "q", In: "query", Type: "string", Desc: "Tìm theo tên/tài khoản/phòng (không dấu)"},
			{Name: "limit", In: "query", Type: "integer", Desc: "1..100 (mặc định 50)"},
			{Name: "cursor", In: "query", Type: "string", Desc: "Con trỏ trang"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "workbenchRequestTemplate", Method: "GET", Path: "/workbench/requests/templates/:type",
		Perm: rpc.Login, Tag: tag, Summary: "Mẫu bước duyệt gợi ý của loại đơn cho người tạo",
		Fields: []rpc.GoField{{Name: "type", In: "path", Required: true, Desc: "Một trong 8 loại"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "workbenchRequestsPolicies", Method: "GET", Path: "/workbench/requests/policies",
		Perm: rpc.Admin, Tag: tag, Summary: "Admin công ty đọc cấu hình quy trình 8 loại và danh bạ tài khoản active cùng công ty"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "workbenchRequestsPolicyUpdate", Method: "PUT", Path: "/workbench/requests/policies/:type",
		Perm: rpc.Admin, Tag: tag, Summary: "Admin công ty cập nhật cấu hình bước duyệt theo type, version CAS",
		Fields: []rpc.GoField{
			{Name: "type", In: "path", Required: true, Desc: "Loại yêu cầu"},
			{Name: "enabled", In: "body", Type: "boolean", Required: true, Desc: "Bật/tắt loại"},
			{Name: "steps", In: "body", Type: "array", Required: true, Desc: "[{label, approverIds:[uuid]}]"},
			{Name: "version", In: "body", Type: "integer", Required: true, Desc: "0 khi tạo, bằng version hiện tại khi sửa"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "workbenchRequestsMine", Method: "GET", Path: "/workbench/requests/mine",
		Perm: rpc.Login, Tag: tag, Summary: "Danh sách phiếu của chính actor, lọc trạng thái server-side",
		Fields: []rpc.GoField{
			{Name: "status", In: "query", Type: "string", Desc: "all | pending | approved | rejected"},
			{Name: "limit", In: "query", Type: "integer", Desc: "1..100 (mặc định 25)"},
			{Name: "cursor", In: "query", Type: "string", Desc: "Con trỏ trang"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "workbenchRequestsInbox", Method: "GET", Path: "/workbench/requests/inbox",
		Perm: rpc.Login, Tag: tag, Summary: "Phiếu đang chờ chính actor ở bước active, không gồm phiếu của mình",
		Fields: []rpc.GoField{
			{Name: "limit", In: "query", Type: "integer", Desc: "1..100 (mặc định 25)"},
			{Name: "cursor", In: "query", Type: "string", Desc: "Con trỏ trang"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "workbenchRequestsDetail", Method: "GET", Path: "/workbench/requests/:id",
		Perm: rpc.Login, Tag: tag, Summary: "Chi tiết phiếu + timeline cho owner, approver được giao hoặc admin có quyền quản trị",
		Fields: []rpc.GoField{{Name: "id", In: "path", Required: true, Desc: "ID phiếu dạng chuỗi số nguyên dương"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "workbenchRequestsCreate", Method: "POST", Path: "/workbench/requests",
		Perm: rpc.Login, Tag: tag, Summary: "Tạo phiếu request-only cho 8 loại; bắt buộc cấu hình + idempotencyKey UUID v4",
		Fields: []rpc.GoField{
			{Name: "type", In: "body", Type: "string", Required: true, Desc: "Một trong 8 loại"},
			{Name: "fields", In: "body", Type: "object", Required: true, Desc: "Đúng schema loại"},
			{Name: "reason", In: "body", Type: "string", Desc: "Lý do (bắt buộc trừ resignation)"},
			{Name: "idempotencyKey", In: "body", Type: "string", Required: true, Desc: "UUID v4 chống gửi trùng"},
			{Name: "steps", In: "body", Type: "array", Desc: "Tùy chọn: [{label, approverIds:[uuid]}] 1..10 bước"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "workbenchRequestsDecision", Method: "POST", Path: "/workbench/requests/:id/decision",
		Perm: rpc.Login, Tag: tag, Summary: "Người được giao bước active quyết định approve/reject với version CAS",
		Fields: []rpc.GoField{
			{Name: "id", In: "path", Required: true, Desc: "ID phiếu"},
			{Name: "version", In: "body", Type: "integer", Required: true, Desc: "Version hiện tại"},
			{Name: "decision", In: "body", Type: "string", Required: true, Desc: "approve | reject"},
			{Name: "note", In: "body", Type: "string", Desc: "Bắt buộc khi reject; tối đa 2000 ký tự"},
		}})
}

func checkQuery(c *gin.Context, allowed ...string) (url.Values, error) {
	q := c.Request.URL.Query()
	ok := make(map[string]bool, len(allowed))
	for _, k := range allowed {
		ok[k] = true
	}
	for k, vals := range q {
		if !ok[k] {
			return nil, badInput("Tham số không hợp lệ: " + k)
		}
		if len(vals) != 1 {
			return nil, badInput("Tham số bị lặp: " + k)
		}
	}
	return q, nil
}

func bodyObject(c *gin.Context) (*omap.Map, error) {
	m, ok := middleware.Body(c).(*omap.Map)
	if !ok || m == nil {
		return nil, badInput("Thân yêu cầu phải là object")
	}
	return m, nil
}

func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	g := v1.Group("/workbench/requests", middleware.RequireLogin())
	login, admin := middleware.RequireLogin(), middleware.RequireAdmin()

	g.GET("/catalog", func(c *gin.Context) {
		if _, err := checkQuery(c); err != nil {
			response.Result(c, nil, err)
			return
		}
		r, err := s.Catalog(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	policies := v1.Group("/workbench/requests/policies", login, admin)
	policies.GET("", func(c *gin.Context) {
		if _, err := checkQuery(c); err != nil {
			response.Result(c, nil, err)
			return
		}
		r, err := s.ListPolicies(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	policies.PUT("/:type", func(c *gin.Context) {
		if _, err := checkQuery(c); err != nil {
			response.Result(c, nil, err)
			return
		}
		body, err := bodyObject(c)
		if err != nil {
			response.Result(c, nil, err)
			return
		}
		r, err := s.UpdatePolicy(c.Request.Context(), actor.FromGin(c), c.Param("type"), body)
		response.Result(c, r, err)
	})
	g.GET("/mine", func(c *gin.Context) {
		q, err := checkQuery(c, "status", "limit", "cursor")
		if err != nil {
			response.Result(c, nil, err)
			return
		}
		r, err := s.ListMine(c.Request.Context(), actor.FromGin(c), q.Get("status"), q.Get("limit"), q.Get("cursor"))
		response.Result(c, r, err)
	})
	g.GET("/accounts", func(c *gin.Context) {
		q, err := checkQuery(c, "q", "limit", "cursor")
		if err != nil {
			response.Result(c, nil, err)
			return
		}
		r, err := s.Accounts(c.Request.Context(), actor.FromGin(c), q.Get("q"), q.Get("limit"), q.Get("cursor"))
		response.Result(c, r, err)
	})
	g.GET("/templates/:type", func(c *gin.Context) {
		if _, err := checkQuery(c); err != nil {
			response.Result(c, nil, err)
			return
		}
		r, err := s.Template(c.Request.Context(), actor.FromGin(c), c.Param("type"))
		response.Result(c, r, err)
	})
	g.GET("/inbox", func(c *gin.Context) {
		q, err := checkQuery(c, "limit", "cursor")
		if err != nil {
			response.Result(c, nil, err)
			return
		}
		r, err := s.ListInbox(c.Request.Context(), actor.FromGin(c), q.Get("limit"), q.Get("cursor"))
		response.Result(c, r, err)
	})
	g.POST("", func(c *gin.Context) {
		if _, err := checkQuery(c); err != nil {
			response.Result(c, nil, err)
			return
		}
		body, err := bodyObject(c)
		if err != nil {
			response.Result(c, nil, err)
			return
		}
		r, err := s.Create(c.Request.Context(), actor.FromGin(c), body)
		response.Result(c, r, err)
	})
	g.GET("/:id", func(c *gin.Context) {
		if _, err := checkQuery(c); err != nil {
			response.Result(c, nil, err)
			return
		}
		r, err := s.Get(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	g.POST("/:id/decision", func(c *gin.Context) {
		if _, err := checkQuery(c); err != nil {
			response.Result(c, nil, err)
			return
		}
		body, err := bodyObject(c)
		if err != nil {
			response.Result(c, nil, err)
			return
		}
		r, err := s.Decide(c.Request.Context(), actor.FromGin(c), c.Param("id"), body)
		response.Result(c, r, err)
	})
}
