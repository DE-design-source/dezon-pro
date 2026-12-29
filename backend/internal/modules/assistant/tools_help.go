package assistant

// qsHelp: hướng dẫn thao tác từng tab QS (chữ cố định viết theo nút / bước có thật trên giao diện, không đọc dữ liệu).
// Công cụ chung (gửi ở mọi tab); vẫn kiểm quyền xem tab được hỏi để không chỉ cách dùng tab người hỏi không được mở.

import (
	"context"
	"strings"

	"qspro-backend/internal/platform/gemini"
	"qspro-backend/internal/shared/omap"
)

// helpTab: hướng dẫn 1 tab.
type helpTab struct {
	moTa string   // tab dùng để làm gì
	buoc []string // các việc hay làm: "Việc: bước"
	luuY []string // lưu ý (quyền, chỗ khác liên quan)
}

// helpOrder: tab có hướng dẫn, theo thứ tự trên thanh QS.
var helpOrder = []string{"dash", "boc", "guibaogia", "chiphi", "export", "muahang", "duan", "sanpham", "import"}

var helpTabs = map[string]helpTab{
	"dash": {
		moTa: "Xem nhanh doanh thu, vốn, lợi nhuận, biên của các dự án và danh sách dự án.",
		buoc: []string{
			"Lọc theo thời gian: nhập Từ / Đến ở Bộ lọc, bấm Bỏ lọc để xem tất cả.",
			"Tạo dự án: bấm Tạo dự án mới, điền Tên dự án (bắt buộc), khách hàng, trạng thái rồi bấm Tạo dự án.",
			"Mở 1 dự án: bấm Mở bóc tách ở dòng dự án (mở bản nháp mới nhất ở Bóc tách).",
			"Bản nháp: Thêm bản nháp, Nhân bản bản nháp hoặc Mở bản nháp này ở Bóc tách.",
			"Giao nhân sự phụ trách: bấm ô Nhân sự phụ trách ở dòng dự án.",
			"Xem Giá trị theo nhóm để biết hạng mục / nhà cung cấp chiếm nhiều tiền.",
		},
		luuY: []string{"Số vốn, lợi nhuận, biên có thể bị ẩn theo quyền."},
	},
	"boc": {
		moTa: "Bóc tách khối lượng: lập bảng sản phẩm / công tác theo phòng, hạng mục cho dự án đang mở.",
		buoc: []string{
			"Chọn dự án ở băng dự án phía trên trước.",
			"Thêm sản phẩm: chọn hạng mục ở cây danh mục bên trái, tìm sản phẩm rồi bấm Thêm vào bóc tách (combo: nhập Số bộ combo cần thêm).",
			"Thêm tầng / phòng: bấm Thêm tầng / phòng; Chèn dòng bên dưới, Nhân bản dòng đang chọn, Xoá dòng đang chọn trên thanh công cụ.",
			"Sửa số lượng, ghi chú: gõ thẳng vào ô; Hoàn tác Ctrl+Z, Làm lại Ctrl+Y, Lịch sử thao tác để quay về trước.",
			"Tìm & thay trong bảng: Ctrl+F; Lọc / sắp xếp cột ở đầu cột; Chọn cột hiển thị, Hiện / ẩn các cột giá.",
			"Đổi kiểu bảng: Bảng tính hoặc Bảng thường (máy nhớ); Thu phóng bảng, Đóng băng cột STT / Phòng / Tên.",
			"Nhập dòng từ file CSV, In bảng: nút trên thanh công cụ.",
		},
		luuY: []string{"Giá NCC, chiết khấu, giá đại lý, lợi nhuận có thể bị ẩn theo quyền.", "Công tác Phần thô lấy từ thư viện công tác (Tải lại thư viện công tác để lấy đơn giá mới)."},
	},
	"guibaogia": {
		moTa: "Gửi các dòng đã bóc tách cho nhà cung cấp để xin giá, theo dõi và so sánh báo giá nhận về.",
		buoc: []string{
			"Gửi yêu cầu: ở cột Dự án đã bóc tách, bấm Gửi yêu cầu trên thẻ dự án (hoặc kéo thẻ sang bảng), chọn dòng, chọn nhà cung cấp, nhập lời nhắn và hạn báo giá rồi bấm Gửi.",
			"Theo dõi: thẻ nằm ở cột Đã gửi, Đã báo giá, Đã chọn hoặc Từ chối; đổi kiểu xem Kanban hoặc Danh sách.",
			"Xem báo giá: bấm vào thẻ để xem từng dòng, đơn giá và so sánh các nhà cung cấp cùng lần gửi.",
			"Chọn hoặc từ chối báo giá: kéo thẻ sang cột Đã chọn hoặc Từ chối rồi xác nhận.",
		},
		luuY: []string{"Nhà cung cấp trả lời bằng tài khoản công ty của họ ở trang Báo giá.", "Giá nhà cung cấp báo có thể bị ẩn theo quyền."},
	},
	"chiphi": {
		moTa: "Tổng hợp chi phí dự án: vốn, giá bán, chiết khấu báo giá, lợi nhuận, biên, VAT, tổng.",
		buoc: []string{
			"Xem các ô tổng ở Tổng quan chi phí (bấm để thu gọn / mở).",
			"Lọc theo hạng mục: Chọn hạng mục, hoặc Tất cả hạng mục; Xoá lọc để bỏ.",
			"Gom các dòng và cộng tổng từng nhóm: nút gom nhóm trên thanh công cụ.",
			"Đặt lợi nhuận: Biên mục tiêu… hoặc Chọn nhanh % (Khác… để nhập % riêng); Thuế VAT (%) ở ô VAT.",
			"So tổng tiền các bản nháp của dự án: nút so sánh bản nháp.",
			"Xuất Excel: nút Xuất Excel.",
		},
		luuY: []string{"Vốn, lợi nhuận, biên bị ẩn nếu bạn không có quyền xem giá vốn.", "Sửa dòng thì bấm Mở Bóc tách."},
	},
	"export": {
		moTa: "Lập tờ bìa báo giá / đề xuất giá của dự án và xuất PDF, Excel.",
		buoc: []string{
			"Lấy lại số từ bóc tách: cập nhật tiền các mục theo bảng bóc tách mới nhất.",
			"Sửa tờ bìa: Thêm mục lớn, Thêm mục nhỏ, Sửa / Xoá mục; Thêm đợt cho các đợt thanh toán; Thêm cột ký.",
			"Lưu tờ bìa để giữ thay đổi; Lưu làm mặc định hoặc Sửa mẫu chung để dùng cho dự án khác.",
			"Xem trước & Xuất rồi chọn PDF / In hoặc Excel.",
			"So sánh: xem lại các lần báo giá trước.",
		},
		luuY: []string{"Phần nội bộ (lợi nhuận, biên) chỉ hiện khi có quyền xem giá vốn."},
	},
	"muahang": {
		moTa: "Mua hàng của dự án: chia theo nhà cung cấp, gửi đơn, đề xuất chiết khấu và thanh toán.",
		buoc: []string{
			"Chọn hạng mục (hoặc Tất cả hạng mục) để xem hàng cần mua theo từng nhà cung cấp.",
			"Đặt hàng: chọn Ngày cần đặt hàng, % VAT, rồi bấm Gửi mua hàng NCC này (gửi thẻ Lark).",
			"Thêm hàng: Chọn sản phẩm có sẵn hoặc Vật tư ngoài danh mục.",
			"Đề xuất chiết khấu: Đề xuất % cho tất cả dòng rồi Gửi yêu cầu chiết khấu đề xuất.",
			"Thanh toán: Thêm đợt rồi Gửi đề xuất thanh toán.",
			"Theo dõi: Đơn đã gửi (cột Lark là kết quả gửi thẻ), Tải lại trạng thái đơn, Xem chi tiết phiếu.",
		},
		luuY: []string{"Duyệt / Từ chối phiếu chỉ dành cho người có quyền duyệt.", "Đơn giá có thể bị ẩn theo quyền.", "Excel: xuất danh sách mua hàng."},
	},
	"duan": {
		moTa: "Thông tin dự án: khách hàng, tiến độ, ảnh theo phòng, tài liệu, bản nháp, nhà cung cấp.",
		buoc: []string{
			"Sửa thông tin dự án rồi bấm Lưu thông tin dự án.",
			"Ảnh: Thêm ảnh vào phòng; tài liệu: tải file lên, Mở / tải file, Xoá file.",
			"Bản nháp: Thêm bản nháp, Đổi tên, Xoá bản nháp; Mở dự án ở Bóc tách để thêm sản phẩm.",
			"Sang tab Xuất báo giá để lập báo giá.",
			"Danh sách dự án: Nhập dự án để thêm 1 dự án; Xuất Excel danh sách.",
		},
		luuY: []string{"Mã dự án tự tạo khi nhập, không sửa được."},
	},
	"sanpham": {
		moTa: "Danh mục sản phẩm của công ty: tìm, lọc, xem chi tiết, sửa, duyệt.",
		buoc: []string{
			"Chọn hạng mục ở cây bên trái (Tất cả hạng mục để xem cả danh mục); Bộ lọc để lọc theo thương hiệu, nhà cung cấp...",
			"Sắp xếp / ẩn cột; Lưu các cột đang bật thành bộ mới, Bộ mặc định của tôi tự áp khi đăng nhập.",
			"Bấm 1 dòng để xem chi tiết, ảnh, tài liệu, combo, biến thể.",
			"Sửa: Cập nhật sản phẩm; Lưu thay đổi rồi đánh dấu Đã duyệt (người có quyền duyệt).",
			"Sản phẩm yêu thích: Lưu vào danh sách yêu thích để lọc nhanh ở Bóc tách.",
		},
		luuY: []string{"Sản phẩm kho chung của Dezon chỉ xem, không sửa được.", "Giá bán lẻ, chiết khấu, giá đại lý có thể bị ẩn theo quyền."},
	},
	"import": {
		moTa: "Nhập sản phẩm / công tác mới vào danh mục.",
		buoc: []string{
			"Chọn ngành hàng (thiết bị vệ sinh, sơn, đèn, điện lạnh, gạch...).",
			"Nhập tay: điền thông tin rồi Thêm sản phẩm; công tác Phần thô: Thêm công tác (luôn nằm ở 3.1 Phần thô).",
			"Nhập nhiều: Tải file mẫu theo ngành / hạng mục, điền dữ liệu rồi Nhập hàng loạt từ file.",
			"Xem Lịch sử nhập và biểu đồ số sản phẩm nhập theo thời gian.",
		},
		luuY: []string{"Sản phẩm mới ở trạng thái Chưa duyệt cho tới khi người có quyền duyệt ở Danh sách sản phẩm."},
	},
}

func init() {
	keys := append([]string{}, helpOrder...)
	register(toolSpec{Name: "qsHelp",
		Desc: "Hướng dẫn thao tác 1 tab QS (nút bấm, các bước): Bảng điều khiển, Bóc tách, Yêu cầu báo giá, Chi phí, Xuất báo giá, Mua hàng, Dự án, Danh sách sản phẩm, Nhập dữ liệu. " +
			"Dùng khi người dùng hỏi cách làm / ở đâu / bấm nút nào, hoặc nhờ sửa dữ liệu (Dezbot không sửa được, chỉ hướng dẫn).",
		Params: obj(nil, map[string]*gemini.Schema{
			"tab": {Type: gemini.TypeString, Description: "Tab cần hướng dẫn; trống = tab đang mở", Format: "enum", Enum: keys}}),
		Run: func(ctx context.Context, t *turn, args map[string]any) (any, error) {
			return helpRun(ctx, t, args)
		}})
}

func helpRun(ctx context.Context, t *turn, args map[string]any) (any, error) {
	tab := helpKey(argStr(args, "tab"))
	if tab == "" {
		tab = helpKey(t.tab)
	}
	h, ok := helpTabs[tab]
	if !ok {
		// không rõ tab: liệt kê các tab người hỏi xem được để model hỏi lại
		list := []any{}
		for _, k := range helpOrder {
			can, err := canTab(ctx, t, k)
			if err != nil {
				return nil, err
			}
			if can {
				list = append(list, tabLabels[k])
			}
		}
		return omap.Of("error", "Chưa rõ tab cần hướng dẫn", "coHuongDan", list), nil
	}
	can, err := canTab(ctx, t, tab)
	if err != nil {
		return nil, err
	}
	if !can {
		return errRes("Bạn không có quyền xem tab " + tabLabels[tab]), nil
	}
	buoc := make([]any, len(h.buoc))
	for i, b := range h.buoc {
		buoc[i] = b
	}
	luuY := make([]any, len(h.luuY))
	for i, b := range h.luuY {
		luuY[i] = b
	}
	return omap.Of("tab", tab, "tenTab", tabLabels[tab], "moTa", h.moTa, "buoc", buoc, "luuY", luuY), nil
}

// helpKey: khoá tab từ khoá ("boc") hoặc tên hiện trên giao diện ("Bóc tách"); dsduan -> duan. Không khớp -> "".
func helpKey(s string) string {
	s = strings.TrimSpace(s)
	if s == "dsduan" {
		return "duan"
	}
	if _, ok := helpTabs[s]; ok {
		return s
	}
	for _, k := range helpOrder {
		if strings.EqualFold(s, tabLabels[k]) {
			return k
		}
	}
	return ""
}
