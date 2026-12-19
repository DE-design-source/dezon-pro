package auth

import (
	"context"
	"errors"
	"testing"

	"qspro-backend/internal/modules/users"
	"qspro-backend/internal/shared/omap"
)

// dkRepo: tài khoản admin của công ty "c1" (đang khoá) + trạng thái đăng ký giả (migration 0092).
type dkRepo struct {
	*fakeRepo
	dk    string
	dkErr error
}

func (r *dkRepo) UsersByUsername(context.Context, string) ([]*omap.Map, error) { return r.rows, nil }
func (r *dkRepo) UpdateUser(context.Context, any, *omap.Map) error             { return nil }
func (r *dkRepo) CongTyTrangThaiDk(context.Context, any) (string, error)       { return r.dk, r.dkErr }

// Công ty tự đăng ký (active = false): chờ duyệt / bị từ chối có câu riêng; công ty khoá thường hoặc đọc trạng thái lỗi
// (database chưa migrate 0092) giữ câu "đang bị tạm khoá" như cũ. Không mở phiên trong mọi trường hợp.
func TestLoginCongTyDangKy(t *testing.T) {
	locked := `Công ty "Cty Mới" đang bị tạm khoá`
	for _, c := range []struct {
		dk    string
		dkErr error
		want  string
	}{
		{"pending", nil, msgDkPending},
		{"rejected", nil, msgDkRejected},
		{"", nil, locked},
		{"approved", nil, locked},
		{"pending", errors.New("column registration_status does not exist"), locked},
	} {
		repo := &dkRepo{dk: c.dk, dkErr: c.dkErr, fakeRepo: &fakeRepo{phien: map[string]string{}, rows: []*omap.Map{
			omap.Of("id", "u1", "username", "chu.cty-moi", "password_hash", "matkhau", "role", "admin", "active", true, "cong_ty_id", "c1")}}}
		s := newPure(testSecret, 1e12)
		s.repo = repo
		s.companies = &fakeCompanies{ct: omap.Of("id", "c1", "ten", "Cty Mới", "ma", "cty-moi", "active", false)}
		s.auditor, s.fmt = &auditRec{}, users.New(users.Deps{})
		out, err := s.Login(context.Background(), "chu.cty-moi", "matkhau")
		if err == nil || err.Error() != c.want || out != nil {
			t.Errorf("trạng thái %q (lỗi đọc %v): muốn %q, được %v / %v", c.dk, c.dkErr, c.want, out, err)
		}
		if len(repo.phien) != 0 {
			t.Errorf("trạng thái %q: không được mở phiên", c.dk)
		}
	}
}
