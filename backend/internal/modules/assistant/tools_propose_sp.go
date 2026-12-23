package assistant

// Công cụ ĐỀ XUẤT ghi nhóm Sản phẩm (proposal.go): proposeProductUpdate (sửa thông tin / giá), proposeProductApprove (duyệt /
// bỏ duyệt), proposeProductDelete (xoá khỏi danh mục, hoặc gửi yêu cầu xoá cho Admin). KHÔNG ghi: chỉ dựng thẻ; giao diện ghi qua
// đúng hàm của tab Danh sách sản phẩm (dezbot/exec_sp.js -> PATCH như spInlineSave, setSpDuyet, deleteDbProduct / requestDeleteProducts).
// Quyền như giao diện (ProductList.jsx): sửa = QS > Danh sách sản phẩm > Sửa + quyền sửa sản phẩm của tài khoản (materials.SpPerms,
// "sp_edit"); duyệt = quyền duyệt theo phân cấp M14.6 (materials.SpApprovalRights, ngoài ma trận N21, như route
// /product-approvals); xoá = ... > Xoá, admin / super xoá thật, tài khoản khác gửi yêu cầu xoá. Mục nhỏ bị bỏ xem / bỏ sửa, nhóm
// giaNCC (giá bán lẻ) / von (% chiết khấu), trường bị ẩn / khoá theo người tạo ("_an", "_khoa"): không đề xuất sửa, không đưa số
// lên thẻ. Sản phẩm kho chung Dezon (spChung) chỉ xem. Máy chủ kiểm lại mọi quyền khi người dùng bấm Xác nhận.

import (
	"context"
	"math"
	"regexp"
	"slices"
	"strings"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

var reSpNum = regexp.MustCompile(`(?i)^-?\d[\d.,\s]*(%|đ|vnd)?$`)

// spEditRights / spApproveRights: quyền sửa / duyệt sản phẩm theo tài khoản; materials.Service (nguồn của Deps.Products) cài
// cả hai. Nguồn sản phẩm không cài -> coi như KHÔNG có quyền (không đề xuất), máy chủ vẫn là nơi quyết định khi ghi.
type spEditRights interface {
	SpPerms(ctx context.Context, a *actor.Actor) (edit, duyet, admin bool, err error)
}

type spApproveRights interface {
	SpApprovalRights(ctx context.Context, a *actor.Actor) (duyet, giaoDuyet bool, err error)
}

const (
	msgSpNoEdit  = "Tài khoản không có quyền sửa sản phẩm"
	msgSpNoDuyet = "Tài khoản không có quyền duyệt sản phẩm"
)

// spField: 1 trường sản phẩm được đề xuất sửa. lark = nhãn cột của PATCH /products/:key (DB_LABEL2COL), col = cột trong "raw",
// prop = khoá của prodToObj ("" = chỉ có trong raw), item = mục nhỏ của tab sanpham ("" = không có mục riêng), secure = nhóm số
// nhạy cảm, opt = giá trị được phép (rỗng = tự do). Chuỗi rỗng = không đổi (không đề xuất xoá trắng).
type spField struct {
	key, nhan, lark, col, prop, item, secure string
	num, money                               bool
	opt                                      []string
}

var spFields = []spField{
	{key: "ten", nhan: "Tên sản phẩm", lark: "TÊN SẢN PHẨM", col: "ten_sp", prop: "ten"},
	{key: "thuongHieu", nhan: "Thương hiệu", lark: "THƯƠNG HIỆU", col: "thuong_hieu", prop: "thuongHieu", item: "thuong_hieu"},
	{key: "ncc", nhan: "Nhà cung cấp", lark: "NHÀ CUNG CẤP", col: "nha_cung_cap", prop: "ncc", item: "nha_cung_cap"},
	{key: "dongSanPham", nhan: "Dòng sản phẩm", lark: "DÒNG SẢN PHẨM", col: "dong_sp", prop: "dongSanPham", item: "dong_sp"},
	{key: "nhomSanPham", nhan: "Nhóm sản phẩm", lark: "NHÓM SẢN PHẨM", col: "nhom_sp", prop: "nhom", item: "nhom_sp"},
	{key: "dvt", nhan: "Đơn vị tính", lark: "ĐƠN VỊ TÍNH", col: "dvt", prop: "dvt", item: "dvt"},
	{key: "trangThai", nhan: "Trạng thái", lark: "TRẠNG THÁI", col: "trang_thai", item: "trang_thai",
		opt: []string{"Đang kinh doanh", "Ngưng kinh doanh", "Đặt hàng"}},
	{key: "ghiChu", nhan: "Ghi chú", lark: "GHI CHÚ", col: "ghi_chu", item: "ghi_chu"},
	{key: "baoHanh", nhan: "Bảo hành (năm)", lark: "BẢO HÀNH (năm)", col: "bao_hanh_nam", prop: "baoHanh", item: "thongSo", num: true},
	{key: "giaBanLe", nhan: "Giá bán lẻ", lark: "GIÁ BÁN LẺ", col: "gia_ban_le", prop: "giaBanLe", item: "gia_ban_le", secure: "giaNCC",
		num: true, money: true},
	{key: "ckDaiLy", nhan: "% Chiết khấu đại lý", lark: "CHIẾT KHẤU ĐẠI LÝ (%)", col: "ck_dai_ly_pct", prop: "ckDaiLy",
		item: "ck_dai_ly_pct", secure: "von", num: true},
}

func spKeysSchema() *gemini.Schema {
	return &gemini.Schema{Type: gemini.TypeArray, Items: str("Khoá sản phẩm dạng sp:... (trường khoa của searchProducts / productDetail; nên dùng vì nhiều biến thể có thể trùng mã) hoặc mã sản phẩm"),
		Description: "Khoá (sp:...) hoặc mã sản phẩm, tối đa 20"}
}

func init() {
	props := map[string]*gemini.Schema{"maSP": spKeysSchema()}
	for _, f := range spFields {
		d := f.nhan + " mới; bỏ trống = không đổi"
		if len(f.opt) > 0 {
			d += " (" + strings.Join(f.opt, " | ") + ")"
		}
		if f.num {
			props[f.key] = &gemini.Schema{Type: gemini.TypeNumber, Description: d}
		} else {
			props[f.key] = str(d)
		}
	}
	register(toolSpec{Name: "proposeProductUpdate", Tabs: []string{"sanpham"}, Act: "edit",
		Desc: "ĐỀ XUẤT (chưa ghi) sửa thông tin / giá tối đa 20 sản phẩm trong danh mục (cùng 1 giá trị mới cho mọi sản phẩm). " +
			"Chỉ dùng khi người dùng yêu cầu rõ; người dùng phải bấm Xác nhận trên thẻ mới ghi.",
		Params: obj([]string{"maSP"}, props), Allow: spAllowEdit, Run: spProposeUpdate})
	register(toolSpec{Name: "proposeProductApprove", Tabs: []string{"sanpham"},
		Desc: "ĐỀ XUẤT (chưa ghi) duyệt hoặc bỏ duyệt tối đa 20 sản phẩm (cả nhóm biến thể). Chỉ dùng khi người dùng yêu cầu rõ; " +
			"người dùng phải bấm Xác nhận.",
		Params: obj([]string{"maSP"}, map[string]*gemini.Schema{"maSP": spKeysSchema(),
			"duyet": {Type: gemini.TypeBoolean, Description: "true = duyệt (mặc định), false = bỏ duyệt"}}),
		Allow: spAllowApprove, Run: spProposeApprove})
	register(toolSpec{Name: "proposeProductDelete", Tabs: []string{"sanpham"}, Act: "delete",
		Desc: "ĐỀ XUẤT (chưa ghi) xoá tối đa 20 sản phẩm khỏi danh mục (Admin xoá thật, tài khoản khác gửi yêu cầu xoá cho Admin). " +
			"Chỉ dùng khi người dùng yêu cầu rõ; người dùng phải bấm Xác nhận.",
		Params: obj([]string{"maSP"}, map[string]*gemini.Schema{"maSP": spKeysSchema(),
			"lyDo": str("Lý do xoá người dùng nêu (gửi kèm yêu cầu xoá), tối đa 500 ký tự")}),
		Run: spProposeDelete})
}

// spKeyOf: khoá ghi của sản phẩm (= spKey_ của giao diện: recordId, không có thì mã).
func spKeyOf(p *omap.Map) string {
	if id := p.Val("recordId"); jsval.Truthy(id) {
		return jsval.ToString(id)
	}
	return jsval.S(p.Val("ma"))
}

// strSet: các chuỗi trong mảng m[k] ("_an", "_khoa").
func strSet(m *omap.Map, k string) map[string]bool {
	if m == nil {
		return nil
	}
	arr := jsval.AsArray(m.Val(k))
	out := make(map[string]bool, len(arr))
	for _, x := range arr {
		out[jsval.S(x)] = true
	}
	return out
}

// spLabel: tên + mã hiện trên thẻ (mã bị bỏ xem / ẩn theo người tạo -> "").
func spLabel(p *omap.Map, dn spDeny) (ten, ma string) {
	ten = jsval.S(p.Val("ten"))
	if !dn["ma"] && !anSet(p)["ma"] {
		ma = jsval.S(p.Val("ma"))
	}
	if ten == "" {
		ten = ma
	}
	return ten, ma
}

// spAttrs: thuộc tính phân biệt sản phẩm trên thẻ (proposal.target -> chiTiet): đề mục (ngành), kích thước, màu, công suất... (mục Thông số),
// đơn vị, thương hiệu, hạng mục, dòng, NCC, trạng thái kinh doanh, trạng thái duyệt. Bỏ trường người hỏi bị bỏ xem (spDeny, mục
// nhỏ) hoặc bị ẩn theo người tạo ("_an").
func spAttrs(ctx context.Context, t *turn, p *omap.Map, dn spDeny) []string {
	an := anSet(p)
	ts := !itemOff(ctx, t, "sanpham", "thongSo")
	var out []string
	add := func(nhan, k string, show bool) {
		if show && !an[k] {
			if v := attrStr(p.Val(k)); v != "" {
				out = append(out, nhan, v)
			}
		}
	}
	kt := "kichThuocVS"
	if attrStr(p.Val(kt)) == "" {
		kt = "size"
	}
	if d := deMucOf(p); d != "" {
		out = append(out, "Đề mục", d)
	}
	add("Kích thước", kt, ts)
	add("Màu", "mauSac", ts)
	add("Công suất", "congSuat", ts)
	add("Nhiệt độ màu", "nhietDo", ts)
	add("Góc chiếu", "gocChieu", ts)
	add("Chất liệu", "chatLieu", ts)
	add("Đơn vị", "dvt", !dn["dvt"])
	add("Thương hiệu", "thuongHieu", !dn["thuongHieu"])
	add("Hạng mục", "hangMuc", !dn["hangMuc"])
	add("Dòng", "dongSanPham", !dn["nhom"])
	add("NCC", "ncc", !dn["ncc"])
	if raw := jsval.AsMap(p.Val("raw")); raw != nil && !strSet(raw, "_an")["trang_thai"] && !itemOff(ctx, t, "sanpham", "trang_thai") {
		if v := attrStr(raw.Val("trang_thai")); v != "" {
			out = append(out, "Trạng thái", v)
		}
	}
	if !dn["daDuyet"] && !an["daDuyet"] {
		v := "Chưa duyệt"
		if p.Val("daDuyet") == true {
			v = "Đã duyệt"
		}
		out = append(out, "Duyệt", v)
	}
	return out
}

// attrStr: giá trị chữ để phân biệt đối tượng (chữ đã trim, số khác 0; còn lại rỗng).
func attrStr(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case float64:
		if x != 0 {
			return jsval.ToString(x)
		}
	}
	return ""
}

// spPick: sản phẩm theo danh sách mã (mỗi mục phải khớp đúng 1 sản phẩm: trùng mã thắng, không có thì theo tên). Không khớp /
// khớp nhiều / kho chung Dezon -> câu cảnh báo, bỏ qua. msg != "" = lỗi tham số.
// amb = ứng viên khi 1 mã khớp nhiều sản phẩm (spPickInfo, có khoá sp:...): chỉ gửi model (spAmb), không hiện trên thẻ.
func spPick(ctx context.Context, t *turn, args map[string]any) (out []*omap.Map, warns, amb []string, msg string, err error) {
	if t.s.products == nil {
		return nil, nil, nil, "Chưa có dữ liệu sản phẩm", nil
	}
	qs := jsval.AsArray(args["maSP"])
	if s, ok := args["maSP"].(string); ok && s != "" {
		qs = []any{s}
	}
	if len(qs) == 0 {
		return nil, nil, nil, "Thiếu mã sản phẩm", nil
	}
	if len(qs) > maxPropRows {
		return nil, nil, nil, "Mỗi đề xuất tối đa 20 sản phẩm: hãy chia nhỏ", nil
	}
	rows, err := t.s.spRows(ctx, t)
	if err != nil {
		return nil, nil, nil, "", err
	}
	dn := t.s.spDenied(ctx, t)
	seen := map[string]bool{}
	for _, x := range qs {
		q := clean(jsval.S(x), 64)
		if q == "" {
			continue
		}
		found := pdFind(rows, q, dn)
		if n := len(found); n > 0 {
			if found = slices.DeleteFunc(found, func(p *omap.Map) bool { return !t.timDuoc(p) }); len(found) == 0 {
				warns = append(warns, "Sản phẩm "+q+" chưa được duyệt. "+ghiChuDuyet)
				continue
			}
		}
		switch {
		case len(found) == 0:
			warns = append(warns, "Không tìm thấy sản phẩm "+q)
			continue
		case len(found) > 1:
			warns = append(warns, "\""+q+"\" khớp "+jsval.ToString(float64(len(found)))+" sản phẩm (biến thể trùng mã) nên bỏ qua")
			for i, p := range found {
				if i == 8 {
					amb = append(amb, "... và "+jsval.ToString(float64(len(found)-8))+" sản phẩm nữa")
					break
				}
				amb = append(amb, spPickInfo(p, dn))
			}
			continue
		}
		p := found[0]
		ten, _ := spLabel(p, dn)
		if p.Val("spChung") == true {
			warns = append(warns, ten+" thuộc kho chung Dezon (chỉ xem) nên bỏ qua")
			continue
		}
		k := spKeyOf(p)
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, p)
	}
	return out, warns, amb, "", nil
}

// spNoRows: không còn sản phẩm nào để đề xuất -> lỗi cho model kèm lý do đầu tiên.
func spNoRows(warns, amb []string, def string) *omap.Map {
	if len(warns) > 0 {
		def = "Không đề xuất được: " + strings.Join(warns, "; ")
	}
	return spAmb(errRes(def), amb)
}

// spAmb: kèm ứng viên trùng mã cho model (chọn lại bằng khoá sp:... theo tên / kích thước người dùng nêu, không chắc thì hỏi lại).
func spAmb(r *omap.Map, amb []string) *omap.Map {
	if r == nil || len(amb) == 0 {
		return r
	}
	l := make([]any, len(amb))
	for i, a := range amb {
		l[i] = a
	}
	r.Set("ungVien", l)
	r.Set("huongDan", "Nhiều sản phẩm trùng mã: gọi lại với khoá sp:... của đúng sản phẩm người dùng nêu (theo tên / kích thước / trạng thái); "+
		"người dùng đã nói rõ trường và giá trị mới nhưng không nêu được sản phẩm nào thì gọi lại với khoá của MỌI ứng viên để ra một thẻ "+
		"có nút xác nhận riêng từng sản phẩm; chưa rõ trường / giá trị thì liệt kê ngắn các sản phẩm (không ghi khoá) và hỏi lại")
	return r
}

// spCanEdit: quyền sửa sản phẩm của tài khoản (ngoài quyền tab): admin / super, hoặc "sp_edit" / "sp_duyet", hoặc chưa cấu hình.
func spCanEdit(ctx context.Context, t *turn) (bool, error) {
	r, ok := t.s.products.(spEditRights)
	if !ok {
		return false, nil
	}
	return memo(t, "spEdit", func() (bool, error) {
		edit, _, _, err := r.SpPerms(ctx, t.a)
		return edit, err
	})
}

// spAllowEdit / spAllowApprove: cổng Allow của công cụ (thiếu quyền -> không gửi công cụ cho model).
func spAllowEdit(ctx context.Context, t *turn) (string, error) {
	ok, err := spCanEdit(ctx, t)
	if err != nil || ok {
		return "", err
	}
	return msgSpNoEdit, nil
}

func spAllowApprove(ctx context.Context, t *turn) (string, error) {
	r, ok := t.s.products.(spApproveRights)
	if !ok {
		return msgSpNoDuyet, nil
	}
	can, err := memo(t, "spDuyet", func() (bool, error) {
		d, _, err := r.SpApprovalRights(ctx, t.a)
		return d, err
	})
	if err != nil || can {
		return "", err
	}
	return msgSpNoDuyet, nil
}

// spVal: giá trị hiện tại của trường f (theo "raw" như ô sửa của bảng, spEditRaw_; thiếu thì theo prodToObj).
func spVal(p *omap.Map, f spField) any {
	raw := jsval.AsMap(p.Val("raw"))
	var v any
	if raw != nil && raw.Has(f.col) {
		v = raw.Val(f.col)
	} else if f.prop != "" {
		v = p.Val(f.prop)
	}
	if f.num {
		return qscore.ToNumber(v)
	}
	return jsval.S(v)
}

// spNew: giá trị mới của trường f từ tham số; has = có gửi; msg != "" = giá trị sai.
func spNew(args map[string]any, f spField) (v any, has bool, msg string) {
	x, ok := args[f.key]
	if !ok || x == nil {
		return nil, false, ""
	}
	if f.num {
		var n float64
		switch val := x.(type) {
		case float64:
			n = val
		case int:
			n = float64(val)
		case int64:
			n = float64(val)
		case string:
			s := strings.TrimSpace(val)
			if s == "" {
				return nil, false, ""
			}
			if !reSpNum.MatchString(s) {
				return nil, true, f.nhan + " phải là số hợp lệ"
			}
			n = qscore.ToNumber(s)
		default:
			return nil, true, f.nhan + " phải là số hợp lệ"
		}
		switch {
		case math.IsNaN(n) || math.IsInf(n, 0) || n < 0:
			return nil, true, f.nhan + " không được âm"
		case f.key == "ckDaiLy" && n > 100:
			return nil, true, "%Chiết khấu phải từ 0 đến 100"
		case f.money:
			n = math.Round(n)
		}
		return n, true, ""
	}
	s := strings.TrimSpace(clip(jsval.S(x), maxPropStr))
	if s == "" {
		if f.key == "ghiChu" {
			return "", true, ""
		}
		return nil, false, ""
	}
	if (f.key == "ghiChu" || f.key == "dongSanPham" || f.key == "nhomSanPham") && qscore.Normalize(s) == "XOA" {
		return "", true, ""
	}
	if len(f.opt) > 0 {
		for _, o := range f.opt {
			if qscore.Normalize(o) == qscore.Normalize(s) {
				return o, true, ""
			}
		}
		return nil, true, f.nhan + " chỉ nhận: " + strings.Join(f.opt, ", ")
	}
	return s, true, ""
}

// spFieldLocked: trường f không được đề xuất sửa với người hỏi (mục nhỏ, nhóm số nhạy cảm; % chiết khấu còn cần xem được giá
// bán lẻ như pdPrices).
func spFieldLocked(ctx context.Context, t *turn, f spField) bool {
	if fieldLocked(ctx, t, "sanpham", f.item, f.secure) {
		return true
	}
	return f.key == "ckDaiLy" && (t.hid.gia || itemOff(ctx, t, "sanpham", "gia_ban_le"))
}

// spChange: 1 thay đổi của 1 sản phẩm (ghi lên thẻ sau target của sản phẩm đó).
type spChange struct {
	f          spField
	truoc, sau any
}

func spProposeUpdate(ctx context.Context, t *turn, args map[string]any) (any, error) {
	type want struct {
		f spField
		v any
	}
	var ws []want
	for _, f := range spFields {
		v, has, msg := spNew(args, f)
		if msg != "" {
			return errRes(msg), nil
		}
		if !has {
			continue
		}
		if spFieldLocked(ctx, t, f) {
			return errRes("Bạn không được sửa " + f.nhan + " của sản phẩm"), nil
		}
		ws = append(ws, want{f, v})
	}
	if len(ws) == 0 {
		return errRes("Chưa có giá trị mới nào để sửa"), nil
	}
	if ok, err := spCanEdit(ctx, t); err != nil || !ok {
		if err != nil {
			return nil, err
		}
		return errRes(msgSpNoEdit), nil
	}
	ps, warns, amb, msg, err := spPick(ctx, t, args)
	if err != nil || msg != "" {
		if err != nil {
			return nil, err
		}
		return errRes(msg), nil
	}
	dn := t.s.spDenied(ctx, t)
	pr := newProposal("sp", "sua", "")
	for _, w := range warns {
		pr.warn(w)
	}
	var edits []any
	hasApproved := false
	for _, p := range ps {
		ten, ma := spLabel(p, dn)
		lb := ma
		if lb == "" {
			lb = ten
		}
		an, khoa := anSet(p), strSet(p, "_khoa")
		raw := jsval.AsMap(p.Val("raw"))
		ran, rkhoa := strSet(raw, "_an"), strSet(raw, "_khoa")
		var fs []any
		var chs []spChange
		for _, w := range ws {
			f := w.f
			if an[f.prop] || ran[f.col] || khoa[f.prop] || rkhoa[f.col] {
				pr.warn(lb + ": " + f.nhan + " bị ẩn / khoá theo người tạo nên bỏ qua")
				continue
			}
			cur := spVal(p, f)
			if cur == w.v {
				continue
			}
			chs = append(chs, spChange{f, cur, w.v})
			fs = append(fs, omap.Of("truong", f.key, "lark", f.lark, "col", f.col, "money", f.money, "num", f.num,
				"truoc", cur, "sau", w.v))
		}
		if len(fs) == 0 {
			continue
		}
		if p.Val("daDuyet") == true {
			hasApproved = true
		}
		pr.target(ten, ma, spAttrs(ctx, t, p, dn)...)
		for _, c := range chs {
			pr.change(lb, c.f.key, c.f.nhan, c.truoc, c.sau)
		}
		edits = append(edits, pr.item(omap.Of("key", spKeyOf(p), "ten", ten, "fields", fs)))
	}
	if len(edits) == 0 {
		return spNoRows(pr.canBao(), amb, "Không có sản phẩm nào cần sửa (giá trị mới trùng giá trị hiện tại)"), nil
	}
	names := make([]string, len(ws))
	for i, w := range ws {
		names[i] = strings.ToLower(w.f.nhan)
	}
	pr.tieuDe = "Sửa " + strings.Join(names, ", ") + " của " + jsval.ToString(float64(len(edits))) + " sản phẩm"
	if hasApproved || pr.hasPrice() {
		pr.warn("Sửa thông tin / giá: sản phẩm đang duyệt sẽ phải duyệt lại")
	}
	return spOffer(t, pr.exec(omap.Of("edits", edits)), amb)
}

// canBao / hasPrice: đọc lại thẻ đang dựng (chỉ trong file này).
func (p *proposal) canBao() []string { return p.canhBao }

func (p *proposal) hasPrice() bool {
	for _, c := range p.thayDoi {
		if k := jsval.S(c.Val("truong")); k == "giaBanLe" || k == "ckDaiLy" {
			return true
		}
	}
	return false
}

func spProposeApprove(ctx context.Context, t *turn, args map[string]any) (any, error) {
	approve := args["duyet"] != false
	if msg, err := spAllowApprove(ctx, t); err != nil || msg != "" {
		if err != nil {
			return nil, err
		}
		return errRes(msg), nil
	}
	dn := t.s.spDenied(ctx, t)
	if dn["daDuyet"] {
		return errRes("Bạn không được xem cột Trạng thái duyệt của sản phẩm"), nil
	}
	ps, warns, amb, msg, err := spPick(ctx, t, args)
	if err != nil || msg != "" {
		if err != nil {
			return nil, err
		}
		return errRes(msg), nil
	}
	op, vn := "Duyệt", "Đã duyệt"
	if !approve {
		op, vn = "Bỏ duyệt", "Chưa duyệt"
	}
	pr := newProposal("sp", "duyet", "")
	for _, w := range warns {
		pr.warn(w)
	}
	var items []any
	for _, p := range ps {
		ten, ma := spLabel(p, dn)
		lb := ma
		if lb == "" {
			lb = ten
		}
		da := p.Val("daDuyet") == true
		if da == approve {
			pr.warn(lb + " đã ở trạng thái " + vn + " nên bỏ qua")
			continue
		}
		truoc := "Chưa duyệt"
		if da {
			truoc = "Đã duyệt"
		}
		pr.target(ten, ma, spAttrs(ctx, t, p, dn)...).change(lb, "daDuyet", "Trạng thái duyệt", truoc, vn)
		items = append(items, pr.item(omap.Of("key", spKeyOf(p), "ten", ten, "truoc", omap.Of("daDuyet", da))))
	}
	if len(items) == 0 {
		return spNoRows(pr.canBao(), amb, "Không có sản phẩm nào cần "+strings.ToLower(op)), nil
	}
	pr.tieuDe = op + " " + jsval.ToString(float64(len(items))) + " sản phẩm"
	pr.warn("Sản phẩm có biến thể: " + strings.ToLower(op) + " cả nhóm biến thể như nút trên bảng")
	return spOffer(t, pr.exec(omap.Of("approve", approve, "items", items)), amb)
}

func spProposeDelete(ctx context.Context, t *turn, args map[string]any) (any, error) {
	ps, warns, amb, msg, err := spPick(ctx, t, args)
	if err != nil || msg != "" {
		if err != nil {
			return nil, err
		}
		return errRes(msg), nil
	}
	dn := t.s.spDenied(ctx, t)
	that := t.a.IsAdmin() // như ProductList.jsx: admin / super xoá thật, tài khoản khác gửi yêu cầu xoá
	pr := newProposal("sp", "xoa", "")
	for _, w := range warns {
		pr.warn(w)
	}
	var items []any
	for _, p := range ps {
		ten, ma := spLabel(p, dn)
		lb := ma
		if lb == "" {
			lb = ten
		}
		if len(anSet(p)) > 0 || len(strSet(jsval.AsMap(p.Val("raw")), "_an")) > 0 {
			pr.warn(lb + " có thông tin bị ẩn theo người tạo / thương hiệu nên không xoá được")
			continue
		}
		pr.target(ten, ma, spAttrs(ctx, t, p, dn)...)
		items = append(items, pr.item(omap.Of("key", spKeyOf(p), "ma", ma, "ten", ten)))
	}
	if len(items) == 0 {
		return spNoRows(pr.canBao(), amb, "Không có sản phẩm nào để xoá"), nil
	}
	n := jsval.ToString(float64(len(items)))
	mode := "xoa"
	if that {
		pr.tieuDe = "Xoá " + n + " sản phẩm khỏi danh mục"
		pr.warn("Xoá thật khỏi danh mục, không hoàn tác được")
	} else {
		mode = "yeuCau"
		pr.tieuDe = "Gửi yêu cầu xoá " + n + " sản phẩm cho Admin"
		pr.warn("Bạn không phải Admin: sản phẩm chỉ bị xoá khi Admin duyệt yêu cầu")
	}
	return spOffer(t, pr.exec(omap.Of("mode", mode, "lyDo", clip(argStr(args, "lyDo"), maxPropStr), "items", items)), amb)
}

// spOffer: t.offer + ứng viên trùng mã cho model (sản phẩm khác đã ra thẻ, mã trùng thì chọn lại sau).
func spOffer(t *turn, p *proposal, amb []string) (any, error) {
	v, err := t.offer(p)
	if m, ok := v.(*omap.Map); ok && err == nil {
		spAmb(m, amb)
	}
	return v, err
}
