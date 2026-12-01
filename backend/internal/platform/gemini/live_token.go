package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// DefaultVoiceModel: model nói chuyện trực tiếp khi không đặt GEMINI_VOICE_MODEL.
	DefaultVoiceModel = "gemini-3.8-live"
	liveWSPath        = "/ws/google.ai.generativelanguage.v1beta.GenerativeService.BidiGenerateContentConstrained"
)

// LiveTokenConfig: phiên nói chuyện trực tiếp (Gemini Live API) mà token tạm được phép mở. Mọi thiết lập khoá ở máy chủ.
type LiveTokenConfig struct {
	Model     string // rỗng = DefaultVoiceModel
	System    string
	Voice     string    // tên giọng dựng sẵn của Gemini, rỗng = mặc định
	StartBy   time.Time // hạn mở phiên
	ExpiresAt time.Time // hạn dùng token
}

// LiveToken: token dùng 1 lần cho trình duyệt; WSURL chưa kèm token (giao diện nối ?access_token=).
type LiveToken struct {
	Token, WSURL, Model string
}

type liveTokenRequest struct {
	Uses                 int            `json:"uses"`
	ExpireTime           string         `json:"expireTime,omitempty"`           // trống = Google tự đặt (30 phút)
	NewSessionExpireTime string         `json:"newSessionExpireTime,omitempty"` // trống = Google tự đặt (60 giây)
	Setup                map[string]any `json:"bidiGenerateContentSetup"`
}

// CreateLiveToken xin Google token tạm để trình duyệt nối thẳng Live API, khoá API không rời máy chủ.
//
// Không gửi fieldMask: có bidiGenerateContentSetup thì Google lấy trọn setup trong token và bỏ qua setup của kết nối, nên
// trình duyệt không đổi được chỉ dẫn. Mặt trái: sessionResumption.handle client gửi khi nối lại có thể cũng bị bỏ qua;
// thử thật mà thấy vậy thì dùng fieldMask (chỉ khoá các trường còn lại).
func (c *Client) CreateLiveToken(ctx context.Context, cfg LiveTokenConfig) (LiveToken, error) {
	model := strings.TrimPrefix(strings.TrimSpace(cfg.Model), "models/")
	if model == "" {
		model = DefaultVoiceModel
	}
	ws, err := liveWSURL(c.base)
	if err != nil {
		return LiveToken{}, err
	}
	gen := map[string]any{"responseModalities": []string{"AUDIO"}}
	if v := strings.TrimSpace(cfg.Voice); v != "" {
		gen["speechConfig"] = map[string]any{"voiceConfig": map[string]any{"prebuiltVoiceConfig": map[string]any{"voiceName": v}}}
	}
	setup := map[string]any{
		"model":                    "models/" + model,
		"generationConfig":         gen,
		"inputAudioTranscription":  map[string]any{},
		"outputAudioTranscription": map[string]any{},
		"sessionResumption":        map[string]any{},
		"contextWindowCompression": map[string]any{"slidingWindow": map[string]any{}},
	}
	if cfg.System != "" {
		setup["systemInstruction"] = content{Parts: []part{{Text: cfg.System}}}
	}
	b, err := json.Marshal(liveTokenRequest{Uses: 1, ExpireTime: rfc3339(cfg.ExpiresAt), NewSessionExpireTime: rfc3339(cfg.StartBy), Setup: setup})
	if err != nil {
		return LiveToken{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/auth_tokens", bytes.NewReader(b))
	if err != nil {
		return LiveToken{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.key)
	res, err := c.http.Do(req)
	if err != nil {
		return LiveToken{}, fmt.Errorf("gemini: không gọi được API: %w", scrub(err, c.key))
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		return LiveToken{}, fmt.Errorf("gemini: đọc phản hồi lỗi: %w", scrub(err, c.key))
	}
	var out struct {
		Name  string `json:"name"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	jerr := json.Unmarshal(raw, &out)
	token := strings.TrimSpace(out.Name)
	if res.StatusCode/100 != 2 {
		msg := http.StatusText(res.StatusCode)
		if jerr == nil && out.Error != nil && out.Error.Message != "" {
			msg = out.Error.Message
		}
		msg = strings.ReplaceAll(msg, c.key, "***")
		if token != "" {
			msg = strings.ReplaceAll(msg, token, "***")
		}
		return LiveToken{}, fmt.Errorf("gemini: HTTP %d: %s", res.StatusCode, msg)
	}
	if jerr != nil {
		return LiveToken{}, errors.New("gemini: phản hồi không phải JSON")
	}
	if token == "" {
		return LiveToken{}, errors.New("gemini: token rỗng")
	}
	return LiveToken{Token: token, WSURL: ws, Model: model}, nil
}

func rfc3339(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// liveWSURL đổi địa chỉ API sang địa chỉ WebSocket của Live API (cùng máy chủ; http -> ws cho test).
func liveWSURL(base string) (string, error) {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return "", errors.New("gemini: địa chỉ API sai")
	}
	switch u.Scheme {
	case "https":
		return "wss://" + u.Host + liveWSPath, nil
	case "http":
		return "ws://" + u.Host + liveWSPath, nil
	}
	return "", errors.New("gemini: địa chỉ API sai")
}
