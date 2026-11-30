package floorplan

import (
	"context"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/response"
	"qspro-backend/internal/shared/validator"
)

// RegisterRPC: chỉ khai route REST "chỉ bản Go" (không có hàm /api/:fn). Quyền chi tiết kiểm trong service.
func (s *Service) RegisterRPC(reg *rpc.Registry) {
	idPath := rpc.GoField{Name: "id", In: "path", Desc: "Mã (số)"}
	add := func(name, method, path, sum string, f ...rpc.GoField) {
		reg.RegisterGoRoute(rpc.GoRoute{Name: name, Method: method, Path: "/floorplan" + path, Perm: rpc.Login, Tag: "Mặt bằng", Summary: sum, Fields: f})
	}
	label := []rpc.GoField{{Name: "name", In: "body", Desc: "Tên mẫu (bắt buộc khi tạo)"}, {Name: "w", In: "body", Type: "number", Desc: "Rộng (m); 0 = bỏ nhãn"},
		{Name: "d", In: "body", Type: "number", Desc: "Sâu (m); 0 = bỏ nhãn"}, {Name: "f", In: "body", Type: "number", Desc: "Số tầng; 0 = bỏ nhãn"},
		{Name: "b", In: "body", Type: "number", Desc: "Số phòng ngủ; 0 = bỏ nhãn"}, {Name: "dir", In: "body", Desc: "Hướng (Bắc, Đông Bắc, ...); rỗng = bỏ"}}
	add("mbLoad", "GET", "", "Thư viện nội thất (không kèm món) + mặt bằng mẫu của công ty: {libraries, samples, canEdit}")
	add("mbGetLibrary", "GET", "/libraries/:id", "Một thư viện kèm items", idPath)
	add("mbCreateLibrary", "POST", "/libraries", "Lưu thư viện vừa nhập (admin / subadmin)",
		rpc.GoField{Name: "name", In: "body", Required: true, Desc: "Tên thư viện"}, rpc.GoField{Name: "source", In: "body", Desc: "Nguồn / quyền sử dụng"},
		rpc.GoField{Name: "items", In: "body", Type: "array", Required: true, Desc: "[{id, name, kind, group, L, D, H (m), sym (data URI)}], tối đa 2000 món"})
	add("mbUpdateLibrary", "PATCH", "/libraries/:id", "Bật / tắt, đổi tên, đổi nguồn (admin / subadmin)", idPath,
		rpc.GoField{Name: "name", In: "body", Desc: "Tên thư viện"}, rpc.GoField{Name: "source", In: "body", Desc: "Nguồn / quyền sử dụng"},
		rpc.GoField{Name: "enabled", In: "body", Type: "boolean", Desc: "Đang dùng"})
	add("mbDeleteLibrary", "DELETE", "/libraries/:id", "Xoá thư viện (admin / subadmin)", idPath)
	add("mbCreateSample", "POST", "/samples", "Thêm mặt bằng mẫu (admin / subadmin)",
		append(append([]rpc.GoField{}, label...), rpc.GoField{Name: "image", In: "body", Desc: "data:image/png|jpeg|webp;base64,... (tối đa 5 MB)"})...)
	add("mbUpdateSample", "PATCH", "/samples/:id", "Sửa nhãn mặt bằng mẫu (admin / subadmin)", append([]rpc.GoField{idPath}, label...)...)
	add("mbDeleteSample", "DELETE", "/samples/:id", "Xoá mặt bằng mẫu và ảnh (admin / subadmin)", idPath)
}

// paramID: mã dòng là số nguyên dương (bigint); số lẻ / NaN -> 400 thay vì lỗi database.
func paramID(c *gin.Context) (float64, error) {
	id, err := validator.ParamNum(c, "id")
	if err == nil && (!between(id, 1, 1<<53) || id != float64(int64(id))) {
		err = apperr.BadRequest("Tham số id phải là số")
	}
	return id, err
}

type (
	idFn   func(ctx context.Context, a *actor.Actor, id float64) (any, error)
	bodyFn func(ctx context.Context, a *actor.Actor, body *omap.Map) (any, error)
	bothFn func(ctx context.Context, a *actor.Actor, id float64, body *omap.Map) (any, error)
)

// RegisterRoutes: REST /api/v1/floorplan, khớp từng GoRoute ở trên.
func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
	g := v1.Group("/floorplan", middleware.RequireLogin())
	withID := func(fn idFn) gin.HandlerFunc {
		return func(c *gin.Context) {
			id, err := paramID(c)
			if err != nil {
				response.Error(c, err)
				return
			}
			r, err := fn(c.Request.Context(), actor.FromGin(c), id)
			response.Result(c, r, err)
		}
	}
	withBody := func(fn bodyFn) gin.HandlerFunc {
		return func(c *gin.Context) {
			body, err := validator.Body(c)
			if err != nil {
				response.Error(c, err)
				return
			}
			r, err := fn(c.Request.Context(), actor.FromGin(c), body)
			response.Result(c, r, err)
		}
	}
	withBoth := func(fn bothFn) gin.HandlerFunc {
		return func(c *gin.Context) {
			id, err := paramID(c)
			if err != nil {
				response.Error(c, err)
				return
			}
			withBody(func(ctx context.Context, a *actor.Actor, body *omap.Map) (any, error) { return fn(ctx, a, id, body) })(c)
		}
	}
	g.GET("", func(c *gin.Context) {
		r, err := s.Load(c.Request.Context(), actor.FromGin(c))
		response.Result(c, r, err)
	})
	g.GET("/libraries/:id", withID(s.GetLibrary))
	g.POST("/libraries", withBody(s.CreateLibrary))
	g.PATCH("/libraries/:id", withBoth(s.UpdateLibrary))
	g.DELETE("/libraries/:id", withID(s.DeleteLibrary))
	g.POST("/samples", withBody(s.CreateSample))
	g.PATCH("/samples/:id", withBoth(s.UpdateSample))
	g.DELETE("/samples/:id", withID(s.DeleteSample))
}
