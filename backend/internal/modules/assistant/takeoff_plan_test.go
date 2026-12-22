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
	if jsval.ToNumber(sim.Val("soDong")) != 3 {
		t.Errorf("soDong = %v, muốn 3 (2 tầng đèn + 1 bồn cầu)", sim.Val("soDong"))
	}
	if jsval.ToNumber(sim.Val("tongNgoaiKho")) != 70000000 {
		t.Errorf("tongNgoaiKho = %v, muốn 70000000", sim.Val("tongNgoaiKho"))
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
	if card.Val("thaoTac") != "themLo" || jsval.ToNumber(card.Val("soDong")) != 3 {
		t.Errorf("thẻ sai: %s", mustJSON(card))
	}
	// Kiểm TTL = 60 phút (cho phép sai số nhỏ nếu đồng hồ giả của newSvcView nhích theo mỗi lần gọi)
	if got := int64(jsval.ToNumber(card.Val("hetHan"))) - s.now().UnixMilli(); got < batchPropTTLms-10000 || got > batchPropTTLms {
		t.Errorf("TTL thẻ themLo = %d ms, muốn ~%d ms", got, batchPropTTLms)
	}
	// Kiểm không có trường giá nào trong thucThi / ungVien
	thucThiStr := mustJSON(card.Val("thucThi"))
	for _, bad := range []string{"giaBanLe", "donGiaBan", "donGiaVon", "ckDaiLy", "chietKhau", "thanhTien"} {
		if strings.Contains(thucThiStr, bad) {
			t.Errorf("thucThi rò trường giá %q: %s", bad, thucThiStr)
		}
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
