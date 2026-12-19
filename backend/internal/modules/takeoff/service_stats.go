package takeoff

// Dòng bóc tách của cả công ty trong 1 lần đọc (chỉ bản Go, GET /project-stats của module projects): số liệu theo dự án cho Bảng điều
// khiển / danh sách dự án, thay cho việc gọi GetLinesFor từng dự án.

import (
	"context"
	"slices"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
	"qspro-backend/internal/shared/qscore"
)

var _ contracts.LineStatViewer = (*Service)(nil)

// statCols: cột đọc cho StatLinesFor: cột của statKeys + cột cần để cắt quyền (nhom: theo hạng mục; mã, tên, đvt, extra: tìm nguồn
// của dòng theo người tạo / nhà cung cấp).
const statCols = "id,ma_du_an,sort_no,nhom,loai,ma_sp,ten_sp,thuong_hieu,nha_cung_cap,dvt,so_luong,gia_ban_le,ck_dai_ly_pct,gia_dai_ly," +
	"loi_nhuan_pct,gia_ban,ck_khach_hang_pct,don_gia,giam_gia_ncc_pct,thanh_tien,extra"

// statKeys: khoá của dòng gọn (thứ tự như lineToObj). statExtra: khoá con của extra mà công thức của giao diện đọc (lineVatOwn_,
// lib/quote.js: VAT riêng của dòng).
var (
	statKeys = []string{"lineId", "nhom", "loai", "thuongHieu", "ncc", "soLuong", "donGiaVon", "chietKhau", "lnPct", "donGiaBan",
		"ckKhach", "donGia", "giamGiaNcc", "thanhTienVon", "thanhTienBan", "extra", "_an"}
	statExtra = []string{"vatPct"}
)

// StatLinesFor: dòng gọn của mọi dự án trong công ty theo mã dự án; từng dòng (và thứ tự trong dự án) như GetLinesFor của a, chỉ giữ
// statKeys. Quyền, danh mục sản phẩm, thư viện công tác đọc 1 lần cho cả lô. Dự án không có dòng a thấy được -> không có khoá.
func (s *Service) StatLinesFor(ctx context.Context, a *actor.Actor) (map[string][]any, error) {
	return s.statLines(ctx, a, qscore.LIM)
}

// statLines: page = số dòng mỗi lần đọc; đọc tiếp theo id tới khi hết (dòng thêm / xoá giữa chừng không làm sót, lặp dòng khác).
func (s *Service) statLines(ctx context.Context, a *actor.Actor, page int) (map[string][]any, error) {
	lines, err := statRead(func(after any) ([]*omap.Map, error) { return s.repo.ListAllLines(ctx, after, page) }, page, nil)
	if err != nil {
		return nil, err
	}
	if lines, err = s.VisibleLines(ctx, a, lines); err != nil {
		return nil, err
	}
	return statGroup(lines), nil
}

// statRead: đọc hết các trang (page dòng mỗi trang, tiếp theo id), chỉ giữ dòng của mã trong keep (nil = mọi mã), xếp như ListLines
// rồi đổi sang dạng lineToObj.
func statRead(read func(after any) ([]*omap.Map, error), page int, keep map[string]bool) ([]any, error) {
	var rows []*omap.Map
	var after any
	for {
		p, err := read(after)
		if err != nil {
			return nil, err
		}
		for _, r := range p {
			if keep == nil || keep[jsval.S(r.Val("ma_du_an"))] {
				rows = append(rows, r)
			}
		}
		if len(p) < page {
			break
		}
		after = p[len(p)-1].Val("id")
	}
	// như ListLines: sort_no tăng dần (trống xếp cuối), bằng nhau theo id (rows đang theo id)
	slices.SortStableFunc(rows, func(x, y *omap.Map) int {
		a, b := x.Val("sort_no"), y.Val("sort_no")
		na, nb := jsval.IsNullish(a), jsval.IsNullish(b)
		switch p, q := qscore.N(a), qscore.N(b); {
		case na && nb:
			return 0
		case na:
			return 1
		case nb:
			return -1
		case p < q:
			return -1
		case p > q:
			return 1
		}
		return 0
	})
	lines := make([]any, len(rows))
	for i, r := range rows {
		lines[i] = lineToObj(r)
	}
	return lines, nil
}

// statGroup: dòng đã cắt quyền -> dòng gọn theo mã dự án.
func statGroup(lines []any) map[string][]any {
	out := map[string][]any{}
	for _, x := range lines {
		l := jsval.AsMap(x)
		ma := jsval.S(l.Val("maDA"))
		out[ma] = append(out[ma], statLine(l))
	}
	return out
}

// statLine: bản gọn của dòng l (đã cắt quyền): khoá vắng ở l thì vẫn vắng.
func statLine(l *omap.Map) *omap.Map {
	out := pickKeys(l, statKeys)
	if out.Has("extra") {
		out.Set("extra", pickKeys(jsval.AsMap(out.Val("extra")), statExtra))
	}
	return out
}

func pickKeys(m *omap.Map, keys []string) *omap.Map {
	out := omap.NewSized(len(keys))
	for _, k := range keys {
		if v, ok := m.Get(k); ok {
			out.Set(k, v)
		}
	}
	return out
}
