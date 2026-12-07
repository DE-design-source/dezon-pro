package larkreport

import (
	"context"
	"testing"
	"time"

	"qspro-backend/internal/shared/actor"
)

// chgDuanAccess: chgAccess + mục nhỏ tab Dự án bị bỏ xem.
type chgDuanAccess struct {
	chgAccess
	duan map[string]bool
}

func (f *chgDuanAccess) ItemDenied(ctx context.Context, a *actor.Actor, module, tab, item, action string) bool {
	if module == "qs" && tab == "duan" {
		return f.duan[item]
	}
	return f.chgAccess.ItemDenied(ctx, a, module, tab, item, action)
}

func chgInfoFake() *chgFake {
	return &chgFake{proj: map[string]map[string]*ProjectChanges{"c1": {"DA1": {Title: "Nhà A", Changes: []Change{
		{At: chgNow.Add(-5 * time.Minute), Who: "Admin A", What: "Điện thoại", Detail: "0901 → 0902", ma: "DA1"},
		{At: chgNow.Add(-4 * time.Minute), Who: "Admin A", What: "VAT", Detail: "8 → 10", ma: "DA1"},
		{At: chgNow.Add(-3 * time.Minute), Who: "Admin A", What: "Ghi chú", Detail: "a → b", ma: "DA1"},
		{At: chgNow.Add(-2 * time.Minute), Who: "Admin A", What: "Giá trị hợp đồng", Detail: "1.000 → 2.000", ma: "DA1"},
		{At: chgNow.Add(-1 * time.Minute), Who: "", What: "Bóc tách", Detail: "Thêm 2 dòng ở Sơn nước", cat: "3.2.2"},
		{At: chgNow.Add(-1 * time.Minute), Who: "", What: "Bóc tách", Detail: "Thêm 1 dòng ở Trần thạch cao", cat: "3.2.1"},
	}}}}}
}

// chgInfoDetails: what -> detail ("#" = hidden) của kết quả.
func chgInfoDetails(t *testing.T, s *Service) map[string]string {
	t.Helper()
	r, err := s.Changes(chgCtx("c1"), &actor.Actor{U: "nv", R: "staff"}, "DA1", "", chgSec(chgNow.Add(-24*time.Hour)), chgSec(chgNow))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, m := range chgRows(t, r) {
		d, _ := m.Val("detail").(string)
		if m.Val("hidden") == true {
			if d != "" {
				t.Fatalf("%v: hidden mà còn detail %q", m.Val("what"), d)
			}
			d = "#"
		}
		out[m.Val("what").(string)+"|"+d] = d
	}
	return out
}

func TestChangesProjectInfoHidden(t *testing.T) {
	base := chgAccess{can: map[string]bool{"duan": true}}
	cases := []struct {
		name string
		acc  *chgDuanAccess
		want []string // what|detail phải có
		not  []string // what|detail không được có
	}{
		{"đủ quyền", &chgDuanAccess{chgAccess: base},
			[]string{"Điện thoại|0901 → 0902", "VAT|8 → 10", "Ghi chú|a → b", "Giá trị hợp đồng|1.000 → 2.000", "Bóc tách|Thêm 2 dòng ở Sơn nước"}, nil},
		{"bỏ điện thoại khách + VAT", &chgDuanAccess{chgAccess: base, duan: map[string]bool{"khachSdt": true, "statVat": true}},
			[]string{"Điện thoại|#", "VAT|#", "Ghi chú|a → b"}, []string{"Điện thoại|0901 → 0902", "VAT|8 → 10"}},
		{"bỏ khối Thông tin dự án", &chgDuanAccess{chgAccess: base, duan: map[string]bool{"info": true}},
			[]string{"Điện thoại|#", "VAT|#", "Ghi chú|#", "Giá trị hợp đồng|#", "Bóc tách|Thêm 1 dòng ở Trần thạch cao"}, []string{"Ghi chú|a → b"}},
		{"trường lạ + nhóm số bị ẩn", &chgDuanAccess{chgAccess: chgAccess{can: base.can, secure: map[string]bool{"von": true}}},
			[]string{"Giá trị hợp đồng|#", "Ghi chú|a → b", "VAT|8 → 10"}, []string{"Giá trị hợp đồng|1.000 → 2.000"}},
		{"hạng mục ẩn", &chgDuanAccess{chgAccess: chgAccess{can: base.can, cats: map[string]bool{"3.2.2": true}}},
			[]string{"Bóc tách|Thêm 1 dòng ở Trần thạch cao", "Điện thoại|0901 → 0902"}, []string{"Bóc tách|Thêm 2 dòng ở Sơn nước"}},
	}
	for _, c := range cases {
		got := chgInfoDetails(t, chgSvc(chgInfoFake(), c.acc))
		for _, w := range c.want {
			if _, ok := got[w]; !ok {
				t.Errorf("%s: thiếu %q (có %v)", c.name, w, got)
			}
		}
		for _, w := range c.not {
			if _, ok := got[w]; ok {
				t.Errorf("%s: không được có %q", c.name, w)
			}
		}
	}
}

func TestChangesProjectInfoSecureErr(t *testing.T) {
	acc := &chgDuanAccess{chgAccess: chgAccess{can: map[string]bool{"duan": true}, secureErr: context.DeadlineExceeded}}
	_, err := chgSvc(chgInfoFake(), acc).Changes(chgCtx("c1"), &actor.Actor{U: "nv", R: "staff"}, "DA1", "", "", "")
	if err == nil {
		t.Fatal("lỗi đọc quyền phải trả lỗi, không trả chi tiết")
	}
}
