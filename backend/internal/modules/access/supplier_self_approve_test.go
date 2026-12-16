package access

import (
	"context"
	"testing"
)

// selfFake: nccFake + cờ tự duyệt (selfApproveSaver).
type selfFake struct{ *nccFake }

func (f selfFake) SaveSupplierSelfApprove(_ context.Context, ct, uid string, on bool) error {
	f.scope[ct+"|"+uid].Set("tu_duyet_sp", on)
	return nil
}

// SaveSupplierScope: như bảng thật, ghi đè dòng nhưng giữ cột tu_duyet_sp.
func (f selfFake) SaveSupplierScope(ctx context.Context, ct, uid string, all, seller bool, list []string, by, at string) error {
	old := f.scope[ct+"|"+uid]
	if err := f.nccFake.SaveSupplierScope(ctx, ct, uid, all, seller, list, by, at); err != nil || old == nil || !old.Has("tu_duyet_sp") {
		return err
	}
	f.scope[ct+"|"+uid].Set("tu_duyet_sp", old.Val("tu_duyet_sp"))
	return nil
}

type selfApproverT interface {
	SupplierSelfApprove() bool
	SupplierOwns(ncc string) bool
}

// Phiếu IT #114: tài khoản nhà cung cấp mặc định được tự duyệt sản phẩm của NCC đã mở; quản trị tắt / bật qua selfApprove; tài khoản
// không bật cờ nhà cung cấp không có cờ này.
func TestSupplierSelfApprove(t *testing.T) {
	f := newNccFake(newOwnerFake().fakeRepo)
	s := nccSvc(f)
	s.ncc = selfFake{f}
	ctx := context.Background()
	rules := func() selfApproverT {
		ru, err := s.OwnerRules(ctx, staffA, "qs")
		if err != nil {
			t.Fatal(err)
		}
		x, _ := ru.(selfApproverT)
		return x
	}
	r, err := s.SetSupplierAccessFull(ctx, adminA, "u1", false, []any{"Dulux", ""}, true, nil)
	if err != nil || r.Val("selfApprove") != true {
		t.Fatalf("mặc định = %v %v", r, err)
	}
	x := rules()
	if x == nil || !x.SupplierSelfApprove() || !x.SupplierOwns(" dulux ") || x.SupplierOwns("Jotun") || x.SupplierOwns("") {
		t.Fatalf("luật tự duyệt sai: %#v", x)
	}
	if r, err = s.SetSupplierAccessFull(ctx, adminA, "u1", false, []any{"Dulux"}, nil, false); err != nil || r.Val("selfApprove") != false {
		t.Fatalf("tắt = %v %v", r, err)
	}
	if rules().SupplierSelfApprove() {
		t.Error("tắt cờ mà vẫn tự duyệt")
	}
	// không gửi selfApprove: giữ cờ
	if r, _ = s.SetSupplierAccessFull(ctx, adminA, "u1", false, []any{"Dulux"}, nil, nil); r.Val("selfApprove") != false {
		t.Errorf("không giữ cờ: %v", r)
	}
	// bỏ cờ nhà cung cấp: không còn selfApprove, không tự duyệt
	if r, _ = s.SetSupplierAccessFull(ctx, adminA, "u1", false, []any{"Dulux"}, false, true); r.Has("selfApprove") || rules().SupplierSelfApprove() {
		t.Errorf("tài khoản thường có cờ tự duyệt: %v", r)
	}
}
