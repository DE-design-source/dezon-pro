package assistant

// Trích xuất JSON sản phẩm từ phản hồi Gemini, khử trùng lặp, so khớp 3 tầng với danh mục sản phẩm DB
// (Exact Key -> Fuzzy Match -> Chưa có DB) và phân loại sai lệch (chinh_ta / dinh_dang / noi_dung).
// Mọi trường đọc từ DB đều tôn trọng quyền cột (spDeny) và trường ẩn theo người tạo ("_an").

import (
	"context"
	"encoding/json"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

const spellcheckExtractSystem = `Bạn là bộ trích xuất dữ liệu sản phẩm từ bảng Excel (file nhập mẫu hoặc file báo giá / BOQ tự do của nhà cung cấp).
Nhiệm vụ: đọc nội dung bảng dạng R<số dòng>: <CỘT>="<giá trị>" và trả về danh sách sản phẩm theo cấu trúc JSON chuẩn.

Quy tắc bắt buộc:
1. Bỏ qua tiêu đề công ty, địa chỉ, thông tin khách hàng, dòng tiêu đề cột, dòng ví dụ bắt đầu bằng "VD:", dòng tổng tiền, chiết khấu, VAT, điều khoản thương mại.
2. Phân biệt MÃ SẢN PHẨM (ma) với ký hiệu bản vẽ (L1, L1a, L2, DL1, SP1, ST, WL1, LL01 ở cột Code / Ký hiệu). KHÔNG lấy ký hiệu bản vẽ làm ma.
3. Với ô gộp nhiều dòng (\n):
   - Cột thương hiệu kiểu "ADES\nNew" -> thuongHieu = "ADES" (bỏ nhãn phụ "New").
   - Cột dòng + mã kiểu "Mars\nM7512A" -> dongSanPham = "Mars", ma = "M7512A".
   - Mã bị ngắt dòng kiểu "Element\n 60/220-\n240/24 G2" -> nối lại thành "Element 60/220-240/24 G2".
   - Nếu sản phẩm chỉ có tên mà không có mã (vd "CẢM BIẾN"), để ma = "" và ten = "CẢM BIẾN".
4. Nếu có 2 cột thông số song song nhiều dòng (cột trái là tên thông số cách nhau \n, cột phải là giá trị tương ứng cách nhau \n), hãy ghép cặp theo từng dòng để điền congSuat, nhietDo, gocChieu, kichThuoc, mauSac, baoHanh, nhomSanPham (hoặc ten nếu file không có cột tên riêng).
5. TUYỆT ĐỐI GIỮ NGUYÊN VĂN (VERBATIM) từ ô Excel: KHÔNG tự sửa lỗi chính tả, KHÔNG đổi dấu tiếng Việt, KHÔNG chuẩn hoá Unicode hay viết lại chữ hoa/thường.
6. Trường nào không có trong file thì để chuỗi rỗng "".

Chỉ trả về JSON hợp lệ theo đúng mẫu:
{"products":[{"row":13,"ma":"","ten":"","thuongHieu":"","dongSanPham":"","nhomSanPham":"","ncc":"","dvt":"","congSuat":"","nhietDo":"","gocChieu":"","kichThuoc":"","mauSac":"","baoHanh":""}]}`

type excelProduct struct {
	Sheet       string            `json:"sheet"`
	Row         int               `json:"row"`
	Sources     []string          `json:"-"`
	Ma          string            `json:"ma"`
	Ten         string            `json:"ten"`
	ThuongHieu  string            `json:"thuongHieu"`
	DongSanPham string            `json:"dongSanPham"`
	NhomSanPham string            `json:"nhomSanPham"`
	NCC         string            `json:"ncc"`
	DVT         string            `json:"dvt"`
	CongSuat    string            `json:"congSuat"`
	NhietDo     string            `json:"nhietDo"`
	GocChieu    string            `json:"gocChieu"`
	KichThuoc   string            `json:"kichThuoc"`
	MauSac      string            `json:"mauSac"`
	BaoHanh     string            `json:"baoHanh"`
	Extra       map[string]string `json:"-"`
}

func stripCodeFence(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	if nl := strings.IndexByte(s, '\n'); nl >= 0 {
		s = s[nl+1:]
	} else {
		return s
	}
	if end := strings.LastIndex(s, "```"); end >= 0 {
		s = s[:end]
	}
	return strings.TrimSpace(s)
}

func fmtSource(sheet string, row int) string {
	if row > 0 {
		return sheet + " · dòng " + strconv.Itoa(row)
	}
	return sheet
}

func trimField(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}

func parseExtractedJSON(raw, sheetName string) ([]excelProduct, error) {
	cleaned := stripCodeFence(raw)
	if cleaned == "" {
		return nil, nil
	}
	var wrap struct {
		Products []excelProduct `json:"products"`
	}
	if err := json.Unmarshal([]byte(cleaned), &wrap); err != nil {
		// Thử cắt từ dấu '{' đầu tới '}' cuối khi model kèm câu dẫn
		i, j := strings.IndexByte(cleaned, '{'), strings.LastIndexByte(cleaned, '}')
		if i < 0 || j <= i {
			return nil, err
		}
		if err2 := json.Unmarshal([]byte(cleaned[i:j+1]), &wrap); err2 != nil {
			return nil, err
		}
	}
	out := make([]excelProduct, 0, len(wrap.Products))
	for _, p := range wrap.Products {
		p.Sheet = sheetName
		p.Ma = trimField(p.Ma)
		p.Ten = trimField(p.Ten)
		p.ThuongHieu = trimField(p.ThuongHieu)
		p.DongSanPham = trimField(p.DongSanPham)
		p.NhomSanPham = trimField(p.NhomSanPham)
		p.NCC = trimField(p.NCC)
		p.DVT = trimField(p.DVT)
		p.CongSuat = trimField(p.CongSuat)
		p.NhietDo = trimField(p.NhietDo)
		p.GocChieu = trimField(p.GocChieu)
		p.KichThuoc = trimField(p.KichThuoc)
		p.MauSac = trimField(p.MauSac)
		p.BaoHanh = trimField(p.BaoHanh)
		if p.Ma == "" && p.Ten == "" {
			continue
		}
		p.Sources = []string{fmtSource(sheetName, p.Row)}
		out = append(out, p)
	}
	return out, nil
}

// ───────────── chuẩn hoá & khoảng cách chuỗi ─────────────

func normNFC(s string) string { return norm.NFC.String(s) }

func collapseSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func normCode(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(normNFC(s)) {
		if unicode.IsSpace(r) || r == '-' || r == '_' || r == '/' || r == '.' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func normLoose(s string) string {
	return collapseSpace(qscore.Normalize(normNFC(s)))
}

func compactSpec(s string) string {
	var b strings.Builder
	for _, r := range normLoose(s) {
		if !unicode.IsSpace(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func damerauLevenshtein(a, b []rune) int {
	la, lb := len(a), len(b)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}
	d := make([][]int, la+1)
	for i := range d {
		d[i] = make([]int, lb+1)
		d[i][0] = i
	}
	for j := 0; j <= lb; j++ {
		d[0][j] = j
	}
	for i := 1; i <= la; i++ {
		for j := 1; j <= lb; j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			v := d[i-1][j] + 1
			if ins := d[i][j-1] + 1; ins < v {
				v = ins
			}
			if sub := d[i-1][j-1] + cost; sub < v {
				v = sub
			}
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				if tr := d[i-2][j-2] + cost; tr < v {
					v = tr
				}
			}
			d[i][j] = v
		}
	}
	return d[la][lb]
}

func runeSimilarity(a, b string) float64 {
	ra, rb := []rune(a), []rune(b)
	maxLen := len(ra)
	if len(rb) > maxLen {
		maxLen = len(rb)
	}
	if maxLen == 0 {
		return 1
	}
	return 1 - float64(damerauLevenshtein(ra, rb))/float64(maxLen)
}

func tokenJaccard(a, b string) float64 {
	ta := strings.Fields(a)
	tb := strings.Fields(b)
	if len(ta) == 0 && len(tb) == 0 {
		return 1
	}
	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	sa := make(map[string]bool, len(ta))
	for _, w := range ta {
		sa[w] = true
	}
	inter := 0
	sb := make(map[string]bool, len(tb))
	for _, w := range tb {
		if sb[w] {
			continue
		}
		sb[w] = true
		if sa[w] {
			inter++
		}
	}
	union := len(sa) + len(sb) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

// ───────────── khử trùng lặp ─────────────

func dedupeExcelProducts(items []excelProduct) []excelProduct {
	idx := map[string]int{}
	out := make([]excelProduct, 0, len(items))
	for _, it := range items {
		k := strings.Join([]string{
			normCode(it.Ma), normLoose(it.Ten), normLoose(it.ThuongHieu),
			compactSpec(it.CongSuat), compactSpec(it.NhietDo), compactSpec(it.GocChieu),
			normDimensionSpec(it.KichThuoc), normLoose(it.MauSac),
		}, "|")
		if pos, ok := idx[k]; ok {
			for _, src := range it.Sources {
				if !containsStr(out[pos].Sources, src) {
					out[pos].Sources = append(out[pos].Sources, src)
				}
			}
			for ek, ev := range it.Extra {
				if ev == "" {
					continue
				}
				if out[pos].Extra == nil {
					out[pos].Extra = map[string]string{}
				}
				if out[pos].Extra[ek] == "" {
					out[pos].Extra[ek] = ev
				}
			}
			continue
		}
		idx[k] = len(out)
		cp := it
		cp.Sources = append([]string{}, it.Sources...)
		if len(it.Extra) > 0 {
			cp.Extra = make(map[string]string, len(it.Extra))
			for ek, ev := range it.Extra {
				cp.Extra[ek] = ev
			}
		}
		out = append(out, cp)
	}
	return out
}

func containsStr(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// ───────────── phân loại sai lệch ─────────────

// classifyFieldDiff: so sánh giá trị DB (dbVal) với giá trị chuẩn Excel (exVal).
// Trả diff=true kèm loại: "dinh_dang" | "chinh_ta" | "noi_dung".
func classifyFieldDiff(dbVal, exVal string) (bool, string) {
	ex := strings.TrimSpace(exVal)
	if ex == "" {
		return false, ""
	}
	db := strings.TrimSpace(dbVal)
	if db == ex {
		return false, ""
	}
	if strings.EqualFold(collapseSpace(normNFC(db)), collapseSpace(normNFC(ex))) {
		return true, "dinh_dang"
	}
	if db == "" {
		return true, "noi_dung"
	}
	ndb, nex := normLoose(db), normLoose(ex)
	if ndb == nex {
		return true, "chinh_ta"
	}
	dist := damerauLevenshtein([]rune(ndb), []rune(nex))
	maxLen := len([]rune(ndb))
	if l := len([]rune(nex)); l > maxLen {
		maxLen = l
	}
	if maxLen >= 4 && dist <= 2 {
		return true, "chinh_ta"
	}
	if maxLen > 0 && 1-float64(dist)/float64(maxLen) >= 0.72 {
		return true, "chinh_ta"
	}
	return true, "noi_dung"
}

func trimSpecPunct(s string) string {
	return strings.TrimRight(strings.TrimSpace(s), ".,;:!")
}

// normDimensionSpec: quy đồng dấu nhân (×, ✕, *) -> x, ký hiệu đường kính (φ, ϕ) -> ø,
// bỏ ngoặc/khoảng trắng/dấu câu cuối và bỏ chữ trục h/w/l ngay trước số đo (đầu chuỗi hoặc sau x).
func normDimensionSpec(s string) string {
	t := strings.ToLower(normNFC(trimSpecPunct(s)))
	if t == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range t {
		switch {
		case unicode.IsSpace(r) || r == '(' || r == ')':
			continue
		case r == '\u00d7' || r == '\u2715' || r == '*':
			b.WriteByte('x')
		case r == 'φ' || r == 'ϕ':
			b.WriteRune('ø')
		default:
			b.WriteRune(r)
		}
	}
	rs := []rune(b.String())
	var out strings.Builder
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		if (r == 'h' || r == 'w' || r == 'l') && i+1 < len(rs) && unicode.IsDigit(rs[i+1]) &&
			(i == 0 || rs[i-1] == 'x') {
			continue
		}
		out.WriteRune(r)
	}
	return out.String()
}

func sameDimensionSpec(a, b string) bool {
	na, nb := normDimensionSpec(a), normDimensionSpec(b)
	if na == "" || nb == "" {
		return false
	}
	if na == nb {
		return true
	}
	hasDigit := strings.ContainsAny(na, "0123456789")
	return hasDigit && (na+"mm" == nb || na == nb+"mm")
}

func classifyDimensionDiff(dbVal, exVal string) (bool, string) {
	ex := strings.TrimSpace(exVal)
	if ex == "" {
		return false, ""
	}
	db := strings.TrimSpace(dbVal)
	if db == ex || sameDimensionSpec(db, ex) {
		return false, ""
	}
	return classifySpecDiff(db, ex)
}

func warrantyMonths(s string) (float64, bool) {
	t := normLoose(trimSpecPunct(s))
	if t == "" {
		return 0, false
	}
	// Tách phần số ở đầu (cho phép dấu thập phân ',' hoặc '.')
	i := 0
	dotSeen := false
	for i < len(t) {
		ch := t[i]
		if ch >= '0' && ch <= '9' {
			i++
			continue
		}
		if (ch == '.' || ch == ',') && !dotSeen && i > 0 && i+1 < len(t) && t[i+1] >= '0' && t[i+1] <= '9' {
			dotSeen = true
			i++
			continue
		}
		break
	}
	if i == 0 {
		return 0, false
	}
	numStr := strings.ReplaceAll(t[:i], ",", ".")
	num, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		return 0, false
	}
	unit := strings.TrimSpace(t[i:])
	switch unit {
	case "", "NAM", "N", "YEAR", "YEARS", "YR", "YRS", "Y":
		return num * 12, true
	case "THANG", "TH", "MONTH", "MONTHS", "MO", "M":
		return num, true
	default:
		return 0, false
	}
}

func classifyWarrantyDiff(dbVal, exVal string) (bool, string) {
	ex := strings.TrimSpace(exVal)
	if ex == "" {
		return false, ""
	}
	db := strings.TrimSpace(dbVal)
	if db == ex {
		return false, ""
	}
	if mDB, okDB := warrantyMonths(db); okDB {
		if mEx, okEx := warrantyMonths(ex); okEx && math.Abs(mDB-mEx) < 1e-6 {
			return false, ""
		}
	}
	return classifySpecDiff(db, ex)
}

func classifyNumericSpecDiff(col, dbVal, exVal string) (bool, string) {
	if vDB, okDB := parseExcelNumberForCol(col, dbVal); okDB {
		if vEx, okEx := parseExcelNumberForCol(col, exVal); okEx && math.Abs(vDB-vEx) < 1e-6 {
			return false, ""
		}
	}
	if compactSpec(trimSpecPunct(dbVal)) == compactSpec(trimSpecPunct(exVal)) {
		return false, ""
	}
	return classifySpecDiff(dbVal, exVal)
}

func classifySpecDiff(dbVal, exVal string) (bool, string) {
	ex := strings.TrimSpace(exVal)
	if ex == "" {
		return false, ""
	}
	db := strings.TrimSpace(dbVal)
	if db == ex {
		return false, ""
	}
	if compactSpec(db) == compactSpec(ex) {
		return true, "dinh_dang"
	}
	return classifyFieldDiff(db, ex)
}

func hasEditableDiff(diffs []spellDiff) bool {
	for _, d := range diffs {
		if d.Editable {
			return true
		}
	}
	return false
}

// ───────────── đối chiếu 3 tầng ─────────────

type spellDiff struct {
	Key      string // khoá trong spFields (nếu sửa được qua sp.sua) hoặc tên cột DB
	Col      string // tên cột DB (raw)
	Lark     string // nhãn cột PATCH /products/:key
	Label    string
	Kind     string // chinh_ta | dinh_dang | noi_dung
	DBVal    string
	ExcelVal string
	Editable bool
}

type spellErrorItem struct {
	Excel   excelProduct
	DB      *omap.Map
	Key     string
	Ma      string
	Ten     string
	SpChung bool
	Diffs   []spellDiff
}

type spellFuzzyItem struct {
	Excel excelProduct
	DB    *omap.Map
	Key   string
	Ma    string
	Ten   string
	Score int
	Diffs []spellDiff
}

type spellMultiItem struct {
	Excel      excelProduct
	Candidates []*omap.Map
}

type spellcheckOutcome struct {
	Extracted    int
	MatchedClean int
	Errors       []spellErrorItem
	Reference    []spellErrorItem
	Fuzzy        []spellFuzzyItem
	MultiVariant []spellMultiItem
	Missing      []excelProduct
}

// dbView: đọc trường sản phẩm DB sau khi áp quyền spDeny, mục nhỏ và "_an".
type dbView struct {
	raw         *omap.Map
	key         string
	ma, ten     string
	thuongHieu  string
	dongSanPham string
	nhomSanPham string
	ncc, dvt    string
	congSuat    string
	nhietDo     string
	gocChieu    string
	kichThuoc   string
	mauSac      string
	baoHanh     string
	hideField   map[string]bool
}

func makeDBView(ctx context.Context, t *turn, p *omap.Map, dn spDeny) dbView {
	an := anSet(p)
	raw := jsval.AsMap(p.Val("raw"))
	ran := strSet(raw, "_an")
	tsOff := itemOff(ctx, t, "sanpham", "thongSo")
	dongOff := itemOff(ctx, t, "sanpham", "dong_sp")
	nhomOff := itemOff(ctx, t, "sanpham", "nhom_sp")

	readProp := func(prop, col string, deny bool) (string, bool) {
		if deny || an[prop] || ran[col] {
			return "", true
		}
		if raw != nil && raw.Has(col) {
			if s := strings.TrimSpace(jsval.S(raw.Val(col))); s != "" {
				return s, false
			}
		}
		if prop != "" {
			return strings.TrimSpace(jsval.S(p.Val(prop))), false
		}
		return "", false
	}

	hide := map[string]bool{}
	set := func(k string, val string, hidden bool) string {
		if hidden {
			hide[k] = true
			return ""
		}
		return val
	}

	ktVal, ktHide := readProp("kichThuocVS", "kich_thuoc", tsOff)
	if ktVal == "" && !ktHide {
		ktVal = strings.TrimSpace(jsval.S(p.Val("size")))
	}
	v := dbView{
		raw:       p,
		key:       spKeyOf(p),
		hideField: hide,
	}
	v.ma = set("ma", firstVal(readProp("ma", "ma_sp", dn["ma"])), dn["ma"] || an["ma"] || ran["ma_sp"])
	v.ten, hide["ten"] = readProp("ten", "ten_sp", false)
	v.thuongHieu, hide["thuongHieu"] = readProp("thuongHieu", "thuong_hieu", dn["thuongHieu"])
	v.dongSanPham, hide["dongSanPham"] = readProp("dongSanPham", "dong_sp", dongOff)
	v.nhomSanPham, hide["nhomSanPham"] = readProp("", "nhom_sp", nhomOff)
	v.ncc, hide["ncc"] = readProp("ncc", "nha_cung_cap", dn["ncc"])
	v.dvt, hide["dvt"] = readProp("dvt", "dvt", dn["dvt"])
	v.congSuat = set("congSuat", strings.TrimSpace(jsval.S(p.Val("congSuat"))), tsOff || an["congSuat"] || ran["cong_suat_w"])
	v.nhietDo = set("nhietDo", strings.TrimSpace(jsval.S(p.Val("nhietDo"))), tsOff || an["nhietDo"] || ran["nhiet_do_mau_k"])
	v.gocChieu = set("gocChieu", strings.TrimSpace(jsval.S(p.Val("gocChieu"))), tsOff || an["gocChieu"] || ran["goc_chieu_deg"])
	v.kichThuoc = set("kichThuoc", ktVal, ktHide)
	v.mauSac = set("mauSac", strings.TrimSpace(jsval.S(p.Val("mauSac"))), tsOff || an["mauSac"] || ran["mau_sac"])
	v.baoHanh = set("baoHanh", strings.TrimSpace(jsval.S(p.Val("baoHanh"))), tsOff || an["baoHanh"] || ran["bao_hanh_nam"])
	return v
}

func firstVal(s string, _ bool) string { return s }

func diffProduct(ctx context.Context, t *turn, ex excelProduct, dv dbView, dn spDeny) []spellDiff {
	var diffs []spellDiff
	addText := func(key, col, label, dbVal, exVal string, editable bool) {
		if dv.hideField[key] || strings.TrimSpace(exVal) == "" {
			return
		}
		if ok, kind := classifyFieldDiff(dbVal, exVal); ok {
			def, _ := productColByCol(col)
			diffs = append(diffs, spellDiff{Key: key, Col: col, Lark: def.Lark, Label: label, Kind: kind, DBVal: dbVal, ExcelVal: exVal, Editable: editable})
		}
	}
	addSpec := func(key, col, label, dbVal, exVal string) {
		if dv.hideField[key] || strings.TrimSpace(exVal) == "" {
			return
		}
		var ok bool
		var kind string
		switch col {
		case "kich_thuoc":
			ok, kind = classifyDimensionDiff(dbVal, exVal)
		case "bao_hanh_nam":
			ok, kind = classifyWarrantyDiff(dbVal, exVal)
		default:
			if compactSpec(trimSpecPunct(dbVal)) == compactSpec(trimSpecPunct(exVal)) {
				return
			}
			ok, kind = classifySpecDiff(dbVal, exVal)
		}
		if ok {
			def, _ := productColByCol(col)
			diffs = append(diffs, spellDiff{Key: key, Col: col, Lark: def.Lark, Label: label, Kind: kind, DBVal: dbVal, ExcelVal: exVal, Editable: false})
		}
	}
	addText("ten", "ten_sp", "Tên sản phẩm", dv.ten, ex.Ten, true)
	addText("thuongHieu", "thuong_hieu", "Thương hiệu", dv.thuongHieu, ex.ThuongHieu, true)
	addText("dongSanPham", "dong_sp", "Dòng sản phẩm", dv.dongSanPham, ex.DongSanPham, true)
	addText("nhomSanPham", "nhom_sp", "Nhóm sản phẩm", dv.nhomSanPham, ex.NhomSanPham, true)
	addText("ncc", "nha_cung_cap", "Nhà cung cấp", dv.ncc, ex.NCC, true)
	addText("dvt", "dvt", "Đơn vị tính", dv.dvt, ex.DVT, true)
	addText("ma", "ma_sp", "Mã sản phẩm", dv.ma, ex.Ma, false)
	addSpec("congSuat", "cong_suat_w", "Công suất", dv.congSuat, ex.CongSuat)
	addSpec("nhietDo", "nhiet_do_mau_k", "Nhiệt độ màu", dv.nhietDo, ex.NhietDo)
	addSpec("gocChieu", "goc_chieu_deg", "Góc chiếu", dv.gocChieu, ex.GocChieu)
	addSpec("kichThuoc", "kich_thuoc", "Kích thước", dv.kichThuoc, ex.KichThuoc)
	addSpec("mauSac", "mau_sac", "Màu sắc", dv.mauSac, ex.MauSac)
	addSpec("baoHanh", "bao_hanh_nam", "Bảo hành", dv.baoHanh, ex.BaoHanh)

	// Đối chiếu toàn bộ các cột mở rộng & thông số ngành trong ex.Extra
	if len(ex.Extra) > 0 {
		an := anSet(dv.raw)
		raw := jsval.AsMap(dv.raw.Val("raw"))
		ran := strSet(raw, "_an")
		tsOff := itemOff(ctx, t, "sanpham", "thongSo")
		extraKeys := make([]string, 0, len(ex.Extra))
		for col := range ex.Extra {
			extraKeys = append(extraKeys, col)
		}
		sort.Strings(extraKeys)
		for _, col := range extraKeys {
			exVal := strings.TrimSpace(ex.Extra[col])
			if exVal == "" {
				continue
			}
			def, ok := productColByCol(col)
			if !ok {
				continue
			}
			if (def.Spec && tsOff) ||
				(def.Item != "" && itemOff(ctx, t, "sanpham", def.Item)) ||
				(def.Prop != "" && (dn[def.Prop] || an[def.Prop])) ||
				ran[col] {
				continue
			}
			dbVal := ""
			if raw != nil && raw.Has(col) {
				dbVal = strings.TrimSpace(jsval.S(raw.Val(col)))
			}
			if dbVal == "" && def.Prop != "" {
				dbVal = strings.TrimSpace(jsval.S(dv.raw.Val(def.Prop)))
			}
			var diff bool
			var kind string
			if def.Spec {
				switch col {
				case "kich_thuoc":
					diff, kind = classifyDimensionDiff(dbVal, exVal)
				case "bao_hanh_nam":
					diff, kind = classifyWarrantyDiff(dbVal, exVal)
				default:
					if def.Numeric {
						diff, kind = classifyNumericSpecDiff(col, dbVal, exVal)
					} else {
						if !def.Editable && compactSpec(trimSpecPunct(dbVal)) == compactSpec(trimSpecPunct(exVal)) {
							continue
						}
						diff, kind = classifySpecDiff(dbVal, exVal)
					}
				}
			} else {
				diff, kind = classifyFieldDiff(dbVal, exVal)
			}
			if diff {
				diffs = append(diffs, spellDiff{
					Key: col, Col: def.Col, Lark: def.Lark, Label: def.Label,
					Kind: kind, DBVal: dbVal, ExcelVal: exVal, Editable: def.Editable,
				})
			}
		}
	}
	sort.SliceStable(diffs, func(i, j int) bool { return diffs[i].Editable && !diffs[j].Editable })
	return diffs
}

func variantScore(ex excelProduct, dv dbView) int {
	score := 0
	if ex.CongSuat != "" && !dv.hideField["congSuat"] && compactSpec(ex.CongSuat) == compactSpec(dv.congSuat) {
		score += 4
	}
	if ex.NhietDo != "" && !dv.hideField["nhietDo"] && compactSpec(ex.NhietDo) == compactSpec(dv.nhietDo) {
		score += 4
	}
	if ex.GocChieu != "" && !dv.hideField["gocChieu"] && compactSpec(ex.GocChieu) == compactSpec(dv.gocChieu) {
		score += 3
	}
	if ex.KichThuoc != "" && !dv.hideField["kichThuoc"] && sameDimensionSpec(ex.KichThuoc, dv.kichThuoc) {
		score += 3
	}
	if ex.MauSac != "" && !dv.hideField["mauSac"] && normLoose(ex.MauSac) == normLoose(dv.mauSac) {
		score += 2
	}
	if ex.ThuongHieu != "" && !dv.hideField["thuongHieu"] && normLoose(ex.ThuongHieu) == normLoose(dv.thuongHieu) {
		score += 2
	}
	if ex.Ten != "" && !dv.hideField["ten"] && normLoose(ex.Ten) == normLoose(dv.ten) {
		score += 2
	}
	return score
}

func fuzzyScore(ex excelProduct, dv dbView) float64 {
	best := 0.0
	codeDist := -1
	if ex.Ma != "" && dv.ma != "" && !dv.hideField["ma"] {
		ncE, ncD := normCode(ex.Ma), normCode(dv.ma)
		if len([]rune(ncE)) >= 3 && len([]rune(ncD)) >= 3 {
			codeDist = damerauLevenshtein([]rune(ncE), []rune(ncD))
			if codeDist == 0 {
				best = 0.98
			} else if codeDist == 1 {
				best = 0.92
			} else if codeDist == 2 && len([]rune(ncE)) >= 5 {
				best = 0.85
			}
		}
	}
	if ex.Ten != "" && dv.ten != "" && !dv.hideField["ten"] {
		ne, nd := normLoose(ex.Ten), normLoose(dv.ten)
		ts := 0.6*tokenJaccard(ne, nd) + 0.4*runeSimilarity(ne, nd)
		if ts > best {
			best = ts
		}
	}
	if best == 0 {
		return 0
	}
	if ex.ThuongHieu != "" && dv.thuongHieu != "" && !dv.hideField["thuongHieu"] {
		if normLoose(ex.ThuongHieu) == normLoose(dv.thuongHieu) {
			best += 0.08
		} else if codeDist != 0 && codeDist != 1 {
			best -= 0.10
		}
	}
	if best > 1 {
		best = 1
	}
	return best
}

func matchAndDiffProducts(ctx context.Context, t *turn, items []excelProduct, dbRows []any, dn spDeny) *spellcheckOutcome {
	out := &spellcheckOutcome{Extracted: len(items)}
	views := make([]dbView, 0, len(dbRows))
	byCode := map[string][]int{}
	byName := map[string][]int{}
	for _, r := range dbRows {
		p := jsval.AsMap(r)
		if p == nil {
			continue
		}
		dv := makeDBView(ctx, t, p, dn)
		if dv.key == "" {
			continue
		}
		idx := len(views)
		views = append(views, dv)
		if nc := normCode(dv.ma); nc != "" && !dv.hideField["ma"] {
			byCode[nc] = append(byCode[nc], idx)
		}
		if nn := normLoose(dv.ten); nn != "" && !dv.hideField["ten"] {
			byName[nn] = append(byName[nn], idx)
		}
	}

	for _, ex := range items {
		// Tầng 1: khớp chính xác theo mã SP (hoặc tên nếu Excel không có mã)
		var cands []int
		if nc := normCode(ex.Ma); nc != "" {
			cands = byCode[nc]
		} else if nn := normLoose(ex.Ten); nn != "" {
			for _, i := range byName[nn] {
				if ex.ThuongHieu != "" && !views[i].hideField["thuongHieu"] && views[i].thuongHieu != "" &&
					normLoose(ex.ThuongHieu) != normLoose(views[i].thuongHieu) {
					continue
				}
				cands = append(cands, i)
			}
		}

		if len(cands) > 1 {
			// Chọn biến thể khớp nhiều trục thông số nhất
			type scored struct{ idx, sc int }
			sl := make([]scored, len(cands))
			for k, ci := range cands {
				sl[k] = scored{ci, variantScore(ex, views[ci])}
			}
			sort.SliceStable(sl, func(i, j int) bool { return sl[i].sc > sl[j].sc })
			if sl[0].sc > sl[1].sc {
				cands = []int{sl[0].idx}
			} else {
				top := []*omap.Map{}
				for k := 0; k < len(sl) && k < 5; k++ {
					top = append(top, views[sl[k].idx].raw)
				}
				out.MultiVariant = append(out.MultiVariant, spellMultiItem{Excel: ex, Candidates: top})
				continue
			}
		}

		if len(cands) == 1 {
			dv := views[cands[0]]
			diffs := diffProduct(ctx, t, ex, dv, dn)
			if len(diffs) == 0 {
				out.MatchedClean++
			} else {
				item := spellErrorItem{
					Excel: ex, DB: dv.raw, Key: dv.key, Ma: dv.ma, Ten: dv.ten,
					SpChung: dv.raw.Val("spChung") == true, Diffs: diffs,
				}
				if hasEditableDiff(diffs) {
					out.Errors = append(out.Errors, item)
				} else {
					out.Reference = append(out.Reference, item)
				}
			}
			continue
		}

		// Tầng 2: khớp mờ (Fuzzy)
		bestIdx := -1
		bestSc := 0.0
		for i, dv := range views {
			sc := fuzzyScore(ex, dv)
			if sc > bestSc {
				bestSc = sc
				bestIdx = i
			}
		}
		if bestIdx >= 0 && bestSc >= 0.72 {
			dv := views[bestIdx]
			out.Fuzzy = append(out.Fuzzy, spellFuzzyItem{
				Excel: ex, DB: dv.raw, Key: dv.key, Ma: dv.ma, Ten: dv.ten,
				Score: int(math.Round(bestSc * 100)), Diffs: diffProduct(ctx, t, ex, dv, dn),
			})
			continue
		}

		// Tầng 3: chưa có trong DB
		out.Missing = append(out.Missing, ex)
	}
	return out
}
