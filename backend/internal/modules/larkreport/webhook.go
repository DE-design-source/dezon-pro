package larkreport

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	hookPath      = "/open-apis/bot/v2/hook/"
	maxWebhookLen = 512
	postTimeout   = 10 * time.Second
	maxReplyBytes = 64 << 10
	maxErrLen     = 500
)

// hookHosts: chỉ 2 máy chủ bot tuỳ chỉnh của Lark (quốc tế) và Feishu (Trung Quốc). Không nhận địa chỉ khác để máy chủ
// không bị dùng gửi request tới mạng nội bộ (SSRF).
var hookHosts = map[string]bool{"open.larksuite.com": true, "open.feishu.cn": true}

var reHookToken = regexp.MustCompile(`^[A-Za-z0-9_-]{8,128}$`)

const msgBadWebhook = "Webhook URL phải dạng https://open.larksuite.com/open-apis/bot/v2/hook/<mã> " +
	"(hoặc https://open.feishu.cn/open-apis/bot/v2/hook/<mã>)"

// validateWebhook: raw phải đúng https://open.larksuite.com|open.feishu.cn/open-apis/bot/v2/hook/<token>, không cổng,
// không tài khoản, không query / fragment.
func validateWebhook(raw string) error {
	if raw == "" || len(raw) > maxWebhookLen || strings.TrimSpace(raw) != raw {
		return errors.New(msgBadWebhook)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || !hookHosts[u.Host] ||
		u.RawQuery != "" || u.Fragment != "" || strings.Contains(raw, "#") || u.RawPath != "" {
		return errors.New(msgBadWebhook)
	}
	tok, ok := strings.CutPrefix(u.Path, hookPath)
	if !ok || !reHookToken.MatchString(tok) {
		return errors.New(msgBadWebhook)
	}
	return nil
}

// maskWebhook: bản che để hiện trên giao diện, vd "https://open.larksuite.com/…/hook/****abcd" (4 ký tự cuối của mã).
func maskWebhook(raw string) string {
	if raw == "" {
		return ""
	}
	host := "open.larksuite.com"
	if u, err := url.Parse(raw); err == nil && hookHosts[u.Host] {
		host = u.Host
	}
	tail := ""
	if r := []rune(raw); len(r) > 8 {
		tail = string(r[len(r)-4:])
	}
	return "https://" + host + "/…/hook/****" + tail
}

// postCard: gửi 1 thẻ tương tác tới webhook bot Lark. Hết 10 giây, không theo chuyển hướng, đọc tối đa 64 KB trả lời;
// Lark trả code khác 0 -> lỗi kèm msg. Lỗi KHÔNG chứa URL (bỏ lớp *url.Error).
func (s *Service) postCard(ctx context.Context, hookURL string, card *omap.Map) error {
	// Report.Card() trả sẵn cả gói {msg_type, card}: gửi nguyên; chỉ phần thẻ thì bọc. Bọc 2 lần -> Lark báo
	// "parse card json err" (ErrCode 200621).
	payload := card
	if card == nil || !card.Has("msg_type") {
		payload = omap.Of("msg_type", "interactive", "card", card)
	}
	body, err := omap.Marshal(payload)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, postTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, hookURL, bytes.NewReader(body))
	if err != nil {
		return errors.New("Webhook URL không hợp lệ")
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	resp, err := s.client.Do(req)
	if err != nil {
		return safeNetErr(err)
	}
	defer resp.Body.Close()
	b, rerr := io.ReadAll(io.LimitReader(resp.Body, maxReplyBytes))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return errors.New("Lark trả HTTP " + strconv.Itoa(resp.StatusCode))
	}
	if rerr != nil {
		return errors.New("Không đọc được trả lời của Lark: " + safeNetErr(rerr).Error())
	}
	v, err := omap.Decode(b)
	m, _ := v.(*omap.Map)
	if err != nil || m == nil {
		return errors.New("Lark trả lời không phải JSON")
	}
	// bot v2 trả {"code":0,"msg":"success"}; bản cũ {"StatusCode":0,"StatusMessage":"success"}
	code, msg := m.Val("code"), m.Val("msg")
	if !m.Has("code") {
		code, msg = m.Val("StatusCode"), m.Val("StatusMessage")
	}
	if code == nil || jsval.ToNumber(code) == 0 {
		return nil
	}
	return errors.New(clip("Lark từ chối (mã " + jsval.ToString(code) + "): " + jsval.ToString(msg)))
}

// safeNetErr: bỏ lớp *url.Error (thông báo của nó có in nguyên URL = lộ mã webhook).
func safeNetErr(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		if ue.Timeout() {
			return errors.New("Lark không trả lời trong 10 giây")
		}
		if ue.Err != nil {
			return errors.New(clip("Không gửi được tới Lark: " + ue.Err.Error()))
		}
		return errors.New("Không gửi được tới Lark")
	}
	return errors.New(clip(err.Error()))
}

func clip(s string) string {
	if r := []rune(s); len(r) > maxErrLen {
		return string(r[:maxErrLen]) + "…"
	}
	return s
}

// newHTTPClient: client gửi webhook - không theo chuyển hướng (trả nguyên phản hồi 3xx), hết giờ 10 giây.
func newHTTPClient(base *http.Client) *http.Client {
	c := &http.Client{Timeout: postTimeout}
	if base != nil {
		cp := *base
		c = &cp
		if c.Timeout == 0 {
			c.Timeout = postTimeout
		}
	}
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return c
}
