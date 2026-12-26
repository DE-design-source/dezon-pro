package marketing

import (
	"os"
	"strings"
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const larkFile = "../../../../frontend/src/pages/Marketing/data/mktRealData.js"

// larkEnv: công ty có đủ page, nhân sự như bản demo (Đại, Hoàng không có tài khoản).
func larkEnv(t *testing.T) (*Service, *fakeRepo, []byte) {
	t.Helper()
	data, err := os.ReadFile(larkFile)
	if err != nil {
		t.Fatal(err)
	}
	s, repo := newSvc()
	repo.pages = nil
	for team, keys := range map[string]string{"BRANDS": "decox design dezon indust mas", "THAU": "dc kp smt hmc hmp tn vt"} {
		for _, k := range strings.Fields(keys) {
			repo.pages = append(repo.pages, omap.Of("khoa", k, "ten", k, "nhom", team))
		}
	}
	repo.users = repo.users[:1] // lead
	for i, u := range [][3]string{
		{"Nguyễn Thị Minh Hằng", "head", ""}, {"Thái", "media", ""}, {"Phạm Hoài Vũ", "media", ""}, {"Phượng", "content", ""},
		{"Hồng Minh", "intern_media", ""}, {"Quỳnh", "intern_media", ""}, {"Thảo", "content", ""}, {"Hà My", "intern_content", ""},
	} {
		id := "a000000" + string(rune('0'+i)) + "-0000-4000-8000-000000000000"
		repo.users = append(repo.users, user(id, "u"+string(rune('0'+i)), u[0], "Marketing", "staff", true))
		repo.staff = append(repo.staff, omap.Of("id", float64(i+1), "tai_khoan_id", id, "ten", u[0], "vi_tri", u[1], "trang_thai", stWork))
	}
	repo.staff = append(repo.staff,
		omap.Of("id", 20.0, "tai_khoan_id", nil, "ten", "Đại", "vi_tri", "media", "trang_thai", stLeft, "ngay_nghi", "2026-12-01"),
		omap.Of("id", 21.0, "tai_khoan_id", nil, "ten", "Hoàng", "vi_tri", "ctv", "trang_thai", stWork))
	return s, repo, data
}

// Số đối chiếu với bản demo (spec marketing-hieu-suat).
func TestNhapLarkKhopSoDoiChieu(t *testing.T) {
	s, repo, data := larkEnv(t)
	lead, ctx := as(uidLead, "lead", "staff", "c1")
	dry, err := s.ImportLark(ctx, data, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Total != 361 || dry.Posted != 337 || dry.Doing != 24 || dry.Shoots != 16 || len(repo.tasks) != 0 {
		t.Fatalf("chỉ thử: %+v, việc đã ghi %d", dry, len(repo.tasks))
	}
	if _, err := s.ImportLark(ctx, data, nil, true); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		from, to                        string
		done, post, video, long, points float64
		people                          map[string]float64
	}{
		{"2026-11-01", "2026-11-30", 213, 140, 72, 1, 300, map[string]float64{"Phượng": 118, "Thảo": 184, "Thái": 68, "Phạm Hoài Vũ": 89,
			"Hà My": 51, "Hồng Minh": 20, "Quỳnh": 0, "Đại": 8}},
		{"2026-12-01", "2026-12-17", 119, 66, 52, 1, 186, map[string]float64{"Phượng": 80, "Thảo": 106, "Thái": 37, "Phạm Hoài Vũ": 58,
			"Hà My": 26, "Hồng Minh": 4, "Quỳnh": 6}},
	} {
		r, err := s.Performance(ctx, lead, c.from, c.to)
		if err != nil {
			t.Fatal(err)
		}
		want(t, c.from, overviewOf(r), "done", c.done, "points", c.points)
		kinds := map[string]float64{}
		for _, x := range repo.tasks {
			if d := jsval.Str(x.Val("hoan_thanh_luc")); d != "" && d >= c.from && d < c.to+"U" {
				kinds[jsval.Str(x.Val("loai"))]++
			}
		}
		if kinds["post"] != c.post || kinds["video"] != c.video || kinds["long"] != c.long {
			t.Errorf("%s loại việc: %v", c.from, kinds)
		}
		for name, points := range c.people {
			if row := rowOf(r, name); row == nil || row.Val("points") != points {
				t.Errorf("%s %s: %v, muốn %v điểm", c.from, name, row, points)
			}
		}
	}
}

func TestNhapLarkChayLaiVaThieuNguoi(t *testing.T) {
	s, repo, data := larkEnv(t)
	_, ctx := as(uidLead, "lead", "staff", "c1")
	all := repo.staff
	repo.staff = all[:len(all)-2] // thiếu Đại, Hoàng
	_, err := s.ImportLark(ctx, data, nil, true)
	if err == nil || !strings.Contains(err.Error(), "Đại") || !strings.Contains(err.Error(), "Hoàng") || len(repo.tasks) != 0 {
		t.Fatalf("thiếu người: %v, ghi %d việc", err, len(repo.tasks))
	}
	repo.staff = all
	for _, u := range repo.users {
		if u.Val("ho_ten") == "Hà My" {
			u.Set("ho_ten", "Trần Thị My") // khác tên: phải chỉ định tay
		}
	}
	if _, err := s.ImportLark(ctx, data, nil, true); err == nil || len(repo.tasks) != 0 {
		t.Fatalf("tên khác: %v", err)
	}
	// gõ nhầm tài khoản của Thảo cho My: hai người trong file không được gộp làm một
	if _, err := s.ImportLark(ctx, data, map[string]string{"my": "u6"}, true); err == nil || !strings.Contains(err.Error(), "thao") || len(repo.tasks) != 0 {
		t.Fatalf("trùng người: %v, ghi %d việc", err, len(repo.tasks))
	}
	mine := map[string]string{"my": "u7"}
	if _, err := s.ImportLark(ctx, data, mine, true); err != nil || len(repo.tasks) != 361 {
		t.Fatalf("chỉ định tay: %v, %d việc", err, len(repo.tasks))
	}
	repo.tasks[0].Set("tieu_de", "ZZ lead đã sửa").Set("xoa_luc", "2026-12-20T00:00:00.000Z")
	repo.staff = nil // đã nhập hết thì không cần khớp người nữa
	r, err := s.ImportLark(ctx, data, nil, true)
	if err != nil || r.New() != 0 || r.Skipped != 361 || len(repo.tasks) != 361 {
		t.Fatalf("chạy lại: %+v %v, %d việc", r, err, len(repo.tasks))
	}
}
