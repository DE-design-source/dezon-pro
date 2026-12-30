package quoterequests

import (
	"context"
	"math"
	"slices"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

// Giá gửi kèm: bên gửi chọn 1 loại giá của dự án (mặc định không gửi). Nhà cung cấp thấy đơn giá điền sẵn và sửa được, không biết đó là loại giá nào.

// priceKind: 1 loại giá gửi kèm được. item = cột của tab Bóc tách, secure = nhóm số nhạy cảm, fields = khoá của dòng tạo ra giá.
type priceKind struct {
	key, label, item string
	secure, fields   []string
}

var priceKinds = []priceKind{
	{"retail", "Giá bán lẻ", "giaNCC", []string{"giaNCC"}, []string{"donGiaVon"}},
	{"dealer", "Giá đại lý", "giaDaiLy", []string{"giaNCC", "von"}, []string{"donGiaVon", "chietKhau"}},
	{"sale", "Đơn giá bán", "donGiaCK", nil, []string{"donGia"}},
}

func kindOf(key string) *priceKind {
	for i := range priceKinds {
		if priceKinds[i].key == key {
			return &priceKinds[i]
		}
	}
	return nil
}

// priceKindIn: khoá priceKind của body; không gửi / null / rỗng -> nil (không gửi giá).
func priceKindIn(body *omap.Map) (*priceKind, error) {
	v := body.Val("priceKind")
	if jsval.IsNullish(v) || v == "" {
		return nil, nil
	}
	if key, ok := v.(string); ok {
		if k := kindOf(key); k != nil {
			return k, nil
		}
	}
	return nil, apperr.BadRequest("Loại giá gửi kèm không hợp lệ")
}

// priceDenied: a bị bỏ xem loại giá k. Lỗi đọc quyền trả nguyên.
func (s *Service) priceDenied(ctx context.Context, a *actor.Actor, k *priceKind) (bool, error) {
	if a.IsSuper() {
		return false, nil
	}
	for _, g := range k.secure {
		if hide, err := contracts.SecureHiddenErr(s.access, ctx, a, module, g); err != nil || hide {
			return hide, err
		}
	}
	return contracts.ItemDenied(s.access, ctx, a, module, lineTab, k.item, "view"), nil
}

// ruleHides: luật theo hạng mục, thương hiệu, người tạo của dòng ẩn loại giá k. Loại không thuộc nhóm giá nhà cung cấp (đơn giá bán) theo NoSale:
// bỏ cột Giá NCC ở hạng mục (NoCost) vẫn thấy giá bán, còn ẩn giá theo thương hiệu thì ẩn cả hai.
func (k *priceKind) ruleHides(r contracts.SnapshotRule) bool {
	noKind := r.NoSale
	if len(k.secure) > 0 {
		noKind = r.NoCost
	}
	return r.Hidden || noKind ||
		slices.ContainsFunc(k.fields, func(f string) bool { return slices.Contains(r.Blank, f) })
}

// of: đơn giá loại k của dòng bóc tách l, làm tròn đồng; chưa có giá -> nil. Giá đại lý như calc của takeoff và giaDaiLy_ ở lib/calc.js.
func (k *priceKind) of(l *omap.Map) any {
	p := 0.0
	switch k.key {
	case "retail":
		p = qscore.Round0(jsval.Num0(l.Val("donGiaVon")))
	case "dealer":
		p = qscore.Round0(jsval.Num0(l.Val("donGiaVon")) * (1 - jsval.Num0(l.Val("chietKhau"))/100))
	case "sale":
		p = qscore.Round0(jsval.Num0(l.Val("donGia")))
	}
	if !(p > 0 && p <= maxPrice) || math.IsNaN(p) {
		return nil
	}
	return p
}

// fillPrices: ghi giá loại k vào bản chụp items: gia_gui (giữ để đối chiếu) và don_gia (nhà cung cấp sửa). Mọi dòng có đủ hai khoá để ghi cùng
// một lệnh. k nil -> không đụng. Dòng bị ẩn giá với a thì để trống như dòng chưa có giá; không dòng nào có giá -> 400.
func (s *Service) fillPrices(ctx context.Context, a *actor.Actor, lines []any, items []*omap.Map, k *priceKind) error {
	if k == nil {
		return nil
	}
	deny, err := s.priceDenied(ctx, a, k)
	if err != nil {
		return err
	}
	if deny {
		return apperr.Forbidden("Bạn chưa được cấp quyền xem " + k.label + " nên không gửi kèm được giá này")
	}
	rules, err := s.itemRules(ctx, a, items)
	if err != nil {
		return err
	}
	byID, any := map[string]*omap.Map{}, false
	for _, x := range lines {
		if l := jsval.AsMap(x); l != nil {
			byID[jsval.Str(l.Val("lineId"))] = l
		}
	}
	for i, it := range items {
		p := k.of(byID[jsval.Str(it.Val("dong_id"))])
		if rules != nil && k.ruleHides(rules[i]) {
			p = nil
		}
		it.Set("gia_gui", p).Set("don_gia", p)
		any = any || p != nil
	}
	if !any {
		return apperr.BadRequest("Các dòng đã chọn chưa có " + k.label + ", chọn loại giá khác hoặc gửi không kèm giá")
	}
	return nil
}

// priceKindsOut: các loại giá a gửi kèm được, cho hộp gửi.
func (s *Service) priceKindsOut(ctx context.Context, a *actor.Actor) ([]any, error) {
	out := []any{}
	for i := range priceKinds {
		k := &priceKinds[i]
		deny, err := s.priceDenied(ctx, a, k)
		if err != nil {
			return nil, err
		}
		if !deny {
			out = append(out, omap.Of("key", k.key, "label", k.label))
		}
	}
	return out, nil
}
