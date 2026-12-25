# Lát 1: Quản trị chọn lead; lead tạo việc, người được giao thấy việc ở máy khác

- AC liên quan: AC1, AC3 (phần tạo), AC4, AC10, AC13, AC14

## B1. Requirement

### Hiện trạng (đã đọc code)

- Backend chưa có gì cho Marketing. Toàn bộ việc nằm ở `localStorage` khoá `dezonMktDemo.v1` (`lib/mktEngine.js`), kèm dữ liệu mẫu Lark.
- Bốn tab dùng chung một `state`: Nhiệm vụ, Hiệu suất, Chi phí, Nhân sự & thiết lập. Hiệu suất và Chi phí tính từ `state.tasks`.
- Nút Tạo task hiện cho `admin`, `subadmin`, `super`, chỉ kiểm ở client.
- Danh mục quyền `marketing/tasks` có `view, create, edit, delete`: đủ dùng, không thêm thao tác mới.
- Quyền kiểu cũ (`legacyStaff`) cấp mọi thao tác, nên nhân viên cũ có Marketing đang có sẵn Tạo: phải bỏ, không thì tự thành lead (trái AC4).
  Bản sao ở client (`legacyStaffSet`) cũng vậy: admin mở sửa quyền rồi Lưu là cấp nhầm.

### Quyền

Người dùng quyết định 2026-12-25: **không thêm ô Duyệt; lead = người có ô Tạo** ở Marketing > Nhiệm vụ, chỉ lead mới tạo được việc.

| Ai | Xem việc | Tạo việc |
| --- | --- | --- |
| Super (đã chọn công ty), quản trị công ty (`admin`) | có | có |
| Nhân viên, `subadmin` được tick Tạo | có | có |
| Nhân viên, `subadmin` chỉ có Xem | mọi việc của công ty | 403 |
| Phân quyền kiểu cũ có Marketing | có | 403 |
| Không có quyền xem tab | 403 | 403 |
| Công ty khác | không thấy | chỉ tạo được trong công ty mình |

### Tạo việc: input và validate (máy chủ quyết định)

| Trường                   | Bắt buộc | Luật                                                                          | Lỗi 400                                                                |
| ------------------------ | -------- | ----------------------------------------------------------------------------- | ---------------------------------------------------------------------- |
| title                    | có       | bỏ khoảng trắng đầu cuối, 1 đến 300 ký tự                                     | Thiếu tên việc / Tên việc tối đa 300 ký tự                             |
| page                     | có       | thuộc danh sách page có sẵn (12 page)                                         | Page không hợp lệ                                                      |
| type                     | có       | post, video, long (không có Buổi quay)                                        | Loại việc không hợp lệ                                                 |
| assignees                | có       | 1 đến 20 người, bỏ trùng; đang hoạt động, cùng công ty, phòng Marketing / MKT | Chọn ít nhất 1 người làm / Người được giao không thuộc phòng Marketing |
| deadline                 | có       | YYYY-MM-DD, ngày có thật; cho phép ngày đã qua                                | Deadline không hợp lệ                                                  |
| contentBy                | không    | cùng luật với người làm; được trùng người làm                                 | Người viết content không thuộc phòng Marketing                         |
| publishDate, publishTime | không    | ngày hợp lệ; giờ HH:MM; có giờ thì phải có ngày                               | Lịch đăng không hợp lệ                                                 |
| description              | không    | tối đa 5000 ký tự                                                             | Mô tả tối đa 5000 ký tự                                                |

Kết quả: việc ở trạng thái Cần làm, người tạo và công ty lấy từ phiên đăng nhập, không nhận từ client.

### Trường hợp lỗi và edge case

- Super chưa chọn công ty: danh sách rỗng; tạo thì 400 "Chọn công ty...".
- Bấm Tạo hai lần nhanh: nút khoá khi đang gửi. Lỗi: giữ nguyên dữ liệu đang nhập, hiện câu lỗi.
- Phòng Marketing chưa có tài khoản: báo cách đặt phòng ban, khoá nút Tạo.
- Người được giao bị khoá / đổi phòng sau đó: việc vẫn hiện tên. Xoá tài khoản: giữ tên đã lưu.
- Đang tải, lỗi (nút Thử lại), chưa có việc, lọc không ra: bốn trạng thái khác nhau. Tải lỗi không hiện số 0.
- "Xem với vai trò" chỉ đổi người dùng để lọc "Việc của tôi"; người tạo luôn là người đang đăng nhập.
- Đổi công ty (super, Mod): tải lại, bỏ kết quả về trễ của công ty cũ.

### Tiêu chí nghiệm thu của lát

1. Lead tạo việc; người được giao đăng nhập ở trình duyệt khác thấy việc ở Cần làm (AC1).
2. Không phải lead: không có nút Tạo, gọi thẳng API bị 403, không có dòng nào được ghi (AC3).
3. Admin tick / bỏ tick Tạo thì quyền lead đổi theo; nhân viên kiểu cũ không thành lead, kể cả sau khi mở hộp sửa quyền (AC4).
4. Người xem tab thấy mọi việc của công ty; công ty B không thấy và không giao được cho người công ty A (AC10).
5. Tab Nhiệm vụ không còn dữ liệu mẫu, có trạng thái trống và lỗi + Thử lại (AC13).
6. Hiệu suất, Chi phí, Nhân sự & thiết lập, Chi tiêu quảng cáo: số liệu giống hệt trước khi sửa (AC14).

## B2. Plan

### Quyết định chính

1. **Lead = `create` ở `marketing/tasks`** (người dùng chọn). Không đổi danh mục quyền, không sửa quyền đã lưu. Lát 3 duyệt / trả lại cũng theo ô này.
2. **Phân quyền kiểu cũ chỉ còn Xem** ở tab này: `legacyStaff` (Go) và `legacyStaffSet` (client) bỏ Tạo, Sửa, Xoá. Tab Marketing khác giữ nguyên.
3. **`subadmin` (nhãn "Admin phụ (cũ)", không tạo mới nữa)** phải được tick Tạo mới là lead.
4. **Page và loại việc**: máy chủ giữ danh sách có sẵn và trả kèm danh sách việc. Lát 6 đổi nguồn sang bảng theo công ty mà không phải đổi client.
5. **Tách khỏi dữ liệu mẫu**: tab Nhiệm vụ đọc API qua hook riêng; `state` cũ giữ nguyên cho ba tab kia, không ghi việc thật vào đó.
6. **Chưa tạo bảng lịch sử, bấm giờ, sản phẩm**: thêm ở lát cần tới. Người tạo + thời điểm tạo đã lưu trên việc.

### Database: `infra/db/migrations/0110_marketing_tasks.sql`

- `marketing_tasks`: company_id, title, page_key, type_key, status (6 trạng thái, mặc định `todo`), deadline, publish_date, publish_time,
  description, created_by (SET NULL), created_by_name, created_at, updated_at. Index `(company_id, deadline)`, `(created_by)`.
- `marketing_task_members`: task_id (CASCADE), user_id (SET NULL), user_name, member_role (`doer` / `content`). Duy nhất `(task_id, user_id, member_role)`.
- Có khối kiểm trước, xác minh sau, cách quay lui.
- Tên trong code: `mk_cong_viec`, `mk_cong_viec_nguoi`; thêm `db-map.json`, `TenantTables`; sinh lại `schema.sql`.

### API (module mới `backend/internal/modules/marketing`)

| Route                           | Quyền      | Trả về                                                                   |
| ------------------------------- | ---------- | ------------------------------------------------------------------------ |
| `GET /api/v1/marketing/tasks`   | xem tab    | `{tasks, pages, types, canCreate}`, tối đa 2000 việc, deadline mới trước |
| `GET /api/v1/marketing/members` | lead       | `{members: [{id, username, name}]}`                                      |
| `POST /api/v1/marketing/tasks`  | lead       | việc vừa tạo; ghi việc và người làm trong một transaction                |

### File và thứ tự

1. Quyền: `access/grants.go`, test; `frontend/.../admin/accessUtil.js`.
2. Migration 0110, `schema.sql`, `db-map.json`, `postgres.go` (`TenantTables`).
3. Module `marketing`: `model.go`, `service.go`, `repository.go`, `postgres.go`, `handler.go`, test; nối ở `server/routes.go`; `backend/docs/API.md`.
4. Frontend `pages/Marketing/`:
   - `api.js`: 3 hàm gọi API. Mới: `lib/taskModel.js` (lọc, nhóm, trễ hạn), `lib/useMktTasks.js` (tải, thử lại, tải lại khi quay về cửa sổ).
   - `MktTasksTab.jsx`: vẽ từ việc thật, thêm trạng thái tải / lỗi / trống.
   - `MktModals.jsx`: hộp Tạo chọn nhiều người làm + người viết content; bỏ thêm page / loại, Buổi quay (để lát 6 hoặc ngoài phạm vi).
   - `MktTaskDrawer.jsx`: còn phần chỉ xem; bấm giờ, nộp, duyệt, trao đổi, sửa, xoá thêm lại ở lát 2, 3, 5, 6.
   - `Marketing.jsx`: bỏ thao tác trên việc mẫu, thanh bấm giờ và chuông mẫu (chuông thật ở lát 4); nút Tạo theo `canCreate`.
5. `docs/03-san-pham/roadmap.md` (file có sẵn, quy tắc repo bắt buộc): thêm mục, trạng thái 🟡.

Dùng lại: mẫu module `calendar` (transaction, kiểm quyền, test cách ly A / B), `contracts.AccessChecker`, `request` của `http.js`,
`DatePicker`, các class `mk-` sẵn có. Không thêm thư viện.

### Test

| Tiêu chí | Test                                                                                                                                                    |
| -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1        | Go: tạo rồi đọc lại bằng tài khoản được giao (service + database). Trình duyệt: hai phiên, hai tài khoản                                                |
| 2        | Go: staff, subadmin thiếu Tạo, chưa đăng nhập bị từ chối và kho không có dòng mới. Trình duyệt: không có nút                               |
| 3        | Go: `legacyStaff("marketing")` ở tasks chỉ có `view`, tab khác không đổi; tick / bỏ Tạo thì quyền đổi theo. Script Node so `legacyStaffSet` |
| 4        | Go trên database: công ty B không thấy việc của A, không giao được cho người của A                                                                      |
| 5        | Trình duyệt: công ty trống; tắt server để thấy lỗi, bật lại rồi Thử lại                                                                                 |
| 6        | So chữ hiển thị của 4 tab trước và sau khi sửa, cùng một `localStorage`                                                                                 |
| Validate | Go: từng dòng trong bảng luật                                                                                                                           |

Test database chạy trên container tạm `qspro_gotest` như `project.md`. Trình duyệt chạy trên database tạm, không đụng `qspro_dev`.

### Rủi ro

- `Marketing.jsx` và ngăn chi tiết bị cắt nhiều; nhánh đang có người khác làm giao diện ("xong 1/3") nên dễ xung đột khi gộp.
- Thao tác mẫu đã lưu trong trình duyệt ở tab Nhiệm vụ không còn xem được, nhưng vẫn nằm trong số liệu Hiệu suất, Chi phí.
- Tài khoản gắn vai trò tự tạo: quyền nằm ở vai trò, chỉ Super sửa được. Admin công ty không bật / tắt lead riêng cho tài khoản đó.
- Tài khoản đã được phân quyền riêng và đang có ô Tạo sẽ là lead ngay (database dev có 1 tài khoản như vậy). Không muốn thì bỏ tick.

Đã duyệt: 2026-12-25 (người dùng chọn lead = ô Tạo, rồi gọi lại lệnh build lát 1 khi được hỏi duyệt plan)

## B3. Code

**File đã đổi**

- Quyền: `access/grants.go` (`legacyStaffLimit`), `access/service_test.go`, `QS/components/admin/accessUtil.js`.
- Database: `infra/db/migrations/0110_marketing_tasks.sql`, `infra/db/schema.sql` (chỉ thêm 310 dòng của 2 bảng mới), `db-map.json`, `database/postgres.go` (`TenantTables`).
- Backend: module mới `modules/marketing/` (model, service, service_create, repository, postgres, handler, 2 file test), `server/routes.go`,
  `tests/integration/marketing_test.go`, `backend/docs/API.md`.
- Xoá công ty: `companies/model.go` (`tenantTablesOrder`), `companies/service_test.go` (danh sách kỳ vọng).
- Frontend `pages/Marketing/`: `Marketing.jsx`, `api.js`, `MktTasksTab.jsx`, `MktTaskDrawer.jsx`, `MktModals.jsx`, `MktCommon.jsx`, `mktEngine.js`, `mktDemo.css`;
  mới `lib/taskModel.js`, `lib/useMktTasks.js`.

**Khác plan**

- Thêm `companies/model.go`: plan sót. Bảng theo công ty phải nằm trong danh sách dọn khi xoá công ty.
- `uq_marketing_task_members_content`: database chặn 2 người viết content cho một việc.
- Danh sách đang mở lưu ở khoá mới `ui.taskList`, lần đầu là "Việc của tôi"; khoá `ui.list` cũ của bản mẫu làm thành viên mở ra "Team THẦU".
- Nhãn tuần hiện đến Chủ nhật (trước đến thứ 7) vì deadline có thể rơi vào Chủ nhật.
- "Đã hoàn thành" không còn giới hạn 30 ngày: chưa lưu thời điểm hoàn thành, lát 3 mới có.
- Gỡ các hàm chỉ phục vụ việc mẫu trong `mktEngine.js`, `MktCommon.jsx`. CSS bấm giờ, sao, trao đổi còn giữ cho lát 2, 3, 5.
- Chưa cập nhật `schema-hien-hanh.md`, `erd.md`, `data-dictionary.md`: không có trong plan đã duyệt.

**Lỗi tự tìm ra khi kiểm chứng, đã sửa**

1. Bấm "Nhập tiếp" lại gửi luôn biểu mẫu và tạo việc: React dùng lại nút đó làm nút "Tạo". Sửa bằng `key` riêng.
2. Super "Xem như" công ty khác bị báo "Chọn công ty": trang dựa vào `ss.congTy`, vốn rỗng ở chế độ này. Sửa: lấy công ty như máy chủ (`readViewAs()` rồi `congTyId`).
3. Thiếu 2 bảng mới trong `tenantTablesOrder`: hai test có sẵn của gói `companies` báo hỏng. Đã thêm, bảng con trước bảng cha.

## B4. Kiểm chứng

Test Go không cần database, build, lint (`validate.mjs`, sau khi sửa 3 lỗi trên, trước review):

```
$ DOTENV=0 node .claude/hooks/validate.mjs
✓ Guard: giao diện QS · kiến trúc · thư viện   ✓ Guard: Git Diff   ✓ Test của guard   ✓ Định dạng .claude
✓ Build frontend   ✓ Test HR   ✓ Go: gofmt   ✓ Go: vet   ✓ Go: build   ✓ Go: test
ĐẠT: 10/10 bước.          # chạy lại đầy đủ sau review, trước khi commit: vẫn 10/10
```

Test có database (container tạm, `qspro_gotest`):

```
$ go test -count=1 -p 1 -v -run 'MarketingGiaoViec' ./tests/integration      # chạy lại sau khi sửa
--- PASS: TestMarketingGiaoViec_DB (0.29s)

$ go test -count=1 -p 1 ./...    # so với bản gốc e7ff98e chạy cùng lúc trên database tạm khác
chỉ hỏng ở bản mới: TestDeleteCongTyOrder (lỗi 3, đã sửa)
```

Các test khác hỏng ở cả hai bản: database tạm chỉ có schema, không có dữ liệu.
Không chạy được: lượt `./...` có database thứ hai (sau khi sửa) bị ngắt giữa chừng, dừng sau gói `marketing`.

Trình duyệt thật (Chrome, database tạm, 8 tài khoản giả của 3 công ty), lượt cuối 29/29 mục đạt, gồm:

```
ĐẠT  Nhập tiếp không gửi biểu mẫu
ĐẠT  máy chủ lỗi: báo và giữ dữ liệu
ĐẠT  bấm 3 lần chỉ 1 việc
ĐẠT  lần đầu mở là Việc của tôi
ĐẠT  người được giao thấy ở Cần làm
ĐẠT  a.my gọi thẳng: 403, không ghi
ĐẠT  kiểu cũ: xem được, không có nút Tạo
ĐẠT  B không thấy việc của A
ĐẠT  B không giao được cho người của A
ĐẠT  super xem như B: vào được, không thấy việc của A
ĐẠT  lỗi mạng: báo lỗi, không hiện số 0, không nút Tạo
ĐẠT  admin tick Tạo: a.vu thành lead
ĐẠT  admin bỏ tick: hết lead
```

Chạy lại phần vừa đổi: gói `companies`, `access`, `marketing`, `database` đạt; trình duyệt cũ còn lưu "Team THẦU" vẫn mở "Việc của tôi",
nhãn tuần đến Chủ nhật, nhớ danh sách đã chọn khi tải lại.

Bốn tab còn lại (AC14), chữ hiển thị trước và sau khi sửa, 2 tài khoản x 2 bộ dữ liệu:

```
tab khác: giống hệt 14
```

## B5. Review

Người review: subagent `feature-reviewer` (chỉ đọc, session mới), 1 vòng. **Không có lỗi nặng, 5 lỗi nhỏ.** Người dùng yêu cầu chỉ sửa lỗi nặng, nên chưa sửa code.

| # | Mức | Phát hiện | Xử lý |
| --- | --- | --- | --- |
| 1 | nhỏ | `Marketing.jsx:153`: nạp phân quyền (`/access/me`) lỗi thì tab đứng ở "Đang tải việc…", không có Thử lại (hở AC13). Đã tái hiện trên trình duyệt | Chưa sửa; sửa ở lát 2 |
| 2 | nhỏ | `access/service.go:927` `PinGrantedBy`: dòng quyền máy tự ghi từ quyền kiểu cũ trước đây có sẵn Tạo, tài khoản đó thành lead ngay | Không sửa code; đếm `access_grants`, `access_roles` có Tạo ở `marketing/tasks` trước khi deploy |
| 3 | nhỏ | `marketing/model.go` `assignable`: giao được cho người phòng Marketing không có quyền xem tab, họ không thấy việc | Đúng spec; cần người dùng chọn (cảnh báo / loại / chấp nhận) |
| 4 | nhỏ | `useMktTasks.js` `added`: đổi công ty ở tab trình duyệt khác đúng lúc đang tạo thì có thể đứng ở "Đang tải" tới lần focus sau; không lộ dữ liệu | Ghi lại |
| 5 | nhỏ | `validDay` nhận năm 0000, Postgres từ chối bằng câu lỗi thô; chỉ khi gọi thẳng API | Ghi lại |

Ba vùng trọng tâm: quyền khớp giữa server và client (ngoài #1, #2); không thấy đường lộ dữ liệu giữa các công ty, kể cả "Xem như"; xoá công ty đúng thứ tự.

Test còn hở (chưa thêm): rollback khi ghi người làm lỗi; super "Xem như" / Mod / tài khoản gắn vai trò ở tầng HTTP; script Node so `legacyStaffSet` với Go
(mới so một lần trên trình duyệt, chưa thành test trong repo); xoá công ty trên database.

Thử tay thêm, xoá một công ty có việc Marketing trên database tạm (việc, người của công ty bị xoá | của công ty khác):

```
trước: 1|2|4|12
sau:   0|0|4|12; còn công ty: 0
```

## B6. Report

Lead (ô Tạo ở phân quyền) giao việc cho thành viên phòng Marketing; người được giao thấy việc ở máy khác, việc nằm riêng theo công ty.
AC1, AC3 (tạo), AC4, AC10, AC14 đạt; AC13 còn hở khi nạp phân quyền lỗi (B5 #1). Roadmap: N69 🟡. Chưa viết `report.md` theo yêu cầu người dùng.
