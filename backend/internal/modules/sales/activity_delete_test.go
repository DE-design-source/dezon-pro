package sales

import (
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Xoá 1 lần chăm sóc: cần quyền Xoá ở tab ghi khách; lần chăm sóc phải thuộc đúng khách; log hệ thống không xoá được;
// hội thoại ghi lại gắn kèm không bị đụng.
func TestXoaChamSoc(t *testing.T) {
	f := newFake()
	s := newSvc(f, "")
	ctx, a := ctxAs("admin", "ct-1")
	l1, _ := s.CreateLead(ctx, a, omap.Of("name", "A"))
	l2, _ := s.CreateLead(ctx, a, omap.Of("name", "B"))
	id1, id2 := l1.(*omap.Map).Val("id").(float64), l2.(*omap.Map).Val("id").(float64)
	add := func(lead float64, body *omap.Map) float64 {
		t.Helper()
		r, err := s.AddActivity(ctx, a, lead, withNext(body))
		if err != nil {
			t.Fatal(err)
		}
		return jsval.ToNumber(r.(*omap.Map).Val("id"))
	}
	keep := add(id1, omap.Of("type", "call", "title", "Gọi lần 1"))
	del := add(id1, omap.Of("type", "note", "title", "Ghi nhầm"))
	sys1 := add(id1, omap.Of("type", "note", "title", "Chuyển giai đoạn: Tư vấn"))
	sys2 := add(id1, omap.Of("type", "call", "title", "Tự ghi", "by", "Hệ thống"))
	other := add(id2, omap.Of("type", "call", "title", "Của khách B"))
	recs := map[float64]*omap.Map{1: omap.Of("id", 1.0, "khach_hang_id", id1, "cham_soc_id", del)}
	f.recs = recs

	// thiếu quyền Xoá (có Thêm / Sửa) -> 403, không xoá
	s.access = legacyAccess{grant: omap.Of("kinhdoanh", omap.Of("pipeline", []any{"view", "create", "edit"}))}
	sctx, sa := ctxAs("user", "ct-1")
	if _, err := s.DeleteActivity(sctx, sa, id1, del); status(err) != 403 {
		t.Errorf("thiếu quyền Xoá phải 403: %v", err)
	}
	// quyền Xoá ở bảng con Dự án (tab ghi khách) là đủ, như xoá task
	s.access = legacyAccess{grant: omap.Of("kinhdoanh", omap.Of("design-board", []any{"view", "delete"}))}
	if _, err := s.DeleteActivity(sctx, sa, id1, 999); status(err) != 404 {
		t.Errorf("lần chăm sóc không có phải 404: %v", err)
	}
	s.access = legacyAccess{}

	if _, err := s.DeleteActivity(ctx, a, id1, other); status(err) != 404 || err.Error() != "Không tìm thấy lần chăm sóc" {
		t.Errorf("lần chăm sóc của khách khác phải 404: %v", err)
	}
	if _, err := s.DeleteActivity(ctx, a, 99, del); status(err) != 404 {
		t.Errorf("khách không có phải 404: %v", err)
	}
	for _, x := range []float64{sys1, sys2} {
		if _, err := s.DeleteActivity(ctx, a, id1, x); status(err) != 400 || err.Error() != msgSysActivity {
			t.Errorf("log hệ thống %v phải 400: %v", x, err)
		}
	}
	if len(f.acts) != 5 {
		t.Fatalf("chưa xoá gì mà còn %d dòng", len(f.acts))
	}

	r, err := s.DeleteActivity(ctx, a, id1, del)
	if err != nil || mustJSON(t, r) != `{"ok":true,"deleted":true,"id":`+jsval.NumberToString(del)+`}` {
		t.Fatalf("xoá: %v %v", r, err)
	}
	if g, _ := f.GetActivity(ctx, del); g != nil {
		t.Error("lần chăm sóc vẫn còn")
	}
	if g, _ := f.GetActivity(ctx, keep); g == nil {
		t.Error("xoá nhầm lần chăm sóc khác")
	}
	if recs[1] == nil || recs[1].Val("cham_soc_id") != del {
		t.Error("hội thoại gắn kèm bị đụng")
	}
	if _, err := s.DeleteActivity(ctx, a, id1, del); status(err) != 404 {
		t.Errorf("xoá lần 2 phải 404: %v", err)
	}
}

// Khách ngoài phạm vi (N25): xoá lần chăm sóc báo như khách không có, không xoá gì.
func TestXoaChamSocPhamVi(t *testing.T) {
	s, f := scopeSvc(t) // 5 khách, id 1..5
	f.setScope(uStaff, 2)
	staff := act(uStaff, "staff")
	admin := act(uAdmin, "admin")
	r3, err := s.AddActivity(scopeCtx(), admin, 3, withNext(omap.Of("type", "call", "title", "x")))
	if err != nil {
		t.Fatal(err)
	}
	a3 := jsval.ToNumber(r3.(*omap.Map).Val("id"))
	if _, err := s.DeleteActivity(scopeCtx(), staff, 3, a3); status(err) != 404 {
		t.Errorf("khách ngoài phạm vi phải 404: %v", err)
	}
	// lần chăm sóc của khách 3 gửi kèm id khách 2 (trong phạm vi) -> 404
	if _, err := s.DeleteActivity(scopeCtx(), staff, 2, a3); status(err) != 404 {
		t.Errorf("lần chăm sóc không thuộc khách 2 phải 404: %v", err)
	}
	if len(f.acts) != 1 {
		t.Fatalf("bị xoá: %d", len(f.acts))
	}
	r2, _ := s.AddActivity(scopeCtx(), staff, 2, withNext(omap.Of("type", "call", "title", "y")))
	if _, err := s.DeleteActivity(scopeCtx(), staff, 2, jsval.ToNumber(r2.(*omap.Map).Val("id"))); err != nil {
		t.Errorf("xoá lần chăm sóc khách 2: %v", err)
	}
}
