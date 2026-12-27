package integration

import (
	"context"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"qspro-backend/internal/config"
	"qspro-backend/internal/server"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Head Marketing giao việc, trên database THỬ qspro_gotest (đã migrate 0110), qua HTTP với quyền thật: Head (tick Tạo) tạo việc thì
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
		addMktPages(t, pool, id)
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
	newUser(ctA, "a_head", "staff", "", `{"marketing":{"tasks":["view","create"]}}`)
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
	for tok, want := range map[string]int{"a_my": 200, "a_cu": 200, "": 401} {
		if code, _, raw := call("GET", "/members", tok, ""); code != want {
			t.Errorf("%q xem người: %d %s", tok, code, raw)
		}
	}
	if n := count(); n != 0 {
		t.Fatalf("bị từ chối mà có %d việc", n)
	}

	if code, r, raw := call("GET", "/members", "a_head", ""); code != 200 || len(jsval.AsArray(r.Val("members"))) != 3 {
		t.Errorf("người giao việc được của A: %d %s", code, raw)
	}
	code, made, raw := call("POST", "/tasks", "a_head", job)
	if code != 200 {
		t.Fatalf("Head tạo việc: %d %s", code, raw)
	}
	madeJS, _ := omap.MarshalString(made)
	for _, tok := range []string{"a_my", "a_cu", "a_head"} {
		got := list(tok)
		if len(got) != 1 {
			t.Fatalf("%s thấy %d việc", tok, len(got))
		}
		jsval.AsMap(got[0]).Delete("work") // giờ làm: chỉ danh sách có
		if s, _ := omap.MarshalString(got[0]); s != madeJS {
			t.Errorf("%s đọc lại:\n%s\nlúc tạo:\n%s", tok, s, madeJS)
		}
	}
	for _, want := range []string{`"status":"todo"`, `"deadline":"2026-12-30"`, `"publishDate":"2027-01-02","publishTime":"09:30"`,
		`"assignees":[{"id":"` + myID + `"`, `"contentBy":{"id":"` + myID + `"`, `"createdByName":"ZZ a_head"`} {
		if !strings.Contains(madeJS, want) {
			t.Errorf("việc thiếu %s: %s", want, madeJS)
		}
	}
	if got := list("b_admin"); len(got) != 0 {
		t.Errorf("B thấy %d việc của A", len(got))
	}

	// deadline mới trước
	if code, _, raw := call("POST", "/tasks", "a_head", strings.Replace(job, "2026-12-30", "2027-03-01", 1)); code != 200 {
		t.Fatalf("việc thứ hai: %d %s", code, raw)
	}
	if got := list("a_my"); len(got) != 2 || jsval.AsMap(got[0]).Val("deadline") != "2027-03-01" {
		t.Errorf("thứ tự deadline: %v", got)
	}

	if _, err := pool.Exec(bg, `delete from users where id = $1`, myID); err != nil {
		t.Fatal(err)
	}
	if s, _ := omap.MarshalString(list("a_head")[0]); !strings.Contains(s, `"assignees":[{"id":null,"username":"","name":"ZZ a_my"}]`) {
		t.Errorf("sau khi xoá tài khoản: %s", s)
	}
}

// Bấm giờ và nộp duyệt trên database THỬ qspro_gotest (đã migrate 0111), qua HTTP: mỗi người 1 đồng hồ kể cả khi bấm song song, nộp
// song song chỉ được 1 bản, người ngoài việc / công ty khác bị từ chối và không ghi gì, tài khoản chuyển công ty vẫn bắt đầu việc mới,
// xoá công ty thì giờ và bản nộp mất theo.
func TestMarketingLamViec_DB(t *testing.T) {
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
	one := func(sql string, args ...any) (v string) {
		t.Helper()
		if err := pool.QueryRow(bg, sql, args...).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	tokens := tokSessions{}
	newCompany := func(key string) string {
		id := one(`insert into companies (name, code) values ($1, $2) returning id::text`, "ZZ_mktw "+key, "zz_mktw_"+key+"_"+sfx)
		t.Cleanup(func() { _, _ = pool.Exec(bg, `delete from companies where id = $1`, id) })
		addMktPages(t, pool, id)
		return id
	}
	newUser := func(company, key, grants string) string {
		name := "zz_mktw_" + key + "_" + sfx
		id := one(`insert into users (username, full_name, password_hash, role, company_id, permissions, department) values ($1, $2, 'x', 'staff', $3, '', 'Marketing') returning id::text`,
			name, "ZZ "+key, company)
		t.Cleanup(func() { _, _ = pool.Exec(bg, `delete from users where id = $1`, id) })
		if _, err := pool.Exec(bg, `insert into access_grants (company_id, user_id, grants) values ($1, $2, $3::jsonb)`, company, id, grants); err != nil {
			t.Fatal(err)
		}
		tokens[key] = &actor.Actor{UID: id, U: name, R: "staff", CT: company}
		return id
	}
	const view, head = `{"marketing":{"tasks":["view"]}}`, `{"marketing":{"tasks":["view","create"]}}`
	ctA, ctB := newCompany("a"), newCompany("b")
	newUser(ctA, "a_head", head)
	my, vu := newUser(ctA, "a_my", view), newUser(ctA, "a_vu", view)
	newUser(ctA, "a_ngoai", view)
	bHead := newUser(ctB, "b_head", head)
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
	must := func(method, path, tok, body string) *omap.Map {
		t.Helper()
		code, r, raw := call(method, path, tok, body)
		if code != 200 {
			t.Fatalf("%s %s %s: %d %s", tok, method, path, code, raw)
		}
		return r
	}
	newTask := func(tok string, who ...string) string {
		t.Helper()
		return "/tasks/" + jsval.Str(must("POST", "/tasks", tok, `{"title":"ZZ việc","page":"decox","type":"post","assignees":["`+
			strings.Join(who, `","`)+`"],"deadline":"2026-12-30"}`).Val("id"))
	}
	rows := func() string {
		return one(`select (select count(*) from marketing_task_sessions s join marketing_tasks t on t.id = s.task_id where t.company_id in ($1, $2)) || '/' ||
			(select count(*) from marketing_task_submissions s join marketing_tasks t on t.id = s.task_id where t.company_id in ($1, $2))`, ctA, ctB)
	}
	t1, t2 := newTask("a_head", my, vu), newTask("a_head", my)
	nop := `{"lastVersion":0,"caption":"ZZ bài","items":[{"kind":"file","name":"a.png","url":"/files/docs/a.png","size":5}]}`

	for tok, want := range map[string]int{"a_head": 403, "a_ngoai": 403, "b_head": 404, "": 401} {
		for _, act := range []string{"/start", "/pause", "/submit"} {
			body := ""
			if act == "/submit" {
				body = nop
			}
			if code, _, raw := call("POST", t1+act, tok, body); code != want {
				t.Errorf("%q %s: %d %s, muốn %d", tok, act, code, raw, want)
			}
		}
	}
	if code, _, raw := call("GET", t1, "b_head", ""); code != 404 {
		t.Errorf("B xem việc của A: %d %s", code, raw)
	}
	if got := rows(); got != "0/0" {
		t.Fatalf("bị từ chối mà có dòng: %s", got)
	}

	// Bắt đầu việc 1 rồi việc 2: việc 1 tự dừng; danh sách trả việc đang chạy
	must("POST", t1+"/start", "a_vu", "")
	if r := must("POST", t1+"/start", "a_my", ""); r.Val("status") != "doing" || len(jsval.AsArray(r.Val("sessions"))) != 2 {
		t.Errorf("bắt đầu: %v", r)
	}
	must("POST", t2+"/start", "a_my", "")
	run := jsval.AsMap(must("GET", "/tasks", "a_my", "").Val("running"))
	if "/tasks/"+jsval.Str(run.Val("taskId")) != t2 {
		t.Errorf("đang chạy: %v", run)
	}
	for _, x := range jsval.AsArray(must("GET", "/tasks", "a_my", "").Val("tasks")) {
		m := jsval.AsMap(x)
		w := jsval.AsMap(m.Val("work"))
		if n := len(jsval.AsArray(w.Val("openAt"))); n != 1 { // việc 1: Vũ còn chạy; việc 2: My đang chạy
			t.Errorf("việc %v: %d lượt đang chạy, muốn 1", m.Val("id"), n)
		}
		if stopped := jsval.Str(w.Val("myLastAt")) != ""; stopped != ("/tasks/"+jsval.Str(m.Val("id")) == t1) {
			t.Errorf("việc %v: myLastAt = %v", m.Val("id"), w.Val("myLastAt"))
		}
	}
	open := func(uid string) string {
		return one(`select count(*)::text from marketing_task_sessions where user_id = $1 and ended_at is null`, uid)
	}
	if open(my) != "1" || open(vu) != "1" {
		t.Errorf("đang chạy: My %s, Vũ %s", open(my), open(vu))
	}
	must("POST", t2+"/pause", "a_my", "")

	// Song song: luôn còn đúng 1 lượt đang chạy, chỉ trả 200 hoặc 409
	together := func(n int, fn func(i int) int) map[int]int {
		var wg sync.WaitGroup
		var mu sync.Mutex
		out := map[int]int{}
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				code := fn(i)
				mu.Lock()
				out[code]++
				mu.Unlock()
			}()
		}
		wg.Wait()
		return out
	}
	for round := 0; round < 5; round++ {
		got := together(8, func(i int) int {
			code, _, _ := call("POST", []string{t1, t2}[i%2]+"/start", "a_my", "")
			return code
		})
		if got[200] == 0 || got[200]+got[409] != 8 || open(my) != "1" {
			t.Fatalf("bắt đầu song song: %v, đang chạy %s", got, open(my))
		}
	}

	// Nộp song song: 1 bản; mọi đồng hồ của việc 1 dừng
	must("POST", t1+"/start", "a_my", "")
	got := together(6, func(i int) int {
		code, _, _ := call("POST", t1+"/submit", []string{"a_my", "a_vu"}[i%2], nop)
		return code
	})
	if got[200] != 1 || got[409] != 5 {
		t.Errorf("nộp song song: %v", got)
	}
	r := must("GET", t1, "a_head", "")
	if r.Val("status") != "review" || r.Val("canWork") != false || open(my) != "0" || open(vu) != "0" {
		t.Errorf("sau nộp: %v, My %s, Vũ %s", r, open(my), open(vu))
	}
	subs, _ := omap.MarshalString(r.Val("submissions"))
	if !strings.HasPrefix(subs, `[{"version":1,"caption":"ZZ bài","note":"","items":[{"kind":"file","name":"a.png","url":"/files/docs/a.png","size":5}],"by":{"id":"`) {
		t.Errorf("Head thấy: %s", subs)
	}
	if code, _, raw := call("POST", t1+"/start", "a_vu", ""); code != 409 {
		t.Errorf("bắt đầu khi chờ duyệt: %d %s", code, raw)
	}

	// Nộp cùng lúc với bắt đầu / tạm dừng: đã Chờ duyệt thì không còn đồng hồ nào chạy
	for round := 0; round < 5; round++ {
		tx := newTask("a_head", my, vu)
		must("POST", tx+"/start", "a_my", "")
		got := together(6, func(i int) int {
			act, body := []string{"/start", "/pause", "/submit"}[i%3], ""
			if i%3 == 2 {
				body = nop
			}
			code, _, _ := call("POST", tx+act, []string{"a_my", "a_vu"}[i%2], body)
			return code
		})
		r := must("GET", tx, "a_head", "")
		if got[200]+got[409] != 6 || r.Val("status") != "review" || len(jsval.AsArray(r.Val("submissions"))) != 1 || open(my) != "0" || open(vu) != "0" {
			t.Fatalf("nộp cùng lúc bấm giờ: %v, My %s, Vũ %s, %v", got, open(my), open(vu), r)
		}
	}

	// Được giao nhưng bị bỏ quyền xem tab: không xem, không bấm giờ, không nộp
	grant := func(uid, g string) {
		if _, err := pool.Exec(bg, `update access_grants set grants = $1::jsonb where user_id = $2`, g, uid); err != nil {
			t.Fatal(err)
		}
	}
	before := rows()
	grant(my, `{"marketing":{"ads":["view"]}}`)
	for act, body := range map[string]string{"": "", "/start": "", "/pause": "", "/submit": nop} {
		method := "POST"
		if act == "" {
			method = "GET"
		}
		if code, _, raw := call(method, t2+act, "a_my", body); code != 403 {
			t.Errorf("mất quyền xem, %s %q: %d %s", method, act, code, raw)
		}
	}
	grant(my, view)
	if got := rows(); got != before {
		t.Errorf("mất quyền xem mà vẫn ghi: %s -> %s", before, got)
	}

	// Sửa việc: chỉ Head (người của việc, người ngoài việc 403, việc không đổi); bản cũ 409; công ty B 404; bỏ Vũ thì đồng hồ của Vũ dừng, của My chạy tiếp
	te := newTask("a_head", my, vu)
	must("POST", te+"/start", "a_my", "")
	must("POST", te+"/start", "a_vu", "")
	old := jsval.Str(must("GET", te, "a_ngoai", "").Val("updatedAt"))
	patch := func(kv string) string { return `{"updatedAt":"` + old + `",` + kv + `}` }
	if code, _, raw := call("PATCH", te, "b_head", patch(`"title":"của B"`)); code != 404 {
		t.Errorf("B sửa việc của A: %d %s", code, raw)
	}
	if code, _, raw := call("PATCH", te, "a_head", patch(`"assignees":["`+bHead+`"]`)); code != 400 {
		t.Errorf("giao cho người công ty B: %d %s", code, raw)
	}
	unedited := one(`select title || updated_at::text from marketing_tasks where id = $1`, strings.TrimPrefix(te, "/tasks/"))
	for tok, want := range map[string]int{"a_my": 403, "a_vu": 403, "a_ngoai": 403, "": 401} {
		if code, _, raw := call("PATCH", te, tok, patch(`"title":"không được"`)); code != want {
			t.Errorf("%q sửa việc: %d %s", tok, code, raw)
		}
	}
	if got := one(`select title || updated_at::text from marketing_tasks where id = $1`, strings.TrimPrefix(te, "/tasks/")); got != unedited {
		t.Errorf("bị từ chối mà việc đổi: %s -> %s", unedited, got)
	}
	ed := must("PATCH", te, "a_head", patch(`"title":"ZZ đã sửa","assignees":["`+my+`"],"contentBy":"`+my+`","publishDate":"2027-01-02","publishTime":"08:00"`))
	if ed.Val("title") != "ZZ đã sửa" || ed.Val("deadline") != "2026-12-30" || ed.Val("publishTime") != "08:00" || ed.Val("status") != "doing" ||
		len(jsval.AsArray(ed.Val("assignees"))) != 1 || jsval.AsMap(ed.Val("contentBy")).Val("id") != my || open(my) != "1" || open(vu) != "0" {
		t.Errorf("sửa: %v, My %s, Vũ %s", ed, open(my), open(vu))
	}
	if code, _, raw := call("PATCH", te, "a_head", patch(`"title":"bản cũ"`)); code != 409 {
		t.Errorf("sửa từ bản cũ: %d %s", code, raw)
	}
	old = jsval.Str(ed.Val("updatedAt"))
	if got := together(6, func(i int) int {
		code, _, _ := call("PATCH", te, "a_head", patch(`"title":"ZZ `+strconv.Itoa(i)+`"`))
		return code
	}); got[200] != 1 || got[409] != 5 {
		t.Errorf("sửa song song: %v", got)
	}
	must("POST", te+"/pause", "a_my", "")

	// My đang chạy giờ ở A thì chuyển sang B: bắt đầu việc của B được, lượt ở A đóng
	must("POST", t2+"/start", "a_my", "")
	if _, err := pool.Exec(bg, `update users set company_id = $1 where id = $2`, ctB, my); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(bg, `update access_grants set company_id = $1 where user_id = $2`, ctB, my); err != nil {
		t.Fatal(err)
	}
	tokens["a_my"].CT = ctB
	t3 := newTask("b_head", my, bHead)
	if run := must("GET", "/tasks", "a_my", "").Val("running"); run != nil {
		t.Errorf("ở B mà thấy lượt của A: %v", run)
	}
	must("POST", t3+"/start", "a_my", "")
	if open(my) != "1" {
		t.Errorf("sau khi chuyển công ty: %s lượt", open(my))
	}

	// Xoá tài khoản: giờ và bản nộp giữ tên cũ
	if _, err := pool.Exec(bg, `delete from users where id = $1`, vu); err != nil {
		t.Fatal(err)
	}
	if s, _ := omap.MarshalString(must("GET", t1, "a_head", "").Val("sessions")); !strings.Contains(s, `{"id":null,"username":"","name":"ZZ a_vu"}`) {
		t.Errorf("sau khi xoá tài khoản: %s", s)
	}

	// Xoá công ty: giờ, bản nộp mất theo
	for _, id := range []string{ctA, ctB} {
		if _, err := pool.Exec(bg, `delete from users where company_id = $1`, id); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(bg, `delete from companies where id = $1`, id); err != nil {
			t.Fatal(err)
		}
	}
	if got := rows(); got != "0/0" {
		t.Errorf("còn dòng sau khi xoá công ty: %s", got)
	}
}

// Duyệt, trả lại, đánh dấu đã đăng trên database THỬ qspro_gotest (đã migrate 0112), qua HTTP: trả lại rồi nộp v2 thì v1 và lý do còn
// nguyên; duyệt / trả lại / đăng song song chỉ 1 lượt thắng; không phải Head, người ngoài việc, công ty khác bị từ chối và không đổi gì;
// xoá tài khoản Head thì kết quả duyệt giữ tên cũ.
func TestMarketingDuyet_DB(t *testing.T) {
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
	one := func(sql string, args ...any) (v string) {
		t.Helper()
		if err := pool.QueryRow(bg, sql, args...).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	tokens := tokSessions{}
	newCompany := func(key string) string {
		id := one(`insert into companies (name, code) values ($1, $2) returning id::text`, "ZZ_mktd "+key, "zz_mktd_"+key+"_"+sfx)
		t.Cleanup(func() { _, _ = pool.Exec(bg, `delete from companies where id = $1`, id) })
		addMktPages(t, pool, id)
		return id
	}
	newUser := func(company, key, perms, grants string) string {
		name := "zz_mktd_" + key + "_" + sfx
		id := one(`insert into users (username, full_name, password_hash, role, company_id, permissions, department) values ($1, $2, 'x', 'staff', $3, $4, 'Marketing') returning id::text`,
			name, "ZZ "+key, company, perms)
		t.Cleanup(func() { _, _ = pool.Exec(bg, `delete from users where id = $1`, id) })
		if grants != "" {
			if _, err := pool.Exec(bg, `insert into access_grants (company_id, user_id, grants) values ($1, $2, $3::jsonb)`, company, id, grants); err != nil {
				t.Fatal(err)
			}
		}
		tokens[key] = &actor.Actor{UID: id, U: name, R: "staff", CT: company}
		return id
	}
	const view, head = `{"marketing":{"tasks":["view"]}}`, `{"marketing":{"tasks":["view","create"]}}`
	ctA, ctB := newCompany("a"), newCompany("b")
	headID := newUser(ctA, "a_head", "", head)
	newUser(ctA, "a_head2", "", head)
	my := newUser(ctA, "a_my", "", view)
	newUser(ctA, "a_ngoai", "", view)
	newUser(ctA, "a_cu", "marketing", "") // quyền kiểu cũ: chỉ xem
	newUser(ctA, "a_admin", "", "")
	newUser(ctA, "a_tao", "", head) // có ô Tạo nhưng không phải quản trị: không duyệt được
	newUser(ctA, "a_khac", "", `{"marketing":{"ads":["view"]}}`)
	newUser(ctB, "b_head", "", head)
	for _, k := range []string{"a_head", "a_head2", "a_admin", "b_head"} { // duyệt, trả lại: chỉ tài khoản quản trị
		if _, err := pool.Exec(bg, `update users set role = 'admin' where id = $1`, tokens[k].UID); err != nil {
			t.Fatal(err)
		}
		tokens[k].R = "admin"
	}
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
	must := func(method, path, tok, body string) *omap.Map {
		t.Helper()
		code, r, raw := call(method, path, tok, body)
		if code != 200 {
			t.Fatalf("%s %s %s: %d %s", tok, method, path, code, raw)
		}
		return r
	}
	js := func(v any) string { s, _ := omap.MarshalString(v); return s }
	submitted := func() string { // việc mới đã nộp v1
		t.Helper()
		p := "/tasks/" + jsval.Str(must("POST", "/tasks", "a_head", `{"title":"ZZ duyệt","page":"decox","type":"post","assignees":["`+my+
			`"],"deadline":"2026-12-30"}`).Val("id"))
		must("POST", p+"/submit", "a_my", `{"lastVersion":0,"caption":"ZZ v1"}`)
		return p
	}
	refuse := func(p, act, body string, want map[string]int) {
		t.Helper()
		before := js(must("GET", p, "a_head", ""))
		for tok, code := range want {
			if got, _, raw := call("POST", p+act, tok, body); got != code {
				t.Errorf("%q %s: %d %s, muốn %d", tok, act, got, raw, code)
			}
		}
		if after := js(must("GET", p, "a_head", "")); after != before {
			t.Errorf("%s bị từ chối mà việc đổi:\n%s\n%s", act, before, after)
		}
	}
	together := func(n int, fn func(i int) int) map[int]int {
		var wg sync.WaitGroup
		var mu sync.Mutex
		out := map[int]int{}
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				code := fn(i)
				mu.Lock()
				out[code]++
				mu.Unlock()
			}()
		}
		wg.Wait()
		return out
	}
	const ok5, tra, dang = `{"lastVersion":1,"stars":5}`, `{"lastVersion":1,"reason":"ZZ sai logo"}`, `{"url":"https://facebook.com/zz/1"}`
	notHead := map[string]int{"a_tao": 403, "a_my": 403, "a_ngoai": 403, "a_cu": 403, "a_khac": 403, "b_head": 404, "": 401}

	p := submitted()
	refuse(p, "/approve", ok5, notHead)
	refuse(p, "/return", tra, notHead)
	refuse(p, "/post", dang, map[string]int{"a_my": 409, "a_head": 409, "a_ngoai": 403, "a_khac": 403, "b_head": 404, "": 401})
	refuse(p, "/return", `{"lastVersion":1,"reason":"  "}`, map[string]int{"a_head": 400})
	refuse(p, "/approve", `{"lastVersion":1,"stars":6}`, map[string]int{"a_head": 400})

	// Trả lại, nộp v2, duyệt: Head còn mở v1 thì 409
	if r := must("POST", p+"/return", "a_head", tra); r.Val("status") != "fix" {
		t.Errorf("trả lại: %v", r.Val("status"))
	}
	r := must("GET", p, "a_my", "")
	if s := js(r.Val("submissions")); !strings.Contains(s, `"review":{"decision":"returned","stars":null,"reason":"ZZ sai logo","by":{"id":"`+headID+`"`) || r.Val("canWork") != true {
		t.Errorf("người làm thấy: %s, canWork %v", s, r.Val("canWork"))
	}
	must("POST", p+"/submit", "a_my", `{"lastVersion":1,"caption":"ZZ v2"}`)
	refuse(p, "/approve", ok5, map[string]int{"a_head2": 409})
	must("POST", p+"/approve", "a_head", `{"lastVersion":2,"stars":5}`)
	r = must("GET", p, "a_my", "")
	subs := js(r.Val("submissions"))
	for _, want := range []string{`"caption":"ZZ v1"`, `"reason":"ZZ sai logo"`, `"caption":"ZZ v2"`, `"decision":"approved","stars":5,"reason":""`} {
		if !strings.Contains(subs, want) {
			t.Errorf("thiếu %s: %s", want, subs)
		}
	}
	if r.Val("status") != "approved" || r.Val("post") != nil {
		t.Errorf("sau duyệt: %s", js(r))
	}
	refuse(p, "/return", `{"lastVersion":2,"reason":"muộn"}`, map[string]int{"a_head2": 409})

	// Đăng: phải có link; người của việc đăng được, người ngoài thì không
	refuse(p, "/post", `{"url":""}`, map[string]int{"a_my": 400})
	refuse(p, "/post", `{"url":"javascript:alert(1)"}`, map[string]int{"a_my": 400})
	refuse(p, "/post", dang, map[string]int{"a_ngoai": 403, "a_cu": 403, "b_head": 404})
	if got := together(6, func(i int) int {
		code, _, _ := call("POST", p+"/post", []string{"a_my", "a_head"}[i%2], dang)
		return code
	}); got[200] != 1 || got[409] != 5 {
		t.Errorf("đăng song song: %v", got)
	}
	if r = must("GET", p, "a_ngoai", ""); r.Val("status") != "posted" || jsval.AsMap(r.Val("post")).Val("url") != "https://facebook.com/zz/1" {
		t.Errorf("sau đăng: %s", js(r))
	}

	// Quản trị công ty là Head dù không được tick Tạo
	pa := submitted()
	must("POST", pa+"/return", "a_admin", tra)
	must("POST", pa+"/submit", "a_my", `{"lastVersion":1,"caption":"ZZ v2"}`)
	must("POST", pa+"/approve", "a_admin", `{"lastVersion":2,"stars":1}`)
	must("POST", pa+"/post", "a_admin", dang)

	// Hai Head cùng lúc: đúng 1 lượt thắng, kết quả khớp trạng thái
	for round := 0; round < 5; round++ {
		p := submitted()
		got := together(8, func(i int) int {
			code, _, _ := call("POST", p+[]string{"/approve", "/return"}[i%2], []string{"a_head", "a_head2"}[i/2%2], []string{ok5, tra}[i%2])
			return code
		})
		r := must("GET", p, "a_my", "")
		dec := jsval.Str(jsval.AsMap(jsval.AsMap(jsval.AsArray(r.Val("submissions"))[0]).Val("review")).Val("decision"))
		if got[200] != 1 || got[409] != 7 || map[string]string{"approved": "approved", "returned": "fix"}[dec] != r.Val("status") {
			t.Fatalf("duyệt song song: %v, %s, %v", got, dec, r.Val("status"))
		}
	}

	// Xoá tài khoản Head: kết quả duyệt giữ tên cũ
	if _, err := pool.Exec(bg, `delete from users where id = $1`, headID); err != nil {
		t.Fatal(err)
	}
	if s := js(must("GET", p, "a_my", "").Val("submissions")); !strings.Contains(s, `"by":{"id":null,"username":"","name":"ZZ a_head"}`) {
		t.Errorf("sau khi xoá Head: %s", s)
	}
}
