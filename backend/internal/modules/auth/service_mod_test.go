package auth

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/modules/users"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type modRepo struct {
	*fakeRepo
	ids []any
	all bool // giá trị all của lần gọi gần nhất
}

func (m *modRepo) ModCompanyIDs(_ context.Context, _ any, all bool) ([]any, error) {
	m.all = all
	return m.ids, nil
}
func (m *modRepo) UsersByUsername(context.Context, string) ([]*omap.Map, error) { return m.rows, nil }
func (m *modRepo) UpdateUser(context.Context, any, *omap.Map) error             { return nil }

type modCompaniesFake map[string]*omap.Map

func (m modCompaniesFake) GetCongTy(_ context.Context, id any) (*omap.Map, error) {
	return m[jsval.ToString(id)], nil
}
func (modCompaniesFake) HetHan(ct *omap.Map) bool { return ct.Val("het") == true }

func newMod(ids ...any) (*Service, *modRepo, *auditRec) {
	repo := &modRepo{ids: ids, fakeRepo: &fakeRepo{phien: map[string]string{sid1: "m1"}, rows: []*omap.Map{
		omap.Of("id", "m1", "username", "mod.dezonpro", "password_hash", "matkhau", "role", "staff", "active", true, "cong_ty_id", nil,
			"vai_tro_id", "r1", "mod_he_thong", true, "mod_tat_ca_ct", false)}}}
	s := newPure(testSecret, 1e12)
	s.repo = repo
	s.companies = modCompaniesFake{
		"cA":    omap.Of("id", "cA", "ten", "A", "ma", "a", "active", true, "email", "bi-mat@a.vn"),
		"cB":    omap.Of("id", "cB", "ten", "B", "ma", "b", "active", true),
		"cKhoa": omap.Of("id", "cKhoa", "ten", "K", "ma", "k", "active", false),
		"cHet":  omap.Of("id", "cHet", "ten", "H", "ma", "h", "active", true, "het", true),
	}
	aud := &auditRec{}
	s.auditor, s.fmt = aud, users.New(users.Deps{})
	return s, repo, aud
}

// Phiên của Mod: công ty làm việc luôn là một công ty được giao đang hoạt động (không bao giờ rỗng: rỗng là không lọc công ty);
// hết công ty vào được -> phiên hết hiệu lực. Kết quả trong bộ đệm cũng phải giữ dấu Mod.
func TestModSession(t *testing.T) {
	s, _, _ := newMod("cKhoa", "cHet", "cA", "cB")
	tok := s.makeTokenSid(omap.Of("id", "m1", "username", "mod.dezonpro", "role", "staff", "cong_ty_id", nil), sid1)
	for _, lan := range []string{"đọc database", "bộ đệm"} {
		a, err := s.SessionActor(context.Background(), tok)
		if err != nil || a == nil {
			t.Fatalf("%s: %v, %v", lan, a, err)
		}
		if !a.Mod || a.CT != "cA" || strings.Join(a.Cts, ",") != "cA,cB" || a.R != "staff" {
			t.Errorf("%s: %+v", lan, a)
		}
		a.CT = "cB" // middleware đổi công ty của request: không được dính sang request sau
	}
	for _, ids := range [][]any{nil, {"cKhoa", "cHet"}, {"khong-co"}} {
		s, _, _ := newMod(ids...)
		if a, err := s.SessionActor(context.Background(), tok); err != nil || a != nil {
			t.Errorf("công ty %v: muốn phiên bị từ chối, được %+v, %v", ids, a, err)
		}
	}
}

func TestModLogin(t *testing.T) {
	s, repo, aud := newMod("cHet", "cB", "cA")
	out, err := s.Login(context.Background(), "mod.dezonpro", "matkhau")
	if err != nil {
		t.Fatal(err)
	}
	u := jsval.AsMap(out.Val("user"))
	if got := js(omap.Of("ct", u.Val("congTyId"), "mod", u.Val("mod"), "ds", u.Val("modCongTy"), "all", u.Val("modTatCaCt"))); got !=
		`{"ct":"cB","mod":true,"ds":[{"id":"cB","ten":"B","ma":"b"},{"id":"cA","ten":"A","ma":"a"}],"all":false}` {
		t.Errorf("user = %s", got)
	}
	if jsval.AsMap(out.Val("congTy")).Val("id") != "cB" || aud.rows[0].Val("ct") != "cB" {
		t.Errorf("công ty = %s, nhật ký = %s", js(out.Val("congTy")), js(aud.rows[0]))
	}
	if repo.rows[0].Val("cong_ty_id") != nil {
		t.Error("đăng nhập không được sửa dòng users đọc từ kho")
	}
	s, _, _ = newMod("cKhoa")
	if _, err := s.Login(context.Background(), "mod.dezonpro", "matkhau"); err == nil || err.Error() != msgModNoCompany {
		t.Errorf("không còn công ty: %v", err)
	}
}

type modUsers struct{ u *omap.Map }

func (m modUsers) GetByID(context.Context, any) (*omap.Map, error) { return m.u, nil }

func TestModMe(t *testing.T) {
	s, repo, _ := newMod("cA", "cB")
	s.users = modUsers{repo.rows[0]}
	out, err := s.Me(context.Background(), &actor.Actor{UID: "m1", R: "staff", CT: "cB", Mod: true, Cts: []string{"cA", "cB"}})
	if err != nil {
		t.Fatal(err)
	}
	if out.Val("congTyId") != "cB" || jsval.AsMap(out.Val("congTy")).Val("ma") != "b" || len(jsval.AsArray(out.Val("modCongTy"))) != 2 {
		t.Errorf("me = %s", js(out))
	}
	if out.Val("modTatCaCt") != false {
		t.Errorf("modTatCaCt = %v", out.Val("modTatCaCt"))
	}
	repo.rows[0].Set("mod_tat_ca_ct", true)
	if out, err = s.Me(context.Background(), &actor.Actor{UID: "m1", R: "staff", CT: "cB", Mod: true, Cts: []string{"cA", "cB"}}); err != nil || out.Val("modTatCaCt") != true {
		t.Errorf("Mod được giao mọi công ty: modTatCaCt = %v, err = %v", out.Val("modTatCaCt"), err)
	}
	if _, err := s.Me(context.Background(), &actor.Actor{UID: "m1", R: "staff", CT: "cZ", Mod: true}); err == nil {
		t.Error("công ty không được giao phải báo lỗi")
	}
}
