# Spec: Lead Marketing giao việc cho thành viên

- Người yêu cầu: chưa ghi tên
- Trạng thái: người dùng xem 2026-12-25, chỉ yêu cầu giữ 3 tab (AC14); các điểm khác không có ý kiến nên coi như đồng ý

## Mục tiêu

Lead phòng Marketing giao việc, thành viên nhận, làm, nộp sản phẩm; lead duyệt hoặc trả lại.
Hiện mọi thao tác chỉ lưu trong trình duyệt từng máy nên lead giao việc thì thành viên không thấy.

## Ví dụ

| Tình huống | Đầu vào | Kết quả mong đợi |
|---|---|---|
| Giao việc | Lead tạo "Post tiến độ Villa A", giao cho My, deadline 28/12 | My đăng nhập ở máy khác thấy việc ở cột Cần làm, chuông có thông báo |
| Trả lại | My nộp ảnh; lead ghi "Sai logo" rồi bấm Trả lại sửa | Việc sang Cần sửa, My thấy lý do; nộp lại thành bản v2, bản v1 vẫn còn |
| Không phải lead | My gọi thẳng máy chủ để tạo hoặc duyệt việc | Bị từ chối, dữ liệu không đổi |
| Trùng thao tác | Hai lead mở cùng một việc chờ duyệt, một người duyệt, người kia bấm Trả lại sau | Người sau được báo việc đã thay đổi, trạng thái Đã duyệt giữ nguyên |

## Tiêu chí nghiệm thu

- AC1: Lead tạo việc với tên, page, loại, 1 người làm, deadline, lịch đăng (điền sẵn), mô tả (tuỳ chọn); thêm người làm ở popup chi tiết (đổi 2026-12-25 khi khôi phục giao diện). Người được giao thấy việc khi đăng nhập ở máy khác.
- AC2: Người làm và người viết content nhận thông báo chuông khi được giao; bấm vào thì mở đúng việc. Người thao tác không tự nhận thông báo của mình.
- AC3: Người không phải lead không thấy nút tạo, xoá, duyệt; gọi thẳng máy chủ thì bị từ chối (403). Sửa thông tin việc: chỉ lead (đổi 2026-12-25, code ở feature marketing-hieu-suat).
- AC4: Quản trị công ty bật / tắt được quyền lead cho từng tài khoản. Nhân viên phân quyền kiểu cũ có Marketing không tự thành lead.
- AC5: Người được giao bấm Bắt đầu thì việc sang Đang làm và tính giờ. Mỗi người chỉ có một việc đang chạy giờ: bắt đầu việc khác thì việc trước tự tạm dừng.
- AC6: Nộp duyệt cần ít nhất một file, link hoặc caption. Nộp xong: việc sang Chờ duyệt, mọi đồng hồ của việc dừng, các lead nhận thông báo.
- AC7: Lead duyệt kèm 1 đến 5 sao, hoặc trả lại với lý do bắt buộc. Trả lại thì việc sang Cần sửa; lần nộp sau là bản mới, các bản cũ vẫn xem được.
- AC8: Việc đã duyệt chỉ chuyển sang Đã đăng khi có link bài.
- AC9: Người xem được việc gửi được trao đổi; gõ @tên thì người đó nhận thông báo.
- AC10: Ai có quyền xem tab Nhiệm vụ thì xem được mọi việc của công ty mình; chỉ người được giao bấm giờ, nộp; sửa thông tin việc thì chỉ lead. Không ai thấy việc của công ty khác.
- AC11: Lead xoá việc thì hoàn tác được trong 10 giây. Mỗi việc có lịch sử ghi đúng tài khoản và thời điểm thao tác.
- AC12: Thao tác trên bản đã cũ bị báo và không ghi đè thay đổi của người khác.
- AC13: Tab Nhiệm vụ không còn dữ liệu mẫu. Công ty chưa có việc thì hiện trạng thái trống; tải lỗi thì hiện lỗi và nút Thử lại.
- AC14: Tab Hiệu suất, Chi phí, Nhân sự & thiết lập, Chi tiêu quảng cáo vẫn hiện và chạy đúng như trước, số liệu không đổi.

## Không làm trong lần này

- **KHÔNG ĐƯỢC đụng vào tab Chi tiêu quảng cáo** (người dùng dặn 2026-12-25): `AdsSpendTab.jsx`, `AdsLeadDash.jsx`, class `mk-ads*`, quyền `marketing/ads`.
- Lịch quay, chi phí phát sinh, lương, KPI, tính hiệu suất. Loại "Buổi quay" và khối "Chi phí phát sinh" chỉ hiện giao diện (xem `chi-co-giao-dien.md`).
- Đưa việc cũ từ Lark vào tab Nhiệm vụ.
- Gửi Lark / email, nhắc quá hạn, lấy reach và tương tác từ Meta.
- Hiện việc Marketing trong trang Lịch và trang Nhiệm vụ chung.

## Giả định

- Chọn được để giao: tài khoản đang hoạt động, cùng công ty, có phòng ban là Marketing / MKT.
- Quyền lead đặt trong bảng phân quyền sẵn có. Quản trị công ty luôn là lead.
- Lead được giao việc cho chính mình và tự duyệt.
- File dùng kho sẵn có, tối đa 300 MB; lớn hơn thì dán link. Ai có link file đều mở được, như file khác trong app.
- Danh sách page và loại việc lưu theo công ty, lead thêm được; công ty mới bắt đầu với danh sách page trống.
- Ô "Xem với vai trò" chỉ để lọc, thao tác luôn ghi tên người đang đăng nhập.
- Hiệu suất, Chi phí, Nhân sự & thiết lập tiếp tục đọc dữ liệu cũ trong trình duyệt, CHƯA tính việc thật ở tab Nhiệm vụ. Nối vào việc thật thuộc đợt sau.

## Đã hỏi và được trả lời

| Câu hỏi | Trả lời | Ai, ngày nào |
|---|---|---|
| Đợt này làm tới đâu? | Lịch quay, chi phí, lương, KPI để sau | Người dùng, 2026-12-25 |
| Có ẩn 3 tab Hiệu suất, Chi phí, Nhân sự & thiết lập? | Không, để bình thường | Người dùng, 2026-12-25 |
| Ai là lead? | Theo đề xuất, chưa xác nhận riêng: quản trị công ty chọn, nhiều người được, không cần là quản trị | |
| Giao cho ai, ai xem được? | Theo đề xuất, chưa xác nhận riêng: giao cho cả phòng, không chia team; cả phòng xem được | |
| Ai duyệt? | Theo đề xuất, chưa xác nhận riêng: việc nào cũng phải duyệt, lead nào cũng duyệt được, một người nộp thay nhóm | |
| Người viết content? | Theo đề xuất, chưa xác nhận riêng: lead chọn khi giao, bỏ trống được | |
| Ai được sửa việc? | "leader và nhân viên đều có thể edit task, không cần phân quyền"; sau đó đổi lại: "chỉ có lead mới được sửa task thôi" | Người dùng, 2026-12-25 |
| Đưa việc cũ từ Lark vào? | Theo đề xuất, chưa xác nhận riêng: không | |
| Ai làm 2/3 giao diện còn lại? | Theo đề xuất, chưa xác nhận riêng: tab Nhiệm vụ thuộc việc này | |
| Khối chưa có máy chủ thì hiện thế nào? | "giữ nguyên của commit kia đi, phần nào chỉ có giao diện thì note lại"; "đừng thay đổi giao diện của task popup nữa" (commit `e7ff98e`) | Người dùng, 2026-12-25 |
