package requests

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	accountsDefaultLimit = 50
	accountsMaxLimit     = 100
	accountsDirectoryMax = 2000
)

func accountOut(u *omap.Map) *omap.Map {
	return omap.Of(
		"id", jsval.Str(u.Val("id")),
		"name", userDisplayName(u, ""),
		"username", strings.TrimSpace(jsval.Str(u.Val("username"))),
		"department", strings.TrimSpace(jsval.Str(u.Val("phong_ban"))),
	)
}

// searchNorm: bỏ dấu tiếng Việt, đ -> d, chữ thường, gộp khoảng trắng để tìm trên tên/tài khoản/phòng.
func searchNorm(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(s)) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(r)
	}
	out := strings.NewReplacer("đ", "d", "Đ", "d").Replace(b.String())
	return strings.Join(strings.Fields(out), " ")
}

func parseAccountsLimit(raw string) (int, error) {
	if raw == "" {
		return accountsDefaultLimit, nil
	}
	if !rePositiveDec.MatchString(raw) {
		return 0, badInput("limit phải từ 1 đến 100")
	}
	n, err := parseInt64String(raw)
	if err != nil || n < 1 || n > accountsMaxLimit {
		return 0, badInput("limit phải từ 1 đến 100")
	}
	return int(n), nil
}

func parseAccountsQuery(raw string) (string, error) {
	q := strings.TrimSpace(raw)
	if !utf8.ValidString(q) {
		return "", badInput("q không đúng UTF-8")
	}
	if utf8.RuneCountInString(q) > 100 {
		return "", badInput("q tối đa 100 ký tự")
	}
	for _, r := range q {
		if unicode.IsControl(r) {
			return "", badInput("q chứa ký tự không hợp lệ")
		}
	}
	return q, nil
}

func (s *Service) Accounts(ctx context.Context, a *actor.Actor, qRaw, limitRaw, cursorRaw string) (*omap.Map, error) {
	sc, err := s.guard(ctx, a, "")
	if err != nil {
		return nil, err
	}
	canCreate, err := s.can(ctx, a, "create")
	if err != nil {
		return nil, err
	}
	if !canCreate && !a.IsAdmin() {
		return nil, errForbidden("Tài khoản không có quyền tra cứu danh bạ người duyệt")
	}
	q, err := parseAccountsQuery(qRaw)
	if err != nil {
		return nil, err
	}
	limit, err := parseAccountsLimit(limitRaw)
	if err != nil {
		return nil, err
	}
	offset := 0
	if cursorRaw != "" {
		offset, err = s.decodeAccountsCursor(cursorRaw, sc.company, sc.user, q)
		if err != nil {
			return nil, err
		}
	}
	rows, err := s.repo.ListActiveAccounts(ctx, accountsDirectoryMax)
	if err != nil {
		return nil, s.fail(err)
	}
	needle := searchNorm(q)
	filtered := make([]*omap.Map, 0, len(rows))
	for _, u := range rows {
		if needle != "" && !strings.Contains(searchNorm(
			jsval.Str(u.Val("ho_ten"))+" "+jsval.Str(u.Val("username"))+" "+jsval.Str(u.Val("phong_ban")),
		), needle) {
			continue
		}
		filtered = append(filtered, u)
	}
	// shortcut: kiểm quyền Duyệt từng tài khoản qua access.Service.UserCan (vài truy vấn/tài khoản); gộp batch khi
	// bộ cài đặt quyền Workbench có API đọc quyền theo lô.
	eligible := make([]*omap.Map, 0, len(filtered))
	for _, u := range filtered {
		ok, e := s.approverAllowed(ctx, u)
		if e != nil {
			return nil, s.fail(e)
		}
		if ok {
			eligible = append(eligible, u)
		}
	}
	filtered = eligible
	if offset > len(filtered) {
		return nil, invalidCursor()
	}
	page := filtered[offset:]
	hasMore := len(page) > limit
	if hasMore {
		page = page[:limit]
	}
	items := make([]any, 0, len(page))
	for _, u := range page {
		items = append(items, accountOut(u))
	}
	var next any
	if hasMore {
		next = s.encodeAccountsCursor(offset+limit, sc.company, sc.user, q)
	}
	return omap.Of("items", items, "nextCursor", next), nil
}

func (s *Service) Template(ctx context.Context, a *actor.Actor, typ string) (*omap.Map, error) {
	sc, err := s.guard(ctx, a, "create")
	if err != nil {
		return nil, err
	}
	if _, ok := typeByKey[typ]; !ok {
		return nil, badInput("Loại đơn không hợp lệ")
	}
	row, err := s.repo.GetPolicy(ctx, typ, false)
	if err != nil {
		return nil, s.fail(err)
	}
	rp, err := s.resolvePolicyForActor(ctx, row, sc.user)
	if err != nil {
		return nil, s.fail(err)
	}
	if rp == nil || len(rp.Steps) == 0 {
		return nil, policyNotConfigured()
	}
	steps := make([]any, 0, len(rp.Steps))
	for _, st := range rp.Steps {
		approvers := make([]any, 0, len(st.Approvers))
		for _, ap := range st.Approvers {
			approvers = append(approvers, omap.Of(
				"id", ap.ID,
				"name", ap.Name,
				"username", ap.Username,
				"department", ap.Department,
			))
		}
		steps = append(steps, omap.Of("label", st.Label, "approvers", approvers))
	}
	return omap.Of(
		"type", typ,
		"label", typeLabel(typ),
		"version", rp.Version,
		"steps", steps,
	), nil
}
