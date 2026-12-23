package access

import (
	"context"
	"errors"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/tenant"
)

// typeErrFake: đọc loại công ty lỗi.
type typeErrFake struct{ *roleFake }

func (typeErrFake) CompanyType(context.Context, string) (string, bool, error) {
	return "", false, errors.New("hỏng")
}

// N67: GET /access/me trả companyType = loại công ty của phiên (admin công ty ncc cũng nhận ra); super không "xem như" -> "".
func TestMeCompanyType(t *testing.T) {
	f := newRoleFake()
	f.company("c1", "").company("c2", "").company("c3", "").
		user("a1", "admin", "", "c1").user("u1", "staff", "", "c1").user("a2", "admin", "", "c2").
		user("a3", "admin", "", "c3").user("a4", "admin", "", "c9").user("s2", "super", "", "c2")
	f.companies["c1"].Set("phan_loai", "ncc")
	f.companies["c2"].Set("phan_loai", "kts")
	s := newSvc(f.fakeRepo)
	s.roles = f
	ctx := context.Background()
	for _, c := range []struct {
		name string
		ctx  context.Context
		a    *actor.Actor
		want string
	}{
		{"admin công ty ncc", ctx, &actor.Actor{UID: "a1", R: "admin", CT: "c1"}, "ncc"},
		{"nhân viên công ty ncc", ctx, &actor.Actor{UID: "u1", R: "staff", CT: "c1"}, "ncc"},
		{"admin công ty khác", ctx, &actor.Actor{UID: "a2", R: "admin", CT: "c2"}, "kts"},
		{"công ty chưa phân loại", ctx, &actor.Actor{UID: "a3", R: "admin", CT: "c3"}, ""},
		{"công ty không còn", ctx, &actor.Actor{UID: "a4", R: "admin", CT: "c9"}, ""},
		{"super", ctx, superA, ""},
		{"super có công ty riêng, không xem như", tenant.With(ctx, tenant.Ctx{UID: "s2", Role: "super", CongTyID: "c2"}),
			&actor.Actor{UID: "s2", R: "super", CT: "c2"}, ""},
		{"super xem như công ty ncc", tenant.With(ctx, tenant.Ctx{UID: "s1", Role: "super", ViewAs: "c1"}), superA, "ncc"},
	} {
		r, err := s.Me(c.ctx, c.a)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		keys := r.Keys()
		if got, ok := r.Val("companyType").(string); !ok || got != c.want || keys[len(keys)-1] != "companyType" {
			t.Errorf("%s: companyType = %#v (khoá %v), muốn %q ở cuối", c.name, r.Val("companyType"), keys, c.want)
		}
	}
	// lỗi đọc loại công ty: trả lỗi, không nuốt thành ""
	s.roles = typeErrFake{f}
	if _, err := s.Me(ctx, &actor.Actor{UID: "a1", R: "admin", CT: "c1"}); err == nil {
		t.Error("lỗi đọc loại công ty: phải trả lỗi")
	}
}
