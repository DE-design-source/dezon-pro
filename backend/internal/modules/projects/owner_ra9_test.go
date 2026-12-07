package projects

import "testing"

// TestRA9MhPayChuaLuu: B chưa lưu kế hoạch thanh toán mà dự án có dòng bị ẩn với A -> A vẫn nhận mhPay chỉ có "_an" liệt kê nhà
// cung cấp đó (giao diện khoá kế hoạch); không có dòng bị ẩn thì không thêm khoá mhPay.
func TestRA9MhPayChuaLuu(t *testing.T) {
	lines := `[{"lineId":"1","maSP":"M1","ncc":"NCC1","soLuong":1,"donGiaVon":1000,"extra":{"spId":"p1"}}]`
	s, _ := owFixSvc(t, owAcc(), lines)
	r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	if g := mustJSON(t, r.Val("mhPay")); g != `{"_an":["NCC1"]}` {
		t.Errorf("chưa lưu kế hoạch: mhPay = %s, muốn {\"_an\":[\"NCC1\"]}", g)
	}
	lines = `[{"lineId":"2","maSP":"M2","ncc":"NCC1","soLuong":1,"donGiaVon":500}]`
	s, _ = owFixSvc(t, owAcc(), lines)
	r, err = s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	if r.Has("mhPay") {
		t.Errorf("không có dòng bị ẩn mà vẫn thêm mhPay: %s", mustJSON(t, r.Val("mhPay")))
	}
}
