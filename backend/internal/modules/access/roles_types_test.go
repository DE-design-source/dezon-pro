package access

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// fakeTypes: loại công ty tự thêm (contracts.CompanyTypeChecker) = mọi khoá bắt đầu bằng "tu-".
type fakeTypes struct{}

func (fakeTypes) CustomCompanyType(_ context.Context, k string) (bool, error) {
	return strings.HasPrefix(k, "tu-"), nil
}

// Vai trò theo loại công ty: kiểm khoá (loại có sẵn / tự thêm), bỏ trùng, tối đa 50; PATCH chỉ đổi khi có gửi.
func TestRoleCompanyTypesCRUD(t *testing.T) {
	f := roleWorld()
	s := roleSvc(f)
	s.SetCompanyTypeChecker(fakeTypes{})
	ctx := context.Background()

	many := make([]any, 51)
	for i := range many {
		many[i] = "tu-" + strings.Repeat("a", i+1)
	}
	bad := []struct {
		name  string
		types any
		msg   string
	}{
		{"khoá lạ", []any{"ncc", "khong-co"}, "Loại công ty không hợp lệ: khong-co"},
		{"khoá rỗng", []any{" "}, "Loại công ty không hợp lệ: "},
		{"không phải chuỗi", []any{float64(1)}, "Loại công ty không hợp lệ: 1"},
		{"không phải mảng", "ncc", msgRoleTypesShape},
		{"quá 50", many, msgRoleTypesMany},
	}
	for _, c := range bad {
		_, err := s.CreateRole(ctx, superA, omap.Of("name", "Mới", "baseRole", "staff", "companyTypes", c.types))
		if status(err) != 400 || err.Error() != c.msg {
			t.Errorf("tạo, %s: %v", c.name, err)
		}
		_, err = s.UpdateRole(ctx, superA, "r1", omap.Of("companyTypes", c.types))
		if status(err) != 400 || err.Error() != c.msg {
			t.Errorf("sửa, %s: %v", c.name, err)
		}
	}
	if len(f.roles) != 2 || len(roleTypes(f.roles["r1"].Val("loai_cong_ty"))) != 0 {
		t.Fatal("khoá sai mà vẫn ghi")
	}

	out, err := s.CreateRole(ctx, superA, omap.Of("name", "NCC", "baseRole", "staff",
		"companyTypes", []any{" ncc ", "tu-dai-ly", "ncc"}))
	if err != nil {
		t.Fatal(err)
	}
	if got := js(t, out); !strings.HasSuffix(got, `"userIds":[],"companyTypes":["ncc","tu-dai-ly"]}}`) {
		t.Errorf("tạo = %s", got)
	}
	// thiếu companyTypes: không ghi cột (mặc định rỗng của database = mọi loại)
	if _, err := s.CreateRole(ctx, superA, omap.Of("name", "Chung", "baseRole", "staff")); err != nil {
		t.Fatal(err)
	}
	if f.roles["r102"].Has("loai_cong_ty") {
		t.Errorf("tạo không gửi loại vẫn ghi cột: %s", js(t, f.roles["r102"]))
	}

	// PATCH không gửi companyTypes: giữ; gửi: thay; gửi [] / null: về mọi loại
	if _, err := s.UpdateRole(ctx, superA, "r101", omap.Of("name", "NCC 2")); err != nil {
		t.Fatal(err)
	}
	if got := js(t, roleTypes(f.roles["r101"].Val("loai_cong_ty"))); got != `["ncc","tu-dai-ly"]` {
		t.Errorf("sửa tên làm mất loại: %s", got)
	}
	out, err = s.UpdateRole(ctx, superA, "r101", omap.Of("companyTypes", []any{"kts"}))
	if err != nil || !strings.HasSuffix(js(t, out), `"companyTypes":["kts"]}}`) {
		t.Errorf("sửa loại = %v %v", out, err)
	}
	for _, v := range []any{[]any{}, nil} {
		out, err = s.UpdateRole(ctx, superA, "r101", omap.Of("companyTypes", v))
		if err != nil || !strings.HasSuffix(js(t, out), `"companyTypes":[]}}`) {
			t.Errorf("bỏ loại (%v) = %v %v", v, out, err)
		}
	}
	// không nối settings: chỉ nhận loại có sẵn
	s2 := roleSvc(f)
	if _, err := s2.UpdateRole(ctx, superA, "r101", omap.Of("companyTypes", []any{"tu-dai-ly"})); status(err) != 400 {
		t.Errorf("chưa nối settings mà nhận loại tự thêm: %v", err)
	}
}

// typedWorld: cA loại ncc, cB chưa phân loại; r1 mọi loại, r2 chỉ ncc, r3 chỉ kts (đều cấp Nhân viên).
func typedWorld() *roleFake {
	f := newRoleFake()
	f.company("cA", "").company("cB", "").user("adA", "admin", "", "cA").user("adB", "admin", "", "cB")
	f.companies["cA"].Set("phan_loai", "ncc")
	q := omap.Of("qs", omap.Of("boc", []any{"view"}))
	f.grant("cA", "", omap.Of("qs", omap.Of("*", []any{"view", "edit"})), "")
	f.grant("cB", "", omap.Of("qs", omap.Of("*", []any{"view", "edit"})), "")
	f.role("r1", "Chung", "staff", q).role("r2", "Kho NCC", "staff", q).role("r3", "KTS", "staff", q)
	f.roles["r2"].Set("loai_cong_ty", []any{"ncc"})
	f.roles["r3"].Set("loai_cong_ty", []string{"kts"}) // database trả text[] dạng nào cũng chuẩn hoá được
	return f
}

// Quản trị công ty chỉ thấy / xếp được vai trò dùng cho loại công ty mình; super thấy hết.
func TestStaffRolesByCompanyType(t *testing.T) {
	f := typedWorld()
	s := New(Deps{Repo: f})
	ctx := context.Background()
	adA := &actor.Actor{UID: "adA", U: "adA", R: "admin", CT: "cA"}
	adB := &actor.Actor{UID: "adB", U: "adB", R: "admin", CT: "cB"}
	sa := &actor.Actor{UID: "s", U: "s", R: "super"}
	ids := func(a *actor.Actor) string {
		out, err := s.StaffRoles(ctx, a)
		if err != nil {
			t.Fatal(err)
		}
		var l []string
		for _, r := range out.Val("roles").([]any) {
			l = append(l, r.(*omap.Map).Val("id").(string))
		}
		return strings.Join(l, ",")
	}
	if got := ids(adA); got != "r1,r2" {
		t.Errorf("công ty ncc thấy %s", got)
	}
	if got := ids(adB); got != "r1" {
		t.Errorf("công ty chưa phân loại thấy %s", got)
	}
	if got := ids(sa); got != "r1,r2,r3" {
		t.Errorf("super thấy %s", got)
	}
	out, _ := s.StaffRoles(ctx, adA)
	if got := js(t, out.Val("roles").([]any)[1]); got != `{"id":"r2","name":"Kho NCC","allowed":true,"companyTypes":["ncc"]}` {
		t.Errorf("phần tử = %s", got)
	}

	for _, c := range []struct {
		a   *actor.Actor
		rid string
		ok  bool
	}{{adA, "r1", true}, {adA, "r2", true}, {adA, "r3", false}, {adB, "r2", false}, {adB, "r1", true}, {sa, "r3", true}} {
		err := s.CheckStaffRole(ctx, c.a, c.rid)
		if c.ok && err != nil {
			t.Errorf("%s xếp %s: %v", c.a.UID, c.rid, err)
		}
		if !c.ok && (status(err) != 400 || !strings.HasSuffix(err.Error(), `" không dùng cho loại công ty này`)) {
			t.Errorf("%s xếp %s phải bị từ chối: %v", c.a.UID, c.rid, err)
		}
	}
}

// CheckRoleCompany: chặn gắn vai trò ở công ty sai loại (super kéo thả / tạo tài khoản), rỗng = mọi loại.
func TestCheckRoleCompany(t *testing.T) {
	f := typedWorld()
	s := New(Deps{Repo: f})
	ctx := context.Background()
	if err := s.CheckRoleCompany(ctx, "r3", "cA"); status(err) != 400 || err.Error() != `Vai trò "KTS" không dùng cho loại công ty này` {
		t.Errorf("r3 ở công ty ncc = %v", err)
	}
	if err := s.CheckRoleCompany(ctx, "r2", "cB"); status(err) != 400 {
		t.Errorf("r2 ở công ty chưa phân loại = %v", err)
	}
	for _, c := range [][2]string{{"r2", "cA"}, {"r1", "cA"}, {"r1", "cB"}, {"r3", ""}, {"", "cA"}, {"r3", "khong-co"}} {
		if err := s.CheckRoleCompany(ctx, c[0], c[1]); err != nil {
			t.Errorf("%v = %v", c, err)
		}
	}
	if err := s.CheckRoleCompany(ctx, "khong-co", "cA"); status(err) != 404 {
		t.Errorf("vai trò không có = %v", err)
	}
	// đổi loại công ty sau khi gắn: không tự gỡ, quyền vẫn tính như cũ
	f.user("nv", "staff", "", "cA")
	f.link("nv", "r2")
	f.companies["cA"].Set("phan_loai", "kts")
	if ok, err := s.Can(ctx, &actor.Actor{UID: "nv", U: "nv", R: "staff", CT: "cA"}, "qs", "boc", "view"); err != nil || !ok {
		t.Errorf("đổi loại công ty làm mất quyền: %v %v", ok, err)
	}
}
