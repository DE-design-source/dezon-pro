package users

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// ownerGranter: fakeGranter có thêm contracts.OwnerRulesInheritor (chép luật theo người tạo), ghi lệnh gọi vào cùng calls.
type ownerGranter struct {
	*fakeGranter
	inheritErr error
}

func (g ownerGranter) InheritOwnerRules(_ context.Context, creator *actor.Actor, newUID string) error {
	g.calls = append(g.calls, "owner:"+jsval.ToString(creator.UID)+" "+newUID)
	return g.inheritErr
}

// Subadmin tạo tài khoản: tài khoản mới nhận luật theo người tạo của subadmin (sau phạm vi khách, trước khi ghim người cấp);
// admin công ty tạo: không chép; chép lỗi -> huỷ tài khoản vừa tạo (xoá lỗi thì khoá), không ghim.
func TestSubAdminCreateInheritsOwnerRules(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "m1", Role: "subadmin", CongTyID: "c1"})
	m1 := &actor.Actor{UID: "m1", U: "sub1", R: "subadmin", CT: "c1"}
	a1 := &actor.Actor{UID: "a1", U: "ad1", R: "admin", CT: "c1"}
	data := func() *omap.Map {
		return omap.Of("username", "nv9", "password", "1234", "perms", []any{"boc", "sp_edit"})
	}

	r := newSubRepo()
	g := ownerGranter{fakeGranter: &fakeGranter{legacyOK: true}}
	s := &Service{repo: r, access: g, companies: noCompanies{}}
	out, err := s.AdminCreateUserGated(ctx, m1, data())
	calls := strings.Join(g.calls, ";")
	if err != nil || out == nil || len(r.deletes) != 0 || !strings.Contains(calls, "owner:m1 new;pin:m1 new") {
		t.Errorf("subadmin tạo: %v %v %v", err, calls, r.deletes)
	}

	g = ownerGranter{fakeGranter: &fakeGranter{legacyOK: true}}
	s = &Service{repo: newSubRepo(), access: g, companies: noCompanies{}}
	if _, err := s.AdminCreateUserGated(ctx, a1, omap.Of("username", "nv9", "password", "1234")); err != nil ||
		strings.Contains(strings.Join(g.calls, ";"), "owner:") {
		t.Errorf("admin tạo: %v %v", err, g.calls)
	}

	// chép lỗi -> xoá tài khoản vừa tạo, không ghim
	r = newSubRepo()
	g = ownerGranter{fakeGranter: &fakeGranter{legacyOK: true}, inheritErr: errors.New("db hỏng")}
	s = &Service{repo: okDeleteRepo{r}, access: g, companies: noCompanies{}}
	if _, err := s.AdminCreateUserGated(ctx, m1, data()); err == nil ||
		err.Error() != "Không đặt được quyền theo người tạo cho tài khoản mới nên đã huỷ tạo tài khoản: db hỏng" ||
		strings.Join(r.deletes, ";") != "new" || strings.Contains(strings.Join(g.calls, ";"), "pin:") {
		t.Errorf("chép lỗi: %v %v %v", err, r.deletes, g.calls)
	}
	// xoá cũng lỗi -> khoá tài khoản
	r = newSubRepo()
	g = ownerGranter{fakeGranter: &fakeGranter{legacyOK: true}, inheritErr: errors.New("db hỏng")}
	s = &Service{repo: r, access: g, companies: noCompanies{}}
	if _, err := s.AdminCreateUserGated(ctx, m1, data()); err == nil || !strings.Contains(err.Error(), "quyền theo người tạo") ||
		!strings.Contains(err.Error(), "đã khoá tài khoản") || strings.Join(r.patches, ";") != `new {"active":false}` ||
		strings.Contains(strings.Join(g.calls, ";"), "pin:") {
		t.Errorf("chép lỗi, xoá lỗi: %v %v %v", err, r.patches, g.calls)
	}

	// Access không cài OwnerRulesInheritor: không chép, vẫn tạo được
	fg := &fakeGranter{legacyOK: true}
	s = &Service{repo: newSubRepo(), access: fg, companies: noCompanies{}}
	if _, err := s.AdminCreateUserGated(ctx, m1, data()); err != nil {
		t.Errorf("không có bộ chép: %v", err)
	}
}

// ownerCounter: fakeGranter có thêm contracts.OwnerRuleCounter (số người xem có luật với chủ), ghi lệnh gọi vào cùng calls.
type ownerCounter struct {
	*fakeGranter
	n   map[string]int
	err error
}

func (g ownerCounter) OwnerRuleCount(_ context.Context, ownerUID string) (int, error) {
	g.calls = append(g.calls, "ownercount:"+ownerUID)
	return g.n[ownerUID], g.err
}

// Xoá tài khoản đang là chủ trong quyền theo người tạo của người khác (khoá ngoại 0078 xoá luật theo chủ -> người xem thấy lại
// giá): 409, không xoá, không cắt sẵn quyền; không là chủ của ai -> xoá được; lỗi đọc luật -> không xoá.
func TestDeleteUserOwnerInUse(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "a1", Role: "admin", CongTyID: "c1"})
	a1 := &actor.Actor{UID: "a1", U: "ad1", R: "admin", CT: "c1"}
	mk := func(n map[string]int, err error) (*Service, *subRepo, ownerCounter) {
		r := newSubRepo()
		g := ownerCounter{fakeGranter: &fakeGranter{legacyOK: true, freezeOK: true}, n: n, err: err}
		return &Service{repo: okDeleteRepo{r}, access: g, companies: noCompanies{}}, r, g
	}
	want := "Tài khoản này đang được dùng trong Quyền theo người tạo của 2 tài khoản. Gỡ các luật đó hoặc khoá tài khoản thay vì xoá."

	// đường REST / rpc (Gated): 409 trước khi cắt sẵn quyền (subadmin m1 là chủ)
	s, r, g := mk(map[string]int{"m1": 2}, nil)
	_, err := s.AdminDeleteUserGated(ctx, a1, "m1")
	if st, _ := apperr.Status(err); st != 409 || errStr(err) != want || len(r.deletes) != 0 ||
		strings.Contains(strings.Join(g.calls, ";"), "freeze:") {
		t.Errorf("Gated chủ đang dùng: %d %v %v %v", st, err, r.deletes, g.calls)
	}
	// hàm lõi cũng chặn
	s, r, _ = mk(map[string]int{"n4": 2}, nil)
	_, err = s.AdminDeleteUser(ctx, a1, "n4")
	if st, _ := apperr.Status(err); st != 409 || errStr(err) != want || len(r.deletes) != 0 {
		t.Errorf("lõi chủ đang dùng: %d %v %v", st, err, r.deletes)
	}
	// không là chủ của ai: xoá được
	s, r, _ = mk(map[string]int{"m1": 2}, nil)
	if _, err := s.AdminDeleteUserGated(ctx, a1, "n4"); err != nil || strings.Join(r.deletes, ";") != "n4" {
		t.Errorf("không là chủ: %v %v", err, r.deletes)
	}
	// lỗi đọc luật: không xoá
	s, r, _ = mk(nil, errors.New("db hỏng"))
	if _, err := s.AdminDeleteUserGated(ctx, a1, "n4"); errStr(err) != "db hỏng" || len(r.deletes) != 0 {
		t.Errorf("lỗi đọc luật: %v %v", err, r.deletes)
	}
	// Access không cài OwnerRuleCounter: giữ hành vi cũ
	r = newSubRepo()
	s = &Service{repo: okDeleteRepo{r}, access: &fakeGranter{legacyOK: true, freezeOK: true}, companies: noCompanies{}}
	if _, err := s.AdminDeleteUserGated(ctx, a1, "n4"); err != nil || strings.Join(r.deletes, ";") != "n4" {
		t.Errorf("không có bộ đếm: %v %v", err, r.deletes)
	}
}

// creatorChecker: fakeGranter có thêm contracts.CreatorNameChecker (username còn là người tạo sản phẩm).
type creatorChecker struct {
	*fakeGranter
	used map[string]bool
	err  error
}

func (g creatorChecker) CreatorNameInUse(_ context.Context, username string) (bool, error) {
	return g.used[username], g.err
}

// N47: tài khoản mới không được dùng lại username của tài khoản đã xoá còn là người tạo sản phẩm (người tạo luôn thấy giá
// sản phẩm của mình): 409, không tạo; lỗi đọc -> không tạo; Access không cài -> tạo như cũ.
func TestCreateUserCreatorNameInUse(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "a1", Role: "admin", CongTyID: "c1"})
	a1 := &actor.Actor{UID: "a1", U: "ad1", R: "admin", CT: "c1"}
	mk := func(used map[string]bool, err error) (*Service, *subRepo) {
		r := newSubRepo()
		return &Service{repo: r, access: creatorChecker{fakeGranter: &fakeGranter{legacyOK: true}, used: used, err: err},
			companies: noCompanies{}}, r
	}
	s, r := mk(map[string]bool{"nam": true}, nil)
	_, err := s.AdminCreateUserGated(ctx, a1, omap.Of("username", " NAM ", "password", "1234"))
	if st, _ := apperr.Status(err); st != 409 || errStr(err) != `Tên đăng nhập "nam`+msgCreatorName || len(r.inserts) != 0 {
		t.Errorf("username còn là người tạo: %d %v %v", st, err, r.inserts)
	}
	if _, err := s.AdminCreateUser(ctx, a1, omap.Of("username", "nam", "password", "1234")); err == nil || len(r.inserts) != 0 {
		t.Errorf("hàm lõi cũng chặn: %v %v", err, r.inserts)
	}
	if _, err := s.AdminCreateUserGated(ctx, a1, omap.Of("username", "lan", "password", "1234")); err != nil || len(r.inserts) != 1 {
		t.Errorf("username chưa dùng: %v %v", err, r.inserts)
	}
	s, r = mk(nil, errors.New("db hỏng"))
	if _, err := s.AdminCreateUserGated(ctx, a1, omap.Of("username", "lan", "password", "1234")); errStr(err) != "db hỏng" || len(r.inserts) != 0 {
		t.Errorf("lỗi đọc: %v %v", err, r.inserts)
	}
}
