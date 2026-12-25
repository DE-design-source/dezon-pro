# Spec: Tab Nhân sự & thiết lập (Marketing) lưu ở máy chủ

- Người yêu cầu: chưa ghi tên
- Trạng thái: đã duyệt ngày 2026-12-25 (người dùng: "ok"); sửa theo bản demo cùng ngày (người dùng: "ok, sửa 3 spec theo demo đi")
- Bản demo của phòng Marketing (chuẩn để đối chiếu, chỉ giao diện): https://claude.ai/artifact/WT4eD4JgwJr3hq3NumPMa5

## Mục tiêu

Head Marketing và quản trị khai nhân sự, lương, KPI Ads, thiết bị, phần mềm một lần, cả phòng dùng chung.
Hiện tab đã có đủ giao diện (`MktStaffTab.jsx`) nhưng chỉ lưu trong trình duyệt từng máy, dùng nhân sự và lương mẫu.

## Ranh giới với các việc khác

| Phần | Làm ở |
|---|---|
| Danh sách nhân sự, lương, giá job, KPI nhân sự Ads, giờ chuẩn, thiết bị, phần mềm, quyền vào tab, giao việc cho CTV | **việc này** |
| KPI theo page, buổi quay theo team, điểm quy đổi, content theo team | `marketing-hieu-suat` lát 3, 5 |
| Chia tiền cho page, khoản phát sinh, bảng Chi phí | `marketing-chi-phi`, đọc số từ việc này |

## Ví dụ

| Tình huống | Đầu vào | Kết quả mong đợi |
|---|---|---|
| Tăng lương | My 9 triệu từ tháng 12, tháng 2 sửa thành 10 triệu | Tháng 12, 1 là 9 triệu; tháng 2, 3 là 10 triệu |
| Sửa tháng cũ | Sau đó sửa tháng 1 thành 9,5 triệu | Tháng 1 là 9,5 triệu; tháng 2 vẫn 10 triệu |
| Head mở tab | Tài khoản có ô Tạo của Nhiệm vụ và ô Chi phí (Xem, Sửa) | Thấy và sửa được mọi khối, gồm lương và KPI Ads |
| Lead khác mở tab | Lead không có ô Chi phí | Thấy nhân sự, thiết bị, phần mềm; không có cột lương, dòng tổng lương, khối KPI Ads |
| Cộng tác viên | Thêm "Hoàng", CTV, 300.000 đ / job | Có trong danh sách, không tính vào tổng lương; lead giao việc cho Hoàng được, lead nộp bài thay |
| Đã nghỉ | Đại nghỉ từ 01/12 | Tháng 12 ghi "Đã nghỉ", không tính vào tổng; tháng 11 vẫn có lương; tài khoản không bị khoá |
| Thưởng Ads | Lương cứng 5 triệu, tối thiểu 30, mốc 35, thưởng mốc 5 triệu, lũy tiến từ 35, hệ số 700.000 và 30.000 | 40 lead: 5 + 9,25 triệu. 77 lead: 5 + 87,32 triệu. 32 lead: 5 + 0. 28 lead: 0 + 0 |
| Khấu hao | 2 mic, 3,75 triệu / cái, 3 năm | 208.333 đ / tháng |

## Quyền

"Ô Chi phí" là ô quyền mới của tab Chi phí, dùng chung với `marketing-chi-phi`. Không tạo thêm ô riêng cho lương.

| Ai | Nhân sự, giờ chuẩn, thiết bị, phần mềm | Lương, giá job, tổng lương, KPI Ads |
|---|---|---|
| Quản trị công ty, super đã chọn công ty | xem, sửa | xem, sửa |
| Head Marketing: được cấp cả Xem và Sửa ở ô Chi phí | xem, sửa | xem, sửa |
| Lead khác (ô Tạo của tab Nhiệm vụ, không có ô Chi phí) | xem, sửa | không, cột và khối biến mất hẳn |
| Có ô Xem / Sửa của tab Nhân sự & thiết lập | xem / sửa | không |
| Người khác, gồm nhân sự Ads, Content, Media, quản trị phụ chưa được cấp và tài khoản phân quyền kiểu cũ | không thấy tab | không |

"Quản trị công ty" là quản trị không bị đặt quyền riêng. Quản trị bị giới hạn (vd trưởng phòng khác) thì theo đúng các ô đã tick, không tự thấy lương Marketing.
Vị trí "Head Marketing" chọn ở bảng Nhân sự chỉ dùng để chia lương, không cho quyền.

## Tiêu chí nghiệm thu

- AC1: Mọi thay đổi trên tab còn nguyên khi mở ở máy khác. Không còn nhân sự, lương, thiết bị, phần mềm mẫu trên tab.
- AC2: Đúng bảng Quyền, kể cả khi gọi thẳng máy chủ: dữ liệu trả về cho người không có quyền không chứa lương, giá job, tham số KPI Ads; sửa thì bị từ chối (403), dữ liệu không đổi.
- AC3: Tài khoản phân quyền kiểu cũ có Marketing, và quản trị bị giới hạn không được tick Marketing, không xem, không sửa được tab, kể cả khi gọi thẳng máy chủ.
- AC4: Không ai thấy hay sửa được dữ liệu của công ty khác.
- AC5: Tài khoản đang hoạt động thuộc phòng Marketing tự có trong danh sách. Người không có tài khoản thì thêm bằng tên.
- AC6: Lương, giá job, KPI Ads, thiết bị, phần mềm có hiệu lực từ tháng đang chọn cho tới lần đổi kế tiếp; các tháng trước không đổi.
- AC7: Trạng thái Thử việc / Đã nghỉ và ngày kèm theo lưu được. Đã nghỉ thì dừng tính lương đúng như ví dụ, không khoá tài khoản.
- AC8: Chọn được page phụ trách cho từng nhân sự Ads. Số lead là khách ở trang Kinh doanh trong tháng của các page đó, đếm giống tab Hiệu suất; tiền thưởng đúng ví dụ.
- AC9: Lương bị che mỗi lần mở tab, bấm Hiện lương mới thấy. Máy chủ ghi lại ai đổi lương, của ai, lúc nào; số tiền không nằm trong nhật ký chung.
- AC10: Hai người cùng sửa một mục: người sau được báo và không ghi đè. Số âm, chữ, tên trống bị từ chối kèm câu báo rõ.
- AC11: Đang tải, lỗi (có Thử lại), chưa có dữ liệu hiện khác nhau; lỗi không hiện thành số 0.
- AC12: Sửa ở đây không làm đổi hồ sơ và bảng lương ở trang Nhân sự (HR). Tab Chi tiêu quảng cáo không đổi code, dữ liệu, quyền.
- AC13: Ô Người thực hiện có thêm CTV, có tài khoản hay không. CTV không có tài khoản: lead nộp bài thay, không có bấm giờ; việc được duyệt thì tính vào số job của họ.
  CTV đã nghỉ không còn trong ô chọn, việc cũ vẫn giữ tên.

## Thay đổi giao diện (đã duyệt)

Ngoài các chỗ này, bố cục và câu chữ giữ nguyên.

1. KPI Ads: thêm dòng "Page phụ trách"; chữ "(tháng này)" đổi thành tháng đang chọn.
2. Nhân sự: ô Vị trí và Team của từng dòng thành ô chọn, như ở dòng Thêm, có thêm "Head Marketing". Hiện Team chỉ là chữ nên không xếp team được cho tài khoản thật, và không biết ai là nhân sự Ads.
3. Bảng phân quyền: thêm ô Chi phí; ô "Cơ cấu phòng ban" của Marketing đổi nhãn thành "Nhân sự & thiết lập" cho đúng tên tab.

## Không làm trong lần này

- Tab Chi phí chạy số mới. Trong lúc chờ, sửa ở đây không làm đổi số ở tab Chi phí.
- Lấy lương từ HR hoặc ghi sang HR; bảo hiểm, thuế, phiếu lương, xuất Excel.
- Tự gắn tên thêm tay với tài khoản tạo sau này. Nối thiết bị với danh sách của IT (bên đó không có giá).
- Đưa danh sách mặc định trong code vào dữ liệu thật; nút xuất / nhập dữ liệu từ bản demo.
- Tab Lịch, buổi quay (người dùng bỏ ngày 2026-12-25). Dòng Buổi quay ở Hệ số quy đổi và KPI theo team giữ như giao diện cũ.

## Giả định

- Lương là con số người quản lý tự nhập, app không cộng thêm khoản nào.
- Thiết bị hết số năm khấu hao vẫn tính tới khi xoá, vì chưa có ngày mua. Xoá thiết bị, phần mềm có hiệu lực từ tháng đang chọn.
- Nhân sự không có nút xoá, như giao diện cũ: thêm nhầm thì đánh dấu Đã nghỉ.
- Tài khoản bị khoá hoặc chuyển phòng vẫn hiện ở các tháng đã có lương, từ tháng sau đó không tính.
- Giờ chuẩn là một bộ số chung, không theo tháng; chỉ lưu, chưa dùng để tính gì.
- Bắt đầu trống, rồi nhập tay theo số đang có trên máy của người lập demo, gồm lương tháng 11, 12/2026. Các số đó chỉ nằm trong trình duyệt trên máy ấy:
  **không xoá dữ liệu trình duyệt cho tới khi nhập xong**. Công ty khác cũng bắt đầu trống; tham số KPI Ads của người mới điền sẵn như giao diện cũ.

## Đã hỏi và được trả lời

Người dùng trả lời "ok" cho các đề xuất ngày 2026-12-25. Chưa rõ người giao việc đã xác nhận chưa.

| Câu hỏi | Trả lời |
|---|---|
| Ai xem, sửa lương? | Quản trị và người được cấp ô Chi phí. Head Marketing được cấp, như demo; lead khác vào tab, sửa phần khác, không thấy lương và thưởng Ads |
| Liên quan lương HR? | Tách riêng, chỉ để tính chi phí Marketing |
| Danh sách nhân sự lấy từ đâu? | Tài khoản phòng Marketing, cộng người thêm tay |
| Thưởng Ads tính theo page nào? | Thêm dòng Page phụ trách, khách đếm theo Kinh doanh, KPI theo tháng |
| Tab Chi phí chạy theo luôn? | Để sau |
| Dữ liệu đang hiện có đưa sang? | Bắt đầu trống, nhập tay theo số trên máy người lập demo (2026-12-25) |
| CTV không có tài khoản có được giao việc? | Có, như demo (đổi 2026-12-25) |
| Lead có sửa thiết bị, phần mềm? | Có |

## Còn chờ

- **Thưởng nhân sự Ads có mức trần không?** Chờ phòng Marketing. Công thức hiện tại cho 87,32 triệu ở 77 lead (số thật của Nghĩa tháng 11/2026).
- Tên và lương trong `mktEngine.js`: người dùng trả lời là số mẫu (2026-12-25), nên gỡ cùng lúc tab Chi phí chạy số thật (AC12 của `marketing-chi-phi`).
  Bản demo mở công khai cũng có họ tên và các mức lương này: nên nhờ chủ link tắt chia sẻ công khai.
