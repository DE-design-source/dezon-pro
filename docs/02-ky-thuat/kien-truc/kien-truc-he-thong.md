# Kiến trúc hệ thống QS Pro

| Mục | Giá trị |
|-----|---------|
| Cập nhật | 2026-12-31 |
| Commit | `7f05f16` (nhánh `quangba`) |
| Sinh bởi | `/architecture` - chạy lại lệnh để cập nhật, đừng sửa tay |
| Sơ đồ đẹp (HTML) | [docs/06-design/kien-truc/index.html](../../06-design/kien-truc/index.html), 8 sơ đồ |

Tám sơ đồ:
[D1 Tổng quan](../../06-design/kien-truc/d1-tong-quan.html) ·
[D2 Tầng backend](../../06-design/kien-truc/d2-tang-backend.html) ·
[D3 Bản đồ module](../../06-design/kien-truc/d3-ban-do-module.html) ·
[D4 Website gọi backend](../../06-design/kien-truc/d4-frontend-backend.html) ·
[D5 Triển khai](../../06-design/kien-truc/d5-trien-khai.html) ·
[D6 Đọc và ghi](../../06-design/kien-truc/d6-doc-va-ghi.html) ·
[D7 Luồng báo giá](../../06-design/kien-truc/d7-luong-bao-gia.html) ·
[D8 Vòng đời dữ liệu](../../06-design/kien-truc/d8-vong-doi-du-lieu.html)

Viết tắt trong tài liệu: `modules/` = `backend/internal/modules/`, `database/` = `backend/internal/platform/database/`.
Mọi nhận định lấy từ việc đọc code, không chạy server hay truy vấn database.

## 1. Tóm tắt

Hệ thống có **ba website** dùng chung **một server Go**, **một database PostgreSQL** và **một bảng tài khoản**:

| Website | Thư mục | Dành cho | Địa chỉ | Tình trạng |
|---|---|---|---|---|
| Dezon Pro | `frontend/` | Nhân viên các công ty | https://pro.dezon.vn | Đang chạy thật |
| Báo giá NCC | `baogia/` | Nhà cung cấp nhận yêu cầu và gửi giá | máy phát triển, cổng 5174 | Chưa triển khai theo `infra/` |
| Website Dezon | `quangba/` | Xem đơn vị thiết kế, nhà cung cấp, dự án, sản phẩm (phải đăng nhập) | máy phát triển, cổng 5175 | Chưa triển khai theo `infra/` |

- Mỗi website đăng nhập riêng, vì trình duyệt giữ token theo từng địa chỉ. Tài khoản thì dùng chung.
- Production chạy trên một VPS CloudFly bằng Docker Compose. Caddy là cửa vào duy nhất. Production đang ở commit nào: chưa xác minh.
- Dữ liệu nghiệp vụ nằm trong PostgreSQL 17: 126 bảng và 1 view. Ảnh, tài liệu nằm trên ổ đĩa (`UPLOAD_DIR`). Tệp chat nằm trên MinIO.
- Server có 28 module nghiệp vụ. Module gọi nhau qua 81 interface trong `shared/contracts`, nối tập trung ở `routes.go`.
- Cổng cũ `/api/:fn` đóng băng ở 80 hàm. Tính năng mới đi qua 346 route REST chỉ bản Go.

Hệ thống ngoài đều tuỳ chọn: Lark, Google Gemini, SMTP, Web Push, Vua Thầu, dezon.vn (mục 8).

## 2. Tổng quan (D1)

```mermaid
flowchart LR
  U1[Nhân viên] --> F["Dezon Pro (frontend/)"]
  U2[Nhà cung cấp] --> B["Báo giá NCC (baogia/)<br/>chưa triển khai theo infra/"]
  U3[Người xem có tài khoản] --> Q["Website Dezon (quangba/)<br/>chưa triển khai theo infra/"]
  F -->|"qua Caddy, cùng địa chỉ"| A["Server Go :3000"]
  B -.->|"khác địa chỉ, cần CORS_ORIGINS"| A
  Q -.->|"cùng địa chỉ qua proxy của Vite"| A
  A --> P[(PostgreSQL 17)]
  A --> D[("Ổ đĩa UPLOAD_DIR")]
  A -->|"cấp URL ký sẵn"| M[("MinIO - tệp chat")]
  F -->|"tải tệp chat thẳng"| M
  A -.->|"tuỳ chọn"| X["Lark, Gemini, SMTP, Web Push"]
  classDef off stroke-dasharray: 5 5
  class B,Q off
```

| Thành phần | Công nghệ | Vai trò | Bắt buộc / tuỳ chọn |
|---|---|---|---|
| Dezon Pro (`frontend/`) | React 18, Vite 5 | Giao diện làm việc của nhân viên | Bắt buộc; `VITE_API_URL` nạp lúc build (`infra/docker/frontend.Dockerfile:14`) |
| Báo giá NCC (`baogia/`) | React, Vite | Nhà cung cấp nhập và gửi giá; kèm 5 trang chép từ QS | Riêng lẻ. `VITE_API_URL` trống thì báo "chưa cấu hình" (`baogia/src/api/http.js:7`) |
| Website Dezon (`quangba/`) | React, Vite | 5 trang chép từ QS trong khung website, không có phần báo giá | Riêng lẻ. `VITE_API_URL` trống thì gọi cùng địa chỉ (`quangba/src/api/http.js:7`) |
| Caddy (`web`) | caddy 2.10 | HTTPS, phục vụ React, chuyển đường dẫn backend, tên miền riêng cho MinIO | Bắt buộc (`DOMAIN`, `ACME_EMAIL`, `S3_DOMAIN`); `WWW_DOMAIN` tuỳ chọn |
| Server Go (`api`) | Go 1.25, Gin | Toàn bộ nghiệp vụ, REST, cổng cũ, WebSocket chat, job nền | Bắt buộc (`AUTH_SECRET`, `DATABASE_URL`) |
| PostgreSQL (`db`) | postgres:17-alpine | Dữ liệu nghiệp vụ và phiên đăng nhập | Bắt buộc. Thiếu `DATABASE_URL` thì server vẫn bật nhưng `DB.Ok()` = false (`database/postgres.go:234`) |
| Ổ đĩa uploads | volume `uploads` | Ảnh, tài liệu (tối đa 300 MB một file), ghi âm Kinh doanh; phục vụ công khai ở `/files/*` | Luôn bật (`UPLOAD_DIR`, `backend/internal/config/config.go:141`) |
| MinIO (`minio`) | MinIO tự build | Tệp chat | Tuỳ chọn ở server (`CHAT_S3_ENDPOINT`, `backend/internal/config/config.go:168`); compose bật sẵn |
| Gemini | REST + Live API | Phân tích khách, gợi ý khi Live, Dezbot QS, huấn luyện giọng | Tuỳ chọn (`GEMINI_API_KEY`, `backend/internal/server/routes.go:270`) |
| Redis | - | Chỉ đếm giới hạn số lần gọi | Tuỳ chọn (`REDIS_URL`); không có trong compose |
| SMTP, Web Push | net/smtp, VAPID | OTP email và thông báo đẩy của chat | Tuỳ chọn (`SMTP_HOST`, `CHAT_VAPID_*`) |

## 3. Backend (D2, D6)

### 3.1 Các tầng

```mermaid
flowchart TD
  G["Lớp chung: recovery, CORS, RateLimit, thân JSON 30 MB, /files, file nhúng"] --> R1["POST /api/:fn<br/>80 hàm, đóng băng"]
  G --> R2["/api/v1: AppVer, Auth, Tenant, Require*<br/>426 route = 80 + 346"]
  G --> R3["9 route gốc"]
  R1 --> MOD["28 module nghiệp vụ"]
  R2 --> MOD
  R3 --> MOD
  MOD --> C["shared/contracts<br/>81 interface"]
  MOD --> DB["platform/database<br/>dịch tên + lọc công ty (98 bảng)"]
  MOD --> PL["platform: storage, objstore, mailer, webpush, gemini"]
  DB --> PG[(PostgreSQL)]
```

Server khởi động (`backend/cmd/api/main.go`): đọc `.env`, nạp cấu hình, nối Redis nếu có, dựng server, bật job nền, bật worker tin hẹn giờ của chat, rồi mở cổng.
Khi tắt (`backend/internal/server/server.go:330-345`): xả kết nối chat (tối đa 5 giây), chờ request đang dở (tổng 15 giây), chạy các hàm dừng, đóng database và Redis.

Các lệnh khác trong `backend/cmd/`:

| Lệnh | Việc |
|---|---|
| `migrate` | Chạy `infra/db/migrations` có checksum; có `--status`, `--baseline`, `--url` |
| `vapid` | Sinh khoá Web Push |
| `fixbg` | Chạy một lần: đổi nền đen của ảnh JPEG thành trắng |
| `marketing-import` | Chạy một lần: nhập việc Marketing cũ từ Lark |

**Lớp trung gian, đúng thứ tự chạy** (`backend/internal/server/server.go:104-134`):

| Thứ tự | Lớp | Khi nào chạy | Ghi chú |
|---|---|---|---|
| 1 | `recovery()` | Luôn (`server.go:104`) | Lỗi bất ngờ thành 500 |
| 2 | `CORS` | Khi có `CORS_ORIGINS` (`server.go:106`) | Cho 3 header: `Authorization`, `Content-Type`, `x-view-company`. Danh sách này cũng là nơi được mở WebSocket chat |
| 3 | `RateLimit` | Khi `RATE_LIMIT_RPS` > 0 (`server.go:109`) | Đếm theo IP |
| 4 | `DrainBody`, `JSONBody` | Luôn (`server.go:114-115`) | Thân JSON tối đa 30 MB (`backend/internal/middleware/body.go:22`) |
| 5 | `uploads` | Luôn (`server.go:117`) | `GET /files/*`, công khai |
| 6 | `embeddedAssets` | Luôn (`server.go:120`) | Logo, 7 file `*-spec.js`, 2 file mẫu `.xlsx` |
| 7 | `static` | Khi đặt `STATIC_DIR` (`server.go:122`) | Mặc định tắt |
| 8 | `AppVer`, `Auth`, `Tenant` | Nhóm `/api/v1` (`backend/internal/server/routes.go:88`) | `Auth` chỉ nhận diện. Việc chặn do `Require*` ở từng route (`backend/internal/middleware/rbac.go:43-79`) |
| - | `Registry.Handle` | `POST /api/:fn` (`routes.go:83`) | Tự nhận diện, tự kiểm quyền (`backend/internal/server/rpc/rpc.go:272`) |

**Số route.** Cổng cũ 80 hàm, 80 route REST tương ứng, 9 route gốc: cả ba đều đóng băng và có test giữ (`backend/internal/server/wiring_test.go:82-132`).
346 route chỉ bản Go chia theo quyền:

| Login | SelfAuth (chat) | Super | Admin | Public | Admin hoặc Super |
|---|---|---|---|---|---|
| 210 | 68 | 31 | 22 | 14 | 1 |

### 3.2 Đường đọc: mở dòng bóc tách của một dự án

```mermaid
flowchart LR
  A["Trình duyệt<br/>GET /projects/:id/lines"] --> B["Auth: token thành người dùng<br/>Tenant: gắn công ty"]
  B --> C["takeoff.GetLinesFor"]
  C --> D["db.Select: dịch tên,<br/>thêm điều kiện công ty"]
  D --> E[(quotation_lines)]
  E --> F["Che số theo quyền"]
  F --> G["{ok, result}"]
```

1. Trình duyệt gọi `getLines` (`frontend/src/pages/QS/api/qsApi.js:81`). Hàm `request` gắn `Authorization: Bearer <qs_token>` và `x-view-company` nếu đang xem công ty khác (`frontend/src/pages/QS/api/http.js:43-51`).
2. Caddy thấy `/api/*` thì chuyển sang `api:3000` (`infra/deploy/Caddyfile:28-31`).
3. `Auth` đổi token thành người dùng. Phiên nằm trong PostgreSQL, có bộ đệm 30 giây trong bộ nhớ (`modules/auth/service_session.go:164`, `modules/auth/model.go:19`).
4. `Tenant` ghi công ty vào ngữ cảnh của request (`backend/internal/middleware/tenant.go:31`).
5. Route chỉ đòi đăng nhập (`modules/takeoff/handler.go:64-68`), rồi gọi `GetLinesFor` (`modules/takeoff/item_scope.go:114`).
6. Tầng dữ liệu (`database/postgres.go:448`) dịch `db_bao_gia` thành `quotation_lines` và tự thêm điều kiện công ty (`database/postgres.go:286`).
7. `VisibleLines` che giá vốn, giá nhà cung cấp theo quyền (`modules/takeoff/item_scope.go:82`).
8. `response.Result` trả `{"ok":true,"result":[...]}` (`backend/internal/shared/response/response.go:111`).

### 3.3 Đường ghi: sửa một dòng bóc tách

```mermaid
flowchart LR
  A["Trình duyệt vẽ trước<br/>PATCH /lines/:id"] --> B["Auth, Tenant"]
  B --> C["accMW: có quyền sửa<br/>ở một tab QS?"]
  C -->|không| X[403]
  C -->|có| D["UpdateLineFor:<br/>chặn cột bị ẩn"]
  D --> E["UpdateLine:<br/>tính lại giá"]
  E --> F["db.Update<br/>có lọc công ty"]
  F --> G["Trả dòng đã tính,<br/>che số theo quyền"]
```

1. Trình duyệt vẽ kết quả ngay bằng `recalcLine_`, rồi gửi các ô đã đổi (`frontend/src/pages/QS/state/store.js:753`, `frontend/src/pages/QS/api/qsApi.js:84`).
2. Route kiểm quyền sửa qua `accMW` (`modules/takeoff/handler.go:79`, `modules/takeoff/access_gate.go:35`).
3. `UpdateLineFor` chặn cột người dùng không được thấy hoặc không được sửa (`modules/takeoff/item_scope.go:204`).
4. `UpdateLine` tính lại giá bằng `calc` (`modules/takeoff/service.go:129`, `modules/takeoff/service.go:232`). Số máy chủ trả về là số cuối cùng.
5. `db.Update` ghi một câu lệnh có điều kiện công ty (`database/postgres.go:596`).

Đường này không mở transaction, không ghi nhật ký và không so phiên bản (xem mục 10).
Việc quan trọng hơn thì có đủ, ví dụ gửi yêu cầu báo giá: ghi trong transaction, sau đó mới ghi nhật ký và báo chuông (`modules/quoterequests/service_sender.go:285-392`).

**Bộ đệm phía server** đều nằm trong bộ nhớ của tiến trình: phiên (30 giây), danh mục sản phẩm (5 phút), kết nối chat. Vì vậy thiết kế hiện tại giả định chỉ có một bản server chạy.

## 4. Module nghiệp vụ (D3)

```mermaid
flowchart TD
  NT["Nền tảng (7)<br/>auth, users, companies, access,<br/>notifications, settings, system"]
  QS["QS và sản phẩm (10)<br/>categories, materials, takeoff, estimates, projects,<br/>quotations, files, paintcolors, purchasing, quoterequests"]
  KD["Kinh doanh và triển khai (5)<br/>sales, delivery, floorplan, calendar, marketing"]
  NB["Nội bộ (2)<br/>hr, it"]
  GT["Giao tiếp, AI, báo cáo (4)<br/>chat, assistant, larkreport, reports"]
  QS -->|"quyền, người dùng, chuông"| NT
  KD -->|"quyền, người dùng, chuông"| NT
  NB -->|"quyền, người dùng, chuông"| NT
  GT -->|"quyền, người dùng"| NT
  KD -->|"dự án, dòng bóc tách"| QS
  GT -->|"Dezbot đọc dữ liệu QS"| QS
  NT -.->|"setter: đổi tên, phạm vi khách"| KD
  NT -.->|"users hỏi vai trò HR"| NB
```

Cách đọc bảng:
- **RPC**: số hàm cổng cũ. **Go**: số route REST chỉ bản Go.
- **Dòng**: số dòng Go, không tính file test.
- **Gọi module nào**: lấy từ khối MODULE WIRING (`backend/internal/server/routes.go:123-249`).

| Module | Nhóm | Làm gì | RPC / Go | Bảng chính (tên DB) | Gọi module nào | Dòng |
|---|---|---|---|---|---|---|
| auth | Nền tảng | Đăng nhập, phiên, tuỳ chọn cá nhân | 6 / 0 | user_sessions, users | users, companies | 1.3k |
| users | Nền tảng | Tài khoản, nhật ký | 7 / 10 | users, audit_logs, platform_mod_companies | access, hr; companies, auth, sales qua setter | 3.7k |
| companies | Nền tảng | Công ty, tự đăng ký, tài khoản nhà cung cấp, nhắc gia hạn | 6 / 8 | companies | users, notifications, access; settings, materials qua setter | 2.8k |
| access | Nền tảng | Phân quyền, vai trò tự tạo, chia sẻ dữ liệu Dezon | 0 / 22 | access_grants, access_roles, dezon_shares, user_product_scopes... | sales, settings qua setter | 7.2k |
| notifications | Nền tảng | Chuông trong app | 4 / 0 | notifications | users | 0.5k |
| settings | Nền tảng | Mặc định toàn hệ thống, loại công ty | 0 / 3 | system_settings | access | 0.8k |
| system | Nền tảng | Module khuôn mẫu, không có route | 0 / 0 | - | - | 0.1k |
| categories | QS | Ngành hàng, hạng mục, file mẫu nhập | 0 / 5 | - (dữ liệu tĩnh) | - | 2.1k |
| materials | QS | Sản phẩm: thêm sửa, duyệt, combo, biến thể, nhập xuất | 20 / 6 | products, product_histories, product_combos, import_drafts, dezon_reviews | users, notifications, access | 7.5k |
| takeoff | QS | Dòng bóc tách, công thức giá, phiếu ghi danh | 6 / 5 | quotation_lines, project_enroll_requests | materials, access, estimates, notifications; projects qua setter | 4.1k |
| estimates | QS | Thư viện công tác (Phần thô) | 7 / 2 | work_items, work_item_histories | materials, users, access | 3.2k |
| projects | QS | Dự án, dữ liệu dự án, nhập từ dezon.vn | 8 / 14 | projects, project_data_entries, project_histories, project_edit_requests | materials, takeoff, users, notifications, access, estimates; sales qua setter | 10.8k |
| quotations | QS | Tờ bìa, xuất báo giá Excel | 4 / 0 | cost_estimate_lines | takeoff, projects, files, access | 5.6k |
| files | QS | Ảnh cũ trên Lark Drive (`GET /media`) | 0 / 0 | - | - | 0.9k |
| paintcolors | QS | Bảng màu sơn theo hãng | 0 / 2 | paint_colors | access | 0.5k |
| purchasing | QS | Đơn mua hàng, đề xuất chiết khấu và thanh toán | 11 / 2 | purchase_orders, purchase_proposals... | notifications, users, access, materials, estimates, takeoff, projects | 2.7k |
| quoterequests | QS | **Mới.** Yêu cầu báo giá giữa công ty và nhà cung cấp | 0 / 14 | quote_requests, quote_request_items | access, takeoff, projects, materials, notifications, users | 3.0k |
| sales | Kinh doanh | Khách, lịch hẹn, nhiệm vụ, AI, ghi âm, mời thầu | 0 / 46 | sales_leads và 9 bảng khác | users, takeoff, projects, delivery, notifications, access | 9.1k |
| delivery | Kinh doanh | Dự án triển khai thiết kế / thi công (không phải giao hàng) | 0 / 18 | delivery_projects và 5 bảng con | projects, access | 1.8k |
| floorplan | Kinh doanh | Mặt bằng mẫu, thư viện nội thất | 0 / 8 | floorplan_libraries, floorplan_samples | access | 0.6k |
| calendar | Kinh doanh | Lịch: sự kiện, khách mời, gộp lịch hẹn và việc | 0 / 9 | calendar_events, calendar_event_guests | access, sales, delivery | 1.5k |
| marketing | Kinh doanh | **Mới.** Việc nội dung, duyệt bài, nhân sự, lương, KPI | 0 / 40 | marketing_tasks và 16 bảng khác | access, notifications, sales, users | 7.4k |
| hr | Nội bộ | Tổ chức, chấm công, đơn từ, lương, tuyển dụng | 0 / 35 | hr_* (22 bảng) | access | 3.7k |
| it | Nội bộ | Phiếu hỗ trợ IT, bình luận, thiết bị | 0 / 11 | it_tickets, it_ticket_comments, it_assets | users, notifications, access | 1.4k |
| chat | Giao tiếp | Nhắn tin, nhóm, tệp, hẹn giờ, đẩy thông báo, WebSocket | 0 / 74 | 16 bảng chat_* (SQL thô) | users, access | 13.6k |
| assistant | Giao tiếp | Dezbot QS bằng Gemini, chỉ đọc, chỉ trả thẻ đề xuất | 0 / 4 | - | access, projects, takeoff, quotations, purchasing, materials, estimates, companies | 15.7k |
| larkreport | Giao tiếp | Kênh Lark theo lịch của từng công ty | 0 / 8 | lark_report_channels | access | 4.3k |
| reports | Giao tiếp | Báo cáo sản phẩm nhập mới gửi Lark | 1 / 0 | đọc products, ghi audit_logs | - | 1.4k |

Tổng: 28 module, 80 hàm cổng cũ, 346 route Go, khoảng 117k dòng Go.

Ghi chú:
- Chỉ gói `categories` được module khác import thẳng: `materials`, `reports`, `larkreport`. Đây là ngoại lệ đã ghi trong `CLAUDE.md`.
- `access` dựng đầu tiên (`routes.go:133`) và được truyền làm `Access` vào 18 module.
- Tên dễ nhầm: `quotation_lines` là dòng **bóc tách**, `cost_estimate_lines` là **tờ bìa**, module `estimates` là **thư viện công tác**.

## 5. Frontend (D4)

```mermaid
flowchart LR
  subgraph DP["Dezon Pro (frontend/)"]
    F1["8 trang thật + 4 trang trộn"]
    F2["10 trang mẫu"]
    CH["Chat"]
  end
  BG["Báo giá NCC (baogia/)"]
  WD["Website Dezon (quangba/)"]
  F1 -->|"Bearer qs_token"| R["REST /api/v1"]
  BG -.->|"Bearer qs_token"| R
  WD -.->|"Bearer qs_token"| R
  CH -->|"token riêng"| WS["WebSocket /api/v1/chat/ws"]
  CH -->|"URL ký sẵn"| M[(MinIO)]
  F1 -.->|"/bao-gia chuyển trang"| BG
  F2 -.-> D["Dữ liệu viết sẵn trong code"]
  classDef off stroke-dasharray: 5 5
  class BG,WD,F2 off
```

### 5.1 Ba website nối với server thế nào

| | Dezon Pro | Báo giá NCC | Website Dezon |
|---|---|---|---|
| Cổng khi phát triển | mặc định của Vite | 5174 (`baogia/vite.config.js:48`) | 5175 (`quangba/vite.config.js:54`) |
| Gọi API | Production: cùng địa chỉ qua Caddy | Khác địa chỉ, server phải có địa chỉ này trong `CORS_ORIGINS` (`baogia/.env.example:2`) | Cùng địa chỉ, Vite chuyển tiếp (`quangba/vite.config.js:46-50`) |
| Đăng nhập | Riêng | Riêng | Riêng |
| Ai vào được | Theo quyền từng trang | Công ty loại nhà cung cấp; tài khoản khác chỉ thấy lời báo | Mọi tài khoản, trang hiện theo quyền |
| Gọi thêm ngoài REST | WebSocket chat, MinIO, giọng nói Gemini | Không | Không |
| Làm mới | Hỏi chuông mỗi 30 giây | Hỏi chuông mỗi 30 giây (`baogia/src/ui/NotifBell.jsx:30`) | Không hỏi định kỳ |

- Cả ba lưu token ở localStorage, cùng tên khoá `qs_token`. Khác địa chỉ thì không dùng chung được, nên phải đăng nhập lại.
- Từ Dezon Pro, đường dẫn `/bao-gia` chuyển sang Báo giá NCC và chỉ mang theo phần sau dấu `?`. Không chuyển token (`frontend/src/components/layout/BaoGiaRedirect.jsx:6-10`).
- Chiều ngược lại: chuông "đã có báo giá" của người gửi mở `/qs?rfq=<mã>` (`frontend/src/components/ui/NotifBell.jsx:29`).

### 5.2 Dezon Pro (`frontend/`)

Có 27 route: 25 route trang, 1 chuyển hướng (`/bao-gia`), 1 đường dẫn lạ về trang chủ (`frontend/src/App.jsx:89-123`).
Chúng dẫn tới **23 trang**: 8 thật, 4 trộn, 10 mẫu, 1 nhúng ngoài.

- `/dang-ky` và `/bao-gia` không cần đăng nhập. Mọi trang khác nằm sau `AppGate` (`frontend/src/App.jsx:93`).
- `PageGuard` chờ nạp quyền rồi mới mở trang (`frontend/src/components/layout/PageGuard.jsx:18-31`). Đây chỉ là ẩn hiện; server mới là nơi quyết định.
- Mỗi công ty có tiền tố đường dẫn riêng, ví dụ `/decox/qs` (`frontend/src/services/companyPath.js:18`).
- Mỗi trang là một gói JS riêng, tải khi mở.

| Trang | Route | Loại | Gọi module backend | Phần còn mẫu |
|---|---|---|---|---|
| QS | `/qs` | Thật | projects, takeoff, estimates, materials, purchasing, quotations, quoterequests, assistant, access, users, companies, paintcolors... | - |
| Chat | `/chat`, `/chat/join/:token`, `/chat/qr` | Thật | chat (REST, WebSocket), MinIO | - |
| Marketing | `/marketing` | Thật | marketing, it, sales, projects, users, notifications | Một phần `mktEngine.js` còn nạp dữ liệu mẫu (`frontend/src/pages/Marketing/lib/mktEngine.js:2`); số nào còn dùng: chưa xác minh |
| ChamCong | `/cham-cong` | Thật | hr | Tab Hành chính |
| MuaHang | `/mua-hang` | Thật | purchasing, delivery (chỉ xem) | Tab nhân sự |
| Lich | `/lich` | Thật | calendar, chat | - |
| IT | `/it` | Thật | it | - |
| DangKy | `/dang-ky` | Thật | companies (`POST /auth/register`) | - |
| KinhDoanh | `/kinh-doanh/:leadId?` | Trộn | sales, floorplan, projects; giọng nói Gemini | Nhiệm vụ, nhân sự |
| QuanLyThietKe | `/quan-ly-thiet-ke` | Trộn | delivery (`kind=design`), projects | Các bước nhiệm vụ, nhân sự |
| DuAn | `/du-an` | Trộn | delivery (`kind=construction`) | Các bước nhiệm vụ, nhân sự |
| CaiDat | `/cai-dat` | Trộn | auth, settings, users, access, companies, larkreport, sales | Workspace, Đổi thưởng, tab Phân quyền |
| QSPro | `/qs-pro` | Nhúng ngoài | Không gọi server Go; nhúng bản cũ trên onrender.com (`frontend/src/pages/QSPro/QSPro.jsx:14`) | - |
| Dashboard, Gantt, NhiemVu, ChamCongMobile, TaiChinh | `/`, `/gantt`, `/nhiem-vu`, `/cham-cong-mobile`, `/tai-chinh` | Mẫu | Không có dữ liệu nghiệp vụ từ server | Toàn bộ |
| BIM, Wiki, BanLamViec, SanXuat, RD | `/bim`, `/wiki`, `/ban-lam-viec`, `/san-xuat`, `/rd` | Mẫu | Không có dữ liệu nghiệp vụ từ server | Toàn bộ |

Tab "Cơ cấu phòng ban / Nhân sự" dùng ở nhiều trang luôn là dữ liệu mẫu (`frontend/src/components/hr/DeptStaff.jsx`).

Điểm riêng của QS:
- Mở QS thì vẽ ngay từ bản lưu trong trình duyệt (IndexedDB), rồi tải bản mới. Trong lúc chờ, mọi lệnh ghi bị khoá ở phía trình duyệt với mã 423 (`frontend/src/pages/QS/api/http.js:115-131`).
- Chat có token riêng, đổi từ `qs_token`. Token gửi trong gói tin đầu của WebSocket, không nằm trên đường dẫn (`frontend/src/pages/Chat/api/chatSocket.js:100`).
- Huấn luyện giọng: trình duyệt nối thẳng tới địa chỉ server trả về (`frontend/src/pages/KinhDoanh/components/customer/useVoiceTraining.js:400`).

### 5.3 Báo giá NCC (`baogia/`)

| Địa chỉ | Màn hình | Gọi gì |
|---|---|---|
| `/` | Bảng điều khiển: danh sách yêu cầu | `GET /supplier-quotes` |
| `/?tab=bang`, `/?id=<mã>` | Bảng báo giá: nhập giá, lưu nháp, gửi | `GET`, `PUT /supplier-quotes/:id` (`baogia/src/api/quotes.js:6-12`) |
| `/?tab=dsntk`, `dsncc`, `dsduan`, `sanpham`, `import` | 5 trang chép từ QS (`baogia/src/QuotePage.jsx:23-26`) | projects, materials, takeoff, estimates, companies, access |

Bảng báo giá không tự lưu. Giá chỉ lên server khi bấm "Lưu nháp" hoặc "Gửi báo giá".

### 5.4 Website Dezon (`quangba/`)

| Route | Trang |
|---|---|
| `/` | Đơn vị thiết kế |
| `/nha-cung-cap` | Nhà cung cấp |
| `/du-an` | Dự án |
| `/san-pham` | Sản phẩm |
| `/nhap-du-lieu` | Nhập dữ liệu (không có trên thanh menu) |

Khai ở `quangba/src/SitePage.jsx:15-21`. Năm trang này gọi cùng nhóm API với 5 trang chép ở `baogia/`. Không có dữ liệu mẫu.

## 6. Dữ liệu (D7, D8)

### 6.1 Bảng theo module

Schema `public` có **126 bảng** và 1 view `product_catalog` (`infra/db/schema.sql:11528`). Schema `quarantine` có 12 bảng dữ liệu cách ly, server không đọc.
Có 228 khoá ngoại. Migration: 122 file, mới nhất `0128_quote_request_supplier_lines.sql`.

| Nhóm (module) | Số bảng | Bảng tiêu biểu | Nối ra ngoài nhóm |
|---|---|---|---|
| hr | 22 | hr_employees, hr_attendance_logs, hr_payroll_runs | `-> companies`, `-> users` |
| marketing | 17 | marketing_tasks, marketing_staff, marketing_targets | `-> companies`, `-> users` |
| chat | 16 | chat_users, chat_messages, chat_media | Không có khoá ngoại ra ngoài |
| materials | 15 | products, 7 bảng product_*_specs, product_histories, dezon_shares, dezon_reviews | `-> companies`, `-> users` |
| sales | 10 | sales_leads, sales_lead_activities, sales_bid_registrations | `-> companies`, `-> users`, `sales_leads -> projects` |
| access | 6 | access_grants, access_roles, user_product_scopes | `-> companies`, `-> users` |
| delivery | 6 | delivery_projects, delivery_tasks | `-> companies`, `-> users`, `-> projects`, `-> sales_leads` |
| projects | 5 | projects, project_data_entries, project_enroll_requests | `-> companies`, `-> users` |
| purchasing | 5 | purchase_orders, purchase_proposals | `-> companies`, `-> users`; mã dự án giữ dạng chữ, không có khoá ngoại tới `projects` |
| it | 3 | it_tickets, it_ticket_comments, it_assets | `-> companies`, `-> users` |
| users, auth | 3 | users, platform_mod_companies, user_sessions | `-> companies`, `users -> access_roles` |
| companies, settings | 3 | companies, company_settings, system_settings | Gốc của mọi dữ liệu theo công ty |
| estimates | 2 | work_items, work_item_histories | `-> companies`, `-> users` |
| quoterequests | 2 | quote_requests, quote_request_items | Hai khoá tới `companies`: bên gửi và bên nhận; `-> users` |
| calendar | 2 | calendar_events, calendar_event_guests | `-> companies`, `-> users` |
| floorplan | 2 | floorplan_libraries, floorplan_samples | `-> companies`, `-> users` |
| takeoff | 1 | quotation_lines (dòng bóc tách) | `-> projects` |
| quotations | 1 | cost_estimate_lines (tờ bìa) | `-> projects` |
| notifications | 1 | notifications | `-> companies`, `-> users` |
| larkreport | 1 | lark_report_channels | `-> companies` |
| paintcolors | 1 | paint_colors | `-> companies` |
| Dùng chung | 1 | audit_logs (users, reports, hr cùng ghi) | - |
| Công cụ migrate | 1 | schema_migrations | - |
| **Tổng** | **126** | | |

Bảng `dezon_shares` do code của `access` ghi, `project_enroll_requests` do `takeoff` ghi. Ở đây xếp theo chủ đề; tổng không đổi.

### 6.2 Tách dữ liệu theo công ty

- `TenantTables` có **98** bảng (`database/postgres.go:38`): 57 bảng có cột `company_id` và 41 bảng con lấy công ty qua bảng cha.
- Cả 57 bảng có `company_id` đều đã nằm trong danh sách. Không thiếu bảng nào.
- 28 bảng còn lại không tự lọc: 16 bảng chat, 7 bảng `product_*_specs` (đi kèm products), companies, access_roles, user_sessions, system_settings, schema_migrations.
- Người không phải super mà chưa gắn công ty thì bị từ chối (`database/postgres.go:278`).
- Yêu cầu báo giá là chỗ hai công ty cùng dùng một dòng dữ liệu. Phía nhà cung cấp bỏ lọc tự động, nhưng luôn bị ép điều kiện "công ty nhận = công ty của phiên" (`modules/quoterequests/postgres.go:104-132`).

### 6.3 Vòng đời dữ liệu

```mermaid
flowchart LR
  L["Khách Kinh doanh<br/>sales_leads"] --> DV["Dự án triển khai<br/>delivery_projects"]
  SP["Sản phẩm, công tác"] -->|"chép vào dòng"| BT["Dòng bóc tách<br/>quotation_lines"]
  BT -->|"cộng theo hạng mục"| TB["Tờ bìa<br/>cost_estimate_lines"]
  BT -->|"đọc trực tiếp"| XL["File báo giá Excel"]
  BT -->|"chép dòng, gửi NCC"| YC["Yêu cầu báo giá<br/>quote_requests"]
  BT -->|"gom theo NCC"| DM["Đơn mua, đề xuất<br/>purchase_*"]
  YC -.->|"giá được chọn: nhập tay"| BT
```

| Bước | Chuyện gì xảy ra | Code |
|---|---|---|
| Khách thành dự án triển khai | Cùng một transaction, chép tên, địa chỉ, giá trị | `modules/sales/service.go:176`, `modules/delivery/service.go:334` |
| Sản phẩm vào bóc tách | Chép thông tin sản phẩm vào dòng; sản phẩm đổi sau đó không tự đổi dòng | `modules/takeoff/service.go:150` |
| Nhà cung cấp xin thêm sản phẩm vào dự án công ty khác | Tạo phiếu, super duyệt thì mới thêm dòng | `modules/takeoff/service_enroll_requests.go:177`, `modules/takeoff/service_enroll_requests.go:417` |
| Tờ bìa | Chỉ lưu khi bấm lưu | `modules/quotations/service.go:139` |
| Báo giá cho khách | Không có bảng riêng, đọc thẳng dòng bóc tách | `modules/quotations/service.go:198` |
| Đơn mua hàng | Trình duyệt gom dòng theo nhà cung cấp; server lưu, báo quản lý, gửi thẻ Lark | `modules/purchasing/service_send.go:115` |
| Duyệt đơn mua | Chờ duyệt, Đã duyệt hoặc Từ chối, Đã đặt hàng, Đã nhận hàng | `modules/purchasing/service.go:298`, `modules/purchasing/service.go:351` |

### 6.4 Luồng báo giá với nhà cung cấp

1. Người gửi chọn dự án, dòng và nhà cung cấp trong QS. Trình duyệt chỉ gửi mã dòng, máy chủ tự đọc nội dung dòng. Có thể chọn gửi kèm đơn giá đang có.
2. Server chép dòng sang `quote_request_items`. Mỗi nhà cung cấp có một yêu cầu riêng (`modules/quoterequests/service_sender.go:285`).
3. Nhà cung cấp nhận chuông, mở Báo giá NCC, nhập giá. Bản nháp chưa gửi thì bên gửi không thấy.
4. Bấm gửi: trạng thái thành "đã báo giá", người gửi nhận chuông (`modules/quoterequests/service_supplier.go:144-209`).
5. Người gửi chọn hoặc từ chối (`modules/quoterequests/service_sender.go:484`).
6. Hai bên sửa cùng lúc: bản cũ bị trả lỗi 409, trang tự tải lại và gộp phần đang nhập.

| Từ | Sang | Ai làm |
|---|---|---|
| (mới) | sent | Bên gửi |
| sent, quoted | quoted | Nhà cung cấp gửi hoặc gửi lại giá |
| sent, quoted | rejected | Một trong hai bên |
| quoted | chosen | Bên gửi |
| chosen | quoted | Bên gửi bỏ chọn |
| rejected | quoted hoặc sent | Bên gửi mở lại (chỉ khi chính họ đã đóng) |
| sent, rejected | (xoá) | Bên gửi |

### 6.5 Dữ liệu ngoài SQL

| Nơi | Chứa gì | Ai đọc được |
|---|---|---|
| Ổ đĩa `UPLOAD_DIR` | Ảnh sản phẩm, tài liệu, ảnh phiếu IT, ghi âm cuộc gọi, mặt bằng, ảnh dezon.vn | Ai có đường dẫn `/files/...` |
| MinIO | Tệp chat | URL ký sẵn, có hạn |
| Trong file chạy của server | `db-map.json`, danh mục quyền, thông số ngành, file mẫu | Server |
| Trình duyệt | Token, tuỳ chọn, bản lưu QS (tối đa 7 ngày) | Người dùng máy đó |

Chi tiết cột: [schema-hien-hanh.md](../database/schema-hien-hanh.md).

## 7. Triển khai (D5)

```mermaid
flowchart LR
  I[Internet] -->|"80 / 443"| W["web: Caddy + Dezon Pro"]
  subgraph VPS["VPS CloudFly - Docker Compose"]
    W -->|"/api, /files..."| A["api :3000"]
    W -->|"S3_DOMAIN"| M[("minio :9000")]
    A --> D[("db postgres:17")]
    A --> M
    A --> U[("volume uploads")]
    MG["migrate, chạy 1 lần"] -.-> D
    MI["minio-init, chạy 1 lần"] -.-> M
    BK["Sao lưu 02:30"] -.-> D
  end
  BG["baogia/<br/>chưa triển khai theo infra/"]
  WD["quangba/<br/>chưa triển khai theo infra/"]
  classDef off stroke-dasharray: 5 5
  class BG,WD off
```

| Container | Image / build | Cổng | Volume | Ghi chú |
|---|---|---|---|---|
| web | `infra/docker/frontend.Dockerfile` | 80, 443 | caddy_data, caddy_config | Chỉ build `frontend/` (`infra/docker/frontend.Dockerfile:10-12`) |
| api | `infra/docker/backend.Dockerfile` | không mở ra ngoài | uploads | Chờ db, migrate, minio, minio-init; kiểm sống bằng `/healthz` (`infra/deploy/docker-compose.yml:133`) |
| migrate | dùng lại image api | - | - | Lỗi thì deploy dừng, bản cũ vẫn chạy |
| db | postgres:17-alpine | `127.0.0.1:5432` | pgdata | Lần đầu nạp `schema.sql` (`infra/deploy/docker-compose.yml:29`), xem mục 10 |
| minio | `infra/docker/minio.Dockerfile` | console `127.0.0.1:9001` | minio_data | Ra ngoài qua Caddy (`infra/deploy/Caddyfile:55-61`) |
| minio-init | cùng image minio | - | - | Tạo bucket riêng tư, dọn `chat/in/` sau 1 ngày |

**Ba website khi triển khai:**

| Website | Trong `infra/` | Muốn chạy thật thì còn thiếu |
|---|---|---|
| Dezon Pro | Có | - |
| Báo giá NCC | Không | Nơi phục vụ file; `CORS_ORIGINS` cho server; `VITE_BAOGIA_URL` lúc build Dezon Pro |
| Website Dezon | Không | Nơi phục vụ file và chuyển tiếp đường dẫn API như `quangba/vite.config.js:46` (`quangba/README.md:28`) |

Hai website này có đang chạy ở nơi khác không: chưa xác minh.

`deploy.sh` chạy theo thứ tự (`infra/deploy/deploy.sh:22-79`): kiểm `.env`, `git pull`, build, sao lưu database, migration, khởi động, chờ server khoẻ, kiểm Caddy.

Sao lưu đầy đủ chạy 02:30 mỗi ngày (`infra/deploy/setup-server.sh:77`), ghi vào `/opt/qspro-backups` trên cùng VPS:

| Phần | Giữ bao lâu |
|---|---|
| Database | 14 ngày |
| Ổ đĩa uploads, bỏ `dezonvn/` | 7 ngày |
| Tệp chat | Không dọn, không có bản theo ngày |

Thao tác: [trien-khai-vps-cloudfly.md](../../04-van-hanh/trien-khai-vps-cloudfly.md).

## 8. Tích hợp ngoài & job nền

| Hệ thống / Job | Dùng để | Bật bằng | File |
|---|---|---|---|
| Lark webhook mua hàng | Thẻ đơn mua, đề xuất | `PURCHASE_WEBHOOK` (rỗng = webhook ghi sẵn trong code) | `modules/purchasing/service_send.go:23` |
| Lark webhook báo cáo | Báo cáo sản phẩm mới | `REPORT_WEBHOOK` (rỗng = dùng webhook mua hàng) | `modules/reports/service.go:58` |
| Lark kênh theo lịch | Tin theo từng công ty, webhook lưu trong database | `LARK_JOB=1` | `modules/larkreport/webhook.go:72` |
| Lark Open API | Ảnh cũ trên Drive; ghi bảng tính nhà thầu | `LARK_APP_ID`, `LARK_APP_SECRET`; `BID_SHEET` | `modules/files/service.go:151`, `modules/sales/service_bid_sheet.go:49` |
| Gemini REST | Phân tích khách, gợi ý Live, Dezbot QS | `GEMINI_API_KEY`, `GEMINI_MODEL`, `GEMINI_LIVE_MODEL` | `backend/internal/platform/gemini/gemini.go` |
| Gemini Live | Huấn luyện giọng; server xin token dùng một lần, trình duyệt nối thẳng | `GEMINI_API_KEY`, `GEMINI_VOICE_MODEL` | `backend/internal/platform/gemini/live_token.go:43` |
| Vua Thầu (vào) | Đọc gói thầu công khai, ghi nhà thầu đăng ký | `BID_SYNC_KEY` cho chiều ghi | `modules/sales/handler.go:216-218` |
| Đọc Kinh doanh (vào) | Hệ thống ngoài đọc khách và nhân viên | `SALES_READ_KEYS` | `modules/sales/apikey.go:19` |
| dezon.vn, shop.dezon.vn | Nhập dự án, ảnh, logo khi quản trị bấm | Không có biến | `modules/projects/service_dezonvn.go:114`, `modules/projects/service_dezonvn_logos_fetch.go:27` |
| SMTP | OTP email của chat | `SMTP_HOST` (rỗng = ghi mã vào log) | `backend/internal/platform/mailer/mailer.go` |
| Web Push | Thông báo đẩy của chat | Đủ 3 biến `CHAT_VAPID_*` | `backend/internal/platform/webpush/webpush.go` |
| MinIO / S3 | Tệp chat | `CHAT_S3_ENDPOINT` + khoá | `backend/internal/platform/objstore/objstore.go` |
| Job báo cáo sản phẩm mới | 08:00 thứ Tư và thứ Bảy, có gửi bù | Bật sẵn, `REPORT_JOB=0` để tắt | `backend/internal/jobs/worker.go:130` |
| Job nhắc gia hạn công ty | 08:05 hằng ngày, chỉ báo chuông | `REPORT_JOB` | `backend/internal/jobs/worker.go:137` |
| Job kênh Lark | Mỗi phút, trễ tối đa 2 giờ | `LARK_JOB=1` | `backend/internal/jobs/worker.go:144` |
| Tin hẹn giờ của chat | Mỗi 15 giây | Luôn bật | `modules/chat/service_scheduled.go:25` |
| Dọn tệp chat | Mỗi 30 phút | Khi có MinIO | `modules/chat/media.go:83` |

Thông báo ngoài chat không được server đẩy xuống. Trình duyệt tự hỏi lại mỗi 30 giây.

## 9. Thay đổi so với lần quét trước

So với `61cdc03` (2026-12-08), có 127 commit.

| Chỉ số | Trước | Nay |
|---|---|---|
| Website | 1 | 3 |
| Module | 26 | 28 |
| Route chỉ bản Go | 239 | 346 |
| Interface trong contracts | 54 | 81 |
| Bảng `public` | 98 | 126 |
| `TenantTables` | 72 | 98 |
| Khoá ngoại | 166 | 228 |
| File migration | 78 (tới 0082) | 122 (tới 0128) |
| Trang Dezon Pro: thật / trộn / mẫu / nhúng | 5 / 6 / 10 / 1 | 8 / 4 / 10 / 1 |

**Mới:**
- Hai website `baogia/` và `quangba/`, cùng module `quoterequests` (gửi yêu cầu báo giá, migration 0125 đến 0128).
- Module `marketing`: 40 route, 17 bảng (0110 đến 0124). Trang Marketing chuyển từ trộn sang thật.
- Phân quyền 2.0: vai trò tự tạo, chia sẻ dữ liệu Dezon, phạm vi sản phẩm, tài khoản Mod làm việc ở nhiều công ty. `access` tăng từ 10 lên 22 route.
- Công ty tự đăng ký (`/dang-ky`) và tài khoản nhà cung cấp.
- Dezbot QS lớn gấp đôi: so sánh sản phẩm, bóc tách theo ngân sách, đọc file Excel, kiểm chính tả.
- Ngành Cửa nội thất: bảng `product_door_specs`, file `/cua-spec.js`; Caddy đã thêm đường dẫn này.
- Bình luận trong phiếu IT, bảng `it_ticket_comments`.
- Hai lệnh `fixbg`, `marketing-import`.

**Đổi:**
- Chấm công được xếp là trang thật (chỉ còn một tab mẫu).
- Mỗi trang Dezon Pro tách thành gói JS riêng.
- Sơ đồ HTML tăng từ 5 lên 8.

**Bị gỡ:** không có module, trang hay bảng nào bị gỡ. Trang IT bỏ tab Thiết bị và tab Cơ cấu phòng ban, API thiết bị vẫn còn (`frontend/src/data/pageTabs.js:26`).

**Mục 10 cũ:** đã kiểm lại từng ý trong code.
- Chưa có vấn đề nào được sửa trong code. Các ý còn đúng nằm ở mục 10 với số dòng mới.
- Bỏ một chi tiết ghi nhầm: tải ảnh báo giá có chặn địa chỉ IPv6 (`modules/quotations/service_image.go:268`).

Phần `infra/deploy` chỉ đổi một dòng trong Caddyfile, nên các ý về triển khai còn nguyên.

## 10. Điểm đáng chú ý

Xếp từ quan trọng đến nhẹ. Chỉ nêu, không sửa code.

### Cao

- **VPS mới với database trống sẽ dừng ở bước migration.**
  - Compose nạp `schema.sql` khi volume trống và ghi chú rằng migration đã được đánh dấu (`infra/deploy/docker-compose.yml:28-29`).
  - Nhưng `schema.sql` chỉ tạo bảng `schema_migrations`, không có dòng nào (`infra/db/schema.sql:15640`).
  - Migrate chạy không có `--baseline` (`infra/deploy/docker-compose.yml:47`), nên chạy lại từ 0001 (`backend/cmd/migrate/main.go:160-215`). File 0001 xoá cột `dealer_price` (`infra/db/migrations/0001_dealer_price_generated.sql:5`) trong khi view `product_catalog` đang dùng cột này (`infra/db/schema.sql:11569`), nên PostgreSQL báo lỗi ngay.
  - Suy từ code, chưa chạy thử. VPS đang chạy không bị ảnh hưởng.
- **Hai website mới chưa có đường lên production.** `infra/` không nhắc tới `baogia/` hay `quangba/`. Image web chỉ chép `frontend/` (`infra/docker/frontend.Dockerfile:10-12`).
- **Compose không truyền `CORS_ORIGINS` và `VITE_BAOGIA_URL`.**
  - Server chỉ bật CORS khi có `CORS_ORIGINS` (`backend/internal/server/server.go:106`), nên Báo giá NCC ở địa chỉ khác sẽ bị trình duyệt chặn.
  - Web chỉ nhận `VITE_API_URL` (`infra/deploy/docker-compose.yml:146`). Vì vậy `/bao-gia` trên bản build này hiện "Chưa cấu hình địa chỉ trang Báo giá" (`frontend/src/components/layout/BaoGiaRedirect.jsx:16`).
- **`/files/*` công khai, gồm cả ghi âm cuộc gọi với khách.** Server trả file trước khi kiểm đăng nhập (`backend/internal/server/server.go:117`). Ghi âm nằm trong `kd-rec/` (`modules/sales/service_recording.go:55`). Chỉ có phần ngẫu nhiên trong tên file bảo vệ (`modules/sales/service_recording.go:368`).
- **Webhook Lark thật là giá trị mặc định trong code** (`backend/internal/config/config.go:104`, `backend/internal/config/config.go:132`). Không đặt biến thì máy thử cũng gửi vào nhóm thật. Job báo cáo lại bật sẵn (`backend/internal/config/config.go:144`).

### Vừa

- **Giá nhà cung cấp được chọn không tự chép về bóc tách hay đơn mua.** Khi chọn, server chỉ đổi trạng thái và báo chuông (`modules/quoterequests/service_sender.go:547-561`). Người dùng phải nhập lại giá bằng tay.
- **Ba bản chép của các trang QS đã lệch nhau.** So cùng đường dẫn, bỏ qua khác biệt xuống dòng:

  | So sánh | File trùng đường dẫn | Đã lệch |
  |---|---|---|
  | `frontend/src` và `baogia/src/dezon` | 164 | 27 |
  | `frontend/src` và `quangba/src/dezon` | 162 | 39 |
  | `baogia/src/dezon` và `quangba/src/dezon` | 165 | 26 |

  Công thức giá `frontend/src/pages/QS/lib/calc.js` vẫn giống nhau ở cả ba. Sửa lỗi ở một nơi phải nhớ sửa hai nơi kia.
- **Sửa dòng bóc tách không so phiên bản và không ghi nhật ký** (`modules/takeoff/service.go:232-312`). Hai người sửa cùng một ô thì người lưu sau thắng.
- **Bản sao lưu nằm trên cùng VPS** (`infra/scripts/backup-db.sh:19`). Script không chép ra nơi khác; hỏng máy là mất cả hai.
- **Tệp chat trong bản sao lưu không bao giờ được dọn** (`infra/scripts/backup-db.sh:52-65`). Tài liệu vận hành ghi giữ 14 ngày cho cả kho file (`docs/04-van-hanh/trien-khai-vps-cloudfly.md:33`), thật ra kho file giữ 7 ngày.
- **`AUTH_SECRET` có giá trị mặc định trong code** (`backend/internal/config/config.go:128`). Server không chặn khi thiếu; chỉ compose bắt buộc (`infra/deploy/docker-compose.yml:63`).
- **`APP_URL` không có tác dụng trên production.** Có trong mẫu (`infra/deploy/.env.example:70`) nhưng compose không truyền. Link trong thẻ Lark luôn là https://pro.dezon.vn (`backend/internal/config/config.go:103`).
- **`LARK_JOB=1` đặt sẵn trong mẫu** (`infra/deploy/.env.example:68`), trong khi code mặc định tắt. VPS dựng mới sẽ tự gửi Lark theo lịch.
- **Module nền phụ thuộc ngược vào module nghiệp vụ.** `users`, `access` và `projects` nhận `sales` qua setter (`backend/internal/server/routes.go:183-187`). Cả khối nối module có 18 setter và một vòng đăng ký đổi tên (`backend/internal/server/routes.go:144-239`), nên thứ tự dựng khó theo dõi.
- **Đổi tên đăng nhập chưa cập nhật dữ liệu ở `delivery`.** Chính code ghi chú việc còn thiếu này (`backend/internal/server/routes.go:228`).

### Thấp

- **Đọc dòng bóc tách không kiểm quyền theo tab.** Đây là **chủ ý**, có ghi chú trong code (`modules/takeoff/access_gate.go:19-20`). Mọi tài khoản đăng nhập của công ty đọc được dòng; số nhạy cảm vẫn bị che.
- **Chat chưa nối SMS và quét virus.** Khối nối không truyền hai phần này (`backend/internal/server/routes.go:192-193`), nên mã OTP qua SMS chỉ ghi vào log và tệp được coi là sạch (`modules/chat/service.go:65-71`).
- **Tải ảnh báo giá chỉ xét địa chỉ ghi trong link** (`modules/quotations/service_image.go:268-269`). Không kiểm IP sau khi phân giải tên miền, và khi bị chuyển hướng chỉ đếm số lần (`modules/quotations/service_image.go:42-48`).
- **Thiếu số migration 0063 đến 0066, 0106, 0107**, không thấy ghi chú lý do. Riêng `0071_products_unique_brand_supplier.sql` không có khối kiểm trước và xác minh sau.
- **`/api-docs` không đi qua Caddy** (`infra/deploy/Caddyfile:28`). Bật `SWAGGER_DOCS=1` trên production vẫn không xem được.
- **Production không có Redis**, nên giới hạn số lần gọi đếm trong bộ nhớ và mất khi khởi động lại.
- **File và module lớn:** `frontend/src/pages/Chat/state/chatStore.js` 2919 dòng; assistant 15.7k và chat 13.6k dòng Go. Module `hr` (22 bảng) không có `postgres.go` riêng.
- **10 trong 23 trang còn là mẫu**; `/qs-pro` vẫn nhúng bản cũ trên onrender.com.
- **Code không còn ai dùng:** dò import từ `main.jsx` thấy 27 file trong `frontend/src` không trang nào nạp (thêm 2 ở `baogia/src`, 1 ở `quangba/src`).
  - Marketing: 11 file của bản mẫu cũ, ví dụ `frontend/src/pages/Marketing/components/CampaignsTab.jsx`, `frontend/src/pages/Marketing/components/QuoteTab.jsx`.
  - QS: 8 file, ví dụ `frontend/src/pages/QS/session/LoginScreen.jsx`, `frontend/src/pages/QS/components/congty/SupplierAccounts.jsx`.
  - Nơi khác: `frontend/src/pages/ChamCong/components/BangLuongTab.jsx`, `frontend/src/pages/DuAn/components/TienDoTab.jsx`, `frontend/src/data/qsData.js`, `frontend/src/pages/QS.css`...
  - Interface `ProductLister` (`backend/internal/shared/contracts/contracts.go:194`) có module cài nhưng không ai gọi.
- **Chú thích lệch code:**
  - Caddyfile ghi file tối đa 50 MB (`infra/deploy/Caddyfile:30`), thật là 300 MB (`backend/internal/middleware/body.go:26`).
  - Compose ghi model `gemini-2.5-flash` (`infra/deploy/docker-compose.yml:90`), thật là `gemini-3.8-flash` (`backend/internal/config/config.go:107`).
  - `backend/docs/DATABASE.md:85` ghi 9 bảng chat, thật là 16.
  - Hạn đăng nhập: code mặc định 7 ngày (`backend/internal/config/config.go:45`), compose đặt 30 (`infra/deploy/docker-compose.yml:69`).

### Lệch so với quy tắc dự án

| Quy tắc | Chỗ lệch | Mức |
|---|---|---|
| Gốc repo chỉ có `.claude/`, `backend/`, `frontend/`, `infra/`, `docs/` (`.claude/rules/code/folder-structure.md:79`) | Có thêm `baogia/`, `quangba/`; quy tắc và `CLAUDE.md` chưa nhắc tới | Vừa |
| Mọi thay đổi code phải qua `validate.mjs` (`.claude/rules/agent/workflow.md`) | Guard chỉ xét `frontend/src` (`.claude/hooks/guards/js.mjs:20`), bước build cũng chỉ chạy `frontend/` (`.claude/hooks/validate.mjs:68`, `.claude/hooks/validate.mjs:82`). Hai website mới không được kiểm | Vừa |
| Ghi dữ liệu nhiều người sửa phải so phiên bản, lệch thì 409 | Dòng bóc tách (`modules/takeoff/service.go:232`) và dữ liệu dự án (`frontend/src/pages/QS/api/qsApi.js:60`) không gửi phiên bản | Vừa |
| Không lưu dữ liệu nghiệp vụ vào localStorage | `frontend/src/services/kdRequestService.js:14-23`, `frontend/src/pages/Marketing/components/AdsSpendTab.jsx:114-118` | Vừa |
| Service gọi `Access.Can` trước khi ghi | Nhập màu sơn chỉ dựa vào vai trò quản trị (`modules/paintcolors/handler.go:32`) | Thấp |
| Module lấy dữ liệu module khác qua contracts | `larkreport` (`modules/larkreport/postgres_content.go:33`) và `reports` (`modules/reports/postgres.go:16-25`) đọc thẳng bảng của module khác | Thấp |
| Không dùng `alert`, `confirm` của trình duyệt | Hơn 100 chỗ ngoài QS, ví dụ `frontend/src/pages/KinhDoanh/KinhDoanh.jsx:111`, `frontend/src/pages/QuanLyThietKe/components/GanttTab.jsx:239` | Thấp |
| Không dùng chuông mẫu `layout/NotificationBell` | `frontend/src/pages/Dashboard/Dashboard.jsx:8`, `frontend/src/components/layout/Topbar.jsx:6` | Thấp |
| File mới nên dưới 400 dòng | `modules/assistant/takeoff_plan.go` 2265 dòng, `baogia/src/quote/takeoff/QuoteGrid.jsx` 585 dòng | Thấp |
| Danh sách module trong tài liệu khớp code | `.claude/rules/code/folder-structure.md` thiếu `assistant`, `calendar`, `floorplan`, `marketing`, `paintcolors`, `quoterequests`; `CLAUDE.md:74` thiếu `/son2-spec.js`, `/cua-spec.js` | Thấp |

Dự án giả `__cty` cũng đang được dùng làm kho dữ liệu chung của công ty: `frontend/src/pages/Marketing/components/AdsSpendTab.jsx:250`, `frontend/src/pages/KinhDoanh/components/ShortlistSelect.jsx:19`, `frontend/src/pages/QuanLyThietKe/components/PoDetailFields.jsx:16`.
