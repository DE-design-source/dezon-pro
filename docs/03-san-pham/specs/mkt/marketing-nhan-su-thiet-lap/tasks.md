# Các lát: Tab Nhân sự & thiết lập (Marketing) lưu ở máy chủ

| Lát | Người dùng làm được gì | AC | Cách demo | Rủi ro | Trạng thái |
|---|---|---|---|---|---|
| 1 | Head, lead và quản trị mở tab, thấy đúng nhân sự của phòng; thêm người không có tài khoản; đổi vị trí, team, trạng thái | AC1 (nhân sự), AC2 (vào tab), AC3, AC4, AC5, AC7 (trạng thái), AC10, AC11, AC12 | Lead là nhân viên thường mở được tab, đổi team của My, máy khác thấy; thêm CTV "Hoàng", máy khác thấy; tài khoản quyền kiểu cũ không thấy tab, gọi thẳng máy chủ bị 403; công ty khác không thấy | cao | chưa làm |
| 2 | Người có quyền Chi phí nhập lương, giá job theo tháng; người khác không thấy | AC1 (lương), AC2, AC4, AC6 (lương), AC7 (dừng lương), AC9, AC10, AC11, AC12 | Nhập đúng các ví dụ Tăng lương, Sửa tháng cũ, Đã nghỉ rồi so từng tháng; Head (có ô Chi phí) sửa được lương; lead khác mở cùng tab: không có cột lương, dữ liệu máy chủ trả về cũng không có; quản trị chỉ được tick phòng khác bị 403; HR không đổi | cao | chưa làm |
| 3 | Lead và quản trị khai thiết bị, phần mềm, giờ chuẩn | AC1 (thiết bị, phần mềm, giờ chuẩn), AC2 (sửa), AC4, AC6 (thiết bị, phần mềm), AC10, AC11 | Thêm 2 mic 3,75 triệu / 3 năm: 208.333 đ / tháng; xoá ở tháng 2 thì tháng 1 vẫn còn; hai người cùng sửa thì người sau được báo | thấp | chưa làm |
| 4 | Người có quyền Chi phí đặt KPI và page phụ trách cho nhân sự Ads, xem tiền thưởng | AC1 (đủ), AC2, AC4, AC6 (KPI Ads), AC8, AC10, AC11, AC12 | Dựng 77, 40, 32, 28 khách của page phụ trách: ra đúng 4 kết quả ở ví dụ Thưởng Ads; số lead khớp tab Hiệu suất; lead không có ô Chi phí không thấy khối này | vừa | chưa làm |
| 5 | Lead giao việc cho CTV, kể cả người không có tài khoản, và nộp bài thay | AC13, AC4, AC10 | Giao 1 video cho "Hoàng", lead nộp link thay rồi duyệt: việc ghi tên Hoàng, không có giờ làm; nhân viên thường không nộp thay được (403); CTV của công ty khác không chọn được | vừa | chưa làm |

## Phụ thuộc giữa các lát

- Lát 1 làm trước tất cả. Lát 2, 3, 5 độc lập với nhau. Lát 5 sửa phần giao việc, nộp bài của `marketing-giao-viec`, không đổi bố cục popup. Lát 4 cần lát 2 (lương cứng) và `marketing-hieu-suat` lát 4 (đếm lead theo page).
- `marketing-hieu-suat` lát 3 và 5 cho lead sửa KPI, content ở tab này, nên cần lát 1 trước: hiện lead là nhân viên thường không mở được tab.
- `marketing-chi-phi` đọc lương, thiết bị, KPI Ads từ lát 2, 3, 4 và việc của CTV từ lát 5.

## Trong lúc chờ các lát sau

- Tab Chi phí vẫn đọc dữ liệu mẫu trong trình duyệt như cũ. Tab này tách khỏi dữ liệu đó, không xoá nó.
- Sau lát 1: cột lương để "—", chưa nhập được. Khối thiết bị, phần mềm, KPI Ads vẫn là bản cũ trong trình duyệt; riêng khối KPI Ads ẩn với lead ngay từ lát 1 vì có số tiền.
- Khối nào chưa nối máy chủ thì bấm Lưu / Thêm vẫn chỉ lưu ở trình duyệt; ghi rõ trong báo cáo của lát.

## Phải kiểm khi code

- `legacyStaffLimit` (`access/grants.go`): chặn cả tab Nhân sự & thiết lập lẫn ô Chi phí mới, có test bị từ chối.
- Công ty đã đặt trần quyền riêng: quản trị công ty có tự thấy ô Chi phí mới không, hay phải bật thêm ở trần.
- Ô Chi phí tạo ở lát 2; lát 1 của `marketing-chi-phi` dùng lại, không tạo lần hai. Từ lát 2 đến khi tab Chi phí chạy số thật, ô này chỉ mở lương.
- Số migration và mã trong `catalog.json`: xem file mới nhất lúc code, vì các việc Marketing khác có thể thêm trước.
- Lát 5: `marketing_task_members` đã cho `user_id` trống nhưng chỉ lưu tên. Phải nối được với đúng dòng nhân sự, không ghép theo tên (hai người trùng tên, đổi tên).
