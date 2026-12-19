package materials

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// anTHX: người xem "an" có TH X mức "Ẩn", TH Y "Thấy, có giá", còn lại "Thấy, không giá".
var anTHX = &nccLuat{u: "an", mo: tap("th y"), bo: tap("th x")}

// Mức "Ẩn": các đường đọc phụ của một sản phẩm bị Ẩn (lịch sử theo mã, combo, biến thể) trả rỗng như không có sản phẩm;
// thương hiệu không bị Ẩn vẫn đọc như cũ.
func TestBrandHiddenReads(t *testing.T) {
	s, reg, _, ctx := itemSvc(itemAccess{}, spNccX, spNccY.Clone().Set("nhom_bt", "BT"))
	s.access = chuAccess{ncc: anTHX}
	ls, err := reg.Call(ctx, "getProductHistory", itemActor, "A-1")
	if err != nil || len(jsval.AsArray(ls)) != 0 {
		t.Errorf("lịch sử mã có sản phẩm bị Ẩn: %v %s", err, js(ls))
	}
	if l, err := s.GetComboFor(ctx, itemActor, "7"); err != nil || len(l) != 0 {
		t.Errorf("combo của sản phẩm bị Ẩn: %v %s", err, js(l))
	}
	if l, err := s.GetBienTheFor(ctx, itemActor, "7"); err != nil || len(l) != 0 {
		t.Errorf("biến thể của sản phẩm bị Ẩn: %v %s", err, js(l))
	}
	// thương hiệu "Thấy, không giá": lịch sử còn dòng không phải giá
	s, reg, _, ctx = itemSvc(itemAccess{}, spNccY.Clone().Set("thuong_hieu", "TH V"))
	s.access = chuAccess{ncc: anTHX}
	if ls, err := reg.Call(ctx, "getProductHistory", itemActor, "A-10"); err != nil || !strings.Contains(js(ls), "THƯƠNG HIỆU") || strings.Contains(js(ls), "GIÁ BÁN LẺ") {
		t.Errorf("lịch sử thương hiệu không giá: %v %s", err, js(ls))
	}
}

// Mức "Ẩn": sao chép sản phẩm kho chung thuộc thương hiệu bị Ẩn -> như không có trong kho, không ghi.
func TestBrandHiddenSaoChep(t *testing.T) {
	src := omap.Of("id", 55.0, "ma_sp", "DZ-1", "ten_sp", "Đèn Dezon", "cong_ty_id", "dz", "nganh", "den", "thuong_hieu", "TH X", "nguoi_tao", "dzb")
	r := &pcRepo{sel: func(table, filter string, noScope bool) []*omap.Map {
		switch {
		case table == "cong_ty" && filter == "id=eq.c1":
			return []*omap.Map{omap.Of("id", "c1", "dung_sp_dezon", true)}
		case table == "cong_ty" && filter == "la_cong_ty_chinh=is.true":
			return []*omap.Map{omap.Of("id", "dz")}
		case table == "db_san_pham" && noScope:
			return []*omap.Map{src.Clone()}
		}
		return nil
	}}
	s, _ := newSvc(r, nil)
	s.access = chuAccess{ncc: anTHX}
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "A1", Role: "admin", CongTyID: "c1"})
	if _, err := s.CopySharedProduct(ctx, itemActor, "55"); err == nil || err.Error() != loiKhongCoTrongKho || len(r.ghi()) > 0 {
		t.Errorf("sao chép sản phẩm bị Ẩn: %v %v", err, r.ghi())
	}
}

// Mức "Ẩn": đường ghi không chạm được sản phẩm bị Ẩn (sửa, nhập trùng, xoá, yêu cầu xoá, combo, biến thể, duyệt) và không trả
// tên / mã / người tạo của sản phẩm đó.
func TestBrandHiddenWrites(t *testing.T) {
	s, r, ctx := nccSvc(anTHX, nil, spNccX)
	if out, err := s.UpdateProductGated(ctx, itemActor, "7", omap.Of("GHI CHÚ", "x")); err == nil || err.Error() != loiKhongThaySP || len(r.va) > 0 {
		t.Errorf("sửa: %v %s %s", err, js(out), js(r.va))
	}
	if _, err := s.SaveDbProduct(ctx, itemActor, omap.Of("TÊN SẢN PHẨM", "Đèn A", "MÃ SẢN PHẨM", "A-1", "THƯƠNG HIỆU", "TH X", "GHI CHÚ", "x"), nil); !la403(err, loiTrungDongAn) || len(r.va) > 0 || coGhi(r, "insert") {
		t.Errorf("nhập trùng: %v %v", err, r.ghi())
	}
	if _, err := s.DeleteDbProduct(ctx, itemActor, "7"); err == nil || err.Error() != "Không tìm thấy sản phẩm để xoá." || coGhi(r, "remove") {
		t.Errorf("xoá: %v %v", err, r.ghi())
	}
	if _, err := s.RequestDeleteProducts(ctx, itemActor, []any{omap.Of("maSP", "A-1", "id", "7")}, nil); err == nil || strings.Contains(err.Error(), "B") || coGhi(r, "insert") {
		t.Errorf("yêu cầu xoá: %v %v", err, r.ghi())
	}
	if _, err := s.SetComboGated(ctx, itemActor, "7", []any{}); err == nil || err.Error() != loiKhongThaySP {
		t.Errorf("combo: %v", err)
	}
	if out, err := s.SetSpDuyet(ctx, itemActor, []any{"7"}, true); err != nil || len(r.va) > 0 || !strings.Contains(js(out), "Không tìm thấy sản phẩm") {
		t.Errorf("duyệt theo id: %v %s %s", err, js(out), js(r.va))
	}
	if out, err := s.SetSpDuyet(ctx, itemActor, []any{"A-1"}, true); err != nil || len(r.va) > 0 || strings.Contains(js(out), `"7"`) {
		t.Errorf("duyệt theo mã: %v %s %s", err, js(out), js(r.va))
	}
	// biến thể: gom sản phẩm bị Ẩn vào nhóm của sản phẩm mình tạo -> như không có
	bs, br := btSvc(nil, spNccX.Clone().Set("nhom_bt", nil), spA.Clone().Set("nhom_bt", nil))
	bs.access = chuAccess{ncc: anTHX}
	if _, err := bs.SetBienTheGated(ctx, itemActor, "8", []any{7.0}); err == nil || err.Error() != loiKhongThaySP || len(br.va) > 0 {
		t.Errorf("biến thể: %v", err)
	}
	// thương hiệu không bị Ẩn: sửa như thường
	s, r, ctx = nccSvc(anTHX, nil, spNccY)
	if _, err := s.UpdateProductGated(ctx, itemActor, "10", omap.Of("GHI CHÚ", "x")); err != nil || len(r.va) != 1 {
		t.Errorf("sửa thương hiệu có giá: %v %s", err, js(r.va))
	}
}
