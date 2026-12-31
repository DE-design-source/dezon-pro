package integration

import (
	"context"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/config"
	"qspro-backend/internal/server"
)

// TestWorkbenchServerKillSwitch: server thật + PostgreSQL thử kiểm tắt toàn bộ Workbench,
// tắt theo nguồn, nguồn khác vẫn đọc và bật lại giữ nguyên dữ liệu đã ghi.
func TestWorkbenchServerKillSwitch(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/(qspro_gotest|qspro_workbench_test)(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest hoặc qspro_workbench_test")
	}
	tag := strings.ToLower(wbUUID(t)[:8])
	dir := t.TempDir()
	newServer := func(disabled bool, sources []string) *server.Server {
		cfg := &config.Config{DatabaseURL: url, StaticDir: dir, VendorDir: dir, AppVer: "wb-kill-" + tag,
			WorkbenchDisabled: disabled, WorkbenchDisabledSources: sources}
		srv := server.New(&server.Deps{Cfg: cfg})
		d := srv.Deps()
		t.Cleanup(d.DB.Close)
		return srv
	}
	srv := newServer(false, nil)
	d := srv.Deps()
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

	var ct, uid string
	if err := pool.QueryRow(ctx, `insert into companies(name, code) values ($1, $2) returning id::text`,
		"ZZ WB Kill "+tag, "zz-wb-kill-"+tag).Scan(&ct); err != nil {
		t.Fatal(err)
	}
	uname := "zz_wb_kill_" + tag
	if err := pool.QueryRow(ctx, `insert into users(username, password_hash, role, company_id, permissions)
		values ($1, 'wbpass', 'staff', $2::uuid, 'banlamviec') returning id::text`, uname, ct).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `delete from workbench_personal_tasks where company_id = $1::uuid`, ct)
		_, _ = pool.Exec(ctx, `delete from audit_logs where company_id = $1::uuid`, ct)
		_, _ = pool.Exec(ctx, `delete from user_sessions where user_id = $1::uuid`, uid)
		_, _ = pool.Exec(ctx, `delete from users where id = $1::uuid`, uid)
		_, _ = pool.Exec(ctx, `delete from companies where id = $1::uuid`, ct)
	})

	callTok := func(srv *server.Server, method, path, tok, body string) (int, string) {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if tok != "" {
			r.Header.Set("Authorization", "Bearer "+tok)
		}
		w := httptest.NewRecorder()
		srv.Engine().ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	login := func(srv *server.Server) string {
		st, raw := callTok(srv, "POST", "/api/v1/auth/login", "", `{"username":"`+uname+`","password":"wbpass"}`)
		if st != 200 || !strings.Contains(raw, `"token":"`) {
			t.Fatalf("đăng nhập thật: %d %s", st, raw)
		}
		i := strings.Index(raw, `"token":"`)
		rest := raw[i+len(`"token":"`):]
		return rest[:strings.Index(rest, `"`)]
	}
	tok := login(srv)
	call := func(srv *server.Server, method, path, body string) (int, string) {
		return callTok(srv, method, path, tok, body)
	}

	// Ghi todo khi Workbench bật để kiểm dữ liệu còn nguyên sau khi tắt/bật lại.
	st, raw := call(srv, "POST", "/api/v1/workbench/todos", `{"title":"Việc giữ nguyên"}`)
	if st != 200 || !strings.Contains(raw, `"ok":true`) {
		t.Fatalf("tạo todo trước khi tắt: %d %s", st, raw)
	}
	var todoID string
	if err := pool.QueryRow(ctx, `select id::text from workbench_personal_tasks where company_id = $1::uuid and user_id = $2::uuid`,
		ct, uid).Scan(&todoID); err != nil {
		t.Fatalf("todo chưa được ghi DB: %v", err)
	}

	// Tắt toàn bộ Workbench: mọi route sau phiên trả 403 FORBIDDEN, không đọc/ghi dữ liệu.
	off := newServer(true, nil)
	all := []struct{ method, path, body string }{
		{"GET", "/api/v1/workbench/overview", ""},
		{"GET", "/api/v1/workbench/todos?status=all", ""},
		{"POST", "/api/v1/workbench/todos", `{"title":"Không được tạo"}`},
		{"PATCH", "/api/v1/workbench/todos/" + todoID, `{"version":1,"title":"Không được sửa"}`},
		{"DELETE", "/api/v1/workbench/todos/" + todoID + "?version=1", ""},
		{"GET", "/api/v1/workbench/departments", ""},
		{"GET", "/api/v1/workbench/hr/requests", ""},
		{"POST", "/api/v1/workbench/hr/requests", `{"bad":1}`},
	}
	for _, c := range all {
		st, raw = call(off, c.method, c.path, c.body)
		if st != 403 || !strings.Contains(raw, `"code":"FORBIDDEN"`) || !strings.Contains(raw, `"error":"Bàn làm việc đang tạm tắt"`) {
			t.Errorf("tắt toàn bộ %s %s: %d %s", c.method, c.path, st, raw)
		}
	}
	// Thiếu phiên vẫn 401 trước khi xét công tắc.
	r := httptest.NewRequest("GET", "/api/v1/workbench/overview", nil)
	w := httptest.NewRecorder()
	off.Engine().ServeHTTP(w, r)
	if w.Code != 401 || !strings.Contains(w.Body.String(), `"code":"NOAUTH"`) {
		t.Fatalf("tắt toàn bộ nhưng thiếu phiên phải 401: %d %s", w.Code, w.Body.String())
	}
	var count int
	var title string
	if err := pool.QueryRow(ctx, `select count(*), max(title) from workbench_personal_tasks where company_id = $1::uuid and user_id = $2::uuid`,
		ct, uid).Scan(&count, &title); err != nil {
		t.Fatal(err)
	}
	if count != 1 || title != "Việc giữ nguyên" {
		t.Fatalf("tắt toàn bộ làm đổi dữ liệu: count=%d title=%q", count, title)
	}

	// Auth preferences vẫn là cài đặt tài khoản, không bị công tắc Workbench chặn.
	st, raw = call(off, "PUT", "/api/v1/auth/me/prefs/workbench", `{"value":{"version":1,"hidden":[],"order":[]}}`)
	if st != 200 || !strings.Contains(raw, `"ok":true`) {
		t.Fatalf("tắt Workbench chặn Auth prefs: %d %s", st, raw)
	}
	st, raw = call(off, "GET", "/api/v1/auth/me", "")
	if st != 200 || !strings.Contains(raw, `"workbench"`) {
		t.Fatalf("tắt Workbench làm mất Auth prefs: %d %s", st, raw)
	}

	// Tắt theo nguồn: notifications/sales/hrRequests forbidden, todos và nguồn khác vẫn đọc; route HR bị chặn.
	someOff := newServer(false, []string{"notifications", "sales", "hrRequests"})
	st, raw = call(someOff, "GET", "/api/v1/workbench/overview", "")
	if st != 200 || !strings.Contains(raw, `"todos":{"state":"ok","coverage":"complete"}`) ||
		!strings.Contains(raw, `"Việc giữ nguyên"`) ||
		!strings.Contains(raw, `"sales":{"state":"forbidden"}`) ||
		!strings.Contains(raw, `"hrRequests":{"state":"forbidden"}`) ||
		!strings.Contains(raw, `"notifications":{"state":"forbidden"}`) {
		t.Fatalf("overview tắt theo nguồn: %d %s", st, raw)
	}
	if strings.Contains(raw, `"/kinh-doanh"`) || strings.Contains(raw, `"source":"sales"`) || strings.Contains(raw, `"source":"notifications"`) {
		t.Fatalf("nguồn tắt lộ dữ liệu/đích: %s", raw)
	}
	st, raw = call(someOff, "GET", "/api/v1/workbench/hr/requests", "")
	if st != 403 || !strings.Contains(raw, `"code":"FORBIDDEN"`) || !strings.Contains(raw, `"Đơn HR đang tạm tắt tại Bàn làm việc"`) {
		t.Fatalf("route HR khi nguồn hrRequests tắt: %d %s", st, raw)
	}

	// Bật lại: đọc lại todo và nguồn notifications, route HR không còn bị công tắc chặn.
	st, raw = call(srv, "GET", "/api/v1/workbench/overview", "")
	if st != 200 || !strings.Contains(raw, `"todos":{"state":"ok","coverage":"complete"}`) ||
		!strings.Contains(raw, `"Việc giữ nguyên"`) ||
		!strings.Contains(raw, `"notifications":{"state":"ok","coverage":"complete"}`) {
		t.Fatalf("overview bật lại: %d %s", st, raw)
	}
	st, raw = call(srv, "GET", "/api/v1/workbench/hr/requests", "")
	if st == 403 && strings.Contains(raw, `"Đơn HR đang tạm tắt tại Bàn làm việc"`) {
		t.Fatalf("bật lại route HR vẫn bị công tắc chặn: %d %s", st, raw)
	}
}
