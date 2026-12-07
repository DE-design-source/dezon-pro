package purchasing

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// RA7: phiếu thanh toán TT-X (NCC X, tổng 432 = % x tổng NCC X của bóc tách, gồm dòng B-1 của b) chỉ bị ẩn nhờ "dự án có dòng bóc
// tách bị ẩn". Người xem có quyền xoá dự án xoá dự án: dòng bóc tách mất nhưng đơn mua hàng / phiếu đề xuất còn (không FK tới
// projects). Dự án không còn -> nguồn mơ hồ -> phiếu TT vẫn ẩn (cả getDeXuat lẫn getDeXuatList).
func TestRA7XoaDuAnLoTT(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	cat := fakeCatalog{omap.Of("recordId", "1", "ma", "B-1", "ten", "Bồn cầu", "nguoiTao", "b")}
	for _, c := range []struct {
		ten   string
		lines []any
		mat   bool
	}{
		{"trước khi xoá dự án", []any{btLine("B-1", "Bồn cầu", "Cái", "NCC X", omap.Of("spId", "1"))}, false},
		{"sau khi xoá dự án", []any{}, true},
	} {
		repo := ttRepo{fakeRepo: &fakeRepo{duAnMat: c.mat}, dxs: []*omap.Map{dxTT("TT-X", "NCC X")},
			dxRows: map[string][]*omap.Map{tblDxTT + "/TT-X": {dotTT("1", 100, 432)}}}
		s, reg := btSvc(repo, fakeLines{"DA1": c.lines})
		s.catalog = cat
		r, err := reg.Call(ctx, "getDeXuat", a, "TT-X")
		if err != nil {
			t.Fatal(err)
		}
		if tt := r.(*omap.Map); !tt.Has("an") || tt.Val("total") != 0.0 {
			t.Errorf("%s: LỘ tổng phiếu TT (gồm giá dòng của b): total=%v", c.ten, tt.Val("total"))
		}
		l, err := reg.Call(ctx, "getDeXuatList", a, "DA1")
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range l.([]any) {
			if m := x.(*omap.Map); !m.Has("an") || m.Val("total") != 0.0 {
				t.Errorf("%s: getDeXuatList LỘ %v total=%v", c.ten, m.Val("ma"), m.Val("total"))
			}
		}
	}

	// RA8: dự án còn nhưng chưa có dòng bóc tách nào: cũng ẩn (đóng). Không phân biệt được với dự án đã xoá rồi tạo lại cùng mã
	// (TestRA8TaoLaiDuAnLoTT), nên không hỏi dự án còn không.
	repo := ttRepo{fakeRepo: &fakeRepo{}, dxs: []*omap.Map{dxTT("TT-X", "NCC X")},
		dxRows: map[string][]*omap.Map{tblDxTT + "/TT-X": {dotTT("1", 100, 432)}}}
	_, reg := btSvc(repo, fakeLines{})
	r, err := reg.Call(ctx, "getDeXuat", a, "TT-X")
	if err != nil {
		t.Fatal(err)
	}
	if tt := r.(*omap.Map); !tt.Has("an") || tt.Val("total") != 0.0 {
		t.Errorf("dự án còn, chưa có dòng: phải ẩn: an=%v total=%v", tt.Has("an"), tt.Val("total"))
	}
	// dự án có dòng bóc tách không bị ẩn: giữ như cũ (không ẩn)
	_, reg = btSvc(repo, fakeLines{"DA1": {btLine("A-1", "Đèn", "Cái", "NCC X", nil)}})
	if r, err = reg.Call(ctx, "getDeXuat", a, "TT-X"); err != nil {
		t.Fatal(err)
	}
	if tt := r.(*omap.Map); tt.Has("an") || tt.Val("total") != 432.0 {
		t.Errorf("dự án có dòng, không dòng bị ẩn: không được ẩn: an=%v total=%v", tt.Has("an"), tt.Val("total"))
	}
}

// RA7: dòng đơn tự nhập (không nguồn trong danh mục / công tác) của dự án đã xoá -> mơ hồ, ẩn; dòng có mã trong danh mục vẫn xét
// theo người tạo sản phẩm như cũ.
func TestRA7XoaDuAnDongDon(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	fr := &fakeRepo{duAnMat: true,
		order:  omap.Of("ma_don", "MH-1", "ma_du_an", "DA1", "nha_cung_cap", "NCC X", "tong_cong", 432.0),
		orders: []*omap.Map{omap.Of("ma_don", "MH-1", "ma_du_an", "DA1", "nha_cung_cap", "NCC X", "so_sp", 2.0, "tong_cong", 432.0)}}
	repo := ttRepo{fakeRepo: fr, dons: fr.orders,
		donRows: map[string][]*omap.Map{"MH-1": {dongCt("Tự nhập", "bộ"), dongHang("A-1", "Đèn")}}}
	_, reg := btSvc(repo, fakeLines{})
	r, err := reg.Call(ctx, "getPurchaseOrders", a, "DA1")
	if err != nil {
		t.Fatal(err)
	}
	its := r.([]any)[0].(*omap.Map).Val("items").([]any)
	if !its[0].(*omap.Map).Has("_an") {
		t.Errorf("dòng tự nhập của dự án đã xoá phải ẩn: %s", jsonOf(t, its[0]))
	}
	if its[1].(*omap.Map).Has("_an") {
		t.Errorf("dòng A-1 (người tạo không bị ẩn) phải giữ giá: %s", jsonOf(t, its[1]))
	}
}

// RA7: dòng bóc tách lấy từ công tác (extra.ctId) mà công tác đã bị xoá: không tra được người tạo -> mơ hồ, ẩn. Dòng đơn không mã
// cùng tên với dòng đó và phiếu thanh toán cùng dự án phải ẩn; công tác còn (người tạo không bị ẩn) thì giữ như cũ.
func TestRA7CongTacXoaDongDon(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	for _, c := range []struct {
		ten  string
		ctID string
		an   bool
	}{
		{"công tác đã xoá", "ct-xoa", true},
		{"công tác còn, không luật", "ct-a", false},
	} {
		fr := &fakeRepo{
			order:  omap.Of("ma_don", "MH-1", "ma_du_an", "DA1", "nha_cung_cap", "NCC X", "tong_cong", 432.0),
			orders: []*omap.Map{omap.Of("ma_don", "MH-1", "ma_du_an", "DA1", "nha_cung_cap", "NCC X", "so_sp", 1.0, "tong_cong", 432.0)}}
		repo := ttRepo{fakeRepo: fr, dons: fr.orders, donRows: map[string][]*omap.Map{"MH-1": {dongCt("Xây tường", "m3")}},
			dxs: []*omap.Map{dxTT("TT-X", "NCC X")}, dxRows: map[string][]*omap.Map{tblDxTT + "/TT-X": {dotTT("1", 100, 432)}}}
		s, reg := btSvc(repo, fakeLines{"DA1": {btLine("", "Xây tường", "m3", "NCC X", omap.Of("ctId", c.ctID))}})
		r, err := reg.Call(ctx, "getPurchaseOrders", a, "DA1")
		if err != nil {
			t.Fatal(err)
		}
		it := r.([]any)[0].(*omap.Map).Val("items").([]any)[0].(*omap.Map)
		r2, err := reg.Call(ctx, "getDeXuat", a, "TT-X")
		if err != nil {
			t.Fatal(err)
		}
		tt := r2.(*omap.Map)
		if it.Has("_an") != c.an || tt.Has("an") != c.an {
			t.Errorf("%s: dòng đơn _an=%v donGia=%v, phiếu TT an=%v total=%v, muốn ẩn=%v", c.ten, it.Has("_an"), it.Val("donGia"),
				tt.Has("an"), tt.Val("total"), c.an)
		}
		err = s.chanChu(ctx, a, "DA1", []any{omap.Of("ma", "", "ten", "Xây tường", "dvt", "m3", "extra", omap.Of("ctId", c.ctID))})
		if (err != nil) != c.an {
			t.Errorf("%s: gửi đơn có dòng công tác: err=%v, muốn từ chối=%v", c.ten, err, c.an)
		}
	}
}
