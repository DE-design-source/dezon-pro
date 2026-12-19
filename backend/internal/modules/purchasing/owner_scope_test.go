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
)

// ownerRulesFake: người xem ("an") bị bỏ xem %Chiết khấu trên sản phẩm do "b" tạo, Giá nhà thầu (ptDgnt) trên công tác do "c" tạo,
// Đơn giá (ptDg) trên công tác do "d" tạo (so không phân biệt hoa thường như access). Hiểu khoá chủ sản phẩm
// (contracts.OwnerKey = người tạo + thương hiệu): sản phẩm thương hiệu "NCC Ẩn" (mức "Thấy, không giá"; so chữ thường, bỏ khoảng
// trắng) do người khác tạo bị bỏ xem nhóm giá.
type ownerRulesFake struct{}

const fakeNguoiXem, fakeNccAn = "an", "ncc ẩn"

// fakeNccDenied: mức theo thương hiệu của fake trên khoá chủ k (chỉ khoá sản phẩm; username thường không áp).
func fakeNccDenied(k string) bool {
	th, ok := contracts.OwnerBrand(k)
	return ok && !strings.EqualFold(contracts.OwnerUser(k), fakeNguoiXem) && strings.ToLower(strings.TrimSpace(th)) == fakeNccAn
}

func (ownerRulesFake) Denied(tab, owner, item, _ string) bool {
	if tab != "sanpham" {
		return false
	}
	switch item {
	case "gia_ban_le", "ck_dai_ly_pct", "giaDaiLy", "gia_ban_bo_nguon":
		if fakeNccDenied(owner) {
			return true
		}
	}
	switch strings.ToLower(contracts.OwnerUser(owner)) {
	case "b":
		return item == "ck_dai_ly_pct"
	case "c":
		return item == "ptDgnt"
	case "d":
		return item == "ptDg"
	}
	return false
}
func (ownerRulesFake) Has(owner string) bool {
	o := strings.ToLower(contracts.OwnerUser(owner))
	return o == "b" || o == "c" || o == "d" || fakeNccDenied(owner)
}

type ownerAccess struct {
	itemAccess
	err error
}

func (o ownerAccess) OwnerRules(context.Context, *actor.Actor, string) (contracts.OwnerRules, error) {
	if o.err != nil {
		return nil, o.err
	}
	return ownerRulesFake{}, nil
}

type fakeCatalog []any

func (c fakeCatalog) GetProductsCached(context.Context) ([]any, error) { return c, nil }

// fakeWorks: thư viện công tác giả (contracts.WorkItemLister).
type fakeWorks []any

func (w fakeWorks) CtList(context.Context) ([]any, error) { return w, nil }

var ownerCatalog = fakeCatalog{
	omap.Of("ma", "B-1", "ten", "Bồn cầu", "nguoiTao", "b"),
	omap.Of("ma", "A-1", "ten", "Đèn", "nguoiTao", "a"),
	omap.Of("ma", "M-1", "ten", "Vòi X", "nguoiTao", "a"),
	omap.Of("ma", "m-1 ", "ten", "Vòi Y", "nguoiTao", "B"),
}

// ownerRepo: fakeRepo có dòng hàng cho mọi đơn / phiếu.
type ownerRepo struct {
	*fakeRepo
	items []*omap.Map
}

func (r ownerRepo) OrderItems(context.Context, any) ([]*omap.Map, error) { return r.items, nil }
func (r ownerRepo) ProposalItems(context.Context, string, any) ([]*omap.Map, error) {
	return r.items, nil
}
func (r ownerRepo) ListProposals(context.Context, any) ([]*omap.Map, error) { return r.proposals, nil }

func dongHang(ma, ten string) *omap.Map {
	return omap.Of("ma_sp", ma, "ten_sp", ten, "so_luong", 2.0, "don_gia_goc", 120.0, "ty_le_pct", 10.0, "don_gia", 100.0,
		"thanh_tien", 200.0)
}

func ownerSvc(cat contracts.CatalogReader, acc contracts.AccessChecker, items ...*omap.Map) (*Service, *fakeRepo, *rpc.Registry) {
	repo := &fakeRepo{
		order:     omap.Of("ma_don", "MH-1", "tong_truoc_vat", 400.0, "vat_pct", 8.0, "vat", 32.0, "tong_cong", 432.0),
		orders:    []*omap.Map{omap.Of("ma_don", "MH-1", "so_sp", 2.0, "tong_cong", 432.0)},
		proposals: []*omap.Map{omap.Of("ma_de_xuat", "CK-1", "loai", "ck", "tong_goc", 480.0, "tong_de_xuat", 400.0, "tong_cong", 432.0)},
		proposal:  omap.Of("ma_de_xuat", "CK-1", "loai", "ck", "tong_goc", 480.0, "tong_de_xuat", 400.0, "tong_cong", 432.0),
	}
	s, _, _, _ := unitSvc(repo, "")
	s.repo, s.access, s.catalog, s.works, s.lines = ownerRepo{repo, items}, acc, cat, fakeWorks{}, fakeLines{}
	reg := rpc.NewRegistry()
	s.RegisterRPC(reg)
	return s, repo, reg
}

// Quyền theo người tạo: dòng hàng có sản phẩm do "b" tạo trả giá 0 + "_an", tổng phiếu 0 + "an"; dòng khác giữ giá.
func TestGiaTheoChu(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "admin", CT: "ct"}

	_, _, reg := ownerSvc(ownerCatalog, ownerAccess{}, dongHang("B-1", "Bồn cầu"), dongHang("A-1", "Đèn"))
	r, err := reg.Call(ctx, "getPurchaseOrder", a, "MH-1")
	if err != nil {
		t.Fatal(err)
	}
	m := r.(*omap.Map)
	items := m.Val("items").([]any)
	if got := jsonOf(t, items[0]); !strings.Contains(got, `"donGia":0,"thanhTien":0,"hinhAnh":"","_an":["donGia","thanhTien"]`) {
		t.Errorf("dòng B-1: %s", got)
	}
	if got := jsonOf(t, items[1]); !strings.Contains(got, `"donGia":100,"thanhTien":200,"hinhAnh":""}`) {
		t.Errorf("dòng A-1 phải giữ giá: %s", got)
	}
	if m.Val("total") != 0.0 || m.Val("tongTruocVat") != 0.0 || m.Val("vat") != 0.0 || jsonOf(t, m.Val("an")) != `["chu"]` {
		t.Errorf("tổng phiếu phải ẩn: %s", jsonOf(t, m))
	}
	r, err = reg.Call(ctx, "getDeXuat", a, "CK-1")
	if err != nil {
		t.Fatal(err)
	}
	if got := jsonOf(t, r.(*omap.Map).Val("items").([]any)[0]); !strings.Contains(got, `"donGiaGoc":0,"pct":10,"donGia":0,"thanhTien":0`) ||
		!strings.HasSuffix(got, `"_an":["donGiaGoc","donGia","thanhTien"]}`) {
		t.Errorf("đề xuất dòng B-1: %s", got)
	}
	// danh sách của Admin (đầu phiếu không kèm dòng): đọc dòng để biết
	for _, fn := range []string{"listPurchaseRequests", "listDeXuat"} {
		r, err := reg.Call(ctx, fn, a, nil)
		if err != nil {
			t.Fatal(fn, err)
		}
		if h := r.([]any)[0].(*omap.Map); h.Val("total") != 0.0 || jsonOf(t, h.Val("an")) != `["chu"]` {
			t.Errorf("%s: %s", fn, jsonOf(t, h))
		}
	}

	// không dòng nào bị ẩn: y như cũ (mã không có trong danh mục = không rõ nguồn)
	_, _, reg = ownerSvc(ownerCatalog, ownerAccess{}, dongHang("A-1", "Đèn"), dongHang("Z-9", "Lạ"))
	r, err = reg.Call(ctx, "listPurchaseRequests", a, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := jsonOf(t, r); strings.Contains(got, `"an"`) || !strings.Contains(got, `"total":432`) {
		t.Errorf("không dòng nào bị ẩn: %s", got)
	}
	// cùng mã nhiều người tạo, có người bị ẩn: đóng, kể cả tên dòng trùng sản phẩm của người không bị ẩn (không chọn theo tên)
	for _, ten := range []string{"Vòi khác", "Vòi X"} {
		_, _, reg = ownerSvc(ownerCatalog, ownerAccess{}, dongHang("M-1", ten))
		if r, _ = reg.Call(ctx, "getPurchaseOrder", a, "MH-1"); r.(*omap.Map).Val("total") != 0.0 {
			t.Errorf("M-1 %q: tìm chủ mơ hồ phải ẩn", ten)
		}
	}
	// chưa nối danh mục: đóng
	_, _, reg = ownerSvc(nil, ownerAccess{}, dongHang("A-1", "Đèn"))
	if r, _ = reg.Call(ctx, "getPurchaseOrder", a, "MH-1"); r.(*omap.Map).Val("total") != 0.0 {
		t.Error("chưa nối danh mục phải ẩn")
	}
	// lỗi đọc quyền: báo lỗi, không gửi giá
	_, _, reg = ownerSvc(ownerCatalog, ownerAccess{err: errors.New("đọc quyền lỗi")}, dongHang("A-1", "Đèn"))
	if _, err := reg.Call(ctx, "getPurchaseOrder", a, "MH-1"); err == nil || err.Error() != "đọc quyền lỗi" {
		t.Errorf("lỗi đọc quyền: %v", err)
	}
}

// Gửi đơn / phiếu có sản phẩm bị ẩn giá theo người tạo: 403, không ghi gì; lỗi đọc quyền cũng từ chối.
func TestGuiTheoChu(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "user", CT: "ct"}
	don := omap.Of("orders", []any{omap.Of("supplier", "NCC", "items", []any{omap.Of("ma", "A-1", "ten", "Đèn", "sl", 1.0, "donGia", 100.0)}),
		omap.Of("supplier", "NCC 2", "items", []any{omap.Of("ma", " b-1", "ten", "Bồn cầu", "sl", 1.0, "donGia", 100.0)})})
	dx := omap.Of("loai", "ck", "items", []any{omap.Of("ma", "B-1", "ten", "Bồn cầu", "sl", 1.0, "donGiaGoc", 120.0, "donGia", 100.0)})

	s, repo, _ := ownerSvc(ownerCatalog, ownerAccess{})
	_, err := s.SendPurchaseRequestGated(ctx, a, don)
	if st, _ := apperr.Status(err); st != 403 || !strings.Contains(err.Error(), "b-1") {
		t.Errorf("gửi đơn có sản phẩm bị ẩn giá: %v", err)
	}
	if _, err := s.SendDeXuatGated(ctx, a, dx); err == nil {
		t.Error("gửi đề xuất có sản phẩm bị ẩn giá phải bị từ chối")
	} else if st, _ := apperr.Status(err); st != 403 {
		t.Errorf("gửi đề xuất có sản phẩm bị ẩn giá: %v", err)
	}
	if len(repo.ins) != 0 {
		t.Errorf("bị từ chối mà vẫn ghi: %v", repo.calls)
	}
	if err := s.chanChu(ctx, a, "", []any{omap.Of("ma", "A-1", "ten", "Đèn"), omap.Of("ma", "Z-9")}); err != nil {
		t.Errorf("không có sản phẩm bị ẩn: %v", err)
	}

	s, repo, _ = ownerSvc(ownerCatalog, ownerAccess{err: errors.New("đọc quyền lỗi")})
	if _, err := s.SendDeXuatGated(ctx, a, omap.Of("loai", "ck", "items", []any{omap.Of("ma", "A-1")})); err == nil || len(repo.ins) != 0 {
		t.Errorf("lỗi đọc quyền phải từ chối: %v", err)
	}
}

func jsonOf(t *testing.T, v any) string {
	t.Helper()
	s, err := omap.MarshalString(v)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
