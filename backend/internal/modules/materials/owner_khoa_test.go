package materials

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// "_khoa": khoá cuối (sau "_an") liệt kê trường bị bỏ quyền sửa (không bị bỏ xem) theo người tạo, cùng kiểu tên với "_an".
func TestChuKhoa(t *testing.T) {
	b := spB.Clone().Set("ghi_chu", "ghi").Set("dvt", "bộ")
	a := spA.Clone().Set("ghi_chu", "ghi").Set("dvt", "bộ")
	luat := map[string]map[string]bool{"b": tap("ghi_chu/edit", "giaDaiLy/edit", "dvt/view")}
	s, reg, r, ctx := itemSvc(itemAccess{})
	r.sel = selLoc(b, a)
	s.access = chuAccess{luat: luat}
	call := func(ac *actor.Actor, fn string, args ...any) *omap.Map {
		r, err := reg.Call(ctx, fn, ac, args...)
		if err != nil {
			t.Fatalf("%s: %v", fn, err)
		}
		if m := jsval.AsMap(r); m != nil {
			return m
		}
		return jsval.AsMap(jsval.AsArray(r)[0])
	}
	cuoi := func(m *omap.Map) string {
		k := m.Keys()
		return strings.Join(k[len(k)-2:], ",")
	}
	tho := call(itemActor, "getDbProduct", "7")
	if cuoi(tho) != "_an,_khoa" || strs(tho.Val("_an")) != "dvt" ||
		strs(tho.Val("_khoa")) != "ma_sp,ten_sp,thuong_hieu,gia_ban_le,ck_dai_ly_pct,gia_dai_ly,ghi_chu" {
		t.Errorf("getDbProduct: %s", js(tho))
	}
	sp := call(itemActor, "getProducts")
	if cuoi(sp) != "_an,_khoa" || strs(sp.Val("_an")) != "dvt" ||
		strs(sp.Val("_khoa")) != "ma,ten,thuongHieu,kichThuoc,moTa,giaBanLe,ckDaiLy,donGiaVon,donGiaBan" {
		t.Errorf("getProducts: %s %s", strs(sp.Val("_an")), strs(sp.Val("_khoa")))
	}
	if raw := jsval.AsMap(sp.Val("raw")); cuoi(raw) != "_an,_khoa" || strs(raw.Val("_khoa")) != "ma_sp,ten_sp,thuong_hieu,gia_ban_le,ck_dai_ly_pct,ghi_chu" {
		t.Errorf("getProducts raw: %s", strs(raw.Val("_khoa")))
	}
	// chỉ bị bỏ sửa (không bị ẩn gì): có _khoa, không _an, không khoá mã / tên / thương hiệu
	s.access = chuAccess{luat: map[string]map[string]bool{"b": tap("ghi_chu/edit")}}
	tho = call(itemActor, "getDbProduct", "7")
	if tho.Has("_an") || strs(tho.Val("_khoa")) != "ghi_chu" {
		t.Errorf("chỉ bỏ sửa getDbProduct: %s", js(tho))
	}
	sp = call(itemActor, "getProducts")
	if sp.Has("_an") || strs(sp.Val("_khoa")) != "kichThuoc,moTa" || jsval.AsMap(sp.Val("raw")).Has("_an") {
		t.Errorf("chỉ bỏ sửa getProducts: %s %s", strs(sp.Val("_an")), strs(sp.Val("_khoa")))
	}
	// sản phẩm của chính A, super, người không có luật: không có _khoa
	s.access = chuAccess{luat: luat}
	if m := call(itemActor, "getDbProduct", "8"); m.Has("_khoa") || m.Has("_an") {
		t.Errorf("sản phẩm của chính A: %s", js(m))
	}
	if r, _ := reg.Call(ctx, "getProducts", itemActor); strings.Count(js(r), `"_khoa"`) != 2 { // dòng B + raw của nó
		t.Errorf("chỉ dòng của B có _khoa: %d", strings.Count(js(r), `"_khoa"`))
	}
	sup := &actor.Actor{UID: "S", U: "sup", R: "super"}
	for _, fn := range []string{"getProducts", "getDbProduct"} {
		if r, _ := reg.Call(ctx, fn, sup, "7"); strings.Contains(js(r), "_khoa") {
			t.Errorf("super %s có _khoa", fn)
		}
	}
	s.access = chuAccess{}
	for _, fn := range []string{"getProducts", "getDbProduct"} {
		if r, _ := reg.Call(ctx, fn, itemActor, "7"); strings.Contains(js(r), "_khoa") {
			t.Errorf("không luật %s có _khoa", fn)
		}
	}
}

// selLoc: kho giả lọc db_san_pham theo id=eq / id=in / nhom_bt=eq; lọc khác trả mọi dòng.
func selLoc(rows ...*omap.Map) func(table, filter string, _ bool) []*omap.Map {
	return func(table, filter string, _ bool) []*omap.Map {
		if table != "db_san_pham" {
			return nil
		}
		out := []*omap.Map{}
		for _, x := range rows {
			id, nh := jsval.ToString(x.Val("id")), jsval.S(x.Val("nhom_bt"))
			ok := true
			switch {
			case strings.HasPrefix(filter, "id=eq."):
				ok = filter == "id=eq."+id
			case strings.HasPrefix(filter, "id=in.("):
				ok = strings.Contains(","+strings.TrimSuffix(strings.TrimPrefix(filter, "id=in.("), ")")+",", ","+id+",")
			case strings.HasPrefix(filter, "nhom_bt=eq."):
				ok = nh != "" && filter == "nhom_bt=eq."+nh
			}
			if ok {
				out = append(out, x.Clone())
			}
		}
		return out
	}
}

// btSvc: SetBienThe đọc người tạo của các sản phẩm bị đổi nhóm.
func btSvc(luat map[string]map[string]bool, rows ...*omap.Map) (*Service, *suaRepo) {
	s, _, r, _ := itemSvc(itemAccess{})
	s.access = chuAccess{luat: luat}
	r.sel = selLoc(rows...)
	return s, r
}

// SetBienThe ghi nhom_bt lên sản phẩm khác: người có luật bị bỏ xem mục nào (hoặc bỏ sửa Biến thể) với chủ sản phẩm đó -> 403.
func TestChuBienThe(t *testing.T) {
	_, _, _, ctx := itemSvc(itemAccess{})
	xem := map[string]map[string]bool{"b": tap("dvt/view")}
	loiXem := "Bạn chưa được cấp quyền xem đủ sản phẩm do B tạo nên không gom / bỏ biến thể được"
	ngoai := spB.Clone().Set("nhom_bt", nil) // B tạo, chưa vào nhóm nào
	cases := []struct {
		ten  string
		luat map[string]map[string]bool
		rows []*omap.Map
		key  string
		ids  []any
		loi  string
	}{
		{"gom sản phẩm của B", xem, []*omap.Map{ngoai, spA.Clone().Set("nhom_bt", nil)}, "8", []any{"7"}, loiXem},
		{"bỏ sản phẩm của B khỏi nhóm", xem, []*omap.Map{spB, spA, spC}, "8", []any{"9"}, loiXem},
		{"giải tán nhóm có sản phẩm của B", xem, []*omap.Map{spB, spA}, "8", []any{}, loiXem},
		{"bỏ sửa Biến thể của B", map[string]map[string]bool{"b": tap("variants/edit")}, []*omap.Map{ngoai, spA}, "8", []any{"7"},
			"Bạn chưa được cấp quyền sửa Biến thể của sản phẩm do B tạo"},
		{"không đụng sản phẩm của B", xem, []*omap.Map{ngoai, spA, spC}, "8", []any{"9"}, ""},
		{"bỏ quyền khác mục", map[string]map[string]bool{"b": tap("combo/edit")}, []*omap.Map{ngoai, spA}, "8", []any{"7"}, ""},
		{"không có luật", nil, []*omap.Map{spB, spA}, "8", []any{}, ""},
	}
	for _, c := range cases {
		s, r := btSvc(c.luat, c.rows...)
		_, err := s.SetBienTheGated(ctx, itemActor, c.key, c.ids)
		if c.loi == "" {
			if err != nil || len(r.va) == 0 {
				t.Errorf("%s: %v (ghi %d)", c.ten, err, len(r.va))
			}
			continue
		}
		if !la403(err, c.loi) || len(r.va) > 0 {
			t.Errorf("%s: %v (ghi %d)", c.ten, err, len(r.va))
		}
	}
}
