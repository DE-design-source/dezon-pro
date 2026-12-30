package notifications

import (
	"context"
	"os"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// uidRepo: ghi lại uid service truyền xuống cho bốn hàm đọc / đánh dấu thông báo của chính người dùng.
type uidRepo struct {
	Repository
	uids []any
}

func (r *uidRepo) UnreadIDs(_ context.Context, uid any) ([]*omap.Map, error) {
	r.uids = append(r.uids, uid)
	return nil, nil
}
func (r *uidRepo) ListByUser(_ context.Context, uid any, _ int) ([]*omap.Map, error) {
	r.uids = append(r.uids, uid)
	return nil, nil
}
func (r *uidRepo) MarkRead(_ context.Context, _, uid any) error {
	r.uids = append(r.uids, uid)
	return nil
}
func (r *uidRepo) MarkAllRead(_ context.Context, uid any) error {
	r.uids = append(r.uids, uid)
	return nil
}

// Chuông luôn hỏi theo người đang đăng nhập, không theo công ty "xem như" hay uid nào khác.
func TestOwnNotifUsesActorUID(t *testing.T) {
	repo := &uidRepo{}
	s := &Service{repo: repo}
	a := &actor.Actor{UID: "sup", R: "super", CT: "ct-decox"}
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "sup", Role: "super", CongTyID: "ct-decox", ViewAs: "ct-khac"})
	if _, err := s.NotifCount(ctx, a); err != nil {
		t.Fatal(err)
	}
	if _, err := s.NotifList(ctx, a, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.NotifRead(ctx, a, 1.0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.NotifReadAll(ctx, a); err != nil {
		t.Fatal(err)
	}
	if len(repo.uids) != 4 {
		t.Fatalf("muốn 4 lần gọi kho, được %d", len(repo.uids))
	}
	for i, u := range repo.uids {
		if u != "sup" {
			t.Errorf("lần %d: uid = %v, muốn uid của người đăng nhập", i, u)
		}
	}
}

// Thông báo gửi cho super từ công ty khác hiện trong chuông của super (super đang ở công ty của mình);
// người khác không đọc / đánh dấu được thông báo đó.
func TestCrossCompanyNotifDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !strings.Contains(url, "/qspro_gotest") {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(func() { db.Close() })
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	bg := context.Background()
	const ctSub = "(select id from companies where code like 'zz-notifcross%')"
	sweep := func() {
		for _, q := range []string{
			"delete from notifications where company_id in " + ctSub +
				" or user_id in (select id from users where username like 'zz_notifcross%')",
			"delete from users where username like 'zz_notifcross%'",
			"delete from companies where code like 'zz-notifcross%'",
		} {
			if _, err := pool.Exec(bg, q); err != nil {
				t.Errorf("dọn dữ liệu thử: %v", err)
			}
		}
	}
	sweep()
	t.Cleanup(sweep)

	no := database.Opt{NoScope: true}
	mkCt := func(ma string) any {
		r, err := db.InsertOne(bg, "cong_ty", omap.Of("ten", "ZZ_notifcross "+ma, "ma", ma), no)
		if err != nil {
			t.Fatal(err)
		}
		return r[0].Val("id")
	}
	ct1, ct2 := mkCt("zz-notifcross-1"), mkCt("zz-notifcross-2")
	type who struct {
		a   *actor.Actor
		ctx context.Context
	}
	mk := func(name, role string, ct any) who {
		r, err := db.InsertOne(bg, "users", omap.Of("username", "zz_notifcross_"+name, "password_hash", "x",
			"role", role, "active", true, "cong_ty_id", ct), no)
		if err != nil {
			t.Fatal(err)
		}
		uid := r[0].Val("id")
		return who{&actor.Actor{UID: uid, U: "zz_notifcross_" + name, R: role, CT: ct},
			tenant.With(bg, tenant.Ctx{UID: uid, Role: role, CongTyID: ct})}
	}
	SU := mk("sup", "super", ct1)
	ST := mk("stf", "staff", ct2)
	AD := mk("adm", "admin", ct2)
	s := New(Deps{DB: db})

	// người gửi ở công ty 2 báo cho super (thuộc công ty 1) và cho admin công ty 2
	s.Notify(ST.ctx, SU.a.UID, "zz", "ZZ cho super", "b", nil)
	s.Notify(ST.ctx, AD.a.UID, "zz", "ZZ cho admin", "b", nil)
	rows, err := db.Select(bg, "notifications", database.SelectOpt{Filter: database.Eq("user_id", SU.a.UID), NoScope: true})
	if err != nil || len(rows) != 1 {
		t.Fatalf("thông báo cho super: %v %v", rows, err)
	}
	if jsval.ToString(rows[0].Val("cong_ty_id")) != jsval.ToString(ct2) {
		t.Fatalf("thông báo phải mang công ty người gửi, được %v", rows[0].Val("cong_ty_id"))
	}
	supNotif := rows[0].Val("id")

	countOf := func(w who) float64 {
		t.Helper()
		r, err := s.NotifCount(w.ctx, w.a)
		if err != nil {
			t.Fatal(err)
		}
		return jsval.Num0(r.Val("unread"))
	}
	titles := func(w who) string {
		t.Helper()
		l, err := s.NotifList(w.ctx, w.a, nil)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, x := range l {
			out = append(out, jsval.AsString(jsval.Get(x, "title")))
		}
		return strings.Join(out, ",")
	}

	if got := titles(SU); got != "ZZ cho super" {
		t.Errorf("chuông super (công ty 1) phải thấy thông báo từ công ty 2, được %q", got)
	}
	if got := countOf(SU); got != 1 {
		t.Errorf("super chưa đọc = %v, muốn 1", got)
	}
	// super đang "xem như" công ty khác vẫn thấy thông báo của mình
	vSU := who{SU.a, tenant.With(bg, tenant.Ctx{UID: SU.a.UID, Role: "super", CongTyID: ct1, ViewAs: ct2})}
	if got := titles(vSU); got != "ZZ cho super" {
		t.Errorf("super xem như công ty 2: được %q", got)
	}
	// người khác cùng công ty với dòng thông báo không thấy thông báo của super
	if got := titles(ST); got != "" {
		t.Errorf("staff không được thấy thông báo người khác, được %q", got)
	}
	if got := titles(AD); got != "ZZ cho admin" {
		t.Errorf("admin chỉ thấy thông báo của mình, được %q", got)
	}

	// người khác không đánh dấu được thông báo của super
	if _, err := s.NotifRead(AD.ctx, AD.a, supNotif); err != nil {
		t.Fatal(err)
	}
	if _, err := s.NotifReadAll(ST.ctx, ST.a); err != nil {
		t.Fatal(err)
	}
	if _, err := s.NotifReadAll(AD.ctx, AD.a); err != nil {
		t.Fatal(err)
	}
	if got := countOf(SU); got != 1 {
		t.Errorf("người khác đã đánh dấu được thông báo của super: chưa đọc = %v", got)
	}
	// super đánh dấu được thông báo của mình dù dòng thuộc công ty khác
	if _, err := s.NotifRead(SU.ctx, SU.a, supNotif); err != nil {
		t.Fatal(err)
	}
	if got := countOf(SU); got != 0 {
		t.Errorf("super đánh dấu đã đọc không ăn: chưa đọc = %v", got)
	}
	s.Notify(ST.ctx, SU.a.UID, "zz", "ZZ thứ hai", "b", nil)
	if _, err := s.NotifReadAll(SU.ctx, SU.a); err != nil {
		t.Fatal(err)
	}
	if got := countOf(SU); got != 0 {
		t.Errorf("super đánh dấu tất cả không ăn: chưa đọc = %v", got)
	}
}

// Đếm và đánh dấu theo loại + ref_id: chỉ dòng của chính người nhận, đúng loại, đúng ref.
func TestUnreadByRefDB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !strings.Contains(url, "/qspro_gotest") {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(func() { db.Close() })
	pool, err := db.Pool()
	if err != nil {
		t.Fatal(err)
	}
	const u1, u2 = "00000000-0000-4000-8000-0000000a7101", "00000000-0000-4000-8000-0000000a7102"
	bg := context.Background()
	sweep := func() {
		for _, q := range []string{"delete from notifications where user_id in ('" + u1 + "','" + u2 + "')", "delete from users where id in ('" + u1 + "','" + u2 + "')"} {
			if _, err := pool.Exec(bg, q); err != nil {
				t.Fatal(err)
			}
		}
	}
	sweep()
	t.Cleanup(sweep)
	if _, err := pool.Exec(bg, "insert into users (id, username, password_hash, role) values ($1, 'zz_unread1', 'x', 'super'), ($2, 'zz_unread2', 'x', 'super')", u1, u2); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(bg, `insert into notifications (user_id, kind, ref_id) values
		($1,'k1','7'), ($1,'k1','7'), ($1,'k1','8'), ($1,'k2','9'), ($2,'k1','7')`, u1, u2); err != nil {
		t.Fatal(err)
	}
	s := New(Deps{DB: db})
	want := func(uid, kind string, n int) {
		t.Helper()
		if refs, err := s.UnreadRefs(bg, uid, kind); err != nil || len(refs) != n {
			t.Errorf("%s %s: %v %v, muốn %d", uid, kind, refs, err, n)
		}
	}
	want(u1, "k1", 2)
	if err := s.ReadByRef(bg, u1, "k1", "7"); err != nil {
		t.Fatal(err)
	}
	want(u1, "k1", 1)
	want(u1, "k2", 1)
	want(u2, "k1", 1)
}
