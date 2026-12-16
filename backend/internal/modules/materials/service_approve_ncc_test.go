package materials

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// nccDuyetRules: luật của tài khoản nhà cung cấp mở NCC "Dulux"; self = cờ tự duyệt.
type nccDuyetRules struct {
	hiderRules
	self bool
}

func (r nccDuyetRules) SupplierAccount() bool     { return true }
func (r nccDuyetRules) SupplierSelfApprove() bool { return r.self }
func (r nccDuyetRules) SupplierOwns(ncc string) bool {
	return strings.TrimSpace(ncc) != "" && strings.EqualFold(strings.TrimSpace(ncc), "Dulux")
}

type nccDuyetAccess struct {
	itemAccess
	rules contracts.OwnerRules
}

func (f nccDuyetAccess) OwnerRules(context.Context, *actor.Actor, string) (contracts.OwnerRules, error) {
	return f.rules, nil
}

// duyetRepo: db_san_pham trong bộ nhớ, lọc theo id= / ma_sp=, ghi nhận Update.
type duyetRepo struct {
	Repository
	rows    []*omap.Map
	updated []string
}

func (r *duyetRepo) Select(_ context.Context, table string, opt ...database.SelectOpt) ([]*omap.Map, error) {
	if table != "db_san_pham" || len(opt) == 0 {
		return nil, nil
	}
	out := []*omap.Map{}
	for _, x := range r.rows {
		f := opt[0].Filter
		if f == database.Eq("id", x.Val("id")) || f == database.Eq("ma_sp", x.Val("ma_sp")) {
			out = append(out, x)
		}
	}
	return out, nil
}
func (r *duyetRepo) Update(_ context.Context, _, filter string, patch *omap.Map, _ ...database.Opt) ([]*omap.Map, error) {
	r.updated = append(r.updated, filter)
	return []*omap.Map{patch}, nil
}
func (r *duyetRepo) Insert(context.Context, string, []*omap.Map, ...database.Opt) ([]*omap.Map, error) {
	return nil, nil
}

// Phiếu IT #114: tài khoản nhà cung cấp (cờ tự duyệt) duyệt được sản phẩm của NCC mình, không duyệt được của NCC khác / chưa ghi NCC;
// tắt cờ -> như cũ (không có quyền duyệt).
func TestSupplierSelfApprove(t *testing.T) {
	mk := func(self bool) (*Service, *duyetRepo) {
		r := &duyetRepo{rows: []*omap.Map{
			omap.Of("id", "1", "ma_sp", "U1", "nha_cung_cap", "Dulux", "da_duyet", false),
			omap.Of("id", "2", "ma_sp", "U1", "nha_cung_cap", "Jotun", "da_duyet", false),
			omap.Of("id", "3", "ma_sp", "J9", "nha_cung_cap", "Jotun", "da_duyet", false),
			omap.Of("id", "4", "ma_sp", "E0", "nha_cung_cap", "", "da_duyet", false),
		}}
		s := New(Deps{Repo: r, Users: userMap{"n2": omap.Of("id", "n2", "role", "staff", "perms", "sp_edit")}, UserFmt: stubDeps{}})
		s.access = nccDuyetAccess{rules: nccDuyetRules{self: self}}
		return s, r
	}
	ctx := context.Background()
	a := &actor.Actor{UID: "n2", U: "ncc1", R: "staff"}
	s, r := mk(true)
	if out, _ := s.SpApprovalRightsOut(ctx, a); js(out) != `{"duyet":true,"giaoDuyet":false,"nccOnly":true}` {
		t.Errorf("quyền = %s", js(out))
	}
	// mã U1 có 2 biến thể: chỉ biến thể của Dulux được duyệt
	out, err := s.SetSpDuyetGated(ctx, a, []any{"U1"}, true)
	if err != nil || jsval.ToNumber(out.Val("ok")) != 1 || len(r.updated) != 1 || r.updated[0] != "id=eq.1" {
		t.Errorf("duyệt U1: %s %v %v", js(out), r.updated, err)
	}
	for _, k := range []string{"J9", "3", "E0"} {
		if _, err := s.SetSpDuyetGated(ctx, a, []any{k}, true); err == nil || err.Error() != msgNccKhongDuyet {
			t.Errorf("duyệt %s của NCC khác: %v", k, err)
		}
	}
	// hàng loạt: phần của mình duyệt, phần khác báo lỗi từng khoá
	r.updated = nil
	out, err = s.SetSpDuyetGated(ctx, a, []any{"1", "J9"}, false)
	if err != nil || len(r.updated) != 0 || jsval.ToNumber(out.Val("daDung")) != 1 || len(jsval.AsArray(out.Val("errors"))) != 1 {
		t.Errorf("hàng loạt: %s %v %v", js(out), r.updated, err)
	}
	s, _ = mk(false)
	if out, _ := s.SpApprovalRightsOut(ctx, a); js(out) != `{"duyet":false,"giaoDuyet":false}` {
		t.Errorf("tắt cờ: quyền = %s", js(out))
	}
	if _, err := s.SetSpDuyetGated(ctx, a, []any{"1"}, true); err == nil || err.Error() != msgKhongDuyet {
		t.Errorf("tắt cờ vẫn duyệt: %v", err)
	}
}
