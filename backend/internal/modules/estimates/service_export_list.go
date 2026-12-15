package estimates

import (
	"context"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

/*** ===== XUẤT EXCEL THƯ VIỆN CÔNG TÁC (chỉ bản Go, POST /api/v1/work-items/export) =====
Đủ cột như bảng Phần thô của Danh sách sản phẩm (products/pt/ptModel.js PT_COLS). Tiêu đề khớp ctImportCols / ctImportAlias
nên file nhập lại được qua POST /work-items/import/parse; cột tính ra (Đơn giá sau CK, Markup, Margin, Lợi nhuận) bị bộ đọc bỏ qua.
Route gốc POST /export/cong-tac (11 cột, golden đối chiếu Node) giữ nguyên.
Dòng có id = công tác trong database: máy chủ đọc lại qua CtListFor (lọc theo công ty, cắt giá như đường đọc), bỏ giá trị client gửi;
id không thuộc công ty -> bỏ dòng. Dòng không id = công tác dựng sẵn của giao diện (PT_TEMPLATE + giá sửa tay trong máy): lấy giá trị
client gửi. Cột giá bị ẩn theo quyền thì không có trong file, với mọi dòng; ô bị ẩn theo người tạo của công tác để trống (cxBoAn). */

// Nhóm quyền của cột: von = phía giá vốn (nhóm số "pt", mục ptDgnt), ban = phía giá bán (mục ptDg), ln = cần cả hai
// (như PT_HIDE của giao diện).
const (
	cxTuDo = iota
	cxVon
	cxBan
	cxLN
)

// Kiểu ô.
const (
	cxChu  = iota
	cxGiua // chữ căn giữa
	cxTien // #,##0
	cxSo   // #,##0.##
)

type cxCol struct {
	key, header string
	width       float64
	kieu, nhom  int
}

// cxCols: thứ tự như bảng (STT, Mã SP, Dòng SP, Tên, Mô tả, NCC, ĐVT, KL, giá..., Ghi chú, Loại báo giá, ...) rồi các cột
// để nhập lại đủ (Cách tính, Hình ảnh, Thông số kỹ thuật nguyên văn).
var cxCols = []cxCol{
	{"stt", "STT", 6, cxGiua, cxTuDo},
	{"maSP", "Mã sản phẩm", 16, cxChu, cxTuDo},
	{"hangMuc", "Dòng sản phẩm", 26, cxChu, cxTuDo},
	{"ten", "Tên sản phẩm", 40, cxChu, cxTuDo},
	{"moTa", "Mô tả", 50, cxChu, cxTuDo},
	{"ncc", "Nhà cung cấp / nhà thầu", 22, cxChu, cxTuDo},
	{"dvt", "Đơn vị tính", 10, cxGiua, cxTuDo},
	{"kl", "Khối lượng", 12, cxSo, cxTuDo},
	{"giaNCC", "Giá cost nhà thầu", 16, cxTien, cxVon},
	{"ckNT", "Chiết khấu của nhà thầu (%)", 14, cxSo, cxVon},
	{"dgnt", "Giá đại lý (giá Dezon)", 16, cxTien, cxVon},
	{"mkPct", "Lợi nhuận/giá vốn mục tiêu (%)", 16, cxSo, cxVon},
	{"dg", "Đơn giá (Dezon)", 16, cxTien, cxBan},
	{"ckKH", "Chiết khấu cho khách hàng (%)", 14, cxSo, cxBan},
	{"dgCK", "Đơn giá (sau chiết khấu)", 16, cxTien, cxBan},
	{"markup", "LN sau CK/giá vốn - Markup (%)", 16, cxSo, cxLN},
	{"margin", "LN sau CK/giá bán - Margin (%)", 16, cxSo, cxLN},
	{"lnvnd", "Lợi nhuận (VND)", 16, cxTien, cxLN},
	{"gc", "Ghi chú", 36, cxChu, cxTuDo},
	{"loai", "Loại báo giá", 20, cxChu, cxTuDo},
	{"mode", "Cách tính", 22, cxChu, cxTuDo},
	{"maNhom", "Số hạng mục", 10, cxGiua, cxTuDo},
	{"dt", "Diện tích", 12, cxSo, cxTuDo},
	{"hs", "Hệ số", 9, cxSo, cxTuDo},
	{"thuTu", "Thứ tự", 9, cxSo, cxTuDo},
	{"phamVi", "Phạm vi ứng dụng", 36, cxChu, cxTuDo},
	{"hinhAnh", "Hình ảnh", 30, cxChu, cxTuDo},
	{"thongSo", "Thông số kỹ thuật", 50, cxChu, cxTuDo},
}

// cxAn: cột giá bị ẩn với a. von: nhóm số "pt" bị ẩn (anPT, lỗi đọc quyền trả lỗi) hoặc bỏ quyền xem mục ptDgnt;
// ban: bỏ quyền xem mục ptDg (tab Danh sách sản phẩm).
func (s *Service) cxAn(ctx context.Context, a *actor.Actor) (von, ban bool, err error) {
	if von, err = s.anPT(ctx, a); err != nil {
		return false, false, err
	}
	if s.access == nil || a == nil {
		return von, false, nil
	}
	von = von || s.itemDenied(ctx, a, "sanpham", "ptDgnt", "view")
	ban = s.itemDenied(ctx, a, "sanpham", "ptDg", "view")
	return von, ban, nil
}

// cxMoTa = ptMoTaHien_(ptMoTaTu_(thongSo)) của giao diện: các việc của Thông số kỹ thuật (bỏ dòng "## ..."), đánh số "1. ".
func cxMoTa(ts string) string {
	var out []string
	for _, l := range strings.Split(ts, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "##") {
			continue
		}
		out = append(out, strconv.Itoa(len(out)+1)+". "+l)
	}
	return strings.Join(out, "\n")
}

// cxNhan: mã -> nhãn của file mẫu (ctImportLoai / ctImportMode); mã lạ giữ nguyên.
func cxNhan(pairs [][2]string, ma string) string {
	for _, p := range pairs {
		if p[1] == ma {
			return p[0]
		}
	}
	return ma
}

// cxSoOrNil: ô số - trống ("" / null) -> nil, còn lại qscore.N (giữ số 0).
func cxSoOrNil(v any) any {
	if jsval.IsNullish(v) || jsval.StrictEquals(v, "") {
		return nil
	}
	return qscore.N(v)
}

// cxGia: giá - 0 / trống -> nil.
func cxGia(v any) any {
	if f := qscore.N(v); f != 0 {
		return f
	}
	return nil
}

func cxR2(x float64) float64 { return jsval.Round(x*100) / 100 }

// cxVals: giá trị các ô của 1 công tác (khoá như ctToObj). Giá tính theo ptGia_ của giao diện, chỉ dòng kiểu "item":
// Đơn giá sau CK = round(dg × (1 − ckKH%)); lợi nhuận = Đơn giá sau CK − dgnt. %LN/giá vốn mục tiêu chỉ ghi số đã lưu (NULL
// để trống): số suy ra từ dg và dgnt có thể âm (dg < dgnt) làm file nhập lại báo lỗi. Thông số kỹ thuật ghi nguyên văn
// (có dòng "## ...") để nhập lại không mất tiêu đề nhóm; "Mô tả" chỉ là bản đọc của người xem.
func cxVals(m *omap.Map, stt int) map[string]any {
	g := m.Val
	mode := sOr(g("mode"), "item")
	v := map[string]any{
		"stt": float64(stt), "maSP": jsval.Trim(jsval.S(g("maSP"))), "hangMuc": sOr(g("hangMuc"), "CHƯA PHÂN NHÓM"),
		"ten": jsval.S(g("ten")), "moTa": cxMoTa(jsval.S(g("thongSo"))), "ncc": jsval.S(g("ncc")), "dvt": jsval.S(g("dvt")),
		"kl": cxSoOrNil(g("kl")), "giaNCC": cxSoOrNil(g("giaNCC")), "ckNT": cxSoOrNil(g("ckNT")), "dgnt": cxGia(g("dgnt")),
		"mkPct": cxSoOrNil(g("mkPct")), "dg": cxGia(g("dg")), "ckKH": cxSoOrNil(g("ckKH")),
		"gc": jsval.S(g("gc")), "loai": cxNhan(ctImportLoai, sOr(g("loai"), "kt_chitiet")), "mode": cxNhan(ctImportMode, mode),
		"maNhom": jsval.S(g("maNhom")), "dt": cxSoOrNil(g("dt")), "hs": cxSoOrNil(g("hs")), "thuTu": cxSoOrNil(g("thuTu")),
		"phamVi": jsval.S(g("phamVi")), "hinhAnh": jsval.S(g("hinhAnh")), "thongSo": jsval.S(g("thongSo")),
	}
	if mode != "item" {
		return v
	}
	dg, nt := qscore.N(g("dg")), qscore.N(g("dgnt"))
	if dg == 0 {
		return v
	}
	ck := jsval.Round(dg * (1 - qscore.N(g("ckKH"))/100))
	v["dgCK"] = ck
	if nt != 0 && ck != 0 {
		ln := ck - nt
		v["lnvnd"], v["markup"], v["margin"] = ln, cxR2(ln/nt*100), cxR2(ln/ck*100)
	}
	return v
}

// ExportWorkItemsXlsx: file Excel các công tác đang xem / đã chọn ở Danh sách sản phẩm (Phần thô), đúng thứ tự client gửi.
// rows: [{id}] (công tác database) hoặc object công tác dựng sẵn (khoá như ctSave). Tối đa exportMaxRows dòng (cắt bớt như
// /export/cong-tac). Không còn dòng nào -> 400.
func (s *Service) ExportWorkItemsXlsx(ctx context.Context, a *actor.Actor, rows []any) (*ExportResult, error) {
	if len(rows) > exportMaxRows {
		rows = rows[:exportMaxRows]
	}
	khong := apperr.BadRequest("Không có dòng nào để xuất")
	if len(rows) == 0 {
		return nil, khong
	}
	anVon, anBan, err := s.cxAn(ctx, a)
	if err != nil {
		return nil, err
	}
	var byID map[string]*omap.Map
	list := make([]*omap.Map, 0, len(rows))
	for _, r := range rows {
		m := jsval.AsMap(r)
		if m == nil {
			continue
		}
		id := jsval.S(m.Val("id"))
		if id == "" {
			list = append(list, m)
			continue
		}
		if byID == nil {
			all, err := s.CtListFor(ctx, a)
			if err != nil {
				return nil, err
			}
			byID = make(map[string]*omap.Map, len(all))
			for _, c := range all {
				if cm := jsval.AsMap(c); cm != nil {
					byID[jsval.S(cm.Val("id"))] = cm
				}
			}
		}
		if c := byID[id]; c != nil {
			list = append(list, c)
		}
	}
	if len(list) == 0 {
		return nil, khong
	}
	cols := make([]cxCol, 0, len(cxCols))
	for _, c := range cxCols {
		if (c.nhom == cxVon || c.nhom == cxLN) && anVon || (c.nhom == cxBan || c.nhom == cxLN) && anBan {
			continue
		}
		cols = append(cols, c)
	}
	buf, err := cxBuild(cols, list)
	if err != nil {
		return nil, err
	}
	return &ExportResult{Buf: buf, Count: len(list), Name: exportName}, nil
}

// cxBoAn: ô của khoá bị ẩn theo chủ ("_an" do CtListFor gắn) để trống, kèm ô tính ra từ khoá đó.
func cxBoAn(v map[string]any, m *omap.Map) {
	for _, x := range jsval.AsArray(m.Val("_an")) {
		k := jsval.S(x)
		delete(v, k)
		switch k {
		case "dg", "ckKH":
			delete(v, "dgCK")
			fallthrough
		case "dgnt":
			delete(v, "markup")
			delete(v, "margin")
			delete(v, "lnvnd")
		case "thongSo":
			delete(v, "moTa")
		}
	}
}

// cxBuild: dựng file - dòng tiêu đề nền navy chữ trắng, cố định dòng đầu, lọc tự động; ô trống không ghi.
func cxBuild(cols []cxCol, list []*omap.Map) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	if err := f.SetSheetName("Sheet1", exportSheet); err != nil {
		return nil, err
	}
	if err := f.SetPanes(exportSheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}); err != nil {
		return nil, err
	}
	top := excelize.Alignment{Vertical: "top", WrapText: true}
	giua := excelize.Alignment{Vertical: "top", Horizontal: "center"}
	so := "#,##0.##"
	defs := []*excelize.Style{
		{Font: &excelize.Font{Bold: true, Color: "FFFFFF", Size: 11, Family: "Calibri"}, Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "center", WrapText: true},
			Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"14304F"}}},
		{Alignment: &top},                    // cxChu
		{Alignment: &giua},                   // cxGiua
		{Alignment: &top, NumFmt: 3},         // cxTien "#,##0"
		{Alignment: &top, CustomNumFmt: &so}, // cxSo
	}
	st := make([]int, len(defs))
	for i, d := range defs {
		var err error
		if st[i], err = f.NewStyle(d); err != nil {
			return nil, err
		}
	}
	name := make([]string, len(cols))
	for i, c := range cols {
		name[i], _ = excelize.ColumnNumberToName(i + 1)
		if err := f.SetColWidth(exportSheet, name[i], name[i], c.width); err != nil {
			return nil, err
		}
		if err := f.SetCellStr(exportSheet, name[i]+"1", c.header); err != nil {
			return nil, err
		}
	}
	last := name[len(name)-1]
	if err := f.SetRowHeight(exportSheet, 1, 45); err != nil {
		return nil, err
	}
	if err := f.SetCellStyle(exportSheet, "A1", last+"1", st[0]); err != nil {
		return nil, err
	}
	end := strconv.Itoa(len(list) + 1)
	for i, c := range cols {
		if err := f.SetCellStyle(exportSheet, name[i]+"2", name[i]+end, st[1+c.kieu]); err != nil {
			return nil, err
		}
	}
	w := &cellWriter{f: f, raws: map[string][2]string{}}
	for ri, m := range list {
		v := cxVals(m, ri+1)
		cxBoAn(v, m)
		rn := strconv.Itoa(ri + 2)
		for i, c := range cols {
			x := v[c.key]
			if x == nil || x == "" {
				continue
			}
			if err := w.setCell(name[i]+rn, x); err != nil {
				return nil, err
			}
		}
	}
	w.long.patch(f)
	if err := f.AutoFilter(exportSheet, "A1:"+last+"1", nil); err != nil {
		return nil, err
	}
	b, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
