package calendar

import (
	"testing"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func TestWorkbenchEventsRecurringGuest(t *testing.T) {
	repo := newFake()
	s := newSvc(repo, fakeAccess{}, nil)
	an, ctxAn := who(uidAn, "an")
	binh, ctxBinh := who(uidBinh, "binh")
	_, err := s.CreateEvent(ctxAn, an, evBody("recur", "daily", "guests", []any{omap.Of("userId", uidBinh)}))
	if err != nil {
		t.Fatal(err)
	}
	q := contracts.WorkbenchQuery{From: "2026-09-22", To: "2026-09-24", Limit: 50}
	got, err := s.WorkbenchEvents(ctxBinh, binh, q)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Rows) != 3 || got.Coverage != "complete" || got.Rows[0].Val("canRespond") != true || got.Rows[0].Val("response") != "pending" ||
		got.Rows[1].Val("occurrence") != "2026-09-23" || got.Rows[0].Val("startsAt") != "2026-09-22T02:00:00Z" ||
		got.Rows[0].Val("endsAt") != "2026-09-22T03:30:00Z" || got.Rows[0].Val("status") != "scheduled" ||
		got.Rows[0].Val("statusLabel") != "Đã lên lịch" || got.Destination == nil || got.Destination.Val("path") != "/lich" {
		t.Fatalf("lịch: %v", got)
	}
	// Một RSVP cho cả chuỗi: phản hồi áp dụng mọi occurrence, ID vẫn là sự kiện gốc.
	if _, err := s.Respond(ctxBinh, binh, 1, "yes"); err != nil {
		t.Fatal(err)
	}
	got, err = s.WorkbenchEvents(ctxBinh, binh, q)
	if err != nil || len(got.Rows) != 3 || got.Rows[0].Val("response") != "yes" || got.Rows[2].Val("response") != "yes" || got.Rows[2].Val("sourceId") != got.Rows[0].Val("sourceId") {
		t.Fatalf("RSVP cả chuỗi: %v %v", got, err)
	}
	q.Limit = 2
	got, err = s.WorkbenchEvents(ctxBinh, binh, q)
	if err != nil || len(got.Rows) != 2 || got.Coverage != "truncated" {
		t.Fatalf("giới hạn: %+v %v", got, err)
	}
	_, err = newSvc(repo, fakeAccess{deny: map[string]bool{"view": true}}, nil).WorkbenchEvents(ctxBinh, binh, q)
	if status(err) != 403 {
		t.Fatalf("quyền xem: %v", err)
	}
}

func TestWorkbenchEventsAllDayEndOfDayAndMalformed(t *testing.T) {
	repo := newFake()
	s := newSvc(repo, fakeAccess{}, nil)
	an, ctxAn := who(uidAn, "an")
	binh, ctxBinh := who(uidBinh, "binh")
	if _, err := s.CreateEvent(ctxAn, an, evBody("allDay", true, "date", "2026-09-22", "guests", []any{omap.Of("userId", uidAn)})); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateEvent(ctxAn, an, evBody("title", "Hết ngày", "date", "2026-09-22", "start", "09:00", "end", "24:00")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateEvent(ctxAn, an, evBody("title", "Mời Bình", "date", "2026-09-23", "guests", []any{omap.Of("userId", uidBinh)})); err != nil {
		t.Fatal(err)
	}
	q := contracts.WorkbenchQuery{From: "2026-09-22", To: "2026-09-23", Limit: 50}
	got, err := s.WorkbenchEvents(ctxAn, an, q)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Rows) != 3 {
		t.Fatalf("số dòng = %d: %v", len(got.Rows), got.Rows)
	}
	allDay, eod, invited := got.Rows[0], got.Rows[1], got.Rows[2]
	if allDay.Val("allDay") != true || allDay.Val("startsAt") != "2026-09-22" || allDay.Val("endsAt") != "2026-09-23" ||
		allDay.Val("occurrence") != "2026-09-22" || allDay.Val("canRespond") != false || allDay.Val("response") != nil {
		t.Errorf("cả ngày: %v", allDay)
	}
	if eod.Val("allDay") != false || eod.Val("startsAt") != "2026-09-22T02:00:00Z" || eod.Val("endsAt") != "2026-09-22T17:00:00Z" ||
		eod.Val("canRespond") != false || eod.Val("response") != nil {
		t.Errorf("kết thúc 24:00: %v", eod)
	}
	if invited.Val("canRespond") != false || invited.Val("response") != nil {
		t.Errorf("người tạo không phải khách: %v", invited)
	}
	// Dữ liệu phản hồi hỏng: báo lỗi nguồn thay vì đoán trạng thái.
	for _, g := range repo.guests {
		if jsval.Str(g.Val("su_kien_id")) == jsval.Str(invited.Val("sourceId")) && jsval.Str(g.Val("tai_khoan_id")) == uidBinh {
			g.Set("tra_loi", "bogus")
		}
	}
	if _, err := s.WorkbenchEvents(ctxBinh, binh, q); err == nil {
		t.Fatal("phản hồi khách hỏng phải lỗi nguồn")
	}
	// Dòng sự kiện thiếu ngày cũng lỗi thay vì bỏ qua im lặng.
	repo.events = append(repo.events, omap.Of("id", 99.0, "nguoi_tao", uidAn, "ngay", "2026-02-30", "lap_lai", "none", "gio_bat_dau", "09:00", "gio_ket_thuc", "10:00"))
	if _, err := s.WorkbenchEvents(ctxAn, an, contracts.WorkbenchQuery{From: "2026-02-01", To: "2026-03-01", Limit: 50}); err == nil {
		t.Fatal("sự kiện ngày hỏng phải lỗi nguồn")
	}
}
