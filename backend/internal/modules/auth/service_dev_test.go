package auth

import (
	"context"
	"testing"

	"qspro-backend/internal/modules/users"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Dev của Dezon Pro (migration 0096): phiên nạp Actor.Dev từ users.la_dev, cả khi lấy từ bộ đệm; super không có cờ thì không phải Dev;
// cờ trên tài khoản không phải super bị bỏ qua. Me / đăng nhập trả "dev": true chỉ khi là Dev.
func TestDevSession(t *testing.T) {
	for _, c := range []struct {
		role string
		dev  any
		want bool
	}{{"super", true, true}, {"super", false, false}, {"super", nil, false}, {"admin", true, false}} {
		repo := &fakeRepo{phien: map[string]string{sid1: "d1"}, rows: []*omap.Map{
			omap.Of("id", "d1", "username", "dv", "role", c.role, "active", true, "cong_ty_id", "c1", "la_dev", c.dev)}}
		s := newPure(testSecret, 1e12)
		s.repo = repo
		s.companies = modCompaniesFake{"c1": omap.Of("id", "c1", "active", true)}
		tok := s.makeTokenSid(omap.Of("id", "d1", "username", "dv", "role", c.role, "cong_ty_id", "c1"), sid1)
		for _, lan := range []string{"đọc database", "bộ đệm"} {
			a, err := s.SessionActor(context.Background(), tok)
			if err != nil || a == nil {
				t.Fatalf("%s %v: %v, %v", c.role, c.dev, a, err)
			}
			if a.Dev != c.want || a.IsDev() != c.want {
				t.Errorf("%s %v (%s): Dev = %v, muốn %v", c.role, c.dev, lan, a.Dev, c.want)
			}
		}
		if repo.calls != 1 {
			t.Errorf("lần 2 phải lấy từ bộ đệm, đọc database %d lần", repo.calls)
		}
	}
}

func TestDevMe(t *testing.T) {
	s := newPure(testSecret, 1e12)
	s.companies = modCompaniesFake{"c1": omap.Of("id", "c1", "active", true)}
	s.fmt = users.New(users.Deps{})
	for _, c := range []struct {
		dev  any
		want string
	}{{true, `true`}, {false, `undefined`}, {nil, `undefined`}} {
		s.users = modUsers{omap.Of("id", "d1", "username", "dv", "role", "super", "active", true, "cong_ty_id", "c1", "la_dev", c.dev)}
		out, err := s.Me(context.Background(), &actor.Actor{UID: "d1", R: "super", Dev: c.dev == true})
		if err != nil {
			t.Fatal(err)
		}
		if got := jsval.ToString(out.Val("dev")); got != c.want || (c.want == "undefined" && out.Has("dev")) {
			t.Errorf("dev %v: me.dev = %s, muốn %s (%s)", c.dev, got, c.want, js(out))
		}
	}
}
