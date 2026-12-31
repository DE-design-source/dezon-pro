package newsfeed

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/config"
	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/tenant"
)

type fakeAccess map[string][]string

func (f fakeAccess) Can(_ context.Context, a *actor.Actor, module, tab, action string) (bool, error) {
	if a == nil || module != Module || tab != Tab {
		return false, nil
	}
	for _, x := range f[a.UID.(string)] {
		if x == action {
			return true, nil
		}
	}
	return false, nil
}

func (f fakeAccess) LegacyAny(context.Context, *actor.Actor, string) (bool, error) { return false, nil }

func statusOf(err error) int {
	if err == nil {
		return 0
	}
	st, _ := apperr.Status(err)
	return st
}

func codeOf(err error) string {
	if err == nil {
		return ""
	}
	_, c := apperr.Status(err)
	return c
}

func TestParsePostCreate(t *testing.T) {
	good := func() *omap.Map {
		return omap.Of("kind", "post", "body", "  Xin chào  ", "audience", omap.Of("type", "company"),
			"clientRequestId", "req-1")
	}
	in, err := parsePostCreate(good())
	if err != nil || in.kind != "post" || in.body != "Xin chào" || in.audience.typ != "company" || in.requestID != "req-1" {
		t.Fatalf("hợp lệ: %+v %v", in, err)
	}
	if len(in.hash) != 64 {
		t.Errorf("hash = %q", in.hash)
	}

	emoji := strings.Repeat("😀", 2500) // 5000 UTF-16 code units
	b := good()
	b.Set("body", emoji)
	if in, err := parsePostCreate(b); err != nil || utf16Len(in.body) != 5000 {
		t.Errorf("5000 UTF-16 units phải hợp lệ: %v %v", in, err)
	}
	b.Set("body", emoji+"a")
	if _, err := parsePostCreate(b); statusOf(err) != 400 {
		t.Errorf("5001 UTF-16 units phải bị từ chối: %v", err)
	}
	b.Set("body", "   ")
	if _, err := parsePostCreate(b); statusOf(err) != 400 {
		t.Errorf("body rỗng khi published: %v", err)
	}
	b.Set("body", "a\x00b")
	if _, err := parsePostCreate(b); statusOf(err) != 400 {
		t.Errorf("NUL: %v", err)
	}

	for _, aud := range []any{
		omap.Of("type", "department", "id", "1"),
		omap.Of("type", "project", "id", "1"),
		omap.Of("type", "public"),
		omap.Of("type", "company", "id", "c1"),
		omap.Of("type", "group"),
		"company",
	} {
		b = good()
		b.Set("audience", aud)
		if _, err := parsePostCreate(b); statusOf(err) != 400 {
			t.Errorf("audience %v phải bị 400: %v", aud, err)
		}
	}
	b = good()
	b.Set("audience", omap.Of("type", "group", "id", "12"))
	if in, err := parsePostCreate(b); err != nil || in.audience.typ != "group" || jsval.Str(in.audience.ref) != "12" {
		t.Errorf("audience nhóm: %+v %v", in, err)
	}
	b = good()
	b.Set("mediaIds", []any{"11"})
	if in, err := parsePostCreate(b); err != nil || len(in.mediaIDs) != 1 {
		t.Errorf("mediaIds: %+v %v", in, err)
	}
	b = good()
	b.Set("mediaIds", []any{"1", "1"})
	if _, err := parsePostCreate(b); statusOf(err) != 400 {
		t.Errorf("mediaIds trùng phải 400: %v", err)
	}
	b = good()
	b.Set("mediaIds", []any{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11"})
	if _, err := parsePostCreate(b); statusOf(err) != 400 {
		t.Errorf("quá 10 media phải 400: %v", err)
	}
	b = good()
	b.Set("clientRequestId", nil)
	if _, err := parsePostCreate(b); statusOf(err) != 400 {
		t.Errorf("thiếu clientRequestId phải 400: %v", err)
	}
	b = good()
	b.Set("kind", "video")
	if in, err := parsePostCreate(b); err != nil || in.kind != "video" {
		t.Errorf("kind video: %+v %v", in, err)
	}
	b = good()
	b.Set("kind", "poll")
	if _, err := parsePostCreate(b); statusOf(err) != 400 {
		t.Errorf("kind lạ phải 400: %v", err)
	}
	// ảnh trước–sau bắt buộc đủ trước + sau
	b = good()
	b.Set("kind", "comparison")
	b.Set("mediaIds", []any{"1"})
	if _, err := parsePostCreate(b); statusOf(err) != 400 {
		t.Errorf("comparison thiếu ảnh sau phải 400: %v", err)
	}
	b.Set("afterMediaId", "2")
	if in, err := parsePostCreate(b); err != nil || in.afterMediaID != 2 {
		t.Errorf("comparison đủ ảnh: %+v %v", in, err)
	}
	// nền màu chỉ bài chữ ngắn, không media
	b = good()
	b.Set("background", "sky")
	b.Set("body", strings.Repeat("a", 126))
	if _, err := parsePostCreate(b); statusOf(err) != 400 {
		t.Errorf("nền quá 125 ký tự phải 400: %v", err)
	}
	b.Set("body", "ngắn")
	b.Set("mediaIds", []any{"1"})
	if _, err := parsePostCreate(b); statusOf(err) != 400 {
		t.Errorf("nền có media phải 400: %v", err)
	}
	// nháp: không cần audience/body
	draft := omap.Of("status", "draft", "body", "", "clientRequestId", "draft-1")
	if in, err := parsePostCreate(draft); err != nil || in.status != "draft" || in.audience.typ != "" {
		t.Errorf("nháp: %+v %v", in, err)
	}
}

func TestParsePostPatch(t *testing.T) {
	p, err := parsePostPatch(omap.Of("version", 2.0, "body", "  nội dung mới  ", "kind", "question"))
	if err != nil || p.version != 2 || *p.body != "nội dung mới" || *p.kind != "question" {
		t.Fatalf("patch: %+v %v", p, err)
	}
	if _, err := parsePostPatch(omap.Of("body", "x")); statusOf(err) != 400 {
		t.Errorf("thiếu version: %v", err)
	}
	if _, err := parsePostPatch(omap.Of("version", 1.0)); statusOf(err) != 400 {
		t.Errorf("không có thay đổi phải 400: %v", err)
	}
	if _, err := parsePostPatch(omap.Of("version", 1.0, "status", "deleted")); statusOf(err) != 400 {
		t.Errorf("status lạ phải 400: %v", err)
	}
	p, err = parsePostPatch(omap.Of("version", 1.0, "audience", omap.Of("type", "group", "id", "5"), "status", "published"))
	if err != nil || p.audience == nil || p.audience.typ != "group" || p.status == nil || *p.status != "published" {
		t.Errorf("patch audience/status: %+v %v", p, err)
	}
}

func TestAllowTenantFlagAccess(t *testing.T) {
	coA := "00000000-0000-4000-8000-00000000000a"
	a := &actor.Actor{UID: "00000000-0000-4000-8000-000000000001", U: "zz", R: "staff", CT: coA}
	ctx := tenant.With(context.Background(), tenant.Ctx{UID: a.UID, Role: "staff", CongTyID: coA})
	s := New(Deps{Cfg: &config.Config{}, Access: fakeAccess{a.UID.(string): {"view"}}})

	if _, _, err := s.allow(context.Background(), nil, "view"); statusOf(err) != 401 {
		t.Errorf("thiếu actor: %v", err)
	}
	if _, _, err := s.allow(context.Background(), a, "view"); statusOf(err) != 403 {
		t.Errorf("thiếu công ty: %v", err)
	}
	if _, _, err := s.allow(ctx, a, "view"); statusOf(err) != 403 || codeOf(err) != CodeDisabled {
		t.Errorf("flag tắt mặc định: %v %s", err, codeOf(err))
	}
	s = New(Deps{Cfg: &config.Config{NewsfeedTenants: []string{coA}}, Access: fakeAccess{a.UID.(string): {"view"}}})
	if _, uid, err := s.allow(ctx, a, "view"); err != nil || uid != a.UID.(string) {
		t.Errorf("đủ điều kiện: %v %v", uid, err)
	}
	if _, _, err := s.allow(ctx, a, "create"); statusOf(err) != 403 {
		t.Errorf("thiếu quyền create phải 403: %v", err)
	}
	super := &actor.Actor{UID: a.UID, U: "root", R: "super"}
	s = New(Deps{Cfg: &config.Config{NewsfeedTenants: []string{coA}}, Access: fakeAccess{}})
	if _, _, err := s.allow(ctx, super, "delete"); err != nil {
		t.Errorf("super trong công ty được bật: %v", err)
	}
	ctxNoTenant := tenant.With(context.Background(), tenant.Ctx{UID: super.UID, Role: "super"})
	if _, _, err := s.allow(ctxNoTenant, super, "view"); statusOf(err) != 400 {
		t.Errorf("super chưa chọn công ty phải 400: %v", err)
	}
	// danh sách "*" bật mọi công ty
	s = New(Deps{Cfg: &config.Config{NewsfeedTenants: []string{"*"}}, Access: fakeAccess{a.UID.(string): {"view"}}})
	if _, _, err := s.allow(ctx, a, "view"); err != nil {
		t.Errorf("*: %v", err)
	}
}

func TestCursorRoundTrip(t *testing.T) {
	c := feedCursor{Tenant: "co-a", Filter: "company", CreatedAt: "2026-12-31T00:00:00.000Z", ID: 42}
	tok := encodeCursor("secret", c)
	got, err := decodeCursor("secret", tok)
	if err != nil || *got != c {
		t.Fatalf("round trip: %+v %v", got, err)
	}
	if _, err := decodeCursor("khac", tok); statusOf(err) != 400 {
		t.Errorf("sai khoá phải 400: %v", err)
	}
	if _, err := decodeCursor("secret", tok+"x"); statusOf(err) != 400 {
		t.Errorf("sửa token phải 400: %v", err)
	}
}
