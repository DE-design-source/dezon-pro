package access

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
)

// Quyền theo hạng mục: khoá "^" của module {"tab": {"mã": {"*" | "cột": [thao tác]}}}.

func TestCatsCatalog(t *testing.T) {
	if catItems["qs"]["boc"] == nil || catItems["qs"]["chiphi"] == nil || catItems["qs"]["export"] == nil || catItems["qs"]["duan"] != nil {
		t.Fatalf("tab có hạng mục = %v", catItems["qs"])
	}
	if catItems["qs"]["boc"]["giaNCC"] == 0 || catItems["qs"]["boc"]["kpiVat"] != 0 || catItems["qs"]["boc"][CatRow] != actionBit["view"] {
		t.Errorf("cột đặt theo hạng mục = %v", catItems["qs"]["boc"])
	}
	tabs, _ := catOut.Val("modules").([]any)
	if len(tabs) == 0 {
		t.Fatal("thiếu modules")
	}
}

func TestCatsParse(t *testing.T) {
	ok, err := parseGrants(decode(t, `{"qs":{"^":{"boc":{"3.2.6.1":{"giaNCC":["edit","view"],"moTa":["edit"]},"3.2":{"*":["view"]},"3.2.6":{}}},
		"boc":["view","edit"]}}`))
	if err != nil {
		t.Fatal(err)
	}
	// thứ tự cây, "*" ẩn dòng thì không ghi cột, view kéo theo edit, {} giữ (đặt riêng không bỏ gì)
	want := `{"qs":{"boc":["view","edit"],"^":{"boc":{"3.2":{"*":["view"]},"3.2.6":{},"3.2.6.1":{"moTa":["edit"],"giaNCC":["view","edit"]}}}}}`
	if got := js(t, ok); got != want {
		t.Errorf("chuẩn hoá = %s", got)
	}
	if again, err := parseGrants(ok); err != nil || js(t, again) != want {
		t.Errorf("chuẩn hoá lần 2 = %s %v", js(t, again), err)
	}
	for _, c := range []struct{ in, msg string }{
		{`{"qs":{"^":[]}}`, msgCatShape},
		{`{"qs":{"^":{"boc":[]}}}`, msgCatShape},
		{`{"qs":{"^":{"boc":{"3.2":[]}}}}`, msgCatShape},
		{`{"qs":{"^":{"duan":{}}}}`, "Tab không đặt quyền theo hạng mục được: Dự án"},
		{`{"qs":{"^":{"boc":{"3.x":{}}}}}`, "Mã hạng mục không hợp lệ: 3.x"},
		{`{"qs":{"^":{"boc":{"3.2":{"kpiVat":["view"]}}}}}`, "Cột không đặt theo hạng mục được ở Bóc tách: kpiVat"},
		{`{"qs":{"^":{"boc":{"3.2":{"*":["edit"]}}}}}`, "Thao tác Sửa không áp dụng cho QS > Bóc tách"},
	} {
		if _, err := parseGrants(decode(t, c.in)); err == nil || err.Error() != c.msg || status(err) != 400 {
			t.Errorf("%s: %v (%d), muốn %q", c.in, err, status(err), c.msg)
		}
	}
}

func TestCatsInherit(t *testing.T) {
	s := expand(decode(t, `{"qs":{"boc":["view","edit"],"^":{"boc":{"3.2":{"*":["view"]},"3.2.6":{"giaNCC":["view"]},"3.2.6.2":{}}}}}`))
	r := catRules{eff: s, module: "qs"}
	cases := []struct {
		code string
		hid  bool
		gia  bool
	}{
		{"3.2", true, true}, {"3.2.1", true, true}, {"3.2.6", false, true}, {"3.2.6.1", false, true}, {"3.2.6.2", false, false},
		{"3.1", false, false}, {"4.1", false, false}, {"Phòng khách", false, false},
	}
	for _, c := range cases {
		if r.Hidden("boc", c.code) != c.hid || r.Denied("boc", c.code, "giaNCC", "edit") != c.gia {
			t.Errorf("%s: ẩn %v bỏ giá %v", c.code, r.Hidden("boc", c.code), r.Denied("boc", c.code, "giaNCC", "edit"))
		}
	}
	if r.Hidden("chiphi", "3.2") != true || r.Can("chiphi", "view") {
		t.Error("tab không có quyền xem = ẩn")
	}
	if r.Denied("boc", "3.1", "la", "view") {
		t.Error("mục lạ không bị bỏ")
	}
}

func TestCatsMergeLevels(t *testing.T) {
	// trần công ty ẩn 3.2; tài khoản đặt 3.2.6 = {} (gỡ trong dòng của mình) -> vẫn ẩn vì trần ẩn
	ceil := expand(decode(t, `{"qs":{"boc":["view","edit"],"^":{"boc":{"3.2":{"*":["view"]}}}}}`))
	user := expand(decode(t, `{"qs":{"boc":["view","edit"],"^":{"boc":{"3.2.6":{},"4":{"moTa":["edit"]}}}}}`))
	m := intersect(ceil, user)
	r := catRules{eff: m, module: "qs"}
	if !r.Hidden("boc", "3.2.6.1") || !r.Hidden("boc", "3.2.1") || r.Hidden("boc", "4.1") || !r.Denied("boc", "4.1", "moTa", "edit") ||
		r.Denied("boc", "4.1", "moTa", "view") {
		t.Errorf("gộp cấp sai: %s", js(t, m.Out()))
	}
	// tài khoản ẩn 3.2.6.1, trần bỏ giá ở 3: 3.2.6.1 ẩn, 3.2.6.2 bỏ giá
	ceil = expand(decode(t, `{"qs":{"boc":["view","edit"],"^":{"boc":{"3":{"giaNCC":["view"]}}}}}`))
	user = expand(decode(t, `{"qs":{"boc":["view","edit"],"^":{"boc":{"3.2.6.1":{"*":["view"]}}}}}`))
	r = catRules{eff: intersect(ceil, user), module: "qs"}
	if !r.Hidden("boc", "3.2.6.1") || r.Hidden("boc", "3.2.6.2") || !r.Denied("boc", "3.2.6.2", "giaNCC", "view") {
		t.Error("gộp cấp 2 sai")
	}
}

func TestCatsEffectiveAndSave(t *testing.T) {
	f := newFake().company("c1", "").user("a1", "admin", "", "c1").user("u1", "staff", "", "c1").user("m1", "subadmin", "", "c1").
		user("u2", "staff", "", "c1")
	s := newSvc(f)
	ctx := context.Background()
	f.grant("c1", "u1", decode(t, `{"qs":{"boc":["view","edit"],"chiphi":["view"],"^":{"boc":{"3.2.6.1":{"giaNCC":["view"],"ghiChu":["edit"]}},
		"chiphi":{"3.2":{"*":["view"]}},"export":{"3":{}}}}}`), "a1")
	// Me: chỉ tab được cấp, thao tác theo quyền tab
	if got := eff(t, s, "u1"); got != `{"qs":{"boc":["view","edit"],"chiphi":["view"],"^":{"boc":{"3.2.6.1":{"giaNCC":["view","edit"],"ghiChu":["edit"]}},"chiphi":{"3.2":{"*":["view"]}}}}}` {
		t.Errorf("hiệu lực = %s", got)
	}
	u1 := &actor.Actor{UID: "u1", U: "u1", R: "staff", CT: "c1"}
	r, err := contracts.CatRulesOf(s, ctx, u1, "qs")
	if err != nil || r == nil || !r.Hidden("chiphi", "3.2.6.1") || r.Hidden("boc", "3.2.6.1") || !r.Denied("boc", "3.2.6.1", "giaNCC", "view") {
		t.Fatalf("CatRules = %v %v", r, err)
	}
	if r, _ := contracts.CatRulesOf(s, ctx, adminA, "qs"); r != nil {
		t.Error("không có hạng mục nào bị giới hạn -> nil")
	}
	// lưu không gửi "^" -> giữ; gửi {} -> thay
	if _, err := s.SetUserAccess(ctx, adminA, "u1", g("qs.boc:view,edit")); err != nil {
		t.Fatal(err)
	}
	if got := raw(t, f, "c1|u1"); got != `{"qs":{"boc":["view","edit"],"^":{"boc":{"3.2.6.1":{"giaNCC":["view","edit"],"ghiChu":["edit"]}},"chiphi":{"3.2":{"*":["view"]}},"export":{"3":{}}}}}` {
		t.Errorf("giữ = %s", got)
	}
	if _, err := s.SetUserAccess(ctx, adminA, "u1", decode(t, `{"qs":{"boc":["view","edit"],"^":{}}}`)); err != nil {
		t.Fatal(err)
	}
	if got := raw(t, f, "c1|u1"); got != `{"qs":{"boc":["view","edit"]}}` {
		t.Errorf("thay = %s", got)
	}
	// subadmin bị ẩn 3.2 ở boc: cấp cho nhân viên thì tự thêm; nhân viên thấy 3.2 -> subadmin không được đứng thay (403)
	f.grant("c1", "m1", decode(t, `{"qs":{"boc":["view","edit"],"^":{"boc":{"3.2":{"*":["view"]}}}}}`), "a1")
	f.grant("c1", "u2", g("qs.boc:view"), "a1")
	if err := s.CheckUserWithin(ctx, subA, "u2"); status(err) != 403 || err.Error() != msgTargetExceed+"QS > Bóc tách > Hạng mục 3.2 > Xem" {
		t.Errorf("đứng thay: %v", err)
	}
	if _, err := s.SetUserAccess(ctx, subA, "u2", decode(t, `{"qs":{"boc":["view"],"^":{"boc":{"3.2.6":{}}}}}`)); err != nil {
		t.Fatal(err)
	}
	if got := raw(t, f, "c1|u2"); got != `{"qs":{"boc":["view"],"^":{"boc":{"3.2":{"*":["view"]},"3.2.6":{"*":["view"]}}}}}` {
		t.Errorf("subadmin cấp = %s", got)
	}
	if err := s.CheckUserWithin(ctx, subA, "u2"); err != nil {
		t.Errorf("sau khi cấp: %v", err)
	}
}

// Người cấp bỏ giá / ẩn dòng ở 3, nhân viên có thêm 3.2 = {} (gỡ trong dòng của mình) -> 3.2 vượt quyền người cấp.
func TestCatsWithinChildOverride(t *testing.T) {
	for _, c := range []struct{ sub, user, msg string }{
		{`{"qs":{"boc":["view","edit"],"^":{"boc":{"3":{"giaNCC":["view"]}}}}}`,
			`{"qs":{"boc":["view"],"^":{"boc":{"3":{"giaNCC":["view"]},"3.2":{}}}}}`, "QS > Bóc tách > Hạng mục 3.2 > "},
		{`{"qs":{"boc":["view","edit"],"^":{"boc":{"3":{"*":["view"]}}}}}`,
			`{"qs":{"boc":["view"],"^":{"boc":{"3":{"*":["view"]},"3.2":{}}}}}`, "QS > Bóc tách > Hạng mục 3.2 > Xem"},
	} {
		f := newFake().company("c1", "").user("a1", "admin", "", "c1").user("m1", "subadmin", "", "c1").user("u2", "staff", "", "c1")
		s := newSvc(f)
		f.grant("c1", "m1", decode(t, c.sub), "a1")
		f.grant("c1", "u2", decode(t, c.user), "a1")
		err := s.CheckUserWithin(context.Background(), subA, "u2")
		if status(err) != 403 || !strings.HasPrefix(err.Error(), msgTargetExceed+c.msg) {
			t.Errorf("%s: %v", c.user, err)
		}
	}
	// không có đặt riêng con: vẫn trong quyền
	f := newFake().company("c1", "").user("a1", "admin", "", "c1").user("m1", "subadmin", "", "c1").user("u2", "staff", "", "c1")
	s := newSvc(f)
	f.grant("c1", "m1", decode(t, `{"qs":{"boc":["view","edit"],"^":{"boc":{"3":{"giaNCC":["view"]}}}}}`), "a1")
	f.grant("c1", "u2", decode(t, `{"qs":{"boc":["view"],"^":{"boc":{"3":{"giaNCC":["view"]},"3.2":{"giaNCC":["view"]}}}}}`), "a1")
	if err := s.CheckUserWithin(context.Background(), subA, "u2"); err != nil {
		t.Errorf("trong quyền: %v", err)
	}
}
