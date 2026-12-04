package estimates

import (
	"context"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

/*** ===== NHẬP CÔNG TÁC TỪ FILE MẪU (chỉ bản Go, roadmap M5.1) =====
Đọc file mẫu /mau-nhap-cong-tac.xlsx (hoặc CSV cùng tiêu đề) thành các object công tác theo khoá của ctSave / ctToRow.
Máy chủ chỉ ĐỌC file, không ghi gì: giao diện đưa kết quả vào danh sách chờ rồi lưu bằng ctSave như form nhập tay. */

// ctImportMaxRows: số dòng dữ liệu tối đa đọc từ 1 file (như giới hạn nhập sản phẩm của importParse).
const ctImportMaxRows = 2000

var (
	reSoNguyen = regexp.MustCompile(`^[0-9]+$`)
	reSoVN     = regexp.MustCompile(`^[+-]?[0-9][0-9.,]*$`)                               // 450.000 / 1.234,5 / 12,5 / -5
	reSoMu     = regexp.MustCompile(`^[+-]?([0-9]+[.]?[0-9]*|[.][0-9]+)[eE][+-]?[0-9]+$`) // 1.2E+06 (Excel xuất CSV)
)

// ctImportSo: ô số -> (giá trị, đọc được không). Ô số của xlsx giữ nguyên. Chuỗi (ô CSV, ô chữ của xlsx) đọc kiểu Việt Nam
// như ô nhập tay của form (qscore.N = toNumber_ / tkNum_: "450.000" = 450000, "1.234,5" = 1234,5, "12,5" = 12,5); bỏ khoảng
// trắng và đuôi đơn vị tiền "đ" / "₫" / "vnđ" / "vnd"; dạng số mũ "1.2E+06" đọc như số JS. Chữ khác -> không đọc được.
func ctImportSo(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, !math.IsNaN(x) && !math.IsInf(x, 0)
	case string:
		s := strings.ToLower(strings.Map(func(r rune) rune {
			if unicode.IsSpace(r) {
				return -1
			}
			return r
		}, norm.NFC.String(x)))
		for _, u := range []string{"vnđ", "vnd", "đ", "₫"} {
			if strings.HasSuffix(s, u) {
				s = strings.TrimSuffix(s, u)
				break
			}
		}
		switch {
		case reSoVN.MatchString(s):
			return qscore.N(s), true
		case reSoMu.MatchString(s):
			if f, err := strconv.ParseFloat(s, 64); err == nil && !math.IsInf(f, 0) {
				return f, true
			}
		}
	}
	return 0, false
}

// ctImportCols: 16 tiêu đề của file mẫu (dòng 1) -> khoá ctSave, đúng thứ tự cột của file mẫu.
var ctImportCols = [][2]string{
	{"Nội dung công việc", "ten"}, {"Hạng mục", "hangMuc"}, {"Số hạng mục", "maNhom"}, {"Loại báo giá", "loai"},
	{"Cách tính", "mode"}, {"ĐVT", "dvt"}, {"Khối lượng", "kl"}, {"Diện tích", "dt"}, {"Hệ số", "hs"},
	{"Nhà thầu", "ncc"}, {"Giá bán lẻ", "dg"}, {"Đơn giá nhà thầu", "dgnt"}, {"Ghi chú", "gc"},
	{"Thông số kỹ thuật", "thongSo"}, {"Phạm vi ứng dụng", "phamVi"}, {"Ảnh", "hinhAnh"},
}

// Nhãn "Loại báo giá" của file mẫu (PT_LOAI_NHOM, breakdown/sheet/ptLoai.js:9-12) -> mã loại.
var ctImportLoai = [][2]string{
	{"Khái toán chi tiết", "kt_chitiet"}, {"Khái toán sơ bộ", "kt_sobo"},
	{"Dự toán · Nhân công", "dt_nhancong"}, {"Dự toán · Vật tư", "dt_vattu"},
}

// Nhãn "Cách tính" của file mẫu (MODES, importer/pt/CtForm.jsx:13) -> mã chế độ.
var ctImportMode = [][2]string{
	{"Khối lượng × đơn giá", "item"}, {"Diện tích × hệ số", "area"},
	{"Chỉ tính khối lượng", "area0"}, {"Chỉ liệt kê", "none"},
}

// Khoá số: ô trống giữ "" (ctToRow ghi null), còn lại đọc bằng qscore.N.
var ctImportNum = map[string]bool{"kl": true, "dt": true, "hs": true, "dg": true, "dgnt": true}

// ctKey: so khớp tiêu đề / nhãn không phân biệt hoa thường và khoảng trắng (chuẩn hoá NFC để chữ có dấu gõ kiểu
// tổ hợp vẫn khớp; "×" và "x" là hai ký tự khác nhau).
func ctKey(v any) string {
	s := strings.ToLower(norm.NFC.String(jsval.S(v)))
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || r == '\uFEFF' }), "")
}

// ctLabelMap: bảng nhãn -> mã; nhận cả chính mã (kt_chitiet, item...) cho file xuất từ chỗ khác.
func ctLabelMap(pairs [][2]string) map[string]string {
	m := map[string]string{}
	for _, p := range pairs {
		m[ctKey(p[0])] = p[1]
		m[ctKey(p[1])] = p[1]
	}
	return m
}

var (
	ctLoaiByLabel = ctLabelMap(ctImportLoai)
	ctModeByLabel = ctLabelMap(ctImportMode)
	ctColByHeader = func() map[string]string {
		m := map[string]string{ctKey("Thứ tự"): "thuTu", ctKey("Mã sản phẩm"): "maSP"} // cột tuỳ chọn, file mẫu không có
		for _, c := range ctImportCols {
			m[ctKey(c[0])] = c[1]
		}
		return m
	}()
)

// cellStr: ô -> chuỗi đã cắt khoảng trắng (số theo cách JS đổi ra chuỗi).
func cellStr(row []any, i int) string {
	if i < 0 || i >= len(row) {
		return ""
	}
	return jsval.Trim(jsval.S(row[i]))
}

/* ----- Bảng Phần thô (file kiểu "I.Prilem.xlsx", như bảng Phần thô ở Bóc tách) -----
Tiêu đề không khớp ctColByHeader thì so với ctImportAlias, bỏ dấu, hoa thường, khoảng trắng và dấu câu (ctAliasKey).
Khi tiêu đề có Mã số bản vẽ / Dòng sản phẩm / Thông tin chính (không tính "Mô tả"), hoặc cột tên là "Tên sản phẩm" (bố cục
bảng; cột STT một mình không bật):
  - dòng chỉ có ô cột STT (cột A khi không có cột STT) và không phải số thứ tự ("I.Prilem", "II. Ép cọc") là dòng nhóm:
    phần số La Mã -> maNhom, phần chữ -> hangMuc của các công tác sau khi dòng đó không có Số hạng mục / Hạng mục
    (Hạng mục lấy từ cột "Dòng sản phẩm" khi file không có cột "Hạng mục")
  - công tác bắt đầu ở dòng có ô tên riêng (không phải ô bị gộp từ dòng trên); các dòng sau chỉ có việc con ở cột
    Thông tin chính là việc con của công tác đó. Ô gộp dọc chỉ tính ở dòng đầu vùng gộp (không lặp giá trị)
  - thongSo = "## Thông tin chính" rồi mỗi việc con một dòng, bỏ số đầu dòng "1." / "2)"; nối sau Thông số kỹ thuật nếu có
  - Chỉ khi có cột Mã số bản vẽ: ô "Mã sản phẩm" trông như mã (ASCII, không khoảng trắng, có chữ số hoặc toàn chữ hoa:
    "KSHT", "VT-01") thì giữ; không thì lấy ô "Mã số bản vẽ" nếu trông như mã, còn lại để trống. File tự xuất (có Dòng sản
    phẩm, không có Mã số bản vẽ) giữ mã như đã lưu
  - Có cột Mã số bản vẽ / Dòng sản phẩm: tên trống (ô công thức không lưu kết quả) mà ô "Mã sản phẩm" là chữ (không phải mã):
    ten = Dòng sản phẩm + " - " + ô đó
  - Cột việc con là "Mô tả" (file xuất ở Danh sách sản phẩm) mà ô "Thông số kỹ thuật" có giá trị: thongSo = ô đó nguyên văn
Cột tính ra (Thành tiền, Markup, Margin, Lợi nhuận VND, Đơn giá sau chiết khấu, Trạng thái, L / B / H) bị bỏ qua. */

// ctImportAlias: tiêu đề của bảng Phần thô -> khoá. Khoá nội bộ không ra row: stt, maBV (Mã số bản vẽ), dongSP
// (Dòng sản phẩm, làm hangMuc khi không có cột Hạng mục), thongTin (việc con, gộp vào thongSo).
var ctImportAlias = [][2]string{
	{"STT", "stt"}, {"Mã số bản vẽ", "maBV"}, {"Tên sản phẩm", "ten"}, {"Dòng sản phẩm", "dongSP"},
	{"Nhà cung cấp / nhà thầu", "ncc"}, {"Nhà cung cấp", "ncc"},
	{"Key Product Info (Thông tin chính)", "thongTin"}, {"Key Product Info", "thongTin"}, {"Thông tin chính", "thongTin"},
	{"Mô tả", "thongTin"}, {"Đơn vị tính", "dvt"}, {"Khối lượng", "kl"}, {"Hệ số", "hs"}, {"Ghi chú", "gc"},
	{"Hình ảnh", "hinhAnh"}, {"Giá cost nhà thầu", "giaNCC"}, {"Giá cost", "giaNCC"},
	{"Chiết khấu của nhà thầu (%)", "ckNT"}, {"Chiết khấu nhà thầu", "ckNT"},
	{"Giá đại lý - (Giá Dezon)", "dgnt"}, {"Giá đại lý", "dgnt"}, {"Lợi nhuận / giá vốn mục tiêu (%)", "mkPct"},
	{"Đơn giá (Dezon)", "dg"}, {"Chiết khấu cho khách hàng", "ckKH"}, {"Chiết khấu khách hàng", "ckKH"},
}

// ctImportGia: đầu vào giá (migration 0077) theo thứ tự khoá của row, nhãn trong câu lỗi, có phải phần trăm không.
var ctImportGia = []struct {
	k, nhan string
	pct     bool
}{
	{"giaNCC", "Giá cost nhà thầu", false}, {"ckNT", "Chiết khấu của nhà thầu", true},
	{"mkPct", "Lợi nhuận / giá vốn mục tiêu", true}, {"ckKH", "Chiết khấu cho khách hàng", true},
}

var (
	ctAliasByHeader = func() map[string]string {
		m := map[string]string{}
		for _, c := range ctImportAlias {
			m[ctAliasKey(c[0])] = c[1]
		}
		return m
	}()
	reMaCode  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]{0,39}$`)
	reCoSo    = regexp.MustCompile(`[0-9]`)
	reSTT     = regexp.MustCompile(`^[0-9]+([.,][0-9]+)*[.]?$`)
	reNhomLM  = regexp.MustCompile(`^([IVXLCDM]+)(?:\s*[.):\-]\s*|\s+)(\S.*)$`)
	reViecSo  = regexp.MustCompile(`^[0-9]{1,3}\s*[.)]\s*`)
	reCoChuSo = regexp.MustCompile(`^[0-9]`)
)

// ctAliasKey: bỏ dấu (đ -> d), chữ thường, chỉ giữ chữ và số: "GIÁ ĐẠI LÝ - (GIÁ DEZON)" = "giadailygiadezon".
func ctAliasKey(v any) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(jsval.S(v))) {
		switch {
		case r == 'đ':
			b.WriteRune('d')
		case unicode.Is(unicode.Mn, r):
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ctLaMa: chuỗi trông như mã sản phẩm (ASCII, không khoảng trắng, có chữ số hoặc toàn chữ hoa).
func ctLaMa(s string) bool {
	return reMaCode.MatchString(s) && (reCoSo.MatchString(s) || strings.ToUpper(s) == s)
}

// ctViec: ô Thông tin chính -> các việc con (mỗi dòng một việc, bỏ số đầu dòng "1." / "2)" nhưng giữ "1.5 m ...").
func ctViec(v string) []string {
	out := []string{}
	for _, l := range strings.Split(strings.ReplaceAll(v, "\r", ""), "\n") {
		l = strings.TrimSpace(l)
		// "2) 10 cái", "3. 5 m": dấu ")" hoặc dấu tách có khoảng trắng theo sau là số thứ tự; "1.5 m" là số thập phân
		if m := reViecSo.FindString(l); m != "" && (strings.Contains(m, ")") || strings.TrimRightFunc(m, unicode.IsSpace) != m || !reCoChuSo.MatchString(l[len(m):])) {
			l = strings.TrimSpace(l[len(m):])
		}
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

// ctImportPct: ô phần trăm -> số phần trăm (10 = 10%). Ô số có định dạng % của xlsx (Excel lưu 10% là 0.1) nhân 100;
// chuỗi có dấu "%" ("10%", "12,5 %") bỏ dấu rồi đọc như ctImportSo; số thường giữ nguyên (10 = 10%, 0.5 = 0,5%).
func ctImportPct(v any, dinhDangPct bool) (float64, bool) {
	if s, ok := v.(string); ok {
		if t := strings.TrimSpace(s); strings.HasSuffix(t, "%") {
			v = strings.TrimSuffix(t, "%")
		}
	}
	f, ok := ctImportSo(v)
	if _, so := v.(float64); ok && so && dinhDangPct {
		f = math.Round(f*100*1e6) / 1e6
	}
	return f, ok
}

// ctImportRows: các dòng có dữ liệu của sheet đầu -> {rows, loi}. dong = số dòng thật trong file (qscore.SheetRow.Dong).
// info (nil với CSV): ô gộp và ô định dạng phần trăm của xlsx (qscore.SheetCellInfo).
func ctImportRows(sr []qscore.SheetRow, info *qscore.SheetCells) (*omap.Map, error) {
	hr := -1
	cols := map[string]int{}
	nhanOf := map[string]string{} // khoá khớp qua ctImportAlias -> tiêu đề trong file (câu lỗi gọi đúng tên cột của file)
	for i := 0; i < len(sr) && i < 15; i++ {
		m := map[string]int{}
		nh := map[string]string{}
		for ci, h := range sr[i].Cells {
			k, ok := ctColByHeader[ctKey(h)]
			alias := false
			if !ok {
				k, ok = ctAliasByHeader[ctAliasKey(h)]
				alias = ok
			}
			if !ok {
				continue
			}
			if _, dup := m[k]; !dup {
				m[k] = ci
				if alias {
					nh[k] = strings.Join(strings.Fields(jsval.S(h)), " ")
				}
			}
		}
		if _, ok := m["ten"]; ok {
			hr, cols, nhanOf = i, m, nh
			break
		}
	}
	if hr < 0 {
		return nil, apperr.BadRequest("Không tìm thấy dòng tiêu đề có cột 'Nội dung công việc' - hãy dùng file mẫu")
	}
	idx := func(k string) int {
		if i, ok := cols[k]; ok {
			return i
		}
		return -1
	}
	// bố cục bảng: cột tên là "Tên sản phẩm" (bí danh), hoặc có cột Mã số bản vẽ / Dòng sản phẩm / Thông tin chính. Không bật chỉ
	// vì cột STT hay cột "Mô tả": file mẫu 16 cột thêm hai cột đó vẫn đọc y như file mẫu. bangPT (có Mã số bản vẽ / Dòng sản
	// phẩm, như file "I.Prilem"): tên trống mà ô Mã sản phẩm không giống mã thì làm tên
	bangPT := idx("maBV") >= 0 || idx("dongSP") >= 0
	// locMa: lọc ô Mã sản phẩm theo dáng mã chỉ khi có cột Mã số bản vẽ (file I.Prilem có, ô Mã sản phẩm ở đó hay ghi tên việc).
	// File tự xuất ở Danh sách sản phẩm (POST /work-items/export) có Dòng sản phẩm mà không có Mã số bản vẽ: giữ mã như đã lưu ("ksht")
	locMa := idx("maBV") >= 0
	// moTa: cột việc con là "Mô tả" (file tự xuất); có ô Thông số kỹ thuật thì dùng ô đó nguyên văn, bỏ việc ở "Mô tả"
	moTa := idx("thongTin") >= 0 && ctAliasKey(nhanOf["thongTin"]) == ctAliasKey("Mô tả")
	_, bang := nhanOf["ten"]
	if bangPT || (idx("thongTin") >= 0 && ctAliasKey(nhanOf["thongTin"]) != ctAliasKey("Mô tả")) {
		bang = true
	}
	if idx("hangMuc") < 0 && idx("dongSP") >= 0 {
		cols["hangMuc"] = idx("dongSP")
	}
	coGia := false
	for _, g := range ctImportGia {
		if idx(g.k) >= 0 {
			coGia = true
		}
	}
	tenCot := func(k, macDinh string) string {
		if s, ok := nhanOf[k]; ok {
			return s
		}
		return macDinh
	}
	// own: ô của dòng, trống khi (bố cục bảng) ô nằm trong vùng gộp mà không phải ô đầu vùng
	gop := func(dong, ci int) bool { return bang && info != nil && info.Gop[[2]int{dong, ci}] }
	own := func(r []any, dong int, k string) string {
		i := idx(k)
		if i < 0 || gop(dong, i) {
			return ""
		}
		return cellStr(r, i)
	}
	// dòng nhóm: chỉ có ô cột STT (không có cột STT: cột A), không phải số thứ tự / ghi chú
	nhomOf := func(r []any, dong int) (string, bool) {
		gi := max(idx("stt"), 0)
		if gi == idx("ten") {
			return "", false
		}
		for ci := range r {
			if ci != gi && !gop(dong, ci) && cellStr(r, ci) != "" {
				return "", false
			}
		}
		v := ""
		if !gop(dong, gi) {
			v = cellStr(r, gi)
		}
		if v == "" || reSTT.MatchString(v) || strings.HasPrefix(ctKey(v), ctKey("Ghi chú")) {
			return "", false
		}
		return v, true
	}
	type ctItem struct {
		dong int
		ten  string
		o    *omap.Map
		msgs []string
		viec []string
	}
	var items []*ctItem
	var tran *omap.Map  // quá ctImportMaxRows công tác
	nhom := [2]string{} // {maNhom, hangMuc} của dòng nhóm gần nhất
	n := 0
	for ri := hr + 1; ri < len(sr); ri++ {
		r := sr[ri].Cells
		dong := sr[ri].Dong
		ten := cellStr(r, idx("ten"))
		if bang {
			ten = own(r, dong, "ten")
			if d := own(r, dong, "maSP"); bangPT && ten == "" && d != "" && !ctLaMa(d) {
				ten = d
				if dsp := own(r, dong, "dongSP"); dsp != "" {
					ten = dsp + " - " + d
				}
			}
			if ten == "" {
				if v, ok := nhomOf(r, dong); ok {
					nhom = [2]string{"", v}
					if m := reNhomLM.FindStringSubmatch(v); m != nil {
						nhom = [2]string{m[1], strings.TrimSpace(m[2])}
					}
				} else if len(items) > 0 {
					it := items[len(items)-1]
					it.viec = append(it.viec, ctViec(own(r, dong, "thongTin"))...)
				}
				continue
			}
		}
		if ten == "" {
			continue
		}
		// dòng ghi chú cuối file mẫu: cột A "Ghi chú: ...", các ô khác trống
		if a := cellStr(r, 0); strings.HasPrefix(ctKey(a), ctKey("Ghi chú:")) {
			khac := false
			for ci := 1; ci < len(r); ci++ {
				if cellStr(r, ci) != "" {
					khac = true
					break
				}
			}
			if !khac {
				continue
			}
		}
		if n >= ctImportMaxRows {
			tran = omap.Of("dong", dong, "msg", "Chỉ đọc "+strconv.Itoa(ctImportMaxRows)+" công tác đầu tiên của file - tách file để nhập phần còn lại", "ten", ten)
			break
		}
		n++
		o := omap.New()
		var msgs []string
		for _, c := range ctImportCols {
			k, nhan := c[1], tenCot(c[1], c[0])
			v := own(r, dong, k) // bố cục bảng: ô gộp ngang / dọc không lặp giá trị ô đầu vùng
			if k == "ten" {
				v = ten
			}
			switch {
			case k == "loai":
				ma := "kt_chitiet"
				if v != "" {
					if x, ok := ctLoaiByLabel[ctKey(v)]; ok {
						ma = x
					} else {
						msgs = append(msgs, "Loại báo giá '"+v+"' không hợp lệ")
						ma = ""
					}
				}
				o.Set(k, ma)
			case k == "mode":
				ma := "item"
				if v != "" {
					if x, ok := ctModeByLabel[ctKey(v)]; ok {
						ma = x
					} else {
						msgs = append(msgs, "Cách tính '"+v+"' không hợp lệ")
						ma = ""
					}
				}
				o.Set(k, ma)
			case ctImportNum[k]:
				// ô sai giữ "" trong row để người dùng nhập lại ở form
				f, ok := 0.0, true
				if v != "" {
					f, ok = ctImportSo(r[idx(k)])
				}
				switch {
				case v == "":
					o.Set(k, "")
				case !ok:
					msgs = append(msgs, nhan+" '"+v+"' không phải số")
					o.Set(k, "")
				case f < 0:
					msgs = append(msgs, nhan+" '"+v+"' không được âm")
					o.Set(k, "")
				default:
					o.Set(k, f)
				}
			default:
				o.Set(k, v)
			}
		}
		// cột "Thứ tự" (tuỳ chọn): số nguyên ≥ 0 như ràng buộc của cột sort_order
		if v := own(r, dong, "thuTu"); v != "" {
			f, isNum := r[idx("thuTu")].(float64)
			if !isNum && reSoNguyen.MatchString(v) {
				f, isNum = qscore.N(v), true
			}
			if isNum && f >= 0 && f == math.Trunc(f) && f <= math.MaxInt32 {
				o.Set("thuTu", f)
			} else {
				msgs = append(msgs, "Thứ tự '"+v+"' phải là số nguyên không âm")
			}
		}
		// cột "Mã sản phẩm" (tuỳ chọn, migration 0076): chỉ thêm khoá khi file có cột này (bố cục bảng: xem đầu mục)
		if i := idx("maSP"); i >= 0 || idx("maBV") >= 0 {
			ma := own(r, dong, "maSP")
			if locMa && !ctLaMa(ma) {
				ma = ""
				if b := own(r, dong, "maBV"); ctLaMa(b) {
					ma = b
				}
			}
			o.Set("maSP", ma)
		}
		if bang {
			if jsval.S(o.Val("maNhom")) == "" {
				o.Set("maNhom", nhom[0])
			}
			if jsval.S(o.Val("hangMuc")) == "" {
				o.Set("hangMuc", nhom[1])
			}
		}
		// đầu vào giá (migration 0077): đủ 4 khoá khi file có ít nhất một cột; phần trăm số nguyên (10 = 10%)
		if coGia {
			for _, g := range ctImportGia {
				nh := tenCot(g.k, g.nhan)
				v := own(r, dong, g.k)
				if v == "" {
					o.Set(g.k, "")
					continue
				}
				var f float64
				ok := false
				if g.pct {
					f, ok = ctImportPct(r[idx(g.k)], info != nil && info.PhanTram[[2]int{dong, idx(g.k)}])
				} else {
					f, ok = ctImportSo(r[idx(g.k)])
				}
				switch {
				case !ok:
					msgs = append(msgs, nh+" '"+v+"' không phải số")
				case f < 0:
					msgs = append(msgs, nh+" '"+v+"' không được âm")
				case (g.k == "ckNT" || g.k == "ckKH") && f > 100:
					msgs = append(msgs, nh+" '"+strings.ReplaceAll(jsval.S(f), ".", ",")+"%' phải từ 0 đến 100%")
				default:
					o.Set(g.k, f)
					continue
				}
				o.Set(g.k, "")
			}
			// Giá đại lý = round(giá cost × (1 - CK nhà thầu%)) (CK trống = 0); Đơn giá = MROUND(giá đại lý × (1 + LN%), 1000)
			// khi có LN mục tiêu. Chỉ điền ô trống của file, không tính ngược LN từ giá đã có.
			ck, ckOK := o.Val("ckNT").(float64)
			if own(r, dong, "ckNT") == "" {
				ck, ckOK = 0, true
			}
			if g, ok := o.Val("giaNCC").(float64); ok && ckOK && own(r, dong, "dgnt") == "" {
				o.Set("dgnt", math.Round(g*(1-ck/100)))
			}
			if nt, ok := o.Val("dgnt").(float64); ok && own(r, dong, "dg") == "" {
				if mk, ok := o.Val("mkPct").(float64); ok {
					// như Excel: làm tròn 1e-6 trước rồi mới MROUND (100000 × 1,255 = 125499,999... -> 125500 -> 126000)
					x := math.Round(nt*(1+mk/100)*1e6) / 1e6
					o.Set("dg", math.Round(x/1000)*1000)
				}
			}
		}
		it := &ctItem{dong: dong, ten: ten, o: o, msgs: msgs}
		if bang {
			it.viec = ctViec(own(r, dong, "thongTin"))
		}
		items = append(items, it)
	}
	rows := []any{}
	loi := []any{}
	for _, it := range items {
		if moTa && jsval.S(it.o.Val("thongSo")) != "" {
			it.viec = nil
		}
		if len(it.viec) > 0 {
			ts := "## Thông tin chính\n" + strings.Join(it.viec, "\n")
			if cu := jsval.S(it.o.Val("thongSo")); cu != "" {
				ts = cu + "\n" + ts
			}
			it.o.Set("thongSo", ts)
		}
		if jsval.S(it.o.Val("hangMuc")) == "" {
			it.msgs = append(it.msgs, "Thiếu Hạng mục")
		}
		if len(it.msgs) > 0 {
			loi = append(loi, omap.Of("dong", it.dong, "msg", strings.Join(it.msgs, "; "), "ten", it.ten, "row", it.o))
			continue
		}
		rows = append(rows, it.o)
	}
	if tran != nil {
		loi = append(loi, tran)
	}
	return omap.Of("rows", rows, "loi", loi), nil
}

// CtImportParse: đọc file nhập công tác (base64 + đuôi file "xlsx" / "csv") -> {rows, loi}.
//   - rows: object công tác theo khoá ctSave (ten, hangMuc, maNhom, loai, mode, dvt, kl, dt, hs, ncc, dg, dgnt, gc,
//     thongSo, phamVi, hinhAnh); ô Loại / Cách tính trống -> mặc định của ctToRow (kt_chitiet / item);
//     thêm thuTu khi file có cột "Thứ tự" (tuỳ chọn, ngoài 16 cột của file mẫu) và ô đó có giá trị
//   - loi: [{dong, msg, ten, row}] - dòng có nhãn Loại / Cách tính lạ, ô số không đọc được hoặc âm, Thứ tự sai, thiếu
//     Hạng mục; row = bản đọc được, ô sai để trống, giao diện đưa vào danh sách chờ để người dùng sửa;
//     dong = số dòng thật trong file (tính cả dòng trống xen giữa)
//   - số: ô số của xlsx giữ nguyên; chuỗi đọc kiểu Việt Nam như form (xem ctImportSo)
//   - bỏ qua dòng không có Nội dung công việc và dòng "Ghi chú: ..." của file mẫu
//   - cũng đọc file kiểu bảng Phần thô ở Bóc tách (tiêu đề "Tên sản phẩm", dòng nhóm "I.Prilem", công tác gộp ô nhiều
//     dòng với việc con ở cột Thông tin chính; xem ctImportAlias). File mẫu thêm cột STT / "Mô tả" vẫn đọc như file mẫu. Có cột giá cost / chiết khấu / lợi nhuận mục tiêu thì
//     row thêm giaNCC, ckNT, mkPct, ckKH (sau các khoá cũ)
//
// Cùng quyền với CtSaveGated: chỉ tài khoản được thêm dữ liệu.
func (s *Service) CtImportParse(ctx context.Context, a *actor.Actor, base64Data, ext any) (*omap.Map, error) {
	edit, _, err := s.spPerms(ctx, a)
	if err != nil {
		return nil, err
	}
	if !edit {
		return nil, apperr.New("Tài khoản không có quyền thêm dữ liệu")
	}
	buf := qscore.DecodeBase64(jsval.S(base64Data))
	if len(buf) == 0 {
		return nil, apperr.BadRequest("Chưa có nội dung file")
	}
	csv := strings.Contains(strings.ToLower(jsval.S(ext)), "csv")
	sr, err := qscore.SheetRows(buf, jsval.S(ext))
	switch {
	case err == nil:
	case err.Error() == "File không có sheet dữ liệu":
		return nil, apperr.BadRequest(err.Error())
	case csv:
		return nil, apperr.BadRequest("Không đọc được file CSV - hãy lưu lại bằng Excel dạng 'CSV UTF-8' rồi chọn lại")
	default:
		// lỗi của bộ đọc zip (tiếng Anh, như JSZip) không đưa ra giao diện
		return nil, apperr.BadRequest("Không đọc được file Excel (.xlsx) - file hỏng hoặc không phải .xlsx. Hãy mở bằng Excel, lưu lại dạng .xlsx (hoặc CSV UTF-8) rồi chọn lại")
	}
	var info *qscore.SheetCells
	if !csv {
		info = qscore.SheetCellInfo(buf)
	}
	return ctImportRows(sr, info)
}
