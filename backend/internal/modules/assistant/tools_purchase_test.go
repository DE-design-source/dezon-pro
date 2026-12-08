package assistant

import (
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/omap"
)

// muaOrder: đơn mua hàng giả (dạng GetPurchaseOrders), giá = bait, ghi chú có số điện thoại (không được gửi).
func muaOrder(ma, ncc, tt string) *omap.Map {
	return omap.Of("maDon", ma, "ncc", ncc, "hangMuc", "Thiết bị vệ sinh", "soSP", 1.0, "tongTruocVat", bait, "vatPct", 8.0, "vat", bait,
		"tongCong", bait, "trangThai", tt, "nguoiGui", "An", "phongBan", "Mua hàng", "ghiChu", "gọi 0909123456", "ngayGui", "2026-12-01",
		"items", []any{omap.Of("ma", "BC-01", "ten", "Bồn cầu", "thuongHieu", "Toto", "khuVuc", "WC tầng 2", "dvt", "Cái", "sl", 2.0,
			"donGia", bait, "thanhTien", bait, "hinhAnh", "http://anh")},
		"nguoiDuyet", "", "ngayDuyet", "", "ketQuaGui", "ok")
}

func muaProp(ma, loai string) *omap.Map {
	return omap.Of("ma", ma, "loai", loai, "maDA", "DA-1", "project", "Nhà phố Q7", "hangMuc", "", "supplier", "Đông Á", "soDong", 1.0,
		"tongGoc", bait, "tongDeXuat", bait, "tienGiam", bait, "vatPct", 8.0, "vat", bait, "total", bait, "status", "Chờ duyệt",
		"requester", "An", "phongBan", "", "ghiChu", "email a@b.vn", "nguoiDuyet", "", "ngayDuyet", "", "at", "2026-12-02",
		"items", []any{omap.Of("ma", "BC-01", "ten", "Bồn cầu", "thuongHieu", "", "phong", "", "dvt", "Cái", "sl", 2.0, "donGiaGoc", bait,
			"pct", 12.5, "donGia", bait, "thanhTien", bait, "ngay", "", "ghiChu", "", "hinhAnh", "")})
}

func muaView() *fakeView {
	return &fakeView{
		orders:    map[string][]any{"DA-1": {muaOrder("PO-1", "Đông Á", "Chờ duyệt"), muaOrder("PO-2", "Toto", "Đã duyệt")}},
		proposals: map[string][]any{"DA-1": {muaProp("DX-1", "ck"), muaProp("DX-2", "tt")}},
	}
}

func muaWant(t *testing.T, out string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Fatalf("thiếu %q trong %s", w, out)
		}
	}
}

func muaDeny(t *testing.T, out string, bad ...string) {
	t.Helper()
	for _, b := range bad {
		if strings.Contains(out, b) {
			t.Fatalf("không được có %q trong %s", b, out)
		}
	}
}

func TestPurchaseOrdersVisible(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{}, newData(), muaView())
	out := runView(s, nil, "muahang", "DA-1", "purchaseOrders", nil)
	muaWant(t, out, `"total":2`, `"maDon":"PO-1"`, `"tongCong":777777`, `"tongCong":1555554`, `"Chờ duyệt":1`, `"Đã duyệt":1`)
	muaDeny(t, out, "0909123456", "ghiChu", anQuyen)
	out = runView(s, nil, "muahang", "DA-1", "purchaseOrders", map[string]any{"trangThai": "da duyet"})
	muaWant(t, out, `"total":1`, `"maDon":"PO-2"`)
}

func TestPurchaseHiddenPrice(t *testing.T) {
	for name, acc := range map[string]*fakeAccess{
		"von":       {hidden: map[string]bool{"von": true}},
		"giaNCC":    {hidden: map[string]bool{"giaNCC": true}},
		"donGia":    {denied: map[string]bool{"muahang/donGia": true}},
		"thanhTien": {denied: map[string]bool{"muahang/thanhTien": true}},
	} {
		s := newSvcView(nil, acc, newData(), muaView())
		for _, c := range []struct {
			tool string
			args map[string]any
		}{
			{"purchaseOrders", nil},
			{"purchaseOrder", map[string]any{"code": "po-1"}},
			{"proposals", nil},
			{"proposals", map[string]any{"code": "DX-1"}},
		} {
			out := runView(s, nil, "muahang", "DA-1", c.tool, c.args)
			if !strings.Contains(out, anQuyen) {
				t.Fatalf("%s / %s: thiếu %q trong %s", name, c.tool, anQuyen, out)
			}
			muaDeny(t, out, "777777", "1555554", "12.5", "0909123456", "a@b.vn")
		}
	}
}

func TestPurchaseOwnerHidden(t *testing.T) {
	o := muaOrder("PO-1", "Đông Á", "Chờ duyệt")
	o.Set("an", []any{"chu"})
	it := muaOrder("PO-2", "Toto", "Đã duyệt")
	it.Val("items").([]any)[0].(*omap.Map).Set("_an", []any{"donGia", "thanhTien"})
	p := muaProp("DX-1", "ck")
	p.Val("items").([]any)[0].(*omap.Map).Set("_an", []any{"donGiaGoc", "donGia", "thanhTien"})
	v := &fakeView{orders: map[string][]any{"DA-1": {o, it}}, proposals: map[string][]any{"DA-1": {p}}}
	s := newSvcView(nil, &fakeAccess{}, newData(), v)
	out := runView(s, nil, "muahang", "DA-1", "purchaseOrders", nil)
	// đơn PO-1 bị ẩn -> tổng các đơn cũng ẩn (không suy ngược được từ tổng - PO-2)
	muaWant(t, out, `"maDon":"PO-1","ncc":"Đông Á","hangMuc":"Thiết bị vệ sinh","trangThai":"Chờ duyệt","ngayGui":"2026-12-01","nguoiGui":"An","phongBan":"Mua hàng","nguoiDuyet":"","ngayDuyet":"","soSP":1,"vatPct":8,"tongTruocVat":"`+anQuyen)
	if !strings.HasSuffix(out, `"tongCong":"`+anQuyen+`"}`) {
		t.Fatalf("tổng phải bị ẩn: %s", out)
	}
	out = runView(s, nil, "muahang", "DA-1", "purchaseOrder", map[string]any{"code": "PO-2"})
	muaWant(t, out, `"donGia":"`+anQuyen, `"tongCong":777777`)
	out = runView(s, nil, "muahang", "DA-1", "proposals", map[string]any{"code": "DX-1"})
	muaWant(t, out, `"pct":"`+anQuyen, `"thanhTien":"`+anQuyen)
	muaDeny(t, out, "12.5")
}

func TestPurchaseDenied(t *testing.T) {
	// không có quyền tab Mua hàng: cổng chung chặn, không đọc đơn
	v := muaView()
	s := newSvcView(nil, &fakeAccess{noTab: map[string]bool{"muahang": true}}, newData(), v)
	for _, tool := range []string{"purchaseOrders", "purchaseOrder", "proposals", "purchaseLate"} {
		out := runView(s, nil, "muahang", "DA-1", tool, map[string]any{"code": "PO-1"})
		muaWant(t, out, "Bạn không có quyền xem tab Mua hàng")
	}
	if len(v.calls) != 0 {
		t.Fatalf("không được đọc khi không có quyền: %v", v.calls)
	}
	// purchasing từ chối (accGate 403) -> {"error"} cho model
	v = muaView()
	v.deny = "Bạn không có quyền xem Mua hàng"
	s = newSvcView(nil, &fakeAccess{}, newData(), v)
	muaWant(t, runView(s, nil, "muahang", "DA-1", "purchaseOrders", nil), `{"error":"Bạn không có quyền xem Mua hàng"}`)
	muaWant(t, runView(s, nil, "muahang", "DA-1", "proposals", nil), `{"error":"Bạn không có quyền xem Mua hàng"}`)
	// khối Đơn đã gửi / Phiếu đề xuất bị bỏ xem
	v = muaView()
	s = newSvcView(nil, &fakeAccess{denied: map[string]bool{"muahang/orders": true, "muahang/proposals": true}}, newData(), v)
	muaWant(t, runView(s, nil, "muahang", "DA-1", "purchaseOrders", nil), muaNoOrders)
	muaWant(t, runView(s, nil, "muahang", "DA-1", "purchaseOrder", map[string]any{"code": "PO-1"}), muaNoOrders)
	muaWant(t, runView(s, nil, "muahang", "DA-1", "proposals", nil), muaNoProps)
	if len(v.calls) != 0 {
		t.Fatalf("không được đọc khối bị bỏ xem: %v", v.calls)
	}
	// dự án không thấy (kể cả công ty khác) / thiếu mã / lỗi hệ thống
	muaWant(t, runView(s, nil, "muahang", "DA-9", "purchaseLate", nil), "Không tìm thấy dự án DA-9")
	muaWant(t, runView(s, nil, "muahang", "", "purchaseLate", map[string]any{}), "Thiếu mã dự án")
	v = muaView()
	v.err = errors.New("hỏng")
	s = newSvcView(nil, &fakeAccess{}, newData(), v)
	if out := runView(s, nil, "muahang", "DA-1", "purchaseOrders", nil); out != "ERR:hỏng" {
		t.Fatalf("lỗi hệ thống phải trả lên: %s", out)
	}
}

func TestPurchaseOrderDetail(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{denied: map[string]bool{"muahang/sl": true}}, newData(), muaView())
	out := runView(s, nil, "muahang", "DA-1", "purchaseOrder", map[string]any{"code": "PO-2"})
	muaWant(t, out, `"maDon":"PO-2"`, `"ten":"Bồn cầu"`, `"khuVuc":"WC tầng 2"`, `"sl":"`+anQuyen, `"thanhTien":777777`)
	muaDeny(t, out, "http://anh", "0909123456")
	muaWant(t, runView(s, nil, "muahang", "DA-1", "purchaseOrder", map[string]any{"code": "PO-9"}), "Không tìm thấy đơn mua hàng PO-9")
	muaWant(t, runView(s, nil, "muahang", "DA-1", "purchaseOrder", nil), "Thiếu mã đơn mua hàng")
}

func TestProposalsList(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{denied: map[string]bool{"muahang/dxGiam": true}}, newData(), muaView())
	out := runView(s, nil, "muahang", "DA-1", "proposals", map[string]any{"loai": "tt"})
	muaWant(t, out, `"total":1`, `"ma":"DX-2"`, `"total":777777`)
	muaDeny(t, out, "a@b.vn", "ghiChu")
	// cột Đề xuất giảm bị bỏ xem: % chiết khấu NCC của phiếu ck bị ẩn, giá vẫn hiện
	out = runView(s, nil, "muahang", "DA-1", "proposals", map[string]any{"code": "DX-1"})
	muaWant(t, out, `"pct":"`+anQuyen, `"donGia":777777`)
	muaDeny(t, out, "12.5")
	// phiếu thanh toán: % của đợt vẫn hiện
	muaWant(t, runView(s, nil, "muahang", "DA-1", "proposals", map[string]any{"code": "DX-2"}), `"pct":12.5`)
	muaWant(t, runView(s, nil, "muahang", "DA-1", "proposals", map[string]any{"code": "DX-9"}), "Không tìm thấy phiếu đề xuất DX-9")
}

// muaLines: dòng bóc tách có ngày cần đặt / tiến độ hàng (hôm nay theo đồng hồ giả là 2026-12-08).
func muaLines() *fakeData {
	d := newData()
	mk := func(ten, ngay, td string) *omap.Map {
		l := line(1, "3.2.6.1", ten, "Đông Á", 1000000)
		ex := omap.New()
		if ngay != "" {
			ex.Set("ngayCanDat", ngay)
		}
		if td != "" {
			ex.Set("tienDo", td)
		}
		l.Set("extra", ex)
		return l
	}
	d.lines["DA-1"] = []any{
		mk("Trễ", "2026-12-01", ""),
		mk("Đã đặt rồi", "2026-12-01", "Đã đặt"),
		mk("Thiếu", "", "Giao thiếu"),
		mk("Sắp tới", "2026-12-11", ""),
		mk("Còn xa", "2027-02-01", ""),
		mk("Không ngày", "", ""),
	}
	return d
}

func TestPurchaseLate(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{}, muaLines(), nil)
	out := runView(s, nil, "muahang", "DA-1", "purchaseLate", nil)
	muaWant(t, out, `"total":3`, `"tinhTrang":"Quá ngày cần đặt","maSP":"SPTrễ"`, `"soNgayTre":7`, `"tienDo":"Chưa đặt"`,
		`"tinhTrang":"Giao thiếu"`, `"conNgay":3`, `"homNay":"2026-12-08"`, `"quaNgayCanDat":1`, `"giaoThieu":1`, `"sapToi7Ngay":1`)
	muaDeny(t, out, "Đã đặt rồi", "Còn xa", "Không ngày", "777777", "donGia")
	if strings.Index(out, "SPTrễ") > strings.Index(out, "SPThiếu") || strings.Index(out, "SPThiếu") > strings.Index(out, "SPSắp tới") {
		t.Fatalf("thứ tự phải là trễ, giao thiếu, sắp tới: %s", out)
	}
	// cột Tiến độ hàng bị bỏ xem: không lọc theo tiến độ (không lộ tiến độ), ghi rõ
	s = newSvcView(nil, &fakeAccess{denied: map[string]bool{"muahang/tienDo": true}}, muaLines(), nil)
	out = runView(s, nil, "muahang", "DA-1", "purchaseLate", nil)
	muaWant(t, out, `"total":3`, "Đã đặt rồi", `"tienDo":"`+anQuyen, "luuY")
	muaDeny(t, out, "Giao thiếu", "Chưa đặt")
	// cột Ngày cần đặt bị bỏ xem
	s = newSvcView(nil, &fakeAccess{denied: map[string]bool{"muahang/ngayCanDat": true}}, muaLines(), nil)
	muaWant(t, runView(s, nil, "muahang", "DA-1", "purchaseLate", nil), muaNoNgay)
}

func TestPurchaseToolsShownOnTab(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{}, newData(), nil)
	names := func(tab string) string {
		tt := &turn{a: staff}
		tools, err := s.toolsFor(ctxCo(), tt, tab)
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		for _, x := range tools {
			b.WriteString(x.Name + ",")
		}
		return b.String()
	}
	muaWant(t, names("muahang"), "purchaseOrders,", "purchaseOrder,", "proposals,", "purchaseLate,")
	muaDeny(t, names("boc"), "purchaseOrders,", "purchaseLate,")
	s = newSvcView(nil, &fakeAccess{noTab: map[string]bool{"muahang": true}}, newData(), nil)
	muaDeny(t, names("muahang"), "purchaseOrders,", "proposals,")
}
