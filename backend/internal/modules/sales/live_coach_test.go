package sales

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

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
		_, m, err := (&Service{ai: f, liveModel: x.live, liveBackup: x.backup}).liveAsk(context.Background(), "p", normal)
		if err != nil || m != x.want || f.calls() != x.calls || time.Since(t0) > liveHedge+time.Second {
			t.Errorf("%+v: model %q gọi %v lỗi %v sau %v", x, m, f.calls(), err, time.Since(t0))
		}
	}
	// model nhanh chậm hơn mốc gọi song song nhưng vẫn xong trước model nhẹ: dùng model nhanh
	f := &liveFakeAI{slow: map[string]time.Duration{"nhanh": liveHedge + 100*time.Millisecond, "nhe": 2 * time.Second}}
	if _, m, err := (&Service{ai: f, liveModel: "nhanh", liveBackup: "nhe"}).liveAsk(context.Background(), "p", normal); err != nil || m != "nhanh" {
		t.Errorf("nhanh xong trước: %q %v", m, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	f = &liveFakeAI{bad: "[nhanh]"}
	if _, _, err := (&Service{ai: f, liveModel: "nhanh", liveBackup: "nhe"}).liveAsk(ctx, "p", normal); err == nil || f.calls() != "nhanh" {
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
