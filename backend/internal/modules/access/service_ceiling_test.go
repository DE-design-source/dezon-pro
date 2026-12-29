package access

import (
	"context"
	"sort"
	"strings"
	"testing"

	"qspro-backend/internal/shared/omap"
)

// SetCompanyCeiling: nil / null không ghi; grants hợp lệ ghi dòng trần công ty (người cấp null, người sửa "he-thong") và
// CompanyAccess đọc lại đúng; grants sai -> 400, không ghi; id rỗng -> 404.
func TestSetCompanyCeiling(t *testing.T) {
	bg := context.Background()
	f := newFake().company("c1", "")
	s := newSvc(f)

	for _, v := range []any{nil, omap.Undefined} {
		if err := s.SetCompanyCeiling(bg, "c1", v); err != nil {
			t.Fatalf("nil: %v", err)
		}
	}
	if len(f.calls) != 0 || f.grants["c1|"] != nil {
		t.Fatalf("nil không được ghi: %v", f.calls)
	}

	if err := s.SetCompanyCeiling(bg, "c1", g("qs.boc:view,edit;chat.main:view")); err != nil {
		t.Fatal(err)
	}
	row := f.grants["c1|"]
	if row == nil {
		t.Fatal("chưa ghi dòng trần công ty")
	}
	if row.Val("nguoi_cap") != nil || row.Val("nguoi_sua") != "he-thong" {
		t.Errorf("người cấp / người sửa: %v", row)
	}
	out, err := s.CompanyAccess(bg, "c1")
	if err != nil {
		t.Fatal(err)
	}
	if got := js(t, out.Val("grants")); got != `{"chat":{"main":["view"]},"qs":{"boc":["view","edit"]}}` {
		t.Errorf("grants = %s", got)
	}

	n := len(f.calls)
	if err := s.SetCompanyCeiling(bg, "c1", g("khong-co.x:view")); status(err) != 400 {
		t.Errorf("phân hệ lạ phải 400: %v", err)
	}
	if err := s.SetCompanyCeiling(bg, "c1", "sai dạng"); status(err) != 400 {
		t.Errorf("sai dạng phải 400: %v", err)
	}
	if len(f.calls) != n {
		t.Errorf("grants sai không được ghi: %v", f.calls[n:])
	}
	if err := s.SetCompanyCeiling(bg, nil, g("qs.boc:view")); status(err) != 404 {
		t.Errorf("id rỗng phải 404: %v", err)
	}
}

// CeilingFeatures: chỉ tính tab được xem; trang phụ của QS quy về tab dùng chung quyền; module không khoá theo tính năng bỏ qua;
// trần đủ mọi quyền cho đủ 12 khoá (CT_FEATURES của giao diện).
func TestCeilingFeatures(t *testing.T) {
	s := newSvc(newFake())
	for in, want := range map[string]string{
		"qs.boc:view,edit;chat.main:view": "boc",
		"qs.dsncc:view;qs.dsduan:view":    "duan,sanpham",
		"qs.guibaogia:view":               "boc",
		"qs.boc:edit;hr.*:view":           "hr",
		"muahang.main:view":               "muahang",
		"chat.main:view":                  "",
	} {
		got := s.CeilingFeatures(g(in))
		sort.Strings(got)
		if strings.Join(got, ",") != want {
			t.Errorf("%s: %v, cần %s", in, got, want)
		}
	}
	got := s.CeilingFeatures(fullSet().Out())
	sort.Strings(got)
	if strings.Join(got, ",") != "boc,chiphi,dash,duan,export,hr,import,kinhdoanh,muahang,sanpham,thicong,thietke" {
		t.Errorf("đủ quyền: %v", got)
	}
	if got := s.CeilingFeatures(nil); len(got) != 0 {
		t.Errorf("nil: %v", got)
	}
}
