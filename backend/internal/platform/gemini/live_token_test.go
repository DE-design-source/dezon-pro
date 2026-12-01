package gemini

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestCreateLiveToken(t *testing.T) {
	var method, path, query, key, ctype string
	var raw []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path, query = r.Method, r.URL.Path, r.URL.RawQuery
		key, ctype = r.Header.Get("x-goog-api-key"), r.Header.Get("Content-Type")
		raw, _ = io.ReadAll(r.Body)
		_, _ = w.Write([]byte(`{"name":" auth_tokens/abc "}`))
	}))
	defer srv.Close()
	c, _ := New(Config{APIKey: "bi-mat", BaseURL: srv.URL + "/v1beta/"})
	vn := time.FixedZone("VN", 7*3600)
	got, err := c.CreateLiveToken(context.Background(), LiveTokenConfig{
		Model: " models/gemini-x-live ", System: "Bạn là khách", Voice: "Kore",
		StartBy:   time.Date(2026, 12, 1, 15, 1, 0, 5e8, vn),
		ExpiresAt: time.Date(2026, 12, 1, 15, 20, 0, 0, vn),
	})
	if err != nil {
		t.Fatal(err)
	}
	want := LiveToken{Token: "auth_tokens/abc", WSURL: "ws" + strings.TrimPrefix(srv.URL, "http") + liveWSPath, Model: "gemini-x-live"}
	if got != want {
		t.Errorf("kết quả %+v, cần %+v", got, want)
	}
	if method != http.MethodPost || path != "/v1beta/auth_tokens" || query != "" || key != "bi-mat" || ctype != "application/json" {
		t.Errorf("yêu cầu %s %s?%s key %q ctype %q", method, path, query, key, ctype)
	}
	if strings.Contains(string(raw), "bi-mat") {
		t.Error("body lộ khoá")
	}
	sameJSON(t, raw, `{"uses":1,"expireTime":"2026-12-01T08:20:00Z","newSessionExpireTime":"2026-12-01T08:01:00Z",
		"bidiGenerateContentSetup":{"model":"models/gemini-x-live",
			"generationConfig":{"responseModalities":["AUDIO"],"speechConfig":{"voiceConfig":{"prebuiltVoiceConfig":{"voiceName":"Kore"}}}},
			"systemInstruction":{"parts":[{"text":"Bạn là khách"}]},
			"inputAudioTranscription":{},"outputAudioTranscription":{},"sessionResumption":{},
			"contextWindowCompression":{"slidingWindow":{}}}}`)
}

// Bỏ trống: model mặc định (không theo model của client), không gửi giọng / chỉ dẫn / hạn rỗng.
func TestCreateLiveTokenMacDinh(t *testing.T) {
	var raw []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ = io.ReadAll(r.Body)
		_, _ = w.Write([]byte(`{"name":"auth_tokens/abc"}`))
	}))
	defer srv.Close()
	c, _ := New(Config{APIKey: "bi-mat", Model: "gemini-chu", BaseURL: srv.URL})
	got, err := c.CreateLiveToken(context.Background(), LiveTokenConfig{})
	if err != nil || got.Model != DefaultVoiceModel {
		t.Fatalf("kết quả %+v %v", got, err)
	}
	sameJSON(t, raw, `{"uses":1,"bidiGenerateContentSetup":{"model":"models/gemini-3.8-live",
		"generationConfig":{"responseModalities":["AUDIO"]},
		"inputAudioTranscription":{},"outputAudioTranscription":{},"sessionResumption":{},
		"contextWindowCompression":{"slidingWindow":{}}}}`)
}

func TestCreateLiveTokenLoi(t *testing.T) {
	cases := []struct {
		name, body string
		code       int
		want       string
	}{
		{"http", `{"error":{"code":400,"message":"API key not valid. bi-mat"}}`, 400, "HTTP 400: API key not valid. ***"},
		{"http-kem-token", `{"name":"auth_tokens/lo","error":{"message":"hỏng auth_tokens/lo"}}`, 500, "HTTP 500: hỏng ***"},
		{"http-khong-json", `<html>bi-mat auth_tokens/lo</html>`, 503, "HTTP 503: Service Unavailable"},
		{"khong-json", `<html>auth_tokens/lo`, 200, "không phải JSON"},
		{"json-cut", `{"name":"auth_tokens/lo"`, 200, "không phải JSON"},
		{"sai-kieu", `{"name":123}`, 200, "không phải JSON"},
		{"khong-ten", `{}`, 200, "token rỗng"},
		{"ten-trang", `{"name":"  "}`, 200, "token rỗng"},
	}
	for _, tc := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.code)
			_, _ = w.Write([]byte(tc.body))
		}))
		c, _ := New(Config{APIKey: "bi-mat", BaseURL: srv.URL})
		got, err := c.CreateLiveToken(context.Background(), LiveTokenConfig{})
		srv.Close()
		if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "bi-mat") ||
			strings.Contains(err.Error(), "auth_tokens/lo") {
			t.Errorf("%s: lỗi %v, cần chứa %q, không lộ khoá / token", tc.name, err, tc.want)
		}
		if got != (LiveToken{}) {
			t.Errorf("%s: lỗi vẫn trả %+v", tc.name, got)
		}
	}
}

func TestCreateLiveTokenCtx(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		_, _ = w.Write([]byte(`{"name":"auth_tokens/abc"}`))
	}))
	c, _ := New(Config{APIKey: "bi-mat", BaseURL: srv.URL})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := c.CreateLiveToken(ctx, LiveTokenConfig{})
	if !errors.Is(err, context.Canceled) || strings.Contains(err.Error(), "bi-mat") {
		t.Errorf("huỷ trước: %v", err)
	}
	srv.Close()
	if calls != 0 {
		t.Errorf("đã huỷ vẫn gọi %d lần", calls)
	}

	started := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body) // đọc hết body thì máy chủ mới nhận ra client ngắt
		close(started)
		<-r.Context().Done()
	}))
	defer slow.Close()
	c, _ = New(Config{APIKey: "bi-mat", BaseURL: slow.URL, Timeout: 5 * time.Second})
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	go func() {
		<-started
		cancel()
	}()
	if _, err := c.CreateLiveToken(ctx, LiveTokenConfig{}); !errors.Is(err, context.Canceled) || strings.Contains(err.Error(), "bi-mat") {
		t.Errorf("huỷ giữa chừng: %v", err)
	}
}

func TestLiveWSURL(t *testing.T) {
	const tail = "/ws/google.ai.generativelanguage.v1beta.GenerativeService.BidiGenerateContentConstrained"
	for base, want := range map[string]string{
		defaultBaseURL:            "wss://generativelanguage.googleapis.com" + tail,
		"https://proxy.test:8443": "wss://proxy.test:8443" + tail,
		"http://127.0.0.1:9/a/b":  "ws://127.0.0.1:9" + tail,
	} {
		if got, err := liveWSURL(base); err != nil || got != want {
			t.Errorf("%s: %q %v, cần %q", base, got, err, want)
		}
	}
	for _, base := range []string{"", "khong-co-host", "ftp://h/x", "https://", "http://[::1"} {
		if got, err := liveWSURL(base); err == nil {
			t.Errorf("%q phải lỗi, được %q", base, got)
		}
	}
	c, _ := New(Config{APIKey: "bi-mat", BaseURL: "ftp://h"})
	if _, err := c.CreateLiveToken(context.Background(), LiveTokenConfig{}); err == nil || !strings.Contains(err.Error(), "địa chỉ API sai") {
		t.Errorf("base sai: %v", err)
	}
}

func sameJSON(t *testing.T, got []byte, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatalf("JSON gửi đi hỏng: %v", err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("body:\n got %s\nwant %s", got, want)
	}
}
