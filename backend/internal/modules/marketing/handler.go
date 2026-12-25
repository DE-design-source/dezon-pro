package marketing

import (
	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/response"
	"qspro-backend/internal/shared/validator"
)

const tag = "Marketing"

// RegisterRPC: chỉ khai route REST "chỉ bản Go" (không có hàm /api/:fn). Quyền marketing/tasks kiểm trong service.
func (s *Service) RegisterRPC(reg *rpc.Registry) {
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktListTasks", Method: "GET", Path: "/marketing/tasks", Perm: rpc.Login, Tag: tag,
		Summary: "Mọi việc Marketing của công ty, deadline mới trước -> {tasks: [...], pages, types, canCreate}"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktCreateTask", Method: "POST", Path: "/marketing/tasks", Perm: rpc.Login, Tag: tag,
		Summary: "Lead giao việc mới cho thành viên phòng Marketing -> object việc",
		Fields: []rpc.GoField{
			{Name: "title", In: "body", Required: true, Desc: "Tên việc (tối đa 300 ký tự)"},
			{Name: "page", In: "body", Required: true, Desc: "Khoá page (pages của GET /marketing/tasks)"},
			{Name: "type", In: "body", Required: true, Desc: "Khoá loại việc: post / video / long"},
			{Name: "assignees", In: "body", Type: "array", Required: true, Desc: "1 đến 20 mã tài khoản (GET /marketing/members)"},
			{Name: "deadline", In: "body", Required: true, Desc: "Hạn gửi duyệt YYYY-MM-DD"},
			{Name: "contentBy", In: "body", Desc: "Mã tài khoản viết content; trống = không cần"},
			{Name: "publishDate", In: "body", Desc: "Ngày đăng dự kiến YYYY-MM-DD"},
			{Name: "publishTime", In: "body", Desc: "Giờ đăng HH:MM (phải có ngày đăng)"},
			{Name: "description", In: "body", Desc: "Mô tả / brief (tối đa 5000 ký tự)"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "mktMembers", Method: "GET", Path: "/marketing/members", Perm: rpc.Login, Tag: tag,
		Summary: "Tài khoản phòng Marketing đang hoạt động để giao việc (chỉ lead) -> {members: [{id, username, name}]}"})
}

// RegisterRoutes: REST /api/v1/marketing, khớp từng GoRoute ở trên.
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	g := v1.Group("/marketing", middleware.RequireLogin())
	g.GET("/tasks", func(c *gin.Context) {
		r, err := s.ListTasks(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.POST("/tasks", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.CreateTask(c.Request.Context(), actor.FromGin(c), b)
		response.Result(c, r, err)
	})
	g.GET("/members", func(c *gin.Context) {
		r, err := s.Members(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
}
