package materials

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"qspro-backend/internal/modules/categories"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Mức theo thương hiệu: người xem "an" chỉ thấy giá thương hiệu TH Y (TH X: thấy, không giá). Sản phẩm do B tạo thuộc TH X (ẩn
// giá), do B tạo thuộc TH Y (thấy giá), do chính an tạo thuộc TH X (thấy giá), không rõ người tạo thuộc TH X (ẩn giá). Nhà cung cấp
// của sản phẩm không còn tính.
var (
	nccMoY   = &nccLuat{u: "an", mo: tap("th y")}
	spNccX   = spB.Clone().Set("thuong_hieu", "TH X").Set("nha_cung_cap", "NCC Y")
	spNccY   = spB.Clone().Set("id", 10.0).Set("ma_sp", "A-10").Set("thuong_hieu", "TH Y").Set("nha_cung_cap", "NCC X")
	spNccMin = spA.Clone().Set("thuong_hieu", "TH X")
	spNccCu  = spMau.Clone().Set("id", 11.0).Set("ma_sp", "A-11").Set("nguoi_tao", "").Set("thuong_hieu", "TH X")
)

const loiNccB = "Bạn chưa được cấp quyền sửa Thương hiệu của sản phẩm do B tạo"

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
		if p.Val("giaBanLe") != 0.0 || p.Val("donGiaVon") != 0.0 || p.Val("ckDaiLy") != 0.0 || p.Val("thuongHieu") != "TH X" {
			t.Errorf("dòng %d: %s", i, js(p))
		}
		if got := strs(p.Val("_an")); got != "giaBanLe,ckDaiLy,donGiaVon,donGiaBan" {
			t.Errorf("dòng %d _an = %s", i, got)
		}
		if k := "," + strs(p.Val("_khoa")) + ","; !strings.Contains(k, ",thuongHieu,") || strings.Contains(k, ",ncc,") {
			t.Errorf("dòng %d phải khoá thương hiệu, không khoá NCC: %s", i, strs(p.Val("_khoa")))
		}
		raw := p.Val("raw").(*omap.Map)
		if raw.Val("gia_ban_le") != "" || raw.Val("gia_ban_bo_nguon") != "" || raw.Val("thuong_hieu") != "TH X" ||
			!strings.Contains(strs(raw.Val("_an")), "gia_ban_bo_nguon") {
			t.Errorf("dòng %d raw: %s", i, js(raw))
		}
	}
	for _, i := range []int{1, 2} {
		if out[i] != list[i] {
			t.Errorf("dòng %d (thương hiệu có giá / của chính mình) phải giữ nguyên: %s", i, js(out[i]))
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
		!strings.Contains(j, `"thuong_hieu":"TH X"`) || !strings.Contains(strs(tho.Val("_khoa")), "thuong_hieu") {
		t.Errorf("TH X: %s", j)
	}
	s, _, ctx = nccSvc(nccMoY, nil, spNccY)
	if tho, _ := s.GetDbProductFor(ctx, itemActor, "10"); tho.Has("_an") || tho.Val("gia_ban_le") != 1000000.0 {
		t.Errorf("TH Y: %s", js(tho))
	}
	// combo: sản phẩm đi kèm thuộc thương hiệu bị ẩn giá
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
	if o(1, "GIÁ BÁN LẺ") != "" || o(1, "CHIẾT KHẤU ĐẠI LÝ (%)") != "" || o(1, "THƯƠNG HIỆU") != "TH X" {
		t.Errorf("dòng TH X: %v", rows[1])
	}
	if o(2, "GIÁ BÁN LẺ") != "1000000" || o(3, "GIÁ BÁN LẺ") != "1000000" {
		t.Errorf("dòng TH Y / của chính mình: %v | %v", rows[2], rows[3])
	}
}

func TestNccUpdate(t *testing.T) {
	upd := func(sp, data *omap.Map) ([]*omap.Map, error) {
		s, r, ctx := nccSvc(nccMoY, nil, sp)
		_, err := s.UpdateProductGated(ctx, itemActor, sp.Val("id"), data)
		return r.va, err
	}
	// thương hiệu bị ẩn giá: giá gửi lên bị bỏ, không đè giá đang lưu
	va, err := upd(spNccX, omap.Of("TÊN SẢN PHẨM", "Đèn A", "GHI CHÚ", "mới", "GIÁ BÁN LẺ", "5", "CHIẾT KHẤU ĐẠI LÝ (%)", "1", "GIÁ BÁN BỘ NGUỒN", "2"))
	if err != nil || len(va) != 1 || va[0].Has("gia_ban_le") || va[0].Has("ck_dai_ly_pct") || va[0].Has("gia_ban_bo_nguon") {
		t.Fatalf("%v %s", err, js(va))
	}
	// gửi lại thương hiệu cũ: được; nhà cung cấp không còn bị khoá theo luật này
	if _, err := upd(spNccX, omap.Of("THƯƠNG HIỆU", "TH X", "TÊN SẢN PHẨM", "Đèn A")); err != nil {
		t.Error(err)
	}
	if va, err := upd(spNccX, omap.Of("NHÀ CUNG CẤP", "NCC Z")); err != nil || len(va) != 1 || va[0].Val("nha_cung_cap") != "NCC Z" {
		t.Errorf("đổi NCC: %v %s", err, js(va))
	}
	// đổi thương hiệu: ẩn giá -> có giá, có giá -> ẩn giá đều 403, không ghi
	for _, c := range []struct {
		sp *omap.Map
		th string
	}{{spNccX, "TH Y"}, {spNccX, ""}, {spNccY, "TH X"}} {
		if va, err := upd(c.sp, omap.Of("THƯƠNG HIỆU", c.th)); !la403(err, loiNccB) || len(va) > 0 {
			t.Errorf("%v -> %q: %v %s", c.sp.Val("thuong_hieu"), c.th, err, js(va))
		}
	}
	// thương hiệu có giá: sửa giá như thường
	if va, err := upd(spNccY, omap.Of("GIÁ BÁN LẺ", "5")); err != nil || len(va) != 1 || va[0].Val("gia_ban_le") != 5.0 {
		t.Errorf("%v %s", err, js(va))
	}
	// sản phẩm của chính mình: đổi thương hiệu, sửa giá tự do
	if va, err := upd(spNccMin, omap.Of("THƯƠNG HIỆU", "TH Z", "GIÁ BÁN LẺ", "5")); err != nil || len(va) != 1 ||
		va[0].Val("thuong_hieu") != "TH Z" || va[0].Val("gia_ban_le") != 5.0 {
		t.Errorf("%v %s", err, js(va))
	}
	// không rõ người tạo: câu lỗi không có tên
	if _, err := upd(spNccCu, omap.Of("THƯƠNG HIỆU", "TH Y")); !la403(err, "Bạn chưa được cấp quyền sửa Thương hiệu của sản phẩm này") {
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
	d := func(th string) *omap.Map {
		return omap.Of("TÊN SẢN PHẨM", "Đèn A", "MÃ SẢN PHẨM", "A-1", "THƯƠNG HIỆU", th, "GIÁ BÁN LẺ", 5.0, "CHIẾT KHẤU ĐẠI LÝ (%)", 9.0)
	}
	// trúng sản phẩm của B thuộc thương hiệu bị ẩn giá: giữ giá đang lưu
	r, err := save(nccMoY, spNccX, d("TH X").Set("GHI CHÚ", "mới"))
	if err != nil || len(r.va) != 1 || r.va[0].Val("gia_ban_le") != 1000000.0 || r.va[0].Val("ck_dai_ly_pct") != 30.0 {
		t.Fatalf("%v %s", err, js(r.va))
	}
	// sản phẩm chưa ghi thương hiệu ("" không giá) trúng thân có TH Y: không được gán thương hiệu để mở giá
	if r, err := save(nccMoY, spB.Clone().Set("thuong_hieu", ""), d("TH Y")); !la403(err, loiNccB) || len(r.va) > 0 {
		t.Errorf("gán thương hiệu có giá: %v %s", err, js(r.va))
	}
	// "" có giá: không được chuyển sang TH X đang ẩn giá
	moRong := &nccLuat{u: "an", mo: tap("", "th y")}
	if r, err := save(moRong, spB.Clone().Set("thuong_hieu", ""), d("TH X")); !la403(err, loiNccB) || len(r.va) > 0 {
		t.Errorf("gán thương hiệu ẩn giá: %v %s", err, js(r.va))
	}
	// tạo mới: người tạo là chính mình, giá ghi như gửi
	if r, err := save(nccMoY, nil, d("TH X")); err != nil || !strings.Contains(strings.Join(r.ghi(), "\n"), `"gia_ban_le":5`) {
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
	// biến thể: gom sản phẩm của B thuộc thương hiệu bị ẩn giá
	for _, c := range []struct {
		sp  *omap.Map
		loi string
	}{{spNccX, "Bạn chưa được cấp quyền xem đủ sản phẩm do B tạo nên không gom / bỏ biến thể được"}, {spNccY, ""}} {
		s, r := btSvc(nil, c.sp.Clone().Set("nhom_bt", nil), spA.Clone().Set("nhom_bt", nil))
		s.access = chuAccess{ncc: nccMoY}
		_, err := s.SetBienTheGated(ctx, itemActor, "8", []any{c.sp.Val("id")})
		if c.loi == "" {
			if err != nil || len(r.va) == 0 {
				t.Errorf("biến thể thương hiệu có giá: %v", err)
			}
		} else if !la403(err, c.loi) || len(r.va) > 0 {
			t.Errorf("biến thể thương hiệu ẩn giá: %v", err)
		}
	}
}

func TestNccSaoChep(t *testing.T) {
	chay := func(th string) string {
		src := omap.Of("id", 55.0, "ma_sp", "DZ-1", "ten_sp", "Đèn Dezon", "cong_ty_id", "dz", "nganh", "den", "gia_ban_le", 100000.0,
			"gia_dai_ly", 90000.0, "ck_dai_ly_pct", 10.0, "thuong_hieu", th, "nha_cung_cap", "Dz", "nguoi_tao", "dzb")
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
	if ghi := chay("TH X"); strings.Contains(ghi, "gia_ban_le") || strings.Contains(ghi, "ck_dai_ly_pct") || !strings.Contains(ghi, `"thuong_hieu":"TH X"`) {
		t.Errorf("thương hiệu ẩn giá: %s", ghi)
	}
	if ghi := chay("TH Y"); !strings.Contains(ghi, `"gia_ban_le":100000`) {
		t.Errorf("thương hiệu có giá: %s", ghi)
	}
}

// Lịch sử: sản phẩm đang thuộc TH Y (có giá) nhưng từng thuộc TH X (ẩn giá) -> dòng giá trong lịch sử bị bỏ.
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
		t.Errorf("chưa từng đổi thương hiệu: %s", ls)
	}
	doiNcc = []*omap.Map{omap.Of("field", categories.LabelOf("thuong_hieu"), "old_value", "TH X", "new_value", "TH Y")}
	if ls := call(); strings.Contains(ls, "GIÁ BÁN LẺ") || strings.Contains(ls, "CHIẾT KHẤU") || strings.Contains(ls, "BỘ NGUỒN") ||
		!strings.Contains(ls, "THƯƠNG HIỆU") {
		t.Errorf("từng thuộc TH X: %s", ls)
	}
	// quá nhiều dòng đổi thương hiệu (không chắc đọc đủ): đóng, ẩn giá dù mọi dòng đọc được đều là thương hiệu có giá
	nhieu := func(n int) []*omap.Map {
		out := make([]*omap.Map, n)
		for i := range out {
			out[i] = omap.Of("field", categories.LabelOf("thuong_hieu"), "old_value", "TH Y", "new_value", "TH Y")
		}
		return out
	}
	doiNcc = nhieu(lsThToiDa - 1)
	if ls := call(); !strings.Contains(ls, "GIÁ BÁN LẺ") {
		t.Errorf("đọc đủ, thương hiệu có giá: %s", ls)
	}
	doiNcc = nhieu(lsThToiDa)
	if ls := call(); strings.Contains(ls, "GIÁ BÁN LẺ") || strings.Contains(ls, "CHIẾT KHẤU") {
		t.Errorf("chạm giới hạn đọc phải đóng: %s", ls)
	}
}

// Nhập liệu (SaveDbProduct) đổi thương hiệu của dòng có sẵn phải ghi dòng lịch sử đổi thương hiệu (anLichSu dựa vào đó).
func TestNccSaveGhiLichSuDoiNcc(t *testing.T) {
	nhan := categories.LabelOf("thuong_hieu")
	luu := func(thCu, thMoi string) string {
		t.Helper()
		s, r, ctx := nccSvc(nccMoY, nil, spA.Clone().Set("thuong_hieu", thCu))
		data := omap.Of("TÊN SẢN PHẨM", "Đèn A", "MÃ SẢN PHẨM", "A-2", "THƯƠNG HIỆU", thMoi, "GHI CHÚ", "mới")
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
	if ls := luu("", "TH Y"); !strings.Contains(ls, `"field":`+js(nhan)+`,"old_value":"","new_value":"TH Y"`) {
		t.Errorf("đổi thương hiệu trống -> TH Y: %s", ls)
	}
	if ls := luu("TH Y", "TH Y"); strings.Contains(ls, nhan) {
		t.Errorf("thương hiệu không đổi: %s", ls)
	}
}

// Nhập liệu trúng sản phẩm của B thuộc thương hiệu bị ẩn giá, chỉ gửi tên / ngành / giá (giá bị ẩn mang giá trị đang lưu): không còn gì đổi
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

// Mức "Ẩn" theo thương hiệu: sản phẩm người khác tạo thuộc thương hiệu bị ẩn mất khỏi danh mục, dòng thô (như không có) và file
// xuất; thương hiệu "Thấy, không giá" còn dòng nhưng ẩn giá; sản phẩm của chính người xem luôn còn đủ giá.
func TestBrandHidden(t *testing.T) {
	anX := &nccLuat{u: "an", mo: tap("th y"), bo: tap("th x")}
	spView := spC.Clone().Set("thuong_hieu", "TH V")
	s, _, ctx := nccSvc(anX, nil, spNccX, spNccY, spNccMin, spView)
	out, err := s.visibleAny(ctx, itemActor, []any{prodToObj(spNccX), prodToObj(spNccY), prodToObj(spNccMin), prodToObj(spView)}, false)
	if err != nil {
		t.Fatal(err)
	}
	ma := []string{}
	for _, p := range out {
		ma = append(ma, jsval.S(p.(*omap.Map).Val("ma")))
	}
	if strings.Join(ma, ",") != "A-10,A-2,A-3" {
		t.Fatalf("danh mục còn %v", ma)
	}
	if p := out[0].(*omap.Map); p.Has("_an") || p.Val("giaBanLe") != 1000000.0 {
		t.Errorf("TH Y (có giá): %s", js(p))
	}
	if p := out[1].(*omap.Map); p.Has("_an") || p.Val("giaBanLe") != 1000000.0 {
		t.Errorf("TH X do chính mình tạo: %s", js(p))
	}
	if p := out[2].(*omap.Map); p.Val("giaBanLe") != 0.0 || p.Val("thuongHieu") != "TH V" || !p.Has("_an") {
		t.Errorf("TH V (không giá): %s", js(p))
	}
	if tho, err := s.GetDbProductFor(ctx, itemActor, "7"); err != nil || tho != nil {
		t.Errorf("dòng thô TH X: %v %s", err, js(tho))
	}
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
	cot := -1
	for i, h := range rows[0] {
		if h == "THƯƠNG HIỆU" {
			cot = i
		}
	}
	got := []string{}
	for _, r := range rows[1:] {
		if cot < len(r) {
			got = append(got, r[cot])
		}
	}
	if strings.Join(got, ",") != "TH Y,TH X,TH V" {
		t.Errorf("file xuất: %v", got)
	}
}
