package settings

import (
	"context"
	"strings"
	"testing"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
)

func ctRow(v any) *omap.Map { return omap.Of("khoa", secCompanyTypes, "gia_tri", v) }

func TestCleanCompanyTypes(t *testing.T) {
	ok, err := cleanCompanyTypes(omap.Of("them", []any{omap.Of("key", "x-dai-ly", "ten", "  Đại   lý ", "nhom", "to-chuc")}))
	if err != nil {
		t.Fatal(err)
	}
	if got := ok.Val("them").([]any)[0].(*omap.Map).Val("ten"); got != "Đại lý" {
		t.Errorf("tên phải gộp khoảng trắng, gặp %q", got)
	}
	bad := []any{
		omap.Of("them", []any{omap.Of("key", "ncc", "ten", "Khác", "nhom", "to-chuc")}),         // trùng khoá có sẵn
		omap.Of("them", []any{omap.Of("key", "x-a", "ten", "Nhà cung cấp", "nhom", "to-chuc")}), // trùng tên có sẵn
		omap.Of("them", []any{omap.Of("key", "X A", "ten", "A", "nhom", "to-chuc")}),            // khoá sai dạng
		omap.Of("them", []any{omap.Of("key", "x-a", "ten", "", "nhom", "to-chuc")}),             // thiếu tên
		omap.Of("them", []any{omap.Of("key", "x-a", "ten", "A", "nhom", "khac")}),               // nhóm lạ
		omap.Of("them", "x"),
	}
	for i, v := range bad {
		if _, err := cleanCompanyTypes(v); err == nil {
			t.Errorf("ca %d phải lỗi", i)
		}
	}
}

func TestCompanyTypesMerge(t *testing.T) {
	f := &fakeRepo{rows: []*omap.Map{ctRow(omap.Of("them", []any{omap.Of("key", "x-dai-ly", "ten", "Đại lý", "nhom", "to-chuc")}))}}
	s := newSvc(f)
	ctx := context.Background()
	r, err := s.CompanyTypes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	items := r.Val("groups").([]any)[0].(*omap.Map).Val("items").([]any)
	if last := items[len(items)-1].(*omap.Map); last.Val("key") != "x-dai-ly" || last.Val("custom") != true {
		t.Errorf("hạng mục tự thêm phải nằm cuối nhóm Tổ chức, gặp %v", last)
	}
	if ok, _ := s.CustomCompanyType(ctx, "x-dai-ly"); !ok {
		t.Error("x-dai-ly phải là hạng mục tự thêm")
	}
	if ok, _ := s.CustomCompanyType(ctx, "x-khac"); ok {
		t.Error("x-khac không có")
	}
	if _, err := s.SaveDefault(ctx, nil, secCompanyTypes, omap.Of("them", []any{omap.Of("key", "kts", "ten", "B", "nhom", "ca-nhan")})); err == nil {
		t.Error("lưu khoá trùng hạng mục có sẵn phải lỗi")
	}
}

func ctSua(kv ...any) *omap.Map { return omap.Of("them", []any{}, "sua", omap.Of(kv...)) }

func TestCleanCompanyTypesSua(t *testing.T) {
	v, err := cleanCompanyTypes(ctSua(
		"kts", omap.Of("ten", "  Kiến trúc   sư tự do ", "nhom", "ca-nhan"), // đổi tên
		"ncc", omap.Of("ten", "Nhà cung cấp", "nhom", "end-user"), // đổi nhóm
		"khach", omap.Of("ten", "Khách mua hàng", "nhom", "end-user"), // trùng mặc định -> bỏ
	))
	if err != nil {
		t.Fatal(err)
	}
	sua := v.Val("sua").(*omap.Map)
	if got := sua.Keys(); len(got) != 2 || got[0] != "ncc" || got[1] != "kts" {
		t.Fatalf("sua phải còn ncc, kts theo thứ tự có sẵn, gặp %v", got)
	}
	if got := sua.Val("kts").(*omap.Map).Val("ten"); got != "Kiến trúc sư tự do" {
		t.Errorf("tên đổi phải gộp khoảng trắng, gặp %q", got)
	}
	if got := sua.Val("ncc").(*omap.Map).Val("nhom"); got != "end-user" {
		t.Errorf("ncc phải sang nhóm end-user, gặp %q", got)
	}
	// Thiếu sua / sua rỗng / null hợp lệ.
	for i, in := range []any{omap.Of("them", []any{}), ctSua(), omap.Of("them", []any{}, "sua", nil)} {
		r, err := cleanCompanyTypes(in)
		if err != nil {
			t.Fatalf("ca %d: %v", i, err)
		}
		if r.Val("sua").(*omap.Map).Len() != 0 {
			t.Errorf("ca %d: sua phải rỗng", i)
		}
	}
	// Đổi tên rồi cho loại tự thêm dùng lại tên mặc định cũ: hợp lệ.
	if _, err := cleanCompanyTypes(omap.Of("them", []any{omap.Of("key", "x-a", "ten", "kiến trúc sư", "nhom", "ca-nhan")},
		"sua", omap.Of("kts", omap.Of("ten", "KTS", "nhom", "ca-nhan")))); err != nil {
		t.Errorf("tên cũ đã đổi phải dùng lại được: %v", err)
	}
	bad := map[string]any{
		"khoá tự thêm":     omap.Of("them", []any{omap.Of("key", "x-a", "ten", "A", "nhom", "to-chuc")}, "sua", omap.Of("x-a", omap.Of("ten", "B", "nhom", "to-chuc"))),
		"khoá lạ":          ctSua("x-khong-co", omap.Of("ten", "B", "nhom", "to-chuc")),
		"trùng có sẵn":     ctSua("kts", omap.Of("ten", "nhà thiết kế", "nhom", "ca-nhan")),
		"trùng tự thêm":    omap.Of("them", []any{omap.Of("key", "x-a", "ten", "Đại lý", "nhom", "to-chuc")}, "sua", omap.Of("ncc", omap.Of("ten", "ĐẠI LÝ", "nhom", "to-chuc"))),
		"hai mục cùng tên": ctSua("kts", omap.Of("ten", "Cá nhân", "nhom", "ca-nhan"), "ntk", omap.Of("ten", "cá nhân", "nhom", "ca-nhan")),
		"tên rỗng":         ctSua("kts", omap.Of("ten", "  ", "nhom", "ca-nhan")),
		"tên dài":          ctSua("kts", omap.Of("ten", strings.Repeat("a", 61), "nhom", "ca-nhan")),
		"nhóm lạ":          ctSua("kts", omap.Of("ten", "KTS", "nhom", "khac")),
		"thiếu nhóm":       ctSua("kts", omap.Of("ten", "KTS")),
		"sua không object": omap.Of("them", []any{}, "sua", []any{}),
		"mục không object": ctSua("kts", "KTS"),
	}
	for name, in := range bad {
		_, err := cleanCompanyTypes(in)
		if err == nil {
			t.Errorf("%s: phải lỗi", name)
			continue
		}
		if ae, ok := err.(*apperr.AppError); !ok || ae.Status != 400 {
			t.Errorf("%s: phải 400, gặp %v", name, err)
		}
	}
	if _, err := cleanCompanyTypes(ctSua("x-a", omap.Of("ten", "B", "nhom", "to-chuc"))); err == nil || err.Error() != msgCtSuaKey+"x-a" {
		t.Errorf("câu lỗi khoá không phải loại có sẵn sai: %v", err)
	}
	if _, err := cleanCompanyTypes(ctSua("kts", omap.Of("ten", "Nhà thiết kế", "nhom", "ca-nhan"))); err == nil || err.Error() != msgCtDup+"Nhà thiết kế" {
		t.Errorf("câu lỗi trùng tên sai: %v", err)
	}
}

func TestCompanyTypesMergeSua(t *testing.T) {
	ctx := context.Background()
	s := newSvc(&fakeRepo{})
	if _, err := s.SaveDefault(ctx, nil, secCompanyTypes, omap.Of(
		"them", []any{omap.Of("key", "x-dai-ly", "ten", "Đại lý", "nhom", "to-chuc")},
		"sua", omap.Of("ncc", omap.Of("ten", "Nhà phân phối", "nhom", "end-user"), "kts", omap.Of("ten", "Kiến trúc sư", "nhom", "ca-nhan")),
	)); err != nil {
		t.Fatal(err)
	}
	r, err := s.CompanyTypes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if keys := r.Keys(); len(keys) != 3 || keys[2] != "sua" {
		t.Fatalf("khoá sua phải nằm cuối, gặp %v", keys)
	}
	groups := r.Val("groups").([]any)
	find := func(gi int, key string) *omap.Map {
		for _, x := range groups[gi].(*omap.Map).Val("items").([]any) {
			if m := x.(*omap.Map); m.Val("key") == key {
				return m
			}
		}
		return nil
	}
	if find(0, "ncc") != nil {
		t.Error("ncc đã đổi nhóm, không còn ở nhóm Tổ chức")
	}
	if m := find(2, "ncc"); m == nil || m.Val("ten") != "Nhà phân phối" || m.Val("custom") != false {
		t.Errorf("ncc phải ở nhóm Người dùng cuối với tên mới, custom false, gặp %v", m)
	}
	if m := find(0, "x-dai-ly"); m == nil || m.Val("custom") != true {
		t.Errorf("loại tự thêm phải giữ ở nhóm Tổ chức, gặp %v", m)
	}
	sua := r.Val("sua").(*omap.Map)
	if got := sua.Keys(); len(got) != 1 || got[0] != "ncc" {
		t.Errorf("sua chỉ còn ncc (kts trùng mặc định bị bỏ), gặp %v", got)
	}
	if them := r.Val("them").([]any); len(them) != 1 {
		t.Errorf("them phải giữ 1 mục, gặp %v", them)
	}
	if ok, _ := s.CustomCompanyType(ctx, "ncc"); ok {
		t.Error("ncc đổi tên vẫn là loại có sẵn, không phải tự thêm")
	}
	empty, err := newSvc(&fakeRepo{}).CompanyTypes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if js, _ := omap.MarshalString(empty.Val("sua")); js != "{}" {
		t.Errorf("chưa lưu thì sua = {}, gặp %s", js)
	}
}
