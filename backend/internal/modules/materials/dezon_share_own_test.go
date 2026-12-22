package materials

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

func spDzNcc(id float64, ma, th, ncc string) *omap.Map {
	return spDz(id, ma, th, "dz").Set("nha_cung_cap", ncc)
}

// anHet: các kiểu ẩn hết kho Dezon: trần loại công ty Ẩn, tắt sản phẩm ở cả hai nơi, mức Ẩn theo nơi.
func anHet(own ...string) map[string]*contracts.DezonShare {
	return map[string]*contracts.DezonShare{
		"trần Ẩn":  {MainID: "dz", Projects: "none", BrandDefault: "hidden", BrandLevels: map[string]string{"Dulux": "hidden"}, OwnNcc: own},
		"tắt nơi":  {MainID: "dz", BrandDefault: "price", SpNoi: map[string]bool{"sanpham": false, "boc": false}, OwnNcc: own},
		"theo nơi": {MainID: "dz", BrandDefault: "price", BrandNoi: map[string]contracts.PlaceLevels{"sanpham": {Default: "hidden"}, "boc": {Default: "hidden"}}, OwnNcc: own},
	}
}

// Sản phẩm kho Dezon ghi nhà cung cấp được chỉ định (OwnNcc) hiện đủ giá dù mọi thứ khác Ẩn; cùng thương hiệu của nhà cung cấp khác
// và dòng chưa ghi nhà cung cấp vẫn ẩn; sản phẩm của chính công ty không đổi; không chỉ định thì như cũ. Sản phẩm
// chỉ định chỉ xem: tạo bản sao riêng bị từ chối 403, không ghi gì.
func TestShareOwnNcc(t *testing.T) {
	own := []*omap.Map{spDz(1, "OWN", "Dulux", "c1")}
	dz := []*omap.Map{spDzNcc(11, "DZ-A", "Dulux", "NCC  a "), spDzNcc(12, "DZ-B", "Dulux", "NCC B"), spDz(13, "DZ-0", "Dulux", "dz")}
	for ten, sh := range anHet("ncc A") {
		s, _ := newSvc(shareRepo(own, dz, true), nil)
		s.share = &fakeShare{sh: sh}
		l, err := s.GetProducts(shareCtx())
		by := spTheoMa(l)
		if err != nil || len(l) != 2 || by["OWN"] == nil || by["DZ-A#dz"] == nil {
			t.Fatalf("%s: danh mục %v %s", ten, err, js(l))
		}
		if a := by["DZ-A#dz"]; a.Val("giaBanLe") != 100000.0 || a.Val("donGiaVon") != 90000.0 || a.Has("_an") {
			t.Errorf("%s: sản phẩm chỉ định phải đủ giá: %s", ten, js(a))
		}
		for key, loi := range map[string]string{"11": loiChiDinhChiXem, "12": loiKhongCoTrongKho, "13": loiKhongCoTrongKho} {
			r := shareRepo(nil, dz, true)
			s, _ := newSvc(r, nil)
			s.share = &fakeShare{sh: sh}
			_, err := s.CopySharedProduct(shareCtx(), itemActor, key)
			if err == nil || err.Error() != loi || len(r.ghi()) != 0 {
				t.Errorf("%s: sao chép %s phải bị chặn: %v %v", ten, key, err, r.ghi())
			}
			if st, _ := apperr.Status(err); key == "11" && st != 403 {
				t.Errorf("%s: sao chép sản phẩm chỉ định: HTTP %d, muốn 403", ten, st)
			}
		}
	}
	for ten, sh := range anHet() {
		s, _ := newSvc(shareRepo(own, dz, true), nil)
		s.share = &fakeShare{sh: sh}
		if l, err := s.GetProducts(shareCtx()); err != nil || len(l) != 1 || spTheoMa(l)["OWN"] == nil {
			t.Errorf("%s, không chỉ định: %v %s", ten, err, js(l))
		}
	}
}

// Tạo bản sao riêng sản phẩm được chỉ định theo mức thương hiệu của công ty: vốn thấy cả giá -> chép đủ, vốn "Thấy, không giá" -> không giá.
func TestShareOwnNccSaoChepTheoMuc(t *testing.T) {
	for muc, coGia := range map[string]bool{"price": true, "view": false} {
		r := shareRepo(nil, []*omap.Map{spDzNcc(11, "DZ-A", "Dulux", "NCC A")}, true)
		s, _ := newSvc(r, nil)
		s.share = &fakeShare{sh: &contracts.DezonShare{MainID: "dz", BrandDefault: muc, OwnNcc: []string{"NCC A"}}}
		_, err := s.CopySharedProduct(shareCtx(), itemActor, "11")
		ghi := strings.Join(r.ghi(), "\n")
		if err != nil || !strings.Contains(ghi, "DZ-A") || strings.Contains(ghi, `"gia_ban_le":100000`) != coGia {
			t.Errorf("mức %s: %v %s", muc, err, ghi)
		}
	}
}

// HiddenShared: đúng các dòng kho Dezon bị bỏ khỏi danh mục của người gọi, theo từng tài khoản; không có gì bị ẩn -> rỗng.
func TestHiddenSharedTheoTaiKhoan(t *testing.T) {
	own := []*omap.Map{spDz(1, "OWN", "Dulux", "c1")}
	dz := []*omap.Map{spDzNcc(11, "DZ-A", "Dulux", "NCC A"), spDzNcc(12, "DZ-B", "Dulux", "NCC B")}
	uid := func(u string) context.Context {
		return tenant.With(context.Background(), tenant.Ctx{UID: u, Role: "user", CongTyID: "c1"})
	}
	for muc, want := range map[string][2]string{"hidden": {"DZ-B", "DZ-A,DZ-B"}, "view": {"", ""}} {
		s, _ := newSvc(shareRepo(own, dz, true), nil)
		s.share = uidShare{goc: contracts.DezonShare{MainID: "dz", BrandDefault: muc}, own: map[string][]string{"A": {"NCC A"}}}
		for i, u := range []string{"A", "C"} {
			l, err := s.HiddenShared(uid(u))
			ma := []string{}
			for _, p := range l {
				ma = append(ma, jsval.S(p.(*omap.Map).Val("ma")))
			}
			if got := strings.Join(ma, ","); err != nil || got != want[i] {
				t.Errorf("mức %s, %s: %q %v, muốn %q", muc, u, got, err, want[i])
			}
		}
	}
}

// Đổi chỉ định khi danh mục còn trong bộ nhớ: bản đã ẩn giá (shareVis) không thay cho bản đủ giá và ngược lại.
func TestShareOwnNccDoiChiDinh(t *testing.T) {
	dz := []*omap.Map{spDzNcc(11, "DZ-A", "Dulux", "NCC A"), spDzNcc(12, "DZ-B", "Dulux", "NCC B")}
	s, _ := newSvc(shareRepo(nil, dz, true), nil)
	fs := &fakeShare{}
	s.share = fs
	for i, c := range []struct {
		own  []string
		a, b float64
	}{{nil, 0, 0}, {[]string{"NCC A"}, 100000, 0}, {[]string{"NCC B"}, 0, 100000}, {nil, 0, 0}} {
		fs.sh = &contracts.DezonShare{MainID: "dz", BrandDefault: "view", OwnNcc: c.own}
		l, err := s.GetProductsCached(shareCtx())
		by := spTheoMa(l)
		if err != nil || len(l) != 2 || by["DZ-A#dz"].Val("giaBanLe") != c.a || by["DZ-B#dz"].Val("giaBanLe") != c.b {
			t.Errorf("lượt %d: %v %s", i, err, js(l))
		}
	}
}

// Combo: sản phẩm đi kèm của kho chung theo nhà cung cấp được chỉ định.
func TestShareOwnNccCombo(t *testing.T) {
	r := &pcRepo{sel: func(table, filter string, noScope bool) []*omap.Map {
		switch {
		case table == "db_san_pham" && !noScope:
			return []*omap.Map{spDz(1, "OWN", "Dulux", "c1")}
		case table == "sp_combo" && strings.HasPrefix(filter, "sp_id=eq."):
			return []*omap.Map{omap.Of("id", 1.0, "sp_id", 1.0, "sp_kem_id", 11.0, "so_luong", 1.0),
				omap.Of("id", 2.0, "sp_id", 1.0, "sp_kem_id", 12.0, "so_luong", 1.0)}
		case table == "db_san_pham" && noScope:
			return []*omap.Map{spDzNcc(11, "DZ-A", "Dulux", "NCC A"), spDzNcc(12, "DZ-B", "Dulux", "NCC B")}
		}
		return nil
	}}
	for ten, sh := range anHet("NCC A") {
		s, _ := newSvc(r, nil)
		s.share = &fakeShare{sh: sh}
		l, err := s.GetCombo(shareCtx(), "1")
		if err != nil || len(l) != 1 || jsval.AsMap(l[0]).Val("ma") != "DZ-A" || jsval.AsMap(l[0]).Val("giaBanLe") != 100000.0 {
			t.Errorf("%s: %v %s", ten, err, js(l))
		}
	}
}

// uidShare: như access.ShareOf: chỉ định theo người trong ctx; super, ctx không có người -> hợp.
type uidShare struct {
	goc contracts.DezonShare
	own map[string][]string
}

func (f uidShare) ShareOf(ctx context.Context) (*contracts.DezonShare, error) {
	sh := f.goc
	if u := jsval.S(tenant.UID(ctx)); u != "" && !tenant.IsSuper(ctx) {
		sh.OwnNcc = f.own[u]
		return &sh, nil
	}
	for _, l := range f.own {
		sh.OwnNcc = append(sh.OwnNcc, l...)
	}
	return &sh, nil
}

// Hai tài khoản cùng công ty, chỉ định khác nhau, dùng chung bản nhớ danh mục: gọi xen kẽ không lẫn sản phẩm, giá của nhau. Kiểm cả
// bản đã ẩn số theo quyền (VisibleProductsErr: s.vis nhớ theo công ty).
func TestShareOwnNccTheoTaiKhoan(t *testing.T) {
	own := []*omap.Map{spDz(1, "OWN", "Dulux", "c1")}
	dz := []*omap.Map{spDzNcc(11, "DZ-A", "Dulux", "NCC A"), spDzNcc(12, "DZ-B", "Dulux", "NCC B"), spDzNcc(13, "DZ-C", "Dulux", "NCC C")}
	uid := func(u, role string) context.Context {
		return tenant.With(context.Background(), tenant.Ctx{UID: u, Role: role, CongTyID: "c1"})
	}
	goi := []struct {
		ten string
		ctx context.Context
		gia string // các mã kho Dezon thấy đủ giá
	}{
		{"A", uid("A", "admin"), "A"}, {"B", uid("B", "user"), "B"}, {"chưa chỉ định", uid("C", "admin"), ""},
		{"super xem như", tenant.With(context.Background(), tenant.Ctx{UID: "S", Role: "super", CongTyID: "dz", ViewAs: "c1"}), "AB"},
		{"job", tenant.With(context.Background(), tenant.Ctx{CongTyID: "c1"}), "AB"},
	}
	for _, muc := range []string{"hidden", "view"} {
		r := shareRepo(own, dz, true)
		s, _ := newSvc(r, nil)
		s.share = uidShare{goc: contracts.DezonShare{MainID: "dz", BrandDefault: muc}, own: map[string][]string{"A": {"NCC A"}, "B": {"ncc b"}}}
		kiem := func(ten, gia string, by map[string]*omap.Map, von bool) {
			t.Helper()
			if by["OWN"] == nil {
				t.Errorf("%s, %s: mất sản phẩm của công ty", muc, ten)
			}
			for _, x := range []string{"A", "B", "C"} {
				m, thay := by["DZ-"+x+"#dz"], strings.Contains(gia, x)
				switch {
				case thay && (m == nil || m.Val("giaBanLe") != 100000.0 || (von && m.Val("donGiaVon") != 90000.0)):
					t.Errorf("%s, %s: DZ-%s phải đủ giá: %s", muc, ten, x, js(m))
				case !thay && muc == "hidden" && m != nil:
					t.Errorf("%s, %s: lộ DZ-%s: %s", muc, ten, x, js(m))
				case !thay && muc == "view" && (m == nil || m.Val("giaBanLe") != 0.0 || m.Val("donGiaVon") != 0.0):
					t.Errorf("%s, %s: DZ-%s phải ẩn giá: %s", muc, ten, x, js(m))
				}
			}
		}
		for _, i := range []int{0, 1, 2, 0, 3, 1, 4, 2, 1, 0} {
			g := goi[i]
			l, err := s.GetProductsCached(g.ctx)
			if err != nil {
				t.Fatal(err)
			}
			kiem(g.ten, g.gia, spTheoMa(l), true)
			ms := make([]*omap.Map, len(l))
			for j, p := range l {
				ms[j] = p.(*omap.Map)
			}
			by := map[string]*omap.Map{}
			for _, m := range s.anDS(g.ctx, anVon, ms) {
				k := jsval.S(m.Val("ma"))
				if m.Val("spChung") == true {
					k += "#dz"
				}
				by[k] = m
				if m.Val("donGiaVon") != 0.0 {
					t.Errorf("%s, %s: còn giá vốn ở bản đã ẩn số: %s", muc, g.ten, js(m))
				}
			}
			kiem(g.ten+" (ẩn vốn)", g.gia, by, false)
		}
		doc := 0
		for _, c := range r.calls {
			if c == "select db_san_pham cong_ty_id=eq.dz" {
				doc++
			}
		}
		if doc != 1 {
			t.Errorf("%s: đọc kho Dezon %d lần, muốn 1 (phải dùng chung bản nhớ)", muc, doc)
		}
	}
}
