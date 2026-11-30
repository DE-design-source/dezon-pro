package sales

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

func TestLiveLines(t *testing.T) {
	if _, err := liveLines(omap.Of("lines", []any{})); err == nil {
		t.Error("rỗng phải lỗi")
	}
	arr := []any{}
	for i := 0; i < 80; i++ {
		arr = append(arr, omap.Of("who", []string{"nv", "kh", "x"}[i%3], "t", "  câu   số  <<<"+string(rune('a'+i%26))+"  ", "at", float64(i*5)))
	}
	arr = append(arr, omap.Of("who", "kh", "t", 123), omap.Of("who", "kh", "t", "   "))
	out, err := liveLines(omap.Of("lines", arr))
	if err != nil || len(out) != liveMaxLines {
		t.Fatalf("giữ %d dòng cuối: %d %v", liveMaxLines, len(out), err)
	}
	if out[len(out)-1] != "[06:35] kh: câu số <<b" || !strings.HasPrefix(out[0], "[01:40] ") || strings.Contains(strings.Join(out, ""), "<<<") {
		t.Errorf("định dạng: %q ... %q", out[0], out[len(out)-1])
	}
	if !strings.Contains(out[0], "] ?: ") {
		t.Errorf("người nói lạ -> ?: %q", out[0])
	}
	long := []any{}
	for i := 0; i < 10; i++ {
		long = append(long, omap.Of("who", "nv", "t", strings.Repeat("a", 1500), "at", float64(i)))
	}
	if out, _ = liveLines(omap.Of("lines", long)); len(out) != 5 {
		t.Errorf("giới hạn ký tự: còn %d dòng", len(out))
	}
}

func TestLiveParse(t *testing.T) {
	m, err := liveParse("```json\n{\"stage\":\"Hỏi nhu cầu\",\"insight\":\"Khách lo giá\",\"answers\":[{\"q\":\"Giá?\",\"a\":\"Dạ em gửi báo giá\"},{\"q\":\"x\",\"a\":\"\"},{\"q\":\"y\",\"a\":\"z\"},{\"q\":\"w\",\"a\":\"v\"}],\"ask\":[\"Anh có sổ chưa?\",1,\"\",\"b\",\"c\",\"d\"],\"missing\":[\"Ngân sách\"]}\n```")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(m.Keys(), ",") != "stage,insight,answers,ask,missing" || len(m.Val("answers").([]any)) != 2 ||
		len(m.Val("ask").([]any)) != 3 || m.Val("ask").([]any)[0] != "Anh có sổ chưa?" || m.Val("stage") != "Hỏi nhu cầu" {
		t.Errorf("kết quả: %s", js(m))
	}
	if _, err := liveParse("không phải json"); err == nil {
		t.Error("JSON hỏng phải lỗi")
	}
	if _, err := liveParse(`{"stage":"x","ask":[],"answers":[]}`); err == nil {
		t.Error("không có gợi ý phải lỗi")
	}
}

type liveFakeAI struct {
	AIClient
	mu     sync.Mutex
	bad    string                   // model lỗi ngay
	slow   map[string]time.Duration // model trả chậm
	called []string
}

func (f *liveFakeAI) GenerateJSONLive(ctx context.Context, model, _, _ string) (string, error) {
	f.mu.Lock()
	f.called = append(f.called, model)
	f.mu.Unlock()
	if strings.Contains(f.bad, "["+model+"]") {
		return "", errors.New("gemini: HTTP 404")
	}
	if d := f.slow[model]; d > 0 {
		select {
		case <-time.After(d):
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return `{"ask":["a"]}`, nil
}

func (f *liveFakeAI) calls() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return strings.Join(f.called, ",")
}

func TestLiveAsk(t *testing.T) {
	normal := func() string { return "thuong" }
	for _, x := range []struct {
		live, backup, bad string
		slow              map[string]time.Duration
		want, calls       string
	}{
		{"nhanh", "nhe", "", nil, "nhanh", "nhanh"},                                                   // nhanh xong ngay: không gọi dự phòng
		{"nhanh", "nhe", "[nhanh]", nil, "nhe", "nhanh,nhe"},                                          // nhanh lỗi: gọi nhẹ ngay
		{"nhanh", "nhe", "", map[string]time.Duration{"nhanh": 10 * time.Second}, "nhe", "nhanh,nhe"}, // nhanh chậm: nhẹ xong trước
		{"nhanh", "nhe", "[nhanh][nhe]", nil, "thuong", "nhanh,nhe,thuong"},
		{"nhanh", "", "[nhanh]", nil, "thuong", "nhanh,thuong"}, {"", "nhe", "", nil, "thuong", "thuong"},
	} {
		f := &liveFakeAI{bad: x.bad, slow: x.slow}
		t0 := time.Now()
		_, m, err := (&Service{ai: f, liveModel: x.live, liveBackup: x.backup}).liveAsk(context.Background(), "p", normal, nil)
		if err != nil || m != x.want || f.calls() != x.calls || time.Since(t0) > liveHedge+time.Second {
			t.Errorf("%+v: model %q gọi %v lỗi %v sau %v", x, m, f.calls(), err, time.Since(t0))
		}
	}
	// model nhanh chậm hơn mốc gọi song song nhưng vẫn xong trước model nhẹ: dùng model nhanh
	f := &liveFakeAI{slow: map[string]time.Duration{"nhanh": liveHedge + 100*time.Millisecond, "nhe": 2 * time.Second}}
	if _, m, err := (&Service{ai: f, liveModel: "nhanh", liveBackup: "nhe"}).liveAsk(context.Background(), "p", normal, nil); err != nil || m != "nhanh" {
		t.Errorf("nhanh xong trước: %q %v", m, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	f = &liveFakeAI{bad: "[nhanh]"}
	if _, _, err := (&Service{ai: f, liveModel: "nhanh", liveBackup: "nhe"}).liveAsk(ctx, "p", normal, nil); err == nil || (f.calls() != "nhanh" && f.calls() != "") {
		t.Errorf("đã huỷ thì không gọi thêm: %v %v", f.calls(), err)
	}
}

func TestLiveFill(t *testing.T) {
	m := omap.Of("answers", []any{}, "ask", []any{"Anh dự kiến ngân sách bao nhiêu ạ?"}, "missing", []any{"Ngân sách", "Đất & pháp lý"})
	liveFill(m)
	ask := m.Val("ask").([]any)
	if len(ask) != 3 || !strings.Contains(ask[1].(string), "sổ") || strings.Contains(ask[2].(string), "ngân sách") {
		t.Errorf("bù đủ 3, ý còn thiếu trước, không lặp ý đã hỏi: %v", ask)
	}
	m = omap.Of("answers", []any{omap.Of("q", "x", "a", "y"), omap.Of("q", "x", "a", "z")}, "ask", []any{"c"}, "missing", []any{})
	if liveFill(m); len(m.Val("ask").([]any)) != 1 {
		t.Errorf("đã đủ 3 câu: giữ nguyên: %s", js(m))
	}
	m = omap.Of("answers", []any{}, "ask", []any{"a", "b", "c"}, "missing", []any{})
	if liveFill(m); len(m.Val("ask").([]any)) != 3 {
		t.Errorf("đủ 3 câu hỏi: giữ nguyên: %s", js(m))
	}
	m = omap.Of("answers", []any{}, "ask", []any{"ngân sách khởi công quyết định đất nhu cầu đơn vị"}, "missing", []any{})
	if liveFill(m); len(m.Val("ask").([]any)) != 3 {
		t.Errorf("mọi ý đã nhắc vẫn bù đủ 3: %s", js(m))
	}
}

func TestLivePartial(t *testing.T) {
	full := `{"answers": [{"q": "Giá \"m2\"?", "a": "Dạ em gửi báo giá ạ"}], "ask": ["Câu 1?", "Câu, 2?", "Câu 3?"], "stage": "Báo giá"}`
	if livePartial(full[:30]) != nil || livePartial(`{"answers": [`) != nil {
		t.Error("chưa trọn câu nào -> nil")
	}
	cnt := func(m *omap.Map) (int, int) {
		if m == nil {
			return 0, 0
		}
		return len(m.Val("answers").([]any)), len(m.Val("ask").([]any))
	}
	la, lk := 0, 0
	for i := range full { // nhận dần từng ký tự: số câu chỉ tăng, không bao giờ lấy câu viết dở
		a, k := cnt(livePartial(full[:i]))
		if a < la || k < lk || k > 3 {
			t.Fatalf("giảm ở %d: %d %d", i, a, k)
		}
		la, lk = a, k
	}
	m := livePartial(full)
	if a, k := cnt(m); a != 1 || k != 3 || m.Val("ask").([]any)[1] != "Câu, 2?" || m.Val("answers").([]any)[0].(*omap.Map).Val("q") != `Giá "m2"?` {
		t.Errorf("trọn: %s", js(m))
	}
}

type liveStreamAI struct {
	liveFakeAI
	chunks map[string][]string // model -> các đoạn nhận dần (toàn bộ chữ tới lúc đó); đoạn cuối = đủ
	wait   map[string]time.Duration
	fail   string // model lỗi sau khi đã ra các đoạn
}

func (f *liveStreamAI) GenerateJSONLiveStream(ctx context.Context, model, _, _ string, onText func(string)) (string, error) {
	f.mu.Lock()
	f.called = append(f.called, model)
	f.mu.Unlock()
	select {
	case <-time.After(f.wait[model]):
	case <-ctx.Done():
		return "", ctx.Err()
	}
	last := ""
	for _, t := range f.chunks[model] {
		onText(t)
		last = t
	}
	if model == f.fail {
		return "", errors.New("đứt giữa chừng")
	}
	return last, nil
}

func TestLiveAskStream(t *testing.T) {
	c1, c2 := `{"answers":[],"ask":["nhanh 1"`, `{"answers":[],"ask":["nhanh 1","nhanh 2"]}`
	b1 := `{"answers":[],"ask":["nhe 1","nhe 2"]}`
	run := func(f *liveStreamAI) (string, string, error) {
		var seen []string
		_, m, err := (&Service{ai: f, liveModel: "nhanh", liveBackup: "nhe"}).liveAsk(context.Background(), "p", func() string { return "thuong" }, func(p *omap.Map) {
			seen = append(seen, p.Val("ask").([]any)[0].(string)+"x"+strings.Repeat("i", len(p.Val("ask").([]any))))
		})
		return strings.Join(seen, ","), m, err
	}
	// nhận dần bình thường
	if s, m, err := run(&liveStreamAI{chunks: map[string][]string{"nhanh": {c1, c2}}}); err != nil || m != "nhanh" || s != "nhanh 1xi,nhanh 1xii" {
		t.Errorf("nhận dần: %q %q %v", s, m, err)
	}
	// model nhanh chậm ra câu đầu: theo model dự phòng, không trộn câu của 2 bên
	if s, m, err := run(&liveStreamAI{chunks: map[string][]string{"nhanh": {c1, c2}, "nhe": {b1}}, wait: map[string]time.Duration{"nhanh": 10 * time.Second}}); err != nil || m != "nhe" || s != "nhe 1xii" {
		t.Errorf("dự phòng: %q %q %v", s, m, err)
	}
	// đứt giữa chừng: lấy model dự phòng
	if s, m, err := run(&liveStreamAI{chunks: map[string][]string{"nhanh": {c1}, "nhe": {b1}}, fail: "nhanh"}); err != nil || m != "nhe" || s != "nhanh 1xi,nhe 1xii" {
		t.Errorf("đứt giữa chừng: %q %q %v", s, m, err)
	}
}

func TestSaveLive(t *testing.T) {
	f := newFake()
	s := &Service{repo: f, now: time.Now}
	a := &actor.Actor{U: "an"}
	out := omap.Of("stage", "Báo giá", "insight", "x", "answers", []any{}, "ask", []any{"a?", "b?", "c?"}, "missing", []any{}, "engine", "gemini", "model", "m", "at", "t")
	s.saveLive(context.Background(), a, 7, out, time.Now())
	if len(f.liveSug) != 1 || out.Val("id") != float64(1) || f.liveSug[0].Val("khach_hang_id") != float64(7) {
		t.Fatalf("lưu: %v %s", f.liveSug, js(out))
	}
	if c := f.liveSug[0].Val("noi_dung").(*omap.Map); strings.Join(c.Keys(), ",") != "stage,insight,answers,ask,missing,model" {
		t.Errorf("nội dung lưu: %v", c.Keys())
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s.saveLive(ctx, a, 7, omap.Of("ask", []any{}), time.Now())
	if len(f.liveSug) != 1 {
		t.Error("người xem đã huỷ thì không lưu")
	}
	f.liveErr = errors.New("db")
	o2 := omap.Of("ask", []any{})
	if s.saveLive(context.Background(), a, 7, o2, time.Now()); o2.Has("id") {
		t.Error("lưu lỗi: không có id, không hỏng gợi ý")
	}
}

func TestClientContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	done := make(chan error, 1)
	started := make(chan struct{})
	e := gin.New()
	e.POST("/x", func(c *gin.Context) {
		// như middleware tenant: bỏ tín hiệu huỷ của request
		c.Request = c.Request.WithContext(context.WithoutCancel(c.Request.Context()))
		_, _ = io.ReadAll(c.Request.Body)
		ctx, stop := clientContext(c)
		defer stop()
		close(started)
		select {
		case <-ctx.Done():
			done <- nil
		case <-time.After(5 * time.Second):
			done <- errors.New("không huỷ")
		}
	})
	srv := httptest.NewServer(e)
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/x", strings.NewReader("{}"))
	go func() {
		if res, err := http.DefaultClient.Do(req); err == nil {
			res.Body.Close()
		}
	}()
	<-started
	cancel()
	if err := <-done; err != nil {
		t.Error("trình duyệt ngắt kết nối phải huỷ context")
	}
	// ResponseRecorder không hỗ trợ: vẫn dùng được, không panic
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/x", nil)
	ctx2, stop := clientContext(c)
	if ctx2.Err() != nil {
		t.Error("context chưa được huỷ")
	}
	stop()
}
