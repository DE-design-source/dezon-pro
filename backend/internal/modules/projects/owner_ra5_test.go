package projects

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Rà đợt 5: chỗ cắt số dựa vào danh mục / dòng bóc tách hiện tại mà người xem tự sửa được.

// TestRA5DecoyHist: dòng bản chụp L3 (mã MX, tên "Khác") mơ hồ giữa b và c nên bị ẩn; thêm một sản phẩm mồi MX "Khác" (chủ nv1,
// chính người xem) vào danh mục không được làm dòng hết ẩn (mã nhiều chủ -> hợp mọi chủ, đóng).
func TestRA5DecoyHist(t *testing.T) {
	line3 := func(s *Service) *omap.Map {
		for _, x := range jsval.AsArray(jsval.AsMap(jsval.AsMap(histRead(t, s)[0]).Val("snap")).Val("lines")) {
			if m := jsval.AsMap(x); jsval.S(m.Val("lineId")) == "3" {
				return m
			}
		}
		t.Fatal("không thấy dòng 3")
		return nil
	}
	s, _ := owSvc(t, owAcc())
	if l := line3(s); l.Val("donGiaVon") != 0.0 {
		t.Fatalf("trước phải ẩn: %s", mustJSON(t, l))
	}
	s2, _ := owSvc(t, owAcc())
	cat := s2.catalog.(*stubCatalog)
	cat.products = append(cat.products, omap.Of("recordId", "p9", "ma", "MX", "ten", "Khác", "nguoiTao", "nv1"))
	if l := line3(s2); l.Val("donGiaVon") != 0.0 || l.Val("donGiaBan") != 0.0 {
		t.Errorf("LỘ số bản chụp sau khi thêm sản phẩm mồi: %s", mustJSON(t, l))
	}
	// spId trỏ đúng một sản phẩm còn tồn tại vẫn chắc chủ dù mã có nhiều chủ; spId không còn -> theo mã (hợp mọi chủ)
	v := &chuView{byID: map[string]string{"p4": "c"}, idCode: map[string]string{"p4": "mx"}, byCode: map[string][]*omap.Map{"mx": {omap.Of("nguoiTao", "b"), omap.Of("nguoiTao", "c")}}}
	if os, _ := v.lineOwners(omap.Of("maSP", "MX", "extra", omap.Of("spId", "p4"))); mustJSON(t, ownerUsers(os)) != `["c"]` {
		t.Errorf("spId p4 phải chắc chủ c: %v", os)
	}
	if os, _ := v.lineOwners(omap.Of("maSP", "MX", "ten", "X2", "extra", omap.Of("spId", "p0"))); mustJSON(t, ownerUsers(os)) != `["b","c"]` {
		t.Errorf("spId không còn phải lấy hợp các chủ: %v", os)
	}
}

// TestRA5KMhPayDoiNcc: A đổi ncc của dòng bị ẩn (spId p1) từ NCC1 sang NCC2 -> kế hoạch thanh toán NCC1 (lập khi NCC1 còn dòng đó)
// không được lộ: dự án có dòng bị ẩn theo người tạo thì mọi nhà cung cấp trong mhPay bị cắt.
func TestRA5KMhPayDoiNcc(t *testing.T) {
	pay := `{"NCC1":[{"pct":50,"tien":900},{"pct":50,"tien":900}],"NCC3":[{"pct":100,"tien":50}]}`
	want := `{"NCC1":[{"pct":0,"tien":0},{"pct":0,"tien":0}],"NCC3":[{"pct":0,"tien":0}],"_an":["NCC1","NCC3"]}`
	for _, ncc := range []string{"NCC1", "NCC2"} {
		if ncc == "NCC2" { // NCC2 có dòng nhưng chưa lưu kế hoạch: cũng vào "_an" (RA8, mhPayCut)
			want = strings.Replace(want, `"NCC3"]`, `"NCC3","NCC2"]`, 1)
		}
		lines := `[{"lineId":"1","maSP":"M1","ncc":"` + ncc + `","soLuong":1,"donGiaVon":1000,"extra":{"spId":"p1"}}]`
		s, _ := owFixSvc(t, owAcc(), lines, "mhPay", pay)
		r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
		if err != nil {
			t.Fatal(err)
		}
		if g := mustJSON(t, r.Val("mhPay")); g != want {
			t.Errorf("dòng p1 ở %s: mhPay = %s, muốn %s", ncc, g, want)
		}
	}
	// không có dòng nào bị ẩn (dòng của c): giữ nguyên
	lines := `[{"lineId":"2","maSP":"M2","ncc":"NCC1","soLuong":1,"donGiaVon":500}]`
	s, _ := owFixSvc(t, owAcc(), lines, "mhPay", pay)
	r, err := s.GetProjDataFor(kdCtx(), kdStaff(), "DA")
	if err != nil {
		t.Fatal(err)
	}
	if g := mustJSON(t, r.Val("mhPay")); g != pay || strings.Contains(g, "_an") {
		t.Errorf("không có dòng bị ẩn phải giữ nguyên: %s", g)
	}
}
