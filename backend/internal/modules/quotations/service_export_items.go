package quotations

import (
	"context"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

/* Phân quyền mục nhỏ (chỉ bản Go) của file báo giá: cột bị bỏ ở tab Xuất báo giá, hoặc thuộc nhóm số nhạy cảm tài khoản
   không được xem, không có trong file dù client gửi gì. Hàm lõi ExportBaoGia / buildBaoGia không lọc (golden Node). */

// exportHide: những gì phải bỏ khỏi file; nil = không bỏ gì.
type exportHide struct {
	cols   map[string]bool            // khoá cột (kể cả khoá thô của dòng)
	ncc    bool                       // cột NHÀ CUNG CẤP của sheet 3.2
	th     bool                       // thương hiệu trong cột NHÀ CUNG CẤP của sheet 3.2
	tt     bool                       // dòng cộng theo tầng / hạng mục của sheet chi tiết
	pt     bool                       // giá nhà thầu của sheet 3.1
	cat    contracts.CatRules         // quyền hạng mục (tab export): dòng / mục tờ bìa bị ẩn, cột bị bỏ theo hạng mục; nil = không giới hạn
	own    func([]any) ([]any, error) // quyền theo người tạo (owner_scope.go): đánh dấu dòng bị ẩn giá; nil = không giới hạn
	ownCov func() (ownerCov, error)   // mục sửa tay + tổng Phần thô cho tờ bìa khi có luật theo người tạo (owner_pt.go); có khi own có
	proj   func(p *omap.Map)          // dự án Dezon được chia sẻ (shared.go): bỏ thông tin không được chia sẻ trên bản sao dự án; nil = giữ
}

// exportColItems: khoá cột -> mục của tab export (thiếu mục nào là bỏ cột).
var exportColItems = map[string][]string{
	"khuVuc": {"khuVuc"}, "maBanVe": {"maBanVe"}, "nganh": {"nganh"}, "maSP": {"maSP"}, "thuongHieu": {"thuongHieu"},
	"ncc": {"ncc"}, "moTa": {"moTa"}, "kichThuoc": {"kichThuoc"}, "hinhAnh": {"hinhAnh"}, "taiLieu": {"taiLieu"},
	"dvt": {"dvt"}, "soLuong": {"soLuong"}, "giaNCC": {"giaNCC"}, "chietKhau": {"chietKhau"}, "giaDaiLy": {"giaDaiLy"},
	"lnPct": {"lnPct"}, "donGia": {"donGia"}, "ckKhach": {"ckKhach"}, "donGiaCK": {"donGiaCK"}, "markup": {"markup"},
	"margin": {"margin"}, "lnVnd": {"lnVnd"}, "thanhTien": {"thanhTien"}, "trangThai": {"trangThai"}, "ghiChu": {"ghiChu"},
	// khoá thô của dòng: cột "donGiaBan" in đơn giá NET, không có NET thì in giá bán
	"donGiaVon": {"giaNCC"}, "donGiaBan": {"donGiaCK", "donGia"}, "thanhTienBan": {"thanhTien"},
	"thanhTienVon": {"giaDaiLy"}, "giamGiaNcc": {"giaDaiLy"}, "extra": {"nganh", "giaDaiLy"},
}

// exportSecureCols: khoá cột của từng nhóm số nhạy cảm ("secure" trong danh mục quyền).
var exportSecureCols = map[string][]string{
	"von":    {"chietKhau", "giaDaiLy", "markup", "margin", "lnVnd", "thanhTienVon", "giamGiaNcc", "extra"},
	"giaNCC": {"giaNCC", "donGiaVon", "lnPct"},
}

// exportNoiBo = BG_NOI_BO (frontend lib/quote.js): cột chỉ in khi bật "Xuất kèm cột nội bộ", kèm các khoá thô tương ứng.
var exportNoiBo = []string{"giaNCC", "chietKhau", "giaDaiLy", "lnPct", "markup", "margin", "lnVnd",
	"donGiaVon", "thanhTienVon", "giamGiaNcc", "extra"}

// exportHideOf: nil khi chưa nối Access hoặc tài khoản không bị bỏ mục nào.
func (s *Service) exportHideOf(ctx context.Context, a *actor.Actor) *exportHide {
	if s.access == nil {
		return nil
	}
	denied := map[string]bool{}
	deny := func(item string) bool {
		d, ok := denied[item]
		if !ok {
			d = contracts.ItemDenied(s.access, ctx, a, "qs", "export", item, "view")
			denied[item] = d
		}
		return d
	}
	h := &exportHide{cols: map[string]bool{}}
	for k, items := range exportColItems {
		for _, it := range items {
			if deny(it) {
				h.cols[k] = true
			}
		}
	}
	drop := func(keys []string) {
		for _, k := range keys {
			h.cols[k] = true
		}
	}
	for sec, keys := range exportSecureCols {
		if contracts.SecureHidden(s.access, ctx, a, "qs", sec) {
			drop(keys)
		}
	}
	h.pt = contracts.SecureHidden(s.access, ctx, a, "qs", "pt")
	if deny("noibo") {
		drop(exportNoiBo)
		h.pt = true // giá nhà thầu Phần thô in theo cùng công tắc cột nội bộ
	}
	if len(h.cols) == 0 && !h.pt {
		return nil
	}
	h.ncc, h.th, h.tt = h.cols["ncc"], h.cols["thuongHieu"], h.cols["thanhTien"]
	return h
}

// keep: bỏ cột không được xem; không còn cột nào thì còn STT + tên sản phẩm (hai cột luôn hiện).
func (h *exportHide) keep(cols []exCol) []exCol {
	if h == nil {
		return cols
	}
	out := make([]exCol, 0, len(cols))
	for _, c := range cols {
		if !h.cols[jsval.ToString(c.K)] { // như buildDetailSheet: khoá không phải chuỗi đọc dòng theo ToString
			out = append(out, c)
		}
	}
	if len(out) == 0 && len(cols) > 0 {
		for _, k := range []string{"stt", "ten"} {
			st := exportStyMap[k]
			out = append(out, exCol{K: k, Label: st.Label, W: st.W, Al: st.Al, Wrap: st.Wrap, Bold: st.Bold})
		}
	}
	return out
}

// ExportBaoGiaFor = ExportBaoGia theo quyền mục nhỏ của a (cổng rpc / REST gọi hàm này).
func (s *Service) ExportBaoGiaFor(ctx context.Context, a *actor.Actor, maDA, cols, format, nodes, phanTho, anMuc, tong, org, opts any) (*ExportFile, error) {
	if ctx2, sh, ok, err := s.openShared(ctx, a, maDA); err != nil {
		return nil, err
	} else if ok { // dự án Dezon được chia sẻ (shared.go)
		h, err := s.sharedExportHide(ctx, a, sh)
		if err != nil {
			return nil, err
		}
		return s.exportBaoGia(ctx2, maDA, cols, format, nodes, phanTho, anMuc, tong, org, opts, h)
	}
	h := s.exportHideOf(ctx, a)
	cr, err := s.catRules(ctx, a)
	if err != nil {
		return nil, err
	}
	if cr != nil {
		if h == nil {
			h = &exportHide{cols: map[string]bool{}}
		}
		h.cat = cr
	}
	ow, err := s.ownerRules(ctx, a)
	if err != nil {
		return nil, err
	}
	if ow != nil {
		if h == nil {
			h = &exportHide{cols: map[string]bool{}}
		}
		h.own = func(lines []any) ([]any, error) { return s.ownerLines(ctx, a, lines) }
		h.ownCov = func() (ownerCov, error) { // tờ bìa chưa lưu (dựng từ mẫu) không gồm Phần thô
			cur, err := s.GetCover(ctx, maDA)
			if err != nil {
				return ownerCov{}, err
			}
			return s.ownerCovOf(ctx, a, maDA, len(cur) > 0)
		}
	}
	return s.exportBaoGia(ctx, maDA, cols, format, nodes, phanTho, anMuc, tong, org, opts, h)
}

// ───────────── quyền theo hạng mục (tab Xuất báo giá) ─────────────

// catRules: luật hạng mục của a ở QS; nil = không giới hạn. Lỗi đọc quyền trả nguyên (không xuất thiếu im lặng).
func (s *Service) catRules(ctx context.Context, a *actor.Actor) (contracts.CatRules, error) {
	if s.access == nil || a == nil {
		return nil, nil
	}
	return contracts.CatRulesOf(s.access, ctx, a, "qs")
}

// catHidden: mã hạng mục code bị ẩn ở tab Xuất báo giá.
func (h *exportHide) catHidden(code string) bool {
	return h != nil && h.cat != nil && h.cat.Hidden("export", code)
}

// catLines: bỏ dòng thuộc hạng mục bị ẩn.
func (h *exportHide) catLines(lines []any) []any {
	if h == nil || h.cat == nil {
		return lines
	}
	out := []any{}
	for _, l := range lines {
		if !h.catHidden(jsval.S(jsval.Get(l, "nhom"))) {
			out = append(out, l)
		}
	}
	return out
}

// catKeep: cột của sheet hạng mục code bỏ thêm cột có mục bị bỏ xem ở hạng mục đó (như keep: còn STT + tên khi hết cột).
func (h *exportHide) catKeep(cols []exCol, code string) []exCol {
	if h == nil || h.cat == nil {
		return cols
	}
	out := make([]exCol, 0, len(cols))
	for _, c := range cols {
		drop := false
		for _, it := range exportColItems[jsval.ToString(c.K)] {
			if h.cat.Denied("export", code, it, "view") {
				drop = true
				break
			}
		}
		if !drop {
			out = append(out, c)
		}
	}
	if len(out) == 0 && len(cols) > 0 {
		for _, k := range []string{"stt", "ten"} {
			st := exportStyMap[k]
			out = append(out, exCol{K: k, Label: st.Label, W: st.W, Al: st.Al, Wrap: st.Wrap, Bold: st.Bold})
		}
	}
	return out
}
