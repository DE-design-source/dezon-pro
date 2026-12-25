# Spec: Tab Hiệu suất (Marketing) chạy bằng số thật

- Người yêu cầu: chưa ghi tên
- Trạng thái: đã duyệt ngày 2026-12-25 (người dùng: "ok"); sửa theo bản demo cùng ngày (người dùng: "ok, sửa 3 spec theo demo đi")
- Bản demo của phòng Marketing (chuẩn để đối chiếu, chỉ giao diện): https://claude.ai/artifact/WT4eD4JgwJr3hq3NumPMa5

## Mục tiêu

Lead Marketing xem ai làm được bao nhiêu, page nào đạt KPI, lead đến từ đâu. Nhân viên xem kết quả của mình.
Hiện tab đã có đủ giao diện (`MktPerfTab.jsx`) nhưng số lấy từ dữ liệu mẫu trong trình duyệt (Lark đến 17/12), chưa tính việc thật ở tab Nhiệm vụ.

## Ví dụ

Điểm: Post 1, Video ngắn 2, Video dài 16.

| Tình huống | Đầu vào | Kết quả mong đợi |
|---|---|---|
| Việc được tính | My nộp 1 post ngày 28/12, lead duyệt 5 sao ngày 02/01 | Tính vào 28/12: My có 1 post, 1 điểm, sao TB 5. Tháng 1 không có việc này |
| Chưa duyệt | My nộp video, lead chưa duyệt | Chưa có điểm, giờ làm vẫn tính |
| Bị trả lại | Hạn 28/12, nộp 27/12, bị trả, nộp lại 29/12, được duyệt | Tính vào 29/12, trễ hạn, không phải duyệt lần đầu |
| Lead dời hạn | Lead đổi hạn từ 28/12 thành 31/12, My nộp 30/12 | Tính đúng hạn theo hạn mới |
| Nhân viên sửa việc | My mở việc của mình, muốn đổi hạn hoặc đổi Post thành Video dài | Các ô thông tin bị khoá; gọi thẳng máy chủ bị từ chối (403), việc không đổi |
| Việc 2 người | Vũ và Minh cùng làm 1 video ngắn | Mỗi người 2 điểm; điểm cả phòng và KPI page chỉ tính 1 video |
| Nhân sự Ads xem | Nghĩa (vị trí Chạy ads) mở tab | Thấy 8 ô tổng quan, KPI page, số lead; bảng nhân sự trống; không có nút Sửa KPI |
| Tên kênh khác tên page | Khách có nguồn "HM Cons" hoặc "Facebook HM Cons" | Đều tính cho page HMcons |
| Đổi KPI | Tháng 1 lead sửa KPI post của Decox từ 15 thành 20 | Tháng 12 vẫn so với 15, từ tháng 1 so với 20 |

## Cách tính

Kỳ xem: các nút chọn kỳ như hiện nay, ngày theo giờ Việt Nam. **Việc hoàn thành** = việc Đã duyệt hoặc Đã đăng; ngày hoàn thành = ngày nộp của bản được duyệt.

**8 ô tổng quan** (cả phòng)

| Ô | Số chính | Dòng phụ |
|---|---|---|
| Post đã đăng | post có ngày đánh dấu Đã đăng trong kỳ | số post đang Đã duyệt, chờ đăng |
| Video đã đăng | như trên, video ngắn + dài | tách ngắn, dài |
| Reach cao nhất, Tổng reach | "—" | "chưa có số liệu" (sau này lấy tự động qua Meta API từ link bài) |
| Page nhiều lead nhất | số lead của page đứng đầu trong kỳ | tên page, % trên tổng lead từ page |
| Đăng đúng lịch | % bài đăng trong kỳ có ngày đăng thật không sau lịch đăng; bài không có lịch thì không xét | số bài có lịch trong kỳ, đã tới ngày mà chưa đăng |
| Buổi quay | "—" | "chưa có số liệu" |
| Duyệt lần đầu | % việc hoàn thành chưa bị trả lại lần nào | tổng điểm, điểm / ngày làm việc |

**Ai có trong bảng Theo nhân sự:** người có vị trí nhóm Content hoặc Media ở Nhân sự & thiết lập, và tài khoản phòng Marketing chưa được xếp vị trí.
Head, nhân sự Ads, CTV không có dòng; việc của họ vẫn tính vào ô tổng quan và KPI page. Trạng thái "thử việc", "đã nghỉ" lấy từ Nhân sự & thiết lập,
không suy từ tài khoản bị khoá; người nghỉ từ ngày đầu kỳ trở về trước thì không còn trong bảng.

**Bảng Theo nhân sự** (việc hoàn thành trong kỳ mà người đó là người làm hoặc người viết content; vừa làm vừa viết thì tính 1 lần)

- Post, Video ngắn, Video dài: số việc. Buổi quay: "—". Điểm: tổng điểm quy đổi. Điểm / ngày: chia số ngày làm việc của kỳ (thứ 2 đến thứ 7).
- Giờ làm: các lượt bấm giờ đã dừng, bắt đầu trong kỳ, kể cả việc chưa duyệt. Giờ / điểm: giờ làm chia điểm.
- Đúng hạn: % việc có ngày hoàn thành không sau deadline của việc. Duyệt lần đầu, Sao TB: trên việc của người đó.
- Mẫu số bằng 0 thì hiện "—", không hiện 0%.

**KPI theo page:** số việc hoàn thành trong kỳ / KPI tháng chia theo số ngày của kỳ, làm tròn, tối thiểu 1. Kỳ qua nhiều tháng thì cộng phần của từng tháng. KPI bằng 0: hiện như nay ("không KPI"). Buổi quay theo team: KPI vẫn hiện và sửa được, số đã làm là "—".

**Lead theo nguồn, theo tuần:** khách ở trang Kinh doanh theo ngày tạo và Nguồn khách hàng; "chốt" tính như báo cáo Hiệu quả kênh. Mỗi page có một danh sách tên kênh cố định ở máy chủ (gồm các cách ghi đang có: "HM Cons", "Facebook HM Cons"...), cộng tên cũ của kênh đã đổi tên.
Ads Google Website, Zalo, Hotline và nguồn không thuộc page nào thì đứng dòng riêng. Indust Design, MAS Architects chưa có kênh ở tab Chi tiêu quảng cáo:
phòng Marketing tự thêm kênh ở đó, trước lúc ấy hai page này không có lead.

## Quyền

| Ai | Bảng nhân sự | Ô tổng quan, KPI page | Lead (1 ô, 1 bảng) | Sửa việc, KPI, điểm, content theo team |
|---|---|---|---|---|
| Head / lead (ô Tạo của tab Nhiệm vụ), quản trị công ty, super đã chọn công ty | cả phòng | có | có, chỉ số lượng | có |
| Nhân sự Ads (vị trí Chạy ads, có ô Xem tab Nhiệm vụ) | trống | có | có, chỉ số lượng | không |
| Content, Media và người khác xem được tab Nhiệm vụ | chỉ dòng của mình | có | có, chỉ số lượng | không |
| Không xem được tab Nhiệm vụ | không thấy tab Hiệu suất | không | không | không |

"Quản trị công ty" là quản trị không bị đặt quyền riêng. Quản trị bị giới hạn thì theo đúng các ô đã tick. Ô "Xem với vai trò" không cho thêm quyền.

## Tiêu chí nghiệm thu

- AC1: Mọi số trên tab lấy từ máy chủ, đúng mục Cách tính và các ví dụ trên. Hai máy cùng quyền, cùng kỳ thấy số giống nhau. Không còn số mẫu trong trình duyệt.
- AC2: Lead duyệt một việc, mở lại tab thì điểm, số bài, sao của người làm và KPI page tăng đúng.
- AC3: Đúng bảng Quyền. Nhân viên gọi thẳng máy chủ cũng không nhận được số của người khác; sửa KPI thì bị từ chối (403), dữ liệu không đổi.
- AC4: Không ai thấy số, KPI, lead của công ty khác.
- AC5: Lead sửa KPI ở Hiệu suất hoặc ở Nhân sự & thiết lập đều vào cùng một bộ số, máy khác thấy. Điểm quy đổi sửa ở Nhân sự & thiết lập như hiện nay.
- AC6: Sửa KPI hoặc điểm có hiệu lực từ tháng đang sửa; số của các tháng trước không đổi.
- AC7: Hai lead cùng sửa KPI: người sau được báo và không ghi đè. Số âm, số lẻ (KPI), chữ: bị từ chối.
- AC8: Chỉ lead sửa được thông tin việc (tên, page, loại, người làm, người viết content, deadline, lịch đăng, mô tả), ở mọi trạng thái. Người khác thấy các ô này ở dạng chỉ đọc, gọi thẳng máy chủ bị từ chối (403), dữ liệu không đổi. Người được giao vẫn bấm giờ, nộp duyệt, đánh dấu Đã đăng như hiện nay.
- AC9: Lead chọn 1 người viết content cho mỗi team. Việc tạo sau đó tự gắn người này và người đó có điểm khi việc được duyệt; page Dezon thì lead vẫn đổi được người.
- AC10: Ai xem được tab Hiệu suất đều xem được số lead dù không có quyền Kinh doanh; máy chủ không trả tên, số điện thoại hay giá trị của khách.
- AC11: Đang tải, lỗi (có Thử lại), chưa có số trong kỳ hiện khác nhau; lỗi không hiện thành số 0.
- AC12: Bố cục tab giữ nguyên. Tab Chi phí và Chi tiêu quảng cáo hiện giống hệt trước khi sửa.
- AC13: Việc cũ từ Lark được nhập một lần: 361 việc (337 đã đăng, 24 đang làm), không gồm 16 buổi quay. Sau khi nhập, tab ra đúng số ở mục Số đối chiếu.
  Chạy lại không tạo việc trùng; gặp người chưa có trong Nhân sự & thiết lập thì dừng và báo tên, không nhập dở.

## Số đối chiếu với demo

Tính bằng code của demo, bỏ buổi quay, điểm Post 1 / Video ngắn 2 / Video dài 16. Chỉ tính việc từ Lark, chưa cộng việc tạo trên app.

| Kỳ | Việc hoàn thành | Post / Video ngắn / Video dài | Điểm cả phòng | Điểm từng người |
|---|---|---|---|---|
| 01/11 - 30/11/2026 | 213 | 140 / 72 / 1 | 300 | Phượng 118, Thảo 184, Thái 68, Vũ 89, My 51, Hồng Minh 20, Quỳnh 0, Đại 8 |
| 01/12 - 17/12/2026 | 119 | 66 / 52 / 1 | 186 | Phượng 80, Thảo 106, Thái 37, Vũ 58, My 26, Hồng Minh 4, Quỳnh 6 |

Demo đang mở hiện điểm cao hơn vì còn tính buổi quay (3 điểm / buổi), vd Hồng Minh tháng 12 là 22.

## Không làm trong lần này

- **Tab Chi phí** (người dùng, 2026-12-25: "chi phí để sau"): giữ nguyên code và số mẫu. Số bài, điểm ở đó sẽ không khớp Hiệu suất.
- **Không đụng tab Chi tiêu quảng cáo.** Chỉ đọc danh sách kênh, không sửa, không ghi.
- **Tab Lịch** (lịch đăng, lịch quay) và loại Buổi quay: người dùng bỏ ngày 2026-12-25. Chỗ hiện buổi quay giữ nguyên, để "—".
- Reach, tương tác: chỉ giữ chỗ, sau này lấy qua Meta API từ link bài.
- 16 buổi quay từ Lark; lương, thưởng, KPI nhân sự Ads, Giờ chuẩn; xuất Excel; nối với Hiệu suất & đào tạo của trang Chấm công.

## Giả định

- Người có việc hoàn thành hay giờ làm trong kỳ nhưng tài khoản đã khoá hoặc chuyển phòng vẫn có dòng ở kỳ đó.
- Việc cũ từ Lark: ngày hoàn thành, người làm, page, loại, lịch đăng lấy đúng như demo; người viết content gắn theo team như demo (Phượng cho BRANDS và Dezon,
  Thảo cho THẦU). 42 việc có giờ bắt đầu, kết thúc trên Lark thì giờ làm quy đổi như demo, việc khác để trống. Không có sao, link bài, số lần trả lại;
  "Duyệt lần đầu" của việc cũ tính là đạt, như demo.
- Ô "Xem với vai trò" chỉ lọc bảng nhân sự của người vốn xem được cả phòng, không thêm quyền.
- KPI và điểm ban đầu bằng số mặc định đang có trong giao diện. Sửa điểm vẫn lưu thêm bản trong trình duyệt như nay để tab Chi phí không đổi hành vi.
- Thêm một khối nhỏ "Content theo team" (2 ô chọn) ở Nhân sự & thiết lập. **Đây là chỗ duy nhất thêm giao diện mới.**
- Tự gắn content chỉ áp dụng cho việc tạo sau khi chọn; đổi page sang team khác thì đổi theo content của team mới.
- Câu ghi chú dưới bảng nhân sự sửa cho đúng cách tính mới (bỏ tên Phượng, Thảo; điểm lấy theo thiết lập).

## Đã hỏi và được trả lời

| Câu hỏi | Trả lời | Ai, ngày nào |
|---|---|---|
| Tab Chi phí có dùng chung điểm, KPI không? | "chi phí để sau" | Người dùng, 2026-12-25 |
| Số cũ từ Lark? | Nhập một lần, trừ buổi quay (thay đề xuất cũ là không nhập) | Người dùng, 2026-12-25 |
| Ai xem được gì? | Theo 3 vai trò trong demo: xem mục Quyền | Người dùng, 2026-12-25 |
| Điểm cho người viết content? | Theo đề xuất, chưa xác nhận riêng: lead chọn 1 người mỗi team, việc mới tự gắn | |
| KPI và điểm quy đổi? | Theo đề xuất, chưa xác nhận riêng: chung công ty, lead sửa, từ tháng đang sửa | |
| Số lead ai thấy? | Theo demo: ai xem được tab đều thấy, chỉ số lượng (thay đề xuất cũ: chỉ lead và quản trị) | Người dùng, 2026-12-25 |
| Có làm tab Lịch? | "bỏ phần lịch nhé" | Người dùng, 2026-12-25 |
| Ai được sửa thông tin việc? | "chỉ có lead mới được sửa task thôi" (thay quyết định cũ cùng ngày: ai xem được tab đều sửa được) | Người dùng, 2026-12-25 |
| Đúng hạn tính theo hạn nào? | Theo deadline của việc: chỉ lead sửa được nên không cần lưu hạn riêng | Suy ra từ câu trên |
| Reach, tương tác, buổi quay? | Theo đề xuất, chưa xác nhận riêng: hiện "—", làm sau | |

## Còn chờ

- **Người viết content có được sửa ô Mô tả không?** Demo cho sửa (ghi caption, kịch bản). Đang theo quyết định "chỉ lead sửa việc" (AC8).
- Nhân viên được tick ô Chi tiêu quảng cáo hiện không mở được tab đó: `Marketing.jsx` chặn thêm theo vai trò từ commit `e7ff98e`. Demo cho nhân sự Ads vào tab này.
  Ngoài phạm vi spec, chờ người dùng cho sửa.
