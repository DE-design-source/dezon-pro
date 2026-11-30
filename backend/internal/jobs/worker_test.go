package jobs

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"qspro-backend/internal/config"
	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Giá trị mong đợi trong testdata/golden.json sinh từ mã Node thật (server/index.js): xem testdata/gen.js.

func loadGolden(t *testing.T) *omap.Map {
	t.Helper()
	b, err := os.ReadFile("testdata/golden.json")
	if err != nil {
		t.Fatal(err)
	}
	v, err := omap.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	return jsval.AsMap(v)
}

func js(t *testing.T, v any) string {
	t.Helper()
	s, err := omap.MarshalString(v)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func ms(v any) int64 { return int64(jsval.ToNumber(v)) }

// dongLog: ghép dòng log như logger.Info ("[tag] a b c").
func dongLog(tag string, args []any) string {
	parts := []string{}
	if tag != "" {
		parts = append(parts, "["+tag+"]")
	}
	for _, a := range args {
		parts = append(parts, fmt.Sprint(a))
	}
	return strings.Join(parts, " ")
}

func TestInstants(t *testing.T) {
	cases := jsval.AsArray(loadGolden(t).Val("instants"))
	if len(cases) < 30 {
		t.Fatalf("cần ít nhất 30 thời điểm, có %d", len(cases))
	}
	for _, c := range cases {
		m := jsval.AsMap(c)
		now := ms(m.Val("now"))
		w := newWorker(Deps{})
		w.now = func() time.Time { return time.UnixMilli(now) }
		wait := w.msToNextBaoCao()
		if wait != jsval.ToNumber(m.Val("wait")) || wait != jsval.ToNumber(m.Val("delay")) {
			t.Errorf("now %d: msToNextBaoCao = %v, Node cho %v", now, wait, m.Val("wait"))
		}
		if got := denHan(w.nowVN()); got != (m.Val("due") == true) {
			t.Errorf("now %d: tới hạn gửi = %v, Node cho %v", now, got, m.Val("due"))
		}
		if got := dongLog(logTag, []any{cauHenGio(wait)}); got != m.Val("log") {
			t.Errorf("now %d: log %q, Node in %q", now, got, m.Val("log"))
		}
	}
}

// runnerGia: module reports giả, cư xử như supa / fetch giả trong gen.js.
type runnerGia struct {
	mu     sync.Mutex
	mode   string
	clock  *int64
	audits []int64 // thời điểm (ms) các lần đã ghi audit
	report []any
}

var _ contracts.ReportRunner = (*runnerGia)(nil)

func (r *runnerGia) ev(kv ...any) {
	r.report = append(r.report, omap.Of(append([]any{"t", float64(*r.clock)}, kv...)...))
}

func ngayVN(msUTC int64) string { return time.UnixMilli(msUTC + vnOffsetMs).UTC().Format("2006-01-02") }

func (r *runnerGia) DaGuiHomNay(context.Context) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ev("ev", "check")
	if r.mode == "throw" {
		return false
	}
	from := len(r.audits) - 5
	if from < 0 {
		from = 0
	}
	for _, a := range r.audits[from:] {
		if ngayVN(a) == ngayVN(*r.clock) {
			return true
		}
	}
	return false
}

func (r *runnerGia) BaoCaoNhapSP(_ context.Context, a *actor.Actor, opts *omap.Map) (*omap.Map, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if a == nil || a.R != "super" || opts == nil || opts.Len() != 0 {
		return nil, fmt.Errorf("job phải gọi với actor {r: super} và opts {}")
	}
	r.ev("ev", "send")
	switch r.mode {
	case "empty":
		return omap.Of("sent", false, "count", 0.0, "message", "Kỳ này chưa có sản phẩm mới"), nil
	case "fail", "throw":
		return omap.Of("sent", false, "count", 2.0, "khuyet", 0.0, "the", []any{}), nil
	}
	r.audits = append(r.audits, *r.clock)
	return omap.Of("sent", true, "count", 2.0, "khuyet", 0.0, "the", []any{}), nil
}

func TestSchedule(t *testing.T) {
	for _, c := range jsval.AsArray(loadGolden(t).Val("sims")) {
		in, want := jsval.AsMap(jsval.AsMap(c).Val("in")), jsval.AsMap(jsval.AsMap(c).Val("out"))
		t.Run(jsval.AsString(in.Val("name")), func(t *testing.T) {
			parse := func(v any) int64 {
				tm, err := time.Parse(time.RFC3339Nano, jsval.AsString(v))
				if err != nil {
					t.Fatal(err)
				}
				return tm.UnixMilli()
			}
			clock, end := parse(in.Val("start")), parse(in.Val("end"))
			r := &runnerGia{mode: jsval.AsString(in.Val("mode")), clock: &clock}
			for _, a := range jsval.AsArray(in.Val("audits")) {
				r.audits = append(r.audits, parse(a))
			}
			w := newWorker(Deps{Reports: r})
			var timers, sched []any
			w.now = func() time.Time { return time.UnixMilli(clock) }
			w.logf = func(tag string, args ...any) {
				r.mu.Lock()
				defer r.mu.Unlock()
				line := dongLog(tag, args)
				if strings.Contains(line, "lần gửi kế tiếp") {
					sched = append(sched, omap.Of("t", float64(clock), "log", line))
				} else {
					r.ev("ev", "log", "log", line)
				}
			}
			w.sleep = func(_ context.Context, d time.Duration) bool {
				w.wg.Wait() // lượt gửi nền của mốc này xong rồi mới cho đồng hồ chạy tiếp
				timers = append(timers, omap.Of("t", float64(clock), "delay", float64(d.Milliseconds())))
				if clock+d.Milliseconds() > end {
					return false
				}
				clock += d.Milliseconds()
				return true
			}
			w.run(context.Background())
			w.wg.Wait()
			if got, w := js(t, timers), js(t, want.Val("timers")); got != w {
				t.Errorf("timer:\n Go   %s\n Node %s", got, w)
			}
			if got, w := js(t, sched), js(t, want.Val("sched")); got != w {
				t.Errorf("log hẹn giờ:\n Go   %s\n Node %s", got, w)
			}
			if got, w := js(t, r.report), js(t, want.Val("report")); got != w {
				t.Errorf("lượt gửi:\n Go   %s\n Node %s", got, w)
			}
		})
	}
}

type runnerDem struct {
	mu sync.Mutex
	n  int
}

func (r *runnerDem) DaGuiHomNay(context.Context) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.n++
	return true
}
func (r *runnerDem) BaoCaoNhapSP(context.Context, *actor.Actor, *omap.Map) (*omap.Map, error) {
	return nil, nil
}

func TestStartSwitch(t *testing.T) {
	t.Setenv("REPORT_JOB", "0")
	if Enabled() {
		t.Fatal("REPORT_JOB=0 phải tắt job")
	}
	w := Start(context.Background(), Deps{Reports: &runnerDem{}})
	if w.cancel != nil {
		t.Error("REPORT_JOB=0 mà vẫn bật bộ hẹn giờ")
	}
	w.Stop(context.Background())

	for _, v := range []string{"", "1", "true", "off", "00", " 0"} {
		t.Setenv("REPORT_JOB", v)
		if !Enabled() {
			t.Errorf("REPORT_JOB=%q phải để job bật (chỉ \"0\" mới tắt)", v)
		}
	}
	// có Cfg thì công tắc lấy từ Cfg, không đọc lại môi trường
	t.Setenv("REPORT_JOB", "1")
	if w := Start(context.Background(), Deps{Reports: &runnerDem{}, Cfg: &config.Config{ReportJob: false}}); w.cancel != nil {
		t.Error("Cfg.ReportJob = false mà vẫn bật bộ hẹn giờ")
	}
	t.Setenv("REPORT_JOB", "0")
	w = Start(context.Background(), Deps{Reports: &runnerDem{}, Cfg: &config.Config{ReportJob: true}})
	if w.cancel == nil {
		t.Error("Cfg.ReportJob = true mà không bật bộ hẹn giờ")
	}
	w.Stop(context.Background())
	t.Setenv("REPORT_JOB", "")
	if w := Start(context.Background(), Deps{}); w.cancel != nil {
		t.Error("thiếu Reports mà vẫn bật bộ hẹn giờ")
	}
	var nilW *Worker
	nilW.Stop(context.Background())

	// bật thật: Stop phải dừng được bộ hẹn giờ đang chờ 70 giây
	w = Start(context.Background(), Deps{Reports: &runnerDem{}})
	if w.cancel == nil {
		t.Fatal("job không bật")
	}
	done := make(chan struct{})
	go func() { w.Stop(context.Background()); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Stop không dừng được job")
	}
}

func TestSleepCtx(t *testing.T) {
	if !sleepCtx(context.Background(), time.Millisecond) {
		t.Error("hết giờ phải trả true")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if sleepCtx(ctx, time.Hour) {
		t.Error("ctx đã huỷ phải trả false")
	}
}

// ═══════════════════ nhắc gia hạn (M17.3, chỉ bản Go) ═══════════════════

type nhacGia struct {
	mu    sync.Mutex
	clock *int64
	calls []string // giờ VN của mỗi lần gọi + dryRun
}

func (n *nhacGia) NhacGiaHan(_ context.Context, dryRun bool) (*omap.Map, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.calls = append(n.calls, time.UnixMilli(*n.clock+vnOffsetMs).UTC().Format("2006-01-02 15:04")+fmt.Sprint(" dry=", dryRun))
	return omap.Of("soThongBao", 1.0, "soCongTy", 1.0), nil
}

func TestNhacSchedule(t *testing.T) {
	cases := []struct {
		name, start string // giờ VN lúc server chạy
		want        string
	}{
		// trước 8h05: không gửi bù, chờ tới 8h05 hôm nay
		{"sang-som", "2026-10-15 06:00", "2026-10-15 08:05 dry=false|2026-10-16 08:05 dry=false|2026-10-17 08:05 dry=false"},
		// sau 8h05: gửi bù 70 giây sau khi chạy, rồi 8h05 các ngày sau
		{"buoi-chieu", "2026-10-15 14:30", "2026-10-15 14:31 dry=false|2026-10-16 08:05 dry=false|2026-10-17 08:05 dry=false"},
		// đúng 8h04: 70 giây sau là 8h05:10 -> gửi bù
		{"sat-gio", "2026-10-15 08:04", "2026-10-15 08:05 dry=false|2026-10-16 08:05 dry=false|2026-10-17 08:05 dry=false"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st, err := time.Parse("2006-01-02 15:04", c.start)
			if err != nil {
				t.Fatal(err)
			}
			clock := st.UnixMilli() - vnOffsetMs
			end := clock + 2*msNgay + 3*3600*1000 // chạy 2 ngày + 3 giờ
			n := &nhacGia{clock: &clock}
			w := newWorker(Deps{Expiry: n})
			w.now = func() time.Time { return time.UnixMilli(clock) }
			var logs []string
			w.logf = func(tag string, args ...any) { logs = append(logs, dongLog(tag, args)) }
			w.sleep = func(_ context.Context, d time.Duration) bool {
				if clock+d.Milliseconds() > end {
					return false
				}
				clock += d.Milliseconds()
				return true
			}
			w.runNhac(context.Background())
			if got := strings.Join(n.calls, "|"); got != c.want {
				t.Errorf("lần nhắc\n có:  %s\n cần: %s", got, c.want)
			}
			if len(logs) == 0 || !strings.Contains(strings.Join(logs, "\n"), "lần nhắc kế tiếp sau") ||
				!strings.Contains(strings.Join(logs, "\n"), "đã gửi 1 thông báo") {
				t.Errorf("log: %v", logs)
			}
		})
	}
	// tới hạn đúng 8h05 thì hẹn sang ngày mai, không chạy 2 lần trong 1 phút
	w := newWorker(Deps{})
	at := time.Date(2026, 10, 15, 1, 5, 0, 0, time.UTC) // 8h05 VN
	w.now = func() time.Time { return at }
	if got := w.msToNextNhac(); got != msNgay {
		t.Errorf("8h05 đúng: chờ %v ms, cần %v", got, msNgay)
	}
	if !daQuaGioNhac(w.nowVN()) || daQuaGioNhac(time.Date(2026, 10, 15, 8, 4, 59, 0, time.UTC)) {
		t.Error("daQuaGioNhac sai")
	}
}

type nhacDem struct {
	mu sync.Mutex
	n  int
}

func (n *nhacDem) NhacGiaHan(context.Context, bool) (*omap.Map, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.n++
	return nil, nil
}

func TestNhacStartSwitch(t *testing.T) {
	// REPORT_JOB=0: job nhắc gia hạn cũng tắt
	t.Setenv("REPORT_JOB", "0")
	n := &nhacDem{}
	if w := Start(context.Background(), Deps{Expiry: n}); w.cancel != nil {
		t.Error("REPORT_JOB=0 mà vẫn bật job nhắc gia hạn")
	}
	if w := Start(context.Background(), Deps{Reports: &runnerDem{}, Expiry: n, Cfg: &config.Config{ReportJob: false}}); w.cancel != nil {
		t.Error("Cfg.ReportJob = false mà vẫn bật job nhắc gia hạn")
	}
	// chỉ có Expiry: vẫn bật, Stop dừng được bộ hẹn giờ 70 giây
	t.Setenv("REPORT_JOB", "")
	w := Start(context.Background(), Deps{Expiry: n})
	if w.cancel == nil {
		t.Fatal("có Expiry mà job không bật")
	}
	done := make(chan struct{})
	go func() { w.Stop(context.Background()); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Stop không dừng được job nhắc gia hạn")
	}
	if n.n != 0 {
		t.Errorf("dừng trước 70 giây mà đã nhắc %d lần", n.n)
	}
}

// ═══════════════════ KÊNH LARK THEO LỊCH (N26) ═══════════════════

type larkGia struct {
	mu    sync.Mutex
	calls []time.Time
	fail  bool
	boom  bool
}

var _ contracts.LarkScheduler = (*larkGia)(nil)

func (l *larkGia) RunDueLarkChannels(ctx context.Context, now time.Time) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	l.calls = append(l.calls, now)
	if l.boom {
		panic("hỏng")
	}
	if l.fail {
		return fmt.Errorf("kênh 1: lỗi giả")
	}
	return nil
}

func TestLarkLoop(t *testing.T) {
	for _, mode := range []string{"ok", "fail", "panic"} {
		t.Run(mode, func(t *testing.T) {
			clock := time.Date(2026, 11, 30, 2, 0, 30, 500, time.UTC) // 9h00:30 VN
			end := clock.Add(3*time.Minute + 10*time.Second)
			l := &larkGia{fail: mode == "fail", boom: mode == "panic"}
			w := newWorker(Deps{Lark: l})
			w.now = func() time.Time { return clock }
			w.logf = func(string, ...any) {}
			var waits []time.Duration
			w.sleep = func(_ context.Context, d time.Duration) bool {
				waits = append(waits, d)
				if clock.Add(d).After(end) {
					return false
				}
				clock = clock.Add(d)
				return true
			}
			w.runLark(context.Background())
			var got []string
			for _, c := range l.calls {
				got = append(got, c.In(time.FixedZone("ICT", 7*3600)).Format("15:04:05.000000000"))
			}
			want := "09:01:00.000000000|09:02:00.000000000|09:03:00.000000000"
			if strings.Join(got, "|") != want {
				t.Errorf("lượt kiểm tra\n có:  %s\n cần: %s", strings.Join(got, "|"), want)
			}
			if len(waits) != 4 || waits[0] != 29*time.Second+999999500 || waits[1] != time.Minute {
				t.Errorf("thời gian chờ: %v", waits)
			}
		})
	}
	// đúng giây 00 thì chờ trọn 1 phút (không chạy 2 lần trong 1 phút)
	w := newWorker(Deps{})
	w.now = func() time.Time { return time.Date(2026, 11, 30, 2, 0, 0, 0, time.UTC) }
	if d := w.toNextMinute(); d != time.Minute {
		t.Errorf("giây 00: chờ %v, cần 1 phút", d)
	}
}

func TestLarkStartSwitch(t *testing.T) {
	l := &larkGia{}
	// LARK_JOB khác 1 (mặc định): không bật, dù REPORT_JOB bật
	t.Setenv("REPORT_JOB", "")
	t.Setenv("LARK_JOB", "")
	if w := Start(context.Background(), Deps{Lark: l}); w.cancel != nil {
		t.Error("LARK_JOB trống mà vẫn bật job kênh Lark")
	}
	if w := Start(context.Background(), Deps{Lark: l, Cfg: &config.Config{ReportJob: true, LarkJob: false}}); w.cancel != nil {
		t.Error("Cfg.LarkJob = false mà vẫn bật job kênh Lark")
	}
	// LARK_JOB=1 bật được cả khi REPORT_JOB=0 (công tắc riêng)
	if w := Start(context.Background(), Deps{Lark: l, Cfg: &config.Config{ReportJob: false, LarkJob: true}}); w.cancel == nil {
		t.Error("Cfg.LarkJob = true mà job kênh Lark không bật")
	} else {
		w.Stop(context.Background())
	}
	// chỉ có Lark: vẫn bật, Stop dừng được bộ hẹn giờ đang chờ tới đầu phút
	t.Setenv("REPORT_JOB", "0")
	t.Setenv("LARK_JOB", "1")
	w := Start(context.Background(), Deps{Lark: l})
	if w.cancel == nil {
		t.Fatal("có Lark mà job không bật")
	}
	done := make(chan struct{})
	go func() { w.Stop(context.Background()); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Stop không dừng được job kênh Lark")
	}
}
