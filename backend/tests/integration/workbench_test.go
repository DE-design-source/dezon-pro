package integration

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/config"
	"qspro-backend/internal/server"
	"qspro-backend/internal/shared/actor"
)

type wbSessions map[string]*actor.Actor

func (m wbSessions) SessionActor(_ context.Context, tok string) (*actor.Actor, error) {
	return m[tok], nil
}

func wbUUID(t *testing.T) string {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// TestWorkbenchServerAuthN21: server thật (đã nối module) + PostgreSQL thử cho luồng Workbench:
// thiếu phiên 401, thiếu N21 403, có N21 legacy đọc/ghi todo, cách ly tài khoản, migration bắt buộc.
func TestWorkbenchServerAuthN21(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/(qspro_gotest|qspro_workbench_test)(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest hoặc qspro_workbench_test")
	}
	dir := t.TempDir()
	cfg := &config.Config{DatabaseURL: url, StaticDir: dir, VendorDir: dir, AppVer: "wb-it"}
	srv := server.New(&server.Deps{Cfg: cfg})
	d := srv.Deps()
	t.Cleanup(d.DB.Close)
	ctx := context.Background()
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err := pool.QueryRow(ctx, `select to_regclass('public.workbench_personal_tasks') is not null`).Scan(&ok); err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("database thử ở TEST_DATABASE_URL chưa migrate 0125_workbench_personal_tasks; hãy chạy: cd backend && go run ./cmd/migrate --url=\"$TEST_DATABASE_URL\"")
	}

	tag := strings.ToLower(wbUUID(t)[:8])
	var ct, uAllow, uOther, uDeny string
	if err := pool.QueryRow(ctx, `insert into companies(name, code) values ($1, $2) returning id::text`, "ZZ WB IT "+tag, "zz-wb-it-"+tag).Scan(&ct); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `insert into users(username, password_hash, role, company_id, permissions)
		values ($1, 'x', 'staff', $2::uuid, 'banlamviec') returning id::text`, "zz_wb_it_a_"+tag, ct).Scan(&uAllow); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `insert into users(username, password_hash, role, company_id, permissions)
		values ($1, 'x', 'staff', $2::uuid, 'banlamviec') returning id::text`, "zz_wb_it_o_"+tag, ct).Scan(&uOther); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `insert into users(username, password_hash, role, company_id, permissions)
		values ($1, 'x', 'staff', $2::uuid, '') returning id::text`, "zz_wb_it_d_"+tag, ct).Scan(&uDeny); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `delete from workbench_personal_tasks where company_id = $1::uuid`, ct)
		_, _ = pool.Exec(ctx, `delete from users where id in ($1::uuid,$2::uuid,$3::uuid)`, uAllow, uOther, uDeny)
		_, _ = pool.Exec(ctx, `delete from companies where id = $1::uuid`, ct)
	})

	d.Sessions.Set(wbSessions{
		"allow": {UID: uAllow, U: "zz_wb_it_a_" + tag, R: "staff", CT: ct},
		"other": {UID: uOther, U: "zz_wb_it_o_" + tag, R: "staff", CT: ct},
		"deny":  {UID: uDeny, U: "zz_wb_it_d_" + tag, R: "staff", CT: ct},
	})
	call := func(method, path, tok, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if tok != "" {
			r.Header.Set("Authorization", "Bearer "+tok)
		}
		w := httptest.NewRecorder()
		srv.Engine().ServeHTTP(w, r)
		return w
	}

	if w := call("GET", "/api/v1/workbench/overview", "", ""); w.Code != 401 || !strings.Contains(w.Body.String(), `"code":"NOAUTH"`) {
		t.Fatalf("thiếu phiên: %d %s", w.Code, w.Body.String())
	}
	if w := call("GET", "/api/v1/workbench/overview", "deny", ""); w.Code != 403 || !strings.Contains(w.Body.String(), `"code":"FORBIDDEN"`) {
		t.Fatalf("thiếu N21: %d %s", w.Code, w.Body.String())
	}
	if w := call("POST", "/api/v1/workbench/todos", "deny", `{"title":"A"}`); w.Code != 403 || !strings.Contains(w.Body.String(), `"code":"FORBIDDEN"`) {
		t.Fatalf("thiếu N21 tạo: %d %s", w.Code, w.Body.String())
	}
	w := call("POST", "/api/v1/workbench/todos", "allow", `{"title":"Việc server"}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"ok":true`) {
		t.Fatalf("tạo có quyền: %d %s", w.Code, w.Body.String())
	}
	w = call("GET", "/api/v1/workbench/overview", "allow", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"todos":{"state":"ok","coverage":"complete"}`) ||
		!strings.Contains(w.Body.String(), `"Việc server"`) || !strings.Contains(w.Body.String(), `"todoCreate":true`) ||
		!strings.Contains(w.Body.String(), `"workbenchPrefs":true`) ||
		!strings.Contains(w.Body.String(), `"notifications":{"state":"ok","coverage":"complete"}`) {
		t.Fatalf("overview có quyền: %d %s", w.Code, w.Body.String())
	}
	// Tài khoản khác cùng công ty có quyền Workbench nhưng không thấy việc cá nhân của người khác.
	w = call("GET", "/api/v1/workbench/todos?status=all", "other", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"items":[]`) || strings.Contains(w.Body.String(), `"Việc server"`) {
		t.Fatalf("cách ly chủ sở hữu: %d %s", w.Code, w.Body.String())
	}
}
