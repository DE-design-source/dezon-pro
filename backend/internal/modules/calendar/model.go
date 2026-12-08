package calendar

import (
	"regexp"
	"sort"
	"strings"
	"time"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Module / Tab: khoá phân quyền của trang Lịch (backend/internal/modules/access/catalog.json).
const (
	Module = "lich"
	Tab    = "main"
)

const (
	tblEvent = "lich_su_kien"   // calendar_events (thuộc công ty)
	tblGuest = "lich_khach_moi" // calendar_event_guests (bảng con, công ty qua dòng cha)

	maxRangeDays = 62
	maxTitle     = 300
	maxDesc      = 5000
	maxRoom      = 200
	maxGuests    = 100
	maxBusyUsers = 20
	maxFiles     = 20
	maxFileName  = 200
	maxFileURL   = 1000
	maxMeetURL   = 1000
	dayFmt       = "2006-01-02"
)

var (
	calendars  = set("me", "qs", "finance", "project", "hr")
	recurs     = set("none", "daily", "weekly", "monthly")
	meets      = set("none", "google", "lark")
	guestPerms = set("invite", "see_guests", "view_only")
	responses  = set("pending", "yes", "no", "maybe")

	reHHMM  = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
	reColor = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
	// link họp người dùng dán: http(s)://host..., không khoảng trắng / ký tự điều khiển
	reMeetURL = regexp.MustCompile(`^https?://[^\s/?#]+[^\s]*$`)
	reUUID    = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

func set(xs ...string) map[string]bool {
	m := map[string]bool{}
	for _, x := range xs {
		m[x] = true
	}
	return m
}

// parseDay: "YYYY-MM-DD" hợp lệ -> ngày (UTC 0 giờ).
func parseDay(s string) (time.Time, bool) {
	if len(s) != 10 {
		return time.Time{}, false
	}
	t, err := time.Parse(dayFmt, s)
	return t, err == nil
}

// dayRange: kiểm khoảng [from, to] (to >= from, tối đa 62 ngày tính cả hai đầu).
func dayRange(from, to string) (time.Time, time.Time, error) {
	f, ok1 := parseDay(from)
	t, ok2 := parseDay(to)
	if !ok1 || !ok2 || t.Before(f) || int(t.Sub(f).Hours()/24)+1 > maxRangeDays {
		return time.Time{}, time.Time{}, apperr.BadRequest("Khoảng ngày không hợp lệ")
	}
	return f, t, nil
}

// occurrences: các ngày (YYYY-MM-DD) của sự kiện bắt đầu ngày d0, lặp theo recur, nằm trong [from, to].
// monthly: cùng số ngày mỗi tháng, tháng không có ngày đó thì bỏ.
func occurrences(d0 time.Time, recur string, from, to time.Time) []string {
	out := []string{}
	if d0.After(to) {
		return out
	}
	switch recur {
	case "daily":
		d := d0
		if d.Before(from) {
			d = from
		}
		for ; !d.After(to); d = d.AddDate(0, 0, 1) {
			out = append(out, d.Format(dayFmt))
		}
	case "weekly":
		d := d0
		if d.Before(from) {
			weeks := int(from.Sub(d0).Hours()/24) / 7
			d = d0.AddDate(0, 0, weeks*7)
			if d.Before(from) {
				d = d.AddDate(0, 0, 7)
			}
		}
		for ; !d.After(to); d = d.AddDate(0, 0, 7) {
			out = append(out, d.Format(dayFmt))
		}
	case "monthly":
		y, m := from.Year(), from.Month()
		if d0.After(from) {
			y, m = d0.Year(), d0.Month()
		}
		for {
			d := time.Date(y, m, d0.Day(), 0, 0, 0, 0, time.UTC)
			first := time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
			if first.After(to) {
				break
			}
			if d.Day() == d0.Day() && !d.Before(from) && !d.After(to) && !d.Before(d0) {
				out = append(out, d.Format(dayFmt))
			}
			m++
			if m > 12 {
				m, y = 1, y+1
			}
		}
	default:
		if !d0.Before(from) {
			out = append(out, d0.Format(dayFmt))
		}
	}
	return out
}

// str: chuỗi của khoá k trong body, bỏ khoảng trắng đầu cuối.
func str(b *omap.Map, k string) string { return jsval.Trim(jsval.Str(b.Val(k))) }

// boolOf: m[k] chỉ nhận true / false của JSON (thiếu = false).
func boolOf(m *omap.Map, k string) (bool, error) {
	v, ok := m.Get(k)
	if !ok || jsval.IsNullish(v) {
		return false, nil
	}
	b, ok := v.(bool)
	if !ok {
		return false, apperr.BadRequest("Giá trị " + k + " chỉ nhận true / false")
	}
	return b, nil
}

func runeLen(s string) int { return len([]rune(s)) }

// sameVersion: version client gửi (= updatedAt đã đọc) có khớp cap_nhat đang lưu không; so theo thời điểm, không theo cách viết.
func sameVersion(client, cur string) bool {
	if client == cur {
		return true
	}
	a, e1 := time.Parse(time.RFC3339Nano, client)
	b, e2 := time.Parse(time.RFC3339Nano, cur)
	if e1 != nil || e2 != nil {
		return strings.TrimSpace(client) == strings.TrimSpace(cur)
	}
	return a.Equal(b)
}

func lower(s string) string { return strings.ToLower(jsval.Trim(s)) }

// eventObj: object sự kiện trả ra client (thứ tự khoá cố định, xem API.md). occ = ngày của lần đang hiện.
// Khách không phải người tạo, quyền khách view_only: chỉ thấy dòng của chính mình trong guests.
func eventObj(a *actor.Actor, r *omap.Map, guests []*omap.Map, occ string, canEdit bool) *omap.Map {
	uid := ""
	if a != nil {
		uid = jsval.Str(a.UID)
	}
	creator := jsval.Str(r.Val("nguoi_tao"))
	mine := uid != "" && creator == uid
	perm := jsval.Str(r.Val("quyen_khach"))
	gs := make([]any, 0, len(guests))
	myResp := ""
	for _, g := range guests {
		gu := jsval.Str(g.Val("tai_khoan_id"))
		if gu != "" && gu == uid {
			myResp = jsval.Str(g.Val("tra_loi"))
		} else if !mine && perm == "view_only" {
			continue
		}
		var userID any
		if gu != "" {
			userID = gu
		}
		gs = append(gs, omap.Of("userId", userID, "name", jsval.Str(g.Val("ten")), "email", jsval.Str(g.Val("email")),
			"external", g.Val("ben_ngoai") == true, "response", jsval.Str(g.Val("tra_loi"))))
	}
	return omap.Of("id", r.Val("id"), "source", "calendar", "occurrence", occ, "date", jsval.Str(r.Val("ngay")),
		"title", jsval.Str(r.Val("tieu_de")), "description", jsval.Str(r.Val("mo_ta")),
		"start", jsval.Str(r.Val("gio_bat_dau")), "end", jsval.Str(r.Val("gio_ket_thuc")), "allDay", r.Val("ca_ngay") == true,
		"color", jsval.Str(r.Val("mau")), "calendar", jsval.Str(r.Val("lich")), "recur", jsval.Str(r.Val("lap_lai")),
		"meet", jsval.Str(r.Val("hop_video")), "meetUrl", jsval.Str(r.Val("link_hop")), "room", jsval.Str(r.Val("phong")),
		"guestPerm", perm, "guests", gs, "createdBy", creator, "createdByName", jsval.Str(r.Val("ten_nguoi_tao")),
		"mine", mine, "canEdit", mine && canEdit, "myResponse", myResp, "updatedAt", jsval.Str(r.Val("cap_nhat")),
		"leadId", nil, "leadName", "", "place", "", "status", "", "attachments", filesOut(r.Val("tep_dinh_kem")))
}

// filesOut: tệp đính kèm đang lưu (jsonb) -> mảng {name, url, size} trả ra client; phần tử hỏng thì bỏ.
func filesOut(v any) []any {
	arr, _ := v.([]any)
	out := make([]any, 0, len(arr))
	for _, x := range arr {
		m, ok := x.(*omap.Map)
		if !ok || m == nil {
			continue
		}
		var size any
		if n, ok := m.Val("size").(float64); ok {
			size = n
		}
		out = append(out, omap.Of("name", jsval.Str(m.Val("name")), "url", jsval.Str(m.Val("url")), "size", size))
	}
	return out
}

// salesObj: lịch hẹn Kinh doanh (phần tử của contracts.CalendarAppointmentSource) -> object sự kiện, chỉ xem.
// Có giờ bắt đầu mà thiếu / sai giờ kết thúc: kết thúc = bắt đầu + 1 giờ (tối đa 24:00).
func salesObj(ap *omap.Map) *omap.Map {
	date := jsval.Str(ap.Val("date"))
	start, end := jsval.Str(ap.Val("start")), jsval.Str(ap.Val("end"))
	if !reHHMM.MatchString(start) {
		start, end = "", ""
	} else if end != "24:00" && (!reHHMM.MatchString(end) || end <= start) {
		end = plusHour(start)
	}
	var leadID any
	if v := ap.Val("leadId"); !jsval.IsNullish(v) {
		leadID = v
	}
	return omap.Of("id", "sales-"+jsval.Str(ap.Val("id")), "source", "sales", "occurrence", date, "date", date,
		"title", jsval.Str(ap.Val("title")), "description", jsval.Str(ap.Val("goal")),
		"start", start, "end", end, "allDay", start == "",
		"color", "", "calendar", "sales", "recur", "none",
		"meet", "none", "meetUrl", "", "room", "",
		"guestPerm", "view_only", "guests", []any{}, "createdBy", "", "createdByName", jsval.Str(ap.Val("by")),
		"mine", false, "canEdit", false, "myResponse", "", "updatedAt", "",
		"leadId", leadID, "leadName", jsval.Str(ap.Val("leadName")), "place", jsval.Str(ap.Val("place")), "status", jsval.Str(ap.Val("status")),
		"attachments", []any{})
}

func plusHour(hm string) string {
	t, err := time.Parse("15:04", hm)
	if err != nil || hm >= "23:00" {
		return "24:00"
	}
	return t.Add(time.Hour).Format("15:04")
}

// sortEvents: theo ngày của lần hiện, giờ bắt đầu (cả ngày trước), rồi id.
func sortEvents(list []*omap.Map) {
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if x, y := jsval.Str(a.Val("occurrence")), jsval.Str(b.Val("occurrence")); x != y {
			return x < y
		}
		if x, y := jsval.Str(a.Val("start")), jsval.Str(b.Val("start")); x != y {
			return x < y
		}
		return jsval.Str(a.Val("id")) < jsval.Str(b.Val("id"))
	})
}
