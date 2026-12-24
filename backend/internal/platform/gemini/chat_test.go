package gemini

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"qspro-backend/internal/shared/omap"
)

// chatSrv: máy chủ giả ghi lại từng body gửi tới và trả lần lượt các phản hồi (hết danh sách thì lặp phản hồi cuối).
type chatSrv struct {
	mu     sync.Mutex
	bodies []map[string]any
	raws   []string
	paths  []string
	keys   []string
	codes  []int
	resps  []string
}

func (s *chatSrv) start(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		s.mu.Lock()
		i := len(s.bodies)
		s.bodies = append(s.bodies, m)
		s.raws = append(s.raws, string(b))
		s.paths = append(s.paths, r.URL.Path)
		s.keys = append(s.keys, r.Header.Get("x-goog-api-key"))
		if i >= len(s.resps) {
			i = len(s.resps) - 1
		}
		code, resp := 200, s.resps[i]
		if i < len(s.codes) && s.codes[i] != 0 {
			code = s.codes[i]
		}
		s.mu.Unlock()
		w.WriteHeader(code)
		_, _ = w.Write([]byte(resp))
	}))
	t.Cleanup(srv.Close)
	return srv
}

var testTools = []Tool{
	{Name: "lineSummary", Description: "Tóm tắt bóc tách", Parameters: &Schema{Type: TypeObject,
		Properties: map[string]*Schema{"projectCode": {Type: TypeString}, "limit": {Type: TypeInteger}},
		Required:   []string{"projectCode"}}},
	{Name: "listProjects", Description: "Danh sách dự án"},
}

func asMap(v any) map[string]any { m, _ := v.(map[string]any); return m }
func asArr(v any) []any          { a, _ := v.([]any); return a }

func TestChatToolVong(t *testing.T) {
	s := &chatSrv{resps: []string{
		`{"candidates":[{"content":{"role":"model","parts":[
			{"text":"đang nghĩ","thought":true},
			{"functionCall":{"id":"c1","name":"lineSummary","args":{"projectCode":"DA-1","limit":5}},"thoughtSignature":"SIG123"}
		]},"finishReason":"STOP"}],
		"usageMetadata":{"promptTokenCount":11,"candidatesTokenCount":7,"thoughtsTokenCount":3,"totalTokenCount":21}}`,
		`{"candidates":[{"content":{"parts":[{"text":"  Tổng 1.000 đ  "}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":30,"candidatesTokenCount":4,"totalTokenCount":34}}`,
	}}
	srv := s.start(t)
	c, _ := New(Config{APIKey: "bi-mat", Model: "gemini-x", BaseURL: srv.URL})
	hist := []Message{
		{Role: RoleUser, Text: "câu cũ"},
		{Role: RoleModel, Text: "trả lời cũ"},
		{Role: RoleUser, Text: "Tổng bao nhiêu?"},
	}
	rep, err := c.Chat(context.Background(), "", "hệ thống", hist, testTools, ChatOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if s.paths[0] != "/models/gemini-x:generateContent" || s.keys[0] != "bi-mat" {
		t.Errorf("path %q key %q", s.paths[0], s.keys[0])
	}
	if strings.Contains(s.raws[0], "bi-mat") {
		t.Error("body lộ khoá")
	}
	b0 := s.bodies[0]
	if si := asMap(b0["systemInstruction"]); si == nil || asMap(asArr(si["parts"])[0])["text"] != "hệ thống" {
		t.Errorf("systemInstruction %v", b0["systemInstruction"])
	}
	decls := asArr(asMap(asArr(b0["tools"])[0])["functionDeclarations"])
	if len(decls) != 2 || asMap(decls[0])["name"] != "lineSummary" || asMap(asMap(decls[0])["parameters"])["type"] != "OBJECT" {
		t.Fatalf("functionDeclarations %v", decls)
	}
	props := asMap(asMap(asMap(decls[0])["parameters"])["properties"])
	if asMap(props["projectCode"])["type"] != "STRING" || asMap(props["limit"])["type"] != "INTEGER" {
		t.Errorf("properties %v", props)
	}
	if _, ok := asMap(decls[1])["parameters"]; ok {
		t.Error("tool không tham số không được gửi parameters")
	}
	if mode := asMap(asMap(b0["toolConfig"])["functionCallingConfig"])["mode"]; mode != "AUTO" {
		t.Errorf("mode %v", mode)
	}
	gc := asMap(b0["generationConfig"])
	if _, ok := gc["responseMimeType"]; ok {
		t.Error("Chat không được ép responseMimeType")
	}
	if gc["temperature"] != 0.2 || gc["maxOutputTokens"] != float64(2048) {
		t.Errorf("generationConfig %v", gc)
	}
	if _, ok := gc["thinkingConfig"]; ok {
		t.Error("Thinking rỗng không được gửi thinkingConfig")
	}
	cs := asArr(b0["contents"])
	if len(cs) != 3 || asMap(cs[1])["role"] != "model" || asMap(asArr(asMap(cs[1])["parts"])[0])["text"] != "trả lời cũ" {
		t.Errorf("contents %v", cs)
	}

	if len(rep.Calls) != 1 || rep.Calls[0].ID != "c1" || rep.Calls[0].Name != "lineSummary" ||
		rep.Calls[0].Args["projectCode"] != "DA-1" || rep.Calls[0].Args["limit"] != float64(5) {
		t.Fatalf("calls %+v", rep.Calls)
	}
	if rep.Text != "" {
		t.Errorf("phần thought không được vào Text: %q", rep.Text)
	}
	if rep.Usage != (Usage{In: 11, Out: 7, Thinking: 3, Total: 21}) || rep.FinishReason != "STOP" {
		t.Errorf("usage %+v finish %q", rep.Usage, rep.FinishReason)
	}

	res := omap.Of("z", 1.0, "a", "x", "m", true)
	hist = append(hist, rep.Turn, Message{Role: RoleUser, Results: []FunctionResult{{ID: "c1", Name: "lineSummary", Response: res}}})
	rep2, err := c.Chat(context.Background(), "", "hệ thống", hist, testTools, ChatOptions{})
	if err != nil || rep2.Text != "Tổng 1.000 đ" || len(rep2.Calls) != 0 {
		t.Fatalf("lượt 2: %+v %v", rep2, err)
	}
	cs = asArr(s.bodies[1]["contents"])
	if len(cs) != 5 {
		t.Fatalf("contents lượt 2: %d", len(cs))
	}
	mp := asArr(asMap(cs[3])["parts"])
	if asMap(cs[3])["role"] != "model" || len(mp) != 2 || asMap(mp[1])["thoughtSignature"] != "SIG123" ||
		asMap(mp[0])["thought"] != true || asMap(asMap(mp[1])["functionCall"])["name"] != "lineSummary" {
		t.Errorf("lượt model gửi lại không nguyên văn: %v", cs[3])
	}
	fr := asMap(asMap(asArr(asMap(cs[4])["parts"])[0])["functionResponse"])
	if asMap(cs[4])["role"] != "user" || fr["name"] != "lineSummary" || fr["id"] != "c1" || asMap(fr["response"])["a"] != "x" {
		t.Errorf("functionResponse %v", cs[4])
	}
	if !strings.Contains(s.raws[1], `"response":{"z":1,"a":"x","m":true}`) {
		t.Errorf("*omap.Map phải giữ thứ tự khoá: %s", s.raws[1])
	}
}

func TestChatNoToolsThinkingMaxOut(t *testing.T) {
	s := &chatSrv{resps: []string{`{"candidates":[{"content":{"parts":[{"text":"ok"}]}}]}`}}
	srv := s.start(t)
	c, _ := New(Config{APIKey: "k", BaseURL: srv.URL})
	_, err := c.Chat(context.Background(), "models/gemini-y", "", []Message{{Role: RoleUser, Text: "hi"}}, testTools,
		ChatOptions{NoTools: true, MaxOutputTokens: 100, Thinking: "low"})
	if err != nil {
		t.Fatal(err)
	}
	b := s.bodies[0]
	if s.paths[0] != "/models/gemini-y:generateContent" {
		t.Errorf("path %q", s.paths[0])
	}
	if mode := asMap(asMap(b["toolConfig"])["functionCallingConfig"])["mode"]; mode != "NONE" {
		t.Errorf("mode %v", mode)
	}
	if len(asArr(b["tools"])) != 1 {
		t.Error("NoTools vẫn phải gửi tools")
	}
	gc := asMap(b["generationConfig"])
	if gc["maxOutputTokens"] != float64(100) || asMap(gc["thinkingConfig"])["thinkingLevel"] != "low" {
		t.Errorf("generationConfig %v", gc)
	}
	if _, ok := b["systemInstruction"]; ok {
		t.Error("system rỗng không gửi systemInstruction")
	}

	s2 := &chatSrv{resps: []string{`{"candidates":[{"content":{"parts":[{"text":"ok"}]}}]}`}}
	srv2 := s2.start(t)
	c2, _ := New(Config{APIKey: "k", BaseURL: srv2.URL})
	if _, err := c2.Chat(context.Background(), "", "", []Message{{Role: RoleUser, Text: "hi"}}, nil, ChatOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, ok := s2.bodies[0]["tools"]; ok {
		t.Error("không có tools thì không gửi tools")
	}
	if _, ok := s2.bodies[0]["toolConfig"]; ok {
		t.Error("không có tools thì không gửi toolConfig")
	}
}

func TestChatResultBoc(t *testing.T) {
	s := &chatSrv{resps: []string{`{"candidates":[{"content":{"parts":[{"text":"ok"}]}}]}`}}
	srv := s.start(t)
	c, _ := New(Config{APIKey: "k", BaseURL: srv.URL})
	hist := []Message{
		{Role: RoleUser, Text: "hỏi"},
		ModelTurn("", FunctionCall{Name: "a"}, FunctionCall{Name: "b"}, FunctionCall{Name: "c"}, FunctionCall{Name: "d"}),
		{Role: RoleUser, Results: []FunctionResult{
			{Name: "a", Response: []any{1.0, 2.0}},
			{Name: "b", Response: "chữ"},
			{Name: "c", Response: nil},
			{Name: "d", Response: map[string]any{"error": "Bạn không có quyền xem tab Bóc tách"}},
		}},
	}
	if _, err := c.Chat(context.Background(), "", "", hist, testTools, ChatOptions{}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`{"functionResponse":{"name":"a","response":{"result":[1,2]}}}`,
		`{"functionResponse":{"name":"b","response":{"result":"chữ"}}}`,
		`{"functionResponse":{"name":"c","response":{"result":null}}}`,
		`{"functionResponse":{"name":"d","response":{"error":"Bạn không có quyền xem tab Bóc tách"}}}`,
		`{"functionCall":{"name":"a","args":{}}}`,
	} {
		if !strings.Contains(s.raws[0], want) {
			t.Errorf("thiếu %s trong %s", want, s.raws[0])
		}
	}
}

func TestModelTurn(t *testing.T) {
	m := ModelTurn("xin chào", FunctionCall{ID: "x1", Name: "getProject", Args: map[string]any{"projectCode": "DA-2"}})
	if m.Role != RoleModel || m.Text != "xin chào" || len(m.raw) != 2 {
		t.Fatalf("%+v", m)
	}
	if string(m.raw[0]) != `{"text":"xin chào"}` ||
		string(m.raw[1]) != `{"functionCall":{"id":"x1","name":"getProject","args":{"projectCode":"DA-2"}}}` {
		t.Errorf("raw %s | %s", m.raw[0], m.raw[1])
	}
	if m2 := ModelTurn("", FunctionCall{Name: "listProjects"}); len(m2.raw) != 1 || string(m2.raw[0]) != `{"functionCall":{"name":"listProjects","args":{}}}` {
		t.Errorf("không chữ: %+v", m2)
	}
}

func TestChatLoi(t *testing.T) {
	cases := []struct {
		name, body string
		code       int
		want       string
	}{
		{"http", `{"error":{"code":400,"message":"API key not valid. bi-mat","status":"INVALID_ARGUMENT"}}`, 400, "gemini: HTTP 400: API key not valid. ***"},
		{"http-khong-json", `<html>`, 503, "gemini: HTTP 503: Service Unavailable"},
		{"chan", `{"promptFeedback":{"blockReason":"SAFETY"}}`, 200, "gemini: yêu cầu bị chặn (SAFETY)"},
		{"rong", `{"candidates":[]}`, 200, "gemini: không có kết quả"},
		{"khong-json", `<html>`, 200, "gemini: phản hồi không phải JSON"},
		{"chu-rong", `{"candidates":[{"content":{"parts":[{"text":"  "},{"text":"nghĩ","thought":true}]},"finishReason":"MAX_TOKENS"}]}`, 200, "gemini: kết quả rỗng (MAX_TOKENS)"},
	}
	for _, tc := range cases {
		s := &chatSrv{codes: []int{tc.code}, resps: []string{tc.body}}
		srv := s.start(t)
		c, _ := New(Config{APIKey: "bi-mat", BaseURL: srv.URL})
		_, err := c.Chat(context.Background(), "", "", []Message{{Role: RoleUser, Text: "x"}}, nil, ChatOptions{})
		if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "bi-mat") {
			t.Errorf("%s: lỗi %v, cần chứa %q và không lộ khoá", tc.name, err, tc.want)
		}
	}

	c, _ := New(Config{APIKey: "bi-mat", BaseURL: "http://127.0.0.1:9"})
	u := Message{Role: RoleUser, Text: "x"}
	inputs := []struct {
		name  string
		hist  []Message
		tools []Tool
		want  string
	}{
		{"hoi-thoai-rong", nil, nil, "gemini: hội thoại rỗng"},
		{"vai-tro", []Message{{Role: "ai", Text: "x"}}, nil, "gemini: vai trò không hợp lệ"},
		{"user-rong", []Message{{Role: RoleUser, Text: "  "}}, nil, "gemini: lượt user phải có chữ hoặc kết quả công cụ"},
		{"user-ca-hai", []Message{{Role: RoleUser, Text: "x", Results: []FunctionResult{{Name: "a"}}}}, nil, "gemini: lượt user phải có chữ hoặc kết quả công cụ"},
		{"ten-tool", []Message{u}, []Tool{{Name: "bad-name"}}, "gemini: tên công cụ không hợp lệ: bad-name"},
		{"ten-tool-so", []Message{u}, []Tool{{Name: "1abc"}}, "gemini: tên công cụ không hợp lệ: 1abc"},
		{"model-rong", []Message{u, {Role: RoleModel}}, nil, "gemini: lượt model rỗng"},
	}
	for _, tc := range inputs {
		_, err := c.Chat(context.Background(), "", "", tc.hist, tc.tools, ChatOptions{})
		if err == nil || err.Error() != tc.want {
			t.Errorf("%s: lỗi %v, cần %q", tc.name, err, tc.want)
		}
	}
}

func TestChatLuiThinking(t *testing.T) {
	s := &chatSrv{
		codes: []int{400, 200, 200},
		resps: []string{`{"error":{"code":400,"message":"Thinking level is not supported for this model."}}`,
			`{"candidates":[{"content":{"parts":[{"text":"ok"}]}}]}`},
	}
	srv := s.start(t)
	c, _ := New(Config{APIKey: "bi-mat", Model: "gemini-old", BaseURL: srv.URL})
	h := []Message{{Role: RoleUser, Text: "hi"}}
	rep, err := c.Chat(context.Background(), "", "", h, nil, ChatOptions{Thinking: "low"})
	if err != nil || rep.Text != "ok" {
		t.Fatalf("%+v %v", rep, err)
	}
	if len(s.bodies) != 2 {
		t.Fatalf("phải gọi 2 lần, gọi %d", len(s.bodies))
	}
	if _, ok := asMap(s.bodies[0]["generationConfig"])["thinkingConfig"]; !ok {
		t.Error("lần 1 phải có thinkingConfig")
	}
	if _, ok := asMap(s.bodies[1]["generationConfig"])["thinkingConfig"]; ok {
		t.Error("lần 2 không được có thinkingConfig")
	}
	if _, err := c.Chat(context.Background(), "models/gemini-old", "", h, nil, ChatOptions{Thinking: "low"}); err != nil {
		t.Fatal(err)
	}
	if len(s.bodies) != 3 {
		t.Fatalf("lần sau phải gọi thẳng 1 lần, tổng %d", len(s.bodies))
	}
	if _, ok := asMap(s.bodies[2]["generationConfig"])["thinkingConfig"]; ok {
		t.Error("model đã nhớ không nhận thinking: không gửi thinkingConfig")
	}

	// 400 không nói tới thinking: trả lỗi luôn, không gọi lại.
	s2 := &chatSrv{codes: []int{400}, resps: []string{`{"error":{"code":400,"message":"bad request"}}`}}
	srv2 := s2.start(t)
	c2, _ := New(Config{APIKey: "k", BaseURL: srv2.URL})
	if _, err := c2.Chat(context.Background(), "", "", h, nil, ChatOptions{Thinking: "low"}); err == nil || len(s2.bodies) != 1 {
		t.Errorf("lỗi %v, số lần gọi %d", err, len(s2.bodies))
	}
}

func TestChatLuiThinkingMediumHigh(t *testing.T) {
	h := []Message{{Role: RoleUser, Text: "hi"}}
	// medium -> 400 thinking -> lùi về low; lần sau gọi thẳng low (tổng 3 request)
	sm := &chatSrv{
		codes: []int{400, 200, 200},
		resps: []string{
			`{"error":{"code":400,"message":"Thinking level MEDIUM is not supported"}}`,
			`{"candidates":[{"content":{"parts":[{"text":"ok"}]}}]}`,
		},
	}
	srvm := sm.start(t)
	cm, _ := New(Config{APIKey: "bi-mat", Model: "gemini-med", BaseURL: srvm.URL})
	rep, err := cm.Chat(context.Background(), "", "", h, nil, ChatOptions{Thinking: "medium"})
	if err != nil || rep.Text != "ok" {
		t.Fatalf("medium lượt 1: %+v %v", rep, err)
	}
	if len(sm.bodies) != 2 {
		t.Fatalf("medium lượt 1 phải gọi 2 lần, gọi %d", len(sm.bodies))
	}
	if lv := asMap(asMap(sm.bodies[0]["generationConfig"])["thinkingConfig"])["thinkingLevel"]; lv != "medium" {
		t.Errorf("lần 1 thinkingLevel = %v, muốn medium", lv)
	}
	if lv := asMap(asMap(sm.bodies[1]["generationConfig"])["thinkingConfig"])["thinkingLevel"]; lv != "low" {
		t.Errorf("lần 2 thinkingLevel = %v, muốn low", lv)
	}
	if _, err := cm.Chat(context.Background(), "", "", h, nil, ChatOptions{Thinking: "medium"}); err != nil {
		t.Fatalf("medium lượt 2: %v", err)
	}
	if len(sm.bodies) != 3 {
		t.Fatalf("medium lượt 2 phải gọi thẳng 1 lần, tổng %d", len(sm.bodies))
	}
	if lv := asMap(asMap(sm.bodies[2]["generationConfig"])["thinkingConfig"])["thinkingLevel"]; lv != "low" {
		t.Errorf("lần 3 thinkingLevel = %v, muốn low", lv)
	}

	// high -> 400 (high) -> 400 (medium) -> 200 (low); lần sau gọi thẳng low (1 request)
	sh := &chatSrv{
		codes: []int{400, 400, 200, 200},
		resps: []string{
			`{"error":{"code":400,"message":"Thinking level HIGH is not supported"}}`,
			`{"error":{"code":400,"message":"Thinking level MEDIUM is not supported"}}`,
			`{"candidates":[{"content":{"parts":[{"text":"ok"}]}}]}`,
		},
	}
	srvh := sh.start(t)
	ch, _ := New(Config{APIKey: "bi-mat", Model: "gemini-high", BaseURL: srvh.URL})
	rep, err = ch.Chat(context.Background(), "", "", h, nil, ChatOptions{Thinking: "high"})
	if err != nil || rep.Text != "ok" {
		t.Fatalf("high lượt 1: %+v %v", rep, err)
	}
	if len(sh.bodies) != 3 {
		t.Fatalf("high lượt 1 phải gọi 3 lần, gọi %d", len(sh.bodies))
	}
	for i, want := range []string{"high", "medium", "low"} {
		if lv := asMap(asMap(sh.bodies[i]["generationConfig"])["thinkingConfig"])["thinkingLevel"]; lv != want {
			t.Errorf("high lần %d thinkingLevel = %v, muốn %s", i+1, lv, want)
		}
	}
	if _, err := ch.Chat(context.Background(), "", "", h, nil, ChatOptions{Thinking: "high"}); err != nil {
		t.Fatalf("high lượt 2: %v", err)
	}
	if len(sh.bodies) != 4 {
		t.Fatalf("high lượt 2 phải gọi thẳng 1 lần, tổng %d", len(sh.bodies))
	}
	if lv := asMap(asMap(sh.bodies[3]["generationConfig"])["thinkingConfig"])["thinkingLevel"]; lv != "low" {
		t.Errorf("high lần 4 thinkingLevel = %v, muốn low", lv)
	}
}
