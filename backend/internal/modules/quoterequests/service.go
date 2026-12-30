// Package quoterequests: gửi yêu cầu báo giá cho nhà cung cấp (N73, chỉ bản Go, migration 0125).
// Bên gửi (tab guibaogia của QS, /api/v1/quote-requests): chọn dòng bóc tách của một dự án của công ty mình, gửi cho từng nhà cung cấp, theo dõi
// theo trạng thái. Bên nhận (/api/v1/supplier-quotes): tài khoản của công ty loại nhà cung cấp xem yêu cầu gửi cho mình và điền đơn giá.
// Bảng yeu_cau_bao_gia (1 dòng = 1 yêu cầu gửi 1 nhà cung cấp, thuộc công ty GỬI) và yeu_cau_bao_gia_dong (bản chụp dòng hàng + giá báo).
// Nhà cung cấp còn thêm dòng, đổi số lượng, bỏ dòng không báo giá (supplier_lines.go, migration 0128): chỉ trong báo giá, dòng bóc tách của bên gửi không đổi.
// Quyền cả hai bên: module qs, tab guibaogia. Giá và mọi thay đổi dòng nhà cung cấp đang nhập nháp (chưa gửi lần nào) không trả cho bên gửi.
package quoterequests

import (
	"context"
	"regexp"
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
	DB           *database.DB                  // chỉ cho NewRepository và transaction
	Repo         Repository                    // test truyền repo giả; nil -> NewRepository(DB)
	Access       contracts.AccessChecker       // Can(ctx, a, "qs", "guibaogia", action); nil = chỉ super
	Own          contracts.ProjectReader       // dự án của CHÍNH công ty phiên (không gồm dự án được chia sẻ)
	CompanyTypes contracts.CompanyTyper        // loại công ty của phiên; nil = không ai dùng được
	Lines        contracts.LineViewer          // dòng bóc tách đã cắt theo quyền người gửi
	Projects     contracts.ProjectViewer       // dự án người gửi được thấy
	Products     contracts.ProductViewer       // danh mục người gửi được xem, nguồn cột thông số; nil = không gửi được cột thông số
	Scope        contracts.SnapshotViewer      // luật hạng mục, thương hiệu, người tạo của Bóc tách trên bản chụp dòng; nil = không cắt
	Visible      contracts.ProjectVisibility   // tài khoản chỉ thấy một số dự án: cắt yêu cầu của dự án khác; nil = không cắt
	Shared       contracts.SharedProjectOpener // dự án được chia sẻ (chỉ xem) -> 403; nil = không kiểm
	Notifier     contracts.Notifier            // chuông; nil = không báo
	Notices      contracts.UnreadNotices       // thông báo chưa đọc, nguồn số đếm trên tab; nil = không đếm
	Auditor      contracts.Auditor             // nhật ký; nil = không ghi
	Now          func() time.Time              // nil -> time.Now
}

// Service: nghiệp vụ gửi và trả lời yêu cầu báo giá.
type Service struct {
	repo     Repository
	db       *database.DB
	access   contracts.AccessChecker
	ctypes   contracts.CompanyTyper
	lines    contracts.LineViewer
	own      contracts.ProjectReader
	projects contracts.ProjectViewer
	products contracts.ProductViewer
	scope    contracts.SnapshotViewer
	visible  contracts.ProjectVisibility
	shared   contracts.SharedProjectOpener
	notifier contracts.Notifier
	notices  contracts.UnreadNotices
	auditor  contracts.Auditor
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
	return &Service{repo: repo, db: d.DB, access: d.Access, ctypes: d.CompanyTypes, lines: d.Lines, own: d.Own, projects: d.Projects, products: d.Products,
		scope: d.Scope, visible: d.Visible, shared: d.Shared, notifier: d.Notifier, notices: d.Notices, auditor: d.Auditor, now: now}
}

// tx: ghi trong 1 transaction. Repo giả trong test không có DB -> chạy thẳng.
func (s *Service) tx(ctx context.Context, fn func(ctx context.Context) error) error {
	if s.db == nil {
		return fn(ctx)
	}
	return s.db.Tx(ctx, fn)
}

func (s *Service) nowISO() string { return jsval.ToISOString(s.now()) }

var actionVN = map[string]string{"view": "xem", "create": "gửi", "edit": "sửa", "delete": "xoá"}

// gate: tài khoản có thao tác action ở tab guibaogia. Can đã tính cả quyền cũ (có Bóc tách thì có tab này) nên KHÔNG nới thêm bằng
// LegacyAny như accGate của takeoff: LegacyAny đúng khi vào được bất kỳ tab QS nào, sẽ mở API cho admin của công ty không có tab này.
// Chưa nối Access -> từ chối.
func (s *Service) gate(ctx context.Context, a *actor.Actor, action string) error {
	if a == nil {
		return apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	if a.IsSuper() {
		return nil
	}
	if s.access != nil {
		ok, err := s.access.Can(ctx, a, module, tab, action)
		if err != nil || ok {
			return err
		}
	}
	return apperr.Forbidden("Tài khoản không có quyền " + actionVN[action] + " ở " + areaVN)
}

// companyKind: công ty của phiên (super: công ty "xem như" hoặc công ty của mình) có phải nhà cung cấp không; "" = phiên không có công ty.
func (s *Service) companyKind(ctx context.Context) (ct string, ncc bool, err error) {
	ct = jsval.Str(tenant.TenantID(ctx))
	if ct == "" {
		return "", false, nil
	}
	if s.ctypes == nil {
		return ct, false, apperr.E(503, "Chưa nối phân loại công ty")
	}
	loai, ok, err := s.ctypes.CompanyType(ctx, ct)
	return ct, ok && loai == contracts.CompanyTypeNcc, err
}

// allowSender: cổng của /quote-requests: đúng quyền và công ty của phiên không phải nhà cung cấp.
func (s *Service) allowSender(ctx context.Context, a *actor.Actor, action string) error {
	if a == nil {
		return apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	ct, ncc, err := s.companyKind(ctx)
	if err != nil {
		return err
	}
	if ncc {
		return apperr.Forbidden(msgSenderOnly)
	}
	if ct == "" { // không bao giờ đọc / ghi khi không có công ty (tầng dữ liệu sẽ không lọc)
		return apperr.Forbidden(msgNoCompany)
	}
	return s.gate(ctx, a, action)
}

// allowSupplier: cổng của /supplier-quotes -> mã công ty nhà cung cấp, LUÔN lấy từ phiên và không rỗng.
func (s *Service) allowSupplier(ctx context.Context, a *actor.Actor, action string) (string, error) {
	if a == nil {
		return "", apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	ct, ncc, err := s.companyKind(ctx)
	if err != nil {
		return "", err
	}
	if ct == "" || !ncc {
		return "", apperr.Forbidden(msgSupplierOnly)
	}
	return ct, s.gate(ctx, a, action)
}

// allCompanies: super không "xem như" công ty nào -> thấy yêu cầu của mọi công ty (super vẫn thuộc công ty của mình từ migration 0086).
func allCompanies(ctx context.Context, a *actor.Actor) bool {
	return a.IsSuper() && !jsval.Truthy(tenant.From(ctx).ViewAs)
}

// companyCtx: ngữ cảnh công ty congTyID (vai trò admin): super không "xem như" ghi theo công ty của dữ liệu, và thông báo ghi vào
// công ty của người nhận.
func companyCtx(ctx context.Context, uid, congTyID any) context.Context {
	return tenant.With(ctx, tenant.Ctx{UID: uid, Role: "admin", CongTyID: congTyID, ViewAs: congTyID})
}

// ownerCtx: ngữ cảnh công ty gửi của yêu cầu row khi super đang thấy mọi công ty; còn lại giữ ctx.
func ownerCtx(ctx context.Context, a *actor.Actor, row *omap.Map) context.Context {
	if allCompanies(ctx, a) {
		return companyCtx(ctx, a.UID, row.Val("cong_ty_id"))
	}
	return ctx
}

// myName: họ tên người đang gọi; không có thì tên đăng nhập.
func (s *Service) myName(ctx context.Context, a *actor.Actor) (string, error) {
	u, err := s.repo.User(ctx, jsval.Str(a.UID))
	if err != nil {
		return "", err
	}
	if u != nil {
		if n := jsval.Trim(jsval.Str(u.Val("ho_ten"))); n != "" {
			return n, nil
		}
	}
	return jsval.StrOr(a.U, "Tài khoản"), nil
}

func (s *Service) audit(ctx context.Context, a *actor.Actor, action, detail string, congTyID any) {
	if s.auditor != nil {
		s.auditor.Audit(ctx, a, action, detail, congTyID)
	}
}

var reID = regexp.MustCompile(`^[1-9]\d{0,14}$`)

// parseID: mã yêu cầu trên đường dẫn; sai dạng coi như không có (404).
func parseID(raw string) (string, error) {
	if !reID.MatchString(raw) {
		return "", errNotFound
	}
	return raw, nil
}
