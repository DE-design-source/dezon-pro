package access

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/omap"
)

func TestCheckDezonShare(t *testing.T) {
	s := shareSvc(newShareFake())
	for _, ok := range []any{nil, omap.New(), omap.Of("projects", "selected", "projectCodes", []any{"DA1", "KHONG-CO"},
		"parts", omap.Of("von", true), "brandDefault", "view", "brandLevels", omap.Of("Toto", "hidden"))} {
		if err := s.CheckDezonShare(ok); err != nil {
			t.Errorf("%v phải hợp lệ: %v", ok, err)
		}
	}
	for _, bad := range []any{"all", []any{}, omap.Of("projects", "x"), omap.Of("parts", omap.Of("la", true)),
		omap.Of("brandLevels", omap.Of("Toto", "an")), omap.Of("projectCodes", []any{1.0})} {
		if err := s.CheckDezonShare(bad); status(err) != 400 || !strings.HasPrefix(err.Error(), "Chia sẻ dữ liệu Dezon phải có dạng") {
			t.Errorf("%v phải 400 msgShareShape: %v", bad, err)
		}
	}
}

func TestSetCompanyDezonShare(t *testing.T) {
	ctx := context.Background()
	f := newShareFake()
	s := shareSvc(f)
	// mã dự án lạ / của công ty khác bị bỏ, không lỗi; người sửa là hệ thống
	body := omap.Of("projects", "selected", "projectCodes", []any{"DA2", "C1-1", "KHONG-CO"}, "brandDefault", "view")
	if err := s.SetCompanyDezonShare(ctx, "c1", body); err != nil {
		t.Fatal(err)
	}
	r := f.rows["c1"]
	if r == nil || js(t, r.Val("ma_du_an")) != `["DA2"]` || r.Val("che_do_du_an") != "selected" || r.Val("muc_mac_dinh") != "view" ||
		r.Val("nguoi_sua") != "he-thong" {
		t.Fatalf("dòng c1: %s", js(t, r))
	}
	if f.rows["c2"] != nil {
		t.Fatal("không được ghi công ty khác")
	}
	// nil -> không làm gì; công ty chính / chưa có công ty chính -> bỏ qua
	if err := s.SetCompanyDezonShare(ctx, "c2", nil); err != nil || f.rows["c2"] != nil {
		t.Fatalf("body nil: %v", err)
	}
	if err := s.SetCompanyDezonShare(ctx, "dz", omap.Of("projects", "all")); err != nil || f.rows["dz"] != nil {
		t.Fatalf("công ty chính: %v", err)
	}
	f.main = ""
	if err := s.SetCompanyDezonShare(ctx, "c2", omap.Of("projects", "all")); err != nil || f.rows["c2"] != nil {
		t.Fatalf("chưa có công ty chính: %v", err)
	}
	f.main = "dz"
	// sai dạng / không có công ty -> lỗi, không ghi
	if err := s.SetCompanyDezonShare(ctx, "c2", omap.Of("projects", "x")); status(err) != 400 || f.rows["c2"] != nil {
		t.Fatalf("sai dạng: %v", err)
	}
	if err := s.SetCompanyDezonShare(ctx, "c2", "all"); status(err) != 400 {
		t.Fatalf("không phải object: %v", err)
	}
	if err := s.SetCompanyDezonShare(ctx, "khong-co", omap.Of("projects", "all")); status(err) != 404 {
		t.Fatalf("không có công ty: %v", err)
	}
	// không có kho chia sẻ (chưa migrate) -> báo migrate
	s2 := New(Deps{Repo: f.fakeRepo})
	if s2.shares != nil {
		t.Fatal("kho giả không cài ShareRepository: shares phải nil")
	}
	if err := s2.SetCompanyDezonShare(ctx, "c1", omap.Of("projects", "all")); err == nil || !strings.HasPrefix(err.Error(), msgShareMig) {
		t.Fatalf("chưa migrate: %v", err)
	}
}

func TestDezonShareOptions(t *testing.T) {
	ctx := context.Background()
	f := newShareFake()
	s := shareSvc(f)
	out, err := s.DezonShareOptions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := js(t, out); got != `{"projects":[{"maDA":"DA1","ten":"Biệt thự A"},{"maDA":"DA2","ten":"Nhà phố B"}],"brands":["","Inax","Toto"]}` {
		t.Fatalf("options: %s", got)
	}
	// chưa có công ty chính -> rỗng; chưa migrate -> báo migrate
	f.main = ""
	if out, err = s.DezonShareOptions(ctx); err != nil || js(t, out) != `{"projects":[],"brands":[]}` {
		t.Fatalf("chưa có công ty chính: %v %s", err, js(t, out))
	}
	if _, err := New(Deps{Repo: f.fakeRepo}).DezonShareOptions(ctx); err == nil || !strings.HasPrefix(err.Error(), msgShareMig) {
		t.Fatalf("chưa migrate: %v", err)
	}
}
