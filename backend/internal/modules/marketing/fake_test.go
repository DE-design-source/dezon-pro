package marketing

import (
	"context"
	"slices"
	"strings"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// fakeAccess: quyền theo tài khoản (uid -> các thao tác được phép); "view" = tab tasks, "staff:view" = tab staff.
type fakeAccess map[string][]string

func (f fakeAccess) Can(_ context.Context, a *actor.Actor, module, tab, action string) (bool, error) {
	if a == nil || module != "marketing" {
		return false, nil
	}
	if tab != "tasks" {
		action = tab + ":" + action
	}
	for _, x := range f[jsval.Str(a.UID)] {
		if x == action {
			return true, nil
		}
	}
	return false, nil
}
func (f fakeAccess) LegacyAny(context.Context, *actor.Actor, string) (bool, error) { return false, nil }

// fakeRepo: kho trong bộ nhớ, users đã là tài khoản của công ty đang làm việc.
type fakeRepo struct {
	tasks, people, users, sessions, submissions, comments []*omap.Map
	events, pages, types, staff, targets, writers         []*omap.Map
	salaries, items, itemVers, hours, adsKPIs, costs      []*omap.Map
	lastPerson, lastCost                                  float64
}

func live(x *omap.Map) bool { return jsval.IsNullish(x.Val("xoa_luc")) }

// perfLive: như pgRepo.postLive, bỏ buổi quay khỏi số bài đăng.
func perfLive(x *omap.Map) bool { return live(x) && x.Val("loai") != typeShoot }

func (r *fakeRepo) Tasks(_ context.Context, limit int) ([]*omap.Map, error) {
	out := pick(r.tasks, live)
	return out[:min(limit, len(out))], nil
}

func (r *fakeRepo) People(_ context.Context, ids []any) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, p := range r.people {
		for _, id := range ids {
			if p.Val("cong_viec_id") == id {
				out = append(out, p)
			}
		}
	}
	return out, nil
}

func (r *fakeRepo) InsertTask(_ context.Context, row *omap.Map) (*omap.Map, error) {
	x := row.Clone().Set("id", float64(len(r.tasks)+1))
	r.tasks = append(r.tasks, x)
	return x, nil
}

func (r *fakeRepo) SourceRefs(context.Context) ([]*omap.Map, error) {
	return pick(r.tasks, func(x *omap.Map) bool { return jsval.Str(x.Val("ma_nguon")) != "" }), nil
}

func (r *fakeRepo) InsertPeople(_ context.Context, rows []*omap.Map) error {
	for _, x := range rows {
		r.lastPerson++
		r.people = append(r.people, x.Clone().Set("id", r.lastPerson))
	}
	return nil
}

func (r *fakeRepo) RemovePeople(_ context.Context, ids []any) error {
	r.people = pick(r.people, func(x *omap.Map) bool { return !slices.Contains(ids, x.Val("id")) })
	return nil
}

func pick(rows []*omap.Map, ok func(*omap.Map) bool) []*omap.Map {
	out := []*omap.Map{}
	for _, x := range rows {
		if ok(x) {
			out = append(out, x)
		}
	}
	return out
}

func (r *fakeRepo) GetTask(_ context.Context, id float64, _ bool) (*omap.Map, error) {
	return first(pick(r.tasks, func(x *omap.Map) bool { return x.Val("id") == id && live(x) }), nil)
}

func (r *fakeRepo) DeletedTask(_ context.Context, id float64) (*omap.Map, error) {
	return first(pick(r.tasks, func(x *omap.Map) bool { return x.Val("id") == id && !live(x) }), nil)
}

func (r *fakeRepo) UpdateTask(_ context.Context, id float64, patch *omap.Map) error {
	for _, x := range pick(r.tasks, func(x *omap.Map) bool { return x.Val("id") == id }) {
		for _, k := range patch.Keys() {
			x.Set(k, patch.Val(k))
		}
	}
	return nil
}

func (r *fakeRepo) Sessions(_ context.Context, taskID float64) ([]*omap.Map, error) {
	return pick(r.sessions, func(x *omap.Map) bool { return x.Val("cong_viec_id") == taskID }), nil
}

func (r *fakeRepo) SessionsOf(_ context.Context, ids []any) ([]*omap.Map, error) {
	return pick(r.sessions, func(x *omap.Map) bool { return slices.Contains(ids, x.Val("cong_viec_id")) }), nil
}

func (r *fakeRepo) InsertSession(_ context.Context, row *omap.Map) error {
	r.sessions = append(r.sessions, row.Clone().Set("ket_thuc", nil))
	return nil
}

// open: lượt đang chạy theo việc (0 = mọi việc) và tài khoản ("" = mọi người).
func (r *fakeRepo) open(taskID float64, uid string) []*omap.Map {
	return pick(r.sessions, func(x *omap.Map) bool {
		return x.Val("ket_thuc") == nil && (taskID == 0 || x.Val("cong_viec_id") == taskID) && (uid == "" || x.Val("tai_khoan_id") == uid)
	})
}

func (r *fakeRepo) MyRunning(_ context.Context, uid string) (*omap.Map, error) {
	return first(r.open(0, uid), nil)
}
func (r *fakeRepo) RunningOf(_ context.Context, uid string) (*omap.Map, error) {
	return first(r.open(0, uid), nil)
}
func (r *fakeRepo) EndRunningOf(_ context.Context, uid, at string) error {
	for _, x := range r.open(0, uid) {
		x.Set("ket_thuc", at)
	}
	return nil
}
func (r *fakeRepo) LockRunningIn(context.Context, float64) error { return nil }
func (r *fakeRepo) EndRunningIn(_ context.Context, taskID float64, uid, at string) error {
	for _, x := range r.open(taskID, uid) {
		x.Set("ket_thuc", at)
	}
	return nil
}

func (r *fakeRepo) Submissions(_ context.Context, taskID float64) ([]*omap.Map, error) {
	return pick(r.submissions, func(x *omap.Map) bool { return x.Val("cong_viec_id") == taskID }), nil
}

func (r *fakeRepo) InsertSubmission(_ context.Context, row *omap.Map) error {
	r.submissions = append(r.submissions, row.Clone().Set("id", float64(len(r.submissions)+1)))
	return nil
}

func (r *fakeRepo) ReviewSubmission(_ context.Context, id any, patch *omap.Map) error {
	for _, x := range pick(r.submissions, func(x *omap.Map) bool { return x.Val("id") == id }) {
		for _, k := range patch.Keys() {
			x.Set(k, patch.Val(k))
		}
	}
	return nil
}

func (r *fakeRepo) Users(_ context.Context, activeOnly bool) ([]*omap.Map, error) {
	out := []*omap.Map{}
	for _, u := range r.users {
		if !activeOnly || u.Val("active") == true {
			out = append(out, u)
		}
	}
	return out, nil
}

const (
	uidHead = "11111111-1111-1111-1111-111111111111"
	uidMy   = "22222222-2222-2222-2222-222222222222"
	uidVu   = "33333333-3333-3333-3333-333333333333"
	uidKhoa = "44444444-4444-4444-4444-444444444444" // đã khoá
	uidQS   = "55555555-5555-5555-5555-555555555555" // phòng khác
	uidSup  = "66666666-6666-6666-6666-666666666666" // super, phòng Marketing
	uidLa   = "99999999-9999-9999-9999-999999999999" // công ty khác
)

func user(id, u, name, dept, role string, active bool) *omap.Map {
	return omap.Of("id", id, "username", u, "ho_ten", name, "phong_ban", dept, "role", role, "active", active)
}

func newSvc() (*Service, *fakeRepo) {
	r := &fakeRepo{pages: []*omap.Map{omap.Of("khoa", "decox", "ten", "Decox", "nhom", "BRANDS", "ma", "D.F"),
		omap.Of("khoa", "vt", "ten", "Vua Thầu", "nhom", "THAU", "ma", "VT")}, users: []*omap.Map{
		user(uidHead, "head", "Lê Head", "Marketing", "admin", true),
		user(uidMy, "my", "Trần My", "Phòng Marketing", "staff", true),
		user(uidVu, "vu", "", "MKT", "subadmin", true),
		user(uidKhoa, "khoa", "Đã Khoá", "Marketing", "staff", false),
		user(uidQS, "qs", "Người QS", "QS", "staff", true),
		user(uidSup, "sup", "Super", "Marketing", "super", true),
	}}
	acc := fakeAccess{uidHead: {"view", "create"}, uidMy: {"view"}, uidVu: {"view", "edit", "delete"}, uidKhoa: {"create"}}
	return New(Deps{Repo: r, Access: acc}), r
}

func as(uid, u, role, ct string) (*actor.Actor, context.Context) {
	return &actor.Actor{UID: uid, U: u, R: role, CT: ct},
		tenant.With(context.Background(), tenant.Ctx{UID: uid, Role: role, CongTyID: ct})
}

func status(err error) int {
	if err == nil {
		return 0
	}
	st, _ := apperr.Status(err)
	return st
}

// body: việc hợp lệ, ghi đè bằng kv.
func body(kv ...any) *omap.Map {
	b := omap.Of("title", "Bài Tết", "page", "decox", "type", "post", "assignees", []any{uidMy}, "deadline", "2026-12-30")
	for i := 0; i+1 < len(kv); i += 2 {
		b.Set(kv[i].(string), kv[i+1])
	}
	return b
}

// fakeNotifier: ghi lại "người nhận|loại|nội dung|mã việc".
type fakeNotifier struct{ sent []string }

func (f *fakeNotifier) Notify(_ context.Context, userID any, kind, _, body string, refID any) {
	f.sent = append(f.sent, jsval.Str(userID)+"|"+kind+"|"+body+"|"+jsval.Str(refID))
}

func (r *fakeRepo) Comments(_ context.Context, taskID float64, limit int) ([]*omap.Map, error) {
	out := pick(r.comments, func(x *omap.Map) bool { return x.Val("cong_viec_id") == taskID })
	return out[max(0, len(out)-limit):], nil
}

func (r *fakeRepo) InsertComment(_ context.Context, row *omap.Map) error {
	r.comments = append(r.comments, row.Clone().Set("id", float64(len(r.comments)+1)))
	return nil
}

func (r *fakeRepo) Costs(_ context.Context, taskID float64) ([]*omap.Map, error) {
	return pick(r.costs, func(x *omap.Map) bool { return x.Val("cong_viec_id") == taskID }), nil
}

func (r *fakeRepo) AllCosts(context.Context) ([]*omap.Map, error) { return r.costs, nil }

func (r *fakeRepo) TasksByID(_ context.Context, ids []any) ([]*omap.Map, error) {
	return pick(r.tasks, func(x *omap.Map) bool { return live(x) && slices.Contains(ids, x.Val("id")) }), nil
}

func (r *fakeRepo) InsertCost(_ context.Context, row *omap.Map) error {
	r.lastCost++
	r.costs = append(r.costs, row.Clone().Set("id", r.lastCost))
	return nil
}

func (r *fakeRepo) RemoveCost(_ context.Context, id any) error {
	r.costs = pick(r.costs, func(x *omap.Map) bool { return x.Val("id") != id })
	return nil
}

func (r *fakeRepo) Events(_ context.Context, taskID float64, limit int) ([]*omap.Map, error) {
	out := pick(r.events, func(x *omap.Map) bool { return x.Val("cong_viec_id") == taskID })
	slices.Reverse(out)
	return out[:min(limit, len(out))], nil
}

func (r *fakeRepo) InsertEvents(_ context.Context, rows []*omap.Map) error {
	r.events = append(r.events, rows...)
	return nil
}

func (r *fakeRepo) Pages(context.Context) ([]*omap.Map, error) { return r.pages, nil }
func (r *fakeRepo) Types(context.Context) ([]*omap.Map, error) { return r.types, nil }
func (r *fakeRepo) InsertPage(_ context.Context, row *omap.Map) error {
	r.pages = append(r.pages, row)
	return nil
}
func (r *fakeRepo) InsertType(_ context.Context, row *omap.Map) error {
	r.types = append(r.types, row)
	return nil
}

func (r *fakeRepo) Staff(context.Context) ([]*omap.Map, error) { return r.staff, nil }

func (r *fakeRepo) LockStaff(_ context.Context, id float64) (*omap.Map, error) {
	return first(pick(r.staff, func(x *omap.Map) bool { return x.Val("id") == id }), nil)
}

func unlinked(x *omap.Map) bool { return jsval.Str(x.Val("tai_khoan_id")) == "" }

func (r *fakeRepo) UnlinkedPeople(context.Context) ([]*omap.Map, error) {
	return pick(r.people, unlinked), nil
}

func (r *fakeRepo) UnlinkedSessions(context.Context) ([]*omap.Map, error) {
	return pick(r.sessions, unlinked), nil
}

func setByID(rows []*omap.Map, id any, patch *omap.Map) {
	for _, x := range pick(rows, func(x *omap.Map) bool { return x.Val("id") == id }) {
		patch.Each(func(k string, v any) { x.Set(k, v) })
	}
}

func (r *fakeRepo) UpdatePerson(_ context.Context, id any, patch *omap.Map) error {
	setByID(r.people, id, patch)
	return nil
}

func (r *fakeRepo) UpdateSession(_ context.Context, id any, patch *omap.Map) error {
	setByID(r.sessions, id, patch)
	return nil
}

func (r *fakeRepo) Salaries(context.Context) ([]*omap.Map, error) { return r.salaries, nil }

func (r *fakeRepo) SalariesOf(_ context.Context, id float64) ([]*omap.Map, error) {
	return pick(r.salaries, func(x *omap.Map) bool { return x.Val("nhan_su_id") == id }), nil
}

func (r *fakeRepo) InsertSalary(_ context.Context, row *omap.Map) error {
	r.salaries = append(r.salaries, row.Clone().Set("id", float64(len(r.salaries)+1)))
	return nil
}

func (r *fakeRepo) UpdateSalary(_ context.Context, id any, patch *omap.Map) error {
	setByID(r.salaries, id, patch)
	return nil
}

func (r *fakeRepo) RemoveStaff(_ context.Context, id float64) error {
	r.salaries = pick(r.salaries, func(x *omap.Map) bool { return x.Val("nhan_su_id") != id })
	r.adsKPIs = pick(r.adsKPIs, func(x *omap.Map) bool { return x.Val("nhan_su_id") != id })
	r.staff = pick(r.staff, func(x *omap.Map) bool { return x.Val("id") != id })
	return nil
}

func (r *fakeRepo) InsertStaff(_ context.Context, row *omap.Map) (*omap.Map, error) {
	if uid := row.Val("tai_khoan_id"); uid != nil && len(pick(r.staff, func(x *omap.Map) bool { return x.Val("tai_khoan_id") == uid })) > 0 {
		return nil, errTaken
	}
	x := row.Clone().Set("id", float64(len(r.staff)+1))
	r.staff = append(r.staff, x)
	return x, nil
}

func (r *fakeRepo) UpdateStaff(ctx context.Context, id float64, patch *omap.Map) (*omap.Map, error) {
	x, err := r.LockStaff(ctx, id)
	for _, k := range patch.Keys() {
		x.Set(k, patch.Val(k))
	}
	return x, err
}

func (r *fakeRepo) Targets(context.Context) ([]*omap.Map, error) {
	out := slices.Clone(r.targets)
	slices.SortStableFunc(out, func(a, b *omap.Map) int { return strings.Compare(jsval.Str(a.Val("thang")), jsval.Str(b.Val("thang"))) })
	return out, nil
}

func (r *fakeRepo) LockTargets(ctx context.Context, kind, subject, typ string) ([]*omap.Map, error) {
	all, err := r.Targets(ctx)
	return pick(all, func(x *omap.Map) bool {
		return x.Val("loai") == kind && x.Val("doi_tuong") == subject && x.Val("loai_viec") == typ
	}), err
}

func (r *fakeRepo) Writers(context.Context) ([]*omap.Map, error) { return slices.Clone(r.writers), nil }

func (r *fakeRepo) LockWriter(_ context.Context, team string) (*omap.Map, error) {
	for _, x := range r.writers {
		if x.Val("nhom") == team {
			return x, nil
		}
	}
	return nil, nil
}

func (r *fakeRepo) InsertWriter(_ context.Context, row *omap.Map) error {
	r.writers = append(r.writers, row.Clone().Set("id", float64(len(r.writers)+1)))
	return nil
}

func (r *fakeRepo) UpdateWriter(_ context.Context, id any, patch *omap.Map) error {
	for _, x := range r.writers {
		if x.Val("id") == id {
			patch.Each(func(k string, v any) { x.Set(k, v) })
		}
	}
	return nil
}

func (r *fakeRepo) RemoveWriter(_ context.Context, id any) error {
	r.writers = slices.DeleteFunc(r.writers, func(x *omap.Map) bool { return x.Val("id") == id })
	return nil
}

func (r *fakeRepo) InsertTarget(_ context.Context, row *omap.Map) error {
	r.targets = append(r.targets, row.Clone().Set("id", float64(len(r.targets)+1)))
	return nil
}

func (r *fakeRepo) UpdateTarget(_ context.Context, id any, patch *omap.Map) error {
	for _, x := range pick(r.targets, func(x *omap.Map) bool { return x.Val("id") == id }) {
		for _, k := range patch.Keys() {
			x.Set(k, patch.Val(k))
		}
	}
	return nil
}

// inSpan: thời điểm v trong [from, to).
func inSpan(v any, from, to string) bool {
	s := jsval.Str(v)
	return s != "" && s >= from && s < to
}

func (r *fakeRepo) CompletedTasks(_ context.Context, from, to string) ([]*omap.Map, error) {
	return pick(r.tasks, func(x *omap.Map) bool { return live(x) && inSpan(x.Val("hoan_thanh_luc"), from, to) }), nil
}
func (r *fakeRepo) PostedTasks(_ context.Context, from, to string) ([]*omap.Map, error) {
	return pick(r.tasks, func(x *omap.Map) bool { return perfLive(x) && inSpan(x.Val("dang_luc"), from, to) }), nil
}
func (r *fakeRepo) OverdueTasks(_ context.Context, from, to string) ([]*omap.Map, error) {
	return pick(r.tasks, func(x *omap.Map) bool {
		d := jsval.Str(x.Val("ngay_dang"))
		return perfLive(x) && d != "" && d >= from && d <= to && x.Val("trang_thai") != "posted"
	}), nil
}
func (r *fakeRepo) WaitingTasks(context.Context) ([]*omap.Map, error) {
	return pick(r.tasks, func(x *omap.Map) bool { return perfLive(x) && x.Val("trang_thai") == "approved" }), nil
}
func (r *fakeRepo) ClosedSessions(_ context.Context, from, to string) ([]*omap.Map, error) {
	return pick(r.sessions, func(x *omap.Map) bool {
		t := pick(r.tasks, func(t *omap.Map) bool { return t.Val("id") == x.Val("cong_viec_id") && live(t) })
		return len(t) > 0 && x.Val("ket_thuc") != nil && inSpan(x.Val("bat_dau"), from, to)
	}), nil
}
func (r *fakeRepo) ShootsDue(_ context.Context, from, to string) ([]*omap.Map, error) {
	return pick(r.tasks, func(x *omap.Map) bool {
		d := jsval.Str(x.Val("han"))
		return live(x) && x.Val("loai") == typeShoot && d >= from && d <= to
	}), nil
}
func (r *fakeRepo) SubmissionsOf(_ context.Context, ids []any) ([]*omap.Map, error) {
	return pick(r.submissions, func(x *omap.Map) bool { return slices.Contains(ids, x.Val("cong_viec_id")) }), nil
}

func (r *fakeRepo) Items(context.Context) ([]*omap.Map, error) { return r.items, nil }
func (r *fakeRepo) LockItem(_ context.Context, id float64) (*omap.Map, error) {
	return first(pick(r.items, func(x *omap.Map) bool { return x.Val("id") == id }), nil)
}
func (r *fakeRepo) InsertItem(_ context.Context, row *omap.Map) (*omap.Map, error) {
	x := row.Clone().Set("id", float64(len(r.items)+1))
	r.items = append(r.items, x)
	return x, nil
}
func (r *fakeRepo) UpdateItem(_ context.Context, id float64, patch *omap.Map) error {
	setByID(r.items, id, patch)
	return nil
}
func (r *fakeRepo) ItemVersions(context.Context) ([]*omap.Map, error) { return r.itemVers, nil }
func (r *fakeRepo) ItemVersionsOf(_ context.Context, id float64) ([]*omap.Map, error) {
	return pick(r.itemVers, func(x *omap.Map) bool { return x.Val("vat_dung_id") == id }), nil
}
func (r *fakeRepo) InsertItemVersion(_ context.Context, row *omap.Map) error {
	r.itemVers = append(r.itemVers, row.Clone().Set("id", float64(len(r.itemVers)+1)))
	return nil
}
func (r *fakeRepo) UpdateItemVersion(_ context.Context, id any, patch *omap.Map) error {
	setByID(r.itemVers, id, patch)
	return nil
}
func (r *fakeRepo) Hours(context.Context) ([]*omap.Map, error) { return r.hours, nil }
func (r *fakeRepo) LockHour(_ context.Context, typ string) (*omap.Map, error) {
	return first(pick(r.hours, func(x *omap.Map) bool { return x.Val("loai_viec") == typ }), nil)
}
func (r *fakeRepo) InsertHour(_ context.Context, row *omap.Map) error {
	r.hours = append(r.hours, row.Clone().Set("id", float64(len(r.hours)+1)))
	return nil
}
func (r *fakeRepo) UpdateHour(_ context.Context, id any, patch *omap.Map) error {
	setByID(r.hours, id, patch)
	return nil
}

func (r *fakeRepo) AdsKPIs(context.Context) ([]*omap.Map, error) { return r.adsKPIs, nil }
func (r *fakeRepo) AdsKPIsOf(_ context.Context, id float64) ([]*omap.Map, error) {
	return pick(r.adsKPIs, func(x *omap.Map) bool { return x.Val("nhan_su_id") == id }), nil
}
func (r *fakeRepo) InsertAdsKPI(_ context.Context, row *omap.Map) error {
	r.adsKPIs = append(r.adsKPIs, row.Clone().Set("id", float64(len(r.adsKPIs)+1)))
	return nil
}
func (r *fakeRepo) UpdateAdsKPI(_ context.Context, id any, patch *omap.Map) error {
	setByID(r.adsKPIs, id, patch)
	return nil
}
