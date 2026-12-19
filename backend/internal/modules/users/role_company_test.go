package users

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// plRoleCompany: contracts.RoleCompanyChecker giả - vai trò -> công ty dùng được (vai trò không có trong map = mọi công ty).
type plRoleCompany struct {
	allow map[string]string
	calls []string
}

func (p *plRoleCompany) CheckRoleCompany(_ context.Context, roleID, companyID string) error {
	p.calls = append(p.calls, roleID+"@"+companyID)
	if ct, ok := p.allow[roleID]; ok && ct != companyID {
		return apperr.BadRequest(`Vai trò "` + roleID + `" không dùng cho loại công ty này`)
	}
	return nil
}

// Gắn vai trò tự tạo (tạo tài khoản, kéo thả, kéo sang công ty khác vẫn giữ vai trò, xếp nhóm quyền phòng ban): công ty đích sai loại
// -> 400, không ghi gì; tài khoản chưa thuộc công ty / không đổi vai trò lẫn công ty thì không kiểm.
func TestRoleCompanyOnLink(t *testing.T) {
	ctx, sup := plSuper()
	newF := func() (plFix, *plRoleCompany) {
		f := newPl()
		rc := &plRoleCompany{allow: map[string]string{"r1": "c2", "r2": "c1"}}
		f.s.SetRoleCompanyChecker(rc)
		return f, rc
	}
	denied := func(err error) bool {
		return statusOf(err) == 400 && strings.HasSuffix(err.Error(), "không dùng cho loại công ty này")
	}

	// tạo tài khoản theo vai trò
	f, rc := newF()
	_, err := f.s.CreatePlaced(ctx, sup, omap.Of("username", "Hoa", "password", "1234", "congTyId", "c1", "roleId", "r1"))
	if !denied(err) || len(f.r.inserts) > 0 || strings.Join(rc.calls, ",") != "r1@c1" {
		t.Errorf("tạo ở công ty sai loại: %v, ghi %d, kiểm %v", err, len(f.r.inserts), rc.calls)
	}
	f, rc = newF()
	if _, err := f.s.CreatePlaced(ctx, sup, omap.Of("username", "Hoa", "password", "1234", "congTyId", nil, "roleId", "r1")); err != nil ||
		len(rc.calls) > 0 {
		t.Errorf("tạo chưa thuộc công ty: %v, kiểm %v", err, rc.calls)
	}

	for _, c := range []struct {
		n, id string
		data  *omap.Map
		ok    bool
		calls string
	}{
		{"gắn vai trò trong công ty sai loại", "n1", omap.Of("congTyId", "c1", "roleId", "r1"), false, "r1@c1"},
		{"kéo sang công ty khác vẫn giữ vai trò, sai loại", "m1", omap.Of("congTyId", "c2", "roleId", "r2"), false, "r2@c2"},
		{"kéo sang công ty đúng loại", "n1", omap.Of("congTyId", "c2", "roleId", "r1"), true, "r1@c2"},
		{"chưa thuộc công ty gắn vai trò", "u0", omap.Of("congTyId", nil, "roleId", "r2"), true, ""},
		{"đã theo đúng vai trò, không đổi gì", "m1", omap.Of("congTyId", "c1", "roleId", "r2"), true, ""},
		{"bỏ vai trò", "m1", omap.Of("congTyId", "c1", "role", "subadmin", "roleId", nil), true, ""},
	} {
		f, rc := newF()
		_, err := f.s.Placement(ctx, sup, c.id, c.data)
		if c.ok && err != nil || !c.ok && (!denied(err) || len(f.r.patches) > 0 || len(f.drop.calls) > 0) {
			t.Errorf("%s: lỗi %v, ghi %d", c.n, err, len(f.r.patches))
		}
		if got := strings.Join(rc.calls, ","); got != c.calls {
			t.Errorf("%s: kiểm %q, muốn %q", c.n, got, c.calls)
		}
	}

	// super chuyển công ty qua đường sửa tài khoản (adminUpdateUser): tài khoản theo vai trò cũng phải sang công ty đúng loại
	f, rc = newF()
	if _, err := f.s.AdminUpdateUser(ctx, sup, "m1", omap.Of("congTyId", "c2")); !denied(err) || len(f.r.patches) > 0 ||
		strings.Join(rc.calls, ",") != "r2@c2" {
		t.Errorf("sửa tài khoản sang công ty sai loại: %v, ghi %d, kiểm %v", err, len(f.r.patches), rc.calls)
	}
	f, rc = newF()
	if _, err := f.s.AdminUpdateUser(ctx, sup, "m1", omap.Of("congTyId", "c1", "hoTen", "Mai")); err != nil || len(rc.calls) > 0 {
		t.Errorf("sửa tài khoản giữ công ty: %v, kiểm %v", err, rc.calls)
	}

	// quản trị công ty xếp nhóm quyền phòng ban
	ad := &actor.Actor{UID: "a1", U: "ad.decox", R: "admin", CT: "c1"}
	actx := tenant.With(context.Background(), tenant.Ctx{UID: "a1", Role: "admin", CongTyID: "c1"})
	pf, _ := newPf()
	rc = &plRoleCompany{allow: map[string]string{"r1": "c2"}}
	pf.s.SetRoleCompanyChecker(rc)
	if _, err := pf.s.SetDepartmentRole(actx, ad, "n1", omap.Of("roleId", "r1")); !denied(err) || len(pf.r.patches) > 0 {
		t.Errorf("xếp nhóm quyền sai loại: %v, ghi %d", err, len(pf.r.patches))
	}
	rc.allow = map[string]string{"r1": "c1"}
	if _, err := pf.s.SetDepartmentRole(actx, ad, "n1", omap.Of("roleId", "r1")); err != nil || len(pf.r.patches) != 1 {
		t.Errorf("xếp nhóm quyền đúng loại: %v", err)
	}
	if got := strings.Join(rc.calls, ","); got != "r1@c1,r1@c1" {
		t.Errorf("kiểm %q", got)
	}
	// bỏ nhóm quyền: không kiểm loại
	rc.calls = nil
	if _, err := pf.s.SetDepartmentRole(actx, ad, "n1", omap.Of("roleId", nil)); err != nil || len(rc.calls) > 0 {
		t.Errorf("bỏ nhóm quyền: %v, kiểm %v", err, rc.calls)
	}
}
