package purchasing

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/server/rpc"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// ownerWorks: công tác của "c" (bị bỏ ptDgnt), "d" (bị bỏ ptDg, một có giá nhà thầu, một không), "a" (không luật).
var ownerWorks = fakeWorks{
	omap.Of("id", "ct-c", "ten", "Sơn lót\nghi chú", "dvt", "m2", "dgnt", 50.0, "dg", 80.0, "nguoiTao", "c"),
	omap.Of("id", "ct-c2", "maSP", "CT-9", "ten", "Chống thấm", "dvt", "m2", "dgnt", 70.0, "dg", 90.0, "nguoiTao", "C"),
	omap.Of("id", "ct-d", "ten", "Trát tường", "dvt", "m2", "dgnt", 40.0, "dg", 60.0, "nguoiTao", "d"),
	omap.Of("id", "ct-d0", "ten", "Ốp lát", "dvt", "", "dg", 60.0, "nguoiTao", "d"),
	omap.Of("id", "ct-a", "ten", "Xây tường", "dvt", "m3", "dgnt", 30.0, "dg", 45.0, "nguoiTao", "a"),
}

func dongCt(ten, dvt string) *omap.Map {
	return dongHang("", ten).Set("dvt", dvt)
}

// Dòng hàng không mã lấy từ công tác: tra công tác theo tên + đơn vị (mã lạ: công tác cùng mã); bị bỏ xem ptDgnt (hoặc ptDg khi
// công tác không có giá nhà thầu) -> giá dòng = 0 + "_an", tổng phiếu 0 + "an"; gửi đơn / phiếu có dòng đó bị 403.
func TestGiaTheoChuCongTac(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "admin", CT: "ct"}
	mo := func(works fakeWorks, items ...*omap.Map) *omap.Map {
		t.Helper()
		s, _, reg := ownerSvc(ownerCatalog, ownerAccess{}, items...)
		if works == nil {
			s.works = nil
		} else {
			s.works = works
		}
		r, err := reg.Call(ctx, "getDeXuat", a, "CK-1")
		if err != nil {
			t.Fatal(err)
		}
		return r.(*omap.Map)
	}
	an := func(m *omap.Map, i int) bool {
		return strings.Contains(jsonOf(t, m.Val("items").([]any)[i]), `"_an":["donGiaGoc","donGia","thanhTien"]`)
	}

	m := mo(ownerWorks, dongCt("Sơn lót", "M2"), dongCt("Trát tường", "m2"), dongCt("Ốp lát", "Cái"), dongCt("Xây tường", "m3"),
		dongHang("ct-9", "Chống thấm"), dongCt("Tự nhập", "bộ"))
	if got := jsonOf(t, m.Val("items").([]any)[0]); !strings.Contains(got, `"donGiaGoc":0,"pct":10,"donGia":0,"thanhTien":0`) || !an(m, 0) {
		t.Errorf("dòng công tác của c (bỏ ptDgnt) phải ẩn: %s", got)
	}
	if an(m, 1) {
		t.Error("công tác của d có giá nhà thầu, chỉ bỏ ptDg: giá mua thấy được")
	}
	if !an(m, 2) {
		t.Error("công tác của d không có giá nhà thầu (giá mua = đơn giá), bỏ ptDg: phải ẩn")
	}
	if an(m, 3) || an(m, 5) {
		t.Errorf("công tác không luật / dòng tự nhập phải giữ giá: %s", jsonOf(t, m))
	}
	if !an(m, 4) {
		t.Error("mã không có trong danh mục, công tác cùng mã của c: phải ẩn")
	}
	if m.Val("total") != 0.0 || jsonOf(t, m.Val("an")) != `["chu"]` {
		t.Errorf("tổng phiếu phải ẩn: %s", jsonOf(t, m))
	}

	// không có dòng bị ẩn: y như cũ
	if m := mo(ownerWorks, dongCt("Xây tường", "m3"), dongCt("Tự nhập", "bộ")); m.Has("an") || m.Val("total") != 432.0 {
		t.Errorf("không dòng nào bị ẩn: %s", jsonOf(t, m))
	}
	// chưa nối thư viện công tác: dòng không mã bị ẩn (đóng), dòng có mã trong danh mục giữ như cũ
	m = mo(nil, dongCt("Xây tường", "m3"), dongHang("A-1", "Đèn"))
	if !an(m, 0) || an(m, 1) {
		t.Errorf("thiếu WorkItems: %s", jsonOf(t, m))
	}

	// gửi: dòng không mã của công tác bị ẩn (theo tên + đơn vị hoặc ctId) -> 403, không ghi gì
	s, repo, _ := ownerSvc(ownerCatalog, ownerAccess{})
	s.works = ownerWorks
	don := omap.Of("orders", []any{omap.Of("supplier", "NCC", "items", []any{
		omap.Of("ma", "", "ten", "Sơn lót", "dvt", "m2", "sl", 1.0, "donGia", 50.0)})})
	if _, err := s.SendPurchaseRequestGated(ctx, a, don); err == nil {
		t.Error("gửi đơn có dòng công tác bị ẩn giá phải bị từ chối")
	} else if st, _ := apperr.Status(err); st != 403 {
		t.Errorf("gửi đơn có dòng công tác bị ẩn giá: %v", err)
	}
	dx := omap.Of("loai", "ck", "items", []any{omap.Of("ma", "", "ten", "Tên khác", "dvt", "m2", "extra", omap.Of("ctId", "ct-c"),
		"sl", 1.0, "donGia", 50.0)})
	if _, err := s.SendDeXuatGated(ctx, a, dx); err == nil {
		t.Error("gửi phiếu có dòng mang ctId của công tác bị ẩn phải bị từ chối")
	}
	if len(repo.ins) != 0 {
		t.Errorf("bị từ chối mà vẫn ghi: %v", repo.calls)
	}
	if err := s.chanChu(ctx, a, "", []any{omap.Of("ma", "", "ten", "Xây tường", "dvt", "m3"), omap.Of("ctId", "ct-d", "ten", "x")}); err != nil {
		t.Errorf("dòng công tác không bị ẩn: %v", err)
	}
	s.works = nil
	if err := s.chanChu(ctx, a, "", []any{omap.Of("ma", "", "ten", "Xây tường", "dvt", "m3")}); err == nil {
		t.Error("thiếu WorkItems khi có luật phải từ chối")
	}
}

// ttRepo: đơn / phiếu theo dự án + nhà cung cấp cho phiếu thanh toán.
type ttRepo struct {
	*fakeRepo
	dons    []*omap.Map
	donRows map[string][]*omap.Map
	dxs     []*omap.Map
	dxRows  map[string][]*omap.Map
}

func (r ttRepo) OrdersOfProject(context.Context, any) ([]*omap.Map, error) { return r.dons, nil }
func (r ttRepo) OrderItems(_ context.Context, ma any) ([]*omap.Map, error) {
	return r.donRows[jsval.S(ma)], nil
}
func (r ttRepo) ProposalsOfProject(context.Context, any) ([]*omap.Map, error) { return r.dxs, nil }
func (r ttRepo) ProposalItems(_ context.Context, table string, ma any) ([]*omap.Map, error) {
	return r.dxRows[table+"/"+jsval.S(ma)], nil
}
func (r ttRepo) ListProposals(context.Context, any) ([]*omap.Map, error) { return r.dxs, nil }
func (r ttRepo) ProposalByCode(_ context.Context, ma any) (*omap.Map, error) {
	for _, d := range r.dxs {
		if jsval.S(d.Val("ma_de_xuat")) == jsval.S(ma) {
			return d, nil
		}
	}
	return nil, nil
}

func dxTT(ma, ncc string) *omap.Map {
	return omap.Of("ma_de_xuat", ma, "loai", "tt", "ma_du_an", "DA1", "nha_cung_cap", ncc, "so_dong", 2.0, "tong_goc", 432.0,
		"tong_de_xuat", 432.0, "tong_cong", 432.0)
}

func dotTT(n string, pct, tien float64) *omap.Map {
	return omap.Of("ten_sp", "Đợt "+n, "ty_le_pct", pct, "thanh_tien", tien)
}

// Phiếu thanh toán (dòng "Đợt n" không mã): đơn / phiếu chiết khấu cùng dự án + nhà cung cấp có dòng bị ẩn giá theo người tạo
// -> % / tiền của đợt = 0 + "_an", tổng = 0 + "an"; nhà cung cấp khác giữ nguyên.
func TestGiaTheoChuThanhToan(t *testing.T) {
	ctx := context.Background()
	a := &actor.Actor{UID: "u", U: "an", R: "admin", CT: "ct"}
	dots := []*omap.Map{dotTT("1", 30, 129.6), dotTT("2", 70, 302.4)}
	repo := ttRepo{fakeRepo: &fakeRepo{},
		dons: []*omap.Map{omap.Of("ma_don", "MH-1", "nha_cung_cap", "NCC B"), omap.Of("ma_don", "MH-2", "nha_cung_cap", "NCC A"),
			omap.Of("ma_don", "MH-3", "nha_cung_cap", "NCC C")},
		donRows: map[string][]*omap.Map{"MH-1": {dongHang("A-1", "Đèn"), dongHang("B-1", "Bồn cầu")},
			"MH-2": {dongHang("A-1", "Đèn")}, "MH-3": {dongHang("A-1", "Đèn")}},
		dxs: []*omap.Map{dxTT("TT-B", "NCC B "), dxTT("TT-A", "NCC A"), dxTT("TT-C", "NCC C"),
			omap.Of("ma_de_xuat", "CK-C", "loai", "ck", "ma_du_an", "DA1", "nha_cung_cap", "NCC C")},
		dxRows: map[string][]*omap.Map{tblDxTT + "/TT-B": dots, tblDxTT + "/TT-A": dots, tblDxTT + "/TT-C": dots,
			tblDxCK + "/CK-C": {dongCt("Sơn lót", "m2")}},
	}
	s, _, _, _ := unitSvc(&fakeRepo{}, "")
	// DA1 có một dòng bóc tách không bị ẩn (dự án không còn dòng nào -> mơ hồ, mọi phiếu TT bị ẩn: TestRA7XoaDuAnLoTT)
	s.repo, s.access, s.catalog, s.works = repo, ownerAccess{}, ownerCatalog, ownerWorks
	s.lines = fakeLines{"DA1": {btLine("A-1", "Đèn", "Cái", "NCC A", nil)}}
	reg := rpc.NewRegistry()
	s.RegisterRPC(reg)

	for _, c := range []struct {
		ma string
		an bool
	}{{"TT-B", true}, {"TT-A", false}, {"TT-C", true}} {
		r, err := reg.Call(ctx, "getDeXuat", a, c.ma)
		if err != nil {
			t.Fatal(err)
		}
		m := r.(*omap.Map)
		got := jsonOf(t, m)
		if !c.an {
			if m.Has("an") || !strings.Contains(got, `"pct":30,"donGia":0,"thanhTien":129.6`) || m.Val("total") != 432.0 {
				t.Errorf("%s phải giữ nguyên: %s", c.ma, got)
			}
			continue
		}
		it := jsonOf(t, m.Val("items").([]any)[1])
		if !strings.Contains(it, `"pct":0,"donGia":0,"thanhTien":0`) || !strings.HasSuffix(it, `"_an":["pct","thanhTien"]}`) {
			t.Errorf("%s đợt 2: %s", c.ma, it)
		}
		if m.Val("total") != 0.0 || m.Val("tongGoc") != 0.0 || m.Val("tongDeXuat") != 0.0 || jsonOf(t, m.Val("an")) != `["chu"]` {
			t.Errorf("%s tổng phải ẩn: %s", c.ma, got)
		}
	}
	// danh sách của Admin (đầu phiếu không kèm dòng) và danh sách theo dự án
	r, err := reg.Call(ctx, "listDeXuat", a, nil)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := reg.Call(ctx, "getDeXuatList", a, "DA1")
	if err != nil {
		t.Fatal(err)
	}
	for _, list := range [][]any{r.([]any), r2.([]any)} {
		for i, want := range []bool{true, false, true} {
			if h := list[i].(*omap.Map); h.Has("an") != want || (want && h.Val("total") != 0.0) {
				t.Errorf("danh sách %s: %s", h.Val("ma"), jsonOf(t, h))
			}
		}
	}
}
