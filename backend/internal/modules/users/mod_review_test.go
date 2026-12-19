package users

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Quản trị công ty gửi role "super" khi tạo tài khoản: lệnh lõi hạ về nhân viên và vẫn ghi perms, nên perms vẫn phải qua
// CheckLegacyPerms (không được coi như đích super / admin để bỏ kiểm).
func TestCreateRoleSuperStillChecksPerms(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "a1", Role: "admin", CongTyID: "c1"})
	a1 := &actor.Actor{UID: "a1", R: "admin", CT: "c1"}
	for _, role := range []any{"super", "Super", 1} {
		g := &fakeGranter{}
		s := &Service{repo: newApprovalRepo(), access: g}
		_, err := s.AdminCreateUserGated(ctx, a1, omap.Of("username", "nv9", "password", "1234", "role", role, "perms", []any{"boc"}))
		if err == nil || len(g.calls) == 0 || g.calls[0] != `check:a1 null ["boc"]` {
			t.Errorf("role %v: gọi %q, lỗi %v - perms phải được kiểm", role, g.calls, err)
		}
	}
}

// Mod ở công ty được giao xếp nhân viên vào nhóm quyền phòng ban như quản trị công ty (service + route REST); subadmin vẫn bị chặn.
func TestModDepartmentRole(t *testing.T) {
	ctx, md := modAt("c1", "c1")
	f, _ := newPf()
	if _, err := f.s.SetDepartmentRole(ctx, md, "n1", omap.Of("roleId", "r1")); err != nil || len(f.r.patches) != 1 ||
		f.r.patches[0].Val("vai_tro_id") != "r1" {
		t.Fatalf("Mod xếp nhóm quyền: %v %v", err, f.r.patches)
	}
	ctx2, out := modAt("c2", "c1")
	f, _ = newPf()
	if _, err := f.s.SetDepartmentRole(ctx2, out, "n1", omap.Of("roleId", "r1")); err == nil || len(f.r.patches) > 0 {
		t.Errorf("Mod ở công ty không được giao: phải bị từ chối (%v)", err)
	}
	gin.SetMode(gin.TestMode)
	hit := func(a *actor.Actor) (int, string) {
		f, _ := newPf()
		e := gin.New()
		e.Use(func(c *gin.Context) {
			actor.Set(c, a)
			ctx := tenant.With(c.Request.Context(), tenant.Ctx{UID: a.UID, Role: a.R, CongTyID: a.CT})
			c.Request = c.Request.WithContext(actor.With(ctx, a))
		})
		f.s.RegisterRoutes(e.Group("/api/v1"))
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest("PUT", "/api/v1/users/n1/department-role", strings.NewReader(`{"roleId":"r1"}`)))
		return w.Code, w.Body.String()
	}
	if st, body := hit(&actor.Actor{UID: "md", R: "staff", CT: "c1", Mod: true, Cts: []string{"c1"}}); st != 200 {
		t.Errorf("Mod công ty được giao: %d %s", st, body)
	}
	if st, body := hit(&actor.Actor{UID: "m1", R: "subadmin", CT: "c1"}); st != 403 || !strings.Contains(body, msgDeptAdmin) {
		t.Errorf("subadmin: %d %s", st, body)
	}
	if st, body := hit(&actor.Actor{UID: "md", R: "staff", CT: "c2", Mod: true, Cts: []string{"c1"}}); st != 403 {
		t.Errorf("Mod công ty không giao: %d %s", st, body)
	}
}
