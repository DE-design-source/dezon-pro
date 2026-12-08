package calendar

import (
	"context"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Trên database thử (TEST_DATABASE_URL, đã migrate 0081): sự kiện + khách mời ghi / đọc đúng, và cách ly công ty A / B -
// B không thấy, không sửa / xoá / trả lời được sự kiện của A; không mời được tài khoản công ty khác; người, lịch bận chỉ trong công ty.
func TestCachLyCongTyDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !strings.Contains(url, "test") {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	bg := context.Background()
	ns := database.Opt{NoScope: true}
	ins := func(tbl string, row *omap.Map) *omap.Map {
		t.Helper()
		rows, err := db.InsertOne(bg, tbl, row, ns)
		if err != nil {
			t.Fatalf("thêm %s: %v", tbl, err)
		}
		return rows[0]
	}
	tag := strconv.FormatInt(time.Now().UnixNano()%1e9, 36)
	mkCo := func(ten string) string {
		return jsval.S(ins("cong_ty", omap.Of("ten", "ZZ_lich "+ten, "ma", "ZZLICH"+ten+tag)).Val("id"))
	}
	coA, coB := mkCo("A"), mkCo("B")
	t.Cleanup(func() {
		for _, id := range []string{coA, coB} {
			f := database.Eq("cong_ty_id", id)
			_, _ = db.Remove(bg, tblEvent, f, ns) // khách xoá dây chuyền
			_, _ = db.Remove(bg, "users", f, ns)
			_, _ = db.Remove(bg, "cong_ty", database.Eq("id", id), ns)
		}
	})
	mkUser := func(co, name string) string {
		return jsval.S(ins("users", omap.Of("username", "zz-lich-"+tag+"-"+name, "ho_ten", "ZZ "+name, "password_hash", "x",
			"role", "staff", "active", true, "cong_ty_id", co, "email", name+"@zz.vn")).Val("id"))
	}
	a1, a2, b1 := mkUser(coA, "a1"), mkUser(coA, "a2"), mkUser(coB, "b1")
	mk := func(uid, co string) (*actor.Actor, context.Context) {
		return &actor.Actor{UID: uid, U: "zz", R: "staff", CT: co},
			tenant.With(bg, tenant.Ctx{UID: uid, Role: "staff", CongTyID: co})
	}
	actA1, ctxA1 := mk(a1, coA)
	actA2, ctxA2 := mk(a2, coA)
	actB1, ctxB1 := mk(b1, coB)
	clock := time.Now()
	s := New(Deps{DB: db, Access: fakeAccess{}, Now: func() time.Time { clock = clock.Add(time.Second); return clock }})

	if _, err := s.CreateEvent(ctxA1, actA1, evBody("guests", []any{omap.Of("userId", b1)})); status(err) != 400 ||
		err.Error() != "Khách mời không thuộc công ty" {
		t.Errorf("mời tài khoản công ty khác: %v", err)
	}
	ev, err := s.CreateEvent(ctxA1, actA1, evBody("title", "ZZ họp", "recur", "weekly", "meet", "google", "meetUrl", "https://meet.google.com/zz",
		"guests", []any{omap.Of("userId", a2), omap.Of("name", "ZZ ngoài", "email", "ngoai@zz.vn")}))
	if err != nil {
		t.Fatal(err)
	}
	id, _ := ev.Val("id").(float64)
	if id == 0 || ev.Val("date") != "2026-09-22" || ev.Val("createdByName") != "ZZ a1" || len(ev.Val("guests").([]any)) != 2 ||
		ev.Val("updatedAt") == "" || ev.Val("meetUrl") != "https://meet.google.com/zz" ||
		len(ev.Val("attachments").([]any)) != 0 {
		t.Fatalf("tạo: %v", ev)
	}
	if n := len(eventsOf(t, s, ctxA2, actA2, "2026-09-20", "2026-10-03")); n != 2 {
		t.Errorf("khách A2 thấy 2 lần lặp, có %d", n)
	}
	if n := len(eventsOf(t, s, ctxB1, actB1, "2026-09-20", "2026-10-03")); n != 0 {
		t.Errorf("B thấy %d sự kiện của A", n)
	}
	if _, err := s.UpdateEvent(ctxB1, actB1, id, omap.Of("title", "B sửa")); status(err) != 404 {
		t.Errorf("B sửa: %v", err)
	}
	if _, err := s.DeleteEvent(ctxB1, actB1, id); status(err) != 404 {
		t.Errorf("B xoá: %v", err)
	}
	if _, err := s.Respond(ctxB1, actB1, id, "yes"); status(err) != 404 {
		t.Errorf("B trả lời: %v", err)
	}
	if r, err := s.Busy(ctxB1, actB1, "2026-09-20", "2026-10-03", []string{a1, a2}); err != nil || len(r.Val("busy").([]any)) != 0 {
		t.Errorf("B xem lịch bận của A: %v %v", r, err)
	}
	p, err := s.People(ctxB1, actB1)
	if js, _ := omap.MarshalString(p); err != nil || strings.Contains(js, a1) || !strings.Contains(js, b1) {
		t.Errorf("người của B: %s %v", js, err)
	}

	if r, err := s.Respond(ctxA2, actA2, id, "yes"); err != nil || r.Val("myResponse") != "yes" {
		t.Fatalf("A2 trả lời: %v %v", r, err)
	}
	if r, err := s.Busy(ctxA1, actA1, "2026-09-20", "2026-09-26", []string{a2}); err != nil || len(r.Val("busy").([]any)) != 1 {
		t.Errorf("lịch bận A2: %v %v", r, err)
	}
	up, err := s.UpdateEvent(ctxA1, actA1, id, omap.Of("title", "ZZ họp 2", "version", ev.Val("updatedAt"),
		"guests", []any{omap.Of("userId", a2)},
		"attachments", []any{omap.Of("name", "ZZ bản vẽ.pdf", "url", "/files/docs/1-zz.pdf", "size", 2048.0), omap.Of("name", "ZZ ảnh", "url", "/files/sp/zz.png")}))
	if err != nil {
		t.Fatal(err)
	}
	if gs := up.Val("guests").([]any); up.Val("title") != "ZZ họp 2" || len(gs) != 1 || gs[0].(*omap.Map).Val("response") != "yes" {
		t.Errorf("sửa: %v", up)
	}
	if js, _ := omap.MarshalString(omap.Of("a", eventsOf(t, s, ctxA2, actA2, "2026-09-20", "2026-09-26")[0].Val("attachments"))); js !=
		`{"a":[{"name":"ZZ bản vẽ.pdf","url":"/files/docs/1-zz.pdf","size":2048},{"name":"ZZ ảnh","url":"/files/sp/zz.png","size":null}]}` {
		t.Errorf("tệp đính kèm đọc lại từ database: %s", js)
	}
	if _, err := s.UpdateEvent(ctxA1, actA1, id, omap.Of("attachments", []any{omap.Of("name", "x", "url", "https://x.vn/a.pdf")})); status(err) != 400 {
		t.Errorf("link ngoài: %v", err)
	}
	if _, err := s.UpdateEvent(ctxA1, actA1, id, omap.Of("title", "x", "version", ev.Val("updatedAt"))); status(err) != 409 {
		t.Errorf("version cũ: %v", err)
	}
	if _, err := s.UpdateEvent(ctxA2, actA2, id, omap.Of("title", "x")); status(err) != 403 {
		t.Errorf("khách sửa: %v", err)
	}
	if _, err := s.DeleteEvent(ctxA1, actA1, id); err != nil {
		t.Fatal(err)
	}
	if rows, err := db.Select(bg, tblGuest, database.SelectOpt{Filter: database.Eq("su_kien_id", id), NoScope: true}); err != nil || len(rows) != 0 {
		t.Errorf("khách còn sau khi xoá: %v %v", rows, err)
	}
}
