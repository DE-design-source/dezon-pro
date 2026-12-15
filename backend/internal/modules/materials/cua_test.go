package materials

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"qspro-backend/internal/modules/categories"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Cửa nội thất (ngành cua, chỉ bản Go): ngành / đề mục 3.2.8.2 tự nhận theo hạng mục; THÔNG TIN CHÍNH = chinh, THÔNG SỐ THIẾT KẾ = tk.
func TestProdToObjCua(t *testing.T) {
	p := prodToObj(omap.Of("ma_sp", "AC-CGK-MDF-MEL-9022", "ten_sp", "Cửa giấu khuôn An Cường", "dong_sp", "Cửa giấu khuôn (Flush Door)",
		"hang_muc", "Cửa nội thất", "cot_canh", "MDF lõi xanh chống ẩm", "be_mat", "Melamine", "khung_bao", "Khung nhôm định hình âm tường 6063-T5",
		"kieu_mo", "Mở quay vào trong (Push)", "mau_sac", "Vân gỗ sồi (MS 388 EV)", "xuat_xu", "Việt Nam", "thoi_gian_bh", "12 tháng",
		"kt_phu_bi", "W900 x H2200 (mm)", "kt_o_cho", "W920 x H2215 (mm)", "day_canh", "45mm", "day_tuong", "Tường 100mm - 200mm",
		"khe_ho", "Hông & đỉnh 3mm; Chân cánh 8mm", "tieu_chuan_vl", "Chuẩn E1 An Cường", "quy_cach", "1 bộ/kiện", "trong_luong", "42 kg",
		"bao_hanh_nam", 1.0))
	want := map[string]string{
		"nganh": "cua", "muc": "Cửa nội thất",
		"moTa": "Chất liệu cốt cánh: MDF lõi xanh chống ẩm\nBề mặt hoàn thiện: Melamine\nHệ khung bao: Khung nhôm định hình âm tường 6063-T5\n" +
			"Kiểu mở: Mở quay vào trong (Push)\nMàu sắc / Mã màu: Vân gỗ sồi (MS 388 EV)\nXuất xứ: Việt Nam\nThời gian bảo hành: 12 tháng\n" +
			"Dòng SP: Cửa giấu khuôn (Flush Door)\nHạng mục: Cửa nội thất\nBảo hành: 1 năm",
		"kichThuoc": "Kích thước phủ bì: W900 x H2200 (mm)\nKích thước ô chờ tường: W920 x H2215 (mm)\nĐộ dày cánh: 45mm\n" +
			"Độ dày tường áp dụng: Tường 100mm - 200mm\nKhe hở kỹ thuật: Hông & đỉnh 3mm; Chân cánh 8mm\nTiêu chuẩn vật liệu: Chuẩn E1 An Cường\n" +
			"Quy cách đóng gói: 1 bộ/kiện\nTrọng lượng: 42 kg",
	}
	for k, w := range want {
		if g := jsval.ToString(p.Val(k)); g != w {
			t.Errorf("%s:\n go:   %q\n muốn: %q", k, g, w)
		}
	}
	pk := prodToObj(omap.Of("hang_muc", "Phụ kiện cửa", "loai_pk_cua", "Bản lề âm 3D", "goc_mo", "180°", "do_ben_mo", "200.000 lần"))
	if pk.Val("nganh") != "cua" || pk.Val("muc") != "Cửa nội thất" ||
		jsval.ToString(pk.Val("moTa")) != "Loại phụ kiện: Bản lề âm 3D\nHạng mục: Phụ kiện cửa" ||
		jsval.ToString(pk.Val("kichThuoc")) != "Góc mở tối đa: 180°\nĐộ bền đóng mở: 200.000 lần" {
		t.Errorf("Phụ kiện cửa: %s", js(pk))
	}
}

func TestCuaNamBH(t *testing.T) {
	for in, want := range map[string]float64{"12 tháng": 1, "24 THÁNG": 2, "18 tháng": 1.5, "2 năm": 2, "1,5 năm": 1.5, " 36 thang (bản lề)": 3} {
		if n, ok := cuaNamBH(in); !ok || n != want {
			t.Errorf("%q -> %v %v, muốn %v", in, n, ok, want)
		}
	}
	for _, in := range []string{"", "trọn đời", "tháng 12", "0 tháng"} {
		if _, ok := cuaNamBH(in); ok {
			t.Errorf("%q phải không đọc được", in)
		}
	}
	d := omap.Of("BẢO HÀNH (năm)", 5.0, "THỜI GIAN BẢO HÀNH", "12 tháng")
	if cuaBaoHanhNam(d); d.Val("BẢO HÀNH (năm)") != 5.0 {
		t.Error("đã có số năm thì giữ nguyên")
	}
}

// anCuongXlsx dựng file theo đúng bố cục "Du_Lieu_Mau_Cua_Giau_Khuon_An_Cuong.xlsx": 2 sheet, tiêu đề gốc, dòng 2 gợi ý "VD: ...".
func anCuongXlsx(t *testing.T) string {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	ghi := func(sh string, rows [][]any) {
		for i, r := range rows {
			c, _ := excelize.CoordinatesToCellName(1, i+1)
			if err := f.SetSheetRow(sh, c, &r); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := f.SetSheetName("Sheet1", "Cua giau khuon"); err != nil {
		t.Fatal(err)
	}
	ghi("Cua giau khuon", [][]any{
		{"Mã SKU", "Tên sản phẩm", "Hạng mục", "Dòng sản phẩm", "Thương hiệu", "Xuất xứ", "Thời gian bảo hành", "Tính năng nổi bật",
			"Chất liệu cốt cánh (Biến thể 1)", "Bề mặt hoàn thiện (Biến thể 2)", "Hệ khung bao (Biến thể 3)", "Kiểu mở (Biến thể 4)",
			"Màu sắc / Mã màu (Biến thể 5)", "Kích thước phủ bì (W x H)", "Kích thước ô chờ tường", "Độ dày cánh", "Độ dày tường áp dụng",
			"Khe hở kỹ thuật", "Phụ kiện đi kèm", "Tiêu chuẩn vật liệu", "Lưu ý kỹ thuật", "Quy cách đóng gói", "Trọng lượng", "Link hình ảnh", "Link Catalogue"},
		{"VD: AC-CGK-MDF-MEL-9022", "Hãng + Dòng + Cốt cánh + Bề mặt + Kích thước", "Cửa nội thất", "Cửa giấu khuôn (Flush Door) / Cửa kịch trần"},
		{"AC-CGK-MDF-MEL-9022", "Cửa giấu khuôn An Cường MDF chống ẩm phủ Melamine 900x2200mm", "Cửa nội thất", "Cửa giấu khuôn (Flush Door)",
			"An Cường", "Việt Nam", "12 tháng", "• Thiết kế giấu khuôn", "MDF lõi xanh chống ẩm", "Melamine", "Khung nhôm định hình âm tường 6063-T5",
			"Mở quay vào trong (Push)", "Vân gỗ sồi (MS 388 EV)", "W900 x H2200 (mm)", "W920 x H2215 (mm)", "45mm", "Tường 100mm - 200mm",
			"Hông & đỉnh 3mm; Chân cánh 8mm", "Khung nhôm âm tường", "Chuẩn E1 An Cường", "Tường trát phẳng", "1 bộ/kiện", "42 kg",
			"https://x.vn/a.jpg", "https://x.vn/a.pdf"},
	})
	if _, err := f.NewSheet("Phu kien cua giau khuon"); err != nil {
		t.Fatal(err)
	}
	ghi("Phu kien cua giau khuon", [][]any{
		{"Mã SKU", "Tên sản phẩm", "Hạng mục", "Dòng sản phẩm", "Thương hiệu", "Xuất xứ", "Thời gian bảo hành", "Tính năng nổi bật",
			"Loại phụ kiện (Biến thể 1)", "Tải trọng / Thông số (Biến thể 2)", "Chất liệu (Biến thể 3)", "Màu sắc hoàn thiện (Biến thể 4)",
			"Kích thước phủ bì", "Kích thước lỗ khoét âm", "Độ dày cánh áp dụng", "Góc mở tối đa", "Phụ kiện đi kèm", "Độ bền đóng mở",
			"Lưu ý kỹ thuật", "Quy cách đóng gói", "Trọng lượng", "Link hình ảnh", "Link Catalogue"},
		{"VD: HF-BL3D-80KG-BLK", "Hãng + Dòng phụ kiện + Tải trọng + Màu sắc", "Phụ kiện cửa"},
		{"HF-BL3D-80KG-BLK", "Bản lề âm 3D Häfele 80kg Đen mờ", "Phụ kiện cửa", "Bản lề âm 3D", "Häfele", "Đức", "24 tháng", "• Lắp âm",
			"Bản lề âm 3D", "80kg (cho 3 bản lề)", "Hợp kim kẽm đúc nguyên khối", "Đen mờ (Matt Black)", "L112 x W29 x H21 (mm)",
			"L112 x W29 x Sâu 21 (mm)", "Tối thiểu 40 mm", "180°", "Vít gỗ chuyên dụng", "200.000 lần đóng mở", "Khoét CNC", "1 cái/hộp", "0.48 kg"},
	})
	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

// File mẫu An Cường (tiêu đề gốc "Mã SKU", "... (Biến thể n)", "Link Catalogue"...) nhập thẳng được: đúng cột DB, bỏ dòng "VD:",
// bảo hành chữ -> số năm, mỗi sheet 1 hạng mục chỉ giữ thông số của hạng mục đó.
func TestImportFileAnCuong(t *testing.T) {
	s, _, r, ctx := itemSvc(itemAccess{})
	parsed, err := s.ImportParse(ctx, anCuongXlsx(t), "xlsx", "cua")
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Val("count") != 2.0 {
		t.Fatalf("count %v, muốn 2: %s", parsed.Val("count"), js(parsed))
	}
	h := js(parsed.Val("headers"))
	for _, lb := range []string{"MÃ SẢN PHẨM", "TÍNH NĂNG", "CHẤT LIỆU CỐT CÁNH", "MÀU SẮC", "KÍCH THƯỚC PHỦ BÌ", "LƯU Ý", "ẢNH SẢN PHẨM",
		"LINK DATASHEET", "THỜI GIAN BẢO HÀNH", "LOẠI PHỤ KIỆN", "TẢI TRỌNG / THÔNG SỐ", "ĐỘ BỀN ĐÓNG MỞ"} {
		if !strings.Contains(h, `"`+lb+`"`) {
			t.Errorf("thiếu tiêu đề %q sau khi đổi: %s", lb, h)
		}
	}
	out, err := s.ImportCommit(ctx, itemActor, parsed.Val("products"))
	if err != nil || out.Val("inserted") != 2.0 || out.Has("errors") {
		t.Fatalf("%v %s", err, js(out))
	}
	ins := []string{}
	for _, c := range r.calls {
		if strings.HasPrefix(c, "insert db_san_pham ") {
			ins = append(ins, c)
		}
	}
	if len(ins) != 2 {
		t.Fatalf("phải thêm 2 sản phẩm: %v", r.calls)
	}
	for i, ds := range [][]string{
		{`"ma_sp":"AC-CGK-MDF-MEL-9022"`, `"nganh":"cua"`, `"hang_muc":"Cửa nội thất"`, `"dong_sp":"Cửa giấu khuôn (Flush Door)"`,
			`"cot_canh":"MDF lõi xanh chống ẩm"`, `"be_mat":"Melamine"`, `"kieu_mo":"Mở quay vào trong (Push)"`, `"mau_sac":"Vân gỗ sồi (MS 388 EV)"`,
			`"kt_phu_bi":"W900 x H2200 (mm)"`, `"kt_o_cho":"W920 x H2215 (mm)"`, `"thoi_gian_bh":"12 tháng"`, `"bao_hanh_nam":1`,
			`"tinh_nang":"• Thiết kế giấu khuôn"`, `"luu_y":"Tường trát phẳng"`, `"quy_cach":"1 bộ/kiện"`, `"link_datasheet":"https://x.vn/a.pdf"`,
			`"anh_sp":"https://x.vn/a.jpg"`, `"xuat_xu":"Việt Nam"`, `"dvt":"Bộ"`},
		{`"ma_sp":"HF-BL3D-80KG-BLK"`, `"nganh":"cua"`, `"hang_muc":"Phụ kiện cửa"`, `"loai_pk_cua":"Bản lề âm 3D"`,
			`"tai_trong":"80kg (cho 3 bản lề)"`, `"chat_lieu":"Hợp kim kẽm đúc nguyên khối"`, `"mau_sac":"Đen mờ (Matt Black)"`,
			`"kt_lo_khoet":"L112 x W29 x Sâu 21 (mm)"`, `"goc_mo":"180°"`, `"do_ben_mo":"200.000 lần đóng mở"`, `"bao_hanh_nam":2`, `"dvt":"Cái"`},
	} {
		for _, w := range ds {
			if !strings.Contains(ins[i], w) {
				t.Errorf("dòng %d thiếu %s:\n%s", i, w, ins[i])
			}
		}
	}
	// Phụ kiện không mang thông số riêng của cửa và ngược lại
	if strings.Contains(ins[1], `"cot_canh"`) || strings.Contains(ins[0], `"loai_pk_cua"`) {
		t.Errorf("thông số lẫn hạng mục:\n%s\n%s", ins[0], ins[1])
	}
}

// File mẫu của chính hệ thống (GET /api/v1/product-templates/cua): chỉ có dòng ví dụ nên đọc ra 0 sản phẩm; điền 1 dòng thật thì nhận đúng.
func TestImportFileMauCua(t *testing.T) {
	buf, err := categories.BuildCuaTemplate("")
	if err != nil {
		t.Fatal(err)
	}
	s, _, _, ctx := itemSvc(itemAccess{})
	parsed, err := s.ImportParse(ctx, base64.StdEncoding.EncodeToString(buf), "xlsx", "cua")
	if err != nil || parsed.Val("count") != 0.0 {
		t.Fatalf("%v %s", err, js(parsed))
	}
	f, err := excelize.OpenReader(strings.NewReader(string(buf)))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, _ := f.GetRows("Phụ kiện cửa")
	dong := make([]any, len(rows[0]))
	for i, h := range rows[0] {
		dong[i] = map[string]any{"TÊN SẢN PHẨM": "Bản lề thử", "MÃ SẢN PHẨM": "ZZ_BL", "HẠNG MỤC": "Phụ kiện cửa", "LOẠI PHỤ KIỆN": "Bản lề âm",
			"THỜI GIAN BẢO HÀNH": "36 tháng"}[h]
	}
	if err := f.SetSheetRow("Phụ kiện cửa", "A3", &dong); err != nil {
		t.Fatal(err)
	}
	b2, err := f.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err = s.ImportParse(ctx, base64.StdEncoding.EncodeToString(b2.Bytes()), "xlsx", "cua")
	if err != nil || parsed.Val("count") != 1.0 {
		t.Fatalf("%v %s", err, js(parsed))
	}
	p := jsval.AsMap(jsval.AsArray(parsed.Val("products"))[0])
	raw := jsval.AsMap(p.Val("_raw"))
	if raw.Val("LOẠI PHỤ KIỆN") != "Bản lề âm" || raw.Val("HẠNG MỤC") != "Phụ kiện cửa" || p.Val("_nganh") != "cua" {
		t.Errorf("%s", js(p))
	}
}
