package calendar

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/response"
	"qspro-backend/internal/shared/validator"
)

const tag = "Lịch"

var (
	idPath    = rpc.GoField{Name: "id", In: "path", Desc: "Mã sự kiện (số)"}
	fromQuery = rpc.GoField{Name: "from", In: "query", Required: true, Desc: "Ngày đầu YYYY-MM-DD"}
	toQuery   = rpc.GoField{Name: "to", In: "query", Required: true, Desc: "Ngày cuối YYYY-MM-DD (>= from, tối đa 62 ngày)"}
	eventBody = []rpc.GoField{
		{Name: "title", In: "body", Desc: "Tiêu đề (bắt buộc khi tạo, tối đa 300 ký tự)"},
		{Name: "description", In: "body", Desc: "Mô tả (tối đa 5000 ký tự)"},
		{Name: "date", In: "body", Desc: "Ngày YYYY-MM-DD (bắt buộc khi tạo; sự kiện lặp = ngày lần đầu)"},
		{Name: "start", In: "body", Desc: "Giờ bắt đầu HH:MM (bắt buộc khi allDay = false)"},
		{Name: "end", In: "body", Desc: "Giờ kết thúc HH:MM hoặc 24:00, sau giờ bắt đầu"},
		{Name: "allDay", In: "body", Type: "boolean", Desc: "Cả ngày (bỏ giờ)"},
		{Name: "color", In: "body", Desc: "Màu #RRGGBB; rỗng = màu của lịch"},
		{Name: "calendar", In: "body", Desc: "me / qs / finance / project / hr (mặc định me)"},
		{Name: "recur", In: "body", Desc: "none / daily / weekly / monthly (mặc định none)"},
		{Name: "meet", In: "body", Desc: "Họp video none / google / lark (mặc định none)"},
		{Name: "meetUrl", In: "body", Desc: "Link họp người dùng dán (http:// hoặc https://, tối đa 1000 ký tự); meet = none thì bỏ"},
		{Name: "room", In: "body", Desc: "Phòng họp (tối đa 200 ký tự)"},
		{Name: "guestPerm", In: "body", Desc: "invite / see_guests / view_only (mặc định invite)"},
		{Name: "guests", In: "body", Type: "array", Desc: "Khách mời [{userId} tài khoản cùng công ty | {name, email} khách bên ngoài]; khi sửa = thay toàn bộ"},
	}
)

// RegisterRPC: chỉ khai route REST "chỉ bản Go" (không có hàm /api/:fn). Quyền lich/main kiểm trong service.
func (s *Service) RegisterRPC(reg *rpc.Registry) {
	reg.RegisterGoRoute(rpc.GoRoute{Name: "calListEvents", Method: "GET", Path: "/calendar/events", Perm: rpc.Login, Tag: tag,
		Summary: "Sự kiện mình tạo hoặc được mời trong khoảng ngày (lặp lại trải ra từng lần) + lịch hẹn Kinh doanh -> {events: [...]}",
		Fields:  []rpc.GoField{fromQuery, toQuery}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "calCreateEvent", Method: "POST", Path: "/calendar/events", Perm: rpc.Login, Tag: tag,
		Summary: "Tạo sự kiện + khách mời -> object sự kiện", Fields: eventBody})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "calUpdateEvent", Method: "PATCH", Path: "/calendar/events/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Sửa sự kiện (chỉ người tạo, chỉ các khoá gửi lên) -> object sự kiện",
		Fields: append([]rpc.GoField{idPath}, append(eventBody,
			rpc.GoField{Name: "version", In: "body", Desc: "updatedAt đã đọc; lệch với bản đang lưu -> 409"})...)})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "calDeleteEvent", Method: "DELETE", Path: "/calendar/events/:id", Perm: rpc.Login, Tag: tag,
		Summary: "Xoá sự kiện (chỉ người tạo) -> {ok: true}", Fields: []rpc.GoField{idPath}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "calRespond", Method: "PUT", Path: "/calendar/events/:id/response", Perm: rpc.Login, Tag: tag,
		Summary: "Khách trả lời lời mời -> object sự kiện",
		Fields:  []rpc.GoField{idPath, {Name: "response", In: "body", Required: true, Desc: "yes / no / maybe / pending"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "calBusy", Method: "GET", Path: "/calendar/busy", Perm: rpc.Login, Tag: tag,
		Summary: "Khung giờ bận (không có tiêu đề) của tối đa 20 tài khoản cùng công ty -> {busy: [{userId, date, start, end, allDay}]}",
		Fields:  []rpc.GoField{fromQuery, toQuery, {Name: "users", In: "query", Desc: "Mã tài khoản, cách nhau dấu phẩy"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "calListTasks", Method: "GET", Path: "/calendar/tasks", Perm: rpc.Login, Tag: tag,
		Summary: "Việc mình tạo / được giao ở Kinh doanh và Dự án trong khoảng ngày + việc quá hạn chưa xong -> {tasks: [...]}",
		Fields:  []rpc.GoField{fromQuery, toQuery}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "calSetTaskDone", Method: "PUT", Path: "/calendar/tasks/:id/done", Perm: rpc.Login, Tag: tag,
		Summary: "Đánh dấu xong / chưa xong 1 việc (quyền sửa của module nguồn) -> {ok: true}",
		Fields: []rpc.GoField{{Name: "id", In: "path", Desc: "Mã việc dạng sales-<id> / delivery-<id>"},
			{Name: "done", In: "body", Type: "boolean", Required: true, Desc: "true = xong, false = chưa xong"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "calPeople", Method: "GET", Path: "/calendar/people", Perm: rpc.Login, Tag: tag,
		Summary: "Tài khoản đang hoạt động của công ty để mời / theo dõi lịch -> {people: [{id, name, email}]}"})
}

// RegisterRoutes: REST /api/v1/calendar, khớp từng GoRoute ở trên.
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	g := v1.Group("/calendar", middleware.RequireLogin())
	withID := func(body bool, fn func(ctx context.Context, a *actor.Actor, id float64, b *omap.Map) (*omap.Map, error)) gin.HandlerFunc {
		return func(c *gin.Context) {
			id, err := validator.ParamNum(c, "id")
			if err != nil {
				response.Error(c, err)
				return
			}
			var b *omap.Map
			if body {
				if b, err = validator.Body(c); err != nil {
					response.Error(c, err)
					return
				}
			}
			r, err := fn(c.Request.Context(), actor.FromGin(c), id, b)
			response.Result(c, r, err)
		}
	}
	g.GET("/events", func(c *gin.Context) {
		r, err := s.ListEvents(c.Request.Context(), actor.FromGin(c), c.Query("from"), c.Query("to"))
		response.Result(c, r, err)
	})
	g.POST("/events", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.CreateEvent(c.Request.Context(), actor.FromGin(c), b)
		response.Result(c, r, err)
	})
	g.PATCH("/events/:id", withID(true, s.UpdateEvent))
	g.DELETE("/events/:id", withID(false, func(ctx context.Context, a *actor.Actor, id float64, _ *omap.Map) (*omap.Map, error) {
		return s.DeleteEvent(ctx, a, id)
	}))
	g.PUT("/events/:id/response", withID(true, func(ctx context.Context, a *actor.Actor, id float64, b *omap.Map) (*omap.Map, error) {
		return s.Respond(ctx, a, id, jsval.Trim(jsval.Str(b.Val("response"))))
	}))
	g.GET("/busy", func(c *gin.Context) {
		var users []string
		if u := c.Query("users"); u != "" {
			users = strings.Split(u, ",")
		}
		r, err := s.Busy(c.Request.Context(), actor.FromGin(c), c.Query("from"), c.Query("to"), users)
		response.Result(c, r, err)
	})
	g.GET("/people", func(c *gin.Context) {
		r, err := s.People(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.GET("/tasks", func(c *gin.Context) {
		r, err := s.ListTasks(c.Request.Context(), actor.FromGin(c), c.Query("from"), c.Query("to"))
		response.Result(c, r, err)
	})
	g.PUT("/tasks/:id/done", func(c *gin.Context) {
		b, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		done, err := doneOf(b)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SetTaskDone(c.Request.Context(), actor.FromGin(c), c.Param("id"), done)
		response.Result(c, r, err)
	})
}
