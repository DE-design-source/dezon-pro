package access

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// Mod của Dezon Pro: quyền = trần của công ty đang làm việc ∩ quyền vai trò, đổi theo công ty của request; không có công ty -> không quyền.
func TestModEffective(t *testing.T) {
	f := newRoleFake()
	f.company("cA", "").company("cB", "").user("m1", "staff", "", "")
	f.grant("cA", "", omap.Of("qs", omap.Of("*", []any{"view", "create", "edit"})), "")
	f.grant("cB", "", omap.Of("qs", omap.Of("boc", []any{"view"})), "")
	f.role("r1", "QS", "staff", omap.Of("qs", omap.Of("boc", []any{"view", "edit"}))).link("m1", "r1")
	s := New(Deps{Repo: f})
	for _, c := range []struct {
		ct         any
		view, edit bool
	}{{"cA", true, true}, {"cB", true, false}, {nil, false, false}} {
		a := &actor.Actor{UID: "m1", U: "m", R: "staff", CT: c.ct, Mod: true}
		v, err1 := s.Can(context.Background(), a, "qs", "boc", "view")
		e, err2 := s.Can(context.Background(), a, "qs", "boc", "edit")
		k, err3 := s.Can(context.Background(), a, "kinhdoanh", "", "view")
		if err1 != nil || err2 != nil || err3 != nil || v != c.view || e != c.edit || k {
			t.Errorf("công ty %v: xem %v, sửa %v, kinh doanh %v (%v %v %v)", c.ct, v, e, k, err1, err2, err3)
		}
	}
	// tài khoản chưa thuộc công ty nhưng không phải Mod: vẫn không có quyền dù Actor mang công ty
	if v, _ := s.Can(context.Background(), &actor.Actor{UID: "m1", R: "staff", CT: "cA"}, "qs", "boc", "view"); v {
		t.Error("tài khoản không phải Mod phải theo công ty trong database")
	}
}

// Nhóm quyền phòng ban: quản trị công ty chỉ thấy tên vai trò cấp Nhân viên, không xếp được nhóm quyền vượt quyền của mình.
func TestStaffRoles(t *testing.T) {
	f := newRoleFake()
	f.company("cA", "").user("ad", "admin", "", "cA").user("nv", "staff", "", "cA")
	f.grant("cA", "", omap.Of("qs", omap.Of("*", []any{"view", "edit"})), "")
	f.grant("cA", "ad", omap.Of("qs", omap.Of("boc", []any{"view", "edit"})), "")
	f.role("r1", "QS", "staff", omap.Of("qs", omap.Of("boc", []any{"view"}), "kinhdoanh", omap.Of("*", []any{"view"})))
	f.role("r2", "Kho", "staff", omap.Of("qs", omap.Of("sanpham", []any{"view"})))
	f.role("r3", "Trưởng", "subadmin", omap.Of("qs", omap.Of("boc", []any{"view"})))
	s := New(Deps{Repo: f})
	ad := &actor.Actor{UID: "ad", U: "ad", R: "admin", CT: "cA"}
	out, err := s.StaffRoles(context.Background(), ad)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]any{}
	for _, r := range out.Val("roles").([]any) {
		m := r.(*omap.Map)
		if m.Has("grants") {
			t.Error("không trả bộ quyền cho quản trị công ty")
		}
		got[m.Val("id").(string)] = m.Val("allowed")
	}
	// r1 có Kinh doanh ngoài trần công ty: phần đó không có hiệu lực nên vẫn xếp được
	if len(got) != 2 || got["r1"] != true || got["r2"] != false {
		t.Errorf("danh sách = %v", got)
	}
	ctx := context.Background()
	if err := s.CheckStaffRole(ctx, ad, "r1"); err != nil {
		t.Errorf("r1: %v", err)
	}
	for _, id := range []string{"r2", "r3", "khong-co"} {
		if err := s.CheckStaffRole(ctx, ad, id); err == nil {
			t.Errorf("%s phải bị từ chối", id)
		}
	}
	if err := s.CheckStaffRole(ctx, &actor.Actor{UID: "nv", R: "staff", CT: "cA"}, "r1"); err == nil {
		t.Error("nhân viên không được xếp nhóm quyền")
	}
	if err := s.CheckStaffRole(ctx, &actor.Actor{UID: "s", R: "super"}, "r2"); err != nil {
		t.Errorf("super: %v", err)
	}
}
