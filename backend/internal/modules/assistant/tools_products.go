package assistant

// Công cụ productStats + bộ lọc sản phẩm dùng chung với searchProducts (luật chung ở đầu tools.go).
// Đếm ĐÚNG như tab Danh sách sản phẩm: trên đúng danh sách của GET /products (GetProductsFor: lọc công ty, ghép kho chung Dezon,
// cắt theo quyền; không bỏ dòng nào); đã duyệt = daDuyet == true, chưa duyệt = phần còn lại (ProductList.jsx: !p.daDuyet);
// hạng mục = mã cây TREE của p.muc, mã cha gồm cả mã con (spModel.js spScopeProducts_). Mục "duyet" bị bỏ xem: không có số
// đã / chưa duyệt, không lọc theo trạng thái duyệt (giao diện ẩn hai tab đó). Cột bị bỏ xem (mục nhỏ) không dùng để lọc / nhóm;
// trường bị ẩn theo người tạo / NCC (khoá "_an") gom vào nhóm "(ẩn theo quyền)", lọc theo trường đó thì không xét dòng (boQuaDoAn).
// Lọc thương hiệu / NCC: có sản phẩm trùng đúng tên (bỏ dấu, không phân biệt hoa thường) thì so bằng như bộ lọc của tab
// (spModel.js spNorm_), không có mới so chứa chuỗi. Danh mục đọc 1 lần mỗi câu hỏi (turn.sp).

import (
	"context"
	"sort"
	"strings"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// spTree: cây hạng mục (mã, tên) = TREE của frontend/src/pages/QS/lib/tree.js (bỏ 'X'); sửa bên kia phải sửa ở đây.
var spTree = [][2]string{
	{"1", "Tư vấn dự án"}, {"1.1", "Tư vấn quản lý dự án"},
	{"2", "Tư vấn thiết kế"}, {"2.1", "Tư vấn thiết kế kiến trúc"}, {"2.2", "Tư vấn thiết kế nội thất"},
	{"2.3", "Tư vấn thiết kế kết cấu"}, {"2.4", "Tư vấn thiết kế MEP"},
	{"3", "Xây dựng"}, {"3.1", "Phần thô"}, {"3.2", "Phần hoàn thiện cơ bản"},
	{"3.2.1", "Thạch cao"}, {"3.2.2", "Sơn nước"}, {"3.2.3", "Xây tô"}, {"3.2.4", "Ốp lát"},
	{"3.2.5", "Thiết bị vệ sinh"}, {"3.2.6", "Thiết bị điện"}, {"3.2.6.1", "Thiết bị đèn"},
	{"3.2.6.2", "Công tắc - ổ cắm"}, {"3.2.6.3", "CB - tủ điện"}, {"3.2.7", "Điện lạnh"}, {"3.2.8", "Cửa"},
	{"3.2.8.1", "Cửa ngoại thất"}, {"3.2.8.2", "Cửa nội thất"},
	{"4", "Hoàn thiện nội thất"}, {"4.1", "Nội thất liền tường"}, {"4.2", "Nội thất rời"},
	{"4.3", "Rèm cửa"}, {"4.4", "Đồ trang trí"}, {"5", "Bảo dưỡng"},
}

// spNganh: ngành của sản phẩm (khoá "nganh" của prodToObj, categories.MucNganh) + ngành giao diện "cb".
var spNganh = map[string]bool{"vs": true, "son": true, "son2": true, "den": true, "ct": true, "cb": true, "dl": true, "gach": true, "cua": true}

// Ngành giao diện "CB - tủ điện" (mã cb) = sản phẩm ngành ct có hạng mục CB / tủ điện, máy chủ xếp vào đề mục 3.2.6.3
// (categories.MucSP); ngành ct ở giao diện = ct trừ phần đó, đề mục 3.2.6.2.
const (
	nodeCT = "3.2.6.2"
	nodeCB = "3.2.6.3"
)

// nodeOfMuc = spNodeCodeOf_: tên đề mục (p.muc) -> mã cây; không có -> "".
func nodeOfMuc(muc string) string {
	for _, t := range spTree {
		if t[1] == muc {
			return t[0]
		}
	}
	return ""
}

func treeName(code string) string {
	for _, t := range spTree {
		if t[0] == code {
			return t[1]
		}
	}
	return ""
}

func inNode(c, node string) bool { return c == node || strings.HasPrefix(c, node+".") }

// isCodeLike: chỉ gồm chữ số và dấu chấm (dạng mã đề mục).
func isCodeLike(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && r != '.' {
			return false
		}
	}
	return true
}

// treeCode: "3.2.6.1", "3.2.6.1 Thiết bị đèn" hoặc tên đề mục ("thiet bi den") -> mã cây; codeLike = chữ đầu có dạng mã.
func treeCode(s string) (code string, codeLike bool) {
	fs := strings.Fields(s)
	if len(fs) == 0 {
		return "", false
	}
	first := strings.TrimSuffix(fs[0], ".")
	if isCodeLike(first) {
		if treeName(first) != "" {
			return first, true
		}
		return "", true
	}
	n := qscore.Normalize(s)
	for _, t := range spTree {
		if qscore.Normalize(t[1]) == n {
			return t[0], false
		}
	}
	return "", false
}

// ───────────── quyền mục nhỏ ─────────────

var moTaItems = []string{"thongSo", "dong_sp", "hang_muc", "ghi_chu", "tinh_nang"}

// spKeyItems: khoá của prodToObj -> mục của tab sanpham (như khoaChu của materials); khoá bị bỏ xem khi một mục bị bỏ xem.
var spKeyItems = map[string][]string{
	"ma": {"ma_sp"}, "hangMuc": {"hang_muc"}, "nhom": {"nhom_sp", "dong_sp"}, "thuongHieu": {"thuong_hieu"},
	"ncc": {"nha_cung_cap"}, "dvt": {"dvt"}, "moTa": moTaItems, "kichThuoc": moTaItems, "tinhNang": {"tinh_nang"},
	"baoHanh": {"thongSo"}, "daDuyet": {"duyet"}, "nganh": {"thongSo"},
}

// spDeny: khoá của prodToObj bị bỏ xem với người hỏi.
type spDeny map[string]bool

func (s *Service) spDenied(ctx context.Context, t *turn) spDeny {
	if t.dn != nil {
		return t.dn
	}
	items := map[string]bool{}
	out := spDeny{}
	for k, its := range spKeyItems {
		for _, it := range its {
			d, ok := items[it]
			if !ok {
				d = s.denied(ctx, t, "sanpham", it)
				items[it] = d
			}
			if d {
				out[k] = true
			}
		}
	}
	t.dn = out
	return out
}

// spRows: danh mục sản phẩm người hỏi xem được (GetProductsFor, nguồn của GET /products); đọc 1 lần mỗi câu hỏi.
func (s *Service) spRows(ctx context.Context, t *turn) ([]any, error) {
	if t.sp != nil {
		return t.sp, nil
	}
	rows, err := s.products.GetProductsFor(ctx, t.a)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []any{}
	}
	t.sp = rows
	return rows, nil
}

// ───────────── sản phẩm chờ duyệt theo tab ─────────────

// tabSanPham: các tab quản lý sản phẩm; chỉ ở đây trợ lý mới tìm ra sản phẩm chờ duyệt và "thêm sản phẩm" nghĩa là tạo sản phẩm mới (prompt.go).
var tabSanPham = map[string]bool{"sanpham": true, "import": true, "dsncc": true}

const ghiChuDuyet = "Tab đang mở chỉ tìm trong sản phẩm đã duyệt; muốn xem sản phẩm chờ duyệt thì mở tab Danh sách sản phẩm, Nhập dữ liệu hoặc Nhà cung cấp"

// chiDaDuyet: tab đang mở không nằm trong tabSanPham (tab "" = chưa biết: không giới hạn, như toolsFor).
func (t *turn) chiDaDuyet() bool { return t.tab != "" && !tabSanPham[t.tab] }

// timDuoc: khi chiDaDuyet, chỉ tìm / gợi ý sản phẩm đã duyệt (hoặc là công tác), như cột danh mục Bóc tách (spBocOk_).
func (t *turn) timDuoc(p *omap.Map) bool {
	return !t.chiDaDuyet() || p.Val("daDuyet") == true || p.Val("laCongTac") == true
}

// ───────────── bộ lọc ─────────────

const anNhom = "(ẩn theo quyền)"

type spFilter struct {
	ws          []string
	nodes       []string // mã cây, phải khớp hết
	nganh       string
	hm, th, ncc string // đã chuẩn hoá; hm so chứa, th / ncc so bằng khi thEq / nccEq (resolve)
	thEq, nccEq bool
	thAt, nccAt int    // vị trí mô tả của th / ncc trong moTa (resolve sửa lại)
	duyet       string // "" | "da" | "chua"
	boLoc       *omap.Map
	moTa        []string // mô tả phạm vi cho model
}

// argDuyet: tham số trạng thái duyệt -> "" (tất cả) | "da" | "chua"; ok = false khi giá trị lạ.
func argDuyet(s string) (string, bool) {
	n := strings.Join(strings.Fields(strings.ReplaceAll(qscore.Normalize(s), "_", " ")), " ")
	switch n {
	case "", "TAT CA", "TATCA", "ALL":
		return "", true
	case "DA DUYET", "DA", "DADUYET":
		return "da", true
	case "CHUA DUYET", "CHUA", "CHUADUYET":
		return "chua", true
	}
	return "", false
}

// readSpFilter: đọc tham số lọc sản phẩm; msg khác "" là lỗi cho model đọc.
func readSpFilter(args map[string]any, dn spDeny) (*spFilter, string) {
	f := &spFilter{boLoc: omap.New()}
	q := argStr(args, "q")
	f.ws = words(q)
	if hm := argStr(args, "hangMuc"); hm != "" {
		code, like := treeCode(hm)
		switch {
		case code != "":
			f.nodes = append(f.nodes, code)
			f.moTa = append(f.moTa, "hạng mục "+code+" "+treeName(code)+" (gồm hạng mục con)")
			f.boLoc.Set("hangMuc", code+" "+treeName(code))
		case like:
			return nil, "Không có hạng mục mã " + hm + " trong cây hạng mục (vd 3.2.5 Thiết bị vệ sinh, 3.2.6.1 Thiết bị đèn)"
		case dn["hangMuc"] && dn["nhom"]:
			return nil, "Bạn không có quyền xem cột Hạng mục của sản phẩm"
		default:
			f.hm = qscore.Normalize(hm)
			f.moTa = append(f.moTa, "hạng mục / nhóm sản phẩm chứa \""+hm+"\"")
			f.boLoc.Set("hangMuc", hm)
		}
	}
	if ng := argStr(args, "nganh"); ng != "" {
		lo := strings.ToLower(strings.TrimSpace(ng))
		if spNganh[lo] && dn["nganh"] {
			return nil, "Bạn không có quyền xem cột Ngành của sản phẩm; hỏi theo hạng mục (vd 3.2.6.1 Thiết bị đèn)"
		}
		theoDeMuc := ""
		switch lo {
		case "son", "son2": // hai mã ngành cùng một đề mục Sơn nước: lọc theo đề mục để không sót
			ng, theoDeMuc = "Sơn nước", "3.2.2"
		case "cb": // ngành giao diện, không có trong database: lọc theo đề mục CB - tủ điện
			theoDeMuc = nodeCB
		}
		if spNganh[lo] && theoDeMuc == "" {
			f.nganh = lo
			if lo == "ct" { // ct ở giao diện không gồm CB - tủ điện
				f.nodes = append(f.nodes, nodeCT)
			}
			f.moTa = append(f.moTa, "ngành "+lo)
		} else if code, _ := treeCode(ng); theoDeMuc != "" || code != "" {
			if theoDeMuc != "" {
				code = theoDeMuc
			}
			f.nodes = append(f.nodes, code)
			f.moTa = append(f.moTa, "hạng mục "+code+" "+treeName(code))
		} else {
			return nil, "Ngành chỉ nhận vs, son2, den, ct, cb (CB - tủ điện), dl, gach, cua (Cửa nội thất) hoặc tên hạng mục (vd Thiết bị đèn)"
		}
		f.boLoc.Set("nganh", ng)
	}
	if th := argStr(args, "thuongHieu"); th != "" {
		if dn["thuongHieu"] {
			return nil, "Bạn không có quyền xem cột Thương hiệu của sản phẩm"
		}
		f.th = qscore.Normalize(th)
		f.thAt = len(f.moTa)
		f.moTa = append(f.moTa, th)
		f.boLoc.Set("thuongHieu", th)
	}
	if ncc := argStr(args, "ncc"); ncc != "" {
		if dn["ncc"] {
			return nil, "Bạn không có quyền xem cột Nhà cung cấp của sản phẩm"
		}
		f.ncc = qscore.Normalize(ncc)
		f.nccAt = len(f.moTa)
		f.moTa = append(f.moTa, ncc)
		f.boLoc.Set("ncc", ncc)
	}
	if len(f.ws) > 0 {
		f.moTa = append(f.moTa, "từ khoá \""+q+"\"")
		f.boLoc.Set("q", q)
	}
	d, ok := argDuyet(argStr(args, "trangThaiDuyet"))
	if !ok {
		return nil, "Trạng thái duyệt chỉ nhận da_duyet, chua_duyet hoặc tat_ca"
	}
	if d != "" {
		if dn["daDuyet"] {
			return nil, "Bạn không có quyền xem trạng thái duyệt sản phẩm"
		}
		f.duyet = d
		if d == "da" {
			f.moTa = append(f.moTa, "chỉ sản phẩm đã duyệt")
			f.boLoc.Set("trangThaiDuyet", "da_duyet")
		} else {
			f.moTa = append(f.moTa, "chỉ sản phẩm chưa duyệt")
			f.boLoc.Set("trangThaiDuyet", "chua_duyet")
		}
	}
	return f, ""
}

// resolve: thương hiệu / NCC có sản phẩm trùng đúng tên (xem được) thì so bằng như tab, không thì so chứa; ghi lại mô tả.
func (f *spFilter) resolve(rows []any, dn spDeny) {
	if f.th == "" && f.ncc == "" {
		return
	}
	for _, r := range rows {
		p := jsval.AsMap(r)
		if p == nil {
			continue
		}
		an := anSet(p)
		if f.th != "" && !f.thEq && !an["thuongHieu"] && qscore.Normalize(jsval.S(p.Val("thuongHieu"))) == f.th {
			f.thEq = true
		}
		if f.ncc != "" && !f.nccEq && !an["ncc"] && qscore.Normalize(jsval.S(p.Val("ncc"))) == f.ncc {
			f.nccEq = true
		}
	}
	desc := func(label, raw string, eq bool) string {
		if eq {
			return label + " \"" + raw + "\""
		}
		return label + " chứa \"" + raw + "\""
	}
	if f.th != "" {
		f.moTa[f.thAt] = desc("thương hiệu", f.moTa[f.thAt], f.thEq)
	}
	if f.ncc != "" {
		f.moTa[f.nccAt] = desc("nhà cung cấp", f.moTa[f.nccAt], f.nccEq)
	}
}

func (f *spFilter) empty() bool {
	return len(f.ws) == 0 && len(f.nodes) == 0 && f.nganh == "" && f.hm == "" && f.th == "" && f.ncc == "" && f.duyet == ""
}

// partsOf: chữ đã chuẩn hoá của các khoá xem được (không bị bỏ xem, không bị ẩn theo người tạo); ok = có ít nhất 1 khoá.
func partsOf(p *omap.Map, an map[string]bool, dn spDeny, keys ...string) (string, bool) {
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		if an[k] || dn[k] {
			continue
		}
		parts = append(parts, jsval.S(p.Val(k)))
	}
	return qscore.Normalize(strings.Join(parts, " ")), len(parts) > 0
}

// match: p khớp bộ lọc. skip = không xét được vì trường cần lọc bị ẩn theo người tạo / NCC (không đoán).
func (f *spFilter) match(p *omap.Map, dn spDeny) (ok, skip bool) {
	if len(f.nodes) > 0 {
		c := nodeOfMuc(jsval.S(p.Val("muc")))
		for _, n := range f.nodes {
			if !inNode(c, n) {
				return false, false
			}
		}
	}
	if f.nganh != "" && strings.ToLower(strings.TrimSpace(jsval.S(p.Val("nganh")))) != f.nganh {
		return false, false
	}
	if f.duyet != "" && (p.Val("daDuyet") == true) != (f.duyet == "da") {
		return false, false
	}
	an := anSet(p)
	if len(f.ws) > 0 {
		hay, _ := partsOf(p, an, dn, "ma", "ten", "thuongHieu", "hangMuc", "nhom", "ncc", "moTa")
		if !matchAll(f.ws, hay) {
			return false, false
		}
	}
	for _, c := range []struct {
		want string
		eq   bool
		keys []string
	}{{f.hm, false, []string{"hangMuc", "nhom"}}, {f.th, f.thEq, []string{"thuongHieu"}}, {f.ncc, f.nccEq, []string{"ncc"}}} {
		if c.want == "" {
			continue
		}
		hay, ok := partsOf(p, an, dn, c.keys...)
		if !ok {
			return false, true
		}
		if c.eq && hay != c.want || !c.eq && !strings.Contains(hay, c.want) {
			return false, false
		}
	}
	return true, false
}

// ───────────── productStats ─────────────

const maxMau = 40 // số màu tối đa liệt kê (soMauSac vẫn là tổng thật)

// mauOf: các màu trong một ô Màu sắc ("Trắng, Xám"); khoá bỏ chữ "Màu" đầu để "Màu trắng" và "Trắng" là một.
func mauOf(v string) map[string]string {
	out := map[string]string{}
	for _, m := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ';' || r == '\n' }) {
		m = strings.Join(strings.Fields(m), " ")
		if k := strings.TrimPrefix(qscore.Normalize(m), "MAU "); k != "" {
			out[k] = clean(m, maxStr)
		}
	}
	return out
}

type spCnt struct {
	key, name string
	n, da     int
	nganh     map[string]bool
}

func addCnt(m map[string]*spCnt, key, name string, da bool) *spCnt {
	c := m[key]
	if c == nil {
		c = &spCnt{key: key, name: name}
		m[key] = c
	}
	c.n++
	if da {
		c.da++
	}
	return c
}

func sortCnt(m map[string]*spCnt) []*spCnt {
	out := make([]*spCnt, 0, len(m))
	for _, c := range m {
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].n != out[j].n {
			return out[i].n > out[j].n
		}
		return out[i].key < out[j].key
	})
	return out
}

// groupKey: nhóm theo chữ của khoá k (bỏ dấu, không phân biệt hoa thường); bị ẩn theo người tạo -> "(ẩn theo quyền)".
func groupKey(p *omap.Map, an map[string]bool, k string) (key, name string, real bool) {
	if an[k] {
		return "\x00an", anNhom, false
	}
	v := strings.TrimSpace(jsval.S(p.Val(k)))
	if v == "" {
		return "\x00trong", "(chưa nhập)", false
	}
	return qscore.Normalize(v), clean(v, maxStr), true
}

func (s *Service) toolProductStats(ctx context.Context, t *turn, args map[string]any) (any, error) {
	ok, err := canTab(ctx, t, "sanpham")
	if err != nil {
		return nil, err
	}
	if !ok || s.products == nil {
		return errRes(noSpTab), nil
	}
	dn := s.spDenied(ctx, t)
	f, msg := readSpFilter(args, dn)
	if msg != "" {
		return errRes(msg), nil
	}
	top := argInt(args, "top", 10, 1, 30)
	rows, err := s.spRows(ctx, t)
	if err != nil {
		return nil, err
	}
	f.resolve(rows, dn)
	showDuyet := !dn["daDuyet"]
	tong, da, chung, boQua := 0, 0, 0, 0
	byNode, byTH, byNcc := map[string]*spCnt{}, map[string]*spCnt{}, map[string]*spCnt{}
	thReal, nccReal := map[string]bool{}, map[string]bool{}
	tsOff := itemOff(ctx, t, "sanpham", "thongSo") // Màu sắc thuộc mục Thông số
	byMau, chuaMau, anMau := map[string]*spCnt{}, 0, 0
	for _, r := range rows {
		p := jsval.AsMap(r)
		if p == nil {
			continue
		}
		ok, skip := f.match(p, dn)
		if skip {
			boQua++
		}
		if !ok {
			continue
		}
		dd := p.Val("daDuyet") == true
		tong++
		if dd {
			da++
		}
		if p.Val("spChung") == true {
			chung++
		}
		muc := jsval.S(p.Val("muc"))
		code := nodeOfMuc(muc)
		c := addCnt(byNode, code+"\x00"+muc, muc, dd)
		if ng := strings.ToLower(strings.TrimSpace(jsval.S(p.Val("nganh")))); ng != "" && !dn["nganh"] {
			if ng == "ct" && code == nodeCB {
				ng = "cb"
			}
			if c.nganh == nil {
				c.nganh = map[string]bool{}
			}
			c.nganh[ng] = true
		}
		an := anSet(p)
		if !dn["thuongHieu"] {
			k, n, real := groupKey(p, an, "thuongHieu")
			addCnt(byTH, k, n, dd)
			if real {
				thReal[k] = true
			}
		}
		if !dn["ncc"] {
			k, n, real := groupKey(p, an, "ncc")
			addCnt(byNcc, k, n, dd)
			if real {
				nccReal[k] = true
			}
		}
		switch ms := mauOf(jsval.S(p.Val("mauSac"))); {
		case tsOff:
		case an["mauSac"]:
			anMau++
		case len(ms) == 0:
			chuaMau++
		default:
			for k, n := range ms {
				addCnt(byMau, k, n, dd)
			}
		}
	}
	phamVi := "Toàn bộ danh mục sản phẩm người hỏi xem được (mọi hạng mục)"
	if !f.empty() {
		phamVi = "Sản phẩm người hỏi xem được, lọc theo " + strings.Join(f.moTa, ", ")
	}
	cnts := func(c *spCnt, o *omap.Map) *omap.Map {
		o.Set("tong", float64(c.n))
		if showDuyet {
			o.Set("daDuyet", float64(c.da)).Set("chuaDuyet", float64(c.n-c.da))
		}
		return o
	}
	out := omap.Of("phamVi", phamVi, "boLoc", f.boLoc, "tong", float64(tong))
	if showDuyet {
		out.Set("daDuyet", float64(da)).Set("chuaDuyet", float64(tong-da))
	}
	if chung > 0 {
		out.Set("khoChungDezon", float64(chung))
	}
	nodes := sortCnt(byNode)
	sort.SliceStable(nodes, func(i, j int) bool { return nodes[i].key < nodes[j].key })
	hmList := make([]any, 0, len(nodes))
	for _, c := range nodes {
		code := strings.SplitN(c.key, "\x00", 2)[0]
		ngs := make([]string, 0, len(c.nganh))
		for ng := range c.nganh {
			ngs = append(ngs, ng)
		}
		sort.Strings(ngs)
		o := omap.Of("ma", code, "ten", c.name)
		if !dn["nganh"] {
			o.Set("nganh", strings.Join(ngs, ","))
		}
		hmList = append(hmList, cnts(c, o))
	}
	out.Set("theoHangMuc", hmList)
	anQ := []any{}
	group := func(key, label string, m map[string]*spCnt, real map[string]bool, denied bool) {
		if denied {
			anQ = append(anQ, label)
			return
		}
		list := []any{}
		for _, c := range sortCnt(m) {
			if len(list) >= top {
				break
			}
			list = append(list, cnts(c, omap.Of(label, c.name)))
		}
		out.Set(key, list).Set("so"+strings.ToUpper(label[:1])+label[1:], float64(len(real)))
	}
	group("theoThuongHieu", "thuongHieu", byTH, thReal, dn["thuongHieu"])
	group("theoNcc", "ncc", byNcc, nccReal, dn["ncc"])
	if tsOff {
		anQ = append(anQ, "mauSac")
	} else if len(byMau) > 0 {
		list := []any{}
		for _, c := range sortCnt(byMau) {
			if len(list) >= maxMau {
				break
			}
			list = append(list, cnts(c, omap.Of("mauSac", c.name)))
		}
		out.Set("soMauSac", float64(len(byMau))).Set("theoMauSac", list).Set("chuaGhiMau", float64(chuaMau))
		if anMau > 0 {
			out.Set("anMau", float64(anMau))
		}
	}
	if !showDuyet {
		anQ = append(anQ, "trangThaiDuyet")
	}
	if boQua > 0 {
		out.Set("boQuaDoAn", float64(boQua))
	}
	out.Set("anTheoQuyen", anQ).Set("truncated", false)
	return fit(out, "theoNcc", "theoThuongHieu", "theoMauSac"), nil
}
