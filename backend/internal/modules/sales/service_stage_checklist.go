package sales

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// H2/N63: gợi ý chuyển bước theo checklist. Một nguồn cấu hình ở Go; frontend chỉ hiển thị dữ liệu API trả.
// V1 chỉ áp dụng cho endpoint advance-stage (PATCH /sales/leads/:id và kéo-thả Pipeline giữ hành vi cũ - Q-H2-2);
// không lưu checklist nháp/snooze vào DB (Q-H2-5), không cần migration.

type checklistItem struct {
	Key      string
	Label    string
	Required bool
	Loai     string // "auto" | "manual"
}

// Cấu hình checklist theo bước ĐÍCH (bảng 4.2 của spec H2, chốt theo khuyến nghị Q-H2-3).
var stageChecklists = map[string][]checklistItem{
	"tu-van": {
		{Key: "da_trao_doi", Label: "Đã gọi/trao đổi nhu cầu thiết kế", Required: true, Loai: "auto"},
		{Key: "co_ghi_chu", Label: "Có ghi chú/hình buổi trao đổi", Required: true, Loai: "manual"},
		{Key: "hen_xem_mau", Label: "Hẹn khách xem mẫu/khảo sát", Required: false, Loai: "manual"},
	},
	"bao-gia": {
		{Key: "khao_sat", Label: "Đã khảo sát/đo đạc", Required: true, Loai: "auto"},
		{Key: "chot_nhu_cau", Label: "Chốt nhu cầu & phong cách", Required: true, Loai: "manual"},
		{Key: "hinh_y_tuong", Label: "Có hình ảnh/ý tưởng/hồ sơ đầu vào", Required: false, Loai: "manual"},
	},
	"dam-phan": {
		{Key: "da_bao_gia", Label: "Đã gửi báo giá/khái toán", Required: true, Loai: "auto"},
		{Key: "phan_hoi_gia", Label: "Có phản hồi giá/nhu cầu từ khách", Required: true, Loai: "manual"},
	},
	"chot-hd": {
		{Key: "thong_nhat_dieu_khoan", Label: "Thống nhất điều khoản/giá", Required: true, Loai: "manual"},
		{Key: "xac_nhan_nguoi_quyet_dinh", Label: "Đúng người quyết định", Required: true, Loai: "auto"},
	},
	"bao-gia-thi-cong": {
		{Key: "ho_so_thi_cong", Label: "Đủ hồ sơ/khảo sát thi công", Required: true, Loai: "manual"},
	},
	"thiet-ke": {
		{Key: "xac_nhan_ban_giao", Label: "Đã xác nhận bàn giao/hợp đồng", Required: true, Loai: "manual"},
	},
	"thi-cong": {
		{Key: "xac_nhan_ban_giao", Label: "Đã xác nhận bàn giao/hợp đồng", Required: true, Loai: "manual"},
	},
}

// checklistError: 422 CHECKLIST_INCOMPLETE kèm danh sách mục còn thiếu (response.Error đọc Details()).
type checklistError struct {
	*apperr.AppError
	Missing []checklistItem
}

func (e *checklistError) Unwrap() error { return e.AppError }

func (e *checklistError) Details() *omap.Map {
	list := make([]any, 0, len(e.Missing))
	for _, it := range e.Missing {
		list = append(list, omap.Of("key", it.Key, "label", it.Label))
	}
	return omap.Of("missing", list)
}

func (e *checklistError) MissingKeys() []string {
	out := make([]string, len(e.Missing))
	for i, it := range e.Missing {
		out[i] = it.Key
	}
	return out
}

func hasLeadAssignee(l *omap.Map) bool {
	arr, ok := l.Val("phu_trach").([]any)
	return ok && len(arr) > 0
}

// nextStageOfLead: bước kế tiếp trong FLOW 9 bước; bỏ qua giao-ns khi khách tiep-can đã có nhân sự phụ trách.
// Khách ở thi-cong hoặc giai đoạn kết thúc -> không có bước kế tiếp.
func nextStageOfLead(l *omap.Map) (string, bool) {
	cur := jsval.Str(l.Val("giai_doan"))
	idx := -1
	for i, s := range stageFlow {
		if s == cur {
			idx = i
			break
		}
	}
	if idx < 0 || idx >= len(stageFlow)-1 {
		return "", false
	}
	if cur == "tiep-can" && hasLeadAssignee(l) {
		return "tu-van", true
	}
	return stageFlow[idx+1], true
}

func stageLabelOf(s string) string {
	if l := stageLabel[s]; l != "" {
		return l
	}
	return s
}

type checklistResult struct {
	items    []checklistItem
	met      map[string]bool
	evidence map[string]string
	missing  []checklistItem
}

func (r *checklistResult) add(c checklistItem, met bool, ev string) {
	r.items = append(r.items, c)
	if r.met == nil {
		r.met = map[string]bool{}
		r.evidence = map[string]string{}
	}
	if met {
		r.met[c.Key] = true
		r.evidence[c.Key] = ev
	}
	if c.Required && !met {
		r.missing = append(r.missing, c)
	}
}

func ddmmOfDay(day string) string {
	if len(day) >= 10 && isoDate.MatchString(day[:10]) {
		return day[8:10] + "/" + day[5:7]
	}
	return day
}

// stageDay: ngày (VN) khách vào giai đoạn hiện tại (stage_changed_at, thiếu thì ngày tạo).
func stageDayOf(lead *omap.Map) string {
	v := jsval.Or(lead.Val("ngay_doi_giai_doan"), lead.Val("ngay_tao"))
	if t, ok := dayOfTS(v); ok {
		return t.In(vn).Format("2006-01-02")
	}
	if d := dateOnly(v); d != "" {
		return d
	}
	return ""
}

func actDayOf(a *omap.Map) string {
	if a == nil {
		return ""
	}
	return dateOnly(a.Val("ngay"))
}

func findActAfter(acts []*omap.Map, stageDay string, match func(a *omap.Map) bool) *omap.Map {
	for _, a := range acts {
		if a == nil || isAutoLogRow(a) {
			continue
		}
		if !match(a) {
			continue
		}
		if d := actDayOf(a); d != "" && stageDay != "" && d >= stageDay {
			return a
		}
	}
	return nil
}

func findActAny(acts []*omap.Map, match func(a *omap.Map) bool) *omap.Map {
	for _, a := range acts {
		if a == nil || isAutoLogRow(a) {
			continue
		}
		if match(a) {
			return a
		}
	}
	return nil
}

func actEvidence(a *omap.Map) string {
	if a == nil {
		return ""
	}
	kind := kindLabel[jsval.Str(a.Val("loai"))]
	if kind == "" {
		kind = jsval.Str(a.Val("loai"))
	}
	day := ddmmOfDay(actDayOf(a))
	if day != "" {
		return strings.TrimSpace(kind + " " + day)
	}
	return kind
}

// stageChecklistFor: tính checklist theo bước đích. ack = các key manual người dùng đã tích (chỉ có khi advance).
func (s *Service) stageChecklistFor(ctx context.Context, lead *omap.Map, target string, ack map[string]bool) (*checklistResult, error) {
	cfg := stageChecklists[target]
	res := &checklistResult{met: map[string]bool{}, evidence: map[string]string{}}
	if len(cfg) == 0 {
		return res, nil
	}
	var acts []*omap.Map
	var appts []*omap.Map
	needActs, needAppts, needScore := false, false, false
	for _, it := range cfg {
		if !it.Required && it.Loai != "auto" {
			continue
		}
		if it.Loai == "auto" {
			switch it.Key {
			case "da_trao_doi", "da_bao_gia":
				needActs = true
			case "khao_sat":
				needActs, needAppts = true, true
			case "xac_nhan_nguoi_quyet_dinh":
				needScore = true
			}
		}
	}
	var err error
	if needActs {
		if acts, err = s.repo.ListActivities(ctx, jsval.ToNumber(lead.Val("id"))); err != nil {
			return nil, err
		}
	}
	if needAppts {
		if appts, err = s.repo.ListAppointments(ctx, jsval.ToNumber(lead.Val("id"))); err != nil {
			return nil, err
		}
	}
	stageDay := stageDayOf(lead)
	var scoreChecks map[string][]bool
	if needScore {
		row, err := s.repo.GetScore(ctx, jsval.ToNumber(lead.Val("id")))
		if err != nil {
			return nil, err
		}
		if row != nil {
			scoreChecks = checksOf(row.Val("tieu_chi"))
		}
	}
	for _, it := range cfg {
		met, ev := false, ""
		if it.Loai == "manual" {
			met = ack != nil && ack[it.Key]
		} else {
			switch it.Key {
			case "da_trao_doi":
				if a := findActAfter(acts, stageDay, func(a *omap.Map) bool { return true }); a != nil {
					met, ev = true, actEvidence(a)
				}
			case "khao_sat":
				if a := findActAny(acts, func(a *omap.Map) bool {
					k := jsval.Str(a.Val("loai"))
					return k == "site" || k == "meeting"
				}); a != nil {
					met, ev = true, actEvidence(a)
				} else {
					for _, ap := range appts {
						if ap != nil && jsval.Str(ap.Val("trang_thai")) == "done" {
							met, ev = true, "Lịch hẹn đã xong "+ddmmOfDay(dateOnly(ap.Val("ngay")))
							break
						}
					}
				}
			case "da_bao_gia":
				if a := findActAny(acts, func(a *omap.Map) bool {
					k := jsval.Str(a.Val("loai"))
					if k == "quote" {
						return true
					}
					if k != "email" && k != "zalo" {
						return false
					}
					txt := strings.ToLower(jsval.Str(a.Val("tieu_de")) + " " + jsval.Str(a.Val("noi_dung")))
					return strings.Contains(txt, "báo giá") || strings.Contains(txt, "khái toán")
				}); a != nil {
					met, ev = true, actEvidence(a)
				}
			case "xac_nhan_nguoi_quyet_dinh":
				for _, ok := range scoreChecks["quyetdinh"] {
					if ok {
						met, ev = true, "Đã xác nhận người quyết định (chấm điểm)"
						break
					}
				}
			}
		}
		res.add(it, met, ev)
	}
	return res, nil
}

// suggestionOut: tạo object trả về cho stage-suggestion.
func (s *Service) suggestionOut(ctx context.Context, lead *omap.Map, ack map[string]bool) (*omap.Map, error) {
	cur := jsval.Str(lead.Val("giai_doan"))
	next, ok := nextStageOfLead(lead)
	checklist := []any{}
	missing := []any{}
	eligible := false
	if ok {
		res, err := s.stageChecklistFor(ctx, lead, next, ack)
		if err != nil {
			return nil, err
		}
		for _, it := range res.items {
			met := res.met[it.Key]
			checklist = append(checklist, omap.Of("key", it.Key, "label", it.Label, "required", it.Required, "loai", it.Loai,
				"met", met, "evidence", res.evidence[it.Key]))
		}
		for _, it := range res.missing {
			missing = append(missing, it.Key)
		}
		eligible = len(res.missing) == 0 && len(res.items) > 0
	}
	nextLabel := ""
	if next != "" {
		nextLabel = stageLabelOf(next)
	}
	return omap.Of("currentStage", cur, "currentLabel", stageLabelOf(cur), "nextStage", next, "nextLabel", nextLabel,
		"eligible", eligible, "checklist", checklist, "missing", missing, "snoozedUntil", nil,
		"updatedAt", s.now().UTC().Format(time.RFC3339)), nil
}

// StageSuggestion: GET /api/v1/sales/leads/:id/stage-suggestion - gợi ý bước kế tiếp + checklist tự động.
func (s *Service) StageSuggestion(ctx context.Context, a *actor.Actor, id float64) (any, error) {
	if err := s.allow(ctx, a, "view"); err != nil {
		return nil, err
	}
	if err := s.leadVisible(ctx, a, id); err != nil {
		return nil, err
	}
	lead, err := s.leadOr404(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.suggestionOut(ctx, lead, nil)
}

// AdvanceStage: POST /api/v1/sales/leads/:id/advance-stage - kiểm checklist bắt buộc rồi chuyển giai đoạn
// qua đúng logic UpdateLead (won_at / stage_changed_at / delivery), ghi activity hệ thống "Chuyển giai đoạn...".
func (s *Service) AdvanceStage(ctx context.Context, a *actor.Actor, id float64, body *omap.Map) (any, error) {
	if err := s.allow(ctx, a, "edit", tabsLeadWrite...); err != nil {
		return nil, err
	}
	if err := s.leadVisible(ctx, a, id); err != nil {
		return nil, err
	}
	lead, err := s.leadOr404(ctx, id)
	if err != nil {
		return nil, err
	}
	toStage := str(body, "toStage")
	next, ok := nextStageOfLead(lead)
	if !ok || toStage == "" || toStage != next || toStage == "giao-ns" || len(stageChecklists[toStage]) == 0 {
		return nil, apperr.BadRequest("Bước chuyển giai đoạn không hợp lệ")
	}
	ack := map[string]bool{}
	if v := body.Val("checklistAck"); !jsval.IsNullish(v) {
		arr, ok := v.([]any)
		if !ok {
			return nil, apperr.BadRequest("Danh sách mục checklist đã xác nhận không hợp lệ")
		}
		for _, x := range arr {
			if s, ok := x.(string); ok {
				if k := strings.TrimSpace(s); k != "" && len(ack) < 20 {
					ack[k] = true
				}
			}
		}
	}
	note := str(body, "note")
	if utf8.RuneCountInString(note) > 1000 {
		return nil, apperr.BadRequest("Ghi chú tối đa 1000 ký tự")
	}
	res, err := s.stageChecklistFor(ctx, lead, toStage, ack)
	if err != nil {
		return nil, err
	}
	if len(res.missing) > 0 {
		return nil, &checklistError{AppError: apperr.E(422, "Chưa đủ điều kiện chuyển giai đoạn", "CHECKLIST_INCOMPLETE"), Missing: res.missing}
	}
	fromLabel, toLabel := stageLabelOf(jsval.Str(lead.Val("giai_doan"))), stageLabelOf(toStage)
	var saved any
	err = s.tx(ctx, func(ctx context.Context) error {
		var err error
		saved, err = s.UpdateLead(ctx, a, id, omap.Of("stage", toStage))
		if err != nil {
			return err
		}
		lines := []string{}
		for _, it := range res.items {
			if res.met[it.Key] {
				lines = append(lines, "✓ "+it.Label)
			}
		}
		if note != "" {
			lines = append(lines, "Ghi chú: "+note)
		}
		row := omap.Of("khach_hang_id", id, "ngay", s.now().In(vn).Format("2006-01-02"), "loai", "note",
			"tieu_de", "Chuyển giai đoạn: "+fromLabel+" → "+toLabel, "noi_dung", strings.Join(lines, "\n"), "ket_qua", "",
			"hen_tiep", nil, "ghi_chu_hen", "", "buoc_tiep", "", "han_buoc_tiep", nil,
			"nguoi_viet", "Hệ thống", "nguoi_tao", a.UID)
		_, err = s.repo.InsertActivity(ctx, row)
		return err
	})
	if err != nil {
		return nil, err
	}
	fresh, err := s.repo.GetLead(ctx, id)
	if err != nil {
		return nil, err
	}
	if fresh == nil {
		fresh = lead.Clone().Set("giai_doan", toStage)
	}
	sug, err := s.suggestionOut(ctx, fresh, nil)
	if err != nil {
		return nil, err
	}
	return omap.Of("lead", saved, "suggestion", sug), nil
}
