package assistant

import (
	"fmt"
	"strings"
	"testing"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func cardSP(id, ma, ten, muc, nganh string, da bool, extra ...any) *omap.Map {
	args := []any{
		"recordId", id, "ma", ma, "ten", ten, "muc", muc, "nganh", nganh,
		"hangMuc", "Đèn downlight", "thuongHieu", "Philips", "ncc", "NCC A", "dvt", "Cái",
		"hinhAnh", "https://cdn.dezon.vn/" + ma + ".png",
		"congSuat", "9W", "nhietDo", "3000K", "gocChieu", "36°", "kichThuocVS", "Ø90", "mauSac", "Trắng", "baoHanh", "2 năm",
		"moTa", "Mô tả sản phẩm " + ma + " gọi 0909123456",
		"giaBanLe", bait, "ckDaiLy", 10.0, "donGiaVon", 699999.0, "daDuyet", da,
	}
	args = append(args, extra...)
	return omap.Of(args...)
}

func TestSearchProductsReturnsCardsWithoutLeakingToGemini(t *testing.T) {
	d := newData()
	d.products = []any{
		cardSP("101", "D-101", "Đèn âm trần 9W", "Thiết bị đèn", "den", true),
		cardSP("102", "D-102", "Đèn âm trần 12W", "Thiết bị đèn", "den", false, "spChung", true),
	}
	ai := &fakeAI{script: []*gemini.Reply{
		calls(call("searchProducts", map[string]any{"q": "đèn âm trần"})),
		say("Tìm thấy 2 đèn âm trần.\n[[CHON: sp:101, sp:102]]"),
	}}
	s := newSvc(ai, &fakeAccess{}, d)
	r, err := s.Chat(ctxCo(), staff, omap.Of("tab", "sanpham", "messages", []any{omap.Of("role", "user", "text", "tìm đèn âm trần")}))
	if err != nil {
		t.Fatal(err)
	}
	keys := r.Keys()
	if len(keys) < 2 || keys[len(keys)-1] != "proposals" || keys[len(keys)-2] != "products" {
		t.Fatalf("products phải đứng ngay trước proposals: %v", keys)
	}
	cards := jsval.AsArray(r.Val("products"))
	if len(cards) != 2 {
		t.Fatalf("muốn 2 thẻ, nhận %d", len(cards))
	}
	out, _ := omap.MarshalString(cards)
	for _, want := range []string{
		`"key":"101"`, `"recordId":"101"`, `"ma":"D-101"`, `"hinhAnh":"https://cdn.dezon.vn/D-101.png"`,
		`"maHangMuc":"3.2.6.1"`, `"deMuc":"3.2.6.1 Thiết bị đèn"`, `"thongSo":["9W","3000K","36°","Ø90"]`,
		`"giaBanLe":777777`, `"ckDaiLy":10`, `"giaDaiLy":699999`, `"spChung":true`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("thiếu %s trong thẻ:\n%s", want, out)
		}
	}
	// hình ảnh KHÔNG được gửi sang Gemini
	if strings.Contains(ai.allHist(), "hinhAnh") || strings.Contains(ai.allHist(), "cdn.dezon.vn") {
		t.Errorf("lộ hinhAnh sang Gemini:\n%s", ai.allHist())
	}
}

func TestProductDetailCardsAndPriority(t *testing.T) {
	d := newData()
	d.products = []any{
		cardSP("201", "SP-201", "Đèn rọi 15W", "Thiết bị đèn", "den", true),
		cardSP("202", "SP-202", "Đèn rọi 20W", "Thiết bị đèn", "den", true),
	}
	v := pdView()
	v.combo = map[string][]any{"201": {omap.Of("ma", "DAY-1", "ten", "Dây nguồn")}}
	v.bienThe = map[string][]any{"201": {
		omap.Of("ma", "SP-201B", "ten", "Đèn rọi 15W đen"),
		omap.Of("ma", "SP-201C", "ten", "Đèn rọi 15W vàng"),
	}}
	// vòng 1 gọi searchProducts (2 thẻ), vòng 2 gọi productDetail (1 thẻ chi tiết) -> phải ưu tiên thẻ chi tiết
	ai := &fakeAI{script: []*gemini.Reply{
		calls(call("searchProducts", map[string]any{"q": "đèn rọi"})),
		calls(call("productDetail", map[string]any{"ma": "sp:201"})),
		say("Chi tiết Đèn rọi 15W."),
	}}
	s := newSvcView(ai, &fakeAccess{}, d, v)
	r, err := s.Chat(ctxCo(), staff, omap.Of("tab", "dash", "messages", []any{omap.Of("role", "user", "text", "cho xem đèn rọi 15W")}))
	if err != nil {
		t.Fatal(err)
	}
	cards := jsval.AsArray(r.Val("products"))
	if len(cards) != 1 {
		t.Fatalf("phải ưu tiên detailCards (1 thẻ), nhận %d", len(cards))
	}
	out, _ := omap.MarshalString(cards[0])
	for _, want := range []string{`"key":"201"`, `"detail":true`, `"comboN":1`, `"bienTheN":2`, `(đã ẩn số)`} {
		if !strings.Contains(out, want) {
			t.Errorf("thẻ detail thiếu %s:\n%s", want, out)
		}
	}
	if strings.Contains(out, "0909123456") {
		t.Errorf("chưa che SĐT trong moTa thẻ detail: %s", out)
	}
}

func TestProductDetailCandidatesAndNilProductInfo(t *testing.T) {
	d := newData()
	d.products = []any{
		cardSP("301", "DUP-1", "Đèn trùng 9W", "Thiết bị đèn", "den", true),
		cardSP("302", "DUP-1", "Đèn trùng 12W", "Thiết bị đèn", "den", false),
	}
	// nhiều sản phẩm khớp -> trả 2 thẻ ứng viên với key phân biệt
	s := newSvcView(nil, &fakeAccess{}, d, pdView())
	tn := &turn{a: staff}
	if _, err := s.runTool(ctxCo(), tn, call("productDetail", map[string]any{"ma": "DUP-1"})); err != nil {
		t.Fatal(err)
	}
	cards := tn.prodCards()
	if len(cards) != 2 {
		t.Fatalf("muốn 2 thẻ ứng viên, nhận %d", len(cards))
	}
	out, _ := omap.MarshalString(cards)
	if !strings.Contains(out, `"key":"301"`) || !strings.Contains(out, `"key":"302"`) || strings.Contains(out, `"detail":true`) {
		t.Errorf("thẻ ứng viên sai: %s", out)
	}
	// productInfo nil: vẫn sinh thẻ detail (comboN/bienTheN không có)
	d2 := newData()
	d2.products = []any{cardSP("401", "ONLY-1", "Đèn đơn", "Thiết bị đèn", "den", true)}
	s2 := newSvcView(nil, &fakeAccess{}, d2, nil)
	s2.productInfo = nil
	tn2 := &turn{a: staff}
	if _, err := s2.runTool(ctxCo(), tn2, call("productDetail", map[string]any{"ma": "ONLY-1"})); err != nil {
		t.Fatal(err)
	}
	cards2 := tn2.prodCards()
	if len(cards2) != 1 || cards2[0].(*omap.Map).Val("detail") != true {
		t.Fatalf("productInfo nil phải vẫn trả detail card: %v", cards2)
	}
}

func TestProductDetailShownAcrossTabsRespectingPerm(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{}, newData(), pdView())
	for _, tab := range []string{"dash", "duan", "muahang", "sanpham", "boc", "export"} {
		ts, err := s.toolsFor(ctxCo(), &turn{a: staff}, tab)
		if err != nil {
			t.Fatal(err)
		}
		if !contains(strings.Split(toolNamesOf(ts), ","), "productDetail") {
			t.Errorf("tab %q: phải có productDetail khi có quyền sanpham", tab)
		}
	}
	// không có quyền sanpham -> không gửi productDetail ở bất kỳ tab nào
	sNo := newSvcView(nil, &fakeAccess{noTab: map[string]bool{"sanpham": true}}, newData(), pdView())
	for _, tab := range []string{"dash", "duan", "boc"} {
		ts, err := sNo.toolsFor(ctxCo(), &turn{a: staff}, tab)
		if err != nil {
			t.Fatal(err)
		}
		if contains(strings.Split(toolNamesOf(ts), ","), "productDetail") {
			t.Errorf("tab %q: không được gửi productDetail khi thiếu quyền sanpham", tab)
		}
	}
}

func TestProductCardPermissionsAndRowHidden(t *testing.T) {
	d := newData()
	d.products = []any{
		cardSP("501", "SEC-1", "Đèn bảo mật", "Thiết bị đèn", "den", true),
		cardSP("502", "ROW-1", "Đèn ẩn dòng", "Thiết bị đèn", "den", false,
			"_an", []any{"giaBanLe", "donGiaVon", "hinhAnh", "ma", "daDuyet", "congSuat"}),
	}
	// ẩn von + giaNCC + các mục nhỏ thumb/ma_sp/duyet/thongSo/combo/variants
	acc := &fakeAccess{
		hidden: map[string]bool{"von": true, "giaNCC": true},
		denied: map[string]bool{
			"sanpham/thumb":    true,
			"sanpham/ma_sp":    true,
			"sanpham/duyet":    true,
			"sanpham/thongSo":  true,
			"sanpham/combo":    true,
			"sanpham/variants": true,
		},
	}
	v := pdView()
	v.combo = map[string][]any{"501": {omap.Of("ma", "DAY-1", "ten", "Dây nguồn")}}
	v.bienThe = map[string][]any{"501": {omap.Of("ma", "SEC-1B", "ten", "Biến thể")}}
	ai := &fakeAI{script: []*gemini.Reply{
		calls(call("productDetail", map[string]any{"ma": "sp:501"})),
		say("Đã ẩn đúng quyền."),
	}}
	s := newSvcView(ai, acc, d, v)
	r, err := s.Chat(ctxCo(), staff, omap.Of("tab", "sanpham", "messages", []any{omap.Of("role", "user", "text", "xem SEC-1")}))
	if err != nil {
		t.Fatal(err)
	}
	out, _ := omap.MarshalString(r.Val("products"))
	for _, bad := range []string{"777777", "699999", "giaBanLe", "ckDaiLy", "giaDaiLy", "hinhAnh", "SEC-1", "daDuyet", "thongSo", "comboN", "bienTheN"} {
		if strings.Contains(out, bad) {
			t.Errorf("lộ trường bị ẩn %q trong thẻ:\n%s", bad, out)
		}
	}
	// chỉ ẩn giaNCC (giá bán lẻ ẩn, giá đại lý vẫn còn) -> không được lộ ckDaiLy
	accGia := &fakeAccess{hidden: map[string]bool{"giaNCC": true}}
	sGia := newSvcView(nil, accGia, d, pdView())
	tn := &turn{a: staff, hid: hideSet{gia: true}}
	if _, err := sGia.runTool(ctxCo(), tn, call("productDetail", map[string]any{"ma": "sp:501"})); err != nil {
		t.Fatal(err)
	}
	outGia, _ := omap.MarshalString(tn.prodCards())
	if strings.Contains(outGia, "giaBanLe") || strings.Contains(outGia, "ckDaiLy") || !strings.Contains(outGia, `"giaDaiLy":699999`) {
		t.Errorf("ẩn giaNCC sai: %s", outGia)
	}
	// _an theo dòng
	sFull := newSvcView(nil, &fakeAccess{}, d, pdView())
	tnRow := &turn{a: staff}
	if _, err := sFull.runTool(ctxCo(), tnRow, call("searchProducts", map[string]any{"q": "ROW-1"})); err != nil {
		t.Fatal(err)
	}
	// tìm theo mã bị ẩn sẽ không khớp -> tìm theo tên
	tnRow = &turn{a: staff}
	if _, err := sFull.runTool(ctxCo(), tnRow, call("searchProducts", map[string]any{"q": "Đèn ẩn dòng"})); err != nil {
		t.Fatal(err)
	}
	outRow, _ := omap.MarshalString(tnRow.prodCards())
	for _, bad := range []string{"777777", "699999", "hinhAnh", "ROW-1", "daDuyet", "9W"} {
		if strings.Contains(outRow, bad) {
			t.Errorf("lộ trường _an %q trong thẻ:\n%s", bad, outRow)
		}
	}
}

func TestNoProductsKeyWhenNotSearchingProducts(t *testing.T) {
	ai := &fakeAI{script: []*gemini.Reply{
		calls(call("productStats", nil)),
		say("Có 8 sản phẩm."),
	}}
	r, err := newSvc(ai, &fakeAccess{}, spData()).Chat(ctxCo(), staff, ask("có bao nhiêu sản phẩm?"))
	if err != nil {
		t.Fatal(err)
	}
	if r.Has("products") {
		t.Errorf("productStats không được gắn khoá products: %v", r.Keys())
	}
}

func TestProductCardsLimitAndDedup(t *testing.T) {
	d := newData()
	d.products = nil
	for i := 1; i <= 15; i++ {
		d.products = append(d.products, cardSP(fmt.Sprint(i), fmt.Sprintf("SP-%02d", i), fmt.Sprintf("Đèn số %d", i), "Thiết bị đèn", "den", true))
	}
	s := newSvc(nil, &fakeAccess{}, d)
	tn := &turn{a: staff}
	if _, err := s.runTool(ctxCo(), tn, call("searchProducts", map[string]any{"q": "Đèn số", "limit": 20.0})); err != nil {
		t.Fatal(err)
	}
	if _, err := s.runTool(ctxCo(), tn, call("searchProducts", map[string]any{"q": "Đèn số 1", "limit": 5.0})); err != nil {
		t.Fatal(err)
	}
	if n := len(tn.prodCards()); n != 0 {
		t.Fatalf("chưa chọn thì không hiện thẻ, nhận %d", n)
	}
	var ks []string
	for i := 1; i <= 15; i++ {
		ks = append(ks, fmt.Sprintf("sp:%d", i), fmt.Sprintf("sp:%d", i))
	}
	tn.takePicks("Xong [[CHON: " + strings.Join(ks, ", ") + "]]")
	if n := len(tn.prodCards()); n != maxProdCards {
		t.Fatalf("muốn tối đa %d thẻ không trùng, nhận %d", maxProdCards, n)
	}
}
