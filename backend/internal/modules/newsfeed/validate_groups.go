package newsfeed

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	maxGroupName  = 200
	maxGroupDesc  = 5000
	opGroupCreate = "group.create"
)

type groupCreate struct {
	name        string
	description string
	joinPolicy  string
	requestID   string
	hash        string
}

type groupPatch struct {
	version     int
	name        *string
	description *string
	joinPolicy  *string
}

func parseJoinPolicy(v any, def string) (string, error) {
	if jsval.IsNullish(v) {
		return def, nil
	}
	s, ok := v.(string)
	if !ok {
		return "", apperr.BadRequest("Chế độ tham gia không hợp lệ")
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return def, nil
	}
	if s != "open" && s != "approval" {
		return "", apperr.BadRequest("Chế độ tham gia không hợp lệ (open / approval)")
	}
	return s, nil
}

func parseGroupCreate(b *omap.Map) (*groupCreate, error) {
	if b == nil {
		b = omap.New()
	}
	in := &groupCreate{}
	var err error
	if !b.Has("name") {
		return nil, apperr.BadRequest("Thiếu tên nhóm")
	}
	if in.name, err = cleanLimited(b.Val("name"), maxGroupName, "Tên nhóm"); err != nil {
		return nil, err
	}
	if in.name == "" {
		return nil, apperr.BadRequest("Thiếu tên nhóm")
	}
	if b.Has("description") && !jsval.IsNullish(b.Val("description")) {
		if in.description, err = cleanLimited(b.Val("description"), maxGroupDesc, "Giới thiệu nhóm"); err != nil {
			return nil, err
		}
	}
	if in.joinPolicy, err = parseJoinPolicy(b.Val("joinPolicy"), "open"); err != nil {
		return nil, err
	}
	if in.requestID, err = parseRequestID(b); err != nil {
		return nil, err
	}
	h := sha256.Sum256([]byte(in.name + "\x00" + in.description + "\x00" + in.joinPolicy))
	in.hash = hex.EncodeToString(h[:])
	return in, nil
}

func parseGroupPatch(b *omap.Map) (*groupPatch, error) {
	if b == nil {
		b = omap.New()
	}
	p := &groupPatch{}
	var err error
	if p.version, err = parseVersion(b.Val("version")); err != nil {
		return nil, err
	}
	if b.Has("name") {
		s, err := cleanLimited(b.Val("name"), maxGroupName, "Tên nhóm")
		if err != nil {
			return nil, err
		}
		if s == "" {
			return nil, apperr.BadRequest("Thiếu tên nhóm")
		}
		p.name = &s
	}
	if b.Has("description") {
		s, err := cleanLimited(b.Val("description"), maxGroupDesc, "Giới thiệu nhóm")
		if err != nil {
			return nil, err
		}
		p.description = &s
	}
	if b.Has("joinPolicy") {
		s, err := parseJoinPolicy(b.Val("joinPolicy"), "")
		if err != nil {
			return nil, err
		}
		if s == "" {
			return nil, apperr.BadRequest("Chế độ tham gia không hợp lệ (open / approval)")
		}
		p.joinPolicy = &s
	}
	if p.name == nil && p.description == nil && p.joinPolicy == nil {
		return nil, apperr.BadRequest("Không có thay đổi")
	}
	return p, nil
}

func parseResolveAction(b *omap.Map) (string, error) {
	if b == nil {
		return "", apperr.BadRequest("Thiếu quyết định")
	}
	v, ok := b.Val("action").(string)
	if !ok {
		return "", apperr.BadRequest("Quyết định không hợp lệ (approve / reject)")
	}
	switch strings.TrimSpace(v) {
	case "approve", "approved":
		return "approved", nil
	case "reject", "rejected":
		return "rejected", nil
	default:
		return "", apperr.BadRequest("Quyết định không hợp lệ (approve / reject)")
	}
}

func parseGroupRole(b *omap.Map) (string, error) {
	if b == nil {
		return "", apperr.BadRequest("Thiếu vai trò")
	}
	v, ok := b.Val("role").(string)
	if !ok {
		return "", apperr.BadRequest("Vai trò không hợp lệ (owner / admin / member)")
	}
	switch strings.TrimSpace(v) {
	case "owner", "admin", "member":
		return strings.TrimSpace(v), nil
	default:
		return "", apperr.BadRequest("Vai trò không hợp lệ (owner / admin / member)")
	}
}
