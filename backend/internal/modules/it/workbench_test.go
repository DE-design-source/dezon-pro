package it

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func TestWorkbenchTasksPersonalAssignedCreatedAndClosed(t *testing.T) {
	f := newFake()
	f.staff = []*omap.Map{
		omap.Of("id", 1.0, "username", "user-u1", "role", "staff", "perms", "boc"),
		omap.Of("id", 2.0, "username", "user-u2", "role", "staff", "perms", "boc"),
		omap.Of("id", 3.0, "username", "user-u3", "role", "staff", "perms", "boc"),
	}
	ctx1, a1 := ctxAs("u1", "user", "ct-1")
	ctx2, a2 := ctxAs("u2", "user", "ct-1")
	ctx3, a3 := ctxAs("u3", "user", "ct-1")
	noIT := newSvc(f, "boc")

	created, err := noIT.CreateTicket(ctx1, a1, omap.Of("title", "Mình gửi", "deadline", "2026-12-10"))
	if err != nil {
		t.Fatal(err)
	}
	assigned, err := noIT.CreateTicket(ctx2, a2, omap.Of("title", "Được giao", "deadline", "",
		"roles", []any{omap.Of("label", "Người sửa", "people", []any{omap.Of("name", "U1", "username", "user-u1")})}))
	if err != nil {
		t.Fatal(err)
	}
	both, err := noIT.CreateTicket(ctx1, a1, omap.Of("title", "Vừa gửi vừa giao", "deadline", "2026-12-05",
		"roles", []any{omap.Of("label", "Người sửa", "people", []any{omap.Of("name", "U1", "username", "user-u1")})}))
	if err != nil {
		t.Fatal(err)
	}
	other, err := noIT.CreateTicket(ctx3, a3, omap.Of("title", "Người khác", "deadline", "2026-12-10"))
	if err != nil {
		t.Fatal(err)
	}
	closed, err := noIT.CreateTicket(ctx2, a2, omap.Of("title", "Đã đóng", "deadline", "2026-12-10",
		"roles", []any{omap.Of("label", "Người sửa", "people", []any{omap.Of("name", "U1", "username", "user-u1")})}))
	if err != nil {
		t.Fatal(err)
	}
	_ = other
	f.tickets[jsval.ToNumber(closed.(*omap.Map).Val("id"))].Set("trang_thai", "dong")
	overdue, err := noIT.CreateTicket(ctx2, a2, omap.Of("title", "Quá hạn", "deadline", "2026-11-20",
		"roles", []any{omap.Of("label", "Người sửa", "people", []any{omap.Of("name", "U1", "username", "user-u1")})}))
	if err != nil {
		t.Fatal(err)
	}
	future, err := noIT.CreateTicket(ctx2, a2, omap.Of("title", "Tương lai", "deadline", "2027-01-05",
		"roles", []any{omap.Of("label", "Người sửa", "people", []any{omap.Of("name", "U1", "username", "user-u1")})}))
	if err != nil {
		t.Fatal(err)
	}
	_ = future

	q := contracts.WorkbenchQuery{From: "2026-12-01", To: "2026-12-31", Limit: 50}
	res, err := noIT.WorkbenchTasks(ctx1, a1, q)
	if err != nil {
		t.Fatal(err)
	}
	if res.Destination != nil {
		t.Errorf("người chỉ dùng luồng báo lỗi không có đích trang IT: %v", res.Destination)
	}
	if res.Coverage != "unknown" || len(res.Rows) != 4 {
		t.Fatalf("rows=%d coverage=%q", len(res.Rows), res.Coverage)
	}
	wantIDs := []string{
		jsval.Str(overdue.(*omap.Map).Val("id")),
		jsval.Str(both.(*omap.Map).Val("id")),
		jsval.Str(created.(*omap.Map).Val("id")),
		jsval.Str(assigned.(*omap.Map).Val("id")),
	}
	var got []string
	byID := map[string]*omap.Map{}
	for _, r := range res.Rows {
		id := jsval.Str(r.Val("sourceId"))
		got = append(got, id)
		byID[id] = r
	}
	if strings.Join(got, ",") != strings.Join(wantIDs, ",") {
		t.Fatalf("thứ tự/ID = %v, muốn %v", got, wantIDs)
	}
	if byID[jsval.Str(both.(*omap.Map).Val("id"))].Val("relation") != "assigned" {
		t.Errorf("vừa gửi vừa được giao phải ưu tiên assigned")
	}
	if byID[jsval.Str(created.(*omap.Map).Val("id"))].Val("relation") != "created" {
		t.Errorf("việc mình gửi phải relation created")
	}
	if byID[jsval.Str(assigned.(*omap.Map).Val("id"))].Val("dueDate") != nil {
		t.Errorf("hạn trống phải null: %v", byID[jsval.Str(assigned.(*omap.Map).Val("id"))].Val("dueDate"))
	}
	if byID[jsval.Str(created.(*omap.Map).Val("id"))].Val("destination") != nil {
		t.Errorf("relation created ở luồng báo lỗi không mở được /it?ticket: %v", byID[jsval.Str(created.(*omap.Map).Val("id"))].Val("destination"))
	}
	for _, id := range []string{jsval.Str(overdue.(*omap.Map).Val("id")), jsval.Str(both.(*omap.Map).Val("id")), jsval.Str(assigned.(*omap.Map).Val("id"))} {
		d := jsval.AsMap(byID[id].Val("destination"))
		if d == nil || d.Val("kind") != "record" || d.Val("path") != "/it?ticket="+id+"&from=workbench" || d.Val("label") != "Mở ticket" {
			t.Errorf("đích record %s: %v", id, byID[id].Val("destination"))
		}
	}
	for _, r := range res.Rows {
		if r.Val("canComplete") != false || r.Val("done") != false || r.Val("source") != "it" || r.Val("status") != "moi" || r.Val("statusLabel") != "Mới" {
			t.Errorf("dòng sai: %v", r)
		}
		keys := strings.Join(r.Keys(), ",")
		if strings.Contains(keys, "images") || strings.Contains(keys, "desc") || strings.Contains(keys, "page") {
			t.Errorf("lộ trường ngoài hợp đồng: %s", keys)
		}
	}
	if len(f.assets) != 0 {
		t.Errorf("không được trả thiết bị: %v", f.assets)
	}

	// Có quyền trang IT: vẫn chỉ ticket cá nhân (không lấy overview toàn công ty), có đích trang + record cho cả created.
	withIT := newSvc(f, "it")
	res2, err := withIT.WorkbenchTasks(ctx1, a1, q)
	if err != nil {
		t.Fatal(err)
	}
	if res2.Destination == nil || res2.Destination.Val("path") != "/it" || res2.Destination.Val("label") != "Mở IT" {
		t.Fatalf("đích trang IT: %v", res2.Destination)
	}
	if len(res2.Rows) != 4 {
		t.Fatalf("có quyền IT vẫn phải chỉ ticket cá nhân: %d", len(res2.Rows))
	}
	for _, r := range res2.Rows {
		if r.Val("sourceId") == jsval.Str(other.(*omap.Map).Val("id")) || r.Val("sourceId") == jsval.Str(future.(*omap.Map).Val("id")) {
			t.Errorf("lọt ticket ngoài phạm vi: %v", r)
		}
	}
	createdID := jsval.Str(created.(*omap.Map).Val("id"))
	if d := jsval.AsMap(byID[createdID].Val("destination")); d != nil {
		// biến byID của res cũ; kiểm lại res2
		_ = d
	}
	found := false
	for _, r := range res2.Rows {
		if r.Val("sourceId") == createdID {
			found = true
			d := jsval.AsMap(r.Val("destination"))
			if d == nil || d.Val("path") != "/it?ticket="+createdID+"&from=workbench" {
				t.Errorf("có quyền IT phải mở được ticket đã gửi: %v", r.Val("destination"))
			}
		}
	}
	if !found {
		t.Error("thiếu ticket created")
	}

	// Vượt trần: cắt sau lọc, báo truncated.
	one, err := noIT.WorkbenchTasks(ctx1, a1, contracts.WorkbenchQuery{From: "2026-12-01", To: "2026-12-31", Limit: 1})
	if err != nil || len(one.Rows) != 1 || one.Coverage != "truncated" {
		t.Fatalf("giới hạn: %+v %v", one, err)
	}
	// Hạn hỏng -> lỗi nguồn, không đoán.
	f.tickets[jsval.ToNumber(assigned.(*omap.Map).Val("id"))].Set("han_xu_ly", "bad-date")
	if _, err := noIT.WorkbenchTasks(ctx1, a1, q); err == nil {
		t.Fatal("hạn hỏng phải lỗi")
	}
	// Thiếu tenant -> lỗi.
	if _, err := noIT.WorkbenchTasks(context.Background(), &actor.Actor{UID: "u1", U: "user-u1", R: "user", CT: "ct-1"}, q); err == nil {
		t.Fatal("thiếu tenant phải lỗi")
	}
}
