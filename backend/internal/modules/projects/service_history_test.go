package projects

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

type fakeHist struct {
	row     *omap.Map
	readErr error
	insErr  error
	rows    []*omap.Map
	delErr  error
	deleted []string
	reads   int
}

func (h *fakeHist) ProjectRow(context.Context, any) (*omap.Map, error) {
	h.reads++
	return h.row, h.readErr
}
func (h *fakeHist) InsertHistory(_ context.Context, rows []*omap.Map) error {
	h.rows = append(h.rows, rows...)
	return h.insErr
}
func (h *fakeHist) DeleteHistory(_ context.Context, maDA, congTyID any) error {
	d := str(maDA)
	if congTyID != nil {
		d += "@" + str(congTyID)
	}
	h.deleted = append(h.deleted, d)
	return h.delErr
}

func histSvc(f *fakeRepo, h *fakeHist) *Service {
	s := New(Deps{Repo: f, History: h})
	s.now = func() string { return "<ts>" }
	return s
}

func histCtx() context.Context {
	return actor.With(context.Background(), &actor.Actor{UID: "u-1", U: "an", R: "staff"})
}

// histCoCtx: người của công ty c-1 (database tự lọc lịch sử theo công ty).
func histCoCtx() context.Context {
	return tenant.With(histCtx(), tenant.Ctx{UID: "u-1", Role: "user", CongTyID: "c-1"})
}

// Sửa thông tin dự án: mỗi trường đổi 1 dòng (nhãn tiếng Việt, cũ, mới, người sửa); trường gửi lên mà không đổi thì bỏ.
func TestUpdateProjectWritesHistory(t *testing.T) {
	before := omap.Of("ma_da", "DA-1", "cong_ty_id", "c-1", "ten_du_an", "Nhà A", "khach_hang", "Ông B", "vat_pct", "10",
		"trang_thai", "Bản nháp", "dia_chi", nil)
	after := omap.Of("ma_da", "DA-1", "cong_ty_id", "c-1", "ten_du_an", "Nhà A2", "khach_hang", "Ông B", "vat_pct", 10.0,
		"trang_thai", "Đang thực hiện", "dia_chi", "Hà Nội", "cap_nhat", "<ts>")
	f := &fakeRepo{ret: omap.Of("UpdateProject", []any{after})}
	h := &fakeHist{row: before}
	_, err := histSvc(f, h).UpdateProject(histCtx(), "DA-1", omap.Of("ten", "Nhà A2", "khachHang", "Ông B", "vat", 10.0,
		"trangThai", "Đang thực hiện", "diaChi", "Hà Nội"))
	if err != nil {
		t.Fatal(err)
	}
	got, _ := omap.MarshalString(h.rows)
	want := `[{"cong_ty_id":"c-1","ma_da":"DA-1","field":"Tên dự án","old_value":"Nhà A","new_value":"Nhà A2","changed_by":"u-1","changed_by_name":"an"},` +
		`{"cong_ty_id":"c-1","ma_da":"DA-1","field":"Địa điểm","old_value":"","new_value":"Hà Nội","changed_by":"u-1","changed_by_name":"an"},` +
		`{"cong_ty_id":"c-1","ma_da":"DA-1","field":"Trạng thái","old_value":"Bản nháp","new_value":"Đang thực hiện","changed_by":"u-1","changed_by_name":"an"}]`
	if got != want {
		t.Errorf("lịch sử:\n  %s\n  cần %s", got, want)
	}
	// repo giả chỉ thấy đúng 1 lệnh UpdateProject (log golden không đổi)
	if len(f.log) != 1 {
		t.Errorf("repo nhận %d lệnh", len(f.log))
	}
}

// Không đổi gì / không đọc được dòng cũ / ghi lịch sử lỗi: việc sửa vẫn thành công, không ghi dòng thừa.
func TestUpdateProjectHistoryEdges(t *testing.T) {
	row := omap.Of("ma_da", "DA-1", "cong_ty_id", "c-1", "ten_du_an", "Nhà A")
	f := &fakeRepo{ret: omap.Of("UpdateProject", []any{row})}
	h := &fakeHist{row: row}
	if _, err := histSvc(f, h).UpdateProject(histCtx(), "DA-1", omap.Of("ten", "Nhà A")); err != nil || len(h.rows) != 0 {
		t.Errorf("không đổi: %v %d dòng", err, len(h.rows))
	}
	h = &fakeHist{readErr: errors.New("hỏng")}
	f = &fakeRepo{ret: omap.Of("UpdateProject", []any{omap.Of("ma_da", "DA-1", "ten_du_an", "B")})}
	if p, err := histSvc(f, h).UpdateProject(histCtx(), "DA-1", omap.Of("ten", "B")); err != nil || p == nil || len(h.rows) != 0 {
		t.Errorf("đọc lỗi: %v %v %d", p, err, len(h.rows))
	}
	h = &fakeHist{row: row, insErr: errors.New("relation \"project_histories\" does not exist")}
	f = &fakeRepo{ret: omap.Of("UpdateProject", []any{omap.Of("ma_da", "DA-1", "cong_ty_id", "c-1", "ten_du_an", "B")})}
	if p, err := histSvc(f, h).UpdateProject(histCtx(), "DA-1", omap.Of("ten", "B")); err != nil || p == nil || len(h.rows) != 1 {
		t.Errorf("ghi lỗi: %v %v %d", p, err, len(h.rows))
	}
	// sửa hỏng: không ghi lịch sử
	h = &fakeHist{row: row}
	f = &fakeRepo{errs: omap.Of("UpdateProject", "hỏng")}
	if _, err := histSvc(f, h).UpdateProject(histCtx(), "DA-1", omap.Of("ten", "B")); err == nil || len(h.rows) != 0 {
		t.Errorf("sửa hỏng: %v %d", err, len(h.rows))
	}
}

func TestProjHistDiff(t *testing.T) {
	b := omap.Of("vat_pct", "8", "tien_do_pct", nil, "ghi_chu", " x ", "nhom_tu_tao", "A|B", "cap_nhat", "1")
	a := omap.Of("vat_pct", 8.0, "tien_do_pct", 30.0, "ghi_chu", "x", "nhom_tu_tao", "A|B|C", "cap_nhat", "2")
	got := projHistDiff(b, a, omap.Of("vat_pct", 8, "tien_do_pct", 30, "ghi_chu", "x", "nhom_tu_tao", "", "cap_nhat", "2"))
	want := [][3]string{{"Tiến độ", "", "30"}, {"Hạng mục tự tạo", "A|B", "A|B|C"}}
	if len(got) != len(want) {
		t.Fatalf("diff = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("diff[%d] = %v, cần %v", i, got[i], want[i])
		}
	}
}

// Xoá dự án xoá luôn lịch sử của mã đó; database cũ thiếu bảng (42P01 / PGRST205) vẫn xoá được dự án; lỗi khác -> không xoá dự án.
func TestDeleteProjectDeletesHistory(t *testing.T) {
	f := &fakeRepo{}
	h := &fakeHist{}
	if r, err := histSvc(f, h).DeleteProject(histCoCtx(), "DA-1"); err != nil || r == nil || len(h.deleted) != 1 || h.deleted[0] != "DA-1" || h.reads != 0 {
		t.Errorf("xoá: %v %v %v (đọc %d)", r, err, h.deleted, h.reads)
	}
	// repo giả vẫn đúng 4 lệnh như golden Node (lịch sử đi đường HistoryStore riêng)
	if got := mustJSON(t, f.log); len(f.log) != 4 || !strings.Contains(got, `"DeleteProject"`) {
		t.Errorf("repo nhận: %s", got)
	}
	for _, code := range []string{"42P01", "PGRST205"} {
		f = &fakeRepo{}
		h = &fakeHist{delErr: &database.Error{Msg: `relation "project_histories" does not exist`, Code: code, Status: 404}}
		if r, err := histSvc(f, h).DeleteProject(histCoCtx(), "DA-1"); err != nil || r == nil || !strings.Contains(mustJSON(t, f.log), `"DeleteProject"`) {
			t.Errorf("thiếu bảng %s: %v %v", code, r, err)
		}
	}
	f = &fakeRepo{}
	h = &fakeHist{delErr: errors.New("timeout")}
	if _, err := histSvc(f, h).DeleteProject(histCoCtx(), "DA-1"); err == nil || strings.Contains(mustJSON(t, f.log), `"DeleteProject"`) {
		t.Errorf("lỗi khác: %v %s", err, mustJSON(t, f.log))
	}
}

// Super chưa chọn công ty (database không tự lọc): xoá lịch sử chỉ trong công ty của dự án, không đụng dòng cùng mã của công ty khác;
// không thấy dự án -> không xoá lịch sử nào; đọc dự án lỗi -> không xoá gì.
func TestDeleteProjectHistorySuperNoCompany(t *testing.T) {
	sup := tenant.With(actor.With(context.Background(), &actor.Actor{UID: "s-1", U: "sup", R: "super"}), tenant.Ctx{UID: "s-1", Role: "super"})
	f := &fakeRepo{}
	h := &fakeHist{row: omap.Of("ma_da", "DA-1", "cong_ty_id", "c-1")}
	if _, err := histSvc(f, h).DeleteProject(sup, "DA-1"); err != nil || len(h.deleted) != 1 || h.deleted[0] != "DA-1@c-1" {
		t.Errorf("super: %v %v", err, h.deleted)
	}
	if len(f.log) != 4 {
		t.Errorf("repo nhận: %s", mustJSON(t, f.log))
	}
	for _, row := range []*omap.Map{nil, omap.Of("ma_da", "DA-1", "cong_ty_id", nil)} {
		f, h = &fakeRepo{}, &fakeHist{row: row}
		if _, err := histSvc(f, h).DeleteProject(sup, "DA-1"); err != nil || len(h.deleted) != 0 || len(f.log) != 4 {
			t.Errorf("không rõ công ty %v: %v %v", row, err, h.deleted)
		}
	}
	f, h = &fakeRepo{}, &fakeHist{readErr: errors.New("timeout")}
	if _, err := histSvc(f, h).DeleteProject(sup, "DA-1"); err == nil || len(h.deleted) != 0 || len(f.log) != 0 {
		t.Errorf("đọc lỗi: %v %v %s", err, h.deleted, mustJSON(t, f.log))
	}
}
