package calendar

import (
	"context"
	"math"
	"strings"

	"qspro-backend/internal/platform/storage"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

/* ---------------- Kiểm dữ liệu ---------------- */

// eventFields: đọc + kiểm các khoá sự kiện có trong body. cur == nil (tạo mới): mọi khoá thiếu lấy mặc định, trả cả dòng;
// cur != nil (sửa): trả patch chỉ gồm khoá gửi lên, kiểm trên trạng thái sau khi gộp với dòng đang lưu.
func eventFields(b *omap.Map, cur *omap.Map) (*omap.Map, error) {
	p := omap.New()
	val := func(k, col, def string) string {
		if b.Has(k) {
			return str(b, k)
		}
		if cur != nil {
			return jsval.Str(cur.Val(col))
		}
		return def
	}
	put := func(k, col, v string) {
		if cur == nil || b.Has(k) {
			p.Set(col, v)
		}
	}

	title := val("title", "tieu_de", "")
	if title == "" {
		return nil, apperr.BadRequest("Thiếu tiêu đề sự kiện")
	}
	if runeLen(title) > maxTitle {
		return nil, apperr.BadRequest("Tiêu đề sự kiện tối đa 300 ký tự")
	}
	put("title", "tieu_de", title)

	desc := val("description", "mo_ta", "")
	if runeLen(desc) > maxDesc {
		return nil, apperr.BadRequest("Mô tả sự kiện tối đa 5000 ký tự")
	}
	put("description", "mo_ta", desc)

	date := val("date", "ngay", "")
	if _, ok := parseDay(date); !ok {
		return nil, apperr.BadRequest("Ngày sự kiện không hợp lệ")
	}
	put("date", "ngay", date)

	allDay := cur != nil && cur.Val("ca_ngay") == true
	if b.Has("allDay") {
		v, err := boolOf(b, "allDay")
		if err != nil {
			return nil, err
		}
		allDay = v
	}
	start, end := val("start", "gio_bat_dau", ""), val("end", "gio_ket_thuc", "")
	if allDay {
		start, end = "", ""
	} else {
		if start == "" || end == "" {
			return nil, apperr.BadRequest("Thiếu giờ bắt đầu hoặc giờ kết thúc")
		}
		if !reHHMM.MatchString(start) || (end != "24:00" && !reHHMM.MatchString(end)) {
			return nil, apperr.BadRequest("Giờ không hợp lệ (HH:MM)")
		}
		if end <= start {
			return nil, apperr.BadRequest("Giờ kết thúc phải sau giờ bắt đầu")
		}
	}
	if cur == nil || b.Has("allDay") || b.Has("start") || b.Has("end") {
		p.Set("ca_ngay", allDay).Set("gio_bat_dau", start).Set("gio_ket_thuc", end)
	}

	color := val("color", "mau", "")
	if color != "" && !reColor.MatchString(color) {
		return nil, apperr.BadRequest("Màu sự kiện không hợp lệ (#RRGGBB)")
	}
	put("color", "mau", color)

	for _, e := range []struct {
		k, col, def string
		ok          map[string]bool
		msg         string
	}{
		{"calendar", "lich", "me", calendars, "Lịch không hợp lệ"},
		{"recur", "lap_lai", "none", recurs, "Kiểu lặp lại không hợp lệ"},
		{"meet", "hop_video", "none", meets, "Kiểu họp video không hợp lệ"},
		{"guestPerm", "quyen_khach", "invite", guestPerms, "Quyền của khách mời không hợp lệ"},
	} {
		v := val(e.k, e.col, e.def)
		if v == "" {
			v = e.def
		}
		if !e.ok[v] {
			return nil, apperr.BadRequest(e.msg)
		}
		put(e.k, e.col, v)
	}

	// Link họp do người dùng dán (máy chủ không tự sinh): chỉ http(s), không khoảng trắng; không họp video thì bỏ link.
	if cur == nil || b.Has("meetUrl") || b.Has("meet") {
		link := strings.TrimSpace(val("meetUrl", "link_hop", ""))
		if val("meet", "hop_video", "none") == "none" {
			link = ""
		}
		if link != "" && (len(link) > maxMeetURL || !reMeetURL.MatchString(link)) {
			return nil, apperr.BadRequest("Link họp không hợp lệ (phải bắt đầu bằng http:// hoặc https://)")
		}
		p.Set("link_hop", link)
	}

	room := val("room", "phong", "")
	if runeLen(room) > maxRoom {
		return nil, apperr.BadRequest("Tên phòng tối đa 200 ký tự")
	}
	put("room", "phong", room)

	if cur == nil || b.Has("attachments") {
		files, err := fileRows(b.Val("attachments"))
		if err != nil {
			return nil, err
		}
		p.Set("tep_dinh_kem", files)
	}
	return p, nil
}

// fileRows: mảng attachments [{name, url, size?}] (thiếu / null = rỗng). url phải là file trong kho của máy chủ
// (/files/<đường dẫn hợp lệ>, như /upload/file trả về): không nhận link ngoài, không "..".
func fileRows(v any) ([]any, error) {
	out := make([]any, 0)
	if jsval.IsNullish(v) {
		return out, nil
	}
	arr, ok := v.([]any)
	if !ok {
		return nil, apperr.BadRequest(msgFile)
	}
	if len(arr) > maxFiles {
		return nil, apperr.BadRequest("Tối đa 20 tệp đính kèm")
	}
	for _, x := range arr {
		m, ok := x.(*omap.Map)
		if !ok || m == nil {
			return nil, apperr.BadRequest(msgFile)
		}
		name, url := str(m, "name"), str(m, "url")
		if name == "" || runeLen(name) > maxFileName || len(url) > maxFileURL || strings.Contains(url, "..") {
			return nil, apperr.BadRequest(msgFile)
		}
		if _, ok := storage.PathOf(url); !ok {
			return nil, apperr.BadRequest(msgFile)
		}
		var size any
		if sv, has := m.Get("size"); has && !jsval.IsNullish(sv) {
			n, ok := sv.(float64)
			if !ok || n < 0 || math.IsInf(n, 0) || math.IsNaN(n) {
				return nil, apperr.BadRequest(msgFile)
			}
			size = n
		}
		out = append(out, omap.Of("name", name, "url", url, "size", size))
	}
	return out, nil
}

const msgFile = "Tệp đính kèm không hợp lệ"

// guestRows: dòng khách từ mảng guests [{userId} | {name, email}]. Tài khoản phải cùng công ty, đang hoạt động (không thì 400);
// người tạo và khách trùng bỏ qua. old = khách đang lưu: khách còn lại giữ câu trả lời cũ.
func (s *Service) guestRows(ctx context.Context, v any, creator string, old []*omap.Map) ([]*omap.Map, error) {
	if jsval.IsNullish(v) {
		return nil, nil
	}
	arr, ok := v.([]any)
	if !ok {
		return nil, apperr.BadRequest("Danh sách khách mời phải là mảng")
	}
	if len(arr) > maxGuests {
		return nil, apperr.BadRequest("Tối đa 100 khách mời")
	}
	oldResp := map[string]string{}
	for _, g := range old {
		oldResp[guestKey(jsval.Str(g.Val("tai_khoan_id")), jsval.Str(g.Val("email")), jsval.Str(g.Val("ten")))] = jsval.Str(g.Val("tra_loi"))
	}
	type ext struct{ name, email string }
	userIDs := []string{}
	exts := []ext{}
	seen := map[string]bool{}
	for _, x := range arr {
		m, ok := x.(*omap.Map)
		if !ok || m == nil {
			return nil, apperr.BadRequest("Khách mời không hợp lệ")
		}
		if u := str(m, "userId"); u != "" {
			if !reUUID.MatchString(u) {
				return nil, apperr.BadRequest("Khách mời không thuộc công ty")
			}
			if u == creator || seen["u:"+u] {
				continue
			}
			seen["u:"+u] = true
			userIDs = append(userIDs, u)
			continue
		}
		name, email := str(m, "name"), str(m, "email")
		if email != "" && (runeLen(email) > 200 || !looksLikeEmail(email)) {
			return nil, apperr.BadRequest("Email khách mời không hợp lệ: " + email)
		}
		if name == "" {
			name = email
		}
		if name == "" {
			return nil, apperr.BadRequest("Khách mời bên ngoài phải có tên hoặc email")
		}
		if runeLen(name) > maxTitle {
			return nil, apperr.BadRequest("Tên khách mời tối đa 300 ký tự")
		}
		k := guestKey("", email, name)
		if seen[k] {
			continue
		}
		seen[k] = true
		exts = append(exts, ext{name, email})
	}
	out := []*omap.Map{}
	if len(userIDs) > 0 {
		users, err := s.repo.ActiveUsers(ctx, userIDs)
		if err != nil {
			return nil, err
		}
		byID := map[string]*omap.Map{}
		for _, u := range users {
			byID[jsval.Str(u.Val("id"))] = u
		}
		for _, id := range userIDs {
			u := byID[id]
			if u == nil {
				return nil, apperr.BadRequest("Khách mời không thuộc công ty")
			}
			out = append(out, omap.Of("tai_khoan_id", id, "ten", displayName(u), "email", jsval.Str(u.Val("email")),
				"ben_ngoai", false, "tra_loi", respOr(oldResp[guestKey(id, "", "")])))
		}
	}
	for _, e := range exts {
		out = append(out, omap.Of("tai_khoan_id", nil, "ten", e.name, "email", e.email, "ben_ngoai", true,
			"tra_loi", respOr(oldResp[guestKey("", e.email, e.name)])))
	}
	return out, nil
}

// guestKey: khoá so khách: tài khoản theo id, khách ngoài theo email (không phân biệt hoa thường), không email thì theo tên.
func guestKey(userID, email, name string) string {
	if userID != "" {
		return "u:" + userID
	}
	if email != "" {
		return "e:" + lower(email)
	}
	return "n:" + lower(name)
}

func respOr(r string) string {
	if responses[r] {
		return r
	}
	return "pending"
}

func looksLikeEmail(s string) bool {
	at := -1
	for i, c := range s {
		if c == ' ' {
			return false
		}
		if c == '@' {
			if at >= 0 {
				return false
			}
			at = i
		}
	}
	return at > 0 && at < len(s)-1
}
