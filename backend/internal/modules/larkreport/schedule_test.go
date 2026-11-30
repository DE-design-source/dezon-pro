package larkreport

import (
	"strings"
	"testing"
	"time"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// schedVN: thời điểm giờ VN "2006-01-02 15:04" (thêm ":05" nếu có giây).
func schedVN(t *testing.T, s string) time.Time {
	t.Helper()
	layout := slotKeyLayout
	if strings.Count(s, ":") == 2 {
		layout = "2006-01-02 15:04:05"
	}
	tm, err := time.ParseInLocation(layout, s, vnZone)
	if err != nil {
		t.Fatal(err)
	}
	return tm
}

func schedDecode(t *testing.T, s string) any {
	t.Helper()
	v, err := omap.Decode([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func schedStr(s []Slot) string {
	parts := make([]string, 0, len(s))
	for _, sl := range s {
		parts = append(parts, jsval.NumberToString(float64(sl.Dow))+"@"+sl.Time)
	}
	return strings.Join(parts, ",")
}

func TestParseSchedule(t *testing.T) {
	ok := []struct{ name, in, want string }{
		{"rỗng", `[]`, ""},
		{"null", `null`, ""},
		{"một buổi", `[{"dow":1,"time":"09:00"}]`, "1@09:00"},
		{"chuẩn hoá giờ", `[{"dow":3,"time":"9:5"},{"dow":7,"time":" 23:59 "}]`, "3@09:05,7@23:59"},
		{"dow chuỗi", `[{"dow":"2","time":"00:00"}]`, "2@00:00"},
		{"dow 2.0", `[{"dow":2.0,"time":"08:30"}]`, "2@08:30"},
		{"sắp xếp + bỏ trùng", `[{"dow":7,"time":"08:00"},{"dow":1,"time":"17:00"},{"dow":1,"time":"08:00"},{"dow":1,"time":"8:00"},{"dow":7,"time":"08:00"}]`,
			"1@08:00,1@17:00,7@08:00"},
		{"khoá thừa bỏ qua", `[{"dow":5,"time":"12:00","x":1}]`, "5@12:00"},
	}
	for _, c := range ok {
		t.Run(c.name, func(t *testing.T) {
			got, err := parseSchedule(schedDecode(t, c.in))
			if err != nil {
				t.Fatalf("lỗi: %v", err)
			}
			if got == nil || schedStr(got) != c.want {
				t.Errorf("có %q, cần %q", schedStr(got), c.want)
			}
		})
	}
	if got, err := parseSchedule(jsval.Undefined); err != nil || got == nil || len(got) != 0 {
		t.Errorf("undefined: %v %v", got, err)
	}
	// map[string]any (vd json.Unmarshal) cũng nhận
	if got, err := parseSchedule([]any{map[string]any{"dow": float64(6), "time": "10:15"}}); err != nil || schedStr(got) != "6@10:15" {
		t.Errorf("map[string]any: %v %v", got, err)
	}

	bad := []struct{ name, in, msg string }{
		{"không phải mảng", `{"dow":1,"time":"09:00"}`, "cần danh sách"},
		{"chuỗi", `"thu 2 9h"`, "cần danh sách"},
		{"phần tử số", `[1]`, "buổi 1 phải có dạng"},
		{"phần tử null", `[null]`, "buổi 1 phải có dạng"},
		{"dow 0", `[{"dow":0,"time":"09:00"}]`, "buổi 1 có thứ"},
		{"dow 8", `[{"dow":1,"time":"09:00"},{"dow":8,"time":"09:00"}]`, "buổi 2 có thứ"},
		{"dow lẻ", `[{"dow":1.5,"time":"09:00"}]`, "có thứ"},
		{"dow thiếu", `[{"time":"09:00"}]`, "có thứ"},
		{"dow bool", `[{"dow":true,"time":"09:00"}]`, "có thứ"},
		{"dow chuỗi chữ", `[{"dow":"thu2","time":"09:00"}]`, "có thứ"},
		{"giờ 24", `[{"dow":1,"time":"24:00"}]`, "có giờ sai"},
		{"phút 60", `[{"dow":1,"time":"09:60"}]`, "có giờ sai"},
		{"giờ thiếu", `[{"dow":1}]`, "có giờ sai"},
		{"giờ số", `[{"dow":1,"time":900}]`, "có giờ sai"},
		{"giờ có giây", `[{"dow":1,"time":"09:00:00"}]`, "có giờ sai"},
		{"giờ 3 chữ số", `[{"dow":1,"time":"009:00"}]`, "có giờ sai"},
		{"giờ âm", `[{"dow":1,"time":"-1:00"}]`, "có giờ sai"},
		{"giờ chữ", `[{"dow":1,"time":"9h"}]`, "có giờ sai"},
	}
	for _, c := range bad {
		t.Run("lỗi "+c.name, func(t *testing.T) {
			_, err := parseSchedule(schedDecode(t, c.in))
			if err == nil {
				t.Fatal("phải báo lỗi")
			}
			if !strings.HasPrefix(err.Error(), "Lịch gửi không hợp lệ: ") || !strings.Contains(err.Error(), c.msg) {
				t.Errorf("thông báo %q, cần chứa %q", err.Error(), c.msg)
			}
			if st, _ := apperr.Status(err); st != 400 {
				t.Errorf("mã %d, cần 400", st)
			}
		})
	}

	// tối đa maxSlots buổi (sau khi bỏ trùng)
	var arr []any
	for d := 1; d <= 7; d++ {
		arr = append(arr, omap.Of("dow", float64(d), "time", "08:00"), omap.Of("dow", float64(d), "time", "17:00"))
	}
	if got, err := parseSchedule(append(arr, omap.Of("dow", 1.0, "time", "8:00"))); err != nil || len(got) != maxSlots {
		t.Errorf("%d buổi (có trùng) phải nhận: %v %v", maxSlots, len(got), err)
	}
	_, err := parseSchedule(append(arr, omap.Of("dow", 1.0, "time", "12:00")))
	if err == nil || !strings.Contains(err.Error(), "Tối đa 14 buổi / tuần") {
		t.Errorf("quá %d buổi: %v", maxSlots, err)
	}
}

func TestFormatSchedule(t *testing.T) {
	s, err := omap.MarshalString(formatSchedule([]Slot{{1, "09:00"}, {7, "17:30"}}))
	if err != nil {
		t.Fatal(err)
	}
	if s != `[{"dow":1,"time":"09:00"},{"dow":7,"time":"17:30"}]` {
		t.Errorf("formatSchedule: %s", s)
	}
	if s, _ := omap.MarshalString(formatSchedule(nil)); s != `[]` {
		t.Errorf("lịch rỗng: %s", s)
	}
	// vòng lại: format -> parse giữ nguyên
	in := []Slot{{2, "06:15"}, {4, "21:00"}}
	if got, err := parseSchedule(formatSchedule(in)); err != nil || schedStr(got) != schedStr(in) {
		t.Errorf("vòng lại: %v %v", got, err)
	}
}

func TestWeekHelpers(t *testing.T) {
	// 2026-11-30 là Thứ 2; 2026-12-06 là Chủ nhật
	cases := []struct {
		at   string
		dow  int
		week string
	}{
		{"2026-11-30 00:00", 1, "2026-11-30 00:00"},
		{"2026-12-02 13:45", 3, "2026-11-30 00:00"},
		{"2026-12-06 23:59", 7, "2026-11-30 00:00"},
		{"2026-12-07 00:00", 1, "2026-12-07 00:00"},
		{"2027-01-01 08:00", 5, "2026-12-28 00:00"}, // qua năm
	}
	for _, c := range cases {
		tm := schedVN(t, c.at)
		if got := vnDow(tm); got != c.dow {
			t.Errorf("%s: dow %d, cần %d", c.at, got, c.dow)
		}
		if got := weekStartVN(tm.UTC()).Format(slotKeyLayout); got != c.week {
			t.Errorf("%s: đầu tuần %s, cần %s", c.at, got, c.week)
		}
	}
	// 2026-11-29 20:00 UTC = 2026-11-30 03:00 VN (Thứ 2): đầu tuần tính theo giờ VN, không theo UTC
	if got := weekStartVN(time.Date(2026, 11, 29, 20, 0, 0, 0, time.UTC)).Format(slotKeyLayout); got != "2026-11-30 00:00" {
		t.Errorf("biên UTC/VN: %s", got)
	}
	ws := schedVN(t, "2026-11-30 00:00")
	if got := slotInstant(ws, Slot{7, "23:30"}); !got.Equal(schedVN(t, "2026-12-06 23:30")) {
		t.Errorf("slotInstant CN: %v", got)
	}
	if got := slotInstant(ws.UTC(), Slot{1, "7:05"}); !got.Equal(schedVN(t, "2026-11-30 07:05")) || got.Location() != vnZone {
		t.Errorf("slotInstant T2: %v", got)
	}
	for _, sl := range []Slot{{0, "09:00"}, {8, "09:00"}, {1, "25:00"}, {1, ""}} {
		if got := slotInstant(ws, sl); !got.IsZero() {
			t.Errorf("slot sai %v phải cho zero, có %v", sl, got)
		}
	}
}

func TestNextRun(t *testing.T) {
	two := []Slot{{3, "08:00"}, {6, "08:00"}}                 // T4, T7 8h
	multi := []Slot{{1, "08:00"}, {1, "17:00"}, {5, "12:00"}} // T2 8h + 17h, T6 12h
	cases := []struct {
		name  string
		sched []Slot
		now   string
		want  string // "" = nil
	}{
		{"rỗng", nil, "2026-11-30 09:00", ""},
		{"toàn buổi sai", []Slot{{9, "08:00"}, {1, "xx"}}, "2026-11-30 09:00", ""},
		{"cùng ngày, buổi sau", multi, "2026-11-30 09:00", "2026-11-30 17:00"},
		{"đúng giờ không tính", multi, "2026-11-30 08:00", "2026-11-30 17:00"},
		{"trước 1 giây", multi, "2026-11-30 07:59:59", "2026-11-30 08:00"},
		{"sang ngày khác trong tuần", multi, "2026-11-30 17:00", "2026-12-04 12:00"},
		{"CN -> T2 tuần sau", multi, "2026-12-06 23:59", "2026-12-07 08:00"},
		{"sau buổi cuối tuần -> tuần sau", multi, "2026-12-04 12:01", "2026-12-07 08:00"},
		{"T4 T7: từ T5", two, "2026-12-03 10:00", "2026-12-05 08:00"},
		{"T4 T7: từ T7 sau giờ", two, "2026-12-05 08:00:01", "2026-12-09 08:00"},
		{"1 buổi / tuần, vừa qua -> 7 ngày", []Slot{{2, "10:00"}}, "2026-12-01 10:00", "2026-12-08 10:00"},
		{"buổi CN, từ T2", []Slot{{7, "21:00"}}, "2026-11-30 00:00", "2026-12-06 21:00"},
		{"qua năm", []Slot{{1, "08:00"}}, "2026-12-31 09:00", "2027-01-04 08:00"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			now := schedVN(t, c.now)
			for _, n := range []time.Time{now, now.UTC()} { // kết quả không phụ thuộc múi của now
				got := nextRun(c.sched, n)
				if c.want == "" {
					if got != nil {
						t.Errorf("cần nil, có %v", got)
					}
					continue
				}
				if got == nil || got.Format(slotKeyLayout) != c.want || got.Location() != vnZone {
					t.Errorf("có %v, cần %s (giờ VN)", got, c.want)
				}
			}
		})
	}
	// UTC đã sang ngày mới nhưng VN vẫn tối CN: 2026-12-06 16:30 UTC = 23:30 VN CN -> T2 08:00 VN = 01:00 UTC
	got := nextRun(multi, time.Date(2026, 12, 6, 16, 30, 0, 0, time.UTC))
	if got == nil || !got.Equal(time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC)) {
		t.Errorf("biên UTC: %v", got)
	}
	// 2026-11-29 23:30 UTC = 2026-11-30 06:30 VN (T2): buổi kế là T2 08:00 VN, không phải T2 tuần sau theo UTC
	got = nextRun(multi, time.Date(2026, 11, 29, 23, 30, 0, 0, time.UTC))
	if got == nil || got.Format(slotKeyLayout) != "2026-11-30 08:00" {
		t.Errorf("biên UTC (CN UTC, T2 VN): %v", got)
	}
}

func TestDueSlot(t *testing.T) {
	sched := []Slot{{1, "08:00"}, {1, "17:00"}, {7, "22:00"}}
	created := schedVN(t, "2026-11-01 00:00")
	cases := []struct {
		name, now, last string
		created         time.Time
		key             string
		ok              bool
	}{
		{"đúng giờ", "2026-11-30 08:00", "", created, "2026-11-30 08:00", true},
		{"sau 1 phút", "2026-11-30 08:01", "", created, "2026-11-30 08:00", true},
		{"trước 1 giây: buổi trước (CN 22h) đã quá 2 giờ", "2026-11-30 07:59:59", "", created, "2026-11-29 22:00", false},
		{"đã gửi buổi này", "2026-11-30 08:05", "2026-11-30 08:00", created, "2026-11-30 08:00", false},
		{"đã gửi buổi trước, buổi mới tới", "2026-11-30 17:00", "2026-11-30 08:00", created, "2026-11-30 17:00", true},
		{"đúng 2 giờ: vẫn gửi bù", "2026-11-30 10:00", "", created, "2026-11-30 08:00", true},
		{"quá 2 giờ 1 giây: bỏ", "2026-11-30 10:00:01", "", created, "2026-11-30 08:00", false},
		{"CN 22h -> T2 0h (qua tuần)", "2026-11-30 00:00", "", created, "2026-11-29 22:00", true},
		{"CN 22h -> T2 0h, đã gửi", "2026-11-30 00:00", "2026-11-29 22:00", created, "2026-11-29 22:00", false},
		{"kênh tạo sau giờ buổi", "2026-11-30 08:30", "", schedVN(t, "2026-11-30 08:10"), "2026-11-30 08:00", false},
		{"kênh tạo đúng giờ buổi", "2026-11-30 08:30", "", schedVN(t, "2026-11-30 08:00"), "2026-11-30 08:00", true},
		{"kênh tạo trước buổi", "2026-11-30 17:01", "", schedVN(t, "2026-11-30 08:10"), "2026-11-30 17:00", true},
		{"createdAt zero", "2026-11-30 08:00", "", time.Time{}, "2026-11-30 08:00", true},
		{"khoá cũ của tuần trước không chặn", "2026-12-07 08:00", "2026-11-30 08:00", created, "2026-12-07 08:00", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			now := schedVN(t, c.now)
			for _, n := range []time.Time{now, now.UTC()} {
				key, at, ok := dueSlot(sched, n, c.last, c.created)
				if key != c.key || ok != c.ok {
					t.Errorf("có (%q, %v), cần (%q, %v)", key, ok, c.key, c.ok)
				}
				if key != "" && at.In(vnZone).Format(slotKeyLayout) != key {
					t.Errorf("at %v lệch khoá %s", at, key)
				}
			}
		})
	}
	if key, at, ok := dueSlot(nil, schedVN(t, "2026-11-30 08:00"), "", created); key != "" || !at.IsZero() || ok {
		t.Errorf("lịch rỗng: %q %v %v", key, at, ok)
	}
	// khoá theo giờ VN dù now là UTC: T2 08:00 VN = CN 01:00 UTC
	if key, _, ok := dueSlot(sched, time.Date(2026, 11, 30, 1, 0, 0, 0, time.UTC), "", created); key != "2026-11-30 08:00" || !ok {
		t.Errorf("khoá giờ VN: %q %v", key, ok)
	}

	// mô phỏng job mỗi phút suốt 1 tuần (buổi CN 22h tuần trước đã gửi): mỗi buổi gửi đúng 1 lần, đúng phút của buổi
	last := "2026-11-29 22:00"
	var sent []string
	start := schedVN(t, "2026-11-30 00:00")
	for m := 0; m < 7*24*60+30; m++ {
		now := start.Add(time.Duration(m) * time.Minute)
		if key, _, ok := dueSlot(sched, now, last, created); ok {
			if now.Format(slotKeyLayout) != key {
				t.Errorf("buổi %s gửi lúc %s (lẽ ra đúng phút)", key, now.Format(slotKeyLayout))
			}
			last = key
			sent = append(sent, key)
		}
	}
	if got, want := strings.Join(sent, "|"), "2026-11-30 08:00|2026-11-30 17:00|2026-12-06 22:00"; got != want {
		t.Errorf("các lần gửi trong tuần\n có:  %s\n cần: %s", got, want)
	}

	// server tắt từ T2 07:00 tới 09:30: lượt đầu sau khi chạy lại gửi bù buổi 08:00, chỉ 1 lần
	last = "2026-11-29 22:00"
	sent = nil
	for now := schedVN(t, "2026-11-30 09:30"); now.Before(schedVN(t, "2026-11-30 12:00")); now = now.Add(time.Minute) {
		if key, _, ok := dueSlot(sched, now, last, created); ok {
			last = key
			sent = append(sent, now.Format(slotKeyLayout)+"="+key)
		}
	}
	if got := strings.Join(sent, "|"); got != "2026-11-30 09:30=2026-11-30 08:00" {
		t.Errorf("gửi bù: %s", got)
	}
}
