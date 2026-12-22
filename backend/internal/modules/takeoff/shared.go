package takeoff

// Dự án của công ty chính (Dezon) được chia sẻ cho công ty của phiên (contracts.SharedProjectOpener của projects): CHỈ XEM.
//   - đọc (GetLinesFor, StatLinesOf): dòng đọc dưới ngữ cảnh công ty chính; không chia sẻ "boc" -> []; quyền mục nhỏ của chính người
//     xem áp trước (VisibleLines, theo công ty của phiên), rồi cắt theo phần: không "von" -> giá vốn, CK, giảm giá NCC, thành tiền
//     vốn, %LN = 0; không "gia" -> đơn giá bán, đơn giá NET, thành tiền bán, %LN = 0; khoá bị đặt 0 ghi ở "_an" của dòng (như
//     quyền theo người tạo).
//   - ghi (thêm dòng, thêm dòng trống, lưu dòng thành sản phẩm): 403 contracts.MsgDezonShareRO. Sửa / xoá theo id dòng: dòng của
//     công ty chính không đọc được trong công ty của phiên nên như dòng không có (như cũ).
//   - dự án chung của công ty khác (share.Peer, N63): dòng dựng lại từ danh sách khoá được phép (peerLine), mọi số tiền và % = 0.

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
	_, sh, ok, err := s.openShared(ctx, a, maDA)
	if err != nil {
		return err
	}
	if ok {
		return apperr.Forbidden(sh.ROMsg())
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
		if sh.Peer {
			out[i] = peerLine(m)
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

// peerKeys: khoá của dòng được giữ ở dự án chung của công ty khác: vị trí trong bảng, sản phẩm, thương hiệu, nhà cung cấp, số lượng.
var peerKeys = map[string]bool{"lineId": true, "maDA": true, "stt": true, "nhom": true, "loai": true, "tang": true, "maSP": true, "ten": true,
	"thuongHieu": true, "ncc": true, "moTa": true, "kichThuoc": true, "hinhAnh": true, "dvt": true, "khuVuc": true, "soLuong": true}

// peerNum: khoá tiền / % của dòng: luôn 0 và ghi ở "_an" (ô trống, không phải số 0 thật).
var peerNum = []string{"donGiaVon", "chietKhau", "lnPct", "donGiaBan", "ckKhach", "donGia", "giamGiaNcc", "thanhTienVon", "thanhTienBan"}

// peerLine: dòng của dự án chung: giữ đủ khoá và thứ tự như lineToObj; ngoài peerKeys thì số -> 0, chữ (ghi chú, mã bản vẽ, trạng
// thái) -> "", cờ -> false, extra -> {} (link nội bộ, % đề xuất giảm, ngày đặt hàng... không trả).
func peerLine(l *omap.Map) *omap.Map {
	out := omap.NewSized(l.Len() + 1)
	l.Each(func(k string, v any) {
		switch {
		case peerKeys[k]:
			out.Set(k, v)
		case k == "extra":
			out.Set(k, omap.New())
		case k == "_an":
		default:
			switch v.(type) {
			case string:
				out.Set(k, "")
			case bool:
				out.Set(k, false)
			default:
				out.Set(k, 0.0)
			}
		}
	})
	an := []any{}
	for _, k := range peerNum {
		if out.Has(k) {
			an = append(an, k)
		}
	}
	return out.Set("_an", an)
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
