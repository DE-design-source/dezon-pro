# Marketing: đã triển khai gì, còn thiếu gì

Cập nhật: 2026-12-29 (buổi quay vào Hiệu suất và Chi phí; quét toàn bộ tab ngày 2026-12-28). "Đã triển khai" nghĩa là đã có code và lưu ở máy chủ, chưa nói tới việc đưa lên bản chạy thật.

Phạm vi quét: `frontend/src/pages/Marketing/`, `backend/internal/modules/marketing/` (57 file Go, 91 hàm test), `data/marketingData.js`, `backend/internal/modules/access/catalog.json`.
Năm tab hiện có: Nhiệm vụ, Hiệu suất, Chi tiêu quảng cáo, Chi phí, Nhân sự & thiết lập. Mã dự án: N69 (Nhiệm vụ), N70 (Hiệu suất), N71 (Chi phí), N72 (Nhân sự & thiết lập) ở `roadmap.md`.

## Tổng hợp phần chưa triển khai

| # | Phần chưa có | Tab / nơi thấy | Ghi chú |
| --- | --- | --- | --- |
| 1 | Reach, tương tác của bài | Nhiệm vụ, Hiệu suất | Chưa có chỗ nhập, chưa có cột lưu. Hai ô "Reach cao nhất", "Tổng reach" ở Hiệu suất để trống |
| 2 | ~~Buổi quay chưa vào Hiệu suất~~ | Hiệu suất | Đã làm 2026-12-29: buổi Đã quay xong tính số buổi, điểm, giờ làm, đúng hạn của từng người; ô tổng quan và KPI buổi theo team có số đã quay |
| 3 | ~~Điểm quy đổi của loại Buổi quay chưa lưu ở máy chủ~~ | Nhân sự & thiết lập, khối Hệ số quy đổi | Đã làm 2026-12-29: lưu ở máy chủ theo tháng như loại khác, mặc định 3 |
| 4 | Tab Lịch | Nhiệm vụ | Buổi quay chỉ hiện ở danh sách và bảng; chưa có lịch tháng / tuần |
| 5 | ~~Chia thiết bị quay theo buổi quay~~ | Chi phí | Đã làm 2026-12-29: khấu hao thiết bị dùng khi quay chia đều cho các buổi Đã quay xong đã chọn thiết bị, không có buổi nào thì ở Chưa phân bổ |
| 6 | Trợ lý Dezbot | Khung bên phải trang | Chỉ trả câu mẫu viết sẵn, nội dung không phải của Marketing (tiến độ dự án, chấm công, dòng tiền) |
| 7 | Tab tuỳ chỉnh do người dùng thêm | Hàng tab (chế độ chỉnh menu) | Chỉ là khung trống "chưa có nội dung"; tên tab và tab ẩn lưu ở trình duyệt, không theo tài khoản |
| 8 | Gửi ra ngoài ứng dụng | Thông báo | Module `marketing` chỉ có chuông trong ứng dụng, chưa có code gửi Lark hay email |
| 9 | Dữ liệu mẫu cũ trong trình duyệt | `lib/mktEngine.js`, `data/mktRealData.js` | Vẫn nạp việc, ads, lead mẫu vào `localStorage`; dùng nhân sự mẫu khi không tải được nhân sự thật |
| 10 | Mã không còn tab nào dùng (khoảng 1.300 dòng) | `components/`: `CampaignsTab`, `CampaignDetail`, `CampaignModal`, `CatalogTab`, `QuoteTab`, `QuoteBlock`, `QuoteDoc`, `MissionPanel`, `RewardsPanel`, `TasksTab`, `CreateTaskModal` | Bản cũ Chiến dịch / Báo giá / Danh mục; không file nào import. Chưa xoá, chờ duyệt |
| 11 | Danh mục phân quyền còn mục của tab đã bỏ | `catalog.json`, module `marketing` | Còn `campaigns`, `catalog`, `quote`; không có mục riêng cho Hiệu suất (dùng quyền xem Nhiệm vụ) và Chi phí (`MK_FREE_TABS`, máy chủ chỉ cho tài khoản quản trị). Chưa đổi vì sửa phân quyền phải hỏi trước |

Việc vận hành, chưa phải thiếu code:

- Chạy migration `0110` đến `0125` lên database đang dùng khi deploy (`0124`, `0125` mới nhất; `0125` chưa commit).
- Chạy lệnh nhập 361 việc Lark (`backend/cmd/marketing-import`) vào database đang dùng.
- Thử lương và tab Chi phí với dữ liệu thật.
- Phòng Marketing trả lời: thưởng Ads có mức trần không.

## Nhiệm vụ

**Đã triển khai**

- Head giao việc cho thành viên và CTV (kể cả người không có tài khoản); chỉ Head sửa thông tin việc.
- Bấm giờ (mỗi người một việc đang chạy), nộp file / link / caption; quản trị viên nộp được ở mọi việc.
- Chỉ tài khoản quản trị duyệt (1-5 sao), trả lại kèm lý do, kéo thẻ sang mọi cột; nhân viên kéo thẻ được tới Chờ duyệt. Dán link bài để sang Đã đăng.
- Bảng việc và chi tiết việc tự cập nhật mỗi 5 giây, các tài khoản thấy cùng một trạng thái.
- Chuông thông báo (được giao, nộp, duyệt, trả lại, xong content), bấm vào mở đúng việc.
- Trao đổi và gọi @tên, xoá / hoàn tác trong 10 giây, lịch sử hoạt động, thêm page và loại việc riêng của từng công ty.
- Chi phí phát sinh trong việc: người của việc, người giao việc hoặc Head ghi, không cần duyệt.
- Ô Người thực hiện (popup việc, hộp Tạo task) hiện người cùng team với page và team ALL trước, người team khác sau nút "+ N người team khác" (hộp Tạo task: nhóm "Người team khác"); page Dezon hiện tất cả (2026-12-29).
- Việc Chờ duyệt luôn hiện khối Sản phẩm gửi duyệt; chưa có bản nộp (kéo thẻ, bấm bước, nhập từ Lark) thì ghi "Chưa có sản phẩm nộp.", không có ô nộp (2026-12-29).
- Loại việc Buổi quay: giờ quay, địa điểm, thiết bị mang theo (thiết bị đánh dấu dùng khi quay ở Nhân sự & thiết lập); đi qua Sắp quay, Đang quay, Đã quay xong; người của việc, người giao hoặc Head hủy (có lý do) và khôi phục lịch quay. Nộp video được như việc khác: sang Chờ duyệt, Head duyệt có chấm sao (sang Đã quay xong) hoặc trả lại (Cần sửa); đã nộp thì không bấm Đã quay xong (2026-12-29). Không đăng bài. Hiện trong danh sách và bảng của tab Nhiệm vụ.

**Còn thiếu**

- Reach, tương tác của bài (đang có giao diện nhưng không lưu).
- Chưa có tab Lịch.

## Hiệu suất

**Đã triển khai**

- Số tính từ việc thật: Head xem cả phòng, nhân viên xem của mình.
- Head sửa KPI tháng và điểm quy đổi, áp dụng từ tháng đang sửa, cả công ty dùng chung.
- Số lead theo page và theo tuần, đếm từ khách ở Kinh doanh (ai xem được tab đều thấy, chỉ số lượng).
- Head chọn người viết content cho mỗi team, việc mới tự gắn.
- Lệnh nhập 361 việc cũ từ Lark (đã thử trên database thử).
- Buổi Đã quay xong tính như việc hoàn thành vào ngày bấm xong (buổi nộp video: ngày nộp bản được duyệt): cột Buổi quay, điểm (theo điểm quy đổi của tháng đó), giờ làm, Đúng hạn (so với Ngày quay), Duyệt lần đầu (đạt khi không có bản nộp bị trả lại), sao như việc khác. Ô Buổi quay đếm buổi đã quay và buổi hủy có Ngày quay trong kỳ; KPI buổi theo team đếm theo team của page.

**Còn thiếu**

- Reach: hai ô tổng quan để trống.
- Chưa chạy lệnh nhập Lark vào database đang dùng.

## Chi tiêu quảng cáo

Tab có từ trước, ngoài phạm vi N69 đến N72; bản quét này chỉ ghi nhận, không đụng tới.

- Chi tiêu theo ngày và kênh, lead theo kênh, nhập / xuất CSV, người phụ trách từng kênh.
- Lưu ở trình duyệt (`localStorage mk_ads_spend`) và đồng bộ lên máy chủ trong dữ liệu công ty `mkAds`, không có bảng riêng.

## Nhân sự & thiết lập

**Đã triển khai**

- Danh sách nhân sự, thêm người không có tài khoản, nối với tài khoản.
- Lương, giá job theo tháng (chỉ Head xem).
- Thiết bị, phần mềm theo tháng và giờ chuẩn.
- Điểm quy đổi theo loại việc (cả Buổi quay, mặc định 3) và giờ chuẩn lưu ở máy chủ.
- KPI theo page.
- KPI, page phụ trách và thưởng của nhân sự Ads theo số lead thật.
- Chọn người viết content theo team.

**Còn thiếu**

- Chưa thử lương với dữ liệu thật.
- Cần phòng Marketing trả lời: thưởng Ads có mức trần không.

## Chi phí

**Đã triển khai**

- Ghi khoản phát sinh ngay trong chi tiết việc.
- Tab Chi phí tính bằng số thật theo page và nguồn: nhân sự, thiết bị, phần mềm, phát sinh, ads; chỉ tài khoản quản trị xem.
- Lương chia theo ngày trong kỳ rồi theo điểm việc đã duyệt; Head chia đôi 2 team; nhân sự Ads (lương cứng, thưởng) chia theo chi tiêu ads.
- CTV trả theo job tự cộng vào Phát sinh theo giá job, ở tháng việc hoàn thành.
- Khoản phát sinh tính cho page của việc, vào tháng của việc: việc đã xong theo ngày hoàn thành, Chờ duyệt theo ngày nộp bản mới nhất, còn lại theo hạn, buổi quay theo Ngày quay (không theo ngày ghi khoản, từ 2026-12-29).
- Thiết bị dùng khi quay: khấu hao cả kỳ chia đều cho các buổi Đã quay xong có Ngày quay trong kỳ đã chọn thiết bị, tính cho page của buổi; không có buổi nào chọn thì ở Chưa phân bổ. Thiết bị khác, phần mềm, lương chia theo điểm page (gồm điểm buổi quay) (2026-12-29).
- Chi phí / lead, chi phí / post, video, podcast; phần chi phí theo điểm buổi quay dồn vào video và podcast của page (không có thì vào post); phần chưa chia được nằm ở dòng Chưa phân bổ.

**Còn thiếu**

- Chưa có ngân sách, duyệt chi, nối Tài chính, chốt kỳ (ngoài phạm vi N71).
- Chưa thử với lương thật.

## Trợ lý trong trang Marketing

**Còn thiếu**

- Khung trợ lý chỉ trả lời bằng câu mẫu viết sẵn, chưa nối dữ liệu thật.

## Mã và dữ liệu cũ cần dọn (cần duyệt trước khi xoá)

- Các file mồ côi ở mục 10 của bảng tổng hợp.
- Bản mẫu việc / ads / lead trong `data/mktRealData.js` và `applyReal` ở `lib/mktEngine.js`: chỉ còn `lark_import.go` đọc làm nguồn nhập một lần; nên bỏ khỏi trạng thái trình duyệt sau khi chạy lệnh nhập thật.
- Mục `campaigns`, `catalog`, `quote` trong `catalog.json` (xem mục 11).
