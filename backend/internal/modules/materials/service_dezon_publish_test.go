package materials

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// pubRepo: kho dữ liệu trong bộ nhớ, lọc theo công ty của ctx như tầng database (bảng theo công ty, trừ NoScope) và hiểu đủ bộ
// lọc mà service_dezon_publish.go dùng: col=eq.x, col=is.true, col=not.is.null, col=like.x*; and=(...) (khoá duy nhất) coi như
// khớp, nên trùng khoá = cùng mã.
type pubRepo struct {
	tbl map[string][]*omap.Map
	id  float64
}

var pubTenant = map[string]bool{"db_san_pham": true, "db_san_pham_history": true, "duyet_dezon": true, "sp_combo": true,
	"sp_yeu_thich": true, "audit_log": true}

func newPubRepo() *pubRepo { return &pubRepo{tbl: map[string][]*omap.Map{}, id: 1000} }

func (r *pubRepo) khop(ctx context.Context, table string, row *omap.Map, filter string, noScope bool) bool {
	if pubTenant[table] && !noScope {
		if t := tenant.TenantID(ctx); t != nil && jsval.ToString(row.Val("cong_ty_id")) != jsval.ToString(t) {
			return false
		}
	}
	if filter == "" {
		return true
	}
	for _, c := range strings.Split(filter, "&") {
		if strings.HasPrefix(c, "and=(") {
			continue
		}
		col, expr, _ := strings.Cut(c, "=")
		neg := strings.HasPrefix(expr, "not.")
		expr = strings.TrimPrefix(expr, "not.")
		op, val, _ := strings.Cut(expr, ".")
		if v, err := url.PathUnescape(val); err == nil {
			val = v
		}
		cur := row.Val(col)
		var ok bool
		switch op {
		case "eq":
			ok = !jsval.IsNullish(cur) && jsval.ToString(cur) == val
		case "is":
			if val == "null" {
				ok = jsval.IsNullish(cur)
			} else {
				ok = jsval.ToString(cur) == val
			}
		case "like":
			ok = strings.HasPrefix(jsval.S(cur), strings.TrimSuffix(val, "*"))
		}
		if ok == neg {
			return false
		}
	}
	return true
}

func (r *pubRepo) Select(ctx context.Context, table string, opt ...database.SelectOpt) ([]*omap.Map, error) {
	o := database.SelectOpt{}
	if len(opt) > 0 {
		o = opt[0]
	}
	out := []*omap.Map{}
	for _, row := range r.tbl[table] {
		if r.khop(ctx, table, row, o.Filter, o.NoScope) {
			out = append(out, row.Clone())
			if o.Limit > 0 && len(out) >= o.Limit {
				break
			}
		}
	}
	return out, nil
}

func (r *pubRepo) Insert(ctx context.Context, table string, rows []*omap.Map, opt ...database.Opt) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, row := range rows {
		m := row.Clone()
		if !jsval.Truthy(m.Val("id")) {
			r.id++
			m.Set("id", r.id)
		}
		if t := tenant.TenantID(ctx); pubTenant[table] && !pubNS(opt) && t != nil && !jsval.Truthy(m.Val("cong_ty_id")) {
			m.Set("cong_ty_id", t)
		}
		r.tbl[table] = append(r.tbl[table], m)
		out = append(out, m.Clone())
	}
	return out, nil
}

func (r *pubRepo) InsertOne(ctx context.Context, table string, row *omap.Map, opt ...database.Opt) ([]*omap.Map, error) {
	return r.Insert(ctx, table, []*omap.Map{row}, opt...)
}

func (r *pubRepo) Update(ctx context.Context, table, filter string, patch *omap.Map, opt ...database.Opt) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, row := range r.tbl[table] {
		if r.khop(ctx, table, row, filter, pubNS(opt)) {
			patch.Each(func(k string, v any) { row.Set(k, v) })
			out = append(out, row.Clone())
		}
	}
	return out, nil
}

func (r *pubRepo) Remove(ctx context.Context, table, filter string, opt ...database.Opt) ([]*omap.Map, error) {
	keep, out := []*omap.Map{}, []*omap.Map{}
	for _, row := range r.tbl[table] {
		if r.khop(ctx, table, row, filter, pubNS(opt)) {
			out = append(out, row)
		} else {
			keep = append(keep, row)
		}
	}
	r.tbl[table] = keep
	return out, nil
}

func pubNS(opt []database.Opt) bool { return len(opt) > 0 && opt[0].NoScope }

// cuaCT: dòng của bảng table thuộc công ty ct.
func (r *pubRepo) cuaCT(table, ct string) []*omap.Map {
	out := []*omap.Map{}
	for _, row := range r.tbl[table] {
		if jsval.ToString(row.Val("cong_ty_id")) == ct {
			out = append(out, row)
		}
	}
	return out
}

func (r *pubRepo) sp(id float64) *omap.Map {
	for _, row := range r.tbl["db_san_pham"] {
		if row.Val("id") == id {
			return row
		}
	}
	return nil
}

func pubFix(coChinh bool) (*pubRepo, *Service) {
	r := newPubRepo()
	r.tbl["cong_ty"] = []*omap.Map{omap.Of("id", "dz", "ten", "Dezon", "la_cong_ty_chinh", coChinh),
		omap.Of("id", "c1", "ten", "Công ty 1", "dung_sp_dezon", true), omap.Of("id", "c2", "ten", "Công ty 2", "dung_sp_dezon", true)}
	r.tbl["db_san_pham"] = []*omap.Map{
		omap.Of("id", 1.0, "cong_ty_id", "c1", "ma_sp", "ZZ-1", "ten_sp", "Đèn A", "nganh", "den", "gia_ban_le", 100000.0,
			"anh_sp", "/files/a.png", "da_duyet", true, "nguoi_duyet", "sa", "ngay_duyet", "2026-12-18T00:00:00Z", "nguoi_tao", "u1",
			"nhom_bt", "g1", "gia_dai_ly", 90000.0),
		omap.Of("id", 2.0, "cong_ty_id", "dz", "ma_sp", "ZZ-2", "ten_sp", "Đèn Dezon có sẵn", "nganh", "den", "nguoi_tao", "dzb"),
		omap.Of("id", 3.0, "cong_ty_id", "c1", "ma_sp", "ZZ-2", "ten_sp", "Đèn B", "nganh", "den", "da_duyet", true, "nguoi_duyet", "sa"),
	}
	s := New(Deps{Repo: r, Share: &fakeShare{}})
	return r, s
}

func pubCtx(ct string) context.Context {
	return tenant.With(context.Background(), tenant.Ctx{UID: "S1", Role: "super", CongTyID: "dz", ViewAs: ct})
}

func duyetCua(r *pubRepo, ct, khoa string) *omap.Map {
	for _, row := range r.cuaCT("duyet_dezon", ct) {
		if row.Val("loai") == "sp" && row.Val("khoa") == khoa {
			return row
		}
	}
	return nil
}

// Duyệt SP của công ty con: chép sang công ty chính (bản gốc giữ nguyên), duyệt lại sau khi sửa cập nhật đúng bản chép, bỏ duyệt gỡ
// bản chép; công ty con không thấy bản chép của mình trong kho chung, công ty khác thấy.
func TestDezonPublishChepCapNhatGo(t *testing.T) {
	r, s := pubFix(true)
	ctx := pubCtx("c1")
	if err := s.dezonPublishRows(ctx, []*omap.Map{r.sp(1)}, true); err != nil {
		t.Fatal(err)
	}
	dz := r.cuaCT("db_san_pham", "dz")
	if len(dz) != 2 {
		t.Fatalf("kho Dezon phải có 2 SP (1 có sẵn + 1 bản chép), có %d", len(dz))
	}
	bc := dz[1]
	if bc.Val("ma_sp") != "ZZ-1" || bc.Val("da_duyet") != true || bc.Val("nguoi_duyet") != "sa" || bc.Val("nguoi_tao") != "sa" ||
		bc.Val("anh_sp") != "/files/a.png" || bc.Val("gia_ban_le") != 100000.0 {
		t.Fatalf("bản chép sai: %s", js(bc))
	}
	if bc.Has("nhom_bt") || bc.Has("gia_dai_ly") {
		t.Fatalf("bản chép không mang nhóm biến thể / cột sinh: %s", js(bc))
	}
	if g := r.sp(1); g.Val("cong_ty_id") != "c1" || g.Val("ten_sp") != "Đèn A" {
		t.Fatalf("bản gốc bị đổi: %s", js(g))
	}
	rv := duyetCua(r, "c1", "1")
	if rv == nil || rv.Val("trang_thai") != "approved" || rv.Val("ma_dezon") != jsval.ToString(bc.Val("id")) || rv.Val("nguoi_duyet") != "sa" ||
		rv.Val("nguoi_gui") != "u1" || rv.Val("ten") != "Đèn A" {
		t.Fatalf("duyet_dezon sai: %s", js(rv))
	}
	if len(r.cuaCT("db_san_pham_history", "dz")) != 1 || len(r.cuaCT("db_san_pham_history", "c1")) != 1 {
		t.Fatalf("lịch sử: %s", js(r.tbl["db_san_pham_history"]))
	}

	// công ty con sửa (đổi mã + tên), duyệt lại -> cập nhật đúng bản chép, không tạo bản thứ hai
	r.sp(1).Set("ma_sp", "ZZ-1B").Set("ten_sp", "Đèn A2").Set("nguoi_duyet", "sb")
	rv.Set("trang_thai", "pending")
	// trước khi duyệt lại: công ty con thấy bản gốc (mã mới), KHÔNG thấy bản chép cũ trong kho chung; công ty khác thấy bản chép
	c1, err := s.GetProducts(tenant.With(context.Background(), tenant.Ctx{UID: "A1", Role: "admin", CongTyID: "c1"}))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range c1 {
		if m := jsval.AsMap(p); m.Val("spChung") == true && m.Val("recordId") == bc.Val("id") {
			t.Fatalf("công ty con thấy bản chép của chính mình: %s", js(m))
		}
	}
	c2, err := s.GetProducts(tenant.With(context.Background(), tenant.Ctx{UID: "A2", Role: "admin", CongTyID: "c2"}))
	if err != nil {
		t.Fatal(err)
	}
	thay := false
	for _, p := range c2 {
		if m := jsval.AsMap(p); m.Val("spChung") == true && m.Val("recordId") == bc.Val("id") {
			thay = true
		}
	}
	if !thay {
		t.Fatal("công ty khác phải thấy bản chép trong kho Dezon")
	}

	if err := s.dezonPublishRows(ctx, []*omap.Map{r.sp(1)}, true); err != nil {
		t.Fatal(err)
	}
	dz = r.cuaCT("db_san_pham", "dz")
	if len(dz) != 2 || dz[1].Val("ma_sp") != "ZZ-1B" || dz[1].Val("ten_sp") != "Đèn A2" || dz[1].Val("nguoi_duyet") != "sb" {
		t.Fatalf("duyệt lại phải cập nhật bản chép: %s", js(dz))
	}
	if rv := duyetCua(r, "c1", "1"); rv.Val("trang_thai") != "approved" || len(r.cuaCT("duyet_dezon", "c1")) != 1 {
		t.Fatalf("duyet_dezon sau duyệt lại: %s", js(r.tbl["duyet_dezon"]))
	}

	// bỏ duyệt -> gỡ bản chép, bản gốc giữ, duyet_dezon về pending, bỏ liên kết
	if err := s.dezonPublishRows(ctx, []*omap.Map{r.sp(1)}, false); err != nil {
		t.Fatal(err)
	}
	if dz = r.cuaCT("db_san_pham", "dz"); len(dz) != 1 || dz[0].Val("id") != 2.0 {
		t.Fatalf("bỏ duyệt phải gỡ bản chép (giữ SP có sẵn): %s", js(dz))
	}
	if r.sp(1) == nil {
		t.Fatal("bỏ duyệt không được đụng bản gốc")
	}
	if rv := duyetCua(r, "c1", "1"); rv.Val("trang_thai") != "pending" || rv.Val("ma_dezon") != nil {
		t.Fatalf("duyet_dezon sau bỏ duyệt: %s", js(rv))
	}
}

// Trùng khoá duy nhất với SP có sẵn của kho Dezon: cập nhật dòng đó + gắn liên kết, không tạo trùng; bỏ duyệt KHÔNG xoá dòng có sẵn.
func TestDezonPublishTrungKhoDezon(t *testing.T) {
	r, s := pubFix(true)
	ctx := pubCtx("c1")
	if err := s.dezonPublishRows(ctx, []*omap.Map{r.sp(3)}, true); err != nil {
		t.Fatal(err)
	}
	dz := r.cuaCT("db_san_pham", "dz")
	if len(dz) != 1 || dz[0].Val("ten_sp") != "Đèn B" || dz[0].Val("da_duyet") != true || dz[0].Val("nguoi_tao") != "dzb" {
		t.Fatalf("phải cập nhật SP có sẵn, giữ người tạo: %s", js(dz))
	}
	if rv := duyetCua(r, "c1", "3"); rv.Val("ma_dezon") != "2" {
		t.Fatalf("liên kết: %s", js(rv))
	}
	if err := s.dezonPublishRows(ctx, []*omap.Map{r.sp(3)}, false); err != nil {
		t.Fatal(err)
	}
	if len(r.cuaCT("db_san_pham", "dz")) != 1 {
		t.Fatal("bỏ duyệt không được xoá SP có sẵn của kho Dezon")
	}
	if rv := duyetCua(r, "c1", "3"); rv.Val("trang_thai") != "pending" || rv.Val("ma_dezon") != nil {
		t.Fatalf("duyet_dezon: %s", js(rv))
	}
}

// Công ty chính duyệt SP của mình, hoặc chưa có công ty chính: không chép, không ghi duyet_dezon.
func TestDezonPublishKhongLamGi(t *testing.T) {
	r, s := pubFix(true)
	if err := s.dezonPublishRows(pubCtx("dz"), []*omap.Map{r.sp(2)}, true); err != nil {
		t.Fatal(err)
	}
	if len(r.tbl["db_san_pham"]) != 3 || len(r.tbl["duyet_dezon"]) != 0 {
		t.Fatalf("công ty chính: không được ghi gì: %s", js(r.tbl["duyet_dezon"]))
	}
	r, s = pubFix(false)
	if err := s.dezonPublishRows(pubCtx("c1"), []*omap.Map{r.sp(1)}, true); err != nil {
		t.Fatal(err)
	}
	if len(r.tbl["db_san_pham"]) != 3 || len(r.tbl["duyet_dezon"]) != 0 {
		t.Fatal("không có công ty chính: không được ghi gì")
	}
	// dòng của công ty khác truyền nhầm vào (ctx c1, SP của c2 / công ty chính) -> bỏ qua
	r, s = pubFix(true)
	if err := s.dezonPublishRows(pubCtx("c2"), []*omap.Map{r.sp(1)}, true); err != nil {
		t.Fatal(err)
	}
	if len(r.tbl["db_san_pham"]) != 3 || len(r.tbl["duyet_dezon"]) != 0 {
		t.Fatal("SP của công ty khác: không được chép")
	}
}

// dezonPublish (dạng []omap.Map) chạy như dezonPublishRows.
func TestDezonPublishDangGiaTri(t *testing.T) {
	r, s := pubFix(true)
	if err := s.dezonPublish(pubCtx("c1"), []omap.Map{*r.sp(1)}, true); err != nil {
		t.Fatal(err)
	}
	if len(r.cuaCT("db_san_pham", "dz")) != 2 {
		t.Fatal("phải chép lên kho Dezon")
	}
}

// Super không gửi x-view-company (ctx không có công ty): chép theo công ty của chính dòng; dòng của công ty chính bỏ qua.
func TestDezonPublishSuperKhongXemNhu(t *testing.T) {
	r, s := pubFix(true)
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "S1", Role: "super"})
	if err := s.dezonPublishRows(ctx, []*omap.Map{r.sp(1), r.sp(2)}, true); err != nil {
		t.Fatal(err)
	}
	if dz := r.cuaCT("db_san_pham", "dz"); len(dz) != 2 {
		t.Fatalf("phải chép SP của công ty con lên kho Dezon: %s", js(dz))
	}
	if rv := duyetCua(r, "c1", "1"); rv == nil || rv.Val("trang_thai") != "approved" {
		t.Fatalf("duyet_dezon phải ghi ở công ty con: %s", js(r.tbl["duyet_dezon"]))
	}
	if len(r.tbl["duyet_dezon"]) != 1 {
		t.Fatalf("SP của công ty chính không ghi duyet_dezon: %s", js(r.tbl["duyet_dezon"]))
	}
	if err := s.dezonPublishRows(ctx, []*omap.Map{r.sp(1)}, false); err != nil {
		t.Fatal(err)
	}
	if dz := r.cuaCT("db_san_pham", "dz"); len(dz) != 1 {
		t.Fatalf("bỏ duyệt phải gỡ bản chép: %s", js(dz))
	}
}

// SP gốc không có giá (bản sao riêng ở mức "Thấy, không giá") trùng khoá với SP có sẵn của kho Dezon: ô trống không đè giá / thông tin
// của Dezon, cả lần duyệt đầu (theo khoá duy nhất) lẫn duyệt lại (qua ma_dezon); ô có giá trị vẫn cập nhật.
func TestDezonPublishOTrongKhongDeKhoDezon(t *testing.T) {
	r, s := pubFix(true)
	ctx := pubCtx("c1")
	r.sp(2).Set("gia_ban_le", 500000.0).Set("ck_dai_ly_pct", 30.0).Set("gia_ban_bo_nguon", 70000.0).Set("mo_ta", "Mô tả Dezon")
	r.sp(3).Set("gia_ban_le", nil).Set("ck_dai_ly_pct", nil).Set("gia_ban_bo_nguon", "").Set("mo_ta", nil)
	kiem := func(lan, ten string) {
		t.Helper()
		if err := s.dezonPublishRows(ctx, []*omap.Map{r.sp(3)}, true); err != nil {
			t.Fatal(err)
		}
		if d := r.sp(2); d.Val("gia_ban_le") != 500000.0 || d.Val("ck_dai_ly_pct") != 30.0 || d.Val("gia_ban_bo_nguon") != 70000.0 ||
			d.Val("mo_ta") != "Mô tả Dezon" || d.Val("ten_sp") != ten {
			t.Fatalf("%s: %s", lan, js(d))
		}
	}
	kiem("duyệt lần đầu", "Đèn B")
	r.sp(3).Set("ten_sp", "Đèn B2")
	kiem("duyệt lại", "Đèn B2")
	r.sp(3).Set("gia_ban_le", 450000.0)
	if err := s.dezonPublishRows(ctx, []*omap.Map{r.sp(3)}, true); err != nil {
		t.Fatal(err)
	}
	if g := r.sp(2).Val("gia_ban_le"); g != 450000.0 {
		t.Fatalf("giá công ty tự nhập phải cập nhật: %v", g)
	}
}

// Bản chép do hệ thống tạo từ SP không giá, Dezon nhập giá sau: duyệt lại giữ giá; ô khác công ty xoá thì xoá theo bản gốc.
func TestDezonPublishDuyetLaiGiuGiaBanChep(t *testing.T) {
	r, s := pubFix(true)
	ctx := pubCtx("c1")
	r.sp(1).Set("gia_ban_le", nil).Set("mo_ta", "Mô tả cũ")
	if err := s.dezonPublishRows(ctx, []*omap.Map{r.sp(1)}, true); err != nil {
		t.Fatal(err)
	}
	bc := r.cuaCT("db_san_pham", "dz")[1]
	bc.Set("gia_ban_le", 800000.0)
	r.sp(1).Set("mo_ta", nil)
	if err := s.dezonPublishRows(ctx, []*omap.Map{r.sp(1)}, true); err != nil {
		t.Fatal(err)
	}
	if bc.Val("gia_ban_le") != 800000.0 {
		t.Fatalf("duyệt lại xoá giá Dezon đã nhập: %s", js(bc))
	}
	if bc.Val("mo_ta") != nil {
		t.Fatalf("ô công ty đã xoá phải xoá ở bản chép: %s", js(bc))
	}
}

// Công ty xoá SP gốc: dòng kho Dezon từng gắn với SP đó hiện lại trong danh mục của công ty (còn SP gốc thì ẩn).
func TestGhepKhoChungSPGocDaXoa(t *testing.T) {
	r, s := pubFix(true)
	if err := s.dezonPublishRows(pubCtx("c1"), []*omap.Map{r.sp(1)}, true); err != nil {
		t.Fatal(err)
	}
	r.sp(1).Set("ma_sp", "ZZ-1B") // đổi mã: bản gốc không còn đè theo mã, chỉ còn liên kết ma_dezon
	id := r.cuaCT("db_san_pham", "dz")[1].Val("id")
	thay := func() bool {
		t.Helper()
		ds, err := s.GetProducts(tenant.With(context.Background(), tenant.Ctx{UID: "A1", Role: "admin", CongTyID: "c1"}))
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range ds {
			if m := jsval.AsMap(p); m.Val("spChung") == true && m.Val("recordId") == id {
				return true
			}
		}
		return false
	}
	if thay() {
		t.Fatal("còn SP gốc: không hiện bản chép của chính mình")
	}
	ctxC1 := tenant.With(context.Background(), tenant.Ctx{UID: "A1", Role: "admin", CongTyID: "c1"})
	if _, err := r.Remove(ctxC1, "db_san_pham", "id=eq.1"); err != nil {
		t.Fatal(err)
	}
	if !thay() {
		t.Fatal("đã xoá SP gốc: dòng kho Dezon phải hiện lại")
	}
}
