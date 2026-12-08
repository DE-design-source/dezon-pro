package calendar

import (
	"context"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// fakeAccess: quyền lich/main theo thao tác; deny chứa thao tác bị từ chối.
type fakeAccess struct{ deny map[string]bool }

func (f fakeAccess) Can(_ context.Context, a *actor.Actor, module, tab, action string) (bool, error) {
	return a != nil && module == Module && tab == Tab && !f.deny[action], nil
}
func (f fakeAccess) LegacyAny(context.Context, *actor.Actor, string) (bool, error) { return false, nil }

// fakeSales: nguồn lịch hẹn Kinh doanh giả.
type fakeSales struct {
	items []*omap.Map
	err   error
}

func (f fakeSales) MyAppointments(context.Context, *actor.Actor, string, string) ([]*omap.Map, error) {
	return f.items, f.err
}

// fakeRepo: kho trong bộ nhớ (1 công ty).
type fakeRepo struct {
	events, guests, users []*omap.Map
	nextEv, nextG         float64
}

func strIn(v any, xs []string) bool {
	s := jsval.Str(v)
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func (r *fakeRepo) GuestRowsOfUsers(_ context.Context, ids []string) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, g := range r.guests {
		if strIn(g.Val("tai_khoan_id"), ids) {
			out = append(out, g.Clone())
		}
	}
	return out, nil
}

func (r *fakeRepo) EventsInRange(_ context.Context, from, to string, creators []string, ids []any) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, e := range r.events {
		in := strIn(e.Val("nguoi_tao"), creators)
		for _, id := range ids {
			in = in || jsval.Str(id) == jsval.Str(e.Val("id"))
		}
		d := jsval.Str(e.Val("ngay"))
		if !in || d > to || (e.Val("lap_lai") == "none" && d < from) {
			continue
		}
		out = append(out, e.Clone())
	}
	return out, nil
}

func (r *fakeRepo) GuestsOf(_ context.Context, ids []any) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, g := range r.guests {
		for _, id := range ids {
			if jsval.Str(id) == jsval.Str(g.Val("su_kien_id")) {
				out = append(out, g.Clone())
			}
		}
	}
	return out, nil
}

func (r *fakeRepo) find(id float64) int {
	for i, e := range r.events {
		if e.Val("id") == id {
			return i
		}
	}
	return -1
}

func (r *fakeRepo) GetEvent(_ context.Context, id float64, _ bool) (*omap.Map, error) {
	if i := r.find(id); i >= 0 {
		return r.events[i].Clone(), nil
	}
	return nil, nil
}

func (r *fakeRepo) InsertEvent(_ context.Context, row *omap.Map) (*omap.Map, error) {
	r.nextEv++
	e := row.Clone().Set("id", r.nextEv)
	r.events = append(r.events, e)
	return e.Clone(), nil
}

func (r *fakeRepo) UpdateEvent(_ context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	i := r.find(id)
	if i < 0 {
		return nil, nil
	}
	patch.Each(func(k string, v any) { r.events[i].Set(k, v) })
	return r.events[i].Clone(), nil
}

func (r *fakeRepo) DeleteEvent(_ context.Context, id float64) (int, error) {
	i := r.find(id)
	if i < 0 {
		return 0, nil
	}
	r.events = append(r.events[:i], r.events[i+1:]...)
	_ = r.ReplaceGuests(context.Background(), id, nil)
	return 1, nil
}

func (r *fakeRepo) ReplaceGuests(_ context.Context, eventID any, rows []*omap.Map) error {
	keep := []*omap.Map{}
	for _, g := range r.guests {
		if jsval.Str(g.Val("su_kien_id")) != jsval.Str(eventID) {
			keep = append(keep, g)
		}
	}
	for _, g := range rows {
		r.nextG++
		keep = append(keep, g.Clone().Set("id", r.nextG))
	}
	r.guests = keep
	return nil
}

func (r *fakeRepo) SetResponse(_ context.Context, eventID float64, userID, resp string) (int, error) {
	n := 0
	for _, g := range r.guests {
		if g.Val("su_kien_id") == eventID && jsval.Str(g.Val("tai_khoan_id")) == userID {
			g.Set("tra_loi", resp)
			n++
		}
	}
	return n, nil
}

func (r *fakeRepo) ActiveUsers(_ context.Context, ids []string) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, u := range r.users {
		if ids == nil || strIn(u.Val("id"), ids) {
			out = append(out, u.Clone())
		}
	}
	return out, nil
}

const (
	uidAn   = "11111111-1111-1111-1111-111111111111"
	uidBinh = "22222222-2222-2222-2222-222222222222"
	uidCuc  = "33333333-3333-3333-3333-333333333333"
	uidLa   = "99999999-9999-9999-9999-999999999999" // tài khoản công ty khác
)

func newFake() *fakeRepo {
	return &fakeRepo{users: []*omap.Map{
		omap.Of("id", uidAn, "username", "an", "ho_ten", "Nguyễn An", "email", "an@x.vn"),
		omap.Of("id", uidBinh, "username", "binh", "ho_ten", "Trần Bình", "email", "binh@x.vn"),
		omap.Of("id", uidCuc, "username", "cuc", "ho_ten", "", "email", ""),
	}}
}

func who(uid, u string) (*actor.Actor, context.Context) {
	a := &actor.Actor{UID: uid, U: u, R: "staff", CT: "c1"}
	return a, tenant.With(context.Background(), tenant.Ctx{UID: uid, Role: "staff", CongTyID: "c1"})
}

func status(err error) int {
	if err == nil {
		return 0
	}
	st, _ := apperr.Status(err)
	return st
}
