package marketing

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/omap"
)

// Lead thêm page, loại -> chọn được khi tạo việc; mã trống thì lấy chữ đầu của tên.
func TestThemPageLoai(t *testing.T) {
	s, repo := newSvc()
	lead, ctx := as(uidLead, "lead", "staff", "c1")
	p, err := s.AddPage(ctx, lead, omap.Of("name", "  Đẹp   nhà xinh quá ", "team", "THAU"))
	if err != nil || p.Val("name") != "Đẹp nhà xinh quá" || p.Val("team") != "THAU" || p.Val("code") != "ĐNX.F" {
		t.Fatalf("thêm page: %v %v", p, err)
	}
	if q, err := s.AddPage(ctx, lead, omap.Of("name", "Hai", "team", "BRANDS", "code", " H2 ")); err != nil || q.Val("code") != "H2" || q.Val("id") == p.Val("id") {
		t.Errorf("mã tự nhập: %v %v", q, err)
	}
	ty, err := s.AddType(ctx, lead, omap.Of("name", "Reels", "points", 0.0))
	if err != nil || ty.Val("points") != 0.0 {
		t.Fatalf("thêm loại: %v %v", ty, err)
	}
	if _, err := s.CreateTask(ctx, lead, body("page", p.Val("id"), "type", ty.Val("id"))); err != nil {
		t.Errorf("tạo việc với page, loại mới: %v", err)
	}
	l, err := s.ListTasks(ctx, lead)
	if err != nil {
		t.Fatal(err)
	}
	if got := str(t, omap.Of("t", l.Val("types"))); !strings.HasPrefix(got, `{"t":[{"id":"post","name":"Post","points":null},`) || !strings.Contains(got, `"name":"Reels","points":0}`) {
		t.Errorf("loại trong danh sách: %s", got)
	}
	repo.pages = nil
	if l, err = s.ListTasks(ctx, lead); err != nil || len(l.Val("pages").([]any)) != 0 {
		t.Errorf("công ty chưa có page: %v", err)
	}
}

func TestThemPageLoaiBiTuChoi(t *testing.T) {
	s, repo := newSvc()
	lead, ctx := as(uidLead, "lead", "staff", "c1")
	my, ctxM := as(uidMy, "my", "staff", "c1")
	sup, ctxS := as(uidSup, "sup", "super", "")
	long := strings.Repeat("a", 61)
	page := func(kv ...any) error { return second(s.AddPage(ctx, lead, omap.Of(kv...))) }
	kind := func(kv ...any) error { return second(s.AddType(ctx, lead, omap.Of(kv...))) }
	for name, c := range map[string]struct {
		err  error
		code int
		msg  string
	}{
		"nhân viên thêm page": {second(s.AddPage(ctxM, my, omap.Of("name", "A", "team", "THAU"))), 403, ""},
		"nhân viên thêm loại": {second(s.AddType(ctxM, my, omap.Of("name", "A", "points", 1.0))), 403, ""},
		"super chưa chọn":     {second(s.AddPage(ctxS, sup, omap.Of("name", "A", "team", "THAU"))), 400, ""},
		"không có thân":       {second(s.AddPage(ctx, lead, nil)), 400, "Chưa nhập tên page"},
		"tên trống":           {page("name", "  ", "team", "THAU"), 400, "Chưa nhập tên page"},
		"tên dài":             {page("name", long, "team", "THAU"), 400, "Tên page tối đa 60 ký tự"},
		"team lạ":             {page("name", "A", "team", "X"), 400, "Team không hợp lệ"},
		"mã dài":              {page("name", "A", "team", "THAU", "code", "12345678901"), 400, "Mã page tối đa 10 ký tự"},
		"trùng page":          {page("name", "vua THẦU", "team", "BRANDS"), 409, "Đã có page này"},
		"loại trống":          {kind("points", 1.0), 400, "Chưa nhập tên loại"},
		"loại dài":            {kind("name", long, "points", 1.0), 400, "Tên loại tối đa 60 ký tự"},
		"điểm lẻ":             {kind("name", "A", "points", 1.5), 400, "Điểm không hợp lệ"},
		"điểm âm":             {kind("name", "A", "points", -1.0), 400, "Điểm không hợp lệ"},
		"điểm lớn":            {kind("name", "A", "points", 1001.0), 400, "Điểm không hợp lệ"},
		"điểm chữ":            {kind("name", "A", "points", "1"), 400, "Điểm không hợp lệ"},
		"trùng loại có sẵn":   {kind("name", "video NGẮN", "points", 1.0), 409, "Đã có loại này"},
	} {
		if status(c.err) != c.code || (c.msg != "" && c.err.Error() != c.msg) {
			t.Errorf("%s: %v, muốn %d %s", name, c.err, c.code, c.msg)
		}
	}
	if len(repo.pages) != 2 || len(repo.types) != 0 {
		t.Errorf("bị từ chối mà có dòng mới: %d page, %d loại", len(repo.pages), len(repo.types))
	}
}
