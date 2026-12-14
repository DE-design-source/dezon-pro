package users

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Super thuộc công ty (migration 0086, chỉ bản Go 2026-12-10): không chiếm suất gói, nhật ký ghi vào công ty của tài khoản bị
// tác động, admin công ty không thấy tài khoản super trong danh sách.

// ctRepo: subRepo + danh sách tài khoản của công ty (đếm giới hạn gói), xoá thành công.
type ctRepo struct {
	*subRepo
	cur []*omap.Map
}

func (r *ctRepo) CompanyUserIDs(context.Context, any) ([]*omap.Map, error) { return r.cur, nil }
func (r *ctRepo) DeleteUser(context.Context, any) error                    { return nil }

// goiCompanies: công ty nào cũng có gói giới hạn gioi tài khoản.
type goiCompanies struct{ gioi float64 }

func (c goiCompanies) GetCongTy(context.Context, any) (*omap.Map, error) {
	return omap.Of("gioiHanUser", c.gioi), nil
}
func (goiCompanies) HetHan(*omap.Map) bool { return false }

func newCtRepo() *ctRepo {
	r := &ctRepo{subRepo: newSubRepo()}
	r.okWrite = true
	return r
}

func supCtx() (context.Context, *actor.Actor) {
	return tenant.With(context.Background(), tenant.Ctx{UID: "s", Role: "super", CongTyID: "dz"}),
		&actor.Actor{UID: "s", U: "sa", R: "super", CT: "dz"}
}

func TestAdminCreateUserSuperNotCounted(t *testing.T) {
	ctx, sup := supCtx()
	data := func() *omap.Map {
		return omap.Of("username", "zz_moi", "password", "1234", "congTyId", "c2")
	}
	// gói 2 tài khoản: 1 nhân viên + 1 super -> super không tính, còn suất
	r := newCtRepo()
	r.cur = []*omap.Map{omap.Of("id", "x", "role", "staff"), omap.Of("id", "s", "role", "super")}
	s := &Service{repo: r, companies: goiCompanies{gioi: 2}}
	if _, err := s.AdminCreateUser(ctx, sup, data()); err != nil {
		t.Fatalf("super trong công ty không được chiếm suất: lỗi %v", err)
	}
	// 2 nhân viên + 1 super -> đã đủ suất
	r = newCtRepo()
	r.cur = []*omap.Map{omap.Of("id", "x", "role", "staff"), omap.Of("id", "y", "role", "admin"), omap.Of("id", "s", "role", "super")}
	s = &Service{repo: r, companies: goiCompanies{gioi: 2}}
	want := "Đã đạt giới hạn 2 tài khoản của gói. Liên hệ để nâng gói."
	if _, err := s.AdminCreateUser(ctx, sup, data()); err == nil || err.Error() != want {
		t.Errorf("đủ suất: lỗi %v, muốn %q", err, want)
	}
	if len(r.inserts) != 0 {
		t.Errorf("đủ suất: không được tạo, đã tạo %v", r.inserts)
	}
}

// lastAuditCt: công ty ghi trên dòng nhật ký cuối.
func lastAuditCt(t *testing.T, r *ctRepo) any {
	t.Helper()
	a := r.approvalRepo.audits
	if len(a) == 0 {
		t.Fatal("không có dòng nhật ký")
	}
	return a[len(a)-1].Val("cong_ty_id")
}

func TestSuperAuditCompanyOfTarget(t *testing.T) {
	ctx, sup := supCtx()
	cases := []struct {
		n    string
		run  func(s *Service) error
		want any
	}{
		{"tạo cho công ty khác", func(s *Service) error {
			_, err := s.AdminCreateUser(ctx, sup, omap.Of("username", "zz_moi", "password", "1234", "congTyId", "c2"))
			return err
		}, "c2"},
		{"sửa", func(s *Service) error {
			_, err := s.AdminUpdateUser(ctx, sup, "n1", omap.Of("hoTen", "Mới"))
			return err
		}, "c1"},
		{"chuyển công ty", func(s *Service) error {
			_, err := s.AdminUpdateUser(ctx, sup, "n1", omap.Of("congTyId", "c2"))
			return err
		}, "c2"},
		{"đặt mật khẩu", func(s *Service) error {
			_, err := s.AdminSetPassword(ctx, sup, "x1", "abcd")
			return err
		}, "c2"},
		{"khoá", func(s *Service) error {
			_, err := s.AdminSetActive(ctx, sup, "n1", false)
			return err
		}, "c1"},
		{"mở khoá", func(s *Service) error {
			_, err := s.AdminSetActive(ctx, sup, "x1", true)
			return err
		}, "c2"},
		{"xoá", func(s *Service) error {
			_, err := s.AdminDeleteUser(ctx, sup, "n1")
			return err
		}, "c1"},
	}
	for _, c := range cases {
		r := newCtRepo()
		s := &Service{repo: r, companies: noCompanies{}}
		if err := c.run(s); err != nil {
			t.Errorf("%s: lỗi %v", c.n, err)
			continue
		}
		if got := lastAuditCt(t, r); !jsval.StrictEquals(got, c.want) {
			t.Errorf("%s: nhật ký ghi công ty %#v, muốn %#v (không phải công ty của super)", c.n, got, c.want)
		}
	}
}

// Admin công ty: nhật ký vẫn ghi vào công ty mình (cũng là công ty của tài khoản bị tác động).
func TestAdminAuditOwnCompany(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "a1", Role: "admin", CongTyID: "c1"})
	a1 := &actor.Actor{UID: "a1", U: "ad1", R: "admin", CT: "c1"}
	r := newCtRepo()
	s := &Service{repo: r, companies: noCompanies{}}
	if _, err := s.AdminSetActive(ctx, a1, "n1", false); err != nil {
		t.Fatal(err)
	}
	if got := lastAuditCt(t, r); got != "c1" {
		t.Errorf("nhật ký ghi công ty %#v, muốn c1", got)
	}
	if _, err := s.AdminCreateUser(ctx, a1, omap.Of("username", "zz_moi", "password", "1234")); err != nil {
		t.Fatal(err)
	}
	if got := lastAuditCt(t, r); got != "c1" {
		t.Errorf("tạo: nhật ký ghi công ty %#v, muốn c1", got)
	}
}

func TestAdminListUsersHidesSuper(t *testing.T) {
	r := newCtRepo()
	r.list = []*omap.Map{
		omap.Of("id", "s", "username", "sa", "role", "super", "cong_ty_id", "c1"),
		omap.Of("id", "a1", "username", "ad1", "role", "admin", "cong_ty_id", "c1"),
		omap.Of("id", "n1", "username", "nv1", "role", "staff", "cong_ty_id", "c1"),
	}
	s := &Service{repo: r}
	ids := func(out []any) string {
		x := []any{}
		for _, u := range out {
			x = append(x, jsval.AsMap(u).Val("id"))
		}
		return jsval.ToString(x)
	}
	for _, c := range []struct {
		a    *actor.Actor
		want string
	}{
		{&actor.Actor{UID: "s", R: "super", CT: "c1"}, "s,a1,n1"},
		{&actor.Actor{UID: "a1", R: "admin", CT: "c1"}, "a1,n1"},
		{&actor.Actor{UID: "m1", R: "subadmin", CT: "c1"}, "a1,n1"},
		{nil, "a1,n1"},
	} {
		out, err := s.AdminListUsers(context.Background(), c.a)
		if err != nil {
			t.Fatal(err)
		}
		role := "nil"
		if c.a != nil {
			role = c.a.R
		}
		if got := ids(out); got != c.want {
			t.Errorf("%s: danh sách %s, muốn %s", role, got, c.want)
		}
	}
}
