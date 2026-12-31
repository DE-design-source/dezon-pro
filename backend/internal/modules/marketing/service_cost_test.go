package marketing

import (
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func costBody(label string, amount any) *omap.Map { return omap.Of("label", label, "amount", amount) }

// Người của việc ghi được, chi tiết việc trả khoản + quyền xoá đúng người xem; lịch sử có cả lần thêm, lần xoá.
func TestPhatSinh_themXoa(t *testing.T) {
	s, repo, _ := workSvc(t)
	was := repo.tasks[0].Val("cap_nhat")
	my, ctxMy := as(uidMy, "my", "staff", "c1")
	d, err := s.AddCost(ctxMy, my, "1", costBody(" Booking diễn viên ", 44424552.0))
	if err != nil {
		t.Fatal(err)
	}
	cs := jsval.AsArray(d.Val("costs"))
	if len(cs) != 1 || d.Val("canAddCost") != true || repo.tasks[0].Val("cap_nhat") != was {
		t.Fatalf("chi tiết việc: %v, cập nhật %v -> %v", cs, was, repo.tasks[0].Val("cap_nhat"))
	}
	c := jsval.AsMap(cs[0])
	if c.Val("label") != "Booking diễn viên" || c.Val("amount") != 44424552.0 || jsval.AsMap(c.Val("by")).Val("name") != "Trần My" || c.Val("canRemove") != true {
		t.Errorf("khoản: %v", c)
	}
	last := func() string { return jsval.Str(repo.events[len(repo.events)-1].Val("noi_dung")) }
	if last() != "thêm phát sinh Booking diễn viên 44.424.552 đ" {
		t.Errorf("lịch sử thêm: %q", last())
	}

	// người khác của việc: thêm được, không xoá được khoản của người khác
	vu, ctxVu := as(uidVu, "vu", "subadmin", "c1")
	if d, err = s.GetTask(ctxVu, vu, "1"); err != nil {
		t.Fatal(err)
	}
	if d.Val("canAddCost") != true || jsval.AsMap(jsval.AsArray(d.Val("costs"))[0]).Val("canRemove") != false {
		t.Errorf("người cùng việc: %v %v", d.Val("canAddCost"), d.Val("costs"))
	}
	if _, err = s.RemoveCost(ctxVu, vu, "1", "1"); status(err) != 403 || len(repo.costs) != 1 {
		t.Errorf("xoá khoản của người khác: %v, còn %d", err, len(repo.costs))
	}

	// khoản của việc khác, mã sai: 409, không xoá gì
	head, ctxHead := as(uidHead, "head", "staff", "c1")
	for _, x := range [][2]string{{"2", "1"}, {"1", "99"}, {"1", "a"}, {"1", ""}} {
		if _, err = s.RemoveCost(ctxHead, head, x[0], x[1]); status(err) != 409 || len(repo.costs) != 1 {
			t.Errorf("việc %s khoản %q: %v, còn %d", x[0], x[1], err, len(repo.costs))
		}
	}

	// Head xoá được khoản của người khác; người ghi tự xoá được khoản của mình
	if d, err = s.RemoveCost(ctxHead, head, "1", "1"); err != nil || len(jsval.AsArray(d.Val("costs"))) != 0 || last() != "xóa phát sinh Booking diễn viên 44.424.552 đ" {
		t.Errorf("Head xoá: %v %q", err, last())
	}
	if _, err = s.AddCost(ctxMy, my, "1", costBody("Khác", 1.0)); err != nil {
		t.Fatal(err)
	}
	id := jsval.Str(repo.costs[0].Val("id"))
	if _, err = s.RemoveCost(ctxMy, my, "1", id); err != nil || len(repo.costs) != 0 {
		t.Errorf("tự xoá: %v, còn %d", err, len(repo.costs))
	}
}

// Người ngoài việc chỉ xem; người giao việc không còn ô Tạo vẫn ghi, xoá được; không xem được tab thì bị từ chối.
func TestPhatSinh_quyen(t *testing.T) {
	s, repo, _ := workSvc(t)
	acc := s.access.(fakeAccess)
	acc[uidQS] = []string{"view"}
	qs, ctxQS := as(uidQS, "qs", "staff", "c1")
	if _, err := s.AddCost(ctxQS, qs, "1", costBody("Khác", 5.0)); status(err) != 403 {
		t.Errorf("người ngoài việc: %v", err)
	}
	if d, err := s.GetTask(ctxQS, qs, "1"); err != nil || d.Val("canAddCost") != false {
		t.Errorf("người ngoài việc xem: %v %v", d, err)
	}
	repo.tasks[0].Set("nguoi_tao", strings.ToUpper(uidQS))
	if _, err := s.AddCost(ctxQS, qs, "1", costBody("Khác", 5.0)); err != nil {
		t.Errorf("người giao việc: %v", err)
	}
	acc[uidQS] = nil
	if _, err := s.AddCost(ctxQS, qs, "1", costBody("Khác", 5.0)); status(err) != 403 {
		t.Errorf("không xem được tab, thêm: %v", err)
	}
	if _, err := s.RemoveCost(ctxQS, qs, "1", "1"); status(err) != 403 {
		t.Errorf("không xem được tab, xoá: %v", err)
	}
	if len(repo.costs) != 1 {
		t.Errorf("còn %d khoản", len(repo.costs))
	}
}

func TestPhatSinh_duLieuSai(t *testing.T) {
	s, repo, _ := workSvc(t)
	my, ctx := as(uidMy, "my", "staff", "c1")
	for _, b := range []*omap.Map{nil, omap.New(), costBody("", 5.0), costBody("Ăn trưa", 5.0), costBody("Khác", nil), costBody("Khác", "5"),
		costBody("Khác", 0.0), costBody("Khác", -1.0), costBody("Khác", 1.5), costBody("Khác", 1e10+1)} {
		if _, err := s.AddCost(ctx, my, "1", b); status(err) != 400 {
			t.Errorf("%v: %v", b, err)
		}
	}
	if _, err := s.AddCost(ctx, my, "99", costBody("Khác", 5.0)); status(err) != 404 {
		t.Errorf("việc không có: %v", err)
	}
	if len(repo.costs) != 0 {
		t.Fatalf("đã ghi %d khoản", len(repo.costs))
	}
	for i := 0; i < maxCosts; i++ {
		if _, err := s.AddCost(ctx, my, "1", costBody("Khác", 1e10)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.AddCost(ctx, my, "1", costBody("Khác", 5.0)); status(err) != 400 || len(repo.costs) != maxCosts {
		t.Errorf("quá số khoản: %v, %d", err, len(repo.costs))
	}
}
