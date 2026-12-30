package quoterequests

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// fakeNotices: thông báo chưa đọc = những gì fakeNotifier đã gửi, trừ mã đã đánh dấu đọc.
type fakeNotices struct {
	n    *fakeNotifier
	read map[string]bool
}

func (f *fakeNotices) UnreadRefs(_ context.Context, uid any, kind string) ([]string, error) {
	out := []string{}
	for _, x := range f.n.sent {
		if x.to == jsval.Str(uid) && x.kind == kind && !f.read[x.to+x.ref] {
			out = append(out, x.ref)
		}
	}
	return out, nil
}

func (f *fakeNotices) ReadByRef(_ context.Context, uid any, _, ref string) error {
	f.read[jsval.Str(uid)+ref] = true
	return nil
}

func TestSoBaoGiaMoiTrenTab(t *testing.T) {
	e := newEnv(t)
	e.s.notices = &fakeNotices{n: e.n, read: map[string]bool{}}
	count := func(uid string, want int) {
		t.Helper()
		ctx, a := as(uid)
		if ids := jsval.AsArray(e.ok(e.s.Unread(ctx, a)).Val("ids")); len(ids) != want {
			t.Errorf("%s: %v, muốn %d", uid, ids, want)
		}
	}
	quote := func(id string, ver string) {
		t.Helper()
		line := jsval.Str(item(e.get("a1", id), 0).Val("id"))
		e.ok(e.save("x1", id, `{"version":`+ver+`,"submit":true,"items":[{"id":`+line+`,"unitPrice":5}]}`))
	}
	view := func(uid, id string) (*omap.Map, error) {
		ctx, a := as(uid)
		return e.s.View(ctx, a, id)
	}
	id, id2 := e.send(), e.send()
	count("a1", 0) // mới gửi, chưa ai báo giá
	quote(id, "1")
	quote(id2, "1")
	count("a1", 2)
	count("xem", 0) // không phải người gửi
	count("b1", 0)

	_, err := view("b1", id)
	e.code(err, 404) // công ty khác
	_, err = view("x1", id)
	e.code(err, 403) // nhà cung cấp
	_, err = view("khong", id)
	e.code(err, 403)
	ctx, k := as("khong")
	_, err = e.s.Unread(ctx, k)
	e.code(err, 403)
	count("a1", 2)

	e.ok(view("a1", id))
	count("a1", 1)
	e.ok(e.patch("a1", id2, `{"version":2,"status":"chosen"}`)) // đã xử lý mà chưa mở xem
	count("a1", 0)
}
