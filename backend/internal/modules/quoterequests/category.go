package quoterequests

import (
	"qspro-backend/internal/shared/jsval"
	"qspro-backend/internal/shared/omap"
)

// categoryNames: tên hạng mục theo mã cây, phải khớp TREE của giao diện (lib/tree.js, TestTenHangMucKhopCay kiểm).
var categoryNames = map[string]string{
	"1": "Tư vấn dự án", "1.1": "Tư vấn quản lý dự án", "2": "Tư vấn thiết kế", "2.1": "Tư vấn thiết kế kiến trúc", "2.2": "Tư vấn thiết kế nội thất",
	"2.3": "Tư vấn thiết kế kết cấu", "2.4": "Tư vấn thiết kế MEP", "3": "Xây dựng", "3.1": "Phần thô", "3.2": "Phần hoàn thiện cơ bản",
	"3.2.1": "Thạch cao", "3.2.2": "Sơn nước", "3.2.3": "Xây tô", "3.2.4": "Ốp lát", "3.2.5": "Thiết bị vệ sinh", "3.2.6": "Thiết bị điện",
	"3.2.6.1": "Thiết bị đèn", "3.2.6.2": "Công tắc - ổ cắm", "3.2.6.3": "CB - tủ điện", "3.2.7": "Điện lạnh", "3.2.8": "Cửa",
	"3.2.8.1": "Cửa ngoại thất", "3.2.8.2": "Cửa nội thất", "4": "Hoàn thiện nội thất", "4.1": "Nội thất liền tường", "4.2": "Nội thất rời",
	"4.3": "Rèm cửa", "4.4": "Đồ trang trí", "5": "Bảo dưỡng",
}

// typeOrCategory: ô Loại sản phẩm của dòng bên gửi để trống thì ghi tên hạng mục đã bóc (hạng mục tự tạo: mã chính là tên).
// Gọi trên bản đọc riêng cho bên nhận, chỉ khi cột Loại sản phẩm được gửi; không đưa mã hạng mục ra ngoài.
func typeOrCategory(it *omap.Map) string {
	if v := jsval.Str(it.Val("loai")); v != "" || isAdded(it) {
		return v
	}
	code := jsval.Str(it.Val("hang_muc"))
	return jsval.StrOr(categoryNames[code], code)
}
