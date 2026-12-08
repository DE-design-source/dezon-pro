package assistant

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// daRun: chạy proposeProjectUpdate ở tab tab, dự án đang mở DA-1 -> (kết quả cho model, thẻ gửi giao diện dạng JSON).
func daRun(t *testing.T, s *Service, a *actor.Actor, tab string, args map[string]any) (string, string) {
	t.Helper()
	tn := &turn{s: s, a: a, tab: tab, maDA: "DA-1"}
	if fa, ok := s.access.(*fakeAccess); ok {
		tn.hid = hideSet{von: fa.hidden["von"], gia: fa.hidden["giaNCC"], pt: fa.hidden["pt"]}
	}
	res, err := s.runTool(ctxCo(), tn, call("proposeProjectUpdate", args))
	if err != nil {
		t.Fatal(err)
	}
	tn.init(s)
	return mustJSON(res), mustJSON(tn.propCards())
}

// Người duyệt: thẻ "Sửa" lưu thẳng, chỉ trường thay đổi, truoc = giá trị đang lưu; model không thấy thucThi.
func TestProposeProjectUpdateApprover(t *testing.T) {
	v := &fakeView{editReqs: omap.Of("canApprove", true, "items", []any{})}
	s := newSvcView(nil, &fakeAccess{}, newData(), v)
	res, cards := daRun(t, s, staff, "duan", map[string]any{"trangThai": "Hoàn thành", "tienDo": 100.0, "khachHang": "Anh Bình", "sdt": "0909999888"})
	for _, want := range []string{`"nhom":"da","thaoTac":"sua","tieuDe":"Sửa 2 thông tin dự án Nhà phố Q7"`, `"doiTuong":[{"ten":"Nhà phố Q7","ma":"DA-1","id":"t1","chiTiet":""}]`,
		`{"truong":"trangThai","nhan":"Trạng thái","truoc":"Đang thực hiện","sau":"Hoàn thành","tid":""}`, `{"truong":"tienDo","nhan":"Tiến độ (%)","truoc":40,"sau":100,"tid":""}`,
		`"thucThi":{"maDA":"DA-1","cachGhi":"luuThang","fields":{"trangThai":"Hoàn thành","tienDo":100},"truoc":{"trangThai":"Đang thực hiện","tienDo":40}}`,
		`"nguyHiem":false`, `"canhBao":[]`} {
		if !strings.Contains(cards, want) {
			t.Errorf("thẻ thiếu %s: %s", want, cards)
		}
	}
	if strings.Contains(cards, "0909999888") || strings.Contains(cards, `"sdt"`) || strings.Contains(cards, "khachHang") {
		t.Errorf("không được đề xuất SĐT / trường không đổi: %s", cards)
	}
	if strings.Contains(res, "thucThi") || !strings.Contains(res, "CHƯA ghi gì") {
		t.Errorf("model nhận sai: %s", res)
	}
}

// Không có quyền duyệt: thẻ gửi phiếu yêu cầu sửa (chờ duyệt) kèm lý do.
func TestProposeProjectUpdateRequest(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{}, newData(), nil)
	_, cards := daRun(t, s, staff, "dsduan", map[string]any{"ghiChu": "Khách đổi màu sơn", "lyDo": "khách báo qua điện thoại"})
	for _, want := range []string{`"tieuDe":"Gửi yêu cầu sửa 1 thông tin dự án Nhà phố Q7 (chờ duyệt)"`, `"cachGhi":"yeuCau"`,
		`"lyDo":"khách báo qua điện thoại"`, `Lý do gửi người duyệt`, `"truoc":{"ghiChu":""}`} {
		if !strings.Contains(cards, want) {
			t.Errorf("thẻ thiếu %s: %s", want, cards)
		}
	}
}

// Quyền: không có Sửa ở Dự án / Danh sách dự án -> không gửi công cụ, gọi thì {"error"}; chỉ cấm 1 tab thì vẫn được.
func TestProposeProjectUpdateNoEdit(t *testing.T) {
	acc := &fakeAccess{noAct: map[string]bool{"duan/edit": true, "dsduan/edit": true}}
	s := newSvcView(nil, acc, newData(), nil)
	ts, err := s.toolsFor(ctxCo(), &turn{s: s, a: staff, tab: "duan"}, "duan")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(toolNamesOf(ts), "proposeProjectUpdate") {
		t.Errorf("không có quyền Sửa mà vẫn gửi công cụ")
	}
	res, cards := daRun(t, s, staff, "duan", map[string]any{"tienDo": 50.0})
	if !strings.Contains(res, "Bạn không có quyền Sửa ở QS > Dự án") || cards != "[]" {
		t.Errorf("thiếu quyền: %s %s", res, cards)
	}
	s2 := newSvcView(nil, &fakeAccess{noAct: map[string]bool{"duan/edit": true}}, newData(), nil)
	if _, cards := daRun(t, s2, staff, "dsduan", map[string]any{"tienDo": 50.0}); !strings.Contains(cards, `"tienDo"`) {
		t.Errorf("Sửa được ở Danh sách dự án mà không đề xuất: %s", cards)
	}
	// không xem được tab Dự án / Danh sách dự án
	s3 := newSvcView(nil, &fakeAccess{noTab: map[string]bool{"duan": true, "dsduan": true}}, newData(), nil)
	if res, _ := daRun(t, s3, staff, "boc", map[string]any{"tienDo": 50.0}); !strings.Contains(res, noProjTab) {
		t.Errorf("không xem được tab: %s", res)
	}
}

// Mục nhỏ: "Thông tin nâng cao" bị bỏ -> không đề xuất trạng thái / khách...; tên vẫn được. VAT theo itemLocked.
func TestProposeProjectUpdateItems(t *testing.T) {
	s := newSvcView(nil, &fakeAccess{denied: map[string]bool{"dsduan/infoAdv": true}}, newData(), nil)
	if res, cards := daRun(t, s, staff, "duan", map[string]any{"trangThai": "Hoàn thành", "ten": "Nhà phố Q7 mới"}); !strings.Contains(res, "Bạn không được sửa Trạng thái") || cards != "[]" {
		t.Errorf("trường nâng cao bị bỏ: %s %s", res, cards)
	}
	if _, cards := daRun(t, s, staff, "duan", map[string]any{"ten": "Nhà phố Q7 mới"}); !strings.Contains(cards, `"sau":"Nhà phố Q7 mới"`) {
		t.Errorf("đổi tên phải được: %s", cards)
	}
	all := map[string]bool{"boc/kpiVat": true, "chiphi/kpiVat": true, "duan/statVat": true}
	s2 := newSvcView(nil, &fakeAccess{denied: all}, newData(), nil)
	if res, _ := daRun(t, s2, staff, "duan", map[string]any{"vat": 10.0}); !strings.Contains(res, "Bạn không được sửa VAT") {
		t.Errorf("VAT bị bỏ mọi nơi: %s", res)
	}
	s3 := newSvcView(nil, &fakeAccess{denied: map[string]bool{"duan/statVat": true}}, newData(), nil)
	if _, cards := daRun(t, s3, staff, "duan", map[string]any{"vat": 10.0}); !strings.Contains(cards, `"vat":10`) {
		t.Errorf("còn sửa VAT ở Bóc tách thì được: %s", cards)
	}
}

// Kiểm đầu vào: dự án khác dự án đang mở, giá trị sai, không đổi gì, tên trùng / nhiều bản nháp.
func TestProposeProjectUpdateInput(t *testing.T) {
	d := newData()
	s := newSvcView(nil, &fakeAccess{}, d, nil)
	for _, c := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"projectCode": "DA-2", "tienDo": 50.0}, "Chỉ đề xuất sửa dự án đang mở (DA-1)"},
		{map[string]any{"tienDo": 150.0}, "Tiến độ (%) phải là số từ 0 đến 100"},
		{map[string]any{"vat": "mười"}, "VAT (%) phải là số"},
		{map[string]any{"trangThai": "Đã huỷ"}, "Trạng thái chỉ nhận"},
		{map[string]any{"ten": "  "}, "Tên dự án không được để trống"},
		{map[string]any{"tienDo": 40.0, "trangThai": "Đang thực hiện"}, "Không có thay đổi nào"},
		{map[string]any{"sdt": "0909", "diaChi": "x"}, "Không có thay đổi nào"},
		{map[string]any{"ghiChu": strings.Repeat("a", 501)}, "Ghi chú tối đa 500 ký tự"},
		{map[string]any{"ten": "biệt thự thảo điền"}, "Đã có dự án tên"},
	} {
		if res, cards := daRun(t, s, staff, "duan", c.args); !strings.Contains(res, c.want) || cards != "[]" {
			t.Errorf("%v: muốn %q, được %s %s", c.args, c.want, res, cards)
		}
	}
	tn := &turn{s: s, a: staff, tab: "duan"}
	if res, _ := s.runTool(ctxCo(), tn, call("proposeProjectUpdate", map[string]any{"tienDo": 1.0})); !strings.Contains(mustJSON(res), "Chưa mở dự án nào") {
		t.Errorf("chưa mở dự án: %s", mustJSON(res))
	}
	d.projects = append(d.projects, omap.Of("maDA", "DA-1b", "ten", "nhà phố q7", "ngayTao", "2026-03-01"))
	if res, _ := daRun(t, newSvcView(nil, &fakeAccess{}, d, nil), staff, "duan", map[string]any{"ten": "Nhà phố Q7 B"}); !strings.Contains(res, "Dự án có 2 bản nháp") {
		t.Errorf("nhiều bản nháp: %s", res)
	}
}
