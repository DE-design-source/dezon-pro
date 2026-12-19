package users

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Dev của Dezon Pro (migration 0096): fixture newPl + d1, d2 là Dev; s1, s2 là Super Admin.
func newDev() (plFix, context.Context, *actor.Actor) {
	f := newPl()
	f.r.users["d1"] = omap.Of("id", "d1", "username", "dv1", "role", "super", "cong_ty_id", "c1", "active", true, "la_dev", true)
	f.r.users["d2"] = omap.Of("id", "d2", "username", "dv2", "role", "super", "cong_ty_id", "c1", "active", true, "la_dev", true)
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "d1", Role: "super"})
	return f, ctx, &actor.Actor{UID: "d1", U: "dv1", R: "super", Dev: true}
}

func TestDevUserOut(t *testing.T) {
	s := &Service{}
	js, _ := omap.MarshalString(s.UserOut(omap.Of("id", "d1", "username", "dv", "role", "super", "la_dev", true)))
	if want := `"phongBan":"","dev":true}`; len(js) < len(want) || js[len(js)-len(want):] != want {
		t.Errorf("Dev: %s - khoá dev phải ở cuối", js)
	}
	for _, v := range []any{false, nil, "true"} {
		if out := s.UserOut(omap.Of("id", "s1", "role", "super", "la_dev", v)); out.Has("dev") {
			t.Errorf("la_dev %v: không được có khoá dev", v)
		}
	}
}

func TestDevCreate(t *testing.T) {
	body := func(name, role string, kv ...any) *omap.Map {
		m := omap.Of("username", name, "password", "1234", "role", role, "congTyId", "c1")
		for i := 0; i < len(kv); i += 2 {
			m.Set(kv[i].(string), kv[i+1])
		}
		return m
	}
	sctx, sup := plSuper()
	f, dctx, dev := newDev()
	for _, c := range []struct {
		name string
		ctx  context.Context
		a    *actor.Actor
		data *omap.Map
		st   int  // 0 = được tạo
		dev  bool // tài khoản mới là Dev
	}{
		{"super tạo Dev", sctx, sup, body("devmoi", "super", "dev", true), 0, true},
		{"super tạo Super Admin", sctx, sup, body("samoi", "super"), 0, false},
		{"Dev tạo Dev", dctx, dev, body("devmoi2", "super", "dev", true), 0, true},
		{"Dev tạo Super Admin", dctx, dev, body("samoi2", "super"), 403, false},
		{"Dev tạo Super Admin (dev false)", dctx, dev, body("samoi3", "super", "dev", false), 403, false},
		{"Dev tạo nhân viên", dctx, dev, body("nvmoi", "staff"), 0, false},
		{"cờ Dev cho nhân viên", sctx, sup, body("nvmoi2", "staff", "dev", true), 400, false},
		{"admin gửi role super + dev", sctx, &actor.Actor{UID: "a1", R: "admin", CT: "c1"}, body("nvmoi3", "super", "dev", true), 400, false},
	} {
		n := len(f.r.inserts)
		out, err := f.s.AdminCreateUserGated(c.ctx, c.a, c.data)
		if c.st != 0 {
			if statusOf(err) != c.st || len(f.r.inserts) != n {
				t.Errorf("%s: lỗi %v (%d), muốn %d và không ghi", c.name, err, statusOf(err), c.st)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		row := f.r.inserts[len(f.r.inserts)-1]
		if row.Has("la_dev") != c.dev || out.Has("dev") != c.dev {
			js, _ := omap.MarshalString(out)
			t.Errorf("%s: la_dev ghi = %v, kết quả %s, muốn Dev = %v", c.name, row.Val("la_dev"), js, c.dev)
		}
	}
}

// Dev không sửa / đặt mật khẩu / khoá / mở khoá / xoá Super Admin; bị chặn trước mọi lệnh ghi. Với Dev khác thì được.
func TestDevGuards(t *testing.T) {
	f, ctx, dev := newDev()
	for _, id := range []string{"s1", "s2"} {
		errs := map[string]error{}
		_, errs["sửa"] = f.s.AdminUpdateUserGated(ctx, dev, id, omap.Of("hoTen", "X", "role", "super"))
		_, errs["sửa (lõi)"] = f.s.AdminUpdateUser(ctx, dev, id, omap.Of("hoTen", "X"))
		_, errs["đặt mật khẩu"] = f.s.AdminSetPasswordGated(ctx, dev, id, "12345")
		_, errs["khoá"] = f.s.AdminSetActiveGated(ctx, dev, id, false)
		_, errs["mở khoá"] = f.s.AdminSetActiveGated(ctx, dev, id, true)
		_, errs["xoá"] = f.s.AdminDeleteUserGated(ctx, dev, id)
		_, errs["xoá (lõi)"] = f.s.AdminDeleteUser(ctx, dev, id)
		_, errs["bật Dev"] = f.s.AdminUpdateUserGated(ctx, dev, id, omap.Of("dev", true))
		for k, err := range errs {
			if statusOf(err) != 403 || err.Error() != msgDevSuper {
				t.Errorf("Dev %s %s: lỗi %v, muốn 403 %q", k, id, err, msgDevSuper)
			}
		}
	}
	if len(f.r.patches) != 0 || len(f.acc.frozen) != 0 || len(f.sess.forgot) != 0 {
		t.Errorf("bị chặn mà vẫn ghi: %d patch, frozen %v, forgot %v", len(f.r.patches), f.acc.frozen, f.sess.forgot)
	}
	// Dev gỡ cờ Dev (= thành Super Admin) của Dev khác hay của chính mình: 403, không ghi
	for _, id := range []string{"d2", "d1"} {
		for _, v := range []any{false, nil, 0.0} {
			if _, err := f.s.AdminUpdateUserGated(ctx, dev, id, omap.Of("role", "super", "dev", v)); statusOf(err) != 403 {
				t.Errorf("Dev gỡ cờ Dev của %s (%v): lỗi %v, muốn 403", id, v, err)
			}
		}
	}
	if len(f.r.patches) != 0 {
		t.Errorf("gỡ cờ bị chặn mà vẫn ghi %d patch", len(f.r.patches))
	}
	// với Dev khác: sửa (gửi role super như giao diện), đặt mật khẩu, khoá, mở khoá đều được; cờ Dev giữ nguyên
	if _, err := f.s.AdminUpdateUserGated(ctx, dev, "d2", omap.Of("hoTen", "Dev Hai", "role", "super", "dev", true)); err != nil {
		t.Errorf("Dev sửa Dev: %v", err)
	}
	if _, err := f.s.AdminSetPasswordGated(ctx, dev, "d2", "12345"); err != nil {
		t.Errorf("Dev đặt mật khẩu Dev: %v", err)
	}
	for _, on := range []bool{false, true} {
		if _, err := f.s.AdminSetActiveGated(ctx, dev, "d2", on); err != nil {
			t.Errorf("Dev khoá / mở Dev: %v", err)
		}
	}
	if u := f.r.users["d2"]; u.Val("la_dev") != true || u.Val("role") != "super" || u.Val("ho_ten") != "Dev Hai" {
		t.Errorf("d2 sau khi sửa: %v", u)
	}
	// với nhân viên: được
	if _, err := f.s.AdminSetActiveGated(ctx, dev, "n1", false); err != nil {
		t.Errorf("Dev khoá nhân viên: %v", err)
	}
}

// Dev nâng nhân viên lên super -> ra Dev (không bao giờ ra Super Admin).
func TestDevPromote(t *testing.T) {
	f, ctx, dev := newDev()
	if _, err := f.s.AdminUpdateUserGated(ctx, dev, "n1", omap.Of("role", "super")); err != nil {
		t.Fatal(err)
	}
	if u := f.r.users["n1"]; u.Val("role") != "super" || u.Val("la_dev") != true {
		t.Errorf("n1 sau khi Dev nâng: role %v, la_dev %v", u.Val("role"), u.Val("la_dev"))
	}
}

// Chỉ Super Admin đổi cờ Dev: Dev -> Super Admin, Super Admin -> Dev; cờ Dev cho tài khoản không phải super bị từ chối.
func TestDevToggleBySuper(t *testing.T) {
	f, _, _ := newDev()
	ctx, sup := plSuper()
	out, err := f.s.AdminUpdateUserGated(ctx, sup, "d2", omap.Of("role", "super", "dev", false))
	if err != nil {
		t.Fatal(err)
	}
	if f.r.users["d2"].Val("la_dev") != false || out.Has("dev") {
		t.Errorf("Dev -> Super Admin: la_dev %v, kết quả có dev %v", f.r.users["d2"].Val("la_dev"), out.Has("dev"))
	}
	out, err = f.s.AdminUpdateUserGated(ctx, sup, "s2", omap.Of("dev", true))
	if err != nil {
		t.Fatal(err)
	}
	if f.r.users["s2"].Val("la_dev") != true || out.Val("dev") != true {
		t.Errorf("Super Admin -> Dev: la_dev %v", f.r.users["s2"].Val("la_dev"))
	}
	// giao diện sửa không gửi dev: cờ giữ nguyên, không ghi la_dev
	n := len(f.r.patches)
	if _, err := f.s.AdminUpdateUserGated(ctx, sup, "d1", omap.Of("hoTen", "Dev Một", "role", "super")); err != nil {
		t.Fatal(err)
	}
	if f.r.patches[n].Has("la_dev") || f.r.users["d1"].Val("la_dev") != true {
		t.Errorf("sửa không gửi dev mà đổi cờ: %v", f.r.patches[n])
	}
	if _, err := f.s.AdminUpdateUserGated(ctx, sup, "n1", omap.Of("dev", true)); statusOf(err) != 400 {
		t.Errorf("cờ Dev cho nhân viên: lỗi %v, muốn 400", err)
	}
	// không phải super gửi dev: bỏ qua
	a1 := &actor.Actor{UID: "a1", U: "ad.decox", R: "admin", CT: "c1"}
	actx := tenant.With(context.Background(), tenant.Ctx{UID: "a1", Role: "admin", CongTyID: "c1"})
	n = len(f.r.patches)
	if _, err := f.s.AdminUpdateUserGated(actx, a1, "n1", omap.Of("hoTen", "N", "dev", true)); err != nil {
		t.Fatal(err)
	}
	if f.r.patches[n].Has("la_dev") {
		t.Errorf("admin gửi dev mà ghi la_dev: %v", f.r.patches[n])
	}
}

// Dev không đụng được Super Admin qua các đường khác của tab Công ty: xếp công ty / vai trò, nhóm quyền phòng ban, sửa Mod,
// tạo tài khoản đã xếp với role super. Tất cả bị từ chối và không ghi gì.
func TestDevOtherPaths(t *testing.T) {
	f, ctx, dev := newDev()
	for _, id := range []string{"s1", "s2"} {
		errs := map[string]error{}
		_, errs["xếp công ty"] = f.s.Placement(ctx, dev, id, omap.Of("role", "staff", "congTyId", "c2"))
		_, errs["nhóm quyền phòng ban"] = f.s.SetDepartmentRole(ctx, dev, id, omap.Of("roleId", "r1"))
		_, errs["sửa Mod"] = f.s.UpdateMod(ctx, dev, id, omap.Of("roleId", "r1", "allCompanies", true))
		for k, err := range errs {
			if err == nil {
				t.Errorf("Dev %s %s: không bị chặn", k, id)
			}
		}
	}
	if _, err := f.s.CreatePlaced(ctx, dev, omap.Of("username", "samoi", "password", "1234", "role", "super")); err == nil {
		t.Error("Dev tạo super qua /users/placed: không bị chặn")
	}
	if len(f.r.patches) != 0 || len(f.r.inserts) != 0 || len(f.acc.frozen) != 0 || len(f.sess.forgot) != 0 {
		t.Errorf("bị chặn mà vẫn ghi: %d patch, %d insert, frozen %v, forgot %v", len(f.r.patches), len(f.r.inserts), f.acc.frozen, f.sess.forgot)
	}
}
