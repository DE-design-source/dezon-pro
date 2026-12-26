package marketing

import (
	"context"
	"testing"
	"time"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// patch: body sửa từ bản đang lưu của việc 1, ghi đè bằng kv.
func patch(r *fakeRepo, kv ...any) *omap.Map {
	b := omap.Of("updatedAt", r.tasks[0].Val("cap_nhat"))
	for i := 0; i+1 < len(kv); i += 2 {
		b.Set(kv[i].(string), kv[i+1])
	}
	return b
}

// Head sửa được việc của người khác; khoá không gửi giữ nguyên; bản cũ 409.
func TestSuaViec(t *testing.T) {
	s, repo, now := workSvc(t)
	s.access = fakeAccess{uidQS: {"view", "create"}}
	qs, ctx := as(uidQS, "qs", "staff", "c1")
	b := patch(repo, "title", " Tên mới ", "publishDate", "2027-01-02", "publishTime", "08:00", "status", "posted", "createdBy", uidQS)
	*now = now.Add(time.Minute)
	r, err := s.EditTask(ctx, qs, "1", b)
	if err != nil {
		t.Fatal(err)
	}
	if r.Val("title") != "Tên mới" || r.Val("page") != "decox" || r.Val("deadline") != "2026-12-30" || r.Val("publishTime") != "08:00" ||
		r.Val("status") != "todo" || r.Val("createdBy") != uidHead || len(r.Val("assignees").([]any)) != 2 {
		t.Errorf("sau sửa: %s", str(t, r))
	}
	if _, err := s.EditTask(ctx, qs, "1", b.Set("title", "bản cũ")); status(err) != 409 || repo.tasks[0].Val("tieu_de") != "Tên mới" {
		t.Errorf("sửa từ bản cũ: %v", err)
	}
	if r, err = s.EditTask(ctx, qs, "1", patch(repo, "publishDate", "")); err != nil || r.Val("publishDate") != "" || r.Val("publishTime") != "" {
		t.Errorf("bỏ ngày đăng phải bỏ giờ: %v %v", err, r)
	}
}

// Đổi người: giữ người đã khoá đang có trong việc, người mới phải giao được, ai rời việc thì đồng hồ dừng, còn viết content thì chạy tiếp.
func TestSuaNguoi(t *testing.T) {
	s, repo, _ := workSvc(t)
	my, ctx := as(uidMy, "my", "staff", "c1")
	vu, ctxV := as(uidVu, "vu", "subadmin", "c1")
	head, ctxL := as(uidHead, "head", "staff", "c1")
	for _, err := range []error{
		func() error { _, e := s.StartTask(ctx, my, "1"); return e }(),
		func() error { _, e := s.StartTask(ctxV, vu, "1"); return e }(),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, u := range repo.users {
		if u.Val("id") == uidMy {
			u.Set("active", false)
		}
	}
	if _, err := s.EditTask(ctxL, head, "1", patch(repo, "assignees", []any{uidHead}, "contentBy", uidMy)); status(err) != 400 {
		t.Errorf("người đã khoá không được thêm vai mới: %v", err)
	}
	r, err := s.EditTask(ctxL, head, "1", patch(repo, "assignees", []any{uidMy, uidHead}, "contentBy", uidVu))
	if err != nil {
		t.Fatal(err)
	}
	ids := ""
	for _, x := range r.Val("assignees").([]any) {
		ids += jsval.Str(x.(*omap.Map).Val("username")) + " "
	}
	if ids != "my head " || r.Val("contentBy").(*omap.Map).Val("id") != uidVu || len(repo.open(1, uidMy)) != 1 || len(repo.open(1, uidVu)) != 1 {
		t.Errorf("đổi người: %s, %s", ids, str(t, r))
	}
	if r, err = s.EditTask(ctxL, head, "1", patch(repo, "contentBy", "")); err != nil || r.Val("contentBy") != nil || len(repo.open(1, uidVu)) != 0 || len(repo.open(1, uidMy)) != 1 {
		t.Errorf("Vũ rời việc: %v %s", err, str(t, r))
	}
	// tài khoản đã xoá: dòng người làm giữ tên cũ
	repo.people[0].Set("tai_khoan_id", nil)
	if r, err = s.EditTask(ctxL, head, "1", patch(repo, "assignees", []any{uidVu})); err != nil || len(r.Val("assignees").([]any)) != 2 {
		t.Errorf("tài khoản đã xoá: %v %s", err, str(t, r))
	}
}

func TestSuaBiTuChoi(t *testing.T) {
	s, repo, _ := workSvc(t)
	before := str(t, []any{repo.tasks[0], repo.people[0], repo.people[1]})
	head, ctx := as(uidHead, "head", "staff", "c1")
	for name, c := range map[string]struct {
		b    *omap.Map
		want int
	}{
		"thiếu updatedAt": {omap.Of("title", "x"), 400}, "body rỗng": {nil, 400},
		"tên trống": {patch(repo, "title", " "), 400}, "page lạ": {patch(repo, "page", "zz"), 400}, "bỏ hết người": {patch(repo, "assignees", []any{}), 400},
		"người phòng khác": {patch(repo, "assignees", []any{uidQS}), 400}, "giờ không có ngày": {patch(repo, "publishTime", "09:00"), 400},
		"deadline trống": {patch(repo, "deadline", ""), 400},
	} {
		if _, err := s.EditTask(ctx, head, "1", c.b); status(err) != c.want {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := s.EditTask(ctx, head, "99", patch(repo)); status(err) != 404 {
		t.Errorf("việc không có: %v", err)
	}
	if _, err := s.EditTask(context.Background(), nil, "1", patch(repo)); status(err) != 401 {
		t.Errorf("chưa đăng nhập: %v", err)
	}
	s.access = fakeAccess{uidHead: {"view", "create"}, uidMy: {"view"}, uidVu: {"create"}}
	for name, u := range map[string]string{"người làm": uidMy, "có Tạo mà không có Xem": uidVu, "không xem được tab": uidQS} {
		who, ctxU := as(u, "x", "staff", "c1")
		if _, err := s.EditTask(ctxU, who, "1", patch(repo, "title", "x")); status(err) != 403 {
			t.Errorf("%s: %v", name, err)
		}
	}
	if got := str(t, []any{repo.tasks[0], repo.people[0], repo.people[1]}); got != before {
		t.Errorf("bị từ chối mà vẫn ghi:\n%s\n%s", before, got)
	}
}
