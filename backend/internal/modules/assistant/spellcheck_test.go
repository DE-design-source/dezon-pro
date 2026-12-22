package assistant

import (
	"bytes"
	"context"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type spellSpData struct {
	*fakeData
	canEdit bool
}

func (f *spellSpData) SpPerms(_ context.Context, _ *actor.Actor) (bool, bool, bool, error) {
	return f.canEdit, false, false, nil
}

func makeTestXLSX(t *testing.T) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	// Sheet 1: Hướng dẫn (phải bỏ qua)
	f.SetSheetName("Sheet1", "Hướng dẫn")
	_ = f.SetCellValue("Hướng dẫn", "A1", "Tài liệu hướng dẫn")

	// Sheet 2: Sheet ẩn (phải bỏ qua)
	_, _ = f.NewSheet("An")
	_ = f.SetCellValue("An", "A1", "Bí mật")
	_ = f.SetSheetVisible("An", false)

	// Sheet 3: Dữ liệu thật (có cột ảnh rỗng C và ô điều khoản dài > 350 rune)
	_, _ = f.NewSheet("BaoGia")
	_ = f.SetCellValue("BaoGia", "A1", "STT")
	_ = f.SetCellValue("BaoGia", "B1", "Thương hiệu")
	_ = f.SetCellValue("BaoGia", "D1", "Tên / Mã SP")
	_ = f.SetCellValue("BaoGia", "E1", "Thông số")
	_ = f.SetCellValue("BaoGia", "A2", "1")
	_ = f.SetCellValue("BaoGia", "B2", "ADES\nNew")
	_ = f.SetCellValue("BaoGia", "D2", "Mars\nM7512A")
	_ = f.SetCellValue("BaoGia", "E2", "Công suất\nNhiệt độ màu")
	_ = f.SetCellValue("BaoGia", "A3", strings.Repeat("Điều khoản thương mại dài dòng. ", 20))

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("ghi xlsx thử lỗi: %v", err)
	}
	return buf.Bytes()
}

func TestReadExcelForSpellcheck(t *testing.T) {
	t.Run("xlsx lọc sheet ẩn, hướng dẫn, cột rỗng và điều khoản dài", func(t *testing.T) {
		wb, err := readExcelForSpellcheck("bao-gia.xlsx", makeTestXLSX(t))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(wb.Sheets) != 1 || wb.Sheets[0].Name != "BaoGia" {
			t.Fatalf("expected only sheet BaoGia, got %+v", wb.Sheets)
		}
		if len(wb.SkippedHidden) != 1 || wb.SkippedHidden[0] != "An" {
			t.Fatalf("expected hidden sheet An skipped, got %+v", wb.SkippedHidden)
		}
		sh := wb.Sheets[0]
		if len(sh.Rows) != 2 {
			t.Fatalf("expected 2 rows (row 3 long prose skipped), got %d", len(sh.Rows))
		}
		for _, c := range sh.ColLetters {
			if c == "C" {
				t.Fatalf("expected empty column C dropped, got cols %v", sh.ColLetters)
			}
		}
		chunks := formatSheetChunks(sh)
		if len(chunks) != 1 || !strings.Contains(chunks[0], `Mars\nM7512A`) {
			t.Fatalf("expected multiline cell preserved in prompt chunk, got %v", chunks)
		}
	})

	t.Run("csv UTF-8 BOM", func(t *testing.T) {
		csvData := append([]byte("\xEF\xBB\xBF"), []byte("Mã,Tên\nSP01,Đèn âm trần\n")...)
		wb, err := readExcelForSpellcheck("data.csv", csvData)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(wb.Sheets) != 1 || wb.Sheets[0].Name != "CSV" || len(wb.Sheets[0].Rows) != 2 {
			t.Fatalf("unexpected csv workbook: %+v", wb)
		}
	})

	t.Run("từ chối .xls và file vượt 30MB", func(t *testing.T) {
		if _, err := readExcelForSpellcheck("cu.xls", []byte("abc")); err == nil {
			t.Fatal("expected error for .xls")
		}
		if _, err := readExcelForSpellcheck("lon.xlsx", make([]byte, spellcheckMaxBytes+1)); err == nil {
			t.Fatal("expected error for >30MB")
		}
	})

	t.Run("file BOQ ADES giả lập trong testdata", func(t *testing.T) {
		samplePath := filepath.Join("testdata", "ades_boq_synthetic.xlsx")
		raw, err := os.ReadFile(samplePath)
		if err != nil {
			t.Fatalf("read synthetic ADES fixture: %v", err)
		}
		wb, err := readExcelForSpellcheck(filepath.Base(samplePath), raw)
		if err != nil {
			t.Fatalf("read ADES failed: %v", err)
		}
		if len(wb.Sheets) != 2 {
			t.Fatalf("expected 2 visible sheets, got %d (%v)", len(wb.Sheets), wb.SkippedHidden)
		}
		if len(wb.SkippedHidden) != 2 {
			t.Fatalf("expected 2 hidden sheets skipped, got %v", wb.SkippedHidden)
		}
		if wb.Sheets[0].Name != "Op 1" || wb.Sheets[1].Name != "Op 2" {
			t.Fatalf("expected Op 1 and Op 2, got %q and %q", wb.Sheets[0].Name, wb.Sheets[1].Name)
		}
		for _, r := range wb.Sheets[0].Rows {
			if r.RowNum >= 13 && (r.Cells["E"] != "" || r.Cells["F"] != "") {
				t.Fatalf("expected no image cell text on data row %d, got E=%q F=%q", r.RowNum, r.Cells["E"], r.Cells["F"])
			}
			if r.RowNum == 37 {
				t.Fatalf("expected long commercial terms row 37 skipped")
			}
		}
	})
}

func TestSpellcheckMatchAndDiff(t *testing.T) {
	t.Run("dedupe gộp dòng trùng và giữ nguồn", func(t *testing.T) {
		in := []excelProduct{
			{Sheet: "Op 1", Row: 17, Sources: []string{"Op 1 · dòng 17"}, Ma: "M7512A", CongSuat: "10W", NhietDo: "3000K"},
			{Sheet: "Op 1", Row: 18, Sources: []string{"Op 1 · dòng 18"}, Ma: "m7512a", CongSuat: "10 W", NhietDo: "3000k"},
			{Sheet: "Op 1", Row: 14, Sources: []string{"Op 1 · dòng 14"}, Ma: "M7512A", CongSuat: "12W", NhietDo: "4000K"},
		}
		out := dedupeExcelProducts(in)
		if len(out) != 2 {
			t.Fatalf("expected 2 unique products, got %d", len(out))
		}
		if len(out[0].Sources) != 2 {
			t.Fatalf("expected 2 merged sources, got %v", out[0].Sources)
		}
	})

	t.Run("phân loại chinh_ta, dinh_dang, noi_dung", func(t *testing.T) {
		cases := []struct {
			db, ex   string
			wantDiff bool
			wantKind string
		}{
			{"Đèn âm trần", "Đèn âm trần", false, ""},
			{"Đèn âm trần", "", false, ""},
			{"Gắn tường", "Gắn tường", true, "dinh_dang"}, // NFD vs NFC
			{"đèn âm  trần", "Đèn âm trần", true, "dinh_dang"},
			{"Đèn âm tràn", "Đèn âm trần", true, "chinh_ta"},
			{"Weathersheild", "Weathershield", true, "chinh_ta"},
			{"Bóng tròn", "Thanh nhôm định hình", true, "noi_dung"},
		}
		for _, tc := range cases {
			diff, kind := classifyFieldDiff(tc.db, tc.ex)
			if diff != tc.wantDiff || kind != tc.wantKind {
				t.Errorf("classifyFieldDiff(%q, %q) = (%v, %q), want (%v, %q)", tc.db, tc.ex, diff, kind, tc.wantDiff, tc.wantKind)
			}
		}
	})

	t.Run("so khớp 3 tầng + phân biệt biến thể", func(t *testing.T) {
		dbRows := []any{
			omap.Of("recordId", "1", "ma", "M7512A", "ten", "Đèn Mars 12W", "thuongHieu", "ADES", "congSuat", "12W", "nhietDo", "4000K",
				"raw", omap.Of("ma_sp", "M7512A", "ten_sp", "Đèn Mars 12W", "thuong_hieu", "ADES")),
			omap.Of("recordId", "2", "ma", "M7512A", "ten", "Đèn Mars 10W", "thuongHieu", "ADES", "congSuat", "10W", "nhietDo", "3000K",
				"raw", omap.Of("ma_sp", "M7512A", "ten_sp", "Đèn Mars 10W", "thuong_hieu", "ADES")),
			omap.Of("recordId", "3", "ma", "D9515", "ten", "Đèn Deco IP65", "thuongHieu", "ADES",
				"raw", omap.Of("ma_sp", "D9515", "ten_sp", "Đèn Deco IP65", "thuong_hieu", "ADES")),
		}
		items := []excelProduct{
			{Ma: "M7512A", Ten: "Đèn Mars 12W", ThuongHieu: "ADES", CongSuat: "12W", NhietDo: "4000K"},  // khớp chuẩn biến thể 1
			{Ma: "M7512A", Ten: "Đèn Mars 10 W", ThuongHieu: "ADES", CongSuat: "10W", NhietDo: "3000K"}, // lỗi định dạng ở biến thể 2
			{Ma: "D9516", Ten: "Đèn Deco IP65", ThuongHieu: "ADES"},                                     // khớp mờ mã lệch 1 ký tự
			{Ma: "ZZ-999", Ten: "Sản phẩm hoàn toàn mới", ThuongHieu: "Khác"},                           // chưa có DB
		}
		acc := &fakeAccess{}
		svc := New(Deps{Access: acc})
		turn := &turn{s: svc, a: staff}
		turn.init(svc)
		out := matchAndDiffProducts(ctxCo(), turn, items, dbRows, spDeny{})
		if out.MatchedClean != 1 {
			t.Fatalf("expected 1 clean match, got %d", out.MatchedClean)
		}
		if len(out.Errors) != 1 || out.Errors[0].Key != "2" {
			t.Fatalf("expected 1 error on recordId=2, got %+v", out.Errors)
		}
		if len(out.Fuzzy) != 1 || out.Fuzzy[0].Key != "3" {
			t.Fatalf("expected 1 fuzzy match on recordId=3, got %+v", out.Fuzzy)
		}
		if len(out.Missing) != 1 || out.Missing[0].Ma != "ZZ-999" {
			t.Fatalf("expected 1 missing item ZZ-999, got %+v", out.Missing)
		}
	})
}

func makeFlatTestXLSX(t *testing.T) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	f.SetSheetName("Sheet1", "SanPham")
	_ = f.SetCellValue("SanPham", "A1", "Mã SP")
	_ = f.SetCellValue("SanPham", "B1", "Tên sản phẩm")
	_ = f.SetCellValue("SanPham", "C1", "Thương hiệu")
	_ = f.SetCellValue("SanPham", "D1", "NCC")
	_ = f.SetCellValue("SanPham", "A2", "SP01")
	_ = f.SetCellValue("SanPham", "B2", "Đèn âm trần chuẩn")
	_ = f.SetCellValue("SanPham", "C2", "Philips")
	_ = f.SetCellValue("SanPham", "D2", "Bí mật NCC")
	_ = f.SetCellValue("SanPham", "A3", "SP02")
	_ = f.SetCellValue("SanPham", "B3", "Đèn kho chung chuẩn")
	_ = f.SetCellValue("SanPham", "C3", "ADES")
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("ghi flat xlsx thử lỗi: %v", err)
	}
	return buf.Bytes()
}

func TestSpellcheckExcelServiceAndAuth(t *testing.T) {
	ruleJSON := `{"skipSheet":false,"headerRow":1,"dataStartRow":2,"stopKeywords":[],"skipPrefixes":[],"columns":[
		{"col":"A","field":"ma","mode":"direct"},
		{"col":"B","field":"ten","mode":"direct"},
		{"col":"C","field":"thuongHieu","mode":"direct"},
		{"col":"D","field":"ncc","mode":"direct"}
	]}`
	data := &spellSpData{
		fakeData: &fakeData{
			products: []any{
				omap.Of("recordId", "10", "ma", "SP01", "ten", "Đèn âm tràn chuẩn", "thuongHieu", "Philips",
					"ncc", "NCC ẨN", "daDuyet", true,
					"raw", omap.Of("ma_sp", "SP01", "ten_sp", "Đèn âm tràn chuẩn", "thuong_hieu", "Philips", "nha_cung_cap", "NCC ẨN")),
				omap.Of("recordId", "20", "ma", "SP02", "ten", "Đèn kho chung sai", "thuongHieu", "ADES", "spChung", true,
					"raw", omap.Of("ma_sp", "SP02", "ten_sp", "Đèn kho chung sai", "thuong_hieu", "ADES")),
			},
		},
		canEdit: true,
	}
	in := SpellcheckInput{FileName: "test.xlsx", Data: makeFlatTestXLSX(t)}

	t.Run("thiếu quyền xem sanpham -> 403", func(t *testing.T) {
		acc := &fakeAccess{noTab: map[string]bool{"sanpham": true}}
		ai := &fakeAI{script: []*gemini.Reply{say(ruleJSON)}}
		svc := New(Deps{Access: acc, Products: data, AI: ai, Now: (&clock{}).now})
		_, err := svc.SpellcheckExcel(ctxCo(), staff, in)
		if code(err) != 403 {
			t.Fatalf("expected 403, got %v", err)
		}
	})

	t.Run("có quyền xem + sửa -> trả báo cáo, proposal chỉ gồm SP riêng, ẩn cột NCC bị deny (0 AI call)", func(t *testing.T) {
		acc := &fakeAccess{denied: map[string]bool{"sanpham/nha_cung_cap": true}}
		ai := &fakeAI{script: []*gemini.Reply{say(ruleJSON)}}
		svc := New(Deps{Access: acc, Products: data, AI: ai, Now: (&clock{}).now})
		res, err := svc.SpellcheckExcel(ctxCo(), staff, in)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ai.calls != 0 {
			t.Fatalf("expected 0 AI calls for standard flat sheet, got %d", ai.calls)
		}
		rawJSON, _ := omap.MarshalString(res)
		if strings.Contains(rawJSON, "NCC ẨN") {
			t.Fatalf("denied column leaked in response: %s", rawJSON)
		}
		props := jsval.AsArray(res.Val("proposals"))
		if len(props) != 1 {
			t.Fatalf("expected 1 proposal (only SP01, not spChung SP02), got %d", len(props))
		}
		pr := jsval.AsMap(props[0])
		if pr.Val("nhom") != "sp" || pr.Val("thaoTac") != "sua" {
			t.Fatalf("expected sp.sua proposal, got %v.%v", pr.Val("nhom"), pr.Val("thaoTac"))
		}
		if len(jsval.AsArray(pr.Val("doiTuong"))) != 1 {
			t.Fatalf("expected 1 target in proposal, got %+v", pr.Val("doiTuong"))
		}
		exec := jsval.AsMap(pr.Val("thucThi"))
		edits := jsval.AsArray(exec.Val("edits"))
		fields := jsval.AsArray(jsval.AsMap(edits[0]).Val("fields"))
		if len(fields) != 1 || jsval.AsMap(fields[0]).Val("lark") != "TÊN SẢN PHẨM" {
			t.Fatalf("expected only ten field editable, got %+v", fields)
		}
		sc := jsval.AsMap(res.Val("spellcheck"))
		if len(jsval.AsArray(sc.Val("errors"))) != 2 {
			t.Fatalf("expected 2 errors reported (including spChung), got %+v", sc.Val("errors"))
		}
		if sum := jsval.AsMap(sc.Val("summary")); sum.Val("aiCalls") != float64(0) {
			t.Fatalf("expected summary.aiCalls=0 for standard sheet, got %v", sum.Val("aiCalls"))
		}
	})

	t.Run("không có quyền sửa -> vẫn trả báo cáo, proposals rỗng", func(t *testing.T) {
		acc := &fakeAccess{noAct: map[string]bool{"sanpham/edit": true}}
		ai := &fakeAI{script: []*gemini.Reply{say(ruleJSON)}}
		svc := New(Deps{Access: acc, Products: data, AI: ai, Now: (&clock{}).now})
		res, err := svc.SpellcheckExcel(ctxCo(), staff, in)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(jsval.AsArray(res.Val("proposals"))) != 0 {
			t.Fatalf("expected empty proposals without edit permission, got %+v", res.Val("proposals"))
		}
	})
}

func TestExtractionRules_ADESSyntheticFile(t *testing.T) {
	samplePath := filepath.Join("testdata", "ades_boq_synthetic.xlsx")
	raw, err := os.ReadFile(samplePath)
	if err != nil {
		t.Fatalf("read synthetic ADES fixture: %v", err)
	}
	wb, err := readExcelForSpellcheck(filepath.Base(samplePath), raw)
	if err != nil {
		t.Fatalf("read ADES failed: %v", err)
	}
	if len(wb.Sheets) != 2 {
		t.Fatalf("expected 2 visible sheets, got %d", len(wb.Sheets))
	}

	// 1. Mẫu gửi AI phải gọn (<= 15 dòng nội dung), có đủ R12 header và R31 tổng kết
	sample := formatSheetSample(wb.Sheets[0])
	sampleLines := strings.Split(strings.TrimSpace(sample), "\n")
	if len(sampleLines) > 16 { // 1 dòng SHEET: + <=15 dòng dữ liệu
		t.Fatalf("sample too long (%d lines):\n%s", len(sampleLines), sample)
	}
	if !strings.Contains(sample, "R12:") || !strings.Contains(sample, "R31:") {
		t.Fatalf("sample missing header R12 or stop marker R31:\n%s", sample)
	}

	// 2. Hai sheet cùng chữ ký tiêu đề, cho phép tái sử dụng quy tắc.
	sig0, sig1 := sheetHeaderSig(wb.Sheets[0]), sheetHeaderSig(wb.Sheets[1])
	if sig0 == "" || sig0 != sig1 {
		t.Fatalf("expected matching header signatures, got %q vs %q", sig0, sig1)
	}

	adesRuleJSON := `{
		"skipSheet": false,
		"headerRow": 12,
		"dataStartRow": 13,
		"stopKeywords": ["TỔNG TIỀN HÀNG"],
		"skipPrefixes": [],
		"columns": [
			{"col": "C", "field": "thuongHieu", "mode": "line", "lineIndex": 0, "dropLines": ["New"]},
			{"col": "D", "mode": "splitFirstRest", "firstField": "dongSanPham", "restField": "ma", "singleTo": "auto"},
			{"col": "I", "field": "dvt", "mode": "direct"}
		],
		"pairedKV": {
			"keyCol": "G",
			"valCol": "H",
			"keyMap": {
				"Loại đèn": "ten",
				"Công suất": "congSuat",
				"Power max": "congSuat",
				"Nhiệt độ màu": "nhietDo",
				"Góc chiếu": "gocChieu",
				"Kích thước": "kichThuoc",
				"Bảo hành": "baoHanh"
			}
		}
	}`
	spec, err := parseExtractionSpec(adesRuleJSON)
	if err != nil {
		t.Fatalf("parse ADES rule failed: %v", err)
	}
	var warns []string
	var all []excelProduct
	for _, sh := range wb.Sheets {
		all = append(all, applyExtractionSpec(sh, spec, &warns)...)
	}
	dedup := dedupeExcelProducts(all)

	findAll := func(ma string) []excelProduct {
		var res []excelProduct
		for _, p := range dedup {
			if p.Ma == ma {
				res = append(res, p)
			}
		}
		return res
	}

	// M9515A dòng 13 (kể cả fallback tự bắt cutout_mm & cri từ pairedKV mà không có trong keyMap)
	m95 := findAll("M9515A")
	if len(m95) != 1 || m95[0].ThuongHieu != "ADES" || m95[0].DongSanPham != "Mars" ||
		m95[0].CongSuat != "15W" || m95[0].NhietDo != "4000K" || m95[0].DVT != "Bộ" {
		t.Fatalf("unexpected M9515A: %+v", m95)
	}
	if m95[0].Extra["cutout_mm"] != "Ø95mm" || m95[0].Extra["loai_chip_led"] != "Ra 95" {
		t.Fatalf("expected pairedKV fallback to capture cutout_mm & loai_chip_led into Extra, got %+v", m95[0].Extra)
	}

	// M7512A phải tách đúng 3 biến thể (12W 4000K, 10W 4000K, 10W 3000K)
	m75 := findAll("M7512A")
	if len(m75) != 3 {
		t.Fatalf("expected 3 M7512A variants, got %d: %+v", len(m75), m75)
	}
	var found10w3k *excelProduct
	for i := range m75 {
		if m75[i].CongSuat == "10W" && m75[i].NhietDo == "3000K" {
			found10w3k = &m75[i]
		}
	}
	if found10w3k == nil || len(found10w3k.Sources) != 4 {
		t.Fatalf("expected M7512A 10W 3000K merged across Op 1/Op 2 rows 17 & 18, got %+v", found10w3k)
	}
	for _, source := range []string{"Op 1 · dòng 17", "Op 1 · dòng 18", "Op 2 · dòng 17", "Op 2 · dòng 18"} {
		if !containsStr(found10w3k.Sources, source) {
			t.Errorf("expected merged source %q, got %v", source, found10w3k.Sources)
		}
	}

	// RW13506-02 phải giữ nguyên văn Unicode NFD "Gắn tường ,  IP65, white"
	rw := findAll("RW13506-02")
	if len(rw) != 1 || rw[0].Ten != "Gắn tường ,  IP65, white" {
		t.Fatalf("expected verbatim NFD text for RW13506-02, got %+v", rw)
	}

	// Element dòng 28 nối đúng mã "60/220-240/24 G2", congSuat "60W" và fallback chi_so_ip "20"
	el := findAll("60/220-240/24 G2")
	if len(el) != 1 || el[0].ThuongHieu != "Osram" || el[0].DongSanPham != "Element" || el[0].CongSuat != "60W" {
		t.Fatalf("unexpected Osram Element 60W: %+v", el)
	}
	if el[0].Extra["chi_so_ip"] != "20" {
		t.Fatalf("expected pairedKV fallback to capture chi_so_ip=20, got %+v", el[0].Extra)
	}

	// Kawasan CẢM BIẾN: ma rỗng, ten = "CẢM BIẾN"
	foundCamBien := false
	for _, p := range dedup {
		if p.Row >= 31 {
			t.Fatalf("stopKeyword failed, extracted product at or after summary row: %+v", p)
		}
		if p.ThuongHieu == "Kawasan" && p.Ten == "CẢM BIẾN" && p.Ma == "" {
			foundCamBien = true
		}
		if strings.Contains(strings.ToUpper(p.Ten), "TỔNG TIỀN") || strings.Contains(strings.ToUpper(p.Ma), "TỔNG TIỀN") {
			t.Fatalf("stopKeyword failed, extracted summary row: %+v", p)
		}
	}
	if !foundCamBien {
		t.Fatalf("expected Kawasan CẢM BIẾN with empty ma")
	}
}

func TestSpellcheckLargeFileSingleAICall(t *testing.T) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	f.SetSheetName("Sheet1", "Part1")
	_, _ = f.NewSheet("Part2")
	for _, sh := range []string{"Part1", "Part2"} {
		_ = f.SetCellValue(sh, "A1", "Mã SP")
		_ = f.SetCellValue(sh, "B1", "Tên\nMã SP")
		_ = f.SetCellValue(sh, "C1", "Thương hiệu")
		_ = f.SetCellValue(sh, "D1", "Thông số sản phẩm")
		for i := 1; i <= 250; i++ {
			row := i + 1
			idx := i
			if sh == "Part2" {
				idx += 250
			}
			_ = f.SetCellValue(sh, "A"+strconv.Itoa(row), "SP-"+strconv.Itoa(idx))
			_ = f.SetCellValue(sh, "B"+strconv.Itoa(row), "Đèn LED số "+strconv.Itoa(idx))
			_ = f.SetCellValue(sh, "C"+strconv.Itoa(row), "ADES")
		}
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("write large xlsx failed: %v", err)
	}

	ruleJSON := `{"skipSheet":false,"headerRow":1,"dataStartRow":2,"stopKeywords":[],"columns":[
		{"col":"A","field":"ma","mode":"direct"},
		{"col":"B","field":"ten","mode":"direct"},
		{"col":"C","field":"thuongHieu","mode":"direct"}
	]}`
	data := &spellSpData{
		fakeData: &fakeData{
			products: []any{
				omap.Of("recordId", "499", "ma", "SP-499", "ten", "Đèn LÉD số 499", "thuongHieu", "ADES",
					"raw", omap.Of("ma_sp", "SP-499", "ten_sp", "Đèn LÉD số 499", "thuong_hieu", "ADES")),
			},
		},
		canEdit: true,
	}
	ai := &fakeAI{script: []*gemini.Reply{say(ruleJSON)}}
	svc := New(Deps{Access: &fakeAccess{}, Products: data, AI: ai, Now: (&clock{}).now})
	res, err := svc.SpellcheckExcel(ctxCo(), staff, SpellcheckInput{FileName: "large.xlsx", Data: buf.Bytes()})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ai.calls != 1 {
		t.Fatalf("expected O(1) single AI call for 500 rows / 2 identical-header sheets, got %d", ai.calls)
	}
	sc := jsval.AsMap(res.Val("spellcheck"))
	sum := jsval.AsMap(sc.Val("summary"))
	if sum.Val("extracted") != float64(500) || sum.Val("aiCalls") != float64(1) {
		t.Fatalf("unexpected summary: extracted=%v aiCalls=%v", sum.Val("extracted"), sum.Val("aiCalls"))
	}
	errs := jsval.AsArray(sc.Val("errors"))
	if len(errs) != 1 || jsval.AsMap(errs[0]).Val("ma") != "SP-499" {
		t.Fatalf("expected error caught on row 499 (SP-499), got %+v", errs)
	}

	// Lần quét thứ 2 cùng bố cục trên cùng Service phải dùng cache spec -> 0 lần gọi AI thêm
	res2, err := svc.SpellcheckExcel(ctxCo(), staff, SpellcheckInput{FileName: "large.xlsx", Data: buf.Bytes()})
	if err != nil {
		t.Fatalf("second scan failed: %v", err)
	}
	if ai.calls != 1 {
		t.Fatalf("expected cached extractionSpec (still 1 total AI call), got %d", ai.calls)
	}
	sum2 := jsval.AsMap(jsval.AsMap(res2.Val("spellcheck")).Val("summary"))
	if sum2.Val("aiCalls") != float64(0) {
		t.Fatalf("expected summary.aiCalls=0 on second cached scan, got %v", sum2.Val("aiCalls"))
	}
}

func TestSpellcheckFullScanWideLongAndStreaming(t *testing.T) {
	t.Run("quét >35 cột, mô tả dài >1000 ký tự, thông số ngành mở rộng, chặn giá và ẩn quyền thongSo", func(t *testing.T) {
		f := excelize.NewFile()
		defer func() { _ = f.Close() }()
		f.SetSheetName("Sheet1", "Wide")
		// 38 cột: để trống phần lớn giữa để đẩy cột thật ra sau cột 35 (AJ, AK, AL)
		_ = f.SetCellValue("Wide", "A1", "Mã SP")
		_ = f.SetCellValue("Wide", "B1", "Tên sản phẩm")
		_ = f.SetCellValue("Wide", "C1", "Giá bán lẻ")
		_ = f.SetCellValue("Wide", "D1", "Chiết khấu đại lý (%)")
		_ = f.SetCellValue("Wide", "AJ1", "Hạng mục")
		_ = f.SetCellValue("Wide", "AK1", "Chỉ số IP")
		_ = f.SetCellValue("Wide", "AL1", "Tính năng nổi bật")
		longDesc := strings.Repeat("Thiết kế chống ẩm bền bỉ. ", 45) + "CHUỖI_CUỐI_MÔ_TẢ"
		_ = f.SetCellValue("Wide", "A2", "SP-W1")
		_ = f.SetCellValue("Wide", "B2", "Đèn ngoài trời")
		_ = f.SetCellValue("Wide", "C2", "9999999")
		_ = f.SetCellValue("Wide", "D2", "45")
		_ = f.SetCellValue("Wide", "AJ2", "Đèn sân vườn")
		_ = f.SetCellValue("Wide", "AK2", "IP65")
		_ = f.SetCellValue("Wide", "AL2", longDesc)

		var buf bytes.Buffer
		if err := f.Write(&buf); err != nil {
			t.Fatalf("write wide xlsx failed: %v", err)
		}

		data := &spellSpData{
			fakeData: &fakeData{
				products: []any{
					omap.Of("recordId", "1", "ma", "SP-W1", "ten", "Đèn ngoài trời", "hangMuc", "Đèn sân vươn", "capBaoVe", "IP54", "tinhNang", "Mô tả cũ",
						"giaBanLe", 5000000.0,
						"raw", omap.Of("ma_sp", "SP-W1", "ten_sp", "Đèn ngoài trời", "hang_muc", "Đèn sân vươn", "chi_so_ip", "IP54", "tinh_nang", "Mô tả cũ", "gia_ban_le", "5000000")),
				},
			},
			canEdit: true,
		}
		ai := &fakeAI{script: []*gemini.Reply{}}
		svc := New(Deps{Access: &fakeAccess{}, Products: data, AI: ai, Now: (&clock{}).now})
		res, err := svc.SpellcheckExcel(ctxCo(), staff, SpellcheckInput{FileName: "wide.xlsx", Data: buf.Bytes()})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ai.calls != 0 {
			t.Fatalf("expected 0 AI calls on standard wide sheet, got %d", ai.calls)
		}
		rawJSON, _ := omap.MarshalString(res)
		if strings.Contains(rawJSON, "9999999") || strings.Contains(rawJSON, "gia_ban_le") {
			t.Fatalf("price column leaked into spellcheck result: %s", rawJSON)
		}
		if !strings.Contains(rawJSON, "CHUỖI_CUỐI_MÔ_TẢ") {
			t.Fatalf("long description (>1000 chars) was truncated: %s", rawJSON)
		}
		errs := jsval.AsArray(jsval.AsMap(res.Val("spellcheck")).Val("errors"))
		if len(errs) != 1 {
			t.Fatalf("expected 1 product error, got %+v", errs)
		}
		diffs := jsval.AsArray(jsval.AsMap(errs[0]).Val("diffs"))
		if len(diffs) != 3 {
			t.Fatalf("expected 3 diffs (hang_muc, chi_so_ip, tinh_nang), got %+v", diffs)
		}
		props := jsval.AsArray(res.Val("proposals"))
		if len(props) != 1 {
			t.Fatalf("expected 1 editable proposal for extended text fields, got %d", len(props))
		}

		// Khi bị ẩn mục thongSo: chi_so_ip không được đối chiếu hoặc trả về
		accHide := &fakeAccess{denied: map[string]bool{"sanpham/thongSo": true}}
		svcHide := New(Deps{Access: accHide, Products: data, AI: ai, Now: (&clock{}).now})
		resHide, err := svcHide.SpellcheckExcel(ctxCo(), staff, SpellcheckInput{FileName: "wide.xlsx", Data: buf.Bytes()})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		hideJSON, _ := omap.MarshalString(resHide)
		if strings.Contains(hideJSON, "IP54") || strings.Contains(hideJSON, "IP65") {
			t.Fatalf("denied thongSo leaked: %s", hideJSON)
		}
	})

	t.Run("streaming > 2500 dòng trên 1 sheet không bị cắt ở 2000", func(t *testing.T) {
		f := excelize.NewFile()
		defer func() { _ = f.Close() }()
		f.SetSheetName("Sheet1", "Big")
		_ = f.SetCellValue("Big", "A1", "Mã SP")
		_ = f.SetCellValue("Big", "B1", "Tên sản phẩm")
		_ = f.SetCellValue("Big", "C1", "Thương hiệu")
		for i := 1; i <= 2500; i++ {
			r := strconv.Itoa(i + 1)
			_ = f.SetCellValue("Big", "A"+r, "B-"+strconv.Itoa(i))
			_ = f.SetCellValue("Big", "B"+r, "Sản phẩm "+strconv.Itoa(i))
			_ = f.SetCellValue("Big", "C"+r, "ADES")
		}
		var buf bytes.Buffer
		if err := f.Write(&buf); err != nil {
			t.Fatalf("write big xlsx failed: %v", err)
		}
		ai := &fakeAI{}
		svc := New(Deps{Access: &fakeAccess{}, Products: &fakeData{}, AI: ai, Now: (&clock{}).now})
		res, err := svc.SpellcheckExcel(ctxCo(), staff, SpellcheckInput{FileName: "big.xlsx", Data: buf.Bytes()})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		sum := jsval.AsMap(jsval.AsMap(res.Val("spellcheck")).Val("summary"))
		if sum.Val("extracted") != float64(2500) || sum.Val("aiCalls") != float64(0) {
			t.Fatalf("expected 2500 extracted with 0 AI calls, got extracted=%v aiCalls=%v", sum.Val("extracted"), sum.Val("aiCalls"))
		}
	})

	t.Run("file mẫu An Cường thật ở gốc repo: 0 AI call", func(t *testing.T) {
		p := filepath.Join("..", "..", "..", "..", "Du_Lieu_Mau_Cua_Giau_Khuon_An_Cuong.xlsx")
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Skip("không có file mẫu An Cường")
		}
		ai := &fakeAI{}
		svc := New(Deps{Access: &fakeAccess{}, Products: &fakeData{}, AI: ai, Now: (&clock{}).now})
		res, err := svc.SpellcheckExcel(ctxCo(), staff, SpellcheckInput{FileName: filepath.Base(p), Data: raw})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ai.calls != 0 {
			t.Fatalf("expected 0 AI calls for An Cường standard template, got %d", ai.calls)
		}
		sum := jsval.AsMap(jsval.AsMap(res.Val("spellcheck")).Val("summary"))
		if jsval.Num0(sum.Val("extracted")) < 4 {
			t.Fatalf("expected >=4 products extracted from An Cường template, got %v", sum.Val("extracted"))
		}
	})
}

func TestExtractionRules_EdgeCases(t *testing.T) {
	t.Run("skipSheet true", func(t *testing.T) {
		spec, err := parseExtractionSpec(`{"skipSheet":true}`)
		if err != nil || !spec.SkipSheet {
			t.Fatalf("expected skipSheet=true, got %+v err=%v", spec, err)
		}
		sh := excelSheetData{Name: "ColorMap", Rows: []excelRowData{{RowNum: 1, Cells: map[string]string{"A": "x"}}}}
		if got := applyExtractionSpec(sh, spec, nil); len(got) != 0 {
			t.Fatalf("expected no products for skipped sheet, got %+v", got)
		}
	})

	t.Run("bỏ VD, cảnh báo lệch pairedKV, inlineKV, regex", func(t *testing.T) {
		spec, err := parseExtractionSpec(`{
			"headerRow": 1, "dataStartRow": 2,
			"columns": [
				{"col": "A", "field": "ma", "mode": "direct"},
				{"col": "B", "field": "congSuat", "mode": "regex", "pattern": "(\\d+W)"}
			],
			"pairedKV": {"keyCol": "C", "valCol": "D", "keyMap": {"Bảo hành": "baoHanh", "Nhiệt độ màu": "nhietDo"}},
			"inlineKV": {"col": "E", "sep": ":", "keyMap": {"Màu sắc": "mauSac", "Thương hiệu": "thuongHieu"}}
		}`)
		if err != nil {
			t.Fatalf("parse failed: %v", err)
		}
		sh := excelSheetData{
			Name:       "Mix",
			ColLetters: []string{"A", "B", "C", "D", "E"},
			Rows: []excelRowData{
				{RowNum: 1, Cells: map[string]string{"A": "Ma", "B": "Ten", "C": "Key", "D": "Val", "E": "Extra"}},
				{RowNum: 2, Cells: map[string]string{"A": "VD: SP00", "B": "10W"}},
				{RowNum: 3, Cells: map[string]string{
					"A": "SP01",
					"B": "Đèn rọi 15W góc hẹp",
					"C": "Bảo hành\nNhiệt độ màu\nDư nhãn",
					"D": "3 năm\n4000K",
					"E": "Màu sắc: Đen\nThương hiệu: ADES",
				}},
			},
		}
		var warns []string
		got := applyExtractionSpec(sh, spec, &warns)
		if len(got) != 1 {
			t.Fatalf("expected 1 row (VD skipped), got %+v", got)
		}
		p := got[0]
		if p.Ma != "SP01" || p.CongSuat != "15W" || p.BaoHanh != "3 năm" || p.NhietDo != "4000K" || p.MauSac != "Đen" || p.ThuongHieu != "ADES" {
			t.Fatalf("unexpected extracted fields: %+v", p)
		}
		if len(warns) != 1 || !strings.Contains(warns[0], "3/2") {
			t.Fatalf("expected pairedKV mismatch warning, got %v", warns)
		}
	})

	t.Run("fallback bóc trực tiếp khi AI trả JSON quy tắc không hợp lệ", func(t *testing.T) {
		badRule := `{"skipSheet":false,"columns":[]}`
		fallbackExtract := `{"products":[{"row":2,"ma":"SP01","ten":"Đèn âm trần chuẩn"}]}`
		ai := &fakeAI{script: []*gemini.Reply{say(badRule), say(fallbackExtract)}}
		data := &spellSpData{
			fakeData: &fakeData{
				products: []any{
					omap.Of("recordId", "1", "ma", "SP01", "ten", "Đèn âm tràn chuẩn",
						"raw", omap.Of("ma_sp", "SP01", "ten_sp", "Đèn âm tràn chuẩn")),
				},
			},
			canEdit: false,
		}
		svc := New(Deps{Access: &fakeAccess{}, Products: data, AI: ai, Now: (&clock{}).now})
		res, err := svc.SpellcheckExcel(ctxCo(), staff, SpellcheckInput{FileName: "bad.xlsx", Data: makeTestXLSX(t)})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ai.calls != 2 {
			t.Fatalf("expected 2 AI calls (1 bad rule + 1 fallback), got %d", ai.calls)
		}
		sc := jsval.AsMap(res.Val("spellcheck"))
		if len(jsval.AsArray(sc.Val("errors"))) != 1 {
			t.Fatalf("expected fallback to still catch SP01 error, got %+v", sc.Val("errors"))
		}
		if len(jsval.AsArray(sc.Val("warnings"))) == 0 {
			t.Fatalf("expected warning explaining fallback")
		}
	})
}

func TestSpellcheckRescanFixes(t *testing.T) {
	t.Run("chuẩn hoá kích thước và bảo hành", func(t *testing.T) {
		dimCases := []struct {
			db, ex   string
			wantDiff bool
		}{
			{"Ø114×H105mm", "Ø114*105mm", false},
			{"Ø85×H94mm", "Ø85*H94mm", false},
			{"Ø114×H105mm", "Ø114*105", false},
			{"L600 × W600 × H35mm", "600*600*35mm", false},
			{"600x1200cm", "600x1200mm", true},
			{"Ø114×H105mm", "Ø114*115mm", true},
		}
		for _, tc := range dimCases {
			got, _ := classifyDimensionDiff(tc.db, tc.ex)
			if got != tc.wantDiff {
				t.Errorf("classifyDimensionDiff(%q, %q) = %v, want %v", tc.db, tc.ex, got, tc.wantDiff)
			}
		}

		warCases := []struct {
			db, ex   string
			wantDiff bool
		}{
			{"3 năm", "3 năm.", false},
			{"3 năm", "36 tháng", false},
			{"3 năm", "3", false},
			{"3 năm", "2 năm", true},
			{"3 năm", "3 năm (nguồn 2 năm)", true},
		}
		for _, tc := range warCases {
			got, _ := classifyWarrantyDiff(tc.db, tc.ex)
			if got != tc.wantDiff {
				t.Errorf("classifyWarrantyDiff(%q, %q) = %v, want %v", tc.db, tc.ex, got, tc.wantDiff)
			}
		}
	})

	t.Run("phân tách Errors và Reference sau khi sửa xong lỗi text", func(t *testing.T) {
		dbRows := []any{
			omap.Of("recordId", "1", "ma", "M9515A", "ten", "Đèn âm trần", "thuongHieu", "ADES",
				"kichThuocVS", "Ø114×H105mm", "baoHanh", "3 năm",
				"raw", omap.Of("ma_sp", "M9515A", "ten_sp", "Đèn âm trần", "thuong_hieu", "ADES", "bao_hanh_nam", "3")),
			omap.Of("recordId", "2", "ma", "H7507C", "ten", "Đèn rọi", "thuongHieu", "ADES",
				"gocChieu", "15°/24°",
				"raw", omap.Of("ma_sp", "H7507C", "ten_sp", "Đèn rọi", "thuong_hieu", "ADES", "goc_chieu_deg", "15/24")),
			omap.Of("recordId", "3", "ma", "B3801S", "ten", "Đèn cầu thang cu", "thuongHieu", "ADES",
				"gocChieu", "15°/24°",
				"raw", omap.Of("ma_sp", "B3801S", "ten_sp", "Đèn cầu thang cu", "thuong_hieu", "ADES", "goc_chieu_deg", "15/24")),
		}
		items := []excelProduct{
			{Ma: "M9515A", Ten: "Đèn âm trần", ThuongHieu: "ADES", KichThuoc: "Ø114*105mm", BaoHanh: "3 năm."},
			{Ma: "H7507C", Ten: "Đèn rọi", ThuongHieu: "ADES", GocChieu: "15°/24°, xoay 360°"},
			{Ma: "B3801S", Ten: "Đèn cầu thang chuẩn", ThuongHieu: "ADES", GocChieu: "15°/24°, xoay 360°"},
		}
		svc := New(Deps{Access: &fakeAccess{}})
		tr := &turn{s: svc, a: staff}
		tr.init(svc)
		out := matchAndDiffProducts(ctxCo(), tr, items, dbRows, spDeny{})
		if out.MatchedClean != 1 {
			t.Fatalf("expected 1 clean match (M9515A), got %d", out.MatchedClean)
		}
		if len(out.Reference) != 1 || out.Reference[0].Ma != "H7507C" {
			t.Fatalf("expected H7507C in Reference, got %+v", out.Reference)
		}
		if len(out.Errors) != 1 || out.Errors[0].Ma != "B3801S" {
			t.Fatalf("expected B3801S in Errors, got %+v", out.Errors)
		}
		if len(out.Errors[0].Diffs) != 2 || !out.Errors[0].Diffs[0].Editable || out.Errors[0].Diffs[1].Editable {
			t.Fatalf("expected editable diff sorted before reference diff, got %+v", out.Errors[0].Diffs)
		}

		// Kiểm tra mức SpellcheckExcel: summary.reference=1, summary.withErrors=0, tạo 1 proposal scope=reference
		f := excelize.NewFile()
		defer func() { _ = f.Close() }()
		f.SetSheetName("Sheet1", "BOQ")
		_ = f.SetCellValue("BOQ", "A1", "Mã SP")
		_ = f.SetCellValue("BOQ", "B1", "Tên\nMã SP")
		_ = f.SetCellValue("BOQ", "C1", "Góc chiếu")
		_ = f.SetCellValue("BOQ", "A2", "H7507C")
		_ = f.SetCellValue("BOQ", "B2", "Đèn rọi")
		_ = f.SetCellValue("BOQ", "C2", "15°/24°, xoay 360°")
		var buf bytes.Buffer
		if err := f.Write(&buf); err != nil {
			t.Fatalf("write xlsx failed: %v", err)
		}
		ruleJSON := `{"skipSheet":false,"headerRow":1,"dataStartRow":2,"columns":[
			{"col":"A","field":"ma","mode":"direct"},
			{"col":"B","field":"ten","mode":"direct"},
			{"col":"C","field":"gocChieu","mode":"direct"}
		]}`
		data := &spellSpData{fakeData: &fakeData{products: dbRows[1:2]}, canEdit: true}
		ai := &fakeAI{script: []*gemini.Reply{say(ruleJSON)}}
		svcAPI := New(Deps{Access: &fakeAccess{}, Products: data, AI: ai, Now: (&clock{}).now})
		res, err := svcAPI.SpellcheckExcel(ctxCo(), staff, SpellcheckInput{FileName: "ref.xlsx", Data: buf.Bytes()})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		sc := jsval.AsMap(res.Val("spellcheck"))
		sum := jsval.AsMap(sc.Val("summary"))
		if sum.Val("reference") != float64(1) || sum.Val("withErrors") != float64(0) {
			t.Fatalf("expected summary reference=1 withErrors=0, got ref=%v err=%v", sum.Val("reference"), sum.Val("withErrors"))
		}
		if len(jsval.AsArray(sc.Val("reference"))) != 1 {
			t.Fatalf("expected 1 reference item in payload, got %+v", sc.Val("reference"))
		}
		props := jsval.AsArray(res.Val("proposals"))
		if len(props) != 1 {
			t.Fatalf("expected 1 reference proposal, got %d", len(props))
		}
		pr := jsval.AsMap(props[0])
		if pr.Val("nhom") != "sp" || pr.Val("thaoTac") != "sua" {
			t.Fatalf("expected sp.sua proposal, got %v.%v", pr.Val("nhom"), pr.Val("thaoTac"))
		}
		exec := jsval.AsMap(pr.Val("thucThi"))
		if exec.Val("scope") != "reference" {
			t.Fatalf("expected thucThi.scope=reference, got %v", exec.Val("scope"))
		}
		edits := jsval.AsArray(exec.Val("edits"))
		if len(edits) != 1 {
			t.Fatalf("expected 1 edit, got %d", len(edits))
		}
		fields := jsval.AsArray(jsval.AsMap(edits[0]).Val("fields"))
		if len(fields) != 1 || jsval.AsMap(fields[0]).Val("lark") != "GÓC CHIẾU (°)" || jsval.AsMap(fields[0]).Val("sau") != "15°/24°, xoay 360°" {
			t.Fatalf("expected GÓC CHIẾU (°) -> 15°/24°, xoay 360°, got %+v", fields)
		}
		if !strings.Contains(jsval.S(res.Val("reply")), "thông số tham khảo") {
			t.Fatalf("expected reply to mention reference count, got %q", jsval.S(res.Val("reply")))
		}
	})

	t.Run("bọc an toàn ô 1 dòng mã SP cho mode line và splitFirstRest singleTo first", func(t *testing.T) {
		sh := excelSheetData{
			Name:       "BOQ",
			ColLetters: []string{"D", "G"},
			Rows: []excelRowData{
				{RowNum: 12, Cells: map[string]string{"D": "Tên\nMã SP", "G": "Tên"}},
				{RowNum: 13, Cells: map[string]string{"D": "Mars\nM9515A", "G": "Đèn Mars"}},
				{RowNum: 14, Cells: map[string]string{"D": "RW13506-02", "G": "Đèn tường"}},
				{RowNum: 15, Cells: map[string]string{"D": "CLS42010", "G": "Đèn ray"}},
				{RowNum: 16, Cells: map[string]string{"D": "V1616", "G": "Thanh nhôm V"}},
				{RowNum: 17, Cells: map[string]string{"D": "U1307", "G": "Thanh nhôm U"}},
				{RowNum: 18, Cells: map[string]string{"D": "Element\n 60/220-\n240/24 G2", "G": "Nguồn LED"}},
				{RowNum: 19, Cells: map[string]string{"D": "CẢM BIẾN", "G": ""}},
			},
		}

		// Case 1: AI sinh 2 rule mode "line" (lineIndex:0 -> dongSanPham, lineIndex:1 -> ma)
		lineSpec, err := parseExtractionSpec(`{
			"headerRow": 12, "dataStartRow": 13,
			"columns": [
				{"col": "D", "field": "dongSanPham", "mode": "line", "lineIndex": 0},
				{"col": "D", "field": "ma", "mode": "line", "lineIndex": 1},
				{"col": "G", "field": "ten", "mode": "direct"}
			]
		}`)
		if err != nil {
			t.Fatalf("parse lineSpec failed: %v", err)
		}
		gotLine := applyExtractionSpec(sh, lineSpec, nil)
		byRow := map[int]excelProduct{}
		for _, p := range gotLine {
			byRow[p.Row] = p
		}
		if byRow[13].DongSanPham != "Mars" || byRow[13].Ma != "M9515A" {
			t.Fatalf("row 13 unexpected: %+v", byRow[13])
		}
		for _, tc := range []struct {
			row int
			ma  string
		}{{14, "RW13506-02"}, {15, "CLS42010"}, {16, "V1616"}, {17, "U1307"}} {
			p := byRow[tc.row]
			if p.Ma != tc.ma || p.DongSanPham != "" {
				t.Fatalf("line mode row %d: expected ma=%q dong=\"\", got %+v", tc.row, tc.ma, p)
			}
		}
		if byRow[18].DongSanPham != "Element" || byRow[18].Ma != "60/220-240/24 G2" {
			t.Fatalf("line mode wrapped code row 18 unexpected: %+v", byRow[18])
		}

		// Case 2: AI sinh splitFirstRest với singleTo:"first"
		splitSpec, err := parseExtractionSpec(`{
			"headerRow": 12, "dataStartRow": 13,
			"columns": [
				{"col": "D", "mode": "splitFirstRest", "firstField": "dongSanPham", "restField": "ma", "singleTo": "first"},
				{"col": "G", "field": "ten", "mode": "direct"}
			]
		}`)
		if err != nil {
			t.Fatalf("parse splitSpec failed: %v", err)
		}
		gotSplit := applyExtractionSpec(sh, splitSpec, nil)
		byRowS := map[int]excelProduct{}
		for _, p := range gotSplit {
			byRowS[p.Row] = p
		}
		for _, tc := range []struct {
			row int
			ma  string
		}{{14, "RW13506-02"}, {15, "CLS42010"}, {16, "V1616"}, {17, "U1307"}} {
			p := byRowS[tc.row]
			if p.Ma != tc.ma || p.DongSanPham != "" {
				t.Fatalf("splitFirstRest singleTo=first row %d: expected ma=%q dong=\"\", got %+v", tc.row, tc.ma, p)
			}
		}
		if byRowS[19].Ma != "" {
			t.Fatalf("expected CẢM BIẾN not mistaken as code, got %+v", byRowS[19])
		}
	})
}

func TestSpellcheckReferenceProposalsAndNumbers(t *testing.T) {
	t.Run("parseExcelNumber", func(t *testing.T) {
		cases := []struct {
			in   string
			want float64
			ok   bool
		}{
			{"850", 850, true},
			{"850 lm", 850, true},
			{"1.200 lm", 1200, true},
			{"12,5 mm.", 12.5, true},
			{"Ø114mm", 114, true},
			{"800-1000 lm", 0, false},
			{"Ø114×H105mm", 0, false},
			{"-10", 0, false},
			{"theo hãng", 0, false},
			{"", 0, false},
		}
		for _, tc := range cases {
			got, ok := parseExcelNumber(tc.in)
			if ok != tc.ok || (ok && got != tc.want) {
				t.Errorf("parseExcelNumber(%q) = (%v, %v), want (%v, %v)", tc.in, got, ok, tc.want, tc.ok)
			}
		}
	})

	t.Run("tách riêng proposal errors và reference, bỏ qua spChung", func(t *testing.T) {
		f := excelize.NewFile()
		defer func() { _ = f.Close() }()
		f.SetSheetName("Sheet1", "Sheet1")
		_ = f.SetCellValue("Sheet1", "A1", "Mã sản phẩm")
		_ = f.SetCellValue("Sheet1", "B1", "Tên sản phẩm")
		_ = f.SetCellValue("Sheet1", "C1", "Góc chiếu (°)")
		_ = f.SetCellValue("Sheet1", "A2", "ERR1")
		_ = f.SetCellValue("Sheet1", "B2", "Đèn lỗi mới")
		_ = f.SetCellValue("Sheet1", "C2", "36°")
		_ = f.SetCellValue("Sheet1", "A3", "REF1")
		_ = f.SetCellValue("Sheet1", "B3", "Đèn tham khảo")
		_ = f.SetCellValue("Sheet1", "C3", "24°")
		_ = f.SetCellValue("Sheet1", "A4", "REF2")
		_ = f.SetCellValue("Sheet1", "B4", "Đèn kho chung")
		_ = f.SetCellValue("Sheet1", "C4", "60°")
		var buf bytes.Buffer
		if err := f.Write(&buf); err != nil {
			t.Fatalf("write xlsx failed: %v", err)
		}
		dbRows := []any{
			omap.Of("recordId", "1", "ma", "ERR1", "ten", "Đèn lỗi cũ", "gocChieu", "15°",
				"raw", omap.Of("ma_sp", "ERR1", "ten_sp", "Đèn lỗi cũ", "goc_chieu_deg", "15")),
			omap.Of("recordId", "2", "ma", "REF1", "ten", "Đèn tham khảo", "gocChieu", "15°",
				"raw", omap.Of("ma_sp", "REF1", "ten_sp", "Đèn tham khảo", "goc_chieu_deg", "15")),
			omap.Of("recordId", "3", "ma", "REF2", "ten", "Đèn kho chung", "gocChieu", "15°", "spChung", true,
				"raw", omap.Of("ma_sp", "REF2", "ten_sp", "Đèn kho chung", "goc_chieu_deg", "15")),
		}
		data := &spellSpData{fakeData: &fakeData{products: dbRows}, canEdit: true}
		ai := &fakeAI{}
		svc := New(Deps{Access: &fakeAccess{}, Products: data, AI: ai, Now: (&clock{}).now})
		res, err := svc.SpellcheckExcel(ctxCo(), staff, SpellcheckInput{FileName: "both.xlsx", Data: buf.Bytes()})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		props := jsval.AsArray(res.Val("proposals"))
		if len(props) != 2 {
			t.Fatalf("expected 2 proposals (errors + reference), got %d", len(props))
		}
		pErr := jsval.AsMap(jsval.AsMap(props[0]).Val("thucThi"))
		pRef := jsval.AsMap(jsval.AsMap(props[1]).Val("thucThi"))
		if pErr.Val("scope") != "errors" || pRef.Val("scope") != "reference" {
			t.Fatalf("expected scopes errors then reference, got %v and %v", pErr.Val("scope"), pRef.Val("scope"))
		}
		errEdits := jsval.AsArray(pErr.Val("edits"))
		errFields := jsval.AsArray(jsval.AsMap(errEdits[0]).Val("fields"))
		if len(errFields) != 1 || jsval.AsMap(errFields[0]).Val("lark") != "TÊN SẢN PHẨM" {
			t.Fatalf("expected errors proposal only has TÊN SẢN PHẨM, got %+v", errFields)
		}
		refEdits := jsval.AsArray(pRef.Val("edits"))
		if len(refEdits) != 1 || jsval.AsMap(refEdits[0]).Val("key") != "2" {
			t.Fatalf("expected reference proposal only has REF1 (key=2, skip spChung), got %+v", refEdits)
		}
		refFields := jsval.AsArray(jsval.AsMap(refEdits[0]).Val("fields"))
		if len(refFields) != 1 || jsval.AsMap(refFields[0]).Val("lark") != "GÓC CHIẾU (°)" {
			t.Fatalf("expected reference proposal only has GÓC CHIẾU (°), got %+v", refFields)
		}

		// Không có quyền sửa -> 0 proposal kể cả reference
		accNoEdit := &fakeAccess{noAct: map[string]bool{"sanpham/edit": true}}
		svcNoEdit := New(Deps{Access: accNoEdit, Products: data, AI: ai, Now: (&clock{}).now})
		resNoEdit, err := svcNoEdit.SpellcheckExcel(ctxCo(), staff, SpellcheckInput{FileName: "both.xlsx", Data: buf.Bytes()})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(jsval.AsArray(resNoEdit.Val("proposals"))) != 0 {
			t.Fatalf("expected 0 proposals without edit permission, got %+v", resNoEdit.Val("proposals"))
		}
	})

	t.Run("cột số ở tab Tham khảo: quy đổi bảo hành, parse quang thông, bỏ qua chữ thuần", func(t *testing.T) {
		f := excelize.NewFile()
		defer func() { _ = f.Close() }()
		f.SetSheetName("Sheet1", "Sheet1")
		_ = f.SetCellValue("Sheet1", "A1", "Mã sản phẩm")
		_ = f.SetCellValue("Sheet1", "B1", "Tên sản phẩm")
		_ = f.SetCellValue("Sheet1", "C1", "Bảo hành (năm)")
		_ = f.SetCellValue("Sheet1", "D1", "Quang thông (lm)")
		_ = f.SetCellValue("Sheet1", "A2", "NUM1")
		_ = f.SetCellValue("Sheet1", "B2", "Đèn số 1")
		_ = f.SetCellValue("Sheet1", "C2", "24 tháng")
		_ = f.SetCellValue("Sheet1", "D2", "1.200 lm")
		_ = f.SetCellValue("Sheet1", "A3", "NUM2")
		_ = f.SetCellValue("Sheet1", "B3", "Đèn số 2")
		_ = f.SetCellValue("Sheet1", "C3", "theo hãng")
		_ = f.SetCellValue("Sheet1", "D3", "")
		var buf bytes.Buffer
		if err := f.Write(&buf); err != nil {
			t.Fatalf("write xlsx failed: %v", err)
		}
		dbRows := []any{
			omap.Of("recordId", "10", "ma", "NUM1", "ten", "Đèn số 1", "baoHanh", "1 năm", "quangThong", "900lm",
				"raw", omap.Of("ma_sp", "NUM1", "ten_sp", "Đèn số 1", "bao_hanh_nam", 1.0, "quang_thong_lm", 900.0)),
			omap.Of("recordId", "11", "ma", "NUM2", "ten", "Đèn số 2", "baoHanh", "1 năm",
				"raw", omap.Of("ma_sp", "NUM2", "ten_sp", "Đèn số 2", "bao_hanh_nam", 1.0)),
		}
		data := &spellSpData{fakeData: &fakeData{products: dbRows}, canEdit: true}
		ai := &fakeAI{}
		svc := New(Deps{Access: &fakeAccess{}, Products: data, AI: ai, Now: (&clock{}).now})
		res, err := svc.SpellcheckExcel(ctxCo(), staff, SpellcheckInput{FileName: "nums.xlsx", Data: buf.Bytes()})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		props := jsval.AsArray(res.Val("proposals"))
		if len(props) != 1 {
			t.Fatalf("expected 1 reference proposal (only NUM1), got %d", len(props))
		}
		exec := jsval.AsMap(jsval.AsMap(props[0]).Val("thucThi"))
		if exec.Val("scope") != "reference" {
			t.Fatalf("expected scope=reference, got %v", exec.Val("scope"))
		}
		edits := jsval.AsArray(exec.Val("edits"))
		if len(edits) != 1 || jsval.AsMap(edits[0]).Val("key") != "10" {
			t.Fatalf("expected only NUM1 (key=10) in proposal, got %+v", edits)
		}
		fields := jsval.AsArray(jsval.AsMap(edits[0]).Val("fields"))
		byCol := map[string]*omap.Map{}
		for _, fx := range fields {
			fm := jsval.AsMap(fx)
			byCol[jsval.S(fm.Val("col"))] = fm
		}
		bh := byCol["bao_hanh_nam"]
		if bh == nil || bh.Val("num") != true || bh.Val("sau") != float64(2) {
			t.Fatalf("expected bao_hanh_nam num=true sau=2, got %+v", bh)
		}
		qt := byCol["quang_thong_lm"]
		if qt == nil || qt.Val("num") != true || qt.Val("sau") != float64(1200) {
			t.Fatalf("expected quang_thong_lm num=true sau=1200, got %+v", qt)
		}
	})

	t.Run("parseExcelNumberForCol_units", func(t *testing.T) {
		cases := []struct {
			col, in string
			want    float64
			ok      bool
		}{
			{"chieu_cao_mm", "12 cm", 120, true},
			{"chieu_cao_mm", "0,12 m", 120, true},
			{"chieu_cao_mm", "1,5 dm", 150, true},
			{"chieu_cao_mm", "2 inch", 50.8, true},
			{"chieu_cao_mm", "12,5 mm.", 12.5, true},
			{"chieu_cao_mm", "120", 120, true},
			{"chieu_cao_mm", "12 kg", 0, false},
			{"chieu_cao_mm", "12 m²", 0, false},
			{"chieu_cao_mm", "IP65", 0, false},
			{"duong_kinh_mm", "Ø12 cm", 120, true},
			{"duong_kinh_mm", "Ø114mm", 114, true},
			{"duong_kinh_mm", "12 W", 0, false},
			{"quang_thong_lm", "1,2 klm", 1200, true},
			{"quang_thong_lm", "1.200 lm", 1200, true},
			{"quang_thong_lm", "850 W", 0, false},
			{"dong_ra_max_ma", "0,7 A", 700, true},
			{"dong_ra_max_ma", "700 mA", 700, true},
			{"dong_ra_max_ma", "12 V", 0, false},
			{"hieu_suat_lm_w", "100 lm / W", 100, true},
			{"hieu_suat_lm_w", "100 W", 0, false},
			{"bao_hanh_nam", "24 tháng", 2, true},
			{"bao_hanh_nam", "3 năm", 3, true},
		}
		for _, tc := range cases {
			got, ok := parseExcelNumberForCol(tc.col, tc.in)
			if ok != tc.ok || (ok && math.Abs(got-tc.want) > 1e-6) {
				t.Errorf("parseExcelNumberForCol(%q, %q) = (%v, %v), want (%v, %v)", tc.col, tc.in, got, ok, tc.want, tc.ok)
			}
		}
	})

	t.Run("quy đổi đơn vị mm khi đối chiếu và tạo đề xuất chiều cao", func(t *testing.T) {
		f := excelize.NewFile()
		defer func() { _ = f.Close() }()
		f.SetSheetName("Sheet1", "Sheet1")
		_ = f.SetCellValue("Sheet1", "A1", "Mã sản phẩm")
		_ = f.SetCellValue("Sheet1", "B1", "Tên sản phẩm")
		_ = f.SetCellValue("Sheet1", "C1", "Chiều cao (mm)")
		_ = f.SetCellValue("Sheet1", "A2", "H-DIFF")
		_ = f.SetCellValue("Sheet1", "B2", "Đèn đổi cao")
		_ = f.SetCellValue("Sheet1", "C2", "12 cm")
		_ = f.SetCellValue("Sheet1", "A3", "H-SAME")
		_ = f.SetCellValue("Sheet1", "B3", "Đèn bằng cao")
		_ = f.SetCellValue("Sheet1", "C3", "12 cm")
		_ = f.SetCellValue("Sheet1", "A4", "H-BAD")
		_ = f.SetCellValue("Sheet1", "B4", "Đèn sai đơn vị")
		_ = f.SetCellValue("Sheet1", "C4", "12 kg")
		var buf bytes.Buffer
		if err := f.Write(&buf); err != nil {
			t.Fatalf("write xlsx failed: %v", err)
		}
		dbRows := []any{
			omap.Of("recordId", "21", "ma", "H-DIFF", "ten", "Đèn đổi cao", "chieuCao", "100",
				"raw", omap.Of("ma_sp", "H-DIFF", "ten_sp", "Đèn đổi cao", "chieu_cao_mm", 100.0)),
			omap.Of("recordId", "22", "ma", "H-SAME", "ten", "Đèn bằng cao", "chieuCao", "120",
				"raw", omap.Of("ma_sp", "H-SAME", "ten_sp", "Đèn bằng cao", "chieu_cao_mm", 120.0)),
			omap.Of("recordId", "23", "ma", "H-BAD", "ten", "Đèn sai đơn vị", "chieuCao", "100",
				"raw", omap.Of("ma_sp", "H-BAD", "ten_sp", "Đèn sai đơn vị", "chieu_cao_mm", 100.0)),
		}
		data := &spellSpData{fakeData: &fakeData{products: dbRows}, canEdit: true}
		svc := New(Deps{Access: &fakeAccess{}, Products: data, AI: &fakeAI{}, Now: (&clock{}).now})
		res, err := svc.SpellcheckExcel(ctxCo(), staff, SpellcheckInput{FileName: "units.xlsx", Data: buf.Bytes()})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		sc := jsval.AsMap(res.Val("spellcheck"))
		sum := jsval.AsMap(sc.Val("summary"))
		if sum.Val("matchedClean") != float64(1) {
			t.Fatalf("expected H-SAME matchedClean=1, got %v", sum.Val("matchedClean"))
		}
		if sum.Val("reference") != float64(2) {
			t.Fatalf("expected 2 reference items (H-DIFF, H-BAD), got %v", sum.Val("reference"))
		}
		props := jsval.AsArray(res.Val("proposals"))
		if len(props) != 1 {
			t.Fatalf("expected 1 reference proposal (only H-DIFF), got %d", len(props))
		}
		edits := jsval.AsArray(jsval.AsMap(jsval.AsMap(props[0]).Val("thucThi")).Val("edits"))
		if len(edits) != 1 || jsval.AsMap(edits[0]).Val("key") != "21" {
			t.Fatalf("expected only H-DIFF (key=21), got %+v", edits)
		}
		fields := jsval.AsArray(jsval.AsMap(edits[0]).Val("fields"))
		if len(fields) != 1 || jsval.AsMap(fields[0]).Val("col") != "chieu_cao_mm" || jsval.AsMap(fields[0]).Val("sau") != float64(120) {
			t.Fatalf("expected chieu_cao_mm sau=120, got %+v", fields)
		}
	})
}
