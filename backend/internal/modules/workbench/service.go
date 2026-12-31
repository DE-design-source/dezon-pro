package workbench

import (
	"context"
	"strings"
	"time"

	"qspro-backend/internal/config"
	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/platform/logger"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/tenant"
)

// Deps: do internal/server/routes.go truyền vào. Repo chỉ dùng trong test (bỏ trống = Postgres).
type Deps struct {
	DB               *database.DB
	Cfg              *config.Config
	Access           contracts.AccessChecker
	Companies        contracts.CompanyReader
	Repo             Repository
	Now              func() time.Time
	Providers        map[string]contracts.WorkbenchReadFunc
	HRRequestWriter  contracts.WorkbenchHRRequestWriter
	HRRequests       contracts.WorkbenchHRRequestReader
	Departments      contracts.WorkbenchDepartmentSource
	PreferencesReady bool
}

// Service: nghiệp vụ Bàn làm việc và các nguồn đọc đã nối.
type Service struct {
	repo         Repository
	access       contracts.AccessChecker
	companies    contracts.CompanyReader
	now          func() time.Time
	cursorSecret []byte
	providers    map[string]contracts.WorkbenchReadFunc
	hrWriter     contracts.WorkbenchHRRequestWriter
	hrRequests   contracts.WorkbenchHRRequestReader
	departments  contracts.WorkbenchDepartmentSource
	prefsReady   bool
	disabled     bool
	offSources   map[string]bool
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
	secret := config.DefaultAuthSecret
	if d.Cfg != nil && d.Cfg.AuthSecret != "" {
		secret = d.Cfg.AuthSecret
	}
	s := &Service{
		repo: repo, access: d.Access, companies: d.Companies, now: now,
		cursorSecret: cursorKey(secret), providers: d.Providers, hrWriter: d.HRRequestWriter, hrRequests: d.HRRequests, departments: d.Departments, prefsReady: d.PreferencesReady,
	}
	if d.Cfg != nil {
		s.disabled = d.Cfg.WorkbenchDisabled
		if len(d.Cfg.WorkbenchDisabledSources) > 0 {
			s.offSources = make(map[string]bool, len(d.Cfg.WorkbenchDisabledSources))
			for _, key := range d.Cfg.WorkbenchDisabledSources {
				if key != "todos" && overviewLimits[key] > 0 {
					s.offSources[key] = true
				}
			}
		}
	}
	return s
}

func (s *Service) sourceDisabled(key string) bool {
	return key != "todos" && s.offSources[key]
}

type scope struct {
	company string
	user    string
}

// guard: phiên -> công ty hiệu lực -> N21 banlamviec/main/view -> action (nếu có).
func (s *Service) guard(ctx context.Context, a *actor.Actor, action string) (scope, error) {
	if a == nil {
		return scope{}, errNoAuth()
	}
	uid := strings.TrimSpace(jsval.Str(a.UID))
	if uid == "" {
		return scope{}, errNoAuth()
	}
	if s.disabled {
		return scope{}, errWorkbenchDisabled()
	}
	tenantID := tenant.TenantID(ctx)
	ct := strings.TrimSpace(jsval.Str(tenantID))
	if ct == "" {
		return scope{}, errTenantRequired()
	}
	if s.companies != nil {
		row, err := s.companies.GetCongTy(ctx, tenantID)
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
			return scope{}, apperr.E(403, "Công ty hiện hành không còn hiệu lực", "FORBIDDEN")
		}
	}
	if s.access == nil {
		return scope{}, errForbidden()
	}
	ok, err := s.access.Can(ctx, a, Module, Tab, "view")
	if err != nil {
		return scope{}, s.fail(err)
	}
	if !ok {
		return scope{}, errForbidden()
	}
	if action != "" && action != "view" {
		ok, err = s.access.Can(ctx, a, Module, Tab, action)
		if err != nil {
			return scope{}, s.fail(err)
		}
		if !ok {
			return scope{}, errForbidden()
		}
	}
	return scope{company: ct, user: uid}, nil
}

func (s *Service) can(ctx context.Context, a *actor.Actor, action string) (bool, error) {
	if s.access == nil {
		return false, nil
	}
	ok, err := s.access.Can(ctx, a, Module, Tab, action)
	if err != nil {
		return false, s.fail(err)
	}
	return ok, nil
}

func (s *Service) fail(err error) error {
	if err == nil || isAppErr(err) {
		return err
	}
	logger.Error("workbench", "lỗi xử lý:", err.Error())
	return apperr.E(500, "Lỗi máy chủ", "INTERNAL_ERROR")
}
