package users

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

type pfRepo struct{ links map[string][]string }

func (p *pfRepo) PlatformUsers(context.Context) ([]*omap.Map, error) {
	return []*omap.Map{omap.Of("id", "s1", "username", "sa", "role", "super", "cong_ty_id", "c1"),
		omap.Of("id", "md", "username", "y.dezonpro", "role", "staff", "cong_ty_id", nil, "mod_he_thong", true, "vai_tro_id", "r1")}, nil
}
func (p *pfRepo) ModCompanies(context.Context) ([]*omap.Map, error) {
	var out []*omap.Map
	for u, ids := range p.links {
		for _, id := range ids {
			out = append(out, omap.Of("tai_khoan_id", u, "cong_ty_id", id))
		}
	}
	return out, nil
}
func (p *pfRepo) ReplaceModCompanies(_ context.Context, uid any, ids []string, _ string) error {
	p.links[jsval.ToString(uid)] = ids
	return nil
}

type pfStaffRoles struct{ err error }

func (p pfStaffRoles) CheckStaffRole(context.Context, *actor.Actor, string) error { return p.err }

func (r *plRepo) CompanyIDs(context.Context) ([]any, error) { return []any{"c1", "c2"}, nil }

func newPf() (plFix, *pfRepo) {
	f := newPl()
	p := &pfRepo{links: map[string][]string{"md": {"c1"}}}
	f.s.platform, f.s.staffRoles = p, pfStaffRoles{}
	f.r.users["md"] = omap.Of("id", "md", "username", "y.dezonpro", "role", "staff", "cong_ty_id", nil, "active", true,
		"mod_he_thong", true, "vai_tro_id", "r1")
	return f, p
}

func TestPlatformSuperOnly(t *testing.T) {
	f, _ := newPf()
	for _, a := range []*actor.Actor{{UID: "a1", R: "admin", CT: "c1"}, {UID: "md", R: "staff", CT: "c1", Mod: true}, nil} {
		ctx := context.Background()
		_, e1 := f.s.Platform(ctx, a)
		_, e2 := f.s.CreateMod(ctx, a, omap.New())
		_, e3 := f.s.UpdateMod(ctx, a, "md", omap.New())
		if e1 == nil || e2 == nil || e3 == nil {
			t.Errorf("%+v phải bị từ chối: %v %v %v", a, e1, e2, e3)
		}
	}
}

func TestPlatformList(t *testing.T) {
	f, _ := newPf()
	ctx, sup := plSuper()
	out, err := f.s.Platform(ctx, sup)
	if err != nil {
		t.Fatal(err)
	}
	mods := out.Val("mods").([]any)
	m := mods[0].(*omap.Map)
	if len(out.Val("admins").([]any)) != 1 || len(mods) != 1 || m.Val("roleId") != "r1" || len(m.Val("companyIds").([]any)) != 1 || m.Val("allCompanies") != false {
		s, _ := omap.MarshalString(out)
		t.Errorf("kết quả %s", s)
	}
}

func TestCreateMod(t *testing.T) {
	ctx, sup := plSuper()
	body := func(kv ...any) *omap.Map {
		m := omap.Of("username", "Lien", "password", "1234", "hoTen", "Liên", "roleId", "r1", "companyIds", []any{"c1", "c2", "c1"})
		for i := 0; i < len(kv); i += 2 {
			m.Set(kv[i].(string), kv[i+1])
		}
		return m
	}
	for name, b := range map[string]*omap.Map{
		"thiếu vai trò":          body("roleId", nil),
		"vai trò cấp admin":      body("roleId", "r3"),
		"vai trò cấp subadmin":   body("roleId", "r2"),
		"không giao công ty nào": body("companyIds", []any{}),
		"công ty không có":       body("companyIds", []any{"c1", "cX"}),
		"mật khẩu ngắn":          body("password", "1"),
		"chỉ có đuôi":            body("username", ".dezonpro"),
		"trùng tên":              body("username", "y"),
	} {
		f, _ := newPf()
		if _, err := f.s.CreateMod(ctx, sup, b); err == nil || len(f.r.inserts) > 0 {
			t.Errorf("%s: phải bị từ chối trước khi ghi (%v)", name, err)
		}
	}
	f, p := newPf()
	if _, err := f.s.CreateMod(ctx, sup, body()); err != nil {
		t.Fatal(err)
	}
	row := f.r.inserts[0]
	if row.Val("username") != "lien.dezonpro" || row.Val("cong_ty_id") != nil || row.Val("role") != "staff" || row.Val("mod_he_thong") != true ||
		row.Val("mod_tat_ca_ct") != false || row.Val("vai_tro_id") != "r1" {
		s, _ := omap.MarshalString(row)
		t.Errorf("dòng ghi %s", s)
	}
	var got []string
	for u, ids := range p.links {
		if u != "md" {
			got = ids
		}
	}
	if strings.Join(got, ",") != "c1,c2" {
		t.Errorf("công ty giao = %v", got)
	}
}

func TestUpdateMod(t *testing.T) {
	ctx, sup := plSuper()
	f, p := newPf()
	if _, err := f.s.UpdateMod(ctx, sup, "md", omap.Of("roleId", "r1", "allCompanies", true, "companyIds", []any{"c1"})); err != nil {
		t.Fatal(err)
	}
	if f.r.patches[0].Val("mod_tat_ca_ct") != true || len(p.links["md"]) != 0 || strings.Join(f.sess.forgot, ",") != "md" {
		t.Errorf("patch %v, công ty %v, bỏ đệm phiên %v", f.r.patches[0], p.links["md"], f.sess.forgot)
	}
	if _, err := f.s.UpdateMod(ctx, sup, "n1", omap.Of("roleId", "r1", "allCompanies", true)); statusOf(err) != 404 {
		t.Errorf("tài khoản thường: %v", err)
	}
}

// Mod không vào được công ty / vai trò khác bằng đường xếp tài khoản hay form sửa tài khoản, không nằm trong "Chưa thuộc công ty".
func TestModGuards(t *testing.T) {
	ctx, sup := plSuper()
	f, _ := newPf()
	if _, err := f.s.Placement(ctx, sup, "md", omap.Of("congTyId", "c1", "role", "admin")); statusOf(err) != 400 {
		t.Errorf("Placement: %v", err)
	}
	for _, k := range []string{"role", "congTyId", "perms"} {
		if _, err := f.s.AdminUpdateUserGated(ctx, sup, "md", omap.Of(k, "c1")); statusOf(err) != 400 {
			t.Errorf("sửa %s: %v", k, err)
		}
	}
	if len(f.r.patches) != 0 {
		t.Error("không được ghi gì")
	}
	ad := &actor.Actor{UID: "a1", U: "ad.decox", R: "admin", CT: "c1"}
	actx := tenant.With(context.Background(), tenant.Ctx{UID: "a1", Role: "admin", CongTyID: "c1"})
	if _, err := f.s.AdminSetPasswordGated(actx, ad, "md", "123456"); err == nil {
		t.Error("quản trị công ty không được đặt mật khẩu cho Mod")
	}
}

// Mod đọc chính mình: cong_ty_id = công ty đang làm việc; đọc người khác hoặc người khác đọc Mod thì giữ nguyên.
func TestGetByIDMod(t *testing.T) {
	f, _ := newPf()
	md := &actor.Actor{UID: "md", R: "staff", CT: "c2", Mod: true}
	ctx := actor.With(context.Background(), md)
	if u, _ := f.s.GetByID(ctx, "md"); u.Val("cong_ty_id") != "c2" {
		t.Errorf("chính mình: %v", u.Val("cong_ty_id"))
	}
	if u, _ := f.s.GetByID(ctx, "n1"); u.Val("cong_ty_id") != "c1" {
		t.Errorf("người khác: %v", u.Val("cong_ty_id"))
	}
	if u, _ := f.s.GetByID(context.Background(), "md"); u.Val("cong_ty_id") != nil {
		t.Errorf("dòng trong kho bị sửa: %v", u.Val("cong_ty_id"))
	}
}

func TestSetDepartmentRole(t *testing.T) {
	ad := &actor.Actor{UID: "a1", U: "ad.decox", R: "admin", CT: "c1"}
	actx := tenant.With(context.Background(), tenant.Ctx{UID: "a1", Role: "admin", CongTyID: "c1"})
	f, _ := newPf()
	if _, err := f.s.SetDepartmentRole(actx, ad, "n1", omap.Of("roleId", "r1")); err != nil {
		t.Fatal(err)
	}
	if p := f.r.patches[0]; p.Val("vai_tro_id") != "r1" || p.Val("perms") != "" || p.Has("role") || p.Has("cong_ty_id") {
		t.Errorf("patch %v", p)
	}
	for name, c := range map[string]struct {
		a    *actor.Actor
		id   string
		role any
	}{
		"nhân viên gọi":          {&actor.Actor{UID: "n1", R: "staff", CT: "c1"}, "n1", "r1"},
		"subadmin gọi":           {&actor.Actor{UID: "m1", R: "subadmin", CT: "c1"}, "n1", "r1"},
		"đích là chính quản trị": {ad, "a1", "r1"},
		"đích là subadmin":       {ad, "m1", "r1"},
		"đích là Mod":            {ad, "md", "r1"},
		"đích công ty khác":      {ad, "u0", "r1"},
		"vai trò cấp admin":      {ad, "n1", "r3"},
		"vai trò không có":       {ad, "n1", "r9"},
	} {
		f, _ := newPf()
		if _, err := f.s.SetDepartmentRole(actx, c.a, c.id, omap.Of("roleId", c.role)); err == nil || len(f.r.patches) > 0 {
			t.Errorf("%s: phải bị từ chối (%v)", name, err)
		}
	}
	f, _ = newPf()
	f.s.staffRoles = pfStaffRoles{errors.New("vượt quyền")}
	if _, err := f.s.SetDepartmentRole(actx, ad, "n1", omap.Of("roleId", "r1")); err == nil || len(f.r.patches) > 0 {
		t.Errorf("vượt quyền: %v", err)
	}
}
