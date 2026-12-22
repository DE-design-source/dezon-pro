package larkreport

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"qspro-backend/internal/modules/categories"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

const (
	chgMax        = 200                // số dòng tối đa trả về
	chgDefaultAge = 7 * 24 * time.Hour // thiếu from: 7 ngày trước to
)

const (
	msgChgTarget = "Chọn một dự án hoặc một sản phẩm"
	msgChgSpID   = "Mã sản phẩm không hợp lệ"
	msgChgCo     = "Chọn công ty để xem nội dung cập nhật"
	msgChgNoDA   = "Không tìm thấy dự án"
	msgChgNoSP   = "Không tìm thấy sản phẩm"
	msgChgRepo   = "Chưa cấu hình nguồn dữ liệu nội dung cập nhật"
)

// Changes: GET /lark-reports/changes?da=<mã dự án>|spid=<id SP>&from=&to= (giây Unix; thiếu -> 7 ngày gần nhất, tối đa 31 ngày):
// các thay đổi của 1 dự án / sản phẩm trong khoảng, công ty đang xem, mới nhất trước, tối đa chgMax dòng. Cần quyền xem tab
// Dự án (dự án) / Danh sách sản phẩm (sản phẩm). Chi tiết của trường bị ẩn với người xem (nhóm số nhạy cảm, mục nhỏ, quyền
// theo người tạo / NCC) -> detail "" + hidden: true. -> {kind, title, from, to, changes: [{at, who, what, detail[, hidden]}]}
func (s *Service) Changes(ctx context.Context, a *actor.Actor, da, spid, fromS, toS string) (*omap.Map, error) {
	if a == nil {
		return nil, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	da, spid = strings.TrimSpace(da), strings.TrimSpace(spid)
	if (da == "") == (spid == "") {
		return nil, apperr.BadRequest(msgChgTarget)
	}
	if spid != "" {
		if n, err := strconv.ParseInt(spid, 10, 64); err != nil || n <= 0 {
			return nil, apperr.BadRequest(msgChgSpID)
		}
	}
	from, to, err := s.chgRange(fromS, toS)
	if err != nil {
		return nil, err
	}
	co := jsval.Trim(jsval.S(tenant.TenantID(ctx)))
	if co == "" {
		return nil, apperr.BadRequest(msgChgCo)
	}
	tab := "duan"
	if spid != "" {
		tab = "sanpham"
	}
	if err := s.chgTab(ctx, a, tab); err != nil {
		return nil, err
	}
	repo, ok := s.content.(ChangesRepo)
	if !ok {
		return nil, apperr.E(503, msgChgRepo)
	}
	kind, title := "project", ""
	var list []Change
	if da != "" {
		pc, err := repo.ProjectChanges(ctx, co, da, from, to)
		if err != nil {
			return nil, err
		}
		if pc == nil {
			return nil, apperr.NotFound(msgChgNoDA)
		}
		title = pc.Title
		if list, err = s.chgCutCats(ctx, a, pc.Changes); err != nil {
			return nil, err
		}
		if list, err = s.chgCutInfo(ctx, a, list); err != nil {
			return nil, err
		}
	} else {
		kind = "product"
		pc, err := repo.ProductChanges(ctx, co, spid, from, to)
		if err != nil {
			return nil, err
		}
		if pc == nil {
			return nil, apperr.NotFound(msgChgNoSP)
		}
		lv, hist, err := s.chgDezonLevel(ctx, co, pc)
		if err != nil {
			return nil, err
		}
		if lv == "hidden" { // sản phẩm kho chung, thương hiệu Dezon mức "Ẩn" với công ty: như không có sản phẩm
			return nil, apperr.NotFound(msgChgNoSP)
		}
		title = pc.Title
		if list, title, err = s.chgCutProduct(ctx, a, repo, pc); err != nil {
			return nil, err
		}
		switch hist {
		case "hidden": // sản phẩm khác cùng mã bị ẩn với công ty: lịch sử không tách được theo sản phẩm -> không trả dòng nào
			list = nil
		case "view": // mức "Thấy, không giá": ẩn chi tiết mọi dòng đổi giá
			list = chgHideGia(list)
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].At.After(list[j].At) })
	if len(list) > chgMax {
		list = list[:chgMax]
	}
	rows := make([]any, 0, len(list))
	for _, c := range list {
		var at any
		if !c.At.IsZero() {
			at = omap.ISOTime(c.At)
		}
		m := omap.Of("at", at, "who", c.Who, "what", c.What, "detail", c.Detail)
		if c.Hidden {
			m.Set("hidden", true)
		}
		rows = append(rows, m)
	}
	return omap.Of("kind", kind, "title", title, "from", omap.ISOTime(from), "to", omap.ISOTime(to), "changes", rows), nil
}

// chgRange: khoảng [from, to) từ giây Unix; to trống = bây giờ, from trống = to - 7 ngày; sai / ngược / quá 31 ngày -> 400.
func (s *Service) chgRange(fromS, toS string) (time.Time, time.Time, error) {
	bad := apperr.BadRequest(msgItemsRange)
	to := s.now().UTC()
	if strings.TrimSpace(toS) != "" {
		t, ok := itemsUnix(toS)
		if !ok {
			return time.Time{}, time.Time{}, bad
		}
		to = t
	}
	from := to.Add(-chgDefaultAge)
	if strings.TrimSpace(fromS) != "" {
		f, ok := itemsUnix(fromS)
		if !ok {
			return time.Time{}, time.Time{}, bad
		}
		from = f
	}
	if !from.Before(to) || to.Sub(from) > itemsMaxRange {
		return time.Time{}, time.Time{}, bad
	}
	return from, to, nil
}

// chgTab: quyền xem tab QS (như Items: Can rồi LegacyAny cho tài khoản chưa phân quyền).
func (s *Service) chgTab(ctx context.Context, a *actor.Actor, tab string) error {
	if s.access == nil {
		return nil
	}
	ok, err := s.access.Can(ctx, a, "qs", tab, "view")
	if err != nil {
		return err
	}
	if !ok {
		if ok, err = s.access.LegacyAny(ctx, a, "qs"); err != nil {
			return err
		}
	}
	if !ok {
		return apperr.Forbidden("Tài khoản không có quyền xem " + itemsTabVN[tab])
	}
	return nil
}

// chgCutCats: bỏ dòng bóc tách thuộc hạng mục bị ẩn ở Bóc tách (như mục sp_ghi_danh của Items).
func (s *Service) chgCutCats(ctx context.Context, a *actor.Actor, list []Change) ([]Change, error) {
	rules, err := contracts.CatRulesOf(s.access, ctx, a, "qs")
	if err != nil || rules == nil {
		return list, err
	}
	kept := list[:0:0]
	for _, c := range list {
		if c.cat != "" && rules.Hidden("boc", c.cat) {
			continue
		}
		kept = append(kept, c)
	}
	return kept, nil
}

// chgInfoItem: trường thông tin dự án (nhãn lịch sử du_an_history) có mục nhỏ riêng ở tab Dự án (catalog.json: duan).
var chgInfoItem = map[string]string{"Điện thoại": "khachSdt", "VAT": "statVat"}

// chgInfoKnown = nhãn của projects.projHistLabels: trường lạ (bản server mới hơn ghi thêm) không biết có phải số nhạy cảm
// không -> ẩn khi người xem có nhóm số bị ẩn.
var chgInfoKnown = map[string]bool{"Tên dự án": true, "Khách hàng": true, "Địa điểm": true, "Điện thoại": true, "Trạng thái": true,
	"VAT": true, "Tiến độ": true, "Ghi chú": true, "Quy mô": true, "Tổng diện tích": true, "Diện tích báo giá": true, "Nhu cầu": true,
	"Phân khúc": true, "Mã báo giá": true, "Hạng mục tự tạo": true, "Tầng tự tạo": true, "Tên bản nháp": true, "Link Dezon": true,
	"Hiện trạng": true, "Kiến trúc sư": true, "Công ty": true, "Nhóm thiết kế": true, "Nhiếp ảnh gia": true, "Nhà thầu thi công": true,
	"Năm hoàn thiện": true, "Nền tảng": true, "Loại hình dự án": true}

// chgIsInfo: dòng lịch sử thông tin dự án (projectInfoChanges: có mã bản nháp, chi tiết "cũ → mới").
func chgIsInfo(c Change) bool {
	return c.cat == "" && (c.ma != "" || strings.Contains(c.Detail, " → "))
}

// chgCutInfo: ẩn chi tiết (giá trị cũ / mới) của dòng lịch sử thông tin dự án người xem không được thấy: khối "Thông tin dự án"
// (mục info) bị bỏ xem -> mọi trường; mục riêng của trường bị bỏ (Điện thoại khách hàng, VAT); trường lạ khi có nhóm số bị ẩn.
func (s *Service) chgCutInfo(ctx context.Context, a *actor.Actor, list []Change) ([]Change, error) {
	if s.access == nil {
		return list, nil
	}
	has := false
	for _, c := range list {
		if chgIsInfo(c) {
			has = true
			break
		}
	}
	if !has {
		return list, nil
	}
	denied := func(item string) bool { return contracts.ItemDenied(s.access, ctx, a, "qs", "duan", item, "view") }
	all := denied("info")
	var anyAn *bool // nhóm số bị ẩn: chỉ đọc khi gặp trường lạ
	out := make([]Change, len(list))
	for i, c := range list {
		if chgIsInfo(c) && !c.Hidden {
			hide := all
			if it := chgInfoItem[c.What]; !hide && it != "" {
				hide = denied(it)
			}
			if !hide && !chgInfoKnown[c.What] {
				if anyAn == nil {
					v := false
					for _, g := range []string{"von", "giaNCC", "pt"} {
						hid, err := contracts.SecureHiddenErr(s.access, ctx, a, "qs", g)
						if err != nil {
							return nil, err
						}
						v = v || hid
					}
					anyAn = &v
				}
				hide = *anyAn
			}
			if hide {
				c.Detail, c.Hidden = "", true
			}
		}
		out[i] = c
	}
	return out, nil
}

// ───────────── Ẩn chi tiết lịch sử sản phẩm (giữ khớp materials: access_items.go, owner_scope.go) ─────────────

// chgAn: mặt nạ nhóm số bị ẩn (= materials.spAn).
type chgAn uint8

const (
	chgAnVon chgAn = 1 << iota // von: giá đại lý, %CK đại lý
	chgAnGia                   // giaNCC: giá bán lẻ, giá bán bộ nguồn
)

// chgNhayCam = materials.cotNhayCam (+ gia_dai_ly tự tính).
var chgNhayCam = map[string]chgAn{"ck_dai_ly_pct": chgAnVon, "gia_dai_ly": chgAnVon, "gia_ban_le": chgAnGia, "gia_ban_bo_nguon": chgAnGia}

// chgItemCot = materials.spItemCot: cột có mục riêng ở tab Danh sách sản phẩm.
var chgItemCot = map[string]bool{"ma_sp": true, "thuong_hieu": true, "nha_cung_cap": true, "hang_muc": true, "dong_sp": true,
	"nhom_sp": true, "gia_ban_le": true, "ck_dai_ly_pct": true, "gia_ban_bo_nguon": true, "dvt": true, "trang_thai": true,
	"ghi_chu": true, "tinh_nang": true}

// chgMucChu = materials.mucChu: mục của tab sanpham dùng cho quyền theo người tạo.
var chgMucChu = []string{"thumb", "ma_sp", "thuong_hieu", "nha_cung_cap", "hang_muc", "dong_sp", "nhom_sp", "gia_ban_le",
	"ck_dai_ly_pct", "giaDaiLy", "gia_ban_bo_nguon", "thongSo", "dvt", "trang_thai", "ghi_chu", "taiLieu", "tinh_nang"}

// chgGiaSP = materials.giaSP: ba giá suy ra được lẫn nhau, ẩn một là ẩn cả ba.
var chgGiaSP = []string{"gia_ban_le", "ck_dai_ly_pct", "giaDaiLy"}

// chgCotDuLieu = materials.cotDuLieu: cột dữ liệu sản phẩm + giá đại lý tự tính.
var chgCotDuLieu = func() map[string]bool {
	m := map[string]bool{"gia_dai_ly": true}
	for _, lc := range categories.DBLabel2Col {
		m[lc.Col] = true
	}
	return m
}()

// chgCol = materials.lsCot: trường của dòng lịch sử (nhãn IN HOA, hoặc tên cột) -> cột.
func chgCol(field string) string {
	if chgCotDuLieu[field] {
		return field
	}
	if field == "GIÁ ĐẠI LÝ" {
		return "gia_dai_ly"
	}
	return categories.ColOf(field)
}

// chgItem = materials.mucCot: cột -> khoá mục của tab sanpham; "" = không thuộc mục nào.
func chgItem(col string) string {
	switch {
	case col == "gia_dai_ly":
		return "giaDaiLy"
	case !chgCotDuLieu[col], col == "ten_sp", col == "nganh":
		return ""
	case chgItemCot[col]:
		return col
	case col == "anh_sp":
		return "thumb"
	case col == "link_datasheet", col == "thong_so_file", col == "huong_dan_lap_dat", col == "file_ban_ve":
		return "taiLieu"
	}
	return "thongSo"
}

// chgPriceLike: trường có vẻ là giá mà không có trong bảng nhóm số (không chắc -> coi như giá).
func chgPriceLike(field, col string) bool {
	u := strings.ToUpper(field)
	return strings.Contains(u, "GIÁ") || strings.Contains(u, "CHIẾT KHẤU") || strings.Contains(u, "VỐN") ||
		strings.HasPrefix(col, "gia_") || strings.Contains(col, "_gia")
}

// chgDezonLevel: mức Dezon (contracts.DezonShare.ProductLevelOf: cao hơn giữa Danh sách sản phẩm và Bóc tách) của sản phẩm kho chung
// pc với người đang xem ở công ty co; hist = mức áp cho lịch sử: thấp nhất giữa pc và các sản phẩm dùng chung lịch sử (SameKey); tài khoản
// được chỉ định nhà cung cấp (OwnNcc) mà từng có sản phẩm rời mã (CodeLeft) -> "hidden", vì dòng cũ có thể là của nhà cung cấp khác. Sản phẩm của
// chính công ty, chưa nối Share, không có cấu hình -> "price". Đọc trước mọi việc khác (công ty hiện hành của ctx).
func (s *Service) chgDezonLevel(ctx context.Context, co string, pc *ProductChanges) (lv, hist string, err error) {
	if s.share == nil || pc.CompanyID == co {
		return "price", "price", nil
	}
	sh, err := s.share.ShareOf(ctx)
	if err != nil {
		return "", "", err
	}
	lv = sh.ProductLevelOf(pc.Brand, pc.Supplier)
	hist = lv
	for _, p := range pc.SameKey {
		if l := sh.ProductLevelOf(p.Brand, p.Supplier); l == "hidden" || (l == "view" && hist == "price") {
			hist = l
		}
	}
	if pc.CodeLeft && sh != nil && len(sh.OwnNcc) > 0 {
		hist = "hidden"
	}
	return lv, hist, nil
}

// chgHideGia: bản sao list đã ẩn chi tiết các dòng đổi giá (nhóm số nhạy cảm, ba giá, trường có vẻ là giá).
func chgHideGia(list []Change) []Change {
	gia := map[string]bool{}
	for _, g := range chgGiaSP {
		gia[g] = true
	}
	out := make([]Change, len(list))
	for i, c := range list {
		col := chgCol(c.field)
		if chgNhayCam[col] != 0 || gia[chgItem(col)] || chgPriceLike(c.field, col) {
			c.Detail, c.Hidden = "", true
		}
		out[i] = c
	}
	return out
}

// chgCutProduct: ẩn chi tiết các dòng lịch sử người xem không được thấy; tên = mã SP bị ẩn -> tên rỗng.
func (s *Service) chgCutProduct(ctx context.Context, a *actor.Actor, repo ChangesRepo, pc *ProductChanges) ([]Change, string, error) {
	title := pc.Title
	if s.access == nil {
		return pc.Changes, title, nil
	}
	var an chgAn
	for _, g := range []struct {
		secure string
		an     chgAn
	}{{"von", chgAnVon}, {"giaNCC", chgAnGia}} {
		hid, err := contracts.SecureHiddenErr(s.access, ctx, a, "qs", g.secure)
		if err != nil {
			return nil, "", err
		}
		if hid {
			an |= g.an
		}
	}
	bo := map[string]bool{} // mục bị ẩn: bỏ xem ở tab hoặc theo người tạo / NCC
	for _, it := range chgMucChu {
		if contracts.ItemDenied(s.access, ctx, a, "qs", "sanpham", it, "view") {
			bo[it] = true
		}
	}
	rules, err := contracts.OwnerRulesOf(s.access, ctx, a, "qs")
	if err != nil {
		return nil, "", err
	}
	if rules != nil {
		if h, ok := rules.(rowHider); ok && h.HidesRow(pc.Owner) { // thương hiệu mức "Ẩn": như không có sản phẩm
			return nil, "", apperr.NotFound(msgChgNoSP)
		}
		if rules.Denied("sanpham", pc.Owner, "ma_sp", "view") {
			bo["ma_sp"] = true
		}
		key := pc.Ma
		if key == "" {
			key = pc.Title
		}
		if len(pc.Changes) > 0 && key != "" {
			owners, closed, err := repo.ProductOwners(ctx, pc.CompanyID, key)
			if err != nil {
				return nil, "", err
			}
			if closed {
				for _, g := range chgGiaSP {
					bo[g] = true
				}
			}
			for _, o := range owners {
				if !rules.Has(o) {
					continue
				}
				for _, it := range chgMucChu {
					if rules.Denied("sanpham", o, it, "view") {
						bo[it] = true
					}
				}
			}
		}
	}
	giaAn := an != 0
	for _, g := range chgGiaSP {
		if bo[g] {
			giaAn = true
		}
	}
	if giaAn {
		for _, g := range chgGiaSP {
			bo[g] = true
		}
	}
	if bo["ma_sp"] && pc.Ma != "" && title == pc.Ma {
		title = ""
	}
	out := make([]Change, len(pc.Changes))
	for i, c := range pc.Changes {
		col := chgCol(c.field)
		hide := an&chgNhayCam[col] != 0 || bo[chgItem(col)] || (giaAn && chgNhayCam[col] == 0 && chgPriceLike(c.field, col))
		if hide {
			c.Detail, c.Hidden = "", true
		}
		out[i] = c
	}
	return out, title, nil
}
