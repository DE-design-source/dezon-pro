package projects

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
)

var _ contracts.ProjectVisibility = (*Service)(nil)

// coCo: luật có HidesRow và SupplierAccount (mức mặc định "Ẩn") như access.ownerRules.
type coCo struct {
	statHider
	seller bool
}

func (c coCo) HidesRow(owner string) bool { return c.seller && c.statHider.HidesRow(owner) }
func (c coCo) SupplierAccount() bool      { return c.seller }

// VisibleProjects = đúng danh sách GetProjectsFor (mã, tên, tên bản nháp, thứ tự) với mọi loại tài khoản; supplier (lọc dự án) chỉ
// bật khi mức mặc định là "Ẩn"; mặc định "Thấy" có mức riêng từng thương hiệu vẫn thấy mọi dự án, kể cả dự án chưa có dòng; lỗi đọc
// quyền trả nguyên.
func TestVisibleProjects(t *testing.T) {
	all := itemAccess{tabs: "*"}
	h := statHider{fakeNcc{viewer: "nv1", open: map[string]bool{"hãng a": true}}}
	const het = "A0,B0,C0,D0,P,H"
	for _, c := range []struct {
		ten      string
		acc      contracts.AccessChecker
		supplier bool
		want     string
	}{
		{"không nối quyền", nil, false, het},
		{"không có luật", all, false, het},
		{"mặc định Thấy, có mức riêng", statAccess{itemAccess: all, rules: coCo{h, false}}, false, het},
		{"mặc định Ẩn", statAccess{itemAccess: all, rules: coCo{h, true}}, true, "A0,D0"},
		{"luật không khai mặc định: không lọc", statAccess{itemAccess: all, rules: h}, false, het},
	} {
		s, _, r, _ := statSvc(t, c.acc, 1)
		r.projects[3].Set("nguoi_tao", "NV1") // D0: người xem tự tạo, chưa có dòng
		r.projects[0].Set("ten_du_an", "Nhà A").Set("ten_ban_nhap", "V2")
		list, supplier, err := s.VisibleProjects(kdCtx(), kdStaff())
		if err != nil || supplier != c.supplier {
			t.Errorf("%s: supplier = %v %v", c.ten, supplier, err)
			continue
		}
		ps, err := s.GetProjectsFor(kdCtx(), kdStaff())
		if err != nil {
			t.Fatal(err)
		}
		want, ma := []contracts.ProjectBrief{}, []string{}
		for _, p := range ps {
			m := jsval.AsMap(p)
			want = append(want, contracts.ProjectBrief{MaDA: jsval.S(m.Val("maDA")), Ten: jsval.S(m.Val("ten")), TenBanNhap: jsval.S(m.Val("tenBanNhap"))})
			ma = append(ma, jsval.S(m.Val("maDA")))
		}
		if len(want) == 0 || !slices.Equal(list, want) {
			t.Errorf("%s: thấy %v, GET /projects %v", c.ten, list, want)
		}
		if got := strings.Join(ma, ","); c.want != "" && got != c.want {
			t.Errorf("%s: thấy %s", c.ten, got)
		}
	}
	loi := errors.New("lỗi đọc quyền")
	s, _, _, _ := statSvc(t, loiLuat{all, loi}, 1)
	if _, _, err := s.VisibleProjects(kdCtx(), kdStaff()); !errors.Is(err, loi) {
		t.Errorf("lỗi đọc quyền: %v", err)
	}
}

type loiLuat struct {
	itemAccess
	loi error
}

func (l loiLuat) OwnerRules(context.Context, *actor.Actor, string) (contracts.OwnerRules, error) {
	return nil, l.loi
}

// Mặc định "Ẩn": bootstrap với mã dự án không được thấy trả lines rỗng như dự án không có (không lộ dòng qua đoán mã); dự án được
// thấy vẫn có dòng.
func TestBootstrapHiddenProject(t *testing.T) {
	all := itemAccess{tabs: "*"}
	h := statHider{fakeNcc{viewer: "nv1", open: map[string]bool{"hãng a": true}}}
	s, _, _, _ := statSvc(t, statAccess{itemAccess: all, rules: coCo{h, true}}, 1)
	for ma, co := range map[string]bool{"A0": true, "B0": false} {
		out, err := s.BootstrapFor(kdCtx(), kdStaff(), ma)
		if err != nil {
			t.Fatal(err)
		}
		if n := len(jsval.AsArray(out.Val("lines"))); (n > 0) != co {
			t.Errorf("%s: %d dòng, muốn có dòng = %v", ma, n, co)
		}
	}
}

func TestGetProjectFor_SupplierAndShared(t *testing.T) {
	all := itemAccess{tabs: "*"}
	h := statHider{fakeNcc{viewer: "nv1", open: map[string]bool{"hãng a": true}}}
	s, _, _, _ := statSvc(t, statAccess{itemAccess: all, rules: coCo{h, true}}, 1)
	if p, err := s.GetProjectFor(kdCtx(), kdStaff(), "A0"); err != nil || p == nil || p.Val("maDA") != "A0" {
		t.Fatalf("dự án được thấy A0: %v %v", p, err)
	}
	if p, err := s.GetProjectFor(kdCtx(), kdStaff(), "B0"); err != nil || p != nil {
		t.Fatalf("dự án bị ẩn B0 phải trả nil: %v %v", p, err)
	}
	shSvc, shCtx, shActor := zzShareSvc(zzShare("selected", "DZ1"))
	if p, err := shSvc.GetProjectFor(shCtx, shActor, "DZ1"); err != nil || p == nil || p.Val("dungChung") != true {
		t.Fatalf("dự án chia sẻ DZ1 phải trả dungChung=true: %v %v", p, err)
	}
	if p, err := shSvc.GetProjectFor(shCtx, shActor, "DZ2"); err != nil || p != nil {
		t.Fatalf("dự án không chia sẻ phải trả nil: %v %v", p, err)
	}
}
