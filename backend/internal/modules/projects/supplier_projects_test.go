package projects

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// pendRepo: kho của statSvc + thêm / tìm / sửa dự án trong bộ nhớ.
type pendRepo struct{ statSuppliers }

func (p pendRepo) InsertProject(_ context.Context, row *omap.Map) ([]*omap.Map, error) {
	p.projects = append(p.projects, row)
	return []*omap.Map{row}, nil
}
func (p pendRepo) FindProject(_ context.Context, ma any) ([]*omap.Map, error) {
	for _, r := range p.projects {
		if r.Val("ma_da") == ma {
			return []*omap.Map{r}, nil
		}
	}
	return nil, nil
}
func (p pendRepo) UpdateProject(ctx context.Context, ma any, patch *omap.Map) ([]*omap.Map, error) {
	rows, _ := p.FindProject(ctx, ma)
	for _, r := range rows {
		omap.Assign(r, patch)
	}
	return rows, nil
}

func maList(list []any) string {
	out := []string{}
	for _, p := range list {
		out = append(out, jsval.S(jsval.AsMap(p).Val("maDA")))
	}
	return strings.Join(out, ",")
}

// Phiếu IT #118: tài khoản nhà cung cấp thấy dự án của mình (dòng NCC đã mở, tự tạo, NCC gắn trên dezon.vn), dự án chờ duyệt chỉ người
// tạo thấy; đề xuất = phần còn lại không chờ duyệt, không có giá; dự án NCC tạo mang choDuyet tới khi người duyệt (không phải NCC) duyệt.
func TestSupplierProjects(t *testing.T) {
	all := itemAccess{tabs: "*"}
	h := statHider{fakeNcc{viewer: "nv1", open: map[string]bool{"ncc-a": true, "dulux": true}}}
	acc := statAccess{itemAccess: all, rules: coCo{h, true}}
	_, _, r, l := statSvc(t, acc, 1)
	s := New(Deps{Repo: pendRepo{statSuppliers{r, l}}, Access: acc})
	r.projects[1].Set("cho_duyet", true)                         // B0: chờ duyệt, người khác tạo
	r.projects[3].Set("nguoi_tao", "NV1").Set("cho_duyet", true) // D0: chờ duyệt, chính mình tạo
	a := kdStaff()
	ctx := actor.With(kdCtx(), a)
	mine, err := s.GetProjectsFor(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	if got := maList(mine); got != "A0,C0,D0" { // C0: Dulux trên dezon.vn
		t.Errorf("dự án của NCC = %s", got)
	}
	sg, err := s.SuggestedProjects(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	ps := jsval.AsArray(sg.Val("projects"))
	if got := maList(ps); got != "P,H" {
		t.Errorf("đề xuất = %s", got)
	}
	for _, p := range ps {
		for _, k := range []string{"tong", "lines", "diaChi", "khachHang", "sdt"} {
			if jsval.AsMap(p).Has(k) {
				t.Errorf("đề xuất lộ khoá %s", k)
			}
		}
	}
	// tạo dự án: NCC -> chờ duyệt; NCC không duyệt được
	p, err := s.CreateProject(ctx, omap.Of("maDA", "N1", "ten", "Mới"))
	if err != nil || p.Val("choDuyet") != true {
		t.Fatalf("NCC tạo: %v %v", p, err)
	}
	if _, err := s.ApproveSupplierProject(ctx, a, "N1"); err == nil || err.Error() != msgDuyetDAKhongQuyen {
		t.Errorf("NCC tự duyệt dự án: %v", err)
	}
	// admin (không phải NCC) duyệt
	ad := &actor.Actor{UID: "ad", U: "admin1", R: "admin"}
	p, err = s.ApproveSupplierProject(actor.With(kdCtx(), ad), ad, "N1")
	if err != nil || p.Has("choDuyet") {
		t.Fatalf("admin duyệt: %v %v", p, err)
	}
	if row, _ := (pendRepo{statSuppliers{r, l}}).FindProject(ctx, "N1"); row[0].Val("nguoi_duyet") != "admin1" {
		t.Errorf("người duyệt = %v", row[0].Val("nguoi_duyet"))
	}
	// tài khoản thường: tạo không chờ duyệt, đề xuất rỗng
	plain := New(Deps{Repo: pendRepo{statSuppliers{r, l}}, Access: statAccess{itemAccess: all, rules: coCo{h, false}}})
	if p, err := plain.CreateProject(ctx, omap.Of("maDA", "N2", "ten", "Thường")); err != nil || p.Has("choDuyet") {
		t.Errorf("nhân viên tạo: %v %v", p, err)
	}
	if sg, _ := plain.SuggestedProjects(ctx, a); sg.Val("supplierAccount") != false || len(jsval.AsArray(sg.Val("projects"))) != 0 {
		t.Errorf("đề xuất của nhân viên: %v", sg)
	}
}
