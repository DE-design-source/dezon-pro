package larkreport

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	maxNameLen   = 80
	reportMaxAge = 7 * 24 * time.Hour  // khoảng báo cáo dài nhất (kênh lâu chưa gửi / vừa bật lại)
	customMaxAge = 31 * 24 * time.Hour // khoảng tự chọn dài nhất (Chạy thử / Gửi ngay)
)

// Thông báo lỗi (REST /api/v1/lark-channels).
const (
	msgBadCompany  = "Thiếu hoặc sai mã công ty"
	msgNoCompany   = "Không tìm thấy công ty"
	msgBadID       = "Mã kênh không hợp lệ"
	msgNotFound    = "Không tìm thấy kênh Lark"
	msgNoName      = "Chưa nhập tên kênh"
	msgLongName    = "Tên kênh tối đa 80 ký tự"
	msgNoHook      = "Chưa nhập Webhook URL của bot Lark"
	msgNoContents  = "Chọn ít nhất 1 nội dung gửi"
	msgBadContents = "Nội dung gửi không hợp lệ"
	msgNoSlots     = "Chọn ít nhất 1 buổi gửi trong tuần"
	msgBadActive   = "Trạng thái bật / tắt phải là true hoặc false"
	msgBadTime     = "Thời điểm không hợp lệ"
	msgTimeOrder   = "Thời điểm bắt đầu phải trước thời điểm kết thúc"
	msgTimeFuture  = "Thời điểm kết thúc không được sau hiện tại"
	msgTimeSpan    = "Khoảng thời gian tối đa 31 ngày"
)

var reCompanyID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// New dựng Service. Repo / Content nil -> bản Postgres trên d.DB; Client nil -> client riêng 10 giây, không chuyển hướng.
func New(d Deps) *Service {
	s := &Service{appURL: strings.TrimRight(strings.TrimSpace(d.AppURL), "/"), access: d.Access, repo: d.Repo, content: d.Content, client: newHTTPClient(d.Client), validateURL: validateWebhook, now: time.Now,
		share: d.Share}
	if s.repo == nil {
		s.repo = NewRepository(d.DB)
	}
	if s.content == nil {
		s.content = NewContentRepo(d.DB, d.Share)
	}
	return s
}

// ───────────── Đọc / ghi kênh ─────────────

// List: GET /lark-channels?companyId= -> {channels: [...]}.
func (s *Service) List(ctx context.Context, companyID string) (*omap.Map, error) {
	companyID = strings.TrimSpace(companyID)
	if !reCompanyID.MatchString(companyID) {
		return nil, apperr.BadRequest(msgBadCompany)
	}
	chs, err := s.repo.ListChannels(ctx, companyID)
	if err != nil {
		return nil, err
	}
	out := make([]any, 0, len(chs))
	for _, ch := range chs {
		out = append(out, s.channelOut(ch))
	}
	return omap.Of("channels", out), nil
}

// Create: POST /lark-channels {companyId, name, webhookUrl, contents, schedule, active} -> kênh.
func (s *Service) Create(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	companyID := strings.TrimSpace(jsval.ToString(body.Val("companyId")))
	if !body.Has("companyId") || !reCompanyID.MatchString(companyID) {
		return nil, apperr.BadRequest(msgBadCompany)
	}
	ch := &Channel{CompanyID: companyID, Active: true}
	if a != nil {
		ch.CreatedBy = a.U
	}
	var err error
	if ch.Name, err = cleanName(body.Val("name")); err != nil {
		return nil, err
	}
	hook, _ := body.Val("webhookUrl").(string)
	if ch.WebhookURL, err = s.cleanHook(hook); err != nil {
		return nil, err
	}
	if ch.WebhookURL == "" {
		return nil, apperr.BadRequest(msgNoHook)
	}
	if ch.Contents, err = cleanContents(body.Val("contents")); err != nil {
		return nil, err
	}
	if ch.Schedule, err = cleanSchedule(body.Val("schedule")); err != nil {
		return nil, err
	}
	if body.Has("active") {
		if ch.Active, err = cleanActive(body.Val("active")); err != nil {
			return nil, err
		}
	}
	name, err := s.repo.CompanyName(ctx, companyID)
	if err != nil {
		return nil, err
	}
	if name == "" {
		return nil, apperr.NotFound(msgNoCompany)
	}
	saved, err := s.repo.InsertChannel(ctx, ch)
	if err != nil {
		return nil, err
	}
	if saved == nil {
		return nil, apperr.New("Không lưu được kênh Lark")
	}
	return s.channelOut(saved), nil
}

// Update: PATCH /lark-channels/:id - chỉ sửa khoá có trong thân; webhookUrl bỏ trống / "" = giữ nguyên -> kênh.
func (s *Service) Update(ctx context.Context, id int64, body *omap.Map) (*omap.Map, error) {
	cur, err := s.channel(ctx, id)
	if err != nil {
		return nil, err
	}
	patch := omap.New()
	if body.Has("name") {
		name, err := cleanName(body.Val("name"))
		if err != nil {
			return nil, err
		}
		patch.Set("ten", name)
	}
	if hook, _ := body.Val("webhookUrl").(string); strings.TrimSpace(hook) != "" {
		h, err := s.cleanHook(hook)
		if err != nil {
			return nil, err
		}
		patch.Set("webhook_url", h)
	}
	if body.Has("contents") {
		c, err := cleanContents(body.Val("contents"))
		if err != nil {
			return nil, err
		}
		patch.Set("noi_dung", chAnyList(c))
	}
	if body.Has("schedule") {
		sc, err := cleanSchedule(body.Val("schedule"))
		if err != nil {
			return nil, err
		}
		patch.Set("lich", formatSchedule(sc))
	}
	if body.Has("active") {
		on, err := cleanActive(body.Val("active"))
		if err != nil {
			return nil, err
		}
		patch.Set("active", on)
	}
	if patch.Len() == 0 {
		return s.channelOut(cur), nil
	}
	patch.Set("cap_nhat", omap.ISOTime(s.now()))
	saved, err := s.repo.UpdateChannel(ctx, id, patch)
	if err != nil {
		return nil, err
	}
	if saved == nil {
		return nil, apperr.NotFound(msgNotFound)
	}
	return s.channelOut(saved), nil
}

// Delete: DELETE /lark-channels/:id -> {ok: true}.
func (s *Service) Delete(ctx context.Context, id int64) (*omap.Map, error) {
	if _, err := s.channel(ctx, id); err != nil {
		return nil, err
	}
	if err := s.repo.DeleteChannel(ctx, id); err != nil {
		return nil, err
	}
	return omap.Of("ok", true), nil
}

// Preview: POST /lark-channels/:id/preview - dựng thẻ của khoảng hiện tại (hoặc khoảng tự chọn {from, to} trong body),
// KHÔNG gửi -> {from, to, counts, text, card}.
func (s *Service) Preview(ctx context.Context, id int64, body *omap.Map) (*omap.Map, error) {
	ch, err := s.channel(ctx, id)
	if err != nil {
		return nil, err
	}
	from, to, custom, err := s.customRange(body)
	if err != nil {
		return nil, err
	}
	if !custom {
		from, to = s.window(ch)
	}
	r, err := s.buildReport(ctx, ch, from, to, custom)
	if err != nil {
		return nil, err
	}
	counts := omap.New()
	for _, sec := range r.Sections {
		counts.Set(sec.Key, sec.Count)
	}
	return omap.Of("from", omap.ISOTime(from), "to", omap.ISOTime(to), "counts", counts, "text", r.Text(), "card", r.Card()), nil
}

// SendNow: POST /lark-channels/:id/send - gửi ngay (kể cả kênh đang tắt) -> {ok, sentAt, error}. Gửi lỗi vẫn trả 200
// (ok = false, error = lý do) và ghi vào kênh như lần gửi theo lịch. Có khoảng tự chọn {from, to} trong body: gửi riêng
// lần đó, KHÔNG ghi kết quả vào kênh (lastSentAt / lastStatus giữ nguyên), sentAt = to.
func (s *Service) SendNow(ctx context.Context, id int64, body *omap.Map) (*omap.Map, error) {
	ch, err := s.channel(ctx, id)
	if err != nil {
		return nil, err
	}
	from, to, custom, err := s.customRange(body)
	if err != nil {
		return nil, err
	}
	at := to
	if custom {
		err = s.deliver(ctx, ch, from, to, true)
	} else {
		at, err = s.send(ctx, ch)
	}
	if err != nil {
		return omap.Of("ok", false, "sentAt", nil, "error", jobErrText(ch, err)), nil
	}
	return omap.Of("ok", true, "sentAt", omap.ISOTime(at), "error", ""), nil
}

// sendChannel: dựng thẻ từ lần gửi thành công trước (tối đa 7 ngày) tới bây giờ, gửi lên webhook, ghi kết quả vào kênh.
// Dùng chung cho job theo lịch (job.go) và nút Gửi ngay.
func (s *Service) sendChannel(ctx context.Context, ch *Channel) error {
	_, err := s.send(ctx, ch)
	return err
}

// send: như sendChannel, trả thêm thời điểm gửi (= cuối khoảng báo cáo = last_sent_at mới khi thành công).
func (s *Service) send(ctx context.Context, ch *Channel) (time.Time, error) {
	from, to := s.window(ch)
	err := s.deliver(ctx, ch, from, to, false)
	msg := ""
	if err != nil {
		msg = clip(jobErrText(ch, err))
	}
	if serr := s.repo.SaveSendResult(ctx, ch.ID, err == nil, to, msg); err == nil && serr != nil {
		return to, serr
	}
	return to, err
}

// deliver: dựng thẻ của [from, to) rồi gửi lên webhook của kênh, không ghi gì vào kênh.
func (s *Service) deliver(ctx context.Context, ch *Channel, from, to time.Time, custom bool) error {
	if err := s.validateURL(ch.WebhookURL); err != nil {
		return err
	}
	r, err := s.buildReport(ctx, ch, from, to, custom)
	if err != nil {
		return err
	}
	for _, c := range r.Cards() { // > 5 bảng: 2 thẻ liên tiếp (giới hạn bảng / thẻ của Lark)
		if err := s.postCard(ctx, ch.WebhookURL, c); err != nil {
			return err
		}
	}
	return nil
}

// customRange: khoảng tự chọn {from, to} (ISO 8601 / RFC 3339, có thể kèm múi giờ) trong body của Chạy thử / Gửi ngay.
// Không có from -> custom = false (dùng khoảng theo lần gửi trước). to bỏ trống = bây giờ; to không quá bây giờ + 1 phút,
// from < to, dài tối đa 31 ngày.
func (s *Service) customRange(body *omap.Map) (from, to time.Time, custom bool, err error) {
	if body == nil {
		return from, to, false, nil
	}
	rawFrom, rawTo := body.Val("from"), body.Val("to")
	if blankVal(rawFrom) {
		if !blankVal(rawTo) { // có "đến" mà thiếu "từ": báo lỗi, không lặng lẽ gửi theo lịch (ghi đè lần gửi trước)
			return from, to, false, apperr.BadRequest(msgBadTime)
		}
		return from, to, false, nil
	}
	if from, err = parseTime(rawFrom); err != nil {
		return from, to, false, err
	}
	now := s.now()
	to = now
	if !blankVal(rawTo) {
		if to, err = parseTime(rawTo); err != nil {
			return from, to, false, err
		}
	}
	switch {
	case !from.Before(to):
		return from, to, false, apperr.BadRequest(msgTimeOrder)
	case to.After(now.Add(time.Minute)):
		return from, to, false, apperr.BadRequest(msgTimeFuture)
	case to.Sub(from) > customMaxAge:
		return from, to, false, apperr.BadRequest(msgTimeSpan)
	}
	return from, to, true, nil
}

// blankVal: không gửi, null hoặc chuỗi rỗng.
func blankVal(v any) bool {
	return jsval.IsNullish(v) || (jsval.IsString(v) && jsval.Trim(jsval.AsString(v)) == "")
}

// parseTime: chuỗi RFC 3339 (vd 2026-12-01T08:00:00+07:00, 2026-12-01T01:00:00.000Z) -> giờ UTC; sai -> 400.
func parseTime(v any) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, jsval.Trim(jsval.AsString(v)))
	if err != nil {
		return time.Time{}, apperr.BadRequest(msgBadTime)
	}
	return t.UTC(), nil
}

// window: khoảng báo cáo [lần gửi thành công trước; bây giờ], không quá 7 ngày. Kênh chưa gửi lần nào: 7 ngày gần nhất
// (Chạy thử ngay sau khi tạo kênh đã có nội dung, lần gửi đầu báo cáo cả tuần trước).
func (s *Service) window(ch *Channel) (from, to time.Time) {
	to = s.now()
	from = to.Add(-reportMaxAge)
	if ch.LastSentAt != nil {
		from = *ch.LastSentAt
	}
	if oldest := to.Add(-reportMaxAge); from.Before(oldest) {
		from = oldest
	}
	if from.After(to) {
		from = to
	}
	return from, to
}

func (s *Service) channel(ctx context.Context, id int64) (*Channel, error) {
	if id <= 0 {
		return nil, apperr.BadRequest(msgBadID)
	}
	ch, err := s.repo.GetChannel(ctx, id)
	if err != nil {
		return nil, err
	}
	if ch == nil {
		return nil, apperr.NotFound(msgNotFound)
	}
	return ch, nil
}

// channelOut: kênh trả client - KHÔNG có Webhook URL thật (chỉ webhookMasked).
func (s *Service) channelOut(ch *Channel) *omap.Map {
	var next any
	if ch.Active {
		if t := nextRun(ch.Schedule, s.now()); t != nil {
			next = omap.ISOTime(*t)
		}
	}
	return omap.Of(
		"id", ch.ID,
		"companyId", ch.CompanyID,
		"name", ch.Name,
		"webhookMasked", maskWebhook(ch.WebhookURL),
		"contents", chAnyList(ch.Contents),
		"schedule", formatSchedule(ch.Schedule),
		"active", ch.Active,
		"lastSentAt", isoOrNil(ch.LastSentAt),
		"lastStatus", ch.LastStatus,
		"lastError", ch.LastError,
		"nextRunAt", next,
		"createdAt", omap.ISOTime(ch.CreatedAt),
		"updatedAt", omap.ISOTime(ch.UpdatedAt),
	)
}

func isoOrNil(t *time.Time) any {
	if t == nil {
		return nil
	}
	return omap.ISOTime(*t)
}

// ───────────── Kiểm tra đầu vào ─────────────

func cleanName(v any) (string, error) {
	s, _ := v.(string)
	s = strings.TrimSpace(s)
	if s == "" {
		return "", apperr.BadRequest(msgNoName)
	}
	if utf8.RuneCountInString(s) > maxNameLen {
		return "", apperr.BadRequest(msgLongName)
	}
	return s, nil
}

// cleanHook: "" = không gửi; khác rỗng phải qua validateURL (mặc định validateWebhook).
func (s *Service) cleanHook(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if err := s.validateURL(raw); err != nil {
		return "", apperr.BadRequest(err.Error())
	}
	return raw, nil
}

// cleanContents: mảng khoá con của ContentKeys, ít nhất 1; bỏ trùng, xếp theo thứ tự trên thẻ.
func cleanContents(v any) ([]string, error) {
	arr, ok := v.([]any)
	if !ok {
		return nil, apperr.BadRequest(msgNoContents)
	}
	picked := map[string]bool{}
	for _, e := range arr {
		k, _ := e.(string)
		if _, known := ContentLabel[k]; !known {
			return nil, apperr.BadRequest(msgBadContents + ": " + jsval.ToString(e))
		}
		picked[k] = true
	}
	out := []string{}
	for _, k := range ContentKeys {
		if picked[k] {
			out = append(out, k)
		}
	}
	if len(out) == 0 {
		return nil, apperr.BadRequest(msgNoContents)
	}
	return out, nil
}

func cleanSchedule(v any) ([]Slot, error) {
	sc, err := parseSchedule(v)
	if err != nil {
		var ae *apperr.AppError
		if !apperr.As(err, &ae) {
			err = apperr.BadRequest(err.Error())
		}
		return nil, err
	}
	if len(sc) == 0 {
		return nil, apperr.BadRequest(msgNoSlots)
	}
	return sc, nil
}

func cleanActive(v any) (bool, error) {
	b, ok := v.(bool)
	if !ok {
		return false, apperr.BadRequest(msgBadActive)
	}
	return b, nil
}
