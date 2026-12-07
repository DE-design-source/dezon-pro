package purchasing

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// fakeLines: dòng bóc tách giả theo dự án (contracts.LineReader).
type fakeLines map[string][]any

func (f fakeLines) GetLines(_ context.Context, maDA any) ([]any, error) { return f[jsval.S(maDA)], nil }

// btLine: dòng bóc tách dạng lineToObj (rút gọn).
func btLine(ma, ten, dvt, ncc string, extra *omap.Map) *omap.Map {
	if extra == nil {
		extra = omap.New()
	}
	return omap.Of("maSP", ma, "ten", ten, "thuongHieu", "", "ncc", ncc, "dvt", dvt, "extra", extra)
}

func btSvc(repo Repository, lines fakeLines) (*Service, *rpc.Registry) {
	s, _, _, _ := unitSvc(&fakeRepo{}, "")
	s.repo, s.access, s.catalog, s.works = repo, ownerAccess{}, ownerCatalog, ownerWorks
	if lines != nil {
		s.lines = lines
	}
	reg := rpc.NewRegistry()
	s.RegisterRPC(reg)
	return s, reg
}

// RA khac TB1: phiếu thanh toán chưa có đơn / phiếu chiết khấu cùng nhà cung cấp vẫn phải ẩn khi dự án có dòng bóc tách bị ẩn
// theo người tạo (RA5: mọi phiếu thanh toán của dự án, không xét nhà cung cấp của dòng vì người xem tự đổi được); thiếu bộ đọc
// dòng -> đóng; dự án không có dòng bị ẩn -> giữ nguyên.
func TestGiaTheoChuThanhToanDongBocTach(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "admin", CT: "ct"}
	dots := []*omap.Map{dotTT("1", 30, 129.6), dotTT("2", 70, 302.4)}
	repo := ttRepo{fakeRepo: &fakeRepo{},
		dxs: []*omap.Map{dxTT("TT-X", "NCC X"), dxTT("TT-Y", "NCC Y"), dxTT("TT-Z", "NCC Z"), dxTT("TT-W", "NCC W")},
		dxRows: map[string][]*omap.Map{tblDxTT + "/TT-X": dots, tblDxTT + "/TT-Y": dots, tblDxTT + "/TT-Z": dots,
			tblDxTT + "/TT-W": dots},
	}
	zLine := btLine("", "Trát tường đổi tên", "m2", "", omap.Of("ctId", "ct-d"))
	zLine.Set("thuongHieu", "NCC Z")
	lines := fakeLines{"DA1": {
		btLine("B-1", "Bồn cầu", "Cái", "NCC X", nil), // sản phẩm của b (bỏ xem %CK)
		btLine("A-1", "Đèn", "Cái", "NCC Y", nil),     // không luật
		zLine, // công tác của d (bỏ xem ptDg), nhà cung cấp theo thương hiệu
		btLine("B-1", "Bồn cầu", "Cái", "NCC W", omap.Of("ctId", "ct-a")), // công tác không luật + sản phẩm của b: hợp
	}}
	hid := func(reg *rpc.Registry, ma string) bool {
		t.Helper()
		r, err := reg.Call(ctx, "getDeXuat", a, ma)
		if err != nil {
			t.Fatal(err)
		}
		m := r.(*omap.Map)
		if m.Has("an") {
			if m.Val("total") != 0.0 || !strings.Contains(jsonOf(t, m.Val("items")), `"pct":0,"donGia":0,"thanhTien":0,"ngay":"","ghiChu":"","hinhAnh":"","_an":["pct","thanhTien"]`) {
				t.Errorf("%s ẩn chưa đủ: %s", ma, jsonOf(t, m))
			}
			return true
		}
		return false
	}
	_, reg := btSvc(repo, lines)
	for ma, want := range map[string]bool{"TT-X": true, "TT-Y": true, "TT-Z": true, "TT-W": true} {
		if got := hid(reg, ma); got != want {
			t.Errorf("%s: ẩn = %v, muốn %v", ma, got, want)
		}
	}
	// danh sách theo dự án (đầu phiếu không kèm dòng)
	r, err := reg.Call(ctx, "getDeXuatList", a, "DA1")
	if err != nil {
		t.Fatal(err)
	}
	for i := range 4 {
		if h := r.([]any)[i].(*omap.Map); !h.Has("an") {
			t.Errorf("danh sách %s: %s", h.Val("ma"), jsonOf(t, h))
		}
	}
	// dự án không có dòng bị ẩn: giữ nguyên
	if _, reg := btSvc(repo, fakeLines{"DA1": {lines["DA1"][1]}}); hid(reg, "TT-Y") {
		t.Error("dự án không có dòng bị ẩn: phiếu thanh toán phải giữ nguyên")
	}
	// thiếu bộ đọc dòng mà có luật: đóng
	if _, reg := btSvc(repo, nil); !hid(reg, "TT-Y") {
		t.Error("thiếu Lines khi có luật: phiếu thanh toán phải ẩn")
	}
	// người không có luật: y như cũ
	s, reg := btSvc(repo, lines)
	s.access = itemAccess{}
	if hid(reg, "TT-X") {
		t.Error("không có luật: phải giữ nguyên")
	}
}

// RA khac TB2: dòng đơn / phiếu chiết khấu đã lưu không giữ ctId; đọc lại phải đối chiếu dòng bóc tách của dự án (mã, không mã thì
// tên dòng đầu) để lấy công tác / sản phẩm nguồn - dòng đổi tên vẫn ẩn; nhiều dòng khớp (mơ hồ) -> ẩn khi bất kỳ dòng nào bị ẩn;
// dòng tự nhập (không nguồn trong danh mục / thư viện công tác) ở dự án có dòng bị ẩn -> mơ hồ, ẩn (RA5).
func TestGiaTheoChuDongDaLuu(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "admin", CT: "ct"}
	rows := []*omap.Map{dongCt("Sơn lót đổi tên", "m2"), dongCt("Tự nhập", "bộ"), dongHang("Z-9", "Ống"), dongCt("Gạch", "m2"),
		dongHang("A-1", "Đèn")}
	want := []bool{true, true, true, true, false}
	lines := fakeLines{"DA1": {
		btLine("", "Sơn lót đổi tên\nghi chú", "m2", "NCC", omap.Of("ctId", "ct-c")),
		btLine("Z-9", "Ống", "m", "NCC", omap.Of("ctId", "ct-c")),
		btLine("", "Gạch", "m2", "NCC", omap.Of("ctId", "ct-c")),
		btLine("", "Gạch", "m2", "NCC", nil),
		btLine("A-1", "Đèn", "Cái", "NCC", nil),
	}}
	fr := &fakeRepo{
		order:  omap.Of("ma_don", "MH-1", "ma_du_an", "DA1", "tong_cong", 432.0),
		orders: []*omap.Map{omap.Of("ma_don", "MH-1", "ma_du_an", "DA1", "nha_cung_cap", "NCC", "so_sp", 5.0, "tong_cong", 432.0)},
	}
	repo := ttRepo{fakeRepo: fr, dons: fr.orders, donRows: map[string][]*omap.Map{"MH-1": rows},
		dxs:    []*omap.Map{omap.Of("ma_de_xuat", "CK-1", "loai", "ck", "ma_du_an", "DA1", "nha_cung_cap", "NCC", "tong_cong", 432.0)},
		dxRows: map[string][]*omap.Map{tblDxCK + "/CK-1": rows},
	}
	kiem := func(reg *rpc.Registry, fn string, arg any, wants []bool) {
		t.Helper()
		r, err := reg.Call(ctx, fn, a, arg)
		if err != nil {
			t.Fatal(err)
		}
		m, ok := r.(*omap.Map)
		if !ok {
			m = r.([]any)[0].(*omap.Map)
		}
		items := m.Val("items").([]any)
		for i, w := range wants {
			if got := items[i].(*omap.Map).Has("_an"); got != w {
				t.Errorf("%s dòng %d: ẩn = %v, muốn %v: %s", fn, i, got, w, jsonOf(t, items[i]))
			}
		}
		if !m.Has("an") {
			t.Errorf("%s: tổng phải ẩn: %s", fn, jsonOf(t, m))
		}
	}
	_, reg := btSvc(repo, lines)
	kiem(reg, "getPurchaseOrders", "DA1", want)
	kiem(reg, "getPurchaseOrder", "MH-1", want)
	kiem(reg, "getDeXuat", "CK-1", want)
	r, err := reg.Call(ctx, "listPurchaseRequests", a)
	if err != nil {
		t.Fatal(err)
	}
	if h := r.([]any)[0].(*omap.Map); !h.Has("an") || h.Val("total") != 0.0 {
		t.Errorf("danh sách đơn của Admin phải ẩn tổng: %s", jsonOf(t, h))
	}
	// thiếu bộ đọc dòng mà có luật: dòng tự nhập cũng ẩn (đóng)
	_, reg = btSvc(repo, nil)
	kiem(reg, "getPurchaseOrders", "DA1", []bool{true, true, true, true})

	// gửi đơn có dòng công tác đổi tên (không kèm ctId): đối chiếu dòng bóc tách của dự án -> 403
	s, _ := btSvc(repo, lines)
	don := omap.Of("maDA", "DA1", "orders", []any{omap.Of("supplier", "NCC", "items", []any{
		omap.Of("ma", "", "ten", "Sơn lót đổi tên", "dvt", "m2", "sl", 1.0, "donGia", 50.0)})})
	if _, err := s.SendPurchaseRequestGated(ctx, a, don); err == nil {
		t.Error("gửi đơn có dòng công tác đổi tên bị ẩn giá phải bị từ chối")
	}
	if len(fr.ins) != 0 {
		t.Errorf("bị từ chối mà vẫn ghi: %v", fr.calls)
	}
}

// RA khac THẤP: dòng có ctId (công tác không luật) cùng mã sản phẩm của người bị ẩn -> lấy hợp, ẩn; gửi phiếu thanh toán khi phiếu
// đó bị ẩn theo người tạo -> 403, không ghi.
func TestGiaTheoChuHopVaGuiTT(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "admin", CT: "ct"}
	lines := fakeLines{"DA1": {btLine("B-1", "Bồn cầu", "Cái", "NCC X", nil), btLine("A-1", "Đèn", "Cái", "NCC Y", nil)}}
	fr := &fakeRepo{}
	s, _ := btSvc(ttRepo{fakeRepo: fr}, lines)
	if err := s.chanChu(ctx, a, "", []any{omap.Of("ma", "B-1", "ten", "Bồn cầu", "ctId", "ct-a")}); err == nil {
		t.Error("dòng có ctId không luật + sản phẩm của b: phải từ chối")
	}
	if err := s.chanChu(ctx, a, "", []any{omap.Of("ma", "A-1", "ten", "Đèn", "ctId", "ct-a")}); err != nil {
		t.Errorf("dòng công tác + sản phẩm không luật: %v", err)
	}
	tt := func(ncc string) *omap.Map {
		return omap.Of("loai", "tt", "maDA", "DA1", "supplier", ncc, "tongDon", 432.0,
			"dots", []any{omap.Of("ten", "Đợt 1", "pct", 100.0, "tien", 432.0)})
	}
	_, err := s.SendDeXuatGated(ctx, a, tt("NCC X"))
	if st, _ := apperr.Status(err); st != 403 {
		t.Errorf("gửi phiếu thanh toán bị ẩn: muốn 403, có %v", err)
	}
	if len(fr.ins) != 0 {
		t.Errorf("bị từ chối mà vẫn ghi: %v", fr.calls)
	}
	s2, _ := btSvc(ttRepo{fakeRepo: &fakeRepo{}}, fakeLines{"DA1": {lines["DA1"][1]}})
	if _, err := s2.SendDeXuatGated(ctx, a, tt("NCC Y")); err != nil {
		if st, _ := apperr.Status(err); st == 403 {
			t.Errorf("phiếu thanh toán không bị ẩn bị chặn: %v", err)
		}
	}
}
