package workbench

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5/pgxpool"

	"qspro-backend/internal/config"
	"qspro-backend/internal/modules/companies"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

func newUUID(t *testing.T) string {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func dbHelper(t *testing.T, now func() time.Time) (*Service, *database.DB, *pgxpool.Pool) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/(qspro_gotest|qspro_workbench_test)(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest hoặc qspro_workbench_test")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err := pool.QueryRow(context.Background(), `select to_regclass('public.workbench_personal_tasks') is not null`).Scan(&ok); err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("database thử ở TEST_DATABASE_URL chưa migrate 0125_workbench_personal_tasks; hãy chạy: cd backend && go run ./cmd/migrate --url=\"$TEST_DATABASE_URL\"")
	}
	if now == nil {
		now = time.Now
	}
	svc := New(Deps{DB: db, Access: newFakeAccess(), Cfg: &config.Config{AuthSecret: "zz-wb-db-test"}, Now: now})
	return svc, db, pool
}

func cleanupCompanies(t *testing.T, pool *pgxpool.Pool, ids ...string) {
	t.Helper()
	t.Cleanup(func() {
		for _, id := range ids {
			if _, err := pool.Exec(context.Background(), `delete from workbench_personal_tasks where company_id = $1::uuid`, id); err != nil {
				t.Errorf("dọn workbench: %v", err)
			}
		}
	})
}

func superCtx(company, viewAs, uid string) (context.Context, *actor.Actor) {
	a := &actor.Actor{UID: uid, U: "super", R: "super", CT: company}
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: uid, Role: "super", CongTyID: company, ViewAs: viewAs})
	return actor.With(ctx, a), a
}

func TestWorkbenchHTTPWithPostgres(t *testing.T) {
	svc, _, pool := dbHelper(t, func() time.Time { return time.Date(2026, 12, 29, 2, 0, 0, 0, time.UTC) })
	ctA, ctB, u1 := newUUID(t), newUUID(t), newUUID(t)
	cleanupCompanies(t, pool, ctA, ctB)
	users := mapResolver{
		"staff": {UID: u1, U: "u1", R: "staff", CT: ctA},
		"super": {UID: u1, U: "super", R: "super", CT: ctA},
	}
	e := newTestRouter(svc, users)

	w := call(e, "POST", "/api/v1/workbench/todos", "staff", `{"title":"  Việc HTTP  ","note":"ghi chú","dueDate":"2026-12-30","priority":"high"}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"title":"Việc HTTP"`) || !strings.Contains(w.Body.String(), `"version":1`) {
		t.Fatalf("POST DB: %d %s", w.Code, w.Body.String())
	}
	// Lấy id từ JSON trả về.
	var out struct {
		OK     bool `json:"ok"`
		Result struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || out.Result.ID == "" {
		t.Fatalf("POST body: %v %s", err, w.Body.String())
	}
	id := out.Result.ID
	w = call(e, "GET", "/api/v1/workbench/todos?status=open&limit=10", "staff", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"id":"`+id+`"`) {
		t.Fatalf("GET DB: %d %s", w.Code, w.Body.String())
	}
	w = call(e, "PATCH", "/api/v1/workbench/todos/"+id, "staff", `{"version":1,"done":true}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"done":true`) || !strings.Contains(w.Body.String(), `"version":2`) {
		t.Fatalf("PATCH DB: %d %s", w.Code, w.Body.String())
	}
	// Super đổi công ty bằng header: thấy việc của đúng công ty đang xem, không lẫn A/B.
	ctxB, aB := testCtx(ctB, u1)
	createTodo(t, svc, ctxB, aB, omap.Of("title", "Việc công ty B"))
	req := httptest.NewRequest("GET", "/api/v1/workbench/todos?status=all", nil)
	req.Header.Set("Authorization", "Bearer super")
	req.Header.Set("x-view-company", ctB)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"title":"Việc công ty B"`) || strings.Contains(rec.Body.String(), `"Việc HTTP"`) {
		t.Fatalf("super view-as B: %d %s", rec.Code, rec.Body.String())
	}
	req = httptest.NewRequest("GET", "/api/v1/workbench/todos?status=all", nil)
	req.Header.Set("Authorization", "Bearer super")
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"Việc HTTP"`) || strings.Contains(rec.Body.String(), `"Việc công ty B"`) {
		t.Fatalf("super mặc định A: %d %s", rec.Code, rec.Body.String())
	}
	w = call(e, "DELETE", "/api/v1/workbench/todos/"+id+"?version=2", "staff", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"deleted":true`) {
		t.Fatalf("DELETE DB: %d %s", w.Code, w.Body.String())
	}
}

func TestTodosDBScopeCRUDPagination(t *testing.T) {
	fixed := time.Date(2026, 12, 29, 2, 0, 0, 0, time.UTC)
	svc, _, pool := dbHelper(t, func() time.Time { return fixed })
	ctA, ctB, u1, u2 := newUUID(t), newUUID(t), newUUID(t), newUUID(t)
	cleanupCompanies(t, pool, ctA, ctB)
	ctxA1, aA1 := testCtx(ctA, u1)
	ctxA2, aA2 := testCtx(ctA, u2)
	ctxB1, aB1 := testCtx(ctB, u1)

	var idsA1 []string
	for _, title := range []string{"A1", "A2", "A3"} {
		out := createTodo(t, svc, ctxA1, aA1, omap.Of("title", title))
		idsA1 = append(idsA1, jsval.Str(out.Val("id")))
	}
	outA2 := createTodo(t, svc, ctxA2, aA2, omap.Of("title", "A2-user2"))
	outB1 := createTodo(t, svc, ctxB1, aB1, omap.Of("title", "B1"))

	// Mỗi người/công ty chỉ thấy việc của mình.
	page, err := svc.ListTodos(ctxA1, aA1, "open", "10", "")
	if err != nil {
		t.Fatal(err)
	}
	items := jsval.AsArray(page.Val("items"))
	if len(items) != 3 {
		t.Fatalf("A1 có %d việc, muốn 3", len(items))
	}
	if jsval.AsMap(items[0]).Val("id") != idsA1[2] || jsval.AsMap(items[2]).Val("id") != idsA1[0] {
		t.Errorf("thứ tự mới nhất trước sai: %v", items)
	}
	if p, err := svc.ListTodos(ctxA2, aA2, "open", "10", ""); err != nil || len(jsval.AsArray(p.Val("items"))) != 1 ||
		jsval.AsMap(jsval.AsArray(p.Val("items"))[0]).Val("id") != outA2.Val("id") {
		t.Fatalf("A2 = %v (%v)", p, err)
	}
	if p, err := svc.ListTodos(ctxB1, aB1, "open", "10", ""); err != nil || len(jsval.AsArray(p.Val("items"))) != 1 ||
		jsval.AsMap(jsval.AsArray(p.Val("items"))[0]).Val("id") != outB1.Val("id") {
		t.Fatalf("B1 = %v (%v)", p, err)
	}

	// Super xem như công ty B chỉ thấy dữ liệu B; xem như công ty A thấy dữ liệu A.
	ctxSuperB, aSuper := superCtx(ctA, ctB, u1)
	if p, err := svc.ListTodos(ctxSuperB, aSuper, "all", "10", ""); err != nil || len(jsval.AsArray(p.Val("items"))) != 1 ||
		jsval.AsMap(jsval.AsArray(p.Val("items"))[0]).Val("id") != outB1.Val("id") {
		t.Fatalf("super view-as B = %v (%v)", p, err)
	}
	ctxSuperA, _ := superCtx(ctA, ctA, u1)
	if p, err := svc.ListTodos(ctxSuperA, aSuper, "all", "10", ""); err != nil || len(jsval.AsArray(p.Val("items"))) != 3 {
		t.Fatalf("super view-as A = %v (%v)", p, err)
	}

	// Keyset pagination với timestamp bằng nhau: 3 việc -> 2 trang không lặp/mất.
	p1, err := svc.ListTodos(ctxA1, aA1, "open", "2", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(jsval.AsArray(p1.Val("items"))) != 2 || p1.Val("nextCursor") == nil {
		t.Fatalf("trang 1 = %v", p1)
	}
	cur := jsval.Str(p1.Val("nextCursor"))
	p2, err := svc.ListTodos(ctxA1, aA1, "open", "2", cur)
	if err != nil {
		t.Fatal(err)
	}
	if len(jsval.AsArray(p2.Val("items"))) != 1 || p2.Val("nextCursor") != nil {
		t.Fatalf("trang 2 = %v", p2)
	}
	seen := map[string]bool{}
	for _, it := range append(jsval.AsArray(p1.Val("items")), jsval.AsArray(p2.Val("items"))...) {
		id := jsval.Str(jsval.AsMap(it).Val("id"))
		if seen[id] {
			t.Errorf("lặp id %s", id)
		}
		seen[id] = true
	}
	if len(seen) != 3 {
		t.Errorf("thiếu phần tử: %v", seen)
	}
	// Cursor gắn bộ lọc và chủ.
	if _, err := svc.ListTodos(ctxA1, aA1, "done", "2", cur); err == nil {
		t.Error("cursor dùng sai bộ lọc phải lỗi")
	} else {
		wantErr(t, err, 400, "INVALID_CURSOR")
	}
	if _, err := svc.ListTodos(ctxA2, aA2, "open", "2", cur); err == nil {
		t.Error("cursor người khác phải lỗi")
	} else {
		wantErr(t, err, 400, "INVALID_CURSOR")
	}

	// Sửa: chéo chủ/công ty 404; version sai 409; no-op; done/reopen.
	id1 := idsA1[0]
	if _, err := svc.UpdateTodo(ctxA2, aA2, id1, omap.Of("version", 1.0, "title", "X")); err == nil {
		t.Fatal("sửa chéo chủ phải 404")
	} else {
		wantErr(t, err, 404, "NOT_FOUND")
	}
	if _, err := svc.UpdateTodo(ctxB1, aB1, id1, omap.Of("version", 1.0, "title", "X")); err == nil {
		t.Fatal("sửa chéo công ty phải 404")
	} else {
		wantErr(t, err, 404, "NOT_FOUND")
	}
	if _, err := svc.UpdateTodo(ctxA1, aA1, id1, omap.Of("version", 2.0, "title", "A1")); err == nil {
		t.Fatal("version cũ phải 409")
	} else {
		wantErr(t, err, 409, "VERSION_CONFLICT")
	}
	before, err := svc.UpdateTodo(ctxA1, aA1, id1, omap.Of("version", 1.0, "title", "A1", "note", "", "dueDate", nil, "priority", "med", "done", false))
	if err != nil {
		t.Fatal(err)
	}
	if before.Val("version") != int64(1) || before.Val("updatedAt") != "2026-12-29T02:00:00Z" || before.Val("doneAt") != nil {
		t.Errorf("no-op = %v", before)
	}
	done, err := svc.UpdateTodo(ctxA1, aA1, id1, omap.Of("version", 1.0, "done", true))
	if err != nil {
		t.Fatal(err)
	}
	if done.Val("version") != int64(2) || done.Val("done") != true || done.Val("doneAt") != "2026-12-29T02:00:00Z" {
		t.Errorf("done = %v", done)
	}
	// status done / open lọc đúng.
	if p, _ := svc.ListTodos(ctxA1, aA1, "done", "10", ""); len(jsval.AsArray(p.Val("items"))) != 1 {
		t.Errorf("done list = %v", p)
	}
	if p, _ := svc.ListTodos(ctxA1, aA1, "open", "10", ""); len(jsval.AsArray(p.Val("items"))) != 2 {
		t.Errorf("open list = %v", p)
	}
	reopen, err := svc.UpdateTodo(ctxA1, aA1, id1, omap.Of("version", 2.0, "done", false))
	if err != nil {
		t.Fatal(err)
	}
	if reopen.Val("version") != int64(3) || reopen.Val("doneAt") != nil {
		t.Errorf("reopen = %v", reopen)
	}

	// Xoá: chéo chủ 404; version sai 409; đúng thì xoá cứng.
	if _, err := svc.DeleteTodo(ctxA2, aA2, id1, "3"); err == nil {
		t.Fatal("xoá chéo chủ phải 404")
	} else {
		wantErr(t, err, 404, "NOT_FOUND")
	}
	if _, err := svc.DeleteTodo(ctxA1, aA1, id1, "2"); err == nil {
		t.Fatal("xoá version cũ phải 409")
	} else {
		wantErr(t, err, 409, "VERSION_CONFLICT")
	}
	if out, err := svc.DeleteTodo(ctxA1, aA1, id1, "3"); err != nil || out.Val("deleted") != true {
		t.Fatalf("xoá = %v (%v)", out, err)
	}
	if _, err := svc.DeleteTodo(ctxA1, aA1, id1, "3"); err == nil {
		t.Fatal("xoá lại phải 404")
	} else {
		wantErr(t, err, 404, "NOT_FOUND")
	}
}

func TestTodosDBBigIDAndConstraints(t *testing.T) {
	svc, _, pool := dbHelper(t, nil)
	ct, u := newUUID(t), newUUID(t)
	ctx, a := testCtx(ct, u)
	bg := context.Background()

	// Đặt sequence vượt giới hạn Number của JS để kiểm id trả về là chuỗi chính xác.
	const bigID = int64(9007199254740993) // 2^53 + 1
	t.Cleanup(func() {
		_, _ = pool.Exec(bg, `select setval(pg_get_serial_sequence('workbench_personal_tasks','id'),
			greatest(coalesce((select max(id) from workbench_personal_tasks), 0), 1),
			coalesce((select max(id) from workbench_personal_tasks), 0) > 0)`)
	})
	cleanupCompanies(t, pool, ct)
	if _, err := pool.Exec(bg, `select setval(pg_get_serial_sequence('workbench_personal_tasks','id'), $1::bigint, true)`, bigID-1); err != nil {
		t.Fatal(err)
	}
	created := createTodo(t, svc, ctx, a, omap.Of("title", "ID lớn"))
	if created.Val("id") != "9007199254740993" {
		t.Fatalf("id lớn = %v", created.Val("id"))
	}
	page, err := svc.ListTodos(ctx, a, "open", "10", "")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := omap.MarshalString(page)
	if !strings.Contains(raw, `"id":"9007199254740993"`) {
		t.Fatalf("list làm mất chính xác id lớn: %s", raw)
	}
	updated, err := svc.UpdateTodo(ctx, a, "9007199254740993", omap.Of("version", 1.0, "title", "ID lớn 2"))
	if err != nil {
		t.Fatal(err)
	}
	if updated.Val("id") != "9007199254740993" || updated.Val("version") != int64(2) {
		t.Fatalf("update id lớn = %v", updated)
	}
	if _, err := svc.DeleteTodo(ctx, a, "9007199254740993", "2"); err != nil {
		t.Fatal(err)
	}

	// Ràng buộc database: rỗng/khoảng trắng Unicode, quá dài, priority, done_at, version.
	valid := func(title, note, prio string, done bool, doneAt any, ver int) error {
		q := `insert into workbench_personal_tasks
			(company_id,user_id,title,note,priority,is_done,done_at,version,created_at,updated_at)
			values ($1::uuid,$2::uuid,$3,$4,$5,$6,$7,$8,now(),now())`
		_, err := pool.Exec(bg, q, ct, u, title, note, prio, done, doneAt, ver)
		return err
	}
	for _, c := range []struct {
		name, title, note, prio string
		done                    bool
		doneAt                  any
		ver                     int
	}{
		{"title rỗng", "", "", "med", false, nil, 1},
		{"title khoảng trắng", " \t\n", "", "med", false, nil, 1},
		{"title 301", strings.Repeat("a", 301), "", "med", false, nil, 1},
		{"note 2001", "x", strings.Repeat("a", 2001), "med", false, nil, 1},
		{"priority", "x", "", "urgent", false, nil, 1},
		{"done thiếu mốc", "x", "", "med", true, nil, 1},
		{"mốc khi chưa xong", "x", "", "med", false, time.Now().UTC(), 1},
		{"version 0", "x", "", "med", false, nil, 0},
	} {
		if err := valid(c.title, c.note, c.prio, c.done, c.doneAt, c.ver); err == nil {
			t.Errorf("DB phải từ chối: %s", c.name)
		}
	}
	// CHECK title phải khớp strings.TrimSpace của Go: mọi ký tự unicode.IsSpace đều bị coi là rỗng.
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !unicode.IsSpace(r) {
			continue
		}
		if err := valid(string(r), "", "med", false, nil, 1); err == nil {
			t.Errorf("DB phải từ chối title chỉ gồm U+%04X", r)
		}
	}
	if err := valid(strings.Repeat("ế", 300), strings.Repeat("a", 2000), "high", true, time.Now().UTC(), 1); err != nil {
		t.Errorf("DB từ chối dữ liệu hợp lệ: %v", err)
	}
	if err := valid(" \u3000Việc\u00a0", "", "low", false, nil, 1); err != nil {
		t.Errorf("DB từ chối title có khoảng trắng Unicode ở hai đầu nhưng còn nội dung: %v", err)
	}
}

func TestTodosDBConcurrencyCAS(t *testing.T) {
	svc, _, pool := dbHelper(t, nil)
	ct, u := newUUID(t), newUUID(t)
	cleanupCompanies(t, pool, ct)
	ctx, a := testCtx(ct, u)
	row := createTodo(t, svc, ctx, a, omap.Of("title", "Gốc"))
	id := jsval.Str(row.Val("id"))

	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, title := range []string{"Một", "Hai"} {
		wg.Add(1)
		go func(title string) {
			defer wg.Done()
			gctx, ga := testCtx(ct, u)
			_, err := svc.UpdateTodo(gctx, ga, id, omap.Of("version", 1.0, "title", title))
			errs <- err
		}(title)
	}
	wg.Wait()
	close(errs)
	var ok, conflict int
	for err := range errs {
		if err == nil {
			ok++
			continue
		}
		st, code := codeOf(t, err)
		if st != 409 || code != "VERSION_CONFLICT" {
			t.Fatalf("lỗi đồng thời = %d/%s (%v)", st, code, err)
		}
		conflict++
	}
	if ok != 1 || conflict != 1 {
		t.Fatalf("đồng thời: ok=%d conflict=%d", ok, conflict)
	}
	page, err := svc.ListTodos(ctx, a, "open", "10", "")
	if err != nil {
		t.Fatal(err)
	}
	items := jsval.AsArray(page.Val("items"))
	if len(items) != 1 {
		t.Fatalf("còn %d dòng", len(items))
	}
	got := jsval.AsMap(items[0])
	if got.Val("version") != int64(2) || (got.Val("title") != "Một" && got.Val("title") != "Hai") {
		t.Errorf("bản thắng = %v", got)
	}
}

func TestTodosDBLifecycleSoftRefs(t *testing.T) {
	svc, _, pool := dbHelper(t, nil)
	bg := context.Background()
	tag := strings.ToLower(newUUID(t)[:8])
	ctA, ctB := newUUID(t), newUUID(t)
	var userID string
	if err := pool.QueryRow(bg, `insert into companies(name, code) values ($1, $2) returning id::text`, "ZZ WB "+tag, "zz-wb-"+tag).Scan(&ctA); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(bg, `insert into companies(name, code) values ($1, $2) returning id::text`, "ZZ WB2 "+tag, "zz-wb2-"+tag).Scan(&ctB); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(bg, `insert into users(username, password_hash, role, company_id) values ($1, 'x', 'staff', $2::uuid) returning id::text`,
		"zz_wb_"+tag, ctA).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(bg, `delete from workbench_personal_tasks where company_id in ($1::uuid,$2::uuid)`, ctA, ctB)
		_, _ = pool.Exec(bg, `delete from user_sessions where user_id = $1::uuid`, userID)
		_, _ = pool.Exec(bg, `delete from access_grants where company_id in ($1::uuid,$2::uuid)`, ctA, ctB)
		_, _ = pool.Exec(bg, `delete from users where id = $1::uuid`, userID)
		_, _ = pool.Exec(bg, `delete from companies where id in ($1::uuid,$2::uuid)`, ctA, ctB)
	})

	// Không có FK trên company_id/user_id (chính sách C2/C5 chưa chốt) -> tham chiếu mềm.
	var fks int
	if err := pool.QueryRow(bg, `select count(*) from pg_constraint
		where conrelid = 'public.workbench_personal_tasks'::regclass and contype = 'f'`).Scan(&fks); err != nil {
		t.Fatal(err)
	}
	if fks != 0 {
		t.Fatalf("đang có %d FK trên workbench_personal_tasks (cần chốt C2/C5 trước)", fks)
	}

	ctxA, aA := testCtx(ctA, userID)
	created := createTodo(t, svc, ctxA, aA, omap.Of("title", "Trước khi chuyển công ty"))
	id := jsval.Str(created.Val("id"))

	// Chuyển tài khoản sang công ty B: hàng cũ vẫn ở công ty A, tài khoản ở B không thấy.
	if _, err := pool.Exec(bg, `update users set company_id = $2::uuid where id = $1::uuid`, userID, ctB); err != nil {
		t.Fatal(err)
	}
	ctxB, aB := testCtx(ctB, userID)
	if p, err := svc.ListTodos(ctxB, aB, "open", "10", ""); err != nil || len(jsval.AsArray(p.Val("items"))) != 0 {
		t.Fatalf("sau chuyển công ty, B thấy %v (%v)", p, err)
	}
	var ctRow string
	if err := pool.QueryRow(bg, `select company_id::text from workbench_personal_tasks where id = $1::bigint`, id).Scan(&ctRow); err != nil || ctRow != ctA {
		t.Fatalf("hàng cũ company = %q, muốn %q (%v)", ctRow, ctA, err)
	}

	// Xoá cứng tài khoản hiện tại vẫn chạy (không bị FK chặn), hàng giữ nguyên làm tham chiếu mềm.
	if _, err := pool.Exec(bg, `delete from users where id = $1::uuid`, userID); err != nil {
		t.Fatalf("xoá tài khoản bị chặn: %v", err)
	}
	var n int
	if err := pool.QueryRow(bg, `select count(*)::int from workbench_personal_tasks where id = $1::bigint`, id).Scan(&n); err != nil || n != 1 {
		t.Fatalf("hàng sau khi xoá tài khoản = %d (%v)", n, err)
	}
}

func TestTodosDBCompanyDeleteCleanup(t *testing.T) {
	svc, db, pool := dbHelper(t, nil)
	bg := context.Background()
	tag := strings.ToLower(newUUID(t)[:8])
	ctDel, ctOther := newUUID(t), newUUID(t)
	for _, c := range []struct{ id, name, code string }{
		{ctDel, "ZZ WB DEL " + tag, "zz-wb-del-" + tag},
		{ctOther, "ZZ WB KEEP " + tag, "zz-wb-keep-" + tag},
	} {
		if _, err := pool.Exec(bg, `insert into companies(id, name, code) values ($1::uuid, $2, $3)`, c.id, c.name, c.code); err != nil {
			t.Fatal(err)
		}
	}
	username := "zz_wb_del_" + tag
	var userID string
	if err := pool.QueryRow(bg, `insert into users(username, password_hash, role, company_id) values ($1, 'x', 'staff', $2::uuid) returning id::text`,
		username, ctDel).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(bg, `delete from workbench_personal_tasks where company_id in ($1::uuid,$2::uuid)`, ctDel, ctOther)
		_, _ = pool.Exec(bg, `delete from user_sessions where user_id = $1::uuid`, userID)
		_, _ = pool.Exec(bg, `delete from users where username = $1`, username)
		_, _ = pool.Exec(bg, `delete from companies where id in ($1::uuid,$2::uuid)`, ctDel, ctOther)
	})
	ctx, a := testCtx(ctDel, userID)
	createTodo(t, svc, ctx, a, omap.Of("title", "Việc của công ty sắp xoá"))

	// Xoá công ty qua service thật: tenantTablesOrder phải dọn wb_viec_ca_nhan trước khi xoá users/công ty.
	companiesSvc := companies.New(companies.Deps{DB: db})
	super := &actor.Actor{U: "zz_wb_super_" + tag, R: "super", CT: ctOther}
	supCtx := tenant.With(bg, tenant.Ctx{Role: "super", CongTyID: ctOther})
	if _, err := companiesSvc.DeleteCongTy(supCtx, super, ctDel); err != nil {
		t.Fatalf("xoá công ty: %v", err)
	}
	var tasks, users, cts int
	if err := pool.QueryRow(bg, `select
		(select count(*)::int from workbench_personal_tasks where company_id = $1::uuid),
		(select count(*)::int from users where id = $2::uuid),
		(select count(*)::int from companies where id = $1::uuid)`, ctDel, userID).Scan(&tasks, &users, &cts); err != nil {
		t.Fatal(err)
	}
	if tasks != 0 || users != 0 || cts != 0 {
		t.Fatalf("sau xoá công ty còn tasks=%d users=%d companies=%d", tasks, users, cts)
	}
}
