package assistant

// Bộ máy sinh & thực thi quy tắc trích xuất Excel (extractionSpec) trên RAM.
// AI chỉ phân tích mẫu gọn (~10-14 dòng) 1 lần cho mỗi kiểu tiêu đề bảng để sinh JSON quy tắc;
// Go thực thi quy tắc đó trên toàn bộ hàng trăm / nghìn dòng còn lại với 0 thêm token và giữ nguyên văn từng ký tự.

import (
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

const spellcheckRuleSystem = `Bạn là bộ phân tích cấu trúc bảng Excel (mẫu chuẩn hoặc báo giá/BOQ tự do của nhà cung cấp).
Từ mẫu vài dòng (R<số dòng>: <CỘT>="<giá trị>"), HÃY CHỈ TRẢ VỀ MỘT JSON QUY TẮC ÁNH XẠ CỘT để backend tự chạy cho toàn bộ file. KHÔNG liệt kê danh sách sản phẩm.

Tên trường đích hợp lệ:
ma, ten, thuongHieu, dongSanPham, nhomSanPham, ncc, dvt, congSuat, nhietDo, gocChieu, kichThuoc, mauSac, baoHanh

Quy tắc cấu trúc JSON:
- skipSheet: true nếu sheet KHÔNG phải danh sách/báo giá sản phẩm (vd mã màu, công trình, câu hỏi), ngược lại false.
- headerRow: số dòng tiêu đề cột (1-indexed).
- dataStartRow: số dòng bắt đầu dòng sản phẩm đầu tiên (1-indexed).
- stopKeywords: mảng cụm từ báo kết thúc bảng sản phẩm (vd ["TỔNG TIỀN HÀNG", "TỔNG CỘNG", "CHIẾT KHẤU"]).
- skipPrefixes: tiền tố dòng gợi ý/ví dụ cần bỏ (mặc định luôn bỏ "VD:", "VD :").
- columns: mảng quy tắc từng cột:
  * mode "direct": lấy nguyên văn (col, field).
  * mode "line": tách \n, bỏ dropLines, lấy dòng lineIndex (0=đầu, -1=cuối) vào field. Dùng cho cột thương hiệu có nhãn phụ (vd "ADES\nNew" -> dropLines:["New"], lineIndex:0).
  * mode "joinLines": tách \n, bỏ dropLines, nối lại vào field (giữ liền quanh dấu '-' / '/').
  * mode "splitFirstRest": tách \n, bỏ dropLines; >=2 dòng -> dòng 0 vào firstField, phần còn lại nối vào restField; 1 dòng -> theo singleTo ("auto"|"first"|"rest"|"ten"). BẮT BUỘC ưu tiên dùng splitFirstRest với singleTo:"auto" (KHÔNG tách 2 rule mode:"line" lineIndex:0 và lineIndex:1) cho cột gộp dòng+mã vì bảng thường xen kẽ ô 2 dòng ("Mars\nM7512A", "Element\n 60/220-\n240/24 G2") và ô 1 dòng chỉ có mã ("RW13506-02", "V1616") hoặc tên ("CẢM BIẾN") (firstField:"dongSanPham", restField:"ma", singleTo:"auto").
  * mode "regex": lấy group 1 (hoặc toàn bộ match) của pattern vào field.
  * onlyIfEmpty: true nếu chỉ điền khi trường đích đang trống.
- pairedKV (tuỳ chọn): khi 2 cột kề nhau liệt kê nhãn thông số & giá trị song song theo \n (vd cột G="Loại đèn\nCông suất\nNhiệt độ màu", cột H="Âm trần\n12W\n4000K"):
  {"keyCol":"G","valCol":"H","keyMap":{"Loại đèn":"ten","Công suất":"congSuat","Power max":"congSuat","Nhiệt độ màu":"nhietDo","Góc chiếu":"gocChieu","Kích thước":"kichThuoc","Màu sắc":"mauSac","Bảo hành":"baoHanh"}}
- inlineKV (tuỳ chọn): khi 1 ô chứa nhiều cặp "Nhãn: Giá trị" cách nhau \n:
  {"col":"G","sep":":","keyMap":{"Công suất":"congSuat",...}}

KHÔNG ánh xạ cột STT, cột ký hiệu bản vẽ ("Code": L1, L1a, DL1, SP1, ST, WL1, LL01), cột ảnh, cột số lượng/tầng, cột đơn giá/thành tiền.
Chỉ trả về JSON hợp lệ theo mẫu:
{"skipSheet":false,"headerRow":1,"dataStartRow":2,"stopKeywords":[],"skipPrefixes":[],"columns":[],"pairedKV":null,"inlineKV":null}`

var validExtractFields = map[string]bool{
	"ma": true, "ten": true, "thuongHieu": true, "dongSanPham": true,
	"nhomSanPham": true, "ncc": true, "dvt": true, "congSuat": true,
	"nhietDo": true, "gocChieu": true, "kichThuoc": true, "mauSac": true, "baoHanh": true,
}

func isValidExtractField(field string) bool {
	if validExtractFields[field] {
		return true
	}
	_, ok := productColByCol(field)
	return ok
}

type columnRule struct {
	Col         string   `json:"col"`
	Field       string   `json:"field"`
	Mode        string   `json:"mode"`
	LineIndex   int      `json:"lineIndex"`
	FirstField  string   `json:"firstField"`
	RestField   string   `json:"restField"`
	SingleTo    string   `json:"singleTo"`
	DropLines   []string `json:"dropLines"`
	JoinSep     string   `json:"joinSep"`
	Pattern     string   `json:"pattern"`
	OnlyIfEmpty bool     `json:"onlyIfEmpty"`
}

type pairedKVRule struct {
	KeyCol string            `json:"keyCol"`
	ValCol string            `json:"valCol"`
	KeyMap map[string]string `json:"keyMap"`
}

type inlineKVRule struct {
	Col    string            `json:"col"`
	Sep    string            `json:"sep"`
	KeyMap map[string]string `json:"keyMap"`
}

type extractionSpec struct {
	SkipSheet    bool          `json:"skipSheet"`
	HeaderRow    int           `json:"headerRow"`
	DataStartRow int           `json:"dataStartRow"`
	StopKeywords []string      `json:"stopKeywords"`
	SkipPrefixes []string      `json:"skipPrefixes"`
	Columns      []columnRule  `json:"columns"`
	PairedKV     *pairedKVRule `json:"pairedKV"`
	InlineKV     *inlineKVRule `json:"inlineKV"`
	// chỉ có khi nhập sản phẩm mới từ file (importRuleSystem, product_import.go)
	Nganh   string `json:"nganh"`
	HangMuc string `json:"hangMuc"`
	GiaCol  string `json:"giaCol"`
	CkCol   string `json:"ckCol"`
}

func normColKey(col string) string {
	return strings.ToUpper(strings.TrimSpace(col))
}

func parseExtractionSpec(raw string) (*extractionSpec, error) {
	cleaned := stripCodeFence(raw)
	if cleaned == "" {
		return nil, errors.New("quy tắc rỗng")
	}
	var spec extractionSpec
	if err := json.Unmarshal([]byte(cleaned), &spec); err != nil {
		i, j := strings.IndexByte(cleaned, '{'), strings.LastIndexByte(cleaned, '}')
		if i < 0 || j <= i {
			return nil, err
		}
		if err2 := json.Unmarshal([]byte(cleaned[i:j+1]), &spec); err2 != nil {
			return nil, err2
		}
	}
	if spec.SkipSheet {
		return &spec, nil
	}
	hasValid := false
	for i := range spec.Columns {
		c := &spec.Columns[i]
		c.Col = normColKey(c.Col)
		c.Mode = strings.TrimSpace(c.Mode)
		if c.Mode == "" {
			c.Mode = "direct"
		}
		c.SingleTo = strings.TrimSpace(c.SingleTo)
		if c.Col == "" {
			continue
		}
		switch c.Mode {
		case "splitFirstRest":
			if isValidExtractField(c.FirstField) || isValidExtractField(c.RestField) {
				hasValid = true
			}
		case "direct", "line", "joinLines", "regex":
			if isValidExtractField(c.Field) {
				hasValid = true
			}
		}
	}
	if spec.PairedKV != nil {
		spec.PairedKV.KeyCol = normColKey(spec.PairedKV.KeyCol)
		spec.PairedKV.ValCol = normColKey(spec.PairedKV.ValCol)
		if spec.PairedKV.KeyCol != "" && spec.PairedKV.ValCol != "" {
			for _, f := range spec.PairedKV.KeyMap {
				if isValidExtractField(f) {
					hasValid = true
					break
				}
			}
		}
	}
	if spec.InlineKV != nil {
		spec.InlineKV.Col = normColKey(spec.InlineKV.Col)
		if strings.TrimSpace(spec.InlineKV.Sep) == "" {
			spec.InlineKV.Sep = ":"
		}
		if spec.InlineKV.Col != "" {
			for _, f := range spec.InlineKV.KeyMap {
				if isValidExtractField(f) {
					hasValid = true
					break
				}
			}
		}
	}
	if !hasValid {
		return nil, errors.New("quy tắc không có ánh xạ cột hợp lệ")
	}
	return &spec, nil
}

func setProductField(p *excelProduct, field, val string, onlyIfEmpty bool) {
	v := strings.TrimSpace(val)
	if v == "" {
		return
	}
	assign := func(dst *string) {
		if onlyIfEmpty && *dst != "" {
			return
		}
		*dst = v
	}
	switch field {
	case "ma", "ma_sp":
		assign(&p.Ma)
	case "ten", "ten_sp":
		assign(&p.Ten)
	case "thuongHieu", "thuong_hieu":
		assign(&p.ThuongHieu)
	case "dongSanPham", "dong_sp":
		assign(&p.DongSanPham)
	case "nhomSanPham", "nhom_sp":
		assign(&p.NhomSanPham)
	case "ncc", "nha_cung_cap":
		assign(&p.NCC)
	case "dvt":
		assign(&p.DVT)
	case "congSuat", "cong_suat_w":
		assign(&p.CongSuat)
	case "nhietDo", "nhiet_do_mau_k":
		assign(&p.NhietDo)
	case "gocChieu", "goc_chieu_deg":
		assign(&p.GocChieu)
	case "kichThuoc", "kich_thuoc":
		assign(&p.KichThuoc)
	case "mauSac", "mau_sac":
		assign(&p.MauSac)
	case "baoHanh", "bao_hanh_nam":
		assign(&p.BaoHanh)
	default:
		if _, ok := productColByCol(field); ok {
			if p.Extra == nil {
				p.Extra = map[string]string{}
			}
			if onlyIfEmpty && p.Extra[field] != "" {
				return
			}
			p.Extra[field] = v
		}
	}
}

func splitTrimNonEmpty(raw string, drop map[string]bool) []string {
	parts := strings.Split(strings.ReplaceAll(strings.ReplaceAll(raw, "\r\n", "\n"), "\r", "\n"), "\n")
	out := make([]string, 0, len(parts))
	for _, ln := range parts {
		t := strings.TrimSpace(ln)
		if t == "" {
			continue
		}
		if len(drop) > 0 && drop[strings.ToLower(t)] {
			continue
		}
		out = append(out, t)
	}
	return out
}

func smartJoinLines(lines []string, sep string) string {
	if len(lines) == 0 {
		return ""
	}
	if sep == "" {
		sep = " "
	}
	if sep != " " {
		return strings.Join(lines, sep)
	}
	var b strings.Builder
	for i, ln := range lines {
		if i > 0 {
			prev := lines[i-1]
			if !strings.HasSuffix(prev, "-") && !strings.HasSuffix(prev, "/") &&
				!strings.HasPrefix(ln, "-") && !strings.HasPrefix(ln, "/") {
				b.WriteByte(' ')
			}
		}
		b.WriteString(ln)
	}
	return b.String()
}

// looksLikeCode: phân biệt mã SP (RW13506-02, V1616, RS86) với tên tiếng Việt (CẢM BIẾN, Đèn âm trần).
func looksLikeCode(s string) bool {
	t := strings.TrimSpace(s)
	if t == "" || len(strings.Fields(t)) > 2 {
		return false
	}
	hasDigitOrSep := false
	for _, r := range t {
		if r > 127 {
			return false
		}
		if unicode.IsDigit(r) || r == '-' || r == '_' || r == '/' {
			hasDigitOrSep = true
		}
	}
	return hasDigitOrSep
}

func normKVKey(k string) string {
	k = strings.TrimSpace(k)
	k = strings.TrimRight(k, ":：")
	return normLoose(k)
}

func buildNormKeyMap(src map[string]string) map[string]string {
	out := make(map[string]string, len(src))
	for k, f := range src {
		if !isValidExtractField(f) {
			continue
		}
		if nk := normKVKey(k); nk != "" {
			out[nk] = f
		}
	}
	return out
}

func hasSkipPrefix(s string, prefixes []string) bool {
	n := normLoose(s)
	if n == "" {
		return false
	}
	for _, pre := range prefixes {
		if pre != "" && strings.HasPrefix(n, pre) {
			return true
		}
	}
	return false
}

func applyExtractionSpec(sh excelSheetData, spec *extractionSpec, warnings *[]string) []excelProduct {
	if spec == nil || spec.SkipSheet || len(sh.Rows) == 0 {
		return nil
	}
	actualHeaderRow := sh.Rows[detectTableHeaderIdx(sh)].RowNum
	startRow := spec.DataStartRow
	if startRow <= 0 {
		startRow = actualHeaderRow + 1
	} else if spec.HeaderRow > 0 && actualHeaderRow != spec.HeaderRow {
		delta := spec.DataStartRow - spec.HeaderRow
		if delta < 1 {
			delta = 1
		}
		startRow = actualHeaderRow + delta
	}

	stopNorm := make([]string, 0, len(spec.StopKeywords))
	for _, kw := range spec.StopKeywords {
		if nk := normLoose(kw); nk != "" {
			stopNorm = append(stopNorm, nk)
		}
	}
	skipPre := []string{"VD:", "VD :"}
	for _, pre := range spec.SkipPrefixes {
		if np := normLoose(pre); np != "" && !containsStr(skipPre, np) {
			skipPre = append(skipPre, np)
		}
	}

	// Tiền biên dịch regex và bảng dropLines cho từng cột
	type compiledCol struct {
		rule columnRule
		drop map[string]bool
		re   *regexp.Regexp
	}
	cols := make([]compiledCol, 0, len(spec.Columns))
	for _, c := range spec.Columns {
		if c.Col == "" {
			continue
		}
		cc := compiledCol{rule: c}
		if len(c.DropLines) > 0 {
			cc.drop = make(map[string]bool, len(c.DropLines))
			for _, d := range c.DropLines {
				if td := strings.ToLower(strings.TrimSpace(d)); td != "" {
					cc.drop[td] = true
				}
			}
		}
		if c.Mode == "regex" {
			re, err := regexp.Compile(c.Pattern)
			if err != nil {
				if warnings != nil {
					*warnings = append(*warnings, "Quy tắc regex không hợp lệ ở cột "+c.Col+", đã bỏ qua")
				}
				continue
			}
			cc.re = re
		}
		cols = append(cols, cc)
	}

	var pairedMap map[string]string
	pairedActive := spec.PairedKV != nil && spec.PairedKV.KeyCol != "" && spec.PairedKV.ValCol != ""
	if pairedActive {
		pairedMap = buildNormKeyMap(spec.PairedKV.KeyMap)
	}
	var inlineMap map[string]string
	inlineActive := spec.InlineKV != nil && spec.InlineKV.Col != ""
	if inlineActive {
		inlineMap = buildNormKeyMap(spec.InlineKV.KeyMap)
	}

	// Đánh dấu cột có rule lấy mã SP ở dòng >= 1 (để bọc an toàn khi gặp ô chỉ có 1 dòng là mã SP)
	colHasMaRule := map[string]bool{}
	for _, cc := range cols {
		r := cc.rule
		if (r.Mode == "line" && (r.Field == "ma" || r.Field == "ma_sp") && r.LineIndex > 0) ||
			(r.Mode == "splitFirstRest" && (r.RestField == "ma" || r.RestField == "ma_sp")) {
			colHasMaRule[r.Col] = true
		}
	}

	// Tự động quét thêm mọi cột tiêu đề chuẩn chưa nằm trong quy tắc AI (đảm bảo không bỏ sót cột)
	mappedLetters := map[string]bool{}
	for _, cc := range cols {
		mappedLetters[cc.rule.Col] = true
	}
	if pairedActive {
		mappedLetters[spec.PairedKV.KeyCol] = true
		mappedLetters[spec.PairedKV.ValCol] = true
	}
	if inlineActive {
		mappedLetters[spec.InlineKV.Col] = true
	}
	type autoExtraCol struct {
		letter string
		col    string
	}
	var autoExtras []autoExtraCol
	hRow := sh.Rows[detectTableHeaderIdx(sh)]
	for _, letter := range sh.ColLetters {
		if mappedLetters[letter] {
			continue
		}
		if h := strings.TrimSpace(hRow.Cells[letter]); h != "" {
			if def, ok := lookupProductCol(h); ok {
				autoExtras = append(autoExtras, autoExtraCol{letter: letter, col: def.Col})
			}
		}
	}

	kvWarnCount := 0
	var out []excelProduct
	for _, row := range sh.Rows {
		if row.RowNum < startRow || row.RowNum == actualHeaderRow {
			continue
		}
		// Dừng khi gặp từ khoá kết thúc bảng
		if len(stopNorm) > 0 {
			stop := false
			for _, v := range row.Cells {
				nv := normLoose(v)
				for _, kw := range stopNorm {
					if strings.Contains(nv, kw) {
						stop = true
						break
					}
				}
				if stop {
					break
				}
			}
			if stop {
				break
			}
		}

		p := excelProduct{
			Sheet:   sh.Name,
			Row:     row.RowNum,
			Sources: []string{fmtSource(sh.Name, row.RowNum)},
		}

		for _, cc := range cols {
			raw, ok := row.Cells[cc.rule.Col]
			if !ok || raw == "" {
				continue
			}
			r := cc.rule
			switch r.Mode {
			case "direct":
				// Giữ nguyên văn khoảng trắng nội bộ / dấu / Unicode NFD-NFC
				setProductField(&p, r.Field, trimField(raw), r.OnlyIfEmpty)
			case "line":
				lines := splitTrimNonEmpty(raw, cc.drop)
				if len(lines) == 0 {
					continue
				}
				if len(lines) == 1 && looksLikeCode(lines[0]) {
					if (r.Field == "ma" || r.Field == "ma_sp") && r.LineIndex > 0 {
						setProductField(&p, r.Field, lines[0], r.OnlyIfEmpty)
						if p.DongSanPham == lines[0] {
							p.DongSanPham = ""
						}
						continue
					}
					if (r.Field == "dongSanPham" || r.Field == "dong_sp") && r.LineIndex == 0 && colHasMaRule[r.Col] {
						continue
					}
				}
				idx := r.LineIndex
				if idx < 0 {
					idx = len(lines) + idx
				}
				if idx >= 0 && idx < len(lines) {
					val := lines[idx]
					if (r.Field == "ma" || r.Field == "ma_sp") &&
						(strings.HasSuffix(val, "-") || strings.HasSuffix(val, "/")) &&
						idx+1 < len(lines) {
						val = smartJoinLines(lines[idx:], r.JoinSep)
					}
					setProductField(&p, r.Field, val, r.OnlyIfEmpty)
				}
			case "joinLines":
				lines := splitTrimNonEmpty(raw, cc.drop)
				if len(lines) > 0 {
					setProductField(&p, r.Field, smartJoinLines(lines, r.JoinSep), r.OnlyIfEmpty)
				}
			case "splitFirstRest":
				lines := splitTrimNonEmpty(raw, cc.drop)
				if len(lines) >= 2 {
					setProductField(&p, r.FirstField, lines[0], r.OnlyIfEmpty)
					setProductField(&p, r.RestField, smartJoinLines(lines[1:], r.JoinSep), r.OnlyIfEmpty)
				} else if len(lines) == 1 {
					ln := lines[0]
					isMaRest := r.RestField == "ma" || r.RestField == "ma_sp"
					switch r.SingleTo {
					case "first":
						if isMaRest && looksLikeCode(ln) {
							setProductField(&p, r.RestField, ln, r.OnlyIfEmpty)
						} else {
							setProductField(&p, r.FirstField, ln, r.OnlyIfEmpty)
						}
					case "rest":
						setProductField(&p, r.RestField, ln, r.OnlyIfEmpty)
					case "ten":
						setProductField(&p, "ten", ln, r.OnlyIfEmpty)
					default: // auto
						if looksLikeCode(ln) {
							setProductField(&p, r.RestField, ln, r.OnlyIfEmpty)
						} else if isMaRest {
							setProductField(&p, "ten", ln, r.OnlyIfEmpty)
						} else {
							setProductField(&p, r.FirstField, ln, r.OnlyIfEmpty)
						}
					}
				}
			case "regex":
				if cc.re == nil {
					continue
				}
				m := cc.re.FindStringSubmatch(raw)
				if len(m) >= 2 {
					setProductField(&p, r.Field, m[1], r.OnlyIfEmpty)
				} else if len(m) == 1 {
					setProductField(&p, r.Field, m[0], r.OnlyIfEmpty)
				}
			}
		}

		if pairedActive {
			keys := splitTrimNonEmpty(row.Cells[spec.PairedKV.KeyCol], nil)
			vals := splitTrimNonEmpty(row.Cells[spec.PairedKV.ValCol], nil)
			if len(keys) > 0 && len(vals) > 0 {
				if len(keys) != len(vals) && kvWarnCount < 3 && warnings != nil {
					kvWarnCount++
					*warnings = append(*warnings,
						sh.Name+" · dòng "+strconv.Itoa(row.RowNum)+": lệch số dòng thông số ("+
							strconv.Itoa(len(keys))+"/"+strconv.Itoa(len(vals))+")")
				}
				n := len(keys)
				if len(vals) < n {
					n = len(vals)
				}
				for i := 0; i < n; i++ {
					if f, ok := pairedMap[normKVKey(keys[i])]; ok {
						setProductField(&p, f, vals[i], f == "ten" || f == "ten_sp")
					} else if def, ok := lookupProductCol(keys[i]); ok {
						setProductField(&p, def.Col, vals[i], true)
					}
				}
			}
		}

		if inlineActive {
			sep := spec.InlineKV.Sep
			for _, ln := range splitTrimNonEmpty(row.Cells[spec.InlineKV.Col], nil) {
				idx := strings.Index(ln, sep)
				if idx <= 0 {
					continue
				}
				k := ln[:idx]
				v := ln[idx+len(sep):]
				if f, ok := inlineMap[normKVKey(k)]; ok {
					setProductField(&p, f, v, f == "ten" || f == "ten_sp")
				} else if def, ok := lookupProductCol(k); ok {
					setProductField(&p, def.Col, v, true)
				}
			}
		}

		for _, ax := range autoExtras {
			if raw, ok := row.Cells[ax.letter]; ok && raw != "" {
				setProductField(&p, ax.col, trimField(raw), true)
			}
		}

		if hasSkipPrefix(p.Ma, skipPre) || hasSkipPrefix(p.Ten, skipPre) {
			continue
		}
		if p.Ma == "" && p.Ten == "" {
			continue
		}
		out = append(out, p)
	}
	return out
}
