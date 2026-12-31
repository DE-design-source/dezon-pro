package assistant

import (
	"io"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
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
			"{reply, engine, model, projectCode, tools, remaining, charts?, products?, proposals: [{id, nhom, thaoTac, tieuDe, doiTuong, thayDoi, nguyHiem, soDong, canhBao, hetHan, thucThi}], productForm?: {loai, nganh, rows, canhBao}}",
		Fields: []rpc.GoField{
			{Name: "messages", In: "body", Type: "array", Required: true,
				Desc: "[{role: user|ai|action, text}], tin cuối là câu hỏi (user, tối đa 2000 ký tự); action = kết quả ghi đề xuất người dùng đã xác nhận; giữ 20 tin cuối"},
			{Name: "projectCode", In: "body", Type: "string", Desc: "Mã dự án đang mở; trống / null = chưa chọn dự án"},
			{Name: "tab", In: "body", Type: "string", Desc: "Tab QS đang mở (khoá trong catalog.json), không bắt buộc; chọn bộ công cụ gửi Gemini"},
			{Name: "context", In: "body", Type: "object", Desc: "{projectCode}: dự án đang mở khi không gửi projectCode ở gốc body"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "assistantQsSpellcheck", Method: "POST", Path: "/assistant/qs/spellcheck", Perm: rpc.Login, Tag: tag,
		Summary: "Kiểm tra lỗi chính tả sản phẩm từ file Excel / CSV đọc trên RAM (không lưu file), Gemini trích xuất nguyên văn, Go so khớp 3 tầng với danh mục sản phẩm và trả thẻ đề xuất sửa (sp.sua)"})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "assistantQsProductImport", Method: "POST", Path: "/assistant/qs/product-import", Perm: rpc.Login, Tag: tag,
		Summary: "Đọc file Excel / CSV bất kỳ (multipart file, note, tab; không lưu file, không ghi database) thành bảng nhập sản phẩm mới: " +
			"{engine, model, remaining, productForm: {loai, fileName, nganh, rows: [{nguon, raw: {nhãn cột: giá trị}}], canhBao}}; cần quyền QS > Nhập dữ liệu > Thêm"})
}

// RegisterRoutes: REST /api/v1/assistant, khớp từng GoRoute ở trên.
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	g := v1.Group("/assistant")
	g.GET("/qs/status", middleware.RequireLogin(), func(c *gin.Context) {
		r, err := s.Status(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.POST("/qs/chat", middleware.RequireLogin(), middleware.CancelOnDisconnect(), func(c *gin.Context) {
		body, err := validator.Body(c)
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.Chat(c.Request.Context(), actor.FromGin(c), body)
		response.Result(c, r, err)
	})
	g.POST("/qs/spellcheck", middleware.RequireLogin(), middleware.CancelOnDisconnect(), func(c *gin.Context) {
		in, err := excelInput(c, "Thiếu file Excel cần kiểm tra")
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.SpellcheckExcel(c.Request.Context(), actor.FromGin(c), in)
		response.Result(c, r, err)
	})
	g.POST("/qs/product-import", middleware.RequireLogin(), middleware.CancelOnDisconnect(), func(c *gin.Context) {
		in, err := excelInput(c, "Thiếu file Excel cần nhập")
		if err != nil {
			response.Error(c, err)
			return
		}
		r, err := s.ImportExcel(c.Request.Context(), actor.FromGin(c), in)
		response.Result(c, r, err)
	})
}

// excelInput: đọc file Excel / CSV của form multipart (file, note, tab) lên RAM; thieu = câu báo khi không có file.
func excelInput(c *gin.Context, thieu string) (SpellcheckInput, error) {
	var in SpellcheckInput
	if err := c.Request.Context().Err(); err != nil {
		return in, err
	}
	fh, err := c.FormFile("file")
	if err != nil {
		return in, apperr.BadRequest(thieu)
	}
	if fh.Size > spellcheckMaxBytes {
		return in, apperr.E(413, "File quá lớn (tối đa 30MB)")
	}
	f, err := fh.Open()
	if err != nil {
		return in, apperr.BadRequest("Không mở được file tải lên")
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, spellcheckMaxBytes+1))
	if err != nil {
		return in, apperr.BadRequest("Không đọc được nội dung file")
	}
	if len(data) > spellcheckMaxBytes {
		return in, apperr.E(413, "File quá lớn (tối đa 30MB)")
	}
	return SpellcheckInput{FileName: fh.Filename, Data: data, Note: c.PostForm("note"), Tab: c.PostForm("tab")}, nil
}
