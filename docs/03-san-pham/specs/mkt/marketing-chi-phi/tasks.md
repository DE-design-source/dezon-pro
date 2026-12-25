# Các lát: Quản lý chi phí Marketing bằng số thật

"HS" = các lát của `marketing-hieu-suat`, "TL" = các lát của `marketing-nhan-su-thiet-lap`.

| Lát | Người dùng làm được gì | AC | Cách demo | Rủi ro | Trạng thái |
|---|---|---|---|---|---|
| 1 | Người trong việc ghi khoản phát sinh ngay trong popup việc | AC3 (phát sinh), AC6, AC8 (trừ cộng vào page), AC9, AC11 | My ghi "Thuê địa điểm" 1,5 triệu: lead ở máy khác thấy kèm tên My; người ngoài việc không ghi được; My không xoá được khoản của lead, lead xoá được khoản của My | thấp | chưa làm |
| 2 | Người có quyền xem chi phí nội bộ thật theo page: nhân sự, thiết bị, phần mềm, phát sinh | AC1 (trừ ads, lead), AC2, AC3 (xem), AC4, AC5, AC6, AC7 (trừ KPI Ads), AC8 (cộng vào page), AC10, AC11, AC13 | Dựng đúng các ví dụ trong spec (trừ ads), so từng số; cộng các page với Chưa phân bổ bằng tổng đầu vào; lead không có ô Chi phí, quản trị chỉ được tick phòng khác và tài khoản quyền kiểu cũ gọi thẳng máy chủ bị 403 | cao | chưa làm |
| 3 | Xem thêm tiền ads, chi phí / lead, lương và thưởng nhân sự Ads | AC1 (ads, lead), AC2, AC6, AC7 (KPI Ads), AC10, AC11, AC12 | Nhập 5 triệu cho kênh Facebook Decox: Ads của Decox là 5 triệu; đổi tên kênh vẫn đúng; tìm trong code không còn lương mẫu | vừa | chưa làm |

## Phụ thuộc giữa các lát

- Lát 1 làm được ngay, không cần gì khác.
- Lát 2 rủi ro nhất nhưng phải chờ: TL lát 1, 2, 3, 5 (nhân sự, lương và ô quyền Chi phí, thiết bị và phần mềm, việc của CTV) và HS lát 1, 2, 3 (việc hoàn thành, điểm).
- AC13 cần thêm HS lát 6 (việc cũ từ Lark).
- Lát 3 cần lát 2, TL lát 4 (KPI Ads) và HS lát 4 (số lead theo page).
- HS lát 5 (tự gắn người viết content) không bắt buộc, nhưng chưa có thì lương người viết content phần lớn nằm ở Chưa phân bổ.
- Thứ tự gợi ý: chi phí 1 -> TL 1 -> TL 2 -> TL 3 -> TL 5 -> HS 1 -> HS 2 -> HS 3 -> HS 6 -> chi phí 2 -> HS 4 -> TL 4 -> chi phí 3 -> HS 5.

## Trong lúc chờ

- Tới hết lát 1, tab Chi phí vẫn là số mẫu như nay, khoản phát sinh thật chưa hiện ở đó.
- Ở lát 2: cột Ads, lead, chi phí / lead để "—"; lương cứng nhân sự Ads nằm ở Chưa phân bổ, chưa gồm thưởng.

## Chỗ dễ sai

- Ô quyền Chi phí tạo ở TL lát 2, lát 2 ở đây dùng lại, không tạo lần hai.
- Gặp chỗ phải đoán thêm thì ghi tiếp vào `chua-ro.md`.
