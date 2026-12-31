package assistant

// Công cụ CHỈ ĐỌC cho model. Luật chung khi đưa dữ liệu cho model:
//   - chỉ chép trường trong danh sách cho phép, không chuyển nguyên object;
//   - số thuộc nhóm bị ẩn (von / giaNCC / pt) hoặc mục bị bỏ xem (ItemDenied): BỎ KHOÁ, không gửi số 0;
//   - dòng bóc tách bị ẩn giá theo người tạo (khoá "_an"): bỏ giá bán / thành tiền / %LN và không cộng vào tổng;
//   - số rỗng "" (bị ẩn theo hạng mục) bỏ khoá; giá sản phẩm / công tác bằng 0 bỏ khoá (chưa nhập hoặc bị ẩn theo người tạo);
//   - chữ người dùng nhập cắt còn 200 ký tự và bỏ <<< >>>; mỗi kết quả tối đa ~12000 byte JSON (cắt danh sách, "truncated": true).
// Không có quyền tab: kết quả {"error": "..."} cho model tự nói ra. Lỗi database / lỗi đọc quyền: trả lỗi lên (request lỗi).

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

const (
	maxResult = 12000 // byte JSON mỗi kết quả công cụ
	maxStr    = 200   // ký tự mỗi trường chữ
	topNcc    = 15
)

func str(desc string) *gemini.Schema {
	return &gemini.Schema{Type: gemini.TypeString, Description: desc}
}
func integer(desc string) *gemini.Schema {
	return &gemini.Schema{Type: gemini.TypeInteger, Description: desc}
}

// Công cụ chung (Show rỗng: gửi ở mọi tab khi có quyền).
func init() {
	projTabs := []string{"duan", "dsduan", "dash"}
	register(toolSpec{Name: "listProjects", Tabs: projTabs,
		Desc: "Danh sách dự án của công ty (mã, tên, khách, trạng thái, % tiến độ). Lọc theo từ khoá / trạng thái.",
		Params: obj(nil, map[string]*gemini.Schema{
			"q": str("Từ khoá trong mã / tên dự án / tên khách"), "trangThai": str("Trạng thái dự án cần lọc"),
			"limit": integer("Số dự án tối đa trả về, 1-30, mặc định 20")}),
		Run: func(ctx context.Context, t *turn, args map[string]any) (any, error) {
			return t.s.toolListProjects(ctx, t, args)
		}})
	register(toolSpec{Name: "getProject", Tabs: projTabs, Desc: "Thông tin 1 dự án theo mã.",
		Params: obj([]string{"projectCode"}, map[string]*gemini.Schema{"projectCode": str("Mã dự án")}),
		Run: func(ctx context.Context, t *turn, args map[string]any) (any, error) {
			return t.s.toolGetProject(ctx, t, args)
		}})
	register(toolSpec{Name: "lineSummary", Tabs: bocTabs,
		Desc: "Tóm tắt bóc tách khối lượng của 1 dự án: số dòng, tổng thành tiền bán chưa VAT theo hạng mục / nhà cung cấp, và các dòng khớp bộ lọc.",
		Params: obj([]string{"projectCode"}, map[string]*gemini.Schema{
			"projectCode": str("Mã dự án"), "nhom": str("Mã hạng mục theo cây hạng mục, vd \"3.2\" (gồm cả hạng mục con)"),
			"ncc": str("Nhà cung cấp cần lọc"), "q": str("Từ khoá trong tên / mã sản phẩm / thương hiệu / khu vực"),
			"limit": integer("Số dòng chi tiết tối đa, 0-30, mặc định 15")}),
		Run: func(ctx context.Context, t *turn, args map[string]any) (any, error) {
			return t.s.toolLineSummary(ctx, t, args)
		}})
	register(toolSpec{Name: "searchProducts", Tabs: []string{"sanpham"},
		Desc: "Tìm sản phẩm: chọn danhMuc trước rồi q chỉ ghi đặc điểm còn lại (vd \"đèn điện màu cam\" -> danhMuc các dòng đèn, q \"cam\"). Trả tối đa 30 ỨNG VIÊN xếp theo độ khớp từ, có thể có cái sai ý: tự xét từng cái rồi chọn. " +
			"total là số ứng viên khớp ít nhất 1 từ, soTrongDanhMuc là số sản phẩm trong danh mục đã chọn. Cần ít nhất 1 điều kiện. Không dùng để đếm: đếm, thống kê dùng productStats.",
		Params: obj(nil, map[string]*gemini.Schema{
			"danhMuc": {Type: gemini.TypeArray, Items: str("Mã đề mục (vd 3.2.6.1) hoặc cả dòng \"3.2.6.1 | Đèn âm trần\""),
				Description: "Danh mục cần tìm, lấy đúng từ danh sách danh mục sản phẩm trong chỉ dẫn; phân vân thì chọn nhiều dòng. Bỏ trống khi tìm theo mã sản phẩm"},
			"q": str("Đặc điểm / mã cần tìm (màu, công suất, kích thước, kiểu, tên dòng), đúng chính tả có dấu; bỏ từ chung đã nằm trong danhMuc"), "hangMuc": str(hangMucDesc),
			"nganh":          str("Ngành: vs, son2 (Sơn nước), den, ct (Công tắc - ổ cắm), cb (CB - tủ điện), dl, gach, cua (Cửa nội thất) (hoặc tên hạng mục)"),
			"thuongHieu":     str("Thương hiệu cần lọc"),
			"ncc":            str("Nhà cung cấp"),
			"giaTu":          {Type: gemini.TypeNumber, Description: "Giá bán lẻ tối thiểu (VND)"},
			"giaDen":         {Type: gemini.TypeNumber, Description: "Giá bán lẻ tối đa (VND)"},
			"trangThaiDuyet": duyetSchema(), "limit": integer("Số ứng viên tối đa, 1-30, mặc định 30")}),
		Run: func(ctx context.Context, t *turn, args map[string]any) (any, error) {
			return t.s.toolSearchProducts(ctx, t, args)
		}})
	register(toolSpec{Name: "productStats", Tabs: []string{"sanpham"},
		Desc: "Đếm / thống kê sản phẩm trong danh mục (đúng số của tab Danh sách sản phẩm): tổng, đã duyệt, chưa duyệt; nhóm theo hạng mục (kèm ngành), thương hiệu top N, nhà cung cấp top N, màu sắc (soMauSac, theoMauSac). Không truyền gì = toàn danh mục. Kết quả có phamVi nói rõ phạm vi đã đếm.",
		Params: obj(nil, map[string]*gemini.Schema{
			"hangMuc": str(hangMucDesc), "nganh": str("Ngành: vs, son2 (Sơn nước), den, ct (Công tắc - ổ cắm), cb (CB - tủ điện), dl, gach, cua (Cửa nội thất) (hoặc tên hạng mục)"),
			"thuongHieu": str("Thương hiệu (trùng tên thì lọc đúng tên, không thì chứa chuỗi)"), "ncc": str("Nhà cung cấp (trùng tên thì lọc đúng tên, không thì chứa chuỗi)"), "q": str("Từ khoá trong mã / tên / thương hiệu / hạng mục / nhóm / nhà cung cấp / mô tả"),
			"trangThaiDuyet": duyetSchema(), "top": integer("Số thương hiệu / nhà cung cấp tối đa mỗi nhóm, 1-30, mặc định 10")}),
		Run: func(ctx context.Context, t *turn, args map[string]any) (any, error) {
			return t.s.toolProductStats(ctx, t, args)
		}})
	register(toolSpec{Name: "searchWorkItems", Tabs: []string{"sanpham"},
		Desc: "Tìm công tác thi công trong thư viện công tác của công ty: gồm 3.1 Phần thô và các đề mục 3.2.1 Thạch cao, 3.2.2 Sơn nước, 3.2.3 Xây tô, 3.2.4 Ốp lát, 3.2.8 Cửa (vd cửa nhôm kính Xingfa).",
		Params: obj(nil, map[string]*gemini.Schema{
			"q":              str("Từ khoá tìm (bỏ trống được nếu đã truyền hangMuc)"),
			"hangMuc":        str("Mã hoặc tên đề mục: vd 3.1 Phần thô, 3.2.1 Thạch cao, 3.2.2 Sơn nước, 3.2.3 Xây tô, 3.2.4 Ốp lát, 3.2.8 Cửa"),
			"trangThaiDuyet": duyetSchema(),
			"limit":          integer("Số công tác tối đa, 1-20, mặc định 10"),
		}),
		Run: func(ctx context.Context, t *turn, args map[string]any) (any, error) {
			return t.s.toolSearchWorkItems(ctx, t, args)
		}})
}

const hangMucDesc = "Hạng mục: mã cây hạng mục (vd 3.2.6.1 Thiết bị đèn, 3.2.5 Thiết bị vệ sinh, 3.2.4 Ốp lát; mã cha gồm cả mã con) hoặc tên; chữ khác thì lọc theo hạng mục / nhóm sản phẩm chứa chuỗi"

func duyetSchema() *gemini.Schema {
	return &gemini.Schema{Type: gemini.TypeString, Description: "Trạng thái duyệt, mặc định tat_ca", Format: "enum", Enum: []string{"tat_ca", "da_duyet", "chua_duyet"}}
}

func errRes(msg string) *omap.Map { return omap.Of("error", msg) }

// ───────────── tham số ─────────────

func argStr(args map[string]any, k string) string {
	switch v := args[k].(type) {
	case string:
		return clean(v, maxStr)
	case float64:
		return jsval.ToString(v)
	}
	return ""
}

func argInt(args map[string]any, k string, def, lo, hi int) int {
	f, ok := args[k].(float64)
	if !ok {
		return def
	}
	n := int(f)
	return min(max(n, lo), hi)
}

// words: các từ (đã chuẩn hoá bỏ dấu, IN HOA) của từ khoá.
func words(q string) []string { return strings.Fields(qscore.Normalize(q)) }

// matchAll: mọi từ của ws đều có trong hay.
func matchAll(ws []string, hay string) bool {
	for _, w := range ws {
		if !strings.Contains(hay, w) {
			return false
		}
	}
	return true
}

func hayOf(m *omap.Map, keys ...string) string {
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, jsval.S(m.Val(k)))
	}
	return qscore.Normalize(strings.Join(parts, " "))
}

// ───────────── chép trường ─────────────

func txt(v any) string { return clean(jsval.S(v), maxStr) }

func copyStr(dst, src *omap.Map, keys ...string) {
	for _, k := range keys {
		dst.Set(k, txt(src.Val(k)))
	}
}

// num: số thật (bỏ "" của trường bị ẩn theo hạng mục, bỏ null / chữ).
func num(v any) (float64, bool) {
	if !jsval.IsNumber(v) {
		return 0, false
	}
	return jsval.ToNumber(v), true
}

func putNum(dst *omap.Map, k string, v any) {
	if f, ok := num(v); ok {
		dst.Set(k, f)
	}
}

// putNonZero: chỉ đặt khi là số khác 0.
func putNonZero(dst *omap.Map, k string, v any) {
	if f, ok := num(v); ok && f != 0 {
		dst.Set(k, f)
	}
}

// putGia: giá được xem -> số khác 0 (0 = chưa nhập: bỏ khoá); bị ẩn theo quyền / người tạo -> hidden(), không gửi số.
func putGia(dst *omap.Map, k string, v any, show bool) {
	if !show {
		dst.Set(k, hidden())
		return
	}
	putNonZero(dst, k, v)
}

// anSet: các khoá đã ẩn theo người tạo (khoá "_an" do module chủ gắn).
func anSet(m *omap.Map) map[string]bool {
	arr := jsval.AsArray(m.Val("_an"))
	if len(arr) == 0 {
		return nil
	}
	out := make(map[string]bool, len(arr))
	for _, x := range arr {
		out[jsval.S(x)] = true
	}
	return out
}

// fit: kết quả quá maxResult byte JSON thì cắt dần các danh sách keys (theo thứ tự) và gắn truncated: true.
func fit(m *omap.Map, keys ...string) *omap.Map {
	size := func() int {
		b, err := omap.Marshal(m)
		if err != nil {
			return 0
		}
		return len(b)
	}
	for _, k := range keys {
		for size() > maxResult {
			arr := jsval.AsArray(m.Val(k))
			if len(arr) == 0 {
				break
			}
			n := len(arr) * 3 / 4
			m.Set(k, arr[:n])
			m.Set("truncated", true)
		}
	}
	return m
}

func (s *Service) denied(ctx context.Context, t *turn, tab, item string) bool {
	return itemOff(ctx, t, tab, item)
}

const noProjTab = "Bạn không có quyền xem tab Dự án"

// ───────────── listProjects / getProject ─────────────

func (s *Service) toolListProjects(ctx context.Context, t *turn, args map[string]any) (any, error) {
	ok, err := canAny(ctx, t, "duan", "dsduan", "dash")
	if err != nil {
		return nil, err
	}
	if !ok || s.projList == nil {
		return errRes(noProjTab), nil
	}
	rows, err := s.projList.GetProjectsFor(ctx, t.a)
	if err != nil {
		return nil, err
	}
	ws, tt := words(argStr(args, "q")), qscore.Normalize(argStr(args, "trangThai"))
	limit := argInt(args, "limit", 20, 1, 30)
	list, total := []any{}, 0
	for _, r := range rows {
		p := jsval.AsMap(r)
		if p == nil || !matchAll(ws, hayOf(p, "maDA", "ten", "khachHang")) {
			continue
		}
		if tt != "" && !strings.Contains(qscore.Normalize(p.Val("trangThai")), tt) {
			continue
		}
		total++
		if len(list) < limit {
			o := omap.New()
			copyStr(o, p, "maDA", "ten", "khachHang", "trangThai")
			putNum(o, "tienDo", p.Val("tienDo"))
			copyStr(o, p, "loaiHinh", "quyMo", "capNhat")
			list = append(list, o)
		}
	}
	return fit(omap.Of("total", float64(total), "projects", list, "truncated", total > len(list)), "projects"), nil
}

// projFields: khoá của getProject (projects/model.go); vat, tienDo là số. Không bao giờ có sdt, diaChi, linkDezon.
var projFields = []string{"maDA", "ten", "khachHang", "trangThai", "tienDo", "vat", "quyMo", "tongDT", "dtBaoGia", "nhuCau", "phanKhuc",
	"loaiHinh", "hienTrang", "kienTrucSu", "studio", "nhaThauThiCong", "namHoanThien", "ghiChu", "ngayTao", "capNhat"}

func (s *Service) toolGetProject(ctx context.Context, t *turn, args map[string]any) (any, error) {
	ok, err := canAny(ctx, t, "duan", "dsduan", "dash")
	if err != nil {
		return nil, err
	}
	if !ok || s.projects == nil {
		return errRes(noProjTab), nil
	}
	code := argStr(args, "projectCode")
	if code == "" {
		return errRes("Thiếu mã dự án"), nil
	}
	p, err := s.projects.GetProjectFor(ctx, t.a, code)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return errRes("Không tìm thấy dự án " + code), nil
	}
	o := omap.New()
	for _, k := range projFields {
		if k == "tienDo" || k == "vat" {
			putNum(o, k, p.Val(k))
		} else {
			o.Set(k, txt(p.Val(k)))
		}
	}
	if p.Val("dungChung") == true {
		o.Set("dungChung", true)
	}
	return o, nil
}

// ───────────── searchProducts / searchWorkItems ─────────────

const noSpTab = "Bạn không có quyền xem tab Danh sách sản phẩm"

func (s *Service) toolSearchProducts(ctx context.Context, t *turn, args map[string]any) (any, error) {
	ok, err := canTab(ctx, t, "sanpham")
	if err != nil {
		return nil, err
	}
	if !ok || s.products == nil {
		return errRes(noSpTab), nil
	}
	dn := s.spDenied(ctx, t)
	f, msg := readSpFilter(map[string]any{
		"hangMuc": args["hangMuc"], "nganh": args["nganh"],
		"thuongHieu": args["thuongHieu"], "ncc": args["ncc"], "trangThaiDuyet": args["trangThaiDuyet"],
	}, dn)
	if msg != "" {
		return errRes(msg), nil
	}
	giaTu, hasGiaTu := num(args["giaTu"])
	giaDen, hasGiaDen := num(args["giaDen"])
	if (hasGiaTu && giaTu < 0) || (hasGiaDen && giaDen < 0) || (hasGiaTu && hasGiaDen && giaTu > giaDen) {
		return errRes("Khoảng giá không hợp lệ"), nil
	}
	hasGia := hasGiaTu || hasGiaDen
	q := parseSpQuery(argStr(args, "q"))
	if f.empty() && !hasGia && len(q.ws) == 0 && len(jsval.AsArray(args["danhMuc"])) == 0 && argStr(args, "danhMuc") == "" {
		return errRes("Thiếu từ khoá tìm"), nil
	}
	pp := pdPrices(ctx, t)
	showBanLe, showCk, showDaiLy := pp.banLe, pp.ck, pp.daiLy
	if hasGia && !showBanLe {
		return errRes("Bạn không có quyền xem giá bán lẻ nên không lọc theo khoảng giá được"), nil
	}
	limit := argInt(args, "limit", maxSpCands, 1, maxSpCands)
	rows, err := s.spRows(ctx, t)
	if err != nil {
		return nil, err
	}
	cats, msg := readCats(args["danhMuc"], rows, dn)
	if msg != "" {
		return errRes(msg), nil
	}
	f.resolve(rows, dn)
	tsOff := itemOff(ctx, t, "sanpham", "thongSo")
	var hits []*spHit
	xet := 0
	for _, r := range rows {
		p := jsval.AsMap(r)
		if p == nil || !t.timDuoc(p) {
			continue
		}
		if !inCats(cats, p) {
			continue
		}
		if ok, _ := f.match(p, dn); !ok {
			continue
		}
		if hasGia {
			an := anSet(p)
			if an["giaBanLe"] {
				continue
			}
			if lv, err := dezonBocLevel(ctx, t, p); err != nil {
				return nil, err
			} else if lv != "price" {
				continue
			}
			le, okLe := num(p.Val("giaBanLe"))
			if !okLe || le <= 0 || (hasGiaTu && le < giaTu) || (hasGiaDen && le > giaDen) {
				continue
			}
		}
		xet++
		h := &spHit{p: p}
		if len(q.ws) > 0 && !q.score(h, dn, tsOff) {
			continue
		}
		hits = append(hits, h)
	}
	hits = q.rank(hits, xet)
	list := []any{}
	for _, h := range hits[:min(limit, len(hits))] {
		p, an := h.p, anSet(h.p)
		o := omap.New()
		put := func(k, v string, n int) {
			if v = clip(v, n); v != "" {
				o.Set(k, v)
			}
		}
		for _, k := range []string{"ma", "ten", "hangMuc", "nhom", "thuongHieu", "ncc", "dvt", "kichThuoc"} {
			if an[k] && !dn[k] {
				o.Set(k, "") // ẩn theo người tạo
			} else if !dn[k] {
				put(k, txt(p.Val(k)), maxStr)
			}
		}
		if !tsOff && !an["mauSac"] {
			put("mauSac", txt(p.Val("mauSac")), maxStr)
		}
		if !dn["moTa"] && !an["moTa"] {
			put("moTa", txt(p.Val("moTa")), maxCandDesc)
		}
		put("maHangMuc", nodeOfMuc(jsval.S(p.Val("muc"))), maxStr)
		put("deMuc", deMucOf(p), maxStr)
		if !dn["daDuyet"] {
			o.Set("daDuyet", p.Val("daDuyet") == true)
		}
		o.Set("khoa", spRef(p))
		putGia(o, "giaBanLe", p.Val("giaBanLe"), showBanLe && !an["giaBanLe"])
		putGia(o, "ckDaiLy", p.Val("ckDaiLy"), showCk && !an["ckDaiLy"] && !an["giaBanLe"])
		putGia(o, "giaDaiLy", p.Val("donGiaVon"), showDaiLy && !an["donGiaVon"])
		list = append(list, o)
		t.addCand(spRef(p), spCard(ctx, t, p, dn, pp, false, 0, 0))
	}
	res := omap.Of("total", float64(len(hits)), "products", list, "truncated", len(hits) > len(list))
	if len(cats) > 0 {
		res.Set("soTrongDanhMuc", float64(xet))
	}
	if t.chiDaDuyet() {
		res.Set("ghiChu", ghiChuDuyet)
	}
	return fit(res, "products"), nil
}

func (s *Service) toolSearchWorkItems(ctx context.Context, t *turn, args map[string]any) (any, error) {
	ok, err := canTab(ctx, t, "sanpham")
	if err != nil {
		return nil, err
	}
	if !ok || s.workItems == nil {
		return errRes(noSpTab), nil
	}
	ws := words(argStr(args, "q"))
	hmArg := argStr(args, "hangMuc")
	hmNode := ""
	if hmArg != "" {
		if code, _ := treeCode(hmArg); code != "" {
			hmNode = code
		} else if code := costHmCode(hmArg); code != "" {
			hmNode = code
		} else {
			hmNode = hmArg
		}
	}
	if len(ws) == 0 && hmNode == "" {
		return errRes("Thiếu từ khoá tìm hoặc hạng mục"), nil
	}
	duyet, okD := argDuyet(argStr(args, "trangThaiDuyet"))
	if !okD {
		return errRes("trangThaiDuyet không hợp lệ (tat_ca | da_duyet | chua_duyet)"), nil
	}
	dn := s.spDenied(ctx, t)
	if duyet != "" && dn["daDuyet"] {
		return errRes("Bạn không có quyền xem trạng thái duyệt"), nil
	}
	limit := argInt(args, "limit", 10, 1, 20)
	rows, err := s.workItems.CtListFor(ctx, t.a)
	if err != nil {
		return nil, err
	}
	showDg := !s.denied(ctx, t, "sanpham", "ptDg")
	showDgnt := !t.hid.pt && !s.denied(ctx, t, "sanpham", "ptDgnt")
	list, total := []any{}, 0
	for _, r := range rows {
		c := jsval.AsMap(r)
		if c == nil {
			continue
		}
		node := ctNodeOf(c)
		if hmNode != "" {
			if code, _ := treeCode(hmNode); code != "" {
				if !inNode(node, code) {
					continue
				}
			} else if !strings.Contains(hayOf(c, "hangMuc", "deMuc", "maNhom"), qscore.Normalize(hmNode)) {
				continue
			}
		}
		if len(ws) > 0 && !matchAll(ws, hayOf(c, "ten", "maNhom", "hangMuc", "deMuc", "ncc", "maSP", "thongSo")) {
			continue
		}
		an := anSet(c)
		if duyet != "" {
			if an["daDuyet"] {
				continue
			}
			isApp := c.Val("daDuyet") == true
			if (duyet == "da" && !isApp) || (duyet == "chua" && isApp) {
				continue
			}
		}
		total++
		if len(list) >= limit {
			continue
		}
		o := omap.Of("id", jsval.ToString(c.Val("id")), "maHangMuc", node, "deMuc", node+" "+costNodeName(node))
		copyStr(o, c, "ten", "maNhom", "hangMuc", "deMuc", "dvt", "ncc", "maSP", "thongSo", "phamVi")
		o.Set("ghiChu", txt(c.Val("gc")))
		if !dn["daDuyet"] && !an["daDuyet"] {
			o.Set("daDuyet", c.Val("daDuyet") == true)
		}
		putGia(o, "dg", c.Val("dg"), showDg && !an["dg"])
		putGia(o, "dgnt", c.Val("dgnt"), showDgnt && !an["dgnt"])
		list = append(list, o)
		t.addSearchCard(ctCard(ctx, t, c, showDg))
	}
	return fit(omap.Of("total", float64(total), "workItems", list, "truncated", total > len(list)), "workItems"), nil
}
