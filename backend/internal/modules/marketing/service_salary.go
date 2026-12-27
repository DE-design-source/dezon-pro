package marketing

import (
	"context"
	"math"
	"regexp"
	"slices"
	"strings"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

// Lương, giá job của nhân sự phòng Marketing (migration 0120). Quyền: chỉ Head (tài khoản quản trị) và super. Sửa ở tháng nào thì áp dụng từ tháng đó tới lần đổi kế tiếp; mỗi lần sửa thêm một dòng, không ghi đè. Loại tiền
// (lương tháng / giá job) đi theo từng lần nhập nên đổi vị trí không viết lại tháng cũ.

const (
	posCtv   = "ctv"
	payMonth = "month" // lương tháng
	payJob   = "job"   // giá mỗi job (CTV)
	maxPay   = 1e10
)

var (
	reMonth     = regexp.MustCompile(`^(20\d\d-(0[1-9]|1[0-2])|2100-(0[1-9]|1[0-2]))$`)
	errStalePay = apperr.E(409, "Lương này vừa được người khác sửa, xem lại rồi thử lại")
	errLinkPay  = apperr.Forbidden("Người này đã có lương hoặc KPI Ads, cần Head nối")
)

// isHead: Head Marketing là tài khoản quản trị của công ty (quản trị bị đặt quyền riêng thì phải được tick ô Tạo của tab Nhiệm vụ); super
// cũng tính. Nhân viên được tick ô Tạo vẫn giao việc được nhưng không phải Head.
func (s *Service) isHead(ctx context.Context, a *actor.Actor) (bool, error) {
	if a.IsSuper() {
		return true, nil
	}
	if a.R != "admin" {
		return false, nil
	}
	return s.canManage(ctx, a)
}

// allowPay: quyền xem số tiền của phòng (lương, chi phí); what = thứ đang xem, dùng trong câu báo.
func (s *Service) allowPay(ctx context.Context, a *actor.Actor, what string) error {
	if a == nil {
		return apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	ok, err := s.isHead(ctx, a)
	if err != nil {
		return err
	}
	if !ok {
		return apperr.Forbidden("Tài khoản không có quyền xem " + what + " Marketing")
	}
	if !scoped(ctx) && a.IsSuper() {
		return apperr.BadRequest("Chọn công ty (Xem như công ty) để xem " + what + " Marketing")
	}
	return needCompany(ctx, a)
}

func (s *Service) allowSalary(ctx context.Context, a *actor.Actor, month string) error {
	if err := s.allowPay(ctx, a, "lương nhân sự"); err != nil {
		return err
	}
	if !reMonth.MatchString(month) {
		return apperr.BadRequest("Tháng không hợp lệ")
	}
	return nil
}

func payKind(position string) string {
	if position == posCtv {
		return payJob
	}
	return payMonth
}

func monthStr(r *omap.Map) string {
	if m := jsval.Str(r.Val("thang")); len(m) >= 7 {
		return m[:7]
	}
	return ""
}

// lastPay: dòng đang áp dụng ở tháng month trong các dòng của một người (thứ tự thêm), nil = chưa có dòng nào tới tháng đó.
func lastPay(rows []*omap.Map, month string) *omap.Map {
	var out *omap.Map
	for _, r := range rows {
		if m := monthStr(r); m != "" && m <= month && (out == nil || m >= monthStr(out)) {
			out = r
		}
	}
	return out
}

// payAt: loại và số tiền ở tháng month. amount nil = chưa nhập. Tháng trước lần nhập đầu giữ loại của lần đó; chưa nhập lần nào thì
// theo vị trí hiện tại.
func payAt(rows []*omap.Map, position, month string) (kind string, amount any) {
	if r := lastPay(rows, month); r != nil {
		if v := r.Val("so_tien"); !jsval.IsNullish(v) {
			amount = jsval.ToNumber(v)
		}
		return jsval.Str(r.Val("loai")), amount
	}
	var first *omap.Map
	for _, r := range rows {
		if m := monthStr(r); m != "" && (first == nil || m < monthStr(first)) {
			first = r
		}
	}
	if first != nil {
		return jsval.Str(first.Val("loai")), nil
	}
	return payKind(position), nil
}

// goneIn: tháng month người này đã nghỉ, không còn tính lương (nghỉ từ ngày 1 thì tính từ chính tháng đó).
func goneIn(r *omap.Map, month string) bool {
	day := jsval.Str(r.Val("ngay_nghi"))
	return jsval.Str(r.Val("trang_thai")) == stLeft && day != "" && day <= month+"-01"
}

func (s *Service) newPay(a *actor.Actor, staffID any, month, kind string, amount any) *omap.Map {
	return omap.Of("nhan_su_id", staffID, "thang", month+"-01", "loai", kind, "so_tien", amount,
		"nguoi_tao", actorID(a), "ngay_tao", s.nowISO())
}

// alignPayKind: vị trí đổi (CTV <-> khác) thì từ tháng này tính theo loại mới, trống tới khi nhập; tháng trước giữ nguyên. Đổi nhầm rồi
// đổi lại trong cùng tháng thì số cũ trở lại.
func (s *Service) alignPayKind(ctx context.Context, a *actor.Actor, staffID float64, position string) error {
	rows, err := s.repo.SalariesOf(ctx, staffID)
	if err != nil || len(rows) == 0 {
		return err
	}
	kind, now := payKind(position), monthOf(s.now())
	months := []string{now}
	for _, r := range rows {
		if m := monthStr(r); m > now && !slices.Contains(months, m) {
			months = append(months, m)
		}
	}
	slices.Sort(months)
	for _, m := range months {
		if cur, _ := payAt(rows, position, m); cur == kind {
			continue
		}
		var amount any
		var same, before *omap.Map // dòng cùng loại của đúng tháng này; dòng đang áp dụng trước tháng này
		for _, r := range rows {
			switch rm := monthStr(r); {
			case rm == m && jsval.Str(r.Val("loai")) == kind:
				same = r
			case rm < m && (before == nil || rm >= monthStr(before)):
				before = r
			}
		}
		if same != nil {
			amount = same.Val("so_tien")
		} else if before != nil && jsval.Str(before.Val("loai")) == kind {
			amount = before.Val("so_tien")
		}
		if err := s.repo.InsertSalary(ctx, s.newPay(a, staffID, m, kind, amount)); err != nil {
			return err
		}
	}
	return nil
}

// Salaries: {month, items: [{staffId, kind, amount (null = chưa nhập), left}], former: [{staffId, name, position, kind, amount, leftDate, updatedAt}],
// total} của tháng month. Người chưa có dòng nhân sự không có trong items. former = tài khoản đã khoá / rời phòng còn lương trong tháng
// đó, tới khi được đặt ngày nghỉ; total = tổng lương tháng của người chưa nghỉ.
func (s *Service) Salaries(ctx context.Context, a *actor.Actor, month string) (*omap.Map, error) {
	if err := s.allowSalary(ctx, a, month); err != nil {
		return nil, err
	}
	us, err := s.staffUsers(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.Staff(ctx)
	if err != nil {
		return nil, err
	}
	all, err := s.repo.Salaries(ctx)
	if err != nil {
		return nil, err
	}
	pays := map[float64][]*omap.Map{}
	for _, p := range all {
		id := jsval.ToNumber(p.Val("nhan_su_id"))
		pays[id] = append(pays[id], p)
	}
	active := byID(us)
	items, former, total := []any{}, []any{}, 0.0
	for _, r := range rows {
		pos := jsval.Str(r.Val("vi_tri"))
		kind, amount := payAt(pays[jsval.ToNumber(r.Val("id"))], pos, month)
		left := goneIn(r, month)
		uid := jsval.Str(r.Val("tai_khoan_id"))
		if uid != "" && active[uid] == nil {
			if amount == nil || left {
				continue
			}
			former = append(former, omap.Of("staffId", r.Val("id"), "name", jsval.Str(r.Val("ten")), "position", pos,
				"kind", kind, "amount", amount,
				"leftDate", jsval.Str(r.Val("ngay_nghi")), "updatedAt", jsval.Str(r.Val("cap_nhat"))))
		} else {
			items = append(items, omap.Of("staffId", r.Val("id"), "kind", kind, "amount", amount, "left", left))
		}
		if amount != nil && !left && kind == payMonth {
			total += jsval.ToNumber(amount)
		}
	}
	return omap.Of("month", month, "items", items, "former", former, "total", total), nil
}

// SetSalary: nhập lương / giá job, áp dụng từ tháng month. body = {staffId hoặc userId (tài khoản chưa có dòng nhân sự: tạo dòng), month,
// amount, kind, was}; kind, was = loại và số đang thấy (was null = chưa nhập), máy chủ đã khác -> 409. Trả như Salaries của tháng đó.
func (s *Service) SetSalary(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	if body == nil {
		body = omap.New()
	}
	month, _ := text(body, "month")
	if err := s.allowSalary(ctx, a, month); err != nil {
		return nil, err
	}
	amount, ok := body.Val("amount").(float64)
	if !ok || amount < 0 || amount > maxPay || amount != math.Trunc(amount) {
		return nil, apperr.BadRequest("Số tiền không hợp lệ")
	}
	was, hasWas := body.Val("was").(float64)
	if !body.Has("was") || (!hasWas && body.Val("was") != nil) {
		return nil, apperr.BadRequest("Thiếu số đang thấy (was)")
	}
	seenKind, _ := text(body, "kind")
	staffID, hasStaff := body.Val("staffId").(float64)
	userID, _ := text(body, "userId")
	var changed, name, kind string
	err := s.tx(ctx, func(ctx context.Context) error {
		us, err := s.staffUsers(ctx)
		if err != nil {
			return err
		}
		active := byID(us)
		var cur *omap.Map
		if hasStaff {
			if cur, err = s.repo.LockStaff(ctx, staffID); err != nil {
				return err
			}
		}
		var u *omap.Map
		if !hasStaff {
			if u = active[strings.ToLower(userID)]; u == nil {
				return errNoStaff
			}
		} else if cur == nil {
			return errNoStaff
		}
		var rows []*omap.Map
		pos := ""
		if cur != nil {
			if rows, err = s.repo.SalariesOf(ctx, staffID); err != nil {
				return err
			}
			pos, name = jsval.Str(cur.Val("vi_tri")), jsval.Str(cur.Val("ten"))
			if uid := jsval.Str(cur.Val("tai_khoan_id")); uid != "" && active[uid] != nil {
				name = displayName(active[uid])
			}
		} else {
			name = displayName(u)
		}
		var now any
		kind, now = payAt(rows, pos, month)
		if seenKind != kind {
			return errStaleStaff
		}
		if (now != nil) != hasWas || (hasWas && jsval.ToNumber(now) != was) {
			return errStalePay
		}
		if now != nil && jsval.ToNumber(now) == amount {
			return nil
		}
		id := any(nil)
		if cur != nil {
			id = cur.Val("id")
		} else {
			// tài khoản chưa xếp: tạo dòng vị trí trống để gắn lương
			fields := omap.Of("vi_tri", nil, "nhom", nil, "trang_thai", stWork, "het_thu_viec", nil, "ngay_nghi", nil)
			m, err := s.insertStaff(ctx, a, jsval.Str(u.Val("id")), name, fields, u)
			if err != nil {
				return err
			}
			id = m.Val("id")
		}
		changed = month
		return s.repo.InsertSalary(ctx, s.newPay(a, id, month, kind, amount))
	})
	if err != nil {
		return nil, err
	}
	if changed != "" && s.audit != nil { // nhật ký chung không ghi số tiền
		label := "lương"
		if kind == payJob {
			label = "giá job"
		}
		s.audit.Audit(ctx, a, "Đổi lương nhân sự Marketing", name+": "+label+" tháng "+changed[5:]+"/"+changed[:4], tenant.TenantID(ctx))
	}
	return s.Salaries(ctx, a, month)
}

// moveSalaries: trước khi bỏ dòng from (nối người thêm tay vào dòng to đã có của tài khoản): chỉ chuyển các tháng trước lần nhập đầu của
// tài khoản (tài khoản chưa nhập gì thì chuyển hết), từ lần nhập đầu trở đi giữ số của tài khoản.
func (s *Service) moveSalaries(ctx context.Context, a *actor.Actor, from []*omap.Map, to *omap.Map) error {
	id := jsval.ToNumber(to.Val("id"))
	mine, err := s.repo.SalariesOf(ctx, id)
	if err != nil {
		return err
	}
	first := ""
	for _, p := range mine {
		if m := monthStr(p); !jsval.IsNullish(p.Val("so_tien")) && (first == "" || m < first) {
			first = m
		}
	}
	for _, p := range from {
		if first != "" && monthStr(p) >= first {
			continue
		}
		if err := s.repo.UpdateSalary(ctx, p.Val("id"), omap.Of("nhan_su_id", to.Val("id"))); err != nil {
			return err
		}
	}
	return s.alignPayKind(ctx, a, id, jsval.Str(to.Val("vi_tri")))
}
