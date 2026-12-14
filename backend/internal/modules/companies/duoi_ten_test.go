package companies

import (
	"context"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/platform/database"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Chỉ bản Go (2026-12-10): mã công ty là tiền tố đường dẫn (/<mã>/qs) nên không trùng route; tên đăng nhập có đuôi ".<mã công ty>";
// đổi mã thì đổi đuôi tên các tài khoản của công ty trong cùng transaction.

// Mặc định của repo giả: công ty không có tài khoản, không tên nào trùng.
func (f *fakeRepo) TenUsersOfCongTy(context.Context, any) ([]*omap.Map, error) { return nil, nil }
func (f *fakeRepo) UsersByNames(context.Context, []string) ([]*omap.Map, error) {
	return nil, nil
}
func (f *fakeRepo) DoiTenUser(context.Context, any, string) error { return nil }

// tenRepo: công ty mã ma có các tài khoản users; UsersByNames trả trung; ghi lại các lần tìm / đổi tên.
type tenRepo struct {
	maRepo
	users    []*omap.Map
	trung    []*omap.Map
	tim      [][]string
	doi      []string
	doiErr   error
	timUser  []string
	userDup  []*omap.Map
	docUsers int
}

func (r *tenRepo) TenUsersOfCongTy(context.Context, any) ([]*omap.Map, error) {
	r.docUsers++
	return r.users, nil
}

func (r *tenRepo) UsersByNames(_ context.Context, names []string) ([]*omap.Map, error) {
	r.tim = append(r.tim, append([]string(nil), names...))
	return r.trung, nil
}

func (r *tenRepo) DoiTenUser(_ context.Context, id any, username string) error {
	if r.doiErr != nil {
		return r.doiErr
	}
	r.doi = append(r.doi, jsval.ToString(id)+"="+username)
	return nil
}

func (r *tenRepo) UserIDsByName(_ context.Context, username string) ([]*omap.Map, error) {
	r.timUser = append(r.timUser, username)
	return r.userDup, nil
}

func (r *tenRepo) InsertCongTy(_ context.Context, row *omap.Map) ([]*omap.Map, error) {
	r.inserted = row
	return []*omap.Map{omap.Assign(omap.Of("id", "ID-1"), row)}, nil
}

func u(id, name string) *omap.Map { return omap.Of("id", id, "username", name) }

func TestMaDanhRiengCreate(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		data *omap.Map
		ma   string
	}{
		{omap.Of("ten", "Công ty A", "ma", " QS "), "qs"},
		{omap.Of("ten", "Chat"), "chat"}, // mã tự sinh từ tên: báo, không tự đổi
		{omap.Of("ten", "X", "ma", "API Docs"), "api-docs"},
		{omap.Of("ten", "X", "ma", "Cài đặt"), "cai-dat"},
		{omap.Of("ten", "X", "ma", "healthz"), "healthz"},
	} {
		r := &tenRepo{}
		cr := &creatorStub{}
		s := &Service{repo: r, now: time.Now, auditor: &auditStub{}, creator: cr}
		_, err := s.CreateCongTy(ctx, super, c.data.Clone().Set("adminUser", "dung").Set("adminPass", "secret1"))
		want := `Mã công ty "` + c.ma + `" trùng tên trang của hệ thống — chọn mã khác.`
		if err == nil || err.Error() != want {
			t.Errorf("%s: muốn %q, được %v", js(t, c.data), want, err)
			continue
		}
		if st, _ := apperr.Status(err); st != 400 {
			t.Errorf("%s: mã HTTP %d, muốn 400", c.ma, st)
		}
		if r.inserted != nil || len(cr.calls) != 0 || len(r.timUser) != 0 {
			t.Errorf("%s: không được chèn công ty / tạo tài khoản", c.ma)
		}
	}
	// mã thường vẫn tạo được; mã chỉ chứa tên dành riêng ở giữa không bị chặn
	for _, ma := range []string{"decox", "qs-decox", "chat2"} {
		r := &tenRepo{}
		s := &Service{repo: r, now: time.Now, auditor: &auditStub{}, creator: &creatorStub{}}
		if _, err := s.CreateCongTy(ctx, super, omap.Of("ten", "X", "ma", ma)); err != nil {
			t.Errorf("%s: %v", ma, err)
		}
	}
}

func TestMaDanhRiengUpdate(t *testing.T) {
	ctx := context.Background()
	r := &tenRepo{maRepo: maRepo{ma: "decox"}, users: []*omap.Map{u("U1", "dung.decox")}}
	au := &auditStub{}
	s := &Service{repo: r, now: time.Now, auditor: au}
	_, err := s.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "Mua Hang", "ten", "X"))
	want := `Mã công ty "mua-hang" trùng tên trang của hệ thống — chọn mã khác.`
	if err == nil || err.Error() != want {
		t.Fatalf("muốn %q, được %v", want, err)
	}
	if st, _ := apperr.Status(err); st != 400 {
		t.Errorf("mã HTTP %d, muốn 400", st)
	}
	if len(r.patches) != 0 || len(r.timMa) != 0 || len(r.doi) != 0 || r.docUsers != 0 || len(au.calls) != 0 {
		t.Error("mã dành riêng thì không ghi, không kiểm trùng, không đổi tên")
	}
	// công ty cũ đang có mã trùng route (dữ liệu trước quy tắc): gửi lại đúng mã đó thì không lỗi (mã không đổi)
	r2 := &tenRepo{maRepo: maRepo{ma: "it"}}
	s2 := &Service{repo: r2, now: time.Now, auditor: &auditStub{}}
	if _, err := s2.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "IT", "sdt", "0909")); err != nil {
		t.Fatal(err)
	}
	if got := js(t, r2.patches); got != `[{"sdt":"0909"}]` {
		t.Errorf("patch = %s", got)
	}
}

// Danh sách mã dành riêng phải gồm mọi ROUTE_SEGS của giao diện (frontend/src/services/companyPath.js).
func TestMaDanhRiengKhopRouteSegs(t *testing.T) {
	b, err := os.ReadFile("../../../../frontend/src/services/companyPath.js")
	if err != nil {
		t.Fatalf("đọc ROUTE_SEGS của giao diện: %v", err)
	}
	m := regexp.MustCompile(`(?s)ROUTE_SEGS\s*=\s*\[(.*?)\]`).FindSubmatch(b)
	if m == nil {
		t.Fatal("không tìm thấy ROUTE_SEGS trong companyPath.js")
	}
	segs := regexp.MustCompile(`'([^']+)'`).FindAllSubmatch(m[1], -1)
	if len(segs) == 0 {
		t.Fatal("ROUTE_SEGS rỗng")
	}
	for _, sg := range segs {
		if k := string(sg[1]); !maDanhRieng[k] {
			t.Errorf("ROUTE_SEGS có %q nhưng maDanhRieng (model.go) chưa có", k)
		}
	}
}

func TestCreateCongTyAdminDuoi(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct{ in, want string }{
		{" Dung ", "dung.decox"},
		{"dung.decox", "dung.decox"}, // đã có đuôi: không nối lần hai
		{"dung.dezon", "dung.dezon.decox"},
		{"decox", "decox.decox"},
	} {
		r := &tenRepo{}
		cr := &creatorStub{}
		s := &Service{repo: r, now: time.Now, auditor: &auditStub{}, creator: cr}
		if _, err := s.CreateCongTy(ctx, super, omap.Of("ten", "Decox", "adminUser", c.in, "adminPass", "secret1")); err != nil {
			t.Fatalf("%q: %v", c.in, err)
		}
		if got := js(t, r.timUser); got != `["`+c.want+`"]` {
			t.Errorf("%q: kiểm trùng theo %s, muốn %q", c.in, got, c.want)
		}
		if len(cr.calls) != 1 || cr.calls[0].Val("username") != c.want {
			t.Errorf("%q: tên gửi module users %s, muốn %q", c.in, js(t, cr.calls), c.want)
		}
	}
	// trùng tên cuối: báo theo tên cuối, không chèn công ty
	r := &tenRepo{userDup: []*omap.Map{omap.Of("id", "X")}}
	cr := &creatorStub{}
	s := &Service{repo: r, now: time.Now, auditor: &auditStub{}, creator: cr}
	_, err := s.CreateCongTy(ctx, super, omap.Of("ten", "Decox", "adminUser", "dung", "adminPass", "secret1"))
	if want := `Tên đăng nhập "dung.decox" đã có người dùng — chọn tên khác`; err == nil || err.Error() != want {
		t.Fatalf("muốn %q, được %v", want, err)
	}
	if r.inserted != nil || len(cr.calls) != 0 {
		t.Error("trùng tên thì không chèn công ty / tạo tài khoản")
	}
	// không có mật khẩu: không tạo chủ, không kiểm tên
	r2 := &tenRepo{}
	s2 := &Service{repo: r2, now: time.Now, auditor: &auditStub{}, creator: &creatorStub{}}
	if _, err := s2.CreateCongTy(ctx, super, omap.Of("ten", "Decox", "adminUser", "dung")); err != nil {
		t.Fatal(err)
	}
	if len(r2.timUser) != 0 {
		t.Errorf("không tạo chủ thì không kiểm tên: %v", r2.timUser)
	}
}

func TestDoiMaDoiTenTaiKhoan(t *testing.T) {
	ctx := context.Background()
	r := &tenRepo{maRepo: maRepo{ma: "decox"}, users: []*omap.Map{
		u("U1", "dung.decox"), u("U2", "admin"), u("U3", "lan.decox"), u("U4", "x.decox-cu"), u("U5", "decox"), u("U6", ".decox"),
		u("U7", "a.b.decox"),
	}}
	au := &auditStub{}
	s := &Service{repo: r, now: time.Now, auditor: au}
	out, err := s.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "Decox2"))
	if err != nil {
		t.Fatal(err)
	}
	if got := js(t, r.doi); got != `["U1=dung.decox2","U3=lan.decox2","U7=a.b.decox2"]` {
		t.Errorf("đổi tên %s", got)
	}
	if got := js(t, r.tim); got != `[["dung.decox2","lan.decox2","a.b.decox2"]]` {
		t.Errorf("kiểm trùng theo %s", got)
	}
	if got := js(t, r.patches); got != `[{"ma":"decox2"}]` {
		t.Errorf("patch = %s", got)
	}
	if got, want := js(t, au.calls), `[{"action":"update_company","detail":"Cập nhật công ty C1 (đổi mã decox -> decox2, đổi tên 3 tài khoản)","uid":"u1"}]`; got != want {
		t.Errorf("audit\n Go:  %s\n cần: %s", got, want)
	}
	if got := strings.Join(out.Keys(), ","); got != strings.Join(ctOut(omap.Of("id", "C1")).Keys(), ",") {
		t.Errorf("kết quả không được thêm khoá: %s", got)
	}

	// không đổi mã (chỉ sửa trường khác): không đọc tài khoản
	r2 := &tenRepo{maRepo: maRepo{ma: "decox"}, users: []*omap.Map{u("U1", "dung.decox")}}
	s2 := &Service{repo: r2, now: time.Now, auditor: &auditStub{}}
	if _, err := s2.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "decox", "sdt", "1")); err != nil {
		t.Fatal(err)
	}
	if r2.docUsers != 0 || len(r2.doi) != 0 {
		t.Error("mã giữ nguyên thì không đụng tài khoản")
	}

	// công ty chưa có mã (dữ liệu cũ): đặt mã mới không đổi tên ai
	r3 := &tenRepo{maRepo: maRepo{ma: ""}, users: []*omap.Map{u("U1", "dung.")}}
	au3 := &auditStub{}
	s3 := &Service{repo: r3, now: time.Now, auditor: au3}
	if _, err := s3.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "moi")); err != nil {
		t.Fatal(err)
	}
	if r3.docUsers != 0 || len(r3.doi) != 0 {
		t.Error("mã cũ rỗng thì không đổi tên")
	}
	if got := js(t, au3.calls); !strings.Contains(got, `(đổi mã  -> moi)`) {
		t.Errorf("audit %s", got)
	}
}

func TestDoiMaTrungTen(t *testing.T) {
	ctx := context.Background()
	r := &tenRepo{maRepo: maRepo{ma: "decox"},
		users: []*omap.Map{u("U1", "lan.decox"), u("U2", "dung.decox")},
		trung: []*omap.Map{u("X1", "lan.decox2"), u("X2", "dung.decox2")}}
	au := &auditStub{}
	s := &Service{repo: r, now: time.Now, auditor: au}
	_, err := s.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "decox2"))
	want := `Không đổi được mã công ty: tên đăng nhập "dung.decox2", "lan.decox2" đã có người dùng — đổi tên các tài khoản đó trước.`
	if err == nil || err.Error() != want {
		t.Fatalf("muốn %q, được %v", want, err)
	}
	if st, _ := apperr.Status(err); st != 409 {
		t.Errorf("mã HTTP %d, muốn 409", st)
	}
	if len(r.doi) != 0 || len(au.calls) != 0 {
		t.Errorf("trùng tên thì không đổi tên ai, không ghi nhật ký: doi=%v audit=%s", r.doi, js(t, au.calls))
	}

	// tài khoản trùng tên vừa tạo song song: ràng buộc duy nhất của database chặn -> cùng câu 409
	r2 := &tenRepo{maRepo: maRepo{ma: "decox"}, users: []*omap.Map{u("U1", "dung.decox")},
		doiErr: &database.Error{Msg: "DB PATCH users -> 409", Code: "23505", Status: 409}}
	s2 := &Service{repo: r2, now: time.Now, auditor: &auditStub{}}
	_, err = s2.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "decox2"))
	want2 := `Không đổi được mã công ty: tên đăng nhập "dung.decox2" đã có người dùng — đổi tên các tài khoản đó trước.`
	if err == nil || err.Error() != want2 {
		t.Fatalf("muốn %q, được %v", want2, err)
	}
	if st, _ := apperr.Status(err); st != 409 {
		t.Errorf("mã HTTP %d, muốn 409", st)
	}
	// lỗi khác của database đi ra nguyên văn
	loi := errors.New("mất kết nối")
	r3 := &tenRepo{maRepo: maRepo{ma: "decox"}, users: []*omap.Map{u("U1", "dung.decox")}, doiErr: loi}
	s3 := &Service{repo: r3, now: time.Now, auditor: &auditStub{}}
	if _, err := s3.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "decox2")); !errors.Is(err, loi) {
		t.Errorf("muốn lỗi gốc, được %v", err)
	}
}

func TestTenCoDuoi(t *testing.T) {
	for _, c := range [][3]string{
		{"dung", "decox", "dung.decox"},
		{"dung.decox", "decox", "dung.decox"},
		{"dung.xdecox", "decox", "dung.xdecox.decox"},
		{"dung", "", "dung"},
	} {
		if got := tenCoDuoi(c[0], c[1]); got != c[2] {
			t.Errorf("tenCoDuoi(%q, %q) = %q, muốn %q", c[0], c[1], got, c[2])
		}
	}
}
