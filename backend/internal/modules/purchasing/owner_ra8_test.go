package purchasing

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// RA8 (TB): danh mục / thư viện công tác / dòng bóc tách đọc tối đa qscore.LIM dòng. Người có luật tự đẩy nguồn của người khác ra
// ngoài lần đọc (tạo đủ 20000 sản phẩm / công tác / dòng của mình) -> dòng của b / c hết bị ẩn. Đọc về đủ LIM -> coi như thiếu bộ
// đọc (đóng).
func TestRA8DayLIM(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	day := func(mk func(i int) *omap.Map) []any {
		out := make([]any, qscore.LIM)
		for i := range out {
			out[i] = mk(i)
		}
		return out
	}

	// danh mục đầy sản phẩm của a: B-1 của b rơi khỏi danh mục
	s, _ := btSvc(&fakeRepo{}, fakeLines{"DA1": {btLine("B-1", "Bồn cầu", "Cái", "NCC X", nil)}})
	s.catalog = fakeCatalog(day(func(i int) *omap.Map {
		return omap.Of("recordId", "r"+strconv.Itoa(i), "ma", "Z-"+strconv.Itoa(i), "nguoiTao", "a")
	}))
	v, err := s.chuGiaOf(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	if hid, err := s.anItem(ctx, v, "DA1", omap.Of("ma", "B-1", "ten", "Bồn cầu", "dvt", "Cái")); err != nil || !hid {
		t.Errorf("danh mục đủ LIM dòng: LỘ giá B-1 của b (ẩn=%v, lỗi=%v)", hid, err)
	}

	// thư viện công tác đầy công tác của a: "Sơn lót" của c rơi khỏi thư viện
	s, _ = btSvc(&fakeRepo{}, fakeLines{"DA1": {btLine("", "Sơn lót", "m2", "NCC C", nil)}})
	s.works = fakeWorks(day(func(i int) *omap.Map {
		return omap.Of("id", "w"+strconv.Itoa(i), "ten", "Rác "+strconv.Itoa(i), "dvt", "m2", "dgnt", 1.0, "nguoiTao", "a")
	}))
	if v, err = s.chuGiaOf(ctx, a); err != nil {
		t.Fatal(err)
	}
	if hid, err := s.anItem(ctx, v, "DA1", omap.Of("ma", "", "ten", "Sơn lót", "dvt", "m2")); err != nil || !hid {
		t.Errorf("thư viện công tác đủ LIM dòng: LỘ giá Sơn lót của c (ẩn=%v, lỗi=%v)", hid, err)
	}

	// dòng bóc tách đủ LIM dòng của a: dòng B-1 của b rơi khỏi lần đọc -> phiếu TT phải ẩn
	repo := ttRepo{fakeRepo: &fakeRepo{}, dxs: []*omap.Map{dxTT("TT-X", "NCC X")},
		dxRows: map[string][]*omap.Map{tblDxTT + "/TT-X": {dotTT("1", 100, 432)}}}
	_, reg := btSvc(repo, fakeLines{"DA1": day(func(int) *omap.Map { return btLine("A-1", "Đèn", "Cái", "NCC X", nil) })})
	r, err := reg.Call(ctx, "getDeXuat", a, "TT-X")
	if err != nil {
		t.Fatal(err)
	}
	if tt := r.(*omap.Map); !tt.Has("an") || tt.Val("total") != 0.0 {
		t.Errorf("dòng bóc tách đủ LIM dòng: LỘ tổng phiếu TT: total=%v", tt.Val("total"))
	}

	// đối chứng: ít hơn LIM dòng -> xét như cũ (dòng A-1 của a không ẩn)
	_, reg = btSvc(repo, fakeLines{"DA1": {btLine("A-1", "Đèn", "Cái", "NCC X", nil)}})
	if r, err = reg.Call(ctx, "getDeXuat", a, "TT-X"); err != nil {
		t.Fatal(err)
	}
	if tt := r.(*omap.Map); tt.Has("an") || tt.Val("total") != 432.0 {
		t.Errorf("dưới LIM, không dòng bị ẩn: không được ẩn: total=%v", tt.Val("total"))
	}
}

// RA8 (TB): dòng mang spId của sản phẩm không còn trong danh mục (đã xoá) -> không tra được người tạo, ẩn (như ctId đã xoá).
func TestRA8SpIdDaXoa(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	s, _ := btSvc(&fakeRepo{}, fakeLines{"DA1": {btLine("A-1", "Đèn", "Cái", "NCC X", nil)}})
	v, err := s.chuGiaOf(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	if !v.an("X-9", "Gạch", "Cái", "", "sp-xoa") {
		t.Error("dòng có spId đã xoá (mã không còn trong danh mục): LỘ giá")
	}
	if v.an("X-9", "Gạch", "Cái", "", "") {
		t.Error("đối chứng: dòng không spId, mã lạ, không công tác: không được ẩn")
	}

	// dòng bóc tách mang spId đã xoá -> phiếu TT cùng dự án ẩn
	repo := ttRepo{fakeRepo: &fakeRepo{}, dxs: []*omap.Map{dxTT("TT-X", "NCC X")},
		dxRows: map[string][]*omap.Map{tblDxTT + "/TT-X": {dotTT("1", 100, 432)}}}
	_, reg := btSvc(repo, fakeLines{"DA1": {btLine("X-9", "Gạch", "Cái", "NCC X", omap.Of("spId", "sp-xoa"))}})
	r, err := reg.Call(ctx, "getDeXuat", a, "TT-X")
	if err != nil {
		t.Fatal(err)
	}
	if tt := r.(*omap.Map); !tt.Has("an") || tt.Val("total") != 0.0 {
		t.Errorf("dòng bóc tách có spId đã xoá: LỘ tổng phiếu TT: total=%v", tt.Val("total"))
	}
}

// RA8: câu 403 khi gửi đơn có dòng không mã bị ẩn giá: gọi theo tên dòng (không còn "giá sản phẩm  nên"); dòng có mã giữ câu cũ.
func TestRA8CauLoiDongKhongMa(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "staff", CT: "ct"}
	s, _ := btSvc(&fakeRepo{}, fakeLines{"DA1": {btLine("A-1", "Đèn", "Cái", "NCC X", nil)}})
	err := s.chanChu(ctx, a, "DA1", []any{omap.Of("ma", "", "ten", "Sơn lót\nghi chú", "dvt", "m2")})
	want := `Bạn chưa được cấp quyền xem giá dòng hàng "Sơn lót" nên không gửi được đơn mua hàng / phiếu đề xuất có dòng này`
	if err == nil || err.Error() != want {
		t.Errorf("dòng không mã: %v", err)
	}
	err = s.chanChu(ctx, a, "DA1", []any{omap.Of("ma", "B-1", "ten", "Bồn cầu", "dvt", "Cái")})
	if err == nil || err.Error() != "Bạn chưa được cấp quyền xem giá sản phẩm B-1 nên không gửi được đơn mua hàng / phiếu đề xuất có sản phẩm này" {
		t.Errorf("dòng có mã phải giữ câu cũ: %v", err)
	}
	if err != nil && strings.Contains(err.Error(), "  ") {
		t.Errorf("câu lỗi thừa dấu cách: %q", err.Error())
	}
}
