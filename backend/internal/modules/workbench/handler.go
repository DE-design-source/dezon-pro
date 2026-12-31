package workbench

import (
	"net/url"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/response"
)

const tag = "Bàn làm việc"

// RegisterRPC: chỉ khai route REST chỉ bản Go, không có hàm /api/:fn.
func (s *Service) RegisterRPC(reg *rpc.Registry) {
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "workbenchHRRequests", Method: "GET", Path: "/workbench/hr/requests", Perm: rpc.Login, Tag: tag,
		Summary: "Đơn HR của hồ sơ gắn với tài khoản hiện hành trong công ty",
		Fields: []rpc.GoField{
			{Name: "limit", In: "query", Type: "integer", Desc: "1..100 (mặc định 25)"},
			{Name: "cursor", In: "query", Type: "string", Desc: "Con trỏ trang từ nextCursor"},
			{Name: "status", In: "query", Type: "string", Desc: "all | pending | approved | rejected | unknown (mặc định all)"},
		},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "workbenchHRRequestDetail", Method: "GET", Path: "/workbench/hr/requests/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Chi tiết một đơn HR của đúng hồ sơ gắn tài khoản hiện hành -> HRRequest item",
		Fields:  []rpc.GoField{{Name: "id", In: "path", Type: "string", Required: true, Desc: "ID đơn HR dạng chuỗi số nguyên dương"}},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "workbenchCreateHRRequest", Method: "POST", Path: "/workbench/hr/requests", Perm: rpc.Login, Tag: tag,
		Summary: "Tạo đơn HR cá nhân của hồ sơ gắn tài khoản hiện hành -> HRRequest. Cần HR attendance create; không nhận empId/người duyệt/title/createdAt",
		Fields: []rpc.GoField{
			{Name: "type", In: "body", Type: "string", Required: true, Desc: "leave | late | ot"},
			{Name: "idempotencyKey", In: "body", Type: "string", Required: true, Desc: "UUID v4 chống gửi trùng"},
			{Name: "from", In: "body", Type: "string", Required: true, Desc: "Ngày YYYY-MM-DD"},
			{Name: "to", In: "body", Type: "string", Desc: "leave: ngày cuối, mặc định from"},
			{Name: "leaveKind", In: "body", Type: "string", Desc: "leave: annual | sick | unpaid | other"},
			{Name: "days", In: "body", Type: "number", Desc: "leave: 0,5..366 theo bước 0,5"},
			{Name: "hours", In: "body", Type: "number", Desc: "ot: > 0 đến 24"},
			{Name: "reason", In: "body", Type: "string", Desc: "Tối đa 2000 ký tự"},
			{Name: "kind", In: "body", Type: "string", Desc: "late: late | early (tùy chọn)"},
			{Name: "time", In: "body", Type: "string", Desc: "late: giờ dự kiến HH:MM (tùy chọn)"},
			{Name: "start", In: "body", Type: "string", Desc: "ot: giờ bắt đầu HH:MM (tùy chọn)"},
			{Name: "end", In: "body", Type: "string", Desc: "ot: giờ kết thúc HH:MM (tùy chọn)"},
			{Name: "project", In: "body", Type: "string", Desc: "ot: dự án / công việc (tùy chọn)"},
		},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "workbenchDepartments", Method: "GET", Path: "/workbench/departments", Perm: rpc.Login, Tag: tag,
		Summary: "Phòng ban HR được phép chọn cho việc cá nhân -> {items:[{id,name}]}",
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "workbenchOverview", Method: "GET", Path: "/workbench/overview", Perm: rpc.Login, Tag: tag,
		Summary: "Tổng quan Bàn làm việc trong ngữ cảnh công ty hiện hành -> Overview theo 02-api.md",
		Fields: []rpc.GoField{
			{Name: "from", In: "query", Type: "string", Desc: "Ngày bắt đầu YYYY-MM-DD (cùng có hoặc cùng vắng với to)"},
			{Name: "to", In: "query", Type: "string", Desc: "Ngày kết thúc YYYY-MM-DD, tối đa 62 ngày"},
		},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "workbenchTodos", Method: "GET", Path: "/workbench/todos", Perm: rpc.Login, Tag: tag,
		Summary: "Danh sách việc cá nhân của tài khoản trong công ty hiện hành -> {items, nextCursor}",
		Fields: []rpc.GoField{
			{Name: "status", In: "query", Type: "string", Desc: "open | done | all (mặc định open)"},
			{Name: "limit", In: "query", Type: "integer", Desc: "1..100 (mặc định 25)"},
			{Name: "cursor", In: "query", Type: "string", Desc: "Con trỏ trang từ nextCursor"},
		},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "workbenchCreateTodo", Method: "POST", Path: "/workbench/todos", Perm: rpc.Login, Tag: tag,
		Summary: "Tạo việc cá nhân -> Todo. Cần banlamviec/main/create",
		Fields: []rpc.GoField{
			{Name: "title", In: "body", Type: "string", Required: true, Desc: "Tiêu đề đã trim, 1..300 ký tự"},
			{Name: "note", In: "body", Type: "string", Desc: "Ghi chú, tối đa 2000 ký tự"},
			{Name: "dueDate", In: "body", Type: "string", Desc: "Ngày hạn YYYY-MM-DD hoặc null"},
			{Name: "priority", In: "body", Type: "string", Desc: "high | med | low (mặc định med)"},
			{Name: "departmentId", In: "body", Type: "string", Desc: "ID phòng ban HR (chuỗi) hoặc null"},
		},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "workbenchUpdateTodo", Method: "PATCH", Path: "/workbench/todos/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Sửa việc cá nhân theo version (CAS) -> Todo. Cần banlamviec/main/edit",
		Fields: []rpc.GoField{
			{Name: "id", In: "path", Type: "string", Required: true, Desc: "ID việc (số nguyên dương)"},
			{Name: "version", In: "body", Type: "integer", Required: true, Desc: "Phiên bản hiện tại"},
			{Name: "title", In: "body", Type: "string", Desc: "Tiêu đề mới"},
			{Name: "note", In: "body", Type: "string", Desc: "Ghi chú mới"},
			{Name: "dueDate", In: "body", Type: "string", Desc: "Ngày hạn mới hoặc null để bỏ hạn"},
			{Name: "priority", In: "body", Type: "string", Desc: "high | med | low"},
			{Name: "done", In: "body", Type: "boolean", Desc: "Trạng thái đích"},
			{Name: "departmentId", In: "body", Type: "string", Desc: "ID phòng ban HR mới, null để bỏ liên kết"},
		},
	})
	reg.RegisterGoRoute(rpc.GoRoute{
		Name: "workbenchDeleteTodo", Method: "DELETE", Path: "/workbench/todos/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Xoá việc cá nhân theo version -> {deleted:true}. Cần banlamviec/main/delete",
		Fields: []rpc.GoField{
			{Name: "id", In: "path", Type: "string", Required: true, Desc: "ID việc (số nguyên dương)"},
			{Name: "version", In: "query", Type: "integer", Required: true, Desc: "Phiên bản hiện tại"},
		},
	})
}

func checkQuery(c *gin.Context, allowed ...string) (url.Values, error) {
	q := c.Request.URL.Query()
	ok := map[string]bool{}
	for _, k := range allowed {
		ok[k] = true
	}
	for k, vals := range q {
		if !ok[k] {
			return nil, invalidInput("Tham số không hợp lệ: " + k)
		}
		if len(vals) != 1 {
			return nil, invalidInput("Tham số bị lặp: " + k)
		}
	}
	return q, nil
}

func bodyObject(c *gin.Context) (*omap.Map, error) {
	if m, ok := middleware.Body(c).(*omap.Map); ok && m != nil {
		return m, nil
	}
	return nil, invalidInput("Thân yêu cầu phải là object")
}

// RegisterRoutes: REST dưới /api/v1/workbench (đăng nhập qua middleware; N21/tenant kiểm trong service).
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	g := v1.Group("/workbench", middleware.RequireLogin())
	if s.disabled {
		g.Use(func(c *gin.Context) {
			response.Fail(c, 403, errWorkbenchDisabled().Error(), "FORBIDDEN")
		})
	}
	g.GET("/hr/requests", func(c *gin.Context) {
		if s.sourceDisabled(hrCursorKind) {
			response.Result(c, nil, errSourceDisabled("Đơn HR"))
			return
		}
		q, err := checkQuery(c, "limit", "cursor", "status")
		if err != nil {
			response.Result(c, nil, err)
			return
		}
		statusRaw := "all"
		if vals, ok := q["status"]; ok {
			statusRaw = vals[0]
		}
		result, err := s.ListHRRequestsFiltered(c.Request.Context(), actor.FromGin(c), statusRaw, q.Get("limit"), q.Get("cursor"))
		response.Result(c, result, err)
	})
	g.GET("/hr/requests/:id", func(c *gin.Context) {
		if s.sourceDisabled(hrCursorKind) {
			response.Result(c, nil, errSourceDisabled("Đơn HR"))
			return
		}
		if _, err := checkQuery(c); err != nil {
			response.Result(c, nil, err)
			return
		}
		r, err := s.GetHRRequest(c.Request.Context(), actor.FromGin(c), c.Param("id"))
		response.Result(c, r, err)
	})
	g.POST("/hr/requests", func(c *gin.Context) {
		if s.sourceDisabled(hrCursorKind) {
			response.Result(c, nil, errSourceDisabled("Đơn HR"))
			return
		}
		body, err := bodyObject(c)
		if err != nil {
			response.Result(c, nil, err)
			return
		}
		r, err := s.CreateHRRequest(c.Request.Context(), actor.FromGin(c), body)
		response.Result(c, r, err)
	})
	g.GET("/departments", func(c *gin.Context) {
		if _, err := checkQuery(c); err != nil {
			response.Result(c, nil, err)
			return
		}
		r, err := s.ListDepartments(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.GET("/overview", func(c *gin.Context) {
		q, err := checkQuery(c, "from", "to")
		if err != nil {
			response.Result(c, nil, err)
			return
		}
		if vals, ok := q["from"]; ok && vals[0] == "" {
			response.Result(c, nil, invalidInput("from phải là ngày hợp lệ YYYY-MM-DD"))
			return
		}
		if vals, ok := q["to"]; ok && vals[0] == "" {
			response.Result(c, nil, invalidInput("to phải là ngày hợp lệ YYYY-MM-DD"))
			return
		}
		r, err := s.Overview(c.Request.Context(), actor.FromGin(c), q.Get("from"), q.Get("to"))
		response.Result(c, r, err)
	})
	g.GET("/todos", func(c *gin.Context) {
		q, err := checkQuery(c, "status", "limit", "cursor")
		if err != nil {
			response.Result(c, nil, err)
			return
		}
		r, err := s.ListTodos(c.Request.Context(), actor.FromGin(c), q.Get("status"), q.Get("limit"), q.Get("cursor"))
		response.Result(c, r, err)
	})
	g.POST("/todos", func(c *gin.Context) {
		body, err := bodyObject(c)
		if err != nil {
			response.Result(c, nil, err)
			return
		}
		r, err := s.CreateTodo(c.Request.Context(), actor.FromGin(c), body)
		response.Result(c, r, err)
	})
	g.PATCH("/todos/:id", func(c *gin.Context) {
		body, err := bodyObject(c)
		if err != nil {
			response.Result(c, nil, err)
			return
		}
		r, err := s.UpdateTodo(c.Request.Context(), actor.FromGin(c), c.Param("id"), body)
		response.Result(c, r, err)
	})
	g.DELETE("/todos/:id", func(c *gin.Context) {
		q, err := checkQuery(c, "version")
		if err != nil {
			response.Result(c, nil, err)
			return
		}
		r, err := s.DeleteTodo(c.Request.Context(), actor.FromGin(c), c.Param("id"), q.Get("version"))
		response.Result(c, r, err)
	})
}
