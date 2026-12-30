package integration

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Nhà cung cấp thêm / sửa / xoá dòng, đổi số lượng, không báo giá qua database thật: bên gửi không thấy nháp, dòng bóc tách gốc không đổi,
// nhà cung cấp khác và dòng của yêu cầu khác bị từ chối, luật thương hiệu áp cả lên dòng thêm.
func TestYeuCauBaoGiaDongNhaCungCap_DB(t *testing.T) {
	e, x, y, sfx := newQrEnv(t)
	code, lines := qrProject(e, e.a, "ZZQR-"+sfx)
	level := func(brands string) {
		e.exec(`insert into access_supplier_scopes (company_id, user_id, default_brand_level, brand_levels, updated_by, updated_at)
			values ($1, $2, 'price', $3::jsonb, 'zz_qr', now()) on conflict (company_id, user_id) do update set brand_levels = excluded.brand_levels`, e.a, e.id["a_gui"], brands)
	}
	level(`{}`)
	t.Cleanup(func() {
		_, _ = e.pool.Exec(context.Background(), `delete from access_supplier_scopes where company_id = $1`, e.a)
	})
	ids := qrIDs(e.must("POST", "/quote-requests", "a_gui", qrBody(code, lines, x, y)))
	send, recv := "/quote-requests/"+ids[0], "/supplier-quotes/"+ids[0]
	at := func(m *omap.Map, i int) *omap.Map { return jsval.AsMap(jsval.AsArray(m.Val("items"))[i]) }
	id := func(m *omap.Map, i int) string { return jsval.Str(at(m, i).Val("id")) }
	takeoff := func() string {
		return e.one(`select string_agg(l::text, '|' order by id) from quotation_lines l where project_code = $1`, code)
	}
	origin := takeoff()
	const state = `select string_agg(i::text, '|' order by id) || (select string_agg(version::text, ',' order by id) from quote_requests) from quote_request_items i`

	d := e.must("GET", recv, "x_bao", "")
	l0, l1 := id(d, 0), id(d, 1)
	const lamp = `{"productCode":"ZZ-NCC","productName":"ZĐÈN","brand":"ZHÃNG","floor":"ZTẦNG","unit":"Bộ","image":"/files/sp/a.jpg","quantity":2.5,"unitPrice":1000}`
	first := `{"version":1,"submit":false,"items":[{"id":` + l0 + `,"quantity":7.125,"unitPrice":1000},{"id":` + l1 + `,"excluded":true,"unitPrice":123457}],"addedItems":[` +
		lamp + `,{"productName":"ZHAI","quantity":1,"unitPrice":null}]}`
	e.refuse("PUT", recv, first, state, map[string]int{"y_bao": 404, "x_xem": 403, "a_gui": 403, "": 401})
	d = e.must("PUT", recv, "x_bao", first)
	if d.Val("subtotal") != 9625.0 || d.Val("itemCount") != 3.0 || at(d, 0).Val("quantity") != 7.125 || at(d, 0).Val("sentQuantity") != 1.5 || at(d, 1).Val("excluded") != true ||
		at(d, 2).Val("added") != true || at(d, 2).Val("floor") != "ZTẦNG" || at(d, 2).Val("sentQuantity") != nil || at(d, 3).Val("productName") != "ZHAI" {
		t.Errorf("nháp: %v", d)
	}
	lampID, second := id(d, 2), id(d, 3)
	if got := e.one(`select string_agg(concat_ws('/', sort_no, line_id is null, is_added, quantity, supplier_quantity, is_excluded), ' ' order by sort_no) from quote_request_items where quote_request_id = $1`, ids[0]); got != "1/f/f/1.5/7.125/f 2/f/f/1.5/t 3/t/t/2.5/f 4/t/t/1/f" {
		t.Errorf("lưu: %s", got)
	}
	for _, p := range []string{send, "/quote-requests"} {
		_, _, raw := e.call("GET", p, "a_gui", "")
		for _, bad := range []string{"ZĐÈN", "ZHAI", "7.125", "123457", "9625", `"excluded":true`, `"added":true`, `"itemCount":3`} {
			if strings.Contains(raw, bad) {
				t.Errorf("%s: bên gửi thấy nháp %q: %s", p, bad, raw)
			}
		}
	}

	// dòng của yêu cầu khác, dòng của bên gửi
	yLine := e.one(`select min(id)::text from quote_request_items where quote_request_id = $1`, ids[1])
	for _, bad := range []string{`"removedItems":[` + l0 + `]`, `"removedItems":[` + yLine + `]`, `"items":[{"id":` + yLine + `,"quantity":3}]`, `"items":[{"id":` + l0 + `,"productName":"ZZ"}]`} {
		e.refuse("PUT", recv, `{"version":2,"submit":false,`+bad+`}`, state, map[string]int{"x_bao": 400})
	}
	e.refuse("PUT", "/supplier-quotes/"+ids[1], `{"version":1,"submit":false,"removedItems":[`+lampID+`]}`, state, map[string]int{"y_bao": 400})
	e.refuse("PUT", recv, first, state, map[string]int{"x_bao": 409})

	d = e.must("PUT", recv, "x_bao", fmt.Sprintf(`{"version":2,"submit":true,"items":[{"id":%s,"quantity":null},{"id":%s,"quantity":3}],"removedItems":[%s],"addedItems":[{"productName":"ZBA","quantity":0.001}]}`, l0, lampID, second))
	if d.Val("subtotal") != 4500.0 || len(jsval.AsArray(d.Val("items"))) != 4 || at(d, 3).Val("productName") != "ZBA" || at(d, 0).Val("quantity") != 1.5 {
		t.Errorf("gửi: %v", d)
	}
	d = e.must("GET", send, "a_gui", "")
	if d.Val("subtotal") != 4500.0 || d.Val("itemCount") != 3.0 || at(d, 1).Val("excluded") != true || at(d, 1).Val("unitPrice") != nil || at(d, 2).Val("productName") != "ZĐÈN" ||
		at(d, 2).Val("unitPrice") != 1000.0 || at(d, 2).Val("lineId") != nil || at(d, 2).Val("added") != true {
		t.Errorf("bên gửi sau khi nhận: %v", d)
	}
	if got := takeoff(); got != origin {
		t.Errorf("dòng bóc tách gốc bị đổi:\n%s\n%s", origin, got)
	}

	// thương hiệu "Thấy, không giá": dòng thêm mang thương hiệu đó không có giá, yêu cầu không có tổng
	level(`{"ZHÃNG":"view"}`)
	d = e.must("GET", send, "a_gui", "")
	if d.Val("subtotal") != nil || at(d, 2).Val("unitPrice") != nil || at(d, 2).Val("productName") != "ZĐÈN" || at(d, 0).Val("unitPrice") != 1000.0 {
		t.Errorf("ẩn giá theo thương hiệu: %v", d)
	}
}
