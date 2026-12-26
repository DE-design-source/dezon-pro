package marketing

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// texts: lịch sử của chi tiết việc, mới trước: "tên: câu|...".
func texts(r *omap.Map) string {
	var out []string
	for _, x := range r.Val("history").([]any) {
		m := jsval.AsMap(x)
		out = append(out, jsval.Str(jsval.AsMap(m.Val("by")).Val("name"))+": "+jsval.Str(m.Val("text")))
	}
	return strings.Join(out, "|")
}

// Mỗi thao tác đúng 1 dòng, có giá trị cũ và mới; thao tác lỗi, tạm dừng, bấm tiếp tục, trao đổi, lưu y như cũ thì không có dòng nào.
func TestLichSu(t *testing.T) {
	s, repo := newSvc()
	head, ctx := as(uidHead, "head", "staff", "c1")
	my, ctxM := as(uidMy, "my", "staff", "c1")
	vu, ctxV := as(uidVu, "vu", "subadmin", "c1")
	if _, err := s.CreateTask(ctx, head, body("contentBy", uidVu)); err != nil {
		t.Fatal(err)
	}
	step := func(name string, r *omap.Map, err error, want ...string) *omap.Map {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got := strings.Split(texts(r), "|")
		n := len(repo.events)
		if len(got) != n || strings.Join(got[:len(want)], "|") != strings.Join(want, "|") {
			t.Errorf("%s: %v, muốn đầu danh sách là %v", name, got, want)
		}
		return r
	}
	count := func(name string, n int) {
		t.Helper()
		if len(repo.events) != n {
			t.Fatalf("%s: có %d dòng, muốn %d", name, len(repo.events), n)
		}
	}
	r, err := s.GetTask(ctx, head, "1")
	step("tạo", r, err, "Lê Head: tạo việc")
	r, err = s.EditTask(ctx, head, "1", patch(repo, "deadline", "2027-01-05", "title", "Bài Tết"))
	step("đổi deadline", r, err, "Lê Head: đổi deadline từ 30/12/2026 thành 05/01/2027")
	count("đổi deadline", 2)
	r, err = s.EditTask(ctx, head, "1", patch(repo, "deadline", "2027-01-05", "assignees", []any{uidMy}, "contentBy", uidVu))
	step("lưu y như cũ", r, err)
	count("lưu y như cũ", 2)
	if _, err = s.EditTask(ctx, head, "1", patch(repo, "title", "Khác", "assignees", []any{uidQS})); status(err) != 400 {
		t.Fatalf("người ngoài phòng: %v", err)
	}
	count("sửa lỗi", 2)
	r, err = s.EditTask(ctx, head, "1", patch(repo, "title", "Bài B", "page", "vt", "type", "video", "publishDate", "2027-01-06", "publishTime", "08:00",
		"description", "mới", "assignees", []any{uidHead}, "contentBy", uidMy))
	step("sửa hết", r, err, "Lê Head: đổi người viết content từ vu thành Trần My", "Lê Head: bớt người làm: Trần My", "Lê Head: thêm người làm: Lê Head",
		"Lê Head: sửa mô tả", "Lê Head: đổi lịch đăng từ chưa có thành 06/01/2027 08:00", "Lê Head: đổi loại từ Post thành Video ngắn",
		"Lê Head: đổi page từ Decox thành Vua Thầu", `Lê Head: đổi tên từ "Bài Tết" thành "Bài B"`)
	count("sửa hết", 10)
	if _, err = s.StartTask(ctxV, vu, "1"); status(err) != 403 {
		t.Fatalf("người ngoài việc: %v", err)
	}
	count("bấm giờ bị từ chối", 10)
	r, err = s.StartTask(ctxM, my, "1")
	step("bắt đầu", r, err, "Trần My: bắt đầu làm")
	r, err = s.PauseTask(ctxM, my, "1")
	step("tạm dừng", r, err)
	r, err = s.StartTask(ctxM, my, "1")
	step("tiếp tục", r, err)
	count("tạm dừng, tiếp tục", 11)
	r, err = s.StartTask(ctx, head, "1")
	step("người thứ hai bắt đầu", r, err, "Lê Head: bắt đầu làm")
	r, err = s.ContentDone(ctxM, my, "1")
	step("xong content", r, err, "Trần My: xong phần content")
	r, err = s.SubmitTask(ctx, head, "1", omap.Of("lastVersion", 0.0, "caption", "a"))
	step("nộp", r, err, "Lê Head: gửi duyệt bản v1")
	r, err = s.ReturnTask(ctx, head, "1", omap.Of("lastVersion", 1.0, "reason", "Sai màu"))
	step("trả lại", r, err, "Lê Head: trả lại bản v1: Sai màu")
	r, err = s.SubmitTask(ctx, head, "1", omap.Of("lastVersion", 1.0, "caption", "b"))
	step("nộp lại", r, err, "Lê Head: gửi duyệt bản v2")
	r, err = s.ApproveTask(ctx, head, "1", omap.Of("lastVersion", 2.0, "stars", 5.0))
	step("duyệt", r, err, "Lê Head: duyệt bản v2, 5 sao")
	if _, err = s.ApproveTask(ctx, head, "1", omap.Of("lastVersion", 2.0, "stars", 5.0)); status(err) != 409 {
		t.Fatalf("duyệt lần hai: %v", err)
	}
	r, err = s.CommentTask(ctx, head, "1", omap.Of("text", "hay"))
	step("trao đổi", r, err)
	count("duyệt hỏng, trao đổi", 17)
	link := "https://fb.com/" + strings.Repeat("a", maxURL-15)
	r, err = s.PostTask(ctx, head, "1", omap.Of("url", link))
	if err != nil || runeLen(jsval.Str(repo.events[17].Val("noi_dung"))) != maxEvent || !strings.HasPrefix(texts(r), "Lê Head: đánh dấu Đã đăng: https://fb.com/aaa") {
		t.Errorf("đăng với link dài nhất: %v", err)
	}
}
