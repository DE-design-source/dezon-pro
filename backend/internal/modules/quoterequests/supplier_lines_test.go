package quoterequests

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const addLamp = `{"productCode":"NCC-1","productName":"ZĐèn","brand":"ZHÃNG","description":"ZTIN","dimensions":"ZKT","image":"/files/sp/den.jpg","unit":"Bộ",` +
	`"productType":"ZLOẠI","floor":"ZTẦNG","room":"ZPHÒNG","drawingCode":"ZBV","quantity":2.5,"unitPrice":1000,"note":"ZGHI"}`

func itemID(m *omap.Map, i int) string { return jsval.Str(item(m, i).Val("id")) }

func names(m *omap.Map) string {
	out := []string{}
	for _, x := range jsval.AsArray(m.Val("items")) {
		out = append(out, jsval.Str(jsval.Get(x, "productName")))
	}
	return strings.Join(out, ",")
}

func wantVals(t *testing.T, when string, m *omap.Map, want ...any) {
	t.Helper()
	for i := 0; i < len(want); i += 2 {
		if v, ok := m.Get(want[i].(string)); !ok || v != want[i+1] {
			t.Errorf("%s: %s = %v, muốn %v", when, want[i], v, want[i+1])
		}
	}
}

func TestNhaCungCapThemSuaXoaDong(t *testing.T) {
	e := newEnv(t)
	id := e.send() // dòng 11 SL 2, dòng 12 SL 1,5
	before := js(t, jsval.Rows(e.r.items))
	d := e.ok(e.save("x1", id, `{"version":1,"submit":false,"addedItems":[`+addLamp+`,{"productName":"ZThứ hai","quantity":1}]}`))
	if names(d) != "Bồn cầu,Lavabo,ZĐèn,ZThứ hai" {
		t.Fatalf("thứ tự dòng: %s", names(d))
	}
	// dòng thêm đủ nội dung dù bên gửi không gửi cột Tầng, Phòng...
	wantVals(t, "dòng thêm", item(d, 2), "added", true, "excluded", false, "sentQuantity", nil, "quantity", 2.5, "amount", 2500.0, "productCode", "NCC-1", "brand", "ZHÃNG",
		"description", "ZTIN", "dimensions", "ZKT", "image", "/files/sp/den.jpg", "unit", "Bộ", "productType", "ZLOẠI", "floor", "ZTẦNG", "room", "ZPHÒNG", "drawingCode", "ZBV",
		"note", "ZGHI", "sentPrice", nil)
	wantVals(t, "dòng bên gửi", item(d, 0), "added", false, "excluded", false, "sentQuantity", 2.0, "quantity", 2.0, "floor", "")
	wantVals(t, "chưa có giá", item(d, 3), "unitPrice", nil, "amount", nil, "unit", "")
	wantVals(t, "thẻ", d, "subtotal", 2500.0, "itemCount", 4.0, "pricedCount", 1.0)

	lamp, second := itemID(d, 2), itemID(d, 3)
	d = e.ok(e.save("x1", id, `{"version":2,"submit":false,"items":[{"id":`+lamp+`,"productName":"ZĐèn 2","room":"","quantity":3,"unitPrice":2000}],"removedItems":[`+second+
		`],"addedItems":[{"productName":"ZThứ ba","quantity":0.001,"unitPrice":null}]}`))
	if names(d) != "Bồn cầu,Lavabo,ZĐèn 2,ZThứ ba" {
		t.Errorf("sau khi sửa, xoá: %s", names(d))
	}
	wantVals(t, "dòng thêm đã sửa", item(d, 2), "quantity", 3.0, "amount", 6000.0, "room", "", "floor", "ZTẦNG", "note", "ZGHI")
	if after := js(t, jsval.Rows(e.r.items[:2])); after != before {
		t.Errorf("dòng của bên gửi bị đổi:\n%s\n%s", before, after)
	}
	keys := item(d, 0).Keys()
	if got := strings.Join(keys[len(keys)-4:], ","); got != "sentPrice,added,excluded,sentQuantity" {
		t.Errorf("khoá mới phải đứng cuối: %s", got)
	}
}

func TestNhaCungCapDoiSoLuongVaKhongBaoGia(t *testing.T) {
	e := newEnv(t)
	id := e.send()
	d := e.supplierGet("x1", id)
	l1, l2 := itemID(d, 0), itemID(d, 1)
	d = e.ok(e.save("x1", id, `{"version":1,"submit":false,"items":[{"id":`+l1+`,"quantity":2.125,"unitPrice":1000},{"id":`+l2+`,"unitPrice":500,"excluded":true}]}`))
	wantVals(t, "sửa số lượng", item(d, 0), "quantity", 2.125, "sentQuantity", 2.0, "amount", 2125.0)
	wantVals(t, "không báo giá", item(d, 1), "excluded", true, "unitPrice", 500.0, "amount", nil)
	wantVals(t, "thẻ", d, "subtotal", 2125.0, "itemCount", 1.0, "pricedCount", 1.0)

	// không gửi quantity, excluded = giữ
	d = e.ok(e.save("x1", id, `{"version":2,"submit":false,"items":[{"id":`+l1+`,"note":"x"},{"id":`+l2+`,"note":"y"}]}`))
	wantVals(t, "giữ số lượng", item(d, 0), "quantity", 2.125)
	wantVals(t, "giữ không báo giá", item(d, 1), "excluded", true)

	_, err := e.save("x1", id, `{"version":3,"submit":true,"items":[{"id":`+l1+`,"excluded":true}]}`)
	e.code(err, 400) // không còn dòng nào báo giá
	for i, back := range []string{"null", "2"} {
		e.ok(e.save("x1", id, fmt.Sprintf(`{"version":%d,"submit":false,"items":[{"id":%s,"quantity":9}]}`, 3+2*i, l1)))
		d = e.ok(e.save("x1", id, fmt.Sprintf(`{"version":%d,"submit":false,"items":[{"id":%s,"quantity":%s}]}`, 4+2*i, l1, back)))
		if wantVals(t, "trở lại số gốc", item(d, 0), "quantity", 2.0, "amount", 2000.0); e.r.items[0].Val("so_luong_ncc") != nil || e.r.items[0].Val("so_luong") != 2.0 {
			t.Errorf("lưu: %s", js(t, e.r.items[0]))
		}
	}
	d = e.ok(e.save("x1", id, `{"version":7,"submit":true,"items":[{"id":`+l2+`,"excluded":false}]}`))
	wantVals(t, "báo giá lại", d, "subtotal", 2750.0, "itemCount", 2.0)
}

// Dòng thêm, số lượng sửa, dòng bỏ là nháp riêng tới khi báo giá được gửi: chi tiết, danh sách, thẻ khi sửa đều như lúc gửi đi.
func TestNhapDongThemKhongLo(t *testing.T) {
	e := newEnv(t)
	id := e.send()
	before := js(t, e.get("a1", id).Val("items"))
	d := e.supplierGet("x1", id)
	l1, l2 := itemID(d, 0), itemID(d, 1)
	const edit = `"items":[{"id":%s,"quantity":7,"unitPrice":1000},{"id":%s,"excluded":true,"unitPrice":123457}],"addedItems":[` + addLamp + `]}`
	e.ok(e.save("x1", id, `{"version":1,"submit":false,`+fmt.Sprintf(edit, l1, l2)))
	hidden := func(when string, card *omap.Map) {
		t.Helper()
		if got := js(t, e.get("a1", id).Val("items")); got != before {
			t.Errorf("%s: bên gửi thấy nháp:\n%s\n%s", when, before, got)
		}
		for _, c := range []*omap.Map{e.get("a1", id), e.card("a1", id), card} {
			wantVals(t, when, c, "itemCount", 2.0, "subtotal", nil, "total", nil)
		}
	}
	hidden("đang nháp", e.ok(e.patch("a1", id, `{"version":2,"message":"Nhắc"}`)))
	hidden("đã đóng", e.ok(e.patch("a1", id, `{"version":3,"status":"rejected"}`)))
	e.ok(e.patch("a1", id, `{"version":4,"status":"sent"}`))

	e.ok(e.save("x1", id, `{"version":5,"submit":true}`))
	d = e.get("a1", id)
	wantVals(t, "đã gửi", d, "itemCount", 2.0, "subtotal", 9500.0)
	wantVals(t, "số lượng sửa", item(d, 0), "quantity", 7.0, "sentQuantity", 2.0, "amount", 7000.0, "added", false)
	wantVals(t, "không báo giá", item(d, 1), "excluded", true, "unitPrice", nil, "amount", nil, "quantity", 1.5)
	wantVals(t, "dòng thêm", item(d, 2), "added", true, "productName", "ZĐèn", "unitPrice", 1000.0, "amount", 2500.0, "sentQuantity", nil, "lineId", nil, "categoryCode", "")
	if k := item(d, 2).Keys(); k[len(k)-1] != "lineId" {
		t.Errorf("lineId không đứng cuối: %v", k)
	}
	wantVals(t, "danh sách", e.card("a1", id), "itemCount", 2.0, "subtotal", 9500.0)
	for _, x := range jsval.AsArray(e.get("an", id).Val("items")) { // bị bỏ mục giá nhà cung cấp
		if jsval.Get(x, "unitPrice") != nil || jsval.Get(x, "amount") != nil {
			t.Errorf("tài khoản ẩn giá: %s", js(t, x))
		}
	}
}

func TestDongNhaCungCapDauVaoSai(t *testing.T) {
	e := newEnv(t)
	id := e.send()
	r := e.ok(e.create("a1", `{"projectCode":"DA-1","lineIds":["13"],"supplierIds":["co-x"]}`))
	other := jsval.Str(jsval.Get(jsval.AsArray(r.Val("requests"))[0], "id"))
	od := e.ok(e.save("x1", other, `{"version":1,"submit":false,"addedItems":[`+addLamp+`]}`))
	d := e.ok(e.save("x1", id, `{"version":1,"submit":false,"addedItems":[`+addLamp+`]}`))
	line, mine := itemID(d, 0), itemID(d, 2)
	add := func(s string) string { return `"addedItems":[{` + s + `}]` }
	edit := func(id, s string) string { return `"items":[{"id":` + id + `,` + s + `}]` }
	bad := []string{
		add(`"quantity":1`), add(`"productName":"  ","quantity":1`), add(`"productName":5,"quantity":1`), add(`"productName":"a"`),
		add(`"productName":"a","quantity":1,"unitPrice":-1`), add(`"productName":"a","quantity":1,"unitPrice":1.5`), add(`"productName":"a","quantity":1,"unitPrice":1e13`),
		add(`"productName":"a","quantity":1,"note":"` + strings.Repeat("a", maxItemNote+1) + `"`), add(`"productName":"a\u0000","quantity":1`),
		add(`"productName":"a","quantity":1e9,"unitPrice":1e12`), // tổng vượt giới hạn
		`"addedItems":{}`, `"addedItems":[1]`, `"removedItems":"1"`, `"removedItems":[null]`, `"removedItems":[{}]`,
		`"removedItems":[` + line + `]`, `"removedItems":[999]`, `"removedItems":[` + itemID(od, 1) + `]`,
		`"removedItems":[` + mine + `],` + edit(mine, `"note":"x"`),
		edit(itemID(od, 0), `"quantity":1`), edit(itemID(od, 1), `"quantity":1`), edit(line, `"productName":"Đổi tên"`), edit(line, `"excluded":null`), edit(line, `"excluded":1`),
		edit(mine, `"quantity":null`), edit(mine, `"productName":""`), edit(mine, `"image":"javascript:alert(1)"`),
	}
	for _, q := range []string{"0", "-1", "1.0001", "1e10", `"2"`, "true"} {
		bad = append(bad, add(`"productName":"a","quantity":`+q), edit(line, `"quantity":`+q), edit(mine, `"quantity":`+q))
	}
	for _, u := range []string{"javascript:alert(1)", "JavaScript:alert(1)", "data:image/png;base64,AA", "//evil.vn/a.png", "/files/../.env", "/etc/passwd", "a.png", "http://", "ftp://a/b", `/files/a\\..\\b`, "file:///c:/a"} {
		bad = append(bad, add(`"productName":"a","quantity":1,"image":"`+u+`"`))
	}
	for _, c := range contentCols {
		bad = append(bad, strings.Replace(add(`"productName":"a","quantity":1,"`+c.key+`":"`+strings.Repeat("ă", c.max+1)+`"`), `"productName":"a",`, map[bool]string{true: "", false: `"productName":"a",`}[c.key == "productName"], 1))
	}
	before := js(t, jsval.Rows(e.r.items)) + js(t, jsval.Rows(e.r.reqs))
	for _, rest := range bad {
		_, err := e.save("x1", id, `{"version":2,"submit":false,`+rest+`}`)
		if e.code(err, 400); t.Failed() {
			t.Fatal(rest[:min(len(rest), 200)])
		}
	}
	good := `{"version":2,"submit":false,` + add(`"productName":"a","quantity":1`) + `}`
	_, err := e.save("y1", id, good)
	e.code(err, 404)
	_, err = e.save("a1", id, good)
	e.code(err, 403)
	_, err = e.save("xem_x", id, good)
	e.code(err, 403)
	_, err = e.save("x1", id, strings.Replace(good, `:2,`, `:1,`, 1))
	e.code(err, 409)
	if after := js(t, jsval.Rows(e.r.items)) + js(t, jsval.Rows(e.r.reqs)); after != before {
		t.Errorf("bị từ chối mà dữ liệu đổi:\n%s\n%s", before, after)
	}
	for _, n := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := qtyIn(n); err == nil {
			t.Errorf("nhận số lượng %v", n)
		}
		if _, err := priceIn(n); err == nil {
			t.Errorf("nhận đơn giá %v", n)
		}
	}
	for _, u := range []string{"", "/files/sp/ảnh 1.jpg", "/media?token=abc", "https://dezon.vn/a.jpg?x=1", "HTTP://dezon.vn/a.jpg"} {
		if !imageOK(u) {
			t.Errorf("từ chối ảnh %q", u)
		}
	}
}

func TestToiDaDongThem(t *testing.T) {
	e := newEnv(t)
	id := e.send()
	rows := func(n int) string {
		return strings.TrimSuffix(strings.Repeat(`{"productName":"a","quantity":1},`, n), ",")
	}
	_, err := e.save("x1", id, `{"version":1,"submit":false,"addedItems":[`+rows(maxAdded+1)+`]}`)
	e.code(err, 400)
	d := e.ok(e.save("x1", id, `{"version":1,"submit":false,"addedItems":[`+rows(maxAdded)+`]}`))
	_, err = e.save("x1", id, `{"version":2,"submit":false,"addedItems":[`+rows(1)+`]}`)
	e.code(err, 400)
	e.ok(e.save("x1", id, `{"version":2,"submit":false,"removedItems":["`+itemID(d, 2)+`"],"addedItems":[`+rows(1)+`]}`))
	if n := len(e.r.items); n != maxAdded+2 {
		t.Errorf("số dòng: %d", n)
	}
}

// Luật ẩn của bên gửi trên dòng nhà cung cấp thêm (không có dòng gốc, không có hạng mục).
func TestLuatAnTrenDongThem(t *testing.T) {
	e := newEnv(t)
	id := e.send()
	d := e.supplierGet("x1", id)
	e.ok(e.save("x1", id, `{"version":1,"submit":true,"items":[{"id":`+itemID(d, 0)+`,"unitPrice":1000,"quantity":7}],"addedItems":[`+addLamp+`]}`))
	scope := &fakeScope{by: map[string]map[string]contracts.SnapshotRule{"an": {}}}
	e.s.scope, e.acc.hide = scope, nil
	last := func() *omap.Map {
		x := jsval.AsArray(e.get("an", id).Val("items"))
		return jsval.AsMap(x[len(x)-1])
	}
	noSum := func(when string) {
		t.Helper()
		wantVals(t, when+", chi tiết", e.get("an", id), "subtotal", nil, "total", nil)
		wantVals(t, when+", thẻ", e.card("an", id), "subtotal", nil, "total", nil)
	}
	wantVals(t, "không chạm", last(), "unitPrice", 1000.0)
	wantVals(t, "không chạm", e.get("an", id), "subtotal", 9500.0)

	scope.by["an"] = map[string]contracts.SnapshotRule{"NCC-1": {NoCost: true}} // thương hiệu của chính dòng thêm
	wantVals(t, "ẩn giá dòng thêm", last(), "unitPrice", nil, "amount", nil, "productName", "ZĐèn")
	noSum("ẩn giá dòng thêm")
	for name, r := range map[string]contracts.SnapshotRule{"hạng mục ẩn giá": {NoCost: true}, "hạng mục ẩn dòng": {Hidden: true}} {
		scope.by["an"] = map[string]contracts.SnapshotRule{"SP-11": r}
		wantVals(t, name, last(), "added", true, "unitPrice", nil, "amount", nil)
		noSum(name)
	}
	scope.by["an"] = map[string]contracts.SnapshotRule{"SP-11": {Blank: []string{"soLuong", "moTa"}}}
	wantVals(t, "ẩn số lượng", item(e.get("an", id), 0), "quantity", 0.0, "sentQuantity", nil, "amount", nil)
	wantVals(t, "ẩn số lượng, dòng thêm", last(), "quantity", 0.0, "amount", nil, "description", "")
	noSum("ẩn số lượng")

	e.acc.deny = map[string][]string{"an": {"boc#maSP"}}
	scope.by = nil
	wantVals(t, "bỏ cột mã", last(), "productCode", "", "productName", "ZĐèn")
	scope.err = errors.New("mất kết nối")
	ctx, a := as("an")
	if _, err := e.s.Get(ctx, a, id); err == nil {
		t.Error("lỗi đọc quyền phải ra lỗi")
	}
}
