package sales

// Phạm vi khách hàng được thấy (roadmap N25, migration 0058, bảng kd_pham_vi_khach): quản trị công ty (hoặc subadmin với tài
// khoản nhân viên) tích từng khách mà 1 tài khoản được thấy. Không có dòng = thấy mọi khách của công ty; có dòng = chỉ các khách
// trong khach_hang_ids (rỗng = không thấy khách nào). Quản trị công ty, super và khoá API chỉ đọc không bao giờ bị giới hạn.
// Các service khác gọi leadScope / leadVisible để lọc, addLeadToScope sau khi tạo khách.

import (
	"context"
	"math"
	"regexp"
	"sort"
	"time"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/reqcache"
	"qspro-backend/internal/shared/tenant"
)

const (
	scopeCacheKey     = "kdLeadScope:" // reqcache: phạm vi đã đọc trong request, khoá + công ty + ":" + uid
	msgScopeLead404   = "Không tìm thấy khách hàng"
	msgScopeUser404   = "Không tìm thấy tài khoản"
	msgScopeNoPerm    = "Không có quyền"
	msgScopeAdminOnly = "Quản trị công ty luôn thấy mọi khách hàng, không giới hạn được"
	// msgScopeLiftDenied: người đặt đang bị giới hạn khách hàng gửi restricted=false
	msgScopeTargetWider = "Bạn đang bị giới hạn khách hàng nên chỉ sửa được phạm vi của tài khoản có phạm vi nằm trong phạm vi của mình"
	msgScopeLiftDenied  = "Bạn đang bị giới hạn khách hàng nên không bỏ giới hạn khách hàng cho tài khoản khác được"
)

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// leadScope: nil = không giới hạn; khác nil = tập id khách được thấy (kể cả rỗng). Không sửa map trả về (dùng chung trong request).
func (s *Service) leadScope(ctx context.Context, a *actor.Actor) (map[int64]bool, error) {
	if a == nil || a.IsAdmin() || isReadKey(a) || !jsval.Truthy(a.UID) {
		return nil, nil
	}
	ct := tenant.TenantID(ctx)
	if !jsval.Truthy(ct) { // chưa có công ty: allow đã chặn
		return nil, nil
	}
	uid := jsval.Str(a.UID)
	key := scopeCacheKey + jsval.Str(ct) + ":" + uid
	if v, ok := reqcache.Get(ctx, key); ok {
		m, _ := v.(map[int64]bool)
		return m, nil
	}
	row, err := s.repo.GetLeadScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	var m map[int64]bool
	if row != nil {
		m = idSet(row.Val("khach_hang_ids"))
	}
	reqcache.Set(ctx, key, m)
	return m, nil
}

// leadVisible: lỗi not-found (như khách không có) nếu khách ngoài phạm vi
func (s *Service) leadVisible(ctx context.Context, a *actor.Actor, leadID any) error {
	m, err := s.leadScope(ctx, a)
	if err != nil || m == nil {
		return err
	}
	if k, ok := leadKey(leadID); !ok || !m[k] {
		return apperr.NotFound(msgScopeLead404)
	}
	return nil
}

// addLeadToScope: thêm id khách vào phạm vi của a nếu a đang bị giới hạn (gọi sau khi tạo khách)
func (s *Service) addLeadToScope(ctx context.Context, a *actor.Actor, leadID any) error {
	m, err := s.leadScope(ctx, a)
	if err != nil || m == nil {
		return err
	}
	k, ok := leadKey(leadID)
	if !ok || m[k] {
		return nil
	}
	err = s.repo.AppendLeadScope(ctx, jsval.Str(a.UID), k, a.U, s.nowISO())
	reqcache.Forget(ctx, scopeCacheKey)
	return err
}

func (s *Service) nowISO() string { return s.now().UTC().Format(time.RFC3339Nano) }

// leadKey: id khách (số / chuỗi số) -> int64; không phải số nguyên dương -> false.
func leadKey(v any) (int64, bool) {
	n := jsval.ToNumber(v)
	if n < 1 || n != math.Trunc(n) || n > 1<<53 {
		return 0, false
	}
	return int64(n), true
}

// idSet: mảng id (cột bigint[] đọc về []any) -> tập, luôn khác nil.
func idSet(v any) map[int64]bool {
	m := map[int64]bool{}
	xs, _ := v.([]any)
	for _, x := range xs {
		if k, ok := leadKey(x); ok {
			m[k] = true
		}
	}
	return m
}

// sortedIDs: tập -> mảng số tăng dần (JSON ra số); keep != nil = chỉ các id trong keep.
func sortedIDs(m, keep map[int64]bool) []any {
	ks := make([]int64, 0, len(m))
	for k := range m {
		if keep == nil || keep[k] {
			ks = append(ks, k)
		}
	}
	sort.Slice(ks, func(i, j int) bool { return ks[i] < ks[j] })
	out := make([]any, len(ks))
	for i, k := range ks {
		out[i] = float64(k)
	}
	return out
}

// scopeTarget: tài khoản uid của công ty đang làm việc mà a được đặt phạm vi. Super (đã chọn công ty) / quản trị công ty: mọi
// tài khoản của công ty; subadmin: chỉ tài khoản nhân viên; người khác 403. Tài khoản không có / công ty khác -> 404.
// isAdminTarget = tài khoản là quản trị công ty / super (không bao giờ bị giới hạn).
func (s *Service) scopeTarget(ctx context.Context, a *actor.Actor, uid string) (isAdminTarget bool, err error) {
	if a == nil {
		return false, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	if isReadKey(a) {
		return false, apperr.Forbidden(MsgReadOnlyKey)
	}
	ct := tenant.TenantID(ctx)
	if !jsval.Truthy(ct) {
		if a.IsSuper() {
			return false, apperr.BadRequest("Chọn công ty (Xem như công ty) để dùng Kinh doanh")
		}
		return false, apperr.Forbidden("Tài khoản chưa gắn với công ty nào")
	}
	if !a.CanManageStaff() {
		return false, apperr.Forbidden(msgScopeNoPerm)
	}
	if !uuidRe.MatchString(uid) || s.users == nil {
		return false, apperr.NotFound(msgScopeUser404)
	}
	u, err := s.users.GetByID(ctx, uid)
	if err != nil {
		return false, err
	}
	if u == nil || jsval.Str(u.Val("cong_ty_id")) != jsval.Str(ct) {
		return false, apperr.NotFound(msgScopeUser404)
	}
	role := jsval.Str(u.Val("role"))
	if a.IsSubAdmin() && role != "staff" {
		return false, apperr.Forbidden(msgScopeNoPerm)
	}
	return role == "admin" || role == "super", nil
}

// scopeOut: {userId, restricted, leadIds, updatedAt, updatedBy}; mine != nil (người xem bị giới hạn) -> leadIds chỉ gồm khách
// người xem thấy.
func scopeOut(uid string, row *omap.Map, mine map[int64]bool) *omap.Map {
	if row == nil {
		return omap.Of("userId", uid, "restricted", false, "leadIds", []any{}, "updatedAt", nil, "updatedBy", "")
	}
	return omap.Of("userId", uid, "restricted", true, "leadIds", sortedIDs(idSet(row.Val("khach_hang_ids")), mine),
		"updatedAt", row.Val("cap_nhat"), "updatedBy", jsval.Str(row.Val("nguoi_sua")))
}

// GetUserLeadScope: GET /sales/lead-scopes/:userId - phạm vi khách hàng của 1 tài khoản (quản trị công ty -> luôn không giới hạn).
func (s *Service) GetUserLeadScope(ctx context.Context, a *actor.Actor, uid string) (any, error) {
	adminTarget, err := s.scopeTarget(ctx, a, uid)
	if err != nil {
		return nil, err
	}
	if adminTarget {
		return scopeOut(uid, nil, nil), nil
	}
	row, err := s.repo.GetLeadScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	mine, err := s.leadScope(ctx, a)
	if err != nil {
		return nil, err
	}
	return scopeOut(uid, row, mine), nil
}

// SaveUserLeadScope: PUT /sales/lead-scopes/:userId, body {restricted, leadIds}. restricted=false -> xoá dòng (thấy mọi khách);
// người đặt đang bị giới hạn gửi restricted=false -> 403.
// leadIds: id không phải số nguyên dương / không còn trong công ty bị bỏ. Người đặt đang bị giới hạn (subadmin): chỉ đặt được
// các khách chính mình thấy, khách mình không thấy mà tài khoản đang có thì giữ nguyên.
func (s *Service) SaveUserLeadScope(ctx context.Context, a *actor.Actor, uid string, body *omap.Map) (any, error) {
	adminTarget, err := s.scopeTarget(ctx, a, uid)
	if err != nil {
		return nil, err
	}
	restricted, ok := body.Val("restricted").(bool)
	if !ok {
		return nil, apperr.BadRequest("restricted phải là true / false")
	}
	var raw []any
	switch v := body.Val("leadIds").(type) {
	case nil:
	case []any:
		raw = v
	default:
		return nil, apperr.BadRequest("leadIds phải là mảng mã khách hàng")
	}
	mine, err := s.leadScope(ctx, a)
	if err != nil {
		return nil, err
	}
	defer reqcache.Forget(ctx, scopeCacheKey)
	if mine != nil {
		// người đặt đang bị giới hạn: chỉ sửa phạm vi của tài khoản có phạm vi nằm trong phạm vi của mình
		// (không thu hẹp / sửa tài khoản thấy nhiều khách hơn mình)
		ok, err := s.LeadScopeWithin(ctx, a, uid)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, apperr.Forbidden(msgScopeTargetWider)
		}
	}
	if !restricted {
		// người đặt đang bị giới hạn mà bỏ giới hạn cho người khác = cho người đó thấy khách ngoài phạm vi của mình
		if mine != nil {
			return nil, apperr.Forbidden(msgScopeLiftDenied)
		}
		if err := s.repo.DeleteLeadScope(ctx, uid); err != nil {
			return nil, err
		}
		return scopeOut(uid, nil, nil), nil
	}
	if adminTarget {
		return nil, apperr.BadRequest(msgScopeAdminOnly)
	}
	leads, err := s.repo.ListLeads(ctx)
	if err != nil {
		return nil, err
	}
	exists := map[int64]bool{}
	for _, l := range leads {
		if k, ok := leadKey(l.Val("id")); ok {
			exists[k] = true
		}
	}
	next := map[int64]bool{}
	for _, x := range raw {
		if k, ok := leadKey(x); ok && exists[k] && (mine == nil || mine[k]) {
			next[k] = true
		}
	}
	if mine != nil { // giữ khách người đặt không thấy
		cur, err := s.repo.GetLeadScope(ctx, uid)
		if err != nil {
			return nil, err
		}
		if cur != nil {
			for k := range idSet(cur.Val("khach_hang_ids")) {
				if !mine[k] && exists[k] {
					next[k] = true
				}
			}
		}
	}
	patch := omap.Of("khach_hang_ids", sortedIDs(next, nil), "nguoi_sua", a.U, "cap_nhat", s.nowISO())
	row, err := s.repo.SaveLeadScope(ctx, uid, patch)
	if err != nil {
		return nil, err
	}
	if row == nil {
		row = patch
	}
	return scopeOut(uid, row, mine), nil
}
