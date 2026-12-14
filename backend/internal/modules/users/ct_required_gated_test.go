package users

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// ctRongs: các giá trị congTyId coi là rỗng (như companies.CreateCongTyUser).
var ctRongs = []any{"", "   ", " \t\n", nil, jsval.Undefined, false, 0.0}

// Mọi tài khoản phải thuộc 1 công ty: super gửi congTyId rỗng bị chặn ở đầu AdminUpdateUserGated, trước freezeGrants và mọi ghi.
func TestAdminUpdateUserGatedCtRequired(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "s", Role: "super", CongTyID: "dz"})
	sup := &actor.Actor{UID: "s", R: "super", CT: "dz"}
	for _, v := range ctRongs {
		r := newApprovalRepo()
		g := &fakeGranter{freezeOK: true, legacyOK: true}
		s := &Service{repo: r, access: g}
		_, err := s.AdminUpdateUserGated(ctx, sup, "a2", omap.Of("role", "staff", "congTyId", v))
		if err == nil || err.Error() != msgCtRequired {
			t.Errorf("super congTyId=%#v: lỗi = %v, muốn %q", v, err, msgCtRequired)
		}
		if len(g.calls) != 0 {
			t.Errorf("super congTyId=%#v: không được gọi phân quyền, đã gọi %v", v, g.calls)
		}
		if len(r.patches) != 0 {
			t.Errorf("super congTyId=%#v: không được ghi, đã ghi %v", v, r.patches)
		}
	}
	// congTyId có giá trị (có khoảng trắng): vẫn đi tiếp tới freezeGrants như cũ, ghi giá trị đã trim
	g := &fakeGranter{freezeOK: true}
	r := newApprovalRepo()
	s := &Service{repo: r, access: g}
	_, _ = s.AdminUpdateUserGated(ctx, sup, "a2", omap.Of("congTyId", "  c2 "))
	if len(g.calls) != 1 || g.calls[0] != "freeze:a2" {
		t.Errorf("chuyển công ty: gọi %v, muốn [freeze:a2]", g.calls)
	}
	if len(r.patches) != 1 || r.patches[0] != `a2 {"cong_ty_id":"c2"}` {
		t.Errorf("chuyển công ty: ghi %v, muốn [a2 {\"cong_ty_id\":\"c2\"}]", r.patches)
	}
}

// Không phải super: congTyId bị lệnh lõi bỏ qua (như AdminUpdateUser) - không báo lỗi, không ghi công ty.
func TestAdminUpdateUserGatedCtIgnoredForAdmin(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "a1", Role: "admin", CongTyID: "c1"})
	a1 := &actor.Actor{UID: "a1", R: "admin", CT: "c1"}
	for _, v := range ctRongs {
		r := newApprovalRepo()
		s := &Service{repo: r, access: &fakeGranter{freezeOK: true, legacyOK: true}}
		res, err := s.AdminUpdateUserGated(ctx, a1, "a1", omap.Of("congTyId", v))
		if err != nil {
			t.Errorf("admin congTyId=%#v: lỗi %v, muốn không lỗi", v, err)
			continue
		}
		if js, _ := omap.MarshalString(res); js != `{"ok":true}` || len(r.patches) != 0 {
			t.Errorf("admin congTyId=%#v: trả %s, ghi %v; muốn {\"ok\":true}, không ghi", v, js, r.patches)
		}
	}
}

// Hàm lõi AdminUpdateUser (thêm khoảng trắng, 0, undefined): super gửi congTyId rỗng -> msgCtRequired, không ghi; có giá trị -> ghi bản đã trim.
func TestAdminUpdateUserCtRequiredTrim(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "s", Role: "super", CongTyID: "dz"})
	sup := &actor.Actor{UID: "s", R: "super", CT: "dz"}
	for _, v := range ctRongs {
		r := newApprovalRepo()
		s := &Service{repo: r}
		_, err := s.AdminUpdateUser(ctx, sup, "n1", omap.Of("hoTen", "X", "congTyId", v))
		if err == nil || err.Error() != msgCtRequired {
			t.Errorf("congTyId=%#v: lỗi = %v, muốn %q", v, err, msgCtRequired)
		}
		if len(r.patches) != 0 {
			t.Errorf("congTyId=%#v: không được ghi, đã ghi %v", v, r.patches)
		}
	}
	r := newApprovalRepo()
	s := &Service{repo: r}
	_, _ = s.AdminUpdateUser(ctx, sup, "n1", omap.Of("congTyId", "\tc2  "))
	if len(r.patches) != 1 || r.patches[0] != `n1 {"cong_ty_id":"c2"}` {
		t.Errorf("ghi %v, muốn [n1 {\"cong_ty_id\":\"c2\"}]", r.patches)
	}
}
