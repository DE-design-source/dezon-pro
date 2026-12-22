package assistant

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
)

func requireRepro(t *testing.T, bugID string) {
	t.Helper()
	if os.Getenv("DEZBOT_REPRO") != "1" {
		t.Skipf("tái hiện %s: chạy với DEZBOT_REPRO=1 go test -v -run TestRepro ./internal/modules/assistant/...", bugID)
	}
}

// ───────────── Nhóm test luôn chạy (PASS — bảo vệ hồi quy CRUD) ─────────────

func TestCRUD_AlwaysOn_Guards(t *testing.T) {
	t.Run("proposeAddProduct_invalid_qty_and_hidden_cat", func(t *testing.T) {
		d := bocData()
		d.products[0].(*omap.Map).Set("recordId", 42.0).Set("muc", "Thiết bị đèn")
		s := bocSvc(&fakeAccess{}, d)

		for _, sl := range []float64{0, -1, -0.5} {
			out, cards := bocRun(t, s, "boc", "proposeAddProduct", map[string]any{"ma": "DEN-01", "soLuong": sl})
			if !strings.Contains(out, `"error"`) || cards != "[]" {
				t.Errorf("soLuong=%v phải bị chặn: %s | %s", sl, out, cards)
			}
		}

		sCat := bocSvc(&catAccess{fakeAccess: &fakeAccess{}, hide: map[string]bool{"3.2.6.1": true}}, d)
		out, cards := bocRun(t, sCat, "boc", "proposeAddProduct", map[string]any{"ma": "DEN-01"})
		if !strings.Contains(out, "không có quyền ở hạng mục") || cards != "[]" {
			t.Errorf("hạng mục ẩn phải bị chặn: %s | %s", out, cards)
		}
	})

	t.Run("proposeProductUpdate_negative_and_shared", func(t *testing.T) {
		s := newSpSvc(&fakeAccess{}, true, false)

		for _, tc := range []struct {
			args map[string]any
			want string
		}{
			{map[string]any{"maSP": []any{"DEN-01"}, "ckDaiLy": -5.0}, "không được âm"},
			{map[string]any{"maSP": []any{"DEN-01"}, "giaBanLe": -1.0}, "không được âm"},
			{map[string]any{"maSP": []any{"DEN-02"}, "ghiChu": "thử sửa"}, "kho chung Dezon"},
		} {
			res, cards := runProp(s, nil, "proposeProductUpdate", tc.args)
			if !strings.Contains(res, tc.want) || cards != `{"c":[]}` {
				t.Errorf("%v: muốn chứa %q, được %s | %s", tc.args, tc.want, res, cards)
			}
		}
	})

	t.Run("proposeProjectUpdate_open_only_and_infoAdv", func(t *testing.T) {
		s := newSvcView(nil, &fakeAccess{denied: map[string]bool{"dsduan/infoAdv": true}}, newData(), nil)
		res, cards := daRun(t, s, staff, "duan", map[string]any{"projectCode": "DA-2", "ten": "Tên mới"})
		if !strings.Contains(res, "Chỉ đề xuất sửa dự án đang mở") || cards != "[]" {
			t.Errorf("dự án khác phải bị chặn: %s | %s", res, cards)
		}
		res, cards = daRun(t, s, staff, "duan", map[string]any{"khachHang": "Khách mới"})
		if !strings.Contains(res, "Bạn không được sửa Khách hàng") || cards != "[]" {
			t.Errorf("trường nâng cao bị ẩn phải bị chặn: %s | %s", res, cards)
		}
	})

	t.Run("proposeOrderStatus_one_step_only", func(t *testing.T) {
		s := newSvcView(nil, &fakeAccess{}, mhData(), muaView())
		// PO-1 đang Chờ duyệt -> không được nhảy thẳng lên Đã đặt hàng
		out, cards := mhRun(s, "muahang", "proposeOrderStatus", map[string]any{"codes": []any{"PO-1"}, "trangThai": "Đã đặt hàng"})
		if !strings.Contains(out, "phải ở Đã duyệt") || cards != "[]" {
			t.Errorf("Chờ duyệt -> Đã đặt hàng phải bị chặn: %s | %s", out, cards)
		}
		// PO-2 đang Đã duyệt -> không được nhảy thẳng lên Đã nhận hàng
		out, cards = mhRun(s, "muahang", "proposeOrderStatus", map[string]any{"codes": []any{"PO-2"}, "trangThai": "Đã nhận hàng"})
		if !strings.Contains(out, "phải ở Đã đặt hàng") || cards != "[]" {
			t.Errorf("Đã duyệt -> Đã nhận hàng phải bị chặn: %s | %s", out, cards)
		}
		// PO-2 đang Đã duyệt -> Đã đặt hàng hợp lệ
		out, cards = mhRun(s, "muahang", "proposeOrderStatus", map[string]any{"codes": []any{"PO-2"}, "trangThai": "Đã đặt hàng"})
		if !strings.Contains(out, `"deXuat":"dx_`) || !strings.Contains(cards, `"sau":"Đã đặt hàng"`) {
			t.Errorf("Đã duyệt -> Đã đặt hàng phải hợp lệ: %s | %s", out, cards)
		}
	})
}

// ───────────── Nhóm test tái hiện bug (chỉ chạy khi DEZBOT_REPRO=1) ─────────────

// BUG-GEN-01: Dự án chia sẻ từ Dezon (dungChung: true) chỉ xem — mọi công cụ propose* phải chặn dựng thẻ.
func TestRepro_GEN01_SharedProjectProposeBlocked(t *testing.T) {
	requireRepro(t, "BUG-GEN-01")
	d := bocData()
	d.projects[0].(*omap.Map).Set("dungChung", true)
	d.products[0].(*omap.Map).Set("recordId", 42.0).Set("muc", "Thiết bị đèn")
	s := newSvcView(nil, &fakeAccess{}, d, muaView())

	for _, tc := range []struct {
		tab, tool string
		args      map[string]any
	}{
		{"boc", "proposeLineUpdate", map[string]any{"stt": []any{1.0}, "soLuong": 5.0}},
		{"boc", "proposeLineDelete", map[string]any{"stt": []any{1.0}}},
		{"boc", "proposeAddProduct", map[string]any{"ma": "DEN-01", "soLuong": 1.0}},
		{"duan", "proposeProjectUpdate", map[string]any{"trangThai": "Hoàn thành"}},
		{"muahang", "proposePurchaseProposal", map[string]any{"ncc": "Đông Á", "dxGiam": 5.0}},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			out, cards := bocRun(t, s, tc.tab, tc.tool, tc.args)
			if !strings.Contains(out, `"error"`) || cards != "[]" {
				t.Errorf("BUG-GEN-01: dự án dungChung=true vẫn tạo thẻ cho %s: out=%s cards=%s", tc.tool, out, cards)
			}
		})
	}
}

// BUG-GEN-04: Người dùng đủ quyền nhưng đang ở tab khác vẫn bị ẩn công cụ theo Show.
func TestRepro_GEN04_ToolsLockedByTab(t *testing.T) {
	requireRepro(t, "BUG-GEN-04")
	s := newSpSvc(&fakeAccess{}, true, true)

	t.Run("sp_tools_on_boc", func(t *testing.T) {
		ts, err := s.toolsFor(ctxCo(), &turn{s: s, a: staff, tab: "boc", maDA: "DA-1"}, "boc")
		if err != nil {
			t.Fatal(err)
		}
		names := toolNamesOf(ts)
		for _, want := range []string{"proposeProductUpdate", "proposeProductDelete"} {
			if !strings.Contains(names, want) {
				t.Errorf("BUG-GEN-04: tab boc thiếu công cụ %s dù user đủ quyền sanpham (có: %s)", want, names)
			}
		}
	})

	t.Run("line_tools_on_dash", func(t *testing.T) {
		ts, err := s.toolsFor(ctxCo(), &turn{s: s, a: staff, tab: "dash", maDA: "DA-1"}, "dash")
		if err != nil {
			t.Fatal(err)
		}
		names := toolNamesOf(ts)
		for _, want := range []string{"proposeLineUpdate", "proposeLineDelete"} {
			if !strings.Contains(names, want) {
				t.Errorf("BUG-GEN-04: tab dash thiếu công cụ %s dù đã mở dự án và đủ quyền (có: %s)", want, names)
			}
		}
	})
}

// BUG-GEN-05: Deps.ProjectList và Deps.Projects không nhận *actor.Actor nên không áp dụng được SupplierAccount và SharedProject.
func TestRepro_GEN05_ProjectDepsActorAware(t *testing.T) {
	requireRepro(t, "BUG-GEN-05")
	dt := reflect.TypeOf(Deps{})
	for _, field := range []string{"ProjectList", "Projects"} {
		f, ok := dt.FieldByName(field)
		if !ok {
			t.Fatalf("không thấy trường Deps.%s", field)
		}
		hasActor := false
		for i := 0; i < f.Type.NumMethod(); i++ {
			mt := f.Type.Method(i).Type
			for j := 0; j < mt.NumIn(); j++ {
				if strings.Contains(mt.In(j).String(), "actor.Actor") {
					hasActor = true
					break
				}
			}
		}
		if !hasActor {
			t.Errorf("BUG-GEN-05: Deps.%s (%s) không có phương thức nhận *actor.Actor để lọc SupplierAccount / SharedProject", field, f.Type)
		}
	}
}

// BUG-GEN-05: lineSummary thiếu lineId/tang/donGiaBan/ckKhach và khoá riêng quyền tab "boc".
func TestRepro_GEN05_LineSummaryFieldsAndTabs(t *testing.T) {
	requireRepro(t, "BUG-GEN-05")
	d := bocData()
	l1 := d.lines["DA-1"][0].(*omap.Map)
	l1.Set("tang", "Tầng 1").Set("donGiaBan", 1000000.0).Set("ckKhach", 10.0).Set("donGia", 900000.0)

	t.Run("fields", func(t *testing.T) {
		s := bocSvc(&fakeAccess{}, d)
		out, _ := bocRun(t, s, "boc", "lineSummary", map[string]any{"projectCode": "DA-1"})
		for _, want := range []string{`"lineId":"L1"`, `"tang":"Tầng 1"`, `"donGiaBan":1000000`, `"ckKhach":10`} {
			if !strings.Contains(out, want) {
				t.Errorf("BUG-GEN-05: lineSummary thiếu %s trong kết quả: %s", want, out)
			}
		}
	})

	t.Run("non_boc_tab", func(t *testing.T) {
		s := bocSvc(&fakeAccess{noTab: map[string]bool{"boc": true}}, d)
		out, _ := bocRun(t, s, "chiphi", "lineSummary", map[string]any{"projectCode": "DA-1"})
		if strings.Contains(out, "Bạn không có quyền xem tab Bóc tách") {
			t.Errorf("BUG-GEN-05: user có quyền chiphi/muahang không gọi được lineSummary: %s", out)
		}
	})
}

// BUG-ADD-02: proposeAddProduct không trả ungVien kèm khoá sp:... khi nhiều biến thể trùng mã.
func TestRepro_ADD02_AddProductDuplicateCodeCandidates(t *testing.T) {
	requireRepro(t, "BUG-ADD-02")
	d := bocData()
	d.products = []any{
		omap.Of("ma", "SKU-X", "ten", "Đèn biến thể 600", "muc", "Thiết bị đèn", "recordId", 14.0, "daDuyet", true),
		omap.Of("ma", "SKU-X", "ten", "Đèn biến thể 1200", "muc", "Thiết bị đèn", "recordId", 15.0, "daDuyet", true),
	}
	s := bocSvc(&fakeAccess{}, d)
	out, cards := bocRun(t, s, "boc", "proposeAddProduct", map[string]any{"ma": "SKU-X"})
	if cards != "[]" {
		t.Errorf("trùng mã chưa chọn biến thể không được dựng thẻ: %s", cards)
	}
	for _, want := range []string{`"ungVien"`, "sp:14", "sp:15"} {
		if !strings.Contains(out, want) {
			t.Errorf("BUG-ADD-02: proposeAddProduct thiếu %s khi trùng mã biến thể: %s", want, out)
		}
	}
}

// BUG-ADD-03: Khi không truyền nhom, thucThi thiếu khoá "nhom" đã tính để hiện thẻ và kiểm quyền.
func TestRepro_ADD03_AddProductExecIncludesNhom(t *testing.T) {
	requireRepro(t, "BUG-ADD-03")
	d := bocData()
	d.products[0].(*omap.Map).Set("recordId", 42.0).Set("muc", "Thiết bị đèn")
	s := bocSvc(&fakeAccess{}, d)
	out, cards := bocRun(t, s, "boc", "proposeAddProduct", map[string]any{"ma": "DEN-01", "soLuong": 2.0})
	if strings.Contains(out, `"error"`) {
		t.Fatalf("lỗi không mong đợi: %s", out)
	}
	if !strings.Contains(cards, `"nhom":"3.2.6.1"`) {
		t.Errorf("BUG-ADD-03: thucThi thiếu \"nhom\":\"3.2.6.1\" đã hiển thị trên thẻ: %s", cards)
	}
}

// BUG-ADD-04: Không chuẩn hoá "Chưa phân tầng" -> "" và ép số lượng nguyên >= 1 (mất số thập phân).
func TestRepro_ADD04_AddProductFloorAndDecimalQty(t *testing.T) {
	requireRepro(t, "BUG-ADD-04")
	d := bocData()
	d.products[0].(*omap.Map).Set("recordId", 42.0).Set("muc", "Thiết bị đèn")
	s := bocSvc(&fakeAccess{}, d)

	t.Run("chua_phan_tang", func(t *testing.T) {
		out, cards := bocRun(t, s, "boc", "proposeAddProduct", map[string]any{"ma": "DEN-01", "tang": "Chưa phân tầng"})
		if strings.Contains(out, `"error"`) {
			t.Fatalf("lỗi không mong đợi: %s", out)
		}
		if !strings.Contains(cards, `"tang":""`) || strings.Contains(cards, "sẽ tạo tầng mới") {
			t.Errorf("BUG-ADD-04: \"Chưa phân tầng\" không được chuẩn hoá thành \"\": %s", cards)
		}
	})

	t.Run("decimal_qty", func(t *testing.T) {
		for _, tc := range []struct {
			sl   float64
			want string
		}{
			{2.5, `"soLuong":2.5`},
			{0.5, `"soLuong":0.5`},
		} {
			out, cards := bocRun(t, s, "boc", "proposeAddProduct", map[string]any{"ma": "DEN-01", "soLuong": tc.sl})
			if strings.Contains(out, `"error"`) || !strings.Contains(cards, tc.want) {
				t.Errorf("BUG-ADD-04: soLuong=%v không giữ được số thập phân (%s): out=%s cards=%s", tc.sl, tc.want, out, cards)
			}
		}
	})
}

// BUG-EDIT-01: lineSummary chỉ trả giá NET (donGia) mà không trả donGiaBan và ckKhach cho thao tác sửa giá tương đối.
func TestRepro_EDIT01_LineSummaryExposesDonGiaBanForRelativeEdit(t *testing.T) {
	requireRepro(t, "BUG-EDIT-01")
	d := bocData()
	l1 := d.lines["DA-1"][0].(*omap.Map)
	l1.Set("donGiaBan", 1000000.0).Set("ckKhach", 10.0).Set("donGia", 900000.0)
	s := bocSvc(&fakeAccess{}, d)
	out, _ := bocRun(t, s, "boc", "lineSummary", map[string]any{"projectCode": "DA-1"})
	if !strings.Contains(out, `"donGiaBan":1000000`) || !strings.Contains(out, `"ckKhach":10`) {
		t.Errorf("BUG-EDIT-01: lineSummary thiếu donGiaBan/ckKhach (chỉ có giá NET donGia): %s", out)
	}
}

// BUG-EDIT-02: proposePurchaseProposal không bỏ qua dòng đã mang đúng giá trị mới và thiếu tham số stt / q để chọn dòng lẻ.
func TestRepro_EDIT02_PurchaseProposalSkipUnchanged(t *testing.T) {
	requireRepro(t, "BUG-EDIT-02")

	t.Run("skip_unchanged", func(t *testing.T) {
		d := mhData()
		d.lines["DA-1"][1].(*omap.Map).Set("extra", omap.Of("tienDo", "Đã đặt"))
		s := newSvcView(nil, &fakeAccess{}, d, muaView())
		out, cards := mhRun(s, "muahang", "proposePurchaseProposal", map[string]any{"ncc": "Đông Á", "tienDo": "Đã đặt"})
		if !strings.Contains(out, `"soDong":1`) || strings.Contains(cards, `"lineId":"L2"`) || !strings.Contains(cards, `"lineId":"L3"`) {
			t.Errorf("BUG-EDIT-02: không bỏ qua dòng L2 đã có tienDo=\"Đã đặt\": out=%s cards=%s", out, cards)
		}
	})

	t.Run("select_single_line_by_stt", func(t *testing.T) {
		props := registry["proposePurchaseProposal"].Params.Properties
		if props["stt"] == nil && props["q"] == nil {
			t.Errorf("BUG-EDIT-02: schema proposePurchaseProposal thiếu cả stt và q để chọn dòng lẻ")
		}
	})
}

// BUG-EDIT-03: spNew biến chuỗi số sai định dạng ("không đổi", "liên hệ") thành 0.
func TestRepro_EDIT03_ProductUpdateInvalidNumString(t *testing.T) {
	requireRepro(t, "BUG-EDIT-03")
	s := newSpSvc(&fakeAccess{}, true, false)
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"giaBanLe_chu", map[string]any{"maSP": []any{"DEN-01"}, "giaBanLe": "không đổi"}},
		{"ckDaiLy_chu", map[string]any{"maSP": []any{"DEN-01"}, "ckDaiLy": "liên hệ"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, cards := runProp(s, nil, "proposeProductUpdate", tc.args)
			if !strings.Contains(res, `"error"`) || cards != `{"c":[]}` {
				t.Errorf("BUG-EDIT-03: chuỗi số sai định dạng vẫn tạo thẻ (đổi thành 0): res=%s cards=%s", res, cards)
			}
		})
	}
}

// BUG-EDIT-04: proposeProjectUpdate nhận "" làm xoá trắng dữ liệu dự án, còn proposeProductUpdate bỏ qua "" không xoá trắng được trường chữ.
func TestRepro_EDIT04_ProjectUpdateEmptyStringNoWipe(t *testing.T) {
	requireRepro(t, "BUG-EDIT-04")

	t.Run("project_empty_string_no_wipe", func(t *testing.T) {
		s := newSvcView(nil, &fakeAccess{}, newData(), nil)
		res, cards := daRun(t, s, staff, "duan", map[string]any{"tienDo": 50.0, "khachHang": ""})
		if strings.Contains(cards, `"khachHang":""`) {
			t.Errorf("BUG-EDIT-04: proposeProjectUpdate đề xuất xoá trắng khachHang=\"\": res=%s cards=%s", res, cards)
		}
	})

	t.Run("product_clear_ghiChu", func(t *testing.T) {
		s := newSpSvc(&fakeAccess{}, true, false)
		res, cards := runProp(s, nil, "proposeProductUpdate", map[string]any{"maSP": []any{"DEN-01"}, "ghiChu": ""})
		if strings.Contains(res, "Chưa có giá trị mới nào để sửa") {
			t.Errorf("BUG-EDIT-04: proposeProductUpdate không hỗ trợ xoá trắng ghiChu=\"\": res=%s cards=%s", res, cards)
		}
	})
}

// BUG-EDIT-05: Sửa trường không phải giá của SP đã duyệt không có cảnh báo mất trạng thái duyệt.
func TestRepro_EDIT05_ProductUpdateNonPriceApprovalWarn(t *testing.T) {
	requireRepro(t, "BUG-EDIT-05")
	d := spPropData()
	d.products[0].(*omap.Map).Set("daDuyet", true)
	s := newSvcView(nil, &fakeAccess{}, d, nil)
	s.products = &spRightsData{fakeData: d, edit: true, duyet: false}
	res, cards := runProp(s, nil, "proposeProductUpdate", map[string]any{"maSP": []any{"DEN-01"}, "ghiChu": "ghi chú mới"})
	if !strings.Contains(strings.ToLower(cards), "duyệt") {
		t.Errorf("BUG-EDIT-05: thiếu cảnh báo mất trạng thái duyệt khi sửa ghiChu: res=%s cards=%s", res, cards)
	}
}

// BUG-EDIT-06: proposeLineUpdate không chuẩn hoá "Chưa phân tầng" và bỏ qua CatRules ở tab muahang.
func TestRepro_EDIT06_LineUpdateFloorAndMuahangCatRules(t *testing.T) {
	requireRepro(t, "BUG-EDIT-06")

	t.Run("tang_chua_phan_tang", func(t *testing.T) {
		d := bocData()
		d.lines["DA-1"][0].(*omap.Map).Set("tang", "Tầng 1")
		s := bocSvc(&fakeAccess{}, d)
		out, cards := bocRun(t, s, "boc", "proposeLineUpdate", map[string]any{"stt": []any{1.0}, "tang": "Chưa phân tầng"})
		if !strings.Contains(cards, `"fields":{"tang":""}`) {
			t.Errorf("BUG-EDIT-06: sửa tang thành \"Chưa phân tầng\" không chuẩn hoá về \"\": out=%s cards=%s", out, cards)
		}
	})

	t.Run("cat_rules_muahang", func(t *testing.T) {
		d := bocData()
		acc := &catAccess{fakeAccess: &fakeAccess{}, deny: map[string]bool{"3.2.1/soLuong": true}}
		s := bocSvc(acc, d)
		out, cards := bocRun(t, s, "muahang", "proposeLineUpdate", map[string]any{"stt": []any{1.0}, "soLuong": 9.0})
		if cards != "[]" || !strings.Contains(out, `"error"`) {
			t.Errorf("BUG-EDIT-06: tab muahang bỏ qua CatRules cho cột soLuong ở hạng mục 3.2.1: out=%s cards=%s", out, cards)
		}
	})

	t.Run("bocLocked_markup_allowed", func(t *testing.T) {
		d := bocData()
		acc := &fakeAccess{denied: map[string]bool{"boc/donGia": true}}
		s := bocSvc(acc, d)
		out, cards := bocRun(t, s, "boc", "proposeLineUpdate", map[string]any{"stt": []any{1.0}, "donGia": 900000.0})
		if strings.Contains(out, "Bạn không được sửa cột Đơn giá bán") || cards == "[]" {
			t.Errorf("BUG-EDIT-06: bocLocked chặn sửa donGiaBan dù vẫn sửa được qua markup/margin/lnVnd: out=%s cards=%s", out, cards)
		}
	})
}

// BUG-DEL-03: thucThi.lines của proposeLineDelete thiếu donGiaBan / tang để frontend kiểm stale chặt.
func TestRepro_DEL03_LineDeleteExecStaleFields(t *testing.T) {
	requireRepro(t, "BUG-DEL-03")
	d := bocData()
	d.lines["DA-1"][0].(*omap.Map).Set("donGiaBan", 500000.0).Set("tang", "Tầng 1").Set("khuVuc", "WC 1")
	s := bocSvc(&fakeAccess{}, d)
	_, cards := bocRun(t, s, "boc", "proposeLineDelete", map[string]any{"stt": []any{1.0}})
	for _, want := range []string{`"donGiaBan"`, `"tang"`} {
		if !strings.Contains(cards, want) {
			t.Errorf("BUG-DEL-03: proposeLineDelete thucThi.lines thiếu %s để kiểm stale chặt: %s", want, cards)
		}
	}
}

// BUG-DEL-01: proposeProductDelete không kiểm _an theo người tạo/thương hiệu (lúc xác nhận sẽ lỗi 403).
func TestRepro_DEL01_ProductDeleteOwnerHidden(t *testing.T) {
	requireRepro(t, "BUG-DEL-01")
	s := newSpSvc(&fakeAccess{}, true, false)
	res, cards := runProp(s, nil, "proposeProductDelete", map[string]any{"maSP": []any{"DEN-03"}})
	if !strings.Contains(res, `"error"`) || cards != `{"c":[]}` {
		t.Errorf("BUG-DEL-01: proposeProductDelete vẫn dựng thẻ xoá cho SP có _an (DEN-03): res=%s cards=%s", res, cards)
	}
}

// BUG-DEL-04: sp.gate() gửi proposeLineDelete dù user không có quyền Xoá ở lineTab đang mở (chỉ có ở duan).
func TestRepro_DEL04_ProposeGateMatchesLineTab(t *testing.T) {
	requireRepro(t, "BUG-DEL-04")
	acc := &fakeAccess{noAct: map[string]bool{
		"boc/delete":     true,
		"chiphi/delete":  true,
		"export/delete":  true,
		"muahang/delete": true,
	}}
	s := bocSvc(acc, bocData())
	ts, err := s.toolsFor(ctxCo(), &turn{s: s, a: staff, tab: "boc", maDA: "DA-1"}, "boc")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(toolNamesOf(ts), "proposeLineDelete") {
		var _ contracts.AccessChecker = acc
		t.Errorf("BUG-DEL-04: tab boc vẫn gửi proposeLineDelete dù user chỉ có quyền Xoá ở duan: %s", toolNamesOf(ts))
	}
}
