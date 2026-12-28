package marketing

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func setBody(kind, subject, typ string, value, was any) *omap.Map {
	return omap.Of("kind", kind, "subject", subject, "type", typ, "value", value, "was", was)
}

func (e *perfEnv) set(when, kind, subject, typ string, value, was float64) *omap.Map {
	e.Helper()
	e.now = at(e.T, when)
	head, ctx := as(uidHead, "head", "staff", "c1")
	r, err := e.s.SetTarget(ctx, head, setBody(kind, subject, typ, value, was))
	e.ok(err)
	return r
}

// Tháng 1 sửa KPI post của Decox 15 -> 20: tháng 12 vẫn 15; kỳ vắt qua hai tháng cộng phần từng tháng.
func TestKPITheoThang(t *testing.T) {
	e := newPerfEnv(t)
	r := e.set("2027-01-05 09:00", kindPage, "decox", "post", 18, 15)
	want(t, "trả về", jsval.AsMap(r.Val("pages").([]any)[0]), "post", 18.0, "video", 6.0)
	e.set("2027-01-20 09:00", kindPage, "decox", "post", 20, 18)
	if len(e.repo.targets) != 1 {
		t.Errorf("sửa hai lần trong tháng: %d dòng, muốn 1", len(e.repo.targets))
	}
	want(t, "tháng 12", pageKind(e.perf("2026-12-01", "2026-12-31"), 0, "post"), "kpi", 15.0, "target", 15.0)
	want(t, "tháng 1", pageKind(e.perf("2027-01-01", "2027-01-31"), 0, "post"), "kpi", 20.0, "target", 20.0)
	want(t, "tháng 3", pageKind(e.perf("2027-03-01", "2027-03-31"), 0, "post"), "kpi", 20.0)
	want(t, "hai tháng", pageKind(e.perf("2026-12-01", "2027-01-31"), 0, "post"), "kpi", nil, "target", 35.0)
	want(t, "loại khác", pageKind(e.perf("2026-12-01", "2027-01-31"), 0, "video"), "kpi", 6.0, "target", 12.0)

	e.set("2027-02-01 00:10", kindPage, "decox", "post", 0, 20)
	want(t, "bỏ KPI", pageKind(e.perf("2027-02-01", "2027-02-28"), 0, "post"), "kpi", 0.0, "target", 0.0)
	want(t, "tháng 1 còn nguyên", pageKind(e.perf("2027-01-01", "2027-01-31"), 0, "post"), "kpi", 20.0)

	e.set("2027-02-01 00:10", kindShoot, "THAU", "", 6, 4)
	shoot := func(from, to string) *omap.Map { return jsval.AsMap(e.perf(from, to).Val("shoots").([]any)[1]) }
	want(t, "buổi quay tháng 2", shoot("2027-02-01", "2027-02-28"), "kpi", 6.0, "target", 6.0)
	want(t, "buổi quay tháng 1", shoot("2027-01-01", "2027-01-31"), "kpi", 4.0)
}

// 23:30 ngày cuối tháng giờ VN vẫn thuộc tháng đó, dù UTC hay giờ VN.
func TestKPICuoiThang(t *testing.T) {
	e := newPerfEnv(t)
	if r := e.set("2026-12-31 23:30", kindPage, "decox", "post", 16, 15); r.Val("month") != "2026-12" {
		t.Errorf("tháng = %v", r.Val("month"))
	}
	if r := e.set("2027-01-01 00:30", kindPage, "decox", "post", 17, 16); r.Val("month") != "2027-01" {
		t.Errorf("tháng = %v", r.Val("month"))
	}
	want(t, "tháng 12", pageKind(e.perf("2026-12-01", "2026-12-31"), 0, "post"), "kpi", 16.0)
}

// Điểm theo tháng của ngày hoàn thành; danh sách việc hiện điểm tháng này.
func TestDiemTheoThang(t *testing.T) {
	e := newPerfEnv(t)
	a, b := e.task("type", "video"), e.task("type", "video")
	e.submit("2026-12-28 10:00", a, 0, uidMy)
	e.approve("2026-12-28 11:00", a, 1, 5)
	e.submit("2027-01-03 10:00", b, 0, uidMy)
	e.approve("2027-01-03 11:00", b, 1, 5)
	e.set("2027-01-10 10:00", kindPoints, "", "video", 2.5, 2)
	dec, jan := e.perf("2026-12-01", "2026-12-31"), e.perf("2027-01-01", "2027-01-31")
	want(t, "tháng 12", rowOf(dec, "Trần My"), "points", 2.0)
	want(t, "tháng 1", rowOf(jan, "Trần My"), "points", 2.5)
	both := e.perf("2026-12-01", "2027-01-31")
	want(t, "hai tháng", overviewOf(both), "points", 4.5)
	want(t, "điểm trong kỳ", jsval.AsMap(both.Val("points")), "post", 1.0, "video", nil, "long", 16.0, "quay", 3.0)
	head, ctx := as(uidHead, "head", "staff", "c1")
	l, err := e.s.ListTasks(ctx, head)
	e.ok(err)
	want(t, "danh sách việc", jsval.AsMap(l.Val("types").([]any)[1]), "id", "video", "points", 2.5)
}

// Điểm Buổi quay lưu ở máy chủ như loại khác: mặc định 3, sửa ở tháng nào áp dụng từ tháng đó, khoá quay đứng cuối.
func TestDiemBuoiQuay(t *testing.T) {
	e := newPerfEnv(t)
	head, ctx := as(uidHead, "head", "staff", "c1")
	r, err := e.s.Targets(ctx, head)
	e.ok(err)
	pts := jsval.AsMap(r.Val("points"))
	want(t, "mặc định", pts, "quay", 3.0)
	if k := pts.Keys(); len(k) != 4 || k[3] != "quay" {
		t.Errorf("thứ tự khoá points: %v", k)
	}
	r = e.set("2027-01-10 10:00", kindPoints, "", "quay", 3.5, 3)
	want(t, "trả về", jsval.AsMap(r.Val("points")), "quay", 3.5, "post", 1.0)
	r, err = e.s.Targets(ctx, head)
	e.ok(err)
	want(t, "đọc lại", jsval.AsMap(r.Val("points")), "quay", 3.5)
	want(t, "tháng 12", jsval.AsMap(e.perf("2026-12-01", "2026-12-31").Val("points")), "quay", 3.0)
	want(t, "tháng 1", jsval.AsMap(e.perf("2027-01-01", "2027-01-31").Val("points")), "quay", 3.5)
	want(t, "hai tháng", jsval.AsMap(e.perf("2026-12-01", "2027-01-31").Val("points")), "quay", nil)
	l, err := e.s.ListTasks(ctx, head)
	e.ok(err)
	want(t, "danh sách việc", jsval.AsMap(l.Val("types").([]any)[3]), "id", "quay", "points", 3.5)
	if got := (&perfData{targets: newTargets(e.repo.targets)}).pointsOf("quay", "2026-12"); got != 3 {
		t.Errorf("điểm buổi quay tháng 12 = %v, muốn 3", got)
	}
}

func TestSuaKPITuChoi(t *testing.T) {
	e := newPerfEnv(t)
	acc := e.s.access.(fakeAccess)
	acc[uidQS] = []string{"staff:view", "staff:edit"} // sửa được nhân sự nhưng không phải Head
	head, ctx := as(uidHead, "head", "staff", "c1")
	set := func(b *omap.Map) error { _, err := e.s.SetTarget(ctx, head, b); return err }
	who := func(uid, role, ct string) error {
		a, ctx := as(uid, "x", role, ct)
		_, err := e.s.SetTarget(ctx, a, setBody(kindPage, "decox", "post", 20.0, 15.0))
		return err
	}
	whoQuay := func(uid string) error {
		a, ctx := as(uid, "x", "staff", "c1")
		_, err := e.s.SetTarget(ctx, a, setBody(kindPoints, "", "quay", 4.0, 3.0))
		return err
	}
	_, none := e.s.SetTarget(context.Background(), nil, omap.New())
	for name, c := range map[string]struct {
		err  error
		code int
	}{
		"âm":                   {set(setBody(kindPage, "decox", "post", -1.0, 15.0)), 400},
		"lẻ":                   {set(setBody(kindPage, "decox", "post", 1.5, 15.0)), 400},
		"chữ":                  {set(setBody(kindPage, "decox", "post", "20", 15.0)), 400},
		"trống":                {set(setBody(kindPage, "decox", "post", nil, 15.0)), 400},
		"quá lớn":              {set(setBody(kindPage, "decox", "post", 1001.0, 15.0)), 400},
		"buổi quay lẻ":         {set(setBody(kindShoot, "THAU", "", 1.5, 4.0)), 400},
		"điểm lẻ 0,3":          {set(setBody(kindPoints, "", "post", 0.3, 1.0)), 400},
		"điểm âm":              {set(setBody(kindPoints, "", "post", -0.5, 1.0)), 400},
		"điểm quay lẻ 0,3":     {set(setBody(kindPoints, "", "quay", 0.3, 3.0)), 400},
		"điểm quay quá lớn":    {set(setBody(kindPoints, "", "quay", 1000.5, 3.0)), 400},
		"điểm quay was cũ":     {set(setBody(kindPoints, "", "quay", 4.0, 2.0)), 409},
		"nhân viên sửa quay":   {whoQuay(uidMy), 403},
		"page lạ":              {set(setBody(kindPage, "la", "post", 1.0, 0.0)), 400},
		"loại lạ":              {set(setBody(kindPage, "decox", "quay", 1.0, 0.0)), 400},
		"team lạ":              {set(setBody(kindShoot, "ADS", "", 1.0, 0.0)), 400},
		"chỉ tiêu lạ":          {set(setBody("x", "decox", "post", 1.0, 0.0)), 400},
		"thiếu was":            {set(setBody(kindPage, "decox", "post", 20.0, nil)), 400},
		"body trống":           {set(nil), 400},
		"was cũ":               {set(setBody(kindPage, "decox", "post", 20.0, 14.0)), 409},
		"tháng cũ":             {set(setBody(kindPage, "decox", "post", 20.0, 15.0).Set("month", "2026-11")), 409},
		"chưa đăng nhập":       {none, 401},
		"nhân viên":            {who(uidMy, "staff", "c1"), 403},
		"sửa được nhân sự":     {who(uidQS, "staff", "c1"), 403},
		"super chưa chọn cty":  {who(uidSup, "super", ""), 400},
		"Head chưa có công ty": {who(uidHead, "staff", ""), 403},
	} {
		if got := status(c.err); got != c.code {
			t.Errorf("%s: %d (%v), muốn %d", name, got, c.err, c.code)
		}
	}
	if len(e.repo.targets) != 0 {
		t.Errorf("bị từ chối mà vẫn ghi: %v", e.repo.targets)
	}
	e.ok(who(uidSup, "super", "c1"))
}

func TestXemKPI(t *testing.T) {
	e := newPerfEnv(t)
	acc := e.s.access.(fakeAccess)
	acc[uidQS] = []string{"staff:view"}
	for _, c := range []struct {
		uid, role, ct string
		code          int
		edit          bool
	}{
		{uidHead, "staff", "c1", 0, true}, {uidMy, "staff", "c1", 0, false}, {uidQS, "staff", "c1", 0, false},
		{uidLa, "staff", "c1", 403, false}, {uidSup, "super", "c1", 0, true}, {uidSup, "super", "", 400, false},
	} {
		a, ctx := as(c.uid, "x", c.role, c.ct)
		r, err := e.s.Targets(ctx, a)
		if status(err) != c.code || (err == nil && r.Val("canEdit") != c.edit) {
			t.Errorf("%+v: %v %v", c, r, err)
		}
	}
	if _, err := e.s.Targets(context.Background(), (*actor.Actor)(nil)); status(err) != 401 {
		t.Errorf("chưa đăng nhập: %v", err)
	}
}
