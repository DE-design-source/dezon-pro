package workbench

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

var (
	reDate       = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	rePositiveID = regexp.MustCompile(`^[1-9][0-9]*$`)
)

func rejectUnknownKeys(m *omap.Map, allowed ...string) error {
	if m == nil {
		return nil
	}
	ok := map[string]bool{}
	for _, k := range allowed {
		ok[k] = true
	}
	for _, k := range m.Keys() {
		if !ok[k] {
			return invalidInput("Trường không hợp lệ: " + k)
		}
	}
	return nil
}

func parseTitle(v any) (string, error) {
	s, ok := v.(string)
	if !ok {
		return "", invalidInput("title phải là chuỗi")
	}
	s = strings.TrimSpace(s)
	n := utf8.RuneCountInString(s)
	if n < 1 || n > 300 {
		return "", invalidInput("title phải từ 1 đến 300 ký tự")
	}
	return s, nil
}

func parseNote(v any) (string, error) {
	s, ok := v.(string)
	if !ok {
		return "", invalidInput("note phải là chuỗi")
	}
	if utf8.RuneCountInString(s) > 2000 {
		return "", invalidInput("note tối đa 2000 ký tự")
	}
	return s, nil
}

func parseDueDateValue(v any) (any, error) {
	if v == nil {
		return nil, nil
	}
	s, ok := v.(string)
	if !ok {
		return nil, invalidInput("dueDate phải là ngày YYYY-MM-DD hoặc null")
	}
	if !reDate.MatchString(s) {
		return nil, invalidInput("dueDate phải là ngày hợp lệ YYYY-MM-DD")
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil || t.Year() < 1 || t.Format("2006-01-02") != s {
		return nil, invalidInput("dueDate phải là ngày hợp lệ YYYY-MM-DD")
	}
	return s, nil
}

func parsePriority(v any) (string, error) {
	s, ok := v.(string)
	if !ok || (s != "high" && s != "med" && s != "low") {
		return "", invalidInput("priority phải là high, med hoặc low")
	}
	return s, nil
}

func parseBoolField(v any, name string) (bool, error) {
	b, ok := v.(bool)
	if !ok {
		return false, invalidInput(name + " phải là boolean")
	}
	return b, nil
}

func parseVersionJSON(v any) (int64, error) {
	f, ok := v.(float64)
	if !ok || math.IsNaN(f) || math.IsInf(f, 0) || f != math.Trunc(f) || f < 1 || f > math.MaxInt32 {
		return 0, invalidInput("version phải là số nguyên dương")
	}
	return int64(f), nil
}

func parseVersionQuery(s string) (int64, error) {
	if !rePositiveID.MatchString(s) {
		return 0, invalidInput("version phải là số nguyên dương")
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n > math.MaxInt32 {
		return 0, invalidInput("version phải là số nguyên dương")
	}
	return n, nil
}

func parseID(s string) (string, error) {
	if !rePositiveID.MatchString(s) {
		return "", invalidInput("id phải là số nguyên dương")
	}
	if _, err := strconv.ParseInt(s, 10, 64); err != nil {
		return "", invalidInput("id phải là số nguyên dương")
	}
	return s, nil
}

func parseLimitRaw(s string) (int, error) {
	if s == "" {
		return 25, nil
	}
	if !rePositiveID.MatchString(s) {
		return 0, invalidInput("limit phải từ 1 đến 100")
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 100 {
		return 0, invalidInput("limit phải từ 1 đến 100")
	}
	return n, nil
}

func formatTS(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

func parseTimestamp(v any) (time.Time, bool) {
	if v == nil || jsval.IsUndefined(v) {
		return time.Time{}, false
	}
	s, ok := v.(string)
	if !ok {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func tsOut(v any) any {
	if v == nil || jsval.IsUndefined(v) {
		return nil
	}
	s, ok := v.(string)
	if !ok {
		return v
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return s
	}
	return formatTS(t)
}

func nullableDate(v any) any {
	if v == nil || jsval.IsUndefined(v) {
		return nil
	}
	if s, ok := v.(string); ok && s == "" {
		return nil
	}
	return v
}

func duePtr(v any) *string {
	if v == nil || jsval.IsUndefined(v) {
		return nil
	}
	if s, ok := v.(string); ok {
		if s == "" {
			return nil
		}
		return &s
	}
	return nil
}

func idString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		if !math.IsNaN(x) && !math.IsInf(x, 0) && x == math.Trunc(x) {
			return strconv.FormatInt(int64(x), 10)
		}
		return jsval.NumberToString(x)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	default:
		return jsval.Str(v)
	}
}

func intVal(v any) int64 {
	switch x := v.(type) {
	case int:
		return int64(x)
	case int32:
		return int64(x)
	case int64:
		return x
	case float64:
		return int64(x)
	default:
		return int64(jsval.ToNumber(v))
	}
}

func boolVal(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case float64:
		return x != 0
	default:
		return false
	}
}

func todoOut(row *omap.Map, departments map[string]contracts.WorkbenchDepartment) *omap.Map {
	var doneAt any = nil
	if v := row.Val("xong_luc"); v != nil && !jsval.IsUndefined(v) {
		doneAt = tsOut(v)
	}
	var department any = nil
	if id := departmentIDFromRow(row); id != "" {
		if d, ok := departments[id]; ok && d.ID != "" && d.Name != "" {
			department = omap.Of("id", d.ID, "name", d.Name)
		}
	}
	return omap.Of(
		"id", idString(row.Val("id")),
		"title", jsval.Str(row.Val("tieu_de")),
		"note", jsval.StrOr(row.Val("ghi_chu"), ""),
		"dueDate", nullableDate(row.Val("ngay_den_han")),
		"priority", jsval.StrOr(row.Val("uu_tien"), "med"),
		"done", boolVal(row.Val("da_xong")),
		"doneAt", doneAt,
		"version", intVal(row.Val("phien_ban")),
		"createdAt", tsOut(row.Val("ngay_tao")),
		"updatedAt", tsOut(row.Val("cap_nhat")),
		"department", department,
	)
}
