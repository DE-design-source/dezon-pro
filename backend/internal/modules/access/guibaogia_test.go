package access

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
)

// Tab QS "Gửi yêu cầu báo giá" (N73): tài khoản / công ty kiểu cũ có Bóc tách thì có tab này; dòng quyền đã lưu phải được tick riêng.
func TestGuiBaoGiaLegacyAlias(t *testing.T) {
	ctx := context.Background()
	f := newFake().company("c1", "boc,sanpham").user("a1", "admin", "", "c1").user("u1", "staff", "boc", "c1").user("u2", "staff", "sanpham", "c1")
	s := newSvc(f)
	can := func(a *actor.Actor, act string) bool {
		t.Helper()
		ok, err := s.Can(ctx, a, "qs", "guibaogia", act)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	staffB := &actor.Actor{UID: "u2", U: "u2", R: "staff", CT: "c1"}
	for _, act := range []string{"view", "create", "edit", "delete"} {
		if !can(staffA, act) || !can(adminA, act) {
			t.Errorf("cách cũ có boc phải được %s", act)
		}
		if can(staffB, act) {
			t.Errorf("cách cũ không có boc mà được %s", act)
		}
	}
	if can(staffA, "export") || can(staffA, "approve") {
		t.Error("tab không có thao tác xuất / duyệt")
	}
	if legacyCompany("chiphi,export").get("qs", "guibaogia") != 0 {
		t.Error("công ty không có boc thì không có tab")
	}
	// dòng riêng chỉ có boc: chưa được tick thì không có
	f.grant("c1", "u1", g("qs.boc:view,create,edit,delete,export"), "s1")
	if can(staffA, "view") {
		t.Error("dòng đã lưu không có guibaogia: phải bị từ chối")
	}
	f.grant("c1", "u1", g("qs.guibaogia:view"), "s1")
	if !can(staffA, "view") || can(staffA, "create") {
		t.Error("tick Xem: chỉ được xem")
	}
}

// Đã bị ẩn giá NCC ở Bóc tách (dòng riêng hoặc trần công ty) thì không được thấy giá nhà cung cấp báo nhờ tab mới: quyền cũ, "*", dòng lưu
// trước khi có tab. Mở lại giá NCC ở Bóc tách thì mục mới tự mở (không chép vào dòng lưu).
func TestGuiBaoGiaGiaTheoBocTach(t *testing.T) {
	ctx := context.Background()
	for name, c := range map[string]struct {
		ceilDeny string
		ownDeny  string
		grants   string
		company  string
		want     bool
	}{
		"dòng riêng, tick từng tab":             {grants: "qs.boc:view;qs.guibaogia:view", ownDeny: "boc.giaNCC:view", want: true},
		"dòng riêng, *":                         {grants: "qs.*:view", ownDeny: "boc.giaNCC:view", want: true},
		"dòng riêng, không còn tab Bóc tách":    {grants: "qs.guibaogia:view", ownDeny: "boc.giaNCC:view", want: true},
		"trần công ty *, nhân viên quyền cũ":    {company: "qs.*:view", ceilDeny: "boc.giaNCC:view", want: true},
		"trần công ty, nhân viên có dòng riêng": {company: "qs.*:view", ceilDeny: "boc.giaNCC:view", grants: "qs.guibaogia:view", want: true},
		"chỉ bỏ Sửa giá NCC":                    {grants: "qs.boc:view,edit;qs.guibaogia:view", ownDeny: "boc.giaNCC:edit"},
		"bỏ mục khác của Bóc tách":              {grants: "qs.boc:view;qs.guibaogia:view", ownDeny: "boc.lnPct:view"},
		"không bỏ gì":                           {grants: "qs.*:view"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFake().company("c1", "").user("u1", "staff", "boc", "c1").user("a1", "admin", "", "c1")
			s := newSvc(f)
			if c.company != "" {
				f.grant("c1", "", gd(c.company, c.ceilDeny), "s1")
			}
			if c.grants != "" {
				f.grant("c1", "u1", gd(c.grants, c.ownDeny), "s1")
			}
			if ok, err := s.Can(ctx, staffA, "qs", "guibaogia", "view"); err != nil || !ok {
				t.Fatalf("phải vào được tab: %v %v", ok, err)
			}
			if got := s.ItemDenied(ctx, staffA, "qs", "guibaogia", "giaNcc", "view"); got != c.want {
				t.Errorf("ẩn giá nhà cung cấp báo = %v, muốn %v", got, c.want)
			}
			// giao diện đọc cùng kết quả từ quyền thực
			if got := strings.Contains(eff(t, s, "u1"), `"guibaogia":{"giaNcc":["view"]}`); got != c.want {
				t.Errorf("quyền thực trả giao diện: %s", eff(t, s, "u1"))
			}
			if c.company != "" && !s.ItemDenied(ctx, adminA, "qs", "guibaogia", "giaNcc", "view") {
				t.Error("trần công ty bỏ giá NCC: admin công ty cũng không thấy")
			}
		})
	}
}

// Giá nhà cung cấp báo: hỏi bằng ItemDenied; còn thấy nó KHÔNG mở lại giá bán lẻ đang ẩn, bỏ nó KHÔNG ẩn giá bán lẻ.
func TestGuiBaoGiaPriceItem(t *testing.T) {
	ctx := context.Background()
	f := newFake().company("c1", "").user("u1", "staff", "boc", "c1")
	s := newSvc(f)
	denied := func() bool { return s.ItemDenied(ctx, staffA, "qs", "guibaogia", "giaNcc", "view") }
	hid := func() bool {
		t.Helper()
		h, err := s.SecureHiddenErr(ctx, staffA, "qs", "giaNCC")
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	if denied() || hid() {
		t.Error("cách cũ: không bị bỏ gì")
	}
	f.grant("c1", "u1", gd("qs.boc:view;qs.guibaogia:view", "boc.giaNCC:view;boc.lnPct:view"), "s1")
	if !hid() || !denied() {
		t.Error("bỏ giá NCC ở boc: nhóm giá bán lẻ vẫn ẩn, và giá nhà cung cấp báo ẩn theo")
	}
	f.grant("c1", "u1", gd("qs.boc:view;qs.guibaogia:view", "guibaogia.giaNcc:view"), "s1")
	if hid() || !denied() {
		t.Error("bỏ giá nhà cung cấp báo: chỉ mục đó bị ẩn")
	}
	f.grant("c1", "u1", gd("qs.guibaogia:view", "guibaogia.giaNcc:view"), "s1")
	if hid() || !denied() {
		t.Error("chỉ có tab Gửi yêu cầu báo giá: chỉ mục đó bị ẩn")
	}
}
