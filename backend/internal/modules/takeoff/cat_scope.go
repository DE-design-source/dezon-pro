package takeoff

// Quyền theo hạng mục (mã cây TREE = cột nhom của dòng, con theo cha; module access, cats.go) trên dòng bóc tách, chỉ bản Go:
//   - đọc: dòng bị ẩn ở MỌI tab có dòng mà a xem được thì bỏ; trường mà mọi tab còn thấy dòng (và có cột dùng trường đó) đều bỏ
//     quyền xem thì đặt 0 / "" (giữ khoá). Như SecureHidden: còn 1 chỗ thấy là trả số thật, giao diện tự lọc / che theo từng tab.
//   - ghi: dòng (hạng mục đang lưu; hạng mục đích khi thêm / chuyển) bị ẩn ở mọi tab a có thao tác đó -> 403; trường bị đặt rỗng
//     lúc đọc giữ theo bản đang lưu; trường bị bỏ quyền sửa ở hạng mục trong mọi tab sửa được -> 403 (gửi lại giá trị cũ thì được);
//     % lợi nhuận cũng 403 khi mọi tab sửa được nó đều bỏ xem giá bán lẻ ở hạng mục (catLnLocked).
// Không có hạng mục nào bị giới hạn (contracts.CatRulesOf = nil): y như cũ, không đọc thêm database.

import (
	"context"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// lineTabs: các tab QS có bảng dòng bóc tách (cùng accLines). duan / muahang không đặt theo hạng mục: xem được tab là thấy dòng.
var lineTabs = []string{"boc", "chiphi", "export", "duan", "muahang"}

// catTabCols: cột (mục nhóm "Cột của bảng" trong access/catalog.json) của từng tab có dòng. Tab không có ở đây (muahang) coi như
// thấy mọi trường.
var catTabCols = func() map[string]map[string]bool {
	set := func(keys ...string) map[string]bool {
		m := map[string]bool{}
		for _, k := range keys {
			m[k] = true
		}
		return m
	}
	full := []string{"khuVuc", "maBanVe", "nganh", "maSP", "thuongHieu", "ncc", "moTa", "kichThuoc", "hinhAnh", "taiLieu", "dvt", "soLuong",
		"giaNCC", "chietKhau", "giaDaiLy", "lnPct", "donGia", "ckKhach", "donGiaCK", "markup", "margin", "lnVnd", "thanhTien", "trangThai", "ghiChu"}
	return map[string]map[string]bool{
		"boc":    set(full...),
		"export": set(full...),
		"chiphi": set("dvt", "soLuong", "giaNCC", "chietKhau", "giaDaiLy", "lnPct", "donGia", "ckKhach", "donGiaCK", "markup", "margin", "lnVnd", "thanhTien"),
		"duan": set("khuVuc", "maBanVe", "nganh", "maSP", "thuongHieu", "ncc", "moTa", "kichThuoc", "hinhAnh", "dvt", "soLuong", "giaNCC",
			"chietKhau", "giaDaiLy", "lnPct", "donGia", "thanhTien"),
	}
}()

// catField: khoá của dòng (lineToObj) <-> các cột giao diện tính ra từ khoá đó (lib/calc.js: giaDaiLy_, donGiaCK_, ttBan_...).
// Trường chỉ bị đặt rỗng khi MỌI cột dùng nó đều bị bỏ xem (còn 1 cột thấy được thì giữ số để giao diện tính đúng).
type catField struct {
	key  string
	num  bool
	cols []string
}

var catFields = []catField{
	{"khuVuc", false, []string{"khuVuc"}},
	{"maBanVe", false, []string{"maBanVe"}},
	{"maSP", false, []string{"maSP"}},
	{"thuongHieu", false, []string{"thuongHieu"}},
	{"ncc", false, []string{"ncc"}},
	{"moTa", false, []string{"moTa"}},
	{"kichThuoc", false, []string{"kichThuoc"}},
	{"hinhAnh", false, []string{"hinhAnh"}},
	{"dvt", false, []string{"dvt"}},
	{"soLuong", true, []string{"soLuong", "thanhTien", "lnVnd"}},
	{"donGiaVon", true, []string{"giaNCC", "giaDaiLy", "markup", "margin", "lnVnd"}},
	{"chietKhau", true, []string{"chietKhau", "giaDaiLy", "markup", "margin", "lnVnd"}},
	{"lnPct", true, []string{"lnPct"}},
	{"donGiaBan", true, []string{"donGia", "donGiaCK", "thanhTien", "markup", "margin", "lnVnd"}},
	{"ckKhach", true, []string{"ckKhach", "donGiaCK", "thanhTien", "markup", "margin", "lnVnd"}},
	{"donGia", true, []string{"donGiaCK", "thanhTien", "markup", "margin", "lnVnd"}},
	{"thanhTienVon", true, []string{"giaDaiLy", "lnVnd"}},
	{"thanhTienBan", true, []string{"thanhTien"}},
	{"trangThai", false, []string{"trangThai"}},
	{"ghiChu", false, []string{"ghiChu"}},
}

// catIdx: khoá -> vị trí trong catFields.
var catIdx = func() map[string]int {
	m := map[string]int{}
	for i, fd := range catFields {
		m[fd.key] = i
	}
	return m
}()

// catRules: luật hạng mục của a ở QS; nil = không giới hạn. Lỗi đọc quyền trả nguyên (không trả số 0).
func (s *Service) catRules(ctx context.Context, a *actor.Actor) (contracts.CatRules, error) {
	if s.access == nil || a == nil {
		return nil, nil
	}
	return contracts.CatRulesOf(s.access, ctx, a, "qs")
}

// catView: luật hạng mục áp trên một nhóm tab, nhớ kết quả theo mã (nhiều dòng chung hạng mục).
type catView struct {
	r    contracts.CatRules
	tabs []string
	memo map[string]*catCode
}

type catCode struct {
	seen  bool
	blank []bool // theo catFields
	any   bool
}

// newCatView: nil khi r nil.
func newCatView(r contracts.CatRules, tabs []string) *catView {
	if r == nil {
		return nil
	}
	return &catView{r: r, tabs: tabs, memo: map[string]*catCode{}}
}

func (v *catView) of(code string) *catCode {
	if c, ok := v.memo[code]; ok {
		return c
	}
	c := &catCode{blank: make([]bool, len(catFields))}
	var vis []string
	for _, t := range v.tabs {
		if !v.r.Hidden(t, code) {
			vis = append(vis, t)
		}
	}
	c.seen = len(vis) > 0
	for i, fd := range catFields {
		c.blank[i] = v.fieldBlank(fd, code, vis)
		c.any = c.any || c.blank[i]
	}
	// giá bán + % lợi nhuận suy ra giá bán lẻ: không thấy giá bán lẻ thì bỏ cả % lợi nhuận (như nhóm giaNCC của SecureHidden)
	if c.blank[catIdx["donGiaVon"]] {
		c.blank[catIdx["lnPct"]] = true
	}
	v.memo[code] = c
	return c
}

// fieldBlank: có tab (thấy dòng) có cột dùng trường fd, và mọi cột đó ở mọi tab như vậy đều bị bỏ xem. Dòng không tab nào thấy:
// mọi trường đều rỗng.
func (v *catView) fieldBlank(fd catField, code string, vis []string) bool {
	if len(vis) == 0 {
		return true
	}
	voted := false
	for _, t := range vis {
		cols, ok := catTabCols[t]
		if !ok {
			return false
		}
		for _, it := range fd.cols {
			if !cols[it] {
				continue
			}
			voted = true
			if !v.r.Denied(t, code, it, "view") {
				return false
			}
		}
	}
	return voted
}

// line: bản sao dòng đã đặt rỗng các trường bị bỏ xem ở hạng mục của dòng; không phải bỏ gì -> chính l.
func (v *catView) line(l *omap.Map) *omap.Map {
	if v == nil || l == nil {
		return l
	}
	c := v.of(jsval.S(l.Val("nhom")))
	if !c.any {
		return l
	}
	out := l.Clone()
	for i, fd := range catFields {
		if !c.blank[i] || !out.Has(fd.key) {
			continue
		}
		if fd.num {
			out.Set(fd.key, 0.0)
		} else {
			out.Set(fd.key, "")
		}
	}
	return out
}

// blanks: dòng l có trường bị đặt rỗng với người này (v nil -> false).
func (v *catView) blanks(l *omap.Map) bool {
	return v != nil && l != nil && v.of(jsval.S(l.Val("nhom"))).any
}

// lines: bỏ dòng không tab nào thấy, đặt rỗng trường bị bỏ xem. Phần tử không phải object giữ nguyên.
func (v *catView) lines(in []any) []any {
	out := make([]any, 0, len(in))
	for _, x := range in {
		m, ok := x.(*omap.Map)
		if !ok || m == nil {
			out = append(out, x)
			continue
		}
		if !v.of(jsval.S(m.Val("nhom"))).seen {
			continue
		}
		out = append(out, v.line(m))
	}
	return out
}

// CatLines: dòng mà người có luật r được thấy ở các tab tabs (bỏ dòng bị ẩn ở mọi tab, đặt rỗng trường bị bỏ xem). r nil -> lines.
// Module khác (projects: lịch sử báo giá) gọi qua interface tuỳ chọn của LineReader.
func (s *Service) CatLines(r contracts.CatRules, tabs []string, lines []any) []any {
	if r == nil {
		return lines
	}
	return newCatView(r, tabs).lines(lines)
}

// rowAllowed: dòng hạng mục code có ít nhất 1 tab có dòng mà a có action và thấy dòng.
func rowAllowed(r contracts.CatRules, code, action string) bool {
	for _, t := range lineTabs {
		if r.Can(t, action) && !r.Hidden(t, code) {
			return true
		}
	}
	return false
}

var catActionVN = map[string]string{"create": "Thêm", "edit": "Sửa", "delete": "Xoá"}

func catErr(action, code string) error {
	return apperr.Forbidden("Bạn chưa được cấp quyền " + catActionVN[action] + " hạng mục " + code + " ở QS")
}

// catCheckRow: 403 khi dòng hạng mục code không có tab nào cho action.
func catCheckRow(r contracts.CatRules, code, action string) error {
	if r != nil && !rowAllowed(r, code, action) {
		return catErr(action, code)
	}
	return nil
}

// catLocked: trường (mục nhỏ items) bị bỏ quyền sửa ở hạng mục code: có tab cho sửa, và ở mọi tab đó mục đều bị bỏ.
func catLocked(r contracts.CatRules, code string, items []itemRef) bool {
	has := false
	for _, it := range items {
		if !r.Can(it.tab, "edit") {
			continue
		}
		has = true
		if !r.Denied(it.tab, code, it.item, "edit") {
			return false
		}
	}
	return has
}

// catLnLocked: % lợi nhuận bị khoá sửa ở hạng mục code: có tab cho sửa % lợi nhuận, và ở mọi tab đó giá bán lẻ bị bỏ xem
// (giá bán = giá bán lẻ x (1 + % lợi nhuận) nên sửa % lợi nhuận làm lộ giá bán lẻ).
func catLnLocked(r contracts.CatRules, code string) bool {
	has := false
	for _, it := range itemAt("lnPct", "boc", "chiphi", "export", "duan") {
		if !r.Can(it.tab, "edit") || r.Denied(it.tab, code, it.item, "edit") {
			continue
		}
		has = true
		if !r.Denied(it.tab, code, "giaNCC", "view") {
			return false
		}
	}
	return has
}

// catScopeUpdate: fields của updateLine sau khi áp quyền hạng mục (đọc dòng đang lưu). Dòng đã mất -> f (hàm lõi trả null).
// src khác nil (người có luật theo chủ): chọn sản phẩm thì giá lấy theo định danh dòng sau khi sửa (như scopeUpdate). Trả kèm
// sản phẩm + nhóm số vừa điền vào trường bị đặt rỗng.
func (s *Service) catScopeUpdate(ctx context.Context, r contracts.CatRules, lineID any, f, src *omap.Map) (*omap.Map, priceFill, error) {
	var pf priceFill
	rows, err := s.repo.FindLine(ctx, lineID)
	if err != nil {
		return nil, pf, err
	}
	if len(rows) == 0 || rows[0] == nil {
		return f, pf, nil
	}
	cur := lineToObj(rows[0])
	code := jsval.S(cur.Val("nhom"))
	if err := catCheckRow(r, code, "edit"); err != nil {
		return nil, pf, err
	}
	if f == nil {
		return f, pf, nil
	}
	if to, ok := f.Get("nhom"); ok && jsval.S(to) != code {
		if err := catCheckRow(r, jsval.S(to), "edit"); err != nil {
			return nil, pf, err
		}
	}
	// chọn sản phẩm khác cho dòng (pickProduct): giá đi kèm sản phẩm không tính là tự sửa; giá bị đặt rỗng lấy theo sản phẩm
	// (recordId gửi kèm = đúng biến thể đã chọn)
	var sp *omap.Map
	if f.Has("maSP") && (f.Has("donGiaVon") || f.Has("chietKhau") || f.Has("donGiaBan")) {
		rid, ma, like := f.Val("recordId"), f.Val("maSP"), f
		if src != nil {
			rid, ma, like = jsval.AsMap(src.Val("extra")).Val("spId"), src.Val("maSP"), src
		}
		var err error
		if sp, err = s.findProduct(ctx, rid, ma, like); err != nil {
			return nil, pf, err
		}
	}
	out := f.Clone()
	c := newCatView(r, lineTabs).of(code)
	for i, fd := range catFields {
		if !c.blank[i] || !out.Has(fd.key) {
			continue
		}
		if v, ok := catPickVal(sp, fd.key, out); ok {
			out.Set(fd.key, v)
			pf = priceFill{sp, pf.h.or(keyHide(fd.key))}
			continue
		}
		out.Delete(fd.key) // client chỉ thấy 0 / "": giữ bản đang lưu
	}
	for _, fd := range lineFields {
		v, ok := out.Get(fd.key)
		if !ok || sameVal(v, cur.Val(fd.key), fd.num) || !(catLocked(r, code, fd.items) || fd.key == "lnPct" && catLnLocked(r, code)) {
			continue
		}
		if fd.key != "maSP" && sp != nil && sameVal(v, productVal(sp, fd.key), fd.num) {
			continue // giá trị đi kèm sản phẩm vừa chọn
		}
		return nil, pf, deniedErr(fd.label)
	}
	return out, pf, nil
}

// catPickVal: giá trị của khoá giá k bị đặt rỗng khi chọn sản phẩm sp (như fillFromProduct). Không chọn sản phẩm / sản phẩm chưa có
// giá / khoá không đi theo sản phẩm -> false (giữ bản đang lưu).
func catPickVal(sp *omap.Map, k string, f *omap.Map) (any, bool) {
	if sp == nil {
		return nil, false
	}
	von, ck, ban := linePrice(sp)
	if von == 0 {
		return nil, false
	}
	switch k {
	case "donGiaVon":
		return von, true
	case "chietKhau":
		return ck, true
	case "donGiaBan":
		// giá bán chỉ thay khi người gửi không biết: 0, hoặc bằng giá đại lý (như fillFromProduct)
		if cur := qscore.N(f.Val("donGiaBan")); cur == 0 || cur == qscore.N(sp.Val("donGiaVon")) {
			return ban, true
		}
	}
	return nil, false
}

// catAddKey: khoá của dòng (catFields) -> khoá payload của AddLine; "" = AddLine tự tính (đơn giá NET, thành tiền).
var catAddKey = map[string]string{"maSP": "ma", "donGia": "", "thanhTienVon": "", "thanhTienBan": "", "soLuong": ""}

// fillAddCat: nhân bản / hoàn tác xoá (payload là 1 dòng, như fillAdd) của người có trường bị đặt rỗng theo hạng mục: các trường đó
// lấy theo dòng nguồn (dòng vừa xoá hoặc đang có của dự án), không ghi 0 / "" đè số thật. Không phải bản sao dòng / không tìm
// thấy nguồn / hạng mục không bị đặt rỗng gì -> p, soLuong nguyên vẹn. Người có luật theo chủ (ow khác nil): dòng mới mang đúng
// nguồn (extra.spId / ctId) của dòng nguồn, và số vừa chép từ nguồn bị ẩn theo chủ thì dòng sẽ lưu phải còn bị ẩn, không -> 403.
func (s *Service) fillAddCat(ctx context.Context, a *actor.Actor, r contracts.CatRules, ow *ownerView, maDA any, p *omap.Map, soLuong any) (*omap.Map, any, error) {
	if jsval.Truthy(p.Val("recordId")) || !(p.Has("maDA") || p.Has("thanhTienBan")) {
		return p, soLuong, nil
	}
	c := newCatView(r, lineTabs).of(jsval.S(p.Val("nhom")))
	if !c.any {
		return p, soLuong, nil
	}
	lines, err := s.GetLines(ctx, maDA)
	if err != nil {
		return nil, nil, err
	}
	src := bestLine(append(s.deleted.list(delKey(a, maDA)), lines...), p)
	if src == nil {
		return p, soLuong, nil
	}
	out := p.Clone()
	var filled lineHide
	for i, fd := range catFields {
		if !c.blank[i] {
			continue
		}
		k, ok := catAddKey[fd.key]
		if !ok {
			k = fd.key
		}
		switch {
		case fd.key == "soLuong":
			soLuong = src.Val("soLuong")
		case k != "":
			out.Set(k, src.Val(fd.key))
			filled = filled.or(keyHide(fd.key))
		}
	}
	copyIdent(out, src) // giá chép từ dòng nguồn chỉ đi cùng định danh của chính dòng đó
	if ow != nil {
		if !ow.hideOf(addedLine(out)).covers(ow.hideOf(src).and(filled)) {
			return nil, nil, apperr.Forbidden(msgSrcLech)
		}
	}
	return out, soLuong, nil
}

// catOldLine: dòng đang lưu (lineToObj) hoặc nil.
func (s *Service) catOldLine(ctx context.Context, lineID any) (*omap.Map, error) {
	rows, err := s.repo.FindLine(ctx, lineID)
	if err != nil || len(rows) == 0 || rows[0] == nil {
		return nil, err
	}
	return lineToObj(rows[0]), nil
}
