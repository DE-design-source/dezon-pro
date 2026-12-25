# Lát 6: Lead xoá, hoàn tác việc; xem lịch sử; thêm page, loại việc

- AC liên quan: AC3 (xoá), AC11, AC12, AC13, AC14

## B1. Requirement

### Hiện trạng (đã đọc code)

- Nút Xóa task, hộp xác nhận, khối Lịch sử hoạt động, form Thêm page / Thêm loại đều đã hiện nhưng chưa lưu.
- Nút Xóa đang hiện cho cả người tạo việc dù không còn là lead: trái AC3.
- 12 page nằm cứng trong code, mọi công ty đều thấy. Spec: danh sách theo công ty, công ty mới bắt đầu trống.
- Database dev: chỉ công ty chính (Dezon) có việc Marketing, 3 việc, đều ở page Decox.

### Xoá và hoàn tác

| Thao tác | Ai | Luật |
| --- | --- | --- |
| Xoá | lead | ở mọi trạng thái; việc đã đổi sau bản đang xem: 409, không xoá |
| Hoàn tác | lead | nút hiện 10 giây; máy chủ nhận tới 30 giây để bù mạng chậm; quá hạn: 409 "Đã quá thời gian hoàn tác" |

- Người khác: 403. Công ty khác, việc không có: 404.
- Xoá xong: việc biến mất ở mọi máy, mọi đồng hồ của việc dừng. Mọi thao tác trên việc đã xoá: 404.
- Hoàn tác: việc về đúng trạng thái, người, bản nộp, trao đổi như trước. Đồng hồ không tự chạy lại.
- Ai đang mở việc bị người khác xoá: báo "Việc này vừa bị xoá" và đóng popup khi tải lại hoặc khi thao tác.

### Lịch sử

- Mới trước: ngày giờ, tên người thao tác, nội dung. Tài khoản đã xoá vẫn giữ tên.
- Ghi: tạo, sửa từng trường (có giá trị cũ và mới; mô tả chỉ ghi "sửa mô tả"), thêm / bớt người, bắt đầu làm, xong content, nộp bản mấy, duyệt mấy sao, trả lại, đã đăng, xoá, hoàn tác.
- Không ghi: từng lần tạm dừng (đã có ở khối Bấm giờ), trao đổi. Thao tác lỗi thì không có dòng nào.
- Lưu lại giá trị y như cũ thì không ghi.
- Việc có từ trước: đưa bù các mốc tạo, nộp, duyệt / trả lại, đăng. Lần sửa cũ không có dữ liệu để bù.

### Page và loại việc

| Trường | Luật | Lỗi 400 |
| --- | --- | --- |
| Tên page, tên loại | bắt buộc, tối đa 60 ký tự | "Chưa nhập tên page" / "Tên page tối đa 60 ký tự" (loại tương tự) |
| Team | BRANDS hoặc THAU | "Team không hợp lệ" |
| Mã page | tối đa 10 ký tự, trống thì lấy chữ đầu của tên như gợi ý | "Mã page tối đa 10 ký tự" |
| Điểm của loại | số nguyên 0 đến 1000 | "Điểm không hợp lệ" |

- Chỉ lead thêm được. Trùng tên trong công ty (không phân biệt hoa thường), kể cả ba loại có sẵn: 409 "Đã có page này" / "Đã có loại này".
- Thêm xong được chọn luôn trong form; máy khác tải lại thì thấy. Không có sửa, xoá page / loại (bản mẫu cũng không có).
- Mọi công ty có sẵn Post, Video ngắn, Video dài. **Page: công ty chính và công ty đã có việc giữ đủ 12 page hiện nay; công ty khác bắt đầu trống.**
- Công ty chưa có page: mở Tạo task thì hiện sẵn form thêm page.

### Tiêu chí nghiệm thu của lát

1. Lead xoá rồi hoàn tác: việc trở lại nguyên vẹn; không hoàn tác thì mất ở mọi máy (AC11).
2. Người không phải lead không có nút xoá, thêm page, thêm loại; gọi thẳng máy chủ bị 403, dữ liệu không đổi (AC3).
3. Xoá trên bản cũ bị 409, việc còn nguyên (AC12).
4. Đổi deadline thì lịch sử ghi đúng người, giờ, ngày cũ và ngày mới (AC11).
5. Thêm page, loại ở máy này, máy khác chọn được và tạo được việc; công ty khác không thấy.
6. Công ty không có page: tab và form Tạo task vẫn dùng được (AC13).
7. Bốn tab còn lại giống hệt trước khi sửa (AC14): page, loại mới chưa xuất hiện ở đó.

## B2. Plan

### Quyết định chính

1. **Xoá mềm** bằng `deleted_at` trên việc. Các dòng đã xoá ở lại database, app không hiện, không tự dọn. Đổi lại hoàn tác chắc chắn nguyên vẹn.
2. **Lọc việc đã xoá ngay ở `Tasks` và `GetTask`** của repository; mọi thao tác đều đi qua hai hàm này.
3. **Lịch sử ghi trong cùng transaction** với thao tác, lưu sẵn câu tiếng Việt tại thời điểm đó. Đổi tên page sau này không làm sai lịch sử cũ.
4. **Page chuyển hết vào database, giữ nguyên khoá** (`decox`, `dezon`...) để việc cũ, tab Hiệu suất và Chi phí đợt sau vẫn khớp.
   Ba loại có sẵn vẫn ở code; loại tự thêm ở bảng riêng.
5. **Xoá không gửi thông báo**: spec không yêu cầu, và gửi rồi hoàn tác thì thành báo sai.

### Database: `infra/db/migrations/0114_marketing_task_history_lists.sql`

- `marketing_tasks` thêm `deleted_at`, `deleted_by` (SET NULL). Index cho khoá ngoại.
- `marketing_task_events`: task_id (CASCADE), actor_id (SET NULL), actor_name, summary, created_at. Đưa bù từ dữ liệu đang có.
- `marketing_pages`: company_id (CASCADE), page_key, page_name, team_key, page_code, created_by (SET NULL), created_at. Duy nhất theo (công ty, khoá) và (công ty, tên chữ thường).
  Chèn 12 page cho công ty chính và công ty đã có việc.
- `marketing_task_types`: tương tự, có `points`.
- Trong code: `mk_lich_su`, `mk_trang`, `mk_loai_viec`. Thêm `db-map.json`, `TenantTables`, `tenantTablesOrder`; sinh lại `schema.sql`.

### API

| Route | Body | Trả về |
| --- | --- | --- |
| `DELETE /api/v1/marketing/tasks/:id?updatedAt=` | | `{id}` |
| `POST /api/v1/marketing/tasks/:id/restore` | | chi tiết việc |
| `POST /api/v1/marketing/pages` | `{name, team, code}` | `{id, name, team, code}` |
| `POST /api/v1/marketing/types` | `{name, points}` | `{id, name, points}` |

Chi tiết việc thêm `history: [{at, by, text}]` (tối đa 200 dòng mới nhất). `pages` thêm `code`, `types` thêm `points` (loại có sẵn: null, giao diện dùng điểm như nay).

### File và thứ tự

1. Migration, `schema.sql`, `db-map.json`, `database/postgres.go`, `companies/model.go` và test thứ tự bảng.
2. `modules/marketing/`: mới `service_delete.go`, `service_history.go`, `service_lists.go`; sửa các file còn lại (ghi lịch sử, đọc page / loại theo công ty); `backend/docs/API.md`.
3. Test: mới `service_delete_test.go`, `service_history_test.go`, `service_lists_test.go`; sửa `fake_test.go` và `tests/integration/marketing_test.go`
   (công ty thử phải có page trước, vì page không còn dùng chung).
4. Frontend: `api.js`, `Marketing.jsx` (xoá, dải Hoàn tác, việc bị xoá), `MktModals.jsx` (thêm page / loại, dải Hoàn tác), `MktTaskExtras.jsx` (lịch sử),
   `MktTaskDrawer.jsx` (nút Xóa chỉ cho lead), `useMktTask.js`, `taskModel.js` nếu cần.
5. Roadmap N69; xoá 3 dòng ở `chi-co-giao-dien.md`.

### Test

| Tiêu chí | Test |
| --- | --- |
| 1 | Go với đồng hồ giả: hoàn tác ở giây 29 và 31; so chi tiết trước và sau. Trình duyệt: xoá, hoàn tác, để hết 10 giây |
| 2, 5 | HTTP trên database: nhân viên, người tạo việc đã mất quyền lead, công ty B; đếm dòng trước và sau |
| 3 | Go và database: xoá song song với nộp duyệt, chỉ một bên thắng |
| 4 | Go: từng loại thao tác sinh đúng dòng, thao tác lỗi không sinh dòng. Trình duyệt: đổi deadline, đọc lịch sử |
| 5 | Database: hai lead thêm cùng tên cùng lúc, chỉ một dòng. Trình duyệt: thêm page ở máy này, máy kia chọn được |
| 6 | Trình duyệt: công ty trống |
| 7 | So chữ hiển thị 4 tab trước và sau |

Thêm: chạy 0113, 0114 trên bản sao dữ liệu có việc cũ để kiểm phần đưa bù; xoá công ty có đủ dữ liệu mới.

### Rủi ro

- Chạy migration 0114 trước khi khởi động server mới.
- Công ty khác đang định dùng Marketing mà chưa có việc nào: sau bản này phải tự thêm page.
- Page, loại tự thêm chưa được tính ở Hiệu suất, Chi phí: thuộc `marketing-hieu-suat`, `marketing-chi-phi`.

## B3. Code

## B4. Kiểm chứng

## B5. Review

## B6. Report
