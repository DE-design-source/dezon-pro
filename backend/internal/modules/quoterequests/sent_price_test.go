package quoterequests

import (
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// sendPrice: uid gửi dòng 11 (số lượng 2) cho X kèm priceKind (JSON) -> mã yêu cầu. Giá của mọi dòng giả là bait.
func (e *env) sendPrice(uid, kind string) (string, error) {
	r, err := e.create(uid, `{"projectCode":"DA-1","lineIds":["11"],"supplierIds":["co-x"],"priceKind":`+kind+`}`)
	if err != nil {
		return "", err
	}
	return jsval.Str(jsval.Get(jsval.AsArray(r.Val("requests"))[0], "id")), nil
}

func TestGiaGuiKemMacDinhTat(t *testing.T) {
	for _, kind := range []string{"null", `""`} {
		e := newEnv(t)
		id, err := e.sendPrice("a1", kind)
		if err != nil {
			t.Fatal(err)
		}
		it := item(e.supplierGet("x1", id), 0)
		if v, ok := it.Get("sentPrice"); !ok || v != nil || it.Val("unitPrice") != nil {
			t.Errorf("%s: vẫn gửi giá: %s", kind, js(t, it))
		}
		if d := e.get("a1", id); d.Val("sentPriceLabel") != "" || item(d, 0).Val("sentPrice") != nil {
			t.Errorf("%s: bên gửi: %s", kind, js(t, d))
		}
	}
}

// Nhà cung cấp thấy giá điền sẵn, sửa được; giá đã gửi giữ nguyên; chưa lưu thì chưa tính là đã báo giá.
func TestGiaGuiKemNhaCungCapSua(t *testing.T) {
	e := newEnv(t)
	id, err := e.sendPrice("a1", `"sale"`)
	if err != nil {
		t.Fatal(err)
	}
	d := e.supplierGet("x1", id)
	it := item(d, 0)
	if it.Val("unitPrice") != bait || it.Val("sentPrice") != bait || it.Val("amount") != 2*bait {
		t.Fatalf("giá điền sẵn: %s", js(t, it))
	}
	if d.Val("pricedCount") != 0.0 || d.Val("subtotal") != nil || strings.Contains(js(t, d), "Đơn giá bán") || d.Has("sentPriceLabel") {
		t.Errorf("chưa lưu mà tính là đã báo giá, hoặc lộ loại giá: %s", js(t, d))
	}
	g := e.get("a1", id)
	if x := item(g, 0); x.Val("sentPrice") != bait || x.Val("unitPrice") != nil || g.Val("sentPriceLabel") != "Đơn giá bán" || g.Val("subtotal") != nil {
		t.Errorf("bên gửi trước khi báo giá: %s", js(t, g))
	}
	line := jsval.Str(it.Val("id"))
	d = e.ok(e.save("x1", id, `{"version":1,"submit":false,"items":[{"id":`+line+`,"unitPrice":null}]}`))
	if x := item(d, 0); x.Val("unitPrice") != nil || x.Val("sentPrice") != bait {
		t.Errorf("xoá giá điền sẵn: %s", js(t, x))
	}
	d = e.ok(e.save("x1", id, `{"version":2,"submit":true,"items":[{"id":`+line+`,"unitPrice":1000}]}`))
	if d.Val("subtotal") != 2000.0 || d.Val("pricedCount") != 1.0 {
		t.Errorf("gửi báo giá: %s", js(t, d))
	}
	if x := item(e.get("a1", id), 0); x.Val("unitPrice") != 1000.0 || x.Val("sentPrice") != bait {
		t.Errorf("bên gửi sau báo giá: %s", js(t, x))
	}
}

// Giữ nguyên giá điền sẵn rồi gửi luôn: tính đủ tiền.
func TestGiaGuiKemGiuNguyen(t *testing.T) {
	e := newEnv(t)
	id, err := e.sendPrice("a1", `"retail"`)
	if err != nil {
		t.Fatal(err)
	}
	if d := e.ok(e.save("x1", id, `{"version":1,"submit":true}`)); d.Val("subtotal") != 2*bait {
		t.Errorf("tạm tính: %v", d.Val("subtotal"))
	}
}

func TestGiaGuiKemKhongHopLe(t *testing.T) {
	e := newEnv(t)
	for _, kind := range []string{`"donGiaVon"`, `1`, `true`, `["sale"]`, `{}`} {
		_, err := e.sendPrice("a1", kind)
		e.code(err, 400)
	}
	_, err := e.sendPrice("a1", `"dealer"`) // chiết khấu mồi > 100% nên không ra giá
	e.code(err, 400)
	if len(e.r.reqs) != 0 {
		t.Error("lỗi mà vẫn ghi")
	}
}

func TestGiaGuiKemTheoQuyen(t *testing.T) {
	for kind, col := range map[string]string{"retail": "giaNCC", "dealer": "giaDaiLy", "sale": "donGiaCK"} {
		e := newEnv(t)
		e.acc.deny = map[string][]string{"a1": {"boc#" + col}}
		_, err := e.sendPrice("a1", `"`+kind+`"`)
		e.code(err, 403)
		ctx, a := as("a1")
		if got := js(t, e.ok(e.s.Columns(ctx, a)).Val("prices")); strings.Contains(got, kind) || strings.Count(got, "key") != 2 {
			t.Errorf("%s: danh mục giá: %s", kind, got)
		}
	}
	// ẩn theo dòng: không gửi giá của dòng đó
	e := newEnv(t)
	scope := &fakeScope{by: map[string]map[string]contracts.SnapshotRule{"a1": {"SP-11": {NoCost: true}}}}
	e.s.scope = scope
	_, err := e.sendPrice("a1", `"retail"`)
	e.code(err, 400)
	id, err := e.sendPrice("a1", `"sale"`) // giá bán không thuộc nhóm giá nhà cung cấp
	if err != nil {
		t.Fatal(err)
	}
	scope.by["an"] = map[string]contracts.SnapshotRule{"SP-11": {Blank: []string{"donGia"}}}
	if x := item(e.get("an", id), 0); x.Val("sentPrice") != nil {
		t.Errorf("người xem bị ẩn đơn giá vẫn thấy: %s", js(t, x))
	}
	// ẩn theo thương hiệu / người tạo: giá bán cũng ẩn; chỉ bỏ cột Giá NCC (NoCost) thì vẫn thấy giá bán
	for r, want := range map[string]any{"NoCost": 777777.0, "NoSale": nil} {
		scope.by["an"] = map[string]contracts.SnapshotRule{"SP-11": {NoCost: true, NoSale: r == "NoSale"}}
		if x := item(e.get("an", id), 0); x.Val("sentPrice") != want {
			t.Errorf("%s: giá gửi kèm = %v, muốn %v", r, x.Val("sentPrice"), want)
		}
	}
	scope.by["a1"] = map[string]contracts.SnapshotRule{"SP-11": {NoSale: true}}
	_, err = e.sendPrice("a1", `"sale"`) // người gửi bị ẩn giá bán: không gửi được
	e.code(err, 400)
	scope.err = errors.New("lỗi đọc quyền")
	if _, err := e.sendPrice("a1", `"sale"`); err == nil {
		t.Error("lỗi đọc quyền mà vẫn gửi")
	}
	// người xem bị bỏ cột đơn giá
	e = newEnv(t)
	if id, err = e.sendPrice("a1", `"sale"`); err != nil {
		t.Fatal(err)
	}
	e.acc.deny = map[string][]string{"xem": {"boc#donGiaCK"}}
	if d := e.get("xem", id); item(d, 0).Val("sentPrice") != nil || d.Val("sentPriceLabel") != "" {
		t.Errorf("người xem bị bỏ cột vẫn thấy giá gửi kèm")
	}
}

func TestGiaDaiLyLamTron(t *testing.T) {
	l := omap.Of("donGiaVon", 1250000.0, "chietKhau", 33.3, "donGia", 0.0)
	if got := kindOf("dealer").of(l); got != 833750.0 {
		t.Errorf("giá đại lý = %v", got)
	}
	if kindOf("sale").of(l) != nil || kindOf("sale").of(nil) != nil {
		t.Error("dòng chưa có giá phải để trống")
	}
}
