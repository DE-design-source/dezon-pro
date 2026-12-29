// Package marketing: trang Marketing (/marketing), tab Nhiệm vụ - Head giao việc làm nội dung cho thành viên phòng Marketing.
// Chỉ bản Go: REST /api/v1/marketing/... Bảng mk_cong_viec, mk_cong_viec_nguoi (migration 0110), mk_phien_lam, mk_ban_nop (0111), cột
// duyệt / đăng bài (0112), mk_trao_doi (0113), mk_lich_su, mk_trang, mk_loai_viec và cột xoá (0114),
// mk_content_nhom (0118), mk_phat_sinh (0124).
// Quyền: module marketing, tab tasks (contracts.AccessChecker): "view" xem mọi việc của công ty, "create" = Head (giao việc, duyệt, trả lại).
// Bấm giờ, nộp duyệt: người của việc (người làm, người viết content) xem được tab. Đánh dấu Đã đăng: người của việc hoặc Head.
// Sửa, xoá việc, thêm page / loại việc: chỉ Head. Trao đổi: ai xem được tab. Chi phí phát sinh: service_cost.go. Thông báo chuông: service_notify.go; lịch sử: service_history.go.
package marketing

import (
	"context"
	"strings"
	"time"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Deps: do internal/server/routes.go truyền vào.
type Deps struct {
	DB       *database.DB            // chỉ cho NewRepository và transaction
	Repo     Repository              // test truyền repo giả; nil -> NewRepository(DB)
	Notifier contracts.Notifier      // báo người được giao, Head...; nil = không báo
	Access   contracts.AccessChecker // Can(ctx, a, "marketing", "tasks", action); nil = chỉ super
	Leads    contracts.LeadCounter   // lead theo nguồn của Kinh doanh; nil = tab Hiệu suất không có số lead
	Auditor  contracts.Auditor       // nhật ký chung khi đổi lương (không ghi số tiền); nil = không ghi
	Now      func() time.Time        // nil -> time.Now
}

// Service: nghiệp vụ giao việc Marketing.
type Service struct {
	repo     Repository
	db       *database.DB
	access   contracts.AccessChecker
	notifier contracts.Notifier
	leads    contracts.LeadCounter
	audit    contracts.Auditor
	now      func() time.Time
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
	return &Service{repo: repo, db: d.DB, access: d.Access, notifier: d.Notifier, leads: d.Leads, audit: d.Auditor, now: now}
}

// tx: ghi việc + người trong 1 transaction. Repo giả trong test không có DB -> chạy thẳng.
func (s *Service) tx(ctx context.Context, fn func(ctx context.Context) error) error {
	if s.db == nil {
		return fn(ctx)
	}
	return s.db.Tx(ctx, fn)
}

func (s *Service) can(ctx context.Context, a *actor.Actor, action string) (bool, error) {
	if a.IsSuper() {
		return true, nil
	}
	if s.access == nil {
		return false, nil
	}
	return s.access.Can(ctx, a, Module, Tab, action)
}

// canManage: xem được tab và có "create".
func (s *Service) canManage(ctx context.Context, a *actor.Actor) (bool, error) {
	if ok, err := s.can(ctx, a, "view"); err != nil || !ok {
		return false, err
	}
	return s.can(ctx, a, "create")
}

func (s *Service) allowView(ctx context.Context, a *actor.Actor) error {
	if a == nil {
		return apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	ok, err := s.can(ctx, a, "view")
	if err != nil {
		return err
	}
	if !ok {
		return apperr.Forbidden("Tài khoản không có quyền xem Nhiệm vụ ở Marketing")
	}
	return nil
}

func (s *Service) allowManage(ctx context.Context, a *actor.Actor, msg string) error {
	if a == nil {
		return apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	ok, err := s.canManage(ctx, a)
	if err != nil {
		return err
	}
	if !ok {
		return apperr.Forbidden(msg)
	}
	return nil
}

// allowApprove: chỉ Head (tài khoản quản trị trở lên, xem isHead) được duyệt, trả lại; nhân viên có ô Tạo vẫn giao việc được nhưng không duyệt.
func (s *Service) allowApprove(ctx context.Context, a *actor.Actor, msg string) error {
	if a == nil {
		return apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	ok, err := s.isHead(ctx, a)
	if err != nil {
		return err
	}
	if !ok {
		return apperr.Forbidden(msg)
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
		return apperr.BadRequest("Chọn công ty (Xem như công ty) để giao việc Marketing")
	}
	return apperr.Forbidden("Tài khoản chưa gắn với công ty nào")
}

// ListTasks: {tasks, pages, types, canCreate, running, canApprove} - mọi việc của công ty đang làm việc, deadline mới trước;
// running = {taskId, startedAt} việc a đang bấm giờ, không có thì null. Mỗi việc kèm work (giờ làm, xem addWork).
func (s *Service) ListTasks(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if err := s.allowView(ctx, a); err != nil {
		return nil, err
	}
	tasks, canCreate, canApprove := []any{}, false, false
	var running any
	if scoped(ctx) {
		var err error
		if canCreate, err = s.canManage(ctx, a); err != nil {
			return nil, err
		}
		if canApprove, err = s.isHead(ctx, a); err != nil {
			return nil, err
		}
		rows, err := s.repo.Tasks(ctx, maxTasks)
		if err != nil {
			return nil, err
		}
		if tasks, err = s.tasksOut(ctx, rows); err != nil {
			return nil, err
		}
		if err = s.addWork(ctx, a, rows, tasks); err != nil {
			return nil, err
		}
		if uid := jsval.Str(a.UID); uid != "" {
			run, err := s.repo.MyRunning(ctx, uid)
			if err != nil {
				return nil, err
			}
			if run != nil {
				running = omap.Of("taskId", run.Val("cong_viec_id"), "startedAt", jsval.Str(run.Val("bat_dau")))
			}
		}
	}
	l, err := s.lists(ctx)
	if err != nil {
		return nil, err
	}
	t, err := s.targets(ctx)
	if err != nil {
		return nil, err
	}
	for _, k := range pointTypes {
		find(l.types, k).Set("diem", t.at(cell{kindPoints, "", k}, monthOf(s.now())))
	}
	return omap.Of("tasks", tasks, "pages", l.pagesOut(), "types", l.typesOut(), "canCreate", canCreate, "running", running, "canApprove", canApprove), nil
}

func (s *Service) tasksOut(ctx context.Context, rows []*omap.Map) ([]any, error) {
	out := make([]any, 0, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	ids := make([]any, len(rows))
	for i, r := range rows {
		ids[i] = r.Val("id")
	}
	ps, err := s.repo.People(ctx, ids)
	if err != nil {
		return nil, err
	}
	people := map[string][]*omap.Map{}
	for _, p := range ps {
		k := jsval.Str(p.Val("cong_viec_id"))
		people[k] = append(people[k], p)
	}
	// cả tài khoản đã khoá: việc cũ vẫn hiện đúng tên người làm
	us, err := s.repo.Users(ctx, false)
	if err != nil {
		return nil, err
	}
	users := byID(us)
	for _, r := range rows {
		out = append(out, taskOut(r, people[jsval.Str(r.Val("id"))], users))
	}
	return out, nil
}

func byID(us []*omap.Map) map[string]*omap.Map {
	out := make(map[string]*omap.Map, len(us))
	for _, u := range us {
		out[jsval.Str(u.Val("id"))] = u
	}
	return out
}

// Members: {members: [{id, username, name}], ctvs: [{id: "s:<mã nhân sự>", name}]} - người giao việc được, ai xem được tab: tài khoản đang
// hoạt động, cùng công ty, phòng Marketing; cộng tác viên không có tài khoản. Cộng tác viên đã nghỉ thì không có.
func (s *Service) Members(ctx context.Context, a *actor.Actor) (*omap.Map, error) {
	if err := s.allowView(ctx, a); err != nil {
		return nil, err
	}
	out, ctvs := []any{}, []any{}
	if scoped(ctx) {
		us, err := s.repo.Users(ctx, true)
		if err != nil {
			return nil, err
		}
		staff, err := s.repo.Staff(ctx)
		if err != nil {
			return nil, err
		}
		teams := map[string]string{} // tài khoản -> team ở Nhân sự (BRANDS / THAU / ALL / ADS), chưa có dòng nhân sự thì rỗng
		for _, r := range staff {
			if uid := strings.ToLower(jsval.Str(r.Val("tai_khoan_id"))); uid != "" {
				teams[uid] = jsval.Str(r.Val("nhom"))
			}
		}
		for _, u := range us {
			if uid := jsval.Str(u.Val("id")); assignable(u) && !s.goneCtv(staff, uid) {
				out = append(out, memberOut(u).Set("team", teams[strings.ToLower(uid)]))
			}
		}
		for _, r := range staff {
			if s.freeCtv(r) {
				ctvs = append(ctvs, omap.Of("id", guestID(r.Val("id")), "name", jsval.Str(r.Val("ten")), "team", jsval.Str(r.Val("nhom"))))
			}
		}
	}
	return omap.Of("members", out, "ctvs", ctvs), nil
}
