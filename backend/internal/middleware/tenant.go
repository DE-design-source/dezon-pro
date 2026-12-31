package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// ViewCompany: header x-view-company (Node nối các header trùng tên bằng ", ").
func ViewCompany(r *http.Request) string {
	return strings.Join(r.Header.Values("X-View-Company"), ", ")
}

// clientKey: context gốc của kết nối (huỷ khi client ngắt), RequestContext cất lại cho CancelOnDisconnect.
type clientKey struct{}

// RequestContext dựng context cho tầng service, đúng như dispatcher của Node:
//   - ngữ cảnh CÔNG TY: mọi truy vấn bên dưới tự lọc theo công ty của người đăng nhập;
//     từ migration 0086 mọi tài khoản (kể cả super) thuộc một công ty: super mặc định làm việc trên công ty của mình,
//     công ty khác thì "xem như" qua header x-view-company (viewAs thắng congTyId, tenant.TenantID);
//   - chưa đăng nhập -> không có ngữ cảnh (không lọc);
//   - KHÔNG huỷ theo kết nối của client: Node vẫn chạy hết handler khi client ngắt giữa chừng;
//   - bộ đệm theo request (reqcache): quyền thực của phân quyền 3 cấp chỉ tính 1 lần mỗi request.
func RequestContext(r *http.Request, a *actor.Actor) context.Context {
	ctx := reqcache.With(context.WithValue(context.WithoutCancel(r.Context()), clientKey{}, r.Context()))
	if a == nil {
		return ctx
	}
	var viewAs any
	if a.R == "super" {
		if v := ViewCompany(r); v != "" {
			viewAs = v
		}
	}
	ctx = tenant.With(ctx, tenant.Ctx{UID: a.UID, Role: a.R, CongTyID: jsval.Or(a.CT, nil), ViewAs: viewAs})
	return actor.With(ctx, a)
}

// Tenant gắn RequestContext vào c.Request (dùng sau Auth) để handler REST gọi service bằng c.Request.Context().
func Tenant() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request = c.Request.WithContext(RequestContext(c.Request, actor.FromGin(c)))
	}
}

// CancelOnDisconnect: huỷ context của handler khi client ngắt kết nối (vd bấm Dừng). Chỉ gắn cho route chạy lâu và KHÔNG ghi
// dữ liệu; route khác giữ nếp chạy hết của RequestContext.
func CancelOnDisconnect() gin.HandlerFunc {
	return func(c *gin.Context) {
		client, ok := c.Request.Context().Value(clientKey{}).(context.Context)
		if !ok {
			return
		}
		ctx, cancel := context.WithCancel(c.Request.Context())
		defer cancel()
		defer context.AfterFunc(client, cancel)()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
