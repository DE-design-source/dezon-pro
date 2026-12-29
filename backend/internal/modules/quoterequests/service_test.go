package quoterequests

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

func js(t *testing.T, v any) string {
	t.Helper()
	s, err := omap.MarshalString(v)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func status(m *omap.Map) string { return jsval.Str(m.Val("status")) }

func TestCreateMoiNhaCungCapMotYeuCau(t *testing.T) {
	e := newEnv(t)
	r := e.ok(e.create("a1", `{"projectCode":"DA-1","lineIds":["12","11","11"],"supplierIds":["co-x","co-y"],"deadline":"2026-12-28"}`))
	list := jsval.AsArray(r.Val("requests"))
	if len(list) != 2 {
		t.Fatalf("số yêu cầu: %d", len(list))
	}
	x, y := jsval.AsMap(list[0]), jsval.AsMap(list[1])
	if x.Val("batchId") != y.Val("batchId") || x.Val("batchId") == "" || x.Val("supplierName") != "NCC X" || x.Val("itemCount") != 2.0 ||
		x.Val("createdByName") != "Tên a1" || x.Val("projectName") != "Nhà phố Q7" || status(x) != "sent" || x.Val("late") != false {
		t.Errorf("thẻ: %s", js(t, x))
	}
	d := e.get("a1", jsval.Str(x.Val("id")))
	if item(d, 0).Val("productName") != "Bồn cầu" || item(d, 1).Val("quantity") != 1.5 { // theo thứ tự trong dự án
		t.Errorf("dòng: %s", js(t, d.Val("items")))
	}
	want := []note{{coX, "x1", kindNew, "Công ty A gửi yêu cầu báo giá: Nhà phố Q7", jsval.Str(x.Val("id"))},
		{coX, "x2", kindNew, "Công ty A gửi yêu cầu báo giá: Nhà phố Q7", jsval.Str(x.Val("id"))},
		{coY, "y1", kindNew, "Công ty A gửi yêu cầu báo giá: Nhà phố Q7", jsval.Str(y.Val("id"))}}
	if !slices.Equal(e.n.sent, want) {
		t.Errorf("thông báo: %+v", e.n.sent)
	}
}

func TestCreateDauVaoSai(t *testing.T) {
	e := newEnv(t)
	for body, code := range map[string]int{
		`{"lineIds":["11"],"supplierIds":["co-x"]}`:                                                  400,
		`{"projectCode":"DA-1","lineIds":[],"supplierIds":["co-x"]}`:                                 400,
		`{"projectCode":"DA-1","lineIds":["11"],"supplierIds":[]}`:                                   400,
		`{"projectCode":"DA-1","lineIds":["11","99"],"supplierIds":["co-x"]}`:                        400,
		`{"projectCode":"DA-1","lineIds":["11"],"supplierIds":["co-b"]}`:                             400,
		`{"projectCode":"DA-1","lineIds":["11"],"supplierIds":["co-x"],"deadline":"2026-12-27"}`:     400,
		`{"projectCode":"DA-1","lineIds":["11"],"supplierIds":["co-x"],"deadline":"30/12/2026"}`:     400,
		`{"projectCode":"DA-B","lineIds":["11"],"supplierIds":["co-x"]}`:                             404,
		`{"projectCode":"DA-AN","lineIds":["11"],"supplierIds":["co-x"]}`:                            404,
		`{"projectCode":"DA-CHIA-SE","lineIds":["11"],"supplierIds":["co-x"]}`:                       403,
		`{"projectCode":"DA-1","lineIds":["11"],"supplierIds":["co-x"],"message":{"a":"không chữ"}}`: 400,
	} {
		_, err := e.create("a1", body)
		if e.code(err, code); t.Failed() {
			t.Fatal(body)
		}
	}
	if len(e.r.reqs)+len(e.r.items)+len(e.n.sent) != 0 {
		t.Error("đầu vào sai mà vẫn ghi")
	}
}

// Bản chụp lưu xuống và mọi thứ nhà cung cấp nhận được không có số tiền, khách hàng, ghi chú nội bộ hay mã nội bộ của bên gửi.
func TestSnapshotKhongLoThongTin(t *testing.T) {
	e := newEnv(t)
	id := e.send()
	ctx, x := as("x1")
	list := e.ok(e.s.SupplierList(ctx, x))
	stored := js(t, jsval.Rows(e.r.items)) + js(t, jsval.Rows(e.r.reqs))
	seen := js(t, list) + js(t, e.supplierGet("x1", id))
	for _, bad := range []string{"777777", "BAIT"} {
		if strings.Contains(stored, bad) || strings.Contains(seen, bad) {
			t.Errorf("lộ %q\nlưu: %s\ntrả: %s", bad, stored, seen)
		}
	}
	for _, bad := range []string{"projectCode", "batchId", "supplierId", "supplierName", "categoryCode", "lineId", "DA-1", coA, coX, coY} {
		if strings.Contains(seen, bad) {
			t.Errorf("nhà cung cấp thấy %q: %s", bad, seen)
		}
	}
	keys := e.r.items[0].Keys()
	slices.Sort(keys)
	if got := strings.Join(keys, ","); got != "dong_id,dvt,hang_muc,hinh_anh,id,kich_thuoc,loai,ma_so_ban_ve,ma_sp,mo_ta,phong,so_luong,tang,ten_sp,thu_tu,thuong_hieu,yeu_cau_id" {
		t.Errorf("cột bản chụp: %s", got)
	}
}

func TestQuyen(t *testing.T) {
	e := newEnv(t)
	id := e.send()
	type call func(uid string) error
	sender := map[string]call{
		"list":      func(u string) error { ctx, a := as(u); _, err := e.s.List(ctx, a); return err },
		"suppliers": func(u string) error { ctx, a := as(u); _, err := e.s.Suppliers(ctx, a); return err },
		"get":       func(u string) error { ctx, a := as(u); _, err := e.s.Get(ctx, a, id); return err },
		"create":    func(u string) error { _, err := e.create(u, sendX); return err },
		"update":    func(u string) error { _, err := e.patch(u, id, `{"version":1,"status":"rejected"}`); return err },
		"delete":    func(u string) error { ctx, a := as(u); _, err := e.s.Delete(ctx, a, id, "1"); return err },
	}
	supplier := map[string]call{
		"list":    func(u string) error { ctx, a := as(u); _, err := e.s.SupplierList(ctx, a); return err },
		"get":     func(u string) error { ctx, a := as(u); _, err := e.s.SupplierGet(ctx, a, id); return err },
		"view":    func(u string) error { ctx, a := as(u); _, err := e.s.SupplierView(ctx, a, id); return err },
		"save":    func(u string) error { _, err := e.save(u, id, `{"version":1,"submit":false}`); return err },
		"decline": func(u string) error { _, err := e.decline(u, id, `{"version":1,"reason":"Hết hàng"}`); return err },
	}
	before := js(t, jsval.Rows(e.r.reqs))
	for name, f := range sender {
		for _, u := range []string{"khong", "x1", "y1"} { // không có quyền; nhà cung cấp có đủ quyền tab vẫn bị chặn ở bên gửi
			t.Run(fmt.Sprintf("gửi/%s/%s", name, u), func(t *testing.T) { (&env{t: t}).code(f(u), 403) })
		}
	}
	for _, name := range []string{"create", "update", "delete"} {
		t.Run("chỉ xem/"+name, func(t *testing.T) { (&env{t: t}).code(sender[name]("xem"), 403) })
	}
	for name, f := range supplier {
		for _, u := range []string{"a1", "b1", "khong_x"} { // công ty thường có đủ quyền tab vẫn bị chặn ở bên nhận
			t.Run(fmt.Sprintf("nhận/%s/%s", name, u), func(t *testing.T) { (&env{t: t}).code(f(u), 403) })
		}
	}
	for _, name := range []string{"save", "decline"} {
		t.Run("nhà cung cấp chỉ xem/"+name, func(t *testing.T) { (&env{t: t}).code(supplier[name]("xem_x"), 403) })
	}
	if after := js(t, jsval.Rows(e.r.reqs)); after != before {
		t.Errorf("bị từ chối mà dữ liệu đổi: %s", after)
	}
	e.code(sender["list"]("xem"), 200)
	e.code(sender["create"]("cu"), 403) // quản trị kiểu cũ của công ty không có tab này: vào được tab QS khác không đủ
	e.code(supplier["get"]("y1"), 404)  // nhà cung cấp khác
	e.code(sender["get"]("b1"), 404)    // công ty khác

	ctx, a := as("a1")
	if _, err := e.s.List(ctx, nil); err == nil {
		t.Error("chưa đăng nhập mà đọc được")
	}
	e.s.access = nil
	_, err := e.s.List(ctx, a)
	e.code(err, 403) // chưa nối phân quyền -> từ chối
}

func TestTrangThai(t *testing.T) {
	const price = `{"version":%v,"submit":true,"items":[{"id":%s,"unitPrice":1000}]}`
	// mỗi bước: "s:<trạng thái>" bên gửi đổi, "submit" / "draft" / "decline" bên nhận; mã HTTP; trạng thái sau bước
	type step struct {
		do   string
		code int
		now  string
	}
	for name, steps := range map[string][]step{
		"chọn rồi bỏ chọn": {{"s:chosen", 409, "sent"}, {"submit", 200, "quoted"}, {"submit", 200, "quoted"}, {"draft", 409, "quoted"}, {"s:sent", 409, "quoted"},
			{"s:quoted", 409, "quoted"}, {"s:chosen", 200, "chosen"}, {"submit", 409, "chosen"}, {"decline", 409, "chosen"}, {"s:rejected", 409, "chosen"},
			{"s:quoted", 200, "quoted"}},
		"đóng rồi mở lại khi chưa báo giá": {{"draft", 200, "sent"}, {"s:rejected", 200, "rejected"}, {"submit", 409, "rejected"}, {"draft", 409, "rejected"},
			{"decline", 409, "rejected"}, {"s:quoted", 409, "rejected"}, {"s:sent", 200, "sent"}},
		"đóng rồi mở lại khi đã báo giá": {{"submit", 200, "quoted"}, {"s:rejected", 200, "rejected"}, {"s:sent", 409, "rejected"}, {"s:chosen", 409, "rejected"},
			{"s:quoted", 200, "quoted"}},
		"nhà cung cấp từ chối": {{"decline", 200, "rejected"}, {"s:sent", 409, "rejected"}, {"s:quoted", 409, "rejected"}, {"submit", 409, "rejected"}},
		"từ chối sau khi báo":  {{"submit", 200, "quoted"}, {"decline", 200, "rejected"}, {"s:quoted", 409, "rejected"}},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			id := e.send()
			line := jsval.Str(item(e.get("a1", id), 0).Val("id"))
			for i, st := range steps {
				v := e.get("a1", id).Val("version")
				var err error
				switch to, isSender := strings.CutPrefix(st.do, "s:"); {
				case isSender:
					_, err = e.patch("a1", id, fmt.Sprintf(`{"version":%v,"status":%q}`, v, to))
				case st.do == "submit":
					_, err = e.save("x1", id, fmt.Sprintf(price, v, line))
				case st.do == "draft":
					_, err = e.save("x1", id, fmt.Sprintf(`{"version":%v,"submit":false}`, v))
				default:
					_, err = e.decline("x1", id, fmt.Sprintf(`{"version":%v,"reason":"Hết hàng"}`, v))
				}
				e.code(err, st.code)
				d := e.get("a1", id)
				wantV := v.(float64)
				if st.code == 200 {
					wantV++
				}
				if status(d) != st.now || d.Val("version") != wantV {
					t.Fatalf("bước %d %s: %s v%v, muốn %s v%v", i, st.do, status(d), d.Val("version"), st.now, wantV)
				}
				if (status(d) == "rejected") != (d.Val("closedBy") != nil) {
					t.Fatalf("bước %d: closedBy = %v", i, d.Val("closedBy"))
				}
			}
		})
	}
}

// Giá đang nháp là của riêng nhà cung cấp: bên gửi không thấy gì tới khi báo giá được gửi, kể cả khi yêu cầu bị đóng giữa chừng.
func TestGiaNhapRieng(t *testing.T) {
	e := newEnv(t)
	id := e.send()
	l1, l2 := jsval.Str(item(e.get("a1", id), 0).Val("id")), jsval.Str(item(e.get("a1", id), 1).Val("id"))
	body := `{"version":%d,"submit":%t,"items":[{"id":` + l1 + `,"unitPrice":123457,"note":"ZNOTE-dòng"},{"id":` + l2 +
		`,"unitPrice":333}],"vatPct":8,"deliveryNote":"ZNOTE-giao","validUntil":"2027-01-31","note":"ZNOTE-chung"}`
	mine := e.ok(e.save("x1", id, fmt.Sprintf(body, 1, false)))
	if mine.Val("subtotal") != 247414.0 || mine.Val("total") != 267207.0 || mine.Val("pricedCount") != 2.0 || item(mine, 1).Val("amount") != 500.0 || status(mine) != "sent" {
		t.Errorf("nháp của nhà cung cấp: %s", js(t, mine))
	}
	hidden := func(when string) {
		t.Helper()
		ctx, a := as("a1")
		s := js(t, e.get("a1", id)) + js(t, e.ok(e.s.List(ctx, a)))
		for _, bad := range []string{"123457", "247414", "267207", `"unitPrice":333`, "ZNOTE", "2027-01-31", `"vatPct":8`} {
			if strings.Contains(s, bad) {
				t.Errorf("%s: bên gửi thấy %q: %s", when, bad, s)
			}
		}
	}
	hidden("đang nháp")
	if len(e.n.sent) != 2 {
		t.Errorf("lưu nháp mà báo bên gửi: %+v", e.n.sent)
	}
	e.ok(e.patch("a1", id, `{"version":2,"status":"rejected"}`))
	hidden("đã đóng")
	e.ok(e.patch("a1", id, `{"version":3,"status":"sent"}`))
	e.ok(e.save("x1", id, fmt.Sprintf(body, 4, true)))
	d := e.get("a1", id)
	if d.Val("subtotal") != 247414.0 || d.Val("total") != 267207.0 || d.Val("vatPct") != 8.0 || item(d, 0).Val("unitPrice") != 123457.0 || item(d, 0).Val("amount") != 246914.0 ||
		item(d, 0).Val("supplierNote") != "ZNOTE-dòng" || d.Val("supplierNote") != "ZNOTE-chung" || d.Val("quotedByName") != "Tên x1" || d.Val("validUntil") != "2027-01-31" {
		t.Errorf("đã báo giá: %s", js(t, d))
	}
	if n := e.n.sent[len(e.n.sent)-1]; n.company != coA || n.to != "a1" || n.kind != kindQuoted || n.ref != id {
		t.Errorf("báo bên gửi: %+v", n)
	}
	// người gửi không được xem giá nhà cung cấp: null, không phải 0
	h := e.get("an", id)
	if h.Val("subtotal") != nil || h.Val("total") != nil || h.Val("vatPct") != nil || item(h, 0).Val("unitPrice") != nil || item(h, 0).Val("amount") != nil {
		t.Errorf("tài khoản ẩn giá: %s", js(t, h))
	}
	e.acc.readErr = errors.New("mất kết nối")
	ctx, a := as("a1")
	if _, err := e.s.Get(ctx, a, id); err == nil || err.Error() != "mất kết nối" {
		t.Errorf("lỗi đọc quyền phải ra lỗi: %v", err)
	}
}

func TestPhienBanCu(t *testing.T) {
	e := newEnv(t)
	id := e.send()
	e.ok(e.patch("a1", id, `{"version":1,"message":"Sửa lời nhắn","deadline":null}`))
	if d := e.supplierGet("x1", id); d.Val("message") != "Sửa lời nhắn" || d.Val("deadline") != nil {
		t.Errorf("sửa hạn, lời nhắn: %s", js(t, d))
	}
	ctx, a := as("a1")
	_, err := e.patch("a1", id, `{"version":1,"status":"rejected"}`)
	e.code(err, 409)
	_, err = e.s.Delete(ctx, a, id, "1")
	e.code(err, 409)
	_, err = e.save("x1", id, `{"version":1,"submit":false,"note":"x"}`)
	e.code(err, 409)
	_, err = e.decline("x1", id, `{"version":1,"reason":"x"}`)
	e.code(err, 409)
	_, err = e.patch("a1", id, `{"status":"rejected"}`)
	e.code(err, 400)
	_, err = e.s.Delete(ctx, a, id, "")
	e.code(err, 400)
	if d := e.get("a1", id); d.Val("version") != 2.0 || status(d) != "sent" {
		t.Errorf("bản cũ mà vẫn ghi: %s", js(t, d))
	}
}

func TestSupplierSaveDauVaoSai(t *testing.T) {
	e := newEnv(t)
	id := e.send()
	line := jsval.Str(item(e.get("a1", id), 0).Val("id"))
	for _, rest := range []string{`"submit":true`, `"submit":true,"items":[{"id":` + line + `,"unitPrice":null}]`, `"submit":"true"`,
		`"submit":false,"items":[{"id":999,"unitPrice":1}]`, `"submit":false,"items":[{"id":` + line + `,"unitPrice":-1}]`,
		`"submit":false,"items":[{"id":` + line + `,"unitPrice":1.5}]`, `"submit":false,"items":[{"id":` + line + `,"unitPrice":"1000"}]`,
		`"submit":false,"items":[{"id":` + line + `},{"id":` + line + `}]`, `"submit":false,"vatPct":101`, `"submit":false,"validUntil":"mai"`} {
		_, err := e.save("x1", id, `{"version":1,`+rest+`}`)
		if e.code(err, 400); t.Failed() {
			t.Fatal(rest)
		}
	}
	_, err := e.decline("x1", id, `{"version":1,"reason":"  "}`)
	e.code(err, 400)
	if d := e.supplierGet("x1", id); d.Val("version") != 1.0 || d.Val("pricedCount") != 0.0 {
		t.Errorf("đầu vào sai mà vẫn ghi: %s", js(t, d))
	}
	// bỏ giá đã nhập: tạm tính trở lại trống, không phải 0
	e.ok(e.save("x1", id, `{"version":1,"submit":false,"items":[{"id":`+line+`,"unitPrice":5}]}`))
	if d := e.ok(e.save("x1", id, `{"version":2,"submit":false,"items":[{"id":`+line+`,"unitPrice":null}]}`)); d.Val("subtotal") != nil || d.Val("total") != nil {
		t.Errorf("bỏ giá: %s", js(t, d))
	}
}

func TestXemTreHanXoa(t *testing.T) {
	e := newEnv(t)
	id := e.send()
	ctx, x := as("x1")
	at := e.ok(e.s.SupplierView(ctx, x, id)).Val("viewedAt")
	e.now = e.now.AddDate(0, 0, 3) // 31/12, hạn 30/12
	if again := e.ok(e.s.SupplierView(ctx, x, id)).Val("viewedAt"); again != at || at == nil {
		t.Errorf("giờ xem đổi: %v -> %v", at, again)
	}
	d := e.get("a1", id)
	if d.Val("version") != 1.0 || d.Val("viewedAt") != at || d.Val("late") != true {
		t.Errorf("sau khi xem, quá hạn: %s", js(t, d))
	}
	line := jsval.Str(item(d, 0).Val("id"))
	if q := e.ok(e.save("x1", id, `{"version":1,"submit":true,"items":[{"id":`+line+`,"unitPrice":0}]}`)); q.Val("late") != true || q.Val("subtotal") != 0.0 {
		t.Errorf("báo giá trễ: %s", js(t, q))
	}
	ctx, a := as("a1")
	_, err := e.s.Delete(ctx, a, id, "2")
	e.code(err, 409) // đã báo giá: không xoá
	e.ok(e.patch("a1", id, `{"version":2,"status":"rejected","reason":"Đổi mẫu"}`))
	if n := e.n.sent[len(e.n.sent)-1]; n.company != coX || n.kind != kindClosed {
		t.Errorf("báo nhà cung cấp: %+v", n)
	}
	e.ok(e.s.Delete(ctx, a, id, "3"))
	if len(e.r.reqs) != 0 {
		t.Error("chưa xoá")
	}
}

// Super không "xem như": thấy yêu cầu của mọi công ty, mở / sửa / xoá trong đúng công ty của dữ liệu, gửi thì theo công ty của mình;
// xem như nhà cung cấp thì bị chặn ở bên gửi. Phiên không có công ty nào thì không đọc gì.
func TestSuper(t *testing.T) {
	e := newEnv(t)
	mineA := e.send()
	r := e.ok(e.create("b1", `{"projectCode":"DA-B","lineIds":["11"],"supplierIds":["co-x"]}`))
	id := jsval.Str(jsval.Get(jsval.AsArray(r.Val("requests"))[0], "id"))
	ctx, sp := asSuper("")
	list := jsval.AsArray(e.ok(e.s.List(ctx, sp)).Val("requests"))
	if len(list) != 2 || jsval.Get(list[0], "itemCount") == 0.0 || jsval.Get(list[1], "itemCount") == 0.0 {
		t.Errorf("super thấy: %s", js(t, list))
	}
	if d := e.ok(e.s.Get(ctx, sp, id)); len(jsval.AsArray(d.Val("items"))) != 1 {
		t.Errorf("chi tiết của công ty B: %s", js(t, d))
	}
	if c := e.ok(e.s.Update(ctx, sp, id, obj(t, `{"version":1,"status":"rejected"}`))); status(c) != "rejected" || c.Val("itemCount") != 1.0 {
		t.Errorf("sửa yêu cầu của B: %s", js(t, c))
	}
	e.ok(e.s.Delete(ctx, sp, id, "2"))
	_, err := e.s.Create(ctx, sp, obj(t, `{"projectCode":"DA-B","lineIds":["11"],"supplierIds":["co-x"]}`))
	e.code(err, 404) // gửi theo công ty của mình, không theo dự án của công ty khác
	e.ok(e.s.Create(ctx, sp, obj(t, sendX)))
	if got := e.r.reqs[len(e.r.reqs)-1].Val("cong_ty_id"); got != coA {
		t.Errorf("công ty của yêu cầu super gửi: %v", got)
	}
	_, err = e.s.SupplierList(ctx, sp)
	e.code(err, 403)

	bctx, sp := asSuper(coB)
	if l := jsval.AsArray(e.ok(e.s.List(bctx, sp)).Val("requests")); len(l) != 0 {
		t.Errorf("xem như B: %d yêu cầu", len(l))
	}
	_, err = e.s.Get(bctx, sp, mineA)
	e.code(err, 404)
	xctx, sp := asSuper(coX)
	_, err = e.s.List(xctx, sp)
	e.code(err, 403)
	if l := jsval.AsArray(e.ok(e.s.SupplierList(xctx, sp)).Val("requests")); len(l) != 2 {
		t.Errorf("xem như nhà cung cấp X: %d yêu cầu", len(l))
	}

	none := tenant.With(context.Background(), tenant.Ctx{UID: "sp", Role: "super"})
	for _, f := range []func() (*omap.Map, error){
		func() (*omap.Map, error) { return e.s.List(none, sp) }, func() (*omap.Map, error) { return e.s.Get(none, sp, mineA) },
		func() (*omap.Map, error) { return e.s.Create(none, sp, obj(t, sendX)) }, func() (*omap.Map, error) { return e.s.SupplierList(none, sp) },
	} {
		_, err := f()
		e.code(err, 403)
	}
	if e.r.unscoped != 0 {
		t.Errorf("%d lần đọc / ghi khi không có công ty", e.r.unscoped)
	}
}

// Danh sách nhà cung cấp chỉ có công ty mà người dùng đăng nhập được thật; gửi cho công ty khác cũng bị từ chối.
func TestNhaCungCapNhanDuoc(t *testing.T) {
	e := newEnv(t)
	ctx, a := as("a1")
	if got := js(t, e.ok(e.s.Suppliers(ctx, a))); got != `{"suppliers":[{"id":"co-x","name":"NCC X","accounts":2},{"id":"co-y","name":"NCC Y","accounts":1}]}` {
		t.Errorf("nhà cung cấp: %s", got)
	}
	for _, id := range []string{"co-het-han", "co-cho", "co-tu-choi", "co-trong"} {
		_, err := e.create("a1", `{"projectCode":"DA-1","lineIds":["11"],"supplierIds":["co-x","`+id+`"]}`)
		if e.code(err, 400); t.Failed() {
			t.Fatal(id)
		}
	}
	if len(e.r.reqs) != 0 {
		t.Error("bị từ chối mà vẫn ghi")
	}
}

func TestDongChuaCoSoLuong(t *testing.T) {
	e := newEnv(t)
	for line, name := range map[string]string{"14": "Gương", "15": "Kệ"} {
		_, err := e.create("a1", `{"projectCode":"DA-1","lineIds":["11","`+line+`"],"supplierIds":["co-x"]}`)
		if e.code(err, 400); err == nil || !strings.Contains(err.Error(), `"`+name+`"`) {
			t.Errorf("câu lỗi phải nêu tên dòng: %v", err)
		}
	}
	if len(e.r.reqs) != 0 {
		t.Error("bị từ chối mà vẫn ghi")
	}
}

// Đã ghi yêu cầu xong thì đọc lỗi không được báo hỏng: người dùng sẽ gửi lại, nhà cung cấp nhận hai yêu cầu.
func TestCreateKhongDocLai(t *testing.T) {
	e := newEnv(t)
	e.r.itemsErr = errors.New("mất kết nối")
	c := jsval.AsMap(jsval.AsArray(e.ok(e.create("a1", sendX)).Val("requests"))[0])
	if c.Val("itemCount") != 2.0 || status(c) != "sent" || len(e.r.reqs) != 1 {
		t.Errorf("thẻ trả về: %s", js(t, c))
	}
}
