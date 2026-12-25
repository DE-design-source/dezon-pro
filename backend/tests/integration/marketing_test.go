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

	"qspro-backend/internal/config"
	"qspro-backend/internal/server"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Lead Marketing giao việc, trên database THỬ qspro_gotest (đã migrate 0110), qua HTTP với quyền thật: lead (tick Tạo) tạo việc thì
// người được giao thấy; nhân viên chỉ có Xem, quyền kiểu cũ, chưa đăng nhập bị từ chối và không ghi dòng nào; công ty B không thấy
// việc của A và không giao được cho người của A; xoá tài khoản thì việc giữ tên cũ.
func TestMarketingGiaoViec_DB(t *testing.T) {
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
	bg := context.Background()
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	sfx := strconv.FormatInt(time.Now().UnixNano(), 36)

	newCompany := func(key string) string {
		var id string
		if err := pool.QueryRow(bg, `insert into companies (name, code) values ($1, $2) returning id::text`, "ZZ_mkt "+key, "zz_mkt_"+key+"_"+sfx).Scan(&id); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = pool.Exec(bg, `delete from companies where id = $1`, id) })
		return id
	}
	tokens := tokSessions{}
	newUser := func(company, key, role, perms, grants string) *actor.Actor {
		var id string
		name := "zz_mkt_" + key + "_" + sfx
		if err := pool.QueryRow(bg, `insert into users (username, full_name, password_hash, role, company_id, permissions, department) values ($1, $2, 'x', $3, $4, $5, 'Phòng Marketing') returning id::text`,
			name, "ZZ "+key, role, company, perms).Scan(&id); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = pool.Exec(bg, `delete from users where id = $1`, id) })
		if grants != "" {
			if _, err := pool.Exec(bg, `insert into access_grants (company_id, user_id, grants) values ($1, $2, $3::jsonb)`, company, id, grants); err != nil {
				t.Fatal(err)
			}
		}
		a := &actor.Actor{UID: id, U: name, R: role, CT: company}
		tokens[key] = a
		return a
	}
	ctA, ctB := newCompany("a"), newCompany("b")
	newUser(ctA, "a_lead", "staff", "", `{"marketing":{"tasks":["view","create"]}}`)
	my := newUser(ctA, "a_my", "staff", "", `{"marketing":{"tasks":["view"]}}`)
	newUser(ctA, "a_cu", "staff", "marketing", "")
	newUser(ctB, "b_admin", "admin", "", "")
	d.Sessions.Set(tokens)

	call := func(method, path, tok, body string) (int, *omap.Map, string) {
		r := httptest.NewRequest(method, "/api/v1/marketing"+path, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if tok != "" {
			r.Header.Set("Authorization", "Bearer "+tok)
		}
		w := httptest.NewRecorder()
		srv.Engine().ServeHTTP(w, r)
		v, _ := omap.Decode(w.Body.Bytes())
		return w.Code, jsval.AsMap(jsval.AsMap(v).Val("result")), w.Body.String()
	}
	list := func(tok string) []any {
		t.Helper()
		code, r, raw := call("GET", "/tasks", tok, "")
		if code != 200 {
			t.Fatalf("%s xem việc: %d %s", tok, code, raw)
		}
		return jsval.AsArray(r.Val("tasks"))
	}
	count := func() (n int) {
		t.Helper()
		if err := pool.QueryRow(bg, `select count(*) from marketing_tasks where company_id in ($1, $2)`, ctA, ctB).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	myID := jsval.Str(my.UID)
	job := `{"title":"ZZ Bài Tết","page":"decox","type":"post","assignees":["` + myID + `"],"contentBy":"` + myID +
		`","deadline":"2026-12-30","publishDate":"2027-01-02","publishTime":"09:30","description":"ZZ brief"}`

	for tok, want := range map[string]int{"a_my": 403, "a_cu": 403, "": 401, "b_admin": 400} {
		if code, _, raw := call("POST", "/tasks", tok, job); code != want {
			t.Errorf("%q tạo việc: %d %s, muốn %d", tok, code, raw, want)
		}
	}
	for tok, want := range map[string]int{"a_my": 403, "a_cu": 403, "": 401} {
		if code, _, raw := call("GET", "/members", tok, ""); code != want {
			t.Errorf("%q xem người: %d %s", tok, code, raw)
		}
	}
	if n := count(); n != 0 {
		t.Fatalf("bị từ chối mà có %d việc", n)
	}

	if code, r, raw := call("GET", "/members", "a_lead", ""); code != 200 || len(jsval.AsArray(r.Val("members"))) != 3 {
		t.Errorf("người giao việc được của A: %d %s", code, raw)
	}
	code, made, raw := call("POST", "/tasks", "a_lead", job)
	if code != 200 {
		t.Fatalf("lead tạo việc: %d %s", code, raw)
	}
	madeJS, _ := omap.MarshalString(made)
	for _, tok := range []string{"a_my", "a_cu", "a_lead"} {
		got := list(tok)
		if len(got) != 1 {
			t.Fatalf("%s thấy %d việc", tok, len(got))
		}
		if s, _ := omap.MarshalString(got[0]); s != madeJS {
			t.Errorf("%s đọc lại:\n%s\nlúc tạo:\n%s", tok, s, madeJS)
		}
	}
	for _, want := range []string{`"status":"todo"`, `"deadline":"2026-12-30"`, `"publishDate":"2027-01-02","publishTime":"09:30"`,
		`"assignees":[{"id":"` + myID + `"`, `"contentBy":{"id":"` + myID + `"`, `"createdByName":"ZZ a_lead"`} {
		if !strings.Contains(madeJS, want) {
			t.Errorf("việc thiếu %s: %s", want, madeJS)
		}
	}
	if got := list("b_admin"); len(got) != 0 {
		t.Errorf("B thấy %d việc của A", len(got))
	}

	// deadline mới trước
	if code, _, raw := call("POST", "/tasks", "a_lead", strings.Replace(job, "2026-12-30", "2027-03-01", 1)); code != 200 {
		t.Fatalf("việc thứ hai: %d %s", code, raw)
	}
	if got := list("a_my"); len(got) != 2 || jsval.AsMap(got[0]).Val("deadline") != "2027-03-01" {
		t.Errorf("thứ tự deadline: %v", got)
	}

	if _, err := pool.Exec(bg, `delete from users where id = $1`, myID); err != nil {
		t.Fatal(err)
	}
	if s, _ := omap.MarshalString(list("a_lead")[0]); !strings.Contains(s, `"assignees":[{"id":null,"username":"","name":"ZZ a_my"}]`) {
		t.Errorf("sau khi xoá tài khoản: %s", s)
	}
}
