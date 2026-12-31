package requests

import (
	"context"
	"strconv"
	"strings"
	"time"

	"qspro-backend/internal/config"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Deps: do internal/server/routes.go truyền vào. Repo chỉ dùng trong test.
type Deps struct {
	DB        *database.DB
	Cfg       *config.Config
	Access    contracts.AccessChecker
	Companies contracts.CompanyReader
	Auditor   contracts.Auditor
	Repo      Repository
	Now       func() time.Time
}

// Service: trung tâm yêu cầu request-only 8 loại.
type Service struct {
	repo         Repository
	access       contracts.AccessChecker
	companies    contracts.CompanyReader
	auditor      contracts.Auditor
	now          func() time.Time
	cursorSecret []byte
	disabled     bool
}

func New(d Deps) *Service {
	repo := d.Repo
	if repo == nil {
		repo = NewRepository(d.DB)
	}
	now := d.Now
	if now == nil {
		now = time.Now
	}
	secret := config.DefaultAuthSecret
	if d.Cfg != nil && d.Cfg.AuthSecret != "" {
		secret = d.Cfg.AuthSecret
	}
	s := &Service{
		repo: repo, access: d.Access, companies: d.Companies, auditor: d.Auditor, now: now,
		cursorSecret: requestCursorKey(secret),
	}
	if d.Cfg != nil {
		s.disabled = d.Cfg.WorkbenchDisabled
	}
	return s
}

type scope struct {
	company string
	user    string
}

// guard: phiên -> công ty hiệu lực -> N21 banlamviec/main/view (+ action) -> tài khoản active cùng công ty.
func (s *Service) guard(ctx context.Context, a *actor.Actor, action string) (scope, error) {
	if a == nil {
		return scope{}, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	uid := strings.TrimSpace(jsval.Str(a.UID))
	if uid == "" {
		return scope{}, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	if s.disabled {
		return scope{}, errWorkbenchDisabled()
	}
	ct := strings.TrimSpace(jsval.Str(tenant.TenantID(ctx)))
	if ct == "" {
		return scope{}, errTenantRequired()
	}
	if s.companies != nil {
		row, err := s.companies.GetCongTy(ctx, tenant.TenantID(ctx))
		if err != nil {
			if database.CodeOf(err) == "22P02" {
				return scope{}, errTenantRequired()
			}
			return scope{}, s.fail(err)
		}
		if row == nil {
			return scope{}, errTenantRequired()
		}
		if jsval.StrictEquals(row.Val("active"), false) || s.companies.HetHan(row) {
			return scope{}, errForbidden("Công ty hiện hành không còn hiệu lực")
		}
	}
	if s.access == nil {
		return scope{}, errForbidden("Tài khoản không có quyền sử dụng Bàn làm việc")
	}
	ok, err := s.access.Can(ctx, a, Module, Tab, "view")
	if err != nil {
		return scope{}, s.fail(err)
	}
	if !ok {
		return scope{}, errForbidden("Tài khoản không có quyền sử dụng Bàn làm việc")
	}
	if action != "" && action != "view" {
		ok, err = s.access.Can(ctx, a, Module, Tab, action)
		if err != nil {
			return scope{}, s.fail(err)
		}
		if !ok {
			return scope{}, errForbidden("Tài khoản không có quyền thực hiện thao tác này")
		}
	}
	if a.IsSuper() {
		// Super xem được công ty khác qua x-view-company, nhưng chính tài khoản super vẫn phải còn active.
		row, err := s.repo.UserByIDForActor(ctx, uid)
		if err != nil {
			return scope{}, s.fail(err)
		}
		if row == nil || !jsval.Truthy(row.Val("active")) {
			return scope{}, errForbidden("Tài khoản không còn hoạt động")
		}
	} else {
		row, err := s.repo.UserInTenant(ctx, uid)
		if err != nil {
			return scope{}, s.fail(err)
		}
		if row == nil {
			return scope{}, errForbidden("Tài khoản không còn hoạt động trong công ty hiện hành")
		}
	}
	return scope{company: ct, user: uid}, nil
}

// approverAllowed: chỉ tài khoản có quyền Duyệt của Bàn làm việc (banlamviec/main/approve) mới được xem trong danh bạ
// chọn người duyệt và nằm trong quy trình. Bộ cài đặt quyền Workbench ghi quyền này qua access_grants.
func (s *Service) approverAllowed(ctx context.Context, u *omap.Map) (bool, error) {
	if u == nil {
		return false, nil
	}
	checker, ok := s.access.(contracts.UserAccessChecker)
	if !ok {
		return false, nil
	}
	return checker.UserCan(ctx, u, Module, Tab, "approve")
}

func (s *Service) requireApproversAllowed(ctx context.Context, rows []*omap.Map) error {
	for _, u := range rows {
		ok, err := s.approverAllowed(ctx, u)
		if err != nil {
			return err
		}
		if !ok {
			return badInput("Người duyệt không hợp lệ, không hoạt động hoặc chưa được phép duyệt yêu cầu")
		}
	}
	return nil
}

func (s *Service) can(ctx context.Context, a *actor.Actor, action string) (bool, error) {
	if a == nil || s.access == nil {
		return false, nil
	}
	if a.IsSuper() {
		return true, nil
	}
	ok, err := s.access.Can(ctx, a, Module, Tab, action)
	if err != nil {
		return false, s.fail(err)
	}
	return ok, nil
}

func (s *Service) requireAdmin(a *actor.Actor) error {
	if !a.IsAdmin() {
		return errForbidden("Chỉ quản trị công ty được cấu hình quy trình duyệt")
	}
	return nil
}

func (s *Service) fail(err error) error {
	if err == nil {
		return nil
	}
	if st, _ := apperr.Status(err); st != 500 {
		return err
	}
	logger.Error("requests", "lỗi xử lý:", err.Error())
	return apperr.E(500, "Lỗi máy chủ", "INTERNAL_ERROR")
}

func (s *Service) nowTS() string { return s.now().UTC().Format(time.RFC3339Nano) }

func userDisplayName(row *omap.Map, fallback string) string {
	if row != nil {
		if n := strings.TrimSpace(jsval.Str(row.Val("ho_ten"))); n != "" {
			return trimRunes(n, 200)
		}
		if n := strings.TrimSpace(jsval.Str(row.Val("username"))); n != "" {
			return trimRunes(n, 200)
		}
	}
	fallback = strings.TrimSpace(fallback)
	if fallback == "" {
		return "Người dùng"
	}
	return trimRunes(fallback, 200)
}

func (s *Service) actorName(ctx context.Context, a *actor.Actor) (string, error) {
	uid := strings.TrimSpace(jsval.Str(a.UID))
	var row *omap.Map
	var err error
	if a.IsSuper() {
		row, err = s.repo.UserByIDForActor(ctx, uid)
	} else {
		row, err = s.repo.UserInTenant(ctx, uid)
	}
	if err != nil {
		return "", err
	}
	return userDisplayName(row, a.U), nil
}

type approverRef struct {
	ID         string
	Name       string
	Username   string
	Department string
}

type resolvedStep struct {
	Label     string
	Approvers []approverRef
}

type resolvedPolicy struct {
	Version int64
	Steps   []resolvedStep
}

// resolvePolicyForActor: policy phải bật, đủ bước; approver được lọc còn active cùng công ty,
// bỏ chính người gửi; mỗi bước còn ít nhất một người thì mới gửi được.
func (s *Service) resolvePolicyForActor(ctx context.Context, row *omap.Map, actorUID string) (*resolvedPolicy, error) {
	if row == nil || !jsval.Truthy(row.Val("bat")) {
		return nil, nil
	}
	steps, err := policyStepsFromRow(row)
	if err != nil {
		return nil, nil
	}
	if len(steps) == 0 {
		return nil, nil
	}
	seen := map[string]bool{}
	ids := []string{}
	for _, st := range steps {
		for _, id := range st.ApproverIDs {
			if id != actorUID && !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.repo.ActiveUsersByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]*omap.Map, len(rows))
	for _, u := range rows {
		byID[jsval.Str(u.Val("id"))] = u
	}
	allowedCache := map[string]bool{}
	allowed := func(u *omap.Map) (bool, error) {
		id := jsval.Str(u.Val("id"))
		if v, seen := allowedCache[id]; seen {
			return v, nil
		}
		v, err := s.approverAllowed(ctx, u)
		if err != nil {
			return false, err
		}
		allowedCache[id] = v
		return v, nil
	}
	out := &resolvedPolicy{Version: intVal(row.Val("phien_ban"))}
	for _, st := range steps {
		refs := make([]approverRef, 0, len(st.ApproverIDs))
		for _, id := range st.ApproverIDs {
			if id == actorUID {
				continue
			}
			u, ok := byID[id]
			if !ok {
				continue
			}
			okAllow, err := allowed(u)
			if err != nil {
				return nil, err
			}
			if !okAllow {
				continue
			}
			refs = append(refs, approverRef{
				ID: id, Name: userDisplayName(u, ""),
				Username:   strings.TrimSpace(jsval.Str(u.Val("username"))),
				Department: strings.TrimSpace(jsval.Str(u.Val("phong_ban"))),
			})
		}
		if len(refs) == 0 {
			return nil, nil
		}
		out.Steps = append(out.Steps, resolvedStep{Label: st.Label, Approvers: refs})
	}
	return out, nil
}

// resolveCustomSteps: xác thực người duyệt do client chọn (chỉ nhận UUID, tra tên từ users),
// từ chối tự chọn mình/khác công ty/inactive/trùng; giữ đúng thứ tự bước.
func (s *Service) resolveCustomSteps(ctx context.Context, steps []policyStep, requesterUID string) ([]resolvedStep, error) {
	ids := make([]string, 0)
	seen := map[string]bool{}
	for _, st := range steps {
		for _, id := range st.ApproverIDs {
			if id == requesterUID {
				return nil, badInput("Không thể chọn chính mình làm người duyệt")
			}
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	rows, err := s.repo.ActiveUsersByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	if len(rows) != len(ids) {
		return nil, badInput("Người duyệt không hợp lệ, không hoạt động hoặc khác công ty")
	}
	if err := s.requireApproversAllowed(ctx, rows); err != nil {
		return nil, err
	}
	byID := make(map[string]*omap.Map, len(rows))
	for _, u := range rows {
		byID[jsval.Str(u.Val("id"))] = u
	}
	out := make([]resolvedStep, 0, len(steps))
	for _, st := range steps {
		refs := make([]approverRef, 0, len(st.ApproverIDs))
		for _, id := range st.ApproverIDs {
			u := byID[id]
			refs = append(refs, approverRef{
				ID: id, Name: userDisplayName(u, ""),
				Username:   strings.TrimSpace(jsval.Str(u.Val("username"))),
				Department: strings.TrimSpace(jsval.Str(u.Val("phong_ban"))),
			})
		}
		out = append(out, resolvedStep{Label: st.Label, Approvers: refs})
	}
	return out, nil
}

func intVal(v any) int64 {
	switch x := v.(type) {
	case float64:
		if x == float64(int64(x)) {
			return int64(x)
		}
	case int64:
		return x
	case int:
		return int64(x)
	case string:
		// id/version dạng chuỗi khi TextCols
		n, err := parseInt64String(x)
		if err == nil {
			return n
		}
	}
	return 0
}

func parseInt64String(s string) (int64, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, badInput("số không hợp lệ")
	}
	return n, nil
}

func (s *Service) audit(ctx context.Context, a *actor.Actor, action, detail string) {
	if s.auditor != nil {
		s.auditor.Audit(ctx, a, action, detail, nil)
	}
}
