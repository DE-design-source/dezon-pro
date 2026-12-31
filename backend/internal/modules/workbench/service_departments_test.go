package workbench

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"qspro-backend/internal/config"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

type fakeDepartmentSource struct {
	items []contracts.WorkbenchDepartment
	err   error
	calls atomic.Int32
}

func (f *fakeDepartmentSource) WorkbenchDepartments(context.Context, *actor.Actor) ([]contracts.WorkbenchDepartment, error) {
	f.calls.Add(1)
	return f.items, f.err
}

func TestOverviewSkipsCalendarProvidersAndKeepsEmptyFields(t *testing.T) {
	var calCalls, apptCalls atomic.Int32
	page := omap.Of("kind", "page", "path", "/ok", "label", "Mở")
	s := newSourcesService(map[string]contracts.WorkbenchReadFunc{
		"calendar": func(context.Context, *actor.Actor, contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			calCalls.Add(1)
			return contracts.WorkbenchReadResult{Rows: []*omap.Map{wbAgenda("calendar", "1", "2026-12-29", "2026-12-29T01:00:00Z", "pending", true)},
				Coverage: "complete", Destination: page}, nil
		},
		"salesAppointments": func(context.Context, *actor.Actor, contracts.WorkbenchQuery) (contracts.WorkbenchReadResult, error) {
			apptCalls.Add(1)
			return contracts.WorkbenchReadResult{Rows: []*omap.Map{wbAgenda("salesAppointments", "2", "2026-12-29", "2026-12-29T01:00:00Z", nil, false)},
				Coverage: "complete", Destination: page}, nil
		},
		"sales": okProvider("complete", page, wbTask("sales", "1", "assigned", "2026-12-30", false)),
	})
	ctx, a := testCtx("ct-1", "u-1")
	out, err := s.Overview(ctx, a, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if calCalls.Load() != 0 || apptCalls.Load() != 0 {
		t.Fatalf("provider lịch bị gọi: calendar=%d salesAppointments=%d", calCalls.Load(), apptCalls.Load())
	}
	sources := jsval.AsMap(out.Val("sources"))
	for _, key := range []string{"calendar", "salesAppointments"} {
		if st := jsval.AsMap(sources.Val(key)); st.Val("state") != "forbidden" {
			t.Errorf("nguồn %s = %v, muốn forbidden", key, st)
		}
	}
	if agenda := jsval.AsArray(out.Val("agenda")); len(agenda) != 0 {
		t.Errorf("agenda phải rỗng: %v", agenda)
	}
	if sm := jsval.AsMap(out.Val("summary")); sm.Val("invitationsShown") != nil {
		t.Errorf("invitationsShown phải null: %v", sm)
	}
	if dests := jsval.AsMap(out.Val("sourceDestinations")); dests.Has("calendar") || dests.Has("salesAppointments") {
		t.Errorf("không được trả đích lịch: %v", dests)
	}
	if tasks := jsval.AsArray(out.Val("tasks")); len(tasks) != 1 {
		t.Errorf("nguồn khác phải giữ nguyên: %v", tasks)
	}
}

func TestDepartmentsAndTodoDepartmentContract(t *testing.T) {
	repo := newFakeRepo()
	s := newTestService(repo, nil, &fakeCompany{})
	ds := &fakeDepartmentSource{items: []contracts.WorkbenchDepartment{{ID: "7", Name: "Kinh doanh"}}}
	s.departments = ds
	ctx, a := testCtx("ct-1", "u-1")

	// Không có phòng ban: không gọi nguồn HR; response vẫn có department:null.
	out := createTodo(t, s, ctx, a, omap.Of("title", "Không phòng"))
	if out.Val("department") != nil || ds.calls.Load() != 0 {
		t.Fatalf("todo không phòng: out=%v calls=%d", out, ds.calls.Load())
	}

	// Có phòng: server chuẩn hóa/tra cứu và trả object {id,name}; ID lưu dạng bigint.
	created := createTodo(t, s, ctx, a, omap.Of("title", "Có phòng", "departmentId", "7"))
	dep := jsval.AsMap(created.Val("department"))
	if dep == nil || dep.Val("id") != "7" || dep.Val("name") != "Kinh doanh" {
		t.Fatalf("department = %v", created.Val("department"))
	}
	if created.Val("title") != "Có phòng" || created.Val("version") != int64(1) {
		t.Fatalf("todo tạo sai: %v", created)
	}
	page, err := s.ListTodos(ctx, a, "open", "10", "")
	if err != nil {
		t.Fatal(err)
	}
	items := jsval.AsArray(page.Val("items"))
	if len(items) != 2 || jsval.AsMap(items[0]).Val("department") == nil {
		t.Fatalf("list department: %v", items)
	}
	// PATCH không gửi departmentId: giữ nguyên phòng ban.
	upd, err := s.UpdateTodo(ctx, a, jsval.Str(created.Val("id")), omap.Of("version", 1.0, "title", "Đổi tên"))
	if err != nil {
		t.Fatal(err)
	}
	if upd.Val("version") != int64(2) || jsval.AsMap(upd.Val("department")) == nil {
		t.Fatalf("patch giữ phòng: %v", upd)
	}
	// PATCH null: xóa liên kết, version tăng.
	cleared, err := s.UpdateTodo(ctx, a, jsval.Str(created.Val("id")), omap.Of("version", 2.0, "departmentId", nil))
	if err != nil {
		t.Fatal(err)
	}
	if cleared.Val("department") != nil || cleared.Val("version") != int64(3) {
		t.Fatalf("patch xóa phòng: %v", cleared)
	}
	// Gán lại; PATCH lại cùng ID là no-op không tăng version.
	again, err := s.UpdateTodo(ctx, a, jsval.Str(created.Val("id")), omap.Of("version", 3.0, "departmentId", "7"))
	if err != nil {
		t.Fatal(err)
	}
	if jsval.AsMap(again.Val("department")) == nil || again.Val("version") != int64(4) {
		t.Fatalf("patch gán lại: %v", again)
	}
	noop, err := s.UpdateTodo(ctx, a, jsval.Str(created.Val("id")), omap.Of("version", 4.0, "departmentId", "7"))
	if err != nil || noop.Val("version") != int64(4) {
		t.Fatalf("patch no-op: %v %v", noop, err)
	}
	// ID ngoài danh sách, sai kiểu, rỗng đều 400; nguồn 403 không cấp quyền.
	for _, body := range []*omap.Map{
		omap.Of("title", "x", "departmentId", "999"),
		omap.Of("title", "x", "departmentId", "abc"),
		omap.Of("title", "x", "departmentId", ""),
		omap.Of("title", "x", "departmentId", 7.0),
		omap.Of("title", "x", "departmentId", true),
	} {
		if _, err := s.CreateTodo(ctx, a, body); err == nil {
			t.Errorf("departmentId xấu phải lỗi: %v", body)
		} else if st, code := codeOf(t, err); st != 400 || code != "INVALID_INPUT" {
			t.Errorf("departmentId xấu = %d/%s (%v)", st, code, err)
		}
	}
	ds.err = apperr403("không có quyền")
	if _, err := s.CreateTodo(ctx, a, omap.Of("title", "x", "departmentId", "7")); err == nil {
		t.Fatal("nguồn 403 phải chặn gán phòng")
	} else if st, code := codeOf(t, err); st != 403 || code != "FORBIDDEN" {
		t.Fatalf("nguồn 403 = %d/%s (%v)", st, code, err)
	}
	// Không có quyền xem phòng ban: todo cũ có department_id vẫn đọc/sửa bình thường, không lộ tên.
	ds.err = apperr403("không có quyền")
	row := repo.rows[0]
	row.Set("phong_ban_id", int64(7))
	page, err = s.ListTodos(ctx, a, "open", "10", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range jsval.AsArray(page.Val("items")) {
		m := jsval.AsMap(x)
		if m.Val("id") == jsval.Str(row.Val("id")) && m.Val("department") != nil {
			t.Fatalf("không có quyền phòng ban mà lộ department: %v", m)
		}
	}
	upd2, err := s.UpdateTodo(ctx, a, jsval.Str(row.Val("id")), omap.Of("version", 1.0, "title", "Vẫn sửa được"))
	if err != nil || upd2.Val("department") != nil {
		t.Fatalf("todo cũ không có quyền phòng phải sửa được và department null: %v %v", upd2, err)
	}
}

func TestListDepartmentsContractAndErrors(t *testing.T) {
	ctx, a := testCtx("ct-1", "u-1")
	repo := newFakeRepo()
	s := newTestService(repo, nil, &fakeCompany{})
	if _, err := s.ListDepartments(ctx, a); err == nil {
		t.Fatal("chưa nối nguồn phòng ban phải 403")
	} else {
		wantErr(t, err, 403, "FORBIDDEN")
	}
	ds := &fakeDepartmentSource{items: []contracts.WorkbenchDepartment{{ID: " 2 ", Name: " Nhân sự "}, {ID: "", Name: "x"}}}
	s.departments = ds
	out, err := s.ListDepartments(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	items := jsval.AsArray(out.Val("items"))
	if len(items) != 1 || jsval.AsMap(items[0]).Val("id") != "2" || jsval.AsMap(items[0]).Val("name") != "Nhân sự" {
		t.Fatalf("items = %v", items)
	}
	if strings.Contains(jsval.Str(out.Val("items")), "salary") {
		t.Fatal("không được lộ dữ liệu khác")
	}
	ds.err = apperr403("cấm")
	if _, err := s.ListDepartments(ctx, a); err == nil {
		t.Fatal("nguồn 403 phải trả 403")
	} else {
		wantErr(t, err, 403, "FORBIDDEN")
	}
	// Tắt toàn bộ Workbench vẫn chặn trước mọi truy vấn.
	offDS := &fakeDepartmentSource{items: []contracts.WorkbenchDepartment{{ID: "1", Name: "A"}}}
	off := New(Deps{Repo: repo, Access: newFakeAccess(), Companies: &fakeCompany{}, Departments: offDS,
		Cfg: &config.Config{AuthSecret: "x", WorkbenchDisabled: true}, Now: func() time.Time { return testNow }})
	if _, err := off.ListDepartments(ctx, a); err == nil {
		t.Fatal("Workbench tắt phải chặn")
	} else {
		wantErr(t, err, 403, "FORBIDDEN")
	}
	if offDS.calls.Load() != 0 {
		t.Fatal("nguồn phòng ban không được gọi khi Workbench tắt")
	}
}

func apperr403(msg string) error { return apperr.E(403, msg, "FORBIDDEN") }
