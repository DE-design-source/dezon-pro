package materials

import (
	"context"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// coRepo: danh mục công ty (cong_ty) + users đặt sẵn; ghi lại có đọc NoScope cong_ty không.
type coRepo struct {
	Repository
	cos   []*omap.Map
	users []*omap.Map
}

func (r *coRepo) Select(_ context.Context, table string, opt ...database.SelectOpt) ([]*omap.Map, error) {
	o := database.SelectOpt{}
	if len(opt) > 0 {
		o = opt[0]
	}
	switch table {
	case "cong_ty":
		var out []*omap.Map
		for _, c := range r.cos {
			if o.Filter == "la_cong_ty_chinh=is.true" && c.Val("la_cong_ty_chinh") == true ||
				o.Filter == database.Eq("id", c.Val("id")) {
				out = append(out, c)
			}
		}
		return out, nil
	case "users":
		if o.Filter == "role=eq.super" {
			var out []*omap.Map
			for _, u := range r.users {
				if u.Val("role") == "super" {
					out = append(out, u)
				}
			}
			return out, nil
		}
		return r.users, nil
	}
	return nil, nil
}

type notiRec struct{ to []any }

func (n *notiRec) Notify(_ context.Context, userID any, _, _, _ string, _ any) {
	n.to = append(n.to, userID)
}

func coCtx(ct any) context.Context {
	return tenant.With(context.Background(), tenant.Ctx{CongTyID: ct, Role: "admin"})
}

// Công ty không phải công ty chính: chỉ super duyệt / giao duyệt; admin được giao, nhân viên sp_duyet đều bị từ chối.
// Công ty chính giữ luật cũ; chưa có công ty chính trong hệ thống thì cũng giữ luật cũ.
func TestSpApprovalRightsCongTyCon(t *testing.T) {
	users := userMap{
		"a1": omap.Of("id", "a1", "role", "admin", "duoc_duyet_sp", true),
		"n1": omap.Of("id", "n1", "role", "staff", "perms", "sp_edit,sp_duyet"),
	}
	repo := &coRepo{cos: []*omap.Map{
		omap.Of("id", "DZ", "la_cong_ty_chinh", true),
		omap.Of("id", "CON", "la_cong_ty_chinh", false),
	}}
	s := New(Deps{Repo: repo, Users: users, UserFmt: stubDeps{}})
	cases := []struct {
		ct          string
		a           *actor.Actor
		duyet, giao bool
	}{
		{"CON", &actor.Actor{UID: "s", R: "super"}, true, true},
		{"CON", &actor.Actor{UID: "a1", R: "admin", CT: "CON"}, false, false},
		{"CON", &actor.Actor{UID: "n1", R: "staff", CT: "CON"}, false, false},
		{"DZ", &actor.Actor{UID: "a1", R: "admin", CT: "DZ"}, true, true},
		{"DZ", &actor.Actor{UID: "n1", R: "staff", CT: "DZ"}, true, false},
		{"", &actor.Actor{UID: "a1", R: "admin", CT: "CON"}, false, false}, // ctx không có công ty: lấy công ty của tài khoản
	}
	for _, c := range cases {
		ctx := context.Background()
		if c.ct != "" {
			ctx = coCtx(c.ct)
		}
		d, g, err := s.SpApprovalRights(ctx, c.a)
		if err != nil || d != c.duyet || g != c.giao {
			t.Errorf("%s %s: duyet=%v giao=%v err=%v, muốn %v %v", c.ct, c.a.UID, d, g, err, c.duyet, c.giao)
		}
	}
	// bị từ chối ở cửa ngõ duyệt trước khi đụng dữ liệu
	for _, a := range []*actor.Actor{{UID: "a1", R: "admin", CT: "CON"}, {UID: "n1", R: "staff", CT: "CON"}} {
		if _, err := s.SetSpDuyetGated(coCtx("CON"), a, []any{"X"}, true); err == nil || err.Error() != msgKhongDuyet {
			t.Errorf("%s duyệt được ở công ty con: %v", a.UID, err)
		}
	}
	// chưa có công ty chính: công ty thường giữ luật cũ
	s2 := New(Deps{Repo: &coRepo{cos: []*omap.Map{omap.Of("id", "CON", "la_cong_ty_chinh", false)}}, Users: users, UserFmt: stubDeps{}})
	if d, g, err := s2.SpApprovalRights(coCtx("CON"), &actor.Actor{UID: "a1", R: "admin", CT: "CON"}); err != nil || !d || !g {
		t.Errorf("không có công ty chính: duyet=%v giao=%v err=%v", d, g, err)
	}
}

// Thông báo SP chờ duyệt của công ty con chỉ gửi super; công ty chính gửi cả admin được giao + nhân viên sp_duyet.
func TestGuiDuyetCongTyCon(t *testing.T) {
	repo := &coRepo{
		cos: []*omap.Map{omap.Of("id", "DZ", "la_cong_ty_chinh", true), omap.Of("id", "CON", "la_cong_ty_chinh", false)},
		users: []*omap.Map{
			omap.Of("id", "s1", "role", "super"),
			omap.Of("id", "a1", "role", "admin", "duoc_duyet_sp", true),
			omap.Of("id", "n1", "role", "staff", "perms", "sp_duyet"),
		},
	}
	for _, c := range []struct {
		ct   string
		want int
	}{{"CON", 1}, {"DZ", 3}} {
		n := &notiRec{}
		s := New(Deps{Repo: repo, Notifier: n, UserFmt: stubDeps{}})
		s.duyetPend["k"] = &duyetBatch{them: 1}
		s.guiDuyet(coCtx(c.ct), "k", "nv", "x")
		if len(n.to) != c.want || (c.ct == "CON" && n.to[0] != "s1") {
			t.Errorf("%s: người nhận %v, muốn %d", c.ct, n.to, c.want)
		}
	}
}
