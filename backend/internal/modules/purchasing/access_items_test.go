package purchasing

import (
	"context"
	"errors"
	"testing"

	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
)

// itemAccess: mọi thao tác ở tab đều được, chỉ ẩn nhóm số nhạy cảm cho trước.
type itemAccess struct{ hidden string }

func (itemAccess) Can(context.Context, *actor.Actor, string, string, string) (bool, error) {
	return true, nil
}
func (itemAccess) LegacyAny(context.Context, *actor.Actor, string) (bool, error) { return false, nil }
func (itemAccess) ItemDenied(context.Context, *actor.Actor, string, string, string, string) bool {
	return false
}
func (f itemAccess) SecureHidden(_ context.Context, _ *actor.Actor, module, secure string) bool {
	return module == "qs" && secure == f.hidden
}

// listRepo: fakeRepo trả cả danh sách đề xuất.
type listRepo struct{ *fakeRepo }

func (r listRepo) ProposalsOfProject(context.Context, any) ([]*omap.Map, error) {
	return r.proposals, nil
}
func (r listRepo) ListProposals(context.Context, any) ([]*omap.Map, error) { return r.proposals, nil }

// Nhóm "von" bị ẩn: mọi cổng đọc trả giá = 0 đúng thứ tự khoá (thêm an ở cuối), cổng ghi báo 403 và không ghi gì.
func TestAnGia(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "admin", CT: "ct"}
	repo := &fakeRepo{
		order: omap.Of("ma_don", "MH-1", "tong_truoc_vat", 100.0, "vat_pct", 8.0, "vat", 8.0, "tong_cong", 108.0),
		orders: []*omap.Map{omap.Of("ma_don", "MH-1", "so_sp", 2.0, "tong_truoc_vat", 100.0, "vat", 8.0,
			"tong_cong", 108.0)},
		proposals: []*omap.Map{omap.Of("ma_de_xuat", "CK-1", "tong_goc", 100.0, "tong_de_xuat", 90.0, "tien_giam", 10.0, "vat", 9.0,
			"tong_cong", 99.0)},
		proposal: omap.Of("ma_de_xuat", "CK-1", "tong_goc", 100.0, "tong_de_xuat", 90.0, "tien_giam", 10.0, "tong_cong", 99.0),
	}
	s, _, _, _ := unitSvc(repo, "")
	s.repo = listRepo{repo}
	reg := rpc.NewRegistry()
	s.RegisterRPC(reg)

	reads := map[string]string{"getPurchaseOrders": "DA1", "getDeXuatList": "DA1", "listPurchaseRequests": "", "getPurchaseOrder": "MH-1",
		"listDeXuat": "", "getDeXuat": "CK-1"}
	full := map[string]string{}
	for fn, arg := range reads {
		r, err := reg.Call(ctx, fn, a, arg)
		if err != nil {
			t.Fatal(fn, err)
		}
		full[fn] = js(r)
	}
	s.access = itemAccess{hidden: "giaNCC"} // nhóm khác bị ẩn: giữ nguyên từng byte
	for fn, arg := range reads {
		if r, err := reg.Call(ctx, fn, a, arg); err != nil || js(r) != full[fn] {
			t.Errorf("%s không bị ẩn von: %s %v", fn, js(r), err)
		}
	}

	s.access = itemAccess{hidden: "von"}
	for fn, arg := range reads {
		r, err := reg.Call(ctx, fn, a, arg)
		if err != nil {
			t.Fatal(fn, err)
		}
		list, ok := r.([]any)
		if !ok {
			list = []any{r}
		}
		if len(list) == 0 {
			t.Errorf("%s rỗng", fn)
		}
		for _, x := range list {
			m := x.(*omap.Map)
			for _, k := range giaHead {
				if m.Has(k) && m.Val(k) != 0.0 {
					t.Errorf("%s còn %s = %v", fn, k, m.Val(k))
				}
			}
			if lastKeys(m, 1) != "an" || js(m.Val("an")) != `["von"]` {
				t.Errorf("%s thiếu khoá an ở cuối: %s", fn, js(m))
			}
		}
	}
	// dòng hàng
	dh := omap.Of("total", 108.0, "items", []any{omap.Of("ma", "A", "sl", 2.0, "donGiaGoc", 60.0, "pct", 10.0, "donGia", 50.0, "thanhTien", 100.0)})
	if r, _ := s.giaFor(ctx, a, dh, nil); js(r) != `{"total":0,"items":[{"ma":"A","sl":2,"donGiaGoc":0,"pct":0,"donGia":0,"thanhTien":0}],"an":["von"]}` {
		t.Errorf("dòng hàng: %s", js(r))
	}

	repo.calls, repo.ins = nil, nil
	for _, fn := range []string{"sendPurchaseRequest", "sendDeXuat"} {
		for _, loai := range []string{"ck", "tt"} {
			_, err := reg.Call(ctx, fn, a, omap.Of("loai", loai, "orders", []any{omap.Of("supplier", "A", "total", 1.0)}))
			if err == nil || err.Error() != errAnGia {
				t.Errorf("%s: %v", fn, err)
			} else if st, _ := apperr.Status(err); st != 403 {
				t.Errorf("%s: mã %d", fn, st)
			}
		}
	}
	if len(repo.ins) != 0 {
		t.Errorf("bị chặn mà vẫn ghi: %s", js(repo.ins))
	}
}

// errAccess: đọc quyền số nhạy cảm bị lỗi (contracts.SecureReader), như lúc database chớp.
type errAccess struct{ itemAccess }

func (errAccess) SecureHidden(context.Context, *actor.Actor, string, string) bool { return true }
func (errAccess) SecureHiddenErr(context.Context, *actor.Actor, string, string) (bool, error) {
	return false, errDocQuyen
}

var errDocQuyen = errors.New("mất kết nối")

// Lỗi đọc quyền: đọc báo lỗi thay vì gửi giá 0; tạo đơn vẫn bị chặn.
func TestAnGiaLoiDocQuyen(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "admin", CT: "ct"}
	repo := &fakeRepo{order: omap.Of("ma_don", "MH-1", "tong_cong", 108.0)}
	s, _, _, _ := unitSvc(repo, "")
	s.access = errAccess{}
	reg := rpc.NewRegistry()
	s.RegisterRPC(reg)
	for _, fn := range []string{"listPurchaseRequests", "getPurchaseOrder"} {
		if r, err := reg.Call(ctx, fn, a, "MH-1"); !errors.Is(err, errDocQuyen) {
			t.Errorf("%s: %v %s", fn, err, js(r))
		}
	}
	if _, err := reg.Call(ctx, "sendPurchaseRequest", a, omap.Of("orders", []any{})); err == nil || err.Error() != errAnGia {
		t.Errorf("tạo đơn: %v", err)
	}
	if len(repo.ins) != 0 {
		t.Errorf("bị chặn mà vẫn ghi: %s", js(repo.ins))
	}
}
