package assistant

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/omap"
)

// qtFake: tờ bìa + cài đặt báo giá + 2 phiên bản đã chốt của DA-1 (bản chụp có số mồi bait ở giá vốn / chiết khấu NCC).
func qtFake(cfg *omap.Map, cover ...any) *fakeView {
	if cfg == nil {
		cfg = omap.Of("ck", 10.0, "ngay", "2026-12-01", "hieuLuc", 15.0)
	}
	if len(cover) == 0 {
		cover = []any{
			omap.Of("stt", "3", "hangMuc", "Hoàn thiện", "moTa", "", "chiPhi", 0.0),
			omap.Of("stt", "3.2", "hangMuc", "Nội thất", "moTa", "", "chiPhi", 0.0),
			omap.Of("stt", "3.2.1", "hangMuc", "Trần", "moTa", "", "chiPhi", 5.0),
			omap.Of("stt", "3.2.6", "hangMuc", "Thiết bị vệ sinh", "moTa", "", "chiPhi", 0.0),
			omap.Of("stt", "4", "hangMuc", "Khác", "moTa", "Vận chuyển", "chiPhi", 200000.0),
		}
	}
	snapLine := omap.Of("ten", "Bồn cầu", "donGiaVon", bait, "chietKhau", bait, "giamGiaNcc", bait, "donGiaBan", 1500000.0)
	v1 := omap.Of("ver", 1.0, "ma", "BG-1", "at", "2026-11-20T03:00:00Z", "by", "An", "lyDo", "pdf", "tong", 5400000.0,
		"sub", 5000000.0, "n", 3.0, "key", "[[{\"donGiaVon\":777777}]]",
		"snap", omap.Of("lines", []any{snapLine}, "opt", omap.Of("ck", 5.0),
			"cover", []any{omap.Of("stt", "3", "hangMuc", "Hoàn thiện", "moTa", "", "chiPhi", 0.0),
				omap.Of("stt", "3.2", "hangMuc", "Nội thất", "moTa", "", "chiPhi", 4800000.0)},
			"proj", omap.Of("vat", 8.0, "khachHang", "Anh Bình")))
	v2 := omap.Of("ver", 2.0, "ma", "BG-1", "at", "2026-12-01T03:00:00Z", "by", "Bình", "lyDo", "chot", "tong", 0.0, "sub", 0.0,
		"n", 3.0, "_an", []any{"tong", "sub"}, "snap", nil)
	return &fakeView{
		projData: map[string]*omap.Map{"DA-1": omap.Of("bgCfg", cfg, "bgHist", []any{v1, v2})},
		cover:    map[string][]any{"DA-1": cover},
	}
}

// không lộ số mồi, liên hệ khách, link nội bộ, khoá so sánh
func qtNoLeak(t *testing.T, out string) {
	t.Helper()
	for _, bad := range []string{"777777", "0909000111", "12 Lê Lợi", "bi-mat", "donGiaVon", "chietKhau\"", "giamGiaNcc", "snap", "key"} {
		if strings.Contains(out, bad) {
			t.Errorf("lộ %q: %s", bad, out)
		}
	}
}

func TestQuoteGetCurrent(t *testing.T) {
	for _, hid := range []map[string]bool{nil, {"von": true, "giaNCC": true, "pt": true}} {
		s := newSvcView(nil, &fakeAccess{hidden: hid}, newData(), qtFake(nil))
		out := runView(s, nil, "export", "DA-1", "getQuote", nil)
		qtNoLeak(t, out)
		// 3.2.1 = 1tr (dòng), 3.2.6 = 5tr (dòng 3.2.6.1), 4 = 200k (sửa tay, không có dòng); CK 10%, VAT 8%
		for _, want := range []string{`"maBaoGia":"BG-1"`, `"stt":"3.2.6","hangMuc":"Thiết bị vệ sinh","moTa":"","chiPhi":5000000`,
			`"stt":"3","hangMuc":"Hoàn thiện","moTa":"","chiPhi":6000000`, `"tamTinh":6200000`, `"chietKhauTong":620000`,
			`"tienVat":446400`, `"tongCong":6026400`, `"chietKhauKhachPct":10`, `"hieuLucNgay":15`, `"soPhienBanDaChot":2`,
			`"banChotGanNhat":{"ver":2,"maBaoGia":"BG-1","ngayChot":"2026-12-01T03:00:00Z","nguoiChot":"Bình","lyDo":"Chốt tay","tamTinh":"bị ẩn theo quyền","tongCong":"bị ẩn theo quyền"`} {
			if !strings.Contains(out, want) {
				t.Errorf("hid=%v thiếu %s: %s", hid, want, out)
			}
		}
	}
}

// Mục bị ẩn chi phí theo người tạo (_an) -> "bị ẩn theo quyền", tổng ghi chưa gồm; mục đã tắt khỏi báo giá không cộng.
func TestQuoteHiddenRows(t *testing.T) {
	cover := []any{
		omap.Of("stt", "3", "hangMuc", "Hoàn thiện", "moTa", "", "chiPhi", 0.0),
		omap.Of("stt", "3.2.1", "hangMuc", "Trần", "moTa", "", "chiPhi", 0.0),
		omap.Of("stt", "3.2.6", "hangMuc", "TBVS", "moTa", "", "chiPhi", 0.0, "_an", []any{"chiPhi"}),
		omap.Of("stt", "5", "hangMuc", "Tắt", "moTa", "", "chiPhi", bait),
	}
	cfg := omap.Of("ck", 0.0, "an", omap.Of("5", 1.0))
	s := newSvcView(nil, &fakeAccess{}, newData(), qtFake(cfg, cover...))
	out := runView(s, nil, "export", "DA-1", "getQuote", nil)
	qtNoLeak(t, out)
	for _, want := range []string{`"stt":"3.2.6","hangMuc":"TBVS","moTa":"","chiPhi":"bị ẩn theo quyền"`, `"tamTinh":1000000`,
		`"ghiChuTong":"chưa gồm phần bị ẩn theo quyền"`} {
		if !strings.Contains(out, want) {
			t.Errorf("thiếu %s: %s", want, out)
		}
	}
	if strings.Contains(out, `"Tắt"`) {
		t.Errorf("mục đã tắt khỏi báo giá vẫn gửi: %s", out)
	}
}

// Bị bỏ xem cột Thành tiền: mọi số tiền = "bị ẩn theo quyền"; bỏ xem Trang bìa / Tổng kết / Phiên bản: không gửi phần đó.
func TestQuoteItemDenied(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{denied: map[string]bool{"export/thanhTien": true}}, newData(), qtFake(nil))
	out := runView(s, nil, "export", "DA-1", "getQuote", nil)
	qtNoLeak(t, out)
	for _, bad := range []string{"6200000", "5000000", "6026400", "5400000"} {
		if strings.Contains(out, bad) {
			t.Errorf("lộ tiền %s khi bỏ xem Thành tiền: %s", bad, out)
		}
	}
	if !strings.Contains(out, `"tamTinh":"bị ẩn theo quyền"`) || !strings.Contains(out, `"chiPhi":"bị ẩn theo quyền"`) {
		t.Errorf("thiếu bị ẩn: %s", out)
	}
	if out := runView(s, nil, "export", "DA-1", "listQuotes", nil); strings.Contains(out, "5400000") {
		t.Errorf("listQuotes lộ tổng: %s", out)
	}

	s = newSvcView(nil, &fakeAccess{denied: map[string]bool{"export/bia": true, "export/tk": true, "export/ver": true}}, newData(), qtFake(nil))
	out = runView(s, nil, "export", "DA-1", "getQuote", nil)
	for _, bad := range []string{"toBia", "tamTinh", "tongCong", "phienBan", "banChotGanNhat"} {
		if strings.Contains(out, bad) {
			t.Errorf("gửi %s khi bị bỏ xem: %s", bad, out)
		}
	}
	if g := runView(s, nil, "export", "DA-1", "listQuotes", nil); g != `{"error":"Bạn không có quyền xem Phiên bản và lịch sử báo giá"}` {
		t.Errorf("listQuotes khi bỏ xem Phiên bản: %s", g)
	}
	if g := runView(s, nil, "export", "DA-1", "getQuote", map[string]any{"ver": 1.0}); !strings.Contains(g, `"error"`) {
		t.Errorf("getQuote ver khi bỏ xem Phiên bản: %s", g)
	}
}

func TestQuoteList(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{}, newData(), qtFake(nil))
	out := runView(s, nil, "export", "", "listQuotes", map[string]any{"projectCode": "DA-1"})
	qtNoLeak(t, out)
	want := `{"total":2,"phienBan":[{"ver":2,"maBaoGia":"BG-1","ngayChot":"2026-12-01T03:00:00Z","nguoiChot":"Bình","lyDo":"Chốt tay",` +
		`"tamTinh":"bị ẩn theo quyền","tongCong":"bị ẩn theo quyền","soDong":3},{"ver":1,"maBaoGia":"BG-1","ngayChot":"2026-11-20T03:00:00Z",` +
		`"nguoiChot":"An","lyDo":"Xuất PDF / In","tamTinh":5000000,"tongCong":5400000,"soDong":3}],"projectCode":"DA-1","maBaoGia":"BG-1",` +
		`"tenDuAn":"Nhà phố Q7","khachHang":"Anh Bình"}`
	if out != want {
		t.Errorf("listQuotes:\n got %s\nwant %s", out, want)
	}
	// dự án chưa chốt: mã báo giá dựng từ mã dự án
	out = runView(s, nil, "export", "DA-2", "listQuotes", nil)
	if !strings.Contains(out, `"total":0`) || !strings.Contains(out, `"maBaoGia":"BG-2"`) || !strings.Contains(out, "Chưa chốt") {
		t.Errorf("dự án chưa chốt: %s", out)
	}
}

func TestQuoteVersion(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{}, newData(), qtFake(nil))
	out := runView(s, nil, "export", "DA-1", "getQuote", map[string]any{"ver": 1.0})
	qtNoLeak(t, out)
	for _, want := range []string{`"phienBan":{"ver":1`, `"stt":"3.2","hangMuc":"Nội thất","moTa":"","chiPhi":4800000`,
		`"chietKhauKhachPct":5`, `"vatPct":8`} {
		if !strings.Contains(out, want) {
			t.Errorf("thiếu %s: %s", want, out)
		}
	}
	if out := runView(s, nil, "export", "DA-1", "getQuote", map[string]any{"ver": 2.0}); !strings.Contains(out, "không còn bản chụp") {
		t.Errorf("bản không còn bản chụp: %s", out)
	}
	if out := runView(s, nil, "export", "DA-1", "getQuote", map[string]any{"ver": 9.0}); out != `{"error":"Không có phiên bản v9 trong báo giá dự án DA-1"}` {
		t.Errorf("phiên bản không có: %s", out)
	}
}

// Không quyền tab / dự án không thấy (công ty khác) / thiếu mã: báo lỗi, không đọc tờ bìa hay dữ liệu phụ.
func TestQuoteDenied(t *testing.T) {
	fv := qtFake(nil)
	s := newSvcView(nil, &fakeAccess{noTab: map[string]bool{"export": true}}, newData(), fv)
	for _, name := range []string{"listQuotes", "getQuote"} {
		if g := runView(s, nil, "export", "DA-1", name, nil); g != `{"error":"Bạn không có quyền xem tab Xuất báo giá"}` {
			t.Errorf("%s không có quyền tab: %s", name, g)
		}
	}
	s = newSvcView(nil, &fakeAccess{}, newData(), fv)
	if g := runView(s, nil, "export", "", "getQuote", map[string]any{"projectCode": "DA-KHAC"}); g != `{"error":"Không tìm thấy dự án DA-KHAC"}` {
		t.Errorf("dự án công ty khác: %s", g)
	}
	if g := runView(s, nil, "export", "", "listQuotes", nil); g != `{"error":"Thiếu mã dự án"}` {
		t.Errorf("thiếu mã: %s", g)
	}
	if len(fv.calls) != 0 {
		t.Errorf("đã đọc dữ liệu khi không được phép: %v", fv.calls)
	}
}

// Tổng khối tờ bìa như bgCoverParts_ (docModel.js): mục 3.1 tự cộng Phần thô (không lấy số cũ đang lưu), VAT theo từng mục lá
// (vatPctHm_: VAT Phần thô, VAT riêng của dòng, projData.vatHm), kiểu chiết khấu chưa đặt lấy mặc định công ty (tuyGop_).
// Số mong đợi chạy bằng lib/quote.js (coverCosts + bgTong_): VAT (1tr x 10% + 300k x 8% + 80k x 10%) x 1.280.000 / 1.380.000.
func TestQuoteTongTheoGiaoDien(t *testing.T) {
	mk := func(vatHm *omap.Map) (*Service, *fakeView) {
		d := newData()
		d.lines["DA-1"] = []any{costLine("3.2.1", 2, 100000, 10, 150000, 0, nil), costLine("3.2.6.1", 1, 50000, 0, 80000, 0, omap.Of("vatPct", 10.0))}
		cover := []any{omap.Of("stt", "3", "hangMuc", "Hoàn thiện", "moTa", "", "chiPhi", 0.0),
			omap.Of("stt", "3.1", "hangMuc", "Phần thô", "moTa", "", "chiPhi", 1.0),
			omap.Of("stt", "3.2", "hangMuc", "Nội thất", "moTa", "", "chiPhi", 0.0),
			omap.Of("stt", "3.2.1", "hangMuc", "Trần", "moTa", "", "chiPhi", 0.0),
			omap.Of("stt", "3.2.6", "hangMuc", "TBVS", "moTa", "", "chiPhi", 0.0)}
		pd := omap.Of("bgCfg", omap.Of("ck", 100000.0), "ptVat", 10.0, "phanTho", []any{omap.Of("t", "Xây", "mode", "item",
			"items", []any{omap.Of("kl", 10.0, "dg", 100000.0, "ckKH", 0.0, "dgnt", bait)})})
		if vatHm != nil {
			pd.Set("vatHm", vatHm)
		}
		v := &fakeView{cover: map[string][]any{"DA-1": cover}, projData: map[string]*omap.Map{"DA-1": pd,
			"__cty": omap.Of("bgTuy", omap.Of("macDinh", omap.Of("ckKieu", "vnd", "hieuLuc", 7.0)))}}
		return newSvcView(nil, &fakeAccess{}, d, v), v
	}
	s, _ := mk(nil)
	out := runView(s, nil, "export", "DA-1", "getQuote", nil)
	qtNoLeak(t, out)
	for _, want := range []string{`"stt":"3.1","hangMuc":"Phần thô","moTa":"","chiPhi":1000000`, `"stt":"3","hangMuc":"Hoàn thiện","moTa":"","chiPhi":1380000`,
		`"chietKhauKhachVnd":100000`, `"hieuLucNgay":7`, `"vatPct":"theo VAT từng hạng mục / dòng"`, `"tamTinh":1380000`,
		`"chietKhauTong":100000`, `"sauChietKhau":1280000`, `"tienVat":122435`, `"tongCong":1402435`} {
		if !strings.Contains(out, want) {
			t.Errorf("thiếu %s: %s", want, out)
		}
	}
	s, _ = mk(omap.Of("3.2", 5.0))
	if out := runView(s, nil, "export", "DA-1", "getQuote", nil); !strings.Contains(out, `"tienVat":114087`) || !strings.Contains(out, `"tongCong":1394087`) {
		t.Errorf("VAT theo hạng mục: %s", out)
	}
	// dòng Phần thô bị ẩn giá theo người tạo: không cộng, ghi chưa gồm
	s, v := mk(nil)
	sec := v.projData["DA-1"].Val("phanTho").([]any)[0].(*omap.Map)
	sec.Set("items", append(sec.Val("items").([]any), omap.Of("kl", 5.0, "dg", 0.0, "_an", []any{"dg"})))
	out = runView(s, nil, "export", "DA-1", "getQuote", nil)
	if !strings.Contains(out, `"chiPhi":1000000,"ghiChu":"chưa gồm phần bị ẩn theo quyền"`) || !strings.Contains(out, `"ghiChuTong":"chưa gồm phần bị ẩn theo quyền"`) {
		t.Errorf("Phần thô bị ẩn: %s", out)
	}
	// quyền theo hạng mục tab Xuất báo giá: bỏ mục 3.2.6 + dòng của nó, bỏ Phần thô khi 3.1 bị ẩn
	s, _ = mk(nil)
	s.access = &costCatAcc{fakeAccess: &fakeAccess{}, hid: costCatRules{"export|3.2.6": true, "export|3.1": true}}
	out = runView(s, nil, "export", "DA-1", "getQuote", nil)
	if strings.Contains(out, "TBVS") || !strings.Contains(out, `"tamTinh":300000`) || strings.Contains(out, "1380000") {
		t.Errorf("quyền hạng mục: %s", out)
	}
}
