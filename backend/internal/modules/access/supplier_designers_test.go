package access

import (
	"context"
	"testing"

	apperr "qspro-backend/internal/shared/errors"
)

// TestMyDesigners (phiếu IT #115): chỉ tài khoản nhà cung cấp có supplierAccount = true và lưu được danh sách; sai kiểu -> 400.
func TestMyDesigners(t *testing.T) {
	f := newNccFake(newOwnerFake().fakeRepo)
	s := nccSvc(f)
	ctx := context.Background()
	code := func(err error) int {
		if e, ok := err.(*apperr.AppError); ok {
			return e.Status
		}
		return 0
	}

	r, err := s.MyDesigners(ctx, staffA)
	if err != nil || r.Val("supplierAccount") != false {
		t.Fatalf("chưa bật cờ = %v %v", r, err)
	}
	if _, err := s.SetMyDesigners(ctx, staffA, []any{"KTS A"}, nil); code(err) != 403 {
		t.Fatalf("chưa bật cờ mà lưu được: %v", err)
	}
	if _, err := s.SetMyDesigners(ctx, adminA, nil, nil); code(err) != 403 {
		t.Fatalf("admin lưu được: %v", err)
	}
	if _, err := s.SetMyDesigners(ctx, staffA, "x", nil); code(err) != 400 {
		t.Fatalf("sai kiểu = %v", err)
	}
	if _, err := s.SetSupplierAccess(ctx, adminA, "u1", false, []any{"Dulux"}, true); err != nil {
		t.Fatal(err)
	}
	r, err = s.MyDesigners(ctx, staffA)
	if err != nil || r.Val("supplierAccount") != true {
		t.Fatalf("bật cờ = %v %v", r, err)
	}
	if l, _ := r.Val("suppliers").([]any); len(l) != 1 || l[0] != "Dulux" {
		t.Fatalf("suppliers = %v", r.Val("suppliers"))
	}
	if l := ntkList([]any{" A ", "a", "", "B"}); len(l) != 2 || l[0] != "A" || l[1] != "B" {
		t.Fatalf("ntkList = %v", l)
	}
}
