package settings

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
)

// shareCheckStub: giả access.CheckDezonShare - chỉ nhận projects none | all | selected.
type shareCheckStub struct{ n int }

func (c *shareCheckStub) CheckDezonShare(body any) error {
	c.n++
	m, _ := body.(*omap.Map)
	switch m.Val("projects") {
	case "none", "all", "selected", nil:
		return nil
	}
	return apperr.BadRequest("Chia sẻ dữ liệu Dezon phải có dạng ...")
}

// Gói theo hạng mục: dungSpDezon / chiaSe đọc từng khoá, theoLoai trước rồi gốc; sai kiểu = chưa đặt.
func TestNewCompanyPkgDezon(t *testing.T) {
	csNcc := omap.Of("projects", "all")
	csGoc := omap.Of("projects", "none")
	f := &fakeRepo{rows: []*omap.Map{ncRow(omap.Of(
		"tinhNang", []any{"qs"},
		"dungSpDezon", false,
		"chiaSe", csGoc,
		"theoLoai", omap.Of(
			"ncc", omap.Of("dungSpDezon", true, "chiaSe", csNcc),
			"kts", omap.Of("tinhNang", []any{"qs"}, "dungSpDezon", "có", "chiaSe", "all"),
		),
	))}}
	s := newSvc(f)
	ctx := context.Background()
	pkg, err := s.NewCompanyPkg(ctx, "ncc")
	if err != nil || pkg.DungSpDezon == nil || !*pkg.DungSpDezon || pkg.ChiaSe != any(csNcc) {
		t.Errorf("ncc: gặp %+v %v", pkg, err)
	}
	for _, loai := range []string{"kts", "la-lung", ""} {
		pkg, err = s.NewCompanyPkg(ctx, loai)
		if err != nil || pkg.DungSpDezon == nil || *pkg.DungSpDezon || pkg.ChiaSe != any(csGoc) {
			t.Errorf("%q: sai kiểu / không đặt riêng -> theo gốc, gặp %+v %v", loai, pkg, err)
		}
	}
	f = &fakeRepo{rows: []*omap.Map{ncRow(omap.Of("tinhNang", []any{"qs"}, "theoLoai", omap.Of("ncc", omap.Of("tinhNang", []any{"qs"}))))}}
	pkg, err = newSvc(f).NewCompanyPkg(ctx, "ncc")
	if err != nil || pkg.DungSpDezon != nil || pkg.ChiaSe != nil {
		t.Errorf("chưa đặt phải nil, gặp %+v %v", pkg, err)
	}
}

// Lưu newCompany: dungSpDezon phải boolean, chiaSe phải object và qua luật của access; hợp lệ thì lưu nguyên.
func TestSaveNewCompanyDezon(t *testing.T) {
	ctx := context.Background()
	ck := &shareCheckStub{}
	for name, c := range map[string]struct {
		val  *omap.Map
		want string // "" = hợp lệ
	}{
		"hợp lệ": {omap.Of("dungSpDezon", true, "chiaSe", omap.Of("projects", "all"),
			"theoLoai", omap.Of("ncc", omap.Of("dungSpDezon", false, "chiaSe", omap.Of("projects", "selected", "projectCodes", []any{"DA1"})),
				"kts", omap.Of("dungSpDezon", nil, "chiaSe", nil), "qs", "không phải object")), ""},
		"gốc dung sai":         {omap.Of("dungSpDezon", "true"), "Dùng kho SP Dezon phải là true hoặc false"},
		"loại dung sai":        {omap.Of("theoLoai", omap.Of("ncc", omap.Of("dungSpDezon", 1.0))), "Dùng kho SP Dezon của hạng mục ncc phải là true hoặc false"},
		"chia sẻ không obj":    {omap.Of("theoLoai", omap.Of("ncc", omap.Of("chiaSe", []any{}))), "Chia sẻ Dezon của hạng mục ncc phải là object"},
		"chia sẻ sai luật":     {omap.Of("theoLoai", omap.Of("kts", omap.Of("chiaSe", omap.Of("projects", "x")))), "Chia sẻ Dezon của hạng mục kts: Chia sẻ dữ liệu Dezon phải có dạng"},
		"chia sẻ gốc sai luật": {omap.Of("chiaSe", omap.Of("projects", 1.0)), "Chia sẻ Dezon: Chia sẻ dữ liệu Dezon phải có dạng"},
	} {
		f := &fakeRepo{}
		s := New(Deps{Repo: f, ShareCheck: ck})
		_, err := s.SaveDefault(ctx, superA, secNewCompany, c.val)
		if c.want == "" {
			if err != nil || len(f.rows) != 1 || f.rows[0].Val("gia_tri") != any(c.val) {
				t.Errorf("%s: phải lưu, gặp %v %v", name, err, f.calls)
			}
			continue
		}
		if status(err) != 400 || !strings.HasPrefix(err.Error(), c.want) || len(f.rows) != 0 {
			t.Errorf("%s: cần 400 %q, gặp %v (đã ghi %v)", name, c.want, err, f.calls)
		}
	}
	if ck.n == 0 {
		t.Error("phải gọi kiểm chia sẻ của access")
	}
	// không nối access: chỉ kiểm là object
	f := &fakeRepo{}
	if _, err := newSvc(f).SaveDefault(ctx, superA, secNewCompany, omap.Of("chiaSe", omap.Of("projects", "x"))); err != nil {
		t.Errorf("không có ShareCheck thì chỉ kiểm object: %v", err)
	}
}

// GET /system-defaults mở cho mọi tài khoản: chỉ super thấy chiaSe (mã dự án, thương hiệu của công ty chính); khoá khác giữ nguyên,
// bản lưu không bị sửa.
func TestGetDefaultsForHidesShare(t *testing.T) {
	nc := omap.Of(
		"tinhNang", []any{"qs"},
		"chiaSe", omap.Of("projects", "all"),
		"theoLoai", omap.Of(
			"ncc", omap.Of("tinhNang", []any{"qs"}, "dungSpDezon", true, "chiaSe", omap.Of("projects", "selected", "projectCodes", []any{"DZ1"})),
			"kts", omap.Of("quyen", omap.Of("qs", "*")),
		),
	)
	f := &fakeRepo{rows: []*omap.Map{ncRow(nc)}}
	s := newSvc(f)
	ctx := context.Background()
	r, err := s.GetDefaultsFor(ctx, &actor.Actor{U: "ad", R: "admin", CT: "7"})
	if err != nil {
		t.Fatal(err)
	}
	js, _ := omap.MarshalString(r.Val("newCompany"))
	want := `{"tinhNang":["qs"],"theoLoai":{"ncc":{"tinhNang":["qs"],"dungSpDezon":true},"kts":{"quyen":{"qs":"*"}}}}`
	if js != want {
		t.Errorf("admin thấy newCompany = %s\nmuốn %s", js, want)
	}
	for _, a := range []*actor.Actor{superA} {
		r, err = s.GetDefaultsFor(ctx, a)
		if err != nil {
			t.Fatal(err)
		}
		if js, _ := omap.MarshalString(r.Val("newCompany")); !strings.Contains(js, `"projectCodes":["DZ1"]`) || !strings.Contains(js, `"chiaSe":{"projects":"all"}`) {
			t.Errorf("super phải thấy chiaSe: %s", js)
		}
	}
	if js, _ := omap.MarshalString(nc); !strings.Contains(js, `"projectCodes":["DZ1"]`) {
		t.Errorf("bản lưu bị sửa: %s", js)
	}
	// chưa đăng nhập (nil) cũng bị bỏ
	if r, _ = s.GetDefaultsFor(ctx, nil); strings.Contains(func() string { js, _ := omap.MarshalString(r); return js }(), "chiaSe") {
		t.Error("actor nil vẫn thấy chiaSe")
	}
}
