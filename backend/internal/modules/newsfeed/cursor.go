package newsfeed

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"

	apperr "qspro-backend/internal/shared/errors"
)

// feedCursor: cursor opaque cho bảng tin, ký HMAC và ràng buộc tenant + filter + thứ tự (created_at, id).
type feedCursor struct {
	Tenant    string `json:"t"`
	Filter    string `json:"f"`
	CreatedAt string `json:"c"`
	ID        int64  `json:"i"`
}

func signCursor(secret, payload string) string {
	m := hmac.New(sha256.New, []byte(secret))
	_, _ = m.Write([]byte(payload))
	return hex.EncodeToString(m.Sum(nil))
}

func encodeCursor(secret string, c feedCursor) string {
	b, _ := json.Marshal(c)
	p := base64.RawURLEncoding.EncodeToString(b)
	return p + "." + signCursor(secret, p)
}

func decodeCursor(secret, token string) (*feedCursor, error) {
	if len(token) > maxCursorLen {
		return nil, apperr.BadRequest("Cursor không hợp lệ")
	}
	i := strings.LastIndexByte(token, '.')
	if i <= 0 || i == len(token)-1 {
		return nil, apperr.BadRequest("Cursor không hợp lệ")
	}
	p, sig := token[:i], token[i+1:]
	if !hmac.Equal([]byte(sig), []byte(signCursor(secret, p))) {
		return nil, apperr.BadRequest("Cursor không hợp lệ")
	}
	raw, err := base64.RawURLEncoding.DecodeString(p)
	if err != nil {
		return nil, apperr.BadRequest("Cursor không hợp lệ")
	}
	var c feedCursor
	if err := json.Unmarshal(raw, &c); err != nil || c.Tenant == "" || c.Filter == "" || c.CreatedAt == "" || c.ID <= 0 {
		return nil, apperr.BadRequest("Cursor không hợp lệ")
	}
	return &c, nil
}
