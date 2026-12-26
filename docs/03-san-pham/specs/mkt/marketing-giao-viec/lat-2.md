# Lát 2: Người được giao bấm giờ, nộp file / link / caption để duyệt

- AC liên quan: AC5, AC6 (trừ thông báo, để lát 4), AC10 (phần thao tác), AC12; vá chỗ hở AC13 của lát 1 (B5 #1)

## B1. Requirement

### Hiện trạng (đã đọc code)

- Lát 1 có bảng việc và người; trạng thái việc luôn là `todo` vì chưa có thao tác nào đổi nó.
- `GET /marketing/tasks` trả tối đa 2000 việc, chưa có bấm giờ và sản phẩm. Chưa có API đọc riêng 1 việc.
- Bản mẫu cũ (commit `d94c7ad^`) có đủ bấm giờ và nộp duyệt nhưng chỉ lưu trong trình duyệt. CSS (`mk-nowbar`, `mk-prod`, `mk-ver`, `mk-drop`, `mk-its`) vẫn còn.
- Tải file: `POST /upload/file` có sẵn (đăng nhập là gọi được, tối đa 300 MB) trả `{url, name}`.
  Đuôi được nhận: pdf, ảnh (png, jpg, webp, gif), video (mp4, mov, m4v), zip / rar / 7z, Word, Excel, PowerPoint, dwg, dxf, skp. **Không nhận psd, ai, heic.**
- Nạp phân quyền lỗi thì tab đứng ở "Đang tải việc…", không có Thử lại (B5 #1 của lát 1).

### Quyền

"Người trong việc" = người làm hoặc người viết content của việc đó.

| Ai | Xem giờ, sản phẩm | Bắt đầu / Tạm dừng / Nộp |
| --- | --- | --- |
| Người trong việc, có quyền xem tab | có | có |
| Head không nằm trong việc | có | 403 (muốn tự làm thì giao cho mình) |
| Người khác xem được tab | có | 403 |
| Không có quyền xem tab (kể cả đang được giao) | 403 | 403 |
| Công ty khác, việc không có | 404 | 404 |
| Chưa đăng nhập | 401 | 401 |

### Trạng thái

| Thao tác | Được khi việc đang | Sau đó |
| --- | --- | --- |
| Bắt đầu / Tiếp tục | Cần làm, Đang làm, Cần sửa | Đang làm, mở 1 lượt giờ của người bấm |
| Tạm dừng | bất kỳ | trạng thái giữ nguyên, đóng lượt giờ của người bấm |
| Nộp duyệt | Cần làm, Đang làm, Cần sửa | Chờ duyệt, thêm bản v1, v2..., đóng lượt giờ của **mọi người** trong việc |

- Nộp được cả khi chưa từng bấm giờ.
- Bắt đầu lại việc đang chạy, tạm dừng việc không chạy: coi như xong, không báo lỗi, không tạo dòng thừa.
- Mỗi người một lượt giờ đang chạy: bắt đầu việc B thì lượt ở việc A tự đóng, việc A vẫn "Đang làm".
- Hai người cùng làm một việc thì mỗi người một đồng hồ riêng.
- Giờ lấy theo máy chủ.

### Nộp duyệt: input và validate (máy chủ quyết định)

| Trường | Luật | Lỗi |
| --- | --- | --- |
| items | 0 đến 20 mục, mỗi mục `{kind: file / link, name, url, size}` | 400 "Mỗi bản tối đa 20 file, link" |
| file | url nằm trong kho của máy chủ (`/files/...`), có tên, tên tối đa 200 ký tự | 400 "File không hợp lệ" |
| link | bắt đầu bằng http:// hoặc https://, tối đa 2000 ký tự; tên trống thì lấy tên miền | 400 "Link không hợp lệ" |
| caption | tối đa 10000 ký tự | 400 "Caption tối đa 10000 ký tự" |
| note | tối đa 1000 ký tự | 400 "Ghi chú tối đa 1000 ký tự" |
| tổng | ít nhất 1 file, link hoặc caption (chỉ có ghi chú thì chưa đủ) | 400 "Cần ít nhất 1 file, link hoặc caption" |
| lastVersion | số bản đã nộp mà người gửi đang thấy (0 = chưa có) | thiếu / sai kiểu: 400; lệch: 409 |

### Thao tác trên bản cũ (AC12)

- Việc đã sang trạng thái không cho thao tác, hoặc đã có bản nộp mới hơn: 409 "Việc vừa được người khác thay đổi, xem lại rồi thử lại". Không ghi gì.
- Giao diện nhận 409: tải lại việc, hiện câu báo, **giữ nguyên** nội dung đang nhập.
- Bấm Nộp hai lần nhanh: chỉ có một bản.
- Đồng nghiệp bấm giờ không làm bản nộp của mình bị báo cũ (vì vậy so số bản nộp, không so thời điểm sửa).

### Giao diện

- Ngăn chi tiết: nút Bắt đầu làm / Tiếp tục / Tạm dừng; khối "Bấm giờ" (tổng, của tôi, từng lượt); khối "Sản phẩm gửi duyệt" (ô nộp + các bản đã nộp, mới trước).
- Thanh trên đầu tab Nhiệm vụ: việc tôi đang chạy giờ, nút Tạm dừng, bấm tên mở việc. Không hiện ở 4 tab kia (AC14).
- Thêm file bằng kéo thả, chọn từ máy, Ctrl+V. Đang tải lên thì khoá nút Nộp. File lỗi báo đúng tên và lý do, file khác vẫn giữ.
- Nộp lại: caption điền sẵn theo bản trước.
- Đang nhập dở mà đóng ngăn hoặc mở việc khác: hỏi lại.
- Người không ở trong việc: không có nút, không có ô nộp, vẫn xem được giờ và sản phẩm.
- "Xem với vai trò" không đổi quyền thao tác: nút theo tài khoản đang đăng nhập.

### Tiêu chí nghiệm thu của lát

1. Bấm Bắt đầu: việc sang Đang làm, giờ chạy; người khác ở máy khác tải lại thấy cùng trạng thái (AC5).
2. Bắt đầu A rồi B: A tự tạm dừng, chỉ B chạy; bấm cùng lúc ở hai tab cũng chỉ một việc chạy (AC5).
3. Nộp trống bị từ chối; nộp có file, link hoặc caption thì việc sang Chờ duyệt, mọi đồng hồ của việc dừng, Head mở ra thấy sản phẩm (AC6).
4. Nộp từ màn hình cũ bị báo 409, không có bản thừa, nội dung đang nhập còn nguyên (AC12).
5. Người ngoài việc không có nút, gọi thẳng API bị 403; công ty khác 404; không có gì được ghi (AC10).
6. Nạp phân quyền lỗi: có câu báo và nút Thử lại, bấm thì vào được (AC13).
7. Bốn tab còn lại giống hệt trước khi sửa (AC14).

## B2. Plan

### Quyết định chính

1. **Đọc chi tiết qua API riêng** `GET /marketing/tasks/:id`; danh sách không kèm giờ và sản phẩm nên không nặng thêm. Lát 4 (mở từ chuông), 5, 6 dùng tiếp.
2. **"Một người một đồng hồ" chặn ở database** bằng unique index một phần `(user_id) where ended_at is null`, không chỉ dựa vào code.
3. **Mỗi lần nộp là một dòng không sửa lại**; file và link lưu `jsonb` vì luôn đọc / ghi nguyên khối (như `tep_dinh_kem` của Lịch).
4. **So bản cũ bằng số bản nộp + trạng thái**, sau khi khoá dòng việc. Lát 3 (duyệt / trả lại) dùng cùng cách.
5. **Bản đang soạn chỉ nằm trên màn hình** của người soạn tới khi bấm Nộp. Bản mẫu cũ cho cả nhóm soạn chung; spec không yêu cầu nên không làm.
6. **Không tự ngắt giờ** khi quên bấm dừng (xem Rủi ro).
7. **Không mở thêm đuôi file** (psd, ai): báo lỗi có sẵn, người dùng nén zip hoặc dán link.

### Database: `infra/db/migrations/0111_marketing_task_work.sql`

- `marketing_task_sessions`: task_id (CASCADE), user_id (SET NULL), user_name, started_at, ended_at (NULL = đang chạy).
  Unique một phần như trên; index `(task_id)`, `(user_id)`.
- `marketing_task_submissions`: task_id (CASCADE), version_no (>= 1), caption, note, attachments (jsonb, là mảng), submitted_by (SET NULL),
  submitted_by_name, submitted_at. Unique `(task_id, version_no)`; index `(submitted_by)`.
- Khối kiểm trước, xác minh sau, cách quay lui. Bảng mới, không đụng dữ liệu đang có.
- Tên trong code: `mk_phien_lam`, `mk_ban_nop`; thêm `db-map.json` (khoá `tenant` qua `marketing_tasks`), `TenantTables`,
  `tenantTablesOrder` của `companies` (bảng con trước bảng cha); sinh lại `schema.sql`.

### API

| Route | Trả về |
| --- | --- |
| `GET /api/v1/marketing/tasks` | như cũ, thêm khoá cuối `running`: `{taskId, startedAt}` của người đăng nhập, hoặc null |
| `GET /api/v1/marketing/tasks/:id` | các khoá của việc + `sessions`, `submissions`, `canWork` |
| `POST /api/v1/marketing/tasks/:id/start` | chi tiết việc như trên |
| `POST /api/v1/marketing/tasks/:id/pause` | chi tiết việc |
| `POST /api/v1/marketing/tasks/:id/submit` | chi tiết việc |

- Mỗi thao tác ghi chạy trong một transaction: khoá dòng việc, kiểm người trong việc, kiểm trạng thái, rồi mới ghi.
- Đóng đồng hồ của chính mình ở việc khác dùng `NoScope` kèm điều kiện đúng tài khoản: người vừa chuyển công ty vẫn bắt đầu việc mới được.
- Hai tab bấm Bắt đầu cùng lúc: tab thua gặp lỗi trùng của database, đổi thành 409.

### File và thứ tự

1. Migration 0111, `schema.sql`, `db-map.json`, `database/postgres.go`, `companies/model.go` + `service_test.go`.
2. `modules/marketing/`: mới `service_work.go` (chi tiết, bắt đầu, tạm dừng), `service_submit.go` (kiểm và nộp);
   sửa `model.go`, `service.go` (`running`), `repository.go`, `postgres.go`, `handler.go`; `backend/docs/API.md`.
3. Test Go: mới `service_work_test.go`; sửa `fake_test.go`, `tests/integration/marketing_test.go`.
4. `frontend/src/pages/Marketing/`:
   - Mới `lib/useMktTask.js` (chi tiết 1 việc, bỏ kết quả về trễ), `components/MktTimer.jsx` (khối giờ + thanh đang chạy), `components/MktSubmit.jsx` (ô nộp + các bản).
   - Sửa `api.js`, `lib/taskModel.js`, `lib/useMktTasks.js`, `MktTaskDrawer.jsx`, `MktTasksTab.jsx`, `Marketing.jsx`, `mktDemo.css` (nếu thiếu class).
   - Vá AC13: `acc.error` khi chưa có quyền thì hiện lỗi + Thử lại (`acc.reload`).
5. `docs/03-san-pham/roadmap.md`: cập nhật N69, vẫn 🟡.

Dùng lại: `s.tx`, `allowView`, `needCompany` của lát 1; cách kiểm file và khoá dòng của `calendar`; `storage.PathOf`;
`uploadRaw`, `mediaUrl`, `safeUrl_`; CSS `mk-` có sẵn. Không thêm thư viện.

### Test

| Tiêu chí | Test |
| --- | --- |
| 1 | Go: bắt đầu, tạm dừng, tiếp tục, bấm lặp; tổng lượt giờ đúng với đồng hồ giả. Trình duyệt: hai tài khoản |
| 2 | Go: A rồi B thì A đóng. Database: nhiều lời gọi Bắt đầu song song, còn đúng 1 lượt đang chạy |
| 3 | Go: từng dòng trong bảng luật; nộp đóng đồng hồ của cả hai người. Trình duyệt: kéo thả, Ctrl+V, link, file sai đuôi |
| 4 | Go: `lastVersion` lệch và trạng thái Chờ duyệt đều 409, không thêm bản. Database: nộp song song chỉ được 1 bản. Trình duyệt: nội dung đang nhập còn nguyên |
| 5 | Go + HTTP trên database: Head ngoài việc, người chỉ xem, công ty B, chưa đăng nhập; đếm dòng trước và sau |
| 6 | Trình duyệt: chặn `/access/me`, thấy lỗi, mở lại rồi Thử lại |
| 7 | So chữ hiển thị của 4 tab trước và sau, như lát 1 |

Thêm: xoá công ty có giờ và bản nộp trên database tạm; giao diện sáng / tối, rộng 1920, 1366, 375.
Chạy trên container tạm `qspro_gotest` và database tạm, không đụng `qspro_dev`.

### Rủi ro

- **Quên bấm dừng**: giờ chạy tới khi bấm Tạm dừng, bắt đầu việc khác hoặc nộp. Giờ công có thể phồng; nên chốt cách xử lý trước khi nối vào Hiệu suất.
- File đã tải lên nhưng không nộp vẫn nằm trong kho, không tự dọn (như các chỗ tải file khác).
- Sau lát này việc ở Chờ duyệt đứng yên tới khi có lát 3, vì chưa có nút Duyệt / Trả lại.
- Tài khoản bị xoá khi đang chạy giờ: lượt đó chỉ đóng khi có người nộp việc.
- Phải chạy migration 0111 trước khi khởi động server mới.

Đã duyệt: 2026-12-25 (người dùng gọi lại lệnh build lát 2 sau khi được hỏi duyệt plan, không đổi 5 điểm tự chọn)

## B3. Code

**File đã đổi**

- Database: `infra/db/migrations/0111_marketing_task_work.sql`, `infra/db/schema.sql` (chỉ thêm 269 dòng), `db-map.json`, `database/postgres.go` (`TenantTables`),
  `companies/model.go` + `service_test.go` (dọn khi xoá công ty).
- Backend `modules/marketing/`: mới `service_work.go`, `service_submit.go`, `service_work_test.go`; sửa `model.go`, `service.go`, `service_create.go`,
  `repository.go`, `postgres.go`, `handler.go`, `fake_test.go`; `tests/integration/marketing_test.go`; `backend/docs/API.md`.
- Frontend `pages/Marketing/`: mới `lib/useMktTask.js`, `components/MktTimer.jsx`, `components/MktSubmit.jsx`; sửa `Marketing.jsx`, `api.js`,
  `lib/taskModel.js`, `lib/useMktTasks.js`, `MktTaskDrawer.jsx`, `MktTasksTab.jsx`, `MktCommon.jsx` (3 icon), `mktDemo.css`.
- `docs/03-san-pham/roadmap.md`: N69.

**Khác plan**

- Link gõ dở mà chưa bấm "Thêm link": bấm Nộp thì gửi kèm luôn, tránh nộp thiếu.
- Người khác nộp trước khi đang soạn dở: ô soạn vẫn hiện, chỉ khoá nút Nộp (nếu ẩn theo trạng thái thì mất nội dung).
- Thả file trượt ra ngoài ô: chặn trình duyệt mở file thay trang.
- Còn file tải lỗi trong bản nháp thì chưa cho nộp, phải bỏ file đó.
- Đổi tên `added` thành `changed` ở `useMktTasks` vì dùng cho cả việc vừa đổi.

**Lỗi tự tìm ra khi kiểm chứng, đã sửa**

1. `jsonb` trả khoá của file / link sai thứ tự: dựng lại mục theo thứ tự cố định.
2. Câu báo file lỗi hiện màu xám: đổi thẻ để ăn màu đỏ.

**Đổi thêm theo yêu cầu người dùng (2026-12-25)**

- Popup chi tiết task trả về bố cục trước lát 1: tên, page, loại, người thực hiện, deadline, lịch đăng, mô tả là ô ở đúng chỗ cũ (đang khoá, mở ở lát sửa task);
  câu chữ ô nộp như cũ, trừ "chưa gửi, chỉ bạn thấy" vì bản soạn không còn dùng chung. Khối chưa lưu được lên máy chủ vẫn ẩn.
- Popup Tạo task giữ như lát 1 (giao nhiều người).
- Khối Chi phí phát sinh, Buổi quay, Kết quả bài chưa thuộc lát nào trong `tasks.md`: cần chốt.

## B4. Kiểm chứng

Sau lần sửa cuối (đã trả bố cục cũ):

```
$ DOTENV=0 node .claude/hooks/validate.mjs
✓ Guard: giao diện QS · kiến trúc · thư viện   ✓ Guard: Git Diff   ✓ Test của guard   ✓ Định dạng .claude
✓ Build frontend   ✓ Test HR   ✓ Go: gofmt   ✓ Go: vet   ✓ Go: build   ✓ Go: test
ĐẠT: 10/10 bước.
```

Database tạm trong container riêng, có `-race`, sau khi thêm test theo review:

```
$ go test -race -count=1 -p 1 -v -run 'TestMarketing' ./tests/integration
--- PASS: TestMarketingGiaoViec_DB (0.31s)
--- PASS: TestMarketingLamViec_DB (1.10s)

$ go test -count=1 -p 1 ./...     # so với bản gốc d94c7ad trên database tạm khác, chạy trước khi sửa theo review
hỏng ở bản mới 66, bản gốc 68; không có mục nào chỉ hỏng ở bản mới
```

66 mục đó hỏng ở cả hai bản. Bỏ qua ở cả hai bản: `TestAssistantCRUD_ProposeVsExecute_Repro`.
2 mục chỉ hỏng ở bản gốc do bản trích không kèm `frontend/`.
Migration 0111 chạy sạch; `schema.sql` mới nạp được và dump lại giống hệt.

Trình duyệt thật (Chrome, database tạm):

```
kịch bản lát 2: 29/29 ĐẠT      dán chữ / ảnh: 4/4 ĐẠT      hồi quy lát 1: 29/29 ĐẠT
4 tab còn lại so với bản gốc (AC14): giống hệt 14/14   (chạy trước khi trả bố cục popup; sau đó chỉ sửa popup chi tiết)
```

Popup chi tiết đã chụp cạnh bản e7ff98e: khớp bố cục; xem thêm giao diện tối và bề rộng 375.
Mục không đạt, không sửa theo ý người dùng: B5 #2.

## B5. Review

Người review: subagent `feature-reviewer` (chỉ đọc, session mới), 1 vòng. Không có lỗi nặng, 2 lỗi vừa.

| # | Mức | Phát hiện | Xử lý |
| --- | --- | --- | --- |
| 1 | vừa | Dán ô Excel trong ô caption: ảnh chụp ô bị tải lên, chữ không vào | Đã sửa, thử trình duyệt đạt |
| 2 | vừa | Đang soạn dở mà mở việc khác bằng bàn phím: mất bản soạn, không hỏi (lệch B1) | Không sửa: người dùng bảo bỏ qua lỗi UX. Bản sửa thử chưa đạt nên đã gỡ |
| 3 | ghi chú | `PageGuard`: `/access/me` lỗi thì tài khoản chỉ có quyền kiểu mới có thể bị đẩy khỏi trang | Lỗi khung app có từ trước, ghi lại |

Test còn hở đã thêm: nộp cùng lúc với bắt đầu / tạm dừng; người được giao mất quyền xem tab (cả 3 thao tác và xem chi tiết, qua HTTP).
Chưa thêm: test tự động cho giao diện trong repo.
Phần sửa sau review (dán chữ, test, bố cục popup): tự đọc lại diff, chưa qua subagent lần hai.

## B6. Report

Người được giao bấm giờ (mỗi người 1 việc đang chạy) và nộp file / link / caption; Head thấy sản phẩm, việc sang Chờ duyệt.
AC5, AC6 (trừ thông báo), AC10, AC12, AC14 đạt; chỗ hở AC13 của lát 1 đã vá, còn trường hợp hẹp ở B5 #3. Roadmap: N69 🟡.
Chưa viết `report.md`, giữ theo yêu cầu người dùng ở lát 1.

## Bổ sung 2b: sửa việc (2026-12-25)

Người dùng: "leader và nhân viên đểu có thể edit task, không cần phân quyền". `PATCH /marketing/tasks/:id`, quyền `view`, so `updatedAt`.
Giao diện: ô cũ của popup mở khoá tại chỗ; chọn thì lưu ngay, gõ chữ lưu khi rời ô; lỗi thì giữ chữ, có Lưu lại.
Kiểm: trình duyệt 17/17, integration `TestMarketing*_DB` với `-race` đạt, hồi quy lát 2 29/29, lát 1 30/30, dán 4/4. Tự review, chưa qua subagent.
Chưa có lịch sử ai sửa gì (lát 6).
