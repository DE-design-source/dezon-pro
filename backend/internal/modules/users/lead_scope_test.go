package users

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// fakeScopes: contracts.LeadScopeManager giả - within[uid đích] = kết quả LeadScopeWithin (không có khoá -> true).
type fakeScopes struct {
	calls      []string
	within     map[string]bool
	inheritErr error
}

func (f *fakeScopes) InheritLeadScope(_ context.Context, creator *actor.Actor, newUID string) error {
	f.calls = append(f.calls, "inherit:"+jsval.ToString(creator.UID)+" "+newUID)
	return f.inheritErr
}

func (f *fakeScopes) LeadScopeWithin(_ context.Context, a *actor.Actor, targetUID string) (bool, error) {
	f.calls = append(f.calls, "within:"+jsval.ToString(a.UID)+" "+targetUID)
	if ok, has := f.within[targetUID]; has {
		return ok, nil
	}
	return true, nil
}

// okDeleteRepo: subRepo nhưng DeleteUser thành công.
type okDeleteRepo struct{ *subRepo }

func (r okDeleteRepo) DeleteUser(_ context.Context, id any) error {
	r.deletes = append(r.deletes, jsval.ToString(id))
	return nil
}

func TestSubAdminLeadScope(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "m2", Role: "subadmin", CongTyID: "c1"})
	m1 := &actor.Actor{UID: "m1", U: "sub1", R: "subadmin", CT: "c1"}
	m2 := &actor.Actor{UID: "m2", U: "sub2", R: "subadmin", CT: "c1"}
	a1 := &actor.Actor{UID: "a1", U: "ad1", R: "admin", CT: "c1"}
	mk := func() (*Service, *subRepo, *fakeScopes, *fakeGranter) {
		r := newSubRepo()
		g := &fakeGranter{legacyOK: true}
		f := &fakeScopes{within: map[string]bool{"n4": false}}
		s := &Service{repo: r, access: g, companies: noCompanies{}}
		s.SetLeadScopeManager(f)
		return s, r, f, g
	}

	// đích có phạm vi ngoài phạm vi mình: mọi thao tác quản lý bị chặn 403 trước khi ghi
	ops := map[string]func(s *Service, a *actor.Actor, id string) error{
		"mật khẩu": func(s *Service, a *actor.Actor, id string) error {
			_, err := s.AdminSetPasswordGated(ctx, a, id, "12345")
			return err
		},
		"khoá": func(s *Service, a *actor.Actor, id string) error {
			_, err := s.AdminSetActiveGated(ctx, a, id, false)
			return err
		},
		"xoá": func(s *Service, a *actor.Actor, id string) error {
			_, err := s.AdminDeleteUserGated(ctx, a, id)
			return err
		},
		"sửa": func(s *Service, a *actor.Actor, id string) error {
			_, err := s.AdminUpdateUserGated(ctx, a, id, omap.Of("hoTen", "y"))
			return err
		},
	}
	for n, op := range ops {
		s, r, f, _ := mk()
		err := op(s, m2, "n4")
		if st, _ := apperr.Status(err); st != 403 || errStr(err) != msgSubTargetScope || len(r.patches)+len(r.deletes) != 0 {
			t.Errorf("%s ngoài phạm vi: %v (%d) %v %v", n, err, st, r.patches, r.deletes)
		}
		if strings.Join(f.calls, ";") != "within:m2 n4" {
			t.Errorf("%s: gọi %v", n, f.calls)
		}
		// trong phạm vi -> tới bước ghi
		s, _, _, _ = mk()
		s.scopes.(*fakeScopes).within["n4"] = true
		if err := op(s, m2, "n4"); errStr(err) != stopWrite {
			t.Errorf("%s trong phạm vi: %v", n, err)
		}
		// quản trị công ty / tự sửa mình: không hỏi phạm vi
		s, _, f, _ = mk()
		_ = op(s, a1, "n4")
		_ = op(s, m2, "m2")
		if len(f.calls) != 0 {
			t.Errorf("%s admin / tự sửa vẫn hỏi phạm vi: %v", n, f.calls)
		}
	}

	// tạo tài khoản: subadmin -> tài khoản mới nhận phạm vi, trước khi ghim người cấp
	s, r, f, g := mk()
	out, err := s.AdminCreateUserGated(ctx, m1, omap.Of("username", "nv9", "password", "1234", "perms", []any{"boc", "sp_edit"}))
	if err != nil || out == nil || strings.Join(f.calls, ";") != "inherit:m1 new" || len(r.deletes) != 0 || !strings.Contains(strings.Join(g.calls, ";"), "pin:m1 new") {
		t.Errorf("subadmin tạo: %v %v %v %v", err, f.calls, r.deletes, g.calls)
	}
	// quản trị công ty tạo: không kế thừa
	s, _, f, _ = mk()
	if _, err := s.AdminCreateUserGated(ctx, a1, omap.Of("username", "nv9", "password", "1234")); err != nil || len(f.calls) != 0 {
		t.Errorf("admin tạo: %v %v", err, f.calls)
	}
	// kế thừa lỗi -> xoá tài khoản vừa tạo, không ghim, trả lỗi
	r = newSubRepo()
	g = &fakeGranter{legacyOK: true}
	f = &fakeScopes{inheritErr: errors.New("db hỏng")}
	s = &Service{repo: okDeleteRepo{r}, access: g, companies: noCompanies{}, scopes: f}
	if _, err := s.AdminCreateUserGated(ctx, m1, omap.Of("username", "nv9", "password", "1234", "perms", []any{"sp_edit"})); err == nil ||
		!strings.Contains(err.Error(), "đã huỷ tạo tài khoản") || !strings.Contains(err.Error(), "db hỏng") ||
		strings.Join(r.deletes, ";") != "new" || strings.Contains(strings.Join(g.calls, ";"), "pin:") {
		t.Errorf("kế thừa lỗi: %v %v %v", err, r.deletes, g.calls)
	}
	// xoá cũng lỗi -> khoá tài khoản
	s, r, f, g = mk()
	f.inheritErr = errors.New("db hỏng")
	if _, err := s.AdminCreateUserGated(ctx, m1, omap.Of("username", "nv9", "password", "1234", "perms", []any{"sp_edit"})); err == nil ||
		!strings.Contains(err.Error(), "đã khoá tài khoản") || strings.Join(r.deletes, ";") != "new" ||
		strings.Join(r.patches, ";") != `new {"active":false}` || strings.Contains(strings.Join(g.calls, ";"), "pin:") {
		t.Errorf("kế thừa lỗi, xoá lỗi: %v %v %v %v", err, r.deletes, r.patches, g.calls)
	}

	// Deps.LeadScopes nối qua New
	if New(Deps{LeadScopes: f}).scopes != f {
		t.Error("New không nhận Deps.LeadScopes")
	}
}
