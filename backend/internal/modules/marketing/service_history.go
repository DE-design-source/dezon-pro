package marketing

import (
	"context"
	"slices"
	"strings"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// record: ghi lịch sử của việc, mỗi câu 1 dòng, trong transaction của ctx. name = tên người thao tác; câu không chứa tên đó.
func (s *Service) record(ctx context.Context, a *actor.Actor, name string, taskID any, lines ...string) error {
	if len(lines) == 0 {
		return nil
	}
	at := s.nowISO()
	rows := make([]*omap.Map, len(lines))
	for i, l := range lines {
		rows[i] = omap.Of("cong_viec_id", taskID, "nguoi", actorID(a), "ten_nguoi", name, "noi_dung", cut(l, maxEvent), "ngay", at)
	}
	return s.repo.InsertEvents(ctx, rows)
}

// historyOut: lịch sử, mới trước: [{at, by, text}].
func historyOut(rows []*omap.Map, users map[string]*omap.Map) []any {
	out := make([]any, len(rows))
	for i, x := range rows {
		out[i] = omap.Of("at", jsval.Str(x.Val("ngay")), "by", personOut(x.Val("nguoi"), x.Val("ten_nguoi"), users), "text", jsval.Str(x.Val("noi_dung")))
	}
	return out
}

// fieldChanges: câu lịch sử cho từng trường của việc khác giữa bản đang lưu và bản mới; trường giữ nguyên thì không có câu.
func fieldChanges(old, next *omap.Map, l *lists) []string {
	var out []string
	add := func(what, from, to string) {
		if from != to {
			out = append(out, "đổi "+what+" từ "+from+" thành "+to)
		}
	}
	add("tên", quoted(old.Val("tieu_de")), quoted(next.Val("tieu_de")))
	add("page", l.pageName(old.Val("trang")), l.pageName(next.Val("trang")))
	add("loại", l.typeName(old.Val("loai")), l.typeName(next.Val("loai")))
	add("deadline", fullDay(old.Val("han")), fullDay(next.Val("han")))
	add("lịch đăng", schedule(old), schedule(next))
	if jsval.Str(next.Val("loai")) == typeShoot {
		add("giờ quay", jsval.Str(old.Val("gio_quay")), jsval.Str(next.Val("gio_quay")))
		add("địa điểm quay", quoted(old.Val("dia_diem_quay")), quoted(next.Val("dia_diem_quay")))
		if !equalIDs(jsval.AsArray(old.Val("thiet_bi_quay")), jsval.AsArray(next.Val("thiet_bi_quay"))) {
			out = append(out, "đổi thiết bị mang theo")
		}
	}
	if jsval.Str(old.Val("mo_ta")) != jsval.Str(next.Val("mo_ta")) {
		out = append(out, "sửa mô tả")
	}
	return out
}

// peopleChanges: câu lịch sử khi đổi người làm / người viết content.
func peopleChanges(old, next []*omap.Map) []string {
	var out []string
	names := func(list, other []*omap.Map) string {
		var v []string
		for _, p := range list {
			if !slices.ContainsFunc(other, func(q *omap.Map) bool { return samePerson(p, q) }) {
				v = append(v, jsval.Str(p.Val("ten")))
			}
		}
		return strings.Join(v, ", ")
	}
	was, now := withRole(old, roleDoer), withRole(next, roleDoer)
	if v := names(now, was); v != "" {
		out = append(out, "thêm người làm: "+v)
	}
	if v := names(was, now); v != "" {
		out = append(out, "bớt người làm: "+v)
	}
	was, now = withRole(old, roleContent), withRole(next, roleContent)
	if names(now, was) != "" || names(was, now) != "" {
		one := func(l []*omap.Map) string {
			if len(l) == 0 {
				return "không có"
			}
			return jsval.Str(l[0].Val("ten"))
		}
		out = append(out, "đổi người viết content từ "+one(was)+" thành "+one(now))
	}
	return out
}

func withRole(people []*omap.Map, role string) []*omap.Map {
	var out []*omap.Map
	for _, p := range people {
		if jsval.Str(p.Val("vai_tro")) == role {
			out = append(out, p)
		}
	}
	return out
}

// samePerson: hai dòng người là một tài khoản hoặc một người không có tài khoản; không còn mã thì xét theo tên đã lưu.
func samePerson(p, q *omap.Map) bool {
	a, b := memberRef(p), memberRef(q)
	return a == b && (a != "" || jsval.Str(p.Val("ten")) == jsval.Str(q.Val("ten")))
}

// fullDay: "2026-12-30" -> "30/12/2026".
func fullDay(v any) string {
	d := jsval.Str(v)
	if len(d) < 10 {
		return d
	}
	return shortDay(d) + "/" + d[:4]
}

func schedule(t *omap.Map) string {
	d := fullDay(t.Val("ngay_dang"))
	if d == "" {
		return "chưa có"
	}
	return jsval.Trim(d + " " + jsval.Str(t.Val("gio_dang")))
}
