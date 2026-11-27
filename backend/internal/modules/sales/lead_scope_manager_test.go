package sales

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// subadmin bị giới hạn không bỏ giới hạn cho nhân viên được (lọt: nhân viên thấy mọi khách rồi subadmin đăng nhập thay)
func TestSaveLeadScopeRestrictedCannotLift(t *testing.T) {
	s, f := scopeSvc(t)
	sub := act(uSub, "subadmin")
	f.setScope(uSub, 1, 2)
	f.setScope(uStaff, 1)
	_, err := s.SaveUserLeadScope(scopeCtx(), sub, uStaff, omap.Of("restricted", false, "leadIds", []any{}))
	if httpStatus(err) != 403 || err.Error() != msgScopeLiftDenied {
		t.Fatalf("subadmin bị giới hạn bỏ giới hạn: %v", err)
	}
	if r, _ := f.GetLeadScope(context.Background(), uStaff); r == nil || js(r.Val("khach_hang_ids")) != `[1]` {
		t.Errorf("dòng bị đổi: %v", r)
	}
	// nhân viên chưa giới hạn: cũng không "bỏ giới hạn" được (không xoá / không tạo gì)
	if _, err := s.SaveUserLeadScope(scopeCtx(), sub, uStaff2, omap.Of("restricted", false, "leadIds", []any{})); httpStatus(err) != 403 {
		t.Errorf("bỏ giới hạn nhân viên chưa giới hạn: %v", err)
	}
	// subadmin không giới hạn: bỏ được
	f.DeleteLeadScope(context.Background(), uSub)
	if _, err := s.SaveUserLeadScope(scopeCtx(), sub, uStaff, omap.Of("restricted", false, "leadIds", []any{})); err != nil {
		t.Errorf("subadmin không giới hạn: %v", err)
	}
	if r, _ := f.GetLeadScope(context.Background(), uStaff); r != nil {
		t.Errorf("còn dòng: %v", r)
	}
}

func TestInheritLeadScope(t *testing.T) {
	s, f := scopeSvc(t)
	sub := act(uSub, "subadmin")
	// người tạo không giới hạn -> không tạo dòng
	if err := s.InheritLeadScope(scopeCtx(), sub, uStaff); err != nil {
		t.Fatal(err)
	}
	if r, _ := f.GetLeadScope(context.Background(), uStaff); r != nil {
		t.Errorf("người tạo không giới hạn mà tạo dòng: %v", r)
	}
	// admin có dòng sót vẫn không giới hạn
	f.setScope(uAdmin, 1)
	if err := s.InheritLeadScope(scopeCtx(), act(uAdmin, "admin"), uStaff); err != nil {
		t.Fatal(err)
	}
	if r, _ := f.GetLeadScope(context.Background(), uStaff); r != nil {
		t.Errorf("admin tạo mà nhận dòng: %v", r)
	}
	// người tạo bị giới hạn -> chép phạm vi
	f.setScope(uSub, 4, 2)
	ctx := scopeCtx()
	if err := s.InheritLeadScope(ctx, sub, uStaff); err != nil {
		t.Fatal(err)
	}
	r, _ := f.GetLeadScope(context.Background(), uStaff)
	if r == nil || js(r.Val("khach_hang_ids")) != `[2,4]` || jsval.Str(r.Val("nguoi_sua")) != "subadmin-user" || r.Val("cap_nhat") != "2026-11-27T08:00:00Z" {
		t.Errorf("phạm vi kế thừa: %v", r)
	}
	// phạm vi rỗng -> tài khoản mới cũng rỗng (không thấy khách nào)
	f.setScope(uSub)
	if err := s.InheritLeadScope(scopeCtx(), sub, uStaff2); err != nil {
		t.Fatal(err)
	}
	if r, _ := f.GetLeadScope(context.Background(), uStaff2); r == nil || js(r.Val("khach_hang_ids")) != `[]` {
		t.Errorf("phạm vi rỗng kế thừa: %v", r)
	}
}

func TestLeadScopeWithin(t *testing.T) {
	s, f := scopeSvc(t)
	sub := act(uSub, "subadmin")
	within := func(a string) bool {
		t.Helper()
		ok, err := s.LeadScopeWithin(scopeCtx(), sub, a)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	// subadmin không giới hạn: luôn true
	if !within(uStaff) {
		t.Error("không giới hạn phải true")
	}
	f.setScope(uSub, 1, 2, 3)
	if within(uStaff) {
		t.Error("đích không giới hạn phải false")
	}
	f.setScope(uStaff, 1, 3)
	if !within(uStaff) {
		t.Error("đích là tập con phải true")
	}
	f.setScope(uStaff)
	if !within(uStaff) {
		t.Error("đích rỗng phải true")
	}
	f.setScope(uStaff, 1, 4)
	if within(uStaff) {
		t.Error("đích có khách 4 ngoài phạm vi phải false")
	}
	f.setScope(uStaff, 1, 99) // 99 không còn tồn tại
	if !within(uStaff) {
		t.Error("khách đã xoá không tính")
	}
	// admin không bao giờ bị giới hạn
	if ok, err := s.LeadScopeWithin(scopeCtx(), act(uAdmin, "admin"), uStaff2); err != nil || !ok {
		t.Errorf("admin: %v %v", ok, err)
	}
}
