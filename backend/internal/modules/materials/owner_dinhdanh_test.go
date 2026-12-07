package materials

import (
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Quyền theo người tạo: người bị bỏ xem ít nhất một mục của sản phẩm do B tạo không xoá, không đổi mã / thương hiệu / tên
// sản phẩm đó (dòng bóc tách / bản chụp báo giá mất chủ B thì hết bị ẩn). Người không có luật, sản phẩm của chính mình / của
// chủ không bị bỏ xem gì: như cũ.

const loiDoiMaB = "Bạn chưa được cấp quyền xem đủ sản phẩm do B tạo nên không xoá / đổi mã được"

var luatGiaB = map[string]map[string]bool{"b": tap("gia_ban_le/view")}

func coGhi(r *suaRepo, lenh string) bool {
	for _, c := range r.ghi() {
		if strings.HasPrefix(c, lenh) {
			return true
		}
	}
	return false
}

func TestChuDinhDanhUpdate(t *testing.T) {
	upd := func(luat map[string]map[string]bool, sp, data *omap.Map) (*suaRepo, error) {
		s, r, ctx := chuSvc(luat, nil, sp)
		_, err := s.UpdateProductGated(ctx, itemActor, "7", data)
		return r, err
	}
	for _, d := range []*omap.Map{
		omap.Of("MÃ SẢN PHẨM", "A-9"),
		omap.Of("MÃ SẢN PHẨM", ""),
		omap.Of("THƯƠNG HIỆU", "ZZ"),
		omap.Of("TÊN SẢN PHẨM", "Đèn Z", "GHI CHÚ", "x"),
	} {
		if r, err := upd(luatGiaB, spB, d); !la403(err, loiDoiMaB) || len(r.va) > 0 {
			t.Errorf("%s: %v %s", js(d), err, js(r.va))
		}
	}
	// gửi lại đúng giá trị cũ (form gửi đủ ô): được
	if r, err := upd(luatGiaB, spB, omap.Of("MÃ SẢN PHẨM", "A-1", "THƯƠNG HIỆU", "Duhal", "TÊN SẢN PHẨM", "Đèn A", "GHI CHÚ", "x")); err != nil || len(r.va) != 1 || r.va[0].Val("ghi_chu") != "x" {
		t.Errorf("%v %s", err, js(r.va))
	}
	// mã bị bỏ xem: ô mã bị bỏ khỏi thân (giữ mã đang lưu), không báo lỗi
	if r, err := upd(map[string]map[string]bool{"b": tap("ma_sp/view")}, spB, omap.Of("MÃ SẢN PHẨM", "A-9", "GHI CHÚ", "x")); err != nil || len(r.va) != 1 || r.va[0].Has("ma_sp") {
		t.Errorf("%v %s", err, js(r.va))
	}
	// được đổi: chỉ bị bỏ sửa (không bỏ xem), không có luật, sản phẩm của chính A / của C
	cho := []struct {
		luat map[string]map[string]bool
		sp   *omap.Map
	}{{map[string]map[string]bool{"b": tap("gia_ban_le/edit")}, spB}, {nil, spB}, {luatGiaB, spA}, {luatGiaB, spC}}
	for _, c := range cho {
		r, err := upd(c.luat, c.sp, omap.Of("MÃ SẢN PHẨM", "A-9", "THƯƠNG HIỆU", "ZZ", "TÊN SẢN PHẨM", "Đèn Z"))
		if err != nil || len(r.va) != 1 || r.va[0].Val("ma_sp") != "A-9" || r.va[0].Val("thuong_hieu") != "ZZ" || r.va[0].Val("ten_sp") != "Đèn Z" {
			t.Errorf("%v %v: %v %s", c.luat, c.sp.Val("nguoi_tao"), err, js(r.va))
		}
	}
}

func TestChuDinhDanhXoa(t *testing.T) {
	xoa := func(luat map[string]map[string]bool, loi error, sp *omap.Map) (*suaRepo, error) {
		s, r, ctx := chuSvc(luat, loi, sp)
		_, err := s.DeleteDbProduct(ctx, itemActor, jsval.S(sp.Val("id")))
		return r, err
	}
	if r, err := xoa(luatGiaB, nil, spB); !la403(err, loiDoiMaB) || coGhi(r, "remove") || coGhi(r, "insert") {
		t.Errorf("%v %v", err, r.ghi())
	}
	if r, err := xoa(luatGiaB, errLuatChu, spB); !errors.Is(err, errLuatChu) || coGhi(r, "remove") {
		t.Errorf("%v %v", err, r.ghi())
	}
	for _, c := range []struct {
		luat map[string]map[string]bool
		sp   *omap.Map
	}{{nil, spB}, {map[string]map[string]bool{"b": tap("gia_ban_le/edit")}, spB}, {luatGiaB, spA}, {luatGiaB, spC}} {
		if r, err := xoa(c.luat, nil, c.sp); err != nil || !coGhi(r, "remove db_san_pham") {
			t.Errorf("%v %v: %v %v", c.luat, c.sp.Val("nguoi_tao"), err, r.ghi())
		}
	}
}

// Yêu cầu xoá (nhân viên gửi, admin duyệt): người có luật không gửi được yêu cầu xoá sản phẩm của B.
func TestChuDinhDanhYeuCauXoa(t *testing.T) {
	gui := func(luat map[string]map[string]bool, loi error, items []any) (*suaRepo, error) {
		s, r, ctx := chuSvc(luat, loi, spB)
		_, err := s.RequestDeleteProducts(ctx, itemActor, items, nil)
		return r, err
	}
	for _, it := range []*omap.Map{omap.Of("maSP", "A-1", "id", "7"), omap.Of("maSP", "A-1")} {
		if r, err := gui(luatGiaB, nil, []any{it}); !la403(err, loiDoiMaB) || coGhi(r, "insert delete_requests") {
			t.Errorf("%s: %v %v", js(it), err, r.ghi())
		}
	}
	if r, err := gui(luatGiaB, errLuatChu, []any{omap.Of("maSP", "A-1")}); !errors.Is(err, errLuatChu) || coGhi(r, "insert delete_requests") {
		t.Errorf("%v %v", err, r.ghi())
	}
	if r, err := gui(nil, nil, []any{omap.Of("maSP", "A-1", "id", "7")}); err != nil || !coGhi(r, "insert delete_requests") {
		t.Errorf("%v %v", err, r.ghi())
	}
}

// SaveDbProduct: form Nhập dữ liệu (CreateProductGated), nhập hàng loạt ghi đè, lưu dòng bóc tách thành sản phẩm.
func TestChuDinhDanhLuu(t *testing.T) {
	luu := func(luat map[string]map[string]bool, sp *omap.Map, a *actor.Actor, data *omap.Map) (*suaRepo, *omap.Map, error) {
		s, r, ctx := chuSvc(luat, nil, sp)
		if a == nil { // saveLineAsProduct có thể không kèm actor: lấy từ ngữ cảnh
			ctx = actor.With(ctx, itemActor)
		}
		out, err := s.SaveDbProduct(ctx, a, data, nil)
		return r, out, err
	}
	// trúng sản phẩm của B (cùng mã + biến thể + thương hiệu): đổi tên -> 403; B chưa ghi thương hiệu mà gửi thương hiệu -> 403
	for _, c := range []struct {
		sp *omap.Map
		a  *actor.Actor
		d  *omap.Map
	}{
		{spB, itemActor, omap.Of("TÊN SẢN PHẨM", "Đèn Z", "MÃ SẢN PHẨM", "A-1", "THƯƠNG HIỆU", "Duhal")},
		{spB, nil, omap.Of("TÊN SẢN PHẨM", "Đèn Z", "MÃ SẢN PHẨM", "A-1")},
		{spB.Clone().Set("thuong_hieu", nil), itemActor, omap.Of("TÊN SẢN PHẨM", "Đèn A", "MÃ SẢN PHẨM", "A-1", "THƯƠNG HIỆU", "ZZ")},
	} {
		if r, _, err := luu(luatGiaB, c.sp, c.a, c.d); !la403(err, loiDoiMaB) || len(r.va) > 0 || coGhi(r, "insert db_san_pham ") {
			t.Errorf("%s: %v %v", js(c.d), err, r.ghi())
		}
	}
	// cùng tên / mã / thương hiệu (chỉ cập nhật ô khác): được
	if r, out, err := luu(luatGiaB, spB, itemActor, omap.Of("TÊN SẢN PHẨM", "Đèn A", "MÃ SẢN PHẨM", " A-1 ", "GHI CHÚ", "x")); err != nil || out.Val("updated") != true || len(r.va) != 1 {
		t.Errorf("%v %v", err, r.ghi())
	}
	// tạo sản phẩm mới trùng mã của B (khác thương hiệu): vẫn cho, người tạo là A; mã nhiều chủ thì bóc tách / báo giá lấy hợp
	if r, out, err := luu(luatGiaB, spB, itemActor, omap.Of("TÊN SẢN PHẨM", "Đèn Z", "MÃ SẢN PHẨM", "A-1", "THƯƠNG HIỆU", "ZZ")); err != nil || out.Val("created") != true || len(r.va) > 0 || !coGhi(r, "insert db_san_pham ") {
		t.Errorf("%v %v", err, r.ghi())
	}
	// không có luật / chỉ bị bỏ sửa / sản phẩm của C: đổi tên được
	for _, c := range []struct {
		luat map[string]map[string]bool
		sp   *omap.Map
	}{{nil, spB}, {map[string]map[string]bool{"b": tap("gia_ban_le/edit")}, spB}, {luatGiaB, spC.Clone().Set("ma_sp", "A-1")}} {
		if r, _, err := luu(c.luat, c.sp, itemActor, omap.Of("TÊN SẢN PHẨM", "Đèn Z", "MÃ SẢN PHẨM", "A-1")); err != nil || len(r.va) != 1 || r.va[0].Val("ten_sp") != "Đèn Z" {
			t.Errorf("%v %v: %v %s", c.luat, c.sp.Val("nguoi_tao"), err, js(r.va))
		}
	}
}

// Nhập hàng loạt: dòng ghi đè sản phẩm của B mà đổi tên báo lỗi riêng dòng đó, không ghi; dòng khác vẫn lưu.
func TestChuDinhDanhNhap(t *testing.T) {
	nhap := func(luat map[string]map[string]bool) (*suaRepo, *omap.Map, error) {
		s, r, ctx := chuSvc(luat, nil, spB)
		out, err := s.ImportCommit(ctx, itemActor, []any{
			omap.Of("_raw", omap.Of("MÃ SẢN PHẨM", "A-1", "TÊN SẢN PHẨM", "Đèn Z", "THƯƠNG HIỆU", "Duhal")),
		})
		return r, out, err
	}
	r, out, err := nhap(luatGiaB)
	if err != nil || out.Val("updated") != 0.0 || len(r.va) > 0 || !strings.Contains(js(out.Val("errors")), loiDoiMaB) {
		t.Errorf("%v %s %v", err, js(out), r.ghi())
	}
	if r, out, err := nhap(nil); err != nil || out.Val("updated") != 1.0 || len(r.va) != 1 || r.va[0].Val("ten_sp") != "Đèn Z" {
		t.Errorf("%v %s %v", err, js(out), r.ghi())
	}
}
