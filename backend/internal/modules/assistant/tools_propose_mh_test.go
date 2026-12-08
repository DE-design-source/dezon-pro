package assistant

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/omap"
)

// mhData: DA-1 có 3 dòng id riêng (L1 Vĩnh Tường, L2 / L3 Đông Á); L2 đã có đề xuất giảm 5%, ngày cần đặt.
func mhData() *fakeData {
	d := newData()
	ls := d.lines["DA-1"]
	for i, x := range ls {
		x.(*omap.Map).Set("lineId", "L"+string(rune('1'+i)))
	}
	ls[1].(*omap.Map).Set("extra", omap.Of("dxGiam", 5.0, "ngayCanDat", "2026-12-20"))
	return d
}

// mhRun: chạy 1 công cụ ở tab Mua hàng, trả JSON model nhận + JSON các thẻ đề xuất (khoá "proposals").
func mhRun(s *Service, tab, name string, args map[string]any) (string, string) {
	t := &turn{s: s, a: staff, tab: tab, maDA: "DA-1"}
	if fa, ok := s.access.(*fakeAccess); ok {
		t.hid = hideSet{von: fa.hidden["von"], gia: fa.hidden["giaNCC"], pt: fa.hidden["pt"]}
	}
	v, err := s.runTool(ctxCo(), t, call(name, args))
	if err != nil {
		return "ERR:" + err.Error(), ""
	}
	out, _ := omap.MarshalString(v)
	cards, _ := omap.MarshalString(t.propCards())
	return out, cards
}

func TestProposePurchaseProposalNcc(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{}, mhData(), muaView())
	out, cards := mhRun(s, "muahang", "proposePurchaseProposal", map[string]any{"ncc": "dong a", "dxGiam": 10.0, "tienDo": "Đã đặt"})
	muaWant(t, out, `"deXuat":"dx_`, "CHƯA ghi", `"soDong":2`)
	muaDeny(t, out, "thucThi", "lineId")
	muaWant(t, cards, `"nhom":"mh","thaoTac":"sua"`, `"nguyHiem":false`, `"soDong":2`,
		`"thucThi":{"maDA":"DA-1","edits":[{"lineId":"L2","truoc":{"dxGiam":5,"tienDo":""},"set":{"dxGiam":10,"tienDo":"Đã đặt"},"tid":"t1"}`,
		`{"lineId":"L3","truoc":{"dxGiam":0,"tienDo":""},"set":{"dxGiam":10,"tienDo":"Đã đặt"},"tid":"t2"}`, "chưa gửi phiếu")
	muaDeny(t, cards, `"lineId":"L1"`, "777777")
	// 2 dòng: mỗi dòng 1 đối tượng (t1, t2), chiTiet bắt đầu bằng mã dòng, thay đổi gắn đúng tid
	muaWant(t, cards, `"ma":"Dòng 2","id":"t1","chiTiet":"Dòng 2`, `"ma":"Dòng 3","id":"t2","chiTiet":"Dòng 3`,
		`"ma":"Dòng 2","tid":"t1"}`, `"ma":"Dòng 3","tid":"t2"}`)
	// "Chưa đặt" = bỏ tiến độ; "xoá" = bỏ ngày cần đặt
	_, cards = mhRun(s, "muahang", "proposePurchaseProposal", map[string]any{"lineIds": []any{"L2"}, "ngayCanDat": "xoá", "tienDo": "Chưa đặt"})
	muaWant(t, cards, `"truoc":{"ngayCanDat":"2026-12-20","tienDo":""},"set":{"ngayCanDat":"","tienDo":""}`)
}

func TestProposePurchaseProposalInvalid(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{}, mhData(), muaView())
	for _, c := range []struct {
		tab  string
		args map[string]any
		want string
	}{
		{"muahang", map[string]any{"ncc": "Đông Á", "dxGiam": 150.0}, "phải là số từ 0 đến 100"},
		{"muahang", map[string]any{"ncc": "Đông Á", "ngayCanDat": "20/12/2026"}, "YYYY-MM-DD"},
		{"muahang", map[string]any{"ncc": "Đông Á", "tienDo": "Đã huỷ"}, "Tiến độ hàng không hợp lệ"},
		{"muahang", map[string]any{"ncc": "Đông Á"}, "Chưa nói cần sửa gì"},
		{"muahang", map[string]any{"dxGiam": 5.0}, "Cần lineIds hoặc tên nhà cung cấp"},
		{"muahang", map[string]any{"lineIds": []any{"L9"}, "dxGiam": 5.0}, "Không tìm thấy dòng nào"},
		{"muahang", map[string]any{"projectCode": "DA-X", "ncc": "Đông Á", "dxGiam": 5.0}, "Chỉ đề xuất sửa được dự án đang mở"},
		{"boc", map[string]any{"ncc": "Đông Á", "dxGiam": 5.0}, "Mở tab Mua hàng"},
	} {
		out, cards := mhRun(s, c.tab, "proposePurchaseProposal", c.args)
		if !strings.Contains(out, `"error"`) || !strings.Contains(out, c.want) || cards != "[]" {
			t.Errorf("%v: muốn lỗi %q, được %s / %s", c.args, c.want, out, cards)
		}
	}
}

// Quyền: thiếu Sửa Mua hàng -> không gửi công cụ, gọi thì lỗi; % thuộc nhóm von bị ẩn hoặc cột bị bỏ -> lỗi, không lộ số.
func TestProposePurchaseProposalAccess(t *testing.T) {
	acc := &fakeAccess{noAct: map[string]bool{"muahang/edit": true}}
	s := newSvcView(nil, acc, mhData(), muaView())
	ts, err := s.toolsFor(ctxCo(), &turn{s: s, a: staff, tab: "muahang"}, "muahang")
	if err != nil {
		t.Fatal(err)
	}
	if n := toolNamesOf(ts); strings.Contains(n, "proposePurchaseProposal") || strings.Contains(n, "proposeOrderStatus") {
		t.Errorf("không có quyền Sửa mà vẫn gửi công cụ: %s", n)
	}
	for _, tool := range []string{"proposePurchaseProposal", "proposeOrderStatus"} {
		out, cards := mhRun(s, "muahang", tool, map[string]any{"ncc": "Đông Á", "dxGiam": 5.0, "codes": []any{"PO-2"}, "trangThai": "Đã đặt hàng"})
		muaWant(t, out, "Bạn không có quyền Sửa ở QS > Mua hàng")
		if cards != "[]" {
			t.Errorf("%s: không được có thẻ: %s", tool, cards)
		}
	}
	s2 := newSvcView(nil, &fakeAccess{}, mhData(), muaView())
	ts, _ = s2.toolsFor(ctxCo(), &turn{s: s2, a: staff, tab: "muahang"}, "muahang")
	if n := toolNamesOf(ts); !strings.Contains(n, "proposePurchaseProposal") || !strings.Contains(n, "proposeOrderStatus") {
		t.Errorf("có quyền Sửa mà không gửi công cụ: %s", n)
	}
	ts, _ = s2.toolsFor(ctxCo(), &turn{s: s2, a: staff, tab: "boc"}, "boc")
	if strings.Contains(toolNamesOf(ts), "proposePurchaseProposal") {
		t.Errorf("công cụ Mua hàng chỉ gửi khi đang mở tab Mua hàng")
	}
	for name, acc := range map[string]*fakeAccess{
		"von":        {hidden: map[string]bool{"von": true}},
		"dxGiam":     {denied: map[string]bool{"muahang/dxGiam": true}},
		"giamGiaNcc": {denied: map[string]bool{"muahang/giamGiaNcc": true}},
	} {
		s := newSvcView(nil, acc, mhData(), muaView())
		for _, k := range []string{"dxGiam", "giamGiaNcc"} {
			out, cards := mhRun(s, "muahang", "proposePurchaseProposal", map[string]any{"ncc": "Đông Á", k: 5.0})
			if name != "von" && name != k {
				muaWant(t, out, `"deXuat"`)
				continue
			}
			muaWant(t, out, "Bạn không được sửa cột")
			if cards != "[]" || strings.Contains(out, "777777") {
				t.Errorf("%s / %s: không được đề xuất: %s %s", name, k, out, cards)
			}
		}
	}
	for _, k := range []string{"ngayCanDat", "tienDo"} {
		s := newSvcView(nil, &fakeAccess{denied: map[string]bool{"muahang/" + k: true}}, mhData(), muaView())
		out, _ := mhRun(s, "muahang", "proposePurchaseProposal", map[string]any{"ncc": "Đông Á", "ngayCanDat": "2026-12-30", "tienDo": "Đã đặt"})
		muaWant(t, out, "Bạn không được sửa cột")
	}
}

// Dòng bị ẩn giá theo người tạo: không đề xuất sửa %, vẫn đề xuất được tiến độ hàng.
func TestProposePurchaseProposalOwnerHidden(t *testing.T) {
	d := mhData()
	d.lines["DA-1"][1].(*omap.Map).Set("_an", []any{"donGiaVon"})
	s := newSvcView(nil, &fakeAccess{}, d, muaView())
	out, cards := mhRun(s, "muahang", "proposePurchaseProposal", map[string]any{"ncc": "Đông Á", "giamGiaNcc": 3.0})
	muaWant(t, out, `"soDong":1`, "Dòng 2 bị ẩn giá theo người tạo nên bỏ qua")
	muaWant(t, cards, `"lineId":"L3"`)
	muaDeny(t, cards, `"lineId":"L2"`)
	out, _ = mhRun(s, "muahang", "proposePurchaseProposal", map[string]any{"lineIds": []any{"L2"}, "giamGiaNcc": 3.0})
	muaWant(t, out, `"error"`, "bị ẩn giá theo người tạo")
	_, cards = mhRun(s, "muahang", "proposePurchaseProposal", map[string]any{"lineIds": []any{"L2"}, "tienDo": "Đang giao"})
	muaWant(t, cards, `"lineId":"L2"`, `"set":{"tienDo":"Đang giao"}`)
}

func TestProposeOrderStatus(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{}, mhData(), muaView())
	out, cards := mhRun(s, "muahang", "proposeOrderStatus", map[string]any{"codes": []any{"PO-1", "po-2", "PO-9"}, "trangThai": "Đã đặt hàng"})
	muaWant(t, out, `"soDong":1`, "Đơn PO-1 đang Chờ duyệt, phải ở Đã duyệt", "Không tìm thấy đơn PO-9")
	muaWant(t, cards, `"nhom":"mh","thaoTac":"doiTrangThai","tieuDe":"Chuyển 1 đơn sang Đã đặt hàng"`, `"nguyHiem":true`,
		`"doiTuong":[{"ten":"Toto","ma":"PO-2","id":"t1","chiTiet":""}]`, `"thucThi":{"maDA":"DA-1","orders":[{"maDon":"PO-2","truoc":"Đã duyệt","sau":"Đã đặt hàng","tid":"t1"}]}`)
	muaDeny(t, out+cards, "777777", "0909123456", "1555554")
	for _, c := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"codes": []any{"PO-2"}, "trangThai": "Đã nhận hàng"}, "phải ở Đã đặt hàng"},
		{map[string]any{"codes": []any{"PO-2"}, "trangThai": "Từ chối"}, "Chỉ chuyển được sang"},
		{map[string]any{"codes": []any{}, "trangThai": "Đã đặt hàng"}, "Thiếu mã đơn"},
		{map[string]any{"codes": []any{"PO-9"}, "trangThai": "Đã đặt hàng"}, "Không tìm thấy đơn PO-9"},
	} {
		out, cards := mhRun(s, "muahang", "proposeOrderStatus", c.args)
		if !strings.Contains(out, `"error"`) || !strings.Contains(out, c.want) || cards != "[]" {
			t.Errorf("%v: muốn lỗi %q, được %s / %s", c.args, c.want, out, cards)
		}
	}
	// khối Đơn đã gửi bị bỏ xem: không đọc đơn
	v := muaView()
	s = newSvcView(nil, &fakeAccess{denied: map[string]bool{"muahang/orders": true}}, mhData(), v)
	out, _ = mhRun(s, "muahang", "proposeOrderStatus", map[string]any{"codes": []any{"PO-2"}, "trangThai": "Đã đặt hàng"})
	muaWant(t, out, muaNoOrders)
	if len(v.calls) != 0 {
		t.Errorf("không được đọc đơn: %v", v.calls)
	}
}
