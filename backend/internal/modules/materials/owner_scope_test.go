package materials

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// chuAccess: itemAccess có thêm quyền theo người tạo. luat: chủ (chữ thường) -> "mục/thao tác" bị bỏ (bỏ view = bỏ edit).
// ncc: mức theo thương hiệu như access làm; nil = không giới hạn.
type chuAccess struct {
	itemAccess
	luat map[string]map[string]bool
	loi  error
	ncc  *nccLuat
}

// chuLuat: khoá chủ là contracts.OwnerKey (sản phẩm) hoặc username; luật N46 theo người tạo (OwnerUser), cộng mức theo thương hiệu.
type chuLuat struct {
	m   map[string]map[string]bool
	ncc *nccLuat
}

func (l chuLuat) Has(owner string) bool {
	return len(l.m[strings.ToLower(contracts.OwnerUser(owner))]) > 0 || l.ncc.an(owner)
}
func (l chuLuat) Denied(tab, owner, item, action string) bool {
	if tab != "sanpham" {
		return false
	}
	if action == "" {
		action = "view"
	}
	m := l.m[strings.ToLower(contracts.OwnerUser(owner))]
	if m[item+"/view"] || m[item+"/"+action] {
		return true
	}
	if l.ncc.an(owner) {
		return giaTheoNCC[item] || (item == "thuong_hieu" && action == "edit")
	}
	return false
}

// HidesRow: như access.ownerRules - thương hiệu mức "Ẩn", không do người xem tạo -> bỏ cả dòng.
func (l chuLuat) HidesRow(owner string) bool { return l.ncc.boDong(owner) }

// nccLuat: người xem u chỉ thấy giá các thương hiệu trong mo (mức "Thấy, có giá"; chữ thường, bỏ khoảng trắng; "" = Chưa ghi
// thương hiệu); thương hiệu trong bo có mức "Ẩn" (bỏ cả dòng); còn lại "Thấy, không giá".
type nccLuat struct {
	u  string
	mo map[string]bool
	bo map[string]bool
}

var giaTheoNCC = tap("gia_ban_le", "ck_dai_ly_pct", "giaDaiLy", "gia_ban_bo_nguon")

// an: sản phẩm (khoá OwnerKey) của người khác, thương hiệu chưa có mức "Thấy, có giá".
func (n *nccLuat) an(key string) bool {
	th, ok := n.cua(key)
	return ok && !n.mo[th]
}

// boDong: sản phẩm của người khác, thương hiệu mức "Ẩn".
func (n *nccLuat) boDong(key string) bool {
	th, ok := n.cua(key)
	return ok && n.bo[th]
}

// cua: thương hiệu (chữ thường) của sản phẩm do người khác tạo; ok = false khi không áp (không luật, không phải sản phẩm, của mình).
func (n *nccLuat) cua(key string) (string, bool) {
	if n == nil {
		return "", false
	}
	th, ok := contracts.OwnerBrand(key)
	if !ok || strings.EqualFold(contracts.OwnerUser(key), n.u) {
		return "", false
	}
	return strings.ToLower(strings.TrimSpace(th)), true
}

func (f chuAccess) OwnerRules(_ context.Context, a *actor.Actor, _ string) (contracts.OwnerRules, error) {
	if f.loi != nil {
		return nil, f.loi
	}
	if a == nil || a.IsSuper() || (f.luat == nil && f.ncc == nil) {
		return nil, nil
	}
	return chuLuat{m: f.luat, ncc: f.ncc}, nil
}

var errLuatChu = errors.New("đọc luật chủ lỗi")

// spB (do b tạo, id 7), spA (do chính người xem "an" tạo, id 8), spC (do c tạo, id 9).
var (
	spB = spMau.Clone().Set("nguoi_tao", "B")
	spA = spMau.Clone().Set("id", 8.0).Set("ma_sp", "A-2").Set("nguoi_tao", "an")
	spC = spMau.Clone().Set("id", 9.0).Set("ma_sp", "A-3").Set("nguoi_tao", "c")
)

func chuSvc(luat map[string]map[string]bool, loi error, rows ...*omap.Map) (*Service, *suaRepo, context.Context) {
	s, _, r, ctx := itemSvc(itemAccess{}, rows...)
	s.access = chuAccess{luat: luat, loi: loi}
	return s, r, ctx
}

func strs(v any) string {
	out := []string{}
	for _, x := range jsval.AsArray(v) {
		out = append(out, jsval.S(x))
	}
	return strings.Join(out, ",")
}

// Mọi khoá của prodToObj phải được xếp: thuộc mục (khoaChu) hoặc cố ý không thuộc mục nào.
func TestChuKhoaDuMuc(t *testing.T) {
	khong := tap("ten", "nganh", "muc", "lnPct", "recordId", "ngayCapNhat", "daDuyet", "nguoiDuyet", "ngayDuyet",
		"nguoiTao", "ngayTao", "nguoiSua", "nhomBT", "raw")
	for _, k := range prodToObj(spMau).Keys() {
		if khoaChu[k] == nil && !khong[k] {
			t.Errorf("khoá %s chưa xếp mục", k)
		}
	}
	muc := tap(mucChu...)
	for k, its := range khoaChu {
		for _, it := range its {
			if !muc[it] {
				t.Errorf("khoá %s trỏ mục lạ %s", k, it)
			}
		}
	}
	for c := range cotDuLieu {
		if it := mucCot(c); it != "" && !muc[it] {
			t.Errorf("cột %s trỏ mục lạ %s", c, it)
		}
	}
}

func TestChuVisible(t *testing.T) {
	ds := []*omap.Map{prodToObj(spB), prodToObj(spA), prodToObj(spC)}
	truoc := js(ds)
	luat := map[string]map[string]bool{"b": tap("gia_ban_le/view", "thuong_hieu/view"), "zz": tap("dvt/view")}
	s, r, ctx := chuSvc(luat, nil)
	out, err := s.VisibleProductsErr(ctx, itemActor, ds)
	if err != nil {
		t.Fatal(err)
	}
	if out[1] != ds[1] || out[2] != ds[2] {
		t.Error("sản phẩm của chính A và của C phải giữ nguyên")
	}
	b := out[0]
	if want := strings.Join(ds[0].Keys(), ",") + ",_an"; strings.Join(b.Keys(), ",") != want {
		t.Fatalf("bộ khoá %v", b.Keys())
	}
	if got := strs(b.Val("_an")); got != "thuongHieu,giaBanLe,ckDaiLy,donGiaVon,donGiaBan" {
		t.Errorf("_an = %s", got)
	}
	for k, want := range map[string]any{"giaBanLe": 0.0, "ckDaiLy": 0.0, "donGiaVon": 0.0, "donGiaBan": 0.0, "thuongHieu": "", "ten": "Đèn A"} {
		if b.Val(k) != want {
			t.Errorf("%s = %v", k, b.Val(k))
		}
	}
	raw := jsval.AsMap(b.Val("raw"))
	if raw.Val("gia_ban_le") != "" || raw.Val("ck_dai_ly_pct") != "" || raw.Val("thuong_hieu") != "" || raw.Val("gia_ban_bo_nguon") != "50000" {
		t.Errorf("raw %s", js(raw))
	}
	if got := strs(raw.Val("_an")); got != "thuong_hieu,gia_ban_le,ck_dai_ly_pct" {
		t.Errorf("raw _an = %s", got)
	}
	if js(ds) != truoc {
		t.Error("danh mục gốc bị sửa")
	}
	if len(r.calls) > 0 {
		t.Errorf("đọc thêm database: %v", r.calls)
	}
	// cùng với nhóm số nhạy cảm: bản nhớ (s.vis) giữ bản chỉ ẩn số, không có _an
	s.access = chuAccess{itemAccess: itemAccess{an: tap("giaNCC")}, luat: luat}
	out, _ = s.VisibleProductsErr(ctx, itemActor, ds)
	if !out[0].Has("_an") || out[1].Has("_an") || out[1].Val("giaBanLe") != 0.0 {
		t.Error("ẩn số + theo chủ sai")
	}
	for _, m := range s.vis {
		for _, p := range m {
			if p.Has("_an") {
				t.Fatal("bản cắt theo chủ lọt vào bản nhớ")
			}
		}
	}
	// không có luật -> chính slice
	s.access = chuAccess{}
	if out, _ := s.VisibleProductsErr(ctx, itemActor, ds); &out[0] != &ds[0] {
		t.Error("không có luật phải trả chính slice")
	}
	// lỗi đọc quyền: Err báo lỗi; VisibleProducts đóng mọi mục của sản phẩm người khác tạo
	s.access = chuAccess{loi: errLuatChu}
	if out, err := s.VisibleProductsErr(ctx, itemActor, ds); !errors.Is(err, errLuatChu) || out != nil {
		t.Errorf("%v %v", err, out)
	}
	dong := s.VisibleProducts(ctx, itemActor, ds)
	if dong[0].Val("thuongHieu") != "" || dong[2].Val("ma") != "" || dong[1].Has("_an") || dong[1].Val("thuongHieu") != "Duhal" {
		t.Error("VisibleProducts phải đóng khi lỗi")
	}
}

func TestChuReads(t *testing.T) {
	luat := map[string]map[string]bool{"b": tap("giaDaiLy/view")}
	s, reg, _, ctx := itemSvc(itemAccess{}, spB, spA)
	s.access = chuAccess{luat: luat}
	call := func(fn string, args ...any) string {
		r, err := reg.Call(ctx, fn, itemActor, args...)
		if err != nil {
			t.Fatalf("%s: %v", fn, err)
		}
		return js(r)
	}
	if j := call("getProducts"); strings.Count(j, `"giaBanLe":1000000`) != 1 || !strings.Contains(j, `"_an":["giaBanLe","ckDaiLy","donGiaVon","donGiaBan"]`) {
		t.Errorf("getProducts: %s", j)
	}
	tho := call("getDbProduct", "7")
	if !strings.Contains(tho, `"gia_ban_le":0`) || strings.Contains(tho, "700000") || strings.Contains(tho, "1000000") ||
		!strings.Contains(tho, `"_an":["gia_ban_le","ck_dai_ly_pct","gia_dai_ly"]`) || !strings.Contains(tho, `"gia_ban_bo_nguon":50000`) {
		t.Errorf("getDbProduct: %s", tho)
	}
	// combo / biến thể (không dùng bản nhớ)
	if l, err := s.visibleAny(ctx, itemActor, []any{prodToObj(spB), prodToObj(spA)}, false); err != nil || strings.Count(js(l), "700000") != 2 || !strings.Contains(js(l), `"_an"`) {
		t.Errorf("visibleAny: %v %s", err, js(l))
	}
	ls := call("getProductHistory", "A-1")
	if strings.Contains(ls, "GIÁ BÁN LẺ") || strings.Contains(ls, "CHIẾT KHẤU") || strings.Contains(ls, `"gia_dai_ly"`) ||
		!strings.Contains(ls, "BỘ NGUỒN") || !strings.Contains(ls, "THƯƠNG HIỆU") {
		t.Errorf("getProductHistory: %s", ls)
	}
	// lỗi đọc quyền: mọi đường đọc báo lỗi
	s.access = chuAccess{loi: errLuatChu}
	for _, fn := range []string{"getProducts", "getDbProduct", "getCombo", "getBienThe", "getProductHistory"} {
		if _, err := reg.Call(ctx, fn, itemActor, "7"); !errors.Is(err, errLuatChu) {
			t.Errorf("%s: %v", fn, err)
		}
	}
	// super không bị giới hạn
	s.access = chuAccess{luat: luat}
	sup := &actor.Actor{UID: "S", U: "sup", R: "super"}
	if r, _ := reg.Call(ctx, "getProducts", sup); strings.Contains(js(r), "_an") {
		t.Error("super bị giới hạn")
	}
}

func TestChuExport(t *testing.T) {
	s, _, ctx := chuSvc(map[string]map[string]bool{"b": tap("gia_ban_le/view", "thumb/view")}, nil, spB.Clone().Set("anh_sp", "x.png"), spA.Clone().Set("anh_sp", "y.png"))
	chu, err := s.luatChu(ctx, itemActor)
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.exportProducts(ctx, nil, nil, chu)
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(res.Buf))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, _ := f.GetRows(exportSheet)
	cot := map[string]int{}
	for i, h := range rows[0] {
		cot[h] = i
	}
	o := func(r int, h string) string {
		if i := cot[h]; i < len(rows[r]) {
			return rows[r][i]
		}
		return ""
	}
	if o(1, "GIÁ BÁN LẺ") != "" || o(1, "CHIẾT KHẤU ĐẠI LÝ (%)") != "" || o(1, nhanAnh) != "" || o(1, "THƯƠNG HIỆU") != "Duhal" {
		t.Errorf("dòng của b: %v", rows[1])
	}
	if o(2, "GIÁ BÁN LẺ") != "1000000" || o(2, nhanAnh) != "y.png" {
		t.Errorf("dòng của chính A: %v", rows[2])
	}
}

func TestChuUpdate(t *testing.T) {
	upd := func(luat map[string]map[string]bool, loi error, sp, data *omap.Map) ([]*omap.Map, error) {
		s, r, ctx := chuSvc(luat, loi, sp)
		_, err := s.UpdateProductGated(ctx, itemActor, "7", data)
		return r.va, err
	}
	luat := map[string]map[string]bool{"b": tap("ck_dai_ly_pct/view", "thuong_hieu/edit")}
	// bị bỏ xem giá: form gửi "" không đè giá đang lưu
	va, err := upd(luat, nil, spB, omap.Of("TÊN SẢN PHẨM", "Đèn A", "GIÁ BÁN LẺ", "", "CHIẾT KHẤU ĐẠI LÝ (%)", "", "GIÁ BÁN BỘ NGUỒN", "1"))
	if err != nil || len(va) != 1 || va[0].Has("gia_ban_le") || va[0].Has("ck_dai_ly_pct") || va[0].Val("gia_ban_bo_nguon") != 1.0 {
		t.Fatalf("%v %s", err, js(va))
	}
	// chỉ bị bỏ sửa: đổi -> 403, gửi lại giá trị cũ -> được
	if va, err := upd(luat, nil, spB, omap.Of("THƯƠNG HIỆU", "Khác")); !la403(err, "Bạn chưa được cấp quyền sửa Thương hiệu của sản phẩm do B tạo") || len(va) > 0 {
		t.Errorf("%v %v", err, va)
	}
	if _, err := upd(luat, nil, spB, omap.Of("THƯƠNG HIỆU", "Duhal", "TÊN SẢN PHẨM", "Đèn A")); err != nil {
		t.Error(err)
	}
	// không được sửa giá đại lý -> không được đổi giá bán lẻ
	if _, err := upd(map[string]map[string]bool{"b": tap("giaDaiLy/edit")}, nil, spB, omap.Of("GIÁ BÁN LẺ", "2")); !la403(err, "Bạn chưa được cấp quyền sửa Giá bán lẻ của sản phẩm do B tạo") {
		t.Error(err)
	}
	// sản phẩm của chính A / của C: không giới hạn
	for _, sp := range []*omap.Map{spA, spC} {
		if va, err := upd(luat, nil, sp, omap.Of("THƯƠNG HIỆU", "Khác", "CHIẾT KHẤU ĐẠI LÝ (%)", "5")); err != nil || len(va) != 1 || va[0].Val("ck_dai_ly_pct") != 5.0 {
			t.Errorf("%v %s", err, js(va))
		}
	}
	// lỗi đọc quyền: từ chối, không ghi
	if va, err := upd(luat, errLuatChu, spB, omap.Of("TÊN SẢN PHẨM", "X")); !errors.Is(err, errLuatChu) || len(va) > 0 {
		t.Errorf("%v %v", err, va)
	}
}

func TestChuSave(t *testing.T) {
	save := func(luat map[string]map[string]bool, loi error, sp *omap.Map, data *omap.Map) (*suaRepo, error) {
		s, r, ctx := chuSvc(luat, loi, sp)
		_, err := s.SaveDbProduct(ctx, itemActor, data, nil)
		return r, err
	}
	d := func() *omap.Map {
		return omap.Of("TÊN SẢN PHẨM", "Đèn A", "MÃ SẢN PHẨM", "A-1", "THƯƠNG HIỆU", "Duhal", "GIÁ BÁN LẺ", 5.0, "CHIẾT KHẤU ĐẠI LÝ (%)", 9.0)
	}
	// trúng sản phẩm của B, giá bị ẩn: giữ giá đang lưu (kèm một trường đổi thật, không đổi gì thì không ghi: TestNccSaveKhongDoi)
	b := d().Set("GHI CHÚ", "mới")
	r, err := save(map[string]map[string]bool{"b": tap("gia_ban_le/view")}, nil, spB, b)
	if err != nil || len(r.va) != 1 || r.va[0].Val("gia_ban_le") != 1000000.0 || r.va[0].Val("ck_dai_ly_pct") != 30.0 || r.va[0].Val("ten_sp") != "Đèn A" {
		t.Fatalf("%v %s", err, js(r.va))
	}
	if b.Val("GIÁ BÁN LẺ") != 5.0 {
		t.Error("sửa thân gửi lên")
	}
	// chỉ bị bỏ sửa giá: đổi -> 403
	if r, err := save(map[string]map[string]bool{"b": tap("gia_ban_le/edit")}, nil, spB, d()); !la403(err, "Bạn chưa được cấp quyền sửa Giá bán lẻ của sản phẩm do B tạo") || len(r.va) > 0 {
		t.Errorf("%v", err)
	}
	// sản phẩm của chính A: ghi như thường
	if r, err := save(map[string]map[string]bool{"b": tap("gia_ban_le/view")}, nil, spA.Clone().Set("ma_sp", "A-1"), d()); err != nil || len(r.va) != 1 || r.va[0].Val("gia_ban_le") != 5.0 {
		t.Errorf("%v %s", err, js(r.va))
	}
	// lỗi đọc quyền -> từ chối
	if _, err := save(map[string]map[string]bool{}, errLuatChu, spB, d()); !errors.Is(err, errLuatChu) {
		t.Error(err)
	}
	// không có luật: trả chính data, không đọc database
	s, r2, ctx := chuSvc(nil, nil, spB)
	x := d()
	if out, err := s.luuData(ctx, itemActor, x); err != nil || out != x || len(r2.calls) > 0 {
		t.Errorf("%v %v", err, r2.calls)
	}
}

func TestChuSuaMuc(t *testing.T) {
	s, _, ctx := chuSvc(map[string]map[string]bool{"b": tap("combo/edit")}, nil, spB)
	if _, err := s.SetComboGated(ctx, itemActor, "7", []any{}); !la403(err, "Bạn chưa được cấp quyền sửa Sản phẩm đi kèm (combo) của sản phẩm do B tạo") {
		t.Error(err)
	}
	if err := s.suaMuc(ctx, itemActor, "7", "variants", "Biến thể"); err != nil {
		t.Error(err)
	}
	s.access = chuAccess{loi: errLuatChu}
	if err := s.suaMuc(ctx, itemActor, "7", "combo", "x"); !errors.Is(err, errLuatChu) {
		t.Error(err)
	}
}

func TestChuSaoChep(t *testing.T) {
	src := omap.Of("id", 55.0, "ma_sp", "DZ-1", "ten_sp", "Đèn Dezon", "cong_ty_id", "dz", "nganh", "den", "gia_ban_le", 100000.0,
		"gia_dai_ly", 90000.0, "ck_dai_ly_pct", 10.0, "thuong_hieu", "Dz", "nguoi_tao", "dzb")
	chay := func(luat map[string]map[string]bool, loi error) (string, error) {
		r := &pcRepo{sel: func(table, filter string, noScope bool) []*omap.Map {
			switch {
			case table == "cong_ty" && filter == "id=eq.c1":
				return []*omap.Map{omap.Of("id", "c1", "dung_sp_dezon", true)}
			case table == "cong_ty" && filter == "la_cong_ty_chinh=is.true":
				return []*omap.Map{omap.Of("id", "dz")}
			case table == "db_san_pham" && noScope:
				return []*omap.Map{src.Clone()}
			}
			return nil
		}}
		s, _ := newSvc(r, nil)
		s.access = chuAccess{luat: luat, loi: loi}
		ctx := tenant.With(context.Background(), tenant.Ctx{UID: "A1", Role: "admin", CongTyID: "c1"})
		_, err := s.CopySharedProduct(ctx, itemActor, "55")
		return strings.Join(r.ghi(), "\n"), err
	}
	ghi, err := chay(map[string]map[string]bool{"dzb": tap("ck_dai_ly_pct/view")}, nil)
	if err != nil || strings.Contains(ghi, "gia_ban_le") || strings.Contains(ghi, "ck_dai_ly_pct") || !strings.Contains(ghi, `"ma_sp":"DZ-1"`) || !strings.Contains(ghi, `"thuong_hieu":"Dz"`) {
		t.Errorf("%v %s", err, ghi)
	}
	if ghi, err := chay(nil, nil); err != nil || !strings.Contains(ghi, `"gia_ban_le":100000`) {
		t.Errorf("%v %s", err, ghi)
	}
	if ghi, err := chay(nil, errLuatChu); !errors.Is(err, errLuatChu) || strings.Contains(ghi, "insert db_san_pham") {
		t.Errorf("%v %s", err, ghi)
	}
}

// Lịch sử theo mã không còn sản phẩm nào (đổi mã / đã xoá): không biết chủ -> đóng: bỏ dòng ba giá và dòng của mục bị bỏ xem
// với bất kỳ người tạo sản phẩm nào của công ty.
func TestChuLichSuMaCu(t *testing.T) {
	s, reg, r, ctx := itemSvc(itemAccess{})
	goc := r.pcRepo.sel
	r.pcRepo.sel = func(table, filter string, noScope bool) []*omap.Map {
		if table == "db_san_pham" {
			if strings.Contains(filter, "ma_sp") {
				return nil // mã cũ: không còn sản phẩm nào
			}
			return []*omap.Map{omap.Of("nguoi_tao", "B"), omap.Of("nguoi_tao", "c"), omap.Of("nguoi_tao", "B")}
		}
		return goc(table, filter, noScope)
	}
	call := func(luat map[string]map[string]bool) string {
		t.Helper()
		s.access = chuAccess{luat: luat}
		out, err := reg.Call(ctx, "getProductHistory", itemActor, "MA-CU")
		if err != nil {
			t.Fatal(err)
		}
		return js(out)
	}
	// b bị bỏ xem thương hiệu (không phải giá): vẫn ẩn ba giá, ẩn thương hiệu; bộ nguồn giữ
	ls := call(map[string]map[string]bool{"b": tap("thuong_hieu/view")})
	if strings.Contains(ls, "GIÁ BÁN LẺ") || strings.Contains(ls, "CHIẾT KHẤU") || strings.Contains(ls, `"gia_dai_ly"`) ||
		strings.Contains(ls, "THƯƠNG HIỆU") || !strings.Contains(ls, "BỘ NGUỒN") {
		t.Errorf("mã cũ, luật với b: %s", ls)
	}
	// luật với chủ không còn sản phẩm nào: chỉ ẩn ba giá
	ls = call(map[string]map[string]bool{"zz": tap("thuong_hieu/view")})
	if strings.Contains(ls, "GIÁ BÁN LẺ") || strings.Contains(ls, `"gia_dai_ly"`) || !strings.Contains(ls, "THƯƠNG HIỆU") {
		t.Errorf("mã cũ, luật với zz: %s", ls)
	}
	// không có luật: đủ dòng, không đọc thêm
	r.calls = nil
	if ls = call(nil); !strings.Contains(ls, "GIÁ BÁN LẺ") || !strings.Contains(ls, "THƯƠNG HIỆU") {
		t.Errorf("không có luật: %s", ls)
	}
	for _, c := range r.calls {
		if strings.Contains(c, "db_san_pham ") || strings.HasSuffix(c, "db_san_pham") {
			t.Errorf("không có luật mà đọc thêm: %v", r.calls)
		}
	}
	// lỗi đọc danh mục khi tìm chủ: báo lỗi
	s.access = chuAccess{luat: map[string]map[string]bool{"b": tap("dvt/view")}}
	r.pcRepo.selErr = func(table, filter string) error {
		if table == "db_san_pham" && !strings.Contains(filter, "ma_sp") {
			return errLuatChu
		}
		return nil
	}
	if _, err := reg.Call(ctx, "getProductHistory", itemActor, "MA-CU"); !errors.Is(err, errLuatChu) {
		t.Errorf("lỗi đọc danh mục: %v", err)
	}
}

// Lịch sử của mã còn sản phẩm (do c tạo, không có luật) nhưng có dòng xoá sản phẩm / đổi mã: một phần lịch sử là của sản phẩm đã
// rời mã (có thể do b tạo) -> không biết chủ, đóng như mã cũ. Không có dòng rời mã: theo chủ đang mang mã.
func TestChuLichSuRoiMa(t *testing.T) {
	s, reg, r, ctx := itemSvc(itemAccess{})
	s.access = chuAccess{luat: map[string]map[string]bool{"b": tap("giaDaiLy/view")}}
	goc := r.pcRepo.sel
	roi := []*omap.Map{omap.Of("field", "XOÁ SẢN PHẨM")}
	r.pcRepo.sel = func(table, filter string, noScope bool) []*omap.Map {
		switch {
		case table == "db_san_pham" && strings.Contains(filter, "ma_sp"):
			return []*omap.Map{omap.Of("nguoi_tao", "c")}
		case table == "db_san_pham":
			return []*omap.Map{omap.Of("nguoi_tao", "B"), omap.Of("nguoi_tao", "c")}
		case table == "db_san_pham_history" && strings.Contains(filter, "field=in"):
			return roi
		}
		return goc(table, filter, noScope)
	}
	call := func() string {
		t.Helper()
		out, err := reg.Call(ctx, "getProductHistory", itemActor, "A-1")
		if err != nil {
			t.Fatal(err)
		}
		return js(out)
	}
	if ls := call(); strings.Contains(ls, "GIÁ BÁN LẺ") || strings.Contains(ls, "CHIẾT KHẤU") || strings.Contains(ls, `"gia_dai_ly"`) ||
		!strings.Contains(ls, "THƯƠNG HIỆU") {
		t.Errorf("có dòng rời mã: %s", ls)
	}
	roi = []*omap.Map{omap.Of("field", "MÃ SẢN PHẨM")}
	if ls := call(); strings.Contains(ls, "GIÁ BÁN LẺ") {
		t.Errorf("có dòng đổi mã: %s", ls)
	}
	roi = nil
	if ls := call(); !strings.Contains(ls, "GIÁ BÁN LẺ") || !strings.Contains(ls, `"gia_dai_ly"`) {
		t.Errorf("không có dòng rời mã, chủ c không có luật: %s", ls)
	}
	// lỗi đọc lịch sử khi kiểm rời mã: báo lỗi
	r.pcRepo.selErr = func(table, filter string) error {
		if table == "db_san_pham_history" && strings.Contains(filter, "field=in") {
			return errLuatChu
		}
		return nil
	}
	if _, err := reg.Call(ctx, "getProductHistory", itemActor, "A-1"); !errors.Is(err, errLuatChu) {
		t.Errorf("lỗi đọc lịch sử: %v", err)
	}
}
