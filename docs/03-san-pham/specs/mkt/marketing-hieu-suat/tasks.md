# Các lát: Tab Hiệu suất chạy bằng số thật

| Lát | Người dùng làm được gì | AC | Cách demo | Rủi ro | Trạng thái |
|---|---|---|---|---|---|
| 1 | Chỉ lead sửa được thông tin việc; nhân viên chỉ xem | AC8 | Hai tài khoản mở cùng một việc: lead đổi deadline được; My thấy ô bị khoá, vẫn bấm giờ và nộp được; My gọi thẳng máy chủ bị 403, việc không đổi | thấp | chưa làm |
| 2 | Lead xem hiệu suất cả phòng từ việc thật, nhân viên xem của mình | AC1 (trừ KPI đã sửa, lead), AC2, AC3 (xem), AC4, AC11, AC12 | Dựng đúng các ví dụ trong spec (duyệt, trả lại, 2 người làm, nộp cuối tháng duyệt đầu tháng), so từng số trên tab; My chỉ thấy dòng của mình; công ty khác không thấy | cao | chưa làm |
| 3 | Lead sửa KPI tháng và điểm quy đổi, cả công ty dùng chung | AC1 (KPI), AC3 (sửa), AC4, AC5, AC6, AC7, AC12 | Sửa KPI ở Hiệu suất, máy khác mở Nhân sự & thiết lập thấy số mới; xem lại tháng trước không đổi; hai lead cùng sửa thì người sau được báo | vừa | chưa làm |
| 4 | Mọi người xem được tab thấy số lead theo page và theo tuần | AC1 (lead), AC3 (lead), AC4, AC10, AC11, AC12 | Thêm khách ở Kinh doanh với nguồn là kênh của Decox: số lead của Decox tăng 1; khách nguồn "HM Cons" tính cho HMcons; đổi tên kênh vẫn đúng; My thấy số lead, dữ liệu trả về không có tên hay số điện thoại khách | vừa | chưa làm |
| 5 | Lead chọn người viết content cho mỗi team, việc mới tự gắn | AC9, AC4, AC12 | Chọn content cho Team THẦU, tạo post cho HMcons: popup hiện đúng người; duyệt xong người đó có điểm ở Hiệu suất | vừa | chưa làm |
| 6 | Cả phòng thấy việc cũ từ Lark ở tab Nhiệm vụ và Hiệu suất | AC13, AC4, AC12 | Nhập trên database thử: đủ 361 việc, số từng người đúng bảng Số đối chiếu; chạy lại không thêm việc nào; bỏ một người khỏi danh sách thì báo tên và không nhập gì | vừa | chưa làm |

## Phụ thuộc giữa các lát

- Lát 1 làm trước: điểm và tỉ lệ đúng hạn chỉ đáng tin khi nhân viên không tự sửa việc được.
- Lát 2 cần `marketing-nhan-su-thiet-lap` lát 1 (vị trí, trạng thái quyết định ai có trong bảng). Lát 3, 5 cũng cần lát đó để lead mở được tab Nhân sự & thiết lập.
- Lát 6 cần lát 2 và `marketing-nhan-su-thiet-lap` lát 1, 5 (người không có tài khoản, vd Hoàng, Đại, có việc). Ghi vào database thật chỉ khi người dùng bảo.
- Lát 3, 4 cần lát 2. Lát 5 nên sau lát 3 (cùng chỗ lưu thiết lập của phòng) và cần lát 2 để thấy điểm.
- Từ lát 2, tab không còn số mẫu. Trong lúc chờ:
  - KPI so với số mặc định, nút "Sửa KPI tháng" báo chưa lưu được cho tới lát 3.
  - Ô và bảng lead hiện "chưa có số liệu" cho tới lát 4.
- Độc lập với các lát 4, 5, 6 còn lại của `marketing-giao-viec`.
- Không lát nào sửa code tab Chi phí, Chi tiêu quảng cáo.
