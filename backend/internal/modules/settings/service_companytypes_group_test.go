package settings

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/omap"
)

func TestCompanyTypesNhomThem(t *testing.T) {
	ctx := context.Background()
	s := newSvc(&fakeRepo{})
	if _, err := s.SaveDefault(ctx, nil, secCompanyTypes, omap.Of(
		"them", []any{omap.Of("key", "x-dai-ly", "ten", "Đại lý", "nhom", "g-doi-tac")},
		"sua", omap.Of("ncc", omap.Of("ten", "Nhà cung cấp", "nhom", "g-doi-tac")),
		"nhomThem", []any{omap.Of("key", "g-doi-tac", "ten", "  Đối   tác "), omap.Of("key", "g-trong", "ten", "Nhóm trống")},
	)); err != nil {
		t.Fatal(err)
	}
	r, err := s.CompanyTypes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	groups := r.Val("groups").([]any)
	if len(groups) != 4 {
		t.Fatalf("phải có 3 nhóm có sẵn + 1 nhóm tự thêm (nhóm trống bị bỏ), gặp %d", len(groups))
	}
	g := groups[3].(*omap.Map)
	if g.Val("key") != "g-doi-tac" || g.Val("ten") != "Đối tác" || g.Val("custom") != true {
		t.Errorf("nhóm tự thêm sai: %v", g)
	}
	if groups[0].(*omap.Map).Val("custom") != false {
		t.Error("nhóm có sẵn phải custom false")
	}
	items := g.Val("items").([]any)
	if len(items) != 2 || items[0].(*omap.Map).Val("key") != "ncc" || items[1].(*omap.Map).Val("key") != "x-dai-ly" {
		t.Errorf("nhóm Đối tác phải có ncc (đổi nhóm) rồi x-dai-ly, gặp %v", items)
	}
	if keys := r.Keys(); len(keys) != 3 || keys[2] != "sua" {
		t.Errorf("khoá trả về giữ nguyên groups, them, sua, gặp %v", keys)
	}
}

func TestCleanCompanyTypesNhomThemBad(t *testing.T) {
	bad := map[string]any{
		"nhóm lạ":            omap.Of("them", []any{omap.Of("key", "x-a", "ten", "A", "nhom", "g-khong-co")}),
		"trùng khoá có sẵn":  omap.Of("nhomThem", []any{omap.Of("key", "ca-nhan", "ten", "Khác")}),
		"trùng tên có sẵn":   omap.Of("nhomThem", []any{omap.Of("key", "g-a", "ten", "cá nhân")}),
		"hai nhóm cùng tên":  omap.Of("nhomThem", []any{omap.Of("key", "g-a", "ten", "A"), omap.Of("key", "g-b", "ten", "a")}),
		"khoá sai dạng":      omap.Of("nhomThem", []any{omap.Of("key", "G A", "ten", "A")}),
		"tên rỗng":           omap.Of("nhomThem", []any{omap.Of("key", "g-a", "ten", " ")}),
		"không phải mảng":    omap.Of("nhomThem", "x"),
		"mục không phải obj": omap.Of("nhomThem", []any{"g-a"}),
	}
	for name, in := range bad {
		if _, err := cleanCompanyTypes(in); err == nil {
			t.Errorf("%s: phải lỗi", name)
		}
	}
	v, err := cleanCompanyTypes(omap.Of("them", []any{}))
	if err != nil {
		t.Fatal(err)
	}
	if js, _ := omap.MarshalString(v.Val("nhomThem")); js != "[]" {
		t.Errorf("thiếu nhomThem thì lưu [], gặp %s", js)
	}
}
