package projects

import (
	"context"

	"qspro-backend/internal/shared/actor"
	"qspro-backend/internal/shared/omap"
)

// Bootstrap theo quyền xem (N21): chỉ trang /qs (và phần QS trong Cài đặt, store.js boot()) gọi bootstrap. Người không xem được tab
// QS nào cần dữ liệu thì nhận mảng rỗng (giữ đủ khoá, đúng thứ tự), không đọc danh mục / dự án / dòng. Tài khoản chưa phân quyền
// theo N21: Can tính theo quyền cũ (perms) như mọi chỗ khác. Super luôn được; chưa nối Access / không có người xem = không kiểm.

// bootProjTabs: tab QS dùng danh sách dự án + dòng bóc tách (băng dự án, Bảng điều khiển, thêm SP vào dự án ở Danh sách sản phẩm,
// ghi vào dự án ở Nhập dữ liệu, dự án đã bóc tách ở Gửi yêu cầu báo giá, Danh sách dự án / Đơn vị thiết kế). Nhà cung cấp (dsncc) không đọc dự án trong store.
var bootProjTabs = []string{"dash", "boc", "guibaogia", "chiphi", "export", "muahang", "duan", "sanpham", "import", "dsduan", "dsntk"}

// bootProdTabs: tab QS dùng danh mục sản phẩm của store (Gửi yêu cầu báo giá: xem trước cột thông số). Danh sách dự án, Đơn vị thiết kế, Nhà cung cấp không đọc danh mục.
var bootProdTabs = []string{"dash", "boc", "guibaogia", "chiphi", "export", "muahang", "duan", "sanpham", "import"}

// bootSee: a xem được dự án + dòng (proj) / danh mục sản phẩm (prod) qua bootstrap. Lỗi đọc quyền trả nguyên (không trả rỗng giả).
func (s *Service) bootSee(ctx context.Context, a *actor.Actor) (proj, prod bool, err error) {
	if s.access == nil || a == nil || a.IsSuper() {
		return true, true, nil
	}
	seen := map[string]bool{}
	can := func(tabs []string) (bool, error) {
		for _, t := range tabs {
			ok, done := seen[t]
			if !done {
				if ok, err = s.access.Can(ctx, a, "qs", t, "view"); err != nil {
					return false, err
				}
				seen[t] = ok
			}
			if ok {
				return true, nil
			}
		}
		return false, nil
	}
	if proj, err = can(bootProjTabs); err != nil {
		return false, false, err
	}
	if prod, err = can(bootProdTabs); err != nil {
		return false, false, err
	}
	return proj, prod, nil
}

// emptyBoot: kết quả bootstrap rỗng, cùng khoá và thứ tự khoá với Bootstrap.
func emptyBoot() *omap.Map {
	return omap.Of("projects", []any{}, "products", []any{}, "lines", []any{},
		"catSheets", getCatalogSheetsFrom([]any{}), "sheetCols", []any{})
}

// bootCut: bỏ phần a không được xem khỏi out (đặt lại giá trị, giữ vị trí khoá).
func bootCut(out *omap.Map, proj, prod bool) *omap.Map {
	if !proj {
		out.Set("projects", []any{}).Set("lines", []any{})
	}
	if !prod {
		out.Set("products", []any{}).Set("catSheets", getCatalogSheetsFrom([]any{}))
	}
	return out
}
