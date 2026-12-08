// Package calendar: trang Lịch (/lich) - sự kiện của công ty + khách mời, kèm lịch hẹn Kinh doanh (đọc qua
// contracts.CalendarAppointmentSource). Chỉ bản Go: REST /api/v1/calendar/... Bảng lich_su_kien, lich_khach_moi (migration 0081).
// Quyền: module lich, tab main, thao tác view / create / edit / delete (contracts.AccessChecker). Chỉ người tạo sửa / xoá sự kiện.
package calendar

import (
	"context"
	"sort"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Deps: do internal/server/routes.go truyền vào.
type Deps struct {
	DB     *database.DB                        // chỉ cho NewRepository và transaction
	Repo   Repository                          // test truyền repo giả; nil -> NewRepository(DB)
	Access contracts.AccessChecker             // Can(ctx, a, "lich", "main", action); nil = chỉ super
	Sales  contracts.CalendarAppointmentSource // lịch hẹn Kinh doanh; nil = không hiện
	Tasks  []contracts.CalendarTaskSource      // việc ở tab Nhiệm vụ (sales, delivery); rỗng = không có việc
	Now    func() time.Time                    // nil -> time.Now
}

// Service: nghiệp vụ Lịch.
type Service struct {
	repo   Repository
	db     *database.DB
	access contracts.AccessChecker
	sales  contracts.CalendarAppointmentSource
	tasks  []contracts.CalendarTaskSource
	now    func() time.Time
}

// New tạo service.
func New(d Deps) *Service {
	repo := d.Repo
	if repo == nil {
		repo = NewRepository(d.DB)
	}
	now := d.Now
	if now == nil {
		now = time.Now
	}
	return &Service{repo: repo, db: d.DB, access: d.Access, sales: d.Sales, tasks: d.Tasks, now: now}
}

// tx: ghi sự kiện + khách trong 1 transaction. Repo giả trong test không có DB -> chạy thẳng.
func (s *Service) tx(ctx context.Context, fn func(ctx context.Context) error) error {
	if s.db == nil {
		return fn(ctx)
	}
	return s.db.Tx(ctx, fn)
}

var actionLabel = map[string]string{"view": "xem", "create": "tạo", "edit": "sửa", "delete": "xoá"}

func (s *Service) can(ctx context.Context, a *actor.Actor, action string) (bool, error) {
	if a.IsSuper() {
		return true, nil
	}
	if s.access == nil {
		return false, nil
	}
	return s.access.Can(ctx, a, Module, Tab, action)
}

// allow: kiểm quyền lich/main/<action> ở đầu mọi thao tác.
func (s *Service) allow(ctx context.Context, a *actor.Actor, action string) error {
	if a == nil {
		return apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	ok, err := s.can(ctx, a, action)
	if err != nil {
		return err
	}
	if !ok {
		return apperr.Forbidden("Tài khoản không có quyền " + actionLabel[action] + " sự kiện ở Lịch")
	}
	return nil
}

// scoped: đang làm việc trong 1 công ty (super chưa chọn "Xem như công ty" -> false).
func scoped(ctx context.Context) bool { return jsval.Truthy(tenant.TenantID(ctx)) }

func needCompany(ctx context.Context, a *actor.Actor) error {
	if scoped(ctx) {
		return nil
	}
	if a.IsSuper() {
		return apperr.BadRequest("Chọn công ty (Xem như công ty) để dùng Lịch")
	}
	return apperr.Forbidden("Tài khoản chưa gắn với công ty nào")
}

var errNotFound = apperr.NotFound("Không tìm thấy sự kiện")

func uidOf(a *actor.Actor) string { return jsval.Str(a.UID) }

func (s *Service) nowISO() string { return jsval.ToISOString(s.now()) }

/* ---------------- Đọc ---------------- */

// ListEvents: {events: [...]} trong [from, to]: sự kiện a tạo hoặc được mời (lặp lại trải ra từng lần) + lịch hẹn Kinh doanh.
func (s *Service) ListEvents(ctx context.Context, a *actor.Actor, from, to string) (*omap.Map, error) {
	if err := s.allow(ctx, a, "view"); err != nil {
		return nil, err
	}
	f, t, err := dayRange(from, to)
	if err != nil {
		return nil, err
	}
	if !scoped(ctx) {
		return omap.Of("events", []any{}), nil
	}
	uid := uidOf(a)
	grs, err := s.repo.GuestRowsOfUsers(ctx, []string{uid})
	if err != nil {
		return nil, err
	}
	ids := make([]any, 0, len(grs))
	for _, g := range grs {
		ids = append(ids, g.Val("su_kien_id"))
	}
	rows, err := s.repo.EventsInRange(ctx, from, to, []string{uid}, ids)
	if err != nil {
		return nil, err
	}
	guests, err := s.guestsByEvent(ctx, rows)
	if err != nil {
		return nil, err
	}
	canEdit, _ := s.can(ctx, a, "edit")
	list := []*omap.Map{}
	for _, r := range rows {
		d0, ok := parseDay(jsval.Str(r.Val("ngay")))
		if !ok {
			continue
		}
		for _, occ := range occurrences(d0, jsval.Str(r.Val("lap_lai")), f, t) {
			list = append(list, eventObj(a, r, guests[jsval.Str(r.Val("id"))], occ, canEdit))
		}
	}
	list = append(list, s.salesEvents(ctx, a, from, to)...)
	sortEvents(list)
	out := make([]any, len(list))
	for i, e := range list {
		out[i] = e
	}
	return omap.Of("events", out), nil
}

// salesEvents: lịch hẹn Kinh doanh của a; không có nguồn / lỗi -> bỏ qua (lỗi khác lỗi quyền ghi log).
func (s *Service) salesEvents(ctx context.Context, a *actor.Actor, from, to string) []*omap.Map {
	if s.sales == nil {
		return nil
	}
	appts, err := s.sales.MyAppointments(ctx, a, from, to)
	if err != nil {
		if st, _ := apperr.Status(err); st != 403 {
			logger.Error("calendar", "đọc lịch hẹn Kinh doanh:", err.Error())
		}
		return nil
	}
	out := make([]*omap.Map, 0, len(appts))
	for _, ap := range appts {
		if ap != nil {
			out = append(out, salesObj(ap))
		}
	}
	return out
}

func (s *Service) guestsByEvent(ctx context.Context, rows []*omap.Map) (map[string][]*omap.Map, error) {
	ids := make([]any, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.Val("id"))
	}
	gs, err := s.repo.GuestsOf(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := map[string][]*omap.Map{}
	for _, g := range gs {
		k := jsval.Str(g.Val("su_kien_id"))
		out[k] = append(out[k], g)
	}
	return out, nil
}

// one: object sự kiện id (đọc lại sau khi ghi), occurrence = ngày gốc.
func (s *Service) one(ctx context.Context, a *actor.Actor, id float64) (*omap.Map, error) {
	r, err := s.repo.GetEvent(ctx, id, false)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, errNotFound
	}
	guests, err := s.guestsByEvent(ctx, []*omap.Map{r})
	if err != nil {
		return nil, err
	}
	canEdit, _ := s.can(ctx, a, "edit")
	return eventObj(a, r, guests[jsval.Str(r.Val("id"))], jsval.Str(r.Val("ngay")), canEdit), nil
}

// Busy: {busy: [{userId, date, start, end, allDay}]} của tối đa 20 tài khoản cùng công ty (sự kiện họ tạo hoặc được mời,
// trừ lời mời đã từ chối), có trải lặp lại; không trả tiêu đề.
func (s *Service) Busy(ctx context.Context, a *actor.Actor, from, to string, userIDs []string) (*omap.Map, error) {
	if err := s.allow(ctx, a, "view"); err != nil {
		return nil, err
	}
	f, t, err := dayRange(from, to)
	if err != nil {
		return nil, err
	}
	// Giới hạn tính trên số người khác nhau (bỏ trùng trước), giao diện chia lô 20 người mỗi lần gọi.
	ids := []string{}
	seen := map[string]bool{}
	for _, u := range userIDs {
		u = jsval.Trim(u)
		if u == "" || seen[u] {
			continue
		}
		if !reUUID.MatchString(u) {
			return nil, apperr.BadRequest("Mã tài khoản không hợp lệ")
		}
		seen[u] = true
		ids = append(ids, u)
		if len(ids) > maxBusyUsers {
			return nil, apperr.BadRequest("Chỉ xem lịch bận của tối đa 20 người một lần")
		}
	}
	if !scoped(ctx) || len(ids) == 0 {
		return omap.Of("busy", []any{}), nil
	}
	users, err := s.repo.ActiveUsers(ctx, ids)
	if err != nil {
		return nil, err
	}
	valid := []string{}
	ok := map[string]bool{}
	for _, u := range users {
		id := jsval.Str(u.Val("id"))
		if !ok[id] {
			ok[id] = true
			valid = append(valid, id)
		}
	}
	if len(valid) == 0 {
		return omap.Of("busy", []any{}), nil
	}
	grs, err := s.repo.GuestRowsOfUsers(ctx, valid)
	if err != nil {
		return nil, err
	}
	invited := map[string][]string{}
	evIDs := []any{}
	for _, g := range grs {
		u := jsval.Str(g.Val("tai_khoan_id"))
		if !ok[u] || jsval.Str(g.Val("tra_loi")) == "no" {
			continue
		}
		k := jsval.Str(g.Val("su_kien_id"))
		if len(invited[k]) == 0 {
			evIDs = append(evIDs, g.Val("su_kien_id"))
		}
		invited[k] = append(invited[k], u)
	}
	rows, err := s.repo.EventsInRange(ctx, from, to, valid, evIDs)
	if err != nil {
		return nil, err
	}
	type item struct{ user, date, start string }
	list := []item{}
	objs := map[item]*omap.Map{}
	for _, r := range rows {
		d0, okd := parseDay(jsval.Str(r.Val("ngay")))
		if !okd {
			continue
		}
		who := []string{}
		mark := map[string]bool{}
		if c := jsval.Str(r.Val("nguoi_tao")); ok[c] {
			who, mark[c] = append(who, c), true
		}
		for _, u := range invited[jsval.Str(r.Val("id"))] {
			if !mark[u] {
				who, mark[u] = append(who, u), true
			}
		}
		allDay := r.Val("ca_ngay") == true
		start, end := jsval.Str(r.Val("gio_bat_dau")), jsval.Str(r.Val("gio_ket_thuc"))
		for _, occ := range occurrences(d0, jsval.Str(r.Val("lap_lai")), f, t) {
			for _, u := range who {
				it := item{u, occ, start + "|" + end + "|" + jsval.Str(r.Val("id"))}
				if objs[it] != nil {
					continue
				}
				objs[it] = omap.Of("userId", u, "date", occ, "start", start, "end", end, "allDay", allDay)
				list = append(list, it)
			}
		}
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].date != list[j].date {
			return list[i].date < list[j].date
		}
		if list[i].start != list[j].start {
			return list[i].start < list[j].start
		}
		return list[i].user < list[j].user
	})
	out := make([]any, len(list))
	for i, it := range list {
		out[i] = objs[it]
	}
	return omap.Of("busy", out), nil
}

// People: {people: [{id, name, email}]} tài khoản đang hoạt động của công ty đang làm việc, theo tên.
func (s *Service) People(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if err := s.allow(ctx, a, "view"); err != nil {
		return nil, err
	}
	if !scoped(ctx) {
		return omap.Of("people", []any{}), nil
	}
	users, err := s.repo.ActiveUsers(ctx, nil)
	if err != nil {
		return nil, err
	}
	out := make([]any, 0, len(users))
	for _, u := range users {
		out = append(out, omap.Of("id", jsval.Str(u.Val("id")), "name", displayName(u), "email", jsval.Str(u.Val("email"))))
	}
	return omap.Of("people", out), nil
}

func displayName(u *omap.Map) string {
	if n := jsval.Trim(jsval.Str(u.Val("ho_ten"))); n != "" {
		return n
	}
	return jsval.Str(u.Val("username"))
}
