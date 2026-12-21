package assistant

import (
	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/response"
	"qspro-backend/internal/shared/validator"
)

const tag = "Trợ lý Dezbot"

// RegisterRPC: chỉ khai route REST "chỉ bản Go" (không có hàm /api/:fn).
func (s *Service) RegisterRPC(reg *rpc.Registry) {
	reg.RegisterGoRoute(rpc.GoRoute{Name: "assistantQsStatus", Method: "GET", Path: "/assistant/qs/status", Perm: rpc.Login, Tag: tag,
		Summary: "Trạng thái Dezbot của QS (không đọc database, không gọi Gemini): {aiEnabled, model, maxMessages, maxText, dailyLimit, remaining}"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "assistantQsChat", Method: "POST", Path: "/assistant/qs/chat", Perm: rpc.Login, Tag: tag,
		Summary: "Hỏi Dezbot (Gemini, CHỈ ĐỌC dữ liệu QS người hỏi được xem, ghi chỉ qua thẻ đề xuất giao diện xác nhận; không lưu hội thoại): " +
			"{reply, engine, model, projectCode, tools, remaining, products?, proposals: [{id, nhom, thaoTac, tieuDe, doiTuong, thayDoi, nguyHiem, soDong, canhBao, hetHan, thucThi}]}",
		Fields: []rpc.GoField{
			{Name: "messages", In: "body", Type: "array", Required: true,
				Desc: "[{role: user|ai|action, text}], tin cuối là câu hỏi (user, tối đa 2000 ký tự); action = kết quả ghi đề xuất người dùng đã xác nhận; giữ 20 tin cuối"},
			{Name: "projectCode", In: "body", Type: "string", Desc: "Mã dự án đang mở; trống / null = chưa chọn dự án"},
			{Name: "tab", In: "body", Type: "string", Desc: "Tab QS đang mở (khoá trong catalog.json), không bắt buộc; chọn bộ công cụ gửi Gemini"},
			{Name: "context", In: "body", Type: "object", Desc: "{projectCode}: dự án đang mở khi không gửi projectCode ở gốc body"},
		}})
}

// RegisterRoutes: REST /api/v1/assistant, khớp từng GoRoute ở trên.
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	g := v1.Group("/assistant")
	g.GET("/qs/status", middleware.RequireLogin(), func(c *gin.Context) {
		r, err := s.Status(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.POST("/qs/chat", middleware.RequireLogin(), func(c *gin.Context) {
		body, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.Chat(c.Request.Context(), actor.FromGin(c), body)
		response.Result(c, r, err)
	})
}
