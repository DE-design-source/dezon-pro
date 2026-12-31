package marketing

import (
	"context"
	"testing"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

func newMic(month string) *omap.Map {
	return omap.Of("kind", "equipment", "month", month, "name", " Mic  RODE ", "qty", 2.0, "price", 3750000.0, "years", 3.0, "shoot", true)
}

func itemsAt(t *testing.T, s *Service, ctx context.Context, a *actor.Actor, month string) *omap.Map {
	t.Helper()
	x, err := s.Items(ctx, a, month)
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func oneItem(x *omap.Map, kind string) *omap.Map {
	if l := x.Val(kind).([]any); len(l) == 1 {
		return l[0].(*omap.Map)
	}
	return omap.Of("qty", nil, "price", nil, "monthly", nil, "updatedAt", nil)
}

// Ví dụ khấu hao trong spec; thêm, sửa, xoá chỉ áp dụng từ tháng đang chọn.
func TestThietBiTheoThang(t *testing.T) {
	s, _ := staffSvc()
	a, ctx := as(uidHead, "head", "staff", "c1") // ô Tạo là đủ, không cần quản trị
	x, err := s.AddItem(ctx, a, newMic("2026-12"))
	if err != nil {
		t.Fatal(err)
	}
	mic := oneItem(x, "equipment")
	if got := str(t, mic); got != `{"id":1,"name":"Mic RODE","qty":2,"price":3750000,"years":3,"shoot":true,"monthly":208333,"updatedAt":"`+jsval.Str(mic.Val("updatedAt"))+`"}` {
		t.Errorf("mic: %s", got)
	}
	edit := func(month string, kv ...any) {
		t.Helper()
		b := omap.Of("month", month, "updatedAt", oneItem(itemsAt(t, s, ctx, a, month), "equipment").Val("updatedAt"))
		for i := 0; i < len(kv); i += 2 {
			b.Set(kv[i].(string), kv[i+1])
		}
		if _, err := s.EditItem(ctx, a, "1", b); err != nil {
			t.Fatal(err)
		}
	}
	edit("2027-03", "price", 7500000.0)
	edit("2027-01", "qty", 1.0)
	qtys := func(want map[string][2]any) {
		t.Helper()
		for m, w := range want {
			if x := oneItem(itemsAt(t, s, ctx, a, m), "equipment"); x.Val("qty") != w[0] || x.Val("price") != w[1] {
				t.Errorf("tháng %s: %v x %v, muốn %v", m, x.Val("qty"), x.Val("price"), w)
			}
		}
	}
	qtys(map[string][2]any{"2026-11": {nil, nil}, "2026-12": {2.0, 3750000.0}, "2027-02": {1.0, 3750000.0}, "2027-03": {2.0, 7500000.0}})
	// xoá ở tháng 2: tháng 3 đã có lần sửa cũng không còn
	seen := jsval.Str(oneItem(itemsAt(t, s, ctx, a, "2027-02"), "equipment").Val("updatedAt"))
	if _, err := s.RemoveItem(ctx, a, "1", "2027-02", seen); err != nil {
		t.Fatal(err)
	}
	qtys(map[string][2]any{"2026-12": {2.0, 3750000.0}, "2027-01": {1.0, 3750000.0}, "2027-02": {nil, nil}, "2027-03": {nil, nil}})

	x, err = s.AddItem(ctx, a, omap.Of("kind", "software", "month", "2026-12", "name", "Adobe", "price", 1600000.0, "cycle", "year"))
	if err != nil || oneItem(x, "software").Val("monthly") != 133333.0 {
		t.Errorf("phần mềm trả theo năm: %v %v", oneItem(x, "software"), err)
	}
}

func TestThietBiTuChoi(t *testing.T) {
	s, r := staffSvc()
	a, ctx := as(uidHead, "head", "staff", "c1")
	x, err := s.AddItem(ctx, a, newMic("2026-12"))
	if err != nil {
		t.Fatal(err)
	}
	seen := oneItem(x, "equipment").Val("updatedAt")
	state := func() string { return str(t, omap.Of("i", r.items, "v", r.itemVers, "h", r.hours)) }
	before := state()
	want := func(name string, code int, err error) {
		t.Helper()
		if status(err) != code || state() != before {
			t.Errorf("%s: %v (muốn %d), dữ liệu đổi: %v", name, err, code, state() != before)
		}
	}
	for name, b := range map[string]*omap.Map{
		"tên trống": newMic("2026-12").Set("name", " "), "loại lạ": newMic("2026-12").Set("kind", "x"), "tháng sai": newMic("2026-13"),
		"số âm": newMic("2026-12").Set("price", -1.0), "chữ": newMic("2026-12").Set("price", "abc"), "số lượng lẻ": newMic("2026-12").Set("qty", 1.5),
		"số năm": newMic("2026-12").Set("years", 0.3), "thiếu ô quay": newMic("2026-12").Set("shoot", nil), "thiếu chu kỳ": newMic("2026-12").Set("kind", "software"),
	} {
		_, err := s.AddItem(ctx, a, b)
		want(name, 400, err)
	}
	_, err = s.EditItem(ctx, a, "1", omap.Of("month", "2026-12", "updatedAt", "2020-01-01T00:00:00.000Z", "qty", 5.0))
	want("bản cũ", 409, err)
	_, err = s.EditItem(ctx, a, "1", omap.Of("month", "2026-11", "updatedAt", seen, "qty", 5.0))
	want("tháng chưa có", 404, err)
	_, err = s.RemoveItem(ctx, a, "9", "2026-12", jsval.Str(seen))
	want("mã lạ", 404, err)
	hour := omap.Of("type", "post", "value", 3.5, "was", 2.0)
	_, err = s.SetStandardHour(ctx, a, omap.Of("type", "post", "value", 3.5, "was", 9.0))
	want("giờ chuẩn cũ", 409, err)
	_, err = s.SetStandardHour(ctx, a, omap.Of("type", "post", "value", 0.3, "was", 2.0))
	want("giờ chuẩn lẻ", 400, err)

	my, mctx := as(uidMy, "my", "staff", "c1") // chỉ Xem tab Nhiệm vụ
	_, err = s.Items(mctx, my, "2026-12")
	want("không có tab", 403, err)
	_, err = s.AddItem(mctx, my, newMic("2026-12"))
	want("không được thêm", 403, err)
	_, err = s.EditItem(mctx, my, "1", omap.Of("month", "2026-12", "updatedAt", seen, "qty", 5.0))
	want("không được sửa", 403, err)
	_, err = s.RemoveItem(mctx, my, "1", "2026-12", jsval.Str(seen))
	want("không được xoá", 403, err)
	_, err = s.SetStandardHour(mctx, my, hour)
	want("không được sửa giờ", 403, err)

	xem, xctx := as(uidXem, "xem", "staff", "c1") // chỉ có ô Xem của tab
	if got := itemsAt(t, s, xctx, xem, "2026-12"); got.Val("canEdit") != false || oneItem(got, "equipment").Val("qty") != 2.0 {
		t.Errorf("chỉ xem: %s", str(t, got))
	}
	_, err = s.RemoveItem(xctx, xem, "1", "2026-12", jsval.Str(seen))
	want("chỉ xem mà xoá", 403, err)

	if _, err = s.SetStandardHour(ctx, a, hour); err != nil {
		t.Fatal(err)
	}
	if got := str(t, itemsAt(t, s, ctx, a, "2026-01").Val("hours")); got != `{"post":3.5,"video":4,"long":32,"quay":6}` {
		t.Errorf("giờ chuẩn dùng chung mọi tháng: %s", got)
	}
}
