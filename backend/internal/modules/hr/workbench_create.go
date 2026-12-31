package hr

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"qspro-backend/internal/platform/database"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

const (
	workbenchIdempotencyTTL = 7 * 24 * time.Hour
	workbenchIdemCols       = "id,cong_ty_id,tai_khoan_id,khoa,dau_van_tay,don_id,nhan_vien_id,ngay_tao,het_han"
)

var reWorkbenchUUIDv4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

var reClock = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

func clockParts(s string) (int, int) {
	h, _ := strconv.Atoi(s[:2])
	m, _ := strconv.Atoi(s[3:5])
	return h, m
}

type workbenchFingerprintPayload struct {
	Type      string                      `json:"type"`
	From      string                      `json:"from"`
	To        string                      `json:"to"`
	LeaveKind string                      `json:"leaveKind"`
	Days      *float64                    `json:"days"`
	Hours     *float64                    `json:"hours"`
	Reason    string                      `json:"reason"`
	LateKind  string                      `json:"lateKind,omitempty"`
	Time      string                      `json:"time,omitempty"`
	Start     string                      `json:"start,omitempty"`
	End       string                      `json:"end,omitempty"`
	Project   string                      `json:"project,omitempty"`
	Steps     []contracts.WorkbenchHRStep `json:"steps,omitempty"`
}

func workbenchFingerprint(in contracts.WorkbenchHRRequestInput) string {
	j, _ := json.Marshal(workbenchFingerprintPayload{
		Type: in.Type, From: in.From, To: in.To, LeaveKind: in.LeaveKind,
		Days: in.Days, Hours: in.Hours, Reason: in.Reason,
		LateKind: in.LateKind, Time: in.Time, Start: in.Start, End: in.End, Project: in.Project, Steps: in.Steps,
	})
	sum := sha256.Sum256(append([]byte("qspro-workbench-hr-request-v1\x00"), j...))
	return hex.EncodeToString(sum[:])
}

func normalizeWorkbenchKey(raw string) (string, error) {
	k := strings.ToLower(strings.TrimSpace(raw))
	if k == "" {
		return "", apperr.E(400, "Thiếu idempotencyKey", "IDEMPOTENCY_KEY_REQUIRED")
	}
	if !reWorkbenchUUIDv4.MatchString(k) {
		return "", apperr.BadRequest("idempotencyKey phải là UUID v4")
	}
	return k, nil
}

func validWorkbenchDate(s string) bool {
	if !isoDate.MatchString(s) {
		return false
	}
	t, err := time.Parse("2006-01-02", s)
	return err == nil && t.Year() >= 1 && t.Format("2006-01-02") == s
}

func normalizeWorkbenchHRInput(in contracts.WorkbenchHRRequestInput) (contracts.WorkbenchHRRequestInput, error) {
	in.Type = strings.TrimSpace(in.Type)
	in.From = strings.TrimSpace(in.From)
	in.To = strings.TrimSpace(in.To)
	in.LeaveKind = strings.TrimSpace(in.LeaveKind)
	in.LateKind = strings.TrimSpace(in.LateKind)
	in.Time = strings.TrimSpace(in.Time)
	in.Start = strings.TrimSpace(in.Start)
	in.End = strings.TrimSpace(in.End)
	in.Project = strings.TrimSpace(in.Project)
	if len(in.Steps) > 10 {
		return in, apperr.BadRequest("Tối đa 10 bước duyệt")
	}
	for i := range in.Steps {
		in.Steps[i].Label = strings.TrimSpace(in.Steps[i].Label)
		if in.Steps[i].Label == "" || utf8.RuneCountInString(in.Steps[i].Label) > 100 {
			return in, apperr.BadRequest("Nhãn bước bắt buộc, tối đa 100 ký tự")
		}
		if len(in.Steps[i].ApproverIDs) != 1 {
			return in, apperr.BadRequest("Mỗi bước đơn HR chỉ hỗ trợ 1 người duyệt")
		}
	}
	in.Reason = jsval.Trim(in.Reason)
	if utf8.RuneCountInString(in.Reason) > 2000 {
		return in, apperr.BadRequest("reason tối đa 2000 ký tự")
	}
	if utf8.RuneCountInString(in.Project) > 300 {
		return in, apperr.BadRequest("project tối đa 300 ký tự")
	}
	if !validWorkbenchDate(in.From) {
		return in, apperr.BadRequest("Ngày của đơn không hợp lệ")
	}
	if in.To == "" || in.Type != "leave" {
		in.To = in.From
	}
	if !validWorkbenchDate(in.To) || in.To < in.From {
		return in, apperr.BadRequest("Ngày của đơn không hợp lệ")
	}
	switch in.Type {
	case "leave":
		if leaveKinds[in.LeaveKind] == "" {
			return in, apperr.BadRequest("Loại nghỉ không hợp lệ")
		}
		if in.Days == nil {
			return in, apperr.BadRequest("Số ngày nghỉ phải > 0, bước 0,5 ngày")
		}
		d := *in.Days
		if math.IsNaN(d) || math.IsInf(d, 0) || d <= 0 || d > 366 || d*2 != math.Trunc(d*2) {
			return in, apperr.BadRequest("Số ngày nghỉ phải > 0, bước 0,5 ngày")
		}
	case "late":
		if in.Days != nil || in.Hours != nil {
			return in, apperr.BadRequest("Đơn đi muộn / về sớm không nhận days/hours")
		}
		if in.LateKind != "" && in.LateKind != "late" && in.LateKind != "early" {
			return in, apperr.BadRequest("Loại đi muộn / về sớm không hợp lệ")
		}
		if in.Time != "" && !reClock.MatchString(in.Time) {
			return in, apperr.BadRequest("Giờ dự kiến phải có dạng HH:MM")
		}
	case "ot":
		if in.Hours == nil {
			return in, apperr.BadRequest("Số giờ OT phải từ 0 đến 24")
		}
		h := *in.Hours
		if math.IsNaN(h) || math.IsInf(h, 0) || h <= 0 || h > 24 {
			return in, apperr.BadRequest("Số giờ OT phải từ 0 đến 24")
		}
		if (in.Start == "") != (in.End == "") {
			return in, apperr.BadRequest("Cần nhập đủ giờ bắt đầu và kết thúc")
		}
		if in.Start != "" && (!reClock.MatchString(in.Start) || !reClock.MatchString(in.End)) {
			return in, apperr.BadRequest("Giờ tăng ca phải có dạng HH:MM")
		}
		if in.Start != "" && in.End <= in.Start {
			return in, apperr.BadRequest("Giờ kết thúc phải sau giờ bắt đầu")
		}
		if in.Start != "" {
			sh, sm := clockParts(in.Start)
			eh, em := clockParts(in.End)
			want := math.Round(float64((eh*60+em)-(sh*60+sm))/6.0) / 10.0
			if math.Abs(h-want) > 1e-9 {
				return in, apperr.BadRequest("Số giờ OT phải khớp giờ bắt đầu và kết thúc")
			}
		}
	default:
		return in, apperr.BadRequest("Loại đơn không hợp lệ")
	}
	return in, nil
}

// WorkbenchCanCreateRequest: capability thật theo quyền HR hiện hành + hồ sơ gắn UID.
// Lỗi quyền/hồ sơ là false (không làm lỗi overview); lỗi DB thật trả lên để Workbench tự xử lý an toàn.
func (s *Service) WorkbenchCanCreateRequest(ctx context.Context, a *actor.Actor) (bool, error) {
	if _, err := s.gate(ctx, a, "attendance", "create"); err != nil {
		if st, _ := apperr.Status(err); st >= 400 && st < 500 {
			return false, nil
		}
		return false, err
	}
	if _, err := s.workbenchProfileID(ctx, a); err != nil {
		if st, _ := apperr.Status(err); st >= 400 && st < 500 {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (s *Service) findWorkbenchIdempotency(ctx context.Context, a *actor.Actor, key string) (*omap.Map, error) {
	rows, err := s.db.Select(ctx, "hr_request_idempotency", database.SelectOpt{
		Select: workbenchIdemCols, TextCols: []string{"id", "don_id", "nhan_vien_id"},
		Filter: database.Eq("tai_khoan_id", a.UID) + "&" + database.Eq("khoa", key), Limit: 1,
	})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (s *Service) persistWorkbenchHRRequest(ctx context.Context, x *access, a *actor.Actor, emp *omap.Map, in contracts.WorkbenchHRRequestInput, key, fingerprint, created, expires string) (*omap.Map, error) {
	days, hours := 0.0, 0.0
	if in.Days != nil {
		days = *in.Days
	}
	if in.Hours != nil {
		hours = *in.Hours
	}
	row, err := s.buildAttendanceRequest(ctx, x, emp, in.Type, in.From, in.To, in.LeaveKind, days, hours, in.Reason)
	if err != nil {
		return nil, err
	}
	if row != nil {
		if len(in.Steps) > 0 {
			custom := make([]any, 0)
			for _, st := range in.Steps {
				for _, uid := range st.ApproverIDs {
					if uid == jsval.Str(a.UID) {
						return nil, apperr.BadRequest("Không thể chọn chính mình làm người duyệt")
					}
					users, qerr := s.db.Select(ctx, "users", database.SelectOpt{
						Select: "id,username,ho_ten,active,role,perms,cong_ty_id,vai_tro_id", Filter: database.Eq("id", uid) + "&active=is.true", Limit: 1,
					})
					if qerr != nil {
						return nil, qerr
					}
					if len(users) == 0 {
						return nil, apperr.BadRequest("Người duyệt không hợp lệ, không hoạt động hoặc khác công ty")
					}
					if checker, ok := s.access.(contracts.UserAccessChecker); ok {
						canView, err := checker.UserCan(ctx, users[0], "hr", "attendance", "view")
						if err != nil {
							return nil, err
						}
						canApprove, err := checker.UserCan(ctx, users[0], "hr", "attendance", "approve")
						if err != nil {
							return nil, err
						}
						if !canView || !canApprove {
							return nil, apperr.BadRequest("Người duyệt không có quyền duyệt đơn HR")
						}
					}
					uname := strings.TrimSpace(jsval.Str(users[0].Val("ho_ten")))
					if uname == "" {
						uname = strings.TrimSpace(jsval.Str(users[0].Val("username")))
					}
					state := "waiting"
					if len(custom) == 0 {
						state = "active"
					}
					step := omap.Of("uid", uid, "name", uname, "role", st.Label, "state", state)
					custom = append(custom, step)
				}
			}
			if len(custom) > 0 {
				row.Set("cac_buoc", custom)
			}
		}
		span := dmy(in.From)
		if in.To != "" && in.To != in.From {
			span += " đến " + dmy(in.To)
		}
		switch in.Type {
		case "late":
			if in.LateKind != "" || in.Time != "" {
				label := "Đi muộn / về sớm"
				if in.LateKind == "late" {
					label = "Đi muộn"
				} else if in.LateKind == "early" {
					label = "Về sớm"
				}
				if in.Time != "" {
					label += " lúc " + in.Time
				}
				row.Set("tieu_de", label+" — "+span)
			}
		case "ot":
			otSpan := span
			if in.Start != "" && in.End != "" {
				otSpan += " · " + in.Start + "–" + in.End
			}
			prefix := "OT"
			if in.Project != "" {
				prefix += " — " + in.Project
			}
			row.Set("tieu_de", prefix+" — "+otSpan+" ("+jsval.NumberToString(hours)+" giờ)")
		}
	}
	var inserted *omap.Map
	err = s.db.Tx(ctx, func(txCtx context.Context) error {
		out, err := s.db.InsertOne(txCtx, "hr_don_tu", row, database.Opt{TextCols: []string{"id"}})
		if err != nil {
			return err
		}
		if len(out) == 0 || out[0] == nil {
			return errors.New("hr: insert request không trả dòng")
		}
		inserted = out[0]
		idem := omap.Of(
			"cong_ty_id", tenant.TenantID(txCtx),
			"tai_khoan_id", a.UID,
			"khoa", key,
			"dau_van_tay", fingerprint,
			"don_id", inserted.Val("id"),
			"nhan_vien_id", emp.Val("id"),
			"ngay_tao", created,
			"het_han", expires,
		)
		_, err = s.db.InsertOne(txCtx, "hr_request_idempotency", idem)
		return err
	})
	if err != nil {
		return nil, err
	}
	return inserted, nil
}

func (s *Service) workbenchRequestDTO(row *omap.Map, dest any) (*omap.Map, error) {
	status, _, err := workbenchRequestStatus(row)
	if err != nil {
		return nil, err
	}
	createdAt, err := workbenchHRCreatedAt(row)
	if err != nil {
		return nil, err
	}
	return omap.Of(
		"id", row.Val("id"), "type", row.Val("loai"), "title", row.Val("tieu_de"),
		"from", row.Val("tu_ngay"), "to", row.Val("den_ngay"), "leaveKind", row.Val("loai_nghi"),
		"days", row.Val("so_ngay"), "hours", row.Val("so_gio"), "reason", row.Val("ly_do"),
		"status", status, "createdAt", createdAt, "destination", dest,
	), nil
}

func (s *Service) workbenchRequestDestination(x *access, id any) any {
	if x != nil && x.can("attendance", "view") {
		return workbenchHRRequestDest(id)
	}
	return nil
}

func (s *Service) replayWorkbenchHRRequest(ctx context.Context, x *access, emp *omap.Map, in contracts.WorkbenchHRRequestInput, fingerprint string, existing *omap.Map) (*omap.Map, error) {
	if exp, err := time.Parse(time.RFC3339Nano, jsval.Str(existing.Val("het_han"))); err != nil {
		return nil, apperr.E(409, "Mã chống gửi trùng không hợp lệ", "IDEMPOTENCY_CONFLICT")
	} else if !s.now().Before(exp) {
		return nil, apperr.E(409, "Mã chống gửi trùng đã hết hạn, hãy kiểm tra danh sách trước khi gửi lại", "IDEMPOTENCY_EXPIRED")
	}
	if jsval.Str(existing.Val("dau_van_tay")) != fingerprint {
		return nil, apperr.E(409, "Mã chống gửi trùng đã dùng cho nội dung khác", "IDEMPOTENCY_CONFLICT")
	}
	if jsval.Str(existing.Val("nhan_vien_id")) != jsval.Str(emp.Val("id")) {
		return nil, apperr.E(409, "Hồ sơ nhân sự đã thay đổi, không thể dùng lại mã này", "IDEMPOTENCY_CONFLICT")
	}
	requestID := jsval.Str(existing.Val("don_id"))
	rows, err := s.db.Select(ctx, "hr_don_tu", database.SelectOpt{
		Select: workbenchRequestCols, TextCols: []string{"id"},
		Filter: database.Eq("id", requestID) + "&" + database.Eq("nhan_vien_id", emp.Val("id")), Limit: 1,
	})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, apperr.E(409, "Đơn đã gửi trước đó không còn khả dụng, không thể dùng lại mã này", "IDEMPOTENCY_CONFLICT")
	}
	return s.workbenchRequestDTO(rows[0], s.workbenchRequestDestination(x, rows[0].Val("id")))
}

// WorkbenchCreateRequest: tạo đơn HR cho chính hồ sơ gắn UID/công ty; mọi quyền, phạm vi và bước duyệt
// dùng đúng gate/create và buildAttendanceRequest của HR. Khóa idempotency + đơn nằm trong cùng transaction.
func (s *Service) WorkbenchCreateRequest(ctx context.Context, a *actor.Actor, in contracts.WorkbenchHRRequestInput) (*omap.Map, error) {
	x, err := s.gate(ctx, a, "attendance", "create")
	if err != nil {
		return nil, err
	}
	empID, err := s.workbenchProfileID(ctx, a)
	if err != nil {
		return nil, err
	}
	emp, err := s.getEmp(ctx, jsval.ToNumber(empID))
	if err != nil {
		return nil, err
	}
	if emp == nil || !x.sees(emp) {
		return nil, apperr.E(403, "Không có quyền tạo đơn cho hồ sơ này", "FORBIDDEN")
	}
	in, err = normalizeWorkbenchHRInput(in)
	if err != nil {
		return nil, err
	}
	key, err := normalizeWorkbenchKey(in.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	fingerprint := workbenchFingerprint(in)

	if existing, err := s.findWorkbenchIdempotency(ctx, a, key); err != nil {
		return nil, err
	} else if existing != nil {
		return s.replayWorkbenchHRRequest(ctx, x, emp, in, fingerprint, existing)
	}

	if err := s.attClosedRange(ctx, in.From, in.To); err != nil {
		if st, _ := apperr.Status(err); st == 400 {
			return nil, apperr.E(409, apperr.Message(err), "HR_PERIOD_CLOSED")
		}
		return nil, err
	}
	now := s.now().UTC()
	created := now.Format(time.RFC3339Nano)
	expires := now.Add(workbenchIdempotencyTTL).Format(time.RFC3339Nano)
	inserted, err := s.persistWorkbenchHRRequest(ctx, x, a, emp, in, key, fingerprint, created, expires)
	if err != nil {
		if database.CodeOf(err) == "23505" {
			if existing, findErr := s.findWorkbenchIdempotency(ctx, a, key); findErr != nil {
				return nil, findErr
			} else if existing != nil {
				return s.replayWorkbenchHRRequest(ctx, x, emp, in, fingerprint, existing)
			}
		}
		return nil, err
	}
	s.audit(ctx, x, "attendance", "create", jsval.Str(inserted.Val("tieu_de"))+" — "+jsval.Str(emp.Val("ho_ten")))
	return s.workbenchRequestDTO(inserted, s.workbenchRequestDestination(x, inserted.Val("id")))
}
