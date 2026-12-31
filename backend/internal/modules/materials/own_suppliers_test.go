package materials

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

func ownSupRow(ct, th, ncc any) *omap.Map {
	return omap.Of("thuong_hieu", th, "nha_cung_cap", ncc, "cong_ty_id", ct)
}

// N68: danh sách Ghi danh = tab Nhà cung cấp của công ty: thương hiệu của sản phẩm (không lấy nha_cung_cap); không lẫn kho Dezon chia sẻ.
func TestOwnSupplierNamesOf(t *testing.T) {
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: "A1", Role: "admin", CongTyID: "c1"})
	cases := []struct {
		name string
		rows []*omap.Map
		want []string
	}{
		{"thương hiệu được lấy, không lấy nhà cung cấp (Meanwell / Kim Quang)",
			[]*omap.Map{ownSupRow("c1", "Meanwell", "Công ty TNHH Thiết bị điện Kim Quang")},
			[]string{"Meanwell"}},
		{"thương hiệu trống / khoảng trắng / thiếu khoá thì bỏ, không lấy nha_cung_cap (tab Nhà cung cấp cũng bỏ)",
			[]*omap.Map{ownSupRow("c1", "", "Công ty TNHH Thiết bị điện Kim Quang"), ownSupRow("c1", "   ", "Minh Long"),
				omap.Of("nha_cung_cap", "Bảo Tín", "cong_ty_id", "c1")},
			[]string{}},
		{"cả hai trống thì bỏ",
			[]*omap.Map{ownSupRow("c1", "", ""), ownSupRow("c1", nil, nil), ownSupRow("c1", "  ", "\t")},
			[]string{}},
		{"trùng hoa thường + khoảng trắng gộp một, giữ cách viết gặp trước, gọn khoảng trắng",
			[]*omap.Map{ownSupRow("c1", "  Hùng   Phát ", "X"), ownSupRow("c1", "HÙNG PHÁT", "Y"),
				ownSupRow("c1", "hùng phát", ""), ownSupRow("c1", "Meanwell", ""), ownSupRow("c1", "MEANWELL", "")},
			[]string{"Hùng Phát", "Meanwell"}},
		{"dòng công ty khác / kho Dezon chia sẻ bị bỏ",
			[]*omap.Map{ownSupRow("dz", "Schneider Electric", "Kim Quang"), ownSupRow("c2", "", "Toto VN"),
				ownSupRow("c1", "Panasonic", ""), ownSupRow("", "Rỗng công ty", "")},
			[]string{"Panasonic"}},
		{"xếp A-Z tiếng Việt (Á sau A trước B, Đ sau D)",
			[]*omap.Map{ownSupRow("c1", "Đại Phát", ""), ownSupRow("c1", "Duy Tân", ""), ownSupRow("c1", "Bảo Tín", ""),
				ownSupRow("c1", "Ánh Dương", ""), ownSupRow("c1", "An Bình", "")},
			[]string{"An Bình", "Ánh Dương", "Bảo Tín", "Duy Tân", "Đại Phát"}},
		{"không có dòng", nil, []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ownSupplierNamesOf(ctx, tc.rows, nil)
			if got == nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}

// Không có công ty trong ctx -> rỗng (không đọc kho).
func TestOwnSupplierNamesNoCompany(t *testing.T) {
	s := &Service{}
	for name, ctx := range map[string]context.Context{
		"ctx trống":       context.Background(),
		"super không xem": tenant.With(context.Background(), tenant.Ctx{UID: "S", Role: "super"}),
	} {
		got, err := s.OwnSupplierNames(ctx)
		if err != nil || got == nil || len(got) != 0 {
			t.Fatalf("%s: got %#v, %v", name, got, err)
		}
	}
}

// ownSupRepo: c1 đăng nhập, công ty chính main (rỗng = không có); own = sản phẩm của c1 (đọc có lọc công ty), dz = kho chung của main
// (đọc NoScope lọc cong_ty_id). noScope ghi lại các lần đọc NoScope để kiểm không đọc kho Dezon.
func ownSupRepo(main string, own, dz []*omap.Map, noScope *[]string) *pcRepo {
	return ownSupRepoDung(main, own, dz, noScope, true)
}

// ownSupRepoDung: như ownSupRepo; dung = cờ dung_sp_dezon của công ty đang đăng nhập (spChungID đọc cong_ty theo id).
func ownSupRepoDung(main string, own, dz []*omap.Map, noScope *[]string, dung bool) *pcRepo {
	return &pcRepo{sel: func(table, filter string, ns bool) []*omap.Map {
		if ns && noScope != nil && !(table == "cong_ty" && strings.HasPrefix(filter, "id=eq.")) {
			*noScope = append(*noScope, table+" "+filter)
		}
		switch {
		case table == "cong_ty" && strings.HasPrefix(filter, "id=eq.") && ns:
			return []*omap.Map{omap.Of("id", strings.TrimPrefix(filter, "id=eq."), "dung_sp_dezon", dung)}
		case table == "cong_ty" && filter == "la_cong_ty_chinh=is.true" && ns:
			if main == "" {
				return nil
			}
			return []*omap.Map{omap.Of("id", main)}
		case table == "db_san_pham" && ns && filter == "cong_ty_id=eq."+main:
			return dz
		case table == "db_san_pham" && !ns && filter == "":
			return own
		}
		return nil
	}}
}

func ownSupSvc(r Repository, sh contracts.DezonShareReader) *Service {
	s, _ := newSvc(r, nil)
	s.share = sh
	return s
}

// N68 (b): dòng kho Dezon được chỉ định cho tài khoản (OwnProductOf) cho thương hiệu, trống thì nhà cung cấp; dòng của nhà phân phối
// khác bị bỏ; tên nhà phân phối trong OwnNcc không tự vào danh sách; gộp với (a), bỏ trùng hoa thường / khoảng trắng.
func TestOwnSupplierNamesDezon(t *testing.T) {
	dz := []*omap.Map{
		ownSupRow("dz", "Meanwell", "Kim Quang"),
		ownSupRow("dz", "", "Kim Quang"),
		ownSupRow("dz", "   ", " kim  QUANG "),
		ownSupRow("dz", nil, "Kim Quang"),
		ownSupRow("dz", "Schneider Electric", "Minh Long"),
		ownSupRow("dz", "", "Bảo Tín"),
		ownSupRow("dz", "Meanwell", ""),
	}
	own := []*omap.Map{ownSupRow("c1", "Panasonic", "Kim Quang")}
	cases := []struct {
		name string
		sh   *contracts.DezonShare
		want []string
	}{
		{"chỉ định Kim Quang, mọi thương hiệu",
			&contracts.DezonShare{MainID: "dz", OwnNcc: []string{"Kim Quang"}},
			[]string{"Kim Quang", "Meanwell", "Panasonic"}},
		{"chỉ định viết khác hoa thường / khoảng trắng vẫn khớp",
			&contracts.DezonShare{MainID: "dz", OwnNcc: []string{"  kim quang"}},
			[]string{"Kim Quang", "Meanwell", "Panasonic"}},
		{"giới hạn thương hiệu (OwnNccBrands): chỉ giữ thương hiệu trong giới hạn, dòng không thương hiệu bị bỏ",
			&contracts.DezonShare{MainID: "dz", OwnNcc: []string{"Kim Quang"}, OwnNccBrands: map[string][]string{"KIM QUANG": {" meanwell "}}},
			[]string{"Meanwell", "Panasonic"}},
		{"giới hạn thương hiệu không có dòng nào khớp",
			&contracts.DezonShare{MainID: "dz", OwnNcc: []string{"Kim Quang"}, OwnNccBrands: map[string][]string{"Kim Quang": {"Osram"}}},
			[]string{"Panasonic"}},
		{"giới hạn rỗng = mọi thương hiệu",
			&contracts.DezonShare{MainID: "dz", OwnNcc: []string{"Kim Quang"}, OwnNccBrands: map[string][]string{"Kim Quang": {}}},
			[]string{"Kim Quang", "Meanwell", "Panasonic"}},
		{"hai nhà phân phối: dòng thương hiệu của từng nhà",
			&contracts.DezonShare{MainID: "dz", OwnNcc: []string{"Minh Long", "Bảo Tín"}},
			[]string{"Bảo Tín", "Panasonic", "Schneider Electric"}},
		{"nhà phân phối được chỉ định không có dòng nào: tên không tự vào danh sách",
			&contracts.DezonShare{MainID: "dz", OwnNcc: []string{"Hùng Phát"}},
			[]string{"Panasonic"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := ownSupSvc(ownSupRepo("dz", own, dz, nil), &fakeShare{sh: tc.sh})
			got, err := s.OwnSupplierNames(shareCtx())
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, %v; want %#v", got, err, tc.want)
			}
		})
	}
}

// ownDezonSupplierNames trả tên thô theo thứ tự dòng (thương hiệu, trống thì nhà cung cấp); gọn / bỏ trùng là việc của ownSupplierNamesOf.
func TestOwnDezonSupplierNamesRaw(t *testing.T) {
	dz := []*omap.Map{ownSupRow("dz", "Meanwell", "Kim Quang"), ownSupRow("dz", "", "Kim Quang"), ownSupRow("dz", "Osram", "Minh Long")}
	s := ownSupSvc(ownSupRepo("dz", nil, dz, nil), &fakeShare{sh: &contracts.DezonShare{MainID: "dz", OwnNcc: []string{"Kim Quang"}}})
	got, err := s.ownDezonSupplierNames(shareCtx())
	if err != nil || !reflect.DeepEqual(got, []string{"Meanwell", "Kim Quang"}) {
		t.Fatalf("got %#v, %v", got, err)
	}
}

// Gộp (a) với (b): trùng hoa thường / khoảng trắng chỉ giữ một, cách viết của (a) (gặp trước).
func TestOwnSupplierNamesGopTrung(t *testing.T) {
	own := []*omap.Map{ownSupRow("c1", "MEANWELL", ""), ownSupRow("c1", "kim quang", "")}
	dz := []*omap.Map{ownSupRow("dz", "Meanwell", "Kim Quang"), ownSupRow("dz", "", " Kim   Quang "), ownSupRow("dz", "Osram", "Kim Quang")}
	s := ownSupSvc(ownSupRepo("dz", own, dz, nil), &fakeShare{sh: &contracts.DezonShare{MainID: "dz", OwnNcc: []string{"Kim Quang"}}})
	got, err := s.OwnSupplierNames(shareCtx())
	if want := []string{"kim quang", "MEANWELL", "Osram"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, %v; want %#v", got, err, want)
	}
}

// Không đọc kho Dezon khi: share nil (chỉ phần a), ShareOf trả nil, không chỉ định (OwnNcc rỗng), không có công ty chính, hoặc chính
// công ty chính đang đăng nhập.
func TestOwnSupplierNamesKhongDocKhoDezon(t *testing.T) {
	dz := []*omap.Map{ownSupRow("dz", "Meanwell", "Kim Quang")}
	own := []*omap.Map{ownSupRow("c1", "Panasonic", "")}
	chiDinh := &contracts.DezonShare{MainID: "dz", OwnNcc: []string{"Kim Quang"}}
	cases := []struct {
		name     string
		main     string
		share    contracts.DezonShareReader
		ctx      context.Context
		own      []*omap.Map
		want     []string
		docCtChi bool // có đọc cong_ty tìm công ty chính
	}{
		{"share nil", "dz", nil, shareCtx(), own, []string{"Panasonic"}, false},
		{"ShareOf trả nil", "dz", &fakeShare{}, shareCtx(), own, []string{"Panasonic"}, false},
		{"OwnNcc rỗng", "dz", &fakeShare{sh: &contracts.DezonShare{MainID: "dz", BrandDefault: "price"}}, shareCtx(), own, []string{"Panasonic"}, false},
		{"OwnNcc rỗng, có giới hạn thương hiệu", "dz", &fakeShare{sh: &contracts.DezonShare{MainID: "dz", OwnNccBrands: map[string][]string{"Kim Quang": {"Meanwell"}}}}, shareCtx(), own, []string{"Panasonic"}, false},
		{"không có công ty chính", "", &fakeShare{sh: chiDinh}, shareCtx(), own, []string{"Panasonic"}, true},
		{"chính công ty chính đang đăng nhập", "dz", &fakeShare{sh: chiDinh},
			tenant.With(context.Background(), tenant.Ctx{UID: "D1", Role: "admin", CongTyID: "dz"}),
			[]*omap.Map{ownSupRow("dz", "Schneider Electric", "Kim Quang")}, []string{"Schneider Electric"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var ns []string
			s := ownSupSvc(ownSupRepo(tc.main, tc.own, dz, &ns), tc.share)
			got, err := s.OwnSupplierNames(tc.ctx)
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, %v; want %#v", got, err, tc.want)
			}
			wantNS := []string{}
			if tc.docCtChi {
				wantNS = []string{"cong_ty la_cong_ty_chinh=is.true"}
			}
			if ns == nil {
				ns = []string{}
			}
			if !reflect.DeepEqual(ns, wantNS) {
				t.Errorf("đọc NoScope %v, muốn %v", ns, wantNS)
			}
		})
	}
}

// Lỗi đọc (phần a, ShareOf, công ty chính, kho Dezon) trả lên, không trả danh sách thiếu.
func TestOwnSupplierNamesLoi(t *testing.T) {
	loi := errors.New("hỏng")
	chiDinh := &contracts.DezonShare{MainID: "dz", OwnNcc: []string{"Kim Quang"}}
	dz := []*omap.Map{ownSupRow("dz", "Meanwell", "Kim Quang")}
	own := []*omap.Map{ownSupRow("c1", "Panasonic", "")}
	cases := []struct {
		name  string
		share contracts.DezonShareReader
		hong  func(table, filter string) bool
	}{
		{"ShareOf lỗi", &fakeShare{err: loi}, nil},
		{"đọc phần a lỗi", &fakeShare{sh: chiDinh}, func(table, filter string) bool { return table == "db_san_pham" && filter == "" }},
		{"đọc công ty chính lỗi", &fakeShare{sh: chiDinh}, func(table, _ string) bool { return table == "cong_ty" }},
		{"đọc kho Dezon lỗi", &fakeShare{sh: chiDinh}, func(table, filter string) bool { return table == "db_san_pham" && filter == "cong_ty_id=eq.dz" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := ownSupRepo("dz", own, dz, nil)
			if tc.hong != nil {
				hong := tc.hong
				r.selErr = func(table, filter string) error {
					if hong(table, filter) {
						return loi
					}
					return nil
				}
			}
			s := ownSupSvc(r, tc.share)
			got, err := s.OwnSupplierNames(shareCtx())
			if !errors.Is(err, loi) || got != nil {
				t.Fatalf("got %#v, %v; muốn lỗi %v", got, err, loi)
			}
		})
	}
}

// Công ty không được dùng kho chung (dung_sp_dezon tắt): tab không có dòng kho Dezon nên phần (b) không thêm tên, không đọc kho Dezon.
func TestOwnSupplierNamesKhongDungKhoChung(t *testing.T) {
	var ns []string
	dz := []*omap.Map{ownSupRow("dz", "Meanwell", "Kim Quang")}
	own := []*omap.Map{ownSupRow("c1", "Panasonic", "")}
	s := ownSupSvc(ownSupRepoDung("dz", own, dz, &ns, false), &fakeShare{sh: &contracts.DezonShare{MainID: "dz", OwnNcc: []string{"Kim Quang"}}})
	got, err := s.OwnSupplierNames(shareCtx())
	if err != nil || !reflect.DeepEqual(got, []string{"Panasonic"}) {
		t.Fatalf("got %#v, %v", got, err)
	}
	for _, q := range ns {
		if strings.HasPrefix(q, "db_san_pham") {
			t.Fatalf("không được đọc kho Dezon: %v", ns)
		}
	}
}
