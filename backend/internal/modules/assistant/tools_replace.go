package assistant

// Công cụ so sánh & đề xuất THAY THẾ sản phẩm cho Dezbot:
//   - compareProducts: ghép rõ cặp SP bị thay thế (vaiTro: "hienTai") và 1-4 SP đề xuất thay thế (vaiTro: "thayThe") kèm lý do;
//     ưu tiên hiển thị hơn detailCards/searchCards để thẻ SP cũ A không lấn át SP mới B.
//   - proposeReplaceProduct: gộp thành MỘT thẻ đề xuất thay thế (boc.thayThe) thay vì tách 2 thẻ Xoá A + Thêm B rời rạc.
//     Tuyệt đối không đặt trường giá vào thucThi / moi (giao diện tự đọc giá sống từ S.lines / S.products).

import (
	"context"
	"math"
	"slices"
	"strings"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	maxCompareAlts = 4
	maxReplaceLyDo = 180
)

func init() {
	register(toolSpec{
		Name: "compareProducts",
		Tabs: append([]string{"sanpham"}, bocTabs...),
		Desc: "Hiển thị thẻ so sánh trực quan giữa 1 sản phẩm hiện tại (bị thay thế) và 1-4 sản phẩm thay thế đề xuất (kèm lý do). " +
			"Dùng khi người dùng hỏi tìm / gợi ý / so sánh sản phẩm tốt hơn thay cho sản phẩm A (chưa yêu cầu thay trong dự án).",
		Params: obj([]string{"hienTai", "thayThe"}, map[string]*gemini.Schema{
			"hienTai": str("Khoá sp:..., mã SP hoặc tên SP hiện tại (bị thay thế)"),
			"thayThe": {
				Type:        gemini.TypeArray,
				Description: "1-4 sản phẩm đề xuất thay thế",
				Items: obj([]string{"ma"}, map[string]*gemini.Schema{
					"ma":   str("Khoá sp:..., mã SP hoặc tên SP thay thế"),
					"lyDo": str("Lý do ngắn gọn SP này tốt hơn / phù hợp thay thế (<= 180 ký tự)"),
				}),
			},
		}),
		Run: compareProductsRun,
	})

	register(toolSpec{
		Name:       "proposeReplaceProduct",
		Tabs:       bocTabs,
		Act:        "create",
		ActTabs:    []string{"boc", "export", "muahang", "duan"},
		LineTabAct: true,
		Desc: "ĐỀ XUẤT (chưa ghi) thay thế 1 hoặc nhiều dòng bóc tách sản phẩm A bằng sản phẩm B đã duyệt trong dự án đang mở " +
			"(hiển thị MỘT thẻ so sánh Bị thay thế -> Thay thế mới, thay vì 2 thẻ Xoá + Thêm rời). " +
			"Chọn dòng cũ theo stt / lineIds / bộ lọc; chọn SP mới bằng maMoi (ưu tiên khoá sp:...). Chỉ dùng khi người dùng yêu cầu rõ.",
		Params: obj([]string{"maMoi"}, bocSelParams(map[string]*gemini.Schema{
			"maMoi":   str("Khoá sp:..., mã SP hoặc tên SP thay thế mới (phải đã duyệt)"),
			"soLuong": {Type: gemini.TypeNumber, Description: "Số lượng mới (tuỳ chọn; bỏ trống = giữ nguyên số lượng dòng cũ)"},
			"lyDo":    str("Lý do ngắn gọn chọn SP thay thế này (<= 180 ký tự)"),
		})),
		Run: proposeReplaceProductRun,
	})
}

func spBriefForModel(ctx context.Context, t *turn, p *omap.Map, dn spDeny, pp pdPrice) *omap.Map {
	an := anSet(p)
	o := omap.New()
	for _, k := range []string{"ma", "ten", "thuongHieu", "hangMuc", "dvt"} {
		if !dn[k] && !an[k] {
			if v := txt(p.Val(k)); v != "" {
				o.Set(k, v)
			}
		}
	}
	if d := deMucOf(p); d != "" {
		o.Set("deMuc", d)
	}
	if !dn["daDuyet"] && !an["daDuyet"] {
		o.Set("daDuyet", p.Val("daDuyet") == true)
	}
	o.Set("khoa", spRef(p))
	putGia(o, "giaBanLe", p.Val("giaBanLe"), pp.banLe && !an["giaBanLe"])
	putGia(o, "ckDaiLy", p.Val("ckDaiLy"), pp.ck && !an["ckDaiLy"] && !an["giaBanLe"])
	putGia(o, "giaDaiLy", p.Val("donGiaVon"), pp.daiLy && !an["donGiaVon"])
	return o
}

func compareProductsRun(ctx context.Context, t *turn, args map[string]any) (any, error) {
	if t.s.products == nil {
		return errRes("Chưa có dữ liệu sản phẩm"), nil
	}
	qOld := argStr(args, "hienTai")
	if qOld == "" {
		return errRes("Thiếu sản phẩm hiện tại (hienTai)"), nil
	}
	rawAlts := jsval.AsArray(args["thayThe"])
	if len(rawAlts) == 0 {
		return errRes("Thiếu danh sách sản phẩm thay thế (thayThe)"), nil
	}
	rows, err := t.s.spRows(ctx, t)
	if err != nil {
		return nil, err
	}
	dn := t.s.spDenied(ctx, t)
	pp := pdPrices(ctx, t)

	foundOld := pdFind(rows, qOld, dn)
	if len(foundOld) == 0 {
		return errRes("Không tìm thấy sản phẩm hiện tại " + clean(qOld, 64)), nil
	}
	if len(foundOld) > 1 {
		var amb []string
		for i, x := range foundOld {
			if i == 8 {
				break
			}
			amb = append(amb, spPickInfo(x, dn))
		}
		return spAmb(errRes("Sản phẩm hiện tại khớp nhiều biến thể: chọn đúng khoá sp:..."), amb), nil
	}
	pOld := foundOld[0]
	oldKey := spKeyOf(pOld)
	oldCard := spCard(ctx, t, pOld, dn, pp, false, 0, 0)
	if oldCard == nil {
		return errRes("Sản phẩm hiện tại không có khoá hợp lệ"), nil
	}
	oldCard.Set("vaiTro", "hienTai")

	cards := []*omap.Map{oldCard}
	seen := map[string]bool{oldKey: true}
	altModel := make([]any, 0, maxCompareAlts)
	var warns []string

	for _, x := range rawAlts {
		if len(altModel) >= maxCompareAlts {
			break
		}
		var qAlt, lyDo string
		if am := asAnyMap(x); am != nil {
			qAlt = argStr(am, "ma")
			lyDo = redactFree(clean(argStr(am, "lyDo"), maxReplaceLyDo))
		} else {
			qAlt = clean(jsval.S(x), maxStr)
		}
		if qAlt == "" {
			continue
		}
		foundAlt := pdFind(rows, qAlt, dn)
		if len(foundAlt) == 0 {
			warns = append(warns, "Không tìm thấy SP thay thế: "+clean(qAlt, 64))
			continue
		}
		i := slices.IndexFunc(foundAlt, t.timDuoc)
		if i < 0 {
			warns = append(warns, "SP thay thế chưa được duyệt nên không đưa vào bóc tách được: "+clean(qAlt, 64))
			continue
		}
		pAlt := foundAlt[i]
		altKey := spKeyOf(pAlt)
		if altKey == "" || seen[altKey] {
			continue
		}
		seen[altKey] = true
		c := spCard(ctx, t, pAlt, dn, pp, false, 0, 0)
		if c == nil {
			continue
		}
		c.Set("vaiTro", "thayThe")
		c.Set("thuTu", float64(len(altModel)+1))
		if lyDo != "" {
			c.Set("lyDo", lyDo)
		}
		cards = append(cards, c)

		m := spBriefForModel(ctx, t, pAlt, dn, pp)
		if lyDo != "" {
			m.Set("lyDo", lyDo)
		}
		altModel = append(altModel, m)
	}
	if len(altModel) == 0 {
		return errRes("Không tìm thấy sản phẩm thay thế hợp lệ nào"), nil
	}
	t.setCompareCards(cards)

	res := omap.Of("hienTai", spBriefForModel(ctx, t, pOld, dn, pp), "thayThe", altModel)
	if len(warns) > 0 {
		cb := make([]any, len(warns))
		for i, w := range warns {
			cb[i] = w
		}
		res.Set("canhBao", cb)
	}
	return res, nil
}

// findOldProdKey: tìm khoá SP (spKeyOf) tương ứng với dòng bóc tách cũ (ưu tiên extra.spId, sau đó mã SP).
func findOldProdKey(rows []any, l *omap.Map) string {
	spID := strings.TrimSpace(jsval.S(jsval.GetPath(l, "extra", "spId")))
	maSP := strings.TrimSpace(jsval.S(l.Val("maSP")))
	if spID != "" {
		for _, r := range rows {
			if p := jsval.AsMap(r); p != nil && jsval.ToString(p.Val("recordId")) == spID {
				return spKeyOf(p)
			}
		}
	}
	if maSP != "" {
		for _, r := range rows {
			if p := jsval.AsMap(r); p != nil && strings.EqualFold(strings.TrimSpace(jsval.S(p.Val("ma"))), maSP) {
				return spKeyOf(p)
			}
		}
	}
	return ""
}

func proposeReplaceProductRun(ctx context.Context, t *turn, args map[string]any) (any, error) {
	// 1. Kiểm dự án đang mở TRƯỚC khi đọc linesOf (TestPrivacyUnknownProjectNoChildRead)
	code, msg, err := bocOpen(ctx, t, args)
	if err != nil || msg != "" {
		return errRes(msg), err
	}
	// 2. Cần cả quyền thêm dòng mới và xoá dòng cũ
	tabCreate := lineTab(t, "create")
	tabDelete := lineTab(t, "delete")
	if msg, err := needAct(ctx, t, "create", tabCreate); err != nil || msg != "" {
		return errRes(msg), err
	}
	if msg, err := needAct(ctx, t, "delete", tabDelete); err != nil || msg != "" {
		return errRes(msg), err
	}
	if t.s.products == nil {
		return errRes("Chưa có dữ liệu sản phẩm"), nil
	}
	maMoi := argStr(args, "maMoi")
	if maMoi == "" {
		return errRes("Thiếu sản phẩm thay thế mới (maMoi)"), nil
	}
	var overrideSL float64
	hasSL := false
	if v, ok := args["soLuong"]; ok && v != nil {
		n, ok := num(v)
		if !ok || math.IsNaN(n) || math.IsInf(n, 0) || n <= 0 {
			return errRes("Số lượng mới không hợp lệ (phải lớn hơn 0)"), nil
		}
		overrideSL = math.Round(n*10000) / 10000
		hasSL = true
	}
	lyDo := redactFree(clean(argStr(args, "lyDo"), maxReplaceLyDo))

	// 3. Chọn dòng cũ A
	oldRows, warn, msg, err := bocPick(ctx, t, code, tabDelete, args)
	if err != nil || msg != "" {
		return errRes(msg), err
	}
	// 4. Tìm SP mới B
	rows, err := t.s.spRows(ctx, t)
	if err != nil {
		return nil, err
	}
	dn := t.s.spDenied(ctx, t)
	found := pdFind(rows, maMoi, dn)
	switch {
	case len(found) == 0:
		return errRes("Không tìm thấy sản phẩm thay thế " + clean(maMoi, 64)), nil
	case len(found) > 1:
		var amb []string
		for i, x := range found {
			if i == 8 {
				break
			}
			amb = append(amb, spPickInfo(x, dn))
		}
		return spAmb(errRes("Có "+jsval.ToString(float64(len(found)))+" sản phẩm thay thế khớp: chọn đúng biến thể theo khoá sp:..."), amb), nil
	}
	spNew := found[0]
	if spNew.Val("daDuyet") != true {
		return errRes("Sản phẩm thay thế chưa được duyệt — không đưa vào bóc tách được"), nil
	}
	lv, err := dezonBocLevel(ctx, t, spNew)
	if err != nil {
		return nil, err
	}
	if lv == "hidden" {
		return errRes("Bạn không có quyền dùng sản phẩm kho chung này trong Bóc tách"), nil
	}
	nodeNew := nodeOfMuc(jsval.S(spNew.Val("muc")))
	cr, err := bocCats(ctx, t, tabCreate)
	if err != nil {
		return nil, err
	}
	if nodeNew != "" && cr != nil && cr.Hidden(tabCreate, nodeNew) {
		return errRes("Bạn không có quyền ở hạng mục " + treeName(nodeNew) + " (QS > " + tabLabels[tabCreate] + ")"), nil
	}

	anNew := anSet(spNew)
	maNew := jsval.S(spNew.Val("ma"))
	if dn["ma"] || anNew["ma"] {
		maNew = ""
	}
	tenNew := jsval.S(spNew.Val("ten"))
	thNew := jsval.S(spNew.Val("thuongHieu"))
	if dn["thuongHieu"] || anNew["thuongHieu"] {
		thNew = ""
	}
	dvtNew := jsval.S(spNew.Val("dvt"))
	if dn["dvt"] || anNew["dvt"] {
		dvtNew = ""
	}
	specsNew := make([]any, 0, maxCardSpecs)
	if !itemOff(ctx, t, "sanpham", "thongSo") {
		for _, k := range []string{"congSuat", "nhietDo", "gocChieu", "kichThuocVS", "mauSac", "baoHanh"} {
			if len(specsNew) >= maxCardSpecs {
				break
			}
			src := k
			if src == "kichThuocVS" && strings.TrimSpace(jsval.S(spNew.Val(src))) == "" {
				src = "size"
			}
			if anNew[src] || (src == "kichThuocVS" && anNew["size"]) {
				continue
			}
			if v := strings.Join(strings.Fields(jsval.S(spNew.Val(src))), " "); v != "" {
				specsNew = append(specsNew, clip(v, maxAttr))
			}
		}
	}

	p := newProposal("boc", "thayThe", "")
	for _, w := range warn {
		p.warn(w)
	}
	items := make([]any, 0, len(oldRows))
	firstTenCu := ""

	for _, l := range oldRows {
		ma := bocMa(l)
		if len(anSet(l)) > 0 {
			p.warn(ma + " bị ẩn giá theo người tạo nên không thay thế được")
			continue
		}
		tenCu := jsval.S(l.Val("ten"))
		if firstTenCu == "" {
			firstTenCu = tenCu
		}
		slCu, _ := num(l.Val("soLuong"))
		slMoi := slCu
		if hasSL {
			slMoi = overrideSL
		} else if slMoi <= 0 {
			slMoi = 1
		}
		nhomCu := jsval.S(l.Val("nhom"))
		nhomMoi := nodeNew
		if nhomMoi == "" {
			nhomMoi = nhomCu
		}
		p.target(tenCu, ma, bocAttrs(ctx, t, tabDelete, l)...)
		p.change(ma, "sanPham", "Sản phẩm", tenCu, tenNew)
		if slMoi != slCu {
			p.change(ma, "soLuong", "Số lượng", slCu, slMoi)
		}
		items = append(items, p.item(omap.Of(
			"lineId", jsval.S(l.Val("lineId")),
			"stt", jsval.Num0(l.Val("stt")),
			"tenCu", tenCu,
			"maCu", jsval.S(l.Val("maSP")),
			"spKeyCu", findOldProdKey(rows, l),
			"thuongHieuCu", jsval.S(l.Val("thuongHieu")),
			"dvtCu", jsval.S(l.Val("dvt")),
			"soLuongCu", slCu,
			"soLuongMoi", slMoi,
			"tang", jsval.S(l.Val("tang")),
			"khuVuc", jsval.S(l.Val("khuVuc")),
			"ghiChu", jsval.S(l.Val("ghiChu")),
			"nhomCu", nhomCu,
			"nhomMoi", nhomMoi,
		)))
	}
	if len(items) == 0 {
		return errRes("Không có dòng nào thay thế được" + bocWhy(p)), nil
	}
	if len(items) == 1 {
		p.tieuDe = "Thay thế " + clip(firstTenCu, 50) + " bằng " + clip(tenNew, 50)
	} else {
		p.tieuDe = "Thay thế " + jsval.ToString(float64(len(items))) + " dòng bằng " + clip(tenNew, 60)
	}

	// moi là object (KHÔNG phải mảng) để tidsOK() và splitIds() vẫn hợp lệ; TUYỆT ĐỐI không chứa trường giá.
	moi := omap.Of(
		"key", spKeyOf(spNew),
		"recordId", jsval.ToString(spNew.Val("recordId")),
		"ma", maNew,
		"ten", tenNew,
		"thuongHieu", thNew,
		"dvt", dvtNew,
		"nhom", nodeNew,
		"daDuyet", spNew.Val("daDuyet") == true,
		"thongSo", specsNew,
	)
	ex := omap.Of("maDA", code, "lyDo", lyDo, "moi", moi, "items", items)
	return t.offer(p.exec(ex))
}
