package marketing

import (
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func contentOf(m *omap.Map) string {
	c := jsval.AsMap(m.Val("contentBy"))
	if c == nil {
		return ""
	}
	return jsval.Str(c.Val("id"))
}

func TestContentTheoTeam(t *testing.T) {
	s, repo := newSvc()
	lead, ctx := as(uidLead, "lead", "staff", "c1")
	set := func(team, uid, was string) error {
		_, err := s.SetTeamWriter(ctx, lead, omap.Of("team", team, "userId", uid, "was", was))
		return err
	}
	make_ := func(page string, kv ...any) *omap.Map {
		t.Helper()
		b := body(kv...).Set("page", page)
		r, err := s.CreateTask(ctx, lead, b)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	before := make_("vt")
	if err := set("THAU", uidVu, ""); err != nil {
		t.Fatal(err)
	}
	if got := contentOf(make_("vt")); got != uidVu {
		t.Errorf("page team THẦU phải tự gắn: %q", got)
	}
	if got := contentOf(before); got != "" {
		t.Errorf("việc cũ không đổi: %q", got)
	}
	if got := contentOf(make_("decox")); got != "" {
		t.Errorf("team khác chưa chọn: %q", got)
	}
	if got := contentOf(make_("vt", "contentBy", nil)); got != "" {
		t.Errorf("null = không cần: %q", got)
	}

	// đổi page sang team khác: theo team mới; cùng team: giữ nguyên
	edit := func(task *omap.Map, kv ...any) *omap.Map {
		t.Helper()
		id := jsval.Str(task.Val("id"))
		cur, err := s.GetTask(ctx, lead, id)
		if err != nil {
			t.Fatal(err)
		}
		b := omap.Of("updatedAt", cur.Val("updatedAt"))
		for i := 0; i+1 < len(kv); i += 2 {
			b.Set(kv[i].(string), kv[i+1])
		}
		r, err := s.EditTask(ctx, lead, id, b)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	task := make_("vt")
	if got := contentOf(edit(task, "page", "decox")); got != "" {
		t.Errorf("team mới chưa chọn ai thì bỏ trống: %q", got)
	}
	if got := contentOf(edit(task, "page", "vt")); got != uidVu {
		t.Errorf("về lại team THẦU: %q", got)
	}
	if got := contentOf(edit(before, "title", "ZZ đổi tên")); got != "" {
		t.Errorf("sửa ô khác không gắn: %q", got)
	}

	// người đã chọn bị khoá: việc vẫn tạo được, ô chọn báo không còn giao được
	for _, u := range repo.users {
		if u.Val("id") == uidVu {
			u.Set("active", false)
		}
	}
	if got := contentOf(make_("vt")); got != "" {
		t.Errorf("người bị khoá: %q", got)
	}
	out, err := s.TeamWriters(ctx, lead)
	if err != nil {
		t.Fatal(err)
	}
	thau := jsval.AsMap(jsval.AsArray(out.Val("teams"))[1])
	want(t, "THAU", thau, "userId", uidVu, "available", false)

	// lỗi
	for name, c := range map[string]struct {
		team, uid, was string
		code           int
	}{
		"đã đổi":             {"THAU", uidMy, "", 409},
		"team lạ":            {"ADS", uidMy, "", 400},
		"người ngoài phòng":  {"BRANDS", uidQS, "", 400},
		"người của nơi khác": {"BRANDS", "99999999-9999-4999-8999-999999999999", "", 400},
	} {
		if err := set(c.team, c.uid, c.was); status(err) != c.code {
			t.Errorf("%s: %v", name, err)
		}
	}
	my, myCtx := as(uidMy, "my", "staff", "c1")
	if _, err := s.SetTeamWriter(myCtx, my, omap.Of("team", "BRANDS", "userId", uidMy, "was", "")); status(err) != 403 {
		t.Errorf("nhân viên sửa: %v", err)
	}
	if err := set("THAU", "", uidVu); err != nil || len(repo.writers) != 0 {
		t.Errorf("bỏ chọn: %v %v", err, repo.writers)
	}
}
