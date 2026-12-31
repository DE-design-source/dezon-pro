package workbench

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/middleware"
	"qspro-backend/internal/shared/actor"
)

type mapResolver map[string]*actor.Actor

func (m mapResolver) SessionActor(_ context.Context, token string) (*actor.Actor, error) {
	return m[token], nil
}

func newTestRouter(svc *Service, users mapResolver) *gin.Engine {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	e.Use(middleware.DrainBody(), middleware.JSONBody(middleware.JSONBodyLimit))
	v1 := e.Group("/api/v1", middleware.Auth(users), middleware.Tenant())
	svc.RegisterRoutes(v1)
	return e
}

func call(e *gin.Engine, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)
	return w
}

func TestWorkbenchHTTPContract(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, nil, &fakeCompany{})
	users := mapResolver{
		"staff": {UID: "u-1", U: "nhanvien", R: "staff", CT: "ct-1"},
		"noct":  {UID: "u-1", U: "nhanvien", R: "staff"},
	}
	e := newTestRouter(svc, users)

	// Thiếu phiên.
	w := call(e, "GET", "/api/v1/workbench/overview", "", "")
	if w.Code != 401 || !strings.Contains(w.Body.String(), `"code":"NOAUTH"`) {
		t.Fatalf("thiếu phiên: %d %s", w.Code, w.Body.String())
	}

	// Thiếu tenant.
	w = call(e, "GET", "/api/v1/workbench/todos", "noct", "")
	if w.Code != 403 || !strings.Contains(w.Body.String(), `"code":"TENANT_REQUIRED"`) {
		t.Fatalf("thiếu tenant: %d %s", w.Code, w.Body.String())
	}

	// Overview mặc định.
	w = call(e, "GET", "/api/v1/workbench/overview", "staff", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"ok":true`) || !strings.Contains(w.Body.String(), `"today":"2026-12-29"`) {
		t.Fatalf("overview: %d %s", w.Code, w.Body.String())
	}
	for _, bad := range []string{"/api/v1/workbench/overview?from=2026-12-29", "/api/v1/workbench/overview?from=", "/api/v1/workbench/overview?x=1"} {
		w = call(e, "GET", bad, "staff", "")
		if w.Code != 400 || !strings.Contains(w.Body.String(), `"code":"INVALID_INPUT"`) {
			t.Errorf("%s: %d %s", bad, w.Code, w.Body.String())
		}
	}

	// Tạo việc: từ chối khoá lạ, chấp nhận object hợp lệ.
	w = call(e, "POST", "/api/v1/workbench/todos", "staff", `{"title":"A","companyId":"x"}`)
	if w.Code != 400 || !strings.Contains(w.Body.String(), `"code":"INVALID_INPUT"`) {
		t.Fatalf("khoá lạ: %d %s", w.Code, w.Body.String())
	}
	w = call(e, "POST", "/api/v1/workbench/todos", "staff", `[]`)
	if w.Code != 400 || !strings.Contains(w.Body.String(), `"code":"INVALID_INPUT"`) {
		t.Fatalf("thân mảng: %d %s", w.Code, w.Body.String())
	}
	w = call(e, "POST", "/api/v1/workbench/todos", "staff", `{"title":"  Việc A  "}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"result":{"id":"1","title":"Việc A"`) {
		t.Fatalf("tạo: %d %s", w.Code, w.Body.String())
	}

	// Danh sách + query lạ / limit sai.
	w = call(e, "GET", "/api/v1/workbench/todos?foo=1", "staff", "")
	if w.Code != 400 || !strings.Contains(w.Body.String(), `"code":"INVALID_INPUT"`) {
		t.Fatalf("query lạ: %d %s", w.Code, w.Body.String())
	}
	w = call(e, "GET", "/api/v1/workbench/todos?limit=0", "staff", "")
	if w.Code != 400 || !strings.Contains(w.Body.String(), `"code":"INVALID_INPUT"`) {
		t.Fatalf("limit 0: %d %s", w.Code, w.Body.String())
	}
	w = call(e, "GET", "/api/v1/workbench/todos", "staff", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"items":[{"id":"1"`) || !strings.Contains(w.Body.String(), `"nextCursor":null`) {
		t.Fatalf("danh sách: %d %s", w.Code, w.Body.String())
	}

	// Sửa / xung đột / 404.
	w = call(e, "PATCH", "/api/v1/workbench/todos/1", "staff", `{"version":2,"title":"B"}`)
	if w.Code != 409 || !strings.Contains(w.Body.String(), `"code":"VERSION_CONFLICT"`) {
		t.Fatalf("xung đột: %d %s", w.Code, w.Body.String())
	}
	w = call(e, "PATCH", "/api/v1/workbench/todos/99", "staff", `{"version":1,"title":"B"}`)
	if w.Code != 404 || !strings.Contains(w.Body.String(), `"code":"NOT_FOUND"`) {
		t.Fatalf("404: %d %s", w.Code, w.Body.String())
	}
	w = call(e, "PATCH", "/api/v1/workbench/todos/1", "staff", `{"version":1,"title":"B"}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"title":"B"`) || !strings.Contains(w.Body.String(), `"version":2`) {
		t.Fatalf("sửa: %d %s", w.Code, w.Body.String())
	}

	// Xoá: thiếu version / version sai / thành công.
	w = call(e, "DELETE", "/api/v1/workbench/todos/1", "staff", "")
	if w.Code != 400 || !strings.Contains(w.Body.String(), `"code":"INVALID_INPUT"`) {
		t.Fatalf("xoá thiếu version: %d %s", w.Code, w.Body.String())
	}
	w = call(e, "DELETE", "/api/v1/workbench/todos/1?version=1", "staff", "")
	if w.Code != 409 || !strings.Contains(w.Body.String(), `"code":"VERSION_CONFLICT"`) {
		t.Fatalf("xoá sai version: %d %s", w.Code, w.Body.String())
	}
	w = call(e, "DELETE", "/api/v1/workbench/todos/1?version=2", "staff", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `{"ok":true,"result":{"deleted":true}}`) {
		t.Fatalf("xoá: %d %s", w.Code, w.Body.String())
	}
}

func TestWorkbenchHTTPForbidden(t *testing.T) {
	acc := newFakeAccess()
	acc.allow = map[string]bool{"view": true}
	svc := newTestService(newFakeRepo(), acc, &fakeCompany{})
	users := mapResolver{"staff": {UID: "u-1", U: "nhanvien", R: "staff", CT: "ct-1"}}
	e := newTestRouter(svc, users)
	w := call(e, "POST", "/api/v1/workbench/todos", "staff", `{"title":"A"}`)
	if w.Code != 403 || !strings.Contains(w.Body.String(), `"code":"FORBIDDEN"`) {
		t.Fatalf("thiếu quyền create: %d %s", w.Code, w.Body.String())
	}
	w = call(e, "GET", "/api/v1/workbench/overview", "staff", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"todoCreate":false`) || !strings.Contains(w.Body.String(), `"workbenchPrefs":false`) {
		t.Fatalf("capability: %d %s", w.Code, w.Body.String())
	}
}
