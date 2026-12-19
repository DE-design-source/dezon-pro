package users

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Vai trò tự tạo (2026-12-14): admin công ty không đổi cấp của tài khoản đang theo vai trò tự tạo (409, không ghi gì);
// gửi lại đúng cấp đang có / tài khoản không theo vai trò thì như cũ; super vẫn đổi được và bỏ liên kết.
func TestUpdateGatedRoleLinkDenied(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "a1", Role: "admin", CongTyID: "c1"})
	adm := &actor.Actor{UID: "a1", U: "ad.decox", R: "admin", CT: "c1"}
	newF := func() plFix {
		f := newPl()
		f.r.users["k1"] = omap.Of("id", "k1", "username", "kha.decox", "role", "staff", "cong_ty_id", "c1", "active", true, "vai_tro_id", "r1")
		return f
	}
	cases := []struct {
		name   string
		id     string
		fields *omap.Map
	}{
		{"hạ subadmin xuống nhân viên", "m1", omap.Of("role", "staff")},
		{"role null = nhân viên", "m1", omap.Of("role", nil, "hoTen", "Mai")},
	}
	for _, c := range cases {
		f := newF()
		before := f.r.users[c.id].Val("role")
		_, err := f.s.AdminUpdateUserGated(ctx, adm, c.id, c.fields)
		if st, msg := statusOf(err), apperr.Message(err); err == nil || st != 409 || msg != msgRoleLinked {
			t.Errorf("%s: %v (%d), muốn 409 %q", c.name, err, st, msgRoleLinked)
		}
		if len(f.r.patches) != 0 || len(f.acc.frozen) != 0 || len(f.r.audits) != 0 {
			t.Errorf("%s: đã ghi patches=%v frozen=%v audits=%d", c.name, f.r.patches, f.acc.frozen, len(f.r.audits))
		}
		if u := f.r.users[c.id]; u.Val("role") != before || u.Val("vai_tro_id") == nil {
			t.Errorf("%s: tài khoản bị đổi %v", c.name, u)
		}
	}

	// nâng lên subadmin (2026-12-17): đóng -> 400 trước cả kiểm vai trò tự tạo, không ghi gì
	f0 := newF()
	if _, err := f0.s.AdminUpdateUserGated(ctx, adm, "k1", omap.Of("role", "subadmin", "perms", []any{})); statusOf(err) != 400 ||
		apperr.Message(err) != msgSubAdminShut || len(f0.r.patches) != 0 || len(f0.acc.frozen) != 0 {
		t.Errorf("nâng nhân viên lên subadmin: %v, đã ghi %v", err, f0.r.patches)
	}
	// gửi lại đúng cấp đang có (form luôn gửi role) -> lưu bình thường, giữ liên kết
	f := newF()
	if _, err := f.s.AdminUpdateUserGated(ctx, adm, "m1", omap.Of("role", "subadmin", "hoTen", "Mai")); err != nil {
		t.Fatalf("giữ cấp: %v", err)
	}
	if u := f.r.users["m1"]; u.Val("ho_ten") != "Mai" || u.Val("vai_tro_id") != "r2" {
		t.Errorf("giữ cấp: %v", u)
	}
	// "super" từ người không phải super = giữ cấp cũ -> không chặn
	f = newF()
	if _, err := f.s.AdminUpdateUserGated(ctx, adm, "k1", omap.Of("role", "super")); err != nil || f.r.users["k1"].Val("role") != "staff" {
		t.Errorf("role super: %v, role %v", err, f.r.users["k1"].Val("role"))
	}
	// tài khoản không theo vai trò tự tạo: admin vẫn đổi cấp được (subadmin không theo vai trò -> nhân viên; nâng lên subadmin đã đóng)
	f = newF()
	f.r.users["n1"].Set("role", "subadmin")
	if _, err := f.s.AdminUpdateUserGated(ctx, adm, "n1", omap.Of("role", "staff")); err != nil || f.r.users["n1"].Val("role") != "staff" {
		t.Errorf("không theo vai trò: %v, role %v", err, f.r.users["n1"].Val("role"))
	}
	// không gửi role: không kiểm
	f = newF()
	if _, err := f.s.AdminUpdateUserGated(ctx, adm, "m1", omap.Of("hoTen", "Mai")); err != nil {
		t.Errorf("không gửi role: %v", err)
	}
	// super: giữ hành vi cũ (đổi cấp, bỏ liên kết)
	sctx, sup := plSuper()
	f = newF()
	if _, err := f.s.AdminUpdateUserGated(sctx, sup, "m1", omap.Of("role", "staff")); err != nil {
		t.Fatalf("super: %v", err)
	}
	if u := f.r.users["m1"]; u.Val("role") != "staff" || u.Val("vai_tro_id") != nil {
		t.Errorf("super: %v", u)
	}
}

// keepLastAdmin: tài khoản chưa thuộc công ty nào -> không có công ty cần giữ admin; có công ty thì vẫn chặn admin cuối.
func TestKeepLastAdminNoCompany(t *testing.T) {
	f := newPl()
	f.r.admins = 1
	ctx := context.Background()
	for _, ct := range []any{nil, ""} {
		if err := f.s.keepLastAdmin(ctx, omap.Of("id", "x0", "role", "admin", "active", true, "cong_ty_id", ct)); err != nil {
			t.Errorf("cong_ty_id %v: %v", ct, err)
		}
	}
	if err := f.s.keepLastAdmin(ctx, omap.Of("id", "a1", "role", "admin", "active", true, "cong_ty_id", "c1")); apperr.Message(err) != msgLastAdmin {
		t.Errorf("admin cuối của c1: %v", err)
	}
	// qua lệnh sửa: super hạ admin chưa thuộc công ty nào xuống nhân viên
	f.r.users["x0"] = omap.Of("id", "x0", "username", "ad0.xyz", "role", "admin", "cong_ty_id", nil, "active", true)
	sctx, sup := plSuper()
	if _, err := f.s.AdminUpdateUserGated(sctx, sup, "x0", omap.Of("role", "staff")); err != nil || f.r.users["x0"].Val("role") != "staff" {
		t.Errorf("hạ admin chưa thuộc công ty: %v, role %v", err, f.r.users["x0"].Val("role"))
	}
}
