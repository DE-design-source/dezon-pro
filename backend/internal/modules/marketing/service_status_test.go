package marketing

import (
	"slices"
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// moveTo: thân yêu cầu hợp lệ để chuyển sang st; versions = số bản đã nộp của việc.
func moveTo(st string, task *omap.Map, versions int) *omap.Map {
	b := omap.Of("status", st, "updatedAt", jsval.Str(task.Val("cap_nhat")))
	switch st {
	case "approved":
		if versions > 0 {
			b.Set("stars", 4.0)
		}
	case "fix":
		b.Set("reason", "Sai logo")
	case "posted":
		b.Set("url", "https://fb.com/1")
	}
	return b
}

// Mọi cặp trạng thái, có và chưa có bản nộp: chuyển được, giữ bản nộp, đồng hồ chỉ còn chạy ở Đang làm, link chỉ có ở Đã đăng,
// đúng 1 dòng lịch sử, đúng người nhận chuông.
func TestDoiTrangThaiMoiCap(t *testing.T) {
	all := []string{"todo", "doing", "review", "fix", "approved", "posted"}
	head, ctx := as(uidHead, "head", "admin", "c1")
	for versions := range 2 {
		for _, from := range all {
			for _, to := range all {
				name := from + " -> " + to
				s, repo, _ := workSvc(t)
				if versions == 1 {
					s, repo = submitted(t)
				}
				n := &fakeNotifier{}
				s.notifier = n
				task := repo.tasks[0].Set("trang_thai", from)
				if from == "posted" {
					task.Set("link_bai", "https://cu.vn").Set("nguoi_dang", uidMy).Set("ten_nguoi_dang", "Trần My").Set("dang_luc", "2026-12-24T08:00:00.000Z")
				}
				if from == "doing" {
					_ = repo.InsertSession(ctx, omap.Of("cong_viec_id", 1.0, "tai_khoan_id", uidMy, "ten", "Trần My", "bat_dau", "2026-12-25T07:00:00.000Z"))
				}
				events := len(repo.events)
				r, err := s.SetTaskStatus(ctx, head, "1", moveTo(to, task, versions))
				if err != nil {
					t.Fatalf("%s (%d bản): %v", name, versions, err)
				}
				if r.Val("status") != to || len(jsval.AsArray(r.Val("submissions"))) != versions {
					t.Errorf("%s: %s", name, str(t, r))
				}
				if got := len(repo.open(1, "")); (got > 0) != (from == "doing" && to == "doing") {
					t.Errorf("%s: còn %d đồng hồ", name, got)
				}
				if (r.Val("post") != nil) != (to == "posted") || (to != "posted" && jsval.Str(task.Val("ten_nguoi_dang")) != "") {
					t.Errorf("%s: post %v", name, r.Val("post"))
				}
				if from == to {
					if len(repo.events) != events || len(n.sent) != 0 {
						t.Errorf("%s: phải không đổi gì, %v %v", name, repo.events[events:], n.sent)
					}
					continue
				}
				want := "đổi trạng thái từ " + statusNames[from] + " thành " + statusNames[to]
				if from == "posted" {
					want += ", gỡ link bài https://cu.vn"
				}
				switch {
				case to == "fix":
					want += ": Sai logo"
				case to == "posted":
					want += ": https://fb.com/1"
				case to == "approved" && versions == 1:
					want += ", bản v1 4 sao"
				}
				if len(repo.events) != events+1 || jsval.Str(repo.events[events].Val("noi_dung")) != want {
					t.Errorf("%s: lịch sử %v, cần %q", name, repo.events[events:], want)
				}
				kind := map[string]string{"review": "", "fix": kindReturn, "approved": kindApprove}[to] // Head tự chuyển sang Chờ duyệt: không có Head khác
				if (kind == "" && len(n.sent) != 0) || (kind != "" && (len(n.sent) != 2 || !strings.Contains(n.sent[0], "|"+kind+"|"))) {
					t.Errorf("%s: chuông %v", name, n.sent)
				}
			}
		}
	}
}

// Kết quả mới thay hẳn kết quả cũ của bản nộp: trả lại rồi duyệt không còn lý do, duyệt rồi trả lại không còn sao; duyệt lại bằng nút Duyệt cũng vậy.
func TestDoiTrangThaiThayKetQuaDuyet(t *testing.T) {
	s, repo := submitted(t)
	head, ctx := as(uidHead, "head", "admin", "c1")
	task, sub1 := repo.tasks[0], repo.submissions[0]
	check := func(step, decision, stars, reason string) {
		t.Helper()
		if got := []string{jsval.Str(sub1.Val("ket_qua")), jsval.Str(sub1.Val("sao")), jsval.Str(sub1.Val("ly_do_tra"))}; !slices.Equal(got, []string{decision, stars, reason}) {
			t.Errorf("%s: %q", step, got)
		}
	}
	move := func(to string) {
		t.Helper()
		if _, err := s.SetTaskStatus(ctx, head, "1", moveTo(to, task, 1)); err != nil {
			t.Fatalf("sang %s: %v", to, err)
		}
	}
	move("fix")
	check("trả lại", "returned", "", "Sai logo")
	if c := repo.comments; len(c) != 1 || c[0].Val("noi_dung") != "Sai logo" {
		t.Errorf("lý do phải hiện ở trao đổi: %v", c)
	}
	move("approved")
	check("duyệt", "approved", "4", "")
	move("fix")
	check("trả lại lần nữa", "returned", "", "Sai logo")
	old := jsval.Str(task.Val("cap_nhat"))
	task.Set("cap_nhat", "2026-12-25T08:00:01.000Z")
	move("review")
	task.Set("cap_nhat", "2026-12-25T08:00:02.000Z")
	for name, call := range map[string]func() error{
		"duyệt": func() error {
			_, err := s.ApproveTask(ctx, head, "1", approve(1.0, 5.0).Set("updatedAt", old))
			return err
		},
		"trả lại": func() error {
			_, err := s.ReturnTask(ctx, head, "1", giveBack(1.0, "x").Set("updatedAt", old))
			return err
		},
	} {
		if err := call(); status(err) != 409 {
			t.Errorf("%s bằng bản cũ sau khi việc đi vòng về Chờ duyệt: %v, cần 409", name, err)
		}
	}
	check("bản cũ bị từ chối", "returned", "", "Sai logo")
	if _, err := s.ApproveTask(ctx, head, "1", approve(1.0, 5.0)); err != nil {
		t.Fatal(err)
	}
	check("nút Duyệt", "approved", "5", "")
}

func TestDoiTrangThaiLoi(t *testing.T) {
	s, repo := submitted(t)
	head, ctx := as(uidHead, "head", "admin", "c1")
	task := repo.tasks[0]
	before, events := str(t, task), len(repo.events)
	set := func(st string, kv ...any) *omap.Map {
		b := moveTo(st, task, 1)
		for i := 0; i+1 < len(kv); i += 2 {
			b.Set(kv[i].(string), kv[i+1])
		}
		return b
	}
	for name, b := range map[string]*omap.Map{
		"không có thân": nil, "trạng thái lạ": set("cancel"), "trạng thái sai kiểu": set("todo", "status", 1.0), "thiếu updatedAt": set("todo", "updatedAt", ""),
		"có bản nộp mà không chấm sao": set("approved", "stars", nil), "6 sao": set("approved", "stars", 6.0), "sao lẻ": set("approved", "stars", 1.5),
		"thiếu lý do": set("fix", "reason", "  "), "lý do dài": set("fix", "reason", strings.Repeat("a", maxReason+1)),
		"thiếu link": set("posted", "url", ""), "link lạ": set("posted", "url", "javascript:alert(1)"),
	} {
		if _, err := s.SetTaskStatus(ctx, head, "1", b); status(err) != 400 {
			t.Errorf("%s: %v, cần 400", name, err)
		}
	}
	if _, err := s.SetTaskStatus(ctx, head, "1", set("todo", "updatedAt", "2020-01-01T00:00:00.000Z")); status(err) != 409 {
		t.Errorf("bản cũ: %v", err)
	}
	if _, err := s.SetTaskStatus(ctx, head, "99", set("todo")); status(err) != 404 {
		t.Errorf("việc không có: %v", err)
	}
	for _, u := range []struct{ uid, name, role string }{{uidMy, "my", "staff"}, {uidVu, "vu", "subadmin"}, {uidQS, "qs", "staff"}} {
		a, c := as(u.uid, u.name, u.role, "c1")
		if _, err := s.SetTaskStatus(c, a, "1", set("approved")); status(err) != 403 {
			t.Errorf("%s: %v, cần 403", u.name, err)
		}
	}
	if str(t, task) != before || len(repo.events) != events {
		t.Errorf("bị từ chối mà dữ liệu đổi: %s", str(t, task))
	}
	repo.submissions = nil
	if _, err := s.SetTaskStatus(ctx, head, "1", set("approved")); status(err) != 400 {
		t.Errorf("chưa nộp mà chấm sao: %v", err)
	}
}

// Nhân viên (kể cả có ô Tạo) và phó quản trị: người của việc chuyển được tới Chờ duyệt, không tự duyệt, trả lại, đăng hay rút việc đã duyệt.
func TestNhanVienChiChuyenToiChoDuyet(t *testing.T) {
	const uidTao = "99999999-9999-4999-8999-999999999999"
	for _, u := range []struct{ uid, name, role string }{{uidMy, "my", "staff"}, {uidVu, "vu", "subadmin"}, {uidTao, "tao", "staff"}} {
		for from := range statusNames {
			for to := range statusNames {
				s, repo := submitted(t)
				s.access.(fakeAccess)[uidTao] = []string{"view", "create"}
				repo.users = append(repo.users, user(uidTao, "tao", "Người Tạo", "Marketing", "staff", true))
				task := repo.tasks[0].Set("trang_thai", from)
				a, ctx := as(u.uid, u.name, u.role, "c1")
				before := str(t, task)
				_, err := s.SetTaskStatus(ctx, a, "1", moveTo(to, task, 1))
				ok := (to == "todo" || to == "doing" || to == "review") && from != "approved" && from != "posted"
				if ok && (err != nil || jsval.Str(task.Val("trang_thai")) != to) {
					t.Errorf("%s %s -> %s: %v", u.name, from, to, err)
				}
				if !ok && (status(err) != 403 || str(t, task) != before) {
					t.Errorf("%s %s -> %s: %v, cần 403 và không đổi gì", u.name, from, to, err)
				}
			}
		}
		s, repo := submitted(t)
		s.access.(fakeAccess)[uidTao] = []string{"view", "create"}
		a, ctx := as(u.uid, u.name, u.role, "c1")
		if _, err := s.ApproveTask(ctx, a, "1", approve(1.0, 5.0)); status(err) != 403 {
			t.Errorf("%s duyệt: %v, cần 403", u.name, err)
		}
		if _, err := s.ReturnTask(ctx, a, "1", giveBack(1.0, "x")); status(err) != 403 {
			t.Errorf("%s trả lại: %v, cần 403", u.name, err)
		}
		if jsval.Str(repo.tasks[0].Val("trang_thai")) != "review" {
			t.Errorf("%s: việc bị đổi thành %v", u.name, repo.tasks[0].Val("trang_thai"))
		}
		if l, err := s.ListTasks(ctx, a); err != nil || l.Val("canApprove") != false {
			t.Errorf("%s: canApprove phải là false, %v", u.name, err)
		}
	}
	// không phải người của việc, không có ô Tạo: không chuyển được
	s, repo := submitted(t)
	repo.people = pick(repo.people, func(x *omap.Map) bool { return x.Val("tai_khoan_id") != uidVu })
	vu, ctx := as(uidVu, "vu", "subadmin", "c1")
	if _, err := s.SetTaskStatus(ctx, vu, "1", moveTo("doing", repo.tasks[0], 1)); status(err) != 403 {
		t.Errorf("người ngoài việc: %v, cần 403", err)
	}
	head, ctx := as(uidHead, "head", "admin", "c1")
	if l, err := s.ListTasks(ctx, head); err != nil || l.Val("canApprove") != true {
		t.Errorf("quản trị phải có canApprove: %v", err)
	}
}
