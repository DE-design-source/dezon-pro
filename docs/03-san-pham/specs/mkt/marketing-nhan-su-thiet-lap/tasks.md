# Các lát: Tab Nhân sự & thiết lập (Marketing) lưu ở máy chủ

| Lát | Người dùng làm được gì | AC | Cách demo | Rủi ro | Trạng thái |
|---|---|---|---|---|---|
| 1 | Head và quản trị mở tab, thấy đúng nhân sự của phòng; thêm người không có tài khoản; đổi vị trí, team, trạng thái | AC1 (nhân sự), AC2 (vào tab), AC3, AC4, AC5, AC7 (trạng thái), AC10, AC11, AC12 | Head là nhân viên thường mở được tab, đổi team của My, máy khác thấy; thêm CTV "Hoàng", máy khác thấy; tài khoản quyền kiểu cũ không thấy tab, gọi thẳng máy chủ bị 403; công ty khác không thấy | cao | xong (2026-12-26) |
| 2 | Head nhập lương, giá job theo tháng; người khác không thấy | AC1 (lương), AC2, AC4, AC6 (lương), AC7 (dừng lương), AC9, AC10, AC11, AC12 | Nhập đúng các ví dụ Tăng lương, Sửa tháng cũ, Đã nghỉ rồi so từng tháng; Head sửa được lương; người chỉ có ô của tab mở cùng tab: không có cột lương, dữ liệu máy chủ trả về cũng không có; quản trị chỉ được tick phòng khác bị 403; HR không đổi | cao | xong code (2026-12-26), chưa thử với dữ liệu thật |
| 3 | Head và quản trị khai thiết bị, phần mềm, giờ chuẩn | AC1 (thiết bị, phần mềm, giờ chuẩn), AC2 (sửa), AC4, AC6 (thiết bị, phần mềm), AC10, AC11 | Thêm 2 mic 3,75 triệu / 3 năm: 208.333 đ / tháng; xoá ở tháng 2 thì tháng 1 vẫn còn; hai người cùng sửa thì người sau được báo | thấp | Xong 2026-12-26 |
| 4 | Head đặt KPI và page phụ trách cho nhân sự Ads, xem tiền thưởng | AC1 (đủ), AC2, AC4, AC6 (KPI Ads), AC8, AC10, AC11, AC12 | Dựng 77, 40, 32, 28 khách của page phụ trách: ra đúng 4 kết quả ở ví dụ Thưởng Ads; số lead khớp tab Hiệu suất; người không phải Head không thấy khối này | vừa | Xong 2026-12-26 |
| 5 | Head giao việc cho CTV, kể cả người không có tài khoản, và nộp bài thay | AC13, AC4, AC10 | Giao 1 video cho "Hoàng", Head nộp link thay rồi duyệt: việc ghi tên Hoàng, không có giờ làm; nhân viên thường không nộp thay được (403); CTV của công ty khác không chọn được | vừa | Xong 2026-12-26 |

## Phụ thuộc giữa các lát

- Lát 1 làm trước tất cả. Lát 2, 3, 5 độc lập với nhau. Lát 5 sửa phần giao việc, nộp bài của `marketing-giao-viec`, không đổi bố cục popup. Lát 4 cần lát 2 (lương cứng) và `marketing-hieu-suat` lát 4 (đếm lead theo page).
- `marketing-hieu-suat` lát 3 và 5 cho Head sửa KPI, content ở tab này, nên cần lát 1 trước: hiện Head là nhân viên thường không mở được tab.
- `marketing-chi-phi` đọc lương, thiết bị, KPI Ads từ lát 2, 3, 4 và việc của CTV từ lát 5.

## Trong lúc chờ các lát sau

- Tab Chi phí vẫn đọc dữ liệu mẫu trong trình duyệt như cũ. Tab này tách khỏi dữ liệu đó, không xoá nó.
- Sau lát 2: lương đã lưu ở máy chủ. Khối thiết bị, phần mềm, KPI Ads vẫn là bản cũ trong trình duyệt; lương và khối KPI Ads chỉ hiện với Head (tài khoản quản trị).
- Khối nào chưa nối máy chủ thì bấm Lưu / Thêm vẫn chỉ lưu ở trình duyệt; ghi rõ trong báo cáo của lát.

## Phải kiểm khi code

- `legacyStaffLimit` (`access/grants.go`): chặn tab Nhân sự & thiết lập với quyền kiểu cũ, có test bị từ chối.
- Quyền lương chỉ của Head (tài khoản quản trị), không tạo ô mới.
- Số migration và mã trong `catalog.json`: xem file mới nhất lúc code, vì các việc Marketing khác có thể thêm trước.
- Lát 5: `marketing_task_members` đã cho `user_id` trống nhưng chỉ lưu tên. Phải nối được với đúng dòng nhân sự, không ghép theo tên (hai người trùng tên, đổi tên).
