package sales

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

// lockRepo: ghi lại các lượt đọc có khoá (ids khác rỗng) để kiểm chỉ khoá đúng dòng cần đổi.
type lockRepo struct {
	*countingRepo
	locked []string
}

func (r *lockRepo) LeadPeople(ctx context.Context, ids []float64) ([]*omap.Map, error) {
	if len(ids) > 0 {
		r.locked = append(r.locked, "lead:"+idList(ids))
	}
	return r.countingRepo.LeadPeople(ctx, ids)
}
func (r *lockRepo) TaskPeople(ctx context.Context, ids []float64) ([]*omap.Map, error) {
	if len(ids) > 0 {
		r.locked = append(r.locked, "task:"+idList(ids))
	}
	return r.countingRepo.TaskPeople(ctx, ids)
}

func idList(ids []float64) string {
	out := ""
	for i, id := range ids {
		if i > 0 {
			out += ","
		}
		out += jsval.Str(id)
	}
	return out
}

func TestRenameUsername(t *testing.T) {
	ctx := context.Background()
	base := renameFixture(omap.Of("id", "u1", "username", "tuan", "ho_ten", "Tuấn"))
	base.tasks[12] = omap.Of("id", 12.0, "khach_hang_id", 2.0, "phu_trach", []any{omap.Of("name", "Tuấn", "username", " tuan"), omap.Of("name", "Hà")})
	r := &lockRepo{countingRepo: base}
	s := New(Deps{Repo: r})
	if err := s.RenameUsername(ctx, "c1", "tuan", "tuan.decox"); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		// chỉ mục có username = tên cũ đổi; mục chỉ có tên, quản lý, người tạo (chữ hiển thị) giữ nguyên
		"lead1": `{"id":1,"ten_khach":"A","quan_ly":"Tuấn","nguoi_tao_ten":" tuấn ","phu_trach":[` +
			`{"name":"Tuấn","role":"Sale","username":"tuan.decox","since":"2026-01-02","dept":"kinhdoanh"},` +
			`{"name":"TUẤN ","role":"TK","since":"2026-02-03","dept":"thietke"},` +
			`{"name":"Lan","role":"QS","username":"lan"}]}`,
		"lead2":  `{"id":2,"ten_khach":"B","quan_ly":"Lan","nguoi_tao_ten":"tuan","phu_trach":[{"name":"Tuấn","role":"Sale","username":"tuan2"}]}`,
		"task10": `{"id":10,"khach_hang_id":1,"phu_trach":[{"name":"Tuấn","username":""},{"name":"Lan","username":"lan"}]}`,
		"task12": `{"id":12,"khach_hang_id":2,"phu_trach":[{"name":"Tuấn","username":"tuan.decox"},{"name":"Hà"}]}`,
		"appt20": `{"id":20,"khach_hang_id":1,"thanh_vien":["Lan","Tuấn"]}`,
	}
	got := map[string]*omap.Map{"lead1": r.leads[1], "lead2": r.leads[2], "task10": r.tasks[10], "task12": r.tasks[12], "appt20": r.appts[20]}
	for k, w := range want {
		if g := mustJSON(t, got[k]); g != w {
			t.Errorf("%s =\n%s\nmuốn\n%s", k, g, w)
		}
	}
	if js := mustJSON(t, r.writes); js != `["lead:1","task:12"]` {
		t.Errorf("ghi = %s", js)
	}
	if js := mustJSON(t, r.locked); js != `["lead:1","task:12"]` {
		t.Errorf("khoá = %s, muốn chỉ khách 1 + task 12", js)
	}

	// chạy lại: không còn tên cũ -> không ghi
	r.writes = nil
	if err := s.RenameUsername(ctx, "c1", "tuan", "tuan.decox"); err != nil || len(r.writes) != 0 {
		t.Errorf("lần 2 ghi %v (%v)", r.writes, err)
	}

	// không có công ty (super) / tên rỗng / không đổi -> không ghi
	for _, c := range [][3]any{{nil, "tuan", "x"}, {"", "tuan", "x"}, {"c1", "", "x"}, {"c1", "tuan", " "}, {"c1", "tuan", " tuan "}} {
		r := renameFixture()
		if err := New(Deps{Repo: r}).RenameUsername(ctx, c[0], c[1].(string), c[2].(string)); err != nil || len(r.writes) != 0 {
			t.Errorf("%v: ghi %v (%v)", c, r.writes, err)
		}
	}
}

// failRepo: ghi task lỗi -> RenameUsername trả lỗi để nơi gọi huỷ cả transaction.
type failRepo struct{ *countingRepo }

func (f *failRepo) UpdateTask(ctx context.Context, id float64, p *omap.Map) (*omap.Map, error) {
	return nil, errors.New("hỏng")
}

func TestRenameUsernameTraLoi(t *testing.T) {
	r := renameFixture()
	r.tasks[12] = omap.Of("id", 12.0, "khach_hang_id", 1.0, "phu_trach", []any{omap.Of("name", "Tuấn", "username", "tuan")})
	if err := New(Deps{Repo: &failRepo{r}}).RenameUsername(context.Background(), "c1", "tuan", "tuan.decox"); err == nil {
		t.Fatal("ghi lỗi phải trả lỗi")
	}
}

// Đổi ở công ty A chỉ đụng công ty A; chạy trong transaction của nơi gọi, huỷ transaction thì không còn gì đổi.
func TestRenameUsernameCachLyDB(t *testing.T) {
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
			_, _ = pool.Exec(bg, `delete from sales_leads where customer_name like 'ZZ\_kdun\_%'`)
		}
	})
	cts, err := db.Select(bg, "cong_ty", database.SelectOpt{Select: "id", Limit: 2, NoScope: true})
	if err != nil || len(cts) < 2 {
		t.Fatalf("database thử cần ít nhất 2 công ty: %v", err)
	}
	ctA, ctB := cts[0].Val("id"), cts[1].Val("id")
	s := New(Deps{DB: db, Users: fakeUsers{}, UserFmt: fakeUsers{}, Lines: fakeLines{}, Projects: fakeProjects{}})
	const oldU, newU = "zz_un_old", "zz_un_old.zzct"
	mk := func(ct any, name string) float64 {
		ctx := tenant.With(bg, tenant.Ctx{Role: "admin", CongTyID: ct})
		row, err := db.InsertOne(ctx, "kd_khach_hang", omap.Of("ten_khach", name, "giai_doan", "tiep-can",
			"phu_trach", []any{omap.Of("name", "ZZ Người", "role", "Sale", "username", oldU, "since", "2026-01-02")}))
		if err != nil || len(row) == 0 {
			t.Fatal(err)
		}
		id := row[0].Val("id").(float64)
		if _, err := db.InsertOne(ctx, "kd_nhiem_vu_kh", omap.Of("khach_hang_id", id, "tieu_de", "ZZ task",
			"phu_trach", []any{omap.Of("name", "ZZ Người", "username", oldU)})); err != nil {
			t.Fatal(err)
		}
		return id
	}
	idA, idB := mk(ctA, "ZZ_kdun_A"), mk(ctB, "ZZ_kdun_B")
	userOf := func(id float64) (string, string) {
		l, err := db.Select(bg, "kd_khach_hang", database.SelectOpt{Filter: database.Eq("id", id), NoScope: true})
		if err != nil || len(l) == 0 {
			t.Fatal(err)
		}
		tk, err := db.Select(bg, "kd_nhiem_vu_kh", database.SelectOpt{Filter: database.Eq("khach_hang_id", id), NoScope: true})
		if err != nil || len(tk) == 0 {
			t.Fatal(err)
		}
		u := func(m *omap.Map) string { return jsval.Str(m.Val("phu_trach").([]any)[0].(*omap.Map).Val("username")) }
		return u(l[0]), u(tk[0])
	}

	// nơi gọi huỷ transaction -> không còn gì đổi
	boom := errors.New("huỷ")
	if err := db.Tx(bg, func(ctx context.Context) error {
		if err := s.RenameUsername(ctx, ctA, oldU, newU); err != nil {
			return err
		}
		return boom
	}); !errors.Is(err, boom) {
		t.Fatalf("Tx = %v", err)
	}
	if l, tk := userOf(idA); l != oldU || tk != oldU {
		t.Errorf("huỷ transaction mà vẫn đổi: %s %s", l, tk)
	}

	if err := db.Tx(bg, func(ctx context.Context) error { return s.RenameUsername(ctx, ctA, oldU, newU) }); err != nil {
		t.Fatal(err)
	}
	if l, tk := userOf(idA); l != newU || tk != newU {
		t.Errorf("công ty A chưa đổi: %s %s", l, tk)
	}
	if l, tk := userOf(idB); l != oldU || tk != oldU {
		t.Errorf("công ty B bị đổi: %s %s", l, tk)
	}
}
