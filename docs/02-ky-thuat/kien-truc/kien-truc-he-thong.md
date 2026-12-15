# Kiến trúc hệ thống QS Pro

| Mục | Giá trị |
|-----|---------|
| Cập nhật | 2026-12-09 |
| Commit | `61cdc03` (nhánh `src_N`) |
| Sinh bởi | `/architecture` - chạy lại lệnh để cập nhật, đừng sửa tay |
| Sơ đồ đẹp (HTML) | [docs/06-design/kien-truc/index.html](../../06-design/kien-truc/index.html) |

## 1. Tóm tắt

QS Pro gồm hai dự án tách rời: server Go + Gin (`backend/`) và giao diện React 18 + Vite (`frontend/`).
Production chạy trên một VPS CloudFly (https://pro.dezon.vn) bằng Docker Compose. Caddy phục vụ file tĩnh React và chuyển `/api`, `/files`... sang server Go.
Dữ liệu nghiệp vụ nằm trong PostgreSQL 17: 98 bảng và 1 view. File ảnh / tài liệu nằm trên ổ đĩa (`UPLOAD_DIR`), tệp chat nằm trên MinIO.
Server có 26 module nghiệp vụ:
- Cổng cũ `/api/:fn`: 80 hàm, đóng băng.
- Route REST chỉ bản Go: 239.
- Module gọi nhau qua 54 interface trong `shared/contracts`, nối tập trung ở `routes.go`.

Hệ thống ngoài, tất cả đều tuỳ chọn:
- Lark: webhook, kênh theo lịch, Drive, Sheets.
- Google Gemini: Kinh doanh, Dezbot QS, giọng nói Live.
- SMTP và Web Push cho chat.
- Vua Thầu, dezon.vn.

## 2. Tổng quan (D1)

```mermaid
flowchart LR
  U[Người dùng - trình duyệt / PWA] -->|HTTPS| W[Caddy + React tĩnh]
  W -->|/api /files /export /upload /media| A[Backend Go :3000]
  U -->|S3_DOMAIN - PUT ký sẵn| M[(MinIO - tệp chat)]
  U -.->|wss token tạm| GL[Gemini Live]
  A --> P[(PostgreSQL 17)]
  A --> F[(Ổ đĩa UPLOAD_DIR)]
  A -->|presigned URL| M
  A -->|webhook / Drive / Sheets| L[Lark]
  A -.->|tuỳ chọn| G[Gemini API]
  A -.->|tuỳ chọn| S[SMTP + Web Push]
  X[Vua Thầu] -.->|X-Bid-Key| A
  U -.->|iframe /qs-pro| O[QS Pro bản cũ - onrender.com]
```

| Thành phần | Công nghệ | Vai trò | Bắt buộc / tuỳ chọn |
|---|---|---|---|
| Caddy (`web`) | caddy 2.10 | TLS Let's Encrypt, phục vụ React `/srv`, chuyển route backend, chuyển hướng tên miền phụ, tên miền riêng cho MinIO | Bắt buộc (`DOMAIN`, `WWW_DOMAIN`, `ACME_EMAIL`, `S3_DOMAIN`) |
| Backend Go (`api`) | Go 1.25, Gin | Toàn bộ nghiệp vụ, REST `/api/v1`, cổng cũ `/api/:fn`, WebSocket chat, 5 job nền | Bắt buộc (`AUTH_SECRET`, `DATABASE_URL`) |
| PostgreSQL (`db`) | postgres:17-alpine | Dữ liệu nghiệp vụ, phiên đăng nhập | Bắt buộc. Thiếu `DATABASE_URL` thì server vẫn chạy nhưng `DB.Ok()` = false (`backend/internal/platform/database/postgres.go:218-229`) |
| Ổ đĩa uploads | volume `uploads` | Ảnh, tài liệu (tối đa 300 MB / file), ghi âm Kinh doanh, ảnh Mặt bằng, ảnh dezon.vn; phục vụ công khai ở `/files/*` | Luôn bật (`UPLOAD_DIR`, `backend/internal/config/config.go:141`) |
| MinIO (`minio`) | MinIO tự build từ mã nguồn | Tệp chat (ảnh, video, ghi âm) qua presigned URL | Tuỳ chọn ở backend (`CHAT_S3_ENDPOINT`, `config.go:168`); compose bật sẵn |
| Gemini | REST + Live API (`wss`) | Phân tích khách Kinh doanh, gợi ý khi Live, Dezbot QS, huấn luyện tư vấn bằng giọng | Tuỳ chọn (`GEMINI_API_KEY`, `config.go:181`); thiếu khoá thì Dezbot trả 503 (`backend/internal/server/routes.go:258-264`) |
| Redis | - | Bộ đếm rate limit dùng chung | Tuỳ chọn (`REDIS_URL`, `config.go:139`); KHÔNG có trong compose |
| Lark | HTTP | Thẻ mua hàng, báo cáo SP mới, kênh thông báo theo lịch, ảnh cũ trên Drive, ghi Sheets nhà thầu | Tuỳ chọn; xem mục 10 về webhook mặc định |
| SMTP, Web Push | net/smtp, VAPID | OTP email và thông báo đẩy của chat | Tuỳ chọn (`SMTP_HOST`, `CHAT_VAPID_*`, `config.go:160-167`) |

## 3. Backend (D2)

```mermaid
flowchart TD
  G[Gin: recovery - CORS - RateLimit - DrainBody - JSONBody 30MB - /files - assets - static] --> R1[POST /api/:fn - 80 hàm, đóng băng]
  G --> R2["/api/v1: AppVer - Auth - Tenant - Require* (319 route = 80 + 239)"]
  G --> R3[9 route gốc: /export /upload /media /healthz ...]
  G --> R4[WS /api/v1/chat/ws]
  R1 --> MOD[26 module nghiệp vụ]
  R2 --> MOD
  R3 --> MOD
  R4 --> MOD
  MOD --> C[shared/contracts - 54 interface]
  MOD --> DB[platform/database: db-map.json + TenantTables 72]
  MOD --> PL[platform: storage, objstore, mailer, webpush, gemini, redis, logger]
  DB --> PG[(PostgreSQL)]
```

Tiến trình `cmd/api` (`backend/cmd/api/main.go`), theo thứ tự:
1. Đọc `.env` (`:18`), rồi `config.Load` (`:19`).
2. Nối Redis (`:21-24`). Lỗi thì ghi log và chạy tiếp.
3. `server.New` dựng database (chưa mở pool), storage, Registry, middleware, route và module (`backend/internal/server/server.go:76-149`).
4. `jobs.Start` (`:33`), rồi worker tin hẹn giờ của chat (`:36`), rồi `srv.Run` (`:38`).

Khi tắt, server làm theo thứ tự (`server.go:313-347`):
1. Xả hub chat, tối đa 5 giây.
2. `http.Shutdown`, tổng tối đa 15 giây.
3. Chạy các hàm dừng đã đăng ký.
4. Đóng DB và Redis.

Hai lệnh phụ:
- `cmd/migrate`: chạy `infra/db/migrations` có checksum; có `--status`, `--baseline`, `--url`.
- `cmd/vapid`: sinh khoá Web Push.

**Đường đi của 1 request** (ví dụ `GET /api/v1/projects` từ trang QS):

1. Trình duyệt chuẩn bị request:
   - `getProjects` gọi `request()` (`frontend/src/pages/QS/api/qsApi.js:39`, `frontend/src/pages/QS/api/http.js:115`).
   - Gắn `Authorization: Bearer <qs_token>`, đọc lại localStorage mỗi lần gọi (`http.js:37`, `:47`).
   - Gắn `x-view-company` khi super đang "xem như" một công ty (`http.js:48-49`).
   - URL = `VITE_API_URL + '/api/v1' + path` (`http.js:87`).
2. Caddy khớp `@backend` (15 mẫu, `infra/deploy/Caddyfile:28`) và chuyển sang `api:3000`.
3. Chuỗi middleware chung chạy theo thứ tự trong `server.go:104-134`.
4. Nhóm `/api/v1` chạy `AppVer -> Auth -> Tenant` (`backend/internal/server/routes.go:86`).
   - `Auth` không chặn. Mỗi route tự gắn `Require*` (`backend/internal/middleware/rbac.go:43-65`).
   - Route `/projects` gắn `RequireLogin` (`backend/internal/modules/projects/handler.go:93-97`).
5. Handler gọi `Service.GetProjects` (`projects/service.go:118-128`). Service gọi `db.Select("du_an", ...)` (`projects/postgres.go:16-18`).
6. `platform/database` xử lý truy vấn:
   - Dịch tên tiếng Việt sang tiếng Anh theo `db-map.json` (nhúng go:embed).
   - Bảng có trong `TenantTables` thì tự thêm `company_id` (`postgres.go:38-57`, `:273-305`).
   - Tài khoản không phải super mà chưa gắn công ty thì báo lỗi.
7. Trả về bằng `response.Result` + `omap` (giữ thứ tự khoá, `backend/internal/shared/response/response.go:78-117`); client bóc lớp `{result}`.

| Thứ tự | Middleware | Khi nào chạy | Ghi chú |
|---|---|---|---|
| 0 | `SetTrustedProxies` | `TRUSTED_PROXIES` (`server.go:96-99`) | Lấy IP thật cho rate limit; compose đặt `172.30.0.0/24` |
| 1 | `recovery()` | Luôn (`server.go:104`) | Panic -> 500 |
| 2 | `CORS` | Khi có `CORS_ORIGINS` (`:106-108`) | Cho phép `Authorization, Content-Type, x-view-company`; danh sách này cũng là origin được phép của WebSocket |
| 3 | `RateLimit` | Khi `RATE_LIMIT_RPS > 0` (`:109-111`) | Theo IP; dùng Redis nếu có, không thì đếm trong bộ nhớ |
| 4 | `DrainBody`, `JSONBody(30MB)` | Luôn (`:114-115`) | `backend/internal/middleware/body.go:22`; tài liệu `DocMaxMB = 300` (`body.go:26`) |
| 5 | `uploads` | Luôn (`:117`) | GET/HEAD `/files/*`, công khai, không kiểm phiên |
| 6 | `embeddedAssets` | Luôn (`:119-120`) | `/logo.svg`, 6 file `*-spec.js` (có `son2`), 2 file mẫu `.xlsx` |
| 7 | `static` | Khi đặt `STATIC_DIR` (`:122-134`) | Mặc định tắt |
| 8 | `AppVer -> Auth -> Tenant` | Nhóm `/api/v1` (`routes.go:86`) | Gắn actor, công ty và bộ đệm theo request (`reqcache`, `middleware/tenant.go:28`) |
| - | `rpc.Handle` | `POST /api/:fn` (`routes.go:81`) | Tự giải actor, kiểm quyền theo Registry (`Login` / `Public` / `Admin` / `Super` / `SelfAuth`) |

Số đóng băng vẫn đúng: 80 hàm `/api/:fn`, 80 dòng `RestRoutes`, 9 route gốc (`backend/internal/server/wiring_test.go:82`, `:324`, `:117-131`).
239 route chỉ bản Go chia theo quyền: Login 138, SelfAuth 66 (chat), Admin 14, Public 10, Super 10, Admin|Super 1.
`RequireStaffManager` mở quyền quản lý nhân viên cho subadmin (`rbac.go:50-59`). Job nền: xem mục 8.

## 4. Module nghiệp vụ (D3)

```mermaid
flowchart TD
  subgraph NT[Nền tảng và quyền]
    auth; users; companies; access; notifications; settings; system
  end
  subgraph QS[QS và sản phẩm]
    categories; materials; takeoff; estimates; projects; quotations; files; paintcolors; purchasing
  end
  subgraph KD[Kinh doanh và triển khai]
    sales; delivery; floorplan; calendar
  end
  subgraph NB[Nội bộ]
    hr; it
  end
  subgraph AI[Giao tiếp, AI và báo cáo]
    chat; assistant; larkreport; reports
  end
  QS -->|Access, người dùng, thông báo| NT
  KD -->|Access, người dùng, thông báo| NT
  KD -->|dự án, dòng bóc tách| QS
  NB -->|Access, người dùng| NT
  AI -->|đọc dự án, bóc tách, báo giá, SP| QS
  AI -->|Access, người dùng| NT
  NT -.->|setter: SetRenameListener, SetLeadScopeManager| KD
  QS -.->|setter: SetLeadScoper| KD
  NT -.->|users dùng HR| NB
```

Cách đọc bảng:
- **Reg**: số hàm cổng cũ `/api/:fn`.
- **Go**: số route REST chỉ bản Go, đếm cả route khai qua hàm phụ trong `chat`, `delivery`, `floorplan`, `hr`.
- **Dòng**: số dòng Go, không tính file test.
- **Gọi module nào**: lấy từ khối MODULE WIRING, `backend/internal/server/routes.go:117-217`.

| Module | Nhóm | Làm gì | Reg / Go | Bảng chính (tên trong code) | Gọi module nào | Dòng |
|---|---|---|---|---|---|---|
| auth | Nền tảng | Đăng nhập, phiên, đổi mật khẩu, tuỳ chọn cá nhân | 6 / 0 | users, phien_dang_nhap | users, companies | 1.1k |
| users | Nền tảng | Tài khoản, nhật ký, hồ sơ, người duyệt sản phẩm | 7 / 3 | users, audit_log (SQL thô, ngoại lệ có sẵn) | access, hr; companies + auth qua setter (`:141-142`); sales qua setter (`:175`, `:178`) | 1.9k |
| companies | Nền tảng | Công ty, nhắc gia hạn (chuông trong app) | 6 / 1 | cong_ty | users, notifications | 1.0k |
| access | Nền tảng | **Mới.** Phân quyền 3 cấp (trần công ty, admin, nhân viên), mục nhỏ, quyền theo người tạo, theo NCC | 0 / 10 | phan_quyen, phan_quyen_chu, quyen_ncc | sales qua setter (`:179`); được truyền vào 16 module | 3.6k |
| notifications | Nền tảng | Chuông thông báo trong app | 4 / 0 | notifications | users | 0.4k |
| settings | Nền tảng | Cài đặt mặc định toàn hệ thống | 0 / 2 | cai_dat_he_thong (không theo công ty) | - | 0.3k |
| system | Nền tảng | Module khuôn mẫu, không có route | 0 / 0 | - | - | 0.1k |
| categories | QS | Ngành hàng, hạng mục, nhãn - cột, file mẫu nhập | 0 / 3 | - (dữ liệu tĩnh `shared/specs`) | - | 1.8k |
| materials | QS | Sản phẩm: CRUD, duyệt, combo, biến thể, nhập / xuất, bản nháp nhập | 20 / 4 | db_san_pham, sp_combo, sp_yeu_thich, db_san_pham_history, delete_requests, nhap_cho | users, notifications, access; ổ đĩa; import gói `categories` | 5.6k |
| takeoff | QS | Dòng bóc tách, công thức giá phía server | 6 / 0 | db_bao_gia | materials, access, estimates | 2.5k |
| estimates | QS | Công tác xây dựng (Phần thô), xuất xlsx | 7 / 2 | cong_tac, cong_tac_history | materials, users, access | 3.1k |
| projects | QS | Dự án, du_an_data, cài đặt công ty, yêu cầu sửa, lịch sử, nhập từ dezon.vn, đọc Excel | 8 / 6 | du_an, du_an_data, cai_dat_cong_ty, yeu_cau_sua_du_an, du_an_history | materials, takeoff, users, notifications, access, estimates; sales qua setter (`:176`) | 6.4k |
| quotations | QS | Tờ bìa khái toán, xuất báo giá Excel kèm ảnh | 4 / 0 | khai_toan | takeoff, projects, files, access | 4.5k |
| files | QS | Ảnh cũ trên Lark Drive (route gốc `GET /media`) | 0 / 0 | - | - (gọi Lark) | 0.9k |
| paintcolors | QS | **Mới.** Bảng màu sơn theo hãng cho bộ chọn màu ở Bóc tách | 0 / 2 | mau_son | - | 0.4k |
| purchasing | QS | Đơn mua hàng, đề xuất chiết khấu / thanh toán | 11 / 1 | don_mua_hang, chi_tiet_mua_hang, de_xuat, chi_tiet_de_xuat_ck, chi_tiet_de_xuat_tt | notifications, users, access, materials, estimates, takeoff; webhook Lark | 2.3k |
| sales | Kinh doanh | Khách, chăm sóc, lịch hẹn, nhiệm vụ, chấm điểm, AI, ghi âm, gợi ý Live, huấn luyện giọng, phạm vi khách, mời thầu | 0 / 45 | kd_khach_hang, kd_cham_soc, kd_cham_diem, kd_lich_hen, kd_nhiem_vu_kh, kd_goi_y, kd_ghi_am, kd_goi_y_live, kd_dang_ky_thau, kd_pham_vi_khach | users, takeoff, projects, delivery, notifications, access; Gemini, Lark Sheets | 8.6k |
| delivery | Kinh doanh | Dự án triển khai (thiết kế / thi công) | 0 / 17 | tk_du_an, tk_giai_doan, tk_cong_viec, tk_thau_phu, tk_thanh_vien, tk_binh_luan | projects, access | 1.7k |
| floorplan | Kinh doanh | **Mới.** Mặt bằng: thư viện nội thất, mặt bằng mẫu | 0 / 8 | mb_thu_vien, mb_mau | access; ổ đĩa | 0.6k |
| calendar | Kinh doanh | **Mới.** Trang Lịch: sự kiện, khách mời, gộp lịch hẹn và việc | 0 / 9 | lich_su_kien, lich_khach_moi | access, sales (hẹn, việc), delivery (việc) | 1.5k |
| hr | Nội bộ | Tổ chức, chấm công, đơn từ, lương, tuyển dụng, OKR, đào tạo | 0 / 35 | hr_* (22 bảng) | access | 3.7k |
| it | Nội bộ | Helpdesk IT kèm ảnh, thiết bị | 0 / 9 | it_yeu_cau, it_thiet_bi | users, notifications, access; ổ đĩa | 1.1k |
| chat | Giao tiếp | Nhắn tin: OTP, bạn bè, nhóm, tệp, ghim, hẹn giờ, QR, push, WebSocket | 0 / 72 | 16 bảng chat_* (SQL thô qua `DB.Pool()`) | users, access; hub realtime qua `SetGateway` (`:187`) | 13.5k |
| assistant | Giao tiếp | **Mới.** Dezbot QS (N54): hỏi đáp bằng Gemini, chỉ đọc qua 32 công cụ, chỉ trả thẻ đề xuất | 0 / 2 | - (không có bảng) | access, projects, takeoff, quotations, purchasing, materials, estimates, companies | 7.4k |
| larkreport | Giao tiếp | **Mới.** Kênh thông báo Lark theo lịch (N26), chỉ super quản lý | 0 / 8 | kenh_lark; đọc thẳng bảng SP / dự án / báo giá bằng NoScope | access; import gói `categories` | 4.2k |
| reports | Giao tiếp | Báo cáo SP nhập mới gửi Lark | 1 / 0 | đọc audit_log, db_san_pham, users, cong_ty | -; import gói `categories` | 1.4k |

Tổng: 26 module, 80 hàm Reg, 239 route Go, khoảng 79.5k dòng Go. Lớn nhất là chat (13.5k), sales (8.6k), assistant (7.4k), projects (6.4k).

Ghi chú về cách nối module:
- `func (s *Server) modules()` nằm ở `routes.go:121`. Module `access` dựng đầu tiên (`:131`) rồi truyền vào 16 module khác.
- Chỉ gói `categories` được import trực tiếp, bởi `materials`, `reports`, `larkreport`. Đây là ngoại lệ trong `CLAUDE.md`.
- Các vòng phụ thuộc được cắt bằng 7 setter:
  - users cần companies và auth (`:141-142`).
  - users, projects, access cần sales (`:175-179`).
  - chat cần hub realtime (`:187`).

## 5. Frontend (D4)

```mermaid
flowchart LR
  L1[Trang thật: QS, Mua hàng, IT, Lịch] -->|Bearer qs_token| R[REST /api/v1]
  L2[Trang trộn: Chấm công, Kinh doanh, QL thiết kế, Dự án, Marketing, Cài đặt] --> R
  L2 -.->|NDJSON stream| R
  L2 -.->|wss token tạm| GL[Gemini Live]
  CH[Chat] -->|JWT chat| R
  CH -->|WebSocket| WS["/api/v1/chat/ws"]
  CH -->|PUT presigned| M[(MinIO)]
  MK[10 trang mẫu] -.-> D[data/*Data.js]
  Q[QS Pro iframe] -.-> O[qs-pro-srgx.onrender.com]
```

Cổng và quyền vào trang:
- Mọi route nằm sau `AppGate`, cổng đăng nhập (`frontend/src/App.jsx:34`). Bên trong là `AppShell` (`App.jsx:37`), có `PageGuard`.
- `PageGuard` chờ `GET /access/me` và tính năng của công ty đang "xem như", rồi mới mở trang. Không có quyền thì chuyển sang trang đầu tiên được phép (`frontend/src/components/layout/PageGuard.jsx:19-36`).
- Riêng `/qs-pro` nằm ngoài `AppShell` và có `PageGuard` riêng (`App.jsx:36`).
- Đường dẫn theo công ty (2026-12-10): mọi trang nằm dưới `/<mã công ty>/...` (`/decox/qs`, `/decox/cai-dat`); super đang "Xem như" thì là mã công ty đang xem. `main.jsx` đặt `basename` của router bằng `companyBase()` nên `navigate('/qs')`, `<Link to="/qs">` tự có tiền tố; code ngoài router (`history.pushState`, `window.open`, link sao chép) bọc `withBase()` / `fullUrl()` (`frontend/src/services/companyPath.js`). Đoạn đầu không thuộc `ROUTE_SEGS` coi là mã công ty; thêm route mới ở `App.jsx` thì thêm đoạn đầu vào `ROUTE_SEGS`, máy chủ cấm đặt mã công ty trùng các đoạn này.

Tổng: 25 `<Route>` (23 đường dẫn, trang chủ, `*`) dẫn tới 22 trang. Trong đó 5 trang thật, 6 trang trộn, 10 trang mẫu, 1 trang nhúng ngoài.
Phân loại dựa vào lời gọi `request` / `requestStream` thật trong code. Hai thứ dùng chung không tính:
- `accessService` (chỉ đọc quyền).
- Tab "Cơ cấu phòng ban" `components/hr/DeptStaff`, luôn là dữ liệu mẫu.

| Trang | Route | Loại | Gọi backend | Phần còn mẫu |
|---|---|---|---|---|
| QS | `/qs` | Thật | projects, takeoff, estimates, materials, purchasing, quotations, users, access, companies, notifications (poll 30 giây), reports, larkreport, paintcolors, assistant; route gốc `/export/*`, `/upload/*`, `/media` | - |
| MuaHang | `/mua-hang` | Thật | projects, purchasing, delivery (`frontend/src/pages/MuaHang/api.js:53-56`, `:82-85`) | DeptStaff, Dezbot mẫu |
| IT | `/it` | Thật | it (`/it/tickets`, `/it/assets`, `/it/staff`), poll 30 giây | DeptStaff, Dezbot mẫu |
| Lich | `/lich` | **Thật (mới)** | calendar (`frontend/src/pages/Lich/api.js:4-22`), chat (thanh bên), tài liệu qua `mediaUrl` | Dezbot mẫu |
| Chat | `/chat`, `/chat/join/:token`, `/chat/qr` | Thật | chat (REST + WebSocket), MinIO trực tiếp | - |
| ChamCong | `/cham-cong` | Trộn | hr (`/hr/*`, cả lương và tuyển dụng) | Tab Hành chính (`ChamCong.jsx:663`), Dezbot |
| KinhDoanh | `/kinh-doanh/:leadId?` | Trộn | sales (45 route, có `requestStream` gợi ý Live), floorplan (Mặt bằng), WebSocket thẳng tới Gemini Live (`frontend/src/pages/KinhDoanh/components/customer/useVoiceTraining.js:400`) | Tab nhiệm vụ / thưởng, Dezbot; yêu cầu chuyển giao lưu localStorage |
| QuanLyThietKe | `/quan-ly-thiet-ke` | Trộn | delivery (`kind=design`), projects (`du_an_data` của `__cty`) | PurchaseBoard, TaskGameTab, Dezbot |
| DuAn | `/du-an` | Trộn (bản trước ghi nhầm là mẫu) | delivery (`kind=construction`, `DuAn.jsx:13,35`) | Gantt (`DU_AN_DATA`), nhiệm vụ, Dezbot |
| Marketing | `/marketing` | Trộn | users, projects (`du_an_data` của `__cty`), sales; chỉ tab Chi tiêu quảng cáo | Chiến dịch, danh mục, báo giá, nhiệm vụ, thưởng |
| CaiDat | `/cai-dat` | Trộn | auth, settings (`/system-defaults`), panel QS nhúng, `/sales/ai-config` | Tab Giao diện, Lịch, Chung, Thông báo... (`data/caiDatData`) |
| QSPro | `/qs-pro` | Nhúng ngoài | iframe `https://qs-pro-srgx.onrender.com/` (`frontend/src/pages/QSPro/QSPro.jsx:14`) | - |
| Dashboard, TaiChinh, BIM, SanXuat, RD, Wiki, BanLamViec | `/`, `/tai-chinh`, `/bim`, `/san-xuat`, `/rd`, `/wiki`, `/ban-lam-viec` | Mẫu | - (chỉ báo lỗi qua BugReport) | `data/<trang>Data.js` |
| Gantt, NhiemVu, ChamCongMobile | `/gantt`, `/nhiem-vu`, `/cham-cong-mobile` | Mẫu | - | Dữ liệu viết thẳng trong file |

Phiên và trạng thái:
- **Phiên chung:** `services/workSession.js` dùng chung `qs_token` và không tải bootstrap của QS. Quyền trang / tab lấy từ `services/accessService.js` (mới: `/access/me`, `/access/catalog`).
- **Store QS:** `pages/QS/state/store.js` là store ngoài React. Lần tải đầu gọi `/bootstrap`. Nếu có bản đệm IndexedDB `qs-cache` (`pages/QS/state/bootCache.js`) thì vẽ ngay từ đó, rồi tải bản mới ở nền.
  - Khi đang vẽ từ bản đệm, server chặn ghi bằng mã 423 (`http.js:110-123`).
- **Dezbot QS (N54):** gọi `POST /assistant/qs/chat` (`qsApi.js:189-190`). Đề xuất chỉ chạy khi người dùng bấm Xác nhận: `components/dezbot/executors.js` gọi lại `qsApi` / `qsGuard` sẵn có.
- **Chat:** có token riêng (JWT + refresh trong localStorage), đổi từ `qs_token` qua `/chat/auth/dezon`.
- **Realtime:**
  - WebSocket chat, ping 25 giây (`pages/Chat/api/chatSocket.js:100`).
  - Stream NDJSON `requestStream`, mới (`http.js:159-197`).
  - Không dùng SSE.
- **Polling:**
  - 30 giây: thông báo QS, chuông trang thường, IT, BugReport.
  - 4 giây: ghi âm Kinh doanh.
  - 60 giây: tin hẹn giờ của chat.
- **Service worker push:** `/chat-sw.js` (`pages/Chat/state/chatStore.js:2636`).

## 6. Dữ liệu

PostgreSQL schema `public` có 98 bảng và 1 view `product_catalog` (`infra/db/schema.sql:8990`).
Schema `quarantine` chứa dữ liệu cách ly cũ; từ migration 0089 có thêm `products`, `product_paint_specs` (sản phẩm Sơn nước cũ). Tổng cộng 166 khoá ngoại.
Migration: 78 file, từ `0001_dealer_price_generated.sql` đến `0082_calendar_event_attachments.sql`. Không có số 0063-0066, vì các số này đã đổi thành 0068-0071 khi gộp nhánh.
`schema.sql` là bản `pg_dump` 17.11 sinh lại sau 0082 (`infra/db/schema.sql:6-7`).

| Nhóm (module) | Số bảng | Bảng (tên DB) | Quan hệ chính ra ngoài nhóm |
|---|---|---|---|
| Lõi (auth, users, companies, notifications, settings) | 9 | companies, company_settings, users, user_sessions, audit_logs, notifications, delete_requests, system_settings, schema_migrations | Gốc `companies.id`; `system_settings` dùng chung toàn hệ thống; `audit_logs` cố ý không có FK tới companies |
| Phân quyền (access) | 3 | access_grants, access_owner_grants, access_supplier_scopes | `-> users.id` (cascade) |
| QS - sản phẩm (materials, paintcolors) | 12 | products, product_histories, product_combos, favorite_products, import_drafts, 6 bảng `product_*_specs`, paint_colors | `product_id -> products`; view `product_catalog` = products + 6 bảng specs |
| QS - dự án (projects, takeoff, quotations, estimates) | 8 | projects, project_data_entries, project_edit_requests, project_histories, quotation_lines, cost_estimate_lines, work_items, work_item_histories | `project_code -> projects`; `project_histories` không có FK tới projects (xoá kèm bằng code) |
| Mua hàng | 5 | purchase_orders, purchase_order_items, purchase_proposals, proposal_discount_items, proposal_payment_installments | `requester_id -> users` |
| Kinh doanh (sales, floorplan) | 12 | sales_leads + 9 bảng con (activities, scores, appointments, tasks, insights, recordings, scopes, live_suggestions, bid_registrations), floorplan_libraries, floorplan_samples | `sales_leads.project_code -> projects`; bảng con `-> sales_leads` (cascade) |
| Triển khai | 6 | delivery_projects, delivery_project_members, delivery_subcontractors, delivery_phases, delivery_tasks, delivery_task_comments | `delivery_projects.lead_id -> sales_leads`, `.project_code -> projects` |
| Lịch | 2 | calendar_events, calendar_event_guests | `-> users` |
| HR | 22 | hr_org_units, hr_employees, hr_attendance_logs, hr_payroll_runs, hr_candidates... | `hr_employees.user_id -> users` |
| IT | 2 | it_tickets, it_assets | `created_by -> users` |
| Báo cáo Lark | 1 | lark_report_channels | chỉ `company_id` |
| Chat | 16 | chat_users, chat_conversations, chat_messages, chat_media, chat_scheduled_messages... | Không có FK ra ngoài |

Lọc theo công ty:
- **41** bảng có cột `company_id`.
- **31** bảng con lấy công ty qua bảng cha (khoá `tenant` trong `db-map.json`).
- `TenantTables` gồm đúng 41 + 31 = **72** tên (`backend/internal/platform/database/postgres.go:38-57`).
- Mọi bảng theo công ty mới từ 0055 đến 0082 đã có trong `TenantTables`.
- Cố ý không lọc theo công ty: `companies`, `user_sessions`, `system_settings`, `schema_migrations`, 16 bảng `chat_*`, 6 bảng `product_*_specs` (đọc qua bảng lõi products).

Chi tiết cột: [schema-hien-hanh.md](../database/schema-hien-hanh.md).

## 7. Triển khai (D5)

```mermaid
flowchart LR
  I[Internet] -->|80 / 443| W[web - Caddy + React]
  subgraph VPS[VPS - Docker Compose qspro, mạng 172.30.0.0/24]
    W -->|@backend| A[api :3000]
    W -->|S3_DOMAIN| M[(minio :9000)]
    A --> D[(db postgres:17)]
    A --> M
    MG[migrate - chạy 1 lần] -.-> D
    MI[minio-init - chạy 1 lần] -.-> M
    B[backup-db.sh - cron 02:30]
  end
```

| Container | Image / build | Cổng | Volume | Ghi chú |
|---|---|---|---|---|
| web | `infra/docker/frontend.Dockerfile` (node 22 build -> caddy 2.10) | 80, 443, 443/udp | caddy_data, caddy_config, Caddyfile (mount) | `VITE_API_URL` nạp lúc build; Caddyfile đổi thì container tự tạo lại (`.env.caddy`) |
| api | `infra/docker/backend.Dockerfile` (golang 1.25 -> alpine 3.22) | không mở ra host | uploads | Chờ db, migrate, minio, minio-init; healthcheck `/healthz` (`infra/deploy/docker-compose.yml:125-137`) |
| migrate | dùng lại image api, `/app/qspro-migrate` | - | - | Chạy xong thì thoát; lỗi thì deploy dừng, bản cũ vẫn chạy |
| db | postgres:17-alpine | `127.0.0.1:5432` (chỉ qua SSH tunnel) | pgdata | Lần đầu nạp `infra/db/schema.sql` (`docker-compose.yml:29`), xem mục 10 |
| minio | `infra/docker/minio.Dockerfile` (build từ mã nguồn) | console `127.0.0.1:9001` | minio_data | API 9000 chỉ ra ngoài qua Caddy `S3_DOMAIN` |
| minio-init | cùng image minio | - | - | Tạo bucket riêng tư, user ứng dụng, xoá `chat/in/` sau 1 ngày |

`deploy.sh` chạy theo thứ tự (`infra/deploy/deploy.sh`):
1. Kiểm `.env` (`:22-27`).
2. `git pull` (`:29-32`).
3. Build (`:41`).
4. **Chỉ sao lưu database** (`BACKUP_ONLY_DB=1`, `:43-47`).
5. Chạy migrate (`:50-53`).
6. `up -d` (`:56-60`).
7. Chờ api healthy (`:63-69`).

Sao lưu đầy đủ chạy bằng cron lúc 02:30 (`infra/deploy/setup-server.sh:73-81`):
- `pg_dump`: giữ `BACKUP_KEEP_DAYS` (14 ngày).
- Tar thư mục uploads, bỏ `dezonvn/`: giữ `BACKUP_FILES_KEEP_DAYS` (7 ngày).
- `mc mirror` tệp chat: không dọn (`infra/scripts/backup-db.sh`).

Thao tác: [trien-khai-vps-cloudfly.md](../../04-van-hanh/trien-khai-vps-cloudfly.md).

## 8. Tích hợp ngoài & job nền

| Hệ thống / Job | Dùng để | Bật bằng | File |
|---|---|---|---|
| Lark webhook mua hàng | Thẻ đơn mua / đề xuất | `PURCHASE_WEBHOOK` (rỗng = webhook mặc định ghi trong code) | `backend/internal/modules/purchasing/service_send.go:23` |
| Lark webhook báo cáo | Báo cáo SP nhập mới | `REPORT_WEBHOOK` (rỗng thì lấy `PURCHASE_WEBHOOK`) | `backend/internal/modules/reports/service.go` |
| Lark kênh theo lịch (N26) | Bot Lark theo từng công ty, webhook lưu trong DB, chỉ nhận host `open.larksuite.com` / `open.feishu.cn` | `LARK_JOB` (chỉ `1` mới bật), `APP_URL` | `backend/internal/modules/larkreport/webhook.go:27-52` |
| Lark Open API | Ảnh cũ trên Drive (`/media`); ghi Sheets nhà thầu đăng ký | `LARK_APP_ID`, `LARK_APP_SECRET`, `LARK_DOMAIN`; `BID_SHEET` | `files/service.go:144-187`, `sales/service_bid_sheet.go:47-57` |
| Gemini REST | Phân tích khách, gợi ý Live, Dezbot QS (function calling) | `GEMINI_API_KEY`, `GEMINI_MODEL` (mặc định `gemini-3.8-flash`), `GEMINI_LIVE_MODEL` | `backend/internal/platform/gemini/` (`gemini.go`, `chat.go`) |
| Gemini Live API | Huấn luyện tư vấn bằng giọng: máy chủ cấp token tạm, trình duyệt nối `wss` | `GEMINI_VOICE_MODEL` + khoá | `backend/internal/platform/gemini/live_token.go` |
| Vua Thầu (vào) | `GET /public/bids` (công khai) và ghi nhà thầu đăng ký | `BID_SYNC_KEY` (header `X-Bid-Key`) | `backend/internal/modules/sales/handler.go:209-235` |
| Đọc Kinh doanh (vào) | Hệ thống ngoài đọc leads / staff | `SALES_READ_KEYS` | `backend/internal/modules/sales/apikey.go` |
| dezon.vn (WordPress) | Nhập dự án và ảnh | không có biến (`https://dezon.vn` ghi cứng) | `backend/internal/modules/projects/service_dezonvn.go:113-120` |
| SMTP | OTP email của chat | `SMTP_HOST` (rỗng = ghi OTP vào log) | `backend/internal/platform/mailer/` |
| Web Push | Thông báo đẩy của chat | đủ 3 biến `CHAT_VAPID_*` | `backend/internal/platform/webpush/` |
| MinIO / S3 | Tệp chat | `CHAT_S3_ENDPOINT` + khoá | `backend/internal/platform/objstore/` |
| Redis | Rate limit dùng chung | `REDIS_URL` | `backend/internal/platform/redis/` |
| Job báo cáo SP mới | Thứ 4 và thứ 7 lúc 08:00 giờ VN, gửi bù 70 giây sau khởi động | `REPORT_JOB` (chỉ `0` mới tắt) | `backend/internal/jobs/worker.go:130-135` |
| Job nhắc gia hạn công ty | Hằng ngày 08:05, chỉ gửi chuông trong app | `REPORT_JOB` | `worker.go:137-142` |
| Job kênh Lark theo lịch | Mỗi phút; nhận buổi gửi bằng `ClaimSlot`, gửi bù trễ tối đa 2 giờ | `LARK_JOB` | `worker.go:144-150`, `larkreport/job.go` |
| Worker tin hẹn giờ của chat | Mỗi 15 giây (`FOR UPDATE SKIP LOCKED`) | Luôn bật | `backend/internal/modules/chat/service_scheduled.go:25`, `backend/cmd/api/main.go:36` |
| Dọn tệp chat | Mỗi 30 phút | Khi bật objstore | `backend/internal/modules/chat/media.go:83` |

## 9. Thay đổi so với lần quét trước

So với `782b792` (2026-11-26), có 117 commit:
- **Module tăng từ 20 lên 26.** Thêm `access` (phân quyền N21), `assistant` (Dezbot QS N54), `calendar` (Lịch), `floorplan` (Mặt bằng), `larkreport` (kênh Lark N26), `paintcolors` (màu sơn).
  - `access` được truyền vào 16 module.
  - `contracts` tăng từ 24 lên 54 interface.
- **Route Go tăng từ 170 lên 239.** Các module mới góp 39 route. Kinh doanh tăng từ 25 lên 45.
  - Thêm route công khai `/public/bids` cho Vua Thầu.
  - Số đóng băng vẫn là 80 / 80 / 9.
  - Thêm middleware `RequireStaffManager` cho subadmin.
- **Bảng tăng từ 82 lên 98, migration từ 52 lên 78** (0051-0052, 0055-0062, 0067-0082).
  - `TenantTables` tăng từ 57 lên 72, bảng con có khoá tenant từ 27 lên 31.
  - Không còn số 0051, 0052 bị nhảy; thay vào đó thiếu số 0063-0066.
  - `schema.sql` đã được sinh lại bằng `pg_dump`, hết lệch so với migration.
- **Giao diện:**
  - Lịch và Dezbot QS chuyển từ dữ liệu mẫu sang gọi server.
  - Dự án được xếp lại thành trang Trộn (bản trước ghi nhầm là mẫu).
  - Kinh doanh thêm Mặt bằng, stream gợi ý Live, huấn luyện giọng (trình duyệt nối thẳng Gemini Live).
  - Thêm `accessService`, `ViewAsBanner`.
  - Số trang: Thật 4 -> 5, Trộn 5 -> 6, Mẫu 12 -> 10.
- **Tích hợp và job:**
  - Thêm job kênh Lark theo lịch (`LARK_JOB`).
  - Gemini dùng chung cho sales và assistant, thêm 2 model Live.
  - Thêm Lark Sheets, Vua Thầu, nhập từ dezon.vn.
  - `config.go` có 54 biến (thêm `LARK_JOB`, `APP_URL`, `BID_SYNC_KEY`, `BID_SHEET`, `GEMINI_LIVE_MODEL`, `GEMINI_VOICE_MODEL`).
- **Triển khai:**
  - Caddy thêm `/son2-spec.js`.
  - `deploy.sh` chỉ sao lưu database.
  - Kho file giữ 7 ngày và bỏ `dezonvn/`.
- **Đã sửa từ mục 10 cũ:** `schema.sql` lệch migration; khoảng trống số 0051-0052.

## 10. Điểm đáng chú ý

Xếp từ quan trọng đến nhẹ.

- **Cao - VPS mới sẽ dừng ở bước migrate.**
  - Compose nạp `schema.sql` khi volume trống (`infra/deploy/docker-compose.yml:29`). Chú thích `:28` ghi là "đánh dấu migration 0001..hiện tại đã chạy", nhưng `schema.sql` chỉ có `CREATE TABLE schema_migrations` (`infra/db/schema.sql:12406`), không có dòng dữ liệu.
  - Sau đó service `migrate` chạy `/app/qspro-migrate` mà không có `--baseline` (`docker-compose.yml:47`). Migrate coi 0001-0082 là chưa chạy và chạy lại từ đầu (`backend/cmd/migrate/main.go:160-195`), nên sẽ lỗi vì bảng / cột đã có.
  - Hướng dẫn triển khai không nhắc `--baseline` (`backend/docs/DATABASE.md:80` có nhắc).
  - Kết luận suy từ code, chưa chạy thử.
- **Cao - Webhook Lark thật vẫn là mặc định.**
  - `DefaultPurchaseWebhook` ghi cứng trong code (`backend/internal/config/config.go:104`, `:132`). `REPORT_WEBHOOK` rỗng thì dùng chung webhook này, và `REPORT_JOB` mặc định bật.
  - Compose truyền `${PURCHASE_WEBHOOK:-}` (`docker-compose.yml:64-66`).
- **Vừa - `AUTH_SECRET` có giá trị mặc định** (`config.go:101`, `:128`). Go không chặn khi thiếu, chỉ compose và `deploy.sh:27` bắt buộc. Khoá JWT của chat cũng suy ra từ biến này khi `CHAT_JWT_SECRET` rỗng.
- **Vừa - `/files/*` công khai** (`backend/internal/server/server.go:117`). Thư mục này nay chứa cả ghi âm hội thoại Kinh doanh (`backend/internal/modules/sales/service_recording.go:24`); chỉ phần ngẫu nhiên trong tên file bảo vệ.
- **Vừa - `APP_URL` không có tác dụng trên production.** Biến có trong `infra/deploy/.env.example:70` nhưng compose không truyền. Vì vậy link trên thẻ Lark luôn là `https://pro.dezon.vn` (`config.go:103`).
- **Vừa - `LARK_JOB=1` đặt sẵn trong `infra/deploy/.env.example:68`**, trong khi code mặc định tắt. VPS mới dựng bằng `setup-server.sh` sẽ tự gửi Lark theo lịch.
- **Vừa - Phụ thuộc ngược tăng lên.** Nhóm nền đã biết tới module nghiệp vụ:
  - users -> sales, hai setter.
  - access -> sales.
  - projects -> sales.
  - users -> hr.

  Tất cả đúng khuôn contracts (`backend/internal/server/routes.go:135`, `:175-179`), nhưng chú thích đầu MODULE WIRING (`:118-119`) vẫn ghi "chỉ hai setter".
- **Vừa - larkreport và reports đọc thẳng bảng của module khác** (db_san_pham, du_an, db_bao_gia...) bằng NoScope, có lọc `cong_ty_id` tường minh. Không đi qua contracts (`backend/internal/modules/larkreport/postgres_content.go:19-27`, `backend/internal/modules/reports/postgres.go:21-29`).
- **Vừa - Bản mirror tệp chat trong sao lưu không bao giờ bị dọn** (`infra/scripts/backup-db.sh:52-72`). Tài liệu vận hành vẫn ghi "giữ 14 ngày" cho cả kho file (`docs/04-van-hanh/trien-khai-vps-cloudfly.md:33`).
- **Vừa - Giao diện lệch quy tắc:**
  - Lưu dữ liệu nghiệp vụ trong localStorage: `frontend/src/services/kdRequestService.js:14-23`, `frontend/src/pages/Marketing/components/AdsSpendTab.jsx:114-118`.
  - Khoảng 120 lời gọi `alert` / `confirm` / `prompt` ngoài QS (vd `frontend/src/pages/KinhDoanh/KinhDoanh.jsx:146`, `frontend/src/pages/QuanLyThietKe/delivery.jsx:85`).
  - Dashboard và Topbar còn dùng chuông mẫu `components/layout/NotificationBell` (`frontend/src/pages/Dashboard/Dashboard.jsx:8`, `frontend/src/components/layout/Topbar.jsx:6`).
  - Dự án giả `__cty` (`/projects/__cty/data`) đang được dùng làm kho khoá-giá trị chung của công ty (`AdsSpendTab.jsx:250`, `frontend/src/pages/QuanLyThietKe/components/PoDetailFields.jsx:16`).
- **Thấp - Chat chưa nối SMS và quét virus.** `chat.Deps` không nhận `SMS` / `Scan` (`routes.go:184-185`), nên OTP SMS chỉ ghi log và tệp tải lên được coi như sạch.
- **Thấp - `paintcolors` cho nhập màu chỉ dựa vào vai trò** (`RequireAdmin`), không gọi `Access.Can` (`backend/internal/modules/paintcolors/handler.go:18`, `:32`).
- **Thấp - Chặn SSRF khi tải ảnh báo giá chỉ so tên host bằng regex.** Không chặn tên miền trỏ về IP nội bộ, IPv6 hay chuyển hướng (`backend/internal/modules/quotations/service_image.go:29-45`).
- **Thấp - Thiếu số migration 0063-0066 mà không có ghi chú.** Database nào từng chạy số cũ sẽ lỗi khi chạy 0068-0071 (chưa xác minh production). Riêng 0071 thiếu khối kiểm trước / xác minh sau.
- **Thấp - Chú thích lệch code:**
  - Caddyfile ghi "file 50 MB", thật là 300 MB (`infra/deploy/Caddyfile:30`).
  - Compose ghi Gemini mặc định `gemini-2.5-flash`, thật là `gemini-3.8-flash` (`docker-compose.yml:90`).
  - `backend/docs/DATABASE.md:37` ghi 9 bảng chat, thật là 16.
  - `CLAUDE.md` thiếu `/son2-spec.js`.
  - `TOKEN_TTL_DAYS`: code mặc định 7, compose mặc định 30.
- **Thấp - Module và file lớn:**
  - chat 13.5k dòng.
  - `frontend/src/pages/Chat/state/chatStore.js` 2908 dòng.
  - `contracts.ProductLister` chỉ được `materials` cài mà không ai dùng (`backend/internal/modules/materials/service.go:73`).
  - Module hr (22 bảng) không có `postgres.go` riêng.
- **Thấp - Còn trang mẫu và code chết.**
  - 10 / 22 trang còn là mẫu; `/qs-pro` vẫn nhúng bản cũ trên onrender.com.
  - Code chết không ai import: `BangLuongTab.jsx`, `TuyenDungTab.jsx`, `DuAn/TienDoTab.jsx`, `data/qsData.js`, `frontend/src/pages/QS.css`.
- **Thấp - Production không có Redis**, nên rate limit đếm trong bộ nhớ; `RATE_LIMIT_RPS` mặc định là không giới hạn.
