# Spec: Quản lý chi phí Marketing bằng số thật

- Người yêu cầu: chưa ghi tên
- Trạng thái: đã duyệt ngày 2026-12-25 (người dùng: "duyệt"); sửa theo bản demo cùng ngày (người dùng: "ok, sửa 3 spec theo demo đi")
- Bản demo của phòng Marketing (chuẩn để đối chiếu, chỉ giao diện): https://claude.ai/artifact/WT4eD4JgwJr3hq3NumPMa5
- Chỗ chưa chắc và cách đổi: `chua-ro.md` (mã R1, R2...)

## Mục tiêu

Người quản lý biết mỗi page tốn bao nhiêu (nhân sự, thiết bị, phần mềm, phát sinh, ads), một lead và một bài tốn bao nhiêu.
Tab Chi phí đã có đủ giao diện (`MktCostTab.jsx`) nhưng chạy số mẫu trong trình duyệt; khoản phát sinh ở popup việc chưa lưu được.

## Ranh giới với các việc khác

| Phần | Làm ở |
|---|---|
| Chia tiền cho page, bảng Chi phí, khoản phát sinh | **việc này** |
| Nhập lương, giá job, KPI nhân sự Ads, thiết bị, phần mềm; giao việc cho CTV; tạo ô quyền Chi phí | `marketing-nhan-su-thiet-lap` (duyệt 2026-12-25), việc này chỉ đọc |
| Việc hoàn thành (gồm việc cũ từ Lark), điểm, số lead, ghép kênh với page | `marketing-hieu-suat`, việc này chỉ đọc |

## Ví dụ

Điểm: Post 1, Video ngắn 2, Video dài 16. Kỳ xem là cả tháng 1/2027 nếu không ghi khác.

| Tình huống | Đầu vào | Kết quả mong đợi |
|---|---|---|
| Chia lương | My lương 9 triệu, hoàn thành 3 post HMcons và 1 video ngắn Tín Nghĩa (5 điểm) | HMcons 5,4 triệu, Tín Nghĩa 3,6 triệu |
| Kỳ ngắn | Lương 9,3 triệu, xem 10 ngày của tháng 1 | Chỉ tính 3 triệu |
| Chưa xong việc nào | Vũ có lương, không có việc hoàn thành trong kỳ | Lương nằm ở dòng Chưa phân bổ, không biến mất |
| Tăng lương | Lương 9 triệu, tháng 2 sửa thành 10 triệu | Tháng 1 vẫn 9 triệu; tháng 2, 3 là 10 triệu |
| Máy quay | Khấu hao 2 triệu / tháng; Decox 2 video ngắn (4 điểm), Dezon 1 video dài (16 điểm) | Decox 0,4 triệu, Dezon 1,6 triệu |
| Phát sinh | My ghi "Thuê địa điểm" 1,5 triệu vào video của Decox | Phát sinh của Decox tăng 1,5 triệu, không cần duyệt |
| CTV | Hoàng, 300.000 đ / job, hoàn thành 3 video ngắn của Vua Thầu | Phát sinh của Vua Thầu tăng 900.000 đ |
| Post quy đổi | Chi phí nội bộ của HMcons 26 triệu, page có 20 điểm | Chi phí / post quy đổi là 1,3 triệu |
| Ads | Kênh Facebook Decox chi 5 triệu trong tháng | Ads của Decox là 5 triệu |

## Cách tính

"Việc hoàn thành", ngày hoàn thành, điểm, số lead: đúng như spec `marketing-hieu-suat`. Khoản theo tháng thì chia đều theo ngày của tháng.

| Khoản | Chia cho page |
|---|---|
| Lương nhân viên | theo điểm các việc người đó hoàn thành (làm hoặc viết content) |
| Lương Head | một nửa mỗi team, trong team chia theo điểm của page |
| Nhân sự Ads | lương cứng + thưởng theo lead (công thức đang có), chia theo tiền ads của các page phụ trách; các page đó chưa chi đồng nào thì chia đều, chưa chọn page thì vào Chưa phân bổ |
| CTV theo job | giá job x số việc hoàn thành, vào cột Phát sinh |
| Thiết bị quay | theo điểm video ngắn + video dài của page |
| Thiết bị khác, phần mềm | theo tổng điểm của page |
| Khoản phát sinh | vào page của việc; ngày tính = ngày hoàn thành, chưa hoàn thành thì deadline |
| Ads | theo kênh của page (bảng ghép kênh với page ở `marketing-hieu-suat`); Ads Google Website và kênh không thuộc page nào đứng dòng riêng. Zalo, Hotline chỉ có lead, không có chi phí |

- Không có gì để chia theo thì vào dòng **Chưa phân bổ**, đúng cột của khoản đó.
- Chi phí / post, video, podcast: chi phí nội bộ của page chia theo điểm.
- Cột **Chi phí / post quy đổi**: chi phí nội bộ của page chia tổng điểm của page. Mẫu số bằng 0 thì hiện "—".

## Quyền

| Ai | Bảng Chi phí | Khoản phát sinh trong việc |
|---|---|---|
| Quản trị công ty, super đã chọn công ty | xem | thêm, xoá mọi khoản |
| Head Marketing: được cấp ô Chi phí (Xem và Sửa) cùng ô Tạo của tab Nhiệm vụ | xem | thêm, xoá mọi khoản |
| Có ô Xem của tab Chi phí | xem | như vai trò trong việc |
| Lead khác, không có ô Chi phí | không thấy tab | thêm, xoá mọi khoản |
| Người trong việc | không thấy tab | thêm, xoá khoản của mình |
| Nhân sự Ads và người khác xem được tab Nhiệm vụ | không thấy tab | chỉ xem |

"Quản trị công ty" là quản trị không bị đặt quyền riêng. Quản trị bị giới hạn (vd trưởng phòng khác) thì theo đúng các ô đã tick, không tự thấy chi phí Marketing.
Vị trí "Head Marketing" ở Nhân sự & thiết lập không tự cho quyền; quyền nằm ở ô đã tick của tài khoản.

Quyền xem, sửa lương, thiết bị, phần mềm: theo spec `marketing-nhan-su-thiet-lap` (Head có ô Chi phí thấy và sửa được lương; lead khác sửa được thiết bị, phần mềm, không thấy lương).

## Tiêu chí nghiệm thu

- AC1: Mọi số trên tab Chi phí lấy từ máy chủ, đúng mục Cách tính và các ví dụ. Hai máy cùng quyền, cùng kỳ thấy số giống nhau.
- AC2: Tổng các page cộng Chưa phân bổ bằng tổng tiền đầu vào của kỳ (lệch làm tròn dưới 100 đ).
- AC3: Đúng bảng Quyền, kể cả khi gọi thẳng máy chủ: xem bị từ chối (403) và không lộ số, sửa bị từ chối và dữ liệu không đổi.
- AC4: Tài khoản phân quyền kiểu cũ có Marketing, lead, và quản trị bị giới hạn chưa được tick, KHÔNG tự có quyền Chi phí khi thêm ô quyền mới.
- AC5: Người chỉ có ô Xem không nhận được lương từng người trong dữ liệu máy chủ trả về.
- AC6: Không ai thấy chi phí, lương, khoản phát sinh của công ty khác.
- AC7: Chi phí của tháng nào dùng đúng lương, giá job, thiết bị, phần mềm, KPI Ads có hiệu lực ở tháng đó. (Phần nhập các số này đã chuyển sang `marketing-nhan-su-thiet-lap`.)
- AC8: Khoản phát sinh ghi trong popup việc còn nguyên khi mở ở máy khác, có tên người ghi, và cộng đúng vào page.
- AC9: Khoản phát sinh bằng 0, âm hoặc là chữ bị từ chối. Bấm Thêm nhanh hai lần không tạo hai khoản; xoá khoản người khác vừa xoá thì được báo.
- AC10: Đang tải, lỗi (có Thử lại), chưa có số trong kỳ hiện khác nhau; lỗi không hiện thành số 0.
- AC11: Bố cục tab Chi phí và popup việc giữ nguyên. Tab Chi tiêu quảng cáo không đổi code, dữ liệu, quyền.
- AC12: Tên và mức lương mẫu không còn trong code giao diện.
- AC13: Việc cũ từ Lark (sau khi nhập ở `marketing-hieu-suat` lát 6) được dùng để chia chi phí tháng 11, 12/2026, với lương đã nhập cho các tháng đó.

## Không làm trong lần này

- Ngân sách, duyệt chi, chứng từ đính kèm, nối trang Tài chính, xuất Excel, chốt kỳ.
- Nhập lương, thiết bị, phần mềm, KPI Ads (xem Ranh giới). Lấy lương từ hồ sơ Nhân sự.
- Tab Lịch, loại Buổi quay (người dùng bỏ ngày 2026-12-25). Demo chia khấu hao máy quay theo buổi quay đã chọn thiết bị; ở đây chia theo điểm video.
- Khoản phát sinh của việc cũ trên Lark: demo cũng không có, ai cần thì ghi thêm vào việc.
- Sửa bất cứ gì ở tab Chi tiêu quảng cáo; chỉ đọc số tiền theo ngày và tên kênh.

## Giả định

Các lựa chọn tự đặt, kèm cách đổi, ghi ở `chua-ro.md`. Khi code, mỗi quy tắc chia tiền nằm ở một hàm riêng phía máy chủ để đổi từng cái.

## Đã hỏi và được trả lời

Người dùng trả lời "ok" cho cả 5 đề xuất ngày 2026-12-25. Chưa rõ người giao việc đã xác nhận chưa.

| Câu hỏi | Trả lời |
|---|---|
| Quản lý chi phí gồm gì? | Tab hiện có chạy số thật + ghi khoản phát sinh; ngân sách, duyệt chi, Tài chính để sau |
| Ai xem, ai sửa? | Quản trị và người được cấp quyền Chi phí riêng. Head Marketing được cấp ô này, như demo; lead khác không tự có |
| Lương lấy từ đâu? | Nhập riêng theo tháng ở Nhân sự & thiết lập |
| Ai ghi phát sinh, có duyệt không? | Người trong việc và lead ghi, tính ngay; người ghi xoá khoản của mình, lead xoá mọi khoản |
| Tiền máy quay chia thế nào? | Theo điểm video; tab Lịch và buổi quay đã bỏ (2026-12-25) |
| Có tính việc cũ từ Lark? | Có, trừ buổi quay (đổi 2026-12-25) |
| Người ghi có tự xoá khoản phát sinh? | Có, chỉ khoản của mình. Khác demo (chỉ Head hoặc người tạo việc xoá), giữ để người ghi nhầm tự sửa |

## Còn chờ phòng Marketing

- **Thưởng nhân sự Ads có mức trần không?** Theo công thức trong demo, tháng 11/2026 Nghĩa có 77 lead: thưởng 87,32 triệu trên lương cứng 5 triệu. Đang giữ nguyên công thức.
