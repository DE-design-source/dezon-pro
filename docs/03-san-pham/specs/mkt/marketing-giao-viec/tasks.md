# Các lát: Lead Marketing giao việc

| Lát | Người dùng làm được gì | AC | Cách demo | Rủi ro | Trạng thái |
|---|---|---|---|---|---|
| 1 | Quản trị chọn lead; lead tạo việc, người được giao thấy việc ở máy khác | AC1, AC3 (tạo), AC4, AC10, AC13, AC14 | Hai trình duyệt, hai tài khoản: lead tạo việc, thành viên tải lại thấy ở Cần làm; thành viên không có nút Tạo, gọi thẳng máy chủ bị 403; tài khoản công ty khác không thấy | cao | Xong 2026-12-25 (AC13 vá ở lát 2) |
| 2 | Người được giao bấm giờ, nộp file / link / caption để duyệt | AC5, AC6 (trừ thông báo), AC12 | Bắt đầu việc A rồi việc B: A tự tạm dừng; nộp B: sang Chờ duyệt, lead thấy sản phẩm | vừa | Xong 2026-12-25 |
| 2b | Ai xem được tab đều sửa được thông tin việc ngay trong popup | AC3 (sửa), AC12 | Nhân viên đổi tên, deadline, người làm; máy khác tải lại thấy; hai người cùng sửa thì người sau được báo | vừa | Xong 2026-12-25 |
| 3 | Lead duyệt hoặc trả lại; đánh dấu Đã đăng | AC3 (duyệt), AC7, AC8, AC12 | Trả lại có lý do, nộp bản v2, duyệt 5 sao, dán link; hai lead cùng thao tác thì người sau được báo | vừa | Xong 2026-12-25 |
| 4 | Nhận thông báo chuông và mở đúng việc | AC2, AC6 (thông báo) | Giao việc: chuông thành viên tăng, bấm vào mở đúng việc; nộp, duyệt, trả lại đều báo đúng người | thấp | chưa làm |
| 5 | Trao đổi trong việc, gọi @tên | AC9 | Gửi "@My xem lại logo": My nhận thông báo và thấy nội dung | thấp | chưa làm |
| 6 | Lead xoá, hoàn tác việc; xem lịch sử; thêm page, loại việc | AC3 (xoá), AC11, AC12 | Đổi deadline thấy trong lịch sử; xoá rồi hoàn tác; thêm page ở máy này, máy khác chọn được | thấp | chưa làm |

## Phụ thuộc giữa các lát

- Lát 1 làm trước tất cả: bảng dữ liệu, quyền lead, tách việc thật khỏi dữ liệu mẫu của ba tab còn lại.
- Lát 3 cần lát 2. Lát 5 cần lát 4 (thông báo khi gọi @tên). Lát 6 chỉ cần lát 1.
- Trước lát 6, chọn page và loại việc từ danh sách đang có sẵn trong giao diện.
- **Không đổi giao diện popup task** (người dùng dặn 2026-12-25). Giao diện đã khôi phục đủ như `e7ff98e`; phần chưa có máy chủ ghi ở `chi-co-giao-dien.md`.
- Lát nào làm xong khối nào thì nối máy chủ vào đúng khối đang hiện, rồi xoá dòng đó ở `chi-co-giao-dien.md`. Chưa có lát: Chi phí phát sinh, Buổi quay, reach / tương tác.
