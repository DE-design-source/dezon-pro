package requests

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

var (
	reDate      = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	reTime      = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
	reMoney     = regexp.MustCompile(`^[1-9][0-9]{0,17}$`)
	reDecimalID = regexp.MustCompile(`^[1-9][0-9]{0,18}$`)
	reUUID      = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	reUUIDv4    = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
)

const (
	maxReasonRunes   = 2000
	maxTextRunes     = 300
	maxQtyRunes      = 100
	maxStepLabel     = 100
	maxPolicySteps   = 10
	maxApproversStep = 50
)

var equipmentKinds = map[string]bool{
	"Laptop": true, "Màn hình": true, "Điện thoại": true,
	"Đồ bảo hộ lao động": true, "Dụng cụ thi công": true, "Khác": true,
}

var allowedFields = map[string]map[string]bool{
	TypeAttendanceExplain: {"from": true, "start": true, "end": true},
	TypeBusinessTrip:      {"place": true, "from": true, "to": true, "amount": true},
	TypeAdvance:           {"from": true, "amount": true},
	TypeReimbursement:     {"from": true, "amount": true, "advanceRefId": true},
	TypePaymentRequest:    {"payee": true, "amount": true, "from": true},
	TypePurchaseRequest:   {"item": true, "qty": true, "amount": true, "from": true},
	TypeEquipmentRequest:  {"kind": true, "item": true, "from": true},
	TypeResignation:       {"leaveDate": true, "handoverNote": true},
}

type submissionInput struct {
	Type           string
	Fields         *omap.Map
	Reason         string
	IdempotencyKey string
	Fingerprint    string
	Title          string
	Steps          []policyStep
	HasSteps       bool
}

type policyStep struct {
	Label       string
	ApproverIDs []string
}

type policyInput struct {
	Enabled bool
	Steps   []policyStep
	Version int64
}

func rejectUnknown(m *omap.Map, allowed ...string) error {
	if m == nil {
		return nil
	}
	ok := make(map[string]bool, len(allowed))
	for _, k := range allowed {
		ok[k] = true
	}
	for _, k := range m.Keys() {
		if !ok[k] {
			return badInput("Trường không hợp lệ: " + k)
		}
	}
	return nil
}

func validDate(s string) bool {
	if !reDate.MatchString(s) {
		return false
	}
	t, err := time.Parse("2006-01-02", s)
	return err == nil && t.Year() >= 1 && t.Year() <= 9999 && t.Format("2006-01-02") == s
}

func validTime(s string) bool { return reTime.MatchString(s) }

func validMoney(s string) bool { return reMoney.MatchString(s) }

func parseUUID(v any) (string, error) {
	s, ok := v.(string)
	if !ok {
		return "", badInput("UUID người duyệt không hợp lệ")
	}
	s = strings.ToLower(strings.TrimSpace(s))
	if !reUUID.MatchString(s) {
		return "", badInput("UUID người duyệt không hợp lệ")
	}
	return s, nil
}

func parseUUIDv4(v any) (string, error) {
	s, ok := v.(string)
	if !ok {
		return "", badInput("idempotencyKey phải là UUID v4")
	}
	s = strings.ToLower(strings.TrimSpace(s))
	if !reUUIDv4.MatchString(s) {
		return "", badInput("idempotencyKey phải là UUID v4")
	}
	return s, nil
}

func parseIntJSON(v any, min, max int64, name string) (int64, error) {
	f, ok := v.(float64)
	if !ok || math.IsNaN(f) || math.IsInf(f, 0) || f != math.Trunc(f) || f < float64(min) || f > float64(max) {
		return 0, badInput(name + " không hợp lệ")
	}
	return int64(f), nil
}

func badControl(r rune, multiline bool) bool {
	if multiline && (r == '\n' || r == '\r' || r == '\t') {
		return false
	}
	return unicode.IsControl(r)
}

func cleanText(v any, name string, required, multiline bool, maxRunes int) (any, error) {
	if jsval.IsNullish(v) {
		if required {
			return nil, badInput("Thiếu " + name)
		}
		return nil, nil
	}
	s, ok := v.(string)
	if !ok {
		return nil, badInput(name + " phải là chuỗi")
	}
	s = strings.TrimSpace(s)
	if !utf8.ValidString(s) {
		return nil, badInput(name + " không đúng UTF-8")
	}
	for _, r := range s {
		if badControl(r, multiline) {
			return nil, badInput(name + " chứa ký tự không hợp lệ")
		}
	}
	n := utf8.RuneCountInString(s)
	if n > maxRunes {
		return nil, badInput(name + " tối đa " + strconv.Itoa(maxRunes) + " ký tự")
	}
	if required && n == 0 {
		return nil, badInput("Thiếu " + name)
	}
	if !required && n == 0 {
		return nil, nil
	}
	return s, nil
}

func parseDateField(fields *omap.Map, key string, required bool) (any, error) {
	v := fields.Val(key)
	if jsval.IsNullish(v) {
		if required {
			return nil, badInput("Thiếu " + key)
		}
		return nil, nil
	}
	s, ok := v.(string)
	if !ok || !validDate(s) {
		return nil, badInput(key + " phải là ngày hợp lệ YYYY-MM-DD")
	}
	return s, nil
}

func parseTimeField(fields *omap.Map, key string) (any, error) {
	v := fields.Val(key)
	if jsval.IsNullish(v) {
		return nil, nil
	}
	s, ok := v.(string)
	if !ok || !validTime(s) {
		return nil, badInput(key + " phải là giờ hợp lệ HH:MM")
	}
	return s, nil
}

func parseMoneyField(fields *omap.Map, key string, required bool) (any, error) {
	v := fields.Val(key)
	if jsval.IsNullish(v) {
		if required {
			return nil, badInput("Thiếu " + key)
		}
		return nil, nil
	}
	s, ok := v.(string)
	if !ok {
		return nil, badInput(key + " phải là chuỗi số tiền VND nguyên dương")
	}
	if !validMoney(s) {
		return nil, badInput(key + " phải là chuỗi số tiền VND nguyên dương, tối đa 18 chữ số")
	}
	return s, nil
}

func parseReason(body *omap.Map, required bool) (string, error) {
	v, ok := body.Get("reason")
	if !ok {
		v = nil
	}
	if jsval.IsNullish(v) {
		if required {
			return "", badInput("Thiếu reason")
		}
		return "", nil
	}
	s, ok := v.(string)
	if !ok {
		return "", badInput("reason phải là chuỗi")
	}
	s = strings.TrimSpace(s)
	if err := validateText(s, "reason", true); err != nil {
		return "", err
	}
	if required && s == "" {
		return "", badInput("Thiếu reason")
	}
	return s, nil
}

func validateText(s, name string, multiline bool) error {
	if !utf8.ValidString(s) {
		return badInput(name + " không đúng UTF-8")
	}
	for _, r := range s {
		if badControl(r, multiline) {
			return badInput(name + " chứa ký tự không hợp lệ")
		}
	}
	if utf8.RuneCountInString(s) > maxReasonRunes {
		return badInput(name + " tối đa 2000 ký tự")
	}
	return nil
}

func parseSubmitBody(body *omap.Map) (*submissionInput, error) {
	if body == nil {
		return nil, badInput("Thân yêu cầu phải là object")
	}
	if err := rejectUnknown(body, "type", "fields", "reason", "idempotencyKey", "steps"); err != nil {
		return nil, err
	}
	tv, ok := body.Get("type")
	if !ok {
		return nil, badInput("Thiếu type")
	}
	typ, ok := tv.(string)
	if !ok || typeByKey[typ].Key == "" {
		return nil, badInput("Loại đơn không hợp lệ")
	}
	kv, ok := body.Get("idempotencyKey")
	if !ok {
		return nil, missingKey()
	}
	key, err := parseUUIDv4(kv)
	if err != nil {
		if ks, ok := kv.(string); ok && strings.TrimSpace(ks) == "" {
			return nil, missingKey()
		}
		return nil, err
	}
	fv, ok := body.Get("fields")
	if !ok || fv == nil {
		return nil, badInput("Thiếu fields")
	}
	fields, ok := fv.(*omap.Map)
	if !ok {
		return nil, badInput("fields phải là object")
	}
	for _, k := range fields.Keys() {
		if !allowedFields[typ][k] {
			return nil, badInput("Trường không hợp lệ trong fields: " + k)
		}
	}
	reasonRequired := typ != TypeResignation
	reason, err := parseReason(body, reasonRequired)
	if err != nil {
		return nil, err
	}
	var steps []policyStep
	hasSteps := false
	if sv, ok := body.Get("steps"); ok {
		hasSteps = true
		steps, err = parseStepsValue(sv, false)
		if err != nil {
			return nil, err
		}
		if len(steps) == 0 {
			return nil, badInput("Cần ít nhất một bước duyệt")
		}
	}
	out := omap.New()
	switch typ {
	case TypeAttendanceExplain:
		from, e := parseDateField(fields, "from", true)
		if e != nil {
			return nil, e
		}
		start, e := parseTimeField(fields, "start")
		if e != nil {
			return nil, e
		}
		end, e := parseTimeField(fields, "end")
		if e != nil {
			return nil, e
		}
		if start == nil && end == nil {
			return nil, badInput("Cần ít nhất start hoặc end")
		}
		if start != nil && end != nil && end.(string) <= start.(string) {
			return nil, badInput("end phải sau start")
		}
		out.Set("from", from).Set("start", start).Set("end", end)
	case TypeBusinessTrip:
		place, e := cleanText(fields.Val("place"), "place", true, false, maxTextRunes)
		if e != nil {
			return nil, e
		}
		from, e := parseDateField(fields, "from", true)
		if e != nil {
			return nil, e
		}
		to, e := parseDateField(fields, "to", true)
		if e != nil {
			return nil, e
		}
		if to.(string) < from.(string) {
			return nil, badInput("to phải lớn hơn hoặc bằng from")
		}
		amount, e := parseMoneyField(fields, "amount", false)
		if e != nil {
			return nil, e
		}
		out.Set("place", place).Set("from", from).Set("to", to).Set("amount", amount)
	case TypeAdvance:
		from, e := parseDateField(fields, "from", true)
		if e != nil {
			return nil, e
		}
		amount, e := parseMoneyField(fields, "amount", true)
		if e != nil {
			return nil, e
		}
		out.Set("from", from).Set("amount", amount)
	case TypeReimbursement:
		from, e := parseDateField(fields, "from", true)
		if e != nil {
			return nil, e
		}
		amount, e := parseMoneyField(fields, "amount", true)
		if e != nil {
			return nil, e
		}
		var ref any
		if rv := fields.Val("advanceRefId"); !jsval.IsNullish(rv) {
			rs, ok := rv.(string)
			if !ok || !reDecimalID.MatchString(rs) {
				return nil, badInput("advanceRefId phải là mã phiếu tạm ứng hợp lệ")
			}
			if _, err := strconv.ParseInt(rs, 10, 64); err != nil {
				return nil, badInput("advanceRefId phải là mã phiếu tạm ứng hợp lệ")
			}
			ref = rs
		}
		out.Set("from", from).Set("amount", amount).Set("advanceRefId", ref)
	case TypePaymentRequest:
		payee, e := cleanText(fields.Val("payee"), "payee", true, false, maxTextRunes)
		if e != nil {
			return nil, e
		}
		amount, e := parseMoneyField(fields, "amount", true)
		if e != nil {
			return nil, e
		}
		from, e := parseDateField(fields, "from", true)
		if e != nil {
			return nil, e
		}
		out.Set("payee", payee).Set("amount", amount).Set("from", from)
	case TypePurchaseRequest:
		item, e := cleanText(fields.Val("item"), "item", true, false, maxTextRunes)
		if e != nil {
			return nil, e
		}
		qty, e := cleanText(fields.Val("qty"), "qty", true, false, maxQtyRunes)
		if e != nil {
			return nil, e
		}
		amount, e := parseMoneyField(fields, "amount", false)
		if e != nil {
			return nil, e
		}
		from, e := parseDateField(fields, "from", true)
		if e != nil {
			return nil, e
		}
		out.Set("item", item).Set("qty", qty).Set("amount", amount).Set("from", from)
	case TypeEquipmentRequest:
		kv, ok := fields.Val("kind").(string)
		kv = strings.TrimSpace(kv)
		if !ok || !equipmentKinds[kv] {
			return nil, badInput("kind không hợp lệ")
		}
		item, e := cleanText(fields.Val("item"), "item", true, false, maxTextRunes)
		if e != nil {
			return nil, e
		}
		from, e := parseDateField(fields, "from", true)
		if e != nil {
			return nil, e
		}
		out.Set("kind", kv).Set("item", item).Set("from", from)
	case TypeResignation:
		leaveDate, e := parseDateField(fields, "leaveDate", true)
		if e != nil {
			return nil, e
		}
		handover, e := cleanText(fields.Val("handoverNote"), "handoverNote", false, true, maxReasonRunes)
		if e != nil {
			return nil, e
		}
		out.Set("leaveDate", leaveDate).Set("handoverNote", handover)
	}
	fp := fingerprintInput(typ, out, reason, steps, hasSteps)
	return &submissionInput{Type: typ, Fields: out, Reason: reason, IdempotencyKey: key, Fingerprint: fp, Title: titleFor(typ, out), Steps: steps, HasSteps: hasSteps}, nil
}

func fingerprintInput(typ string, fields *omap.Map, reason string, steps []policyStep, hasSteps bool) string {
	payload := omap.Of("type", typ, "fields", fields, "reason", reason)
	prefix := "qspro-request-submit-v1\x00"
	if hasSteps {
		payload.Set("steps", policyStepsToJSON(steps))
		prefix = "qspro-request-submit-v2\x00"
	}
	b, _ := omap.MarshalString(payload)
	sum := sha256.Sum256(append([]byte(prefix), []byte(b)...))
	return hex.EncodeToString(sum[:])
}

func groupThousands(s string) string {
	n := len(s)
	if n <= 3 {
		return s
	}
	var b strings.Builder
	first := n % 3
	if first == 0 {
		first = 3
	}
	b.WriteString(s[:first])
	for i := first; i < n; i += 3 {
		b.WriteByte('.')
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

func trimRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}

func titleFor(typ string, f *omap.Map) string {
	amt := func() string {
		if v, ok := f.Val("amount").(string); ok {
			return groupThousands(v) + " đ"
		}
		return ""
	}
	var s string
	switch typ {
	case TypeAttendanceExplain:
		s = "Giải trình chấm công — " + jsvalString(f.Val("from"))
	case TypeBusinessTrip:
		s = "Đi công tác — " + jsvalString(f.Val("place")) + " (" + jsvalString(f.Val("from")) + " → " + jsvalString(f.Val("to")) + ")"
	case TypeAdvance:
		s = "Tạm ứng — " + amt()
	case TypeReimbursement:
		s = "Hoàn ứng — " + amt()
	case TypePaymentRequest:
		s = "Đề nghị thanh toán — " + jsvalString(f.Val("payee")) + " — " + amt()
	case TypePurchaseRequest:
		s = "Đề xuất mua sắm — " + jsvalString(f.Val("item")) + " (" + jsvalString(f.Val("qty")) + ")"
	case TypeEquipmentRequest:
		s = "Cấp phát thiết bị — " + jsvalString(f.Val("kind")) + " — " + jsvalString(f.Val("item"))
	case TypeResignation:
		s = "Đề nghị thôi việc — " + jsvalString(f.Val("leaveDate"))
	default:
		s = typeLabel(typ)
	}
	return trimRunes(s, 500)
}

func parsePolicyBody(body *omap.Map) (*policyInput, error) {
	if body == nil {
		return nil, badInput("Thân yêu cầu phải là object")
	}
	if err := rejectUnknown(body, "enabled", "steps", "version"); err != nil {
		return nil, err
	}
	ev, ok := body.Get("enabled")
	if !ok {
		return nil, badInput("Thiếu enabled")
	}
	enabled, ok := ev.(bool)
	if !ok {
		return nil, badInput("enabled phải là boolean")
	}
	vv, ok := body.Get("version")
	if !ok {
		return nil, badInput("Thiếu version")
	}
	version, err := parseIntJSON(vv, 0, math.MaxInt32, "version")
	if err != nil {
		return nil, err
	}
	sv, ok := body.Get("steps")
	if !ok {
		return nil, badInput("Thiếu steps")
	}
	steps, err := parseStepsValue(sv, false)
	if err != nil {
		return nil, err
	}
	if enabled && len(steps) == 0 {
		return nil, badInput("Loại đang bật phải có ít nhất một bước duyệt")
	}
	return &policyInput{Enabled: enabled, Steps: steps, Version: version}, nil
}

func parseStepsValue(v any, fromDB bool) ([]policyStep, error) {
	if jsval.IsNullish(v) {
		return nil, badInput("steps phải là mảng")
	}
	arr, ok := v.([]any)
	if !ok {
		return nil, badInput("steps phải là mảng")
	}
	if len(arr) > maxPolicySteps {
		return nil, badInput("Tối đa " + strconv.Itoa(maxPolicySteps) + " bước duyệt")
	}
	out := make([]policyStep, 0, len(arr))
	for _, x := range arr {
		m, ok := x.(*omap.Map)
		if !ok {
			return nil, badInput("Bước duyệt không hợp lệ")
		}
		if !fromDB {
			if err := rejectUnknown(m, "label", "approverIds"); err != nil {
				return nil, err
			}
		}
		label, err := cleanText(m.Val("label"), "label", true, false, maxStepLabel)
		if err != nil {
			return nil, err
		}
		idsVal := m.Val("approverIds")
		idsArr, ok := idsVal.([]any)
		if !ok || len(idsArr) == 0 {
			return nil, badInput("Mỗi bước phải có ít nhất một người duyệt")
		}
		if len(idsArr) > maxApproversStep {
			return nil, badInput("Mỗi bước tối đa " + strconv.Itoa(maxApproversStep) + " người duyệt")
		}
		seen := map[string]bool{}
		ids := make([]string, 0, len(idsArr))
		for _, idv := range idsArr {
			id, err := parseUUID(idv)
			if err != nil {
				return nil, err
			}
			if seen[id] {
				return nil, badInput("Người duyệt bị trùng trong một bước")
			}
			seen[id] = true
			ids = append(ids, id)
		}
		out = append(out, policyStep{Label: label.(string), ApproverIDs: ids})
	}
	return out, nil
}

func policyStepsToJSON(steps []policyStep) []any {
	out := make([]any, len(steps))
	for i, st := range steps {
		ids := make([]any, len(st.ApproverIDs))
		for j, id := range st.ApproverIDs {
			ids[j] = id
		}
		out[i] = omap.Of("label", st.Label, "approverIds", ids)
	}
	return out
}

func policyStepsFromRow(row *omap.Map) ([]policyStep, error) {
	if row == nil {
		return nil, nil
	}
	return parseStepsValue(row.Val("cac_buoc"), true)
}
