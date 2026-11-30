package larkreport

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"time"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// vnZone: giờ Việt Nam (UTC+7, không có giờ mùa hè) - lịch gửi luôn tính theo múi này.
var vnZone = time.FixedZone("ICT", 7*3600)

// slotKeyLayout: khoá 1 buổi đã gửi (cột last_slot), giờ VN, vd "2026-11-30 09:00".
const slotKeyLayout = "2006-01-02 15:04"

// dueWindow: quá hạn bao lâu vẫn gửi bù (server tắt / job trễ); trễ hơn thì bỏ buổi đó.
const dueWindow = 2 * time.Hour

var reSlotTime = regexp.MustCompile(`^(\d{1,2}):(\d{1,2})$`)

// slotHM đọc "H:MM" / "HH:MM" -> giờ, phút; sai dạng hoặc ngoài 00:00-23:59 -> ok = false.
func slotHM(s string) (h, m int, ok bool) {
	g := reSlotTime.FindStringSubmatch(jsval.Trim(s))
	if g == nil {
		return 0, 0, false
	}
	h, _ = strconv.Atoi(g[1])
	m, _ = strconv.Atoi(g[2])
	if h > 23 || m > 59 {
		return 0, 0, false
	}
	return h, m, true
}

func badSchedule(format string, a ...any) error {
	return apperr.BadRequest("Lịch gửi không hợp lệ: " + fmt.Sprintf(format, a...))
}

// parseSchedule đọc lịch gửi từ thân JSON: mảng {dow: 1..7 (1 = Thứ 2 ... 7 = Chủ nhật), time: "HH:MM"}.
// Phần tử là *omap.Map (middleware.BodyMap) hoặc map[string]any; dow nhận số hoặc chuỗi số nguyên.
// Giờ được chuẩn hoá "9:5" -> "09:05"; bỏ buổi trùng, sắp theo (dow, time); quá maxSlots buổi -> lỗi.
// nil / undefined -> lịch rỗng (nơi gọi tự quyết có cho phép kênh không có buổi nào hay không).
func parseSchedule(v any) ([]Slot, error) {
	if v == nil || jsval.IsUndefined(v) {
		return []Slot{}, nil
	}
	arr, ok := v.([]any)
	if !ok {
		return nil, badSchedule("cần danh sách buổi gửi")
	}
	seen := map[Slot]bool{}
	out := []Slot{}
	for i, e := range arr {
		var dowV, timeV any
		switch m := e.(type) {
		case *omap.Map:
			if m == nil {
				return nil, badSchedule("buổi %d trống", i+1)
			}
			dowV, timeV = m.Val("dow"), m.Val("time")
		case map[string]any:
			dowV, timeV = m["dow"], m["time"]
		default:
			return nil, badSchedule("buổi %d phải có dạng {dow, time}", i+1)
		}
		dow, ok := slotDow(dowV)
		if !ok {
			return nil, badSchedule("buổi %d có thứ trong tuần sai (1 = Thứ 2 ... 7 = Chủ nhật)", i+1)
		}
		ts, _ := timeV.(string)
		h, mm, ok := slotHM(ts)
		if !ok {
			return nil, badSchedule("buổi %d có giờ sai (cần HH:MM, 00:00 - 23:59)", i+1)
		}
		sl := Slot{Dow: dow, Time: fmt.Sprintf("%02d:%02d", h, mm)}
		if seen[sl] {
			continue
		}
		seen[sl] = true
		out = append(out, sl)
	}
	if len(out) > maxSlots {
		return nil, badSchedule("Tối đa %d buổi / tuần", maxSlots)
	}
	sortSlots(out)
	return out, nil
}

// slotDow: số nguyên 1..7 (number hoặc chuỗi số).
func slotDow(v any) (int, bool) {
	var f float64
	switch x := v.(type) {
	case string:
		n, err := strconv.Atoi(jsval.Trim(x))
		if err != nil {
			return 0, false
		}
		f = float64(n)
	default:
		if !jsval.IsNumber(v) {
			return 0, false
		}
		f = jsval.ToNumber(v)
	}
	if f != float64(int(f)) || f < 1 || f > 7 {
		return 0, false
	}
	return int(f), true
}

func sortSlots(s []Slot) {
	sort.Slice(s, func(i, j int) bool {
		if s[i].Dow != s[j].Dow {
			return s[i].Dow < s[j].Dow
		}
		return s[i].Time < s[j].Time
	})
}

// formatSchedule: lịch ra JSON client, mảng *omap.Map {dow, time} (dow là float64 theo JS value model).
func formatSchedule(s []Slot) []any {
	out := make([]any, 0, len(s))
	for _, sl := range s {
		out = append(out, omap.Of("dow", float64(sl.Dow), "time", sl.Time))
	}
	return out
}

// vnDow: thứ trong tuần theo quy ước của Slot (Thứ 2 = 1 ... Chủ nhật = 7); time.Weekday có Sunday = 0.
func vnDow(t time.Time) int { return (int(t.Weekday())+6)%7 + 1 }

// weekStartVN: 00:00 Thứ 2 (giờ VN) của tuần chứa t.
func weekStartVN(t time.Time) time.Time {
	v := t.In(vnZone)
	return time.Date(v.Year(), v.Month(), v.Day()-(vnDow(v)-1), 0, 0, 0, 0, vnZone)
}

// slotInstant: thời điểm của buổi sl trong tuần bắt đầu từ weekStart (00:00 Thứ 2 giờ VN), múi vnZone.
// Giờ của slot sai dạng -> zero time (bỏ qua).
func slotInstant(weekStart time.Time, sl Slot) time.Time {
	h, m, ok := slotHM(sl.Time)
	if !ok || sl.Dow < 1 || sl.Dow > 7 {
		return time.Time{}
	}
	w := weekStart.In(vnZone)
	return time.Date(w.Year(), w.Month(), w.Day()+sl.Dow-1, h, m, 0, 0, vnZone)
}

// nextRun: buổi gửi kế tiếp SAU now (đúng bằng now không tính), múi vnZone; lịch rỗng / toàn buổi sai -> nil.
func nextRun(sched []Slot, now time.Time) *time.Time {
	var best time.Time
	ws := weekStartVN(now)
	for _, week := range []time.Time{ws, ws.AddDate(0, 0, 7)} {
		for _, sl := range sched {
			at := slotInstant(week, sl)
			if at.IsZero() || !at.After(now) {
				continue
			}
			if best.IsZero() || at.Before(best) {
				best = at
			}
		}
	}
	if best.IsZero() {
		return nil
	}
	return &best
}

// dueSlot: buổi gần nhất <= now. ok khi buổi đó chưa gửi (khoá khác lastSlot), trễ không quá dueWindow
// và không trước lúc tạo kênh (kênh mới tạo không gửi bù buổi đã qua). key = giờ VN dạng slotKeyLayout.
func dueSlot(sched []Slot, now time.Time, lastSlot string, createdAt time.Time) (key string, at time.Time, ok bool) {
	ws := weekStartVN(now)
	for _, week := range []time.Time{ws.AddDate(0, 0, -7), ws} {
		for _, sl := range sched {
			t := slotInstant(week, sl)
			if t.IsZero() || t.After(now) {
				continue
			}
			if at.IsZero() || t.After(at) {
				at = t
			}
		}
	}
	if at.IsZero() {
		return "", time.Time{}, false
	}
	key = at.In(vnZone).Format(slotKeyLayout)
	if key == lastSlot || now.Sub(at) > dueWindow || (!createdAt.IsZero() && at.Before(createdAt)) {
		return key, at, false
	}
	return key, at, true
}
