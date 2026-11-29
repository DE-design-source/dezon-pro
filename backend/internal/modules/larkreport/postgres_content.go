package larkreport

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// pgContent: đọc dữ liệu 1 công ty cho thẻ Lark. Job chạy không có ngữ cảnh công ty -> mọi truy vấn NoScope + lọc
// cong_ty_id tường minh (bảng con du_an_data / db_bao_gia lọc qua cột ảo cong_ty_id của bảng cha).
type pgContent struct{ db *database.DB }

// NewContentRepo: ContentRepo đọc PostgreSQL qua tầng database.
func NewContentRepo(db *database.DB) ContentRepo { return &pgContent{db: db} }

func (r *pgContent) sel(ctx context.Context, tbl, cols, filter, order string) ([]*omap.Map, error) {
	return r.db.Select(ctx, tbl, database.SelectOpt{Select: cols, Filter: filter, Order: order, NoScope: true})
}

// contentTS: giá trị thời điểm cho bộ lọc (UTC, RFC3339).
func contentTS(t time.Time) string { return jsval.EncodeURIComponent(t.UTC().Format(time.RFC3339Nano)) }

func contentCo(companyID string) string { return database.Eq("cong_ty_id", companyID) }

// contentIn: col trong [from, to).
func contentIn(col string, from, to time.Time) string {
	return col + "=gte." + contentTS(from) + "&" + col + "=lt." + contentTS(to)
}

// contentBefore: col < from, hoặc chưa ghi (dữ liệu cũ trước khi có cột) - coi như có từ trước.
func contentBefore(col string, from time.Time) string {
	return "or=(" + col + ".is.null," + col + ".lt." + contentTS(from) + ")"
}

func contentStr(v any) string { return jsval.Trim(jsval.S(v)) }

// contentTime: đọc thời điểm từ JSON của database (chuỗi ISO); không đọc được -> zero.
func contentTime(v any) time.Time {
	switch x := v.(type) {
	case time.Time:
		return x
	case string:
		for _, l := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999Z07", "2006-01-02 15:04:05.999999999Z07:00",
			"2006-01-02T15:04:05.999999999", "2006-01-02"} {
			if t, err := time.Parse(l, x); err == nil {
				return t
			}
		}
	}
	return time.Time{}
}

func contentInWin(t, from, to time.Time) bool { return !t.IsZero() && !t.Before(from) && t.Before(to) }

// contentNorm: khoá so trùng tên (không phân biệt hoa thường, gộp khoảng trắng).
func contentNorm(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

// contentJoin: nối các phần khác rỗng bằng " · ".
func contentJoin(parts ...string) string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, " · ")
}

// contentTop: sắp mới nhất trước, cắt còn maxItemsSection, trả kèm tổng.
func contentTop(items []Item) ([]Item, int) {
	sort.SliceStable(items, func(i, j int) bool { return items[i].At.After(items[j].At) })
	n := len(items)
	if n > maxItemsSection {
		items = items[:maxItemsSection]
	}
	return items, n
}

// userNames: tên đăng nhập (chữ thường) -> họ tên của tài khoản trong công ty; lỗi thì để trống (hiện tên đăng nhập).
func (r *pgContent) userNames(ctx context.Context, companyID string) func(u string) string {
	m := map[string]string{}
	if rows, err := r.sel(ctx, "users", "username,ho_ten", contentCo(companyID), ""); err == nil {
		for _, u := range rows {
			if ten := contentStr(u.Val("ho_ten")); ten != "" {
				m[strings.ToLower(contentStr(u.Val("username")))] = ten
			}
		}
	}
	return func(u string) string {
		u = strings.TrimSpace(u)
		if ten, ok := m[strings.ToLower(u)]; ok {
			return ten
		}
		return u
	}
}

// ───────────── Dự án ─────────────

type contentProj struct {
	ma, ten, khach     string
	nguoiTao, nguoiSua string // username (migration 0060); dự án tạo trước 0060 để trống
	ngayTao, capNhat   time.Time
}

// contentBy: "Tạo bởi X" / "Sửa bởi X" (X = họ tên); không biết người -> "".
func contentBy(verb, who string) string {
	if who = strings.TrimSpace(who); who == "" {
		return ""
	}
	return verb + " bởi " + who
}

// groupKey: các bản nháp của 1 dự án = các dòng du_an cùng tên (giao diện QS gộp theo tên).
func (p *contentProj) groupKey() string {
	if k := contentNorm(p.ten); k != "" {
		return k
	}
	return "#" + p.ma
}

func (p *contentProj) title() string {
	if p.ten != "" {
		return p.ten
	}
	return p.ma
}

func (r *pgContent) projects(ctx context.Context, companyID string) ([]*contentProj, error) {
	rows, err := r.sel(ctx, "du_an", "ma_da,ten_du_an,khach_hang,nguoi_tao,nguoi_sua,ngay_tao,cap_nhat", contentCo(companyID), "ngay_tao.asc")
	if err != nil {
		return nil, err
	}
	out := make([]*contentProj, 0, len(rows))
	for _, x := range rows {
		out = append(out, &contentProj{ma: contentStr(x.Val("ma_da")), ten: contentStr(x.Val("ten_du_an")),
			khach: contentStr(x.Val("khach_hang")), nguoiTao: contentStr(x.Val("nguoi_tao")), nguoiSua: contentStr(x.Val("nguoi_sua")),
			ngayTao: contentTime(x.Val("ngay_tao")), capNhat: contentTime(x.Val("cap_nhat"))})
	}
	return out, nil
}

// oldGroups: nhóm dự án đã có ít nhất 1 dòng tạo trước from (ngày tạo trống coi như cũ).
func contentOldGroups(ps []*contentProj, from time.Time) map[string]bool {
	old := map[string]bool{}
	for _, p := range ps {
		if p.ngayTao.IsZero() || p.ngayTao.Before(from) {
			old[p.groupKey()] = true
		}
	}
	return old
}

// NewProjects: dự án (nhóm cùng tên) có dòng đầu tiên tạo trong [from, to); thêm bản nháp cho dự án cũ không tính là mới.
func (r *pgContent) NewProjects(ctx context.Context, companyID string, from, to time.Time) ([]Item, int, error) {
	ps, err := r.projects(ctx, companyID)
	if err != nil {
		return nil, 0, err
	}
	old := contentOldGroups(ps, from)
	type grp struct {
		p     *contentProj
		at    time.Time
		count int
	}
	gs, order := map[string]*grp{}, []string{}
	for _, p := range ps {
		k := p.groupKey()
		if old[k] || !contentInWin(p.ngayTao, from, to) {
			continue
		}
		g := gs[k]
		if g == nil {
			g = &grp{p: p, at: p.ngayTao}
			gs[k] = g
			order = append(order, k)
		}
		g.count++
		if g.p.khach == "" && p.khach != "" {
			g.p = p
		}
	}
	name := r.userNames(ctx, companyID)
	items := make([]Item, 0, len(order))
	for _, k := range order {
		g := gs[k]
		who := ""
		if g.p.nguoiTao != "" {
			who = name(g.p.nguoiTao)
		}
		extra := g.p.khach
		if g.count > 1 {
			extra = contentJoin(extra, strconv.Itoa(g.count)+" bản nháp")
		}
		items = append(items, Item{Title: g.p.title(), Sub: contentJoin(contentBy("Tạo", who), extra), Who: who, Extra: extra, At: g.at})
	}
	items, n := contentTop(items)
	return items, n, nil
}

// UpdatedProjects: dự án cũ (nhóm có dòng tạo trước from) có thay đổi trong [from, to): sửa thông tin (cap_nhat),
// ghi dữ liệu dự án (du_an_data: tờ bìa, phần thô, báo giá...), thêm dòng bóc tách, hoặc thêm bản nháp.
func (r *pgContent) UpdatedProjects(ctx context.Context, companyID string, from, to time.Time) ([]Item, int, error) {
	ps, err := r.projects(ctx, companyID)
	if err != nil {
		return nil, 0, err
	}
	old := contentOldGroups(ps, from)
	byMa := map[string]*contentProj{}
	for _, p := range ps {
		byMa[p.ma] = p
	}
	type grp struct {
		p    *contentProj
		at   time.Time
		who  []string
		seen map[string]bool
	}
	gs := map[string]*grp{}
	touch := func(p *contentProj, at time.Time, who string) {
		if p == nil || !old[p.groupKey()] || !contentInWin(at, from, to) {
			return
		}
		g := gs[p.groupKey()]
		if g == nil {
			g = &grp{p: p, seen: map[string]bool{}}
			gs[p.groupKey()] = g
		}
		if at.After(g.at) {
			g.at = at
		}
		if who != "" && !g.seen[strings.ToLower(who)] {
			g.seen[strings.ToLower(who)] = true
			g.who = append(g.who, who)
		}
	}
	name := r.userNames(ctx, companyID)
	for _, p := range ps {
		who := ""
		if p.nguoiSua != "" {
			who = name(p.nguoiSua)
		}
		touch(p, p.capNhat, who)
		touch(p, p.ngayTao, "")
	}
	data, err := r.sel(ctx, "du_an_data", "ma_da,cap_nhat,nguoi_sua", contentCo(companyID)+"&"+contentIn("cap_nhat", from, to), "cap_nhat.desc")
	if err != nil {
		return nil, 0, err
	}
	for _, d := range data {
		who := contentStr(d.Val("nguoi_sua"))
		if who != "" {
			who = name(who)
		}
		touch(byMa[contentStr(d.Val("ma_da"))], contentTime(d.Val("cap_nhat")), who)
	}
	lines, err := r.sel(ctx, "db_bao_gia", "ma_du_an,created_at", contentCo(companyID)+"&"+contentIn("created_at", from, to), "")
	if err != nil {
		return nil, 0, err
	}
	for _, l := range lines {
		touch(byMa[contentStr(l.Val("ma_du_an"))], contentTime(l.Val("created_at")), "")
	}
	items := make([]Item, 0, len(gs))
	for _, g := range gs {
		who := g.who
		if len(who) > 2 {
			who = append(who[:2:2], "+"+strconv.Itoa(len(g.who)-2))
		}
		whoS := strings.Join(who, ", ")
		sub := contentBy("Sửa", whoS)
		if sub == "" {
			sub = g.p.khach
		}
		items = append(items, Item{Title: g.p.title(), Sub: sub, Who: whoS, Extra: g.p.khach, At: g.at})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Title < items[j].Title })
	items, n := contentTop(items)
	return items, n, nil
}

// ───────────── Sản phẩm ─────────────

func contentProdTitle(x *omap.Map) string {
	if t := contentStr(x.Val("ten_sp")); t != "" {
		return t
	}
	return contentStr(x.Val("ma_sp"))
}

func (r *pgContent) newProductRows(ctx context.Context, companyID string, from, to time.Time) ([]*omap.Map, error) {
	return r.sel(ctx, "db_san_pham", "id,ma_sp,ten_sp,thuong_hieu,nguoi_tao,ngay_tao",
		contentCo(companyID)+"&"+contentIn("ngay_tao", from, to), "ngay_tao.desc")
}

// NewProducts: sản phẩm của công ty tạo trong [from, to).
func (r *pgContent) NewProducts(ctx context.Context, companyID string, from, to time.Time) ([]Item, int, error) {
	rows, err := r.newProductRows(ctx, companyID, from, to)
	if err != nil {
		return nil, 0, err
	}
	name := r.userNames(ctx, companyID)
	items := make([]Item, 0, len(rows))
	for _, x := range rows {
		who, brand := name(contentStr(x.Val("nguoi_tao"))), contentStr(x.Val("thuong_hieu"))
		items = append(items, Item{Title: contentProdTitle(x), Sub: contentJoin(brand, contentBy("Tạo", who)), Who: who, Extra: brand,
			At: contentTime(x.Val("ngay_tao"))})
	}
	items, n := contentTop(items)
	return items, n, nil
}

// UpdatedProducts: sản phẩm tạo trước from, sửa trong [from, to).
func (r *pgContent) UpdatedProducts(ctx context.Context, companyID string, from, to time.Time) ([]Item, int, error) {
	rows, err := r.sel(ctx, "db_san_pham", "id,ma_sp,ten_sp,thuong_hieu,nguoi_sua,ngay_cap_nhat",
		contentCo(companyID)+"&"+contentIn("ngay_cap_nhat", from, to)+"&"+contentBefore("ngay_tao", from), "ngay_cap_nhat.desc")
	if err != nil {
		return nil, 0, err
	}
	name := r.userNames(ctx, companyID)
	items := make([]Item, 0, len(rows))
	for _, x := range rows {
		who, brand := name(contentStr(x.Val("nguoi_sua"))), contentStr(x.Val("thuong_hieu"))
		items = append(items, Item{Title: contentProdTitle(x), Sub: contentJoin(brand, contentBy("Sửa", who)), Who: who, Extra: brand,
			At: contentTime(x.Val("ngay_cap_nhat"))})
	}
	items, n := contentTop(items)
	return items, n, nil
}

// NewSuppliers: thương hiệu có sản phẩm tạo trong [from, to) mà chưa có sản phẩm nào của công ty tạo trước from
// (so tên không phân biệt hoa thường / khoảng trắng). Hồ sơ nhà cung cấp (nccInfo) không có thời điểm tạo nên không dùng.
func (r *pgContent) NewSuppliers(ctx context.Context, companyID string, from, to time.Time) ([]Item, int, error) {
	rows, err := r.newProductRows(ctx, companyID, from, to)
	if err != nil {
		return nil, 0, err
	}
	type grp struct {
		brand string
		first time.Time
		who   string
		count int
	}
	gs, order := map[string]*grp{}, []string{}
	for _, x := range rows {
		b := contentStr(x.Val("thuong_hieu"))
		k := contentNorm(b)
		if k == "" {
			continue
		}
		g := gs[k]
		if g == nil {
			g = &grp{}
			gs[k] = g
			order = append(order, k)
		}
		g.count++
		// hàng sắp mới trước -> dòng sau cùng (cũ nhất) quyết định tên hiển thị, người và thời điểm
		if at := contentTime(x.Val("ngay_tao")); g.first.IsZero() || (!at.IsZero() && !at.After(g.first)) {
			g.brand, g.first, g.who = strings.Join(strings.Fields(b), " "), at, contentStr(x.Val("nguoi_tao"))
		}
	}
	if len(order) == 0 {
		return []Item{}, 0, nil
	}
	olds, err := r.sel(ctx, "db_san_pham", "thuong_hieu", contentCo(companyID)+"&thuong_hieu=not.is.null&"+contentBefore("ngay_tao", from), "")
	if err != nil {
		return nil, 0, err
	}
	for _, x := range olds {
		delete(gs, contentNorm(contentStr(x.Val("thuong_hieu"))))
	}
	name := r.userNames(ctx, companyID)
	items := []Item{}
	for _, k := range order {
		g := gs[k]
		if g == nil {
			continue
		}
		who, nsp := name(g.who), strconv.Itoa(g.count)+" sản phẩm"
		items = append(items, Item{Title: g.brand, Sub: contentJoin(nsp, contentBy("Thêm", who)), Who: who, Extra: nsp, At: g.first})
	}
	items, n := contentTop(items)
	return items, n, nil
}

// ───────────── Báo giá ─────────────

// WeekQuotations: báo giá có phiên bản chốt / xuất (du_an_data khoá bgHist, mỗi phần tử {ver, ma, at, by...}) trong
// [from, to); mỗi dự án 1 dòng. Có v1 trong khoảng = báo giá mới khởi tạo, ghi "(mới)".
func (r *pgContent) WeekQuotations(ctx context.Context, companyID string, from, to time.Time) ([]Item, int, error) {
	rows, err := r.sel(ctx, "du_an_data", "ma_da,gia_tri,cap_nhat",
		contentCo(companyID)+"&"+database.Eq("khoa", "bgHist")+"&cap_nhat=gte."+contentTS(from), "cap_nhat.desc")
	if err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		return []Item{}, 0, nil
	}
	ps, err := r.projects(ctx, companyID)
	if err != nil {
		return nil, 0, err
	}
	byMa := map[string]*contentProj{}
	for _, p := range ps {
		byMa[p.ma] = p
	}
	items := []Item{}
	for _, row := range rows {
		ma := contentStr(row.Val("ma_da"))
		var last *omap.Map
		var at time.Time
		minVer, maxVer, isNew := 0, 0, false
		for _, e := range jsval.AsArray(row.Val("gia_tri")) {
			v := jsval.AsMap(e)
			if v == nil {
				continue
			}
			t := contentTime(v.Val("at"))
			if !contentInWin(t, from, to) {
				continue
			}
			ver, _ := strconv.Atoi(contentStr(v.Val("ver")))
			if minVer == 0 || ver < minVer {
				minVer = ver
			}
			if ver > maxVer {
				maxVer = ver
			}
			if ver == 1 {
				isNew = true
			}
			if last == nil || !t.Before(at) {
				last, at = v, t
			}
		}
		if last == nil {
			continue
		}
		title := contentStr(last.Val("ma"))
		if title == "" {
			title = "BG-" + strings.TrimPrefix(ma, "DA-")
		}
		ver := "v" + strconv.Itoa(maxVer)
		if minVer != maxVer {
			ver = "v" + strconv.Itoa(minVer) + "-v" + strconv.Itoa(maxVer)
		}
		if isNew {
			ver += " (mới)"
		}
		da := ma
		if p := byMa[ma]; p != nil {
			da = p.title()
		}
		who := contentStr(last.Val("by"))
		items = append(items, Item{Title: title, Sub: contentJoin(da, contentBy("Tạo", who), ver), Who: who, Extra: contentJoin(da, ver), At: at})
	}
	items, n := contentTop(items)
	return items, n, nil
}
