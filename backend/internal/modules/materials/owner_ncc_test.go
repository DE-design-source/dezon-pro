package materials

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"qspro-backend/internal/modules/categories"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// N47 - giới hạn xem giá theo nhà cung cấp: người xem "an" chỉ được mở NCC Y. Sản phẩm do B tạo thuộc NCC X (ẩn giá), do B tạo
// thuộc NCC Y (thấy giá), do chính an tạo thuộc NCC X (thấy giá), không rõ người tạo thuộc NCC X (ẩn giá).
var (
	nccMoY   = &nccLuat{u: "an", mo: tap("ncc y")}
	spNccX   = spB.Clone().Set("nha_cung_cap", "NCC X")
	spNccY   = spB.Clone().Set("id", 10.0).Set("ma_sp", "A-10").Set("nha_cung_cap", "NCC Y")
	spNccMin = spA.Clone().Set("nha_cung_cap", "NCC X")
	spNccCu  = spMau.Clone().Set("id", 11.0).Set("ma_sp", "A-11").Set("nguoi_tao", "").Set("nha_cung_cap", "NCC X")
)

const loiNccB = "Bạn chưa được cấp quyền sửa Nhà cung cấp của sản phẩm do B tạo"

func nccSvc(ncc *nccLuat, loi error, rows ...*omap.Map) (*Service, *suaRepo, context.Context) {
	s, r, ctx := chuSvc(nil, loi, rows...)
	s.access = chuAccess{ncc: ncc, loi: loi}
	return s, r, ctx
}

func TestNccVisible(t *testing.T) {
	s, r, ctx := nccSvc(nccMoY, nil)
	list := []any{prodToObj(spNccX), prodToObj(spNccY), prodToObj(spNccMin), prodToObj(spNccCu)}
	out, err := s.visibleAny(ctx, itemActor, list, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range []int{0, 3} {
		p := out[i].(*omap.Map)
		if p.Val("giaBanLe") != 0.0 || p.Val("donGiaVon") != 0.0 || p.Val("ckDaiLy") != 0.0 || p.Val("ncc") != "NCC X" {
			t.Errorf("dòng %d: %s", i, js(p))
		}
		if got := strs(p.Val("_an")); got != "giaBanLe,ckDaiLy,donGiaVon,donGiaBan" {
			t.Errorf("dòng %d _an = %s", i, got)
		}
		if !strings.Contains(","+strs(p.Val("_khoa"))+",", ",ncc,") {
			t.Errorf("dòng %d phải khoá NCC: %s", i, strs(p.Val("_khoa")))
		}
		raw := p.Val("raw").(*omap.Map)
		if raw.Val("gia_ban_le") != "" || raw.Val("gia_ban_bo_nguon") != "" || raw.Val("nha_cung_cap") != "NCC X" ||
			!strings.Contains(strs(raw.Val("_an")), "gia_ban_bo_nguon") {
			t.Errorf("dòng %d raw: %s", i, js(raw))
		}
	}
	for _, i := range []int{1, 2} {
		if out[i] != list[i] {
			t.Errorf("dòng %d (NCC được mở / của chính mình) phải giữ nguyên: %s", i, js(out[i]))
		}
	}
	if len(r.calls) > 0 {
		t.Errorf("đọc thêm database: %v", r.calls)
	}
	// lỗi đọc quyền ở VisibleProducts: đóng cả sản phẩm không rõ người tạo, giữ sản phẩm của chính mình
	s.access = chuAccess{loi: errLuatChu}
	ds := []*omap.Map{prodToObj(spNccMin), prodToObj(spNccCu)}
	dong := s.VisibleProducts(ctx, itemActor, ds)
	if dong[0].Has("_an") || !dong[1].Has("_an") {
		t.Errorf("VisibleProducts lỗi quyền: %s", js(dong))
	}
}

func TestNccDbProduct(t *testing.T) {
	s, _, ctx := nccSvc(nccMoY, nil, spNccX)
	tho, err := s.GetDbProductFor(ctx, itemActor, "7")
	if err != nil {
		t.Fatal(err)
	}
	j := js(tho)
	if !strings.Contains(j, `"gia_ban_le":0`) || strings.Contains(j, "1000000") || strings.Contains(j, "700000") ||
		!strings.Contains(j, `"nha_cung_cap":"NCC X"`) || !strings.Contains(strs(tho.Val("_khoa")), "nha_cung_cap") {
		t.Errorf("NCC X: %s", j)
	}
	s, _, ctx = nccSvc(nccMoY, nil, spNccY)
	if tho, _ := s.GetDbProductFor(ctx, itemActor, "10"); tho.Has("_an") || tho.Val("gia_ban_le") != 1000000.0 {
		t.Errorf("NCC Y: %s", js(tho))
	}
	// combo: sản phẩm đi kèm thuộc NCC bị ẩn
	s, _, ctx = nccSvc(nccMoY, nil, spNccY, spNccX)
	if l, err := s.GetComboFor(ctx, itemActor, "10"); err != nil || len(l) == 0 || strings.Contains(js(l), "1000000") || !strings.Contains(js(l), `"_an"`) {
		t.Errorf("combo: %v %s", err, js(l))
	}
}

func TestNccExport(t *testing.T) {
	s, _, ctx := nccSvc(nccMoY, nil, spNccX, spNccY, spNccMin)
	chu, err := s.luatChu(ctx, itemActor)
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.exportProducts(ctx, nil, nil, chu)
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(res.Buf))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, _ := f.GetRows(exportSheet)
	cot := map[string]int{}
	for i, h := range rows[0] {
		cot[h] = i
	}
	o := func(r int, h string) string {
		if i := cot[h]; i < len(rows[r]) {
			return rows[r][i]
		}
		return ""
	}
	if o(1, "GIÁ BÁN LẺ") != "" || o(1, "CHIẾT KHẤU ĐẠI LÝ (%)") != "" || o(1, "NHÀ CUNG CẤP") != "NCC X" {
		t.Errorf("dòng NCC X: %v", rows[1])
	}
	if o(2, "GIÁ BÁN LẺ") != "1000000" || o(3, "GIÁ BÁN LẺ") != "1000000" {
		t.Errorf("dòng NCC Y / của chính mình: %v | %v", rows[2], rows[3])
	}
}

func TestNccUpdate(t *testing.T) {
	upd := func(sp, data *omap.Map) ([]*omap.Map, error) {
		s, r, ctx := nccSvc(nccMoY, nil, sp)
		_, err := s.UpdateProductGated(ctx, itemActor, sp.Val("id"), data)
		return r.va, err
	}
	// NCC bị ẩn: giá gửi lên bị bỏ, không đè giá đang lưu
	va, err := upd(spNccX, omap.Of("TÊN SẢN PHẨM", "Đèn A", "GHI CHÚ", "mới", "GIÁ BÁN LẺ", "5", "CHIẾT KHẤU ĐẠI LÝ (%)", "1", "GIÁ BÁN BỘ NGUỒN", "2"))
	if err != nil || len(va) != 1 || va[0].Has("gia_ban_le") || va[0].Has("ck_dai_ly_pct") || va[0].Has("gia_ban_bo_nguon") {
		t.Fatalf("%v %s", err, js(va))
	}
	// gửi lại NCC cũ: được
	if _, err := upd(spNccX, omap.Of("NHÀ CUNG CẤP", "NCC X", "TÊN SẢN PHẨM", "Đèn A")); err != nil {
		t.Error(err)
	}
	// đổi NCC: ẩn -> mở, mở -> ẩn đều 403, không ghi
	for _, c := range []struct {
		sp  *omap.Map
		ncc string
	}{{spNccX, "NCC Y"}, {spNccX, ""}, {spNccY, "NCC X"}} {
		if va, err := upd(c.sp, omap.Of("NHÀ CUNG CẤP", c.ncc)); !la403(err, loiNccB) || len(va) > 0 {
			t.Errorf("%v -> %q: %v %s", c.sp.Val("nha_cung_cap"), c.ncc, err, js(va))
		}
	}
	// NCC được mở: sửa giá như thường
	if va, err := upd(spNccY, omap.Of("GIÁ BÁN LẺ", "5")); err != nil || len(va) != 1 || va[0].Val("gia_ban_le") != 5.0 {
		t.Errorf("%v %s", err, js(va))
	}
	// sản phẩm của chính mình: đổi NCC, sửa giá tự do
	if va, err := upd(spNccMin, omap.Of("NHÀ CUNG CẤP", "NCC Z", "GIÁ BÁN LẺ", "5")); err != nil || len(va) != 1 ||
		va[0].Val("nha_cung_cap") != "NCC Z" || va[0].Val("gia_ban_le") != 5.0 {
		t.Errorf("%v %s", err, js(va))
	}
	// không rõ người tạo: câu lỗi không có tên
	if _, err := upd(spNccCu, omap.Of("NHÀ CUNG CẤP", "NCC Y")); !la403(err, "Bạn chưa được cấp quyền sửa Nhà cung cấp của sản phẩm này") {
		t.Error(err)
	}
	// lỗi đọc quyền: từ chối
	s, r, ctx := nccSvc(nccMoY, errLuatChu, spNccX)
	if _, err := s.UpdateProductGated(ctx, itemActor, "7", omap.Of("TÊN SẢN PHẨM", "X")); !errors.Is(err, errLuatChu) || len(r.va) > 0 {
		t.Error(err)
	}
}

func TestNccSave(t *testing.T) {
	save := func(ncc *nccLuat, sp, data *omap.Map) (*suaRepo, error) {
		var rows []*omap.Map
		if sp != nil {
			rows = append(rows, sp)
		}
		s, r, ctx := nccSvc(ncc, nil, rows...)
		_, err := s.SaveDbProduct(ctx, itemActor, data, nil)
		return r, err
	}
	d := func(ncc string) *omap.Map {
		return omap.Of("TÊN SẢN PHẨM", "Đèn A", "MÃ SẢN PHẨM", "A-1", "THƯƠNG HIỆU", "Duhal", "NHÀ CUNG CẤP", ncc,
			"GIÁ BÁN LẺ", 5.0, "CHIẾT KHẤU ĐẠI LÝ (%)", 9.0)
	}
	// trúng sản phẩm của B thuộc NCC bị ẩn: giữ giá đang lưu
	r, err := save(nccMoY, spNccX, d("NCC X").Set("GHI CHÚ", "mới"))
	if err != nil || len(r.va) != 1 || r.va[0].Val("gia_ban_le") != 1000000.0 || r.va[0].Val("ck_dai_ly_pct") != 30.0 {
		t.Fatalf("%v %s", err, js(r.va))
	}
	// sản phẩm chưa ghi NCC ("" chưa mở) trúng thân có NCC Y: không được gán NCC để mở giá
	if r, err := save(nccMoY, spB.Clone().Set("nha_cung_cap", ""), d("NCC Y")); !la403(err, loiNccB) || len(r.va) > 0 {
		t.Errorf("gán NCC mở: %v %s", err, js(r.va))
	}
	// "" được mở: không được chuyển sang NCC X đang ẩn
	moRong := &nccLuat{u: "an", mo: tap("", "ncc y")}
	if r, err := save(moRong, spB.Clone().Set("nha_cung_cap", ""), d("NCC X")); !la403(err, loiNccB) || len(r.va) > 0 {
		t.Errorf("gán NCC ẩn: %v %s", err, js(r.va))
	}
	// tạo mới: người tạo là chính mình, giá ghi như gửi
	if r, err := save(nccMoY, nil, d("NCC X")); err != nil || !strings.Contains(strings.Join(r.ghi(), "\n"), `"gia_ban_le":5`) {
		t.Errorf("tạo mới: %v %v", err, r.ghi())
	}
}

func TestNccChanXoaBienThe(t *testing.T) {
	loiXoa := "Bạn chưa được cấp quyền xem đủ sản phẩm do B tạo nên không xoá / đổi mã được"
	xoa := func(sp *omap.Map) (*suaRepo, error) {
		s, r, ctx := nccSvc(nccMoY, nil, sp)
		_, err := s.DeleteDbProduct(ctx, itemActor, sp.Val("id"))
		return r, err
	}
	if r, err := xoa(spNccX); !la403(err, loiXoa) || coGhi(r, "remove") {
		t.Errorf("%v %v", err, r.ghi())
	}
	if r, err := xoa(spNccCu); !la403(err, "Bạn chưa được cấp quyền xem đủ sản phẩm này nên không xoá / đổi mã được") || coGhi(r, "remove") {
		t.Errorf("%v %v", err, r.ghi())
	}
	if r, err := xoa(spNccY); err != nil || !coGhi(r, "remove db_san_pham") {
		t.Errorf("%v %v", err, r.ghi())
	}
	// yêu cầu xoá
	s, r, ctx := nccSvc(nccMoY, nil, spNccX)
	if _, err := s.RequestDeleteProducts(ctx, itemActor, []any{omap.Of("maSP", "A-1", "id", "7")}, nil); !la403(err, loiXoa) || coGhi(r, "insert delete_requests") {
		t.Errorf("yêu cầu xoá: %v %v", err, r.ghi())
	}
	// biến thể: gom sản phẩm của B thuộc NCC bị ẩn
	for _, c := range []struct {
		sp  *omap.Map
		loi string
	}{{spNccX, "Bạn chưa được cấp quyền xem đủ sản phẩm do B tạo nên không gom / bỏ biến thể được"}, {spNccY, ""}} {
		s, r := btSvc(nil, c.sp.Clone().Set("nhom_bt", nil), spA.Clone().Set("nhom_bt", nil))
		s.access = chuAccess{ncc: nccMoY}
		_, err := s.SetBienTheGated(ctx, itemActor, "8", []any{c.sp.Val("id")})
		if c.loi == "" {
			if err != nil || len(r.va) == 0 {
				t.Errorf("biến thể NCC mở: %v", err)
			}
		} else if !la403(err, c.loi) || len(r.va) > 0 {
			t.Errorf("biến thể NCC ẩn: %v", err)
		}
	}
}

func TestNccSaoChep(t *testing.T) {
	chay := func(ncc string) string {
		src := omap.Of("id", 55.0, "ma_sp", "DZ-1", "ten_sp", "Đèn Dezon", "cong_ty_id", "dz", "nganh", "den", "gia_ban_le", 100000.0,
			"gia_dai_ly", 90000.0, "ck_dai_ly_pct", 10.0, "thuong_hieu", "Dz", "nha_cung_cap", ncc, "nguoi_tao", "dzb")
		r := &pcRepo{sel: func(table, filter string, noScope bool) []*omap.Map {
			switch {
			case table == "cong_ty" && filter == "id=eq.c1":
				return []*omap.Map{omap.Of("id", "c1", "dung_sp_dezon", true)}
			case table == "cong_ty" && filter == "la_cong_ty_chinh=is.true":
				return []*omap.Map{omap.Of("id", "dz")}
			case table == "db_san_pham" && noScope:
				return []*omap.Map{src.Clone()}
			}
			return nil
		}}
		s, _ := newSvc(r, nil)
		s.access = chuAccess{ncc: nccMoY}
		ctx := tenant.With(context.Background(), tenant.Ctx{UID: "A1", Role: "admin", CongTyID: "c1"})
		if _, err := s.CopySharedProduct(ctx, itemActor, "55"); err != nil {
			t.Fatal(err)
		}
		return strings.Join(r.ghi(), "\n")
	}
	if ghi := chay("NCC X"); strings.Contains(ghi, "gia_ban_le") || strings.Contains(ghi, "ck_dai_ly_pct") || !strings.Contains(ghi, `"nha_cung_cap":"NCC X"`) {
		t.Errorf("NCC ẩn: %s", ghi)
	}
	if ghi := chay("NCC Y"); !strings.Contains(ghi, `"gia_ban_le":100000`) {
		t.Errorf("NCC mở: %s", ghi)
	}
}

// Lịch sử: sản phẩm đang thuộc NCC Y (mở) nhưng từng thuộc NCC X (ẩn) -> dòng giá trong lịch sử bị bỏ.
func TestNccLichSu(t *testing.T) {
	s, reg, r, ctx := itemSvc(itemAccess{}, spNccY)
	s.access = chuAccess{ncc: nccMoY}
	goc := r.pcRepo.sel
	var doiNcc []*omap.Map
	r.pcRepo.sel = func(table, filter string, noScope bool) []*omap.Map {
		if table == "db_san_pham_history" && strings.Contains(filter, "field=in") {
			return nil
		}
		if table == "db_san_pham_history" && strings.Contains(filter, "field=eq.") {
			return doiNcc
		}
		return goc(table, filter, noScope)
	}
	call := func() string {
		t.Helper()
		out, err := reg.Call(ctx, "getProductHistory", itemActor, "A-10")
		if err != nil {
			t.Fatal(err)
		}
		return js(out)
	}
	if ls := call(); !strings.Contains(ls, "GIÁ BÁN LẺ") || !strings.Contains(ls, "BỘ NGUỒN") {
		t.Errorf("chưa từng đổi NCC: %s", ls)
	}
	doiNcc = []*omap.Map{omap.Of("field", categories.LabelOf("nha_cung_cap"), "old_value", "NCC X", "new_value", "NCC Y")}
	if ls := call(); strings.Contains(ls, "GIÁ BÁN LẺ") || strings.Contains(ls, "CHIẾT KHẤU") || strings.Contains(ls, "BỘ NGUỒN") ||
		!strings.Contains(ls, "THƯƠNG HIỆU") {
		t.Errorf("từng thuộc NCC X: %s", ls)
	}
	// quá nhiều dòng đổi NCC (không chắc đọc đủ): đóng, ẩn giá dù mọi dòng đọc được đều là NCC mở
	nhieu := func(n int) []*omap.Map {
		out := make([]*omap.Map, n)
		for i := range out {
			out[i] = omap.Of("field", categories.LabelOf("nha_cung_cap"), "old_value", "NCC Y", "new_value", "NCC Y")
		}
		return out
	}
	doiNcc = nhieu(lsNccToiDa - 1)
	if ls := call(); !strings.Contains(ls, "GIÁ BÁN LẺ") {
		t.Errorf("đọc đủ, NCC mở: %s", ls)
	}
	doiNcc = nhieu(lsNccToiDa)
	if ls := call(); strings.Contains(ls, "GIÁ BÁN LẺ") || strings.Contains(ls, "CHIẾT KHẤU") {
		t.Errorf("chạm giới hạn đọc phải đóng: %s", ls)
	}
}

// Nhập liệu (SaveDbProduct) đổi NCC của dòng có sẵn phải ghi dòng lịch sử đổi NCC (anLichSu dựa vào đó).
func TestNccSaveGhiLichSuDoiNcc(t *testing.T) {
	nhan := categories.LabelOf("nha_cung_cap")
	luu := func(nccCu, nccMoi string) string {
		t.Helper()
		s, r, ctx := nccSvc(nccMoY, nil, spA.Clone().Set("nha_cung_cap", nccCu))
		data := omap.Of("TÊN SẢN PHẨM", "Đèn A", "MÃ SẢN PHẨM", "A-2", "THƯƠNG HIỆU", "Duhal", "NHÀ CUNG CẤP", nccMoi, "GHI CHÚ", "mới")
		if out, err := s.SaveDbProduct(ctx, itemActor, data, nil); err != nil || out.Val("updated") != true {
			t.Fatalf("%v %s", err, js(out))
		}
		for _, c := range r.ghi() {
			if strings.HasPrefix(c, "insert db_san_pham_history") {
				return c
			}
		}
		t.Fatalf("không ghi lịch sử: %v", r.ghi())
		return ""
	}
	if ls := luu("", "NCC Y"); !strings.Contains(ls, `"field":`+js(nhan)+`,"old_value":"","new_value":"NCC Y"`) {
		t.Errorf("đổi NCC trống -> NCC Y: %s", ls)
	}
	if ls := luu("NCC Y", "NCC Y"); strings.Contains(ls, nhan) {
		t.Errorf("NCC không đổi: %s", ls)
	}
}

// Nhập liệu trúng sản phẩm của B thuộc NCC bị ẩn, chỉ gửi tên / ngành / giá (giá bị ẩn mang giá trị đang lưu): không còn gì đổi
// -> không ghi, không lịch sử "CẬP NHẬT (nhập liệu)", trả updated=false. Đổi thật một trường thì vẫn cập nhật.
func TestNccSaveKhongDoi(t *testing.T) {
	luu := func(data *omap.Map) (*omap.Map, *suaRepo) {
		t.Helper()
		s, r, ctx := nccSvc(nccMoY, nil, spNccX)
		out, err := s.SaveDbProduct(ctx, itemActor, data, nil)
		if err != nil {
			t.Fatal(err)
		}
		return out, r
	}
	d := omap.Of("TÊN SẢN PHẨM", "Đèn A", "MÃ SẢN PHẨM", "A-1", categories.LabelOf("nganh"), "den", "GIÁ BÁN LẺ", 1.0)
	out, r := luu(d)
	if out.Val("updated") != false || out.Val("changes") != 0.0 || len(r.va) > 0 || coGhi(r, "insert db_san_pham_history") {
		t.Errorf("không đổi gì: %s | %v", js(out), r.ghi())
	}
	out, r = luu(d.Clone().Set("GHI CHÚ", "mới"))
	if out.Val("updated") != true || len(r.va) != 1 || r.va[0].Val("gia_ban_le") != 1000000.0 || !coGhi(r, "insert db_san_pham_history") {
		t.Errorf("có đổi: %s | %v", js(out), r.ghi())
	}
	// không có luật theo người tạo: giữ đường như bản Node (luôn cập nhật)
	s, _, r2, ctx := itemSvc(itemAccess{}, spNccX)
	if out, err := s.SaveDbProduct(ctx, itemActor, omap.Of("TÊN SẢN PHẨM", "Đèn A", "MÃ SẢN PHẨM", "A-1"), nil); err != nil ||
		out.Val("updated") != true || len(r2.va) != 1 {
		t.Errorf("không luật: %v %s", err, js(out))
	}
}
