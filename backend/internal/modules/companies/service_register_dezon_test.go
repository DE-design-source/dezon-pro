package companies

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// shareStub: ghi lại các lần hệ thống đặt chia sẻ dữ liệu Dezon (contracts.DezonShareSetter).
type shareStub struct {
	err    error
	ids    []any
	bodies []any
	cts    []any
}

func (c *shareStub) SetCompanyDezonShare(ctx context.Context, id any, body any) error {
	c.ids, c.bodies, c.cts = append(c.ids, id), append(c.bodies, body), append(c.cts, tenant.TenantID(ctx))
	return c.err
}

// Gói theo hạng mục có dungSpDezon + chiaSe: công ty tự đăng ký bật kho SP Dezon (bỏ danh mục đệm sau khi ghi); chia sẻ của loại
// KHÔNG chép thành dòng riêng (access áp làm trần khi đọc, quản trị nới / thu trần sau này công ty vẫn đổi theo).
func TestRegisterGoiDezon(t *testing.T) {
	bat := true
	chiaSe := omap.Of("projects", "all", "brandDefault", "view")
	repo := newDkRepo()
	s, _, _ := newDkSvc(repo)
	co := true
	s.shareCol = &co
	sh, cat := &shareStub{}, &catalogStub{}
	s.newCompany = &pkgStub{pkg: contracts.NewCompanyPkg{DungSpDezon: &bat, ChiaSe: chiaSe}}
	s.dezonShare, s.catalog = sh, cat
	if _, err := s.Register(context.Background(), regBody("phanLoai", "ncc")); err != nil {
		t.Fatal(err)
	}
	if repo.inserted.Val("dung_sp_dezon") != true {
		t.Errorf("phải bật kho SP Dezon: %s", js(t, repo.inserted))
	}
	if len(sh.ids) != 0 {
		t.Errorf("không được chép chia sẻ của loại thành dòng riêng: id %v, body %v", sh.ids, sh.bodies)
	}
	if cat.n != 1 {
		t.Errorf("bật kho chung phải bỏ danh mục đệm 1 lần, gặp %d", cat.n)
	}
}

// Loại không đặt (hoặc dungSpDezon false): như cũ - không ghi cột, không đặt chia sẻ, không bỏ đệm.
func TestRegisterGoiDezonKhongDat(t *testing.T) {
	tat := false
	for name, pkg := range map[string]contracts.NewCompanyPkg{
		"chưa đặt":  {},
		"tắt kho":   {DungSpDezon: &tat},
		"chỉ quyền": {Quyen: omap.Of()},
	} {
		repo := newDkRepo()
		s, _, _ := newDkSvc(repo)
		sh, cat := &shareStub{}, &catalogStub{}
		s.newCompany, s.ceiling, s.dezonShare, s.catalog = &pkgStub{pkg: pkg}, &ceilStub{}, sh, cat
		if _, err := s.Register(context.Background(), regBody()); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if repo.inserted.Has("dung_sp_dezon") || len(sh.ids) != 0 || cat.n != 0 {
			t.Errorf("%s: dòng %s, chia sẻ %v, bỏ đệm %d", name, js(t, repo.inserted), sh.ids, cat.n)
		}
	}
}

// Kho chia sẻ lỗi cũng không ảnh hưởng (không còn gọi khi đăng ký); chưa có cột dung_sp_dezon -> báo migrate.
func TestRegisterGoiDezonLoi(t *testing.T) {
	bat := true
	repo := newDkRepo()
	s, _, au := newDkSvc(repo)
	co := true
	s.shareCol = &co
	cat := &catalogStub{}
	s.newCompany = &pkgStub{pkg: contracts.NewCompanyPkg{DungSpDezon: &bat, ChiaSe: omap.Of()}}
	s.dezonShare, s.catalog = &shareStub{err: apperr.New("ghi chia sẻ lỗi")}, cat
	if _, err := s.Register(context.Background(), regBody()); err != nil {
		t.Errorf("không gọi chia sẻ nên không lỗi: %v", err)
	}
	if len(au.calls) == 0 || cat.n != 1 {
		t.Errorf("đăng ký thành công phải ghi nhật ký và bỏ đệm 1 lần: nhật ký %d, bỏ đệm %d", len(au.calls), cat.n)
	}

	repo = newDkRepo()
	s, _, _ = newDkSvc(repo)
	khong := false
	s.shareCol = &khong
	s.newCompany = &pkgStub{pkg: contracts.NewCompanyPkg{DungSpDezon: &bat}}
	if _, err := s.Register(context.Background(), regBody()); err == nil || err.Error() != msgNoShareCol {
		t.Errorf("thiếu cột: %v", err)
	}
	if repo.inserted != nil {
		t.Error("thiếu cột thì không tạo công ty")
	}
}
