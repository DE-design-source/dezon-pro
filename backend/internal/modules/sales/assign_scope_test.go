package sales

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

// Giao người phụ trách (N25): tài khoản đang bị giới hạn phạm vi được thêm khách vào phạm vi (thấy được khách vừa giao), kể cả
// khi không có bộ báo; tài khoản không giới hạn không bị tạo dòng; giao lại / khách đã có trong phạm vi không nối trùng;
// người gõ tay (không username) bỏ qua.
func TestAssignAddsLeadToScope(t *testing.T) {
	f := newFake()
	t.Cleanup(func() {
		fakeScopeMu.Lock()
		delete(fakeScopes, f)
		fakeScopeMu.Unlock()
	})
	f.staff = []*omap.Map{
		omap.Of("id", uStaff, "username", "nv1", "ho_ten", "Nhân viên 1", "role", "staff", "perms", "kinhdoanh"),
		omap.Of("id", uStaff2, "username", "nv2", "ho_ten", "Nhân viên 2", "role", "staff", "perms", "kinhdoanh"),
	}
	f.setScope(uStaff) // nv1 bị giới hạn, chưa thấy khách nào; nv2 không giới hạn
	s := newSvc(f, "") // không có bộ báo: vẫn thêm vào phạm vi
	ctx := reqcache.With(tenant.With(context.Background(), tenant.Ctx{UID: "u-1", Role: "admin", CongTyID: "ct-1"}))
	_, admin := ctxAs("admin", "ct-1")
	staffCtx := reqcache.With(tenant.With(context.Background(), tenant.Ctx{UID: uStaff, Role: "staff", CongTyID: "ct-1"}))
	staff := &actor.Actor{UID: uStaff, U: "nv1", R: "staff", CT: "ct-1"}
	ids := func() string {
		r, _ := f.GetLeadScope(ctx, uStaff)
		return js(r.Val("khach_hang_ids"))
	}
	as := func(xs ...*omap.Map) []any {
		out := []any{}
		for _, x := range xs {
			out = append(out, x)
		}
		return out
	}
	nv1 := omap.Of("name", "Nhân viên 1", "username", "nv1")
	nv2 := omap.Of("name", "Nhân viên 2", "username", "nv2")

	other := newLead(t, s, ctx, omap.Of("name", "Khách khác"))
	l, err := s.CreateLead(ctx, admin, omap.Of("name", "Khách A", "assignees", as(nv1, nv2, omap.Of("name", "Gõ tay"))))
	if err != nil {
		t.Fatal(err)
	}
	id := jsval.ToNumber(l.(*omap.Map).Val("id"))
	if got := ids(); got != `[`+jsval.Str(id)+`]` {
		t.Fatalf("giao khi tạo: phạm vi nv1 = %s, mong [%v]", got, id)
	}
	if r, _ := f.GetLeadScope(ctx, uStaff); jsval.Str(r.Val("nguoi_sua")) != "an" {
		t.Errorf("người sửa phạm vi = %v, mong người giao", r.Val("nguoi_sua"))
	}
	if r, _ := f.GetLeadScope(ctx, uStaff2); r != nil {
		t.Errorf("tài khoản không giới hạn bị tạo dòng phạm vi: %v", js(r))
	}
	if err := s.leadVisible(staffCtx, staff, id); err != nil {
		t.Errorf("nv1 phải thấy khách vừa giao: %v", err)
	}
	if err := s.leadVisible(staffCtx, staff, other); err == nil {
		t.Error("nv1 không được thấy khách không giao")
	}

	// bỏ rồi giao lại: khách đã có trong phạm vi -> không nối trùng
	if _, err := s.UpdateLead(ctx, admin, id, omap.Of("assignees", as(nv2))); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateLead(ctx, admin, id, omap.Of("assignees", as(nv1, nv2))); err != nil {
		t.Fatal(err)
	}
	if got := ids(); got != `[`+jsval.Str(id)+`]` {
		t.Errorf("giao lại: phạm vi nv1 = %s, mong không trùng", got)
	}

	// giao khách cũ (lúc sửa) cho nv1 -> thêm vào phạm vi
	if _, err := s.UpdateLead(ctx, admin, other, omap.Of("assignees", as(nv1))); err != nil {
		t.Fatal(err)
	}
	if got, want := ids(), `[`+jsval.Str(id)+`,`+jsval.Str(other)+`]`; got != want {
		t.Errorf("giao khi sửa: phạm vi nv1 = %s, mong %s", got, want)
	}
}
