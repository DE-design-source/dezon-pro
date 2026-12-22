package assistant

import (
	"strings"
	"testing"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func TestCompareProductsPriorityAndPermissions(t *testing.T) {
	d := newData()
	d.products = []any{
		cardSP("1", "SP-A", "Đèn âm trần cũ 7W", "Thiết bị đèn", "den", true),
		cardSP("2", "SP-B", "Đèn âm trần Pro 12W", "Thiết bị đèn", "den", true),
		cardSP("3", "SP-C", "Đèn âm trần Ultra 15W", "Thiết bị đèn", "den", true),
	}
	ai := &fakeAI{script: []*gemini.Reply{
		calls(call("productDetail", map[string]any{"ma": "sp:1"})),
		calls(call("compareProducts", map[string]any{
			"hienTai": "sp:1",
			"thayThe": []any{
				map[string]any{"ma": "sp:2", "lyDo": "Sáng hơn, CRI cao hơn"},
				map[string]any{"ma": "sp:3", "lyDo": "Bảo hành dài hơn"},
			},
		})),
		say("Đề xuất thay bằng SP-B hoặc SP-C."),
	}}
	s := newSvcView(ai, &fakeAccess{}, d, pdView())
	r, err := s.Chat(ctxCo(), staff, omap.Of("tab", "boc", "messages", []any{omap.Of("role", "user", "text", "tìm đèn tốt hơn thay SP-A")}))
	if err != nil {
		t.Fatal(err)
	}
	cards := jsval.AsArray(r.Val("products"))
	if len(cards) != 3 {
		t.Fatalf("compareProducts phải ưu tiên hơn detailCards và trả 3 thẻ, nhận %d", len(cards))
	}
	c0, c1, c2 := jsval.AsMap(cards[0]), jsval.AsMap(cards[1]), jsval.AsMap(cards[2])
	if c0.Val("vaiTro") != "hienTai" || c0.Val("key") != "1" {
		t.Errorf("thẻ đầu phải là SP hiện tại: %s", mustJSON(c0))
	}
	if c1.Val("vaiTro") != "thayThe" || c1.Val("key") != "2" || c1.Val("lyDo") != "Sáng hơn, CRI cao hơn" {
		t.Errorf("thẻ thứ 2 sai: %s", mustJSON(c1))
	}
	if c2.Val("vaiTro") != "thayThe" || c2.Val("key") != "3" || jsval.ToNumber(c2.Val("thuTu")) != 2 {
		t.Errorf("thẻ thứ 3 sai: %s", mustJSON(c2))
	}
	if strings.Contains(ai.allHist(), "hinhAnh") || strings.Contains(ai.allHist(), "cdn.dezon.vn") {
		t.Errorf("không được lộ hinhAnh sang Gemini: %s", ai.allHist())
	}

	// Quyền ẩn giá & thongSo: thẻ so sánh không lộ
	acc := &fakeAccess{
		hidden: map[string]bool{"von": true, "giaNCC": true},
		denied: map[string]bool{"sanpham/thongSo": true, "sanpham/thumb": true},
	}
	sHid := newSvcView(nil, acc, d, pdView())
	tn := &turn{s: sHid, a: staff, tab: "boc", hid: hideSet{von: true, gia: true}}
	if _, err := sHid.runTool(ctxCo(), tn, call("compareProducts", map[string]any{
		"hienTai": "sp:1",
		"thayThe": []any{map[string]any{"ma": "sp:2", "lyDo": "Tốt hơn"}},
	})); err != nil {
		t.Fatal(err)
	}
	out := mustJSON(tn.prodCards())
	for _, bad := range []string{"777777", "699999", "giaBanLe", "giaDaiLy", "ckDaiLy", "hinhAnh", "thongSo"} {
		if strings.Contains(out, bad) {
			t.Errorf("compareProducts lộ trường bị ẩn %q: %s", bad, out)
		}
	}
}

func TestProposeReplaceProductWorkflowAndGuards(t *testing.T) {
	d := newData()
	d.lines["DA-1"] = []any{
		omap.Of("lineId", "L1", "maDA", "DA-1", "stt", 1.0, "nhom", "3.2.6.1", "tang", "Tầng 1", "khuVuc", "Phòng khách",
			"maSP", "SP-A", "ten", "Đèn cũ 7W", "thuongHieu", "OldBrand", "dvt", "Cái", "soLuong", 10.0,
			"donGiaVon", bait, "donGiaBan", bait, "extra", omap.Of("spId", "1")),
		omap.Of("lineId", "L2", "maDA", "DA-1", "stt", 2.0, "nhom", "3.2.6.1", "tang", "Tầng 1",
			"maSP", "SP-X", "ten", "Dòng ẩn giá", "soLuong", 5.0, "_an", []any{"donGiaBan"}),
	}
	d.products = []any{
		cardSP("1", "SP-A", "Đèn cũ 7W", "Thiết bị đèn", "den", true),
		cardSP("2", "SP-B", "Đèn mới Pro 12W", "Thiết bị đèn", "den", true),
		cardSP("3", "SP-U", "Đèn chưa duyệt", "Thiết bị đèn", "den", false),
		cardSP("4", "SP-H", "Đèn kho chung ẩn", "Thiết bị đèn", "den", true, "spChung", true),
	}
	s := newSvcView(nil, &fakeAccess{}, d, &fakeView{})
	s.share = &fakeShare{sh: mkTestShare()}

	// 1. Tạo thành công 1 thẻ thay thế gộp cho L1 (ẩn giá vẫn không rò số mồi)
	tn := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1", hid: hideSet{von: true, gia: true, pt: true}}
	res, err := s.runTool(ctxCo(), tn, call("proposeReplaceProduct", map[string]any{
		"projectCode": "DA-1",
		"lineIds":     []any{"L1", "L2"},
		"maMoi":       "sp:2",
		"lyDo":        "CRI 95, bền hơn",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(mustJSON(res), "error") {
		t.Fatalf("phải tạo thẻ thay thế thành công: %s", mustJSON(res))
	}
	cards := tn.propCards()
	if len(cards) != 1 {
		t.Fatalf("phải ra đúng 1 thẻ thay thế gộp, nhận %d", len(cards))
	}
	card := jsval.AsMap(cards[0])
	if card.Val("nhom") != "boc" || card.Val("thaoTac") != "thayThe" || jsval.ToNumber(card.Val("soDong")) != 1 {
		t.Errorf("thẻ sai: %s", mustJSON(card))
	}
	cardJSON := mustJSON(card)
	if !strings.Contains(cardJSON, "bị ẩn giá theo người tạo nên không thay thế được") {
		t.Errorf("phải cảnh báo bỏ qua dòng L2 bị ẩn giá: %s", cardJSON)
	}
	for _, bad := range []string{"777777", "699999", "giaBanLe", "donGiaBan", "donGiaVon", "ckDaiLy", "chietKhau"} {
		if strings.Contains(cardJSON, bad) {
			t.Errorf("thẻ boc.thayThe rò trường giá %q: %s", bad, cardJSON)
		}
	}

	// 2. SP B chưa duyệt bị chặn
	unapproved := runView(s, staff, "boc", "DA-1", "proposeReplaceProduct", map[string]any{"lineIds": []any{"L1"}, "maMoi": "sp:3"})
	if !strings.Contains(unapproved, "chưa được duyệt") {
		t.Errorf("SP chưa duyệt phải bị chặn: %s", unapproved)
	}

	// 3. SP B kho chung Dezon khi Share == nil (fail-closed) bị chặn
	sNoShare := newSvcView(nil, &fakeAccess{}, d, &fakeView{})
	hidRes := runView(sNoShare, staff, "boc", "DA-1", "proposeReplaceProduct", map[string]any{"lineIds": []any{"L1"}, "maMoi": "sp:4"})
	if !strings.Contains(hidRes, `"error":`) {
		t.Errorf("SP spChung khi Share nil phải bị chặn: %s", hidRes)
	}

	// 4. Thiếu quyền delete bị chặn
	sNoDel := newSvcView(nil, &fakeAccess{noAct: map[string]bool{"*/delete": true}}, d, &fakeView{})
	noDelRes := runView(sNoDel, staff, "boc", "DA-1", "proposeReplaceProduct", map[string]any{"lineIds": []any{"L1"}, "maMoi": "sp:2"})
	if !strings.Contains(noDelRes, "Bạn không có quyền Xoá") {
		t.Errorf("thiếu quyền delete phải bị chặn: %s", noDelRes)
	}

	// 5. Dự án chia sẻ Dezon (dungChung: true) bị chặn
	d.projects[0].(*omap.Map).Set("dungChung", true)
	sharedRes := runView(s, staff, "boc", "DA-1", "proposeReplaceProduct", map[string]any{"lineIds": []any{"L1"}, "maMoi": "sp:2"})
	if !strings.Contains(sharedRes, `"error":`) {
		t.Errorf("dự án chia sẻ Dezon phải bị chặn: %s", sharedRes)
	}
}
