package quoterequests

import (
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// quoted: a1 gửi dòng 11 (SL 2) và 12 (SL 1,5), X báo 1.000 và 2.000, VAT 10% -> mã yêu cầu.
func (e *env) quoted() string {
	e.t.Helper()
	id := e.send()
	d := e.get("a1", id)
	body := `{"version":1,"submit":true,"vatPct":10,"items":[{"id":` + jsval.Str(item(d, 0).Val("id")) + `,"unitPrice":1000},{"id":` + jsval.Str(item(d, 1).Val("id")) + `,"unitPrice":2000}]}`
	e.ok(e.save("x1", id, body))
	return id
}

func (e *env) card(uid, id string) *omap.Map {
	e.t.Helper()
	ctx, a := as(uid)
	for _, x := range jsval.AsArray(e.ok(e.s.List(ctx, a)).Val("requests")) {
		if jsval.Str(jsval.Get(x, "id")) == id {
			return jsval.AsMap(x)
		}
	}
	return nil
}

// Hạng mục bị ẩn: không có dòng; hạng mục / thương hiệu bị ẩn giá: dòng không có giá. Cả hai: thẻ và chi tiết không có tổng.
func TestLuatBocTachTrenYeuCau(t *testing.T) {
	e := newEnv(t)
	id := e.quoted()
	scope := &fakeScope{by: map[string]map[string]contracts.SnapshotRule{"an": {}}}
	e.s.scope = scope
	e.acc.hide = nil
	noSum := func(when string, m *omap.Map) {
		t.Helper()
		for _, k := range []string{"subtotal", "vatPct", "total"} {
			if v, ok := m.Get(k); !ok || v != nil {
				t.Errorf("%s: %s = %v, muốn null", when, k, v)
			}
		}
	}

	if d := e.get("an", id); d.Val("total") != 5500.0 || item(d, 0).Val("unitPrice") != 1000.0 {
		t.Errorf("có luật nhưng không chạm dòng nào: %s", js(t, d))
	}

	scope.by["an"]["SP-11"] = contracts.SnapshotRule{NoCost: true}
	d := e.get("an", id)
	noSum("ẩn giá, chi tiết", d)
	noSum("ẩn giá, thẻ", e.card("an", id))
	if item(d, 0).Val("unitPrice") != nil || item(d, 0).Val("amount") != nil || item(d, 1).Val("unitPrice") != 2000.0 || d.Val("itemCount") != 2.0 {
		t.Errorf("ẩn giá 1 dòng: %s", js(t, d))
	}

	scope.by["an"]["SP-11"] = contracts.SnapshotRule{Hidden: true, NoCost: true}
	d = e.get("an", id)
	noSum("ẩn dòng, chi tiết", d)
	c := e.card("an", id)
	noSum("ẩn dòng, thẻ", c)
	if n := len(jsval.AsArray(d.Val("items"))); n != 1 || d.Val("itemCount") != 1.0 || c.Val("itemCount") != 1.0 || strings.Contains(js(t, d), "Bồn cầu") {
		t.Errorf("ẩn dòng: %s", js(t, d))
	}
	noSum("thẻ trả về khi sửa", e.ok(e.patch("an", id, `{"version":2,"status":"chosen"}`)))

	if d := e.get("a1", id); d.Val("total") != 5500.0 || d.Val("itemCount") != 2.0 {
		t.Errorf("tài khoản không bị giới hạn: %s", js(t, d))
	}
	if d := e.supplierGet("x1", id); d.Val("total") != 5500.0 {
		t.Errorf("nhà cung cấp luôn thấy giá của mình: %s", js(t, d))
	}
	scope.err = errors.New("mất kết nối")
	ctx, a := as("an")
	if _, err := e.s.List(ctx, a); err == nil {
		t.Error("List: lỗi đọc quyền phải ra lỗi")
	}
	if _, err := e.s.Get(ctx, a, id); err == nil {
		t.Error("Get: lỗi đọc quyền phải ra lỗi")
	}
}

// Tài khoản chỉ thấy một số dự án: dự án đã xoá thì vẫn làm việc tiếp được với yêu cầu do chính mình gửi, không thấy yêu cầu của người khác.
func TestDuAnDaXoaTaiKhoanGioiHan(t *testing.T) {
	e := newEnv(t)
	id := e.quoted()
	e.s.visible = fakeVisible{"a1": nil, "an": nil}
	if c := e.card("a1", id); c == nil || status(c) != "quoted" {
		t.Fatalf("người gửi mất yêu cầu khi dự án đã xoá: %v", c)
	}
	e.get("a1", id)
	if e.card("an", id) != nil {
		t.Error("người khác thấy yêu cầu của dự án không được thấy")
	}
	ctx, an := as("an")
	_, err := e.s.Get(ctx, an, id)
	e.code(err, 404)
	_, err = e.patch("an", id, `{"version":2,"status":"rejected"}`)
	e.code(err, 404)
	_, err = e.s.Delete(ctx, an, id, "2")
	e.code(err, 404)
	e.ok(e.patch("a1", id, `{"version":2,"status":"rejected"}`))
	ctx, a := as("a1")
	e.ok(e.s.Delete(ctx, a, id, "3"))
}

// Người gửi đã chuyển công ty không nhận thông báo về dữ liệu của công ty cũ; super và Mod (không gắn công ty) vẫn nhận ở chỗ của mình.
func TestBaoNguoiGuiDaChuyenCongTy(t *testing.T) {
	for name, c := range map[string]struct {
		user *omap.Map
		want string // công ty của dòng thông báo; "" = không báo
	}{
		"còn ở công ty gửi":  {omap.New(), coA},
		"đã chuyển công ty":  {omap.Of("cong_ty_id", coB), ""},
		"đã khoá":            {omap.Of("active", false), ""},
		"super công ty khác": {omap.Of("role", "super", "cong_ty_id", coB), coB},
		"Mod không công ty":  {omap.Of("cong_ty_id", nil), coA},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			id := e.send()
			e.r.users = map[string]*omap.Map{"a1": c.user}
			e.n.sent = nil
			e.ok(e.decline("x1", id, `{"version":1,"reason":"Hết hàng"}`))
			got := ""
			for _, n := range e.n.sent {
				got += n.company
			}
			if got != c.want {
				t.Errorf("báo ở %q, muốn %q", got, c.want)
			}
		})
	}
}
