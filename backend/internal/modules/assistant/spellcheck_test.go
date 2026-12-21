package assistant

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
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

	t.Run("file BOQ ADES thật ở tmp nếu có", func(t *testing.T) {
		samplePath := filepath.Join("..", "..", "..", "..", "tmp", "26.09.17_ADES-DECOX-MS.YẾN SYCAMORE_BOQ-2 OPTIONS.xlsx")
		raw, err := os.ReadFile(samplePath)
		if err != nil {
			t.Skip("không có file mẫu ADES trong tmp")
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
