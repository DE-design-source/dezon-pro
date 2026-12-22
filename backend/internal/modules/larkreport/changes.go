package larkreport

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"qspro-backend/internal/modules/categories"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// Đọc chi tiết thay đổi (GET /lark-reports/changes) trên PostgreSQL: cài ChangesRepo cho pgContent. Như phần còn lại của
// pgContent, mọi truy vấn NoScope + lọc cong_ty_id tường minh (bảng con du_an_data / db_bao_gia qua cột ảo của bảng cha).

const (
	chgHistLimit = 2000 // số dòng lịch sử sản phẩm đọc tối đa trong 1 khoảng (service chỉ trả chgMax dòng)
	chgNccLimit  = 500  // = materials.lsThToiDa: chạm mức này = không chắc đọc đủ dòng đổi thương hiệu
	chgCreateSP  = contentProdCreate
	chgDeleteSP  = "XOÁ SẢN PHẨM" // = materials.lsXoaSP
)

var _ ChangesRepo = (*pgContent)(nil)

func (r *pgContent) selLimit(ctx context.Context, tbl, cols, filter, order string, limit int) ([]*omap.Map, error) {
	return r.db.Select(ctx, tbl, database.SelectOpt{Select: cols, Filter: filter, Order: order, Limit: limit, NoScope: true})
}

// chgProj: 1 dòng du_an của nhóm dự án.
type chgProj struct {
	ma, ten, banNhap   string
	nguoiTao, nguoiSua string
	ngayTao, capNhat   time.Time
}

func (p *chgProj) group() string {
	if k := contentNorm(p.ten); k != "" {
		return k
	}
	return "#" + p.ma
}

// draft: tên bản nháp (ten_ban_nhap, trống -> mã dự án).
func (p *chgProj) draft() string {
	if p.banNhap != "" {
		return p.banNhap
	}
	return p.ma
}

// ProjectChanges: dự án ma (cả nhóm bản nháp cùng tên, như giao diện QS gộp) - sửa thông tin (cap_nhat), tạo dự án / thêm bản
// nháp (ngay_tao), từng khoá du_an_data ghi trong khoảng, dòng bóc tách thêm (gộp theo ngày VN + hạng mục + bản nháp).
func (r *pgContent) ProjectChanges(ctx context.Context, companyID, ma string, from, to time.Time) (*ProjectChanges, error) {
	rows, err := r.sel(ctx, "du_an", "ma_da,ten_du_an,ten_ban_nhap,nguoi_tao,nguoi_sua,ngay_tao,cap_nhat", contentCo(companyID), "ngay_tao.asc")
	if err != nil {
		return nil, err
	}
	var me *chgProj
	all := make([]*chgProj, 0, len(rows))
	for _, x := range rows {
		p := &chgProj{ma: contentStr(x.Val("ma_da")), ten: contentStr(x.Val("ten_du_an")), banNhap: contentStr(x.Val("ten_ban_nhap")),
			nguoiTao: contentStr(x.Val("nguoi_tao")), nguoiSua: contentStr(x.Val("nguoi_sua")),
			ngayTao: contentTime(x.Val("ngay_tao")), capNhat: contentTime(x.Val("cap_nhat"))}
		all = append(all, p)
		if p.ma == ma {
			me = p
		}
	}
	if me == nil {
		return nil, nil
	}
	var grp []*chgProj
	byMa := map[string]*chgProj{}
	for _, p := range all {
		if p.group() == me.group() {
			grp = append(grp, p)
			byMa[p.ma] = p
		}
	}
	first := grp[0] // ngay_tao.asc: bản tạo đầu tiên của nhóm (ngày trống đứng đầu)
	title := first.ten
	if title == "" {
		title = first.ma
	}
	multi := len(grp) > 1
	draftOf := func(p *chgProj) string {
		if multi && p != nil {
			return p.draft()
		}
		return ""
	}
	name := r.userNames(ctx, companyID)
	nameOf := func(u string) string {
		if u = strings.TrimSpace(u); u == "" {
			return ""
		}
		return name(u)
	}
	out := &ProjectChanges{Title: title}
	mas := make([]string, 0, len(grp))
	for _, p := range grp {
		if p.ma != "" {
			mas = append(mas, p.ma)
		}
	}
	// dữ liệu / dòng chép khi tạo bản nháp (contentCopied) đã gộp vào "Thêm bản nháp" / "Tạo dự án", như thẻ
	copied := func(ma string, at time.Time) bool {
		p := byMa[ma]
		return p != nil && contentCopied(p.ngayTao, at, from, to)
	}
	// từng trường thông tin đã sửa (lịch sử dự án); bản nháp có dòng lịch sử trong khoảng thì bỏ dòng "Thông tin dự án" chung
	var info []Change
	if len(mas) > 0 {
		if info, err = r.projectInfoChanges(ctx, companyID, mas, from, to); err != nil {
			return nil, err
		}
	}
	infoAll, infoMa := false, map[string]bool{}
	for _, c := range info {
		if c.ma != "" && copied(c.ma, c.At) {
			continue
		}
		if c.ma == "" {
			infoAll = true
		} else {
			infoMa[c.ma] = true
		}
		out.Changes = append(out.Changes, c)
	}
	for _, p := range grp {
		created := contentInWin(p.ngayTao, from, to)
		if created {
			what, detail := "Thêm bản nháp", p.draft()
			if p == first {
				what, detail = "Tạo dự án", ""
			}
			out.Changes = append(out.Changes, Change{At: p.ngayTao, Who: nameOf(p.nguoiTao), What: what, Detail: detail})
		}
		// ghi lúc tạo / chép bản nháp (contentCopied, như thẻ): không tính là sửa thông tin
		if contentInWin(p.capNhat, from, to) && !contentCopied(p.ngayTao, p.capNhat, from, to) && !infoAll && !infoMa[p.ma] {
			out.Changes = append(out.Changes, Change{At: p.capNhat, Who: nameOf(p.nguoiSua), What: "Thông tin dự án", Detail: draftOf(p)})
		}
	}
	if len(mas) == 0 {
		return out, nil
	}
	data, err := r.sel(ctx, "du_an_data", "ma_da,khoa,cap_nhat,nguoi_sua",
		contentCo(companyID)+"&"+contentInList("ma_da", mas)+"&"+contentIn("cap_nhat", from, to), "cap_nhat.desc")
	if err != nil {
		return nil, err
	}
	for _, d := range data {
		m, at := contentStr(d.Val("ma_da")), contentTime(d.Val("cap_nhat"))
		if copied(m, at) || changeDataSkip(contentStr(d.Val("khoa"))) {
			continue
		}
		out.Changes = append(out.Changes, Change{At: at, Who: nameOf(contentStr(d.Val("nguoi_sua"))),
			What: changeDataLabel(contentStr(d.Val("khoa"))), Detail: draftOf(byMa[m])})
	}
	lines, err := r.sel(ctx, "db_bao_gia", "ma_du_an,nhom,created_at",
		contentCo(companyID)+"&"+contentInList("ma_du_an", mas)+"&"+contentIn("created_at", from, to), "")
	if err != nil {
		return nil, err
	}
	kept := lines[:0:0]
	for _, l := range lines {
		if !copied(contentStr(l.Val("ma_du_an")), contentTime(l.Val("created_at"))) {
			kept = append(kept, l)
		}
	}
	out.Changes = append(out.Changes, chgLineGroups(kept, func(m string) string { return draftOf(byMa[m]) })...)
	return out, nil
}

// chgCatName: tên hạng mục của mã cây (tên mục tờ bìa qscore.CoverTemplate, mã tờ bìa = mã cây TREE). Mã sâu hơn tờ bìa
// (3.2.6.1) -> "<tên mục cha gần nhất> (<mã>)"; hạng mục tự tạo / mã lạ -> giữ nguyên.
func chgCatName(code string) string {
	name := func(c string) string {
		for _, t := range qscore.CoverTemplate {
			if t[0] == c {
				if n := t[1]; n != strings.ToUpper(n) {
					return n
				}
				return changeFieldLabel(t[1]) // mục cấp 1 ghi IN HOA trên tờ bìa
			}
		}
		return ""
	}
	code = strings.TrimSpace(code)
	if n := name(code); n != "" {
		return n
	}
	for c := code; strings.Contains(c, "."); {
		c = c[:strings.LastIndex(c, ".")]
		if n := name(c); n != "" {
			return n + " (" + code + ")"
		}
	}
	return code
}

// chgLineGroups: dòng bóc tách thêm, gộp theo (ngày giờ VN, hạng mục, bản nháp) -> "Bóc tách" / "Thêm N dòng ở <tên hạng mục>".
func chgLineGroups(lines []*omap.Map, draftOf func(ma string) string) []Change {
	type grp struct {
		at         time.Time
		cat, draft string
		n          int
	}
	gs, order := map[string]*grp{}, []string{}
	for _, l := range lines {
		at := contentTime(l.Val("created_at"))
		cat, d := contentStr(l.Val("nhom")), draftOf(contentStr(l.Val("ma_du_an")))
		k := at.In(vnZone).Format("2006-01-02") + "\x00" + cat + "\x00" + d
		g := gs[k]
		if g == nil {
			g = &grp{cat: cat, draft: d}
			gs[k] = g
			order = append(order, k)
		}
		g.n++
		if at.After(g.at) {
			g.at = at
		}
	}
	out := make([]Change, 0, len(order))
	for _, k := range order {
		g := gs[k]
		detail := "Thêm " + strconv.Itoa(g.n) + " dòng"
		if g.cat != "" {
			detail += " ở " + chgCatName(g.cat)
		}
		if g.draft != "" {
			detail += " (" + g.draft + ")"
		}
		out = append(out, Change{At: g.at, What: "Bóc tách", Detail: detail, cat: g.cat})
	}
	return out
}

// ProductChanges: sản phẩm id (của công ty, rồi kho chung Dezon công ty được dùng) + lịch sử theo mã trong khoảng.
func (r *pgContent) ProductChanges(ctx context.Context, companyID, id string, from, to time.Time) (*ProductChanges, error) {
	const cols = "id,ma_sp,ten_sp,nguoi_tao,thuong_hieu,nha_cung_cap"
	idF := database.Eq("id", id)
	rows, err := r.selLimit(ctx, "db_san_pham", cols, contentCo(companyID)+"&"+idF, "", 1)
	if err != nil {
		return nil, err
	}
	pco := companyID
	if len(rows) == 0 {
		dz, err := r.sharedCo(ctx, companyID)
		if err != nil || dz == "" {
			return nil, err
		}
		if rows, err = r.selLimit(ctx, "db_san_pham", cols, contentCo(dz)+"&"+idF, "", 1); err != nil {
			return nil, err
		}
		pco = dz
	}
	if len(rows) == 0 {
		return nil, nil
	}
	x := rows[0]
	ma, ten := contentStr(x.Val("ma_sp")), contentStr(x.Val("ten_sp"))
	out := &ProductChanges{Title: contentProdTitle(x), Ma: ma, CompanyID: pco, Owner: contentOwner(x), Brand: contentStr(x.Val("thuong_hieu")),
		Supplier: contentStr(x.Val("nha_cung_cap"))}
	key, col := ma, "ma_sp" // lịch sử ghi theo mã; sản phẩm không mã ghi theo tên (materials.SaveDbProduct)
	if key == "" {
		key, col = ten, "ten_sp"
	}
	if key == "" {
		return out, nil
	}
	if pco != companyID {
		same, err := r.sel(ctx, "db_san_pham", cols, contentCo(pco)+"&"+database.Eq(col, key), "id.asc")
		if err != nil {
			return nil, err
		}
		for _, y := range same {
			if contentStr(y.Val("id")) == contentStr(x.Val("id")) || contentStr(y.Val("ma_sp")) != ma {
				continue
			}
			out.SameKey = append(out.SameKey, ProductBrand{contentStr(y.Val("thuong_hieu")), contentStr(y.Val("nha_cung_cap"))})
		}
		if out.CodeLeft, err = r.codeLeft(ctx, contentCo(pco), key); err != nil {
			return nil, err
		}
	}
	hs, err := r.selLimit(ctx, "db_san_pham_history", "field,old_value,new_value,changed_by_name,changed_at",
		contentCo(pco)+"&"+database.Eq("ma_sp", key)+"&"+contentIn("changed_at", from, to), "changed_at.desc", chgHistLimit)
	if err != nil {
		return nil, err
	}
	name := r.userNames(ctx, pco) // lịch sử ghi tên đăng nhập; người sửa là người của công ty sở hữu sản phẩm
	if pco != companyID {
		// sản phẩm kho chung (công ty khác sở hữu): không lộ tên / họ tên nhân viên công ty đó, người sửa = tên công ty sở hữu
		owner, err := r.coName(ctx, pco)
		if err != nil {
			return nil, err
		}
		name = func(string) string { return owner }
	}
	for _, h := range hs {
		f := contentStr(h.Val("field"))
		if f == chgDeleteSP {
			continue // sản phẩm KHÁC cùng mã bị xoá (sản phẩm này còn); vẫn dùng để xét quyền ở ProductOwners
		}
		out.Changes = append(out.Changes, Change{At: contentTime(h.Val("changed_at")), Who: name(contentStr(h.Val("changed_by_name"))),
			What: changeFieldLabel(f), Detail: chgDetail(f, jsval.S(h.Val("old_value")), jsval.S(h.Val("new_value"))), field: f})
	}
	return out, nil
}

// coName: tên công ty id (cong_ty.ten); trống / không thấy -> "Dezon" (kho chung duy nhất là của công ty chính, cong_ty.la_cong_ty_chinh: sharedCo).
func (r *pgContent) coName(ctx context.Context, id string) (string, error) {
	rows, err := r.sel(ctx, "cong_ty", "ten", database.Eq("id", id), "")
	if err != nil {
		return "", err
	}
	if len(rows) > 0 {
		if t := strings.TrimSpace(contentStr(rows[0].Val("ten"))); t != "" {
			return t, nil
		}
	}
	return "Dezon", nil
}

const chgCut = 160 // số ký tự tối đa mỗi giá trị trong chi tiết

// chgDetail: "<cũ> → <mới>" (ô trống ghi "(trống)"); dòng tạo sản phẩm chỉ có giá trị mới. Ảnh -> số ảnh; tài liệu / link ->
// tên file hoặc "Đã đổi link"; chữ dài cắt còn chgCut ký tự + "…" (gộp khoảng trắng, xuống dòng).
func chgDetail(field, old, new string) string {
	old, new = strings.TrimSpace(old), strings.TrimSpace(new)
	if field == chgCreateSP || (old == "" && new == "") {
		return chgShort(new)
	}
	col := chgCol(field)
	if col == "anh_sp" || strings.Contains(strings.ToUpper(field), "ẢNH") {
		return chgImgDetail(chgList(old, true), chgList(new, true))
	}
	if d, ok := chgDocDetail(chgList(old, false), chgList(new, false)); ok {
		return d
	}
	old, new = chgShort(old), chgShort(new)
	if old == "" {
		old = "(trống)"
	}
	if new == "" {
		new = "(trống)"
	}
	return old + " → " + new
}

// chgShort: gộp khoảng trắng, quá chgCut ký tự thì cắt + "…".
func chgShort(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > chgCut {
		return strings.TrimSpace(string(r[:chgCut])) + "…"
	}
	return s
}

// chgList: danh sách đường dẫn đã lưu (mảng JSON, hoặc mỗi dòng một đường dẫn; comma = cả dấu phẩy, dùng cho ảnh).
func chgList(v string, comma bool) []string {
	if strings.HasPrefix(v, "[") {
		var arr []any
		if json.Unmarshal([]byte(v), &arr) == nil {
			out := make([]string, 0, len(arr))
			for _, x := range arr {
				if s := contentStr(x); s != "" {
					out = append(out, s)
				}
			}
			return out
		}
	}
	parts := strings.FieldsFunc(v, func(r rune) bool { return r == '\n' || r == '\r' || (comma && r == ',') })
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// chgImgDetail: "N ảnh → M ảnh" (thêm / bỏ hết / đổi ảnh giữ số lượng).
func chgImgDetail(old, new []string) string {
	n, m := strconv.Itoa(len(old)), strconv.Itoa(len(new))
	switch {
	case len(old) == 0:
		return "Thêm " + m + " ảnh"
	case len(new) == 0:
		return "Bỏ hết " + n + " ảnh"
	case len(old) == len(new):
		return "Đổi ảnh (" + n + " ảnh)"
	}
	return n + " ảnh → " + m + " ảnh"
}

var chgFilePrefix = regexp.MustCompile(`^\d{10,}-`) // tiền tố thời điểm của file tải lên (/files/docs/1796268070771-ten.pdf)

// chgDocDetail: giá trị chỉ gồm đường dẫn file / link: file trên máy chủ -> tên file ("a.pdf → b.pdf"), có link ngoài ->
// "Thêm link" / "Bỏ link" / "Đã đổi link". Có chữ thường -> ok = false.
func chgDocDetail(old, new []string) (string, bool) {
	link := false
	names := func(ls []string) (string, bool) {
		out := make([]string, 0, len(ls))
		for _, s := range ls {
			switch {
			case strings.HasPrefix(s, "/files/"):
				n := s[strings.LastIndex(s, "/")+1:]
				if u, err := url.PathUnescape(n); err == nil {
					n = u
				}
				out = append(out, chgFilePrefix.ReplaceAllString(n, ""))
			case strings.HasPrefix(s, "http://"), strings.HasPrefix(s, "https://"):
				link = true
			default:
				return "", false
			}
		}
		return chgShort(strings.Join(out, ", ")), true
	}
	o, ok1 := names(old)
	n, ok2 := names(new)
	if !ok1 || !ok2 || (len(old) == 0 && len(new) == 0) {
		return "", false
	}
	if link {
		switch {
		case len(old) == 0:
			return "Thêm link", true
		case len(new) == 0:
			return "Bỏ link", true
		}
		return "Đã đổi link", true
	}
	if o == "" {
		o = "(trống)"
	}
	if n == "" {
		n = "(trống)"
	}
	return o + " → " + n, true
}

// codeLeft: lịch sử của mã ma (bộ lọc công ty co) có dòng xoá sản phẩm hoặc đổi mã (ghi theo mã cũ): có sản phẩm đã rời mã này.
func (r *pgContent) codeLeft(ctx context.Context, co, ma string) (bool, error) {
	rows, err := r.selLimit(ctx, "db_san_pham_history", "field",
		co+"&"+database.Eq("ma_sp", ma)+"&"+contentInList("field", []string{chgDeleteSP, categories.LabelOf("ma_sp")}), "", 1)
	return len(rows) > 0, err
}

// ProductOwners: như materials.anLichSu (phần đọc database).
func (r *pgContent) ProductOwners(ctx context.Context, productCo, ma string) ([]string, bool, error) {
	co := contentCo(productCo)
	prods, err := r.sel(ctx, "db_san_pham", "nguoi_tao,thuong_hieu", co+"&"+database.Eq("ma_sp", ma), "")
	if err != nil {
		return nil, false, err
	}
	closed := len(prods) == 0
	var thCu []string
	if !closed {
		if closed, err = r.codeLeft(ctx, co, ma); err != nil {
			return nil, false, err
		}
	}
	if !closed {
		nhan := categories.LabelOf("thuong_hieu")
		hs, err := r.selLimit(ctx, "db_san_pham_history", "field,old_value,new_value",
			co+"&"+database.Eq("ma_sp", ma)+"&"+database.Eq("field", nhan), "", chgNccLimit)
		if err != nil {
			return nil, false, err
		}
		if len(hs) >= chgNccLimit {
			closed = true
		}
		for _, h := range hs {
			thCu = append(thCu, jsval.S(h.Val("old_value")), jsval.S(h.Val("new_value")))
		}
	}
	if closed {
		thCu = nil
		if prods, err = r.sel(ctx, "db_san_pham", "nguoi_tao,thuong_hieu", co, ""); err != nil {
			return nil, false, err
		}
	}
	seen := map[string]bool{}
	var owners []string
	add := func(k string) {
		if !seen[k] {
			seen[k] = true
			owners = append(owners, k)
		}
	}
	for _, p := range prods {
		add(contentOwner(p))
		for _, n := range thCu {
			add(contracts.OwnerKey(contentStr(p.Val("nguoi_tao")), n))
		}
	}
	sort.Strings(owners)
	return owners, closed, nil
}
