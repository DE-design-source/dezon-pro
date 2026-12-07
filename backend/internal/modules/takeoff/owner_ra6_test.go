package takeoff

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// RA6 lỗ 3: dòng bị ẩn theo người tạo (M1, chủ có binh) đổi định danh (maSP sang mã khác, extra.spId / recordId sang sản phẩm mồi
// cùng mã của chính người xem, ctId) thì hết bị ẩn - như xoá dòng: kế hoạch / phiếu thanh toán, dòng đơn mua hàng thôi ẩn.
// Phải 403 msgAnDoiNguon, không ghi; dòng vẫn bị ẩn.
func TestRA6DoiDinhDanhDongAn(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	binh := ownerAccess{itemAccess: itemAccess{tabs: "*"}, rules: fakeOwner{"binh": "gia_ban_le:view"}}
	for _, c := range []struct {
		ten string
		f   *omap.Map
	}{
		{"đổi maSP", omap.Of("maSP", "ZZ")},
		{"spId -> mồi cùng mã", omap.Of("extra", omap.Of("spId", "9", "nganh", "DL", "tienDo", "x"))},
		{"recordId -> mồi cùng mã", omap.Of("maSP", "M1", "recordId", 9.0)},
		{"ctId -> công tác", omap.Of("ctId", "c4")},
		{"extra.ctId -> công tác", omap.Of("extra", omap.Of("ctId", "c4", "nganh", "DL"))},
	} {
		s, f := ownerSvc(t, binh, lineRow)
		sv := s.saver.(*catSaver)
		sv.products = append(sv.products, omap.Of("recordId", 9.0, "ma", "M1", "ten", "Mồi", "thuongHieu", "ZZ", "giaBanLe", 5.0, "nguoiTao", "an"))
		if _, err := s.UpdateLineFor(ctx, a, "7", c.f); err == nil || err.Error() != msgAnDoiNguon || nCalls(f, "UpdateLine") != 0 {
			t.Errorf("%s: phải 403 msgAnDoiNguon, không ghi: %v (UpdateLine %d)", c.ten, err, nCalls(f, "UpdateLine"))
		}
		ls, err := s.VisibleLines(ctx, a, []any{lineToObj(jsval.AsMap(jsval.AsArray(f.ret.Val("FindLine"))[0]))})
		if err != nil || !jsval.AsMap(ls[0]).Has("_an") {
			t.Errorf("%s: dòng phải còn bị ẩn: %v", c.ten, err)
		}
	}

	// gửi lại đúng định danh đang lưu: được, dòng vẫn bị ẩn
	s, f := ownerSvc(t, binh, lineRow)
	r, err := s.UpdateLineFor(ctx, a, "7", omap.Of("maSP", "M1", "extra", omap.Of("nganh", "DL", "tienDo", "y")))
	if err != nil || nCalls(f, "UpdateLine") != 1 || !r.Has("_an") {
		t.Errorf("gửi lại đúng mã: %v %s", err, mustJSON(t, r))
	}

	// người không có luật: đổi mã như cũ
	s, f = ownerSvc(t, ownerAccess{itemAccess: itemAccess{tabs: "*"}}, lineRow)
	if _, err := s.UpdateLineFor(ctx, a, "7", omap.Of("maSP", "ZZ")); err != nil || vals(sent(t, f, "UpdateLine"), "ma_sp") != "ma_sp=ZZ" {
		t.Errorf("không có luật: %v", err)
	}
}
