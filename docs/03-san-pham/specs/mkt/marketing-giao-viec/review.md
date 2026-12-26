# Bản đồ review: bấm giờ và nộp sản phẩm (lát 2)

So từ `d94c7ad` đến `05914a5` (nhánh `feat/mktv3`): 30 file, +2078 / -87 dòng. Chưa có mốc review nên lấy commit của lát 1.
Bản đồ lát 1: [mở bản đồ lát 1](review-lat-1.html).

## Tóm tắt

Người được giao bấm giờ làm và gửi file, link hoặc caption để duyệt; Head mở việc thì thấy các bản đã gửi. Mỗi người chỉ có một việc đang chạy giờ.
**Chưa có duyệt, trả lại và link bài đã đăng (lát 3)**, nên việc đã gửi sẽ đứng ở Chờ duyệt.

## Sơ đồ luồng

### 1. Bấm Bắt đầu làm

![Bấm Bắt đầu làm](so-do-gio-lam.svg)

[Mở sơ đồ bấm giờ cỡ lớn](so-do-gio-lam.html)

Tạm dừng đi cùng đường tới bước "Người của việc?", rồi đóng lượt giờ của chính người bấm. Đang chạy đúng việc này mà bấm lại thì không đổi gì.

### 2. Gửi duyệt sản phẩm

![Gửi duyệt sản phẩm](so-do-nop.svg)

[Mở sơ đồ gửi duyệt cỡ lớn](so-do-nop.html)

Quyền xem tab và việc có thuộc công ty hay không cũng được kiểm như sơ đồ 1. Bước dừng đồng hồ, ghi bản và đổi trạng thái chung một giao dịch: lỗi giữa chừng thì không ghi gì.

### 3. Ai làm được gì

| Người | Thấy giờ và bản nộp | Bấm giờ, gửi duyệt | Quyết định ở |
| --- | --- | --- | --- |
| Người làm, người viết content | có | có | `backend/internal/modules/marketing/service_work.go:29` |
| Head, quản trị, super không được giao việc | có | không | `backend/internal/modules/marketing/service_work.go:128` |
| Người khác xem được tab | có | không | `backend/internal/modules/marketing/service_work.go:128` |
| Công ty khác | không | không | `backend/internal/modules/marketing/service_work.go:120` |

## Sơ đồ dữ liệu

![Hai bảng mới](so-do-gio-ban-nop.svg)

[Mở sơ đồ dữ liệu cỡ lớn](so-do-gio-ban-nop.html)

Xoá việc thì giờ và bản nộp mất theo. Xoá tài khoản thì vẫn giữ, kèm tên đã lưu.

## Đọc từng dòng

| Vị trí | Đổi gì | Sai thì sao |
| --- | --- | --- |
| `backend/internal/modules/marketing/service_work.go:107-137` | Cổng chung của 3 thao tác: quyền xem, khoá việc, kiểm người của việc | Người ngoài việc hoặc công ty khác ghi được |
| `backend/internal/modules/marketing/service_work.go:151-182` | Bắt đầu giờ, tự đóng việc đang chạy | Một người có hai đồng hồ, giờ làm sai |
| `backend/internal/modules/marketing/postgres.go:89-99` | Hai lệnh **cố ý bỏ lọc công ty**, chỉ lọc theo tài khoản của chính người bấm | Dừng đồng hồ của người khác, kể cả ở công ty khác |
| `backend/internal/modules/marketing/postgres.go:76-82` | Bấm cùng lúc hai nơi: database chặn, trả 409 | Người dùng gặp lỗi hệ thống thay vì câu báo |
| `backend/internal/modules/marketing/postgres.go:107-114` | Đóng giờ theo việc; bỏ trống người là đóng của mọi người | Tạm dừng của mình lại dừng luôn đồng nghiệp |
| `backend/internal/modules/marketing/service_submit.go:61-109` | Kiểm từng file, link nhận vào | Lưu link độc hại, Head bấm vào |
| `backend/internal/modules/marketing/service_submit.go:113-146` | So số bản đang thấy, đóng giờ, ghi bản, sang Chờ duyệt | Hai bản trùng, hoặc đè bản của người khác |
| `infra/db/migrations/0111_marketing_task_work.sql:28-78` | Hai bảng mới, khoá ngoại, luật một người một đồng hồ | Đã chạy ở đâu thì phải sửa bằng migration khác |
| `backend/internal/platform/database/postgres.go:56` | Thêm hai bảng vào danh sách tự lọc theo công ty | Lộ giờ làm, sản phẩm sang công ty khác |
| `backend/internal/platform/database/db-map.json:2057-2090` | Hai bảng không có cột công ty, suy ra qua bảng việc | Như trên |
| `backend/internal/modules/companies/model.go:16` | Thêm hai bảng vào thứ tự xoá công ty, đứng trước bảng việc | Xoá công ty bị lỗi hoặc sót dữ liệu |
| `backend/internal/modules/marketing/handler.go:66-86` | Bốn đường API mới, đều sau lớp bắt đăng nhập | API mở cho người chưa đăng nhập |
| **Chưa chắc:** `backend/internal/modules/marketing/service_submit.go:93` | Chỉ kiểm đường dẫn file đúng dạng, không kiểm file có thật hay do ai tải lên | Gọi thẳng API có thể nộp file không tồn tại hoặc file của người khác nếu biết đường dẫn |
| **Chưa chắc:** `backend/internal/server/uploads.go:51` (không đổi) | File trong kho là công khai theo đường dẫn | Ai có link đều xem được sản phẩm chưa duyệt |
| **Chưa chắc:** `frontend/src/pages/Marketing/components/MktSubmit.jsx:63-67` | Bỏ file khỏi bản soạn chỉ bỏ ở màn hình | File đã tải vẫn nằm trên ổ đĩa máy chủ |
| **Chưa chắc:** `frontend/src/pages/Marketing/Marketing.jsx:372` | Mở việc khác bằng bàn phím khi đang soạn dở thì không hỏi lại | Mất bản soạn. Bạn đã bảo bỏ qua |

## Đọc lướt

| File | Để ý |
| --- | --- |
| `frontend/src/pages/Marketing/components/MktTaskDrawer.jsx:31` | Popup về bố cục cũ. Các ô bên phải đang khoá, khối của lát sau đang ẩn |
| `frontend/src/pages/Marketing/components/MktSubmit.jsx:99` | Dán chữ từ Excel thì vào ô chữ, dán ảnh chụp thì tải lên |
| `frontend/src/pages/Marketing/lib/useMktTask.js:35` | Lỗi thì tải lại việc, vẫn giữ nội dung đang soạn |
| `frontend/src/pages/Marketing/components/MktTimer.jsx` | Nút bấm giờ, bảng giờ, thanh "Đang làm" trên đầu tab |
| `frontend/src/pages/Marketing/components/MktTasksTab.jsx:19` | Vá lát 1: tải quyền lỗi thì báo và có nút Thử lại |
| `backend/internal/modules/marketing/service.go:136` | Danh sách việc trả thêm việc bạn đang bấm giờ |
| `infra/db/migrations/0111_marketing_task_work.sql:41` | Chú thích nhắc `RunningSessions`, tên đúng là `RunningOf`. Không ảnh hưởng chạy |

## Dùng thử

**Server cổng 3000 trên máy bạn đang chạy bản cũ và `qspro_dev` thiếu migration 0111**, nên hiện chưa thử được. Cần chạy migration rồi khởi động lại server, với `REPORT_JOB=0`, `LARK_JOB` trống và webhook giả.

| Bước | Kết quả đúng |
| --- | --- |
| 1. Head tạo hai việc A, B và giao cho một thành viên phòng Marketing | Thành viên thấy cả hai ở Cần làm |
| 2. Thành viên mở A, bấm **Bắt đầu làm** | A sang Đang làm, có thanh "Đang làm" trên đầu tab |
| 3. Mở B, bấm **Bắt đầu làm** | A tự dừng giờ, thanh chuyển sang B |
| 4. Ở B, thả một ảnh, dán một link, bấm **✓ Hoàn thành & gửi duyệt** thật nhanh hai lần | Chỉ có Bản v1, việc sang Chờ duyệt, đồng hồ dừng |
| 5. Head mở B | Thấy ảnh, link và giờ làm; không có nút bấm giờ hay ô gửi |
| 6. Hai người cùng soạn một việc, người thứ nhất gửi trước | Người thứ hai bị báo việc vừa đổi, nội dung đang soạn còn nguyên |
| 7. Đăng nhập công ty khác | Không thấy A, B |

## Bỏ qua được

- Test: `backend/internal/modules/marketing/service_work_test.go`, `backend/internal/modules/marketing/fake_test.go`, `backend/tests/integration/marketing_test.go`, `backend/internal/modules/companies/service_test.go`.
- File sinh ra: `infra/db/schema.sql` (+269 dòng, theo migration).
- Tách hàm lấy tên, không đổi kết quả: `backend/internal/modules/marketing/model.go`, `backend/internal/modules/marketing/service_create.go`.
- Tài liệu, CSS, icon: `backend/docs/API.md`, `docs/03-san-pham/roadmap.md`, `frontend/src/pages/Marketing/mktDemo.css`, `frontend/src/pages/Marketing/components/MktCommon.jsx`.

## Chưa kiểm chứng

- Migration 0111 mới chạy trên database tạm, chưa chạy trên `qspro_dev`.
- Phần sửa sau review (dán chữ, bố cục popup) chưa qua reviewer độc lập lần hai.
- Chưa có test tự động cho giao diện trong repo; đã thử bằng trình duyệt thật.
- Chưa thử video lớn gần giới hạn dung lượng và mạng chậm.
- Hook pre-commit không chạy vì file chưa có quyền thực thi; bộ kiểm tra đầy đủ đã chạy tay, đạt 10/10.
- Tài liệu database (`schema-hien-hanh.md`, `erd.md`, `data-dictionary.md`) chưa có hai bảng mới.
