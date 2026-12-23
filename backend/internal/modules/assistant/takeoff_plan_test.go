package assistant

import (
	"context"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type fakeShare struct {
	sh  *contracts.DezonShare
	err error
}

func (f *fakeShare) ShareOf(ctx context.Context) (*contracts.DezonShare, error) {
	return f.sh, f.err
}

func mkTestSP(id float64, ma, ten, muc, nganh, th, dvt string, giaBanLe, ck, donGiaVon, donGiaBan float64, approved, spChung bool) *omap.Map {
	return omap.Of(
		"recordId", id,
		"ma", ma,
		"ten", ten,
		"muc", muc,
		"nganh", nganh,
		"hangMuc", muc,
		"thuongHieu", th,
		"dvt", dvt,
		"giaBanLe", giaBanLe,
		"ckDaiLy", ck,
		"donGiaVon", donGiaVon,
		"donGiaBan", donGiaBan,
		"daDuyet", approved,
		"spChung", spChung,
	)
}

func mkPlanData() *fakeData {
	d := newData()
	d.products = []any{
		mkTestSP(101, "DEN-RE", "Đèn âm trần cơ bản", "Thiết bị đèn", "den", "Rạng Đông", "Cái", 100000, 10, 90000, 90000, true, false),
		mkTestSP(102, "DEN-MID", "Đèn âm trần tiêu chuẩn", "Thiết bị đèn", "den", "Philips", "Cái", 300000, 15, 255000, 255000, true, false),
		mkTestSP(103, "DEN-CAO", "Đèn âm trần cao cấp", "Thiết bị đèn", "den", "Panasonic", "Cái", 800000, 20, 640000, 640000, true, false),
		mkTestSP(104, "DEN-DUP", "Đèn âm trần trùng mã chưa duyệt", "Thiết bị đèn", "den", "Philips", "Cái", 200000, 10, 180000, 180000, false, false),
		mkTestSP(105, "DEN-DUP", "Đèn âm trần trùng mã đã duyệt", "Thiết bị đèn", "den", "Philips", "Cái", 250000, 10, 225000, 225000, true, false),
		mkTestSP(106, "DEN-CHUNG-HID", "Đèn kho chung bị ẩn", "Thiết bị đèn", "den", "HiddenBrand", "Cái", 400000, 10, 360000, 360000, true, true),
		mkTestSP(107, "DEN-CHUNG-VIEW", "Đèn kho chung chỉ xem", "Thiết bị đèn", "den", "ViewBrand", "Cái", 450000, 10, 405000, 405000, true, true),
		mkTestSP(108, "DEN-CHUNG-PRICE", "Đèn kho chung có giá", "Thiết bị đèn", "den", "PriceBrand", "Cái", 500000, 10, 450000, 450000, true, true),
		mkTestSP(109, "DEN-RIENG-HID", "Đèn riêng cùng thương hiệu HiddenBrand", "Thiết bị đèn", "den", "HiddenBrand", "Cái", 350000, 10, 315000, 315000, true, false),
		mkTestSP(110, "VS-01", "Bồn cầu 1 khối", "Thiết bị vệ sinh", "vs", "TOTO", "Bộ", 5000000, 15, 4250000, 4250000, true, false),
		mkTestSP(111, "GACH-01", "Gạch lát nền 60x60", "Ốp lát", "gach", "Viglacera", "m2", 250000, 10, 225000, 225000, true, false),
		mkTestSP(112, "DEN-FALLBACK", "Đèn không có giá niêm yết", "Thiết bị đèn", "den", "Rạng Đông", "Cái", 0, 0, 150000, 200000, true, false),
	}
	return d
}

func mkTestShare() *contracts.DezonShare {
	return &contracts.DezonShare{
		BrandDefault: "price",
		BrandLevels:  map[string]string{},
		BrandNoi: map[string]contracts.PlaceLevels{
			"boc": {
				Default: "price",
				Levels: map[string]string{
					"HiddenBrand": "hidden",
					"ViewBrand":   "view",
					"PriceBrand":  "price",
				},
			},
		},
	}
}

func TestSpLinePriceMatchesGiaDongTuSP(t *testing.T) {
	ctx := ctxCo()
	d := mkPlanData()
	s := newSvcView(nil, &fakeAccess{}, d, &fakeView{})
	s.share = &fakeShare{sh: mkTestShare()}
	tn := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1"}
	tn.init(s)

	// Có giaBanLe: donGiaVon = donGiaBan = giaBanLe, chietKhau = ckDaiLy
	lp, ok := spLinePrice(ctx, tn, d.products[0].(*omap.Map), d.products)
	if !ok || lp.donGiaVon != 100000 || lp.donGiaBan != 100000 || lp.chietKhau != 10 {
		t.Fatalf("nhánh giaBanLe: ok=%v %+v", ok, lp)
	}
	// SP rút gọn không có giaBanLe -> tra bản ghi đầy đủ theo recordId
	slim := omap.Of("recordId", 102.0, "ma", "DEN-MID", "ten", "Slim", "giaBanLe", 0.0)
	lp, ok = spLinePrice(ctx, tn, slim, d.products)
	if !ok || lp.donGiaVon != 300000 || lp.donGiaBan != 300000 || lp.chietKhau != 15 {
		t.Fatalf("nhánh rút gọn theo recordId: ok=%v %+v", ok, lp)
	}
	// Fallback khi SP đầy đủ cũng không có giaBanLe
	lp, ok = spLinePrice(ctx, tn, d.products[11].(*omap.Map), d.products)
	if !ok || lp.donGiaVon != 150000 || lp.donGiaBan != 200000 || lp.chietKhau != 0 {
		t.Fatalf("nhánh fallback: ok=%v %+v", ok, lp)
	}
	// spChung quyền view -> không trả giá
	if _, ok := spLinePrice(ctx, tn, d.products[6].(*omap.Map), d.products); ok {
		t.Error("SP spChung view không được trả giá")
	}
	// Ẩn _an giaBanLe -> fail-closed
	anSP := d.products[0].(*omap.Map).Clone().Set("_an", []any{"giaBanLe"})
	if _, ok := spLinePrice(ctx, tn, anSP, d.products); ok {
		t.Error("SP có _an giaBanLe phải fail-closed")
	}
	// Ẩn nhóm von: vẫn có giaBanLe / donGiaBan, nhưng chietKhau = 0
	tnVon := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1", hid: hideSet{von: true}}
	tnVon.init(s)
	lp, ok = spLinePrice(ctx, tnVon, d.products[1].(*omap.Map), d.products)
	if !ok || lp.donGiaBan != 300000 || lp.chietKhau != 0 {
		t.Errorf("ẩn von phải xoá chietKhau: ok=%v %+v", ok, lp)
	}
	// Ẩn nhóm giaNCC -> fail-closed
	tnGia := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1", hid: hideSet{gia: true}}
	tnGia.init(s)
	if _, ok := spLinePrice(ctx, tnGia, d.products[0].(*omap.Map), d.products); ok {
		t.Error("ẩn giaNCC phải fail-closed")
	}
}

func TestDezonShareAndApprovalFilters(t *testing.T) {
	ctx := ctxCo()
	d := mkPlanData()
	s := newSvcView(nil, &fakeAccess{}, d, &fakeView{})
	s.share = &fakeShare{sh: mkTestShare()}
	tn := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1"}
	tn.init(s)

	cands, viewOnly, _, err := pickPlanCandidates(ctx, tn, d.products, spDeny{}, nil, "boc", planItemReq{nhom: "3.2.6.1", q: "den"}, "trung_cap")
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, c := range cands {
		ids[c.recordId] = true
	}
	if ids["104"] {
		t.Error("biến thể chưa duyệt (104) trùng mã phải bị loại")
	}
	if ids["106"] {
		t.Error("spChung hidden (106) phải bị loại")
	}
	if ids["107"] {
		t.Error("spChung view (107) không được vào Solver")
	}
	if len(viewOnly) != 1 || viewOnly[0] != "Đèn kho chung chỉ xem" {
		t.Errorf("viewOnly = %v, muốn chứa đèn chỉ xem", viewOnly)
	}
	if !ids["109"] && len(cands) >= 1 {
		// Kiểm riêng HiddenBrand để không bị cắt bởi maxCandidates=5
		c2, _, _, err := pickPlanCandidates(ctx, tn, d.products, spDeny{}, nil, "boc", planItemReq{nhom: "3.2.6.1", thuongHieu: "HiddenBrand"}, "")
		if err != nil {
			t.Fatal(err)
		}
		if len(c2) != 1 || c2[0].recordId != "109" {
			t.Errorf("SP riêng (109) cùng thương hiệu HiddenBrand phải giữ được, spChung (106) bị loại: %+v", c2)
		}
	}

	// Share == nil -> fail-closed: mọi SP spChung bị coi là hidden
	sNil := newSvcView(nil, &fakeAccess{}, d, &fakeView{})
	tnNil := &turn{s: sNil, a: staff, tab: "boc", maDA: "DA-1"}
	tnNil.init(sNil)
	cNil, vNil, _, err := pickPlanCandidates(ctx, tnNil, d.products, spDeny{}, nil, "boc", planItemReq{nhom: "3.2.6.1", thuongHieu: "PriceBrand"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(cNil) != 0 || len(vNil) != 0 {
		t.Errorf("Share == nil phải fail-closed với spChung: c=%+v v=%+v", cNil, vNil)
	}
}

func TestNormQtyByDvt(t *testing.T) {
	if g := normQtyByDvt(3.4, "Cái"); g != 3 {
		t.Errorf("Cái 3.4 -> %v", g)
	}
	if g := normQtyByDvt(0.2, "Bộ"); g != 1 {
		t.Errorf("Bộ 0.2 -> %v", g)
	}
	if g := normQtyByDvt(12.345, "m2"); g != 12.35 {
		t.Errorf("m2 12.345 -> %v", g)
	}
	if g := normQtyByDvt(0, "m"); g != 0.01 {
		t.Errorf("m 0 -> %v", g)
	}
}

func TestDraftStoreIsolationTTLAndCaps(t *testing.T) {
	ds := newDraftStore()
	base := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	ds.save(base, &takeoffDraft{id: "d1", userKey: "1|c1|DA-1", maDA: "DA-1"})
	if ds.get(base, "1|c1|DA-1", "d1") == nil {
		t.Fatal("phải tìm thấy bản nháp đúng chủ")
	}
	for _, other := range []string{"2|c1|DA-1", "1|c2|DA-1", "1|c1|DA-2"} {
		if ds.get(base, other, "d1") != nil {
			t.Errorf("không được đọc bản nháp của khoá %s", other)
		}
	}
	// Sau 59 phút vẫn còn; sau 61 phút hết hạn
	if ds.get(base.Add(59*time.Minute), "1|c1|DA-1", "d1") == nil {
		t.Error("59 phút phải còn hiệu lực")
	}
	if ds.get(base.Add(61*time.Minute), "1|c1|DA-1", "d1") != nil {
		t.Error("61 phút phải hết hạn")
	}
	// Trần 5 bản/người
	for i := 0; i < 7; i++ {
		ds.save(base.Add(time.Duration(i)*time.Second), &takeoffDraft{id: "u" + jsval.ToString(float64(i)), userKey: "9|c1|DA-1"})
	}
	if ds.get(base.Add(10*time.Second), "9|c1|DA-1", "u0") != nil || ds.get(base.Add(10*time.Second), "9|c1|DA-1", "u1") != nil {
		t.Error("2 bản cũ nhất của user phải bị xoá khi vượt trần 5")
	}
	if ds.get(base.Add(10*time.Second), "9|c1|DA-1", "u6") == nil {
		t.Error("bản mới nhất phải còn")
	}
}

func TestSimulateAndProposeBatchWorkflow(t *testing.T) {
	ctx := ctxCo()
	d := mkPlanData()
	d.lines["DA-1"] = []any{} // bắt đầu trống để kiểm số học rõ ràng
	s := newSvcView(nil, &fakeAccess{}, d, &fakeView{})
	s.share = &fakeShare{sh: mkTestShare()}

	// 1. Ẩn giaNCC -> simulateTakeoff báo thiếu quyền xem giá
	tnGia := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1", hid: hideSet{gia: true}}
	resHidRaw, err := s.runTool(ctx, tnGia, call("simulateTakeoff", map[string]any{
		"items": []any{map[string]any{"nhom": "3.2.6.1", "q": "den", "soLuong": 10.0}},
	}))
	if err != nil {
		t.Fatal(err)
	}
	resHid := mustJSON(resHidRaw)
	if !strings.Contains(resHid, `"error":`) || !strings.Contains(resHid, "giá bán lẻ") {
		t.Fatalf("ẩn giaNCC phải bị chặn: %s", resHid)
	}

	// 2. Chạy simulateTakeoff với mục tiêu sau VAT + duTruNgoaiKho (Phần thô 3.1)
	tn := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1"}
	simRaw, err := s.runTool(ctx, tn, call("simulateTakeoff", map[string]any{
		"projectCode": "DA-1",
		"nganSach":    100000000.0,
		"baoGomVAT":   true,
		"items": []any{
			map[string]any{"nhom": "3.2.6.1", "q": "den am tran", "soLuong": 10.0, "tangList": []any{"Tầng 1", "Tầng 2"}},
			map[string]any{"nhom": "3.2.5", "q": "bon cau", "soLuong": 2.0, "tang": "Tầng 1"},
		},
		"duTruNgoaiKho": []any{
			map[string]any{"nhom": "3.1", "ten": "Phần thô dự trù", "soTien": 70000000.0},
		},
		"giaDinh": []any{"Nhà 2 tầng, phong cách hiện đại"},
	}))
	if err != nil {
		t.Fatal(err)
	}
	sim := jsval.AsMap(simRaw)
	draftID := jsval.S(sim.Val("draftId"))
	if draftID == "" {
		t.Fatalf("thiếu draftId: %s", mustJSON(simRaw))
	}
	if jsval.ToNumber(sim.Val("soDong")) != 4 {
		t.Errorf("soDong = %v, muốn 4 (2 tầng đèn + 1 bồn cầu + 1 Phần thô 3.1)", sim.Val("soDong"))
	}
	if jsval.ToNumber(sim.Val("soDongSP")) != 3 || jsval.ToNumber(sim.Val("soDongNgoaiKho")) != 1 {
		t.Errorf("soDongSP=%v soDongNgoaiKho=%v, muốn 3 / 1", sim.Val("soDongSP"), sim.Val("soDongNgoaiKho"))
	}
	if jsval.ToNumber(sim.Val("tongNgoaiKho")) != 70000000 {
		t.Errorf("tongNgoaiKho = %v, muốn 70000000", sim.Val("tongNgoaiKho"))
	}
	if jsval.ToNumber(sim.Val("tongTruocVAT")) != jsval.ToNumber(sim.Val("tongBanLoNhap")) {
		t.Errorf("tongTruocVAT=%v != tongBanLoNhap=%v khi dự án ban đầu trống", sim.Val("tongTruocVAT"), sim.Val("tongBanLoNhap"))
	}
	if jsval.ToNumber(sim.Val("tongDuKien")) != jsval.ToNumber(sim.Val("tongSauVAT")) {
		t.Errorf("tongDuKien=%v phải bằng tongSauVAT=%v (đã gộp Phần thô + VAT chung)", sim.Val("tongDuKien"), sim.Val("tongSauVAT"))
	}
	if strings.Contains(mustJSON(sim), "loiNhuan") || strings.Contains(mustJSON(sim), "tongVon") {
		t.Errorf("simulateTakeoff không được lộ vốn / lãi: %s", mustJSON(sim))
	}

	// 3. Tinh chỉnh qua draftId: giảm 10% + đổi hãng đèn sang Panasonic
	sim2Raw, err := s.runTool(ctx, tn, call("simulateTakeoff", map[string]any{
		"projectCode":    "DA-1",
		"draftId":        draftID,
		"dieuChinhSLPct": -10.0,
		"doiHang":        map[string]any{"nhom": "3.2.6.1", "thuongHieu": "Panasonic"},
	}))
	if err != nil {
		t.Fatal(err)
	}
	if jsval.S(jsval.AsMap(sim2Raw).Val("draftId")) != draftID {
		t.Fatalf("tinh chỉnh phải giữ nguyên draftId: %s", mustJSON(sim2Raw))
	}

	// 4. Tạo thẻ đề xuất lô từ draftId -> offerView gọn (không chứa doiTuong / thucThi / giá)
	propRaw, err := s.runTool(ctx, tn, call("proposeAddProductsBatch", map[string]any{
		"projectCode": "DA-1",
		"draftId":     draftID,
	}))
	if err != nil {
		t.Fatal(err)
	}
	pv := jsval.AsMap(propRaw)
	if pv.Has("error") {
		t.Fatalf("proposeAddProductsBatch trả lỗi: %s", mustJSON(pv))
	}
	if pv.Has("doiTuong") || pv.Has("thucThi") {
		t.Errorf("offerView của themLo phải gọn, không nhồi doiTuong/thucThi: %s", mustJSON(pv))
	}
	cards := tn.propCards()
	if len(cards) != 1 {
		t.Fatalf("phải ra đúng 1 thẻ: %d", len(cards))
	}
	card := cards[0].(*omap.Map)
	if card.Val("thaoTac") != "themLo" || jsval.ToNumber(card.Val("soDong")) != 4 {
		t.Errorf("thẻ sai: %s", mustJSON(card))
	}
	// Kiểm TTL = 60 phút (cho phép sai số nhỏ nếu đồng hồ giả của newSvcView nhích theo mỗi lần gọi)
	if got := int64(jsval.ToNumber(card.Val("hetHan"))) - s.now().UnixMilli(); got < batchPropTTLms-10000 || got > batchPropTTLms {
		t.Errorf("TTL thẻ themLo = %d ms, muốn ~%d ms", got, batchPropTTLms)
	}
	// Kiểm không có trường giá cấm nào trong thucThi / ungVien; item Phần thô 3.1 có mặt với loai="phanTho"
	thucThiStr := mustJSON(card.Val("thucThi"))
	for _, bad := range []string{"giaBanLe", "donGiaBan", "donGiaVon", "ckDaiLy", "chietKhau", "thanhTien"} {
		if strings.Contains(thucThiStr, bad) {
			t.Errorf("thucThi rò trường giá %q: %s", bad, thucThiStr)
		}
	}
	if !strings.Contains(thucThiStr, `"loai":"phanTho"`) || !strings.Contains(thucThiStr, `"nhom":"3.1"`) {
		t.Errorf("thucThi phải chứa item Phần thô 3.1 để áp dụng: %s", thucThiStr)
	}

	// 5. Vượt 50 dòng bị chặn
	many := make([]any, 51)
	for i := range many {
		many[i] = "DEN-RE"
	}
	over := runView(s, staff, "boc", "DA-1", "proposeAddProductsBatch", map[string]any{"maSP": many})
	if !strings.Contains(over, "tối đa 50") {
		t.Errorf("51 dòng phải bị chặn: %s", over)
	}

	// 6. Dự án chia sẻ Dezon (dungChung: true) bị chặn
	d.projects[0].(*omap.Map).Set("dungChung", true)
	shared := runView(s, staff, "boc", "DA-1", "proposeAddProductsBatch", map[string]any{"maSP": []any{"DEN-RE"}})
	if !strings.Contains(shared, `"error":`) {
		t.Errorf("dự án chia sẻ Dezon phải bị chặn: %s", shared)
	}
}

func TestSearchProductsPriceAndBrandFilterFailClosed(t *testing.T) {
	ctx := ctxCo()
	d := mkPlanData()
	s := newSvcView(nil, &fakeAccess{}, d, &fakeView{})
	s.share = &fakeShare{sh: mkTestShare()}

	// Lọc khoảng giá [250k, 500k] trong ngành đèn: DEN-CHUNG-VIEW (450k) phải bị loại fail-closed
	tn := &turn{s: s, a: staff, tab: "sanpham"}
	res, err := s.runTool(ctx, tn, call("searchProducts", map[string]any{"nganh": "den", "giaTu": 250000.0, "giaDen": 500000.0}))
	if err != nil {
		t.Fatal(err)
	}
	out := mustJSON(res)
	if !strings.Contains(out, "DEN-MID") || !strings.Contains(out, "DEN-CHUNG-PRICE") || !strings.Contains(out, "DEN-RIENG-HID") {
		t.Errorf("thiếu SP hợp lệ trong khoảng giá: %s", out)
	}
	if strings.Contains(out, "DEN-CHUNG-VIEW") || strings.Contains(out, "DEN-CHUNG-HID") || strings.Contains(out, "DEN-RE\"") {
		t.Errorf("lọt SP không hợp lệ / chỉ xem khi lọc giá: %s", out)
	}

	// Ẩn giaNCC -> lọc theo khoảng giá phải báo lỗi quyền
	tnHid := &turn{s: s, a: staff, tab: "sanpham", hid: hideSet{gia: true}}
	resHidRaw, err := s.runTool(ctx, tnHid, call("searchProducts", map[string]any{"giaTu": 100000.0}))
	if err != nil {
		t.Fatal(err)
	}
	resHid := mustJSON(resHidRaw)
	if !strings.Contains(resHid, `"error":`) || !strings.Contains(resHid, "giá bán lẻ") {
		t.Errorf("ẩn giaNCC phải chặn lọc khoảng giá: %s", resHid)
	}
}

func TestSimulateTakeoffAnLinesWarning(t *testing.T) {
	ctx := ctxCo()
	d := mkPlanData()
	d.lines["DA-1"] = []any{
		omap.Of("lineId", "L-AN", "nhom", "3.2.6.1", "ten", "Dòng ẩn", "soLuong", 1.0, "donGiaBan", 0.0, "_an", []any{"donGiaBan"}),
	}
	s := newSvcView(nil, &fakeAccess{}, d, &fakeView{})
	s.share = &fakeShare{sh: mkTestShare()}
	tn := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1"}
	resRaw, err := s.runTool(ctx, tn, call("simulateTakeoff", map[string]any{
		"projectCode": "DA-1",
		"nganSach":    5000000.0,
		"items":       []any{map[string]any{"nhom": "3.2.6.1", "q": "den", "soLuong": 2.0}},
	}))
	if err != nil {
		t.Fatal(err)
	}
	res := jsval.AsMap(resRaw)
	if jsval.ToNumber(res.Val("dongCuAnGia")) != 1 || res.Val("infeasible") != true {
		t.Errorf("có dòng cũ ẩn giá phải gắn dongCuAnGia=1 và infeasible=true: %s", mustJSON(res))
	}
}

func TestSimulateAndProposeIncludesDesignAndRoughWork(t *testing.T) {
	ctx := ctxCo()
	d := mkPlanData()
	d.lines["DA-1"] = []any{}
	d.projects[0].(*omap.Map).Set("vat", 10.0)
	s := newSvcView(nil, &fakeAccess{}, d, &fakeView{})
	s.share = &fakeShare{sh: mkTestShare()}
	tn := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1"}

	simRaw, err := s.runTool(ctx, tn, call("simulateTakeoff", map[string]any{
		"projectCode": "DA-1",
		"nganSach":    500000000.0,
		"baoGomVAT":   true,
		"items": []any{
			map[string]any{"nhom": "3.2.6.1", "q": "den am tran", "soLuong": 10.0, "tang": "Tầng 1"},
		},
		"duTruNgoaiKho": []any{
			map[string]any{"nhom": "3.1", "ten": "Thi công phần thô trọn gói", "dvt": "m2", "soLuong": 100.0, "donGia": 3000000.0},
			map[string]any{"nhom": "2.1", "ten": "Thiết kế kiến trúc", "soTien": 100000000.0},
		},
	}))
	if err != nil {
		t.Fatal(err)
	}
	sim := jsval.AsMap(simRaw)
	draftID := jsval.S(sim.Val("draftId"))
	net := jsval.ToNumber(sim.Val("tongTruocVAT"))
	vat := jsval.ToNumber(sim.Val("vat"))
	total := jsval.ToNumber(sim.Val("tongSauVAT"))
	if vat != jsval.Round(net*0.10) || total != net+vat || jsval.ToNumber(sim.Val("tongDuKien")) != total {
		t.Fatalf("tổng VAT sai: net=%v vat=%v total=%v duKien=%v", net, vat, total, sim.Val("tongDuKien"))
	}
	if jsval.ToNumber(sim.Val("tongNgoaiKho")) != 400000000 {
		t.Errorf("tongNgoaiKho = %v, muốn 400000000", sim.Val("tongNgoaiKho"))
	}
	hmJSON := mustJSON(sim.Val("theoHangMuc"))
	for _, code := range []string{`"3.1"`, `"2.1"`, `"3.2.6.1"`} {
		if !strings.Contains(hmJSON, code) {
			t.Errorf("theoHangMuc thiếu %s: %s", code, hmJSON)
		}
	}

	propRaw, err := s.runTool(ctx, tn, call("proposeAddProductsBatch", map[string]any{"projectCode": "DA-1", "draftId": draftID}))
	if err != nil {
		t.Fatal(err)
	}
	if jsval.AsMap(propRaw).Has("error") {
		t.Fatalf("proposeAddProductsBatch lỗi: %s", mustJSON(propRaw))
	}
	card := tn.propCards()[0].(*omap.Map)
	if jsval.ToNumber(card.Val("soDong")) != 3 {
		t.Errorf("soDong = %v, muốn 3", card.Val("soDong"))
	}
	execJSON := mustJSON(card.Val("thucThi"))
	if !strings.Contains(execJSON, `"loai":"phanTho"`) || !strings.Contains(execJSON, `"loai":"tuNhap"`) {
		t.Errorf("thucThi phải có cả phanTho và tuNhap: %s", execJSON)
	}
	if strings.Contains(execJSON, `"duTruNgoaiKho"`) {
		t.Errorf("thucThi.meta không nên nhân đôi duTruNgoaiKho khi đã nằm trong items: %s", execJSON)
	}
}

func TestProposeBatchSkipsHiddenPhanThoCategory(t *testing.T) {
	ctx := ctxCo()
	d := mkPlanData()
	d.lines["DA-1"] = []any{}
	acc := &catAccess{fakeAccess: &fakeAccess{}, hide: map[string]bool{"3.1": true}}
	s := newSvcView(nil, &fakeAccess{}, d, &fakeView{})
	s.access = acc
	s.share = &fakeShare{sh: mkTestShare()}
	tn := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1"}

	simRaw, err := s.runTool(ctx, tn, call("simulateTakeoff", map[string]any{
		"projectCode": "DA-1",
		"duTruNgoaiKho": []any{
			map[string]any{"nhom": "3.1", "ten": "Phần thô bị ẩn", "soTien": 50000000.0},
			map[string]any{"nhom": "2.1", "ten": "Thiết kế kiến trúc", "soTien": 20000000.0},
		},
	}))
	if err != nil {
		t.Fatal(err)
	}
	draftID := jsval.S(jsval.AsMap(simRaw).Val("draftId"))
	if draftID == "" {
		t.Fatalf("draft chỉ gồm Phần thô và Thiết kế phải hợp lệ: %s", mustJSON(simRaw))
	}

	propRaw, err := s.runTool(ctx, tn, call("proposeAddProductsBatch", map[string]any{"projectCode": "DA-1", "draftId": draftID}))
	if err != nil {
		t.Fatal(err)
	}
	if jsval.AsMap(propRaw).Has("error") {
		t.Fatalf("propose lỗi: %s", mustJSON(propRaw))
	}
	card := tn.propCards()[0].(*omap.Map)
	if jsval.ToNumber(card.Val("soDong")) != 1 {
		t.Errorf("soDong = %v, muốn 1 (chỉ Thiết kế 2.1, bỏ 3.1 bị ẩn)", card.Val("soDong"))
	}
	if !strings.Contains(mustJSON(card.Val("canhBao")), "Phần thô") {
		t.Errorf("phải có cảnh báo bỏ qua 3.1: %s", mustJSON(card.Val("canhBao")))
	}
}

func TestSimulateItemsPhanThoFromPriceOrWorkItems(t *testing.T) {
	ctx := ctxCo()
	d := mkPlanData()
	d.lines["DA-1"] = []any{}
	d.works = []any{
		omap.Of("id", "ct-1", "ten", "Xây tường gạch ống 100", "dvt", "m2", "dg", 350000.0, "dgnt", 280000.0, "daDuyet", true),
		omap.Of("id", "ct-2", "ten", "Tô trát ẩn giá", "dvt", "m2", "dg", 120000.0, "daDuyet", true, "_an", []any{"dg"}),
		omap.Of("id", "ct-3", "ten", "Đổ bê tông chưa duyệt", "dvt", "m3", "dg", 1500000.0, "daDuyet", false),
	}
	s := newSvcView(nil, &fakeAccess{}, d, &fakeView{})
	s.workItems = d
	s.share = &fakeShare{sh: mkTestShare()}
	tn := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1"}

	simRaw, err := s.runTool(ctx, tn, call("simulateTakeoff", map[string]any{
		"projectCode": "DA-1",
		"items": []any{
			map[string]any{"nhom": "3.1", "q": "xây tường gạch", "soLuong": 20.0},
			map[string]any{"nhom": "3.1", "ten": "Ép cọc trọn gói", "soTien": 80000000.0},
			map[string]any{"nhom": "3.1", "q": "tô trát ẩn giá", "soLuong": 10.0},
			map[string]any{"nhom": "3.1", "q": "bê tông chưa duyệt", "soLuong": 5.0},
		},
	}))
	if err != nil {
		t.Fatal(err)
	}
	sim := jsval.AsMap(simRaw)
	if jsval.ToNumber(sim.Val("soDong")) != 2 {
		t.Errorf("soDong = %v, muốn 2 (ct-1 đã duyệt + Ép cọc có giá; loại ct-2 ẩn giá và ct-3 chưa duyệt): %s", sim.Val("soDong"), mustJSON(sim))
	}
	if jsval.ToNumber(sim.Val("tongNgoaiKho")) != 87000000 {
		t.Errorf("tongNgoaiKho = %v, muốn 87000000 (20*350000 + 80000000)", sim.Val("tongNgoaiKho"))
	}
	if strings.Contains(mustJSON(sim), "280000") {
		t.Errorf("không được lộ giá nhà thầu dgnt: %s", mustJSON(sim))
	}
}

func TestPickPlanCandidatesNganhCBAndPartialRisk(t *testing.T) {
	ctx := ctxCo()
	d := mkPlanData()
	d.products = append(d.products,
		mkTestSP(201, "CB-01", "Aptomat MCB 2P 32A Panasonic", "CB - tủ điện", "ct", "Panasonic", "Cái", 180000, 10, 162000, 162000, true, false),
		mkTestSP(202, "CT-01", "Công tắc đôi mặt kính", "Công tắc - ổ cắm", "ct", "Panasonic", "Cái", 220000, 10, 198000, 198000, true, false),
	)
	s := newSvcView(nil, &fakeAccess{}, d, &fakeView{})
	s.share = &fakeShare{sh: mkTestShare()}
	tn := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1"}
	tn.init(s)

	// nganh="cb" phải khớp SP DB nganh="ct" ở đề mục 3.2.6.3 (CB - tủ điện), không lấy nhầm 3.2.6.2
	cands, _, risk, err := pickPlanCandidates(ctx, tn, d.products, spDeny{}, nil, "boc", planItemReq{nganh: "cb", q: "aptomat"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(cands) != 1 || cands[0].recordId != "201" || risk != "low" {
		t.Fatalf("nganh=cb phải khớp duy nhất CB-01 (risk=low): cands=%+v risk=%s", cands, risk)
	}

	// nganh="ct" không chỉ định nhom phải bỏ qua 3.2.6.3 (CB - tủ điện)
	ctCands, _, _, err := pickPlanCandidates(ctx, tn, d.products, spDeny{}, nil, "boc", planItemReq{nganh: "ct"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(ctCands) != 1 || ctCands[0].recordId != "202" {
		t.Fatalf("nganh=ct không kèm nhom phải chỉ trả CT-01: %+v", ctCands)
	}

	// Khớp >=50% từ khoá (2/4 từ) -> partial -> risk="medium" (không bị đánh "high")
	pCands, _, pRisk, err := pickPlanCandidates(ctx, tn, d.products, spDeny{}, nil, "boc", planItemReq{nhom: "3.2.6.1", q: "đèn âm trần abc xyz"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(pCands) == 0 || pRisk != "medium" {
		t.Fatalf("khớp 50%% từ khoá phải nhận risk=medium: len=%d risk=%s", len(pCands), pRisk)
	}
}

func TestSimulateDraftBudgetDiagnosticsAndAppendExternal(t *testing.T) {
	ctx := ctxCo()
	d := mkPlanData()
	d.lines["DA-1"] = []any{}
	d.projects[0].(*omap.Map).Set("vat", 10.0)
	s := newSvcView(nil, &fakeAccess{}, d, &fakeView{})
	s.share = &fakeShare{sh: mkTestShare()}
	tn := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1"}

	// Lần 1: mục tiêu 5 tỷ sau VAT nhưng chỉ có ~1.5 tỷ Phần thô + đèn + 1 mục không có trong kho
	sim1Raw, err := s.runTool(ctx, tn, call("simulateTakeoff", map[string]any{
		"projectCode": "DA-1",
		"nganSach":    5000000000.0,
		"baoGomVAT":   true,
		"items": []any{
			map[string]any{"nhom": "3.2.6.1", "q": "den am tran", "soLuong": 20.0},
			map[string]any{"nhom": "4.2", "q": "sofa da nhap khau", "soLuong": 1.0},
		},
		"duTruNgoaiKho": []any{
			map[string]any{"nhom": "3.1", "ten": "Phần thô trọn gói", "soTien": 1500000000.0},
		},
	}))
	if err != nil {
		t.Fatal(err)
	}
	sim1 := jsval.AsMap(sim1Raw)
	draftID := jsval.S(sim1.Val("draftId"))
	if sim1.Val("datMucTieu") != false {
		t.Fatalf("thiếu >3 tỷ phải datMucTieu=false: %s", mustJSON(sim1))
	}
	if jsval.ToNumber(sim1.Val("canDieuChinhTruocVAT")) <= 0 {
		t.Errorf("canDieuChinhTruocVAT phải > 0 khi đang thiếu: %s", mustJSON(sim1))
	}
	if !strings.Contains(mustJSON(sim1.Val("mucBiBoQua")), "4.2") {
		t.Errorf("mucBiBoQua phải liệt kê 4.2 không có SP kho: %s", mustJSON(sim1.Val("mucBiBoQua")))
	}
	hmCoSP := mustJSON(sim1.Val("hangMucCoSP"))
	if !strings.Contains(hmCoSP, `"3.2.6.1"`) || strings.Contains(hmCoSP, "100000") {
		t.Errorf("hangMucCoSP phải có 3.2.6.1 và không lộ giá: %s", hmCoSP)
	}
	if jsval.S(sim1.Val("huongDanCanBang")) == "" {
		t.Errorf("thiếu huongDanCanBang khi datMucTieu=false: %s", mustJSON(sim1))
	}

	// Lần 2: gọi lại với draftId + themDuTruNgoaiKho để bù đúng ~3.04 tỷ trước VAT -> đạt biên ±5% của 5 tỷ sau VAT
	sim2Raw, err := s.runTool(ctx, tn, call("simulateTakeoff", map[string]any{
		"projectCode": "DA-1",
		"draftId":     draftID,
		"themDuTruNgoaiKho": []any{
			map[string]any{"nhom": "2.1", "ten": "Thiết kế kiến trúc & nội thất", "soTien": 250000000.0},
			map[string]any{"nhom": "4.1", "ten": "Nội thất liền tường trọn gói", "soTien": 1500000000.0},
			map[string]any{"nhom": "4.2", "ten": "Nội thất rời & sofa", "soTien": 1290000000.0},
		},
	}))
	if err != nil {
		t.Fatal(err)
	}
	sim2 := jsval.AsMap(sim2Raw)
	if sim2.Val("datMucTieu") != true {
		t.Fatalf("sau khi bổ sung đủ ngoài kho phải datMucTieu=true: %s", mustJSON(sim2))
	}
	if jsval.ToNumber(sim2.Val("soDong")) != 5 {
		t.Errorf("soDong = %v, muốn 5 (1 đèn + 1 Phần thô + 3 mục thêm mới)", sim2.Val("soDong"))
	}

	propRaw, err := s.runTool(ctx, tn, call("proposeAddProductsBatch", map[string]any{"projectCode": "DA-1", "draftId": draftID}))
	if err != nil {
		t.Fatal(err)
	}
	if jsval.AsMap(propRaw).Has("error") {
		t.Fatalf("propose lỗi: %s", mustJSON(propRaw))
	}
	card := tn.propCards()[0].(*omap.Map)
	if jsval.ToNumber(card.Val("soDong")) != 5 {
		t.Errorf("card soDong = %v, muốn 5", card.Val("soDong"))
	}
}

func TestResolveProjectTangMatchesExistingFloors(t *testing.T) {
	ctx := ctxCo()
	d := mkPlanData()
	d.lines["DA-1"] = []any{}
	d.projects[0].(*omap.Map).Set("tangTuTao", "TẦNG 1|TẦNG 2|TẦNG 3")
	s := newSvcView(nil, &fakeAccess{}, d, &fakeView{})
	s.share = &fakeShare{sh: mkTestShare()}
	tn := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1"}

	simRaw, err := s.runTool(ctx, tn, call("simulateTakeoff", map[string]any{
		"projectCode": "DA-1",
		"items": []any{
			map[string]any{"nhom": "3.2.6.1", "q": "den am tran", "soLuong": 4.0, "tangList": []any{"Tầng 1", "tầng 2", "Tang 3", "Tầng 4"}},
		},
	}))
	if err != nil {
		t.Fatal(err)
	}
	sim := jsval.AsMap(simRaw)
	draftID := jsval.S(sim.Val("draftId"))
	if got := mustJSON(sim.Val("tangHienCo")); got != `["TẦNG 1","TẦNG 2","TẦNG 3"]` {
		t.Errorf("tangHienCo = %s, muốn [\"TẦNG 1\",\"TẦNG 2\",\"TẦNG 3\"]", got)
	}

	propRaw, err := s.runTool(ctx, tn, call("proposeAddProductsBatch", map[string]any{"projectCode": "DA-1", "draftId": draftID}))
	if err != nil {
		t.Fatal(err)
	}
	if jsval.AsMap(propRaw).Has("error") {
		t.Fatalf("proposeAddProductsBatch lỗi: %s", mustJSON(propRaw))
	}
	execItems := jsval.AsArray(tn.propCards()[0].(*omap.Map).Val("thucThi").(*omap.Map).Val("items"))
	want := []string{"TẦNG 1", "TẦNG 2", "TẦNG 3", "TẦNG 4"}
	if len(execItems) != len(want) {
		t.Fatalf("len(execItems)=%d, muốn %d", len(execItems), len(want))
	}
	for i, w := range want {
		got := jsval.S(jsval.AsMap(execItems[i]).Val("tang"))
		if got != w {
			t.Errorf("item[%d].tang = %q, muốn %q", i, got, w)
		}
	}

	// proposeAddProduct: nhận "Tầng 1" khi dự án đã có "TẦNG 1" -> ánh xạ về "TẦNG 1", không cảnh báo "sẽ tạo tầng mới"
	out, cards := bocRun(t, s, "sanpham", "proposeAddProduct", map[string]any{"ma": "DEN-RE", "soLuong": 2.0, "tang": "Tầng 1"})
	if strings.Contains(out, `"error":`) || !strings.Contains(cards, `"tang":"TẦNG 1"`) {
		t.Fatalf("proposeAddProduct phải ánh xạ Tầng 1 -> TẦNG 1: out=%s cards=%s", out, cards)
	}
	if strings.Contains(cards, "sẽ tạo tầng mới") {
		t.Errorf("không được cảnh báo sẽ tạo tầng mới khi dự án đã có TẦNG 1: %s", cards)
	}
}

func TestSimulateTakeoffCeilingBudgetWithExistingProject(t *testing.T) {
	ctx := ctxCo()
	d := mkPlanData()
	d.projects[0].(*omap.Map).Set("vat", 10.0)
	// Dự án đã có sẵn: 1 dòng thiết bị 100tr + Phần thô 263.636.364 -> trước VAT ~363.636.364, sau VAT ~400.000.000
	d.lines["DA-1"] = []any{
		omap.Of("lineId", "L-EX-1", "nhom", "3.2.5", "ten", "Thiết bị cũ", "soLuong", 1.0,
			"donGiaVon", 100000000.0, "chietKhau", 0.0, "donGiaBan", 100000000.0, "ckKhach", 0.0, "thanhTienVon", 100000000.0),
	}
	v := &fakeView{projData: map[string]*omap.Map{
		"DA-1": omap.Of("phanTho", []any{
			omap.Of("t", "PHẦN THÔ SẴN CÓ", "mode", "item", "loai", "kt_sobo", "items", []any{
				omap.Of("n", "Kết cấu thô", "dvt", "Gói", "kl", 1.0, "dg", 263636364.0, "dgnt", 200000000.0, "ckKH", 0.0),
			}),
		}),
	}}
	s := newSvcView(nil, &fakeAccess{}, d, v)
	s.share = &fakeShare{sh: mkTestShare()}
	tn := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1"}

	// 1. Tổng ~700tr <= 1 tỷ với kieuNganSach="toi_da": đạt ngay, không ép nhồi thêm lên 950tr
	sim1Raw, err := s.runTool(ctx, tn, call("simulateTakeoff", map[string]any{
		"projectCode":  "DA-1",
		"nganSach":     1000000000.0,
		"kieuNganSach": "toi_da",
		"baoGomVAT":    true,
		"items": []any{
			map[string]any{"nhom": "3.2.5", "q": "bon cau", "soLuong": 50.0}, // 50 * 5tr = 250tr trước VAT (+400tr -> ~675tr sau VAT)
		},
	}))
	if err != nil {
		t.Fatal(err)
	}
	sim1 := jsval.AsMap(sim1Raw)
	if sim1.Val("kieuNganSach") != "toi_da" {
		t.Errorf("kieuNganSach = %v, muốn toi_da", sim1.Val("kieuNganSach"))
	}
	if sim1.Val("coSanPhanTho") != true || jsval.ToNumber(sim1.Val("hienCoPhanTho")) != 263636364 {
		t.Errorf("thiếu thông tin Phần thô hiện có: %s", mustJSON(sim1))
	}
	if jsval.ToNumber(sim1.Val("hienCoSauVAT")) != 400000000 || jsval.ToNumber(sim1.Val("duDiaConLai")) != 600000000 {
		t.Errorf("hienCoSauVAT=%v duDiaConLai=%v, muốn 400000000 / 600000000", sim1.Val("hienCoSauVAT"), sim1.Val("duDiaConLai"))
	}
	if !strings.Contains(mustJSON(sim1.Val("hienCoTheoHangMuc")), `"3.1"`) || strings.Contains(mustJSON(sim1.Val("hienCoTheoHangMuc")), "200000000") {
		t.Errorf("hienCoTheoHangMuc phải có 3.1 và không lộ vốn nhà thầu: %s", mustJSON(sim1.Val("hienCoTheoHangMuc")))
	}
	if sim1.Val("datMucTieu") != true || sim1.Val("infeasible") != false || jsval.ToNumber(sim1.Val("canDieuChinhTruocVAT")) != 0 {
		t.Errorf("tổng <= trần 1 tỷ phải đạt ngay với canDieuChinhTruocVAT=0: %s", mustJSON(sim1))
	}

	// Kiểm tra proposeAddProductsBatch lưu kieuNganSach vào meta
	draftID := jsval.S(sim1.Val("draftId"))
	propRaw, err := s.runTool(ctx, tn, call("proposeAddProductsBatch", map[string]any{"projectCode": "DA-1", "draftId": draftID}))
	if err != nil {
		t.Fatal(err)
	}
	if jsval.AsMap(propRaw).Has("error") {
		t.Fatalf("propose lỗi: %s", mustJSON(propRaw))
	}
	if !strings.Contains(mustJSON(tn.propCards()[0].(*omap.Map).Val("thucThi")), `"kieuNganSach":"toi_da"`) {
		t.Errorf("meta phải chứa kieuNganSach=toi_da: %s", mustJSON(tn.propCards()[0]))
	}

	// 2. Tổng ~1.04 tỷ (trong +5% nhưng vượt trần cứng 1 tỷ) -> phải báo datMucTieu=false, canDieuChinhTruocVAT < 0
	sim2Raw, err := s.runTool(ctx, tn, call("simulateTakeoff", map[string]any{
		"projectCode":  "DA-1",
		"nganSach":     1000000000.0,
		"kieuNganSach": "toi_da",
		"baoGomVAT":    true,
		"items": []any{
			map[string]any{"nhom": "3.2.5", "q": "bon cau", "soLuong": 116.0}, // 116 * 5tr = 580tr -> trước VAT ~943.6tr, sau VAT ~1.038 tỷ
		},
	}))
	if err != nil {
		t.Fatal(err)
	}
	sim2 := jsval.AsMap(sim2Raw)
	if sim2.Val("datMucTieu") != false || sim2.Val("infeasible") != true {
		t.Fatalf("vượt trần 1 tỷ (1.038 tỷ) phải datMucTieu=false & infeasible=true: %s", mustJSON(sim2))
	}
	if jsval.ToNumber(sim2.Val("canDieuChinhTruocVAT")) >= 0 || !strings.Contains(jsval.S(sim2.Val("huongDanCanBang")), "cắt giảm") {
		t.Errorf("phải hướng dẫn cắt giảm trước VAT khi vượt trần: %s", mustJSON(sim2))
	}
	if strings.Contains(mustJSON(sim2.Val("canhBao")), "±5%") {
		t.Errorf("cảnh báo chế độ toi_da không được nhắc biên ±5%%: %s", mustJSON(sim2.Val("canhBao")))
	}
}

func TestWorkItemsCardsTakeoffAndProposeAddProduct(t *testing.T) {
	ctx := ctxCo()
	d := mkPlanData()
	d.lines["DA-1"] = []any{}
	d.works = []any{
		omap.Of("id", "ct-cua-1", "ten", "Cửa đi mở quay Nhôm Xingfa hệ 93", "hangMuc", "Cửa nhôm kính", "deMuc", "3.2.8", "dvt", "m2", "dg", 2100000.0, "dgnt", 1650000.0, "daDuyet", true),
		omap.Of("id", "ct-cua-2", "ten", "Cửa sổ ẩn giá", "hangMuc", "Cửa nhôm kính", "deMuc", "3.2.8", "dvt", "m2", "dg", 1800000.0, "dgnt", 1400000.0, "daDuyet", true, "_an", []any{"dg"}),
		omap.Of("id", "ct-pt-1", "ten", "Xây tường gạch ống 100", "hangMuc", "Phần thô", "deMuc", "3.1", "dvt", "m2", "dg", 350000.0, "dgnt", 280000.0, "daDuyet", true),
	}
	s := newSvcView(nil, &fakeAccess{}, d, &fakeView{})
	s.workItems = d
	s.share = &fakeShare{sh: mkTestShare()}

	// 1. searchWorkItems lọc theo hangMuc="3.2.8" -> trả đúng 2 công tác cửa + dựng thẻ ctCard (không rò dgnt, không rò dg khi _an)
	tn := &turn{s: s, a: staff, tab: "sanpham"}
	wRaw, err := s.runTool(ctx, tn, call("searchWorkItems", map[string]any{"hangMuc": "3.2.8"}))
	if err != nil {
		t.Fatal(err)
	}
	wOut := mustJSON(wRaw)
	if !strings.Contains(wOut, "ct-cua-1") || strings.Contains(wOut, "ct-pt-1") {
		t.Fatalf("searchWorkItems(hangMuc=3.2.8) lọc sai: %s", wOut)
	}
	cardsOut := mustJSON(tn.prodCards())
	if !strings.Contains(cardsOut, `"loai":"congTac"`) || !strings.Contains(cardsOut, `"maHangMuc":"3.2.8"`) || !strings.Contains(cardsOut, `"giaBanLe":2100000`) {
		t.Errorf("ctCard thiếu trường bắt buộc: %s", cardsOut)
	}
	if strings.Contains(cardsOut, "1650000") || strings.Contains(cardsOut, "1800000") {
		t.Errorf("ctCard rò dgnt hoặc dg bị _an: %s", cardsOut)
	}

	// 2. simulateTakeoff fallback khớp công tác 3.2.8 khi db_san_pham không có cửa
	tnBoc := &turn{s: s, a: staff, tab: "boc", maDA: "DA-1"}
	simRaw, err := s.runTool(ctx, tnBoc, call("simulateTakeoff", map[string]any{
		"projectCode": "DA-1",
		"items": []any{
			map[string]any{"nhom": "3.2.8", "q": "nhôm xingfa", "soLuong": 10.0},
		},
	}))
	if err != nil {
		t.Fatal(err)
	}
	sim := jsval.AsMap(simRaw)
	if jsval.ToNumber(sim.Val("soDong")) != 1 || jsval.ToNumber(sim.Val("tongNgoaiKho")) != 21000000 {
		t.Fatalf("simulateTakeoff phải fallback khớp công tác cửa 3.2.8 (10*2.1tr): %s", mustJSON(sim))
	}
	if !strings.Contains(mustJSON(sim.Val("hangMucCoCongTac")), `"3.2.8"`) {
		t.Errorf("thiếu hangMucCoCongTac 3.2.8: %s", mustJSON(sim))
	}
	propRaw, err := s.runTool(ctx, tnBoc, call("proposeAddProductsBatch", map[string]any{"projectCode": "DA-1", "draftId": jsval.S(sim.Val("draftId"))}))
	if err != nil {
		t.Fatal(err)
	}
	if jsval.AsMap(propRaw).Has("error") || !strings.Contains(mustJSON(tnBoc.propCards()[0]), `"ctId":"ct-cua-1"`) {
		t.Errorf("proposeAddProductsBatch phải giữ ctId công tác: out=%s card=%s", mustJSON(propRaw), mustJSON(tnBoc.propCards()))
	}

	// 3. proposeAddProduct thêm lẻ công tác cửa (không rò giá DB dg/dgnt vào thucThi)
	outCt, cardCt := bocRun(t, s, "boc", "proposeAddProduct", map[string]any{"ma": "Cửa đi mở quay Nhôm Xingfa", "soLuong": 8.0, "tang": "TẦNG 1"})
	if strings.Contains(outCt, `"error":`) || !strings.Contains(cardCt, `"loai":"congTac"`) || !strings.Contains(cardCt, `"ctId":"ct-cua-1"`) {
		t.Fatalf("proposeAddProduct nhánh công tác lỗi: out=%s card=%s", outCt, cardCt)
	}
	if strings.Contains(cardCt, "2100000") || strings.Contains(cardCt, "1650000") {
		t.Errorf("proposeAddProduct công tác không được chép giá DB vào thẻ: %s", cardCt)
	}

	// 4. proposeAddProduct thêm dòng tự nhập ngoài kho khi người dùng nêu rõ tên + donGia
	outMan, cardMan := bocRun(t, s, "boc", "proposeAddProduct", map[string]any{
		"ma":      "Cửa trượt slim kính sọc ngoài kho",
		"dvt":     "m2",
		"soLuong": 5.0,
		"donGia":  2500000.0,
	})
	if strings.Contains(outMan, `"error":`) || !strings.Contains(cardMan, `"loai":"tuNhap"`) || !strings.Contains(cardMan, `"nhom":"3.2.8"`) || !strings.Contains(cardMan, `"donGia":2500000`) {
		t.Fatalf("proposeAddProduct nhánh tự nhập lỗi: out=%s card=%s", outMan, cardMan)
	}
}
