package requests

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

type requestCursorPos struct {
	CreatedAt string
	ID        string
}

type cursorPayload struct {
	V         int    `json:"v"`
	Kind      string `json:"kind"`
	Company   string `json:"company"`
	User      string `json:"user"`
	Filter    string `json:"filter"`
	CreatedAt string `json:"createdAt"`
	ID        string `json:"id"`
}

func requestCursorKey(secret string) []byte {
	sum := sha256.Sum256([]byte("requests-cursor-v1\x00" + secret))
	return sum[:]
}

func (s *Service) encodeCursor(pos requestCursorPos, kind, company, user, filter string) string {
	b, _ := json.Marshal(cursorPayload{
		V: 1, Kind: kind, Company: company, User: user, Filter: filter,
		CreatedAt: pos.CreatedAt, ID: pos.ID,
	})
	payload := base64.RawURLEncoding.EncodeToString(b)
	mac := hmac.New(sha256.New, s.cursorSecret)
	mac.Write([]byte(payload))
	return payload + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

type accountsCursorPayload struct {
	V       int    `json:"v"`
	Kind    string `json:"kind"`
	Company string `json:"company"`
	User    string `json:"user"`
	Filter  string `json:"filter"`
	Offset  int    `json:"offset"`
}

const cursorKindAccounts = "requests-accounts"

func (s *Service) encodeAccountsCursor(offset int, company, user, q string) string {
	b, _ := json.Marshal(accountsCursorPayload{V: 1, Kind: cursorKindAccounts, Company: company, User: user, Filter: q, Offset: offset})
	payload := base64.RawURLEncoding.EncodeToString(b)
	mac := hmac.New(sha256.New, s.cursorSecret)
	mac.Write([]byte(payload))
	return payload + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (s *Service) decodeAccountsCursor(raw, company, user, q string) (int, error) {
	if len(raw) > 2048 {
		return 0, invalidCursor()
	}
	parts := strings.Split(raw, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return 0, invalidCursor()
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return 0, invalidCursor()
	}
	mac := hmac.New(sha256.New, s.cursorSecret)
	mac.Write([]byte(parts[0]))
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return 0, invalidCursor()
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return 0, invalidCursor()
	}
	var p accountsCursorPayload
	if err := json.Unmarshal(payloadBytes, &p); err != nil {
		return 0, invalidCursor()
	}
	if p.V != 1 || p.Kind != cursorKindAccounts || p.Company != company || p.User != user || p.Filter != q || p.Offset < 0 {
		return 0, invalidCursor()
	}
	return p.Offset, nil
}

func (s *Service) decodeCursor(raw, kind, company, user, filter string) (requestCursorPos, error) {
	if len(raw) > 2048 {
		return requestCursorPos{}, invalidCursor()
	}
	parts := strings.Split(raw, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return requestCursorPos{}, invalidCursor()
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return requestCursorPos{}, invalidCursor()
	}
	mac := hmac.New(sha256.New, s.cursorSecret)
	mac.Write([]byte(parts[0]))
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return requestCursorPos{}, invalidCursor()
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return requestCursorPos{}, invalidCursor()
	}
	var p cursorPayload
	if err := json.Unmarshal(payloadBytes, &p); err != nil {
		return requestCursorPos{}, invalidCursor()
	}
	n, err := strconv.ParseInt(p.ID, 10, 64)
	if err != nil || n <= 0 || strconv.FormatInt(n, 10) != p.ID {
		return requestCursorPos{}, invalidCursor()
	}
	if _, err := time.Parse(time.RFC3339Nano, p.CreatedAt); err != nil {
		return requestCursorPos{}, invalidCursor()
	}
	if p.V != 1 || p.Kind != kind || p.Company != company || p.User != user || p.Filter != filter {
		return requestCursorPos{}, invalidCursor()
	}
	return requestCursorPos{CreatedAt: p.CreatedAt, ID: p.ID}, nil
}
