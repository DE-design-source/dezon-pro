package companies

import (
	"context"
	"testing"
	"time"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// Chỉ bản Go (2026-12-10): mọi tài khoản, kể cả super, thuộc một công ty (migration 0086).

// soUserRepo: danh sách công ty + tài khoản cho ListCongTy.
type soUserRepo struct {
	mauRepo
	cts   []*omap.Map
	users []*omap.Map
}

func (r *soUserRepo) ListCongTy(context.Context) ([]*omap.Map, error) { return r.cts, nil }
func (r *soUserRepo) UserRefs(context.Context) ([]*omap.Map, error)   { return r.users, nil }

// soUser không tính tài khoản super thuộc công ty.
func TestListCongTySoUserBoSuper(t *testing.T) {
	r := &soUserRepo{
		cts: []*omap.Map{omap.Of("id", "C1", "ten", "Decox"), omap.Of("id", "C2", "ten", "Khác")},
		users: []*omap.Map{
			omap.Of("id", "u1", "cong_ty_id", "C1", "active", true, "role", "super"),
			omap.Of("id", "u2", "cong_ty_id", "C1", "active", true, "role", "admin"),
			omap.Of("id", "u3", "cong_ty_id", "C1", "active", false, "role", "staff"),
			omap.Of("id", "u4", "cong_ty_id", "C2", "active", true, "role", "super"),
			omap.Of("id", "u5", "cong_ty_id", "C2", "active", true, "role", nil),
		},
	}
	s := &Service{repo: r, now: time.Now}
	out, err := s.ListCongTy(context.Background(), super)
	if err != nil {
		t.Fatal(err)
	}
	got := []any{}
	for _, o := range out {
		got = append(got, o.(*omap.Map).Val("soUser"))
	}
	if js(t, got) != `[2,1]` {
		t.Errorf("soUser = %s, muốn [2,1] (không tính super)", js(t, got))
	}
}

// Nhật ký tạo / sửa / xoá công ty do super làm ghi vào công ty đích; admin sửa công ty mình không truyền công ty.
func TestAuditCongTyDich(t *testing.T) {
	ctx := context.Background()
	r := &mauRepo{}
	au := &auditStub{}
	s := &Service{repo: r, now: time.Now, auditor: au, creator: &creatorStub{}}
	if _, err := s.CreateCongTy(ctx, super, omap.Of("ten", "Cty Mới")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateCongTy(ctx, super, "C9", omap.Of("ten", "Đổi")); err != nil {
		t.Fatal(err)
	}
	admin := &actor.Actor{UID: "a1", U: "ad", R: "admin", CT: "C1"}
	if _, err := s.UpdateCongTy(ctx, admin, "C1", omap.Of("sdt", "0909")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteCongTy(ctx, super, "C7"); err != nil {
		t.Fatal(err)
	}
	if got, want := js(t, au.cts), `["ID-1","C9",null,"C7"]`; got != want {
		t.Errorf("công ty ghi nhật ký = %s, muốn %s (%s)", got, want, js(t, au.calls))
	}
}
