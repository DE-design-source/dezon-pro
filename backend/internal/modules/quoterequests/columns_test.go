package quoterequests

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const defaultCols = `["image","productCode","brand","description","dimensions","unit"]`

// goods: nội dung từng cột của dòng 11 trong fakeLines.
var goods = map[string]string{"image": "/files/a.jpg", "productCode": "SP-11", "brand": "TOTO", "productType": "Loại 1 khối", "description": "Mô tả",
	"dimensions": "60x40", "floor": "Tầng 2", "room": "Phòng tắm", "drawingCode": "BV-07", "unit": "Cái"}

// sendCols: a1 gửi dòng 11 cho X với columns (JSON; rỗng = không gửi khoá) -> mã yêu cầu.
func (e *env) sendCols(columns string) (string, error) {
	e.t.Helper()
	body := `{"projectCode":"DA-1","lineIds":["11"],"supplierIds":["co-x"]`
	if columns != "" {
		body += `,"columns":` + columns
	}
	r, err := e.create("a1", body+"}")
	if err != nil {
		return "", err
	}
	return jsval.Str(jsval.Get(jsval.AsArray(r.Val("requests"))[0], "id")), nil
}

// onlyCols: d có đúng các cột columns; dòng đầu đủ khoá, cột ngoài shown rỗng, tên và số lượng luôn có.
func (e *env) onlyCols(when string, d *omap.Map, columns, shown string) {
	e.t.Helper()
	if got := js(e.t, d.Val("columns")); got != columns {
		e.t.Errorf("%s: columns = %s, muốn %s", when, got, columns)
	}
	it := item(d, 0)
	for k, v := range goods {
		want := ""
		if strings.Contains(shown, `"`+k+`"`) {
			want = v
		}
		if got, ok := it.Get(k); !ok || got != want {
			e.t.Errorf("%s: %s = %v, muốn %q", when, k, got, want)
		}
	}
	if it.Val("productName") != "Bồn cầu" || it.Val("quantity") != 2.0 {
		e.t.Errorf("%s: thiếu tên hoặc số lượng: %s", when, js(e.t, it))
	}
}

// Mọi đường trả chi tiết cho nhà cung cấp chỉ có nội dung các cột đã chọn; bên gửi luôn thấy đủ.
func TestCotGuiNhaCungCap(t *testing.T) {
	const all = `["image","productCode","brand","productType","description","dimensions","floor","room","drawingCode","unit"]`
	for name, c := range map[string]struct{ send, want string }{
		"không gửi khoá":        {"", defaultCols},
		"null":                  {"null", defaultCols},
		"không cột nào":         {"[]", "[]"},
		"đủ cột":                {all, all},
		"sai thứ tự, lặp":       {`["unit","floor","image","unit","floor"]`, `["image","floor","unit"]`},
		"cột không bật sẵn":     {`["room","drawingCode","productType"]`, `["productType","room","drawingCode"]`},
		"bỏ mã SP, thương hiệu": {`["description"]`, `["description"]`},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			id, err := e.sendCols(c.send)
			if err != nil {
				t.Fatal(err)
			}
			d := e.supplierGet("x1", id)
			e.onlyCols("GET", d, c.want, c.want)
			line := `"items":[{"id":` + jsval.Str(item(d, 0).Val("id")) + `,"unitPrice":1000}]`
			e.onlyCols("PUT nháp", e.ok(e.save("x1", id, `{"version":1,"submit":false,`+line+`}`)), c.want, c.want)
			q := e.ok(e.save("x1", id, `{"version":2,"submit":true,`+line+`}`))
			if e.onlyCols("PUT gửi", q, c.want, c.want); q.Val("subtotal") != 2000.0 {
				t.Errorf("tạm tính: %v", q.Val("subtotal"))
			}
			e.onlyCols("decline", e.ok(e.decline("x1", id, `{"version":3,"reason":"Hết hàng"}`)), c.want, c.want)
			e.onlyCols("bên gửi", e.get("a1", id), c.want, all)
		})
	}
}

func TestCotGuiKhongHopLe(t *testing.T) {
	e := newEnv(t)
	for _, columns := range []string{`["image","donGiaVon"]`, `["productName"]`, `["Image"]`, `[""]`, `[1]`, `[null]`, `[["image"]]`, `[{"a":1}]`, `"image"`, `{}`, `true`, `0`} {
		_, err := e.sendCols(columns)
		if e.code(err, 400); err == nil || err.Error() != "Cột gửi cho nhà cung cấp không hợp lệ" {
			t.Errorf("%s: %v", columns, err)
		}
	}
	if len(e.r.reqs)+len(e.n.sent) != 0 {
		t.Error("cột sai mà vẫn ghi")
	}
}

// Không gửi cột Mã SP: luật ẩn dòng, ẩn giá theo sản phẩm của bên gửi vẫn áp đúng vì bản chụp giữ đủ mã.
func TestBoMaSanPhamVanGiuLuatBenGui(t *testing.T) {
	e := newEnv(t)
	id, err := e.sendCols(`[]`)
	if err != nil {
		t.Fatal(err)
	}
	line := jsval.Str(item(e.get("a1", id), 0).Val("id"))
	e.ok(e.save("x1", id, `{"version":1,"submit":true,"items":[{"id":`+line+`,"unitPrice":1000}]}`))
	e.acc.hide = nil
	scope := &fakeScope{by: map[string]map[string]contracts.SnapshotRule{"an": {"SP-11": {NoCost: true}}}}
	e.s.scope = scope
	if d := e.get("an", id); item(d, 0).Val("unitPrice") != nil || d.Val("total") != nil || item(d, 0).Val("productCode") != "SP-11" {
		t.Errorf("ẩn giá: %s", js(t, d))
	}
	scope.by["an"]["SP-11"] = contracts.SnapshotRule{Hidden: true}
	if d := e.get("an", id); len(jsval.AsArray(d.Val("items"))) != 0 || d.Val("total") != nil {
		t.Errorf("ẩn dòng: %s", js(t, d))
	}
}
