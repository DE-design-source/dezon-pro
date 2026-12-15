package middleware

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/response"
	"qspro-backend/internal/shared/tenant"
)

type modSession struct{ mod bool }

func (m modSession) SessionActor(context.Context, string) (*actor.Actor, error) {
	a := &actor.Actor{UID: "m1", U: "mod.dezonpro", R: "staff", CT: "cA"}
	if m.mod {
		a.Mod, a.Cts = true, []string{"cA", "cB"}
	}
	return a, nil
}

// Mod của Dezon Pro: x-view-company chọn công ty trong danh sách được giao; công ty khác -> 403, handler không chạy, không tự lùi về
// công ty đầu tiên. Nhân viên thường: header bị bỏ qua như trước.
func TestModViewCompany(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	for _, c := range []struct {
		name, path, header string
		mod                bool
		code               int
		want               string
	}{
		{"không có header: công ty đầu tiên", "/x", "", true, 200, "cA"},
		{"công ty được giao", "/x", "cB", true, 200, "cB"},
		{"công ty không được giao", "/x", "cC", true, 403, ""},
		{"hai công ty trong một header", "/x", "cA, cB", true, 403, ""},
		{"đăng xuất với công ty không còn được giao", "/auth/logout", "cC", true, 200, "cA"},
		{"nhân viên thường", "/x", "cB", false, 200, "cA"},
	} {
		e := gin.New()
		got := ""
		h := func(g *gin.Context) {
			got, _ = tenant.TenantID(g.Request.Context()).(string)
			response.OK(g, 1)
		}
		for _, p := range []string{"/x", "/auth/logout"} {
			e.GET(p, Auth(modSession{c.mod}), Tenant(), RequireLogin(), h)
		}
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", c.path, nil)
		r.Header.Set("Authorization", "Bearer abc.def")
		if c.header != "" {
			r.Header.Set("X-View-Company", c.header)
		}
		e.ServeHTTP(w, r)
		if w.Code != c.code || got != c.want {
			t.Errorf("%s: mã %d, công ty %q; muốn %d, %q (%s)", c.name, w.Code, got, c.code, c.want, w.Body.String())
		}
		if c.code == 403 && w.Body.String() != `{"error":"`+msgModCompany+`","code":"MOD_COMPANY"}` {
			t.Errorf("%s: thân %s", c.name, w.Body.String())
		}
	}
}
