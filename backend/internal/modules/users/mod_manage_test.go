package users

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Mod quản lý tài khoản ở công ty được giao (2026-12-17).

// modAt: Mod "md" (được giao cts) đang làm việc ở công ty ct, kèm context như middleware Tenant dựng.
func modAt(ct string, cts ...string) (context.Context, *actor.Actor) {
	a := &actor.Actor{UID: "md", U: "y.dezonpro", R: "staff", CT: ct, Mod: true, Cts: cts}
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "md", Role: "staff", CongTyID: ct})
	return actor.With(ctx, a), a
}

func newModFix() plFix {
	f, _ := newPf()
	f.r.users["d1"] = omap.Of("id", "d1", "username", "dev", "role", "super", "la_dev", true, "cong_ty_id", "c1", "active", true)
	f.r.users["md2"] = omap.Of("id", "md2", "username", "z.dezonpro", "role", "staff", "cong_ty_id", nil, "active", true,
		"mod_he_thong", true, "vai_tro_id", "r1")
	return f
}

func TestModCreateUsers(t *testing.T) {
	ctx, md := modAt("c1", "c1")
	for _, role := range []string{"admin", "staff"} {
		f := newModFix()
		out, err := f.s.AdminCreateUserGated(ctx, md, omap.Of("username", "moi", "password", "1234", "role", role, "congTyId", "c1"))
		if err != nil {
			t.Fatalf("Mod tạo %s: %v", role, err)
		}
		if row := f.r.inserts[0]; row.Val("role") != role || row.Val("cong_ty_id") != "c1" || out.Val("username") != "moi.decox" {
			t.Errorf("Mod tạo %s: ghi %v", role, row)
		}
	}
	cases := []struct {
		n      string
		data   *omap.Map
		status int
		msg    string
	}{
		{"vai trò super", omap.Of("username", "x", "password", "1234", "role", "super"), 403, msgModTargetTop},
		{"cờ Dev", omap.Of("username", "x", "password", "1234", "role", "staff", "dev", true), 403, msgModTargetTop},
		{"subadmin", omap.Of("username", "x", "password", "1234", "role", "subadmin"), 400, msgSubAdminShut},
		{"công ty không giao", omap.Of("username", "x", "password", "1234", "congTyId", "c2"), 403, msgModCtOut},
	}
	for _, c := range cases {
		f := newModFix()
		_, err := f.s.AdminCreateUserGated(ctx, md, c.data)
		if statusOf(err) != c.status || apperr.Message(err) != c.msg || len(f.r.inserts) != 0 {
			t.Errorf("%s: %v (%d), muốn %d %q", c.n, err, statusOf(err), c.status, c.msg)
		}
	}
	// công ty được giao nhưng không phải công ty đang làm việc: chọn công ty đó trước
	ctx2, md2 := modAt("c1", "c1", "c2")
	f := newModFix()
	if _, err := f.s.AdminCreateUserGated(ctx2, md2, omap.Of("username", "x", "password", "1234", "congTyId", "c2")); statusOf(err) != 400 ||
		apperr.Message(err) != msgModCtSwitch || len(f.r.inserts) != 0 {
		t.Errorf("công ty được giao khác: %v", err)
	}
}

// Mod làm việc ở công ty không được giao (không qua được middleware, gọi thẳng service cũng bị chặn).
func TestModCompanyNotAssigned(t *testing.T) {
	ctx, md := modAt("c2", "c1")
	f := newModFix()
	_, e1 := f.s.AdminListUsersGated(ctx, md)
	_, e2 := f.s.AdminCreateUserGated(ctx, md, omap.Of("username", "x", "password", "1234"))
	_, e3 := f.s.AdminUpdateUserGated(ctx, md, "n1", omap.Of("hoTen", "X"))
	_, e4 := f.s.AdminSetPasswordGated(ctx, md, "n1", "12345")
	_, e5 := f.s.AdminSetActiveGated(ctx, md, "n1", false)
	_, e6 := f.s.AdminDeleteUserGated(ctx, md, "n1")
	for i, err := range []error{e1, e2, e3, e4, e5, e6} {
		if statusOf(err) != 403 || apperr.Message(err) != msgModCtOut {
			t.Errorf("lệnh %d: %v", i+1, err)
		}
	}
	if len(f.r.inserts)+len(f.r.patches) != 0 {
		t.Error("không được ghi gì")
	}
}

func TestModTargets(t *testing.T) {
	ctx, md := modAt("c1", "c1")
	ops := map[string]func(s *Service, id string) error{
		"sửa": func(s *Service, id string) error {
			_, err := s.AdminUpdateUserGated(ctx, md, id, omap.Of("hoTen", "X"))
			return err
		},
		"đặt mật khẩu": func(s *Service, id string) error { _, err := s.AdminSetPasswordGated(ctx, md, id, "12345"); return err },
		"khoá":         func(s *Service, id string) error { _, err := s.AdminSetActiveGated(ctx, md, id, false); return err },
		"xoá":          func(s *Service, id string) error { _, err := s.AdminDeleteUserGated(ctx, md, id); return err },
	}
	for n, op := range ops {
		for id, msg := range map[string]string{"s1": msgModTargetTop, "d1": msgModTargetTop, "md": msgModTargetMod, "md2": msgModTargetMod} {
			f := newModFix()
			if err := op(f.s, id); statusOf(err) != 403 || apperr.Message(err) != msg || len(f.r.patches) != 0 {
				t.Errorf("%s %s: %v", n, id, err)
			}
		}
	}
	// tài khoản công ty khác: không tìm thấy
	f := newModFix()
	f.r.users["x2"] = omap.Of("id", "x2", "username", "k.decox2", "role", "staff", "cong_ty_id", "c2", "active", true)
	if _, err := f.s.AdminUpdateUserGated(ctx, md, "x2", omap.Of("hoTen", "X")); apperr.Message(err) != msgNotFound || len(f.r.patches) != 0 {
		t.Errorf("công ty khác: %v", err)
	}
	// nâng nhân viên lên super: 403, không ghi
	if _, err := f.s.AdminUpdateUserGated(ctx, md, "n1", omap.Of("role", "super")); statusOf(err) != 403 || len(f.r.patches) != 0 {
		t.Errorf("nâng lên super: %v", err)
	}
	// quản trị công ty: sửa, hạ xuống nhân viên, đặt mật khẩu được (admin công ty thì không)
	f = newModFix()
	if _, err := f.s.AdminUpdateUserGated(ctx, md, "a1", omap.Of("hoTen", "Ad", "role", "staff")); err != nil || f.r.users["a1"].Val("role") != "staff" {
		t.Errorf("Mod hạ admin: %v, role %v", err, f.r.users["a1"].Val("role"))
	}
	if _, err := f.s.AdminUpdateUserGated(ctx, md, "n1", omap.Of("role", "admin")); err != nil || f.r.users["n1"].Val("role") != "admin" {
		t.Errorf("Mod nâng nhân viên lên admin: %v", err)
	}
	if _, err := f.s.AdminSetPasswordGated(ctx, md, "a1", "12345"); err != nil {
		t.Errorf("Mod đặt mật khẩu admin: %v", err)
	}
	actx := tenant.With(context.Background(), tenant.Ctx{UID: "a2", Role: "admin", CongTyID: "c1"})
	if _, err := newModFix().s.AdminUpdateUserGated(actx, &actor.Actor{UID: "a2", R: "admin", CT: "c1"}, "a1", omap.Of("hoTen", "Ad")); apperr.Message(err) != msgAdminOnlySuper {
		t.Errorf("admin công ty sửa admin khác: %v", err)
	}
}

// HTTP: Mod ở công ty được giao qua được nhóm /users như quản trị công ty; nhân viên thường / Mod ở công ty khác 403.
func TestModUsersHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	f := newModFix()
	hit := func(a *actor.Actor) (int, string) {
		e := gin.New()
		e.Use(func(c *gin.Context) {
			actor.Set(c, a)
			ctx := tenant.With(c.Request.Context(), tenant.Ctx{UID: a.UID, Role: a.R, CongTyID: a.CT})
			c.Request = c.Request.WithContext(actor.With(ctx, a))
		})
		f.s.RegisterRoutes(e.Group("/api/v1"))
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest("PUT", "/api/v1/users/n1/active", nil)) // không gửi active = khoá
		return w.Code, w.Body.String()
	}
	if st, body := hit(&actor.Actor{UID: "md", R: "staff", CT: "c1", Mod: true, Cts: []string{"c1"}}); st != 200 {
		t.Errorf("Mod công ty được giao: %d %s", st, body)
	}
	for n, a := range map[string]*actor.Actor{
		"nhân viên":              {UID: "n1", R: "staff", CT: "c1"},
		"Mod công ty không giao": {UID: "md", R: "staff", CT: "c2", Mod: true, Cts: []string{"c1"}},
	} {
		if st, body := hit(a); st != 403 || body != `{"error":"Không có quyền (chỉ Admin)"}` {
			t.Errorf("%s: %d %s", n, st, body)
		}
	}
}

// Mod tạo / sửa Mod khác qua /users/platform trong phạm vi công ty của mình.
func TestModPlatform(t *testing.T) {
	ctx, md := modAt("c1", "c1")
	body := func(kv ...any) *omap.Map {
		m := omap.Of("username", "lien", "password", "1234", "roleId", "r1", "companyIds", []any{"c1"})
		for i := 0; i < len(kv); i += 2 {
			m.Set(kv[i].(string), kv[i+1])
		}
		return m
	}
	f, p := newPf()
	if _, err := f.s.CreateMod(ctx, md, body()); err != nil || len(f.r.inserts) != 1 || len(p.links) != 2 {
		t.Fatalf("Mod tạo Mod tập con: %v, công ty giao %v", err, p.links)
	}
	for n, b := range map[string]*omap.Map{
		"công ty ngoài phạm vi": body("companyIds", []any{"c1", "c2"}),
		"tất cả công ty":        body("allCompanies", true),
	} {
		f, _ := newPf()
		if _, err := f.s.CreateMod(ctx, md, b); statusOf(err) != 403 || apperr.Message(err) != msgModScopeWide || len(f.r.inserts) != 0 {
			t.Errorf("%s: %v", n, err)
		}
	}
	// Mod "tất cả công ty" giao được tất cả
	f, _ = newPf()
	f.r.users["md"].Set("mod_tat_ca_ct", true)
	if _, err := f.s.CreateMod(ctx, md, body("allCompanies", true)); err != nil {
		t.Errorf("Mod tất cả công ty: %v", err)
	}
	// sửa: chính mình, Mod phạm vi rộng hơn -> 403; Mod trong phạm vi -> được
	f, p = newPf()
	f.r.users["m2"] = omap.Of("id", "m2", "username", "b.dezonpro", "role", "staff", "cong_ty_id", nil, "active", true, "mod_he_thong", true, "vai_tro_id", "r1")
	f.r.users["m3"] = omap.Of("id", "m3", "username", "c.dezonpro", "role", "staff", "cong_ty_id", nil, "active", true, "mod_he_thong", true,
		"vai_tro_id", "r1", "mod_tat_ca_ct", true)
	p.links["m2"] = []string{"c1"}
	p.links["m4"] = []string{"c1", "c2"}
	f.r.users["m4"] = omap.Of("id", "m4", "username", "d.dezonpro", "role", "staff", "cong_ty_id", nil, "active", true, "mod_he_thong", true, "vai_tro_id", "r1")
	for id, msg := range map[string]string{"md": msgModSelf, "m3": msgModTargetWide, "m4": msgModTargetWide} {
		if _, err := f.s.UpdateMod(ctx, md, id, omap.Of("roleId", "r1", "companyIds", []any{"c1"})); statusOf(err) != 403 || apperr.Message(err) != msg {
			t.Errorf("sửa %s: %v", id, err)
		}
	}
	if _, err := f.s.UpdateMod(ctx, md, "m2", omap.Of("roleId", "r1", "companyIds", []any{"c1", "c2"})); statusOf(err) != 403 || apperr.Message(err) != msgModScopeWide {
		t.Errorf("mở rộng phạm vi Mod khác: %v", err)
	}
	if len(f.r.patches) != 0 {
		t.Errorf("không được ghi: %v", f.r.patches)
	}
	if _, err := f.s.UpdateMod(ctx, md, "m2", omap.Of("roleId", "r1", "hoTen", "Bình", "companyIds", []any{"c1"})); err != nil || len(f.r.patches) != 1 {
		t.Errorf("sửa Mod trong phạm vi: %v", err)
	}
	// nhân viên thường / admin công ty: 403
	for _, a := range []*actor.Actor{{UID: "n1", R: "staff", CT: "c1"}, {UID: "a1", R: "admin", CT: "c1"}} {
		f, _ := newPf()
		_, e1 := f.s.CreateMod(ctx, a, body())
		_, e2 := f.s.UpdateMod(ctx, a, "md", body())
		if statusOf(e1) != 403 || statusOf(e2) != 403 || apperr.Message(e1) != msgPlatformOnly {
			t.Errorf("%s: %v %v", a.R, e1, e2)
		}
	}
}
