package floorplan

import (
	"context"
	"encoding/base64"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

type access bool

func (x access) Can(_ context.Context, _ *actor.Actor, module, tab, action string) (bool, error) {
	return bool(x) && module == "kinhdoanh" && action == "view", nil
}
func (x access) LegacyAny(context.Context, *actor.Actor, string) (bool, error) { return bool(x), nil }

type fakeRepo struct {
	Repository
	libs, samples []*omap.Map
}

func (f *fakeRepo) ListLibraries(context.Context) ([]*omap.Map, error) { return f.libs, nil }
func (f *fakeRepo) ListSamples(context.Context) ([]*omap.Map, error)   { return f.samples, nil }
func (f *fakeRepo) InsertLibrary(_ context.Context, r *omap.Map) (*omap.Map, error) {
	f.libs = append(f.libs, r.Clone().Set("id", float64(len(f.libs)+1)))
	return f.libs[len(f.libs)-1].Clone(), nil
}
func (f *fakeRepo) InsertSample(_ context.Context, r *omap.Map) (*omap.Map, error) {
	f.samples = append(f.samples, r.Clone().Set("id", float64(len(f.samples)+1)))
	return f.samples[len(f.samples)-1].Clone(), nil
}
func (f *fakeRepo) DeleteSample(_ context.Context, id float64) (*omap.Map, error) {
	if int(id) > len(f.samples) {
		return nil, nil
	}
	return f.samples[int(id)-1], nil
}

type fakeFiles struct{ up, rm []string }

func (f *fakeFiles) Upload(_ context.Context, _ []byte, p, _ string) (string, error) {
	f.up = append(f.up, p)
	return "/files/" + p, nil
}
func (f *fakeFiles) Remove(p string) error { f.rm = append(f.rm, p); return nil }

func as(xs ...any) []any { return xs }

func status(err error) int {
	var e *apperr.AppError
	if errors.As(err, &e) {
		st, _ := apperr.Status(err)
		return st
	}
	return 0
}

func ctxOf(ct any) context.Context {
	return tenant.With(context.Background(), tenant.Ctx{Role: "admin", CongTyID: ct})
}

var admin = &actor.Actor{U: "zz", R: "admin", CT: "c1"}

func okItem() *omap.Map {
	return omap.Of("id", "a1", "name", "Sofa", "kind", "sofa", "group", "Khách", "L", 2.2, "D", 0.85, "H", 0.8, "sym", "data:image/svg+xml,%3Csvg%3E")
}

func TestQuyen(t *testing.T) {
	ctx := ctxOf("c1")
	lib := omap.Of("name", "A", "items", as(okItem()))
	for _, c := range []struct {
		ten         string
		a           *actor.Actor
		ctx         context.Context
		acc         access
		read, write int
	}{
		{"chưa đăng nhập", nil, ctx, true, 401, 401},
		{"nhân viên Kinh doanh: chỉ xem", &actor.Actor{R: "staff", CT: "c1"}, ctx, true, 0, 403},
		{"nhân viên ngoài Kinh doanh", &actor.Actor{R: "staff", CT: "c1"}, ctx, false, 403, 403},
		{"subadmin", &actor.Actor{R: "subadmin", CT: "c1"}, ctx, true, 0, 0},
		{"admin", admin, ctx, true, 0, 0},
		{"admin công ty không có Kinh doanh", admin, ctx, false, 403, 403},
		{"super chưa chọn công ty", &actor.Actor{R: "super"}, ctxOf(nil), true, 400, 400},
		{"super đã chọn công ty", &actor.Actor{R: "super"}, ctx, false, 0, 0},
	} {
		s := New(Deps{Repo: &fakeRepo{}, Access: c.acc})
		if _, err := s.Load(c.ctx, c.a); status(err) != c.read {
			t.Errorf("%s: xem = %v, mong %d", c.ten, err, c.read)
		}
		if _, err := s.CreateLibrary(c.ctx, c.a, lib); status(err) != c.write {
			t.Errorf("%s: ghi = %v, mong %d", c.ten, err, c.write)
		}
	}
}

func TestKiemMon(t *testing.T) {
	s := New(Deps{Repo: &fakeRepo{}, Access: access(true)})
	for k, v := range map[string]any{"name": " ", "kind": "la", "id": "../x", "L": 0.0, "D": 99.0, "H": "abc",
		"sym": "data:text/html,<script>"} {
		if _, err := s.CreateLibrary(ctxOf("c1"), admin, omap.Of("name", "A", "items", as(okItem().Set(k, v)))); status(err) != 400 {
			t.Errorf("%s = %v phải 400: %v", k, v, err)
		}
	}
	if _, err := s.CreateLibrary(ctxOf("c1"), admin, omap.Of("name", "A", "items", as(okItem(), okItem()))); status(err) != 400 {
		t.Errorf("trùng mã phải 400: %v", err)
	}
	if _, err := s.CreateLibrary(ctxOf("c1"), admin, omap.Of("name", "A", "items", as())); status(err) != 400 {
		t.Errorf("rỗng phải 400: %v", err)
	}
	if _, err := s.CreateLibrary(ctxOf("c1"), admin, omap.Of("name", "A", "items", as(okItem().Set("sym", "data:image/png;base64,"+strings.Repeat("A", maxSym))))); status(err) != 400 {
		t.Errorf("hình quá lớn phải 400: %v", err)
	}
	r, err := s.CreateLibrary(ctxOf("c1"), admin, omap.Of("name", "A", "items", as(okItem().Set("la", "x"))))
	if err != nil {
		t.Fatal(err)
	}
	if m := r.(*omap.Map).Val("items").([]any)[0].(*omap.Map); m.Has("la") || m.Val("L") != 2.2 {
		t.Errorf("món lưu sai: %v", m)
	}
}

func TestMau(t *testing.T) {
	ff := &fakeFiles{}
	s := New(Deps{Repo: &fakeRepo{}, Access: access(true), Files: ff})
	img := func(b string) string { return "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte(b)) }
	for k, v := range map[string]any{"name": "", "w": -1.0, "f": 2.5, "dir": "Trên", "image": img("<html><script>")} {
		if _, err := s.CreateSample(ctxOf("c1"), admin, omap.Of("name", "NP", "w", 5.0).Set(k, v)); status(err) != 400 {
			t.Errorf("%s = %v phải 400: %v", k, v, err)
		}
	}
	if len(ff.up) != 0 {
		t.Errorf("không được lưu ảnh khi lỗi: %v", ff.up)
	}
	if _, err := s.CreateSample(ctxOf("c1"), admin, omap.Of("name", "NP", "w", 5.0, "b", 0.0, "dir", "Nam", "image", img("\x89PNG\r\n\x1a\n0000"))); err != nil {
		t.Fatal(err)
	}
	if len(ff.up) != 1 || !regexp.MustCompile(`^floorplan/\d+-\d+\.png$`).MatchString(ff.up[0]) {
		t.Errorf("ảnh = %v", ff.up)
	}
	if _, err := s.DeleteSample(ctxOf("c1"), admin, 1); err != nil || len(ff.rm) != 1 || ff.rm[0] != ff.up[0] {
		t.Errorf("xoá mẫu phải xoá ảnh: %v %v", err, ff.rm)
	}
	if _, err := s.DeleteSample(ctxOf("c1"), admin, 9); status(err) != 404 {
		t.Errorf("không có phải 404: %v", err)
	}
}

// Rule 28 (database-rules.md): công ty A không đọc / sửa / xoá được thư viện và mẫu của B; jsonb / numeric đọc ra đúng kiểu.
// Chạy trên qspro_gotest (TEST_DATABASE_URL, đã migrate 0058), cần 2 công ty có sẵn.
func TestCachLyCongTy_DB(t *testing.T) {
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
			_, _ = pool.Exec(bg, `delete from floorplan_libraries where name like 'ZZ\_mb\_%'`)
			_, _ = pool.Exec(bg, `delete from floorplan_samples where name like 'ZZ\_mb\_%'`)
		}
	})
	cts, err := db.Select(bg, "cong_ty", database.SelectOpt{Select: "id", Limit: 2, NoScope: true})
	if err != nil || len(cts) < 2 {
		t.Fatalf("database thử cần ít nhất 2 công ty: %v", err)
	}
	s := New(Deps{DB: db, Access: access(true)})
	ctxA, ctxB := ctxOf(cts[0].Val("id")), ctxOf(cts[1].Val("id"))

	lb, err := s.CreateLibrary(ctxB, admin, omap.Of("name", "ZZ_mb_B", "source", "thử", "items", as(okItem())))
	if err != nil {
		t.Fatal(err)
	}
	lid := lb.(*omap.Map).Val("id").(float64)
	sb, err := s.CreateSample(ctxB, admin, omap.Of("name", "ZZ_mb_M", "w", 5.5, "d", 20.0, "f", 4.0, "dir", "Đông Nam"))
	if err != nil {
		t.Fatal(err)
	}
	sid := sb.(*omap.Map).Val("id").(float64)
	if w := sb.(*omap.Map).Val("w"); w != 5.5 {
		t.Errorf("w = %v (%T)", w, w)
	}

	has := func(ctx context.Context) (lib, smp bool) {
		r, err := s.Load(ctx, admin)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range r.(*omap.Map).Val("libraries").([]any) {
			lib = lib || x.(*omap.Map).Val("id") == lid
		}
		for _, x := range r.(*omap.Map).Val("samples").([]any) {
			smp = smp || x.(*omap.Map).Val("id") == sid
		}
		return
	}
	if l, m := has(ctxA); l || m {
		t.Error("A thấy dữ liệu của B")
	}
	if l, m := has(ctxB); !l || !m {
		t.Error("B phải thấy dữ liệu của mình")
	}
	g, err := s.GetLibrary(ctxB, admin, lid)
	if err != nil {
		t.Fatal(err)
	}
	if it := g.(*omap.Map).Val("items").([]any)[0].(*omap.Map); it.Val("name") != "Sofa" || it.Val("D") != 0.85 {
		t.Errorf("món = %v", it)
	}
	_, e1 := s.GetLibrary(ctxA, admin, lid)
	_, e2 := s.UpdateLibrary(ctxA, admin, lid, omap.Of("enabled", false))
	_, e3 := s.DeleteLibrary(ctxA, admin, lid)
	_, e4 := s.UpdateSample(ctxA, admin, sid, omap.Of("name", "ZZ_mb_hack"))
	_, e5 := s.DeleteSample(ctxA, admin, sid)
	for i, e := range []error{e1, e2, e3, e4, e5} {
		if status(e) != 404 {
			t.Errorf("thao tác %d của A trên dữ liệu B phải 404: %v", i+1, e)
		}
	}
	if r, err := s.UpdateLibrary(ctxB, admin, lid, omap.Of("enabled", false)); err != nil || r.(*omap.Map).Val("enabled") != false {
		t.Errorf("tắt thư viện: %v %v", r, err)
	}
	if r, err := s.UpdateSample(ctxB, admin, sid, omap.Of("f", 0.0)); err != nil || r.(*omap.Map).Val("f") != nil {
		t.Errorf("bỏ nhãn: %v %v", r, err)
	}
	if _, err := s.DeleteLibrary(ctxB, admin, lid); err != nil {
		t.Error(err)
	}
	if _, err := s.DeleteSample(ctxB, admin, sid); err != nil {
		t.Error(err)
	}
}
