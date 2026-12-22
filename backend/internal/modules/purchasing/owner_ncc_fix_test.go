package purchasing

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// nccOnlyRules: luật của access khi người xem chỉ có mức theo thương hiệu: sản phẩm thương hiệu "NCC Ẩn" do người
// khác tạo bị bỏ xem nhóm giá; không có luật theo người tạo (HasUserRules = false).
type nccOnlyRules struct{}

func (nccOnlyRules) Denied(tab, owner, item, _ string) bool {
	if tab != "sanpham" {
		return false
	}
	switch item {
	case "gia_ban_le", "ck_dai_ly_pct", "giaDaiLy", "gia_ban_bo_nguon":
		return fakeNccDenied(owner)
	}
	return false
}
func (nccOnlyRules) Has(owner string) bool { return fakeNccDenied(owner) }
func (nccOnlyRules) HasUserRules() bool    { return false }

// nccRulesKhongKhai: như nccOnlyRules nhưng không khai HasUserRules (không rõ có luật theo người tạo không): giữ đóng như N46.
type nccRulesKhongKhai struct{}

func (nccRulesKhongKhai) Denied(tab, owner, item, a string) bool {
	return nccOnlyRules{}.Denied(tab, owner, item, a)
}
func (nccRulesKhongKhai) Has(owner string) bool { return fakeNccDenied(owner) }

type nccAccess struct {
	itemAccess
	r contracts.OwnerRules
}

func (o nccAccess) OwnerRules(context.Context, *actor.Actor, string) (contracts.OwnerRules, error) {
	return o.r, nil
}

// Danh mục công ty 10000 + kho chung 10000 sản phẩm (tổng 20000 = qscore.LIM, không phần nào bị cắt): không được coi là bị cắt;
// sản phẩm của nhà cung cấp được mở / của chính mình vẫn thấy giá và gửi được đơn. Một phần đủ LIM -> vẫn đóng.
func TestNccDanhMucCongTyCongKhoChung(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "user", CT: "ct"}
	half := qscore.LIM / 2
	cat := make(fakeCatalog, 0, qscore.LIM)
	cat = append(cat, omap.Of("recordId", "1", "ma", "N-1", "ten", "Gạch", "thuongHieu", "NCC Ẩn", "nguoiTao", "a"),
		omap.Of("recordId", "3", "ma", "N-3", "ten", "Đá", "thuongHieu", "NCC Mở", "nguoiTao", "a"))
	for i := len(cat); i < half; i++ {
		cat = append(cat, omap.Of("recordId", "r", "ma", "", "ten", "x", "thuongHieu", "NCC Mở", "nguoiTao", "a"))
	}
	for range half {
		cat = append(cat, omap.Of("recordId", "c", "ma", "", "ten", "y", "thuongHieu", "NCC Mở", "nguoiTao", "dz", "spChung", true))
	}
	s, _, _ := ownerSvc(cat, nccAccess{r: nccOnlyRules{}})
	if err := s.chanChu(ctx, a, "", []any{omap.Of("ma", "N-3", "ten", "Đá")}); err != nil {
		t.Errorf("công ty %d + kho chung %d: sản phẩm NCC được mở phải gửi được: %v", half, half, err)
	}
	if err := s.chanChu(ctx, a, "", []any{omap.Of("ma", "N-1", "ten", "Gạch")}); err == nil {
		t.Error("sản phẩm NCC bị ẩn vẫn phải bị từ chối")
	}
	// phần kho chung đủ LIM (có thể bị cắt): đóng
	full := append(fakeCatalog{}, cat[:2]...)
	for range qscore.LIM {
		full = append(full, omap.Of("recordId", "c", "ma", "", "ten", "y", "thuongHieu", "NCC Mở", "nguoiTao", "dz", "spChung", true))
	}
	s, _, _ = ownerSvc(full, nccAccess{r: nccOnlyRules{}})
	if err := s.chanChu(ctx, a, "", []any{omap.Of("ma", "N-3", "ten", "Đá")}); err == nil {
		t.Error("kho chung đủ LIM dòng: phải coi như bị cắt (đóng)")
	}
}

// Chỉ có giới hạn theo nhà cung cấp: phiếu thanh toán chỉ ẩn khi dòng bóc tách bị ẩn thuộc đúng nhà cung cấp của phiếu; dòng gõ tay
// không bị ẩn chỉ vì dự án có dòng bị ẩn (trừ dòng bị ẩn không mã - đổi tên được); dự án chưa có dòng bóc tách: dòng gõ tay gửi được.
// Luật không khai HasUserRules: giữ đóng như N46.
func TestNccThanhToanVaDongGoTay(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "user", CT: "ct"}
	dots := []*omap.Map{dotTT("1", 30, 129.6), dotTT("2", 70, 302.4)}
	repo := ttRepo{fakeRepo: &fakeRepo{},
		dxs:    []*omap.Map{dxTT("TT-MO", "NCC Mở"), dxTT("TT-AN", "ncc ẩn")},
		dxRows: map[string][]*omap.Map{tblDxTT + "/TT-MO": dots, tblDxTT + "/TT-AN": dots},
	}
	lines := fakeLines{"DA1": {
		btLine("N-3", "Đá", "m2", "NCC Mở", nil),
		btLine("N-1", "Gạch", "m2", "NCC Ẩn", nil), // sản phẩm NCC Ẩn của a: bị ẩn
	}}
	regs := map[*Service]*rpc.Registry{}
	svc := func(r contracts.OwnerRules, ls fakeLines) *Service {
		s, reg := btSvc(repo, ls)
		s.catalog, s.access = nccCatalog, nccAccess{r: r}
		regs[s] = reg
		return s
	}
	ttAn := func(s *Service, ma string) bool {
		t.Helper()
		r, err := regs[s].Call(ctx, "getDeXuat", a, ma)
		if err != nil {
			t.Fatal(err)
		}
		return r.(*omap.Map).Has("an")
	}
	s := svc(nccOnlyRules{}, lines)
	if ttAn(s, "TT-MO") {
		t.Error("phiếu thanh toán NCC Mở: dòng bị ẩn thuộc NCC khác, phải giữ số")
	}
	if !ttAn(s, "TT-AN") {
		t.Error("phiếu thanh toán NCC Ẩn: phải ẩn")
	}
	if err := s.chanTT(ctx, a, omap.Of("loai", "tt", "maDA", "DA1", "supplier", "NCC Mở")); err != nil {
		t.Errorf("gửi phiếu thanh toán NCC Mở: %v", err)
	}
	if err := s.chanTT(ctx, a, omap.Of("loai", "tt", "maDA", "DA1", "supplier", "NCC ẨN")); err == nil {
		t.Error("gửi phiếu thanh toán NCC Ẩn phải bị từ chối")
	}
	vc := []any{omap.Of("ma", "", "ten", "Vận chuyển", "dvt", "chuyến", "sl", 1.0, "donGia", 500.0)}
	if err := s.chanChu(ctx, a, "DA1", vc); err != nil {
		t.Errorf("dòng gõ tay ở dự án có dòng bị ẩn có mã: %v", err)
	}
	if err := s.chanChu(ctx, a, "DA-MOI", vc); err != nil {
		t.Errorf("dòng gõ tay ở dự án chưa bóc tách: %v", err)
	}
	// dự án có dòng bị ẩn không mã (đổi tên được): dòng gõ tay mơ hồ -> đóng
	s = svc(nccOnlyRules{}, fakeLines{"DA1": {btLine("", "Sơn không mã", "Cái", "ncc ẩn", omap.Of("spId", "4"))}})
	if err := s.chanChu(ctx, a, "DA1", vc); err == nil {
		t.Error("dự án có dòng bị ẩn không mã: dòng gõ tay phải bị từ chối")
	} else if st, _ := apperr.Status(err); st != 403 || !strings.Contains(err.Error(), "Vận chuyển") {
		t.Errorf("câu lỗi: %v", err)
	}
	// luật không khai HasUserRules: như N46 (mọi phiếu thanh toán ẩn, dòng gõ tay bị từ chối)
	s = svc(nccRulesKhongKhai{}, lines)
	if !ttAn(s, "TT-MO") {
		t.Error("luật không khai HasUserRules: phiếu thanh toán phải ẩn như N46")
	}
	if err := s.chanChu(ctx, a, "DA-MOI", vc); err == nil {
		t.Error("luật không khai HasUserRules: dòng gõ tay ở dự án chưa bóc tách vẫn đóng như N46")
	}
}

// khuatCatalog: danh mục của người xem + sản phẩm kho Dezon bị Ẩn với họ (contracts.HiddenSharedReader).
type khuatCatalog struct {
	fakeCatalog
	an  []any
	err error
}

func (c khuatCatalog) HiddenShared(context.Context) ([]any, error) { return c.an, c.err }

// Hai tài khoản cùng công ty, danh mục khác nhau: sản phẩm kho Dezon chỉ định cho Y không có trong danh mục của X. Đơn có mã đó, dòng bóc
// tách đã xoá: X (mức thương hiệu "Thấy, không giá") cũng bị ẩn giá như Y, không được coi là dòng gõ tay.
func TestNccSanPhamChiDinhChoNguoiKhac(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "user", CT: "ct"}
	abc := omap.Of("recordId", "9", "ma", "ABC", "ten", "Sơn", "thuongHieu", "NCC Ẩn", "nguoiTao", "dz", "spChung", true)
	mo := omap.Of("recordId", "8", "ma", "MO-1", "ten", "Đá", "thuongHieu", "NCC Mở", "nguoiTao", "dz", "spChung", true)
	conLai := fakeLines{"DA1": {btLine("N-3", "Đá", "m2", "NCC Mở", nil)}}
	cat := map[string]khuatCatalog{
		"Y được chỉ định":      {fakeCatalog: append(fakeCatalog{abc, mo}, nccCatalog...)},
		"X chưa được chỉ định": {fakeCatalog: nccCatalog, an: []any{abc, mo}},
	}
	for ten, c := range cat {
		for _, da := range []string{"DA1", ""} { // còn dự án (dòng ABC đã xoá khỏi bóc tách) và phiếu không ghi dự án
			s, _, _ := ownerSvc(c, nccAccess{r: nccOnlyRules{}})
			s.lines = conLai
			v, err := s.chuGiaOf(ctx, a)
			if err != nil {
				t.Fatal(err)
			}
			for ma, want := range map[string]bool{" abc": true, "MO-1": false, "GO-TAY": false} {
				if hid, err := s.anRow(ctx, v, da, dongHang(ma, "Hàng")); err != nil || hid != want {
					t.Errorf("%s, dự án %q, mã %q: ẩn = %v %v, muốn %v", ten, da, ma, hid, err, want)
				}
			}
		}
	}
	loi := errors.New("đọc danh mục lỗi")
	s, _, _ := ownerSvc(khuatCatalog{fakeCatalog: nccCatalog, err: loi}, nccAccess{r: nccOnlyRules{}})
	if _, err := s.chuGiaOf(ctx, a); !errors.Is(err, loi) {
		t.Errorf("lỗi đọc phần bị Ẩn phải báo lên: %v", err)
	}
}
