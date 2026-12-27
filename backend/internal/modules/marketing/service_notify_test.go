package marketing

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/omap"
)

func noted(s *Service) *fakeNotifier {
	n := &fakeNotifier{}
	s.notifier = n
	return n
}

// got: các thông báo đã gửi từ lần gọi trước, xếp theo người nhận.
func (f *fakeNotifier) got() []string {
	out := f.sent
	f.sent = nil
	slices.Sort(out)
	return out
}

func sameNotes(t *testing.T, name string, got, want []string) {
	t.Helper()
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s:\n%s\nmuốn:\n%s", name, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Giao việc: người làm và người viết content nhận, giữ hai vai chỉ nhận một, người giao không tự nhận; thêm người chỉ báo người mới.
func TestBaoNguoiDuocGiao(t *testing.T) {
	s, repo := newSvc()
	n := noted(s)
	head, ctx := as(uidHead, "head", "admin", "c1")
	if _, err := s.CreateTask(ctx, head, body("assignees", []any{uidHead, uidMy}, "contentBy", uidMy)); err != nil {
		t.Fatal(err)
	}
	const giao = `|mk_assign|Lê Head giao cho bạn "Bài Tết", hạn 30/12|1`
	sameNotes(t, "tạo", n.got(), []string{uidMy + giao})

	if _, err := s.EditTask(ctx, head, "1", patch(repo, "deadline", "2026-12-31", "assignees", []any{uidMy, uidVu})); err != nil {
		t.Fatal(err)
	}
	sameNotes(t, "thêm Vũ", n.got(), []string{uidVu + `|mk_assign|Lê Head giao cho bạn "Bài Tết", hạn 31/12|1`})
	if _, err := s.EditTask(ctx, head, "1", patch(repo, "title", "Tên khác", "contentBy", uidVu)); err != nil {
		t.Fatal(err)
	}
	sameNotes(t, "đổi vai trong việc", n.got(), nil)
}

// Nộp -> mọi Head đang hoạt động (không super, không nhân viên, không người khoá); duyệt, trả lại -> người của việc; trễ, sai, thiếu quyền -> không ai.
func TestBaoNopVaDuyet(t *testing.T) {
	s, repo, _ := workSvc(t)
	acc := s.access.(fakeAccess)
	acc[uidQS] = []string{"view", "create"} // Head thứ hai, phòng khác
	byID(repo.users)[uidQS].Set("role", "admin")
	acc[uidVu] = []string{"create"} // có Tạo mà không có Xem: không phải Head
	n := noted(s)
	my, ctxM := as(uidMy, "my", "staff", "c1")
	head, ctxL := as(uidHead, "head", "admin", "c1")
	step := func(_ *omap.Map, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	step(s.SubmitTask(ctxM, my, "1", sub(0)))
	const nop = `|mk_submit|Trần My gửi duyệt "Bài Tết" (bản v1)|1`
	sameNotes(t, "nộp", n.got(), []string{uidHead + nop, uidQS + nop})

	step(s.ReturnTask(ctxL, head, "1", giveBack(1.0, "Sai %s logo "+strings.Repeat("á", 300))))
	tra := `|mk_return|Lê Head trả lại "Bài Tết": Sai %s logo ` + strings.Repeat("á", 188) + `…|1`
	sameNotes(t, "trả lại", n.got(), []string{uidMy + tra, uidVu + tra})

	step(s.SubmitTask(ctxM, my, "1", sub(1)))
	n.got()
	for _, fail := range []func() error{
		func() error { _, err := s.ApproveTask(ctxM, my, "1", approve(2.0, 5.0)); return err },
		func() error { _, err := s.ApproveTask(ctxL, head, "1", approve(2.0, 6.0)); return err },
		func() error { _, err := s.ApproveTask(ctxL, head, "1", approve(1.0, 5.0)); return err },
		func() error { _, err := s.SubmitTask(ctxM, my, "1", sub(2)); return err },
		func() error { _, err := s.CreateTask(ctxM, my, body()); return err },
		func() error {
			_, err := s.EditTask(ctxL, head, "1", omap.Of("updatedAt", "cũ", "assignees", []any{uidHead}))
			return err
		},
	} {
		if fail() == nil {
			t.Error("phải bị từ chối")
		}
	}
	sameNotes(t, "thao tác bị từ chối", n.got(), nil)

	step(s.ApproveTask(ctxL, head, "1", approve(2.0, 5.0)))
	const duyet = `|mk_approve|Lê Head duyệt "Bài Tết" 5 sao|1`
	sameNotes(t, "duyệt", n.got(), []string{uidMy + duyet, uidVu + duyet})

	// tài khoản khoá, tài khoản đã xoá trong việc: không gửi; Head tự nộp thì không tự nhận
	repo.people = append(repo.people, omap.Of("id", 90.0, "cong_viec_id", 2.0, "tai_khoan_id", uidKhoa, "ten", "Khoá", "vai_tro", "doer"),
		omap.Of("id", 91.0, "cong_viec_id", 2.0, "tai_khoan_id", nil, "ten", "Đã xoá", "vai_tro", "doer"),
		omap.Of("id", 92.0, "cong_viec_id", 2.0, "tai_khoan_id", uidHead, "ten", "Head", "vai_tro", "doer"))
	step(s.SubmitTask(ctxL, head, "2", sub(0)))
	sameNotes(t, "Head tự nộp", n.got(), []string{uidQS + `|mk_submit|Lê Head gửi duyệt "Bài Tết" (bản v1)|2`})
	step(s.ApproveTask(ctxL, head, "2", approve(1.0, 4.0)))
	const duyet2 = `|mk_approve|Lê Head duyệt "Bài Tết" 4 sao|2`
	sameNotes(t, "duyệt việc có người khoá", n.got(), []string{uidMy + duyet2, uidVu + duyet2})
}

// Xong phần content: dừng giờ của người viết content, báo người làm, trạng thái giữ nguyên.
func TestXongPhanContent(t *testing.T) {
	s, repo, _ := workSvc(t)
	n := noted(s)
	my, ctxM := as(uidMy, "my", "staff", "c1")
	vu, ctxV := as(uidVu, "vu", "subadmin", "c1")
	head, ctxL := as(uidHead, "head", "admin", "c1")
	if _, err := s.ContentDone(ctxM, my, "2"); status(err) != 400 {
		t.Errorf("chưa bấm giờ: %v", err)
	}
	for _, err := range []error{
		func() error { _, e := s.StartTask(ctxM, my, "2"); return e }(),
		func() error { _, e := s.StartTask(ctxV, vu, "2"); return e }(),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	for name, err := range map[string]error{
		"người làm":       func() error { _, e := s.ContentDone(ctxV, vu, "2"); return e }(),
		"Head ngoài việc": func() error { _, e := s.ContentDone(ctxL, head, "2"); return e }(),
	} {
		if status(err) != 403 {
			t.Errorf("%s: %v", name, err)
		}
	}
	sameNotes(t, "bị từ chối", n.got(), nil)
	r, err := s.ContentDone(ctxM, my, "2")
	if err != nil {
		t.Fatal(err)
	}
	if r.Val("status") != "doing" || len(repo.open(2, uidMy)) != 0 || len(repo.open(2, uidVu)) != 1 {
		t.Errorf("sau khi xong content: %s", str(t, r))
	}
	sameNotes(t, "xong content", n.got(), []string{uidVu + `|mk_content|Trần My đã xong content cho "Bài Tết"|2`})
	repo.tasks[1].Set("trang_thai", "review")
	if _, err := s.ContentDone(ctxM, my, "2"); status(err) != 409 {
		t.Errorf("việc đã gửi duyệt: %v", err)
	}
	sameNotes(t, "409", n.got(), nil)
}

// brokenUsers: đọc tài khoản lỗi từ lần thứ ok+1.
type brokenUsers struct {
	*fakeRepo
	ok int
}

func (b *brokenUsers) Users(ctx context.Context, active bool) ([]*omap.Map, error) {
	if b.ok--; b.ok < 0 {
		return nil, errors.New("mất kết nối")
	}
	return b.fakeRepo.Users(ctx, active)
}

type brokenAccess struct {
	contracts.AccessChecker
	uid string
}

func (b brokenAccess) Can(ctx context.Context, a *actor.Actor, module, tab, action string) (bool, error) {
	if a.UID == b.uid {
		return false, errors.New("mất kết nối")
	}
	return b.AccessChecker.Can(ctx, a, module, tab, action)
}

// Gửi thông báo lỗi không làm hỏng thao tác chính; hỏi quyền một tài khoản lỗi thì Head khác vẫn nhận.
func TestBaoLoiKhongHongThaoTac(t *testing.T) {
	s, repo, _ := workSvc(t)
	n := noted(s)
	my, ctx := as(uidMy, "my", "staff", "c1")
	s.repo = &brokenUsers{repo, 1} // lần đầu lấy tên người nộp, lần sau lúc gửi thông báo thì lỗi, rồi đọc chi tiết cũng lỗi
	_, _ = s.SubmitTask(ctx, my, "1", sub(0))
	if repo.tasks[0].Val("trang_thai") != "review" || len(repo.submissions) != 1 {
		t.Errorf("gửi thông báo lỗi mà việc không nộp được: %v", repo.tasks[0].Val("trang_thai"))
	}
	sameNotes(t, "đọc người lỗi", n.got(), nil)

	s.repo = repo
	acc := s.access.(fakeAccess)
	acc[uidQS] = []string{"view", "create"}
	byID(repo.users)[uidQS].Set("role", "admin")
	s.access = brokenAccess{acc, uidHead}
	if _, err := s.SubmitTask(ctx, my, "2", sub(0)); err != nil {
		t.Fatal(err)
	}
	sameNotes(t, "lỗi quyền của 1 Head", n.got(), []string{uidQS + `|mk_submit|Trần My gửi duyệt "Bài Tết" (bản v1)|2`})
}
