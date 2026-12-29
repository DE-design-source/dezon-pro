package integration

import (
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/config"
	"qspro-backend/internal/server"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// newQrEnv: server thật trên database THỬ: công ty gửi A, B và nhà cung cấp X, Y. Tài khoản: a_gui, b_gui (đủ quyền tab guibaogia), a_xem (chỉ xem),
// a_khong (không có tab), a_angia (bỏ mục giaNcc), x_bao, y_bao (đủ quyền), x_xem (chỉ xem). Dùng lại call / must / refuse của mktEnv.
func newQrEnv(t *testing.T) (e *mktEnv, x, y, sfx string) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("chưa đặt TEST_DATABASE_URL")
	}
	if !regexp.MustCompile(`/qspro_gotest(\?|$)`).MatchString(url) {
		t.Fatal("TEST_DATABASE_URL phải trỏ tới database thử qspro_gotest")
	}
	dir := t.TempDir()
	srv := server.New(&server.Deps{Cfg: &config.Config{DatabaseURL: url, StaticDir: dir, VendorDir: dir, AppVer: "it"}})
	d := srv.Deps()
	t.Cleanup(d.DB.Close)
	pool, err := d.DB.Pool()
	if err != nil {
		t.Fatal(err)
	}
	e = &mktEnv{t: t, pool: pool, srv: srv, id: map[string]string{}, name: map[string]string{}}
	sfx = strconv.FormatInt(time.Now().UnixNano(), 36)
	company := func(key string, kind any) string {
		id := e.one(`insert into companies (name, code, company_type) values ($1, $2, $3) returning id::text`, "ZZ_qr "+key, "zz_qr_"+key+"_"+sfx, kind)
		t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `delete from companies where id = $1`, id) })
		return id
	}
	e.a, e.b, x, y = company("a", nil), company("b", nil), company("x", "ncc"), company("y", "ncc")
	tokens := tokSessions{}
	const all, view = `{"qs":{"boc":["view"],"guibaogia":["view","create","edit","delete"]}}`, `{"qs":{"boc":["view"],"guibaogia":["view"]}}`
	for _, u := range []struct{ key, company, grants string }{
		{"a_gui", e.a, all}, {"a_xem", e.a, view}, {"a_khong", e.a, `{"qs":{"boc":["view"]}}`}, {"b_gui", e.b, all}, {"x_bao", x, all}, {"x_xem", x, view}, {"y_bao", y, all},
	} {
		name := "zz_qr_" + u.key + "_" + sfx
		id := e.one(`insert into users (username, full_name, password_hash, role, company_id, permissions) values ($1, $2, 'x', 'staff', $3, '') returning id::text`,
			name, "ZZ "+u.key, u.company)
		t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `delete from users where id = $1`, id) })
		e.exec(`insert into access_grants (company_id, user_id, grants) values ($1, $2, $3::jsonb)`, u.company, id, u.grants)
		e.id[u.key], e.name[id] = id, u.key
		tokens[u.key] = &actor.Actor{UID: id, U: name, R: "staff", CT: u.company}
	}
	tokens["super"] = &actor.Actor{UID: e.id["a_gui"], U: "zz_super", R: "super", CT: e.a}
	d.Sessions.Set(tokens)
	return e, x, y, sfx
}

// qrProject: dự án của công ty co với 2 dòng bóc tách có giá vốn, giá bán, ghi chú mồi -> mã dự án, mã 2 dòng.
func qrProject(e *mktEnv, co, code string) (string, []string) {
	e.t.Helper()
	e.exec(`insert into projects (project_code, project_name, customer_name, phone, address, company_id) values ($1, 'ZZ Nhà phố', 'BAIT khách', 'BAIT sdt', 'BAIT địa chỉ', $2)`, code, co)
	e.t.Cleanup(func() {
		_, _ = e.pool.Exec(context.Background(), `delete from quotation_lines where project_code = $1`, code)
	})
	ids := make([]string, 2)
	for i, n := range []string{"ZZ Bồn cầu", "ZZ Lavabo"} {
		ids[i] = e.one(`insert into quotation_lines (project_code, product_code, product_name, brand, unit, quantity, dealer_price, selling_price, unit_price, amount, note,
			supplier_name, group_code, sort_order) values ($1, $2, $3, 'TOTO', 'Cái', 1.5, 777777, 777777, 777777, 1166666, 'BAIT ghi chú', 'BAIT ncc', '3.2.6.1', $4) returning id::text`,
			code, fmt.Sprintf("ZZ-SP%d", i), n, i+1)
	}
	return code, ids
}

func qrBody(code string, lines []string, sups ...string) string {
	return fmt.Sprintf(`{"projectCode":%q,"lineIds":["%s"],"supplierIds":["%s"],"message":"ZZ gửi","deadline":"2099-12-31"}`, code, strings.Join(lines, `","`), strings.Join(sups, `","`))
}

func qrIDs(m *omap.Map) []string {
	out := []string{}
	for _, r := range jsval.AsArray(m.Val("requests")) {
		out = append(out, jsval.Str(jsval.Get(r, "id")))
	}
	return out
}

// Công ty A không thấy, không sửa được yêu cầu của B; nhà cung cấp X không thấy, không trả lời được yêu cầu gửi cho Y, dù cùng một lần gửi.
func TestYeuCauBaoGiaCachLy_DB(t *testing.T) {
	e, x, y, sfx := newQrEnv(t)
	code, lines := qrProject(e, e.a, "ZZQR-A-"+sfx)
	codeB, linesB := qrProject(e, e.b, "ZZQR-B-"+sfx)
	const state = `select coalesce(string_agg(r.id || r.status || r.version || coalesce(r.viewed_at::text, '') || coalesce(r.subtotal_vnd::text, ''), ',' order by r.id), '') ||
		(select count(*) || ':' || coalesce(sum(unit_price_vnd), 0) from quote_request_items) from quote_requests r`

	e.refuse("POST", "/quote-requests", qrBody(code, lines, x), state, map[string]int{"a_xem": 403, "a_khong": 403, "b_gui": 404, "x_bao": 403, "": 401})
	e.refuse("POST", "/quote-requests", qrBody(code, linesB, x), state, map[string]int{"a_gui": 400}) // dòng của công ty khác
	e.refuse("POST", "/quote-requests", qrBody(code, lines, e.b), state, map[string]int{"a_gui": 400})
	ids := qrIDs(e.must("POST", "/quote-requests", "a_gui", qrBody(code, lines, x, y)))
	if len(ids) != 2 {
		t.Fatalf("yêu cầu: %v", ids)
	}
	rx, ry := ids[0], ids[1]
	rb := qrIDs(e.must("POST", "/quote-requests", "b_gui", qrBody(codeB, linesB, x)))[0]

	for tok, want := range map[string]string{"a_gui": ry + "," + rx, "a_xem": ry + "," + rx, "b_gui": rb} {
		if got := strings.Join(qrIDs(e.must("GET", "/quote-requests", tok, "")), ","); got != want {
			t.Errorf("%s thấy %s, muốn %s", tok, got, want)
		}
	}
	for tok, want := range map[string]string{"x_bao": rb + "," + rx, "x_xem": rb + "," + rx, "y_bao": ry} {
		if got := strings.Join(qrIDs(e.must("GET", "/supplier-quotes", tok, "")), ","); got != want {
			t.Errorf("%s nhận %s, muốn %s", tok, got, want)
		}
	}
	e.refuse("GET", "/quote-requests", "", state, map[string]int{"a_khong": 403, "x_bao": 403, "y_bao": 403, "": 401})
	e.refuse("GET", "/quote-requests/suppliers", "", state, map[string]int{"a_khong": 403, "x_bao": 403, "": 401})
	e.refuse("GET", "/supplier-quotes", "", state, map[string]int{"a_gui": 403, "b_gui": 403, "": 401})

	// bên gửi: B với yêu cầu của A
	e.refuse("GET", "/quote-requests/"+rx, "", state, map[string]int{"b_gui": 404, "x_bao": 403, "a_khong": 403})
	e.refuse("PATCH", "/quote-requests/"+rx, `{"version":1,"status":"rejected"}`, state, map[string]int{"b_gui": 404, "a_xem": 403, "x_bao": 403, "": 401})
	e.refuse("DELETE", "/quote-requests/"+rx+"?version=1", "", state, map[string]int{"b_gui": 404, "a_xem": 403, "x_bao": 403, "": 401})

	// bên nhận: Y với yêu cầu của X
	line := e.one(`select min(id)::text from quote_request_items where quote_request_id = $1`, rx)
	answer := `{"version":1,"submit":true,"items":[{"id":` + line + `,"unitPrice":1000}],"vatPct":8}`
	e.refuse("GET", "/supplier-quotes/"+rx, "", state, map[string]int{"y_bao": 404, "a_gui": 403, "": 401})
	e.refuse("POST", "/supplier-quotes/"+rx+"/view", "", state, map[string]int{"y_bao": 404, "a_gui": 403, "": 401})
	e.refuse("PUT", "/supplier-quotes/"+rx, answer, state, map[string]int{"y_bao": 404, "x_xem": 403, "a_gui": 403, "": 401})
	e.refuse("PUT", "/supplier-quotes/"+ry, answer, state, map[string]int{"y_bao": 400}) // dòng của yêu cầu gửi X
	e.refuse("POST", "/supplier-quotes/"+rx+"/decline", `{"version":1,"reason":"ZZ"}`, state, map[string]int{"y_bao": 404, "x_xem": 403, "a_gui": 403, "": 401})

	// danh bạ nhà cung cấp: chỉ công ty loại ncc, có số tài khoản
	n := map[string]any{}
	for _, s := range jsval.AsArray(e.must("GET", "/quote-requests/suppliers", "a_gui", "").Val("suppliers")) {
		n[jsval.Str(jsval.Get(s, "id"))] = jsval.Get(s, "accounts")
	}
	if n[x] != 2.0 || n[y] != 1.0 || n[e.a] != nil || n[e.b] != nil {
		t.Errorf("nhà cung cấp: %v", n)
	}
}

// Super không "xem như": thấy và sửa được yêu cầu của mọi công ty; nhà cung cấp hết hạn, chờ duyệt, bị khoá hay không có tài khoản thì không có
// trong danh bạ và không gửi được; bỏ giá NCC ở Bóc tách thì cũng không thấy giá nhà cung cấp báo.
func TestYeuCauBaoGiaPhamVi_DB(t *testing.T) {
	e, x, _, sfx := newQrEnv(t)
	code, lines := qrProject(e, e.a, "ZZQR-A-"+sfx)
	codeB, linesB := qrProject(e, e.b, "ZZQR-B-"+sfx)
	ra := qrIDs(e.must("POST", "/quote-requests", "a_gui", qrBody(code, lines, x)))[0]
	rb := qrIDs(e.must("POST", "/quote-requests", "b_gui", qrBody(codeB, linesB, x)))[0]
	seen := "," + strings.Join(qrIDs(e.must("GET", "/quote-requests", "super", "")), ",") + ","
	if !strings.Contains(seen, ","+ra+",") || !strings.Contains(seen, ","+rb+",") {
		t.Errorf("super thấy %s, thiếu %s hoặc %s", seen, ra, rb)
	}
	if r := e.must("GET", "/quote-requests/"+rb, "super", ""); len(jsval.AsArray(r.Val("items"))) != 2 {
		t.Errorf("super mở yêu cầu của B: %v", r)
	}
	if r := e.must("PATCH", "/quote-requests/"+rb, "super", `{"version":1,"status":"rejected","reason":"ZZ"}`); r.Val("status") != "rejected" {
		t.Errorf("super đóng yêu cầu của B: %v", r)
	}
	if got := e.one(`select company_id::text || status from quote_requests where id = $1`, rb); got != e.b+"rejected" {
		t.Errorf("yêu cầu của B sau khi super sửa: %s", got)
	}
	const count = `select count(*)::text from quote_requests`
	e.refuse("POST", "/quote-requests", qrBody(codeB, linesB, x), count, map[string]int{"super": 404})
	e.must("DELETE", "/quote-requests/"+rb+"?version=2", "super", "")

	// dòng chưa có số lượng
	e.exec(`update quotation_lines set quantity = 0, amount = 0 where id = $1`, lines[1])
	e.refuse("POST", "/quote-requests", qrBody(code, lines, x), count, map[string]int{"a_gui": 400})

	// giá NCC bị bỏ ở Bóc tách
	line := e.one(`select min(id)::text from quote_request_items where quote_request_id = $1`, ra)
	e.must("PUT", "/supplier-quotes/"+ra, "x_bao", `{"version":1,"submit":true,"items":[{"id":`+line+`,"unitPrice":123457}]}`)
	grant := func(g string) {
		e.exec(`update access_grants set grants = $2::jsonb where user_id = $1`, e.id["a_xem"], g)
	}
	if r := e.must("GET", "/quote-requests/"+ra, "a_xem", ""); r.Val("total") == nil {
		t.Errorf("chưa bỏ gì mà không thấy giá: %v", r)
	}
	grant(`{"qs":{"boc":["view"],"guibaogia":["view"],"!":{"boc":{"giaNCC":["view"]}}}}`)
	for _, p := range []string{"/quote-requests", "/quote-requests/" + ra} {
		if c, _, raw := e.call("GET", p, "a_xem", ""); c != 200 || strings.Contains(raw, "123457") || strings.Contains(raw, "185186") {
			t.Errorf("%s: bỏ giá NCC ở Bóc tách mà vẫn thấy giá: %d %s", p, c, raw)
		}
	}

	// nhà cung cấp không nhận được
	setup := map[string]string{
		"hết hạn":       `update companies set expiry_date = current_date - 2 where id = $1`,
		"chờ duyệt":     `update companies set expiry_date = null, registration_status = 'pending' where id = $1`,
		"bị khoá":       `update companies set expiry_date = null, registration_status = null, is_active = false where id = $1`,
		"hết tài khoản": `update companies set expiry_date = null, registration_status = null, is_active = true where id = $1`,
	}
	for _, k := range []string{"hết hạn", "chờ duyệt", "bị khoá", "hết tài khoản"} {
		if e.exec(setup[k], x); k == "hết tài khoản" {
			e.exec(`update users set is_active = false where company_id = $1`, x)
		}
		if _, _, raw := e.call("GET", "/quote-requests/suppliers", "a_gui", ""); strings.Contains(raw, x) || !strings.Contains(raw, "suppliers") {
			t.Errorf("%s: %s", k, raw)
		}
		e.refuse("POST", "/quote-requests", qrBody(code, lines[:1], x), count, map[string]int{"a_gui": 400})
	}
}

// Luật của Bóc tách áp cả lên yêu cầu báo giá: hạng mục ẩn dòng, hạng mục bỏ giá NCC, thương hiệu "Thấy, không giá"; dự án đã xoá thì người
// gửi (tài khoản chỉ thấy một số dự án) vẫn mở được; người gửi đã chuyển công ty không nhận thông báo của công ty cũ.
func TestYeuCauBaoGiaLuatBocTach_DB(t *testing.T) {
	e, x, y, sfx := newQrEnv(t)
	code, lines := qrProject(e, e.a, "ZZQR-A-"+sfx)
	// thêm thẳng vào bảng nên phải trước lần đọc danh mục đầu tiên (danh mục có bộ đệm)
	e.exec(`insert into products (product_code, product_name, brand, company_id) values ('ZZ-SP0', 'ZZ Bồn cầu', 'TOTO', $1)`, e.a)
	t.Cleanup(func() { _, _ = e.pool.Exec(context.Background(), `delete from products where company_id = $1`, e.a) })
	level := func(who, def, brands string) {
		e.exec(`insert into access_supplier_scopes (company_id, user_id, default_brand_level, brand_levels, updated_by, updated_at)
			values ($1, $2, $3, $4::jsonb, 'zz_qr', now()) on conflict (company_id, user_id) do update set default_brand_level = excluded.default_brand_level, brand_levels = excluded.brand_levels`,
			e.a, e.id[who], def, brands)
	}
	level("a_xem", "price", `{}`)
	ids := qrIDs(e.must("POST", "/quote-requests", "a_gui", qrBody(code, lines, x, y)))
	id := ids[0]
	price := `{"version":1,"submit":true,"items":[` + e.one(`select string_agg('{"id":' || id || ',"unitPrice":123457}', ',') from quote_request_items where quote_request_id = $1`, id) + `]}`
	e.must("PUT", "/supplier-quotes/"+id, "x_bao", price)
	// see: số dòng, số dòng có giá, có tổng ở chi tiết, có tổng ở danh sách
	see := func(who, want string) {
		t.Helper()
		d := e.must("GET", "/quote-requests/"+id, who, "")
		items, priced := jsval.AsArray(d.Val("items")), 0
		for _, it := range items {
			if jsval.Get(it, "unitPrice") != nil {
				priced++
			}
		}
		inList := false
		for _, c := range jsval.AsArray(e.must("GET", "/quote-requests", who, "").Val("requests")) {
			if jsval.Str(jsval.Get(c, "id")) == id {
				inList = jsval.Get(c, "total") != nil
			}
		}
		if got := fmt.Sprintf("%d dòng %d giá %t %t", len(items), priced, d.Val("total") != nil, inList); got != want {
			t.Errorf("%s: %s, muốn %s", who, got, want)
		}
	}
	grant := func(who, cats string) {
		e.exec(`update access_grants set grants = $2::jsonb where user_id = $1`, e.id[who], `{"qs":{"boc":["view"],"guibaogia":["view"]`+cats+`}}`)
	}
	see("a_xem", "2 dòng 2 giá true true")
	grant("a_xem", `,"^":{"boc":{"3.2":{"giaNCC":["view"]}}}`)
	see("a_xem", "2 dòng 0 giá false false")
	grant("a_xem", `,"^":{"boc":{"3.2":{"*":["view"]}}}`)
	see("a_xem", "0 dòng 0 giá false false")
	grant("a_xem", `,"^":{"boc":{"4":{"*":["view"]}}}`)
	see("a_xem", "2 dòng 2 giá true true")

	// mức mặc định của nhân viên là "Thấy, không giá": dòng TOTO có trong danh mục bị ẩn giá, dòng tự nhập thì không
	see("a_gui", "2 dòng 1 giá false false")
	level("a_gui", "view", `{"TOTO":"price"}`)
	see("a_gui", "2 dòng 2 giá true true")

	// dự án đã xoá, tài khoản mức mặc định "Ẩn" chỉ thấy dự án của mình
	level("a_gui", "hidden", `{"TOTO":"price"}`)
	e.exec(`delete from quotation_lines where project_code = $1`, code)
	e.exec(`delete from projects where project_code = $1`, code)
	see("a_gui", "2 dòng 1 giá false false") // dòng tự nhập đã mất dòng gốc: không rõ nguồn giá nên ẩn
	if r := e.must("PATCH", "/quote-requests/"+id, "a_gui", `{"version":2,"status":"chosen"}`); r.Val("status") != "chosen" {
		t.Errorf("chọn khi dự án đã xoá: %v", r)
	}

	// người gửi chuyển sang công ty B
	e.exec(`delete from access_supplier_scopes where user_id = $1`, e.id["a_gui"])
	e.exec(`delete from access_grants where user_id = $1`, e.id["a_gui"])
	e.exec(`update users set company_id = $2 where id = $1`, e.id["a_gui"], e.b)
	e.must("POST", "/supplier-quotes/"+ids[1]+"/decline", "y_bao", `{"version":1,"reason":"ZZ hết hàng"}`)
	if n := e.one(`select count(*)::text from notifications where kind = 'rfq_declined' and ref_id = $1`, ids[1]); n != "0" {
		t.Errorf("báo cho người đã chuyển công ty: %s", n)
	}
}

// Vòng đời qua HTTP: gửi, xem, nháp (bên gửi không thấy giá), báo giá, chọn, thông báo đúng công ty người nhận; bên nhận không thấy số nội bộ.
func TestYeuCauBaoGiaVongDoi_DB(t *testing.T) {
	e, x, y, sfx := newQrEnv(t)
	code, lines := qrProject(e, e.a, "ZZQR-"+sfx)
	ids := qrIDs(e.must("POST", "/quote-requests", "a_gui", qrBody(code, lines, x, y)))
	send, recv := "/quote-requests/"+ids[0], "/supplier-quotes/"+ids[0]

	_, d, raw := e.call("GET", recv, "x_bao", "")
	for _, bad := range []string{"777777", "BAIT", code, x, y, e.a, "categoryCode", "batchId"} {
		if strings.Contains(raw, bad) {
			t.Errorf("nhà cung cấp thấy %q: %s", bad, raw)
		}
	}
	if d.Val("senderCompany") != "ZZ_qr a" || d.Val("itemCount") != 2.0 || d.Val("deadline") != "2099-12-31" {
		t.Errorf("yêu cầu nhận được: %s", raw)
	}
	at := e.must("POST", recv+"/view", "x_bao", "").Val("viewedAt")
	if at == nil || e.must("POST", recv+"/view", "x_xem", "").Val("viewedAt") != at {
		t.Error("giờ xem lần đầu bị đổi")
	}
	line := jsval.Str(jsval.Get(jsval.AsArray(d.Val("items"))[0], "id"))
	body := func(v int, submit bool, price int) string {
		return fmt.Sprintf(`{"version":%d,"submit":%t,"items":[{"id":%s,"unitPrice":%d,"note":"ZNOTE"}],"vatPct":8,"deliveryNote":"ZGIAO","validUntil":"2099-01-31","note":"ZCHUNG"}`, v, submit, line, price)
	}
	if r := e.must("PUT", recv, "x_bao", body(1, false, 123457)); r.Val("subtotal") != 185186.0 || r.Val("total") != 200001.0 || r.Val("status") != "sent" {
		t.Errorf("nháp: %v %v %v", r.Val("subtotal"), r.Val("total"), r.Val("status"))
	}
	for _, p := range []string{"/quote-requests", send} {
		_, _, raw := e.call("GET", p, "a_gui", "")
		for _, bad := range []string{"123457", "185186", "200001", "ZNOTE", "ZGIAO", "ZCHUNG", "2099-01-31"} {
			if strings.Contains(raw, bad) {
				t.Errorf("%s: bên gửi thấy giá nháp %q: %s", p, bad, raw)
			}
		}
	}
	if code, _, raw := e.call("PUT", recv, "x_bao", body(1, true, 5)); code != 409 {
		t.Errorf("bản cũ: %d %s", code, raw)
	}
	e.must("PUT", recv, "x_bao", body(2, true, 123457))
	if r := e.must("GET", send, "a_gui", ""); r.Val("status") != "quoted" || r.Val("total") != 200001.0 || r.Val("supplierNote") != "ZCHUNG" || r.Val("quotedByName") != "ZZ x_bao" {
		t.Errorf("đã báo giá: %v", r)
	}
	e.exec(`update access_grants set grants = $2::jsonb where user_id = $1`, e.id["a_xem"], `{"qs":{"boc":["view"],"guibaogia":["view"],"!":{"guibaogia":{"giaNcc":["view"]}}}}`)
	if r := e.must("GET", send, "a_xem", ""); r.Val("total") != nil || jsval.Get(jsval.AsArray(r.Val("items"))[0], "unitPrice") != nil || r.Val("status") != "quoted" {
		t.Errorf("tài khoản bị bỏ mục giá: %v", r)
	}
	if r := e.must("PATCH", send, "a_gui", `{"version":3,"status":"chosen"}`); r.Val("status") != "chosen" || r.Val("version") != 4.0 {
		t.Errorf("chọn: %v", r)
	}
	if code, _, raw := e.call("DELETE", send+"?version=4", "a_gui", ""); code != 409 {
		t.Errorf("xoá yêu cầu đã chọn: %d %s", code, raw)
	}
	e.must("POST", "/supplier-quotes/"+ids[1]+"/decline", "y_bao", `{"version":1,"reason":"ZZ hết hàng"}`)
	if r := e.must("GET", "/quote-requests/"+ids[1], "a_gui", ""); r.Val("closedBy") != "supplier" || r.Val("closeReason") != "ZZ hết hàng" {
		t.Errorf("nhà cung cấp từ chối: %v", r)
	}
	const bells = `select string_agg(kind || ':' || ref_id, ',' order by id) from notifications where user_id = $1 and company_id = $2`
	for who, w := range map[string][2]string{"x_bao": {x, "rfq_new:" + ids[0] + ",rfq_chosen:" + ids[0]}, "y_bao": {y, "rfq_new:" + ids[1]},
		"a_gui": {e.a, "rfq_quoted:" + ids[0] + ",rfq_declined:" + ids[1]}} {
		if got := e.one(bells, e.id[who], w[0]); got != w[1] {
			t.Errorf("thông báo của %s: %s, muốn %s", who, got, w[1])
		}
	}
	e.must("DELETE", "/quote-requests/"+ids[1]+"?version=2", "a_gui", "")
	if n := e.one(`select count(*)::text from quote_request_items where quote_request_id = $1`, ids[1]); n != "0" {
		t.Errorf("còn %s dòng của yêu cầu đã xoá", n)
	}

	// super xem như công ty B không thấy yêu cầu của A
	r := httptest.NewRequest("GET", "/api/v1/quote-requests", nil)
	r.Header.Set("Authorization", "Bearer super")
	r.Header.Set("X-View-Company", e.b)
	w := httptest.NewRecorder()
	if e.srv.Engine().ServeHTTP(w, r); w.Code != 200 || !strings.Contains(w.Body.String(), `"requests":[]`) {
		t.Errorf("super xem như B: %d %s", w.Code, w.Body.String())
	}

	// xoá công ty gửi: yêu cầu và dòng xoá theo
	e.exec(`delete from access_grants where company_id = $1`, e.a)
	e.exec(`delete from users where company_id = $1`, e.a)
	e.exec(`delete from companies where id = $1`, e.a)
	if n := e.one(`select count(*)::text from quote_requests where id = $1`, ids[0]); n != "0" {
		t.Error("xoá công ty gửi mà yêu cầu còn")
	}
}

// Cột gửi cho nhà cung cấp qua database thật: lưu đúng mảng jsonb, mặc định của cột khớp mặc định của máy chủ, bản chụp giữ đủ nội dung còn
// nhà cung cấp chỉ nhận các cột đã chọn.
func TestYeuCauBaoGiaCotGui_DB(t *testing.T) {
	e, x, _, sfx := newQrEnv(t)
	code, lines := qrProject(e, e.a, "ZZQR-"+sfx)
	e.exec(`update quotation_lines set category = 'ZLOAI', floor = 'ZTANG', room = 'ZPHONG', drawing_code = 'ZBANVE' where project_code = $1`, code)
	send := func(columns string) string {
		t.Helper()
		return qrIDs(e.must("POST", "/quote-requests", "a_gui", strings.TrimSuffix(qrBody(code, lines, x), "}")+columns+"}"))[0]
	}
	const stored = `select jsonb_typeof(sent_columns) || sent_columns::text from quote_requests where id = $1`

	id := send("")
	if got := e.one(`with old as (insert into quote_requests (company_id, batch_id, project_code, project_name, supplier_company_id, supplier_name, created_by_name)
		select company_id, batch_id, project_code, project_name, supplier_company_id, supplier_name, created_by_name from quote_requests where id = $1 returning sent_columns)
		select (o.sent_columns = r.sent_columns)::text from old o, quote_requests r where r.id = $1`, id); got != "true" {
		t.Errorf("mặc định máy chủ khác mặc định của cột: %s", got)
	}
	id = send(`,"columns":[]`)
	if got := e.one(stored, id); got != "array[]" {
		t.Errorf("không cột nào: %s", got)
	}
	id = send(`,"columns":["room","brand","room"]`)
	if got := e.one(stored, id); got != `array["brand", "room"]` {
		t.Errorf("lưu: %s", got)
	}
	if got := e.one(`select product_code || product_type || floor || room || drawing_code from quote_request_items where quote_request_id = $1 and sort_no = 1`, id); got != "ZZ-SP0ZLOAIZTANGZPHONGZBANVE" {
		t.Errorf("bản chụp: %s", got)
	}
	recv := "/supplier-quotes/" + id
	for _, c := range [][3]string{{"GET", recv, ""}, {"PUT", recv, `{"version":1,"submit":false,"note":"ZZ"}`}, {"POST", recv + "/decline", `{"version":2,"reason":"ZZ"}`}} {
		status, _, raw := e.call(c[0], c[1], "x_bao", c[2])
		if status != 200 || !strings.Contains(raw, `"columns":["brand","room"]`) || !strings.Contains(raw, "ZPHONG") || !strings.Contains(raw, "TOTO") || !strings.Contains(raw, `"productCode":""`) {
			t.Errorf("%s %s: %d %s", c[0], c[1], status, raw)
		}
		for _, bad := range []string{"ZZ-SP", "ZLOAI", "ZTANG", "ZBANVE", "Cái"} {
			if strings.Contains(raw, bad) {
				t.Errorf("%s %s: nhà cung cấp thấy %q: %s", c[0], c[1], bad, raw)
			}
		}
	}
	_, _, raw := e.call("GET", "/quote-requests/"+id, "a_gui", "")
	for _, want := range []string{"ZLOAI", "ZTANG", "ZPHONG", "ZBANVE", "ZZ-SP0", "Cái", `"columns":["brand","room"]`} {
		if !strings.Contains(raw, want) {
			t.Errorf("bên gửi thiếu %q: %s", want, raw)
		}
	}
	e.refuse("POST", "/quote-requests", strings.TrimSuffix(qrBody(code, lines, x), "}")+`,"columns":["dealer_price"]}`, `select count(*)::text from quote_requests`, map[string]int{"a_gui": 400})
}

// Cột thông số lấy từ danh mục thật: theo extra.spId giữa hai biến thể cùng mã, không có spId thì chỉ lấy ô mọi biến thể giống nhau; lưu đúng
// đối tượng jsonb; route /columns không bị /:id nuốt.
func TestYeuCauBaoGiaCotThongSo_DB(t *testing.T) {
	e, x, _, sfx := newQrEnv(t)
	code, lines := qrProject(e, e.a, "ZZQR-"+sfx)
	// thêm thẳng vào bảng nên phải trước lần đọc danh mục đầu tiên (danh mục có bộ đệm)
	t.Cleanup(func() { _, _ = e.pool.Exec(context.Background(), `delete from products where company_id = $1`, e.a) })
	product := func(ma, install, flush string) string {
		id := e.one(`insert into products (product_code, product_name, brand, company_id, supplier_name, note, retail_price, dealer_discount_pct, created_by, sector, category,
			installation_type, material) values ($1, 'ZZ SP', 'TOTO', $2, 'BAIT ' || $3::text, 'BAIT ghi chú', 777777, 7, 'zz_khac', 'vs', 'Bồn cầu', $3, 'ZSỨ') returning id::text`, ma, e.a, install)
		e.exec(`insert into product_sanitary_specs (product_id, flush_system) values ($1, $2)`, id, flush)
		return id
	}
	product("ZZ-SP0", "ZTREO", "ZXOAY")
	dat := product("ZZ-SP0", "ZSÀN", "ZXOAY")
	product("ZZ-SP1", "ZÂM", "ZTHẲNG")
	const cols = `,"columns":["sp.he_thong_xa","image","sp.kieu_lap_dat","sp.chat_lieu"]}`
	send := func(who string) string {
		t.Helper()
		return qrIDs(e.must("POST", "/quote-requests", who, strings.TrimSuffix(qrBody(code, lines, x), "}")+cols))[0]
	}
	saved := func(id string) string {
		return e.one(`select string_agg(concat_ws('/', jsonb_typeof(specs), specs->>'sp.he_thong_xa', specs->>'sp.kieu_lap_dat', specs->>'sp.chat_lieu'), ' ' order by sort_no)
			from quote_request_items where quote_request_id = $1`, id)
	}
	id := send("a_gui")
	if got := saved(id); got != "object/ZXOAY//ZSỨ object/ZTHẲNG/ZÂM/ZSỨ" {
		t.Errorf("theo mã: %s", got)
	}
	e.exec(`update quotation_lines set extra = jsonb_build_object('spId', $2::text) where id = $1`, lines[0], dat)
	id = send("a_gui")
	if got := saved(id); got != "object/ZXOAY/ZSÀN/ZSỨ object/ZTHẲNG/ZÂM/ZSỨ" {
		t.Errorf("theo spId: %s", got)
	}
	for tok, p := range map[string]string{"a_gui": "/quote-requests/", "x_bao": "/supplier-quotes/"} {
		_, _, raw := e.call("GET", p+id, tok, "")
		for _, want := range []string{`"columns":["image","sp.he_thong_xa","sp.kieu_lap_dat","sp.chat_lieu"]`, `"specs":{"sp.he_thong_xa":"ZXOAY","sp.kieu_lap_dat":"ZSÀN","sp.chat_lieu":"ZSỨ"}`,
			`"specColumns":[{"key":"sp.he_thong_xa","label":"Hệ thống xả"},{"key":"sp.kieu_lap_dat","label":"Kiểu lắp đặt"},{"key":"sp.chat_lieu","label":"Chất liệu"}]`} {
			if !strings.Contains(raw, want) {
				t.Errorf("%s thiếu %s: %s", tok, want, raw)
			}
		}
		if strings.Contains(raw, "777777") || strings.Contains(raw, "BAIT") || (tok == "x_bao" && strings.Contains(raw, "ZZ-SP")) {
			t.Errorf("%s thấy nội dung không gửi: %s", tok, raw)
		}
	}

	const count = `select count(*)::text from quote_requests`
	if r := e.must("GET", "/quote-requests/columns", "a_xem", ""); len(jsval.AsArray(r.Val("columns"))) < 100 {
		t.Errorf("danh mục cột: %v", r)
	}
	e.refuse("GET", "/quote-requests/columns", "", count, map[string]int{"a_khong": 403, "x_bao": 403, "": 401})
	for _, bad := range []string{"sp.gia_ban_le", "sp.nha_cung_cap", "sp.ghi_chu"} {
		e.refuse("POST", "/quote-requests", strings.TrimSuffix(qrBody(code, lines, x), "}")+`,"columns":["`+bad+`"]}`, count, map[string]int{"a_gui": 400})
	}
	if got := e.one(`select specs::text from quote_request_items where quote_request_id = $1 and sort_no = 1`, qrIDs(e.must("POST", "/quote-requests", "a_gui", qrBody(code, lines, x)))[0]); got != "{}" {
		t.Errorf("không chọn cột thông số: %s", got)
	}
}

// Một lần gửi, mỗi nhà cung cấp một danh sách: chung lô, mỗi bên chỉ nhận dòng của mình; một phần sai thì không ghi gì.
func TestYeuCauBaoGiaChiaDong_DB(t *testing.T) {
	e, x, y, sfx := newQrEnv(t)
	code, lines := qrProject(e, e.a, "ZZQR-"+sfx)
	_, linesB := qrProject(e, e.b, "ZZQR-B-"+sfx)
	body := func(second string, secondLines ...string) string {
		return fmt.Sprintf(`{"projectCode":%q,"groups":[{"supplierId":%q,"lineIds":["%s"]},{"supplierId":%q,"lineIds":["%s"]}],"columns":["brand"]}`,
			code, x, strings.Join([]string{lines[1], lines[0]}, `","`), second, strings.Join(secondLines, `","`))
	}
	const state = `select (select count(*) from quote_requests) || ':' || (select count(*) from quote_request_items)`
	e.refuse("POST", "/quote-requests", body(y, lines[1]), state, map[string]int{"a_xem": 403, "a_khong": 403, "x_bao": 403, "b_gui": 404, "": 401})
	for _, bad := range []string{body(x, lines[1]), body(e.b, lines[1]), body(y, linesB[0]), body(y),
		strings.TrimSuffix(body(y, lines[1]), "}") + `,"supplierIds":["` + y + `"]}`} {
		e.refuse("POST", "/quote-requests", bad, state, map[string]int{"a_gui": 400})
	}

	r := e.must("POST", "/quote-requests", "a_gui", body(y, lines[1]))
	ids := qrIDs(r)
	if len(ids) != 2 {
		t.Fatalf("yêu cầu: %v", ids)
	}
	for i, want := range []float64{2, 1} {
		if got := jsval.Get(jsval.AsArray(r.Val("requests"))[i], "itemCount"); got != want {
			t.Errorf("số dòng của yêu cầu %d: %v, muốn %v", i, got, want)
		}
	}
	if got := e.one(`select count(distinct batch_id)::text from quote_requests where id = any($1::bigint[])`, "{"+strings.Join(ids, ",")+"}"); got != "1" {
		t.Errorf("số lô: %s", got)
	}
	const stored = `select string_agg(sort_no || '/' || line_id, ' ' order by sort_no) from quote_request_items where quote_request_id = $1`
	if gx, gy := e.one(stored, ids[0]), e.one(stored, ids[1]); gx != "1/"+lines[0]+" 2/"+lines[1] || gy != "1/"+lines[1] {
		t.Errorf("dòng lưu: X %s, Y %s", gx, gy)
	}
	_, _, sent := e.call("GET", "/quote-requests/"+ids[1], "a_gui", "")
	if !strings.Contains(sent, `"lineId":`) {
		t.Errorf("bên gửi thiếu lineId: %s", sent)
	}
	_, _, got := e.call("GET", "/supplier-quotes/"+ids[1], "y_bao", "")
	if !strings.Contains(got, "ZZ Lavabo") || strings.Contains(got, "ZZ Bồn cầu") || strings.Contains(got, "lineId") {
		t.Errorf("Y nhận: %s", got)
	}
	e.refuse("GET", "/supplier-quotes/"+ids[0], "", state, map[string]int{"y_bao": 404})
}

// Lời nhắn riêng của từng nhà cung cấp trong một lần gửi; lời sai thì không ghi gì.
func TestYeuCauBaoGiaLoiNhanRieng_DB(t *testing.T) {
	e, x, y, sfx := newQrEnv(t)
	code, lines := qrProject(e, e.a, "ZZQR-"+sfx)
	body := func(msgX, msgY string) string {
		return fmt.Sprintf(`{"projectCode":%q,"groups":[{"supplierId":%q,"lineIds":["%s"]%s},{"supplierId":%q,"lineIds":["%s"]%s}],"message":"ZZ lời chung"}`,
			code, x, lines[0], msgX, y, lines[1], msgY)
	}
	const state = `select (select count(*) from quote_requests) || ':' || (select count(*) from quote_request_items)`
	for _, bad := range []string{`,"message":5`, `,"message":"` + strings.Repeat("a", 2001) + `"`} {
		e.refuse("POST", "/quote-requests", body(`,"message":"ZZ lời X"`, bad), state, map[string]int{"a_gui": 400})
	}
	for _, c := range []struct{ msgX, msgY, wantX, wantY string }{
		{`,"message":"ZZ lời X"`, `,"message":"ZZ lời Y"`, "ZZ lời X", "ZZ lời Y"},
		{`,"message":"ZZ lời X"`, ``, "ZZ lời X", "ZZ lời chung"},
		{`,"message":""`, `,"message":null`, "", "ZZ lời chung"},
	} {
		ids := qrIDs(e.must("POST", "/quote-requests", "a_gui", body(c.msgX, c.msgY)))
		if len(ids) != 2 {
			t.Fatalf("yêu cầu: %v", ids)
		}
		for i, want := range []string{c.wantX, c.wantY} {
			tok, other := []string{"x_bao", "y_bao"}[i], []string{"ZZ lời Y", "ZZ lời X"}[i]
			if got := e.must("GET", "/supplier-quotes/"+ids[i], tok, "").Val("message"); got != want {
				t.Errorf("%s nhận %q, muốn %q", tok, got, want)
			}
			if got := e.must("GET", "/quote-requests/"+ids[i], "a_gui", "").Val("message"); got != want {
				t.Errorf("bên gửi thấy %q, muốn %q", got, want)
			}
			if _, _, raw := e.call("GET", "/supplier-quotes", tok, ""); strings.Contains(raw, other) {
				t.Errorf("%s thấy lời nhắn của bên kia: %s", tok, raw)
			}
		}
	}
}

// Ghi hỏng ở nhà cung cấp thứ hai (PostgreSQL không nhận ký tự NUL) thì yêu cầu của nhà cung cấp thứ nhất cũng không còn.
func TestYeuCauBaoGiaGhiHongGiuaChung_DB(t *testing.T) {
	e, x, y, sfx := newQrEnv(t)
	code, lines := qrProject(e, e.a, "ZZQR-"+sfx)
	body := fmt.Sprintf(`{"projectCode":%q,"groups":[{"supplierId":%q,"lineIds":["%s"]},{"supplierId":%q,"lineIds":["%s"],"message":"ZZ a\u0000b"}]}`, code, x, lines[0], y, lines[1])
	e.refuse("POST", "/quote-requests", body, `select (select count(*) from quote_requests) || ':' || (select count(*) from quote_request_items)`, map[string]int{"a_gui": 500})
}
