package quoterequests

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"qspro-backend/internal/modules/access"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func (e *env) columnKeys(uid string) []string {
	e.t.Helper()
	ctx, a := as(uid)
	out := []string{}
	for _, x := range jsval.AsArray(e.ok(e.s.Columns(ctx, a)).Val("columns")) {
		out = append(out, jsval.Str(jsval.Get(x, "key")))
	}
	return out
}

// Danh mục cột bỏ đúng các cột bị bỏ xem ở Bóc tách và Danh sách sản phẩm; tài khoản đủ quyền không đổi. Bỏ xem mã, thông tin chính hoặc
// thông số thiết kế thì bỏ mọi cột thông số (" sp." = mọi khoá sp.*).
func TestDanhMucCotTheoQuyen(t *testing.T) {
	e := newEnv(t)
	full := e.columnKeys("a1")
	if len(full) != len(sentCols)+len(specCols) {
		t.Fatalf("đủ quyền: %d cột", len(full))
	}
	for item, gone := range map[string]string{"boc#hinhAnh": "image", "boc#maSP": "productCode sp.", "boc#thuongHieu": "brand", "boc#moTa": "description sp.",
		"boc#kichThuoc": "dimensions sp.", "boc#khuVuc": "room", "boc#maBanVe": "drawingCode", "boc#dvt": "unit", "boc#giaNCC": "", "sanpham#dong_sp": "sp.dong_sp",
		"sanpham#nhom_sp": "sp.nhom_sp", "sanpham#hang_muc": "sp.hang_muc productType", "sanpham#tinh_nang": "sp.tinh_nang", "sanpham#ma_sp": ""} {
		e.acc.deny = map[string][]string{"an": {item}}
		want := slices.DeleteFunc(slices.Clone(full), func(k string) bool {
			return slices.Contains(strings.Fields(gone), k) || strings.HasSuffix(gone, " sp.") && strings.HasPrefix(k, "sp.")
		})
		if got := e.columnKeys("an"); !slices.Equal(got, want) {
			t.Errorf("bỏ %s: còn %d cột, muốn %d", item, len(got), len(want))
		}
	}
	e.acc.deny = map[string][]string{"an": {"sanpham#thongSo"}}
	if got := e.columnKeys("an"); len(got) != len(sentCols)+4 || slices.Contains(got, "sp.bao_hanh_nam") || !slices.Contains(got, "sp.dong_sp") {
		t.Errorf("bỏ thongSo: %v", got)
	}
	if got := e.columnKeys("a1"); !slices.Equal(got, full) {
		t.Error("tài khoản khác bị ảnh hưởng")
	}
}

// Gửi cột bị bỏ xem -> 403 kê tên cột, không ghi gì; không gửi khoá columns thì mặc định trừ cột đó; bản chụp để trống.
func TestGuiCotBiBoXem(t *testing.T) {
	e := newEnv(t)
	f := &fakeProducts{by: map[string][]any{"a1": {product("p1", "SP-11", omap.Of("cri", "Ra95", "nhom_sp", ""), "dongSanPham", "BAIT-dong")}}}
	e.s.products = f
	e.acc.deny = map[string][]string{"a1": {"boc#thuongHieu", "boc#hinhAnh", "sanpham#dong_sp"}}
	_, err := e.sendCols(`["unit","sp.dong_sp","brand","image","sp.cri"]`)
	if e.code(err, 403); err == nil || err.Error() != "Bạn chưa được cấp quyền xem cột Ảnh, Thương hiệu, Dòng sản phẩm nên không gửi được cho nhà cung cấp, bỏ chọn rồi gửi lại" {
		t.Errorf("câu lỗi: %v", err)
	}
	_, err = e.sendCols(`["image","khong_co"]`)
	e.code(err, 400)
	if len(e.r.reqs)+len(e.r.items)+len(e.n.sent)+f.reads != 0 {
		t.Fatal("bị từ chối mà vẫn đọc danh mục hoặc ghi")
	}
	const left = `["productCode","description","dimensions","unit"]`
	for _, columns := range []string{"", "null"} {
		id, err := e.sendCols(columns)
		if err != nil {
			t.Fatal(err)
		}
		e.onlyCols("nhà cung cấp", e.supplierGet("x1", id), left, left)
	}
	// nhóm trống không lấy Dòng sản phẩm đang bị ẩn
	id, err := e.sendCols(`["sp.cri","sp.nhom_sp"]`)
	if err != nil {
		t.Fatal(err)
	}
	it := e.r.items[len(e.r.items)-1]
	if it.Val("thuong_hieu") != "" || it.Val("hinh_anh") != "" || it.Val("ma_sp") != "SP-11" {
		t.Errorf("bản chụp: %s", js(t, it))
	}
	for when, d := range map[string]*omap.Map{"bên gửi": e.get("a1", id), "nhà cung cấp": e.supplierGet("x1", id)} {
		if got := js(t, item(d, 0).Val("specs")); got != `{"sp.cri":"Ra95","sp.nhom_sp":""}` {
			t.Errorf("%s: specs %s", when, got)
		}
	}
}

// Người xem bị bỏ cột mở yêu cầu của người đủ quyền: ô của cột đó trống; người gửi và nhà cung cấp vẫn thấy.
func TestXemCotBiBoXem(t *testing.T) {
	e := newEnv(t)
	e.s.products = &fakeProducts{by: map[string][]any{"a1": {product("p1", "SP-11", omap.Of("cri", "Ra95", "tinh_nang", "Chống ẩm"))}}}
	id, err := e.sendCols(`["image","productCode","sp.cri","sp.tinh_nang"]`)
	if err != nil {
		t.Fatal(err)
	}
	e.acc.deny = map[string][]string{"an": {"boc#thuongHieu", "sanpham#thongSo"}}
	it := item(e.get("an", id), 0)
	if it.Val("brand") != "" || it.Val("productCode") != "SP-11" || it.Val("image") != "/files/a.jpg" || js(t, it.Val("specs")) != `{"sp.cri":"","sp.tinh_nang":"Chống ẩm"}` {
		t.Errorf("người bị bỏ xem: %s", js(t, it))
	}
	e.acc.deny["an"] = []string{"boc#moTa"}
	if it := item(e.get("an", id), 0); it.Val("description") != "" || js(t, it.Val("specs")) != `{"sp.cri":"","sp.tinh_nang":""}` {
		t.Errorf("bỏ xem thông tin chính: %s", js(t, it))
	}
	for when, d := range map[string]*omap.Map{"người gửi": e.get("a1", id), "nhà cung cấp": e.supplierGet("x1", id)} {
		if it := item(d, 0); it.Val("productCode") != "SP-11" || js(t, it.Val("specs")) != `{"sp.cri":"Ra95","sp.tinh_nang":"Chống ẩm"}` {
			t.Errorf("%s: %s", when, js(t, it))
		}
	}
}

// Ô bị ẩn theo hạng mục (SnapshotRule.Blank): chi tiết không trả lại; ẩn mã, thông tin chính hoặc thông số thiết kế thì không có thông số.
func TestOTrongTheoHangMuc(t *testing.T) {
	const specs = `{"sp.cri":"Ra95"}`
	for _, c := range []struct {
		blank []string
		empty []string
		specs string
	}{
		{nil, nil, specs},
		{[]string{"hinhAnh", "khuVuc", "maBanVe", "thuongHieu", "dvt", "ghiChu"}, []string{"image", "room", "drawingCode", "brand", "unit"}, specs},
		{[]string{"maSP"}, []string{"productCode"}, `{"sp.cri":""}`},
		{[]string{"moTa"}, []string{"description"}, `{"sp.cri":""}`},
		{[]string{"kichThuoc"}, []string{"dimensions"}, `{"sp.cri":""}`},
	} {
		e := newEnv(t)
		p := product("p1", "SP-11", omap.Of("cri", "Ra95"))
		e.s.products, e.s.lines = &fakeProducts{by: map[string][]any{"a1": {p}}}, lineSpID{id: "p1"}
		scope := &fakeScope{by: map[string]map[string]contracts.SnapshotRule{"an": {"SP-11": {Blank: c.blank}}}}
		e.s.scope = scope
		id, err := e.sendCols(`["sp.cri"]`)
		if err != nil {
			t.Fatal(err)
		}
		it := item(e.get("an", id), 0)
		for k, v := range goods {
			want := v
			if slices.Contains(c.empty, k) {
				want = ""
			}
			if it.Val(k) != want {
				t.Errorf("%v: %s = %v, muốn %q", c.blank, k, it.Val(k), want)
			}
		}
		if got := js(t, it.Val("specs")); got != c.specs {
			t.Errorf("%v: specs %s", c.blank, got)
		}
		if got := js(t, item(e.get("a1", id), 0).Val("specs")); got != specs {
			t.Errorf("%v: người gửi: %s", c.blank, got)
		}
		// chính người bị ẩn gửi: thông số để trống dù dòng còn spId
		scope.by["a1"] = scope.by["an"]
		if id, err = e.sendCols(`["sp.cri"]`); err != nil {
			t.Fatal(err)
		}
		if got := js(t, item(e.supplierGet("x1", id), 0).Val("specs")); got != c.specs {
			t.Errorf("%v: nhà cung cấp nhận %s, muốn %s", c.blank, got, c.specs)
		}
	}
}

// Số lượng bị ẩn theo hạng mục: không trả số lượng, thành tiền và tổng (chia cho đơn giá là ra số lượng).
func TestSoLuongBiAnTheoHangMuc(t *testing.T) {
	e := newEnv(t)
	id := e.quoted()
	e.s.scope = &fakeScope{by: map[string]map[string]contracts.SnapshotRule{"an": {"SP-11": {Blank: []string{"soLuong"}}}}}
	e.acc.hide = nil
	d := e.get("an", id)
	if it := item(d, 0); it.Val("quantity") != 0.0 || it.Val("amount") != nil || it.Val("unitPrice") != 1000.0 || d.Val("total") != nil || e.card("an", id).Val("total") != nil {
		t.Errorf("lộ số lượng: %s", js(t, d))
	}
	if item(d, 1).Val("amount") != 3000.0 || e.get("a1", id).Val("total") != 5500.0 {
		t.Error("dòng khác hoặc tài khoản khác bị ảnh hưởng")
	}
}

func TestDocLuatHangMucLoiThiKhongGui(t *testing.T) {
	e := newEnv(t)
	e.s.products, e.s.scope = &fakeProducts{}, &fakeScope{err: errors.New("mất kết nối")}
	if _, err := e.sendCols(`["sp.cri"]`); err == nil || !strings.Contains(err.Error(), "mất kết nối") || len(e.r.reqs) != 0 {
		t.Errorf("lỗi đọc quyền mà vẫn gửi: %v", err)
	}
}

// grantRepo: kho của module access với đúng 1 bộ quyền cho mọi tài khoản.
type grantRepo struct {
	access.Repository
	grants *omap.Map
}

func (grantRepo) UserByID(_ context.Context, id string) (*omap.Map, error) {
	return omap.Of("id", id, "username", id, "role", "staff", "cong_ty_id", coA), nil
}
func (grantRepo) CompanyByID(_ context.Context, id string) (*omap.Map, error) {
	return omap.Of("id", id), nil
}
func (r grantRepo) GrantRow(_ context.Context, _, uid string) (*omap.Map, error) {
	if uid == "" {
		return nil, nil
	}
	return omap.Of("quyen", r.grants), nil
}

// Khoá mục nhỏ đúng tên trong catalog.json: chạy với module access thật.
func TestCotTheoCatalogThat(t *testing.T) {
	e := newEnv(t)
	keys := func(deny string) []string {
		e.s.access = access.New(access.Deps{Repo: grantRepo{grants: obj(t, `{"qs":{"boc":["view"],"sanpham":["view"],"guibaogia":["view","create"]`+deny+`}}`)}})
		return e.columnKeys("a1")
	}
	if n := len(keys("")); n != len(sentCols)+len(specCols) {
		t.Errorf("đủ quyền: %d cột", n)
	}
	const v = `":["view"]`
	got := keys(`,"!":{"boc":{"hinhAnh` + v + `,"maSP` + v + `,"thuongHieu` + v + `,"moTa` + v + `,"kichThuoc` + v + `,"khuVuc` + v + `,"maBanVe` + v + `,"dvt` + v +
		`},"sanpham":{"thongSo` + v + `,"dong_sp` + v + `,"nhom_sp` + v + `,"hang_muc` + v + `,"tinh_nang` + v + `}}`)
	if !slices.Equal(got, []string{"floor"}) {
		t.Errorf("bỏ hết mục: còn %v", got)
	}
	_, err := e.create("a1", `{"projectCode":"DA-1","lineIds":["11"],"supplierIds":["co-x"],"columns":["brand"]}`)
	if e.code(err, 403); len(e.r.reqs) != 0 {
		t.Error("bị từ chối mà vẫn ghi")
	}
}
