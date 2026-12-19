package takeoff

// Dự án của công ty chính (Dezon) được chia sẻ cho công ty của phiên (contracts.SharedProjectOpener của projects): CHỈ XEM.
//   - đọc (GetLinesFor, StatLinesOf): dòng đọc dưới ngữ cảnh công ty chính; không chia sẻ "boc" -> []; quyền mục nhỏ của chính người
//     xem áp trước (VisibleLines, theo công ty của phiên), rồi cắt theo phần: không "von" -> giá vốn, CK, giảm giá NCC, thành tiền
//     vốn, %LN = 0; không "gia" -> đơn giá bán, đơn giá NET, thành tiền bán, %LN = 0; khoá bị đặt 0 ghi ở "_an" của dòng (như
//     quyền theo người tạo).
//   - ghi (thêm dòng, thêm dòng trống, lưu dòng thành sản phẩm): 403 contracts.MsgDezonShareRO. Sửa / xoá theo id dòng: dòng của
//     công ty chính không đọc được trong công ty của phiên nên như dòng không có (như cũ).

import (
	"context"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// SetSharedOpener: nối bộ mở dự án Dezon được chia sẻ (projects dựng sau takeoff trong routes.go).
func (s *Service) SetSharedOpener(o contracts.SharedProjectOpener) { s.opener = o }

// openShared: chưa nối -> không chia sẻ.
func (s *Service) openShared(ctx context.Context, a *actor.Actor, maDA any) (context.Context, *contracts.DezonShare, bool, error) {
	if s.opener == nil {
		return ctx, nil, false, nil
	}
	return s.opener.SharedProject(ctx, a, maDA)
}

// shareRO: maDA là dự án Dezon được chia sẻ -> 403.
func (s *Service) shareRO(ctx context.Context, a *actor.Actor, maDA any) error {
	_, _, ok, err := s.openShared(ctx, a, maDA)
	if err != nil {
		return err
	}
	if ok {
		return apperr.Forbidden(contracts.MsgDezonShareRO)
	}
	return nil
}

// shareLineHide: nhóm số bị ẩn theo phần không được chia sẻ.
func shareLineHide(sh *contracts.DezonShare) lineHide {
	v := !sh.Part("von")
	return lineHide{von: v, gia: v, ban: !sh.Part("gia")}
}

// sharedLines: dòng của dự án Dezon maDA (đọc dưới ctx2) cho người xem a của công ty của phiên (ctx).
func (s *Service) sharedLines(ctx, ctx2 context.Context, a *actor.Actor, sh *contracts.DezonShare, maDA any) ([]any, error) {
	if !sh.Part("boc") {
		return []any{}, nil
	}
	r, err := s.GetLines(ctx2, maDA)
	if err != nil {
		return nil, err
	}
	r, err = s.VisibleLines(ctx, a, r)
	if err != nil {
		return nil, err
	}
	return shareStrip(r, sh), nil
}

// shareStrip: dòng đã qua VisibleLines cắt tiếp theo phần không được chia sẻ (đặt 0, ghi khoá vào "_an" của dòng).
func shareStrip(r []any, sh *contracts.DezonShare) []any {
	h := shareLineHide(sh)
	if !h.any() {
		return r
	}
	out := make([]any, len(r))
	for i, x := range r {
		m, ok := x.(*omap.Map)
		if !ok || m == nil {
			out[i] = x
			continue
		}
		l := stripLine(m, h)
		an := append([]any{}, jsval.AsArray(l.Val("_an"))...)
		for _, k := range anKeys(l, h) {
			if !hasAn(an, k) {
				an = append(an, k)
			}
		}
		out[i] = l.Set("_an", an)
	}
	return out
}

func hasAn(an []any, k any) bool {
	for _, x := range an {
		if x == k {
			return true
		}
	}
	return false
}

// StatLinesOf: dòng gọn (như StatLinesFor) của 1 dự án cho người xem a; dự án Dezon được chia sẻ theo sharedLines.
func (s *Service) StatLinesOf(ctx context.Context, a *actor.Actor, maDA any) ([]any, error) {
	ls, err := s.GetLinesFor(ctx, a, maDA)
	if err != nil {
		return nil, err
	}
	out := make([]any, 0, len(ls))
	for _, x := range ls {
		if l := jsval.AsMap(x); l != nil {
			out = append(out, statLine(l))
		}
	}
	return out, nil
}
