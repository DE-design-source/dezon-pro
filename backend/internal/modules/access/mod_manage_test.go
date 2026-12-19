package access

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// Mod ở công ty được giao: đọc nhóm quyền phòng ban và phân quyền cho quản trị công ty như super, nhưng chỉ trong quyền thực của Mod.
func TestModStaffRolesAndAdminAccess(t *testing.T) {
	f := newRoleFake()
	f.company("cA", "").company("cB", "").user("m1", "staff", "", "").user("ad", "admin", "", "cA").user("a2", "admin", "", "cA")
	f.grant("cA", "", omap.Of("qs", omap.Of("*", []any{"view", "create", "edit"})), "")
	f.role("r1", "QS", "staff", omap.Of("qs", omap.Of("boc", []any{"view", "edit"}))).link("m1", "r1")
	f.role("r2", "Bóc", "staff", omap.Of("qs", omap.Of("boc", []any{"view"})))
	f.role("r3", "Kho", "staff", omap.Of("qs", omap.Of("sanpham", []any{"view"})))
	s := New(Deps{Repo: f})
	ctx := context.Background()
	mod := &actor.Actor{UID: "m1", U: "m", R: "staff", CT: "cA", Mod: true, Cts: []string{"cA"}}

	out, err := s.StaffRoles(ctx, mod)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]any{}
	for _, r := range out.Val("roles").([]any) {
		m := r.(*omap.Map)
		got[m.Val("id").(string)] = m.Val("allowed")
	}
	if len(got) != 3 || got["r1"] != true || got["r2"] != true || got["r3"] != false {
		t.Errorf("Mod: danh sách = %v", got)
	}
	if err := s.CheckStaffRole(ctx, mod, "r2"); err != nil {
		t.Errorf("Mod xếp r2: %v", err)
	}
	out2 := &actor.Actor{UID: "m1", U: "m", R: "staff", CT: "cB", Mod: true, Cts: []string{"cA"}}
	if _, err := s.StaffRoles(ctx, out2); status(err) != 403 {
		t.Errorf("Mod ở công ty không được giao: %v", err)
	}

	if _, err := s.SetUserAccess(ctx, mod, "ad", g("qs.boc:view")); err != nil {
		t.Errorf("Mod phân quyền admin trong quyền của mình: %v", err)
	}
	if _, err := s.SetUserAccess(ctx, mod, "ad", g("qs.sanpham:view")); status(err) != 403 || !strings.HasPrefix(err.Error(), msgExceed) {
		t.Errorf("Mod cấp vượt quyền: %v", err)
	}
	// bỏ dòng riêng = admin có trọn trần công ty, rộng hơn Mod
	if _, err := s.SetUserAccess(ctx, mod, "ad", nil); status(err) != 403 || !strings.HasPrefix(err.Error(), msgExceed) {
		t.Errorf("Mod bỏ phân quyền riêng của admin: %v", err)
	}
	if _, err := s.SetUserAccess(ctx, out2, "ad", g("qs.boc:view")); status(err) != 403 {
		t.Errorf("Mod ở công ty không được giao: %v", err)
	}
	admin := &actor.Actor{UID: "a2", U: "a2", R: "admin", CT: "cA"}
	if _, err := s.SetUserAccess(ctx, admin, "ad", g("qs.boc:view")); status(err) != 403 || err.Error() != msgAdminTarget {
		t.Errorf("admin đặt admin vẫn bị chặn: %v", err)
	}
}
