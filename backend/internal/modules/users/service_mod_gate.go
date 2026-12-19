package users

import (
	"context"
	"slices"
	"strings"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Mod của Dezon Pro quản lý tài khoản (chỉ bản Go, 2026-12-17). Trong công ty đang làm việc (phải là công ty được giao,
// actor.ModInCompany) Mod làm được như quản trị công ty và tạo / sửa được cả tài khoản quản trị công ty; không đụng Super Admin,
// Dev, Mod (Mod tạo / sửa Mod qua /users/platform, trong phạm vi công ty của mình), không đụng công ty khác.
// Vai trò subadmin (M14.7) đóng: không ai tạo mới hay nâng tài khoản lên subadmin; tài khoản subadmin đang có vẫn dùng như cũ.

const (
	msgModTargetTop  = "Mod không tạo, sửa, khoá hay xoá được tài khoản Super Admin hoặc Dev"
	msgModTargetMod  = "Tài khoản Mod chỉ sửa ở khối Quản trị Dezon Pro"
	msgModCtOut      = "Công ty này không được giao cho bạn"
	msgModCtSwitch   = "Mod chỉ quản lý tài khoản của công ty đang làm việc: chọn công ty đó ở thanh trên cùng rồi thử lại"
	msgPlatformOnly  = "Chỉ quản trị hệ thống hoặc Mod của Dezon Pro"
	msgModScopeWide  = "Chỉ giao cho Mod các công ty bạn đang được giao"
	msgModTargetWide = "Mod này được giao công ty ngoài phạm vi của bạn nên bạn không sửa được"
	msgModSelf       = "Không tự sửa vai trò hay công ty được giao của chính mình"
	msgSubAdminShut  = "Không tạo mới hay nâng tài khoản lên vai trò Admin phụ (subadmin) được nữa: chọn quản trị công ty hoặc nhân viên"
)

// subAdminShut: vai trò gửi lên là subadmin mà tài khoản chưa là subadmin (tạo mới: curRole "") -> 400.
func subAdminShut(curRole string, newRole any) error {
	if jsval.StrictEquals(newRole, actor.RoleSubAdmin) && curRole != actor.RoleSubAdmin {
		return apperr.BadRequest(msgSubAdminShut)
	}
	return nil
}

// modActorGate: Mod phải đang làm việc ở công ty được giao. Không phải Mod -> nil.
func modActorGate(a *actor.Actor) error {
	if a == nil || !a.Mod || a.ModInCompany() {
		return nil
	}
	return apperr.Forbidden(msgModCtOut)
}

// modDataGate: dữ liệu Mod gửi lên khi tạo / sửa tài khoản: không vai trò super, không cờ Dev, congTyId (nếu có) phải là công ty
// đang làm việc (công ty không được giao -> 403; công ty được giao khác -> 400, chọn công ty đó rồi làm).
func modDataGate(a *actor.Actor, data *omap.Map) error {
	if a == nil || !a.Mod || data == nil {
		return nil
	}
	if (data.Has("role") && jsval.StrictEquals(data.Val("role"), "super")) || jsval.Truthy(data.Val("dev")) {
		return apperr.Forbidden(msgModTargetTop)
	}
	if !data.Has("congTyId") || ctEmpty(data.Val("congTyId")) {
		return nil
	}
	ct := strings.TrimSpace(jsval.ToString(data.Val("congTyId")))
	if ct == jsval.Str(a.CT) {
		return nil
	}
	if !slices.Contains(a.Cts, ct) {
		return apperr.Forbidden(msgModCtOut)
	}
	return apperr.BadRequest(msgModCtSwitch)
}

// modTargetGate: tài khoản đích u của Mod không phải super (Super Admin, Dev) hay Mod (kể cả chính mình). u nil -> nil.
func modTargetGate(a *actor.Actor, u *omap.Map) error {
	if a == nil || !a.Mod || u == nil {
		return nil
	}
	if jsval.StrictEquals(u.Val("role"), "super") {
		return apperr.Forbidden(msgModTargetTop)
	}
	if isMod(u) {
		return apperr.Forbidden(msgModTargetMod)
	}
	return nil
}

// modGate: cửa ngõ của Mod cho bản Gated - công ty làm việc, dữ liệu gửi lên (data nil = không có), tài khoản đích (id nil = tạo mới).
// Không phải Mod -> nil.
func (s *Service) modGate(ctx context.Context, a *actor.Actor, id any, data *omap.Map) error {
	if a == nil || !a.Mod {
		return nil
	}
	if err := modActorGate(a); err != nil {
		return err
	}
	if err := modDataGate(a, data); err != nil {
		return err
	}
	if id == nil {
		return nil
	}
	u, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}
	return modTargetGate(a, u)
}

// platformActor: route /users/platform tạo / sửa Mod - super hoặc Mod.
func platformActor(a *actor.Actor) error {
	if a.IsSuper() || (a != nil && a.Mod) {
		return nil
	}
	return apperr.Forbidden(msgPlatformOnly)
}

// modScopeOf: công ty giao cho Mod uid (trong links của PlatformRepository.ModCompanies).
func modScopeOf(links []*omap.Map, uid any) map[string]bool {
	out := map[string]bool{}
	for _, l := range links {
		if jsval.ToString(l.Val("tai_khoan_id")) == jsval.ToString(uid) {
			out[jsval.ToString(l.Val("cong_ty_id"))] = true
		}
	}
	return out
}

// within: phạm vi (all, ids) nằm trong phạm vi (mineAll, mine).
func within(mineAll bool, mine map[string]bool, all bool, ids map[string]bool) bool {
	if mineAll {
		return true
	}
	if all {
		return false
	}
	for id := range ids {
		if !mine[id] {
			return false
		}
	}
	return true
}

func idSet(ids []string) map[string]bool {
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out
}

// modPlatformGate: Mod a giao phạm vi (all, ids) cho Mod target (nil = tạo mới). Phạm vi mới và phạm vi hiện tại của target
// phải nằm trong phạm vi của chính a (a có "tất cả công ty" thì được mọi phạm vi); a không tự sửa mình. Super -> nil.
func (s *Service) modPlatformGate(ctx context.Context, a *actor.Actor, target *omap.Map, all bool, ids []string) error {
	if a.IsSuper() {
		return nil
	}
	if target != nil && jsval.ToString(target.Val("id")) == jsval.ToString(a.UID) {
		return apperr.Forbidden(msgModSelf)
	}
	me, err := s.repo.UserByID(ctx, a.UID)
	if err != nil {
		return err
	}
	if !isMod(me) || jsval.StrictEquals(me.Val("active"), false) {
		return apperr.Forbidden(msgPlatformOnly)
	}
	links, err := s.platform.ModCompanies(ctx)
	if err != nil {
		return err
	}
	mineAll, mine := me.Val("mod_tat_ca_ct") == true, modScopeOf(links, a.UID)
	if target != nil && !within(mineAll, mine, target.Val("mod_tat_ca_ct") == true, modScopeOf(links, target.Val("id"))) {
		return apperr.Forbidden(msgModTargetWide)
	}
	if !within(mineAll, mine, all, idSet(ids)) {
		return apperr.Forbidden(msgModScopeWide)
	}
	return nil
}
