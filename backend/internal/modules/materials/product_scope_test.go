package materials

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// pvScope: bộ đọc phạm vi giả (N60).
type pvScope struct {
	p   contracts.ProductScope
	err error
}

func (f pvScope) ProductScopeOf(context.Context, *actor.Actor) (contracts.ProductScope, error) {
	return f.p, f.err
}

var pvNV = &actor.Actor{UID: "N1", U: "nv", R: "staff", CT: "c1"}

// pvSvc: công ty c1 dùng kho chung Dezon (dz); SP 1 do nv tạo, SP 2 do người khác tạo, SP 9 thuộc kho chung.
func pvSvc(scope contracts.ProductScopeReader) (*Service, *pcRepo, context.Context) {
	own := []*omap.Map{
		omap.Of("id", 1.0, "ma_sp", "A-1", "ten_sp", "Đèn A", "cong_ty_id", "c1", "nguoi_tao", "NV", "thuong_hieu", "TH", "nganh", "den"),
		omap.Of("id", 2.0, "ma_sp", "B-2", "ten_sp", "Đèn B", "cong_ty_id", "c1", "nguoi_tao", "khac", "thuong_hieu", "TH", "nganh", "den"),
	}
	dz := omap.Of("id", 9.0, "ma_sp", "DZ-9", "ten_sp", "Đèn Dezon", "cong_ty_id", "dz", "nguoi_tao", "dzb", "thuong_hieu", "TH", "nganh", "den")
	r := &pcRepo{sel: func(table, filter string, noScope bool) []*omap.Map {
		switch table {
		case "cong_ty":
			if filter == "la_cong_ty_chinh=is.true" {
				return []*omap.Map{omap.Of("id", "dz")}
			}
			return []*omap.Map{omap.Of("id", "c1", "dung_sp_dezon", true)}
		case "db_san_pham":
			if strings.Contains(filter, "cong_ty_id=eq.dz") {
				return []*omap.Map{dz.Clone()}
			}
			ds := own
			if noScope {
				ds = append(append([]*omap.Map{}, own...), dz)
			}
			out := []*omap.Map{}
			for _, x := range ds {
				id, ma := "id=eq."+jsval.ToString(x.Val("id")), "ma_sp=eq."+jsval.S(x.Val("ma_sp"))
				if filter == "" || filter == id || filter == ma || strings.HasPrefix(filter, ma+"&") || strings.Contains(filter, "id=in.") {
					out = append(out, x.Clone())
				}
			}
			return out
		}
		return nil
	}}
	s, _ := newSvc(r, nil)
	s.scope = scope
	return s, r, tenant.With(context.Background(), tenant.Ctx{UID: "N1", Role: "staff", CongTyID: "c1"})
}

func pvMa(list []any) string {
	var ms []string
	for _, x := range list {
		ms = append(ms, jsval.S(jsval.AsMap(x).Val("ma")))
	}
	return strings.Join(ms, ",")
}

// Danh sách sản phẩm cắt theo phạm vi: own chỉ SP mình nhập (+ Kho Dezon khi bật), none rỗng, !dezon bỏ dòng kho chung.
func TestProductScopeList(t *testing.T) {
	for _, c := range []struct {
		mode  string
		dezon bool
		want  string
	}{
		{"all", true, "A-1,B-2,DZ-9"}, {"", true, "A-1,B-2,DZ-9"}, {"own", true, "A-1,DZ-9"}, {"own", false, "A-1"},
		{"none", true, ""}, {"all", false, "A-1,B-2"},
	} {
		s, _, ctx := pvSvc(pvScope{p: contracts.ProductScope{Mode: c.mode, Dezon: c.dezon}})
		got, err := s.GetProductsFor(ctx, pvNV)
		if err != nil || pvMa(got) != c.want {
			t.Errorf("%s/%v: %v %q, muốn %q", c.mode, c.dezon, err, pvMa(got), c.want)
		}
		// bootstrap (projects) cắt qua VisibleProductsErr
		full, _ := s.GetProductsCached(ctx)
		ms := make([]*omap.Map, len(full))
		for i, x := range full {
			ms[i] = x.(*omap.Map)
		}
		vis, err := s.VisibleProductsErr(ctx, pvNV, ms)
		vs := make([]any, len(vis))
		for i, x := range vis {
			vs[i] = x
		}
		if err != nil || pvMa(vs) != c.want {
			t.Errorf("VisibleProductsErr %s/%v: %v %q", c.mode, c.dezon, err, pvMa(vs))
		}
		if lim, err := s.CatalogLimited(ctx, pvNV); err != nil || lim != (c.want != "A-1,B-2,DZ-9") {
			t.Errorf("CatalogLimited %s/%v: %v %v", c.mode, c.dezon, lim, err)
		}
		if len(full) != 3 {
			t.Errorf("cache dùng chung bị sửa: %d", len(full))
		}
	}
}

// Không giới hạn (admin, super, chưa đặt): không thêm lệnh đọc database nào so với chưa nối phạm vi.
func TestProductScopeKhongDocThem(t *testing.T) {
	run := func(scope contracts.ProductScopeReader) (string, int) {
		s, r, ctx := pvSvc(scope)
		got, err := s.GetProductsFor(ctx, pvNV)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.GetDbProductFor(ctx, pvNV, "2"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.GetComboFor(ctx, pvNV, "2"); err != nil {
			t.Fatal(err)
		}
		return pvMa(got), len(r.calls)
	}
	m0, n0 := run(nil)
	m1, n1 := run(pvScope{p: contracts.ProductScope{Mode: "all", Dezon: true}})
	if m0 != m1 || n0 != n1 {
		t.Errorf("không giới hạn phải như chưa nối: %q/%d vs %q/%d", m0, n0, m1, n1)
	}
}

// Đọc phạm vi lỗi -> trả lỗi, không trả danh mục đầy đủ.
func TestProductScopeLoi(t *testing.T) {
	boom := errors.New("đọc phạm vi lỗi")
	s, _, ctx := pvSvc(pvScope{err: boom})
	if l, err := s.GetProductsFor(ctx, pvNV); err == nil || l != nil {
		t.Errorf("GetProductsFor: %v %v", err, l)
	}
	if p, err := s.GetDbProductFor(ctx, pvNV, "1"); err == nil || p != nil {
		t.Errorf("GetDbProductFor: %v %v", err, p)
	}
	full, _ := s.GetProductsCached(ctx)
	ms := []*omap.Map{full[0].(*omap.Map)}
	if _, err := s.VisibleProductsErr(ctx, pvNV, ms); err == nil {
		t.Error("VisibleProductsErr phải lỗi")
	}
	if out := s.VisibleProducts(ctx, pvNV, ms); len(out) != 0 {
		t.Errorf("VisibleProducts lỗi phạm vi phải đóng hết: %d", len(out))
	}
	if _, err := s.UpdateProductGated(ctx, pvNV, "1", omap.Of("TÊN SẢN PHẨM", "x")); err == nil {
		t.Error("sửa khi đọc phạm vi lỗi phải bị từ chối")
	}
}

// Xem / sửa / xoá / duyệt / combo / biến thể / lịch sử sản phẩm ngoài phạm vi = như không có (404); trong phạm vi như cũ.
func TestProductScopeMotSP(t *testing.T) {
	s, r, ctx := pvSvc(pvScope{p: contracts.ProductScope{Mode: "own", Dezon: true}})
	if p, err := s.GetDbProductFor(ctx, pvNV, "2"); err != nil || p != nil {
		t.Errorf("xem SP người khác: %v %s", err, js(p))
	}
	if p, err := s.GetDbProductFor(ctx, pvNV, "1"); err != nil || p == nil {
		t.Errorf("xem SP mình: %v %v", err, p)
	}
	if l, err := s.GetBienTheFor(ctx, pvNV, "2"); err != nil || len(l) != 0 {
		t.Errorf("biến thể SP người khác: %v %s", err, js(l))
	}
	if l, err := s.GetProductHistoryFor(ctx, pvNV, "B-2"); err != nil || len(l) != 0 {
		t.Errorf("lịch sử SP người khác: %v %s", err, js(l))
	}
	n := len(r.calls)
	ghi := func() int {
		c := 0
		for _, x := range r.calls[n:] {
			if !strings.HasPrefix(x, "select ") {
				c++
			}
		}
		return c
	}
	is404 := func(name string, err error) {
		t.Helper()
		if st, _ := apperr.Status(err); st != 404 {
			t.Errorf("%s: muốn 404, được %v", name, err)
		}
	}
	_, err := s.UpdateProductGated(ctx, pvNV, "2", omap.Of("TÊN SẢN PHẨM", "x"))
	is404("sửa", err)
	if err == nil || err.Error() != loiKhongThaySP {
		t.Errorf("câu lỗi sửa: %v", err)
	}
	_, err = s.DeleteDbProduct(ctx, pvNV, "2")
	is404("xoá", err)
	_, err = s.RequestDeleteProducts(ctx, pvNV, []any{omap.Of("maSP", "B-2", "id", "2", "ten", "Đèn B")}, "trùng")
	is404("yêu cầu xoá", err)
	_, err = s.SetComboGated(ctx, pvNV, "2", []any{})
	is404("combo", err)
	_, err = s.SetBienTheGated(ctx, pvNV, "2", []any{})
	is404("biến thể", err)
	_, err = s.SetComboGated(ctx, pvNV, "1", []any{omap.Of("id", 2.0)})
	is404("combo thêm SP người khác", err)
	if res, err := s.SetSpDuyet(ctx, pvNV, []any{"2"}, true); err != nil || !strings.Contains(js(res), "Không tìm thấy sản phẩm") {
		t.Errorf("duyệt SP người khác: %v %s", err, js(res))
	}
	if res, err := s.SetYeuThich(ctx, pvNV, []any{"2"}, true); err != nil || !strings.Contains(js(res), "Không tìm thấy sản phẩm") {
		t.Errorf("yêu thích SP người khác: %v %s", err, js(res))
	}
	// lưu trúng mã + thương hiệu của SP người khác: không cập nhật
	if _, err := s.SaveDbProduct(ctx, pvNV, omap.Of("TÊN SẢN PHẨM", "Đèn B", nhanMa, "B-2", "THƯƠNG HIỆU", "TH", "NGÀNH", "den"), nil); err == nil {
		t.Error("lưu trúng SP người khác phải bị chặn")
	}
	if c := ghi(); c != 0 {
		t.Errorf("ngoài phạm vi không được ghi: %v", r.calls[n:])
	}
}

// Xuất Excel bị cắt theo phạm vi.
func TestProductScopeExport(t *testing.T) {
	for _, c := range []struct {
		p    contracts.ProductScope
		want int
	}{{contracts.ProductScope{Mode: "own", Dezon: false}, 1}, {contracts.ProductScope{Mode: "none", Dezon: true}, 0},
		{contracts.ProductScope{Mode: "all", Dezon: true}, 3}} {
		s, _, ctx := pvSvc(pvScope{p: c.p})
		pv, err := s.phamViCua(ctx, pvNV)
		if err != nil {
			t.Fatal(err)
		}
		res, err := s.exportProductsPV(ctx, nil, nil, nil, pv)
		if err != nil || res.Count != c.want {
			t.Errorf("%+v: %v %v", c.p, err, res)
		}
	}
}

// Không thấy Kho SP Dezon: sao chép SP kho chung như không có trong kho.
func TestProductScopeSaoChep(t *testing.T) {
	s, r, ctx := pvSvc(pvScope{p: contracts.ProductScope{Mode: "all", Dezon: false}})
	s.access = itemAccess{}
	n := len(r.calls)
	ad := &actor.Actor{UID: "A1", U: "ad", R: "admin", CT: "c1"} // bộ đọc giả trả phạm vi bất kể vai trò; admin để qua quyền sao chép
	if _, err := s.CopySharedProduct(ctx, ad, "9"); err == nil || err.Error() != loiKhongCoTrongKho {
		t.Errorf("sao chép khi không thấy Kho Dezon: %v", err)
	}
	for _, x := range r.calls[n:] {
		if !strings.HasPrefix(x, "select ") {
			t.Errorf("không được ghi: %s", x)
		}
	}
	s, _, ctx = pvSvc(pvScope{p: contracts.ProductScope{Mode: "own", Dezon: true}})
	s.access = itemAccess{}
	if _, err := s.CopySharedProduct(ctx, ad, "9"); err != nil && err.Error() == loiKhongCoTrongKho {
		t.Errorf("thấy Kho Dezon thì phải sao chép được: %v", err)
	}
}

// CachedViewer (Dezbot): lần sau không đọc lại danh mục, vẫn cắt quyền theo từng lần gọi, thấy ngay sản phẩm sau khi cache bị xoá.
func TestCachedViewer(t *testing.T) {
	s, r, ctx := pvSvc(pvScope{p: contracts.ProductScope{Mode: "all", Dezon: true}})
	doc := func(want string) {
		t.Helper()
		if got, err := s.CachedViewer().GetProductsFor(ctx, pvNV); err != nil || pvMa(got) != want {
			t.Errorf("%v %q, muốn %q", err, pvMa(got), want)
		}
	}
	docDB := func() (n int) {
		for _, c := range r.calls {
			if strings.Contains(fmt.Sprint(c), "db_san_pham") {
				n++
			}
		}
		return n
	}
	doc("A-1,B-2,DZ-9")
	n := docDB()
	doc("A-1,B-2,DZ-9")
	s.scope = pvScope{p: contracts.ProductScope{Mode: "own"}} // người khác quyền, cùng cache
	doc("A-1")
	if docDB() != n || n == 0 {
		t.Errorf("đọc lại danh mục: %d -> %d", n, docDB())
	}
	cu := r.sel
	r.sel = func(table, filter string, noScope bool) []*omap.Map {
		out := cu(table, filter, noScope)
		if table == "db_san_pham" && filter == "" {
			out[0].Set("ma_sp", "A-MOI")
		}
		return out
	}
	s.cacheClear() // như mọi đường ghi sản phẩm
	doc("A-MOI")
	s.scope = pvScope{err: errors.New("lỗi đọc phạm vi")}
	if l, err := s.CachedViewer().GetProductsFor(ctx, pvNV); err == nil || l != nil {
		t.Errorf("lỗi quyền phải trả lỗi: %v %v", err, l)
	}
}

// CachedViewer phải giữ quyền sửa / duyệt như Service: assistant hỏi qua type assertion, thiếu thì thẻ Dezbot mất nút Sửa.
func TestCachedViewerGiuQuyen(t *testing.T) {
	s, _, ctx := pvSvc(pvScope{p: contracts.ProductScope{Mode: "all"}})
	v := s.CachedViewer()
	p, ok := v.(contracts.ProductPerms)
	if !ok {
		t.Fatal("CachedViewer thiếu SpPerms")
	}
	if edit, _, _, err := p.SpPerms(ctx, &actor.Actor{UID: "A1", R: "admin", CT: "c1"}); err != nil || !edit {
		t.Errorf("admin phải sửa được: %v %v", edit, err)
	}
	if edit, _, _, err := p.SpPerms(ctx, nil); err != nil || edit {
		t.Errorf("chưa đăng nhập không được sửa: %v %v", edit, err)
	}
	if _, ok := v.(interface {
		SpApprovalRights(context.Context, *actor.Actor) (bool, bool, error)
	}); !ok {
		t.Error("CachedViewer thiếu SpApprovalRights")
	}
}

// ctxRepo: như database thật, đọc bằng ctx đã huỷ thì lỗi.
type ctxRepo struct{ *pcRepo }

func (r ctxRepo) Select(ctx context.Context, table string, opt ...database.SelectOpt) ([]*omap.Map, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return r.pcRepo.Select(ctx, table, opt...)
}

// Người hỏi Dezbot bấm Dừng giữa lúc nạp danh mục: cache chung của công ty vẫn nạp đủ, không lưu bản thiếu.
func TestNapCacheKhongHuyTheoNguoiHoi(t *testing.T) {
	s, r, ctx := pvSvc(pvScope{p: contracts.ProductScope{Mode: "all", Dezon: true}})
	s.repo = ctxRepo{r}
	ctx, huy := context.WithCancel(ctx)
	huy()
	if l, err := s.getProducts(ctx); err != nil || pvMa(l) != "A-1,B-2,DZ-9" {
		t.Errorf("%v %q", err, pvMa(l))
	}
}
