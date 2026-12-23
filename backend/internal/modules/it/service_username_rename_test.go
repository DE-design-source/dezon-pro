package it

import (
	"context"
	"errors"
	"os"
	"regexp"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// ---- phần đổi tên đăng nhập của repo giả ----

func (f *fakeRepo) ScanTicketUsers(ctx context.Context) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for i := float64(1); i < f.nextID; i++ {
		if r, ok := f.tickets[i]; ok {
			out = append(out, omap.Of("id", r.Val("id"), "vai_tro", r.Val("vai_tro")))
		}
	}
	return out, nil
}
func (f *fakeRepo) RenameRequester(ctx context.Context, oldName, newName string) error {
	for _, r := range f.tickets {
		if jsval.Str(r.Val("nguoi_yeu_cau_tk")) == oldName {
			r.Set("nguoi_yeu_cau_tk", newName)
		}
	}
	return nil
}
func (f *fakeRepo) RenameCreator(ctx context.Context, oldName, newName string) error {
	for _, r := range f.tickets {
		if jsval.Str(r.Val("tk_nguoi_tao")) == oldName {
			r.Set("tk_nguoi_tao", newName)
		}
	}
	return nil
}
func (f *fakeRepo) RenameCommentAuthor(ctx context.Context, oldName, newName string) error {
	for _, r := range f.comments {
		if jsval.Str(r.Val("tk_nguoi_viet")) == oldName {
			r.Set("tk_nguoi_viet", newName)
		}
	}
	return nil
}

// renameSpy: ghi lại công ty của ngữ cảnh khi repo được gọi; failAt khác rỗng = lỗi ở bước đó.
type renameSpy struct {
	*fakeRepo
	cts    []any
	failAt string
}

func (r *renameSpy) RenameRequester(ctx context.Context, o, n string) error {
	r.cts = append(r.cts, tenant.TenantID(ctx))
	if r.failAt == "requester" {
		return errors.New("lỗi giả")
	}
	return r.fakeRepo.RenameRequester(ctx, o, n)
}
func (r *renameSpy) UpdateTicket(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	r.cts = append(r.cts, tenant.TenantID(ctx))
	if r.failAt == "update" {
		return nil, errors.New("lỗi giả")
	}
	return r.fakeRepo.UpdateTicket(ctx, id, patch)
}

func rolePeople(r *omap.Map) []string {
	out := []string{}
	roles, _ := r.Val("vai_tro").([]any)
	for _, x := range roles {
		m := asMap(x)
		if m == nil {
			continue
		}
		ps, _ := m.Val("people").([]any)
		for _, p := range ps {
			if pm := asMap(p); pm != nil {
				out = append(out, jsval.Str(pm.Val("name"))+"/"+jsval.Str(pm.Val("username")))
			} else {
				out = append(out, jsval.Str(p))
			}
		}
	}
	return out
}

func TestRenameUsername(t *testing.T) {
	f := newFake()
	spy := &renameSpy{fakeRepo: f}
	s := New(Deps{Repo: spy})
	ctx := tenant.With(context.Background(), tenant.Ctx{Role: "super"})
	// yêu cầu 1: người yêu cầu + người liên quan (*omap.Map như khi ghi) + tên ghi tay; yêu cầu 2: jsonb đọc ra map[string]any;
	// yêu cầu 3: không có tên cũ (không được ghi lại)
	f.InsertTicket(ctx, omap.Of("tieu_de", "a", "nguoi_yeu_cau_tk", "dung.old", "tk_nguoi_tao", "dung.old", "cap_nhat", "t0", "vai_tro", []any{
		omap.Of("label", "Xử lý", "people", []any{omap.Of("name", "Dũng", "username", "dung.old"), omap.Of("name", "Lan", "username", "lan.old")}),
		omap.Of("label", "Theo dõi", "people", []any{"Ghi tay"}),
		"rác",
	}))
	f.InsertTicket(ctx, omap.Of("tieu_de", "b", "nguoi_yeu_cau_tk", "lan.old", "vai_tro", []any{
		map[string]any{"label": "Xử lý", "people": []any{map[string]any{"name": "Dũng", "username": " dung.old "}}},
	}))
	f.InsertTicket(ctx, omap.Of("tieu_de", "c", "nguoi_yeu_cau_tk", "dung.older", "vai_tro", []any{
		omap.Of("label", "Xử lý", "people", []any{omap.Of("name", "X", "username", "dung.older")}),
	}))
	f.InsertComment(ctx, omap.Of("yeu_cau_id", float64(1), "tk_nguoi_viet", "dung.old", "noi_dung", "x"))
	f.InsertComment(ctx, omap.Of("yeu_cau_id", float64(1), "tk_nguoi_viet", "lan.old", "noi_dung", "y"))

	if err := s.RenameUsername(ctx, "ct-a", "dung.old", "dung.moi"); err != nil {
		t.Fatal(err)
	}
	t1, t2, t3 := f.tickets[1], f.tickets[2], f.tickets[3]
	if got := jsval.Str(t1.Val("nguoi_yeu_cau_tk")); got != "dung.moi" {
		t.Fatalf("người yêu cầu chưa đổi: %q", got)
	}
	if got := jsval.Str(t1.Val("tk_nguoi_tao")); got != "dung.moi" {
		t.Fatalf("username người tạo (snapshot) chưa đổi: %q", got)
	}
	if got := jsval.Str(t2.Val("nguoi_yeu_cau_tk")); got != "lan.old" {
		t.Fatalf("người yêu cầu khác bị đổi: %q", got)
	}
	if got := rolePeople(t1); len(got) != 3 || got[0] != "Dũng/dung.moi" || got[1] != "Lan/lan.old" || got[2] != "Ghi tay" {
		t.Fatalf("vai trò yêu cầu 1: %v", got)
	}
	if roles, _ := t1.Val("vai_tro").([]any); len(roles) != 3 || roles[2] != "rác" {
		t.Fatalf("phần tử lạ phải giữ nguyên: %v", roles)
	}
	if got := rolePeople(t2); len(got) != 1 || got[0] != "Dũng/dung.moi" {
		t.Fatalf("vai trò yêu cầu 2 (map[string]any, có khoảng trắng): %v", got)
	}
	if got := rolePeople(t3); got[0] != "X/dung.older" || jsval.Str(t3.Val("nguoi_yeu_cau_tk")) != "dung.older" {
		t.Fatalf("tên chỉ trùng phần đầu không được đổi: %v", got)
	}
	if jsval.Str(t1.Val("cap_nhat")) != "t0" {
		t.Fatal("đổi tên không được đổi cap_nhat")
	}
	if a, b := jsval.Str(f.comments[0].Val("tk_nguoi_viet")), jsval.Str(f.comments[1].Val("tk_nguoi_viet")); a != "dung.moi" || b != "lan.old" {
		t.Fatalf("bình luận: %q %q", a, b)
	}
	// chỉ ghi lại yêu cầu có tên cũ trong vai trò (1, 2); mọi lệnh chạy trong ngữ cảnh công ty của tài khoản
	if len(spy.cts) != 3 {
		t.Fatalf("số lần gọi repo: %v", spy.cts)
	}
	for _, ct := range spy.cts {
		if ct != "ct-a" {
			t.Fatalf("ngữ cảnh công ty sai: %v", spy.cts)
		}
	}

	// không làm gì: công ty rỗng, tên trùng, tên rỗng
	spy.cts = nil
	for _, c := range []struct {
		ct   any
		o, n string
	}{{nil, "dung.moi", "x"}, {"", "dung.moi", "x"}, {"ct-a", "dung.moi", " dung.moi "}, {"ct-a", "", "x"}, {"ct-a", "dung.moi", ""}} {
		if err := s.RenameUsername(ctx, c.ct, c.o, c.n); err != nil {
			t.Fatal(err)
		}
	}
	if len(spy.cts) != 0 || jsval.Str(f.tickets[1].Val("nguoi_yeu_cau_tk")) != "dung.moi" {
		t.Fatalf("trường hợp bỏ qua vẫn gọi repo: %v", spy.cts)
	}

	// lỗi ở repo trả lên (nơi gọi huỷ transaction)
	for _, at := range []string{"requester", "update"} {
		spy.failAt = at
		if err := s.RenameUsername(ctx, "ct-a", "dung.moi", "dung.khac"); err == nil {
			t.Fatalf("lỗi ở %s phải trả lên", at)
		}
	}
}

// Trên qspro_gotest (TEST_DATABASE_URL): đổi tên đăng nhập ở công ty A đổi người yêu cầu, người liên quan (jsonb), người viết
// bình luận của A; yêu cầu / bình luận của B có cùng tên không bị đụng (cách ly A / B); lỗi sau đó trong cùng Tx thì quay lui hết.
func TestRenameUsername_DB(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	db := database.New(database.Config{URL: url})
	t.Cleanup(db.Close)
	bg := context.Background()
	t.Cleanup(func() {
		if pool, err := db.Pool(); err == nil {
			_, _ = pool.Exec(bg, `delete from it_tickets where title like 'ZZ\_itrn\_%'`)
		}
	})
	cts, err := db.Select(bg, "cong_ty", database.SelectOpt{Select: "id", Limit: 2, NoScope: true})
	if err != nil || len(cts) < 2 {
		t.Fatalf("database thử cần ít nhất 2 công ty: %v", err)
	}
	ctA, ctB := cts[0].Val("id"), cts[1].Val("id")
	ctxOf := func(ct any) context.Context { return tenant.With(bg, tenant.Ctx{Role: "admin", CongTyID: ct}) }
	const oldU, newU = "zz_itrn_old.zz", "zz_itrn_new.zz"
	seed := func(ct any, title string) float64 {
		ctx := ctxOf(ct)
		rows, err := db.InsertOne(ctx, "it_yeu_cau", omap.Of("tieu_de", title, "nguoi_yeu_cau_tk", oldU, "vai_tro", []any{
			omap.Of("label", "Xử lý", "people", []any{omap.Of("name", "ZZ", "username", oldU), omap.Of("name", "ZZ khác", "username", "zz_itrn_khac")}),
		}))
		if err != nil || len(rows) == 0 {
			t.Fatalf("tạo yêu cầu: %v", err)
		}
		id := jsval.ToNumber(rows[0].Val("id"))
		if _, err := db.InsertOne(ctx, "it_binh_luan", omap.Of("yeu_cau_id", id, "ten_nguoi_viet", "ZZ", "tk_nguoi_viet", oldU, "noi_dung", "zz")); err != nil {
			t.Fatalf("tạo bình luận: %v", err)
		}
		return id
	}
	idA, idB := seed(ctA, "ZZ_itrn_A"), seed(ctB, "ZZ_itrn_B")
	s := New(Deps{DB: db})
	check := func(ct any, id float64, want string) {
		t.Helper()
		ctx := ctxOf(ct)
		rows, err := db.Select(ctx, "it_yeu_cau", database.SelectOpt{Filter: database.Eq("id", id)})
		if err != nil || len(rows) != 1 {
			t.Fatalf("đọc yêu cầu %v: %v", id, err)
		}
		if got := jsval.Str(rows[0].Val("nguoi_yeu_cau_tk")); got != want {
			t.Fatalf("yêu cầu %v: người yêu cầu %q, muốn %q", id, got, want)
		}
		if got := rolePeople(rows[0]); len(got) != 2 || got[0] != "ZZ/"+want || got[1] != "ZZ khác/zz_itrn_khac" {
			t.Fatalf("yêu cầu %v: vai trò %v", id, got)
		}
		cms, err := db.Select(ctx, "it_binh_luan", database.SelectOpt{Filter: database.Eq("yeu_cau_id", id)})
		if err != nil || len(cms) != 1 || jsval.Str(cms[0].Val("tk_nguoi_viet")) != want {
			t.Fatalf("yêu cầu %v: bình luận %v %v", id, cms, err)
		}
	}

	// lỗi sau khi đổi trong cùng Tx -> quay lui, dữ liệu A còn tên cũ
	boom := errors.New("lỗi giả")
	if err := db.Tx(bg, func(ctx context.Context) error {
		if err := s.RenameUsername(ctx, ctA, oldU, newU); err != nil {
			return err
		}
		return boom
	}); !errors.Is(err, boom) {
		t.Fatalf("Tx phải trả lỗi giả: %v", err)
	}
	check(ctA, idA, oldU)

	if err := db.Tx(bg, func(ctx context.Context) error { return s.RenameUsername(ctx, ctA, oldU, newU) }); err != nil {
		t.Fatal(err)
	}
	check(ctA, idA, newU)
	check(ctB, idB, oldU)
}
