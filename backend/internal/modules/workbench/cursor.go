package workbench

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

type cursorPos struct {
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

func cursorKey(secret string) []byte {
	sum := sha256.Sum256([]byte("workbench-todo-cursor-v1\x00" + secret))
	return sum[:]
}

func (s *Service) encodeTodoCursor(pos cursorPos, company, user, status string) string {
	return s.encodeCursor(pos, "todos", company, user, status)
}

func (s *Service) encodeCursor(pos cursorPos, kind, company, user, filter string) string {
	b, _ := json.Marshal(cursorPayload{
		V: 1, Kind: kind, Company: company, User: user, Filter: filter,
		CreatedAt: pos.CreatedAt, ID: pos.ID,
	})
	payload := base64.RawURLEncoding.EncodeToString(b)
	mac := hmac.New(sha256.New, s.cursorSecret)
	mac.Write([]byte(payload))
	return payload + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (s *Service) decodeTodoCursor(raw, company, user, status string) (cursorPos, error) {
	return s.decodeCursor(raw, "todos", company, user, status)
}

func (s *Service) decodeCursor(raw, kind, company, user, filter string) (cursorPos, error) {
	if len(raw) > 2048 {
		return cursorPos{}, invalidCursor()
	}
	parts := strings.Split(raw, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return cursorPos{}, invalidCursor()
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return cursorPos{}, invalidCursor()
	}
	mac := hmac.New(sha256.New, s.cursorSecret)
	mac.Write([]byte(parts[0]))
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return cursorPos{}, invalidCursor()
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return cursorPos{}, invalidCursor()
	}
	var p cursorPayload
	if err := json.Unmarshal(payloadBytes, &p); err != nil {
		return cursorPos{}, invalidCursor()
	}
	n, err := strconv.ParseInt(p.ID, 10, 64)
	if err != nil || n <= 0 || strconv.FormatInt(n, 10) != p.ID {
		return cursorPos{}, invalidCursor()
	}
	if _, err := time.Parse(time.RFC3339Nano, p.CreatedAt); err != nil {
		return cursorPos{}, invalidCursor()
	}
	if p.V != 1 || p.Kind != kind || p.Company != company || p.User != user || p.Filter != filter {
		return cursorPos{}, invalidCursor()
	}
	return cursorPos{CreatedAt: p.CreatedAt, ID: p.ID}, nil
}
