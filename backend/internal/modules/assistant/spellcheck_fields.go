package assistant

// Danh mục đầy đủ mọi cột sản phẩm phi-nhạy-cảm (lõi + toàn bộ 7 ngành specs.*),
// dùng cho đường nhanh 0-token (matchStandardSheetSpec), tự động quét các cột chuẩn còn lại
// và fallback tra nhãn thông số trong pairedKV / inlineKV.
// Chỉ import internal/shared/* để giữ TestAssistantReadOnlyStatic xanh.

import (
	"strings"

	"qspro-backend/internal/shared/jsval"
	qspecs "qspro-backend/internal/shared/specs"
)

type productColDef struct {
	Col      string // tên cột tiếng Việt trong DB map / raw (vd "ten_sp", "cutout_mm", "chi_so_ip")
	Lark     string // nhãn DB gửi PATCH /products/:key (vd "TÊN SẢN PHẨM", "CHỈ SỐ IP")
	Label    string // nhãn hiển thị ngắn trên giao diện
	Prop     string // khoá trong prodToObj ("" nếu chỉ nằm ở raw)
	Item     string // mục nhỏ phân quyền của tab sanpham ("" nếu không có mục riêng)
	Spec     bool   // true nếu là thông số kỹ thuật (thuộc mục thongSo, so bằng classifySpecDiff)
	Editable bool   // true nếu là cột text an toàn được phép tạo đề xuất sp.sua
	Numeric  bool   // true nếu là cột số trong DB (chỉ báo lỗi, không tự sửa dạng text)
}

var (
	productColsByCol  = map[string]productColDef{}
	productColsByNorm = map[string]productColDef{}
)

// Cột nhạy cảm (giá, chiết khấu, vốn) và tài liệu/ảnh tuyệt đối không đưa vào quét chính tả.
var excludedProductCols = map[string]bool{
	"gia_ban_le":        true,
	"ck_dai_ly_pct":     true,
	"gia_dai_ly":        true,
	"gia_ban_bo_nguon":  true,
	"anh_sp":            true,
	"link_datasheet":    true,
	"thong_so_file":     true,
	"huong_dan_lap_dat": true,
	"file_ban_ve":       true,
	"nganh":             true,
}

// Từ khoá tiêu đề Excel không phải thông tin sản phẩm cần bắt chính tả.
var rejectedHeaderNorms = map[string]bool{
	"STT": true, "NO": true, "NO.": true, "CODE": true, "KY HIEU": true, "KY HIEU BAN VE": true,
	"HINH ANH": true, "ANH": true, "ANH SAN PHAM": true, "IMAGE": true, "IMAGE URL": true,
	"LINK ANH": true, "URL ANH": true,
	"DON GIA": true, "GIA": true, "GIA BAN": true, "GIA BAN LE": true, "DON GIA BAN": true,
	"CHIET KHAU": true, "CK": true, "GIA DAI LY": true, "PRICE": true,
	"SO LUONG": true, "SO LUONG TONG": true, "TONG SO LUONG": true, "SL": true, "QTY": true,
	"THANH TIEN": true, "TONG TIEN": true, "TOTAL": true, "AMOUNT": true,
}

var coreProductColDefs = []productColDef{
	{Col: "ma_sp", Lark: "MÃ SẢN PHẨM", Label: "Mã sản phẩm", Prop: "ma", Item: "ma_sp", Editable: false},
	{Col: "ten_sp", Lark: "TÊN SẢN PHẨM", Label: "Tên sản phẩm", Prop: "ten", Editable: true},
	{Col: "dong_sp", Lark: "DÒNG SẢN PHẨM", Label: "Dòng sản phẩm", Prop: "dongSanPham", Item: "dong_sp", Editable: true},
	{Col: "hang_muc", Lark: "HẠNG MỤC", Label: "Hạng mục", Prop: "hangMuc", Item: "hang_muc", Editable: true},
	{Col: "nhom_sp", Lark: "NHÓM SẢN PHẨM", Label: "Nhóm sản phẩm", Prop: "nhom", Item: "nhom_sp", Editable: true},
	{Col: "thuong_hieu", Lark: "THƯƠNG HIỆU", Label: "Thương hiệu", Prop: "thuongHieu", Item: "thuong_hieu", Editable: true},
	{Col: "nha_cung_cap", Lark: "NHÀ CUNG CẤP", Label: "Nhà cung cấp", Prop: "ncc", Item: "nha_cung_cap", Editable: true},
	{Col: "dvt", Lark: "ĐƠN VỊ TÍNH", Label: "Đơn vị tính", Prop: "dvt", Item: "dvt", Editable: true},
	{Col: "trang_thai", Lark: "TRẠNG THÁI", Label: "Trạng thái", Item: "trang_thai", Editable: false},
	{Col: "ghi_chu", Lark: "GHI CHÚ", Label: "Ghi chú", Item: "ghi_chu", Editable: true},
	{Col: "tinh_nang", Lark: "TÍNH NĂNG", Label: "Tính năng", Prop: "tinhNang", Item: "tinh_nang", Editable: true},
	{Col: "luu_y", Lark: "LƯU Ý", Label: "Lưu ý", Prop: "luuY", Item: "thongSo", Spec: true, Editable: true},
	{Col: "cong_suat_w", Lark: "CÔNG SUẤT (W)", Label: "Công suất", Prop: "congSuat", Item: "thongSo", Spec: true, Editable: false},
	{Col: "nhiet_do_mau_k", Lark: "NHIỆT ĐỘ MÀU (K)", Label: "Nhiệt độ màu", Prop: "nhietDo", Item: "thongSo", Spec: true, Editable: false},
	{Col: "quang_thong_lm", Lark: "QUANG THÔNG (lm)", Label: "Quang thông", Prop: "quangThong", Item: "thongSo", Spec: true, Numeric: true},
	{Col: "goc_chieu_deg", Lark: "GÓC CHIẾU (°)", Label: "Góc chiếu", Prop: "gocChieu", Item: "thongSo", Spec: true, Editable: false},
	{Col: "goc_nghieng_deg", Lark: "GÓC NGHIÊNG (°)", Label: "Góc nghiêng", Prop: "gocNghieng", Item: "thongSo", Spec: true, Editable: true},
	{Col: "mau_sac", Lark: "MÀU SẮC", Label: "Màu sắc", Prop: "mauSac", Item: "thongSo", Spec: true, Editable: false},
	{Col: "chat_lieu", Lark: "CHẤT LIỆU", Label: "Chất liệu", Prop: "chatLieu", Item: "thongSo", Spec: true, Editable: true},
	{Col: "chieu_cao_mm", Lark: "CHIỀU CAO (mm)", Label: "Chiều cao (mm)", Prop: "chieuCao", Item: "thongSo", Spec: true, Numeric: true},
	{Col: "duong_kinh_mm", Lark: "ĐƯỜNG KÍNH (mm)", Label: "Đường kính (mm)", Prop: "duongKinh", Item: "thongSo", Spec: true, Numeric: true},
	{Col: "cutout_mm", Lark: "LỖ KHOÉT TRẦN (mm)", Label: "Lỗ khoét", Prop: "loKhoet", Item: "thongSo", Spec: true, Editable: true},
	{Col: "chi_so_ip", Lark: "CHỈ SỐ IP", Label: "Chỉ số IP", Prop: "capBaoVe", Item: "thongSo", Spec: true, Editable: true},
	{Col: "cri", Lark: "CRI", Label: "CRI", Prop: "cri", Item: "thongSo", Spec: true, Editable: true},
	{Col: "hieu_suat_lm_w", Lark: "HIỆU SUẤT PHÁT QUANG (lm/W)", Label: "Hiệu suất quang", Prop: "hieuSuat", Item: "thongSo", Spec: true, Numeric: true},
	{Col: "ugr", Lark: "UGR", Label: "UGR", Prop: "ugr", Item: "thongSo", Spec: true, Editable: true},
	{Col: "sdcm", Lark: "SDCM", Label: "SDCM", Prop: "sdcm", Item: "thongSo", Spec: true, Editable: true},
	{Col: "coi", Lark: "COI", Label: "COI", Prop: "coi", Item: "thongSo", Spec: true, Editable: true},
	{Col: "tuoi_tho", Lark: "TUỔI THỌ", Label: "Tuổi thọ", Prop: "tuoiTho", Item: "thongSo", Spec: true, Editable: true},
	{Col: "ten_chip_led", Lark: "TÊN CHIP LED", Label: "Tên chip LED", Prop: "tenChip", Item: "thongSo", Spec: true, Editable: true},
	{Col: "loai_chip_led", Lark: "LOẠI CHIP LED", Label: "Loại chip LED", Prop: "chipLed", Item: "thongSo", Spec: true, Editable: true},
	{Col: "class_rating", Lark: "CẤP BẢO VỆ ĐIỆN", Label: "Cấp bảo vệ điện", Prop: "capBaoVeDien", Item: "thongSo", Spec: true, Editable: true},
	{Col: "ten_bo_nguon", Lark: "TÊN BỘ NGUỒN", Label: "Tên bộ nguồn", Prop: "tenBoNguon", Item: "thongSo", Spec: true, Editable: true},
	{Col: "ma_bo_nguon", Lark: "MÃ BỘ NGUỒN", Label: "Mã bộ nguồn", Prop: "maBoNguon", Item: "thongSo", Spec: true, Editable: true},
	{Col: "hang_bo_nguon", Lark: "HÃNG BỘ NGUỒN", Label: "Hãng bộ nguồn", Prop: "hangBoNguon", Item: "thongSo", Spec: true, Editable: true},
	{Col: "vi_tri_lap_nguon", Lark: "VỊ TRÍ LẮP NGUỒN", Label: "Vị trí lắp nguồn", Prop: "viTriNguon", Item: "thongSo", Spec: true, Editable: true},
	{Col: "dieu_khien", Lark: "TƯƠNG THÍCH ĐIỀU KHIỂN", Label: "Điều khiển", Prop: "tuongThich", Item: "thongSo", Spec: true, Editable: true},
	{Col: "dong_ra_max_ma", Lark: "DÒNG RA TỐI ĐA (mA)", Label: "Dòng ra tối đa", Prop: "dongRa", Item: "thongSo", Spec: true, Numeric: true},
	{Col: "bao_hanh_nam", Lark: "BẢO HÀNH (năm)", Label: "Bảo hành", Prop: "baoHanh", Item: "thongSo", Spec: true, Numeric: true},
	{Col: "kich_thuoc", Lark: "KÍCH THƯỚC", Label: "Kích thước", Prop: "kichThuocVS", Item: "thongSo", Spec: true, Editable: false},
	{Col: "he_thong_xa", Lark: "HỆ THỐNG XẢ", Label: "Hệ thống xả", Prop: "heThongXa", Item: "thongSo", Spec: true, Editable: true},
	{Col: "luong_nuoc_xa", Lark: "LƯỢNG NƯỚC XẢ", Label: "Lượng nước xả", Prop: "luongNuocXa", Item: "thongSo", Spec: true, Editable: true},
	{Col: "thiet_ke", Lark: "THIẾT KẾ", Label: "Thiết kế", Prop: "thietKe", Item: "thongSo", Spec: true, Editable: true},
	{Col: "tam_xa", Lark: "TÂM XẢ", Label: "Tâm xả", Prop: "tamXa", Item: "thongSo", Spec: true, Editable: true},
	{Col: "ap_luc_nuoc", Lark: "ÁP LỰC NƯỚC", Label: "Áp lực nước", Prop: "apLucNuoc", Item: "thongSo", Spec: true, Editable: true},
}

func stripParens(s string) string {
	var b strings.Builder
	depth := 0
	for _, r := range s {
		switch {
		case r == '(':
			depth++
		case r == ')':
			if depth > 0 {
				depth--
			}
		case depth == 0:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

func registerColAlias(alias string, def productColDef) {
	na := normKVKey(alias)
	if na == "" || rejectedHeaderNorms[na] {
		return
	}
	if _, exists := productColsByNorm[na]; !exists {
		productColsByNorm[na] = def
	}
	if stripped := normKVKey(stripParens(alias)); stripped != "" && !rejectedHeaderNorms[stripped] {
		if _, exists := productColsByNorm[stripped]; !exists {
			productColsByNorm[stripped] = def
		}
	}
}

func init() {
	for _, def := range coreProductColDefs {
		productColsByCol[def.Col] = def
		registerColAlias(def.Lark, def)
		registerColAlias(def.Label, def)
	}

	// Bổ sung toàn bộ cột thông số động của cả 7 ngành từ shared/specs
	for _, sp := range []*qspecs.Spec{qspecs.VS, qspecs.SON, qspecs.SON2, qspecs.CT, qspecs.DL, qspecs.GACH, qspecs.CUA} {
		for _, lb := range sp.Metric.Keys() {
			col := strings.TrimSpace(sp.MetricCol(lb))
			if col == "" || excludedProductCols[col] {
				continue
			}
			def, ok := productColsByCol[col]
			if !ok {
				lbl := strings.TrimSpace(sp.MetricLabel(lb))
				if lbl == "" {
					lbl = lb
				}
				def = productColDef{
					Col:      col,
					Lark:     lb,
					Label:    lbl,
					Item:     "thongSo",
					Spec:     true,
					Editable: true,
				}
				productColsByCol[col] = def
			}
			registerColAlias(lb, def)
			registerColAlias(def.Label, def)
		}
		if al := jsval.AsMap(sp.Data.Val("ALIAS")); al != nil {
			for _, k := range al.Keys() {
				lb := jsval.AsString(al.Val(k))
				col := strings.TrimSpace(sp.MetricCol(lb))
				if col == "" {
					if d, ok := productColsByNorm[normKVKey(lb)]; ok {
						col = d.Col
					}
				}
				if def, ok := productColsByCol[col]; ok {
					registerColAlias(k, def)
				}
			}
		}
	}

	// Alias thông dụng trong các file Excel / BOQ Việt - Anh
	commonAliases := map[string]string{
		"MA SP": "ma_sp", "MA SAN PHAM": "ma_sp", "MA HANG": "ma_sp", "MA SKU": "ma_sp", "SKU": "ma_sp", "PRODUCT CODE": "ma_sp",
		"TEN SP": "ten_sp", "TEN SAN PHAM": "ten_sp", "TEN HANG": "ten_sp", "PRODUCT NAME": "ten_sp", "NAME": "ten_sp",
		"DONG SP": "dong_sp", "DONG SAN PHAM": "dong_sp", "SERIES": "dong_sp",
		"HANG MUC": "hang_muc", "CATEGORY": "hang_muc",
		"NHOM SP": "nhom_sp", "NHOM SAN PHAM": "nhom_sp", "NHOM": "nhom_sp",
		"THUONG HIEU": "thuong_hieu", "HANG": "thuong_hieu", "BRAND": "thuong_hieu",
		"NCC": "nha_cung_cap", "NHA CUNG CAP": "nha_cung_cap", "SUPPLIER": "nha_cung_cap",
		"DVT": "dvt", "DON VI TINH": "dvt", "DON VI": "dvt", "UNIT": "dvt",
		"LO KHOET": "cutout_mm", "LO KHOET TRAN": "cutout_mm", "CUTOUT": "cutout_mm",
		"IP": "chi_so_ip", "CHI SO IP": "chi_so_ip", "CAP BAO VE": "chi_so_ip",
		"CHIP LED": "loai_chip_led", "CONG SUAT": "cong_suat_w", "POWER MAX": "cong_suat_w", "WATTAGE": "cong_suat_w",
		"NHIET DO MAU": "nhiet_do_mau_k", "CCT": "nhiet_do_mau_k", "GOC CHIEU": "goc_chieu_deg",
		"KICH THUOC": "kich_thuoc", "SIZE": "kich_thuoc", "DIMENSION": "kich_thuoc",
		"MAU": "mau_sac", "MAU SAC": "mau_sac", "COLOR": "mau_sac",
		"BAO HANH": "bao_hanh_nam", "THOI GIAN BAO HANH": "bao_hanh_nam", "WARRANTY": "bao_hanh_nam",
		"MO TA": "ghi_chu", "DESCRIPTION": "ghi_chu", "GHI CHU": "ghi_chu",
		"TINH NANG NOI BAT": "tinh_nang", "FEATURES": "tinh_nang",
	}
	for alias, col := range commonAliases {
		if def, ok := productColsByCol[col]; ok {
			registerColAlias(alias, def)
		}
	}
}

func productColByCol(col string) (productColDef, bool) {
	d, ok := productColsByCol[col]
	return d, ok
}

func isRejectedHeader(raw string) bool {
	nh := normKVKey(strings.ReplaceAll(raw, "\n", " "))
	if nh == "" || rejectedHeaderNorms[nh] {
		return true
	}
	if strings.HasPrefix(nh, "TANG ") || strings.HasPrefix(nh, "GIA ") || strings.HasPrefix(nh, "DON GIA ") {
		return true
	}
	return false
}

func lookupProductCol(headerOrKey string) (productColDef, bool) {
	trimmed := strings.TrimSpace(strings.ReplaceAll(headerOrKey, "\n", " "))
	if trimmed == "" || excludedProductCols[trimmed] || isRejectedHeader(trimmed) {
		return productColDef{}, false
	}
	if d, ok := productColsByCol[trimmed]; ok {
		return d, true
	}
	nk := normKVKey(trimmed)
	if d, ok := productColsByNorm[nk]; ok {
		return d, true
	}
	if stripped := normKVKey(stripParens(trimmed)); stripped != "" {
		if d, ok := productColsByNorm[stripped]; ok {
			return d, true
		}
	}
	return productColDef{}, false
}

// matchStandardSheetSpec: nhận diện bảng cột phẳng chuẩn (mẫu Dezon / file export / bảng hãng rõ tiêu đề)
// để trích xuất toàn bộ các cột khớp với 0 lần gọi AI. Trả nil nếu là bố cục BOQ gộp cột cần AI phân tích.
func matchStandardSheetSpec(sh excelSheetData) *extractionSpec {
	if len(sh.Rows) < 2 {
		return nil
	}
	hIdx := detectTableHeaderIdx(sh)
	hRow := sh.Rows[hIdx]
	var cols []columnRule
	seenCol := map[string]bool{}
	hasKey := false
	for _, colLetter := range sh.ColLetters {
		h := strings.TrimSpace(hRow.Cells[colLetter])
		if h == "" {
			continue
		}
		nh := normKVKey(strings.ReplaceAll(h, "\n", " "))
		// Bố cục BOQ tự do có cột gộp kiểu "Tên\nMã SP" hoặc "Thông số sản phẩm" -> nhường AI sinh quy tắc
		if (strings.Contains(nh, "TEN") && strings.Contains(nh, "MA")) || strings.Contains(nh, "THONG SO SAN PHAM") {
			return nil
		}
		def, ok := lookupProductCol(h)
		if !ok || seenCol[def.Col] {
			continue
		}
		seenCol[def.Col] = true
		if def.Col == "ma_sp" || def.Col == "ten_sp" {
			hasKey = true
		}
		cols = append(cols, columnRule{
			Col:   colLetter,
			Field: def.Col,
			Mode:  "direct",
		})
	}
	if !hasKey || len(cols) < 3 {
		return nil
	}
	return &extractionSpec{
		SkipSheet:    false,
		HeaderRow:    hRow.RowNum,
		DataStartRow: hRow.RowNum + 1,
		StopKeywords: []string{"TỔNG TIỀN HÀNG", "TỔNG CỘNG", "SUBTOTAL"},
		Columns:      cols,
	}
}
