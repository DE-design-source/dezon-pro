package assistant

// Công cụ CHỈ ĐỌC của tab Nhập dữ liệu: importDraft = danh sách chờ lưu của chính người hỏi (GET /import-drafts, ImportDraftViewer).
// Giá trong danh sách là số người hỏi tự gõ, module chủ CHƯA cắt theo quyền: tự áp nhóm giaNCC (giá bán lẻ), von (chiết khấu, giá
// đại lý) và mục nhỏ giaBanLe / ckDaiLy / giaDaiLy của tab import. Không gửi ảnh, không gửi dữ liệu thô của dòng.

import (
	"context"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

func init() {
	register(toolSpec{Name: "importDraft", Tabs: []string{"import"}, Show: []string{"import"},
		Desc: "Danh sách sản phẩm đang CHỜ LƯU của chính người hỏi ở tab Nhập dữ liệu (chưa vào Database): tên, mã, thương hiệu, " +
			"ngành, nhập tay hay từ file, biến thể, combo, dự án sẽ ghi danh, giá theo quyền, lỗi lần lưu trước.",
		Params: obj(nil, map[string]*gemini.Schema{"q": str("Lọc theo tên / mã / thương hiệu (tuỳ chọn)"), "limit": integer("Số dòng, mặc định 20")}),
		Run:    impRun})
}

// impNum: số của dòng chờ theo các khoá (nhãn ở data, rồi khoá của prod); không có -> 0.
func impNum(it *omap.Map, keys ...string) float64 {
	for _, src := range []*omap.Map{jsval.AsMap(it.Val("data")), jsval.AsMap(it.Val("prod"))} {
		if src == nil {
			continue
		}
		for _, k := range keys {
			if v, ok := src.Get(k); ok && jsval.S(v) != "" {
				if n := qscore.ToNumber(v); n != 0 {
					return n
				}
			}
		}
	}
	return 0
}

func impRun(ctx context.Context, t *turn, args map[string]any) (any, error) {
	if t.s.importDrafts == nil {
		return errRes("Chưa có dữ liệu nhập"), nil
	}
	d, err := t.s.importDrafts.GetImportDraft(ctx, t.a)
	if err != nil {
		return nil, err
	}
	showLe := !t.hid.gia && !itemOff(ctx, t, "import", "giaBanLe")
	// giá đại lý + % CK suy ra giá bán lẻ: giá bán lẻ bị ẩn thì không gửi % CK
	showCk := showLe && !t.hid.von && !itemOff(ctx, t, "import", "ckDaiLy")
	showDl := !t.hid.von && !itemOff(ctx, t, "import", "giaDaiLy")
	comboOn, btOn := !itemOff(ctx, t, "import", "combo"), !itemOff(ctx, t, "import", "variants")
	ws := words(argStr(args, "q"))
	list := []any{}
	nForm, nFile, nLoi := 0, 0, 0
	for _, r := range jsval.AsArray(d.Val("items")) {
		it := jsval.AsMap(r)
		if it == nil || (len(ws) > 0 && !matchAll(ws, hayOf(it, "ten", "ma", "thuongHieu", "ncc"))) {
			continue
		}
		o := whitelist(it, "ten", "ma", "thuongHieu", "ncc", "nganh")
		if jsval.S(it.Val("kind")) == "file" {
			o.Set("nguon", "Nhập từ file")
			nFile++
		} else {
			o.Set("nguon", "Nhập tay")
			nForm++
		}
		if bt := txt(it.Val("bienThe")); bt != "" && btOn {
			o.Set("bienThe", bt)
		}
		if cb := jsval.AsArray(it.Val("combo")); len(cb) > 0 && comboOn {
			o.Set("soSpDiKem", float64(len(cb)))
		}
		if g := jsval.AsMap(it.Val("ghi")); g != nil {
			ds := []any{}
			for _, m := range jsval.AsArray(g.Val("maDAs")) {
				ds = append(ds, clean(jsval.S(m), 40))
			}
			if len(ds) > 0 {
				o.Set("ghiDanhDuAn", ds)
				putNum(o, "soLuongGhiDanh", g.Val("qty"))
			}
		}
		le := impNum(it, "GIÁ BÁN LẺ", "giaBanLe", "gia_ban_le")
		ck := impNum(it, "CHIẾT KHẤU ĐẠI LÝ (%)", "ckDaiLy", "ck_dai_ly_pct")
		impPut(o, "giaBanLe", le, showLe)
		impPut(o, "ckDaiLy", ck, showCk)
		if le > 0 {
			impPut(o, "giaDaiLy", qscore.Round0(le*(1-ck/100)), showDl && showCk && showLe)
		} else if !showDl {
			o.Set("giaDaiLy", hidden())
		}
		if e := txt(it.Val("loi")); e != "" {
			o.Set("loiLanLuuTruoc", e)
			nLoi++
		}
		list = append(list, o)
	}
	res := fitRows("dong", list, argInt(args, "limit", 20, 1, maxRows))
	res.Set("nhapTay", float64(nForm)).Set("tuFile", float64(nFile)).Set("coLoi", float64(nLoi))
	if at := txt(d.Val("updatedAt")); at != "" {
		res.Set("capNhat", at)
	}
	res.Set("ghiChu", "Danh sách chờ chưa lưu vào Database; bấm \"Thêm sản phẩm\" ở tab Nhập dữ liệu để lưu")
	return res, nil
}

// impPut: số > 0 -> số; bị ẩn -> hidden(); chưa nhập (0) -> bỏ khoá.
func impPut(o *omap.Map, k string, v float64, show bool) {
	if !show {
		o.Set(k, hidden())
	} else if v > 0 {
		o.Set(k, v)
	}
}
