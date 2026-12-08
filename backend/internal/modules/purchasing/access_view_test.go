package purchasing

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
)

// viewAccess: không có quyền xem Mua hàng ở đâu cả (Can luôn false, không phải tài khoản cũ).
type viewAccess struct{ itemAccess }

func (viewAccess) Can(context.Context, *actor.Actor, string, string, string) (bool, error) {
	return false, nil
}

func viewRepo() *fakeRepo {
	return &fakeRepo{
		orders: []*omap.Map{omap.Of("ma_don", "MH-1", "nha_cung_cap", "Đông Á", "so_sp", 2.0, "tong_truoc_vat", 100.0, "vat", 8.0,
			"tong_cong", 108.0, "trang_thai", "Chờ duyệt")},
		proposals: []*omap.Map{omap.Of("ma_de_xuat", "CK-1", "loai", "ck", "tong_goc", 100.0, "tong_de_xuat", 90.0, "tien_giam", 10.0,
			"vat", 9.0, "tong_cong", 99.0)},
	}
}

// PurchaseOrdersFor / ProposalsFor: có quyền -> đủ số; nhóm "von" bị ẩn -> số tiền 0 + an; không có quyền xem -> 403, không đọc;
// lỗi đọc quyền -> trả lỗi.
func TestPurchaseViewFor(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	read := func(s *Service) (string, string, error, error) {
		o, err1 := s.PurchaseOrdersFor(ctx, a, "DA1")
		p, err2 := s.ProposalsFor(ctx, a, "DA1")
		return js(o), js(p), err1, err2
	}

	s, _, _, _ := unitSvc(viewRepo(), "")
	s.repo = listRepo{viewRepo()}
	s.access = itemAccess{}
	o, p, e1, e2 := read(s)
	if e1 != nil || e2 != nil {
		t.Fatal(e1, e2)
	}
	if !strings.Contains(o, `"tongTruocVat":100`) || !strings.Contains(o, `"tongCong":108`) || strings.Contains(o, `"an"`) {
		t.Errorf("đơn đủ quyền: %s", o)
	}
	if !strings.Contains(p, `"tongDeXuat":90`) || !strings.Contains(p, `"total":99`) || strings.Contains(p, `"an"`) {
		t.Errorf("đề xuất đủ quyền: %s", p)
	}

	s.access = itemAccess{hidden: "von"}
	o, p, e1, e2 = read(s)
	if e1 != nil || e2 != nil {
		t.Fatal(e1, e2)
	}
	if strings.Contains(o, `100`) || strings.Contains(o, `108`) || !strings.Contains(o, `"an":["von"]`) {
		t.Errorf("đơn khi ẩn von: %s", o)
	}
	if strings.Contains(p, `90`) || strings.Contains(p, `99`) || !strings.Contains(p, `"an":["von"]`) {
		t.Errorf("đề xuất khi ẩn von: %s", p)
	}

	s.access = viewAccess{}
	if _, _, e1, e2 = read(s); st1(e1) != 403 || st1(e2) != 403 || e1.Error() != "Tài khoản không có quyền xem ở Mua hàng" {
		t.Errorf("không có quyền xem: %v / %v", e1, e2)
	}

	s.access = errAccess{}
	if _, _, e1, e2 = read(s); !errors.Is(e1, errDocQuyen) || !errors.Is(e2, errDocQuyen) {
		t.Errorf("lỗi đọc quyền: %v / %v", e1, e2)
	}
}

func st1(err error) int {
	st, _ := apperr.Status(err)
	return st
}
