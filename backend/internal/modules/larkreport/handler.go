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

// RegisterRPC: không có hàm /api/:fn, chỉ khai route chỉ bản Go (N26, chỉ super).
func (s *Service) RegisterRPC(reg *rpc.Registry) {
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
				Desc: "Ít nhất 1 khoá: du_an_moi, du_an_cap_nhat, sp_moi, sp_cap_nhat, ncc_moi, bao_gia_tuan"},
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
	reg.RegisterGoRoute(rpc.GoRoute{Name: "larkPreviewChannel", Method: "POST", Path: "/lark-channels/:id/preview", Perm: rpc.Super,
		Tag: tag, Summary: "Chạy thử: dựng thẻ của khoảng từ lần gửi trước (tối đa 7 ngày) tới bây giờ, KHÔNG gửi -> " +
			"{from, to, counts: {khoá: số}, text, card}", Fields: []rpc.GoField{idField}})
	reg.RegisterGoRoute(rpc.GoRoute{Name: "larkSendChannel", Method: "POST", Path: "/lark-channels/:id/send", Perm: rpc.Super,
		Tag: tag, Summary: "Gửi ngay 1 thẻ lên nhóm Lark (kể cả kênh đang tắt) -> {ok, sentAt, error}; gửi lỗi vẫn trả 200 với ok = false",
		Fields: []rpc.GoField{idField}})
}

// RegisterRoutes: REST dưới /api/v1, mọi route chỉ super.
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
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
		r, err := s.Preview(c.Request.Context(), pathID(c))
		response.Result(c, r, err)
	})
	g.POST("/:id/send", func(c *gin.Context) {
		r, err := s.SendNow(c.Request.Context(), pathID(c))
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
