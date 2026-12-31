package newsfeed

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/shared/actor"
)

type testSessions map[string]*actor.Actor

func (s testSessions) SessionActor(_ context.Context, tok string) (*actor.Actor, error) {
	return s[tok], nil
}

func TestPostsHTTPContract(t *testing.T) {
	e := setupDB(t)
	noPerm := &actor.Actor{UID: "00000000-0000-4000-8000-00000000ffff", U: "zz-noperm", R: "staff", CT: e.coA}
	sessions := testSessions{"a1": e.actA1, "b1": e.actB1, "np": noPerm}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.JSONBody(1 << 20))
	v1 := r.Group("/api/v1", middleware.Auth(sessions), middleware.Tenant())
	e.svc.RegisterRoutes(v1)
	do := func(method, path, tok, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	if w := do("GET", "/api/v1/newsfeed/posts", "", ""); w.Code != 401 || !strings.Contains(w.Body.String(), `"code":"NOAUTH"`) {
		t.Errorf("chưa đăng nhập: %d %s", w.Code, w.Body.String())
	}
	createBody := `{"kind":"post","body":"` + e.tag + ` http","audience":{"type":"company"},"mediaIds":[],"clientRequestId":"` + e.tag + `-http"}`
	w := do("POST", "/api/v1/newsfeed/posts", "a1", createBody)
	if w.Code != 200 || !strings.HasPrefix(w.Body.String(), `{"ok":true,"result":{"post":{`) {
		t.Fatalf("tạo bài: %d %s", w.Code, w.Body.String())
	}
	var env struct {
		OK     bool `json:"ok"`
		Result struct {
			Post struct {
				ID      string `json:"id"`
				Version int    `json:"version"`
			} `json:"post"`
		} `json:"result"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil || !env.OK || env.Result.Post.ID == "" || env.Result.Post.Version != 1 {
		t.Fatalf("thân tạo bài: %s", w.Body.String())
	}
	id := env.Result.Post.ID
	if w := do("GET", "/api/v1/newsfeed/posts/"+id, "b1", ""); w.Code != 404 {
		t.Errorf("B xem bài A phải 404: %d %s", w.Code, w.Body.String())
	}
	if w := do("POST", "/api/v1/newsfeed/posts", "np", createBody); w.Code != 403 || !strings.Contains(w.Body.String(), `"error":`) {
		t.Errorf("thiếu quyền phải 403: %d %s", w.Code, w.Body.String())
	}
	if w := do("POST", "/api/v1/newsfeed/posts", "a1", `{"body":"x","audience":{"type":"department","id":"d1"},"clientRequestId":"r"}`); w.Code != 400 {
		t.Errorf("audience phòng ban phải 400: %d %s", w.Code, w.Body.String())
	}
	diff := `{"kind":"post","body":"` + e.tag + ` khác","audience":{"type":"company"},"clientRequestId":"` + e.tag + `-http"}`
	if w := do("POST", "/api/v1/newsfeed/posts", "a1", diff); w.Code != 409 || !strings.Contains(w.Body.String(), `"code":"`+CodeIdem+`"`) {
		t.Errorf("cùng key khác nội dung phải 409: %d %s", w.Code, w.Body.String())
	}
	if w := do("PATCH", "/api/v1/newsfeed/posts/"+id, "a1", `{"version":99,"body":"sửa"}`); w.Code != 409 || !strings.Contains(w.Body.String(), `"code":"`+CodeStale+`"`) {
		t.Errorf("version cũ phải 409: %d %s", w.Code, w.Body.String())
	}
	if w := do("DELETE", "/api/v1/newsfeed/posts/"+id, "a1", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"ok":true`) {
		t.Errorf("xoá: %d %s", w.Code, w.Body.String())
	}
}
