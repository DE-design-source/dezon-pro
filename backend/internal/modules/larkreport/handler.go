package larkreport

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/response"
)

const tag = "Thông báo Lark"

// RegisterRPC: không có hàm /api/:fn, chỉ khai route chỉ bản Go (N26: kênh chỉ super; danh sách đầy đủ 1 mục cho mọi tài khoản).
func (s *Service) RegisterRPC(reg *rpc.Registry) {
	reg.RegisterGoRoute(rpc.GoRoute{Name: "larkReportItems", Method: "GET", Path: "/lark-reports/items", Perm: rpc.Login, Tag: tag,
		Summary: "Toàn bộ dòng (tối đa 2000, mới nhất trước) của 1 mục thẻ Lark trong khoảng thời gian, của công ty đang xem; cần quyền xem " +
			"tab tương ứng (dự án -> Dự án, sản phẩm / nhà cung ứng -> Danh sách sản phẩm, báo giá -> Xuất báo giá, sản phẩm ghi danh -> " +
			"Bóc tách) -> {key, label, from, to, cols: [4 tiêu đề], count, items: [{title, extra, who, at, link}]}",
		Fields: []rpc.GoField{
			{Name: "key", In: "query", Required: true, Desc: "Khoá nội dung: du_an_moi, du_an_cap_nhat, sp_moi, sp_cap_nhat, ncc_moi, bao_gia_tuan, sp_ghi_danh"},
			{Name: "from", In: "query", Type: "number", Required: true, Desc: "Đầu khoảng, giây Unix"},
			{Name: "to", In: "query", Type: "number", Required: true, Desc: "Cuối khoảng (không tính), giây Unix; tối đa 31 ngày sau from"},
		}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "larkReportChanges", Method: "GET", Path: "/lark-reports/changes", Perm: rpc.Login, Tag: tag,
		Summary: "Nội dung cập nhật của 1 dự án (cần quyền xem tab Dự án) hoặc 1 sản phẩm (tab Danh sách sản phẩm) của công ty đang xem " +
			"trong khoảng, mới nhất trước, tối đa 200 dòng; chi tiết của trường bị ẩn theo quyền -> detail rỗng + hidden: true " +
			"-> {kind: project|product, title, from, to, changes: [{at, who, what, detail, hidden?}]}",
		Fields: []rpc.GoField{
			{Name: "da", In: "query", Desc: "Mã dự án (chọn 1 trong da / spid)"},
			{Name: "spid", In: "query", Type: "number", Desc: "id sản phẩm (chọn 1 trong da / spid)"},
			{Name: "from", In: "query", Type: "number", Desc: "Đầu khoảng, giây Unix; trống = 7 ngày trước to"},
			{Name: "to", In: "query", Type: "number", Desc: "Cuối khoảng (không tính), giây Unix; trống = bây giờ; tối đa 31 ngày sau from"},
		}})
	idField := rpc.GoField{Name: "id", In: "path", Type: "number", Required: true, Desc: "id kênh"}
	chOut := "{id, companyId, name, webhookMasked, contents, schedule: [{dow, time}], active, lastSentAt, lastStatus, lastError, " +
		"nextRunAt, createdAt, updatedAt} (không bao giờ trả Webhook URL thật)"
	bodyFields := func(create bool) []rpc.GoField {
		hook := "Webhook bot Lark https://open.larksuite.com|open.feishu.cn/open-apis/bot/v2/hook/<mã>"
		if !create {
			hook += "; bỏ trống / \"\" = giữ nguyên"
		}
		return []rpc.GoField{
			{Name: "name", In: "body", Required: create, Desc: "Tên kênh (tối đa 80 ký tự)"},
			{Name: "webhookUrl", In: "body", Required: create, Desc: hook},
			{Name: "contents", In: "body", Type: "array", Required: create,
				Desc: "Ít nhất 1 khoá: du_an_moi, du_an_cap_nhat, sp_moi, sp_cap_nhat, ncc_moi, bao_gia_tuan, sp_ghi_danh"},
			{Name: "schedule", In: "body", Type: "array", Required: create,
				Desc: "Ít nhất 1 buổi [{dow: 1 (Thứ 2) .. 7 (Chủ nhật), time: \"HH:MM\"}], giờ Việt Nam, tối đa 14 buổi"},
			{Name: "active", In: "body", Type: "boolean", Desc: "Bật gửi theo lịch (mặc định true khi tạo)"},
		}
	}
	reg.RegisterGoRoute(rpc.GoRoute{Name: "larkChannels", Method: "GET", Path: "/lark-channels", Perm: rpc.Super, Tag: tag,
		Summary: "Kênh thông báo Lark theo lịch của 1 công ty -> {channels: [" + chOut + "]}",
		Fields:  []rpc.GoField{{Name: "companyId", In: "query", Required: true, Desc: "id công ty (uuid)"}}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "larkCreateChannel", Method: "POST", Path: "/lark-channels", Perm: rpc.Super, Tag: tag,
		Summary: "Thêm kênh Lark cho 1 công ty -> " + chOut,
		Fields: append([]rpc.GoField{{Name: "companyId", In: "body", Required: true, Desc: "id công ty (uuid)"}},
			bodyFields(true)...)})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "larkUpdateChannel", Method: "PATCH", Path: "/lark-channels/:id", Perm: rpc.Super, Tag: tag,
		Summary: "Sửa kênh Lark (chỉ khoá gửi lên) -> " + chOut, Fields: append([]rpc.GoField{idField}, bodyFields(false)...)})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "larkDeleteChannel", Method: "DELETE", Path: "/lark-channels/:id", Perm: rpc.Super, Tag: tag,
		Summary: "Xoá kênh Lark -> {ok: true}", Fields: []rpc.GoField{idField}})
	rangeFields := []rpc.GoField{
		{Name: "from", In: "body", Desc: "Khoảng tự chọn: thời điểm bắt đầu ISO 8601 (vd 2026-12-01T08:00:00+07:00); bỏ trống = từ lần gửi trước"},
		{Name: "to", In: "body", Desc: "Thời điểm kết thúc ISO 8601 (bỏ trống = bây giờ); from < to, tối đa 31 ngày, không sau hiện tại"},
	}
	reg.RegisterGoRoute(rpc.GoRoute{Name: "larkPreviewChannel", Method: "POST", Path: "/lark-channels/:id/preview", Perm: rpc.Super,
		Tag: tag, Summary: "Chạy thử: dựng thẻ của khoảng từ lần gửi trước (tối đa 7 ngày) tới bây giờ, hoặc khoảng tự chọn " +
			"{from, to}, KHÔNG gửi -> {from, to, counts: {khoá: số}, text, card}", Fields: append([]rpc.GoField{idField}, rangeFields...)})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "larkSendChannel", Method: "POST", Path: "/lark-channels/:id/send", Perm: rpc.Super,
		Tag: tag, Summary: "Gửi ngay 1 thẻ lên nhóm Lark (kể cả kênh đang tắt) -> {ok, sentAt, error}; gửi lỗi vẫn trả 200 với ok = false; " +
			"có khoảng tự chọn {from, to} thì không ghi lastSentAt / lastStatus của kênh",
		Fields: append([]rpc.GoField{idField}, rangeFields...)})
}

// RegisterRoutes: REST dưới /api/v1; kênh chỉ super, danh sách đầy đủ của 1 mục (nút "Xem tất cả" trên thẻ) và nội dung
// cập nhật của 1 dự án / sản phẩm (nút "Mở") mọi tài khoản.
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	v1.GET("/lark-reports/items", middleware.RequireLogin(), func(c *gin.Context) {
		r, err := s.Items(c.Request.Context(), actor.FromGin(c), c.Query("key"), c.Query("from"), c.Query("to"))
		response.Result(c, r, err)
	})
	v1.GET("/lark-reports/changes", middleware.RequireLogin(), func(c *gin.Context) {
		r, err := s.Changes(c.Request.Context(), actor.FromGin(c), c.Query("da"), c.Query("spid"), c.Query("from"), c.Query("to"))
		response.Result(c, r, err)
	})
	g := v1.Group("/lark-channels", middleware.RequireSuper())
	g.GET("", func(c *gin.Context) {
		r, err := s.List(c.Request.Context(), c.Query("companyId"))
		response.Result(c, r, err)
	})
	g.POST("", func(c *gin.Context) {
		r, err := s.Create(c.Request.Context(), actor.FromGin(c), middleware.BodyMap(c))
		response.Result(c, r, err)
	})
	g.PATCH("/:id", func(c *gin.Context) {
		r, err := s.Update(c.Request.Context(), pathID(c), middleware.BodyMap(c))
		response.Result(c, r, err)
	})
	g.DELETE("/:id", func(c *gin.Context) {
		r, err := s.Delete(c.Request.Context(), pathID(c))
		response.Result(c, r, err)
	})
	g.POST("/:id/preview", func(c *gin.Context) {
		r, err := s.Preview(c.Request.Context(), pathID(c), middleware.BodyMap(c))
		response.Result(c, r, err)
	})
	g.POST("/:id/send", func(c *gin.Context) {
		r, err := s.SendNow(c.Request.Context(), pathID(c), middleware.BodyMap(c))
		response.Result(c, r, err)
	})
}

// pathID: :id là số nguyên dương; sai -> 0 (service trả 400 "Mã kênh không hợp lệ").
func pathID(c *gin.Context) int64 {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0
	}
	return id
}
