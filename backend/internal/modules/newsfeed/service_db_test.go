package newsfeed

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"qspro-backend/internal/config"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

type dbEnv struct {
	t     *testing.T
	db    *database.DB
	pool  *pgxpool.Pool
	coA   string
	coB   string
	a1    string
	a2    string
	b1    string
	actA1 *actor.Actor
	actA2 *actor.Actor
	actB1 *actor.Actor
	ctxA1 context.Context
	ctxA2 context.Context
	ctxB1 context.Context
	svc   *Service
	tag   string
}

const (
	testSidA1 = "11111111-1111-4111-8111-111111111111"
	testSidA2 = "22222222-2222-4222-8222-222222222222"
	testSidB1 = "33333333-3333-4333-8333-333333333333"
)

type testMediaSessions map[string]string

func (s testMediaSessions) SessionAlive(_ context.Context, uid, sid string) (bool, error) {
	return s[uid] == sid, nil
}

func setupDB(t *testing.T) *dbEnv {
	t.Helper()
	raw := os.Getenv("TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	lower := strings.ToLower(raw)
	if !strings.Contains(lower, "test") && !strings.Contains(lower, "tmp") {
		t.Fatalf("TEST_DATABASE_URL phải trỏ tới database thử (tên chứa test/tmp)")
	}
	if dbu := os.Getenv("DATABASE_URL"); dbu != "" && dbu == raw {
		t.Fatal("TEST_DATABASE_URL trùng DATABASE_URL")
	}
	db := database.New(database.Config{URL: raw})
	t.Cleanup(db.Close)
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	bg := context.Background()
	var ready bool
	if err := pool.QueryRow(bg, `select to_regclass('public.social_posts') is not null and to_regclass('public.social_idempotency') is not null`).Scan(&ready); err != nil {
		t.Fatal(err)
	}
	if !ready {
		t.Fatal("database thử chưa migrate 0125_newsfeed")
	}
	e := &dbEnv{t: t, db: db, pool: pool, tag: fmt.Sprintf("zz-nf-%d", time.Now().UnixNano())}
	one := func(q string, args ...any) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(bg, q, args...).Scan(&id); err != nil {
			t.Fatalf("truy vấn thử: %v", err)
		}
		return id
	}
	e.coA = one(`insert into companies(name, code) values ($1, $2) returning id::text`, "ZZ_NF A", e.tag+"a")
	e.coB = one(`insert into companies(name, code) values ($1, $2) returning id::text`, "ZZ_NF B", e.tag+"b")
	t.Cleanup(func() {
		_, _ = pool.Exec(bg, `delete from companies where id in ($1::uuid, $2::uuid)`, e.coA, e.coB)
		_, _ = pool.Exec(bg, `delete from users where username like $1 || '%'`, e.tag)
	})
	mkUser := func(co, name string) string {
		return one(`insert into users(username, full_name, password_hash, role, is_active, company_id)
			values ($1, $2, 'x', 'staff', true, $3::uuid) returning id::text`, e.tag+"-"+name, "ZZ "+name, co)
	}
	e.a1, e.a2, e.b1 = mkUser(e.coA, "a1"), mkUser(e.coA, "a2"), mkUser(e.coB, "b1")
	mkAct := func(uid, co, name, sid string) (*actor.Actor, context.Context) {
		return &actor.Actor{UID: uid, U: name, R: "staff", CT: co, SID: sid},
			tenant.With(bg, tenant.Ctx{UID: uid, Role: "staff", CongTyID: co})
	}
	e.actA1, e.ctxA1 = mkAct(e.a1, e.coA, e.tag+"-a1", testSidA1)
	e.actA2, e.ctxA2 = mkAct(e.a2, e.coA, e.tag+"-a2", testSidA2)
	e.actB1, e.ctxB1 = mkAct(e.b1, e.coB, e.tag+"-b1", testSidB1)
	acc := fakeAccess{
		e.a1: {"view", "create", "edit", "delete"},
		e.a2: {"view", "create", "edit", "delete"},
		e.b1: {"view", "create", "edit", "delete"},
	}
	e.svc = New(Deps{DB: db, Cfg: &config.Config{AuthSecret: "bi-mat-test", NewsfeedTenants: []string{e.coA, e.coB}}, Access: acc,
		Sessions: testMediaSessions{e.a1: testSidA1, e.a2: testSidA2, e.b1: testSidB1}})
	return e
}

func postOf(t *testing.T, res *omap.Map) *omap.Map {
	t.Helper()
	p, ok := res.Val("post").(*omap.Map)
	if !ok || p == nil || jsval.Str(p.Val("id")) == "" {
		t.Fatalf("kết quả thiếu post: %v", res)
	}
	return p
}

func postBody(marker string, extra ...any) *omap.Map {
	b := omap.Of("kind", "post", "body", marker, "audience", omap.Of("type", "company"),
		"mediaIds", []any{}, "clientRequestId", marker+"-req")
	for i := 0; i+1 < len(extra); i += 2 {
		b.Set(extra[i].(string), extra[i+1])
	}
	return b
}

func TestPostsTenantACLDB(t *testing.T) {
	e := setupDB(t)
	marker := e.tag + " post A"
	// client gửi company/author giả: phải bị bỏ qua, server lấy từ actor/tenant.
	b := postBody(marker, "cong_ty_id", e.coB, "companyId", e.coB, "authorId", e.b1, "nguoi_tao_id", e.b1)
	res, err := e.svc.CreatePost(e.ctxA1, e.actA1, b)
	if err != nil {
		t.Fatal(err)
	}
	p := postOf(t, res)
	id := jsval.ToNumber(p.Val("id"))
	if p.Val("author").(*omap.Map).Val("id") != e.a1 || p.Val("audience").(*omap.Map).Val("type") != "company" {
		t.Errorf("bài tạo ra sai tác giả/phạm vi: %v", p)
	}
	var co, author string
	if err := e.pool.QueryRow(context.Background(), `select company_id::text, author_id::text from social_posts where id = $1`, int64(id)).Scan(&co, &author); err != nil {
		t.Fatal(err)
	}
	if co != e.coA || author != e.a1 {
		t.Errorf("DB company=%s author=%s, muốn %s / %s", co, author, e.coA, e.a1)
	}
	// cùng công ty, người khác xem được nhưng không sửa/xoá được
	if _, err := e.svc.GetPost(e.ctxA2, e.actA2, id); err != nil {
		t.Errorf("A2 xem bài A1: %v", err)
	}
	if _, err := e.svc.UpdatePost(e.ctxA2, e.actA2, id, omap.Of("version", 1.0, "body", "hack")); statusOf(err) != 403 {
		t.Errorf("A2 sửa bài A1 phải 403: %v", err)
	}
	if _, err := e.svc.DeletePost(e.ctxA2, e.actA2, id); statusOf(err) != 403 {
		t.Errorf("A2 xoá bài A1 phải 403: %v", err)
	}
	// công ty B không thấy/sửa/xoá, kể cả đoán id; list B rỗng
	if _, err := e.svc.GetPost(e.ctxB1, e.actB1, id); statusOf(err) != 404 {
		t.Errorf("B xem bài A phải 404: %v", err)
	}
	if _, err := e.svc.UpdatePost(e.ctxB1, e.actB1, id, omap.Of("version", 1.0, "body", "hack")); statusOf(err) != 404 {
		t.Errorf("B sửa bài A phải 404: %v", err)
	}
	if _, err := e.svc.DeletePost(e.ctxB1, e.actB1, id); statusOf(err) != 404 {
		t.Errorf("B xoá bài A phải 404: %v", err)
	}
	listB, err := e.svc.ListPosts(e.ctxB1, e.actB1, "", "")
	if err != nil || len(listB.Val("posts").([]any)) != 0 {
		t.Errorf("list B phải rỗng: %v %v", listB, err)
	}
	// cursor của A dùng ở B -> 400 (cần ít nhất 2 bài của A để có nextCursor)
	if _, err := e.svc.CreatePost(e.ctxA1, e.actA1, postBody(e.tag+" post A2")); err != nil {
		t.Fatal(err)
	}
	listA, err := e.svc.ListPosts(e.ctxA1, e.actA1, "", "1")
	if err != nil || listA.Val("nextCursor") == nil {
		t.Fatalf("list A cần nextCursor: %v %v", listA, err)
	}
	if _, err := e.svc.ListPosts(e.ctxB1, e.actB1, jsval.Str(listA.Val("nextCursor")), ""); statusOf(err) != 400 {
		t.Errorf("cursor công ty khác phải 400: %v", err)
	}
	// DB tự lọc công ty: tenant B đọc thẳng không thấy
	rows, err := e.db.Select(e.ctxB1, tblPost, database.SelectOpt{Filter: database.Eq("id", id), Limit: 1})
	if err != nil || len(rows) != 0 {
		t.Errorf("DB scope B thấy bài A: %v %v", rows, err)
	}
	// quyền module thiếu -> 403 (không phải 404)
	noPerm := New(Deps{DB: e.db, Cfg: &config.Config{AuthSecret: "x", NewsfeedTenants: []string{e.coA}}, Access: fakeAccess{e.a2: {"view"}}})
	if _, err := noPerm.CreatePost(e.ctxA2, e.actA2, postBody(e.tag+" no perm")); statusOf(err) != 403 {
		t.Errorf("thiếu quyền create phải 403: %v", err)
	}
	// flag tắt -> 403 NEWSFEED_DISABLED
	off := New(Deps{DB: e.db, Cfg: &config.Config{AuthSecret: "x", NewsfeedTenants: []string{e.coA}}, Access: fakeAccess{e.b1: {"view"}}})
	if _, err := off.ListPosts(e.ctxB1, e.actB1, "", ""); statusOf(err) != 403 || codeOf(err) != CodeDisabled {
		t.Errorf("flag tắt công ty B phải 403 NEWSFEED_DISABLED: %v %s", err, codeOf(err))
	}
	// gắn bài công ty A vào nhóm của công ty B: FK tổng hợp từ chối
	var groupB int64
	if err := e.pool.QueryRow(context.Background(), `insert into social_groups(company_id, name) values ($1::uuid, 'ZZ nhóm B') returning id`, e.coB).Scan(&groupB); err != nil {
		t.Fatal(err)
	}
	_, err = e.db.InsertOne(e.ctxA1, tblPost, omap.Of("nguoi_tao_id", e.a1, "ten_nguoi_tao", "A1", "loai", "post", "noi_dung", "zz cross",
		"loai_pham_vi", "group", "pham_vi_id", groupB, "trang_thai", "published", "phien_ban", 1.0))
	if database.CodeOf(err) != "23503" {
		t.Errorf("chèn bài A vào nhóm B phải lỗi FK 23503: %v (%s)", err, database.CodeOf(err))
	}
}

func TestPostsConcurrencyIdempotencyVersionDB(t *testing.T) {
	e := setupDB(t)
	marker := e.tag + " idem"
	body := postBody(marker)
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make([]*omap.Map, 2)
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i], errs[i] = e.svc.CreatePost(e.ctxA1, e.actA1, body)
		}(i)
	}
	close(start)
	wg.Wait()
	for i := 0; i < 2; i++ {
		if errs[i] != nil {
			t.Fatalf("create song song %d: %v", i, errs[i])
		}
	}
	id0 := jsval.Str(postOf(t, results[0]).Val("id"))
	id1 := jsval.Str(postOf(t, results[1]).Val("id"))
	if id0 != id1 {
		t.Fatalf("cùng clientRequestId phải trả cùng bài: %s vs %s", id0, id1)
	}
	var nPost, nIdem int
	if err := e.pool.QueryRow(context.Background(), `select count(*) from social_posts where company_id = $1::uuid and body = $2`, e.coA, marker).Scan(&nPost); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(context.Background(), `select count(*) from social_idempotency where company_id = $1::uuid and client_request_id = $2`, e.coA, marker+"-req").Scan(&nIdem); err != nil {
		t.Fatal(err)
	}
	if nPost != 1 || nIdem != 1 {
		t.Errorf("phải đúng 1 bài + 1 idempotency, có %d / %d", nPost, nIdem)
	}
	// cùng key khác payload -> 409
	diffBody := postBody(marker + " khác")
	diffBody.Set("clientRequestId", marker+"-req")
	if _, err := e.svc.CreatePost(e.ctxA1, e.actA1, diffBody); statusOf(err) != 409 || codeOf(err) != CodeIdem {
		t.Errorf("cùng key khác nội dung phải 409 IDEMPOTENCY_CONFLICT: %v %s", err, codeOf(err))
	}
	// hai người sửa cùng version: một thắng, một 409
	pid := jsval.ToNumber(postOf(t, results[0]).Val("id"))
	var wg2 sync.WaitGroup
	start2 := make(chan struct{})
	uerr := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg2.Add(1)
		go func(i int) {
			defer wg2.Done()
			<-start2
			_, uerr[i] = e.svc.UpdatePost(e.ctxA1, e.actA1, pid, omap.Of("version", 1.0, "body", fmt.Sprintf("%s sửa %d", marker, i)))
		}(i)
	}
	close(start2)
	wg2.Wait()
	okCount, conflict := 0, 0
	for _, err := range uerr {
		if err == nil {
			okCount++
		} else if statusOf(err) == 409 && codeOf(err) == CodeStale {
			conflict++
		} else {
			t.Errorf("lỗi sửa song song không mong đợi: %v", err)
		}
	}
	if okCount != 1 || conflict != 1 {
		t.Errorf("sửa song song: ok=%d conflict=%d", okCount, conflict)
	}
	var ver int
	var finalBody string
	if err := e.pool.QueryRow(context.Background(), `select version, body from social_posts where id = $1`, int64(pid)).Scan(&ver, &finalBody); err != nil {
		t.Fatal(err)
	}
	if ver != 2 || !strings.Contains(finalBody, marker) {
		t.Errorf("sau sửa song song: version=%d body=%q", ver, finalBody)
	}
	// xoá mềm giữ dòng, xoá lặp idempotent, ẩn khỏi đọc/list
	if _, err := e.svc.DeletePost(e.ctxA1, e.actA1, pid); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.DeletePost(e.ctxA1, e.actA1, pid); err != nil {
		t.Errorf("xoá lặp phải idempotent: %v", err)
	}
	if _, err := e.svc.GetPost(e.ctxA1, e.actA1, pid); statusOf(err) != 404 {
		t.Errorf("bài đã xoá phải 404: %v", err)
	}
	if err := e.pool.QueryRow(context.Background(), `select version from social_posts where id = $1 and deleted_at is not null`, int64(pid)).Scan(&ver); err != nil {
		t.Errorf("bài xoá mềm phải còn dòng: %v", err)
	}
	if ver != 3 {
		t.Errorf("version sau xoá = %d, muốn 3", ver)
	}
}

func TestPostsPaginationDB(t *testing.T) {
	e := setupDB(t)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	now := base
	svc := New(Deps{DB: e.db, Cfg: &config.Config{AuthSecret: "bi-mat-test", NewsfeedTenants: []string{e.coA}},
		Access: fakeAccess{e.a1: {"view", "create"}}, Now: func() time.Time { now = now.Add(time.Second); return now }})
	for i := 0; i < 3; i++ {
		if _, err := svc.CreatePost(e.ctxA1, e.actA1, postBody(fmt.Sprintf("%s page %d", e.tag, i))); err != nil {
			t.Fatal(err)
		}
	}
	seen := map[string]bool{}
	cursor := ""
	pages := 0
	for {
		res, err := svc.ListPosts(e.ctxA1, e.actA1, cursor, "2")
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range res.Val("posts").([]any) {
			id := jsval.Str(x.(*omap.Map).Val("id"))
			if seen[id] {
				t.Fatalf("trùng bài %s giữa các trang", id)
			}
			seen[id] = true
		}
		pages++
		nc := res.Val("nextCursor")
		if nc == nil {
			break
		}
		cursor = jsval.Str(nc)
		if pages > 5 {
			t.Fatal("lặp cursor")
		}
	}
	if len(seen) != 3 || pages != 2 {
		t.Errorf("phân trang: %d bài, %d trang", len(seen), pages)
	}
	if _, err := svc.ListPosts(e.ctxA1, e.actA1, "bad.cursor", ""); statusOf(err) != 400 {
		t.Errorf("cursor hỏng phải 400: %v", err)
	}
}

func TestChildTenantMappingsDB(t *testing.T) {
	e := setupDB(t)
	bg := context.Background()
	var groupA, groupB int64
	if err := e.pool.QueryRow(bg, `insert into social_groups(company_id, name) values ($1::uuid, 'ZZ nhóm A') returning id`, e.coA).Scan(&groupA); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(bg, `insert into social_groups(company_id, name) values ($1::uuid, 'ZZ nhóm B') returning id`, e.coB).Scan(&groupB); err != nil {
		t.Fatal(err)
	}
	// Chèn thành viên vào nhóm B trong ngữ cảnh công ty A: lớp dữ liệu phải từ chối (parent khác công ty).
	_, err := e.db.InsertOne(e.ctxA1, "nf_thanh_vien_nhom", omap.Of("nhom_id", groupB, "tai_khoan_id", e.a1, "vai_tro", "member", "trang_thai", "active"))
	if err == nil {
		t.Error("chèn thành viên công ty A vào nhóm B phải bị từ chối")
	}
	if _, err := e.db.InsertOne(e.ctxA1, "nf_thanh_vien_nhom", omap.Of("nhom_id", groupA, "tai_khoan_id", e.a1, "vai_tro", "owner", "trang_thai", "active")); err != nil {
		t.Fatalf("chèn thành viên nhóm A: %v", err)
	}
	// Công ty B không đọc được thành viên nhóm A.
	rows, err := e.db.Select(e.ctxB1, "nf_thanh_vien_nhom", database.SelectOpt{Filter: database.Eq("nhom_id", groupA)})
	if err != nil || len(rows) != 0 {
		t.Errorf("B đọc thành viên nhóm A: %v %v", rows, err)
	}
}
