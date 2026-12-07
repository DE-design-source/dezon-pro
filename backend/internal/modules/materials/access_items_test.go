package materials

import (
	"bytes"
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// itemAccess: AccessChecker giả có mục nhỏ. khong = "tab/thao tác" không có; bo = "tab/mục/thao tác" bị bỏ (bỏ view = bỏ edit);
// an = nhóm số bị ẩn.
type itemAccess struct {
	khong, bo, an map[string]bool
}

func (f itemAccess) Can(_ context.Context, a *actor.Actor, _, tab, action string) (bool, error) {
	return a != nil && !f.khong[tab+"/"+action], nil
}
func (itemAccess) LegacyAny(context.Context, *actor.Actor, string) (bool, error) { return false, nil }
func (f itemAccess) ItemDenied(_ context.Context, a *actor.Actor, _, tab, item, action string) bool {
	if a == nil || f.khong[tab+"/"+action] {
		return false
	}
	return f.bo[tab+"/"+item+"/"+action] || f.bo[tab+"/"+item+"/view"]
}
func (f itemAccess) SecureHidden(_ context.Context, a *actor.Actor, _, secure string) bool {
	return a != nil && f.an[secure]
}

func tap(ks ...string) map[string]bool {
	m := map[string]bool{}
	for _, k := range ks {
		m[k] = true
	}
	return m
}

// suaRepo: pcRepo ghi lại bản vá của lệnh sửa.
type suaRepo struct {
	*pcRepo
	va []*omap.Map
}

func (r *suaRepo) Update(ctx context.Context, table, filter string, patch *omap.Map, opt ...database.Opt) ([]*omap.Map, error) {
	r.va = append(r.va, patch)
	return r.pcRepo.Update(ctx, table, filter, patch, opt...)
}

var spMau = omap.Of("id", 7.0, "ma_sp", "A-1", "ten_sp", "Đèn A", "cong_ty_id", "c1", "thuong_hieu", "Duhal", "nganh", "den",
	"gia_ban_le", 1000000.0, "ck_dai_ly_pct", 30.0, "gia_dai_ly", 700000.0, "gia_ban_bo_nguon", 50000.0, "nhom_bt", "BT")

func itemSvc(acc itemAccess, spRows ...*omap.Map) (*Service, *rpc.Registry, *suaRepo, context.Context) {
	r := &suaRepo{pcRepo: &pcRepo{sel: func(table, filter string, _ bool) []*omap.Map {
		switch table {
		case "db_san_pham":
			out := make([]*omap.Map, len(spRows))
			for i, x := range spRows {
				out[i] = x.Clone()
			}
			return out
		case "sp_combo":
			if strings.HasPrefix(filter, "sp_id") {
				return []*omap.Map{omap.Of("id", 1.0, "sp_id", 1.0, "sp_kem_id", 7.0, "so_luong", 1.0)}
			}
		case "db_san_pham_history":
			return []*omap.Map{omap.Of("field", "GIÁ BÁN LẺ", "old_value", "1", "new_value", "2"), omap.Of("field", "CHIẾT KHẤU ĐẠI LÝ (%)"),
				omap.Of("field", "GIÁ BÁN BỘ NGUỒN"), omap.Of("field", "gia_dai_ly"), omap.Of("field", "THƯƠNG HIỆU")}
		}
		return nil
	}}}
	s, reg := newSvc(r, nil)
	s.access = acc
	return s, reg, r, tenant.With(context.Background(), tenant.Ctx{UID: "A1", Role: "admin", CongTyID: "c1"})
}

var itemActor = &actor.Actor{UID: "A1", U: "an", R: "admin", CT: "c1"}

func TestItemVisibleProducts(t *testing.T) {
	goc := []any{prodToObj(spMau), prodToObj(spMau).Set("spChung", true)}
	ds := []*omap.Map{goc[0].(*omap.Map), goc[1].(*omap.Map)}
	truoc := js(goc)
	s, _, _, ctx := itemSvc(itemAccess{})
	if out := s.VisibleProducts(ctx, itemActor, ds); &out[0] != &ds[0] {
		t.Error("không ẩn gì phải trả chính slice")
	}
	s.access = nil
	if out := s.VisibleProducts(ctx, itemActor, ds); &out[0] != &ds[0] {
		t.Error("chưa nối Access phải trả chính slice")
	}
	for _, c := range []struct {
		an     []string
		von, g bool
	}{{[]string{"von"}, true, false}, {[]string{"giaNCC"}, false, true}, {[]string{"von", "giaNCC"}, true, true}} {
		s.access = itemAccess{an: tap(c.an...)}
		out := s.VisibleProducts(ctx, itemActor, ds)
		for i, p := range out {
			if strings.Join(p.Keys(), ",") != strings.Join(ds[i].Keys(), ",") {
				t.Fatalf("%v: đổi bộ khoá %v", c.an, p.Keys())
			}
			raw, raw0 := jsval.AsMap(p.Val("raw")), jsval.AsMap(ds[i].Val("raw"))
			if strings.Join(raw.Keys(), ",") != strings.Join(raw0.Keys(), ",") {
				t.Fatalf("%v: đổi bộ khoá raw", c.an)
			}
			an := func(m, m0 *omap.Map, k string, hid bool, rong any) {
				want := m0.Val(k)
				if hid {
					want = rong
				}
				if m.Val(k) != want {
					t.Errorf("%v %s = %v, mong %v", c.an, k, m.Val(k), want)
				}
			}
			for _, k := range []string{"ckDaiLy", "donGiaVon", "donGiaBan"} {
				an(p, ds[i], k, c.von, 0.0)
			}
			an(p, ds[i], "giaBanLe", c.g, 0.0)
			an(raw, raw0, "ck_dai_ly_pct", c.von, "")
			an(raw, raw0, "gia_ban_le", c.g, "")
			an(raw, raw0, "gia_ban_bo_nguon", c.g, "")
			an(raw, raw0, "thuong_hieu", false, "")
		}
		if l2 := s.VisibleProducts(ctx, itemActor, ds); l2[0] != out[0] || l2[1] != out[1] {
			t.Errorf("%v: lần 2 phải dùng bản nhớ", c.an)
		}
	}
	if js(goc) != truoc {
		t.Error("bản gốc trong cache bị sửa")
	}
	s.cacheClear()
	if len(s.vis) != 0 {
		t.Error("cacheClear phải xoá bản nhớ")
	}
}

// Đọc qua cổng rpc lẫn REST; không bị ẩn gì thì từng byte như hàm lõi.
func TestItemReads(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gets := []struct {
		fn   string
		args []any
		url  string
	}{{"getProducts", nil, "/products"}, {"getDbProduct", []any{"7"}, "/products/7"}, {"getCombo", []any{"7"}, "/products/7/combo"},
		{"getBienThe", []any{"7"}, "/products/7/variants"}, {"getProductHistory", []any{"A-1"}, "/products/A-1/history"}}
	kia := spMau.Clone().Set("id", 8.0)
	chay := func(acc itemAccess) (out []string) {
		s, reg, _, ctx := itemSvc(acc, spMau, kia)
		if !acc.an["von"] && !acc.an["giaNCC"] {
			s.access = nil
			out = nil
		}
		e := gin.New()
		e.Use(func(c *gin.Context) { actor.Set(c, itemActor); c.Request = c.Request.WithContext(ctx) })
		s.RegisterRoutes(e.Group("/api/v1"))
		for _, g := range gets {
			r, err := reg.Call(ctx, g.fn, itemActor, g.args...)
			if err != nil {
				t.Fatalf("%s: %v", g.fn, err)
			}
			w := httptest.NewRecorder()
			e.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1"+g.url, nil))
			if w.Code != 200 || !strings.Contains(w.Body.String(), js(r)) {
				t.Errorf("%s: REST khác rpc: %d %s\n%s", g.fn, w.Code, w.Body.String(), js(r))
			}
			out = append(out, js(r))
		}
		return out
	}
	du := chay(itemAccess{})
	if j := strings.Join(du, ""); !strings.Contains(j, "700000") || !strings.Contains(j, "1000000") {
		t.Fatalf("dữ liệu mẫu thiếu giá: %s", j)
	}
	an := strings.Join(chay(itemAccess{an: tap("von", "giaNCC")}), "")
	for _, x := range []string{"700000", "1000000", "50000", `"ck_dai_ly_pct":30`, `"ckDaiLy":30`, `"ck_dai_ly_pct":"30"`, "GIÁ BÁN LẺ", "CHIẾT KHẤU", "BỘ NGUỒN", "gia_dai_ly\",\"old"} {
		if strings.Contains(an, x) {
			t.Errorf("còn lộ %s", x)
		}
	}
	if !strings.Contains(an, "THƯƠNG HIỆU") || !strings.Contains(an, "Duhal") {
		t.Error("mất dữ liệu không nhạy cảm")
	}
	von := strings.Join(chay(itemAccess{an: tap("von")}), "")
	if strings.Contains(von, "700000") || !strings.Contains(von, "1000000") || !strings.Contains(von, "GIÁ BÁN LẺ") || strings.Contains(von, "CHIẾT KHẤU") {
		t.Errorf("ẩn riêng vốn sai: %s", von)
	}
}

func TestItemExport(t *testing.T) {
	head := func(acc itemAccess) []string {
		s, _, _, ctx := itemSvc(acc, spMau)
		bo, err := s.exportBo(ctx, itemActor)
		if err != nil {
			t.Fatal(err)
		}
		res, err := s.exportProducts(ctx, nil, bo, nil)
		if err != nil {
			t.Fatal(err)
		}
		f, err := excelize.OpenReader(bytes.NewReader(res.Buf))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		rows, _ := f.GetRows(exportSheet)
		return rows[0]
	}
	du := head(itemAccess{})
	it := strings.Join(head(itemAccess{an: tap("von", "giaNCC"), bo: tap("sanpham/thuong_hieu/view", "sanpham/thumb/view")}), "|")
	if n := len(strings.Split(it, "|")); n != len(du)-5 {
		t.Errorf("còn %d cột, mong %d", n, len(du)-5)
	}
	for _, x := range []string{"GIÁ BÁN", "CHIẾT KHẤU", "THƯƠNG HIỆU", nhanAnh} {
		if strings.Contains(it, x) {
			t.Errorf("còn cột %s", x)
		}
	}
}

func la403(err error, msg string) bool {
	st, _ := apperr.Status(err)
	return err != nil && st == 403 && err.Error() == msg
}

func TestItemUpdate(t *testing.T) {
	upd := func(acc itemAccess, data *omap.Map) (*omap.Map, []*omap.Map, error) {
		s, _, r, ctx := itemSvc(acc, spMau)
		out, err := s.UpdateProductGated(ctx, itemActor, "7", data)
		return out, r.va, err
	}
	form := func() *omap.Map {
		return omap.Of("TÊN SẢN PHẨM", "Đèn A2", "THƯƠNG HIỆU", "Duhal", "GIÁ BÁN LẺ", "", "CHIẾT KHẤU ĐẠI LÝ (%)", "", "GIÁ BÁN BỘ NGUỒN", "")
	}
	// ẩn cả nhóm số, hoặc ẩn cột ở tab Danh sách sản phẩm: form gửi "" không được đè giá đang lưu
	for _, acc := range []itemAccess{{an: tap("von", "giaNCC")},
		{bo: tap("sanpham/gia_ban_le/view", "sanpham/ck_dai_ly_pct/view", "sanpham/gia_ban_bo_nguon/view")}} {
		d := form()
		_, va, err := upd(acc, d)
		if err != nil || len(va) != 1 {
			t.Fatalf("%v %v", err, va)
		}
		for _, c := range []string{"gia_ban_le", "ck_dai_ly_pct", "gia_ban_bo_nguon"} {
			if va[0].Has(c) {
				t.Errorf("đè giá bị ẩn %s: %s", c, js(va[0]))
			}
		}
		if va[0].Val("ten_sp") != "Đèn A2" || d.Len() != 5 {
			t.Errorf("bản vá %s, thân gửi lên %s", js(va[0]), js(d))
		}
	}
	// chỉ bị bỏ quyền sửa: đổi -> 403, gửi lại giá cũ -> được
	acc := itemAccess{bo: tap("sanpham/thuong_hieu/edit", "sanpham/gia_ban_le/edit")}
	if _, va, err := upd(acc, omap.Of("THƯƠNG HIỆU", "Khác")); !la403(err, "Bạn chưa được cấp quyền sửa Thương hiệu ở QS") || len(va) > 0 {
		t.Errorf("%v %v", err, va)
	}
	if _, _, err := upd(acc, omap.Of("GIÁ BÁN LẺ", "")); !la403(err, "Bạn chưa được cấp quyền sửa Giá bán lẻ ở QS") {
		t.Error(err)
	}
	if out, _, err := upd(acc, omap.Of("TÊN SẢN PHẨM", "Đèn A2", "THƯƠNG HIỆU", "Duhal", "GIÁ BÁN LẺ", "1000000")); err != nil || out.Val("changes") != 1.0 {
		t.Errorf("%v %s", err, js(out))
	}
	// không bị bỏ gì / chưa nối Access: ghi như cũ
	if _, va, err := upd(itemAccess{}, form()); err != nil || len(va) != 1 || !va[0].Has("gia_ban_le") {
		t.Errorf("%v %v", err, va)
	}
}

func TestItemSave(t *testing.T) {
	save := func(acc itemAccess, co bool, data *omap.Map) (va []*omap.Map, ghi string, err error) {
		var sp []*omap.Map
		if co {
			sp = append(sp, spMau)
		}
		s, _, r, ctx := itemSvc(acc, sp...)
		_, err = s.SaveDbProduct(ctx, itemActor, data, nil)
		for _, c := range r.calls {
			if strings.HasPrefix(c, "insert db_san_pham {") {
				ghi = c
			}
		}
		return r.va, ghi, err
	}
	// Phiếu IT #19: cùng mã + biến thể nhưng khác thương hiệu / NCC là sản phẩm mới, nên muốn cập nhật spMau (Duhal) phải gửi
	// cùng thương hiệu; gửi thương hiệu khác là đường tạo mới.
	d := func() *omap.Map {
		return omap.Of("TÊN SẢN PHẨM", "Đèn A2", "MÃ SẢN PHẨM", " A-1 ", "THƯƠNG HIỆU", "Duhal", "GIÁ BÁN LẺ", 5.0, "CHIẾT KHẤU ĐẠI LÝ (%)", 9.0)
	}
	// trúng sản phẩm đang có: số bị ẩn giữ nguyên, cột khác vẫn lưu, không sửa thân gửi lên
	b := d()
	va, _, err := save(itemAccess{an: tap("von", "giaNCC")}, true, b)
	if err != nil || len(va) != 1 || va[0].Val("gia_ban_le") != 1000000.0 || va[0].Val("ck_dai_ly_pct") != 30.0 || va[0].Val("ten_sp") != "Đèn A2" ||
		va[0].Val("thuong_hieu") != "Duhal" || va[0].Val("ma_sp") != " A-1 " {
		t.Errorf("%v %s", err, js(va))
	}
	if js(b) != js(d()) {
		t.Error("thân gửi lên bị sửa")
	}
	// tạo mới: bỏ giá bị ẩn
	if _, ghi, err := save(itemAccess{an: tap("von")}, false, d()); err != nil || strings.Contains(ghi, "ck_dai_ly_pct") || !strings.Contains(ghi, `"gia_ban_le":5`) {
		t.Errorf("%v %s", err, ghi)
	}
	// chỉ bị bỏ quyền sửa: đổi sản phẩm đang có (cùng hãng, khác chữ) -> 403; giá trị cũ -> được
	sua := itemAccess{bo: tap("sanpham/thuong_hieu/edit")}
	if va, _, err := save(sua, true, d().Set("THƯƠNG HIỆU", "duhal")); !la403(err, "Bạn chưa được cấp quyền sửa Thương hiệu ở QS") || len(va) > 0 {
		t.Errorf("%v %v", err, va)
	}
	if va, _, err := save(sua, true, d()); err != nil || len(va) != 1 {
		t.Errorf("%v %v", err, va)
	}
	// khác thương hiệu: không đụng spMau, đi đường tạo mới (cột thường theo quyền thêm)
	if va, ghi, err := save(sua, true, d().Set("THƯƠNG HIỆU", "Khác")); err != nil || len(va) > 0 || !strings.Contains(ghi, "Khác") {
		t.Errorf("%v %v %s", err, va, ghi)
	}
	// mục khác bị bỏ quyền sửa vẫn chặn khi cập nhật đúng sản phẩm; khác hãng thì xét như tạo mới (không có tab Nhập dữ liệu -> 403)
	suaGia := itemAccess{bo: tap("sanpham/gia_ban_le/edit"), khong: tap("import/create", "import/view")}
	if va, _, err := save(suaGia, true, d()); !la403(err, "Bạn chưa được cấp quyền sửa Giá bán lẻ ở QS") || len(va) > 0 {
		t.Errorf("%v %v", err, va)
	}
	if va, _, err := save(suaGia, true, d().Set("GIÁ BÁN LẺ", 1000000.0)); err != nil || len(va) != 1 {
		t.Errorf("%v %v", err, va)
	}
	if va, ghi, err := save(suaGia, true, d().Set("THƯƠNG HIỆU", "Khác")); !la403(err, "Bạn chưa được cấp quyền sửa Giá bán lẻ ở QS") || len(va) > 0 || ghi != "" {
		t.Errorf("%v %v %s", err, va, ghi)
	}
	// tạo mới: cột thường theo quyền thêm; giá theo ô ở tab Nhập dữ liệu, không có tab đó -> 403
	if _, ghi, err := save(sua, false, d()); err != nil || !strings.Contains(ghi, "Duhal") {
		t.Errorf("%v %s", err, ghi)
	}
	gia := tap("sanpham/gia_ban_le/edit")
	if _, ghi, err := save(itemAccess{bo: gia}, false, d()); err != nil || !strings.Contains(ghi, `"gia_ban_le":5`) {
		t.Errorf("%v %s", err, ghi)
	}
	if _, _, err := save(itemAccess{bo: gia, khong: tap("import/create", "import/view")}, false, d()); !la403(err, "Bạn chưa được cấp quyền sửa Giá bán lẻ ở QS") {
		t.Error(err)
	}
	// chỉ có tab Nhập dữ liệu và bị bỏ ô %Chiết khấu: bỏ nhãn, giữ giá đang lưu
	nhap := itemAccess{bo: tap("import/ckDaiLy/view"), khong: tap("sanpham/view", "sanpham/create", "sanpham/edit")}
	if va, _, err := save(nhap, true, d()); err != nil || len(va) != 1 || va[0].Val("ck_dai_ly_pct") != 30.0 || va[0].Val("gia_ban_le") != 5.0 {
		t.Errorf("%v %s", err, js(va))
	}
	if _, ghi, err := save(nhap, false, d()); err != nil || strings.Contains(ghi, "ck_dai_ly_pct") {
		t.Errorf("%v %s", err, ghi)
	}
	// nhập hàng loạt: dòng bị 403 (sửa chữ thương hiệu của spMau) vào errors, không hỏng cả lô
	s, _, _, ctx := itemSvc(sua, spMau)
	out, err := s.ImportGated(ctx, itemActor, []any{omap.Of("_raw", omap.Of("TÊN SẢN PHẨM", "Đèn A", "MÃ SẢN PHẨM", "A-1", "THƯƠNG HIỆU", "duhal"))})
	if err != nil || !strings.Contains(js(out), "Bạn chưa được cấp quyền sửa Thương hiệu ở QS") {
		t.Errorf("%v %s", err, js(out))
	}
	// không bị bỏ gì: không đọc thêm database
	s, _, r, ctx := itemSvc(itemAccess{}, spMau)
	s.access = itemAccess{}
	if x, err := s.luuData(ctx, itemActor, b); err != nil || x != b || len(r.calls) > 0 {
		t.Errorf("%v %v", err, r.calls)
	}
}

func TestItemComboBienThe(t *testing.T) {
	s, _, r, ctx := itemSvc(itemAccess{bo: tap("sanpham/combo/view", "sanpham/variants/edit")}, spMau)
	if _, err := s.SetComboGated(ctx, itemActor, "7", []any{}); !la403(err, "Bạn chưa được cấp quyền sửa Sản phẩm đi kèm (combo) ở QS") {
		t.Error(err)
	}
	if _, err := s.SetBienTheGated(ctx, itemActor, "7", []any{}); !la403(err, "Bạn chưa được cấp quyền sửa Biến thể ở QS") {
		t.Error(err)
	}
	if len(r.ghi()) > 0 {
		t.Errorf("không được ghi: %v", r.ghi())
	}
}

// errAccess: đọc quyền số nhạy cảm bị lỗi (contracts.SecureReader), như lúc database chớp.
type errAccess struct{ itemAccess }

func (errAccess) SecureHidden(context.Context, *actor.Actor, string, string) bool { return true }
func (errAccess) SecureHiddenErr(context.Context, *actor.Actor, string, string) (bool, error) {
	return false, errDocQuyen
}

var errDocQuyen = errors.New("mất kết nối")

// Lỗi đọc quyền: đường đọc / xuất báo lỗi thay vì gửi giá 0, lệnh ghi báo lỗi và không ghi gì (không bỏ giá rồi vẫn lưu).
func TestItemLoiDocQuyen(t *testing.T) {
	s, reg, r, ctx := itemSvc(itemAccess{}, spMau)
	s.access = errAccess{}
	for _, c := range []struct {
		fn   string
		args []any
	}{{"getProducts", nil}, {"getDbProduct", []any{"7"}}, {"getCombo", []any{"7"}}, {"getBienThe", []any{"7"}}, {"getProductHistory", []any{"A-1"}},
		{"updateDbProductTracked", []any{"7", omap.Of("GIÁ BÁN LẺ", 5.0)}},
		{"saveDbProduct", []any{omap.Of("TÊN SẢN PHẨM", "B", "GIÁ BÁN LẺ", 5.0)}}} {
		if out, err := reg.Call(ctx, c.fn, itemActor, c.args...); !errors.Is(err, errDocQuyen) {
			t.Errorf("%s: %v %s", c.fn, err, js(out))
		}
	}
	if len(r.ghi()) > 0 {
		t.Errorf("không được ghi: %v", r.ghi())
	}
	if _, err := s.exportBo(ctx, itemActor); !errors.Is(err, errDocQuyen) {
		t.Errorf("xuất: %v", err)
	}
	ds := []*omap.Map{prodToObj(spMau)}
	if out, err := s.VisibleProductsErr(ctx, itemActor, ds); !errors.Is(err, errDocQuyen) || out != nil {
		t.Errorf("VisibleProductsErr: %v %v", err, out)
	}
	if p := s.VisibleProducts(ctx, itemActor, ds)[0]; p.Val("donGiaVon") != 0.0 || p.Val("giaBanLe") != 0.0 {
		t.Error("VisibleProducts phải đóng khi lỗi")
	}
	s.access = itemAccess{}
	if out, err := s.VisibleProductsErr(ctx, itemActor, ds); err != nil || &out[0] != &ds[0] {
		t.Errorf("không ẩn gì phải trả chính slice: %v", err)
	}
}
