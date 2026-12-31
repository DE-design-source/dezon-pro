package integration

import (
	"context"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"qspro-backend/internal/config"
	"qspro-backend/internal/server"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// mktEnv: server thật trên database THỬ qspro_gotest với công ty A và B, tài khoản phòng Marketing theo khoá:
// a_head, a_head2 (Xem + Tạo), a_admin (quản trị), a_my, a_vu, a_ngoai (chỉ Xem), a_khac (không có tab Nhiệm vụ), a_khoa (Head đã khoá), b_head, b_admin.
type mktEnv struct {
	t        *testing.T
	pool     *pgxpool.Pool
	srv      *server.Server
	a, b     string
	id, name map[string]string
}

func newMktEnv(t *testing.T) *mktEnv {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	dir := t.TempDir()
	srv := server.New(&server.Deps{Cfg: &config.Config{DatabaseURL: url, StaticDir: dir, VendorDir: dir, AppVer: "it"}})
	d := srv.Deps()
	t.Cleanup(d.DB.Close)
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	e := &mktEnv{t: t, pool: pool, srv: srv, id: map[string]string{}, name: map[string]string{}}
	sfx := strconv.FormatInt(time.Now().UnixNano(), 36)
	company := func(key string) string {
		id := e.one(`insert into companies (name, code) values ($1, $2) returning id::text`, "ZZ_mkte "+key, "zz_mkte_"+key+"_"+sfx)
		t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `delete from companies where id = $1`, id) })
		addMktPages(t, pool, id)
		return id
	}
	e.a, e.b = company("a"), company("b")
	tokens := tokSessions{}
	const view, head = `{"marketing":{"tasks":["view"]}}`, `{"marketing":{"tasks":["view","create"]}}`
	for _, u := range []struct{ key, company, role, full, grants string }{
		{"a_head", e.a, "staff", "Lê ZZHead", head}, {"a_head2", e.a, "staff", "Đỗ ZZHeadhai", head}, {"a_admin", e.a, "admin", "Phan ZZQuản", ""},
		{"a_my", e.a, "staff", "Trần ZZMy", view}, {"a_vu", e.a, "staff", "Phạm ZZVũ", view}, {"a_ngoai", e.a, "staff", "Hồ ZZNgoài", view},
		{"a_khac", e.a, "staff", "Vũ ZZKhác", `{"marketing":{"ads":["view"]}}`}, {"a_khoa", e.a, "staff", "Võ ZZKhoá", head},
		{"b_head", e.b, "staff", "Bùi ZZHeadB", head}, {"b_admin", e.b, "admin", "Mai ZZQuảnB", ""},
	} {
		name := "zz_mkte_" + u.key + "_" + sfx
		id := e.one(`insert into users (username, full_name, password_hash, role, company_id, permissions, department, is_active) values ($1, $2, 'x', $3, $4, '', 'Marketing', $5) returning id::text`,
			name, u.full, u.role, u.company, u.key != "a_khoa")
		t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `delete from users where id = $1`, id) })
		if u.grants != "" {
			e.exec(`insert into access_grants (company_id, user_id, grants) values ($1, $2, $3::jsonb)`, u.company, id, u.grants)
		}
		e.id[u.key], e.name[id] = id, u.key
		tokens[u.key] = &actor.Actor{UID: id, U: name, R: u.role, CT: u.company}
	}
	d.Sessions.Set(tokens)
	return e
}

// addMktPages: page decox cho công ty thử (page theo từng công ty, công ty mới chưa có page nào).
func addMktPages(t *testing.T, pool *pgxpool.Pool, company string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `insert into marketing_pages (company_id, page_key, page_name, team_key, page_code) values ($1, 'decox', 'Decox', 'BRANDS', 'D.F')`, company); err != nil {
		t.Fatal(err)
	}
}

// one: 1 giá trị dạng chuỗi.
func (e *mktEnv) one(sql string, args ...any) (v string) {
	e.t.Helper()
	if err := e.pool.QueryRow(context.Background(), sql, args...).Scan(&v); err != nil {
		e.t.Fatal(err)
	}
	return v
}

func (e *mktEnv) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatal(err)
	}
}

// call: gọi /api/v1<path> bằng tài khoản tok ("" = chưa đăng nhập) -> mã HTTP, result, thân trả về.
func (e *mktEnv) call(method, path, tok, body string) (int, *omap.Map, string) {
	r := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if tok != "" {
		r.Header.Set("Authorization", "Bearer "+tok)
	}
	w := httptest.NewRecorder()
	e.srv.Engine().ServeHTTP(w, r)
	v, _ := omap.Decode(w.Body.Bytes())
	return w.Code, jsval.AsMap(jsval.AsMap(v).Val("result")), w.Body.String()
}

func (e *mktEnv) must(method, path, tok, body string) *omap.Map {
	e.t.Helper()
	code, r, raw := e.call(method, path, tok, body)
	if code != 200 {
		e.t.Fatalf("%s %s %s: %d %s", tok, method, path, code, raw)
	}
	return r
}

// refuse: từng tài khoản bị từ chối đúng mã, state (câu SQL trả 1 chuỗi) không đổi.
func (e *mktEnv) refuse(method, path, body, state string, want map[string]int) {
	e.t.Helper()
	before := e.one(state)
	for tok, code := range want {
		if got, _, raw := e.call(method, path, tok, body); got != code {
			e.t.Errorf("%q %s %s: %d %s, muốn %d", tok, method, path, got, raw, code)
		}
	}
	if after := e.one(state); after != before {
		e.t.Errorf("%s %s bị từ chối mà dữ liệu đổi: %s -> %s", method, path, before, after)
	}
}

// task: a_head giao việc cho các tài khoản -> đường dẫn /marketing/tasks/<mã>.
func (e *mktEnv) task(title string, doers ...string) string {
	e.t.Helper()
	ids := make([]string, len(doers))
	for i, k := range doers {
		ids[i] = `"` + e.id[k] + `"`
	}
	r := e.must("POST", "/marketing/tasks", "a_head", `{"title":"`+title+`","page":"decox","type":"post","assignees":[`+strings.Join(ids, ",")+`],"deadline":"2026-12-30"}`)
	return "/marketing/tasks/" + jsval.Str(r.Val("id"))
}
