package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/response"
)

// RequireSuperOrMod: super, Mod cho qua; người khác chặn y như RequireSuper.
func TestRequireSuperOrMod(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, c := range []struct {
		a    *actor.Actor
		code int
		body string
	}{
		{nil, 401, `{"error":"Chưa đăng nhập","code":"NOAUTH"}`},
		{&actor.Actor{R: "staff"}, 403, `{"error":"Chỉ quản trị hệ thống"}`},
		{&actor.Actor{R: "subadmin"}, 403, `{"error":"Chỉ quản trị hệ thống"}`},
		{&actor.Actor{R: "admin"}, 403, `{"error":"Chỉ quản trị hệ thống"}`},
		{&actor.Actor{R: "staff", Cts: []string{"C1"}}, 403, `{"error":"Chỉ quản trị hệ thống"}`},
		{&actor.Actor{R: "super"}, 200, `{"ok":true,"result":null}`},
		{&actor.Actor{R: "super", Dev: true}, 200, `{"ok":true,"result":null}`},
		{&actor.Actor{R: "staff", Mod: true, Cts: []string{"C1"}}, 200, `{"ok":true,"result":null}`},
	} {
		e := gin.New()
		e.GET("/x", func(g *gin.Context) { actor.Set(g, c.a) }, RequireSuperOrMod(), func(g *gin.Context) { response.OK(g, nil) })
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest("GET", "/x", nil))
		if w.Code != c.code || w.Body.String() != c.body {
			t.Errorf("%+v: %d %s", c.a, w.Code, w.Body.String())
		}
	}
}
