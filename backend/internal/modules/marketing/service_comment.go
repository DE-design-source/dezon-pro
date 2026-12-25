package marketing

import (
	"context"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// CommentTask: ai xem được tab đều gửi được trao đổi, ở mọi trạng thái. body = {text}. Người được gọi @tên nhận thông báo; updatedAt của việc
// không đổi để người đang sửa việc không bị báo bản cũ. -> chi tiết việc + missed (tên gọi mà không ai nhận được, xem mentions).
func (s *Service) CommentTask(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	if err := s.allowView(ctx, a); err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	msg, ok := text(body, "text")
	msg = norm.NFC.String(msg) // chữ dán từ máy Mac có thể tách rời dấu: gộp lại trước khi đếm và dò tên
	if !ok || msg == "" {
		return nil, apperr.BadRequest("Chưa nhập nội dung trao đổi")
	}
	if runeLen(msg) > maxComment {
		return nil, apperr.BadRequest("Trao đổi tối đa 2000 ký tự")
	}
	var missed []any
	out, err := s.locked(ctx, a, rawID, func(ctx context.Context, _ float64, task *omap.Map) error {
		people, err := s.repo.People(ctx, []any{task.Val("id")})
		if err != nil {
			return err
		}
		missed, err = s.addComment(ctx, a, task, people, msg, nil)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out.Set("missed", missed), nil
}

// addComment: ghi 1 dòng trao đổi và báo người được gọi trong msg, trừ skip (người đã nhận thông báo khác của cùng thao tác).
// -> tên gọi trượt.
func (s *Service) addComment(ctx context.Context, a *actor.Actor, task *omap.Map, people []*omap.Map, msg string, skip []string) ([]any, error) {
	us, err := s.repo.Users(ctx, true)
	if err != nil {
		return nil, err
	}
	var ids []string
	labels, missed := []any{}, []any{}
	if strings.Contains(msg, "@") {
		called, err := s.callable(ctx, a, task, people, us)
		if err != nil {
			return nil, err
		}
		all, err := s.repo.Users(ctx, false)
		if err != nil {
			return nil, err
		}
		ids, labels, missed = mentions(msg, all, called)
	}
	if err := s.repo.InsertComment(ctx, omap.Of("cong_viec_id", task.Val("id"), "nguoi_gui", actorID(a), "ten_nguoi_gui", actorName(a, byID(us)),
		"noi_dung", msg, "goi_ten", labels, "ngay_gui", s.nowISO())); err != nil {
		return nil, err
	}
	ids = slices.DeleteFunc(ids, func(id string) bool { return slices.Contains(skip, id) })
	if len(ids) > 0 {
		s.notify(ctx, a, notice{kind: kindMention, title: "Có người nhắc tên bạn", task: task.Val("id"), to: ids,
			text: "nhắc bạn ở " + quoted(task.Val("tieu_de")) + ": " + clip(strings.Join(strings.Fields(msg), " "))})
	}
	return missed, nil
}

// callable: tài khoản trong us (đang hoạt động) gọi @tên được: phòng Marketing, người của việc, người giao việc; phải xem được tab.
func (s *Service) callable(ctx context.Context, a *actor.Actor, task *omap.Map, people, us []*omap.Map) ([]*omap.Map, error) {
	var out []*omap.Map
	for _, u := range us {
		id := jsval.Str(u.Val("id"))
		if !assignable(u) && !isMember(people, id) && !strings.EqualFold(id, jsval.Str(task.Val("nguoi_tao"))) {
			continue
		}
		ok, err := s.can(ctx, userActor(u, a.CT), "view")
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, u)
		}
	}
	return out, nil
}

// Loại tên gọi được sau @, xét theo thứ tự này khi một chữ là tên của nhiều người.
const (
	byUsername = iota
	byFullName
	byShortName // từ cuối của họ tên
	nameKinds
)

// mentions: người được gọi trong msg -> mã tài khoản và các đoạn "@tên" đã trúng, theo thứ tự gặp, không lặp. all = mọi tài khoản của công ty,
// called = người gọi được trong số đó. Không phân biệt hoa thường, dãy khoảng trắng coi như một dấu cách. Lấy tên dài nhất khớp: tên đó là của
// người không gọi được thì không gọi ai, không rút xuống tên ngắn hơn của người khác. Một chữ là tên của nhiều người thì tên đăng nhập trước,
// rồi họ tên, rồi tên gọi; cùng một loại mà có từ hai người thì không gọi ai. "@" dính sau chữ, số (email) thì bỏ qua.
// missed: các đoạn "@tên" là tên của người trong công ty nhưng không gọi ai.
func mentions(msg string, all, called []*omap.Map) (ids []string, labels, missed []any) {
	names := map[string]*[nameKinds][]string{} // tên viết thường -> mã người gọi được theo từng loại tên
	add := func(name string, kind int, id string) {
		if name = lower(norm.NFC.String(name)); name == "" {
			return
		}
		if names[name] == nil {
			names[name] = &[nameKinds][]string{}
		}
		if id != "" {
			names[name][kind] = append(names[name][kind], id)
		}
	}
	for _, u := range all {
		add(jsval.Str(u.Val("username")), byUsername, "")
		add(strings.Join(strings.Fields(displayName(u)), " "), byFullName, "")
	}
	for _, u := range called {
		id, full := jsval.Str(u.Val("id")), strings.Fields(displayName(u))
		add(jsval.Str(u.Val("username")), byUsername, id)
		add(strings.Join(full, " "), byFullName, id)
		if len(full) > 0 {
			add(full[len(full)-1], byShortName, id)
		}
	}
	labels, missed = []any{}, []any{}
	put := func(list []any, l string) []any {
		if slices.Contains(list, any(l)) {
			return list
		}
		return append(list, l)
	}
	raw, low := []rune(msg), []rune(lower(msg))
	for i := 0; i < len(raw); i++ {
		if raw[i] != '@' || (i > 0 && wordRune(raw[i-1])) {
			continue
		}
		end, name := 0, ""
		for k := range names {
			if e := matchName(low, i+1, k); e > end {
				end, name = e, k
			}
		}
		if end == 0 {
			continue
		}
		label := string(raw[i:end])
		if k := slices.IndexFunc(names[name][:], func(hit []string) bool { return len(hit) > 0 }); k >= 0 && len(names[name][k]) == 1 {
			labels = put(labels, label)
			if id := names[name][k][0]; !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		} else {
			missed = put(missed, label)
		}
		i = end - 1
	}
	return ids, labels, missed
}

// matchName: vị trí ngay sau name nếu text từ at là name đứng riêng thành từ, không thì 0. Dấu "." và "-" có chữ, số theo sau vẫn thuộc
// về tên (tên đăng nhập "an.nguyen" khác "an").
func matchName(text []rune, at int, name string) int {
	i := at
	for _, r := range name {
		if r == ' ' {
			from := i
			for i < len(text) && unicode.IsSpace(text[i]) {
				i++
			}
			if i == from {
				return 0
			}
			continue
		}
		if i >= len(text) || text[i] != r {
			return 0
		}
		i++
	}
	if i < len(text) && (wordRune(text[i]) || ((text[i] == '.' || text[i] == '-') && i+1 < len(text) && wordRune(text[i+1]))) {
		return 0
	}
	return i
}

// lower: viết thường từng ký tự, giữ nguyên số ký tự.
func lower(v string) string { return strings.Map(unicode.ToLower, v) }

func wordRune(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

// commentsOut: các trao đổi, cũ trước: [{id, by, at, text, mentions}].
func commentsOut(rows []*omap.Map, users map[string]*omap.Map) []any {
	out := make([]any, len(rows))
	for i, x := range rows {
		out[i] = omap.Of("id", x.Val("id"), "by", personOut(x.Val("nguoi_gui"), x.Val("ten_nguoi_gui"), users), "at", jsval.Str(x.Val("ngay_gui")),
			"text", jsval.Str(x.Val("noi_dung")), "mentions", jsval.AsArray(x.Val("goi_ten")))
	}
	return out
}
