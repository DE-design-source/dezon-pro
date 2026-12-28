package marketing

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// errTaken: trùng tên hoặc khoá page / loại việc trong công ty.
var errTaken = errors.New("marketing: tên đã có")

// lists: page và loại việc của công ty đang làm việc. types = bốn loại có sẵn (Post, Video ngắn, Video dài, Buổi quay) rồi tới loại công ty tự thêm.
type lists struct{ pages, types []*omap.Map }

func (s *Service) lists(ctx context.Context) (*lists, error) {
	l := &lists{types: builtinTypes()}
	if !scoped(ctx) {
		return l, nil
	}
	var err error
	if l.pages, err = s.repo.Pages(ctx); err != nil {
		return nil, err
	}
	own, err := s.repo.Types(ctx)
	if err != nil {
		return nil, err
	}
	l.types = append(l.types, own...)
	return l, nil
}

func builtinTypes() []*omap.Map {
	return []*omap.Map{omap.Of("khoa", "post", "ten", "Post", "diem", nil), omap.Of("khoa", "video", "ten", "Video ngắn", "diem", nil),
		omap.Of("khoa", "long", "ten", "Video dài", "diem", nil), omap.Of("khoa", typeShoot, "ten", "Buổi quay", "diem", nil)}
}

func find(rows []*omap.Map, key string) *omap.Map {
	for _, r := range rows {
		if jsval.Str(r.Val("khoa")) == key {
			return r
		}
	}
	return nil
}

func nameIn(rows []*omap.Map, key any) string {
	if r := find(rows, jsval.Str(key)); r != nil {
		return jsval.Str(r.Val("ten"))
	}
	return jsval.Str(key)
}

func (l *lists) pageName(key any) string { return nameIn(l.pages, key) }
func (l *lists) typeName(key any) string { return nameIn(l.types, key) }

func (l *lists) pagesOut() []any {
	out := make([]any, len(l.pages))
	for i, p := range l.pages {
		out[i] = pageOut(p)
	}
	return out
}

func (l *lists) typesOut() []any {
	out := make([]any, len(l.types))
	for i, t := range l.types {
		out[i] = typeOut(t)
	}
	return out
}

func pageOut(p *omap.Map) *omap.Map {
	return omap.Of("id", jsval.Str(p.Val("khoa")), "name", jsval.Str(p.Val("ten")), "team", jsval.Str(p.Val("nhom")), "code", jsval.Str(p.Val("ma")))
}

// typeOut: loại có sẵn lấy điểm đang áp dụng tháng này (ListTasks điền).
func typeOut(t *omap.Map) *omap.Map {
	return omap.Of("id", jsval.Str(t.Val("khoa")), "name", jsval.Str(t.Val("ten")), "points", t.Val("diem"))
}

// AddPage: Head thêm page cho công ty. body = {name, team, code (trống = lấy chữ đầu của tên)} -> page.
func (s *Service) AddPage(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	if err := s.allowManage(ctx, a, "Chỉ Head Marketing được thêm page"); err != nil {
		return nil, err
	}
	if err := needCompany(ctx, a); err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	name, err := listName(body, "page")
	if err != nil {
		return nil, err
	}
	team, _ := text(body, "team")
	if team != "BRANDS" && team != "THAU" {
		return nil, apperr.BadRequest("Team không hợp lệ")
	}
	code, ok := text(body, "code")
	if !ok || runeLen(code) > maxPageCode {
		return nil, apperr.BadRequest("Mã page tối đa 10 ký tự")
	}
	if code == "" {
		code = codeOf(name)
	}
	row := omap.Of("khoa", newKey("p"), "ten", name, "nhom", team, "ma", code, "nguoi_tao", actorID(a), "ngay_tao", s.nowISO())
	if err := s.addTo(ctx, "Đã có page này", name, func(l *lists) []*omap.Map { return l.pages }, func(ctx context.Context) error {
		return s.repo.InsertPage(ctx, row)
	}); err != nil {
		return nil, err
	}
	return pageOut(row), nil
}

// AddType: Head thêm loại việc cho công ty. body = {name, points (số nguyên 0 đến 1000)} -> loại việc.
func (s *Service) AddType(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	if err := s.allowManage(ctx, a, "Chỉ Head Marketing được thêm loại việc"); err != nil {
		return nil, err
	}
	if err := needCompany(ctx, a); err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	name, err := listName(body, "loại")
	if err != nil {
		return nil, err
	}
	points, ok := body.Val("points").(float64)
	if !ok || points < 0 || points > maxPoints || points != math.Trunc(points) {
		return nil, apperr.BadRequest("Điểm không hợp lệ")
	}
	row := omap.Of("khoa", newKey("t"), "ten", name, "diem", points, "nguoi_tao", actorID(a), "ngay_tao", s.nowISO())
	if err := s.addTo(ctx, "Đã có loại này", name, func(l *lists) []*omap.Map { return l.types }, func(ctx context.Context) error {
		return s.repo.InsertType(ctx, row)
	}); err != nil {
		return nil, err
	}
	return typeOut(row), nil
}

// addTo: thêm bằng insert khi trong danh sách chưa có tên đó (không phân biệt hoa thường); trùng, kể cả thêm cùng lúc -> 409 msg.
func (s *Service) addTo(ctx context.Context, msg, name string, in func(*lists) []*omap.Map, insert func(context.Context) error) error {
	l, err := s.lists(ctx)
	if err != nil {
		return err
	}
	for _, r := range in(l) {
		if lower(norm.NFC.String(jsval.Str(r.Val("ten")))) == lower(name) {
			return apperr.E(409, msg)
		}
	}
	if err := insert(ctx); err != nil {
		if errors.Is(err, errTaken) {
			return apperr.E(409, msg)
		}
		return err
	}
	return nil
}

// listName: tên page / loại đã gọn khoảng trắng; what = "page" / "loại" trong câu lỗi.
func listName(b *omap.Map, what string) (string, error) {
	v, ok := text(b, "name")
	v = norm.NFC.String(strings.Join(strings.Fields(v), " "))
	if !ok || v == "" {
		return "", apperr.BadRequest("Chưa nhập tên " + what)
	}
	if runeLen(v) > maxListName {
		return "", apperr.BadRequest("Tên " + what + " tối đa 60 ký tự")
	}
	return v, nil
}

// codeOf: "Decox Design" -> "DD.F" (khớp codeOf ở giao diện).
func codeOf(name string) string {
	var b []rune
	for _, w := range strings.Fields(name) {
		if len(b) < 3 {
			b = append(b, unicode.ToUpper([]rune(w)[0]))
		}
	}
	return string(b) + ".F"
}

func newKey(prefix string) string {
	b := make([]byte, 5)
	_, _ = rand.Read(b) // crypto/rand.Read không trả lỗi (Go 1.24+)
	return prefix + hex.EncodeToString(b)
}
