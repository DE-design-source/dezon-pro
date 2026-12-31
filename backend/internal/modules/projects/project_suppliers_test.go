package projects

import (
	"context"
	"strings"
	"testing"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// supRepo: coRepo + ghi dữ liệu rời trong bộ nhớ theo công ty của ctx.
type supRepo struct {
	coRepo
	writes int
}

func (r *supRepo) find(ctx context.Context, ma, k string) *omap.Map {
	for _, d := range r.data[r.co(ctx)] {
		if jsval.S(d.Val("ma_da")) == ma && jsval.S(d.Val("khoa")) == k {
			return d
		}
	}
	return nil
}
func (r *supRepo) FindProjData(ctx context.Context, ma, k string) ([]*omap.Map, error) {
	if d := r.find(ctx, ma, k); d != nil {
		return []*omap.Map{d}, nil
	}
	return nil, nil
}
func (r *supRepo) UpdateProjData(ctx context.Context, ma, k string, row *omap.Map) error {
	r.writes++
	row.Each(func(key string, v any) { r.find(ctx, ma, k).Set(key, v) })
	return nil
}
func (r *supRepo) InsertProjData(ctx context.Context, row *omap.Map) error {
	r.writes++
	r.data[r.co(ctx)] = append(r.data[r.co(ctx)], row.Clone())
	return nil
}

func supSvc() (*Service, *supRepo) {
	r := &supRepo{coRepo: coRepo{fakeRepo: &fakeRepo{},
		projs: map[string][]*omap.Map{"A": {zzProj("DZ1", "ZZ Dezon 1"), zzProj("DZ2", "ZZ Dezon 2")}, "B": {zzProj("BB1", "ZZ của B")}},
		data: map[string][]*omap.Map{"A": {
			omap.Of("ma_da", "DZ1", "khoa", "nccThem", "gia_tri", []any{omap.Of("ten", "NCC Tay", "at", "t0", "sdt", "0914")}),
			omap.Of("ma_da", "DZ1", "khoa", "nccDezon", "gia_tri", []any{omap.Of("ten", "Dulux", "link", "https://x"), omap.Of("ten", " ncc tay "), omap.Of("ten", "")}),
		}},
	}}
	s := New(Deps{Repo: r, Lines: &stubLines{lines: []any{}}, Catalog: &stubCatalog{}})
	s.now = func() string { return "2026-12-23T01:02:03.000Z" }
	return s, r
}

func coCtx(ct string) context.Context {
	return tenant.With(context.Background(), tenant.Ctx{UID: "s1", Role: "admin", CongTyID: ct})
}

func TestProjectSupplierNames(t *testing.T) {
	s, _ := supSvc()
	got, err := s.ProjectSupplierNames(coCtx("A"), "DZ1")
	if err != nil || strings.Join(got, "|") != "NCC Tay|Dulux" {
		t.Fatalf("tên nhà cung cấp = %v %v", got, err)
	}
	// công ty khác không đọc được dữ liệu dự án của A
	if got, err := s.ProjectSupplierNames(coCtx("B"), "DZ1"); err != nil || len(got) != 0 {
		t.Fatalf("công ty B đọc được nhà cung cấp của A: %v %v", got, err)
	}
}

func TestAddProjectSupplierAppend(t *testing.T) {
	s, r := supSvc()
	if err := s.AddProjectSupplier(coCtx("A"), " DZ1 ", "  Toto  "); err != nil {
		t.Fatal(err)
	}
	d := r.find(coCtx("A"), "DZ1", "nccThem")
	if got := mustJSON(t, d.Val("gia_tri")); got != `[{"ten":"NCC Tay","at":"t0","sdt":"0914"},{"ten":"Toto","at":"2026-12-23T01:02:03.000Z"}]` {
		t.Fatalf("nccThem sau khi thêm = %s", got)
	}
	if jsval.S(d.Val("cong_ty_id")) != "A" || r.writes != 1 {
		t.Fatalf("ghi sai công ty / số lần ghi: %v %d", d.Val("cong_ty_id"), r.writes)
	}
	// dự án chưa có khoá nccThem -> tạo dòng mới
	if err := s.AddProjectSupplier(coCtx("A"), "DZ2", "Inax"); err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, r.find(coCtx("A"), "DZ2", "nccThem").Val("gia_tri")); got != `[{"ten":"Inax","at":"2026-12-23T01:02:03.000Z"}]` {
		t.Fatalf("nccThem dự án mới = %s", got)
	}
}

func TestAddProjectSupplierDup(t *testing.T) {
	s, r := supSvc()
	if err := s.AddProjectSupplier(coCtx("A"), "DZ1", "  ncc   TAY "); err != nil || r.writes != 0 {
		t.Fatalf("tên trùng (hoa thường, khoảng trắng) vẫn ghi: %v %d", err, r.writes)
	}
	// tên đã có trong nccDezon ({ten, link, moTa}) -> không ghi
	if err := s.AddProjectSupplier(coCtx("A"), "DZ1", " DULUX\t"); err != nil || r.writes != 0 {
		t.Fatalf("tên trùng nccDezon vẫn ghi: %v %d", err, r.writes)
	}
	if got := mustJSON(t, r.find(coCtx("A"), "DZ1", "nccThem").Val("gia_tri")); got != `[{"ten":"NCC Tay","at":"t0","sdt":"0914"}]` {
		t.Fatalf("nccThem bị đổi: %s", got)
	}
	// dự án chỉ có nccDezon, chưa có nccThem: trùng thì không tạo dòng nccThem
	r.data["A"] = append(r.data["A"], omap.Of("ma_da", "DZ2", "khoa", "nccDezon", "gia_tri", []any{omap.Of("ten", "Viglacera  Hà Nội", "link", "", "moTa", "x")}))
	if err := s.AddProjectSupplier(coCtx("A"), "DZ2", "viglacera hà nội"); err != nil || r.writes != 0 || r.find(coCtx("A"), "DZ2", "nccThem") != nil {
		t.Fatalf("trùng nccDezon ở dự án chưa có nccThem vẫn ghi: %v %d", err, r.writes)
	}
}

func TestAddProjectSupplierMissing(t *testing.T) {
	s, r := supSvc()
	for _, c := range []struct{ ct, ma string }{{"A", "KHONG"}, {"B", "DZ1"}, {"A", ""}, {"A", "__cty"}} {
		err := s.AddProjectSupplier(coCtx(c.ct), c.ma, "Toto")
		if code, _ := apperr.Status(err); code != 404 || err.Error() != apperr.DAMat {
			t.Fatalf("%s/%q: lỗi = %d %v", c.ct, c.ma, code, err)
		}
	}
	if err := s.AddProjectSupplier(coCtx("A"), "DZ1", "   "); err == nil || err.Error() != "Nhập tên nhà cung cấp" {
		t.Fatalf("tên rỗng: %v", err)
	} else if code, _ := apperr.Status(err); code != 400 {
		t.Fatalf("tên rỗng: mã %d", code)
	}
	if r.writes != 0 || len(r.data["B"]) != 0 {
		t.Fatalf("lỗi mà vẫn ghi: %d %v", r.writes, r.data["B"])
	}
}
