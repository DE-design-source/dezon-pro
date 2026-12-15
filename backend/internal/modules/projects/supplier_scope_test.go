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

// coCo: luật có HidesRow và cờ tài khoản nhà cung cấp như access.ownerRules.
type coCo struct {
	statHider
	seller bool
}

func (c coCo) HidesRow(owner string) bool { return c.seller && c.statHider.HidesRow(owner) }
func (c coCo) SupplierAccount() bool      { return c.seller }

// VisibleProjects = đúng danh sách GetProjectsFor (mã, tên, tên bản nháp, thứ tự) với mọi loại tài khoản; supplier chỉ bật với tài khoản
// nhà cung cấp; lỗi đọc quyền trả nguyên.
func TestVisibleProjects(t *testing.T) {
	all := itemAccess{tabs: "*"}
	h := statHider{fakeNcc{viewer: "nv1", open: map[string]bool{"ncc-a": true}}}
	for _, c := range []struct {
		ten      string
		acc      contracts.AccessChecker
		supplier bool
		want     string
	}{
		{"không nối quyền", nil, false, ""},
		{"không có luật", all, false, ""},
		{"nhân viên có luật giá", statAccess{itemAccess: all, rules: coCo{h, false}}, false, ""},
		{"tài khoản nhà cung cấp", statAccess{itemAccess: all, rules: coCo{h, true}}, true, "A0,D0"},
		{"luật không khai cờ: đóng", statAccess{itemAccess: all, rules: h}, true, "A0,D0"},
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
