# Chỗ chưa rõ: chi phí Marketing

Ghi ngày 2026-12-25. Đây là các điểm đã chọn tạm để làm tiếp. Muốn đổi thì tìm mã, đọc cột "Đổi thì phải sửa".
Khi code gặp chỗ phải đoán thêm: thêm dòng mới, không đổi số mã cũ. Chốt rồi thì ghi ngày và người chốt vào cột cuối, không xoá dòng.

Công đổi: **thấp** = một chỗ, không đụng dữ liệu · **vừa** = vài chỗ hoặc thêm cột · **cao** = đổi cấu trúc dữ liệu, số cũ có thể đổi.

R3, R7, R14, R16, R17, R20, R21 nói về phần nhập số: làm ở `marketing-nhan-su-thiet-lap`, đổi thì sửa cả spec bên đó.

## Đã hỏi, người dùng "ok" theo đề xuất

| Mã | Chỗ chưa rõ | Đang chọn | Đổi thì phải sửa | Công | Chốt |
|---|---|---|---|---|---|
| R1 | Có cần ngân sách, duyệt chi, nối Tài chính? | Để sau | Tính năng mới; trang Tài chính hiện toàn số mẫu nên phải làm thật trước | cao | ok 2026-12-25 |
| R2 | Ai xem được chi phí? | Quản trị + ô quyền riêng. Head Marketing được cấp ô này như demo, lead khác không tự có | Đổi ô quyền của từng tài khoản, không cần code. Muốn lead tự có: sửa chỗ kiểm quyền | thấp | ok 2026-12-25 |
| R3 | Lương nhập riêng hay lấy từ hồ sơ Nhân sự? | Nhập riêng theo tháng | Đổi nguồn lương, ghép tài khoản với hồ sơ. Hồ sơ chỉ giữ mức hiện tại; mức cũ chỉ có ở tháng đã duyệt bảng lương | cao | ok 2026-12-25 |
| R4 | Khoản phát sinh có cần duyệt? | Không, tính ngay | Thêm trạng thái, nút duyệt; quyết định các khoản đã ghi coi như duyệt hay chưa | vừa | ok 2026-12-25 |
| R5 | Tiền máy quay chia thế nào khi chưa có buổi quay? | Theo điểm video ngắn + dài | Hàm chia thiết bị quay. Có buổi quay thì quyết thêm: áp dụng từ tháng nào | thấp | ok 2026-12-25; cùng ngày người dùng bỏ tab Lịch và buổi quay nên giữ hẳn cách này |

## Tự chọn, đã nêu với người dùng

| Mã | Chỗ chưa rõ | Đang chọn | Đổi thì phải sửa | Công | Chốt |
|---|---|---|---|---|---|
| R6 | Đọc số ở tab Chi tiêu quảng cáo có được không? | Được, chỉ đọc | Không cho đọc thì phải có chỗ nhập ads riêng | cao | ok 2026-12-25 |
| R7 | Sửa lương một tháng ảnh hưởng tháng nào? | Từ tháng đó về sau (giao diện cũ: chỉ đúng tháng đó) | Cách tìm mức lương của một tháng | vừa | ok 2026-12-25 |
| R8 | Có tính việc cũ trên Lark? | Có, trừ buổi quay: nhập một lần ở `marketing-hieu-suat` lát 6 (trước đó chọn Không) | Không nhập nữa thì lương tháng 11, 12/2026 gần như dồn hết vào Chưa phân bổ | cao | đổi 2026-12-25 |

## Tự chọn khi viết spec, CHƯA hỏi

| Mã | Chỗ chưa rõ | Đang chọn | Đổi thì phải sửa | Công | Chốt |
|---|---|---|---|---|---|
| R9 | Người chỉ có ô Xem có thấy lương từng người? | Không, chỉ thấy bảng theo page. Team ít người vẫn có thể đoán ra | Quyền xem khối lương | thấp | |
| R10 | Quản trị phụ (subadmin) có tự có quyền? | Không, phải cấp (hiện đang thấy tab) | Chỗ kiểm quyền | thấp | |
| R11 | Ai thấy số tiền phát sinh trong popup việc? | Mọi người xem được việc | Máy chủ bỏ số tiền với người không có quyền | thấp | |
| R12 | Phát sinh tính vào ngày nào? | Ngày hoàn thành việc, chưa xong thì deadline (như bản cũ). Khoản có thể nhảy sang tháng khác khi việc xong | Dùng ngày ghi: máy chủ lưu sẵn ngày ghi nên chỉ đổi hàm chọn ngày | thấp | |
| R13 | Việc đã duyệt / đã đăng còn thêm, xoá phát sinh được? | Được | Thêm kiểm tra trạng thái việc | thấp | |
| R14 | Thiết bị khấu hao hết thì sao? | Vẫn tính tới khi xoá, vì chưa có ngày mua | Thêm ô ngày mua, tự dừng sau số năm. Có đổi giao diện | vừa | |
| R15 | Số tháng cũ có bị đổi khi duyệt việc muộn, sửa điểm danh? | Có, luôn tính lại; chưa có chốt kỳ | Thêm chốt kỳ, lưu bản chụp | cao | |
| R16 | Lương gồm bảo hiểm, thưởng, phụ cấp không? | Là con số người quản lý tự nhập, app không cộng thêm | Thêm cột từng khoản | vừa | |
| R17 | Thưởng nhân sự Ads tính theo công thức cũ? | Giữ: thưởng tại mốc + hệ số 1 x số lead vượt + hệ số 2 x bình phương; dưới mức tối thiểu thì lương cứng là 0 | Hàm tính lương Ads. **Chờ phòng Marketing: có mức trần không?** Tháng 11/2026 có 77 lead, thưởng ra 87,32 triệu | thấp | |
| R18 | Lương Head chia đôi 2 team dù khối lượng lệch? | Giữ như ghi chú trên tab | Hàm chia lương Head | thấp | |
| R19 | Việc nhiều người: mỗi người tính đủ điểm hay chia? | Mỗi người đủ điểm (như Hiệu suất) | Hàm chia lương; nên đổi cùng Hiệu suất | thấp | |
| R20 | Nhân sự không có tài khoản trong app? | Thêm bằng tên được và giao việc được như demo (`marketing-nhan-su-thiet-lap` lát 5), nên lương, giá job chia theo việc của họ | Cho nối tên với tài khoản | vừa | |
| R21 | Dữ liệu ban đầu của lương, thiết bị, phần mềm? | Trống, nhập tay theo số đang có trên máy của người lập demo (chỉ nằm trong trình duyệt đó). Danh sách trong code là số mặc định, không đưa vào | Nhập sẵn một lần cho công ty | thấp | |
| R22 | Mức lương mẫu trong `mktEngine.js` có phải lương thật? | Không, chỉ là số mẫu: không cần gỡ gấp, gỡ khi tab chuyển sang số thật (AC12) | - | thấp | số mẫu, người dùng 2026-12-25 |
| R23 | Ghép kênh quảng cáo, nguồn khách với page thế nào? | Danh sách tên cố định ở máy chủ, cạnh danh sách page, cộng tên cũ của kênh. Số lead một page có thể nhiều hơn báo cáo Hiệu quả kênh, vì báo cáo đó chỉ nhận đúng tên kênh | Sửa danh sách tên. Muốn lead tự ghép: thêm ô chọn, có đổi giao diện | thấp | |
| R24 | Page phụ trách của nhân sự Ads chưa chi đồng nào thì chia lương thế nào? | Chia đều các page phụ trách, như demo | Hàm chia lương Ads | thấp | theo demo 2026-12-25 |
| R25 | Ai xoá được khoản phát sinh? | Người ghi xoá khoản của mình, lead xoá mọi khoản. Demo: chỉ Head hoặc người tạo việc | Chỗ kiểm quyền xoá | thấp | ok 2026-12-25 |
| R26 | CTV không có tài khoản thì ai bấm giờ, nộp bài? | Lead nộp thay, không có giờ làm | Muốn CTV tự làm: tạo tài khoản cho họ | thấp | |

## Phải kiểm khi code

- Quyền kiểu cũ: `legacyStaff` (`access/grants.go`) cấp mọi tab của module, nên thêm ô "Chi phí" vào `catalog.json` là nhân viên cũ tự thấy. Phải chặn trong `legacyStaffLimit` và có test (ô này tạo ở `marketing-nhan-su-thiet-lap` lát 2).
- Công ty đã đặt trần quyền riêng: kiểm quản trị công ty có thấy ô mới ngay không, hay phải bật thêm ở trần.
- Số lead và điểm lấy cùng một chỗ với Hiệu suất, không viết bản thứ hai.
