package users

import (
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Tài khoản Dev của Dezon Pro (chỉ bản Go, migration 0096, users.la_dev): role super + cờ Dev. Dev có mọi quyền của super, trừ:
// không tạo Super Admin (super không có cờ Dev; Dev tạo tài khoản super thì luôn ra Dev), không sửa / khoá / mở khoá / xoá /
// đặt lại mật khẩu / đổi cờ Dev của Super Admin, không đổi Dev thành Super Admin. Chỉ Super Admin bật / tắt cờ Dev (PATCH {dev}).

const (
	msgDevSuper   = "Dev không tạo, sửa, khoá hay xoá được tài khoản Super Admin"
	msgDevNoSuper = "Chỉ tài khoản Super Admin mới đặt được cờ Dev"
)

// isDev: dòng users là tài khoản Dev.
func isDev(u *omap.Map) bool { return u != nil && u.Val("la_dev") == true }

// devGate: Dev (a) không đụng được tài khoản super không có cờ Dev (u). u nil -> cho qua (hàm lõi báo không tìm thấy).
func devGate(a *actor.Actor, u *omap.Map) error {
	if !a.IsDev() || u == nil {
		return nil
	}
	if jsval.StrictEquals(u.Val("role"), "super") && !isDev(u) {
		return apperr.Forbidden(msgDevSuper)
	}
	return nil
}

// devCreate: cờ Dev của tài khoản mới (role đã chốt). Dev tạo super thì phải là Dev (gửi dev true); cờ Dev chỉ đi với role super.
func devCreate(a *actor.Actor, role string, data *omap.Map) (bool, error) {
	want := jsval.Truthy(data.Val("dev"))
	if role != "super" {
		if want {
			return false, apperr.BadRequest(msgDevNoSuper)
		}
		return false, nil
	}
	if a.IsDev() && !want {
		return false, apperr.Forbidden(msgDevSuper)
	}
	return want, nil
}

// devFieldGate: Dev chỉ gửi được dev true (giữ Dev), không gỡ cờ Dev của ai (gỡ = thành Super Admin).
func devFieldGate(a *actor.Actor, fields *omap.Map) error {
	if a.IsDev() && fields != nil && fields.Has("dev") && !jsval.Truthy(fields.Val("dev")) {
		return apperr.Forbidden(msgDevSuper)
	}
	return nil
}

// devPatch: ghi cờ Dev khi sửa tài khoản u (role = vai trò sau khi sửa). Dev nâng tài khoản lên super thì tài khoản ra Dev;
// Super Admin đổi cờ theo khoá dev gửi lên; người không phải super gửi dev thì bỏ qua.
func devPatch(a *actor.Actor, u, fields, patch *omap.Map, role any) error {
	if a == nil || a.R != "super" {
		return nil
	}
	if err := devFieldGate(a, fields); err != nil {
		return err
	}
	super := jsval.StrictEquals(role, "super")
	want := isDev(u)
	switch {
	case a.IsDev():
		if super {
			want = true
		}
	case fields.Has("dev"):
		want = jsval.Truthy(fields.Val("dev"))
		if want && !super {
			return apperr.BadRequest(msgDevNoSuper)
		}
	}
	if want != isDev(u) {
		patch.Set("la_dev", want)
	}
	return nil
}
