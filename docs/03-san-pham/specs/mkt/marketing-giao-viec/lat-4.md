# Lát 4: Nhận thông báo chuông và mở đúng việc

- AC liên quan: AC2, AC6 (thông báo), AC14

## B1. Requirement

### Hiện trạng (đã đọc code)

- App có sẵn bảng `notifications`, API `/notifications` và `contracts.Notifier`. Module `marketing` chưa dùng.
- Chuông ở header Marketing chỉ có giao diện, bấm ra "Chưa có thông báo.". Chuông trang khác (`NotifBell`, chuông QS) gặp loại lạ thì về `/qs` hoặc không làm gì.
- Nút "Xong phần content" hiện với người viết content không phải người làm, bấm báo "chưa lưu được".

### Ai nhận gì

| Sự kiện | Người nhận | Nội dung |
| --- | --- | --- |
| Tạo việc | người làm, người viết content | `<Tên> giao cho bạn "<việc>", hạn 30/12` |
| Sửa việc, thêm người | chỉ người vừa được thêm | như trên |
| Nộp duyệt | mọi Head của công ty | `<Tên> gửi duyệt "<việc>" (bản v2)` |
| Duyệt | người làm, người viết content | `<Tên> duyệt "<việc>" 5 sao` |
| Trả lại | người làm, người viết content | `<Tên> trả lại "<việc>": <lý do>` |
| Xong phần content | người làm | `<Tên> đã xong content cho "<việc>"` |

- Người thao tác không tự nhận. Mỗi người tối đa 1 thông báo cho một thao tác, dù giữ hai vai.
- Chỉ gửi cho tài khoản đang hoạt động, cùng công ty.
- Head = tài khoản có Xem và Tạo ở tab Nhiệm vụ, gồm quản trị công ty. Không gửi cho super.
- Thao tác bị từ chối hoặc lỗi thì không gửi. Gửi thông báo lỗi thì thao tác chính vẫn thành công, lỗi ghi log.

### Xong phần content

| Ai, khi nào | Kết quả |
| --- | --- |
| Người viết content không phải người làm, việc còn làm được, đã từng bấm giờ | dừng giờ của mình, báo người làm; trạng thái việc giữ nguyên |
| Chưa từng bấm giờ | 400 "Bấm giờ phần content trước" |
| Người khác | 403 |
| Việc đã gửi duyệt trở đi | 409 |

### Giao diện

- Chuông Marketing: số chưa đọc (hỏi lại mỗi 30 giây), 30 thông báo mới nhất, dòng chưa đọc có nền. Giữ nguyên nút và khung hiện có.
- Bấm thông báo việc: đánh dấu đã đọc, sang tab Nhiệm vụ, mở đúng việc với dữ liệu mới. Loại khác: đi như `NotifBell`.
- Bấm ở chuông trang khác hoặc chuông QS: tới `/marketing?task=<mã>`, mở việc rồi bỏ tham số.
- Việc không còn hoặc không xem được: báo "Không tìm thấy việc này, có thể đã bị xoá hoặc bạn không có quyền xem".
- Đang tải, lỗi, chưa có thông báo hiện khác nhau.

### Tiêu chí nghiệm thu của lát

1. Head giao việc: người làm và người viết content có thông báo ở máy khác, bấm vào mở đúng việc (AC2).
2. Người thao tác không nhận thông báo của mình; giữ hai vai chỉ nhận một (AC2).
3. Nộp duyệt: mọi Head nhận, nhân viên thường không nhận (AC6).
4. Duyệt, trả lại, xong content, thêm người: đúng bảng trên.
5. Thao tác bị 400 / 403 / 409: không có thông báo nào.
6. Công ty khác không nhận gì.
7. Bấm từ chuông QS và chuông trang khác cũng mở đúng việc.
8. Bốn tab còn lại giống hệt trước khi sửa (AC14).

## B2. Plan

### Quyết định chính

1. **Dùng chuông sẵn có**, không tạo bảng, không migration.
2. **Gửi sau khi transaction ghi xong** (`DB.AfterCommit`), đúng quy tắc của dự án.
3. **Tìm Head bằng `AccessChecker.Can` cho từng tài khoản đang hoạt động** của công ty. Không thêm hàm vào module phân quyền.
4. **Giữ khung chuông của Marketing**, không thay bằng `NotifBell`; dùng chung API và cách chuyển trang.
5. "Xong phần content" không lưu trạng thái mới: bản mẫu cũng chỉ dừng giờ và báo. Bấm lại thì báo lại.

### API

- Mới: `POST /api/v1/marketing/tasks/:id/content-done`, không body, trả chi tiết việc.
- Loại thông báo: `mk_assign`, `mk_submit`, `mk_approve`, `mk_return`, `mk_content`; `refId` = mã việc.

### File và thứ tự

1. `modules/marketing/`: mới `service_notify.go` (người nhận, câu chữ, xong content); sửa `service.go` (Deps `Notifier`), `service_create.go`,
   `service_edit.go`, `service_submit.go`, `service_review.go`, `handler.go`; `server/routes.go` nối `notifSvc`; `backend/docs/API.md`.
2. Test: mới `service_notify_test.go`; sửa `fake_test.go`, `tests/integration/marketing_test.go`.
3. Frontend: mới `Marketing/lib/useNotifs.js`; sửa `MktModals.jsx` (khung chuông), `Marketing.jsx` (số chưa đọc, `?task=`), `MktTaskDrawer.jsx`, `useMktTasks.js`,
   `mktDemo.css` nếu cần; `components/ui/NotifBell.jsx` và chuông QS thêm loại `mk_`.
4. Roadmap N69; xoá 2 dòng ở `chi-co-giao-dien.md`.

### Test

| Tiêu chí | Test |
| --- | --- |
| 1, 2, 4, 5 | Go: Notifier giả, so đúng danh sách người nhận và câu chữ từng thao tác, gồm cả lúc bị từ chối |
| 3, 6 | HTTP trên database: 2 Head, quản trị, nhân viên, tài khoản khoá, công ty B; đọc bảng `notifications` |
| 1, 7 | Trình duyệt: hai tài khoản, bấm từ chuông Marketing, chuông QS, chuông IT; việc không tồn tại |
| 8 | So chữ hiển thị 4 tab trước và sau |

### Rủi ro

- Công ty nhiều tài khoản: mỗi lần nộp phải hỏi quyền từng người, chậm thêm một chút. Sẽ đo với 200 tài khoản.
- Chuông không tức thời: chậm tối đa 30 giây.

## B3. Code

## B4. Kiểm chứng

## B5. Review

## B6. Report
