package marketing

import (
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Nhập việc Lark khi Thái, Hà My chỉ có bản thêm tay, rồi nối với tài khoản: điểm theo sang tài khoản.
func TestNoiNguoiThemTay(t *testing.T) {
	s, repo, data := larkEnv(t)
	lead, ctx := as(uidLead, "lead", "staff", "c1")
	const thai, my = "a0000001-0000-4000-8000-000000000000", "a0000007-0000-4000-8000-000000000000"
	accounts, staff := repo.users, repo.staff
	// trước khi có tài khoản
	repo.users = pick(accounts, func(u *omap.Map) bool { return u.Val("id") != thai && u.Val("id") != my })
	repo.staff = pick(staff, func(r *omap.Map) bool { return r.Val("tai_khoan_id") != thai && r.Val("tai_khoan_id") != my })
	repo.staff = append(repo.staff,
		omap.Of("id", 30.0, "tai_khoan_id", nil, "ten", "Thái", "vi_tri", "media", "trang_thai", stWork, "cap_nhat", "t30"),
		omap.Of("id", 31.0, "tai_khoan_id", nil, "ten", "My", "vi_tri", "intern_content", "trang_thai", stWork, "cap_nhat", "t31"))
	if _, err := s.ImportLark(ctx, data, nil, true); err != nil {
		t.Fatal(err)
	}
	// tạo tài khoản sau: My đã được xếp vị trí cho tài khoản, Thái thì chưa
	repo.users = accounts
	repo.staff = append(repo.staff, omap.Of("id", 40.0, "tai_khoan_id", my, "ten", "Hà My", "vi_tri", "intern_content", "trang_thai", stWork))
	points := func(name string) any {
		t.Helper()
		r, err := s.Performance(ctx, lead, "2026-11-01", "2026-11-30")
		if err != nil {
			t.Fatal(err)
		}
		if row := rowOf(r, name); row != nil {
			return row.Val("points")
		}
		return nil
	}
	link := func(id, uid, seen string) (*omap.Map, error) {
		return s.LinkStaff(ctx, lead, id, omap.Of("userId", uid, "updatedAt", seen))
	}

	staffLead, staffCtx := as(uidMy, "my", "staff", "c1")
	if _, err := s.LinkStaff(staffCtx, staffLead, "30", omap.Of("userId", thai, "updatedAt", "t30")); status(err) != 403 {
		t.Errorf("nhân viên: %v", err)
	}
	for name, c := range map[string]struct {
		id, uid, seen string
		code          int
	}{
		"bản cũ":             {"30", thai, "cũ", 409},
		"dòng của tài khoản": {"40", thai, "x", 409},
		"người ngoài phòng":  {"30", uidQS, "t30", 400},
	} {
		if _, err := link(c.id, c.uid, c.seen); status(err) != c.code {
			t.Errorf("%s: %v", name, err)
		}
	}

	r, err := link("30", thai, "t30")
	if err != nil || r.Val("tasks") != 82 {
		t.Fatalf("nối Thái: %v %v", r, err)
	}
	if got := points("Thái"); got != 68.0 {
		t.Errorf("điểm của tài khoản Thái: %v", got)
	}
	if x := jsval.Str(repo.staff[len(repo.staff)-1].Val("tai_khoan_id")); x != my {
		t.Errorf("thứ tự dòng: %v", x)
	}
	for _, p := range repo.people {
		if p.Val("ten") == "Thái" && p.Val("tai_khoan_id") != thai {
			t.Fatalf("còn dòng chưa chuyển: %v", p)
		}
	}
	for _, x := range repo.sessions {
		if x.Val("ten") == "Thái" && x.Val("tai_khoan_id") != thai {
			t.Fatalf("còn giờ làm chưa chuyển: %v", x)
		}
	}

	// tài khoản đã có dòng: bỏ dòng thêm tay. Một việc đã có cả hai thì chỉ còn một.
	var both any
	for _, p := range repo.people {
		if p.Val("ten") == "My" && p.Val("vai_tro") == roleDoer {
			both = p.Val("cong_viec_id")
			break
		}
	}
	repo.people = append(repo.people, omap.Of("id", 9999.0, "cong_viec_id", both, "tai_khoan_id", my, "ten", "Hà My", "vai_tro", roleDoer))
	before := len(repo.staff)
	if _, err := link("31", my, "t31"); err != nil {
		t.Fatal(err)
	}
	if len(repo.staff) != before-1 {
		t.Errorf("dòng thêm tay chưa bỏ: %d %d", before, len(repo.staff))
	}
	n := 0
	for _, p := range repo.people {
		if p.Val("cong_viec_id") == both && p.Val("tai_khoan_id") == my && p.Val("vai_tro") == roleDoer {
			n++
		}
	}
	if n != 1 {
		t.Errorf("việc có %d dòng của cùng một người", n)
	}
	if got := points("Hà My"); got != 51.0 {
		t.Errorf("điểm của tài khoản Hà My: %v", got)
	}
}
