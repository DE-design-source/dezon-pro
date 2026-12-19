package contracts

// CatalogCacheClearer - chủ: materials. Bỏ danh mục sản phẩm đang đệm (5 phút) của mọi công ty; companies gọi sau khi
// bật / tắt "dùng kho SP Dezon" (cong_ty.dung_sp_dezon) để công ty thấy (hoặc thôi thấy) kho chung ngay.
type CatalogCacheClearer interface {
	ClearCatalogCache()
}
