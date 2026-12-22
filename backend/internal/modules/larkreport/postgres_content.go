package larkreport

import (
	"context"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"qspro-backend/internal/modules/categories"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// pgContent: đọc dữ liệu 1 công ty cho thẻ Lark. Job chạy không có ngữ cảnh công ty -> mọi truy vấn NoScope + lọc
// cong_ty_id tường minh (bảng con du_an_data / db_bao_gia lọc qua cột ảo cong_ty_id của bảng cha).
type pgContent struct {
	db    *database.DB
	share contracts.DezonShareReader // mức sản phẩm kho chung Dezon với công ty của kênh; nil = không ẩn
}

// NewContentRepo: ContentRepo đọc PostgreSQL qua tầng database.
func NewContentRepo(db *database.DB, share contracts.DezonShareReader) ContentRepo {
	return &pgContent{db: db, share: share}
}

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

// contentLink: tham số mở đối tượng trên /qs (Item.Link) từ các cặp khoá, giá trị; bỏ cặp rỗng; không còn gì -> "".
// Giao diện đọc: da (mã dự án) + tab, sp (mã sản phẩm) + spid (id sản phẩm: mã có thể trùng nhau), ncc (tên nhà cung ứng).
func contentLink(kv ...string) string {
	v := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		if s := strings.TrimSpace(kv[i+1]); s != "" {
			v.Set(kv[i], s)
		}
	}
	return contentLinkOf(v)
}

// contentLinkOf: chuỗi link từ các tham số; không còn đối tượng nào để mở (da, sp, spid, ncc) -> "".
func contentLinkOf(v url.Values) string {
	if v.Get("da") == "" && v.Get("sp") == "" && v.Get("spid") == "" && v.Get("ncc") == "" {
		return ""
	}
	return v.Encode()
}

// contentLinkDrop: bỏ tham số key khỏi link (vd mã SP bị ẩn theo quyền); không còn đối tượng nào để mở -> "".
func contentLinkDrop(link, key string) string {
	v, err := url.ParseQuery(link)
	if err != nil {
		return ""
	}
	v.Del(key)
	return contentLinkOf(v)
}

// contentProdLink: link mở hộp "Thông tin sản phẩm" của đúng 1 sản phẩm (dòng x của db_san_pham).
func contentProdLink(x *omap.Map) string {
	return contentLink("sp", contentStr(x.Val("ma_sp")), "spid", contentStr(x.Val("id")))
}

// contentTop: sắp mới nhất trước, cắt còn maxRowsAll (thẻ chỉ lấy maxRowsSection dòng đầu: buildReport), trả kèm tổng.
func contentTop(items []Item) ([]Item, int) {
	sort.SliceStable(items, func(i, j int) bool { return items[i].At.After(items[j].At) })
	n := len(items)
	if n > maxRowsAll {
		items = items[:maxRowsAll]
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
		items = append(items, Item{Title: g.p.title(), Sub: contentJoin(contentBy("Tạo", who), extra), Who: who, Extra: extra, At: g.at,
			Link: contentLink("da", g.p.ma, "tab", "dsduan")}) // mở trang chi tiết dự án ở Danh sách dự án
	}
	items, n := contentTop(items)
	return items, n, nil
}

// contentMaxChanges: số nhãn "nội dung cập nhật" tối đa / dòng (Item.Changes); dư -> nhãn cuối "+k mục khác".
const contentMaxChanges = 6

// contentCopyGap: dữ liệu dự án / dòng bóc tách của bản nháp mới ghi trong khoảng này sau lúc tạo bản nháp = chép từ bản
// nguồn khi tạo (sao chép dự án), gộp vào nhãn "Thêm bản nháp" thay vì tính là sửa.
const contentCopyGap = time.Minute

// contentCopied: ghi lúc at của dòng du_an tạo lúc created trong [from, to) nằm trong contentCopyGap quanh lúc tạo = chép / ghi
// khi tạo, không phải sửa. Dùng chung cho thẻ (UpdatedProjects) và GET /lark-reports/changes (ProjectChanges) để hai bên khớp.
func contentCopied(created, at, from, to time.Time) bool {
	if !contentInWin(created, from, to) {
		return false
	}
	d := at.Sub(created)
	return d > -contentCopyGap && d < contentCopyGap
}

// contentChangesCap: cắt danh sách nhãn còn tối đa contentMaxChanges (nhãn cuối "+k mục khác" khi dư); rỗng -> nil.
func contentChangesCap(ls []string) []string {
	if len(ls) == 0 {
		return nil
	}
	if len(ls) > contentMaxChanges {
		k := len(ls) - (contentMaxChanges - 1)
		ls = append(ls[:contentMaxChanges-1:contentMaxChanges-1], "+"+strconv.Itoa(k)+" mục khác")
	}
	return ls
}

// contentWinLink: link mục cập nhật kèm khoảng của báo cáo (cf, ct = giây Unix; ct làm tròn lên như allURL) để giao diện
// hiện hộp "Nội dung cập nhật" của đúng khoảng đó; link rỗng giữ rỗng.
func contentWinLink(link string, from, to time.Time) string {
	if link == "" {
		return ""
	}
	v, err := url.ParseQuery(link)
	if err != nil {
		return link
	}
	ct := to.Unix()
	if to.Nanosecond() > 0 {
		ct++
	}
	v.Set("cf", strconv.FormatInt(from.Unix(), 10))
	v.Set("ct", strconv.FormatInt(ct, 10))
	return contentLinkOf(v)
}

// contentProjChanges: nhãn nội dung cập nhật của 1 nhóm dự án theo thứ tự cố định: thông tin dự án ("Thông tin dự án", có tên
// trường đã sửa thì "Thông tin dự án: <trường>, <trường>"), nhãn dữ liệu dự án (sắp theo chữ, "Dữ liệu khác" cuối),
// "Bóc tách: thêm N dòng", "Thêm bản nháp"; đã cắt contentChangesCap.
func contentProjChanges(info bool, fields []string, data map[string]bool, lines int, draft bool) []string {
	out := []string{}
	if len(fields) > 0 {
		out = append(out, "Thông tin dự án: "+strings.Join(fields, ", "))
	} else if info {
		out = append(out, "Thông tin dự án")
	}
	ds, other := []string{}, false
	for l := range data {
		if l == changeDataLabel("") {
			other = true
			continue
		}
		ds = append(ds, l)
	}
	sort.Strings(ds)
	out = append(out, ds...)
	if other {
		out = append(out, changeDataLabel(""))
	}
	if lines > 0 {
		out = append(out, "Bóc tách: thêm "+strconv.Itoa(lines)+" dòng")
	}
	if draft {
		out = append(out, "Thêm bản nháp")
	}
	return contentChangesCap(out)
}

// contentProjUpd: các phần đã đổi của 1 nhóm dự án trong [from, to), dòng bóc tách giữ theo hạng mục để cắt theo quyền
// hạng mục của người xem ("Xem tất cả": Item.upd) trước khi lập nhãn (apply).
type contentProjUpd struct {
	info     bool
	fields   []string        // tên trường thông tin đã sửa (projectInfoRows), theo thời gian, không lặp
	data     map[string]bool // nhãn dữ liệu dự án đã ghi
	draft    bool
	at       time.Time // thay đổi mới nhất ngoài dòng bóc tách
	ma       string    // bản nháp của thay đổi đó
	cats     map[string]*contentCatLines
	base     string // bản nháp mở khi không biết thay đổi mới nhất ở bản nào
	from, to time.Time
}

// contentCatLines: dòng bóc tách thêm của 1 hạng mục (mã cây TREE; "" = không hạng mục).
type contentCatLines struct {
	n  int
	at time.Time // dòng mới nhất
	ma string    // bản nháp của dòng đó
}

// mark: ghi nhận 1 thay đổi (ngoài dòng bóc tách) lúc at ở bản nháp ma; giữ cái mới nhất.
func (u *contentProjUpd) mark(at time.Time, ma string) {
	if u.ma == "" || !at.Before(u.at) {
		u.at, u.ma = at, ma
	}
}

// line: ghi nhận 1 dòng bóc tách thêm lúc at ở bản nháp ma, hạng mục cat.
func (u *contentProjUpd) line(cat string, at time.Time, ma string) {
	c := u.cats[cat]
	if c == nil {
		c = &contentCatLines{}
		u.cats[cat] = c
	}
	c.n++
	if c.ma == "" || !at.Before(c.at) {
		c.at, c.ma = at, ma
	}
}

// apply: đặt Changes, At, Link (bản nháp có thay đổi mới nhất, kèm khoảng) của dòng, bỏ dòng bóc tách thuộc hạng mục
// hidden(cat) (nil = không bỏ); không còn thay đổi nào -> false.
func (u *contentProjUpd) apply(it *Item, hidden func(cat string) bool) bool {
	lines, at, ma := 0, u.at, u.ma
	cats := make([]string, 0, len(u.cats))
	for c := range u.cats {
		cats = append(cats, c)
	}
	sort.Strings(cats)
	for _, c := range cats {
		if c != "" && hidden != nil && hidden(c) {
			continue
		}
		l := u.cats[c]
		lines += l.n
		if ma == "" || l.at.After(at) {
			at, ma = l.at, l.ma
		}
	}
	ch := contentProjChanges(u.info, u.fields, u.data, lines, u.draft)
	if len(ch) == 0 {
		return false
	}
	if ma == "" {
		ma = u.base
	}
	it.Changes, it.At = ch, at
	it.Link = contentWinLink(contentLink("da", ma, "tab", "dsduan"), u.from, u.to)
	return true
}

// UpdatedProjects: dự án cũ (nhóm có dòng tạo trước from) có thay đổi trong [from, to): sửa thông tin (cap_nhat; tên trường
// từ projectInfoRows), ghi dữ liệu dự án (du_an_data: tờ bìa, phần thô, báo giá...; bỏ khoá chỉ là cách hiện bảng,
// changeDataSkip), thêm dòng bóc tách, hoặc thêm bản nháp. Item.Changes = các phần đã đổi (contentProjChanges); link mở bản
// nháp có thay đổi mới nhất, mang khoảng (contentWinLink); Item.upd giữ dòng bóc tách theo hạng mục để "Xem tất cả" cắt quyền.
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
		who  []string
		seen map[string]bool
		upd  *contentProjUpd
	}
	gs, order := map[string]*grp{}, []string{}
	addWho := func(g *grp, who string) {
		if who != "" && !g.seen[strings.ToLower(who)] {
			g.seen[strings.ToLower(who)] = true
			g.who = append(g.who, who)
		}
	}
	touch := func(p *contentProj, at time.Time, who string) *grp {
		if p == nil || !old[p.groupKey()] || !contentInWin(at, from, to) {
			return nil
		}
		g := gs[p.groupKey()]
		if g == nil {
			g = &grp{p: p, seen: map[string]bool{}, upd: &contentProjUpd{data: map[string]bool{}, cats: map[string]*contentCatLines{},
				base: p.ma, from: from, to: to}}
			gs[p.groupKey()] = g
			order = append(order, p.groupKey())
		}
		addWho(g, who)
		return g
	}
	// copied: ghi lúc tạo bản nháp mới trong khoảng (chép từ bản nguồn), không phải sửa
	copied := func(p *contentProj, at time.Time) bool { return p != nil && contentCopied(p.ngayTao, at, from, to) }
	name := r.userNames(ctx, companyID)
	for _, p := range ps {
		who := ""
		if p.nguoiSua != "" {
			who = name(p.nguoiSua)
		}
		if g := touch(p, p.capNhat, who); g != nil && !copied(p, p.capNhat) {
			g.upd.info = true
			g.upd.mark(p.capNhat, p.ma)
		}
		if g := touch(p, p.ngayTao, ""); g != nil {
			g.upd.draft = true
			g.upd.mark(p.ngayTao, p.ma)
		}
	}
	data, err := r.sel(ctx, "du_an_data", "ma_da,khoa,cap_nhat,nguoi_sua", contentCo(companyID)+"&"+contentIn("cap_nhat", from, to), "cap_nhat.desc")
	if err != nil {
		return nil, 0, err
	}
	for _, d := range data {
		khoa := contentStr(d.Val("khoa"))
		if changeDataSkip(khoa) { // chỉ là cách hiện bảng: không tính là cập nhật
			continue
		}
		who := contentStr(d.Val("nguoi_sua"))
		if who != "" {
			who = name(who)
		}
		p, at := byMa[contentStr(d.Val("ma_da"))], contentTime(d.Val("cap_nhat"))
		if g := touch(p, at, who); g != nil && !copied(p, at) {
			g.upd.data[changeDataLabel(khoa)] = true
			g.upd.mark(at, p.ma)
		}
	}
	lines, err := r.sel(ctx, "db_bao_gia", "ma_du_an,nhom,created_at", contentCo(companyID)+"&"+contentIn("created_at", from, to), "")
	if err != nil {
		return nil, 0, err
	}
	for _, l := range lines {
		p, at := byMa[contentStr(l.Val("ma_du_an"))], contentTime(l.Val("created_at"))
		if g := touch(p, at, ""); g != nil && !copied(p, at) {
			g.upd.line(contentStr(l.Val("nhom")), at, p.ma)
		}
	}
	// tên trường thông tin đã sửa (lịch sử dự án): 1 truy vấn cả công ty trong khoảng (không phụ thuộc cap_nhat: dự án sửa
	// trong khoảng rồi sửa tiếp sau "to" vẫn có); bỏ dòng ghi lúc tạo bản nháp mới (chép khi tạo, như ProjectChanges)
	cs, err := r.projectInfoRows(ctx, companyID, nil, from, to, projInfoLimit)
	if err != nil {
		return nil, 0, err
	}
	for _, c := range cs {
		p, f := byMa[c.ma], strings.TrimSpace(c.What)
		if p == nil || f == "" {
			continue
		}
		who := c.Who
		if who != "" {
			who = name(who)
		}
		g := touch(p, c.At, who)
		if g == nil || copied(p, c.At) {
			continue
		}
		if !slices.Contains(g.upd.fields, f) {
			g.upd.fields = append(g.upd.fields, f)
		}
		g.upd.info = true
		g.upd.mark(c.At, p.ma)
	}
	items := make([]Item, 0, len(gs))
	for _, k := range order {
		g := gs[k]
		who := g.who
		if len(who) > 2 {
			who = append(who[:2:2], "+"+strconv.Itoa(len(g.who)-2))
		}
		whoS := strings.Join(who, ", ")
		sub := contentBy("Sửa", whoS)
		if sub == "" {
			sub = g.p.khach
		}
		it := Item{Title: g.p.title(), Sub: sub, Who: whoS, Extra: g.p.khach, upd: g.upd}
		if !g.upd.apply(&it, nil) {
			continue
		}
		items = append(items, it)
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Title < items[j].Title })
	items, n := contentTop(items)
	return items, n, nil
}

// ───────────── Sản phẩm ─────────────

// contentOwner: khoá chủ của dòng sản phẩm x (người tạo + thương hiệu, contracts.OwnerKey) cho quyền theo người tạo / mức theo
// thương hiệu ở "Xem tất cả"; chỉ dùng nội bộ (Item.owners), không ra thẻ / JSON.
func contentOwner(x *omap.Map) string {
	return contracts.OwnerKey(contentStr(x.Val("nguoi_tao")), contentStr(x.Val("thuong_hieu")))
}

func contentProdTitle(x *omap.Map) string {
	if t := contentStr(x.Val("ten_sp")); t != "" {
		return t
	}
	return contentStr(x.Val("ma_sp"))
}

func (r *pgContent) newProductRows(ctx context.Context, companyID string, from, to time.Time) ([]*omap.Map, error) {
	return r.sel(ctx, "db_san_pham", "id,ma_sp,ten_sp,thuong_hieu,nha_cung_cap,nguoi_tao,ngay_tao",
		contentCo(companyID)+"&"+contentIn("ngay_tao", from, to), "ngay_tao.desc")
}

// NewProducts: sản phẩm của công ty tạo trong [from, to). Đọc thẳng bảng sản phẩm của công ty nên chỉ có sản phẩm còn tồn tại
// (xoá là xoá dòng); mỗi dòng 1 sản phẩm, link mang id (contentProdLink) vì mã có thể trùng giữa các biến thể / nhà cung cấp.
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
			At: contentTime(x.Val("ngay_tao")), Link: contentProdLink(x),
			owners: []string{contentOwner(x)}, ma: contentStr(x.Val("ma_sp"))})
	}
	items, n := contentTop(items)
	return items, n, nil
}

// UpdatedProducts: sản phẩm tạo trước from, sửa trong [from, to). Item.Changes = tên các trường đã sửa trong khoảng
// (contentProdChanges); link mang khoảng (contentWinLink).
func (r *pgContent) UpdatedProducts(ctx context.Context, companyID string, from, to time.Time) ([]Item, int, error) {
	rows, err := r.sel(ctx, "db_san_pham", "id,ma_sp,ten_sp,thuong_hieu,nha_cung_cap,nguoi_tao,nguoi_sua,ngay_cap_nhat",
		contentCo(companyID)+"&"+contentIn("ngay_cap_nhat", from, to)+"&"+contentBefore("ngay_tao", from), "ngay_cap_nhat.desc")
	if err != nil {
		return nil, 0, err
	}
	fields, err := r.prodChangedFields(ctx, companyID, rows, from, to)
	if err != nil {
		return nil, 0, err
	}
	name := r.userNames(ctx, companyID)
	items := make([]Item, 0, len(rows))
	for _, x := range rows {
		who, brand, ma := name(contentStr(x.Val("nguoi_sua"))), contentStr(x.Val("thuong_hieu")), contentStr(x.Val("ma_sp"))
		items = append(items, Item{Title: contentProdTitle(x), Sub: contentJoin(brand, contentBy("Sửa", who)), Who: who, Extra: brand,
			At: contentTime(x.Val("ngay_cap_nhat")), Link: contentWinLink(contentProdLink(x), from, to),
			Changes: contentProdChanges(fields[ma]), owners: []string{contentOwner(x)}, ma: ma})
	}
	items, n := contentTop(items)
	return items, n, nil
}

// contentProdCreate: trường lịch sử ghi lúc tạo sản phẩm (không phải sửa).
const contentProdCreate = "TẠO SẢN PHẨM"

// contentProdSkip: trường lịch sử không phải "sửa" sản phẩm đang có: tạo sản phẩm, xoá sản phẩm (= materials lsXoaSP; sản phẩm
// trong danh sách còn tồn tại nên dòng xoá là của sản phẩm khác cùng mã).
func contentProdSkip(f string) bool {
	switch strings.ToUpper(strings.TrimSpace(f)) {
	case "", contentProdCreate, "XOÁ SẢN PHẨM", "XÓA SẢN PHẨM":
		return true
	}
	return false
}

// prodChangedFields: mã SP -> tên trường (db_san_pham_history.field, theo thời điểm, không lặp) sửa trong [from, to) của
// công ty, bỏ trường tạo / xoá sản phẩm (contentProdSkip). Lịch sử chỉ lưu mã nên các sản phẩm trùng mã dùng chung danh sách của mã.
func (r *pgContent) prodChangedFields(ctx context.Context, companyID string, rows []*omap.Map, from, to time.Time) (map[string][]string, error) {
	codes, seen := []string{}, map[string]bool{}
	for _, x := range rows {
		if ma := contentStr(x.Val("ma_sp")); ma != "" && !seen[ma] {
			seen[ma] = true
			codes = append(codes, ma)
		}
	}
	sort.Strings(codes)
	out, dup := map[string][]string{}, map[string]bool{}
	for i := 0; i < len(codes); i += contentInChunk {
		chunk := codes[i:min(i+contentInChunk, len(codes))]
		hs, err := r.sel(ctx, "db_san_pham_history", "ma_sp,field,changed_at",
			contentCo(companyID)+"&"+contentIn("changed_at", from, to)+"&"+contentInList("ma_sp", chunk), "changed_at.asc,id.asc")
		if err != nil {
			return nil, err
		}
		for _, h := range hs {
			ma, f := contentStr(h.Val("ma_sp")), contentStr(h.Val("field"))
			if contentProdSkip(f) || dup[ma+"\x00"+f] {
				continue
			}
			dup[ma+"\x00"+f] = true
			out[ma] = append(out[ma], f)
		}
	}
	return out, nil
}

// contentProdChanges: nhãn nội dung cập nhật của sản phẩm từ tên trường lịch sử (changeFieldLabel, không lặp); không có lịch sử
// trong khoảng -> "Sửa sản phẩm". Đã cắt contentChangesCap.
func contentProdChanges(fields []string) []string {
	out, seen := []string{}, map[string]bool{}
	for _, f := range fields {
		if l := changeFieldLabel(f); l != "" && !seen[l] {
			seen[l] = true
			out = append(out, l)
		}
	}
	if len(out) == 0 {
		out = append(out, "Sửa sản phẩm")
	}
	return contentChangesCap(out)
}

// NewSuppliers: thương hiệu có sản phẩm tạo trong [from, to) mà chưa có sản phẩm nào của công ty tạo trước from
// (so tên không phân biệt hoa thường / khoảng trắng). Hồ sơ nhà cung cấp (nccInfo) không có thời điểm tạo nên không dùng.
func (r *pgContent) NewSuppliers(ctx context.Context, companyID string, from, to time.Time) ([]Item, int, error) {
	rows, err := r.newProductRows(ctx, companyID, from, to)
	if err != nil {
		return nil, 0, err
	}
	type grp struct {
		brand  string
		first  time.Time
		who    string
		count  int
		owners []string // khoá chủ (contentOwner, không lặp) của mọi sản phẩm trong nhóm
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
		if o := contentOwner(x); !slices.Contains(g.owners, o) {
			g.owners = append(g.owners, o)
		}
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
		items = append(items, Item{Title: g.brand, Sub: contentJoin(nsp, contentBy("Thêm", who)), Who: who, Extra: nsp, At: g.first,
			Link: contentLink("ncc", g.brand), owners: g.owners})
	}
	items, n := contentTop(items)
	return items, n, nil
}

// ───────────── Báo giá ─────────────

// WeekQuotations: báo giá có phiên bản chốt / xuất (du_an_data khoá bgHist, mỗi phần tử {ver, ma, at, by...}) trong
// [from, to); mỗi dự án 1 dòng. Có v1 trong khoảng = báo giá mới khởi tạo, ghi "(mới)". Link mở Xuất báo giá ở phiên bản
// mới nhất trong khoảng: "da=<mã>&tab=export&ver=<số phiên bản>".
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
		p := byMa[ma]
		if p == nil { // dự án không còn trong công ty -> không tính
			continue
		}
		da := p.title()
		who := contentStr(last.Val("by"))
		verS := contentStr(last.Val("ver")) // phiên bản mở ở Xuất báo giá: mới nhất trong khoảng
		if maxVer > 0 {
			verS = strconv.Itoa(maxVer)
		}
		items = append(items, Item{Title: title, Sub: contentJoin(da, contentBy("Tạo", who), ver), Who: who, Extra: contentJoin(da, ver), At: at,
			Link: contentLink("da", ma, "tab", "export", "ver", verS)})
	}
	items, n := contentTop(items)
	return items, n, nil
}

// ───────────── Sản phẩm ghi danh vào dự án ─────────────

// contentInList: bộ lọc col=in.(...) cho danh sách chuỗi; mỗi giá trị bọc "..." (thoát \ và " bằng \) rồi mã hoá URL,
// nên dấu phẩy, ngoặc, nháy, khoảng trắng, & trong giá trị không làm vỡ bộ lọc.
func contentInList(col string, vals []string) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		v = strings.ReplaceAll(strings.ReplaceAll(v, `\`, `\\`), `"`, `\"`)
		parts[i] = jsval.EncodeURIComponent(`"` + v + `"`)
	}
	return col + "=in.(" + strings.Join(parts, ",") + ")"
}

// contentInChunk: số giá trị tối đa trong 1 bộ lọc in.(...).
const contentInChunk = 200

// ProjectProducts: sản phẩm có dòng bóc tách thêm vào dự án trong [from, to); mỗi (dự án, sản phẩm, hạng mục) 1 dòng,
// cộng số lượng (1 dòng chỉ thuộc 1 hạng mục để lọc quyền theo hạng mục đúng).
// Chỉ tính dòng trỏ được tới 1 sản phẩm còn trong công ty (hoặc kho chung Dezon công ty được dùng): contentProdIdx.match;
// dòng tự nhập / trỏ sản phẩm đã xoá không tính. Link mở đúng sản phẩm đó (contentProdLink), chủ = chủ của sản phẩm đó.
// Dự án = nhóm các bản nháp cùng tên; cột Dự án hiện tên bản nháp có dòng (dòng mới nhất), Item.ProjLink mở bản nháp đó ở tab
// Dự án. Sản phẩm đã có dòng trong nhóm trước from (vd chép sang bản nháp mới, ở bất kỳ hạng mục nào) không tính.
// Bảng dòng không lưu người thêm nên cột người để trống.
func (r *pgContent) ProjectProducts(ctx context.Context, companyID string, from, to time.Time) ([]Item, int, error) {
	const lineCols = "ma_du_an,ma_sp,ten_sp,thuong_hieu,nha_cung_cap,kich_thuoc,tu_nhap,extra"
	lines, err := r.sel(ctx, "db_bao_gia", lineCols+",dvt,so_luong,nhom,created_at",
		contentCo(companyID)+"&"+contentIn("created_at", from, to), "created_at.asc")
	if err != nil {
		return nil, 0, err
	}
	if len(lines) == 0 {
		return []Item{}, 0, nil
	}
	ps, err := r.projects(ctx, companyID)
	if err != nil {
		return nil, 0, err
	}
	byMa, members := map[string]*contentProj{}, map[string][]string{}
	for _, p := range ps {
		byMa[p.ma] = p
		members[p.groupKey()] = append(members[p.groupKey()], p.ma)
	}
	idx, err := r.prodIndex(ctx, companyID)
	if err != nil {
		return nil, 0, err
	}
	type grp struct {
		p             *contentProj // bản nháp có dòng mới nhất
		prod          string       // khoá (nhóm dự án, id sản phẩm), so với dòng có từ trước
		sp            *omap.Map    // sản phẩm nguồn
		th, dvt, nhom string
		sl            float64
		at            time.Time
	}
	gs, order, touched := map[string]*grp{}, []string{}, map[string]bool{}
	for _, x := range lines {
		p := byMa[contentStr(x.Val("ma_du_an"))]
		if p == nil {
			continue
		}
		sp := idx.match(x)
		if sp == nil {
			continue
		}
		nhom := contentStr(x.Val("nhom"))
		prod := p.groupKey() + "\x00" + contentStr(sp.Val("id"))
		k := prod + "\x00" + nhom
		g := gs[k]
		if g == nil {
			g = &grp{p: p, prod: prod, sp: sp, th: contentStr(sp.Val("thuong_hieu")), dvt: contentStr(x.Val("dvt")), nhom: nhom}
			if g.th == "" {
				g.th = contentStr(x.Val("thuong_hieu"))
			}
			gs[k] = g
			order = append(order, k)
			touched[p.groupKey()] = true
		}
		g.sl += jsval.Num0(x.Val("so_luong"))
		if at := contentTime(x.Val("created_at")); !at.Before(g.at) {
			g.at, g.p = at, p
		}
	}
	codes := []string{}
	for gk := range touched {
		codes = append(codes, members[gk]...)
	}
	sort.Strings(codes)
	old := map[string]bool{} // (nhóm dự án, id sản phẩm) đã có dòng trước from
	for i := 0; i < len(codes); i += contentInChunk {
		chunk := codes[i:min(i+contentInChunk, len(codes))]
		olds, err := r.sel(ctx, "db_bao_gia", lineCols,
			contentCo(companyID)+"&"+contentInList("ma_du_an", chunk)+"&"+contentBefore("created_at", from), "")
		if err != nil {
			return nil, 0, err
		}
		for _, x := range olds {
			if p, sp := byMa[contentStr(x.Val("ma_du_an"))], idx.match(x); p != nil && sp != nil {
				old[p.groupKey()+"\x00"+contentStr(sp.Val("id"))] = true
			}
		}
	}
	items := []Item{}
	for _, k := range order {
		g := gs[k]
		if old[g.prod] {
			continue
		}
		title := contentProdTitle(g.sp) // tên của sản phẩm khớp được = tên ở hộp "Thông tin sản phẩm" mà link mở
		hm := ""
		if g.nhom != "" {
			hm = "Hạng mục " + g.nhom
		}
		sl := strings.TrimSpace(strings.Replace(jsval.NumberToString(g.sl), ".", ",", 1) + " " + g.dvt) // số lẻ dấu phẩy
		items = append(items, Item{Title: title, Sub: contentJoin(g.p.title(), hm, g.th, "SL "+sl), Who: sl, Extra: g.p.title(), At: g.at,
			Link: contentProdLink(g.sp), ProjLink: contentLink("da", g.p.ma, "tab", "dsduan"), cat: g.nhom, owners: []string{contentOwner(g.sp)}, ma: contentStr(g.sp.Val("ma_sp"))})
	}
	items, n := contentTop(items)
	return items, n, nil
}

// contentProdIdx: sản phẩm còn tồn tại mà dòng bóc tách của công ty có thể trỏ tới: của công ty trước, rồi kho chung Dezon
// (nếu công ty được dùng, bỏ bản bị sản phẩm riêng đè và bản ở mức Ẩn với công ty); tra theo id, mã (không phân biệt hoa thường), tên.
// byID của bản kho chung bị đè trỏ sang bản riêng đè nó (danh mục giao diện chỉ hiện bản riêng).
type contentProdIdx struct {
	byID           map[string]*omap.Map
	byCode, byName map[string][]*omap.Map
}

// contentProdCols: cột sản phẩm để khớp dòng bóc tách, lập link, khoá chủ (contentOwner) và khoá biến thể (contentVariantKey).
const contentProdCols = "id,ma_sp,ten_sp,thuong_hieu,nha_cung_cap,kich_thuoc,nguoi_tao,nganh,hang_muc,cong_suat_w,nhiet_do_mau_k,goc_chieu_deg,mau_sac"

func (r *pgContent) prodIndex(ctx context.Context, companyID string) (*contentProdIdx, error) {
	own, err := r.sel(ctx, "db_san_pham", contentProdCols, contentCo(companyID), "id.asc")
	if err != nil {
		return nil, err
	}
	dz, err := r.sharedCo(ctx, companyID)
	if err != nil {
		return nil, err
	}
	var shared []*omap.Map
	var sh *contracts.DezonShare
	if dz != "" {
		if r.share != nil { // mức theo công ty của kênh, không theo phiên (super xem kênh công ty khác, job không có phiên);
			// ctx không có UID: chỉ định nhà cung cấp là hợp của mọi tài khoản công ty
			if sh, err = r.share.ShareOf(tenant.With(ctx, tenant.Ctx{CongTyID: companyID})); err != nil {
				return nil, err
			}
		}
		if shared, err = r.sel(ctx, "db_san_pham", contentProdCols, contentCo(dz), "id.asc"); err != nil {
			return nil, err
		}
	}
	return newContentProdIdx(own, shared, sh), nil
}

// newContentProdIdx: lập chỉ mục từ sản phẩm của công ty (own) và kho chung (shared). Bản kho chung bị đè theo đúng luật
// materials.ghepKhoChung (khoaBienThe + biDe): cùng mã + 4 trục, thêm kích thước khi bản kho chung có trục kích thước.
// Bản kho chung ở mức Ẩn với công ty (sh) bị bỏ, trừ khi có bản riêng đè (id vẫn trỏ sang bản riêng).
func newContentProdIdx(own, shared []*omap.Map, sh *contracts.DezonShare) *contentProdIdx {
	ix := &contentProdIdx{byID: map[string]*omap.Map{}, byCode: map[string][]*omap.Map{}, byName: map[string][]*omap.Map{}}
	add := func(x *omap.Map) {
		ix.byID[contentStr(x.Val("id"))] = x
		if c := contentNorm(contentStr(x.Val("ma_sp"))); c != "" {
			ix.byCode[c] = append(ix.byCode[c], x)
		}
		if t := contentNorm(contentStr(x.Val("ten_sp"))); t != "" {
			ix.byName[t] = append(ix.byName[t], x)
		}
	}
	has := map[string][]*omap.Map{}
	for _, x := range own {
		add(x)
		k := contentVariantKey(x)
		has[k] = append(has[k], x)
	}
	for _, x := range shared {
		if p := contentOverrider(has[contentVariantKey(x)], x); p != nil {
			ix.byID[contentStr(x.Val("id"))] = p
			continue
		}
		if sh.ProductLevelOf(contentStr(x.Val("thuong_hieu")), contentStr(x.Val("nha_cung_cap"))) == "hidden" {
			continue
		}
		add(x)
	}
	return ix
}

// contentVariantKey = materials.khoaBienThe trên dòng db_san_pham: mã + công suất + nhiệt độ màu + góc chiếu + màu sắc,
// định dạng như prodToObj (fmtUnit / fmtList) để "10" và "10W" cùng khoá.
func contentVariantKey(x *omap.Map) string {
	return jsval.S(x.Val("ma_sp")) + "|" + contentFmtUnit(x.Val("cong_suat_w"), "W") + "|" + contentFmtList(x.Val("nhiet_do_mau_k"), "K") + "|" +
		contentFmtList(x.Val("goc_chieu_deg"), "°") + "|" + jsval.S(x.Val("mau_sac"))
}

// contentOverrider = materials.biDe: sản phẩm riêng (cùng contentVariantKey, trong ps) đè bản kho chung x; nil = không bị đè.
// Không có trục kích thước thì cùng khoá là đủ (lấy bản riêng đầu tiên); có thì kích thước phải bằng nhau (rỗng = null).
func contentOverrider(ps []*omap.Map, x *omap.Map) *omap.Map {
	if len(ps) == 0 {
		return nil
	}
	if !contentSizeAxis(x) {
		return ps[0]
	}
	kt := jsval.S(x.Val("kich_thuoc"))
	for _, p := range ps {
		if jsval.S(p.Val("kich_thuoc")) == kt {
			return p
		}
	}
	return nil
}

// contentSizeAxis = materials.coTrucKichThuoc: kích thước là trục biến thể khi ngành vs / sơn hoặc dòng có kích thước.
func contentSizeAxis(x *omap.Map) bool {
	ng := x.Val("nganh")
	if !jsval.Truthy(ng) {
		ng = categories.NganhCua("", x.Val("hang_muc"))
	}
	return ng == "vs" || ng == "son" || ng == "son2" || jsval.Truthy(x.Val("kich_thuoc"))
}

// contentFmtUnit = materials.fmtUnit: thêm đơn vị khi chưa có.
func contentFmtUnit(v any, unit string) string {
	if jsval.IsNullish(v) || v == "" {
		return ""
	}
	t := jsval.ToString(v)
	if contentEndsFold(t, unit) {
		return t
	}
	return t + unit
}

// contentFmtList = materials.fmtList: danh sách cách nhau dấu phẩy, thêm đơn vị cho từng phần tử.
func contentFmtList(v any, unit string) string {
	out := []string{}
	for _, x := range strings.Split(jsval.S(v), ",") {
		if x = jsval.Trim(x); x == "" {
			continue
		}
		if !contentEndsFold(x, unit) {
			x += unit
		}
		out = append(out, x)
	}
	return strings.Join(out, ", ")
}

// contentEndsFold = materials.endsWithFold: t kết thúc bằng unit, không phân biệt hoa thường ASCII.
func contentEndsFold(t, unit string) bool {
	return len(t) >= len(unit) && strings.EqualFold(t[len(t)-len(unit):], unit)
}

// sharedCo: id công ty chính (cong_ty.la_cong_ty_chinh) nếu công ty được dùng kho chung (cong_ty.dung_sp_dezon, như
// materials.spChungID); không được dùng / không có công ty chính / chính là công ty chính -> "".
func (r *pgContent) sharedCo(ctx context.Context, companyID string) (string, error) {
	me, err := r.sel(ctx, "cong_ty", "dung_sp_dezon", database.Eq("id", companyID), "")
	if err != nil {
		if strings.Contains(err.Error(), "dung_sp_dezon") { // database chưa có cột
			return "", nil
		}
		return "", err
	}
	if len(me) == 0 || me[0].Val("dung_sp_dezon") != true {
		return "", nil
	}
	// NoScope: tra công ty chính là truy cập xuyên công ty có chủ ý (kho chung thuộc công ty khác), chỉ đọc id
	dz, err := r.db.Select(ctx, "cong_ty", database.SelectOpt{Select: "id", Filter: "la_cong_ty_chinh=is.true", Limit: 1, NoScope: true})
	if err != nil || len(dz) == 0 {
		return "", err
	}
	if id := contentStr(dz[0].Val("id")); id != companyID {
		return id, nil
	}
	return "", nil
}

// match: sản phẩm của dòng bóc tách x. Dòng tự nhập (tu_nhap) -> nil. Dòng có extra.spId -> đúng sản phẩm đó (bản kho chung
// bị đè -> bản riêng đè nó), id không còn (sản phẩm đã xoá) -> nil, không khớp lại theo mã. Dòng không có spId: theo mã
// (dòng không mã: theo tên); nhiều sản phẩm cùng mã -> sản phẩm khớp nhiều nhất tên > thương hiệu > nhà cung cấp > kích thước,
// ngang nhau lấy của công ty, id nhỏ trước.
func (ix *contentProdIdx) match(x *omap.Map) *omap.Map {
	if jsval.Truthy(x.Val("tu_nhap")) {
		return nil
	}
	if id := contentStr(jsval.AsMap(x.Val("extra")).Val("spId")); id != "" {
		return ix.byID[id]
	}
	var cands []*omap.Map
	if code := contentNorm(contentStr(x.Val("ma_sp"))); code != "" {
		cands = ix.byCode[code]
	} else if ten := contentNorm(contentStr(x.Val("ten_sp"))); ten != "" {
		cands = ix.byName[ten]
	}
	var best *omap.Map
	top := -1
	for _, p := range cands {
		n := 0
		for i, k := range []string{"kich_thuoc", "nha_cung_cap", "thuong_hieu", "ten_sp"} { // tên nặng nhất
			if contentNorm(contentStr(p.Val(k))) == contentNorm(contentStr(x.Val(k))) {
				n += 1 << i
			}
		}
		if n > top {
			best, top = p, n
		}
	}
	return best
}
