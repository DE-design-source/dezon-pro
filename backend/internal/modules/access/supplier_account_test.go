package access

import (
	"context"
	"testing"
)

// TestSupplierAccount: cờ tài khoản nhà cung cấp (migration 0084): lưu / giữ khi không gửi / 400 sai kiểu; HidesRow chỉ bỏ dòng
// của nhà cung cấp chưa mở, không do người xem tạo, và chỉ khi bật cờ; Me có supplierAccount: true.
func TestSupplierAccount(t *testing.T) {
	f := newNccFake(newOwnerFake().fakeRepo)
	s := nccSvc(f)
	ctx := context.Background()
	hides := func() rowHiderT {
		ru, err := s.OwnerRules(ctx, staffA, "qs")
		if err != nil {
			t.Fatal(err)
		}
		h, _ := ru.(rowHiderT)
		return h
	}

	if _, err := s.SetSupplierAccess(ctx, adminA, "u1", false, []any{"Dulux"}, nil); err != nil {
		t.Fatal(err)
	}
	if h := hides(); h == nil || h.HidesRow(sp("khac", "Jotun")) {
		t.Fatal("chưa bật cờ mà vẫn bỏ dòng")
	}

	r, err := s.SetSupplierAccess(ctx, adminA, "u1", false, []any{"Dulux"}, true)
	if err != nil || r.Val("supplierAccount") != true {
		t.Fatalf("bật cờ = %v %v", r, err)
	}
	h := hides()
	for _, c := range []struct {
		key  string
		want bool
	}{
		{sp("khac", "Jotun"), true},    // NCC chưa mở, người khác tạo: bỏ
		{sp("khac", " dulux "), false}, // NCC đã mở
		{sp("NV", "Jotun"), false},     // chính người xem tạo
		{sp("", "Jotun"), true},        // dòng bóc tách của NCC chưa mở
		{"khac", false},                // không phải sản phẩm
	} {
		if got := h.HidesRow(c.key); got != c.want {
			t.Errorf("HidesRow(%q) = %v", c.key, got)
		}
	}
	if m, err := s.Me(ctx, staffA); err != nil || m.Val("supplierAccount") != true {
		t.Errorf("Me = %v %v", m, err)
	}

	// không gửi supplierAccount: giữ cờ đang lưu
	if r, err := s.SetSupplierAccess(ctx, adminA, "u1", false, []any{"Dulux", "Jotun"}, nil); err != nil || r.Val("supplierAccount") != true {
		t.Errorf("giữ cờ = %v %v", r, err)
	}
	if _, err := s.SetSupplierAccess(ctx, adminA, "u1", false, nil, "co"); status(err) != 400 {
		t.Errorf("supplierAccount sai kiểu: %v", err)
	}
	if _, err := s.SetSupplierAccess(ctx, adminA, "u1", false, nil, false); err != nil {
		t.Fatal(err)
	}
	if m, _ := s.Me(ctx, staffA); m.Has("supplierAccount") {
		t.Error("tắt cờ mà Me vẫn có supplierAccount")
	}
}

type rowHiderT interface{ HidesRow(owner string) bool }

// SupplierAccount chỉ bật theo cờ: nhân viên có giới hạn giá nhưng không bật cờ không phải tài khoản nhà cung cấp.
func TestSupplierAccountCo(t *testing.T) {
	f := newNccFake(newOwnerFake().fakeRepo)
	s := nccSvc(f)
	for _, seller := range []bool{false, true} {
		if _, err := s.SetSupplierAccess(context.Background(), adminA, "u1", false, []any{"Dulux"}, seller); err != nil {
			t.Fatal(err)
		}
		ru, err := s.OwnerRules(context.Background(), staffA, "qs")
		if err != nil {
			t.Fatal(err)
		}
		if x, ok := ru.(interface{ SupplierAccount() bool }); !ok || x.SupplierAccount() != seller {
			t.Errorf("cờ %v: SupplierAccount sai (cài = %v)", seller, ok)
		}
	}
}
