package larkreport

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"qspro-backend/internal/shared/omap"
)

const coreHook = "https://open.larksuite.com/open-apis/bot/v2/hook/0a1b2c3d-1111-2222-3333-44445555abcd"

func TestValidateWebhook(t *testing.T) {
	ok := []string{
		coreHook,
		"https://open.feishu.cn/open-apis/bot/v2/hook/abcdef0123456789",
	}
	for _, u := range ok {
		if err := validateWebhook(u); err != nil {
			t.Errorf("%s: cần hợp lệ, lỗi %v", u, err)
		}
	}
	bad := []string{
		"",
		" " + coreHook,
		coreHook + " ",
		"http://open.larksuite.com/open-apis/bot/v2/hook/0a1b2c3d-1111",
		"https://open.larksuite.com.evil.com/open-apis/bot/v2/hook/0a1b2c3d-1111",
		"https://evil.com/open-apis/bot/v2/hook/0a1b2c3d-1111",
		"https://open.larksuite.com:8443/open-apis/bot/v2/hook/0a1b2c3d-1111",
		"https://user:pw@open.larksuite.com/open-apis/bot/v2/hook/0a1b2c3d-1111",
		coreHook + "?x=1",
		coreHook + "#x",
		"https://open.larksuite.com/open-apis/bot/v2/hook/",
		"https://open.larksuite.com/open-apis/bot/v2/hook/abc",
		"https://open.larksuite.com/open-apis/bot/v2/hook/abcdefgh/more",
		"https://open.larksuite.com/open-apis/bot/v1/hook/abcdefgh1234",
		"https://open.larksuite.com/open-apis/bot/v2/hook/abcd%2Fefgh1234",
		"https://open.larksuite.com/open-apis/bot/v2/hook/" + strings.Repeat("a", 600),
		"https://127.0.0.1/open-apis/bot/v2/hook/abcdefgh1234",
	}
	for _, u := range bad {
		if err := validateWebhook(u); err == nil {
			t.Errorf("%q: cần bị từ chối", u)
		} else if err.Error() != msgBadWebhook {
			t.Errorf("%q: thông báo %q", u, err)
		}
	}
}

func TestMaskWebhook(t *testing.T) {
	cases := map[string]string{
		coreHook: "https://open.larksuite.com/…/hook/****abcd",
		"https://open.feishu.cn/open-apis/bot/v2/hook/abcdef0123456789": "https://open.feishu.cn/…/hook/****6789",
		"https://evil.com/x/12345678wxyz":                               "https://open.larksuite.com/…/hook/****wxyz",
		"short":                                                         "https://open.larksuite.com/…/hook/****",
		"":                                                              "",
	}
	for in, want := range cases {
		if got := maskWebhook(in); got != want {
			t.Errorf("maskWebhook(%q) = %q, cần %q", in, got, want)
		}
	}
	if strings.Contains(maskWebhook(coreHook), "0a1b2c3d") {
		t.Error("bản che lộ mã webhook")
	}
}

func coreHookService() *Service {
	return &Service{client: newHTTPClient(nil), validateURL: func(string) error { return nil }, now: time.Now}
}

func TestPostCardOK(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = r.Method + " " + r.Header.Get("Content-Type") + " " + string(b)
		_, _ = io.WriteString(w, `{"code":0,"msg":"success","data":{}}`)
	}))
	defer srv.Close()
	card := omap.Of("header", omap.Of("title", "x"))
	if err := coreHookService().postCard(context.Background(), srv.URL+"/hook/abc", card); err != nil {
		t.Fatal(err)
	}
	want := `POST application/json; charset=utf-8 {"msg_type":"interactive","card":{"header":{"title":"x"}}}`
	if got != want {
		t.Errorf("request\n có:  %s\n cần: %s", got, want)
	}
}

func TestPostCardErrors(t *testing.T) {
	hit := 0
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit++ }))
	defer target.Close()
	cases := []struct {
		name   string
		status int
		body   string
		loc    string
		want   string
	}{
		{"lark code", 200, `{"code":19001,"msg":"param invalid: incoming webhook access token invalid"}`, "",
			"Lark từ chối (mã 19001): param invalid: incoming webhook access token invalid"},
		{"bản cũ StatusCode", 200, `{"StatusCode":9499,"StatusMessage":"Bad Request"}`, "", "Lark từ chối (mã 9499): Bad Request"},
		{"bản cũ ok", 200, `{"StatusCode":0,"StatusMessage":"success"}`, "", ""},
		{"http 500", 500, `oops`, "", "Lark trả HTTP 500"},
		{"không JSON", 200, `<html>`, "", "Lark trả lời không phải JSON"},
		{"chuyển hướng", 302, ``, target.URL, "Lark trả HTTP 302"},
	}
	for _, c := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if c.loc != "" {
				w.Header().Set("Location", c.loc)
			}
			w.WriteHeader(c.status)
			_, _ = io.WriteString(w, c.body)
		}))
		err := coreHookService().postCard(context.Background(), srv.URL+"/hook/secret-token", omap.New())
		srv.Close()
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != c.want {
			t.Errorf("%s: lỗi %q, cần %q", c.name, got, c.want)
		}
	}
	if hit != 0 {
		t.Error("không được theo chuyển hướng")
	}
}

// Lỗi mạng không được in URL (mã webhook nằm trong URL).
func TestPostCardNetErrorHidesURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	u := srv.URL + "/open-apis/bot/v2/hook/very-secret-token"
	srv.Close()
	err := coreHookService().postCard(context.Background(), u, omap.New())
	if err == nil {
		t.Fatal("cần lỗi khi máy chủ đã đóng")
	}
	if strings.Contains(err.Error(), "very-secret-token") || strings.Contains(err.Error(), srv.URL) {
		t.Errorf("lỗi lộ URL: %s", err)
	}
	if !strings.HasPrefix(err.Error(), "Không gửi được tới Lark") {
		t.Errorf("lỗi %q", err)
	}
}

func TestPostCardReplyCap(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"code":0,"msg":"`+strings.Repeat("a", maxReplyBytes)+`"}`)
	}))
	defer srv.Close()
	// trả lời bị cắt ở 64 KB -> không còn là JSON hợp lệ
	if err := coreHookService().postCard(context.Background(), srv.URL, omap.New()); err == nil ||
		err.Error() != "Lark trả lời không phải JSON" {
		t.Errorf("lỗi %v", err)
	}
}

func TestNewHTTPClient(t *testing.T) {
	c := newHTTPClient(nil)
	if c.Timeout != postTimeout || c.CheckRedirect == nil {
		t.Errorf("client mặc định: timeout %v, redirect %v", c.Timeout, c.CheckRedirect != nil)
	}
	base := &http.Client{}
	c = newHTTPClient(base)
	if c == base || c.Timeout != postTimeout || c.CheckRedirect == nil || base.CheckRedirect != nil {
		t.Error("client truyền vào phải được sao chép và ép không chuyển hướng")
	}
}

// Report.Card() trả sẵn {msg_type, card}: postCard gửi nguyên, không bọc thêm lớp (Lark báo "parse card json err").
func TestPostCardFullReportCard(t *testing.T) {
	var got []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ = io.ReadAll(r.Body)
		_, _ = io.WriteString(w, `{"code":0,"msg":"success","data":{}}`)
	}))
	defer srv.Close()
	rep := &Report{CompanyName: "Dezon", ChannelName: "demo", Sections: []Section{{Key: KeySpMoi, Label: ContentLabel[KeySpMoi]}}}
	if err := coreHookService().postCard(context.Background(), srv.URL+"/hook/abc", rep.Card()); err != nil {
		t.Fatal(err)
	}
	v, err := omap.Decode(got)
	if err != nil {
		t.Fatal(err)
	}
	m, _ := v.(*omap.Map)
	if m == nil || m.Val("msg_type") != "interactive" {
		t.Fatalf("payload: %s", got)
	}
	c, _ := m.Val("card").(*omap.Map)
	if c == nil || c.Has("msg_type") || c.Has("card") || !c.Has("header") || !c.Has("elements") {
		t.Errorf("card bị bọc sai: %s", got)
	}
}
