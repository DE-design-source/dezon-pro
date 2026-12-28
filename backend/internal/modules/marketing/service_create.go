package marketing

import (
	"context"
	"strings"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

const (
	msgNoAssignee  = "Chọn ít nhất 1 người làm"
	msgBadAssignee = "Người được giao không thuộc phòng Marketing"
	msgBadContent  = "Người viết content không thuộc phòng Marketing"
)

// taskInput: dữ liệu giao việc đã kiểm (chưa kiểm người có thuộc phòng Marketing không).
type taskInput struct {
	row       *omap.Map
	assignees []string
	content   string // "" = không cần người viết content
}

// text: giá trị khoá k phải là chuỗi (thiếu / null = ""); kiểu khác -> ok false.
func text(b *omap.Map, k string) (string, bool) {
	v := b.Val(k)
	if jsval.IsNullish(v) {
		return "", true
	}
	s, ok := v.(string)
	return jsval.Trim(s), ok
}

func parseTask(b *omap.Map, l *lists) (*taskInput, error) {
	if b == nil {
		b = omap.New()
	}
	row, err := parseFields(b, l)
	if err != nil {
		return nil, err
	}
	in := &taskInput{row: row.Set("trang_thai", "todo")}
	if in.assignees, err = assigneeIDs(b.Val("assignees")); err != nil {
		return nil, err
	}
	if in.content, err = contentID(b); err != nil {
		return nil, err
	}
	return in, nil
}

// contentID: mã người viết content trong b ("" = không cần), chưa kiểm có giao được không.
func contentID(b *omap.Map) (string, error) {
	c, ok := text(b, "contentBy")
	if !ok || (c != "" && !reUUID.MatchString(c)) {
		return "", apperr.BadRequest(msgBadContent)
	}
	return strings.ToLower(c), nil
}

// parseFields: các trường của việc trừ người và trạng thái -> dòng để ghi. Dùng chung cho tạo và sửa. l = page, loại chọn được.
func parseFields(b *omap.Map, l *lists) (*omap.Map, error) {
	title, ok := text(b, "title")
	if !ok || title == "" {
		return nil, apperr.BadRequest("Thiếu tên việc")
	}
	if runeLen(title) > maxTitle {
		return nil, apperr.BadRequest("Tên việc tối đa 300 ký tự")
	}
	pg, _ := text(b, "page")
	if find(l.pages, pg) == nil {
		return nil, apperr.BadRequest("Page không hợp lệ")
	}
	ty, _ := text(b, "type")
	if find(l.types, ty) == nil {
		return nil, apperr.BadRequest("Loại việc không hợp lệ")
	}
	deadline, _ := text(b, "deadline")
	if !validDay(deadline) {
		return nil, apperr.BadRequest("Deadline không hợp lệ")
	}
	pubDay, okD := text(b, "publishDate")
	pubTime, okT := text(b, "publishTime")
	if !okD || !okT || (pubDay != "" && !validDay(pubDay)) || (pubTime != "" && (pubDay == "" || !reHHMM.MatchString(pubTime))) {
		return nil, apperr.BadRequest("Lịch đăng không hợp lệ")
	}
	desc, ok := text(b, "description")
	if !ok {
		return nil, apperr.BadRequest("Mô tả không hợp lệ")
	}
	if runeLen(desc) > maxDesc {
		return nil, apperr.BadRequest("Mô tả tối đa 5000 ký tự")
	}
	var day any
	if pubDay != "" {
		day = pubDay
	}
	row := omap.Of("tieu_de", title, "trang", pg, "loai", ty, "han", deadline, "ngay_dang", day, "gio_dang", pubTime, "mo_ta", desc)
	shoot, err := shootFields(b, ty)
	if err != nil {
		return nil, err
	}
	for _, k := range shoot.Keys() {
		row.Set(k, shoot.Val(k))
	}
	return row, nil
}

// assigneeIDs: mảng id tài khoản hoặc "s:<mã nhân sự>" (người không có tài khoản) -> bỏ trùng, giữ thứ tự; 1 đến 20 người.
func assigneeIDs(v any) ([]string, error) {
	arr, ok := v.([]any)
	if !ok && !jsval.IsNullish(v) {
		return nil, apperr.BadRequest(msgBadAssignee)
	}
	out := []string{}
	seen := map[string]bool{}
	for _, x := range arr {
		id, ok := x.(string)
		if !ok || !(reUUID.MatchString(id) || reGuest.MatchString(id)) {
			return nil, apperr.BadRequest(msgBadAssignee)
		}
		if id = strings.ToLower(id); !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return nil, apperr.BadRequest(msgNoAssignee)
	}
	if len(out) > maxAssignees {
		return nil, apperr.BadRequest("Mỗi việc tối đa 20 người làm")
	}
	return out, nil
}

// actorName: tên hiện của người đang thao tác. Super "xem như" công ty khác không có trong users của công ty đó -> tên đăng nhập.
func actorName(a *actor.Actor, users map[string]*omap.Map) string {
	if me := users[jsval.Str(a.UID)]; me != nil {
		return displayName(me)
	}
	return a.U
}

// CreateTask: Head giao việc mới (trạng thái Cần làm) -> object việc như ListTasks. Người tạo, công ty lấy từ phiên đăng nhập.
func (s *Service) CreateTask(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	if err := s.allowManage(ctx, a, "Chỉ Head Marketing được giao việc"); err != nil {
		return nil, err
	}
	if err := needCompany(ctx, a); err != nil {
		return nil, err
	}
	l, err := s.lists(ctx)
	if err != nil {
		return nil, err
	}
	in, err := parseTask(body, l)
	if err != nil {
		return nil, err
	}
	if err := s.checkEquipment(ctx, in.row); err != nil {
		return nil, err
	}
	var row *omap.Map
	err = s.tx(ctx, func(ctx context.Context) error {
		us, err := s.repo.Users(ctx, true)
		if err != nil {
			return err
		}
		users := byID(us)
		staff, err := s.staffFor(ctx, in.assignees)
		if err != nil {
			return err
		}
		people := make([]*omap.Map, 0, len(in.assignees)+1)
		add := func(id, role, msg string) error {
			p := s.newMember(users, staff, id, role)
			if p == nil {
				return apperr.BadRequest(msg)
			}
			people = append(people, p)
			return nil
		}
		if body == nil || !body.Has("contentBy") { // không gửi khoá = gắn theo team của page; null = không cần
			if in.content, err = s.writerFor(ctx, teamOf(l, jsval.Str(in.row.Val("trang"))), users); err != nil {
				return err
			}
		}
		for _, id := range in.assignees {
			if err := add(id, roleDoer, msgBadAssignee); err != nil {
				return err
			}
		}
		if in.content != "" {
			if err := add(in.content, roleContent, msgBadContent); err != nil {
				return err
			}
		}
		uid, name := jsval.Str(a.UID), actorName(a, users)
		var by any
		if uid != "" {
			by = uid
		}
		at := jsval.ToISOString(s.now())
		in.row.Set("nguoi_tao", by).Set("ten_nguoi_tao", name).Set("ngay_tao", at).Set("cap_nhat", at)
		if row, err = s.repo.InsertTask(ctx, in.row); err != nil {
			return err
		}
		for _, p := range people {
			p.Set("cong_viec_id", row.Val("id"))
		}
		if err := s.repo.InsertPeople(ctx, people); err != nil {
			return err
		}
		s.notify(ctx, a, assigned(row.Val("id"), in.row, personIDs(people, "")))
		return s.record(ctx, a, name, row.Val("id"), "tạo việc")
	})
	if err != nil {
		return nil, err
	}
	out, err := s.tasksOut(ctx, []*omap.Map{row})
	if err != nil {
		return nil, err
	}
	return out[0].(*omap.Map), nil
}
