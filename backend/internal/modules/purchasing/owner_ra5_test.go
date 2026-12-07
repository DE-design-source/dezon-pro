package purchasing

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// RA5 khac TB1: dòng đơn đã lưu không giữ ctId; người xem (bỏ xem ptDgnt của c) đổi tên dòng bóc tách công tác ct-c, hoặc đổi tên
// một dòng thấy được thành tên cũ -> dòng đơn không còn tra được nguồn trong danh mục / thư viện công tác mà dự án có dòng bị ẩn:
// mơ hồ, phải ẩn. Dự án không có dòng nào bị ẩn, hoặc người không có luật: giữ nguyên.
func TestGiaTheoChuDonDoiTen(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "admin", CT: "ct"}
	rows := []*omap.Map{dongCt("Sơn lót đổi tên", "m2"), dongHang("A-1", "Đèn")}
	fr := &fakeRepo{
		order:  omap.Of("ma_don", "MH-1", "ma_du_an", "DA1", "tong_cong", 432.0),
		orders: []*omap.Map{omap.Of("ma_don", "MH-1", "ma_du_an", "DA1", "nha_cung_cap", "NCC", "so_sp", 2.0, "tong_cong", 432.0)},
	}
	repo := ttRepo{fakeRepo: fr, dons: fr.orders, donRows: map[string][]*omap.Map{"MH-1": rows}}
	an := func(lines fakeLines, coLuat bool) []bool {
		t.Helper()
		s, reg := btSvc(repo, lines)
		if !coLuat {
			s.access = itemAccess{}
		}
		r, err := reg.Call(ctx, "getPurchaseOrders", a, "DA1")
		if err != nil {
			t.Fatal(err)
		}
		var out []bool
		for _, it := range r.([]any)[0].(*omap.Map).Val("items").([]any) {
			out = append(out, it.(*omap.Map).Has("_an"))
		}
		return out
	}
	kiem := func(ten string, lines fakeLines, coLuat bool, want []bool) {
		t.Helper()
		got := an(lines, coLuat)
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("%s dòng %d: ẩn = %v, muốn %v", ten, i, got[i], want[i])
			}
		}
	}
	an1 := btLine("A-1", "Đèn", "Cái", "NCC", nil)
	kiem("tên cũ", fakeLines{"DA1": {btLine("", "Sơn lót đổi tên", "m2", "NCC", omap.Of("ctId", "ct-c")), an1}}, true,
		[]bool{true, false})
	kiem("đổi tên", fakeLines{"DA1": {btLine("", "Tên mới", "m2", "NCC", omap.Of("ctId", "ct-c")), an1}}, true,
		[]bool{true, false})
	kiem("dòng thấy được mang tên cũ", fakeLines{"DA1": {btLine("", "Tên mới", "m2", "NCC", omap.Of("ctId", "ct-c")),
		btLine("", "Sơn lót đổi tên", "m2", "NCC", nil), an1}}, true, []bool{true, false})
	kiem("dự án không có dòng bị ẩn", fakeLines{"DA1": {an1}}, true, []bool{false, false})
	kiem("không có luật", fakeLines{"DA1": {btLine("", "Tên mới", "m2", "NCC", omap.Of("ctId", "ct-c")), an1}}, false,
		[]bool{false, false})
}

// RA5 khac TB2: người xem đổi nhà cung cấp của dòng bị ẩn (B-1 của b) từ "NCC X" sang "NCC Y"; phiếu thanh toán TT-X (chưa có đơn)
// vẫn phải ẩn: dự án có bất kỳ dòng bóc tách bị ẩn -> ẩn mọi phiếu thanh toán của dự án. Dự án không có dòng bị ẩn: giữ nguyên.
func TestGiaTheoChuTTDoiNcc(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "admin", CT: "ct"}
	dots := []*omap.Map{dotTT("1", 100, 432)}
	repo := ttRepo{fakeRepo: &fakeRepo{}, dxs: []*omap.Map{dxTT("TT-X", "NCC X")},
		dxRows: map[string][]*omap.Map{tblDxTT + "/TT-X": dots}}
	for _, c := range []struct {
		ten   string
		lines []any
		want  bool
	}{
		{"B-1 ở NCC X", []any{btLine("B-1", "Bồn cầu", "Cái", "NCC X", nil), btLine("A-1", "Đèn", "Cái", "NCC X", nil)}, true},
		{"B-1 ở NCC Y", []any{btLine("B-1", "Bồn cầu", "Cái", "NCC Y", nil), btLine("A-1", "Đèn", "Cái", "NCC X", nil)}, true},
		{"không dòng bị ẩn", []any{btLine("A-1", "Đèn", "Cái", "NCC X", nil)}, false},
	} {
		_, reg := btSvc(repo, fakeLines{"DA1": c.lines})
		r, err := reg.Call(ctx, "getDeXuat", a, "TT-X")
		if err != nil {
			t.Fatal(err)
		}
		m := r.(*omap.Map)
		if m.Has("an") != c.want || (c.want && m.Val("total") != 0.0) {
			t.Errorf("%s: TT-X = %s", c.ten, jsonOf(t, m))
		}
	}
}

// RA5 khac THẤP: đơn lưu nhà cung cấp khác hoa thường với phiếu thanh toán ("ncc x" / "NCC X") vẫn tính cùng nhà cung cấp.
func TestGiaTheoChuTTNccHoaThuong(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "admin", CT: "ct"}
	repo := ttRepo{fakeRepo: &fakeRepo{},
		dons:    []*omap.Map{omap.Of("ma_don", "MH-1", "nha_cung_cap", "ncc x")},
		donRows: map[string][]*omap.Map{"MH-1": {dongHang("B-1", "Bồn cầu")}},
		dxs: []*omap.Map{dxTT("TT-X", "NCC X"),
			omap.Of("ma_de_xuat", "CK-1", "loai", "ck", "ma_du_an", "DA1", "nha_cung_cap", "ncc z")},
		dxRows: map[string][]*omap.Map{tblDxTT + "/TT-X": {dotTT("1", 100, 432)}, tblDxTT + "/TT-Z": {dotTT("1", 100, 432)},
			tblDxCK + "/CK-1": {dongHang("B-1", "Bồn cầu")}},
	}
	repo.dxs = append(repo.dxs, dxTT("TT-Z", "NCC Z"))
	_, reg := btSvc(repo, fakeLines{})
	for _, ma := range []string{"TT-X", "TT-Z"} {
		r, err := reg.Call(ctx, "getDeXuat", a, ma)
		if err != nil {
			t.Fatal(err)
		}
		if m := r.(*omap.Map); !m.Has("an") {
			t.Errorf("%s: đơn / phiếu chiết khấu cùng nhà cung cấp (khác hoa thường) có dòng bị ẩn -> phải ẩn: %s", ma, jsonOf(t, m))
		}
	}
}
