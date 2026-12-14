package users

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Tên đăng nhập đuôi mã công ty (chỉ bản Go, 2026-12-10).

func TestWithCtSuffix(t *testing.T) {
	for _, c := range []struct{ in, ma, want string }{
		{"dung", "decox", "dung.decox"},
		{"dung.decox", "decox", "dung.decox"},
		{"dung.decox", " DecoX ", "dung.decox"},
		{"dung.decox2", "decox", "dung.decox2.decox"},
		{"decox", "decox", "decox.decox"},
		{"dung", "", "dung"},
		{"dung", "  ", "dung"},
	} {
		if got := withCtSuffix(c.in, c.ma); got != c.want {
			t.Errorf("withCtSuffix(%q, %q) = %q, muốn %q", c.in, c.ma, got, c.want)
		}
	}
}

func TestSwapCtSuffix(t *testing.T) {
	for _, c := range []struct{ in, oldMa, newMa, want string }{
		{"dung.decox", "decox", "decox2", "dung.decox2"},
		{"dung", "decox", "decox2", "dung"},            // tài khoản cũ không theo quy tắc: giữ nguyên
		{"dung.decox2", "decox", "abc", "dung.decox2"}, // không phải đuôi .decox
		{".decox", "decox", "abc", ".decox"},           // phần đầu rỗng
		{"dung.decox", "decox", "", "dung.decox"},      // công ty mới không có mã
		{"dung.decox", "", "abc", "dung.decox"},        // công ty cũ không có mã
		{"dung.decox", "decox", "DECOX", "dung.decox"}, // cùng mã
		{"a.decox.decox", "decox", "x", "a.decox.x"},
	} {
		if got := swapCtSuffix(c.in, c.oldMa, c.newMa); got != c.want {
			t.Errorf("swapCtSuffix(%q, %q, %q) = %q, muốn %q", c.in, c.oldMa, c.newMa, got, c.want)
		}
	}
}

func TestCtUsername(t *testing.T) {
	if got, err := ctUsername("dung", "decox"); err != nil || got != "dung.decox" {
		t.Errorf("dung: %q %v", got, err)
	}
	for _, c := range []struct{ in, ma string }{{".decox", "decox"}, {"dung", "bad ma"}} {
		if _, err := ctUsername(c.in, c.ma); err == nil || err.Error() != msgUsername {
			t.Errorf("ctUsername(%q, %q): lỗi %v, muốn %q", c.in, c.ma, err, msgUsername)
		}
	}
}

// sfxRepo: kho giả tối thiểu cho tạo / sửa tài khoản.
type sfxRepo struct {
	Repository
	users   map[string]*omap.Map
	inserts []*omap.Map
	patches []*omap.Map
	audits  []*omap.Map
	cts     []any // CompanyIDs (nil = không có công ty nào ngoài công ty của tài khoản)
	ctsErr  error
}

func (r *sfxRepo) CompanyIDs(context.Context) ([]any, error) { return r.cts, r.ctsErr }

func newSfxRepo() *sfxRepo {
	return &sfxRepo{users: map[string]*omap.Map{
		"n1": omap.Of("id", "n1", "username", "dung.decox", "role", "staff", "cong_ty_id", "c1"),
		"n2": omap.Of("id", "n2", "username", "cu", "role", "staff", "cong_ty_id", "c1"),
		"n3": omap.Of("id", "n3", "username", "lan.decox2", "role", "staff", "cong_ty_id", "c2"),
		"s1": omap.Of("id", "s1", "username", "sa.decox", "role", "super", "cong_ty_id", "c1"),
		"a1": omap.Of("id", "a1", "username", "ad.decox", "role", "admin", "cong_ty_id", "c1"),
	}}
}

func (r *sfxRepo) UserByID(_ context.Context, id any) (*omap.Map, error) {
	return r.users[jsval.ToString(id)], nil
}

func (r *sfxRepo) UsersByUsername(_ context.Context, name string) ([]*omap.Map, error) {
	for _, u := range r.users {
		if u.Val("username") == name {
			return []*omap.Map{u}, nil
		}
	}
	return nil, nil
}

func (r *sfxRepo) CompanyUserIDs(context.Context, any) ([]*omap.Map, error) { return nil, nil }

func (r *sfxRepo) ActiveAdmins(context.Context, any) ([]*omap.Map, error) {
	return []*omap.Map{omap.Of("id", "x"), omap.Of("id", "y")}, nil
}

func (r *sfxRepo) InsertUser(_ context.Context, row *omap.Map) ([]*omap.Map, error) {
	r.inserts = append(r.inserts, row)
	out := row.Clone()
	out.Set("id", "new")
	return []*omap.Map{out}, nil
}

func (r *sfxRepo) UpdateUser(_ context.Context, id any, patch *omap.Map) ([]*omap.Map, error) {
	r.patches = append(r.patches, patch)
	u := r.users[jsval.ToString(id)].Clone()
	for _, k := range patch.Keys() {
		u.Set(k, patch.Val(k))
	}
	return []*omap.Map{u}, nil
}

func (r *sfxRepo) InsertAudit(_ context.Context, row *omap.Map) error {
	r.audits = append(r.audits, row)
	return nil
}

// maCompanies: công ty id -> mã (id không có trong map: không có công ty).
type maCompanies map[string]string

func (m maCompanies) GetCongTy(_ context.Context, id any) (*omap.Map, error) {
	ma, ok := m[jsval.ToString(id)]
	if !ok {
		return nil, nil
	}
	return omap.Of("id", id, "ma", ma), nil
}
func (maCompanies) HetHan(*omap.Map) bool { return false }

func sfxSvc() (*Service, *sfxRepo) {
	r := newSfxRepo()
	return &Service{repo: r, companies: maCompanies{"c1": "decox", "c2": "decox2", "c3": ""}}, r
}

func sfxActors() (context.Context, *actor.Actor, context.Context, *actor.Actor) {
	return tenant.With(context.Background(), tenant.Ctx{UID: "a1", Role: "admin", CongTyID: "c1"}),
		&actor.Actor{UID: "a1", U: "ad.decox", R: "admin", CT: "c1"},
		tenant.With(context.Background(), tenant.Ctx{UID: "s1", Role: "super", CongTyID: "c1"}),
		&actor.Actor{UID: "s1", U: "sa.decox", R: "super", CT: "c1"}
}

func TestCreateUserCtSuffix(t *testing.T) {
	actx, adm, sctx, sup := sfxActors()
	cases := []struct {
		n    string
		ctx  context.Context
		a    *actor.Actor
		data *omap.Map
		want string
	}{
		{"nhân viên tự nối đuôi", actx, adm, omap.Of("username", " Hoa ", "password", "1234"), "hoa.decox"},
		{"đã có đuôi giữ nguyên", actx, adm, omap.Of("username", "hoa.decox", "password", "1234"), "hoa.decox"},
		{"subadmin", actx, adm, omap.Of("username", "mai", "password", "1234", "role", "subadmin"), "mai.decox"},
		{"super tạo admin công ty khác", sctx, sup, omap.Of("username", "boss", "password", "1234", "role", "admin", "congTyId", "c2"), "boss.decox2"},
		{"super tạo super: miễn", sctx, sup, omap.Of("username", "root", "password", "1234", "role", "super"), "root"},
		{"admin gửi role super: thành staff, vẫn nối đuôi", actx, adm, omap.Of("username", "kha", "password", "1234", "role", "super"), "kha.decox"},
		{"công ty không có mã", sctx, sup, omap.Of("username", "lan", "password", "1234", "congTyId", "c3"), "lan"},
	}
	for _, c := range cases {
		s, r := sfxSvc()
		out, err := s.AdminCreateUser(c.ctx, c.a, c.data)
		if err != nil {
			t.Errorf("%s: lỗi %v", c.n, err)
			continue
		}
		if out.Val("username") != c.want || r.inserts[0].Val("username") != c.want {
			t.Errorf("%s: trả %v, ghi %v, muốn %q", c.n, out.Val("username"), r.inserts[0].Val("username"), c.want)
		}
		if d := jsval.ToString(r.audits[len(r.audits)-1].Val("detail")); d != "Tạo tài khoản "+c.want+" ("+jsval.ToString(r.inserts[0].Val("role"))+")" {
			t.Errorf("%s: nhật ký %q", c.n, d)
		}
	}

	// trùng tên CUỐI: "dung" -> dung.decox đã có
	s, r := sfxSvc()
	want := `Tên đăng nhập "dung.decox" đã có người dùng — chọn tên khác`
	if _, err := s.AdminCreateUser(actx, adm, omap.Of("username", "dung", "password", "1234")); err == nil || err.Error() != want || len(r.inserts) != 0 {
		t.Errorf("trùng tên cuối: lỗi %v, muốn %q; đã ghi %d", err, want, len(r.inserts))
	}
	// tên gõ vẫn phải >= 3 ký tự (đuôi không bù cho tên quá ngắn); phần đầu rỗng bị chặn
	for _, name := range []string{"ab", ".decox"} {
		s, r = sfxSvc()
		if _, err := s.AdminCreateUser(actx, adm, omap.Of("username", name, "password", "1234")); err == nil || err.Error() != msgUsername || len(r.inserts) != 0 {
			t.Errorf("%q: lỗi %v, muốn %q", name, err, msgUsername)
		}
	}
}

func TestUpdateUserCtSuffix(t *testing.T) {
	actx, adm, sctx, sup := sfxActors()
	cases := []struct {
		n      string
		ctx    context.Context
		a      *actor.Actor
		id     string
		fields *omap.Map
		want   any // username ghi vào patch; nil = không đổi tên
	}{
		{"đổi tên: tự nối đuôi", actx, adm, "n1", omap.Of("username", "Dung2"), "dung2.decox"},
		{"đổi tên đã có đuôi", actx, adm, "n1", omap.Of("username", "dung3.decox"), "dung3.decox"},
		{"gửi lại phần đầu của tên đang có", actx, adm, "n1", omap.Of("username", "dung", "hoTen", "D"), nil},
		{"tài khoản cũ gửi lại đúng tên: không đụng", actx, adm, "n2", omap.Of("username", "cu", "hoTen", "C"), nil},
		{"tài khoản cũ sửa trường khác: không đụng", actx, adm, "n2", omap.Of("hoTen", "C"), nil},
		{"tài khoản cũ đổi tên: theo quy tắc", actx, adm, "n2", omap.Of("username", "cu2"), "cu2.decox"},
		{"super chuyển công ty: đổi đuôi", sctx, sup, "n1", omap.Of("congTyId", "c2"), "dung.decox2"},
		{"super chuyển công ty, tài khoản cũ: giữ tên", sctx, sup, "n2", omap.Of("congTyId", "c2"), nil},
		{"super chuyển công ty + đổi tên", sctx, sup, "n1", omap.Of("congTyId", "c2", "username", "moi"), "moi.decox2"},
		{"super chuyển công ty, gửi lại tên cũ đủ đuôi", sctx, sup, "n1", omap.Of("congTyId", "c2", "username", "dung.decox"), "dung.decox2"},
		{"chuyển sang công ty không có mã: giữ tên", sctx, sup, "n1", omap.Of("congTyId", "c3"), nil},
		{"chuyển cùng công ty: không đổi", sctx, sup, "n1", omap.Of("congTyId", "c1"), nil},
		{"tài khoản super: miễn đuôi", sctx, sup, "s1", omap.Of("username", "root"), "root"},
		{"tài khoản super chuyển công ty: giữ tên", sctx, sup, "s1", omap.Of("congTyId", "c2"), nil},
		{"nâng lên super cùng lúc đổi tên: miễn", sctx, sup, "n1", omap.Of("role", "super", "username", "boss"), "boss"},
		{"admin gửi congTyId: bị bỏ qua, không đổi đuôi", actx, adm, "n1", omap.Of("congTyId", "c2"), nil},
	}
	for _, c := range cases {
		s, r := sfxSvc()
		out, err := s.AdminUpdateUser(c.ctx, c.a, c.id, c.fields)
		if err != nil {
			t.Errorf("%s: lỗi %v", c.n, err)
			continue
		}
		var got any
		if len(r.patches) > 0 && r.patches[0].Has("username") {
			got = r.patches[0].Val("username")
		}
		if got != c.want {
			t.Errorf("%s: username ghi %v, muốn %v", c.n, got, c.want)
		}
		if c.want != nil && out.Val("username") != c.want {
			t.Errorf("%s: trả về %v", c.n, out.Val("username"))
		}
	}

	// trùng tên cuối: đổi n2 thành "dung" -> dung.decox (tên của n1) -> 409, không ghi
	s, r := sfxSvc()
	_, err := s.AdminUpdateUser(actx, adm, "n2", omap.Of("username", "dung"))
	if st, _ := apperr.Status(err); st != 409 || errStr(err) != `Tên đăng nhập "dung.decox" đã có người dùng — chọn tên khác` || len(r.patches) != 0 {
		t.Errorf("đổi tên trùng: %d %v, đã ghi %d", st, err, len(r.patches))
	}
	// super chuyển công ty mà tên mới trùng: dung.decox2 đã có
	s, r = sfxSvc()
	r.users["n4"] = omap.Of("id", "n4", "username", "dung.decox2", "role", "staff", "cong_ty_id", "c2")
	_, err = s.AdminUpdateUser(sctx, sup, "n1", omap.Of("congTyId", "c2"))
	if st, _ := apperr.Status(err); st != 409 || errStr(err) != `Tên đăng nhập "dung.decox2" đã có người dùng — chọn tên khác` || len(r.patches) != 0 {
		t.Errorf("chuyển công ty trùng tên: %d %v, đã ghi %d", st, err, len(r.patches))
	}
	// tên gõ sai dạng
	s, r = sfxSvc()
	if _, err := s.AdminUpdateUser(actx, adm, "n1", omap.Of("username", "a b")); errStr(err) != msgUsername || len(r.patches) != 0 {
		t.Errorf("tên sai dạng: %v", err)
	}
	// đường Gated (admin sửa nhân viên) đi cùng quy tắc
	s, r = sfxSvc()
	if _, err := s.AdminUpdateUserGated(actx, adm, "n2", omap.Of("username", "cu3")); err != nil || len(r.patches) != 1 || r.patches[0].Val("username") != "cu3.decox" {
		t.Errorf("Gated đổi tên: %v %v", err, r.patches)
	}
}
