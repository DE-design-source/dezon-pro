package marketing

import (
	"context"
	"errors"
	"math"
	"strings"

	"golang.org/x/text/unicode/norm"

	"qspro-backend/internal/shared/actor"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Thiết bị, phần mềm theo tháng và giờ chuẩn (migration 0121). Quyền như danh sách nhân sự (staffRights). Sửa ở tháng nào thì áp dụng từ
// tháng đó tới lần đổi kế tiếp; xoá ở tháng nào thì từ tháng đó không còn. Giờ chuẩn là một bộ số chung, không theo tháng.

const (
	itemEquip = "equipment"
	itemSoft  = "software"

	maxItemLabel = 100
	maxQty       = 10000
	maxYears     = 50
)

// hourTypes, baseHours: loại việc có giờ chuẩn và số dùng khi công ty chưa sửa.
var (
	hourTypes = []string{"post", "video", "long", "quay"}
	baseHours = map[string]float64{"post": 2, "video": 4, "long": 32, "quay": 6}

	errNoItem    = apperr.NotFound("Không tìm thấy thiết bị / phần mềm")
	errStaleItem = apperr.E(409, "Mục này vừa được người khác thay đổi, xem lại rồi thử lại")
	errStaleHour = apperr.E(409, "Giờ chuẩn vừa được người khác sửa, xem lại rồi thử lại")
)

func halfStep(n float64) bool { return n*2 == math.Trunc(n*2) }

// itemsMonth: tháng trong yêu cầu, đã kiểm công ty.
func itemsMonth(ctx context.Context, a *actor.Actor, month string) error {
	if !scoped(ctx) && a.IsSuper() {
		return apperr.BadRequest("Chọn công ty (Xem như công ty) để xem thiết bị, phần mềm Marketing")
	}
	if err := needCompany(ctx, a); err != nil {
		return err
	}
	if !reMonth.MatchString(month) {
		return apperr.BadRequest("Tháng không hợp lệ")
	}
	return nil
}

// goneItem: mục x đã bị xoá tính tới tháng month.
func goneItem(x *omap.Map, month string) bool {
	d := jsval.Str(x.Val("bo_tu_thang"))
	return len(d) >= 7 && d[:7] <= month
}

// itemOut: 1 mục ở tháng đang xem. v = dòng thông tin đang áp dụng; monthly = khấu hao hoặc chi phí mỗi tháng.
func itemOut(x, v *omap.Map) *omap.Map {
	price := jsval.ToNumber(v.Val("gia"))
	out := omap.Of("id", x.Val("id"), "name", jsval.Str(v.Val("ten")))
	if jsval.Str(x.Val("loai")) == itemSoft {
		cycle := jsval.Str(v.Val("chu_ky"))
		monthly := price
		if cycle == "year" {
			monthly = jsval.Round(price / 12)
		}
		out.Set("price", price).Set("cycle", cycle).Set("monthly", monthly)
	} else {
		qty, years := jsval.ToNumber(v.Val("so_luong")), jsval.ToNumber(v.Val("so_nam"))
		out.Set("qty", qty).Set("price", price).Set("years", years).Set("shoot", v.Val("dung_quay") == true).
			Set("monthly", jsval.Round(qty*price/(years*12)))
	}
	return out.Set("updatedAt", jsval.Str(x.Val("cap_nhat")))
}

// Items: {month, equipment: [{id, name, qty, price, years, shoot, monthly, updatedAt}], software: [{id, name, price, cycle (month / year),
// monthly, updatedAt}], hours: {post, video, long, quay}, canEdit} đang áp dụng ở tháng month.
func (s *Service) Items(ctx context.Context, a *actor.Actor, month string) (*omap.Map, error) {
	if a == nil {
		return nil, apperr.E(401, "Chưa đăng nhập", "NOAUTH")
	}
	view, edit, err := s.staffRights(ctx, a)
	if err != nil {
		return nil, err
	}
	if !view {
		return nil, apperr.Forbidden("Tài khoản không có quyền xem thiết bị, phần mềm Marketing")
	}
	if err := itemsMonth(ctx, a, month); err != nil {
		return nil, err
	}
	items, err := s.repo.Items(ctx)
	if err != nil {
		return nil, err
	}
	versions, err := s.repo.ItemVersions(ctx)
	if err != nil {
		return nil, err
	}
	of := map[float64][]*omap.Map{}
	for _, v := range versions {
		id := jsval.ToNumber(v.Val("vat_dung_id"))
		of[id] = append(of[id], v)
	}
	lists := map[string][]any{itemEquip: {}, itemSoft: {}}
	for _, x := range items {
		v := lastPay(of[jsval.ToNumber(x.Val("id"))], month)
		if v == nil || goneItem(x, month) {
			continue
		}
		kind := jsval.Str(x.Val("loai"))
		lists[kind] = append(lists[kind], itemOut(x, v))
	}
	rows, err := s.repo.Hours(ctx)
	if err != nil {
		return nil, err
	}
	hours := omap.New()
	for _, k := range hourTypes {
		hours.Set(k, hourOf(rows, k))
	}
	return omap.Of("month", month, "equipment", lists[itemEquip], "software", lists[itemSoft], "hours", hours, "canEdit", edit), nil
}

func hourOf(rows []*omap.Map, typ string) float64 {
	for _, r := range rows {
		if jsval.Str(r.Val("loai_viec")) == typ {
			return jsval.ToNumber(r.Val("so_gio"))
		}
	}
	return baseHours[typ]
}

// itemFields: cột của dòng thông tin sau khi đổi các khoá có trong body; cur = dòng đang áp dụng (nil = mục mới, thiếu khoá thì báo lỗi).
func itemFields(kind string, cur, body *omap.Map) (*omap.Map, error) {
	out := omap.New()
	num := func(key, col, msg string, ok func(float64) bool) error {
		if cur != nil && !body.Has(key) {
			out.Set(col, cur.Val(col))
			return nil
		}
		n, is := body.Val(key).(float64)
		if !is || !ok(n) {
			return apperr.BadRequest(msg)
		}
		out.Set(col, n)
		return nil
	}
	whole := func(lo, hi float64) func(float64) bool {
		return func(n float64) bool { return n >= lo && n <= hi && n == math.Trunc(n) }
	}
	if cur != nil && !body.Has("name") {
		out.Set("ten", cur.Val("ten"))
	} else {
		name, ok := text(body, "name")
		name = norm.NFC.String(strings.Join(strings.Fields(name), " "))
		if !ok || name == "" {
			return nil, apperr.BadRequest("Chưa nhập tên")
		}
		if runeLen(name) > maxItemLabel {
			return nil, apperr.BadRequest("Tên tối đa 100 ký tự")
		}
		out.Set("ten", name)
	}
	if err := num("price", "gia", "Số tiền không hợp lệ", whole(1, maxPay)); err != nil {
		return nil, err
	}
	if kind == itemSoft {
		if cur != nil && !body.Has("cycle") {
			return out.Set("chu_ky", cur.Val("chu_ky")), nil
		}
		c, _ := text(body, "cycle")
		if c != "month" && c != "year" {
			return nil, apperr.BadRequest("Chu kỳ không hợp lệ")
		}
		return out.Set("chu_ky", c), nil
	}
	if err := num("qty", "so_luong", "Số lượng không hợp lệ", whole(1, maxQty)); err != nil {
		return nil, err
	}
	if err := num("years", "so_nam", "Số năm không hợp lệ", func(n float64) bool { return n >= 0.5 && n <= maxYears && halfStep(n) }); err != nil {
		return nil, err
	}
	if cur != nil && !body.Has("shoot") {
		return out.Set("dung_quay", cur.Val("dung_quay")), nil
	}
	shoot, ok := body.Val("shoot").(bool)
	if !ok {
		return nil, apperr.BadRequest("Dùng khi quay không hợp lệ")
	}
	return out.Set("dung_quay", shoot), nil
}

// AddItem: thêm thiết bị / phần mềm từ tháng month. body = {kind: equipment / software, month, name, price, qty, years, shoot | cycle}
// -> như Items của tháng đó.
func (s *Service) AddItem(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	if err := s.allowStaffEdit(ctx, a); err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	month, _ := text(body, "month")
	if err := itemsMonth(ctx, a, month); err != nil {
		return nil, err
	}
	kind, _ := text(body, "kind")
	if kind != itemEquip && kind != itemSoft {
		return nil, apperr.BadRequest("Loại mục không hợp lệ")
	}
	fields, err := itemFields(kind, nil, body)
	if err != nil {
		return nil, err
	}
	err = s.tx(ctx, func(ctx context.Context) error {
		at := s.nowISO()
		x, err := s.repo.InsertItem(ctx, omap.Of("loai", kind, "nguoi_tao", actorID(a), "ngay_tao", at, "nguoi_sua", actorID(a), "cap_nhat", at))
		if err != nil {
			return err
		}
		return s.repo.InsertItemVersion(ctx, fields.Set("vat_dung_id", x.Val("id")).Set("thang", month+"-01"))
	})
	if err != nil {
		return nil, err
	}
	return s.Items(ctx, a, month)
}

// changeItem: chạy fn với mục rawID đã khoá và dòng thông tin đang áp dụng ở tháng month, rồi đổi mốc cập nhật (kèm các cột fn trả về).
// seen = updatedAt của bản đang thấy, máy chủ đã khác -> 409.
func (s *Service) changeItem(ctx context.Context, a *actor.Actor, rawID, month, seen string,
	fn func(ctx context.Context, x, cur *omap.Map) (*omap.Map, error)) (*omap.Map, error) {
	if err := s.allowStaffEdit(ctx, a); err != nil {
		return nil, err
	}
	if err := itemsMonth(ctx, a, month); err != nil {
		return nil, err
	}
	if !reID.MatchString(rawID) {
		return nil, errNoItem
	}
	if seen == "" {
		return nil, apperr.BadRequest(msgNoSeen)
	}
	id := jsval.ToNumber(rawID)
	err := s.tx(ctx, func(ctx context.Context) error {
		x, err := s.repo.LockItem(ctx, id)
		if err != nil {
			return err
		}
		if x == nil {
			return errNoItem
		}
		if jsval.Str(x.Val("cap_nhat")) != seen {
			return errStaleItem
		}
		versions, err := s.repo.ItemVersionsOf(ctx, id)
		if err != nil {
			return err
		}
		cur := lastPay(versions, month)
		if cur == nil || goneItem(x, month) {
			return errNoItem
		}
		patch, err := fn(ctx, x, cur)
		if err != nil {
			return err
		}
		return s.repo.UpdateItem(ctx, id, patch.Set("nguoi_sua", actorID(a)).Set("cap_nhat", s.nowISO()))
	})
	if err != nil {
		return nil, err
	}
	return s.Items(ctx, a, month)
}

// EditItem: đổi các khoá có trong body, áp dụng từ tháng month; body kèm month, updatedAt -> như Items.
func (s *Service) EditItem(ctx context.Context, a *actor.Actor, rawID string, body *omap.Map) (*omap.Map, error) {
	if body == nil {
		body = omap.New()
	}
	month, _ := text(body, "month")
	seen, _ := text(body, "updatedAt")
	return s.changeItem(ctx, a, rawID, month, seen, func(ctx context.Context, x, cur *omap.Map) (*omap.Map, error) {
		fields, err := itemFields(jsval.Str(x.Val("loai")), cur, body)
		if err != nil {
			return nil, err
		}
		if monthStr(cur) == month {
			return omap.New(), s.repo.UpdateItemVersion(ctx, cur.Val("id"), fields)
		}
		return omap.New(), s.repo.InsertItemVersion(ctx, fields.Set("vat_dung_id", x.Val("id")).Set("thang", month+"-01"))
	})
}

// RemoveItem: từ tháng month không còn mục này, các tháng trước giữ nguyên -> như Items.
func (s *Service) RemoveItem(ctx context.Context, a *actor.Actor, rawID, month, seen string) (*omap.Map, error) {
	return s.changeItem(ctx, a, rawID, month, seen, func(context.Context, *omap.Map, *omap.Map) (*omap.Map, error) {
		return omap.Of("bo_tu_thang", month+"-01"), nil
	})
}

// SetStandardHour: sửa giờ chuẩn của một loại việc. body = {type, value, was (số đang thấy, máy chủ đã khác -> 409)} -> {type, value}.
func (s *Service) SetStandardHour(ctx context.Context, a *actor.Actor, body *omap.Map) (*omap.Map, error) {
	if err := s.allowStaffEdit(ctx, a); err != nil {
		return nil, err
	}
	if body == nil {
		body = omap.New()
	}
	typ, _ := text(body, "type")
	if _, ok := baseHours[typ]; !ok {
		return nil, apperr.BadRequest("Loại việc không hợp lệ")
	}
	value, ok := body.Val("value").(float64)
	if !ok || value < 0 || value > maxTarget || !halfStep(value) {
		return nil, apperr.BadRequest("Giờ chuẩn không hợp lệ")
	}
	was, ok := body.Val("was").(float64)
	if !ok {
		return nil, apperr.BadRequest("Thiếu số đang thấy (was)")
	}
	err := s.tx(ctx, func(ctx context.Context) error {
		cur, err := s.repo.LockHour(ctx, typ)
		if err != nil {
			return err
		}
		now := baseHours[typ]
		if cur != nil {
			now = jsval.ToNumber(cur.Val("so_gio"))
		}
		if now != was {
			return errStaleHour
		}
		if now == value {
			return nil
		}
		row := omap.Of("so_gio", value, "nguoi_sua", actorID(a), "cap_nhat", s.nowISO())
		if cur != nil {
			return s.repo.UpdateHour(ctx, cur.Val("id"), row)
		}
		return s.repo.InsertHour(ctx, row.Set("loai_viec", typ))
	})
	if errors.Is(err, errTaken) { // người khác vừa sửa lần đầu loại này
		return nil, errStaleHour
	}
	if err != nil {
		return nil, err
	}
	return omap.Of("type", typ, "value", value), nil
}
