package takeoff

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func snap(id, nhom, ma, ten string) *omap.Map {
	return omap.Of("lineId", id, "nhom", nhom, "maSP", ma, "ten", ten, "dvt", "Cái")
}

// hideCost: phần ẩn dòng, ẩn giá của các luật.
func hideCost(rules []contracts.SnapshotRule) string {
	out := [][2]bool{}
	for _, r := range rules {
		out = append(out, [2]bool{r.Hidden, r.NoCost})
	}
	return strings.NewReplacer("[[", "[{", "]]", "}]", "] [", "} {").Replace(fmt.Sprint(out))
}

// Hạng mục: ẩn dòng và ẩn giá NCC trên bản chụp đúng như bảng Bóc tách.
func TestSnapshotRulesHangMuc(t *testing.T) {
	ctx, a := context.Background(), catActor()
	lines := []*omap.Map{snap("7", "3.2.6.1", "M7", "Đèn"), snap("8", "3.1.1", "M8", "Gạch"), snap("9", "4", "M9", "Sơn")}
	for name, c := range map[string]struct {
		extra string
		want  string
	}{
		"không đặt hạng mục":          {"", "[]"},
		"ẩn dòng 3.2, ẩn giá NCC 3.1": {"," + catCats, "[{true true} {false true} {false false}]"},
		"chỉ bỏ giá NCC ở Bóc tách":   {`,"^":{"boc":{"3.1":{"giaNCC":["view"]}}}`, "[{false false} {false true} {false false}]"},
		"chỉ bỏ sửa giá NCC":          {`,"^":{"boc":{"3.1":{"giaNCC":["edit"]}}}`, "[{false false} {false false} {false false}]"},
		"Bóc tách ẩn, Mua hàng thấy":  {`,"muahang":["view"],` + catCats, "[{false false} {false true} {false false}]"},
		"chỉ ẩn dòng ở Bóc tách":      {`,"^":{"boc":{"3.2":{"*":["view"]}}}`, "[{false false} {false false} {false false}]"},
	} {
		s, _ := catSvc(t, legacyAccess{grant: catGrant(t, c.extra)}, catRow8)
		r, err := s.SnapshotRules(ctx, a, lines)
		if got := hideCost(r); err != nil || got != c.want {
			t.Errorf("%s: %s %v, muốn %s", name, got, err, c.want)
		}
	}
	// không có tab nào có bảng dòng, chỉ có Gửi yêu cầu báo giá: chỉ hạng mục bị bỏ đích danh mới ẩn
	only, err := omap.DecodeString(`{"qs":{"guibaogia":["view"],` + catCats + `}}`)
	if err != nil {
		t.Fatal(err)
	}
	sg, _ := catSvc(t, legacyAccess{grant: jsval.AsMap(only)}, catRow8)
	if r, err := sg.SnapshotRules(ctx, a, lines); err != nil || hideCost(r) != "[{true true} {false true} {false false}]" {
		t.Errorf("chỉ có tab Gửi yêu cầu báo giá: %v %v", r, err)
	}
	s, _ := catSvc(t, catErrAccess{legacyAccess{grant: catGrant(t, "")}}, catRow8)
	if _, err := s.SnapshotRules(ctx, a, lines); !errors.Is(err, errCatRead) {
		t.Errorf("lỗi đọc quyền phải trả nguyên: %v", err)
	}
}

// Blank đúng bằng các ô GetLinesFor đặt rỗng ở hạng mục của dòng.
func TestSnapshotRulesOTrong(t *testing.T) {
	ctx, a := context.Background(), catActor()
	const hide = `{"maSP":["view"],"moTa":["view"],"hinhAnh":["view"],"soLuong":["view"],"thanhTien":["view"],"lnVnd":["view"]}`
	lines := []*omap.Map{snap("7", "3.2", "M7", "Đèn"), snap("8", "3.1.1", "M8", "Gạch")}
	for name, c := range map[string]struct {
		extra string
		want  []string // khoá chữ và số lượng bị để trống ở dòng 8
	}{
		"không đặt hạng mục":             {"", nil},
		"bỏ ở mọi tab có dòng":           {`,"^":{"boc":{"3.1":` + hide + `},"export":{"3.1":` + hide + `}}`, []string{"maSP", "moTa", "hinhAnh", "soLuong"}},
		"Xuất báo giá còn thấy":          {`,"^":{"boc":{"3.1":` + hide + `}}`, nil},
		"chỉ bỏ sửa":                     {`,"^":{"boc":{"3.1":{"maSP":["edit"]}},"export":{"3.1":{"maSP":["edit"]}}}`, nil},
		"số lượng còn suy ra thành tiền": {`,"^":{"boc":{"3.1":{"soLuong":["view"]}},"export":{"3.1":{"soLuong":["view"]}}}`, nil},
	} {
		s, _ := catSvc(t, legacyAccess{grant: catGrant(t, c.extra)}, catRow8)
		r, err := s.SnapshotRules(ctx, a, lines)
		if err != nil {
			t.Fatal(err)
		}
		seen, err := s.GetLinesFor(ctx, a, "DA")
		if err != nil {
			t.Fatal(err)
		}
		if r == nil {
			r = make([]contracts.SnapshotRule, 2)
		}
		l8 := lineByID(seen, "8")
		if l8 == nil {
			t.Fatalf("%s: thiếu dòng 8", name)
		}
		for _, k := range []string{"maSP", "moTa", "hinhAnh", "soLuong", "khuVuc", "dvt"} {
			got := slices.Contains(r[1].Blank, k)
			if got != slices.Contains(c.want, k) || slices.Contains(r[0].Blank, k) {
				t.Errorf("%s: %s trống = %v (dòng 7: %v)", name, k, got, r[0].Blank)
			}
			if empty := jsval.Str(l8.Val(k)) == "" || l8.Val(k) == 0.0; got && !empty {
				t.Errorf("%s: %s bị ẩn ở bản chụp mà bảng Bóc tách vẫn trả %v", name, k, l8.Val(k))
			}
		}
	}
	only, err := omap.DecodeString(`{"qs":{"guibaogia":["view"],"^":{"boc":{"3.1":{"maSP":["view"]}}}}}`)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := catSvc(t, legacyAccess{grant: jsval.AsMap(only)}, catRow8)
	if r, err := s.SnapshotRules(ctx, a, lines); err != nil || len(r) != 2 || r[1].Hidden || !slices.Equal(r[1].Blank, []string{"maSP"}) || len(r[0].Blank) != 0 {
		t.Errorf("chỉ có tab Gửi yêu cầu báo giá: %v %v", r, err)
	}
}

// Đơn giá bán ẩn theo chủ (NoSale) phải khớp với donGia mà GetLinesFor đặt 0 trên chính dòng đó.
func TestSnapshotRulesGiaBan(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	const row = `[{"id":7,"ma_du_an":"DA","nhom":"3","ma_sp":"M5","ten_sp":"Ống","so_luong":1,"gia_ban_le":100,"gia_ban":120,"don_gia":120,"thanh_tien":120}]`
	const rowCt = `[{"id":7,"ma_du_an":"DA","nhom":"3","ma_sp":"","ten_sp":"Tủ","so_luong":1,"gia_ban_le":100,"gia_ban":120,"don_gia":120,"thanh_tien":120,"extra":{"ctId":"c1"}}]`
	for _, c := range []struct {
		name         string
		rules        contracts.OwnerRules
		row          string
		line         *omap.Map
		cost, noSale bool
	}{
		{"thương hiệu ẩn giá", nccOpen("th-a"), row, snap("7", "3", "M5", "Ống"), true, true},
		{"thương hiệu có giá", nccOpen("th-a", "th-b"), row, snap("7", "3", "M5", "Ống"), false, false},
		{"công tác bỏ đơn giá", fakeOwner{"dung": "ptDg:view"}, rowCt, snap("7", "3", "", "Tủ"), false, true},
		{"công tác bỏ giá nhà thầu", fakeOwner{"dung": "ptDgnt:view"}, rowCt, snap("7", "3", "", "Tủ"), true, false},
	} {
		s, f := nccSvc(t, nccOpen(), c.row)
		s.access = nccAccess{itemAccess: itemAccess{tabs: "*"}, rules: c.rules}
		cur, err := omap.DecodeString(c.row)
		if err != nil {
			t.Fatal(err)
		}
		f.ret.Set("FindLines", cur)
		r, err := s.SnapshotRules(ctx, a, []*omap.Map{c.line})
		if err != nil || len(r) != 1 || r[0].NoCost != c.cost || r[0].NoSale != c.noSale {
			t.Errorf("%s: %+v %v", c.name, r, err)
			continue
		}
		lines, err := s.GetLinesFor(ctx, a, "DA")
		if err != nil || len(lines) != 1 {
			t.Fatalf("%s: %v %v", c.name, lines, err)
		}
		if got := jsval.Num0(jsval.AsMap(lines[0]).Val("donGia")) == 0; got != c.noSale {
			t.Errorf("%s: Bóc tách ẩn giá bán = %v, bản chụp = %v", c.name, got, c.noSale)
		}
	}
}

// Thương hiệu / người tạo: giá ẩn theo sản phẩm nguồn như dòng bóc tách; không tìm được nguồn thì hỏi dòng gốc, dòng gốc đã mất -> ẩn.
func TestSnapshotRulesThuongHieu(t *testing.T) {
	ctx, a := context.Background(), scopeActor()
	for _, c := range []struct {
		name  string
		rules contracts.OwnerRules
		line  *omap.Map
		cur   string // dòng gốc FindLines trả
		want  bool
	}{
		{"thương hiệu ẩn giá", nccOpen("th-a"), snap("7", "3", "M5", "Ống"), "[]", true},
		{"thương hiệu có giá, dòng gốc đã xoá", nccOpen("th-a", "th-b"), snap("7", "3", "M5", "Ống"), "[]", false},
		{"sản phẩm của chính người xem", nccOpen(), snap("7", "3", "m3 ", "Tủ"), "[]", false},
		{"người tạo bị bỏ giá", fakeOwner{"binh": "gia_ban_le:view"}, snap("7", "3", "M5", "Ống"), "[]", true},
		{"dòng tự nhập còn trong dự án", nccOpen(), snap("7", "3", "ZZ", "Tự nhập"), `[{"id":7,"ma_sp":"ZZ","ten_sp":"Tự nhập"}]`, false},
		{"sản phẩm nguồn đã xoá khỏi danh mục", nccOpen(), snap("7", "3", "ZZ", "Đèn"), `[{"id":7,"ma_sp":"ZZ","ten_sp":"Đèn","extra":{"spId":"99"}}]`, true},
		{"mã còn thấy giá nhưng sản phẩm nguồn đã xoá", nccOpen(), snap("7", "3", "M3", "Tủ"), `[{"id":7,"ma_sp":"M3","ten_sp":"Tủ","extra":{"spId":"99"}}]`, true},
		{"mã còn thấy giá, dòng gốc cùng sản phẩm", nccOpen(), snap("7", "3", "M3", "Tủ"), `[{"id":7,"ma_sp":"M3","ten_sp":"Tủ","extra":{"spId":"3"}}]`, false},
		{"mã còn thấy giá, công tác nguồn bị ẩn giá", fakeOwner{"dung": "ptDgnt:view ptDg:view"}, snap("7", "3", "M3", "Tủ"), `[{"id":7,"ma_sp":"M3","ten_sp":"Tủ","extra":{"ctId":"c1"}}]`, true},
		{"không rõ nguồn, dòng gốc đã xoá", nccOpen(), snap("7", "3", "ZZ", "Đèn"), "[]", true},
		{"không rõ nguồn, dòng gốc đã đổi mã", nccOpen(), snap("7", "3", "ZZ", "Đèn"), `[{"id":7,"ma_sp":"YY","ten_sp":"Đèn"}]`, true},
		{"nhà cung cấp thêm, mã có trong danh mục, thương hiệu ẩn giá", nccOpen("th-a"), snap("", "", "M5", "Ống"), "[]", true},
		{"nhà cung cấp thêm, mã có trong danh mục, có giá", nccOpen("th-a", "th-b"), snap("", "", "M5", "Ống"), "[]", false},
		{"nhà cung cấp thêm, mã lạ, thương hiệu ẩn giá", nccOpen("th-a"), snap("", "", "ZZ", "Đèn").Set("thuongHieu", "TH-B"), "[]", true},
		{"nhà cung cấp thêm, mã lạ, thương hiệu có giá", nccOpen("th-a"), snap("", "", "ZZ", "Đèn").Set("thuongHieu", "TH-A"), "[]", false},
		{"nhà cung cấp thêm, không mã không thương hiệu", nccOpen("th-a"), snap("", "", "", "Đèn"), "[]", true},
	} {
		s, f := nccSvc(t, nccOpen(), lineRow)
		s.access = nccAccess{itemAccess: itemAccess{tabs: "*"}, rules: c.rules}
		cur, err := omap.DecodeString(c.cur)
		if err != nil {
			t.Fatal(err)
		}
		f.ret.Set("FindLines", cur)
		r, err := s.SnapshotRules(ctx, a, []*omap.Map{c.line})
		if err != nil || len(r) != 1 || r[0].Hidden || r[0].NoCost != c.want {
			t.Errorf("%s: %v %v, muốn ẩn giá = %v", c.name, r, err, c.want)
		}
	}
	s, f := nccSvc(t, nccOpen(), lineRow)
	f.errs = omap.Of("FindLines", "mất kết nối")
	if _, err := s.SnapshotRules(ctx, a, []*omap.Map{snap("7", "3", "ZZ", "Đèn")}); err == nil {
		t.Error("đọc dòng gốc lỗi mà vẫn trả kết quả")
	}
}
