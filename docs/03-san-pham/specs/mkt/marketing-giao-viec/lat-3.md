# Lát 3: Head duyệt hoặc trả lại; đánh dấu Đã đăng

- AC liên quan: AC3 (phần duyệt), AC7, AC8, AC10 (phần thao tác), AC12, AC14

## B1. Requirement

### Hiện trạng (đã đọc code)

- Nộp duyệt đưa việc sang Chờ duyệt rồi đứng yên: chưa có API duyệt, trả lại, đăng.
- Giao diện đã có đủ chỗ: chấm sao, Duyệt, Trả lại sửa, ô "Dán link bài đã đăng", khối Kết quả bài; bấm thì báo "chưa lưu được" (`MktTaskExtras.jsx`).
- Database cho phép sẵn trạng thái `fix`, `approved`, `posted`; chưa có chỗ lưu sao, lý do, link bài.
- Bản mẫu `e7ff98e`: lý do trả lại lấy từ ô Trao đổi, hiện dưới bản nộp ("Head MKT: ..."), bản đó gắn nhãn "Bị trả lại"; sao mặc định 4.

### Quyền

| Ai | Duyệt, Trả lại | Đánh dấu Đã đăng |
| --- | --- | --- |
| Head (ô Tạo), quản trị công ty, super đã chọn công ty | có, kể cả việc của chính mình | có |
| Người làm, người viết content của việc | 403 | có |
| Người khác xem được tab | 403 | 403 |
| Không có quyền xem tab | 403 | 403 |
| Công ty khác, việc không có | 404 | 404 |
| Chưa đăng nhập | 401 | 401 |

### Trạng thái

| Thao tác | Được khi việc đang | Sau đó |
| --- | --- | --- |
| Duyệt | Chờ duyệt | Đã duyệt; bản mới nhất lưu số sao, người và giờ duyệt |
| Trả lại sửa | Chờ duyệt | Cần sửa; bản mới nhất lưu lý do, người và giờ trả lại |
| Đã đăng | Đã duyệt | Đã đăng; việc lưu link, người và giờ đánh dấu |

- Sau khi trả lại: người của việc bấm giờ, nộp tiếp được (đã có ở lát 2); lần nộp sau là v2, bản v1 và lý do vẫn xem được.
- Không có bỏ duyệt, không sửa link sau khi đã đăng (bản mẫu cũng không có).

### Input và validate (máy chủ quyết định)

| Trường | Luật | Lỗi 400 |
| --- | --- | --- |
| lastVersion (duyệt, trả lại) | số bản đã nộp mà Head đang thấy, từ 1 | "Thiếu số bản đang xem (lastVersion)" |
| stars (duyệt) | số nguyên 1 đến 5 | "Chấm từ 1 đến 5 sao" |
| reason (trả lại) | bắt buộc sau khi bỏ khoảng trắng, tối đa 1000 ký tự | "Cần ghi lý do trả lại" / "Lý do tối đa 1000 ký tự" |
| url (đăng) | http:// hoặc https://, tối đa 2000 ký tự | "Cần link bài đã đăng" / "Link không hợp lệ" |

### Thao tác trên bản cũ (AC12)

- Việc không còn ở trạng thái cho phép, hoặc đã có bản nộp mới hơn bản Head đang xem: 409 "Việc vừa được người khác thay đổi, xem lại rồi thử lại", không ghi gì.
- Người thứ hai thao tác sau luôn nhận 409, kể cả khi bấm giống hệt người trước.
- Giao diện nhận lỗi: hiện câu báo, tải lại việc, giữ nguyên lý do / link đang gõ.

### Giao diện

- Giữ nguyên bố cục, câu chữ của popup; chỉ nối nút đang có vào máy chủ. Nút khoá khi đang gửi và khi chưa tải xong sản phẩm.
- Trả lại mà ô Trao đổi trống: đưa con trỏ vào ô và nhắc ghi lý do (như hiện nay). Trả lại xong thì xoá ô.
- Bản nộp bị trả lại: nhãn "Bị trả lại" và dòng "Head MKT: <lý do>" như bản mẫu.
- Kết quả bài: sao, "duyệt lần đầu" / "sửa N lần", ngày đăng, link bấm được. Reach, tương tác vẫn "—".
- Người không phải Head: không có nút duyệt, trả lại.

### Tiêu chí nghiệm thu của lát

1. Head trả lại có lý do: việc sang Cần sửa, người làm ở máy khác thấy lý do; nộp lại thành v2, v1 còn nguyên (AC7).
2. Trả lại không lý do, duyệt 0 hoặc 6 sao: bị từ chối, không ghi gì (AC7).
3. Head duyệt 5 sao: việc sang Đã duyệt, sao còn khi tải lại (AC7).
4. Việc Đã duyệt không có link thì không sang Đã đăng được; có link thì được, bấm vào mở đúng bài (AC8).
5. Người không phải Head gọi thẳng duyệt / trả lại: 403; người ngoài việc đánh dấu đăng: 403; công ty khác: 404; dữ liệu không đổi (AC3, AC10).
6. Hai Head cùng thao tác: người sau nhận 409, kết quả của người trước giữ nguyên (AC12).
7. Bốn tab còn lại giống hệt trước khi sửa (AC14).

## B2. Plan

### Quyết định chính

1. **Kết quả duyệt lưu ngay trên dòng của bản nộp**, không tạo bảng mới: mỗi bản chỉ được duyệt hoặc trả lại một lần. Nội dung đã nộp vẫn không sửa.
2. **Link bài lưu trên việc**: mỗi việc một bài đăng.
3. **Ba route riêng** `approve`, `return`, `post`, cùng kiểu `start` / `pause` / `submit`; giao diện dùng lại `box.act(kind, body)`.
4. **Chống ghi đè như lúc nộp**: khoá dòng việc, kiểm trạng thái và số bản nộp. Không so `updatedAt`: ai đó sửa deadline không làm Head phải duyệt lại.
5. **Lý do trả lại chưa vào khung Trao đổi**, chỉ hiện dưới bản nộp. Khung Trao đổi làm ở lát 5.

### Database: `infra/db/migrations/0112_marketing_task_review.sql`

- `marketing_task_submissions` thêm: decision (`approved` / `returned`, NULL = chưa xét), stars, return_reason, reviewed_by (SET NULL), reviewed_by_name, reviewed_at.
  Ràng buộc: đã duyệt thì có sao 1 đến 5, bị trả lại thì có lý do, chưa xét thì trống hết.
- `marketing_tasks` thêm: post_url, posted_by (SET NULL), posted_by_name, posted_at. Ràng buộc: Đã đăng thì phải có link.
- Index cho hai khoá ngoại mới. Khối kiểm trước (gồm: không có việc nào đang Đã đăng), xác minh sau, cách quay lui.
- Thêm cột vào `db-map.json`, sinh lại `schema.sql`. Không có bảng mới nên `TenantTables` và danh sách dọn công ty không đổi.

### API

| Route | Body | Trả về |
| --- | --- | --- |
| `POST /api/v1/marketing/tasks/:id/approve` | `{lastVersion, stars}` | chi tiết việc |
| `POST /api/v1/marketing/tasks/:id/return` | `{lastVersion, reason}` | chi tiết việc |
| `POST /api/v1/marketing/tasks/:id/post` | `{url}` | chi tiết việc |

Chi tiết việc chỉ thêm khoá, không đổi khoá cũ: mỗi bản nộp có `review: {decision, stars, reason, by, at}` hoặc null; việc có `post: {url, by, at}` hoặc null.

### File và thứ tự

1. Migration 0112, `schema.sql`, `db-map.json`.
2. `modules/marketing/`: mới `service_review.go`; sửa `service_work.go` (tách phần khoá việc dùng chung, thêm khoá trả về), `model.go`, `repository.go`,
   `postgres.go`, `handler.go`; `backend/docs/API.md`.
3. Test Go: mới `service_review_test.go`; sửa `fake_test.go`, `tests/integration/marketing_test.go`.
4. `frontend/src/pages/Marketing/`: `MktTaskExtras.jsx` (nút duyệt, đăng, Kết quả bài), `MktTaskDrawer.jsx` (nối `box.act`, câu lỗi),
   `MktSubmit.jsx` (nhãn và lý do trả lại), chú thích ở `api.js`; `mktDemo.css` nếu thiếu class.
5. `docs/03-san-pham/roadmap.md` (N69, vẫn 🟡); xoá 3 dòng đã nối ở `chi-co-giao-dien.md`, riêng reach / tương tác giữ lại.

Dùng lại: `allowLead`, `isMember`, `errStale`, `myName`, `personOut`, `reLink`, `safeUrl_`. Không thêm thư viện.

### Test

| Tiêu chí | Test |
| --- | --- |
| 1 | Go: nộp, trả lại, bấm giờ, nộp v2; v1 còn nội dung và lý do. Trình duyệt: hai tài khoản |
| 2 | Go: từng dòng trong bảng luật; trạng thái và bản nộp không đổi |
| 3 | Go + HTTP trên database: duyệt rồi đọc lại. Trình duyệt: chọn 5 sao, tải lại trang |
| 4 | Go: đăng khi chưa duyệt 409, thiếu / sai link 400. Trình duyệt: dán link, mở Kết quả bài |
| 5 | HTTP trên database: nhân viên, Head ngoài việc, người ngoài việc, công ty B, chưa đăng nhập; so dòng trước và sau |
| 6 | Database: duyệt và trả lại song song nhiều lượt, đúng 1 lượt thành công. Go: `lastVersion` cũ thì 409. Trình duyệt: hai Head, câu báo hiện và lý do đang gõ còn nguyên |
| 7 | So chữ hiển thị của 4 tab trước và sau, như lát 1, 2 |

Thêm: chạy lại kịch bản lát 1, 2 để bắt hồi quy; giao diện sáng / tối, rộng 1920, 1366, 375.
Chạy trên container tạm `qspro_gotest` và database tạm, không đụng `qspro_dev`.

### Rủi ro

- Phải chạy migration 0112 trước khi khởi động server mới, nếu không tab Nhiệm vụ báo lỗi thiếu cột.
- Head bấm nhầm Duyệt hoặc dán nhầm link thì không sửa lại được trong app.
- Chưa có thông báo (lát 4): người làm phải tự mở tab mới biết việc bị trả lại.

Đã duyệt: 2026-12-25 (người dùng: "duyệt plan lát 3, bắt đầu code đi")

## B3. Code

**File đã đổi**

- Database: `infra/db/migrations/0112_marketing_task_review.sql`, `infra/db/schema.sql` (chỉ phần của hai bảng Marketing), `db-map.json`.
- Backend `modules/marketing/`: mới `service_review.go`, `service_review_test.go`; sửa `service_work.go`, `service.go`, `service_create.go`, `model.go`,
  `repository.go`, `postgres.go`, `handler.go`, `fake_test.go`, `service_work_test.go`; `tests/integration/marketing_test.go`; `backend/docs/API.md`.
- Frontend `pages/Marketing/`: `MktTaskExtras.jsx`, `MktTaskDrawer.jsx`, `MktSubmit.jsx`, `api.js`, `mktDemo.css`; sau review thêm `Marketing.jsx`, `lib/useMktTask.js`.
- `docs/03-san-pham/roadmap.md` (N69), `chi-co-giao-dien.md`.

**Khác plan**

- `ck_marketing_tasks_posted` chặt hơn plan: việc chưa đăng thì các cột đăng bài phải trống.
- Sửa kết quả mong đợi của `TestNopDuyet` (test có sẵn): bản nộp có thêm khoá `review`, đúng như phần API trong plan.
- `allowLead` nhận câu báo: từ chối duyệt và từ chối giao việc nói khác nhau.
- Người khác đánh dấu Đã đăng trước: ô link biến mất theo trạng thái nên link đang gõ mất (lý do trả lại thì còn).

## B4. Kiểm chứng

```
$ DOTENV=0 node .claude/hooks/validate.mjs
✓ Guard: giao diện QS · kiến trúc · thư viện   ✓ Guard: Git Diff   ✓ Test của guard   ✓ Định dạng .claude
✓ Build frontend   ✓ Test HR   ✓ Go: gofmt   ✓ Go: vet   ✓ Go: build   ✓ Go: test
ĐẠT: 10/10 bước.
```

Database tạm, container riêng, có `-race`:

```
$ go test -race -count=1 -p 1 -v -run 'TestMarketing' ./tests/integration
--- PASS: TestMarketingGiaoViec_DB (0.30s)
--- PASS: TestMarketingLamViec_DB (1.49s)
--- PASS: TestMarketingDuyet_DB (1.01s)

$ go test -count=1 -p 1 ./... -skip TestAssistantCRUD_ProposeVsExecute_Repro    # trước khi sửa theo review, so với bản gốc b73a551
hỏng ở bản mới 66, bản gốc 66; không có mục nào chỉ hỏng ở bản mới
```

66 mục đó hỏng ở cả hai bản: database tạm chỉ có schema, không có dữ liệu.
Migration 0112 chạy sạch từ schema 0111; `schema.sql` mới nạp được, dump lại khớp.

Trình duyệt thật (Chrome, database tạm), chạy lại sau khi sửa theo review:

```
kịch bản lát 3: 25/25 ĐẠT      hồi quy lát 1, 2: 25/25 ĐẠT      sửa việc (2b): 16/16 ĐẠT
4 tab còn lại so với bản gốc b73a551 (AC14): giống hệt 14/14
```

Lượt đầu hồi quy hỏng 1 mục "gõ @ chọn được người": kịch bản gõ trong vòng 150 ms sau khi rời ô, lúc danh sách gợi ý còn hẹn giờ đóng (code có từ trước).
Thêm chờ 400 ms trong kịch bản thì đạt.
Đã xem ảnh: sáng, tối, 1920, 1366, 375. Chưa thử cỡ chữ lớn và thu phóng 90%.

## B5. Review

Người review: subagent `feature-reviewer` (chỉ đọc, session mới), 1 vòng. Không có lỗi nặng, 1 vừa, 3 nhỏ; đã sửa cả 4.

| # | Mức | Phát hiện | Xử lý |
| --- | --- | --- | --- |
| 1 | vừa | Đóng popup khi đang gõ lý do trả lại hoặc link bài: mất chữ, không hỏi | Đã sửa: hỏi "Bỏ chữ đang gõ, chưa gửi?" |
| 2 | nhỏ | Gặp 409 thì popup cập nhật nhưng thẻ ở danh sách vẫn ở cột cũ | Đã sửa: tải lại cả danh sách |
| 3 | nhỏ | Đóng popup lúc lệnh duyệt đang gửi rồi lỗi: không ai thấy câu báo | Đã sửa: hiện báo nhanh kèm tên việc |
| 4 | nhỏ | Quay lui migration 0112 xong không chạy lại được nếu còn việc Đã đăng | Đã sửa hướng dẫn quay lui trong file |

Test thêm theo review: quản trị công ty duyệt / trả lại / đăng qua HTTP; super duyệt, đăng; người viết content đánh dấu đăng; lý do 1000 và link 2000 ký tự;
kiểm "không ghi gì" ở mọi trạng thái bị từ chối.
Phần sửa sau review: tự đọc lại diff và chạy lại B4, chưa qua subagent lần hai. Giao diện chỉ có kịch bản chạy tay, chưa có test trong repo.

## B6. Report

Head duyệt kèm 1 đến 5 sao hoặc trả lại kèm lý do; người làm nộp bản mới, bản cũ và lý do còn nguyên; việc đã duyệt phải có link mới sang Đã đăng.
AC3 (duyệt), AC7, AC8, AC10, AC12, AC14 đạt. Roadmap: N69 vẫn 🟡. Phải chạy migration 0112 trước khi khởi động server mới.
Chưa viết `report.md`, giữ theo yêu cầu người dùng ở lát 1.
