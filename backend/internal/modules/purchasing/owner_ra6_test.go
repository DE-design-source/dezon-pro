package purchasing

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// RA6: dòng đơn B-1 "Bồn cầu phòng tắm" (tên dòng khác tên sản phẩm "Bồn cầu" của b). Người xem (bỏ xem %CK của b) tạo sản phẩm
// mồi cùng mã B-1, tên = tên dòng đơn (khác thương hiệu -> materials cho tạo, chủ = an). Trước đây spAn lọc theo tên chỉ còn sản
// phẩm mồi -> dòng đơn hết ẩn, lộ giá của b. Nay lấy hợp mọi người tạo của mã -> vẫn ẩn.
func TestRA6MoiTenDon(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	row := dongHang("B-1", "Bồn cầu phòng tắm")
	for _, c := range []struct {
		ten string
		cat fakeCatalog
	}{
		{"không mồi", fakeCatalog{omap.Of("recordId", "1", "ma", "B-1", "ten", "Bồn cầu", "nguoiTao", "b")}},
		{"có mồi", fakeCatalog{omap.Of("recordId", "1", "ma", "B-1", "ten", "Bồn cầu", "nguoiTao", "b"),
			omap.Of("recordId", "9", "ma", "B-1", "ten", "Bồn cầu phòng tắm", "thuongHieu", "ZZ", "nguoiTao", "an")}},
	} {
		_, _, reg := ownerSvc(c.cat, ownerAccess{}, row.Clone())
		r, err := reg.Call(ctx, "getPurchaseOrder", a, "MH-1")
		if err != nil {
			t.Fatal(err)
		}
		m := r.(*omap.Map)
		it := m.Val("items").([]any)[0].(*omap.Map)
		if !it.Has("_an") || it.Val("donGia") != 0.0 || m.Val("total") != 0.0 {
			t.Errorf("%s: LỘ giá của b: donGia=%v thanhTien=%v total=%v", c.ten, it.Val("donGia"), it.Val("thanhTien"), m.Val("total"))
		}
	}
}

// RA6 (có dự án): dòng bóc tách B-1 giữ spId của b, hoặc người xem đã đổi mã dòng bóc tách sang ZZ; có sản phẩm mồi cùng mã B-1 trùng
// tên dòng đơn -> dòng đơn và phiếu thanh toán cùng nhà cung cấp vẫn ẩn.
func TestRA6MoiTenDonDuAn(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	cat := fakeCatalog{omap.Of("recordId", "1", "ma", "B-1", "ten", "Bồn cầu", "nguoiTao", "b"),
		omap.Of("recordId", "9", "ma", "B-1", "ten", "Bồn cầu phòng tắm", "thuongHieu", "ZZ", "nguoiTao", "an")}
	fr := &fakeRepo{
		order:  omap.Of("ma_don", "MH-1", "ma_du_an", "DA1", "nha_cung_cap", "NCC X", "tong_cong", 432.0),
		orders: []*omap.Map{omap.Of("ma_don", "MH-1", "ma_du_an", "DA1", "nha_cung_cap", "NCC X", "so_sp", 1.0, "tong_cong", 432.0)},
	}
	repo := ttRepo{fakeRepo: fr, dons: fr.orders, donRows: map[string][]*omap.Map{"MH-1": {dongHang("B-1", "Bồn cầu phòng tắm")}},
		dxs: []*omap.Map{dxTT("TT-X", "NCC X")}, dxRows: map[string][]*omap.Map{tblDxTT + "/TT-X": {dotTT("1", 100, 432)}}}
	for _, c := range []struct {
		ten  string
		line *omap.Map
	}{
		{"dòng bóc tách giữ mã B-1 (spId b)", btLine("B-1", "Bồn cầu phòng tắm", "Cái", "NCC X", omap.Of("spId", "1"))},
		{"dòng bóc tách giữ mã B-1 (spId mồi)", btLine("B-1", "Bồn cầu phòng tắm", "Cái", "NCC X", omap.Of("spId", "9"))},
		{"dòng bóc tách đã đổi mã ZZ", btLine("ZZ", "Bồn cầu phòng tắm", "Cái", "NCC X", nil)},
	} {
		s, reg := btSvc(repo, fakeLines{"DA1": {c.line}})
		s.catalog = cat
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
		if !it.Has("_an") || !tt.Has("an") {
			t.Errorf("%s: LỘ: dòng đơn donGia=%v, phiếu TT total=%v", c.ten, it.Val("donGia"), tt.Val("total"))
		}
	}
}

// RA6: gửi đơn có dòng mang spId / ctId trỏ tới sản phẩm / công tác của chính người xem (hoặc người không luật) không được mở khoá:
// cùng mã thì hợp mọi người tạo của mã; dòng không tra được nguồn theo mã / tên mà dự án có dòng bóc tách bị ẩn -> từ chối.
func TestRA6MoiIDGui(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	cat := fakeCatalog{omap.Of("recordId", "1", "ma", "B-1", "ten", "Bồn cầu", "nguoiTao", "b"),
		omap.Of("recordId", "9", "ma", "B-1", "ten", "Bồn cầu phòng tắm", "thuongHieu", "ZZ", "nguoiTao", "an"),
		omap.Of("recordId", "7", "ma", "A-1", "ten", "Đèn", "nguoiTao", "a")}
	s, _ := btSvc(&fakeRepo{}, fakeLines{"DA1": {btLine("", "Sơn lót", "m2", "NCC", omap.Of("ctId", "ct-c"))}})
	s.catalog = cat
	for _, c := range []struct {
		ten string
		it  *omap.Map
	}{
		{"spId mồi cùng mã", omap.Of("ma", "B-1", "ten", "Bồn cầu phòng tắm", "dvt", "Cái", "extra", omap.Of("spId", "9"))},
		{"spId khác mã, dòng không mã", omap.Of("ma", "", "ten", "Tên lạ", "dvt", "m2", "extra", omap.Of("spId", "7"))},
		{"ctId công tác thấy được, dòng không mã", omap.Of("ma", "", "ten", "Tên lạ", "dvt", "m2", "extra", omap.Of("ctId", "ct-a"))},
	} {
		if err := s.chanChu(ctx, a, "DA1", []any{c.it}); err == nil {
			t.Errorf("%s: phải từ chối gửi", c.ten)
		}
	}
	// sản phẩm thấy được (mã A-1 chỉ có người tạo a): vẫn gửi được
	if err := s.chanChu(ctx, a, "DA1", []any{omap.Of("ma", "A-1", "ten", "Đèn", "dvt", "Cái", "extra", omap.Of("spId", "7"))}); err != nil {
		t.Errorf("A-1 thấy được: %v", err)
	}
}
