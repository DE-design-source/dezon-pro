# Lát 5: Trao đổi trong việc, gọi @tên

- AC liên quan: AC9, AC7 (lý do trả lại), AC10, AC14

## B1. Requirement

### Hiện trạng (đã đọc code)

- Khối Trao đổi đã có ô nhập và danh sách gợi ý khi gõ @; nút Gửi báo "chưa lưu được". Chưa có bảng, chưa có API.
- Ô này cũng là chỗ ghi lý do khi bấm Trả lại sửa. Bản mẫu đưa luôn lý do vào khung Trao đổi.
- Tên trong app là họ tên đầy đủ ("Trần My"), khác bản mẫu chỉ có tên ngắn ("My").

### Quyền

| Ai | Đọc, gửi |
| --- | --- |
| Ai xem được tab Nhiệm vụ, kể cả người ngoài việc, ở mọi trạng thái | có |
| Không xem được tab | 403 |
| Công ty khác, việc không có | 404 |
| Chưa đăng nhập | 401 |

### Nội dung

- Bắt buộc sau khi bỏ khoảng trắng: "Chưa nhập nội dung trao đổi". Tối đa 2000 ký tự: "Trao đổi tối đa 2000 ký tự".
- Giữ xuống dòng. Hiện như chữ thường, không chạy HTML. Không sửa, không xoá (bản mẫu cũng không có).
- Cũ trước, mới sau; hiện tên, ngày giờ. Tài khoản đã xoá thì giữ tên lúc gửi.

### Gọi @tên

- Gọi được: người phòng Marketing, người của việc, người giao việc; đang hoạt động và xem được tab.
- Máy chủ đọc `@` trong nội dung, không phân biệt hoa thường: họ tên đầy đủ, tên đăng nhập, hoặc tên gọi ("@My") khi chỉ một người có tên đó.
  Hai người cùng tên gọi thì "@My" không gọi ai, phải chọn họ tên.
- Khớp tên dài nhất trước; `@` dính sau chữ khác (email) thì bỏ qua.
- Mỗi người được gọi nhận 1 thông báo kèm nội dung; tự gọi mình thì không nhận. **Người không được gọi thì không nhận gì.**
- Tên gọi trúng được tô đậm; gọi không trúng thì chữ thường.

### Trả lại sửa

- Lý do trả lại hiện cả ở khung Trao đổi, như bản mẫu. Người của việc đã nhận thông báo trả lại nên không nhận thêm thông báo nhắc tên.

### Tiêu chí nghiệm thu của lát

1. Head gửi "@My xem lại logo": My nhận thông báo, bấm vào mở đúng việc và thấy nội dung (AC9).
2. Người ngoài việc nhưng xem được tab gửi được; công ty khác, người không có quyền bị từ chối, không ghi gì (AC9, AC10).
3. Gọi theo họ tên, tên đăng nhập, tên gọi duy nhất đều trúng; tên trùng, email, người công ty khác không trúng.
4. Gửi trống hoặc quá dài bị từ chối; gửi lỗi thì chữ còn nguyên; bấm nhanh hai lần chỉ có một dòng.
5. Trả lại: lý do nằm ở cả bản nộp và khung Trao đổi (AC7).
6. Gửi trao đổi không làm người đang sửa việc bị báo cũ.
7. Bốn tab còn lại giống hệt trước khi sửa (AC14).

## B2. Plan

### Quyết định chính

1. **Máy chủ tự tìm người được gọi**, giao diện chỉ gửi chữ. Gõ tay hay chọn gợi ý đều như nhau, không giả được người nhận.
2. **Chỉ báo người được @**, theo AC9. Bản mẫu báo cả nhóm mỗi lần có trao đổi; muốn vậy thì đổi một chỗ.
3. **Lý do trả lại ghi thêm một dòng trao đổi** trong cùng transaction. Các lần trả lại trước đợt này không đưa bù, vẫn xem ở bản nộp.
4. **Không đổi `updatedAt` của việc** khi có trao đổi (tiêu chí 6).
5. Trao đổi trả kèm chi tiết việc, tối đa 500 dòng mới nhất. Người khác gửi thì thấy khi mở lại việc hoặc quay về cửa sổ, chưa cập nhật tức thời.

### Database: `infra/db/migrations/0113_marketing_task_comments.sql`

- `marketing_task_comments`: task_id (CASCADE), author_id (SET NULL), author_name, body (1 đến 2000), mention_labels (jsonb, các đoạn `@tên` đã trúng, chỉ để tô đậm), created_at.
- Index `(task_id, id)`, `(author_id)`. Khối kiểm trước, xác minh sau, cách quay lui.
- Trong code: `mk_trao_doi`. Thêm `db-map.json` (tenant qua việc), `TenantTables`, `tenantTablesOrder`; sinh lại `schema.sql`.

### API

- Mới: `POST /api/v1/marketing/tasks/:id/comments` `{text}`, trả chi tiết việc.
- Chi tiết việc thêm khoá `comments: [{id, by, at, text, mentions}]`. Thông báo loại `mk_mention`.

### File và thứ tự

1. Migration, `schema.sql`, `db-map.json`, `database/postgres.go`, `companies/model.go` và test thứ tự bảng.
2. `modules/marketing/`: mới `service_comment.go`; sửa `service_work.go`, `service_review.go`, `model.go`, `repository.go`, `postgres.go`, `handler.go`; `backend/docs/API.md`.
3. Test: mới `service_comment_test.go`; sửa `fake_test.go`, `tests/integration/marketing_test.go`.
4. Frontend: `MktTaskExtras.jsx` (danh sách, tô tên, nút Gửi), `MktTaskDrawer.jsx` (nối `box.act`, hỏi lại khi đóng lúc đang gõ).
5. Roadmap N69; xoá dòng Trao đổi ở `chi-co-giao-dien.md`.

### Test

| Tiêu chí | Test |
| --- | --- |
| 1, 3 | Go: bảng nhiều câu chữ, so đúng người được gọi và đoạn tô đậm. Trình duyệt: hai tài khoản |
| 2, 4 | Go từng luật; HTTP trên database: người ngoài việc, không quyền, công ty B; đếm dòng trước và sau |
| 5, 6 | Go: trả lại rồi đọc chi tiết; gửi trao đổi rồi sửa việc bằng `updatedAt` cũ vẫn được |
| 4 | Trình duyệt: chặn mạng rồi gửi, bấm đúp |
| 7 | So chữ hiển thị 4 tab trước và sau |

### Rủi ro

- Chạy migration 0113 trước khi khởi động server mới, nếu không mở việc báo lỗi thiếu bảng.
- Gửi nhầm không xoá được trong app.

## B3. Code

## B4. Kiểm chứng

## B5. Review

## B6. Report
