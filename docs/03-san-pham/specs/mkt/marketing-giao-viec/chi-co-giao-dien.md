# Phần chỉ có giao diện (tab Nhiệm vụ, Marketing)

Ngày 2026-12-25 khôi phục giao diện như commit `e7ff98e` ("xong 1/3", DungNV02824). Các phần dưới hiện đúng chỗ cũ nhưng máy chủ chưa có.
Bấm vào thì báo "Phần này mới có giao diện, chưa lưu được", không ghi gì, chữ đang nhập còn nguyên. Code: `MktTaskExtras.jsx`, `MktModals.jsx`,
tìm `onSoon`. Nối máy chủ xong phần nào thì xoá dòng đó.

| Phần | Hiện khi | Làm thật ở |
|---|---|---|
| Reach, tương tác ở Kết quả bài | Việc Đã đăng; để "—" | Chưa có lát |
| Chuông | Luôn hiện; bấm ra "Chưa có thông báo." | Lát 4 |
| Xong phần content | Người viết content không phải người làm | Lát 4 |
| Trao đổi, gọi @tên | Mọi việc; chọn tên được, chưa gửi được | Lát 5 |
| Xóa task | Lead hoặc người tạo; có hộp xác nhận | Lát 6 |
| Lịch sử hoạt động | Mọi việc; mở ra "Chưa có lịch sử." | Lát 6 |
| Thêm page mới, Thêm loại mới | Popup Tạo task | Lát 6 |
| Chi phí phát sinh | Mọi việc | Chưa có lát |
| Loại "Buổi quay" | Ô Loại ở popup chi tiết | Chưa có lát |

## Câu chữ cũ giữ nguyên nhưng chưa đúng thực tế

- "Content của team được tự gắn vào task. Người thực hiện nhận thông báo ngay." (popup Tạo task): chưa tự gắn, chưa có thông báo.
- "tự gắn vào mọi task Team ..." (ô Content): máy chủ không tự gắn.
- "chưa gửi · ai trong task cũng thêm được" (ô soạn bản nộp): chỉ người soạn thấy tới khi nộp.

## Hệ quả cần biết

- **Chỉ page Dezon chọn được người viết content.** Page khác hiện chữ như bản cũ nên không còn chỗ chọn; máy chủ vẫn nhận trường này.
- Popup Tạo task chọn 1 người; thêm người ở popup chi tiết.

## Khác bản cũ

- Số giờ, người, bản nộp là dữ liệu thật; không còn nhân sự mẫu (Thái, Quỳnh...). Màu avatar tính theo tài khoản.
- Nút Tạo task, Duyệt, Trả lại theo quyền lead; ai xem được tab đều sửa được thông tin việc.
- Có thêm câu báo khi đang tải, lỗi, hoặc đóng khi còn phần chưa lưu.
- "Đã hoàn thành" đếm mọi việc đã xong, bản cũ chỉ đếm 30 ngày gần nhất.
- Không đưa về khối Buổi quay, Hủy / Đặt lịch quay: chưa có loại việc này ở máy chủ nên không bao giờ hiện ra.
