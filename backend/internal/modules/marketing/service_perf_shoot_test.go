package marketing

import (
	"testing"

	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// shootDone: My bấm Đã quay xong lúc when (giờ VN).
func (e *perfEnv) shootDone(when, id string) {
	e.Helper()
	e.now = at(e.T, when)
	my, ctx := as(uidMy, "my", "staff", "c1")
	_, err := e.s.ShootDone(ctx, my, id)
	e.ok(err)
}

func teamShoot(r *omap.Map, team string) *omap.Map {
	for _, x := range r.Val("shoots").([]any) {
		if m := jsval.AsMap(x); m.Val("team") == team {
			return m
		}
	}
	return nil
}

// Buổi Đã quay xong là việc hoàn thành: số buổi, điểm theo tháng bấm xong, đúng hạn so Ngày quay, luôn duyệt lần đầu, giờ làm; buổi đang quay,
// đã hủy, đã xoá không vào; không bị đếm là bài chờ đăng.
func TestHieuSuatBuoiQuay(t *testing.T) {
	e := newPerfEnv(t)
	shoot := func(day, page string) string { return e.task("type", "quay", "deadline", day, "page", page) }
	onTime, late := shoot("2026-12-21", "decox"), shoot("2026-12-21", "vt")
	doing, cancelled, gone := shoot("2026-12-23", "decox"), shoot("2026-12-24", "decox"), shoot("2026-12-22", "decox")
	jan := shoot("2027-01-05", "decox")
	post := e.task()

	e.shootDone("2026-12-21 10:00", onTime)
	e.shootDone("2026-12-22 10:00", late)
	e.shootDone("2026-12-22 11:00", gone)
	e.drag("2026-12-23 08:00", doing, "doing")
	head, ctx := as(uidHead, "head", "admin", "c1")
	_, err := e.s.CancelShoot(ctx, head, cancelled, omap.Of("reason", "Mưa lớn"))
	e.ok(err)
	e.repo.tasks[int(jsval.ToNumber(gone))-1].Set("xoa_luc", "2026-12-25T00:00:00.000Z")
	e.repo.sessions = append(e.repo.sessions, omap.Of("cong_viec_id", jsval.ToNumber(doing), "tai_khoan_id", uidMy, "ten", "Trần My",
		"bat_dau", jsval.ToISOString(at(t, "2026-12-23 09:00")), "ket_thuc", jsval.ToISOString(at(t, "2026-12-23 12:00"))))
	e.submit("2026-12-24 09:00", post, 0, uidMy)
	e.giveBack("2026-12-24 10:00", post, 1)
	e.submit("2026-12-24 11:00", post, 1, uidMy)
	e.approve("2026-12-24 12:00", post, 2, 4)
	e.set("2027-01-02 09:00", kindPoints, "", "quay", 4, 3)
	e.shootDone("2027-01-05 15:00", jan)

	dec := e.perf("2026-12-01", "2026-12-31")
	want(t, "My tháng 12", rowOf(dec, "Trần My"), "shoot", 2.0, "post", 1.0, "video", 0.0, "points", 7.0, "hours", 3.0, "hoursPerPoint", 3.0/7,
		"onTime", 2.0/3, "firstPass", 2.0/3, "stars", 4.0)
	want(t, "tổng quan tháng 12", overviewOf(dec), "done", 3.0, "points", 7.0, "firstPass", 2.0/3, "shoots", 2.0, "shootsCancelled", 1.0,
		"postsWaiting", 1.0, "posts", 0.0, "overdue", 0.0)
	want(t, "BRANDS", teamShoot(dec, "BRANDS"), "done", 1.0, "kpi", 4.0)
	want(t, "THAU", teamShoot(dec, "THAU"), "done", 1.0)
	if keys := rowOf(dec, "Trần My").Keys(); keys[len(keys)-1] != "shoot" {
		t.Errorf("khoá shoot phải đặt cuối: %v", keys)
	}
	if keys := overviewOf(dec).Keys(); keys[len(keys)-2] != "shoots" || keys[len(keys)-1] != "shootsCancelled" {
		t.Errorf("khoá mới của tổng quan phải đặt cuối: %v", keys)
	}

	// tháng 1 chỉ có 1 buổi quay xong, điểm theo tháng 1
	j := e.perf("2027-01-01", "2027-01-31")
	want(t, "My tháng 1", rowOf(j, "Trần My"), "shoot", 1.0, "points", 4.0, "onTime", 1.0, "firstPass", 1.0, "stars", nil)
	want(t, "tổng quan tháng 1", overviewOf(j), "done", 1.0, "shoots", 1.0, "shootsCancelled", 0.0, "posts", 0.0)
	want(t, "hai tháng", rowOf(e.perf("2026-12-01", "2027-01-31"), "Trần My"), "shoot", 3.0, "points", 11.0)

	// nhân viên thường chỉ có dòng của mình
	my, mctx := as(uidMy, "my", "staff", "c1")
	r, err := e.s.Performance(mctx, my, "2026-12-01", "2026-12-31")
	e.ok(err)
	if rows := r.Val("staff").([]any); r.Val("scope") != "own" || len(rows) != 1 {
		t.Fatalf("nhân viên: scope %v, %d dòng", r.Val("scope"), len(rows))
	}
	want(t, "dòng của My", rowOf(r, "Trần My"), "shoot", 2.0, "points", 7.0)
}
