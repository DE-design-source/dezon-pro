# Bản đồ review: Head Marketing giao việc (lát 1)

So từ `e7ff98e` đến `d94c7ad` (nhánh `feat/mktv3`): 31 file, +2223 / -1652 dòng. Chưa có mốc review trước đó nên lấy commit ngay trước lát này.

## Tóm tắt

Head Marketing tạo việc và giao cho người trong phòng; việc lưu trong database, ai xem được tab Nhiệm vụ của công ty đó đều thấy. Trước đây tab này chỉ là dữ liệu mẫu nằm trong trình duyệt. Lát này mới có tạo và xem, chưa có sửa, xoá, chuyển trạng thái.

## Sơ đồ luồng

### 1. Head tạo việc

![Head tạo việc](so-do-luong-tao.svg)

[Mở sơ đồ tạo việc cỡ lớn](so-do-luong-tao.html)

Máy chủ kiểm lại từ đầu mọi thứ giao diện đã kiểm. Ghi lỗi giữa chừng thì cả việc lẫn danh sách người đều không được lưu.

### 2. Mở tab Nhiệm vụ

![Mở tab Nhiệm vụ](so-do-luong-xem.svg)

[Mở sơ đồ xem việc cỡ lớn](so-do-luong-xem.html)

Khi quay lại cửa sổ, danh sách tự tải ngầm: lỗi mạng thì giữ dữ liệu đang xem, mất quyền (403) thì bỏ hẳn.

### 3. Ai là Head

Head là người có ô **Xem** và ô **Tạo** ở Marketing > Nhiệm vụ. Mọi trường hợp dưới đây còn bị giới hạn bởi quyền của công ty.

| Tài khoản | Xem việc | Tạo việc | Quyết định ở |
| --- | --- | --- | --- |
| Super, đã chọn công ty | có | có | `backend/internal/modules/marketing/service.go:56` |
| Quản trị công ty, không bị đặt quyền riêng | có | có | `backend/internal/modules/access/service.go:239` |
| Nhân viên, subadmin có dòng quyền riêng | theo ô Xem | theo ô Tạo | `backend/internal/modules/access/service.go:249` |
| Nhân viên, subadmin còn dùng quyền kiểu cũ, có Marketing | có | không | `backend/internal/modules/access/grants.go:607` |

## Sơ đồ dữ liệu

![Hai bảng mới](so-do-du-lieu.svg)

[Mở sơ đồ dữ liệu cỡ lớn](so-do-du-lieu.html)

Đường đỏ là xoá dây chuyền: xoá công ty mất việc, xoá việc mất danh sách người. Xoá tài khoản thì việc vẫn còn, tên đã lưu được giữ lại.

## Đọc từng dòng

| Vị trí | Đổi gì | Sai thì sao |
| --- | --- | --- |
| `backend/internal/modules/marketing/service.go:56-113` | Ai xem, ai là Head, đang ở công ty nào | Người không phải Head giao được việc, hoặc Head thật bị chặn |
| `backend/internal/modules/marketing/service.go:116-135` | Danh sách việc và cờ cho hiện nút Tạo | Lộ việc cho người không có quyền xem |
| `backend/internal/modules/marketing/service.go:176-193` | Danh sách người giao được, chỉ Head gọi được | Lộ danh sách tài khoản |
| `backend/internal/modules/marketing/service_create.go:117-181` | Tạo việc: kiểm quyền, kiểm từng người, ghi hai bảng chung một giao dịch | Giao cho người công ty khác, giả người tạo, hoặc việc không có ai làm |
| `backend/internal/modules/marketing/postgres.go:22-59` | Đọc ghi database. Các hàm này không tự ghi điều kiện công ty, dựa vào tầng dữ liệu tự lọc | Lộ việc hoặc tài khoản sang công ty khác |
| `backend/internal/platform/database/postgres.go:55` | Thêm hai bảng vào danh sách tự lọc theo công ty | Thiếu tên bảng là mọi công ty thấy việc của nhau |
| `backend/internal/platform/database/db-map.json:2051-2055` | Bảng người không có cột công ty, suy ra qua bảng việc | Như trên, với danh sách người làm |
| `backend/internal/modules/marketing/handler.go:37-56` | Ba đường API mới, đều bắt đăng nhập | API mở cho người chưa đăng nhập |
| `backend/internal/modules/access/grants.go:590-615` | Quyền kiểu cũ chỉ còn Xem ở Marketing > Nhiệm vụ | Mọi nhân viên cũ có Marketing tự thành Head, hoặc mất quyền ở tab khác |
| `frontend/src/pages/QS/components/admin/accessUtil.js:515-533` | Bản sao của luật trên ở hộp sửa quyền, phải khớp với Go | Quản trị mở hộp rồi bấm Lưu là vô tình cấp quyền Head |
| `infra/db/migrations/0110_marketing_tasks.sql:27-92` | Hai bảng mới, khoá ngoại, ràng buộc, index | Đã chạy rồi thì không sửa được file này, phải thêm migration khác |
| `backend/internal/modules/companies/model.go:16` | Thêm hai bảng vào thứ tự xoá công ty: bảng người trước, bảng việc sau | Xoá công ty bị lỗi hoặc sót dữ liệu |
| `frontend/src/pages/Marketing/Marketing.jsx:151-155` | Giao diện xác định công ty đang xem và khi nào được tải việc | Super đang xem công ty A lại thấy trạng thái của công ty B |
| **Chưa chắc:** `frontend/src/pages/Marketing/Marketing.jsx:153` | Nếu tải quyền lỗi thì điều kiện này không bao giờ đúng | Tab đứng ở "Đang tải việc…", không có nút Thử lại. Đã tái hiện; là chỗ hở của AC13 |
| **Chưa chắc:** `backend/internal/modules/access/service.go:973` (không đổi) | Hàm này từng tự ghi quyền suy từ kiểu cũ thành dòng riêng, lúc đó có cả ô Tạo | Tài khoản đã có dòng như vậy thành Head ngay. Phải đếm trong `access_grants` và `access_roles` trước khi đưa lên |
| **Chưa chắc:** `backend/internal/modules/marketing/model.go:89-103` | Giao được cho bất kỳ ai có phòng ban là Marketing / MKT, không xét họ có quyền xem tab | Người được giao không thấy việc của mình. Cần bạn chọn: cảnh báo Head, ẩn người đó, hay chấp nhận |
| **Chưa chắc:** `frontend/src/pages/Marketing/lib/useMktTasks.js:41-44` | Đổi công ty ở tab trình duyệt khác đúng lúc đang tạo việc | Kẹt "Đang tải" tới lần quay lại cửa sổ sau, không lộ dữ liệu |
| **Chưa chắc:** `backend/internal/modules/marketing/model.go:117-123` | Kiểm ngày nhưng vẫn nhận năm 0000 | Gọi thẳng API với năm 0000 thì nhận lỗi hệ thống thay vì câu báo rõ ràng |

## Đọc lướt

| File | Để ý |
| --- | --- |
| `backend/internal/modules/marketing/service_create.go:36` | Luật từng ô nhập và câu báo lỗi; tối đa 20 người |
| `backend/internal/modules/marketing/model.go:129` | Dữ liệu trả cho giao diện: tên lấy theo tài khoản hiện tại, đã xoá thì lấy tên lưu lúc giao |
| `frontend/src/pages/Marketing/components/MktModals.jsx:56` | Chặn gửi hai lần; lỗi thì giữ dữ liệu đang nhập; hỏi lại khi đóng dở |
| `frontend/src/pages/Marketing/lib/useMktTasks.js:13` | Bỏ kết quả về trễ khi đổi công ty |
| `frontend/src/pages/Marketing/components/MktTasksTab.jsx:17` | Đủ trạng thái: chưa chọn công ty, đang tải, lỗi, trống, có việc |
| `frontend/src/pages/Marketing/lib/taskModel.js:28` | Các danh sách "Việc của tôi", theo nhóm page; cách tính trễ hạn |
| `frontend/src/pages/Marketing/components/MktTaskDrawer.jsx` | Ngăn chi tiết giờ chỉ đọc, bỏ khoảng 800 dòng của bản mẫu |
| `frontend/src/pages/Marketing/Marketing.jsx:226` | Tạo xong thì mở đúng việc đó. Đã bỏ đồng hồ, chuông và nút hoàn tác của bản mẫu |

## Dùng thử

Chuẩn bị trên **database thử**, từ thư mục `backend/`: chạy `go run ./cmd/migrate --url=<database thử>`, rồi bật server với `DATABASE_URL` trỏ vào đó, `REPORT_JOB=0`, `LARK_JOB` trống, hai webhook giả. Chưa chạy migration thì tab sẽ báo lỗi. Người được giao phải có phòng ban là Marketing.

| Bước | Kết quả đúng |
| --- | --- |
| 1. Quản trị công ty tick **Xem** và **Tạo** ở Marketing > Nhiệm vụ cho một nhân viên | Người đó thấy nút **Tạo task** |
| 2. Người đó tạo việc, chọn người làm và deadline, bấm nút tạo hai lần thật nhanh | Chỉ có một việc, ở cột Cần làm, ngăn chi tiết mở ra |
| 3. Người được giao đăng nhập ở trình duyệt khác | Việc nằm trong "Việc của tôi", không có nút Tạo task |
| 4. Bỏ tick **Tạo** của Head, tải lại trang | Nút Tạo task mất, vẫn xem được việc |
| 5. Đăng nhập tài khoản của công ty khác | Không thấy việc vừa tạo |
| 6. Super chưa chọn công ty mở tab, sau đó chọn "Xem như công ty" | Lúc đầu nhắc chọn công ty, sau đó thấy việc của đúng công ty đó |
| 7. Tắt server rồi bấm tạo việc | Báo lỗi ngay trong hộp, dữ liệu đang nhập còn nguyên |

## Bỏ qua được

- Test: `backend/internal/modules/marketing/service_test.go`, `backend/internal/modules/marketing/fake_test.go`, `backend/tests/integration/marketing_test.go`, `backend/internal/modules/access/service_test.go`, `backend/internal/modules/companies/service_test.go`.
- File sinh ra: `infra/db/schema.sql` (+310 dòng, theo migration).
- Chỉ xoá hàm của bản mẫu: `frontend/src/pages/Marketing/lib/mktEngine.js`, `frontend/src/pages/Marketing/components/MktCommon.jsx`.
- Tài liệu, CSS, nối module: `backend/docs/API.md`, `docs/03-san-pham/roadmap.md`, `frontend/src/pages/Marketing/mktDemo.css`, `backend/internal/server/routes.go`.

## Chưa kiểm chứng

- Migration 0110 chưa chạy trên `qspro_dev`, mới chạy trên database tạm.
- Toàn bộ test Go có database chưa chạy trọn lại sau lần sửa cuối, bị ngắt giữa chừng. Các gói bị ảnh hưởng (companies, access, marketing, database) đã đạt.
- Chưa thử tài khoản Mod và tài khoản gắn vai trò tự tạo.
- Super "Xem như công ty" đã thử bằng trình duyệt, chưa có test tự động ở tầng HTTP.
- Chưa có test cho trường hợp ghi danh sách người bị lỗi thì việc cũng bị huỷ.
- Chưa có test so luật quyền kiểu cũ giữa giao diện và máy chủ; mới so bằng mắt.
- Tài liệu database (`schema-hien-hanh.md`, `erd.md`, `data-dictionary.md`) chưa cập nhật hai bảng mới.
