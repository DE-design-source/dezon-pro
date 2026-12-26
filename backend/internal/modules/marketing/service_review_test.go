package marketing

import (
	"context"
	"strings"
	"testing"

	"qspro-backend/internal/shared/omap"
)

// submitted: workSvc với việc 1 đã nộp v1.
func submitted(t *testing.T) (*Service, *fakeRepo) {
	t.Helper()
	s, repo, _ := workSvc(t)
	my, ctx := as(uidMy, "my", "staff", "c1")
	if _, err := s.SubmitTask(ctx, my, "1", sub(0)); err != nil {
		t.Fatal(err)
	}
	return s, repo
}

func approve(last, stars any) *omap.Map { return omap.Of("lastVersion", last, "stars", stars) }
func giveBack(last, reason any) *omap.Map {
	return omap.Of("lastVersion", last, "reason", reason)
}

// Trả lại -> Cần sửa kèm lý do; nộp v2, duyệt 5 sao, dán link -> Đã đăng; v1 và lý do còn nguyên.
func TestTraLaiRoiDuyetRoiDang(t *testing.T) {
	s, _ := submitted(t)
	head, ctxL := as(uidHead, "head", "staff", "c1")
	my, ctxM := as(uidMy, "my", "staff", "c1")
	r, err := s.ReturnTask(ctxL, head, "1", giveBack(1.0, "  Sai logo "))
	if err != nil {
		t.Fatal(err)
	}
	by := `"by":{"id":"` + uidHead + `","username":"head","name":"Lê Head"},"at":"2026-12-25T08:00:00.000Z"}`
	returned := `"review":{"decision":"returned","stars":null,"reason":"Sai logo",` + by
	if got := str(t, r.Val("submissions")); r.Val("status") != "fix" || !strings.Contains(got, returned) {
		t.Errorf("trả lại: %v %s", r.Val("status"), got)
	}
	if _, err := s.StartTask(ctxM, my, "1"); err != nil {
		t.Errorf("làm tiếp sau khi bị trả lại: %v", err)
	}
	if _, err := s.SubmitTask(ctxM, my, "1", sub(1, "caption", "Bản hai")); err != nil {
		t.Fatal(err)
	}
	if r, err = s.ApproveTask(ctxL, head, "1", approve(2.0, 5.0)); err != nil {
		t.Fatal(err)
	}
	got := str(t, r.Val("submissions"))
	for _, want := range []string{`"version":1,"caption":"Bài đăng"`, returned, `"version":2,"caption":"Bản hai"`,
		`"review":{"decision":"approved","stars":5,"reason":"",` + by} {
		if !strings.Contains(got, want) {
			t.Errorf("thiếu %s: %s", want, got)
		}
	}
	if r.Val("status") != "approved" || r.Val("canWork") != false || r.Val("post") != nil {
		t.Errorf("sau duyệt: %s", str(t, r))
	}
	if r, err = s.PostTask(ctxM, my, "1", omap.Of("url", " https://facebook.com/x/1 ")); err != nil {
		t.Fatal(err)
	}
	want := `{"url":"https://facebook.com/x/1","by":{"id":"` + uidMy + `","username":"my","name":"Trần My"},"at":"2026-12-25T08:00:00.000Z"}`
	if r.Val("status") != "posted" || str(t, r.Val("post")) != want {
		t.Errorf("sau đăng: %s", str(t, r))
	}
}

// Head tự duyệt việc của mình và đăng được dù không ở trong việc; super "xem như" công ty lưu tên đăng nhập.
func TestHeadVaSuperDuyet(t *testing.T) {
	s, repo := submitted(t)
	repo.people[0].Set("tai_khoan_id", uidHead)
	head, ctxL := as(uidHead, "head", "staff", "c1")
	if _, err := s.ApproveTask(ctxL, head, "1", approve(1.0, 1.0)); err != nil {
		t.Errorf("tự duyệt: %v", err)
	}
	repo.people = nil
	if _, err := s.PostTask(ctxL, head, "1", omap.Of("url", "http://x.vn")); err != nil {
		t.Errorf("Head ngoài việc đăng: %v", err)
	}

	s, repo = submitted(t)
	repo.users = repo.users[:3] // super không thuộc công ty đang xem
	sup, ctxS := as(uidSup, "sup", "super", "c1")
	if r, err := s.ReturnTask(ctxS, sup, "1", giveBack(1.0, "x")); err != nil || repo.submissions[0].Val("ten_nguoi_duyet") != "sup" {
		t.Errorf("super trả lại: %v %v", r, err)
	}
	repo.tasks[0].Set("trang_thai", "review")
	if _, err := s.ApproveTask(ctxS, sup, "1", approve(1.0, 3.0)); err != nil {
		t.Errorf("super duyệt: %v", err)
	}
	if _, err := s.PostTask(ctxS, sup, "1", omap.Of("url", "https://x.vn/1")); err != nil {
		t.Errorf("super đăng: %v", err)
	}
}

// Người chỉ viết content đánh dấu đăng được; lý do 1000 ký tự, link 2000 ký tự còn được nhận.
func TestContentDangVaBienDoDai(t *testing.T) {
	s, repo, _ := workSvc(t) // việc 2: My viết content, Vũ làm
	my, ctxM := as(uidMy, "my", "staff", "c1")
	head, ctxL := as(uidHead, "head", "staff", "c1")
	if _, err := s.SubmitTask(ctxM, my, "2", sub(0)); err != nil {
		t.Fatal(err)
	}
	reason := strings.Repeat("ă", 1000)
	if _, err := s.ReturnTask(ctxL, head, "2", giveBack(1.0, reason)); err != nil || repo.submissions[0].Val("ly_do_tra") != reason {
		t.Errorf("lý do 1000 ký tự: %v", err)
	}
	repo.tasks[1].Set("trang_thai", "approved")
	link := "https://x.vn/" + strings.Repeat("a", 2000-len("https://x.vn/"))
	if _, err := s.PostTask(ctxM, my, "2", omap.Of("url", link)); err != nil || repo.tasks[1].Val("link_bai") != link {
		t.Errorf("người viết content đăng: %v", err)
	}
}

// Sai dữ liệu 400, sai quyền 401 / 403, không có việc 404, bản cũ 409: không ghi gì.
func TestDuyetBiTuChoi(t *testing.T) {
	s, repo := submitted(t)
	snap := func() string { return str(t, omap.Of("t", repo.tasks[0], "s", repo.submissions[0])) }
	before := snap()
	type caller struct{ uid, u, role, ct string }
	head, my, qs := caller{uidHead, "head", "staff", "c1"}, caller{uidMy, "my", "staff", "c1"}, caller{uidQS, "qs", "staff", "c1"}
	vu, sup := caller{uidVu, "vu", "subadmin", "c1"}, caller{uidSup, "sup", "super", ""}
	do := func(act string, c caller, id string, b *omap.Map) error {
		a, ctx := as(c.uid, c.u, c.role, c.ct)
		var err error
		switch act {
		case "duyệt":
			_, err = s.ApproveTask(ctx, a, id, b)
		case "trả":
			_, err = s.ReturnTask(ctx, a, id, b)
		default:
			_, err = s.PostTask(ctx, a, id, b)
		}
		return err
	}
	link := omap.Of("url", "https://x.vn/1")
	check := func(act string, c caller, id string, b *omap.Map, want int) {
		t.Helper()
		if err := do(act, c, id, b); status(err) != want {
			t.Errorf("%s %s việc %s: %v, muốn %d", c.u, act, id, err, want)
		}
	}
	for _, c := range []caller{my, vu, qs} { // vu có edit, delete nhưng không có create
		check("duyệt", c, "1", approve(1.0, 5.0), 403)
		check("trả", c, "1", giveBack(1.0, "x"), 403)
	}
	for _, id := range []string{"99", "abc"} {
		check("duyệt", head, id, approve(1.0, 5.0), 404)
		check("trả", head, id, giveBack(1.0, "x"), 404)
		check("đăng", head, id, link, 404)
	}
	check("duyệt", sup, "1", approve(1.0, 5.0), 404) // super chưa chọn công ty
	for _, stars := range []any{nil, 0.0, 6.0, 4.5, "5"} {
		check("duyệt", head, "1", approve(1.0, stars), 400)
	}
	for _, last := range []any{nil, 0.0, -1.0, 1.5, "1"} {
		check("duyệt", head, "1", approve(last, 5.0), 400)
		check("trả", head, "1", giveBack(last, "x"), 400)
	}
	for _, reason := range []any{nil, "", " \n ", 5.0, strings.Repeat("ă", 1001)} {
		check("trả", head, "1", giveBack(1.0, reason), 400)
	}
	for _, u := range []any{nil, "", "x.vn", "ftp://x.vn", "javascript:alert(1)", "https://", 5.0, "https://x.vn/" + strings.Repeat("a", 2000)} {
		check("đăng", my, "1", omap.Of("url", u), 400)
	}
	check("duyệt", head, "1", nil, 400)
	check("trả", head, "1", nil, 400)
	check("đăng", my, "1", nil, 400)
	check("duyệt", head, "1", approve(2.0, 5.0), 409)
	check("trả", head, "1", giveBack(2.0, "x"), 409)
	check("đăng", my, "1", link, 409)
	if after := snap(); after != before {
		t.Errorf("bị từ chối mà vẫn ghi:\n%s\n%s", before, after)
	}
	for _, st := range []string{"todo", "doing", "fix", "approved", "posted"} {
		repo.tasks[0].Set("trang_thai", st)
		before := snap()
		check("duyệt", head, "1", approve(1.0, 5.0), 409)
		check("trả", head, "1", giveBack(1.0, "x"), 409)
		if st != "approved" {
			check("đăng", head, "1", link, 409)
		}
		if after := snap(); after != before {
			t.Errorf("việc %s bị từ chối mà vẫn ghi: %s", st, after)
		}
	}
	repo.tasks[0].Set("trang_thai", "approved")
	before = snap()
	check("đăng", qs, "1", link, 403)
	repo.people = repo.people[2:] // My, Vũ không còn ở việc 1
	check("đăng", my, "1", link, 403)
	s.access = fakeAccess{uidHead: {"create"}} // có Tạo nhưng bị bỏ Xem
	check("duyệt", head, "1", approve(1.0, 5.0), 403)
	check("đăng", head, "1", link, 403)
	for _, fn := range []func(context.Context) error{
		func(c context.Context) error { _, e := s.ApproveTask(c, nil, "1", approve(1.0, 5.0)); return e },
		func(c context.Context) error { _, e := s.ReturnTask(c, nil, "1", giveBack(1.0, "x")); return e },
		func(c context.Context) error { _, e := s.PostTask(c, nil, "1", link); return e },
	} {
		if err := fn(context.Background()); status(err) != 401 {
			t.Errorf("chưa đăng nhập: %v", err)
		}
	}
	if after := snap(); after != before {
		t.Errorf("đăng bị từ chối mà vẫn ghi: %s", after)
	}
}
