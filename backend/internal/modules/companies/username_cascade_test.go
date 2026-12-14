package companies

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Chỉ bản Go: đổi mã công ty thì đổi theo tên đăng nhập ở dữ liệu các module (contracts.UsernameCascader).

// cascadeStub ghi lại các lần đổi tên / bỏ đệm phiên / hỏi tên trống; err != nil -> CascadeUsername trả lỗi;
// ban[tên] != nil -> UsernameFree trả lỗi đó.
type cascadeStub struct {
	doi  []string
	quen []string
	hoi  []string
	err  error
	ban  map[string]error
}

func (c *cascadeStub) UsernameFree(_ context.Context, username string) error {
	c.hoi = append(c.hoi, username)
	return c.ban[username]
}

func (c *cascadeStub) CascadeUsername(_ context.Context, companyID any, oldName, newName string) error {
	c.doi = append(c.doi, jsval.ToString(companyID)+":"+oldName+"->"+newName)
	return c.err
}

func (c *cascadeStub) ForgetUserSession(uid any) { c.quen = append(c.quen, jsval.ToString(uid)) }

func TestDoiMaCascadeTenDangNhap(t *testing.T) {
	ctx := context.Background()
	r := &tenRepo{maRepo: maRepo{ma: "decox"}, users: []*omap.Map{
		u("U1", "dung.decox"), u("U2", "admin"), u("U3", "lan.decox"),
	}}
	cs := &cascadeStub{}
	s := &Service{repo: r, now: time.Now, auditor: &auditStub{}}
	s.SetUsernameCascader(cs)
	if _, err := s.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "decox2")); err != nil {
		t.Fatal(err)
	}
	if got := js(t, cs.doi); got != `["C1:dung.decox->dung.decox2","C1:lan.decox->lan.decox2"]` {
		t.Errorf("cascade %s", got)
	}
	if got := js(t, cs.quen); got != `["U1","U3"]` {
		t.Errorf("bỏ đệm phiên %s", got)
	}

	// không đổi mã: không cascade, không bỏ đệm
	r2 := &tenRepo{maRepo: maRepo{ma: "decox"}, users: []*omap.Map{u("U1", "dung.decox")}}
	cs2 := &cascadeStub{}
	s2 := &Service{repo: r2, now: time.Now, auditor: &auditStub{}}
	s2.SetUsernameCascader(cs2)
	if _, err := s2.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "decox", "sdt", "1")); err != nil {
		t.Fatal(err)
	}
	if len(cs2.doi) != 0 || len(cs2.quen) != 0 {
		t.Errorf("mã giữ nguyên thì không cascade: %v %v", cs2.doi, cs2.quen)
	}

	// trùng tên: không cascade
	r3 := &tenRepo{maRepo: maRepo{ma: "decox"}, users: []*omap.Map{u("U1", "dung.decox")},
		trung: []*omap.Map{u("X1", "dung.decox2")}}
	cs3 := &cascadeStub{}
	s3 := &Service{repo: r3, now: time.Now, auditor: &auditStub{}}
	s3.SetUsernameCascader(cs3)
	if _, err := s3.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "decox2")); err == nil {
		t.Fatal("muốn lỗi trùng tên")
	}
	if len(cs3.doi) != 0 || len(cs3.quen) != 0 {
		t.Errorf("trùng tên thì không cascade: %v %v", cs3.doi, cs3.quen)
	}
}

func TestDoiMaCascadeLoi(t *testing.T) {
	ctx := context.Background()
	loi := errors.New("đổi tên ở sản phẩm lỗi")
	r := &tenRepo{maRepo: maRepo{ma: "decox"}, users: []*omap.Map{u("U1", "dung.decox"), u("U3", "lan.decox")}}
	cs := &cascadeStub{err: loi}
	au := &auditStub{}
	s := &Service{repo: r, now: time.Now, auditor: au}
	s.SetUsernameCascader(cs)
	if _, err := s.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "decox2")); !errors.Is(err, loi) {
		t.Fatalf("muốn lỗi cascade, được %v", err)
	}
	if got := js(t, cs.doi); got != `["C1:dung.decox->dung.decox2"]` {
		t.Errorf("dừng ở lỗi đầu tiên: %s", got)
	}
	if len(cs.quen) != 0 || len(au.calls) != 0 {
		t.Errorf("lỗi thì không bỏ đệm phiên, không ghi nhật ký: %v %s", cs.quen, js(t, au.calls))
	}
}

// Tên mới còn nằm trong dữ liệu module (người tạo của tài khoản đã xoá): 409 gộp với tên trùng tài khoản, không đổi tên ai.
func TestDoiMaTrungTenNguoiTao(t *testing.T) {
	ctx := context.Background()
	r := &tenRepo{maRepo: maRepo{ma: "decox"},
		users: []*omap.Map{u("U1", "lan.decox"), u("U2", "dung.decox"), u("U3", "an.decox")},
		trung: []*omap.Map{u("X1", "lan.decox2")}}
	cs := &cascadeStub{ban: map[string]error{"dung.decox2": apperr.E(409, "tên đã dùng")}}
	au := &auditStub{}
	s := &Service{repo: r, now: time.Now, auditor: au}
	s.SetUsernameCascader(cs)
	_, err := s.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "decox2"))
	want := `Không đổi được mã công ty: tên đăng nhập "dung.decox2", "lan.decox2" đã có người dùng — đổi tên các tài khoản đó trước.`
	if err == nil || err.Error() != want {
		t.Fatalf("muốn %q, được %v", want, err)
	}
	if st, _ := apperr.Status(err); st != 409 {
		t.Errorf("mã HTTP %d, muốn 409", st)
	}
	if got := js(t, cs.hoi); got != `["dung.decox2","an.decox2"]` {
		t.Errorf("hỏi tên trống %s (tên đã trùng tài khoản thì không hỏi lại)", got)
	}
	if len(r.doi) != 0 || len(cs.doi) != 0 || len(cs.quen) != 0 || len(au.calls) != 0 {
		t.Errorf("trùng thì không đổi tên, không cascade, không ghi nhật ký: %v %v %v", r.doi, cs.doi, cs.quen)
	}

	// UsernameFree lỗi khác 409 (database): đi ra nguyên văn
	loi := errors.New("mất kết nối")
	r2 := &tenRepo{maRepo: maRepo{ma: "decox"}, users: []*omap.Map{u("U1", "dung.decox")}}
	s2 := &Service{repo: r2, now: time.Now, auditor: &auditStub{}}
	s2.SetUsernameCascader(&cascadeStub{ban: map[string]error{"dung.decox2": loi}})
	if _, err := s2.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "decox2")); !errors.Is(err, loi) {
		t.Errorf("muốn lỗi gốc, được %v", err)
	}
	if len(r2.doi) != 0 {
		t.Errorf("lỗi thì không đổi tên: %v", r2.doi)
	}
}

// Tài khoản super thuộc công ty miễn quy tắc đuôi: đổi mã không đổi tên super.
func TestDoiMaKhongDoiTenSuper(t *testing.T) {
	ctx := context.Background()
	r := &tenRepo{maRepo: maRepo{ma: "decox"}, users: []*omap.Map{
		u("U1", "dung.decox"), omap.Of("id", "S1", "username", "boss.decox", "role", "super"),
		omap.Of("id", "U2", "username", "lan.decox", "role", "admin"),
	}}
	cs := &cascadeStub{}
	au := &auditStub{}
	s := &Service{repo: r, now: time.Now, auditor: au}
	s.SetUsernameCascader(cs)
	if _, err := s.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "decox2")); err != nil {
		t.Fatal(err)
	}
	if got := js(t, r.doi); got != `["U1=dung.decox2","U2=lan.decox2"]` {
		t.Errorf("đổi tên %s", got)
	}
	if got := js(t, r.tim); got != `[["dung.decox2","lan.decox2"]]` {
		t.Errorf("kiểm trùng theo %s", got)
	}
	if got := js(t, cs.hoi); got != `["dung.decox2","lan.decox2"]` {
		t.Errorf("hỏi tên trống %s", got)
	}
	if got := js(t, cs.quen); got != `["U1","U2"]` {
		t.Errorf("bỏ đệm phiên %s", got)
	}
	if got := js(t, au.calls); !strings.Contains(got, "đổi tên 2 tài khoản") {
		t.Errorf("audit %s", got)
	}
}

func TestMaDanhRiengMauNhap(t *testing.T) {
	ctx := context.Background()
	for _, ma := range []string{"mau-nhap", "mau-nhap-hang-loat", "Mau Nhap VS"} {
		r := &tenRepo{}
		s := &Service{repo: r, now: time.Now, auditor: &auditStub{}, creator: &creatorStub{}}
		_, err := s.CreateCongTy(ctx, super, omap.Of("ten", "X", "ma", ma))
		want := `Mã công ty "` + slugMa(ma) + `" trùng tên trang của hệ thống — chọn mã khác.`
		if err == nil || err.Error() != want {
			t.Errorf("%q: muốn %q, được %v", ma, want, err)
			continue
		}
		if st, _ := apperr.Status(err); st != 400 {
			t.Errorf("%q: mã HTTP %d, muốn 400", ma, st)
		}
		if r.inserted != nil {
			t.Errorf("%q: không được chèn công ty", ma)
		}
	}
	// đổi mã sang mau-nhap-*: cũng chặn
	r := &tenRepo{maRepo: maRepo{ma: "decox"}}
	s := &Service{repo: r, now: time.Now, auditor: &auditStub{}}
	if _, err := s.UpdateCongTy(ctx, super, "C1", omap.Of("ma", "mau-nhap-x")); err == nil {
		t.Error("đổi mã sang mau-nhap-x phải bị chặn")
	}
	// chỉ chứa "mau-nhap" ở giữa / thiếu gạch nối: không chặn
	for _, ma := range []string{"mau-nhapx", "x-mau-nhap", "maunhap"} {
		s := &Service{repo: &tenRepo{}, now: time.Now, auditor: &auditStub{}, creator: &creatorStub{}}
		if _, err := s.CreateCongTy(ctx, super, omap.Of("ten", "X", "ma", ma)); err != nil {
			t.Errorf("%s: %v", ma, err)
		}
	}
}
