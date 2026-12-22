package assistant

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
)

// Dữ liệu mẫu cho costSummary / dashKpi. Số mong đợi tính tay theo đúng hàm giao diện (lib/totals.js cpTong_, dashTotals_):
//
//	L1 3.2.1   SL 2, giá bán lẻ 100.000 CK 10% -> đại lý 90.000 (vốn 180.000); bán 150.000 -> 300.000
//	L2 3.2.6.1 SL 3, 200.000 CK 20% -> 160.000 (vốn 480.000); bán 250.000 CK khách 10% -> 225.000 (bán 675.000)
//	L3 3.2.6.2 SL 1, 50.000 (vốn 50.000); bán 80.000; VAT riêng 10%
//	Phần thô: mục item [KL 10 x 100.000 (nt 70.000); 2 x 3 x hs 2 = 12 x 10.000 (nt 5.000)] = 1.120.000 (nt 760.000);
//	          mục area DT 20 x 50.000 = 1.000.000 -> Phần thô bán 2.120.000, vốn 760.000
//	Bán 3.175.000, CK báo giá 5% = 158.750, sau CK 3.016.250, vốn 1.470.000, lãi 1.546.250, biên 51,3%
//	VAT 8% (L3 10%): (2.120.000x8% + 300.000x8% + 675.000x8% + 80.000x10%) x 3.016.250/3.175.000 = 242.820 -> tổng 3.259.070
func costLine(nhom string, sl, von, ck, ban, ckK float64, ex *omap.Map) *omap.Map {
	if ex == nil {
		ex = omap.New()
	}
	return omap.Of("lineId", "1", "nhom", nhom, "ten", "SP "+nhom, "soLuong", sl, "donGiaVon", von, "chietKhau", ck,
		"donGiaBan", ban, "ckKhach", ckK, "thanhTienVon", sl*von*(1-ck/100), "thanhTienBan", sl*ban*(1-ckK/100), "extra", ex)
}

func costData() (*fakeData, *fakeView) {
	d := &fakeData{
		projects: []any{
			omap.Of("maDA", "DA-1", "ten", "Nhà phố Q7", "khachHang", "Anh Bình", "sdt", "0909000111", "trangThai", "Đang thực hiện",
				"vat", 8.0, "ngayTao", "2026-01-01"),
			omap.Of("maDA", "DA-2", "ten", "Biệt thự", "trangThai", "Hoàn thành", "ngayTao", "2026-02-01"),
			omap.Of("maDA", "DA-0", "ten", "nhà phố q7 ", "trangThai", "Đang báo giá", "vat", 8.0, "ngayTao", "2025-12-01"),
		},
		lines: map[string][]any{
			"DA-1": {
				costLine("3.2.1", 2, 100000, 10, 150000, 0, nil),
				costLine("3.2.6.1", 3, 200000, 20, 250000, 10, nil),
				costLine("3.2.6.2", 1, 50000, 0, 80000, 0, omap.Of("vatPct", 10.0)),
			},
			"DA-2": {costLine("3.2.4.1", 1, 100, 0, 200, 0, nil)},
			"DA-0": {costLine("3.2.1", 1, bait, 0, bait, 0, nil)}, // bản nháp cũ cùng dự án: không cộng
		},
	}
	pt := []any{
		omap.Of("t", "Xây", "mode", "item", "items", []any{
			omap.Of("kl", 10.0, "dg", 100000.0, "ckKH", 0.0, "dgnt", 70000.0),
			omap.Of("kl", 999.0, "cd", 2.0, "cr", 3.0, "hs", 2.0, "dg", 10000.0, "dgnt", 5000.0),
		}),
		omap.Of("t", "Sơn", "mode", "area", "up", 50000.0, "items", []any{omap.Of("dt", 20.0, "hs", "")}),
	}
	v := &fakeView{projData: map[string]*omap.Map{
		"DA-1":  omap.Of("phanTho", pt, "bgCfg", omap.Of("ck", 5.0), "cpCfg", omap.Of("minBien", 20.0, "bienMT", 25.0)),
		"__cty": omap.Of("bgTuy", omap.Of("macDinh", omap.Of("ckKieu", "pct")), "sdt", "0912"),
	}}
	return d, v
}

func costRun(t *testing.T, acc *fakeAccess, tab, maDA, name string, args map[string]any) string {
	t.Helper()
	if acc == nil {
		acc = &fakeAccess{}
	}
	d, v := costData()
	out := runView(newSvcView(nil, acc, d, v), nil, tab, maDA, name, args)
	if strings.HasPrefix(out, "ERR:") {
		t.Fatalf("lỗi hệ thống: %s", out)
	}
	return out
}

func wantIn(t *testing.T, out string, subs ...string) {
	t.Helper()
	for _, s := range subs {
		if !strings.Contains(out, s) {
			t.Errorf("thiếu %s trong %s", s, out)
		}
	}
}

func wantOut(t *testing.T, out string, subs ...string) {
	t.Helper()
	for _, s := range subs {
		if strings.Contains(out, s) {
			t.Errorf("không được có %s trong %s", s, out)
		}
	}
}

func TestCostSummaryKhopGiaoDien(t *testing.T) {
	out := costRun(t, nil, "chiphi", "DA-1", "costSummary", nil)
	wantIn(t, out, `"soDong":3`, `"giaBan":3175000`, `"ckBaoGia":158750`, `"giaBanSauCK":3016250`, `"von":1470000`,
		`"loiNhuan":1546250`, `"bienPct":51.3`, `"vatPct":8`, `"vat":242820`, `"tongThanhToan":3259070`,
		`"phanTho":{"giaBan":2120000,"von":760000}`, `"bienToiThieuPct":20`, `"bienMucTieuPct":25`, `"anTheoQuyen":[]`)
	// L1 biên 40%, L2 (225.000 - 160.000) / 225.000 = 28,9%, L3 37,5%: không dòng nào dưới 20%
	wantIn(t, out, `"canhBao":{"lo":0,"bienThap":0,"chuaGiaBan":0,"chuaGiaVon":0`)
	// theo hạng mục: xếp theo giá bán (L2 675.000 trước L1 300.000)
	if i, j := strings.Index(out, `"nhom":"3.2.6.1"`), strings.Index(out, `"nhom":"3.2.1"`); i < 0 || j < 0 || i > j {
		t.Errorf("thứ tự hạng mục sai: %s", out)
	}

	// 1 hạng mục: không cộng Phần thô, không trừ CK báo giá; VAT theo dòng (675.000 x 8% + 80.000 x 10%)
	out = costRun(t, nil, "chiphi", "DA-1", "costSummary", map[string]any{"hangMuc": "3.2.6"})
	wantIn(t, out, `"soDong":2`, `"giaBan":755000`, `"von":530000`, `"loiNhuan":225000`, `"bienPct":29.8`, `"vat":62000`,
		`"tongThanhToan":817000`)
	wantOut(t, out, `"ckBaoGia"`, `"phanTho"`)

	// CK báo giá theo tiền (vnd) và kiểu chưa đặt -> mặc định công ty
	d, v := costData()
	v.projData["DA-1"].Set("bgCfg", omap.Of("ck", 100000.0, "ckKieu", "vnd"))
	out = runView(newSvcView(nil, &fakeAccess{}, d, v), nil, "chiphi", "DA-1", "costSummary", nil)
	wantIn(t, out, `"ckBaoGia":100000`, `"giaBanSauCK":3075000`)
	v.projData["DA-1"].Set("bgCfg", omap.Of("ck", 100000.0))
	v.projData["__cty"] = omap.Of("bgTuy", omap.Of("macDinh", omap.Of("ckKieu", "vnd")))
	out = runView(newSvcView(nil, &fakeAccess{}, d, v), nil, "chiphi", "DA-1", "costSummary", nil)
	wantIn(t, out, `"ckBaoGia":100000`)
}

func TestCostSummaryAnVon(t *testing.T) {
	for _, acc := range []*fakeAccess{
		{hidden: map[string]bool{"von": true}},
		{denied: map[string]bool{"chiphi/kpiVon": true}},
		{hidden: map[string]bool{"pt": true}}, // có Phần thô: vốn nhà thầu bị ẩn -> vốn không đủ
	} {
		out := costRun(t, acc, "chiphi", "DA-1", "costSummary", nil)
		wantIn(t, out, `"von":"bị ẩn theo quyền"`, `"loiNhuan":"bị ẩn theo quyền"`, `"bienPct":"bị ẩn theo quyền"`,
			`"giaBan":3175000`, `"tongThanhToan":3259070`)
		// không suy ngược: không có số vốn / lãi / biên ở đâu, kể cả theo hạng mục, Phần thô, cảnh báo
		wantOut(t, out, "1470000", "1546250", "51.3", "760000", "480000", "530000", `"canhBao"`, `"bienMucTieuPct"`)
	}
	// chỉ bỏ mục Biên: vẫn thấy vốn và lợi nhuận
	out := costRun(t, &fakeAccess{denied: map[string]bool{"chiphi/kpiBien": true}}, "chiphi", "DA-1", "costSummary", nil)
	wantIn(t, out, `"von":1470000`, `"loiNhuan":1546250`, `"bienPct":"bị ẩn theo quyền"`)
	// bỏ mục Giá bán: giá bán và giá sau CK bị ẩn
	out = costRun(t, &fakeAccess{denied: map[string]bool{"chiphi/kpiBan": true}}, "chiphi", "DA-1", "costSummary", nil)
	wantIn(t, out, `"giaBan":"bị ẩn theo quyền"`, `"giaBanSauCK":"bị ẩn theo quyền"`)
	wantOut(t, out, "3175000", "3016250")
}

func TestCostSummaryDongAnGiaVaQuyenTab(t *testing.T) {
	d, v := costData()
	l := d.lines["DA-1"][1].(*omap.Map)
	l.Set("donGiaBan", 0.0).Set("thanhTienBan", 0.0).Set("_an", []any{"donGiaBan", "thanhTienBan"})
	out := runView(newSvcView(nil, &fakeAccess{}, d, v), nil, "chiphi", "DA-1", "costSummary", map[string]any{"hangMuc": "3.2.6"})
	// chỉ cộng L3; L2 (bị ẩn) không cộng vốn lẫn bán
	wantIn(t, out, `"soDong":2`, `"giaBan":80000`, `"von":50000`, `"dongAnGia":1`, `"coDongAnGia":true`)
	wantOut(t, out, `"canhBao"`)

	out = costRun(t, &fakeAccess{noTab: map[string]bool{"chiphi": true}}, "chiphi", "DA-1", "costSummary", nil)
	wantIn(t, out, "Bạn không có quyền xem tab Chi phí")
	out = costRun(t, nil, "chiphi", "", "costSummary", nil)
	wantIn(t, out, "Thiếu mã dự án")
	out = costRun(t, nil, "chiphi", "DA-9", "costSummary", nil)
	wantIn(t, out, "Không tìm thấy dự án DA-9")
	out = costRun(t, nil, "chiphi", "DA-1", "costSummary", map[string]any{"hangMuc": "Thiết bị vệ sinh"})
	wantIn(t, out, `"phamVi":"3.2.5 `)
}

func TestDashKpiKhopGiaoDien(t *testing.T) {
	// DA-1 (bản mới nhất của "Nhà phố Q7", DA-0 là bản cũ) + DA-2: bán 3.016.250 + 200, vốn 1.470.000 + 100
	out := costRun(t, nil, "dash", "", "dashKpi", nil)
	wantIn(t, out, `"soDuAn":2`, `"daCong":2`, `"soDong":4`, `"giaBan":3016450`, `"von":1470100`, `"loiNhuan":1546350`,
		`"bienPct":51.3`, `"tongThanhToan":3259270`, `"vatPct":"theo từng dự án"`,
		`{"nhom":"3.1","ten":"`, `"giaTri":2120000`, `"nhom":"3.2.6","ten":"`, `"giaTri":755000`, `"nhom":"3.2.4"`)
	wantOut(t, out, "777777", "0909000111", "0912")
	// lọc trạng thái: "Hoàn thành" = Đã thực hiện -> chỉ DA-2
	out = costRun(t, nil, "dash", "", "dashKpi", map[string]any{"trangThai": "Đã thực hiện"})
	wantIn(t, out, `"soDuAn":1`, `"giaBan":200`, `"von":100`, `"vatPct":0`)
	// dự án đang mở là bản nháp cũ -> lấy bản đó
	out = costRun(t, nil, "dash", "DA-0", "dashKpi", map[string]any{"q": "nha pho"})
	wantIn(t, out, `"soDuAn":1`, `"soDong":1`)
}

func TestDashKpiAnTheoQuyen(t *testing.T) {
	for _, acc := range []*fakeAccess{
		{hidden: map[string]bool{"von": true}},
		{denied: map[string]bool{"dash/kpiVon": true}},
	} {
		out := costRun(t, acc, "dash", "", "dashKpi", nil)
		wantIn(t, out, `"von":"bị ẩn theo quyền"`, `"loiNhuan":"bị ẩn theo quyền"`, `"bienPct":"bị ẩn theo quyền"`, `"giaBan":3016450`)
		wantOut(t, out, "1470100", "1546350", "51.3")
	}
	out := costRun(t, &fakeAccess{denied: map[string]bool{"dash/kpiBien": true, "dash/groups": true}}, "dash", "", "dashKpi", nil)
	wantIn(t, out, `"von":1470100`, `"loiNhuan":1546350`, `"bienPct":"bị ẩn theo quyền"`)
	wantOut(t, out, `"theoNhom"`)
	out = costRun(t, &fakeAccess{noTab: map[string]bool{"dash": true}}, "dash", "", "dashKpi", nil)
	wantIn(t, out, "Bạn không có quyền xem tab Bảng điều khiển")
}

func TestDashKpiTranSoDuAn(t *testing.T) {
	d, v := costData()
	d.projects = nil
	for i := 0; i < costMaxDash+5; i++ {
		d.projects = append(d.projects, omap.Of("maDA", "X-"+omap.FormatNumber(float64(i)), "ten", "Dự án "+omap.FormatNumber(float64(i))))
	}
	out := runView(newSvcView(nil, &fakeAccess{}, d, v), nil, "dash", "", "dashKpi", nil)
	wantIn(t, out, `"soDuAn":65`, `"daCong":60`, `"chuaCong":5`)
}

// costCatAcc: fakeAccess + luật hạng mục (contracts.CatChecker). hid: "tab|mã" bị ẩn (gồm hạng mục con).
type costCatAcc struct {
	*fakeAccess
	hid costCatRules
}

type costCatRules map[string]bool

func (c *costCatAcc) CatRules(ctx context.Context, a *actor.Actor, module string) (contracts.CatRules, error) {
	return c.hid, nil
}
func (r costCatRules) Can(tab, action string) bool { return true }
func (r costCatRules) Hidden(tab, code string) bool {
	for k := range r {
		if p := strings.TrimPrefix(k, tab+"|"); p != k && (code == p || strings.HasPrefix(code, p+".")) {
			return true
		}
	}
	return false
}
func (r costCatRules) Denied(tab, code, item, action string) bool { return false }

// Quyền theo hạng mục của tab Chi phí (cpLines = visibleLines('chiphi')): dòng hạng mục bị ẩn và Phần thô (3.1 bị ẩn) không cộng.
// Còn L1: bán 300.000, CK 5% 15.000 -> 285.000, vốn 180.000, lãi 105.000, VAT 8% 22.800 -> 307.800.
func TestCostSummaryTheoHangMuc(t *testing.T) {
	d, v := costData()
	acc := &costCatAcc{fakeAccess: &fakeAccess{}, hid: costCatRules{"chiphi|3.2.6": true, "chiphi|3.1": true, "boc|3.2.1": true}}
	out := runView(newSvcView(nil, &fakeAccess{}, d, v), nil, "chiphi", "DA-1", "costSummary", nil)
	wantIn(t, out, `"giaBan":3175000`)
	s := newSvcView(nil, &fakeAccess{}, d, v)
	s.access = acc
	out = runView(s, nil, "chiphi", "DA-1", "costSummary", nil)
	wantIn(t, out, `"soDong":1`, `"giaBan":300000`, `"ckBaoGia":15000`, `"giaBanSauCK":285000`, `"von":180000`, `"loiNhuan":105000`,
		`"vat":22800`, `"tongThanhToan":307800`)
	wantOut(t, out, `"phanTho"`, "3.2.6", "2120000")
}

// lineSummary theo quyền hạng mục của tab Bóc tách: dòng 3.2.6 bị ẩn không đếm, không cộng, không liệt kê.
func TestLineSummaryTheoHangMuc(t *testing.T) {
	d, v := costData()
	s := newSvcView(nil, &fakeAccess{}, d, v)
	s.access = &costCatAcc{fakeAccess: &fakeAccess{}, hid: costCatRules{"boc|3.2.6": true}}
	out := runView(s, nil, "boc", "DA-1", "lineSummary", map[string]any{"projectCode": "DA-1"})
	wantIn(t, out, `"soDong":1`, `"3.2.1"`)
	wantOut(t, out, "3.2.6")
}

// Dòng Phần thô bị ẩn giá theo người tạo ("_an", máy chủ đặt 0): không cộng, đếm vào dongAnGia, không có cảnh báo.
func TestCostSummaryPhanThoAn(t *testing.T) {
	d, v := costData()
	sec := v.projData["DA-1"].Val("phanTho").([]any)[0].(*omap.Map)
	sec.Set("items", append(sec.Val("items").([]any), omap.Of("kl", 5.0, "dg", 0.0, "dgnt", 0.0, "_an", []any{"dgnt", "dg"})))
	out := runView(newSvcView(nil, &fakeAccess{}, d, v), nil, "chiphi", "DA-1", "costSummary", nil)
	wantIn(t, out, `"giaBan":3175000`, `"phanTho":{"giaBan":2120000,"von":760000}`, `"dongAnGia":1`, `"ghiChu":"Tổng chưa gồm`)
	wantOut(t, out, `"canhBao"`)
}

// Dự án công ty và dự án Dezon chia sẻ trùng tên phải tách thành 2 nhóm riêng (không coi là bản nháp của nhau).
func TestDashKpiSeparateOwnAndSharedSameName(t *testing.T) {
	d := &fakeData{
		projects: []any{
			omap.Of("maDA", "DA-OWN", "ten", "Dự án A", "trangThai", "Đang thực hiện", "ngayTao", "2026-01-01"),
			omap.Of("maDA", "DA-DZ-OLD", "ten", "dự án a ", "dungChung", true, "trangThai", "Đang báo giá", "ngayTao", "2026-01-15"),
			omap.Of("maDA", "DA-DZ", "ten", "Dự án A", "dungChung", true, "trangThai", "Đang thực hiện", "ngayTao", "2026-02-01"),
		},
		lines: map[string][]any{
			"DA-OWN":    {costLine("3.2.1", 1, 50, 0, 100, 0, nil)},
			"DA-DZ-OLD": {costLine("3.2.1", 1, 999999, 0, 999999, 0, nil)},
			"DA-DZ":     {costLine("3.2.1", 1, 80, 0, 200, 0, nil)},
		},
	}
	v := &fakeView{projData: map[string]*omap.Map{}}
	svc := newSvcView(nil, &fakeAccess{}, d, v)
	out := runView(svc, nil, "dash", "", "dashKpi", nil)
	wantIn(t, out, `"soDuAn":2`, `"daCong":2`, `"giaBan":300`, `"von":130`)
	wantOut(t, out, "999999")

	tn := &turn{s: svc, a: staff}
	tn.init(svc)
	drafts, err := msDrafts(ctxCo(), tn, d.projects[0].(*omap.Map))
	if err != nil {
		t.Fatal(err)
	}
	if len(drafts) != 1 || drafts[0].Val("maDA") != "DA-OWN" {
		t.Fatalf("expected only DA-OWN draft, got %d drafts", len(drafts))
	}
}
