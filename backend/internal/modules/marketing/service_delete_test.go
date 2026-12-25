package marketing

import (
	"testing"
	"time"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Xoá: việc biến mất ở mọi chỗ, đồng hồ dừng, mọi thao tác 404. Hoàn tác trong 30 giây trả lại nguyên vẹn, đồng hồ không chạy lại.
func TestXoaRoiHoanTac(t *testing.T) {
	s, repo, now := workSvc(t)
	lead, ctx := as(uidLead, "lead", "staff", "c1")
	my, ctxM := as(uidMy, "my", "staff", "c1")
	if _, err := s.StartTask(ctxM, my, "1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CommentTask(ctxM, my, "1", omap.Of("text", "chào")); err != nil {
		t.Fatal(err)
	}
	before, err := s.GetTask(ctx, lead, "1")
	if err != nil {
		t.Fatal(err)
	}
	seen := jsval.Str(before.Val("updatedAt"))
	*now = now.Add(time.Minute)
	if r, err := s.DeleteTask(ctx, lead, "1", seen); err != nil || r.Val("id") != 1.0 {
		t.Fatalf("xoá: %v %v", r, err)
	}
	if len(repo.open(0, "")) != 0 {
		t.Error("xoá xong đồng hồ còn chạy")
	}
	l, err := s.ListTasks(ctxM, my)
	if err != nil || len(l.Val("tasks").([]any)) != 1 || l.Val("running") != nil {
		t.Errorf("danh sách sau xoá: %v %v", l, err)
	}
	for name, err := range map[string]error{
		"xem": second(s.GetTask(ctxM, my, "1")), "bấm giờ": second(s.StartTask(ctxM, my, "1")), "xoá lần hai": second(s.DeleteTask(ctx, lead, "1", seen)),
		"trao đổi": second(s.CommentTask(ctxM, my, "1", omap.Of("text", "x"))), "sửa": second(s.EditTask(ctx, lead, "1", omap.Of("updatedAt", seen, "title", "x"))),
		"tạm dừng": second(s.PauseTask(ctxM, my, "1")), "xong content": second(s.ContentDone(ctxM, my, "1")),
		"duyệt":   second(s.ApproveTask(ctx, lead, "1", omap.Of("lastVersion", 1.0, "stars", 5.0))),
		"trả lại": second(s.ReturnTask(ctx, lead, "1", omap.Of("lastVersion", 1.0, "reason", "x"))),
		"đăng":    second(s.PostTask(ctx, lead, "1", omap.Of("url", "https://a.vn/b"))),
		"nộp":     second(s.SubmitTask(ctxM, my, "1", omap.Of("lastVersion", 0.0, "caption", "x"))),
	} {
		if status(err) != 404 {
			t.Errorf("%s việc đã xoá: %v", name, err)
		}
	}
	*now = now.Add(30 * time.Second)
	after, err := s.RestoreTask(ctx, lead, "1")
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"title", "status", "assignees", "contentBy", "submissions", "comments", "deadline"} {
		if str(t, omap.Of("v", after.Val(k))) != str(t, omap.Of("v", before.Val(k))) {
			t.Errorf("hoàn tác, %s: %v, trước đó %v", k, after.Val(k), before.Val(k))
		}
	}
	if len(repo.open(0, "")) != 0 {
		t.Error("hoàn tác thì đồng hồ không được tự chạy lại")
	}
	if _, err := s.RestoreTask(ctx, lead, "1"); err != nil {
		t.Errorf("hoàn tác lần hai (việc đang có): %v", err)
	}
	if got := texts(after); got != "Lê Lead: hoàn tác xoá|Lê Lead: xoá việc|Trần My: bắt đầu làm|Lê Lead: tạo việc" {
		t.Errorf("lịch sử: %s", got)
	}
}

func TestXoaBiTuChoi(t *testing.T) {
	s, repo, now := workSvc(t)
	lead, ctx := as(uidLead, "lead", "staff", "c1")
	vu, ctxV := as(uidVu, "vu", "subadmin", "c1") // có quyền "delete" nhưng không phải lead
	seen := jsval.Str(repo.tasks[0].Val("cap_nhat"))
	for name, c := range map[string]struct {
		err  error
		want int
	}{
		"không phải lead": {second(s.DeleteTask(ctxV, vu, "1", seen)), 403},
		"bản cũ":          {second(s.DeleteTask(ctx, lead, "1", "2020-01-01T00:00:00.000Z")), 409},
		"thiếu bản":       {second(s.DeleteTask(ctx, lead, "1", "")), 400},
		"không có":        {second(s.DeleteTask(ctx, lead, "9", seen)), 404},
		"mã sai":          {second(s.DeleteTask(ctx, lead, "x", seen)), 404},
	} {
		if status(c.err) != c.want {
			t.Errorf("%s: %v, muốn %d", name, c.err, c.want)
		}
	}
	if !live(repo.tasks[0]) || len(repo.events) != 2 {
		t.Fatal("bị từ chối mà việc bị xoá hoặc có lịch sử")
	}
	if _, err := s.DeleteTask(ctx, lead, "1", seen); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RestoreTask(ctxV, vu, "1"); status(err) != 403 {
		t.Errorf("không phải lead hoàn tác: %v", err)
	}
	*now = now.Add(31 * time.Second)
	if _, err := s.RestoreTask(ctx, lead, "1"); status(err) != 409 || live(repo.tasks[0]) {
		t.Errorf("hoàn tác ở giây 31: %v", err)
	}
	if _, err := s.RestoreTask(ctx, lead, "9"); status(err) != 404 {
		t.Errorf("hoàn tác việc không có: %v", err)
	}
}

// Người tạo việc đã mất quyền lead không xoá, hoàn tác, thêm page được.
func TestNguoiTaoMatQuyenLead(t *testing.T) {
	s, repo, _ := workSvc(t)
	lead, ctx := as(uidLead, "lead", "staff", "c1") // người tạo việc 1
	s.access = fakeAccess{uidLead: {"view"}}
	seen := jsval.Str(repo.tasks[0].Val("cap_nhat"))
	for name, err := range map[string]error{"xoá": second(s.DeleteTask(ctx, lead, "1", seen)), "hoàn tác": second(s.RestoreTask(ctx, lead, "1")),
		"thêm page": second(s.AddPage(ctx, lead, omap.Of("name", "A", "team", "THAU")))} {
		if status(err) != 403 {
			t.Errorf("%s: %v", name, err)
		}
	}
	if !live(repo.tasks[0]) || len(repo.pages) != 2 {
		t.Error("bị từ chối mà dữ liệu đổi")
	}
}

func second(_ *omap.Map, err error) error { return err }
