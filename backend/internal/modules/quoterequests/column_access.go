package quoterequests

import (
	"context"
	"slices"
	"strings"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/contracts"
	apperr "qspro-backend/internal/shared/errors"
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// Cột bị bỏ xem theo mục nhỏ của quyền: cột của dòng theo tab Bóc tách, cột thông số theo tab Danh sách sản phẩm. Người bị bỏ xem không thấy,
// không gửi được cột đó.

const (
	lineTab    = "boc"
	productTab = "sanpham"
)

// specItems: cột thông số có mục riêng ở Danh sách sản phẩm; còn lại theo mục thongSo (như spItemOf_ ở frontend products/list/spItems.js).
var specItems = map[string]string{"dong_sp": "dong_sp", "nhom_sp": "nhom_sp", "hang_muc": "hang_muc", "tinh_nang": "tinh_nang"}

// hiddenCols: khoá các cột gửi mà a bị bỏ xem. Gọi sau allowSender (đã hỏi Can nên lỗi đọc quyền đã báo ở đó; ItemDenied nuốt lỗi).
func (s *Service) hiddenCols(ctx context.Context, a *actor.Actor) map[string]bool {
	out, memo := map[string]bool{}, map[string]bool{}
	if a.IsSuper() {
		return out
	}
	denied := func(tab, item string) bool {
		k := tab + "#" + item
		if _, ok := memo[k]; !ok {
			memo[k] = contracts.ItemDenied(s.access, ctx, a, module, tab, item, "view")
		}
		return memo[k]
	}
	for _, c := range sentCols {
		if c.item != "" && denied(lineTab, c.item) {
			out[c.key] = true
		}
	}
	if denied(productTab, specItems["hang_muc"]) {
		out["productType"] = true // loại của dòng = hạng mục của sản phẩm
	}
	// như specsBlank: từ thông số suy ra được mã, thông tin chính, thông số thiết kế
	noSpecs := denied(lineTab, "maSP") || denied(lineTab, "moTa") || denied(lineTab, "kichThuoc")
	for _, c := range specCols {
		if noSpecs || denied(productTab, jsval.StrOr(specItems[c.col], "thongSo")) {
			out[c.key] = true
		}
	}
	return out
}

// allowedColumns: columns (columnsIn) sau khi áp hiddenCols: cột bật sẵn (byDefault) thì bỏ cột bị ẩn; tự chọn cột bị ẩn -> 403 kê tên cột.
func allowedColumns(columns []any, hidden map[string]bool, byDefault bool) ([]any, error) {
	out, names := []any{}, []string{}
	for _, k := range columns {
		if key := jsval.AsString(k); hidden[key] {
			names = append(names, columnLabel(key))
		} else {
			out = append(out, k)
		}
	}
	if len(names) > 0 && !byDefault {
		return nil, apperr.Forbidden("Bạn chưa được cấp quyền xem cột " + strings.Join(names, ", ") + " nên không gửi được cho nhà cung cấp, bỏ chọn rồi gửi lại")
	}
	return out, nil
}

func columnLabel(key string) string {
	for _, c := range sentCols {
		if c.key == key {
			return c.label
		}
	}
	return specByKey[key].label
}

// blankCols: các dòng của bản chụp với nội dung cột trong hidden để trống (bản sao).
func blankCols(items []*omap.Map, hidden map[string]bool) []*omap.Map {
	if len(hidden) == 0 {
		return items
	}
	out := make([]*omap.Map, len(items))
	for i, it := range items {
		it = it.Clone()
		for _, c := range sentCols {
			if hidden[c.key] {
				it.Set(c.col, "")
			}
		}
		if saved := jsval.AsMap(it.Val("thong_so")); saved != nil {
			specs := saved.Clone()
			for _, k := range saved.Keys() {
				if hidden[k] {
					specs.Set(k, "")
				}
			}
			it.Set("thong_so", specs)
		}
		out[i] = it
	}
	return out
}

// specsBlank: ẩn mã, thông tin chính hoặc thông số thiết kế của dòng thì thông số sản phẩm cũng ẩn (từ thông số suy ra được các ô đó).
func specsBlank(blank []string) bool {
	return slices.ContainsFunc(blank, func(k string) bool { return k == "maSP" || k == "moTa" || k == "kichThuoc" })
}

// blankItem: bản sao dòng hàng với các ô blank (SnapshotRule.Blank) để trống; không ô nào -> chính it.
func blankItem(it *omap.Map, blank []string) *omap.Map {
	if len(blank) == 0 {
		return it
	}
	out := it.Clone()
	for _, c := range sentCols {
		if c.item != "" && slices.Contains(blank, c.item) {
			out.Set(c.col, "")
		}
	}
	if slices.Contains(blank, "soLuong") {
		out.Set("so_luong", nil).Set("so_luong_ncc", nil)
	}
	if specsBlank(blank) {
		out.Set("thong_so", omap.New())
	}
	return out
}
