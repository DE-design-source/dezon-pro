# Data dictionary - từ điển dữ liệu

> **Cập nhật 2026-10-12:** tài liệu này mô tả database `qspro_en` TRƯỚC refactor (mốc audit). Cấu trúc đang chạy: [schema-hien-hanh.md](schema-hien-hanh.md); kết quả triển khai: [ket-qua-trien-khai.md](ket-qua-trien-khai.md).

> Sinh từ catalog `qspro_en` ngày 2026-10-12 (kiểu, NULL, mặc định, ràng buộc, chú thích cột trong DB) + chú giải từ truy vết code.
> Cột "Ý nghĩa" lấy nguyên văn `COMMENT ON COLUMN` trong database (tiếng Anh, viết khi đổi tên 2026-10-07; 39 cột Công tắc - Ổ cắm chỉ ghi tên cũ).
> Cột "Tên trong code" là khoá mà backend Go dùng khi gọi lớp dữ liệu (`backend/internal/platform/database`, dịch sang tên database theo `db-map.json`); API trả về client bằng khoá camelCase riêng (xem [database-dependencies.md](database-dependencies.md)).
> Đây là từ điển của schema HIỆN TẠI. Thay đổi đề xuất ghi ở cột "Phân loại / ghi chú" và ở [proposed-schema.md](proposed-schema.md).

**Phân loại dư thừa:** A = dữ liệu gốc, B = snapshot tại thời điểm, C = dẫn xuất / tổng lưu sẵn, D = dư thừa không có lý do. Cột không ghi gì = A.

## `companies` (`cong_ty`)

Công ty (tenant) + gói dịch vụ. 3 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | uuid | không | gen_random_uuid() | PK | Company (tenant) primary key |  |
| `name` | `ten` | text | không |  |  | Company display name |  |
| `code` | `ma` | text | có |  | UNIQUE | Unique lowercase slug of the company (e.g. 'dezon'); generated from the name on creation | Từ 0087 (2026-12-10): super sửa được mã của mọi công ty, kể cả công ty chính; code không còn nhận ra công ty chính bằng mã `dezon` mà bằng cột `is_main`. |
| `logo_url` | `logo_url` | text | có |  |  | URL of the company logo |  |
| `primary_color` | `mau_chinh` | text | có |  |  | Brand primary color (CSS value) applied to the UI theme |  |
| `features` | `tinh_nang` | text | có | ''::text |  | Comma-separated list of feature modules enabled by the service plan (dash,boc,chiphi,...) | **Đa trị**: Danh sách module cách nhau dấu phẩy; chỉ trình duyệt kiểm tra. |
| `user_limit` | `gioi_han_user` | integer | có | 10 | CHECK | Maximum number of user accounts allowed by the plan (0 = unlimited) |  |
| `is_active` | `active` | boolean | có | true |  | Whether the company account is active |  |
| `expiry_date` | `han_dung` | date | có |  |  | Subscription expiry date (NULL = no expiry) |  |
| `note` | `ghi_chu` | text | có |  |  | Internal note written by the system administrator | **NHẠY CẢM nội bộ**: Ghi chú của super admin nhưng đang trả về cho mọi user của công ty qua login/me. |
| `created_at` | `ngay_tao` | timestamp with time zone | có | now() |  | When the company was created |  |
| `email` | `email` | text | có |  |  | Contact / billing email | **NHẠY CẢM (PII)** |
| `phone` | `sdt` | text | có |  |  | Contact phone number | **NHẠY CẢM (PII)** |
| `last_reminder_date` | `nhac_lan_cuoi` | date | có |  |  | Date (Vietnam time) the most recent in-app expiry reminder was sent | Từ migration 0012 (M17.3, giả định): nhắc gia hạn trong ứng dụng ghi cột này (server Go `companies.NhacGiaHan`); đổi `han_dung` thì xoá. Thôi DEPRECATED, ra khỏi danh sách xoá D-09. |
| `reminder_milestone` | `nhac_moc` | integer | có |  |  | Days-before-expiry milestone already reminded (30/14/7/3/1/0); values outside that set (legacy -1, 5) = not reminded | Từ migration 0012 (M17.3): mỗi mốc gửi 1 lần cho admin đang hoạt động; không CHECK vì dữ liệu cũ có -1. Đổi `han_dung` thì xoá. Ra khỏi danh sách xoá D-09. |
| `has_dezon_catalog_access` | `dung_sp_dezon` | boolean | có | false |  | Whether the company may use Dezon's shared product catalog |  |
| `is_main` | `la_cong_ty_chinh` | boolean | không | false | UNIQUE một phần | Main (owner) company: shared product catalog, public bids, Lark product report, supplier scope. At most one row is true. | Migration 0087 (2026-12-10): unique index `uq_companies_is_main` (`(is_main) WHERE is_main`); migration đánh dấu công ty mã `dezon`. Lọc `la_cong_ty_chinh=is.true`; không có công ty chính thì các tính năng của công ty chính tắt / rỗng. `infra/scripts/create-super.sh` gắn super mới vào công ty này. |

## `users` (`users`)

Tài khoản đăng nhập, vai trò, quyền. 9 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | uuid | không | gen_random_uuid() | PK | User primary key |  |
| `username` | `username` | text | không |  | CHECK | Login name, always lowercase | **Khoá nghiệp vụ**: Code coi là duy nhất TOÀN HỆ THỐNG nhưng DB chỉ unique theo (company_id, username). Đang có 1 cặp trùng. |
| `full_name` | `ho_ten` | text | có | ''::text |  | Full name of the user ('' when not provided) |  |
| `password_hash` | `password_hash` | text | không |  |  | bcrypt hash of the password | **NHẠY CẢM**: bcrypt; không trả về client (userOut). Thu hẹp các select * đang nạp cột này. |
| `role` | `role` | text | không | 'staff'::text | CHECK | Access role: super (system admin), admin (company owner), subadmin (manages staff accounts within own rights), staff | Từ 0053 (2026-11-27, M14.7): thêm `subadmin` (nhãn giao diện "Admin"). |
| `is_active` | `active` | boolean | không | true |  | False when the account is locked |  |
| `created_at` | `created_at` | timestamp with time zone | không | now() |  | When the account was created |  |
| `last_login_at` | `last_login` | timestamp with time zone | có |  |  | Time of the most recent successful login |  |
| `permissions` | `perms` | text | có | ''::text |  | Comma-separated permission keys for staff ('' for admin/super = unrestricted) | **Đa trị**: Danh sách khoá quyền cách nhau dấu phẩy; server chỉ kiểm sp_edit / sp_duyet. |
| `company_id` | `cong_ty_id` | uuid | không |  | FK | Company the user belongs to; required for every account, super included (migration 0086) | Từ 0086 (2026-12-10): NOT NULL; tài khoản cũ chưa có công ty được gán về công ty mã `dezon` (không có thì công ty tạo sớm nhất). Super mới tạo bằng `create-super.sh` gắn vào công ty chính (`is_main`, từ 0087). |
| `email` | `email` | text | có |  |  | User email; can be used to log in instead of the username | **NHẠY CẢM (PII)**: Dùng đăng nhập thay username; không có ràng buộc duy nhất. |
| `department` | `phong_ban` | text | có |  |  | Department of the user (shown in the new-product Lark report) |  |
| `ui_preferences` | `ui_prefs` | jsonb | không | '{}'::jsonb |  | Per-user UI preferences (saved column sets etc.); inner keys are not renamed |  |

## `user_sessions` (`phien_dang_nhap`)

Phiên đăng nhập lưu phía máy chủ - thêm bằng migration 0014 (2026-10-15, M1.2), không có trong mốc audit `qspro_en`.
Mỗi lần đăng nhập 1 dòng; token ký HMAC mang `id` (khoá `sid`). Đăng xuất xoá dòng -> token hết hiệu lực ngay; tự đổi mật khẩu
xoá các phiên khác của tài khoản; admin đặt lại mật khẩu xoá mọi phiên của tài khoản đó; xoá tài khoản xoá phiên (CASCADE). Dòng quá hạn bị bỏ qua và được dọn ở lần đăng nhập kế tiếp
của tài khoản. **Xếp loại (quy tắc 25): bảng hệ thống, xuyên công ty** - kiểm phiên chạy trước khi biết công ty nên mọi truy vấn
`NoScope: true` (`backend/internal/modules/auth/postgres.go`), luôn lọc tường minh theo `id` / `user_id`; không có `company_id`
(công ty của phiên = công ty của `users`), không khai `tenant` trong `db-map.json` và không vào `TenantTables` (trước 0086 super không có
công ty; thêm vào `TenantTables` sẽ đổi thứ tự xoá dữ liệu khi xoá công ty). Thay cho lọc dự phòng: chỉ module auth được chạm bảng
(test `TestPhienChiTruyCapQuaAuth` trong `backend/internal/modules/auth`); module khác thu hồi phiên qua
`contracts.SessionInvalidator.RevokeUserSessions`. Ghi chú: chú thích trong file migration 0014 viết `RemoveSessions` - tên hàm
thật là `RemoveSession` (đăng xuất) / `RemoveUserSessions` (thu hồi theo tài khoản); không sửa file migration vì đã áp (checksum).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | uuid | không | gen_random_uuid() | PK | Session id, embedded in the token payload as "sid" | Không phải bí mật: token còn cần chữ ký `AUTH_SECRET`. |
| `user_id` | `user_id` | uuid | không |  | FK CASCADE | Account that logged in; sessions are deleted with the account | Index `idx_user_sessions_user_id`: thu hồi theo tài khoản + dọn phiên quá hạn. |
| `created_at` | `tao_luc` | timestamp with time zone | không | now() |  | Login time |  |
| `expires_at` | `het_han` | timestamp with time zone | không |  | CHECK > `created_at` | Same as the token expiry (login time + 7 days) | **C (dẫn xuất)**: = `exp` của token; nguồn chuẩn là lúc server ký token. |

## `sales_leads` (`kd_khach_hang`)

Khách hàng tiềm năng / cơ hội của trang Kinh doanh - migration 0015 (2026-10-28), module `backend/internal/modules/sales`. **Xếp loại (quy tắc 25): tenant-owned, bảng gốc** (`company_id`, có trong `TenantTables`). Kéo khách sang `thiet-ke` / `thi-cong` tự tạo dòng `delivery_projects` trong cùng transaction (`contracts.DeliveryFromLead`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Owning company; set from the login session, never from the client. |  |
| `customer_name` | `ten_khach` | text | không |  | CHECK | Customer (person or company) name shown on the card. |  |
| `phone` | `sdt` | text | không | '' |  | Customer phone, free text. |  |
| `email` | `email` | text | không | '' |  | Customer email, free text. |  |
| `address` | `dia_chi` | text | không | '' |  | Project / customer address. |  |
| `lead_source` | `nguon` | text | không | '' |  | Where the lead came from (Giới thiệu, Website, ...). Open list, no CHECK. |  |
| `sales_unit` | `phong_kd` | text | không | 'dan-dung' | CHECK | Sales department: dan-dung (residential) / du-an (projects). |  |
| `stage` | `giai_doan` | text | không | 'tiep-can' | CHECK | Pipeline stage key (frontend STAGES in kinhDoanhData.js). |  |
| `board_stage` | `giai_doan_con` | text | có |  | CHECK | Sub-stage on the Thiết kế / Thi công boards; null = not placed on a board yet. |  |
| `project_type` | `loai_cong_trinh` | text | không | '' |  | Building type (Nhà phố, Biệt thự, ...). |  |
| `scale_note` | `quy_mo` | text | không | '' |  | Free-text scale, e.g. "200m2 x 3 tầng". |  |
| `estimated_value_vnd` | `gia_tri_vnd` | numeric(18,0) | không | 0 | CHECK | Value typed by sales, VND. Ignored for display when project_code is set (quote total wins). | Giao diện hiển thị tổng báo giá QS (thanhTienBan, chưa VAT) thay cho cột này khi `project_code` có giá trị. |
| `categories` | `hang_muc` | text[] | không | '{}' |  | Work categories requested (display only, never filtered on). | Danh sách chỉ để hiển thị (quy tắc 6); mảng `text[]`, không lọc theo phần tử. |
| `concept_note` | `concept` | text | không | '' |  | Design concept / style wishes. |  |
| `note` | `ghi_chu` | text | không | '' |  | General note. |  |
| `is_partner_handover` | `doi_tac` | boolean | không | false |  | True when the signed job is handed to a partner company. |  |
| `creator_name` | `nguoi_tao_ten` | text | không | '' |  | Display name of the salesperson who created the lead (free text, may differ from created_by). | Tên hiển thị tự do (danh bạ nhân sự chưa có trong database). |
| `manager_name` | `quan_ly` | text | không | '' |  | Display name of the managing salesperson (free text). |  |
| `assignees` | `phu_trach` | jsonb | không | '[]' | CHECK | Document read/written whole: [{"name": text, "role": text}] - people on the card. | jsonb tài liệu nguyên khối (quy tắc 19): `[{"name": text, "role": text, "username"?: text, "since"?: "yyyy-mm-dd", "dept"?: "kinhdoanh"\|"ctv"\|"concept"\|"thietke"\|"nhathau"}]`, tối đa 50 phần tử. `username` = tài khoản được giao (GET /sales/staff); `since` = ngày nhận phụ trách (người mới không gửi -> hôm nay giờ VN; người cũ, khớp theo `username` rồi theo `name`, không gửi -> giữ giá trị đã lưu); `dept` = nhóm trên khối Phụ trách (không gửi -> giữ giá trị đã lưu). |
| `handoff` | `ban_giao` | jsonb | có |  | CHECK | Document read/written whole: last handoff slip {"status","dept","requestedAt","assignee"}; null = none. | jsonb tài liệu nguyên khối: `{"status","dept","requestedAt","assignee"}` (giá trị chuỗi hoặc null). |
| `boq_file_name` | `file_boq` | text | không | '' |  | Name of the BOQ file the customer sent (name only, no upload yet). |  |
| `project_code` | `ma_da` | text | có |  | FK SET NULL | Linked QS project (projects.project_code); its quote total is shown as the lead value. |  |
| `won_at` | `ngay_chot` | timestamp with time zone | có |  |  | Set by the service when the lead first enters a won stage (chot-hd, thiet-ke, thi-cong, bao-gia-thi-cong); cleared when moved back. | **C (dẫn xuất)**: nguồn chuẩn là `stage`; service đặt khi lần đầu vào nhóm đã chốt, xoá khi quay lại. |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | User who created the row; set null if the user is deleted. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |
| `stage_changed_at` | `ngay_doi_giai_doan` | timestamp with time zone | không | now() |  | When the lead entered its current stage (set by the service when stage changes; backfilled from updated_at). | Migration 0053. Giao diện: "Đã ở giai đoạn này N ngày" (`stageChangedAt`). |
| `bid_title` | `moi_thau_tieu_de` | text | không | '' |  | Public project title of the bid invitation; empty = "<project_type> – <customer_name>". | Migration 0062 (Vua Thầu). Chỉ dùng khi khách ở tab Mời thầu (`kdOptions.moiThau` của công ty, không có cột riêng); `GET /api/v1/public/bids` (không đăng nhập, chỉ công ty chính: `is_main`, trước 0087 là công ty mã `dezon`) tính `slug` từ tiêu đề. |
| `bid_province` | `moi_thau_tinh` | text | không | '' |  | Province / city shown publicly on bid.vuathau.com.vn. | Migration 0062. |
| `bid_ward` | `moi_thau_phuong` | text | không | '' |  | Ward / commune shown publicly; never the detailed address. | Migration 0062. |
| `bid_description` | `moi_thau_mo_ta` | text | không | '' |  | Public description: lines "1. ..." are headings, lines "- ..." are bullets. | Migration 0062. |
| `bid_result` | `moi_thau_ket_qua` | text | không | '' |  | Public announcement of the bid result; empty = not announced. | Migration 0062. |
| `bid_open_date` | `moi_thau_ngay_mo` | date | có |  |  | Date bidding opens (business date, Vietnam time); null = the day the lead was switched to Mời thầu. | Migration 0062. Null: API công khai lấy ngày của `kdOptions.moiThau[id].at` (giờ VN). |
| `bid_deadline` | `moi_thau_han` | date | có |  |  | Last day to join the bid (business date, Vietnam time); null = 30 days after the lead was switched to Mời thầu. | Migration 0062. Null: API công khai lấy ngày gạt + 30. |
| `bid_start_date` | `moi_thau_khoi_cong` | date | có |  |  | Expected construction start date; null = not set. | Migration 0062. |
| `bid_finish_date` | `moi_thau_hoan_cong` | date | có |  |  | Expected completion date; null = not set. | Migration 0062. |

## `sales_lead_activities` (`kd_cham_soc`)

Lịch sử chăm sóc khách hàng - migration 0015. **Bảng con** của `sales_leads` (không có `company_id`; db-map `tenant` qua `lead_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `lead_id` | `khach_hang_id` | bigint | không |  | FK CASCADE | Owning lead; rows are deleted with it. |  |
| `activity_date` | `ngay` | date | không |  |  | Business date of the contact. |  |
| `activity_kind` | `loai` | text | không |  | CHECK | call / meeting / site / zalo / email / quote / note. |  |
| `title` | `tieu_de` | text | không |  | CHECK | Short title. |  |
| `content` | `noi_dung` | text | không | '' |  | What happened. |  |
| `outcome` | `ket_qua` | text | không | '' | CHECK | Customer reaction: good / neutral / bad, empty for plain notes. |  |
| `next_follow_up_date` | `hen_tiep` | date | có |  |  | Planned next contact date; null = none. |  |
| `next_note` | `ghi_chu_hen` | text | không | '' |  | What to do at the next contact. |  |
| `author_name` | `nguoi_viet` | text | không | '' |  | Display name of the writer at the time (snapshot). | **B (snapshot)**: tên người viết tại thời điểm ghi. |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | User who wrote the row; set null if the user is deleted. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |

## `sales_lead_scores` (`kd_cham_diem`)

Chấm điểm deal 6 tiêu chí × 4 câu của trang khách hàng dạng dashboard - migration 0053 (2026-11-22). **Bảng con** của `sales_leads`, 1 dòng / khách (không có `company_id`; db-map `tenant` qua `lead_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `lead_id` | `khach_hang_id` | bigint | không |  | PK, FK CASCADE | Owning lead (primary key); row is deleted with it. |  |
| `checks` | `tieu_chi` | jsonb | không | '{}' | CHECK | Document read/written whole: {"<criterion key>": [bool x4]} - which questions are answered yes. | jsonb tài liệu nguyên khối: `{"tien"\|"quyetdinh"\|"dat"\|"thoidiem"\|"nhucau"\|"canhtranh": [bool, bool, bool, bool]}`; API chỉ nhận `true` / `false`. |
| `history` | `lich_su` | jsonb | không | '[]' | CHECK | Document read/written whole: [{"at": ISO time, "score": deal score}] appended on each save (capped by the service). | jsonb tài liệu nguyên khối: `[{"at": "ISO UTC", "score": number}]`, chỉ thêm khi điểm deal đổi, giữ 500 điểm cuối; dùng cho "So với tuần trước". |
| `updated_by` | `nguoi_sua` | text | không | '' |  | Display name of the last editor (snapshot). | **B (snapshot)**. |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last save time. |  |

## `sales_lead_appointments` (`kd_lich_hen`)

Lịch hẹn với khách hàng (khối "Việc tiếp theo") - migration 0053, CHECK giờ kết thúc sau giờ bắt đầu ở 0054. **Bảng con** của `sales_leads` (không có `company_id`; db-map `tenant` qua `lead_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `lead_id` | `khach_hang_id` | bigint | không |  | FK CASCADE | Owning lead; rows are deleted with it. |  |
| `appointment_date` | `ngay` | date | không |  |  | Meeting date. |  |
| `start_time` | `gio_bat_dau` | text | không | '' | CHECK | Start time HH:MM (local Vietnam time); empty = not set. |  |
| `end_time` | `gio_ket_thuc` | text | không | '' | CHECK | End time HH:MM; empty = not set. | `ck_sales_lead_appointments_end_time_after_start` (0054): `start_time = '' or end_time = '' or end_time > start_time`. |
| `title` | `tieu_de` | text | không |  | CHECK | Short title. |  |
| `meeting_mode` | `hinh_thuc` | text | không | '' |  | How the meeting happens (Họp trực tiếp, Online, ...). Open list, no CHECK. |  |
| `place` | `dia_diem` | text | không | '' |  | Meeting place / link. |  |
| `goal` | `muc_tieu` | text | không | '' |  | Goal of the meeting. |  |
| `members` | `thanh_vien` | jsonb | không | '[]' | CHECK | Document read/written whole: ["display name", ...] - attendees. | jsonb tài liệu nguyên khối: `["tên", ...]`, tối đa 30 phần tử. |
| `prep_items` | `chuan_bi` | jsonb | không | '[]' | CHECK | Document read/written whole: [{"text": text, "done": bool}] - preparation checklist. | jsonb tài liệu nguyên khối: `[{"text": text, "done": bool}]`, tối đa 50 phần tử; `done` chỉ nhận `true` / `false`. |
| `status` | `trang_thai` | text | không | 'planned' | CHECK | planned / done / cancelled. |  |
| `author_name` | `nguoi_viet` | text | không | '' |  | Display name of the writer at the time (snapshot). | **B (snapshot)**. |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | User who created the row; set null if the user is deleted. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `sales_lead_tasks` (`kd_nhiem_vu_kh`)

Task của khách hàng (khối "Danh sách Task") - migration 0053, CHECK `done_at` ở 0054. **Bảng con** của `sales_leads` (không có `company_id`; db-map `tenant` qua `lead_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `lead_id` | `khach_hang_id` | bigint | không |  | FK CASCADE | Owning lead; rows are deleted with it. |  |
| `title` | `tieu_de` | text | không |  | CHECK | What to do. |  |
| `due_date` | `han` | date | có |  |  | Deadline; null = none. |  |
| `assignees` | `phu_trach` | jsonb | không | '[]' | CHECK | Document read/written whole: [{"name": text, "username": text}] - people doing it. | jsonb tài liệu nguyên khối: `[{"name": text, "username": text}]`, tối đa 20 phần tử. |
| `note` | `ghi_chu` | text | không | '' |  | Free note. |  |
| `is_done` | `xong` | boolean | không | false |  | True when finished. | API `done` chỉ nhận `true` / `false`. |
| `done_at` | `ngay_xong` | timestamp with time zone | có |  | CHECK | When it was marked done; null while open. | **C (dẫn xuất)** của `is_done`; `ck_sales_lead_tasks_done_at` (0054): `is_done or done_at is null`. |
| `task_source` | `nguon` | text | không | '' | CHECK | Empty = typed by a user; ai = created from an AI suggestion. |  |
| `author_name` | `nguoi_viet` | text | không | '' |  | Display name of the writer at the time (snapshot). | **B (snapshot)**. |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | User who created the row; set null if the user is deleted. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `sales_lead_insights` (`kd_goi_y`)

Bản phân tích khách hàng (khối "Phân tích AI": Gemini hoặc gợi ý theo quy tắc) - migration 0053. **Bảng con** của `sales_leads` (không có `company_id`; db-map `tenant` qua `lead_id`). Giao diện chỉ hiện bản mới nhất; service giữ 20 bản mới nhất / khách, lập lại trong 45 giây trả bản vừa lập.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `lead_id` | `khach_hang_id` | bigint | không |  | FK CASCADE | Owning lead; rows are deleted with it. |  |
| `content` | `noi_dung` | jsonb | không |  | CHECK | Document read/written whole: {"actions","strategy","ideas","roadmap"} as returned to the UI. | jsonb tài liệu nguyên khối: `{"actions": {"main": {priority, why, title, zalo}, "side": [{tag, when, title, why}]}, "strategy": {headline, risks: [text], note, fit: {score, label}, pace: {score, delta}, closeChance: {pct, hint}}, "ideas": [{key, title, desc}], "roadmap": {anchor: "yyyy-mm-dd"\|null, title, steps: [{date, label, desc, state: done\|now\|open\|key\|end, dashed}]}}`. |
| `engine` | `cong_cu` | text | không |  | CHECK | gemini = Gemini API answer; rules = server-side rule-based fallback. |  |
| `model_name` | `mo_hinh` | text | không | '' |  | Gemini model used; empty for rules. |  |
| `sources` | `nguon` | jsonb | không | '[]' | CHECK | Document read/written whole: [{"kind","date","summary","by"}] - data the analysis was built from. | jsonb tài liệu nguyên khối: `[{"kind": "lead"\|"activity"\|"appointment"\|"task"\|"score"\|"file", "date": "yyyy-mm-dd", "summary": text, "by": text}]`; nguồn `file` (tài liệu bổ sung) được giữ sang bản sau khi lần lập không gửi `extra`. |
| `warning` | `canh_bao` | text | không | '' |  | Why the rule-based fallback was used (Vietnamese, shown to the user); empty when Gemini answered. |  |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | User who asked for the analysis; set null if the user is deleted. |  |
| `generated_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Generation time. |  |

## `sales_lead_scopes` (`kd_pham_vi_khach`)

Khách hàng 1 tài khoản được thấy ở Kinh doanh (roadmap N25) - migration 0058 (2026-11-27), module `backend/internal/modules/sales` (`service_lead_scope.go`). **Tenant-owned, bảng gốc**, 1 dòng / tài khoản. Không có dòng = thấy mọi khách của công ty; có dòng = chỉ các khách trong `lead_ids` (rỗng = không thấy khách nào). Quản trị công ty / super / khoá API chỉ đọc không bao giờ bị giới hạn. Đặt qua `GET` / `PUT /api/v1/sales/lead-scopes/:userId`; nhân viên bị giới hạn tự tạo khách -> id nối vào `lead_ids`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE, UNIQUE (`company_id`, `user_id`) | Owning company. |  |
| `user_id` | `tai_khoan_id` | uuid | không |  | FK CASCADE | Restricted account (staff / subadmin); row deleted with the account. | Index `idx_sales_lead_scopes_user_id`. |
| `lead_ids` | `khach_hang_ids` | bigint[] | không | '{}' |  | Ids of sales_leads the account may see (no foreign key: ids of deleted leads are ignored). Empty = sees no lead. | Mảng id, không FK (khách đã xoá còn là id thừa; `PUT` bỏ id không còn trong công ty). |
| `updated_by` | `nguoi_sua` | text | không | '' |  | Username of the last editor (or of the account itself when a lead it created was appended). | B |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time. |  |

## `access_owner_grants` (`phan_quyen_chu`)

Quyền theo người tạo (phân quyền theo chủ dữ liệu) - migration 0078 (2026-12-04), module `backend/internal/modules/access` (`owner.go`), route `GET` / `PUT /api/v1/users/:id/owner-access`. **Tenant-owned, bảng gốc** (thuộc `TenantTables`), 1 dòng / cặp (người xem, chủ); A -> B và B -> A là 2 dòng riêng. Không có dòng = không giới hạn thêm; super không bao giờ bị giới hạn. `PUT` thay toàn bộ dòng của 1 người xem trong 1 transaction. 0 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE, UNIQUE (`company_id`, `viewer_user_id`, `owner_user_id`) | Owning company (of both viewer and owner). | Unique cũng là chỉ mục đọc luật của 1 người xem. |
| `viewer_user_id` | `nguoi_xem_id` | uuid | không |  | FK CASCADE, CHECK khác `owner_user_id` | Account whose access is limited. | Index `idx_access_owner_grants_viewer_user_id`. |
| `owner_user_id` | `chu_id` | uuid | không |  | FK CASCADE | Account that created the rows (products.created_by / work_items.created_by hold its username). | Index `idx_access_owner_grants_owner_user_id`. Service: cùng công ty với người xem, không phải super. |
| `denied_items` | `muc_bo` | jsonb | không | '{}' | CHECK `jsonb_typeof = 'object'` | Denied items {"<module>": {"<tab>": {"<item>": ["view"] \| ["edit"]}}}; item keys come from the access catalog; denying view also denies edit. | jsonb tài liệu nguyên khối; mục chỉ trong danh sách dùng được (tab `qs/sanpham`, xem `GET /users/:id/owner-access` `items`). |
| `updated_by` | `nguoi_sua` | text | không | '' |  | Username of the last editor. | B |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time. |  |

## `lark_report_channels` (`kenh_lark`)

Kênh thông báo Lark theo lịch (roadmap N26) - migration 0059 (2026-11-29), module `backend/internal/modules/larkreport`. **Tenant-owned, bảng gốc** (thuộc `TenantTables`), nhưng chỉ super đọc / ghi qua `/api/v1/lark-channels` và job nền mỗi phút đọc xuyên công ty: mọi lệnh dùng `NoScope`, lệnh theo công ty lọc `company_id` tường minh. Mỗi dòng = 1 bot tuỳ chỉnh trong 1 nhóm Lark của công ty; đến mỗi buổi trong `schedule` máy chủ gửi 1 thẻ tổng hợp thay đổi từ lần gửi thành công trước (tối đa 7 ngày).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Company whose data the channel reports; row deleted with the company. | Index `idx_lark_report_channels_company_id` (danh sách kênh của 1 công ty). |
| `name` | `ten` | text | không | '' |  | Display name of the channel (e.g. the Lark group). | A; service bắt buộc, tối đa 80 ký tự. |
| `webhook_url` | `webhook_url` | text | không |  |  | Lark / Feishu custom bot webhook URL (secret). | A, bí mật: API chỉ trả bản che `webhookMasked`, không ghi log. Service chỉ nhận `https://open.larksuite.com` / `https://open.feishu.cn` + `/open-apis/bot/v2/hook/<mã>`. |
| `contents` | `noi_dung` | text[] | không | '{}' | CHECK `ck_lark_report_channels_contents` | Content keys shown on the card. | Tập con của `du_an_moi`, `du_an_cap_nhat`, `sp_moi`, `sp_cap_nhat`, `ncc_moi`, `bao_gia_tuan`, `sp_ghi_danh` (0072); service bắt buộc ít nhất 1, lưu theo thứ tự trên thẻ. Thêm khoá = migration sửa CHECK. |
| `schedule` | `lich` | jsonb | không | '[]' | CHECK `jsonb_typeof = 'array'` | Weekly send slots in Vietnam time. | jsonb tài liệu nguyên khối: `[{"dow": 1..7 (1 = Thứ 2, 7 = Chủ nhật), "time": "HH:MM"}]`, bỏ trùng, sắp theo (dow, time), tối đa 14 buổi; service bắt buộc ít nhất 1. |
| `is_active` | `active` | boolean | không | true |  | false = channel paused. | Kênh tắt vẫn "Gửi ngay" được. |
| `last_slot` | `buoi_cuoi` | text | không | '' |  | Key of the last claimed slot, e.g. "2026-11-30 09:00" (Vietnam time). | C (chống gửi trùng): job giành buổi bằng `UPDATE ... WHERE last_slot <> key`. |
| `last_sent_at` | `gui_cuoi_luc` | timestamp with time zone | có |  |  | Time of the last successful send; start of the next report window. | NULL = chưa gửi lần nào (khoảng bắt đầu từ `created_at`). |
| `last_status` | `trang_thai_cuoi` | text | không | '' | CHECK ('', ok, error) | Result of the last send attempt. |  |
| `last_error` | `loi_cuoi` | text | không | '' |  | Error message of the last failed send (empty when ok). | Không chứa Webhook URL; tối đa 500 ký tự. |
| `created_by` | `nguoi_tao` | text | không | '' |  | Username of the super admin who created the channel. | B |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (service ghi khi sửa kênh, không đổi khi gửi). |  |

## `delivery_projects` (`tk_du_an`)

Dự án triển khai sau Kinh doanh: `kind = design` (trang Quản lý thiết kế, quyền tab `thietke`) / `construction` (Quản lý dự án, quyền `thicong`) - migration 0016, module `backend/internal/modules/delivery`. **Tenant-owned, bảng gốc**.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Owning company; set from the login session. |  |
| `kind` | `loai` | text | không |  | CHECK | design = Quản lý thiết kế page, construction = Quản lý dự án page. |  |
| `lead_id` | `khach_hang_id` | bigint | có |  | FK SET NULL | Sales lead it came from; null when created by hand. Unique per kind. | Unique cùng `kind` (`uq_delivery_projects_lead_id_kind`, chỉ khi khác NULL): 1 dự án thiết kế + 1 thi công / khách. |
| `project_code` | `ma_da` | text | có |  | FK SET NULL | Linked QS project (copied from the lead when created, editable). |  |
| `name` | `ten` | text | không |  | CHECK | Project display name. |  |
| `client_name` | `khach` | text | không | '' |  | Customer name (copied from the lead at creation, then independent). | **B (snapshot)** lúc tạo từ khách hàng Kinh doanh, sau đó sửa độc lập. |
| `contact_name` | `lien_he` | text | không | '' |  | Customer contact person. |  |
| `phone` | `sdt` | text | không | '' |  | Customer phone. |  |
| `email` | `email` | text | không | '' |  | Customer email. |  |
| `address` | `dia_chi` | text | không | '' |  | Site address. |  |
| `project_type` | `loai_cong_trinh` | text | không | '' |  | Building type (Nhà phố, Biệt thự, ...). |  |
| `status` | `trang_thai` | text | không | 'nhap' | CHECK | nhap (draft) / dang-lam (in progress) / tam-dung (paused) / hoan-tat (done). |  |
| `start_date` | `ngay_bat_dau` | date | có |  | CHECK | Planned start date. |  |
| `handover_date` | `ngay_ban_giao` | date | có |  | CHECK | Planned handover date. |  |
| `contract_value_vnd` | `gia_tri_hd` | numeric(18,0) | không | 0 | CHECK | Contract value, VND. Snapshot of the lead value at creation, then edited here. | **B (snapshot)** giá trị khách hàng lúc tạo (tổng báo giá QS nếu đã gắn), sau đó sửa độc lập. |
| `approved_budget_vnd` | `ngan_sach` | numeric(18,0) | không | 0 | CHECK | Approved cost budget, VND. |  |
| `note` | `ghi_chu` | text | không | '' |  | General note. |  |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | User who created the row (or moved the lead); set null if deleted. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change of the project header (set by the service). |  |

## `delivery_project_members` (`tk_thanh_vien`)

Thành viên dự án triển khai - migration 0016. **Bảng con** (tenant qua `project_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `project_id` | `du_an_id` | bigint | không |  | FK CASCADE | Owning project. |  |
| `member_name` | `ten` | text | không |  | CHECK | Display name (free text; staff directory is not in the database yet). |  |
| `role` | `vai_tro` | text | không | '' |  | Role on the project. |  |
| `dept_key` | `bo_phan` | text | không | 'general' |  | Department / org-chart node key the person sits in (open list). |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |

## `delivery_subcontractors` (`tk_thau_phu`)

Thầu phụ của dự án triển khai - migration 0016. **Bảng con** (tenant qua `project_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `project_id` | `du_an_id` | bigint | không |  | FK CASCADE | Owning project. |  |
| `name` | `ten` | text | không |  | CHECK | Subcontractor company name. |  |
| `scope` | `pham_vi` | text | không | '' |  | Work scope. |  |
| `contact_name` | `lien_he` | text | không | '' |  | Contact person. |  |
| `phone` | `sdt` | text | không | '' |  | Contact phone. |  |
| `contract_value_vnd` | `gia_tri` | numeric(18,0) | không | 0 | CHECK | Subcontract value, VND. |  |
| `status` | `trang_thai` | text | không | 'pending' | CHECK | active / pending / done. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |

## `delivery_phases` (`tk_giai_doan`)

Đề mục (giai đoạn) tiến độ Gantt - migration 0016. **Bảng con** (tenant qua `project_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK, UNIQUE | Primary key. |  |
| `project_id` | `du_an_id` | bigint | không |  | FK CASCADE, UNIQUE | Owning project. |  |
| `name` | `ten` | text | không |  | CHECK | Phase name. |  |
| `sort_order` | `thu_tu` | integer | không | 0 |  | Display order (ascending). |  |
| `members` | `thanh_vien` | jsonb | không | '[]' | CHECK | Document read/written whole: [{"name": text, "role": text}] in charge of the phase. | jsonb tài liệu nguyên khối: `[{"name": text, "role": text}]`. |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |

## `delivery_tasks` (`tk_cong_viec`)

Công việc / cột mốc / mốc thu chi trên tiến độ - migration 0016. **Bảng con** (tenant qua `project_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK, UNIQUE | Primary key. |  |
| `project_id` | `du_an_id` | bigint | không |  | FK CASCADE, FK CASCADE, UNIQUE | Owning project (tenant path; must equal the phase project, enforced by fk_delivery_tasks_phase). | Đường tenant (db-map `tenant` qua `delivery_projects`); khoá ngoại ghép `(phase_id, project_id)` bảo đảm cùng dự án với giai đoạn. |
| `phase_id` | `giai_doan_id` | bigint | không |  | FK CASCADE | Phase the task sits in. |  |
| `name` | `ten` | text | không |  | CHECK | Task name. |  |
| `start_date` | `bat_dau` | date | không |  | CHECK | Start date (actual date once a payment milestone is confirmed). |  |
| `end_date` | `ket_thuc` | date | không |  | CHECK | End date. |  |
| `progress_pct` | `tien_do` | numeric(5,2) | không | 0 | CHECK | Progress 0-100 entered by the team. |  |
| `is_critical` | `quan_trong` | boolean | không | false |  | On the critical path (drawn red). |  |
| `is_milestone` | `cot_moc` | boolean | không | false |  | Milestone (drawn as a diamond). |  |
| `description` | `mo_ta` | text | không | '' |  | Task description. |  |
| `depts` | `bo_phan` | text[] | không | '{}' |  | Departments in charge (display only, never filtered on). | Danh sách chỉ để hiển thị (quy tắc 6). |
| `owners` | `phu_trach` | text[] | không | '{}' |  | People in charge (display only; first one shown as assignee). | Danh sách chỉ để hiển thị (quy tắc 6); phần tử đầu hiện ở cột "Phụ trách". |
| `finance_kind` | `loai_tien` | text | có |  | CHECK | Payment milestone: thu (money in) / chi (money out); null = normal task. |  |
| `planned_date` | `ngay_ke_hoach` | date | có |  |  | Planned date of a payment milestone (start_date holds the actual date once confirmed). |  |
| `amount_vnd` | `so_tien` | numeric(18,0) | có |  | CHECK | Amount of a payment milestone, VND. |  |
| `is_confirmed` | `da_xac_nhan` | boolean | không | false |  | Payment milestone confirmed as paid / received. |  |
| `sort_order` | `thu_tu` | integer | không | 0 |  | Order inside the phase (ascending). |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change (set by the service). |  |

## `delivery_task_comments` (`tk_binh_luan`)

Bình luận công việc - migration 0016. **Bảng con** (tenant qua `project_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `project_id` | `du_an_id` | bigint | không |  | FK CASCADE, FK CASCADE | Owning project (tenant path; must equal the task project, enforced by fk_delivery_task_comments_task). | Đường tenant; khoá ngoại ghép `(task_id, project_id)` bảo đảm cùng dự án với công việc. |
| `task_id` | `cong_viec_id` | bigint | không |  | FK CASCADE | Task commented on. |  |
| `author_name` | `nguoi_viet` | text | không | '' |  | Display name of the writer at the time (snapshot). | **B (snapshot)**: tên người viết tại thời điểm ghi. |
| `body` | `noi_dung` | text | không |  | CHECK | Comment text (may contain @mentions). |  |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | User who wrote it; set null if deleted. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |

## `hr_org_units` (`hr_don_vi`)

Nút sơ đồ tổ chức của trang HR (`/cham-cong`) - migration 0024 (2026-10-30), module `backend/internal/modules/hr`. **Xếp loại (quy tắc 25): tenant-owned, bảng gốc** (`company_id`, có trong `TenantTables`). Khoá ngoại ghép `(company_id, ...)` giữ cấp trên, trưởng đơn vị trong cùng công ty. Self-reference dùng `NO ACTION` (kiểm cuối câu lệnh) để xoá công ty xoá được cả cây trong một câu.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Owning company; set from the login session, never from the client. |  |
| `unit_key` | `ma` | text | không |  | CHECK, UNIQUE (company_id, unit_key) | Stable key chosen when the unit is created (frontend uses it as the unit id); never changed afterwards. | Khoá ổn định do giao diện đặt (regex `^[a-z0-9][a-z0-9_]{0,59}$`, `__holding` / `__mother` là khoá giả của giao diện nên không lưu); service không cho đổi. |
| `label` | `nhan` | text | không |  | CHECK | Short label drawn on the chart. |  |
| `unit_name` | `ten` | text | không | '' |  | Full name used in profiles and filters; empty = same as label. |  |
| `unit_kind` | `loai` | text | không |  | CHECK | governance / board / exec / dept / subsidiary. |  |
| `parent_key` | `cap_tren` | text | có |  | FK (company_id, parent_key) NO ACTION, CHECK | Parent unit (same company); null = top level, see group_link. | Giao diện nhận `parent` = `parent_key`, hoặc `__holding` / `__mother` khi `group_link` có giá trị, hoặc null. Service chặn vòng (đơn vị nằm dưới chính nó). |
| `group_link` | `lien_ket` | text | có |  | CHECK | Only when parent_key is null: holding (member of the holding group) / mother (directly under the parent company); null = root or standalone. |  |
| `head_employee_id` | `truong_don_vi` | bigint | có |  | FK (head_employee_id, company_id) SET NULL (head_employee_id) | Head of the unit (same company); set null when the employee is deleted. |  |
| `tone` | `mau` | text | không | 'primary' |  | Colour tone of the node (frontend palette key, open list). | Danh sách mở (bảng màu giao diện), không CHECK. |
| `description` | `mo_ta` | text | không | '' |  | What the unit does. |  |
| `is_appointed_from_parent` | `bo_nhiem_tu_me` | boolean | không | false |  | Board of a subsidiary whose members are appointed from the parent company. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `hr_employees` (`hr_nhan_vien`)

Hồ sơ nhân sự của trang HR - migration 0024. **Tenant-owned, bảng gốc.** Không gắn với tài khoản đăng nhập (`users`). Phòng ban / quản lý / trưởng đơn vị đều qua khoá ngoại ghép `(…, company_id)` nên database từ chối liên kết sang công ty khác.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Owning company; set from the login session, never from the client. |  |
| `employee_code` | `ma_nv` | text | không |  | CHECK, UNIQUE (company_id, employee_code) | Employee code (NV001...), unique within the company. |  |
| `full_name` | `ho_ten` | text | không |  | CHECK | Full name. |  |
| `gender` | `gioi_tinh` | text | không | '' |  | Nam / Nữ / ... (free text). |  |
| `birth_date` | `ngay_sinh` | date | có |  |  | Date of birth; null = not entered. |  |
| `dept_key` | `phong_ban` | text | không |  | FK (company_id, dept_key) NO ACTION | Main unit (hr_org_units.unit_key of the same company). |  |
| `job_title` | `chuc_danh` | text | không | '' |  | Position title. |  |
| `job_level` | `cap_bac` | text | không | 'Nhân viên' |  | Level (frontend LEVELS: Nhân viên ... Giám đốc). Open list, no CHECK. | Danh sách mở (LEVELS trong hrData.js), không CHECK. |
| `employment_status` | `trang_thai` | text | không | 'probation' | CHECK | probation / active / left. |  |
| `join_date` | `ngay_vao` | date | không |  |  | First working day. |  |
| `leave_date` | `ngay_nghi` | date | có |  |  | Last day when status = left; null otherwise. |  |
| `manager_id` | `quan_ly_id` | bigint | có |  | FK (manager_id, company_id) SET NULL (manager_id), CHECK | Direct manager (same company); set null when the manager is deleted. Reports move to the manager's manager on delete / offboarding (service). | Service chặn vòng quản lý; nghỉ việc / xoá -> cấp dưới chuyển cho quản lý cấp trên (cùng transaction). |
| `work_site` | `noi_lam_viec` | text | không | '' |  | Work location (open list). |  |
| `contract_type` | `loai_hd` | text | không | '' |  | Current contract type (Thử việc, Xác định thời hạn, ...). Open list. |  |
| `salary_vnd` | `luong` | numeric(18,0) | không | 0 | CHECK | Current gross base salary, VND. |  |
| `phone` | `sdt` | text | không | '' |  | Phone, free text. |  |
| `email` | `email` | text | không | '' |  | Work email, free text. |  |
| `details` | `chi_tiet` | jsonb | không | '{}' | CHECK | Document read/written whole with the profile form: every other profile key of the frontend employee object (hometown, address, cccd, bank, education[], experience[], contracts[], certificates[], tax{}, insurance{}, promotions[], attachments[], profile{} ...). See data-dictionary.md. | jsonb tài liệu nguyên khối (quy tắc 19), đọc/ghi cùng form hồ sơ, không truy vấn theo phần tử: mọi khoá còn lại của object nhân sự giao diện - `hometown, address, marital, cccd, cccdDate, cccdPlace, emergencyName, emergencyPhone, bankName, bankAccount` (chuỗi), `education[] {school, major, degree, from, to}`, `experience[] {company, role, from, to}`, `contracts[] {no, type, start, end, salary, status}`, `certificates[] {name, issuer, date, expiry}`, `tax {mst, dependents, taxOffice}`, `insurance {bhxhNo, hospital, base, since}`, `promotions[] {date, note}`, `attachments[] {name, url?, type?}`, `profile {...}` (trang Nhận việc). Sửa 1 phần gộp theo khoá cấp 1; tối đa 100 khoá, 512 KB. |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | User who created the row; set null if the user is deleted. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |
| `user_id` | `tai_khoan_id` | uuid | có |  | FK SET NULL, UNIQUE khi có | Login account of this employee (same company, checked by the service); null = not linked. | Migration 0028. |
| `hr_role` | `vai_tro_hr` | text | không | 'employee' | CHECK | HR role of the linked account. | Migration 0028; admin công ty luôn là sysadmin. |

## `hr_unit_members` (`hr_kiem_nhiem`)

Kiêm nhiệm (HĐQT, ban, đơn vị khác ngoài phòng ban chính) - migration 0024. **Bảng con** của `hr_org_units` (không có `company_id`; db-map `tenant` qua `unit_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `unit_id` | `don_vi_id` | bigint | không |  | FK CASCADE, UNIQUE (unit_id, employee_id) | Unit the employee sits in concurrently; rows are deleted with it. |  |
| `employee_id` | `nhan_vien_id` | bigint | không |  | FK CASCADE | Employee (same company as the unit, checked by the service); rows are deleted with it. | Cùng công ty với đơn vị: service kiểm (đọc nhân sự có phạm vi công ty); database không ép được vì bảng con không mang `company_id` (quy tắc 8). |
| `role_title` | `chuc_vu` | text | không | '' |  | Title in that unit (Thành viên, Chủ tịch HĐQT, ...). |  |
| `time_pct` | `ty_le_pct` | numeric(5,2) | không | 0 | CHECK | Share of working time given to this unit, 0-90; the main department keeps at least 10% (sum checked by the service). | Tổng theo nhân sự <= 90 do service kiểm sau mỗi lệnh `/hr/org` (phòng ban chính giữ >= 10%). |
| `allowance_vnd` | `phu_cap` | numeric(18,0) | không | 0 | CHECK | Monthly concurrent-role allowance, VND. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |

## `hr_shifts` (`hr_ca`)

Ca làm việc của trang HR - migration 0025 (2026-10-31), module `backend/internal/modules/hr` (`attendance.go`). **Xếp loại (quy tắc 25): tenant-owned, bảng gốc** (`company_id`, có trong `TenantTables`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Owning company; set from the login session, never from the client. |  |
| `shift_code` | `ma` | text | không |  | CHECK, UNIQUE (company_id, shift_code) | Short code shown in the schedule grid (HC, CT...), unique within the company; may be renamed (patterns follow by id). |  |
| `shift_name` | `ten` | text | không |  | CHECK | Shift name. |  |
| `start_time` | `gio_vao` | time without time zone | không |  |  | Start time; check-in later than start + 5 minutes counts as late. |  |
| `end_time` | `gio_ra` | time without time zone | không |  |  | End time; earlier than start_time = overnight shift. |  |
| `break_minutes` | `nghi_phut` | integer | không | 0 | CHECK | Unpaid break inside the shift, minutes. |  |
| `tone` | `mau` | text | không | 'primary' |  | Colour tone (frontend palette key, open list). |  |
| `note` | `ghi_chu` | text | không | '' |  | Free note. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `hr_work_patterns` (`hr_lich_tuan`)

Lịch làm việc tuần lặp lại - migration 0025. **Bảng con** của `hr_employees` (db-map `tenant` qua `employee_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `employee_id` | `nhan_vien_id` | bigint | không |  | FK CASCADE, UNIQUE (employee_id, weekday) | Employee; rows are deleted with it. |  |
| `weekday` | `thu` | smallint | không |  | CHECK | 1 = Monday ... 7 = Sunday (ISO). | Lịch lặp lại hằng tuần; chưa có lịch riêng từng ngày. Nhân sự chưa có dòng nào: Tổng hợp công coi như làm T2–T6. |
| `shift_id` | `ca_id` | bigint | không |  | FK CASCADE | Shift worked that day (same company, checked by the service); rows are deleted with the shift. | Cùng công ty với nhân sự: service kiểm (bảng con không mang `company_id`, quy tắc 8). |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |

## `hr_attendance_logs` (`hr_cham_cong`)

Chấm công 1 người / 1 ngày - migration 0025. **Bảng con** của `hr_employees` (db-map `tenant` qua `employee_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `employee_id` | `nhan_vien_id` | bigint | không |  | FK CASCADE, UNIQUE (employee_id, work_date) | Employee; rows are deleted with it. |  |
| `work_date` | `ngay` | date | không |  |  | Working day. |  |
| `check_in` | `gio_vao` | time without time zone | có |  | CHECK (check_out cần check_in) | Check-in time (local time, Asia/Ho_Chi_Minh); null = not checked in. |  |
| `check_out` | `gio_ra` | time without time zone | có |  |  | Check-out time; null = not checked out yet. |  |
| `log_source` | `nguon` | text | không |  | CHECK | machine / gps / import / manual (HR correction) - source of the last change. | Máy chấm công chưa tích hợp: giao diện ghi `gps`, `import` (CSV), `manual`. |
| `gps_zone` | `gps` | text | có |  | CHECK | GPS check only: in / out of the work site radius; null for other sources. |  |
| `gps_distance_m` | `khoang_cach` | integer | có |  | CHECK | GPS check only: distance to the work site, metres. |  |
| `note` | `ghi_chu` | text | không | '' |  | Free note (e.g. reason of an HR correction). |  |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | User who wrote the row last; set null if the user is deleted. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `hr_requests` (`hr_don_tu`)

Đơn nghỉ / đi muộn - về sớm / OT kèm luồng duyệt - migration 0025. **Bảng con** của `hr_employees` (db-map `tenant` qua `employee_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `employee_id` | `nhan_vien_id` | bigint | không |  | FK CASCADE | Employee who asks; rows are deleted with it. |  |
| `request_kind` | `loai` | text | không |  | CHECK | leave / late / ot. |  |
| `leave_kind` | `loai_nghi` | text | có |  | CHECK | Only for leave: annual (deducts annual leave) / sick / other (paid) / unpaid. |  |
| `title` | `tieu_de` | text | không |  | CHECK | One-line summary built by the service (type + dates). | **C (dẫn xuất)** từ loại đơn + ngày; service dựng khi tạo, không sửa sau. |
| `from_date` | `tu_ngay` | date | không |  |  | First day concerned. |  |
| `to_date` | `den_ngay` | date | không |  | CHECK >= from_date | Last day concerned (= from_date for late / ot). |  |
| `days` | `so_ngay` | numeric(5,1) | có |  | CHECK | Leave only: days asked (0.5 steps); null otherwise. |  |
| `hours` | `so_gio` | numeric(5,1) | có |  | CHECK | OT only: overtime hours; null otherwise. |  |
| `reason` | `ly_do` | text | không | '' |  | Reason written by the requester. |  |
| `approval_steps` | `cac_buoc` | jsonb | không | '[]' | CHECK | Document read/written whole by the service: [{"name","role","state": done/active/waiting/rejected,"time","note"}] in approval order. Request status is derived from it (any rejected = rejected, all done = approved, else pending). | jsonb tài liệu nguyên khối (quy tắc 19): `[{"name","role","state","time","by","note"}]`; `state` = done / active / waiting / rejected, `by` = tài khoản đã duyệt. Bước: quản lý trực tiếp (nếu có, chưa nghỉ việc) rồi Nhân sự (tên trưởng đơn vị `hcns` nếu có). Trạng thái đơn tính từ mảng này, không lưu cột riêng. |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | User who entered the request; set null if the user is deleted. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `hr_payroll_settings` (`hr_cau_hinh_luong`)

Cấu hình công thức lương - migration 0026 (2026-11-03), module `backend/internal/modules/hr` (`payroll.go`). **Tenant-owned, bảng gốc**, 1 dòng / công ty.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE, UNIQUE | Owning company; set from the login session, never from the client. |  |
| `config` | `cau_hinh` | jsonb | không |  | CHECK | Document read/written whole: allowances, OT rate, commission rate, insurance cap and rates, tax deductions and brackets (frontend DEFAULT_PAYROLL_CONFIG). See data-dictionary.md. | jsonb tài liệu nguyên khối (quy tắc 19): `{lunch, phoneByLevel {cấp bậc: số tiền}, siteAllowance, otRate, commissionRate, insCap, emp {bhxh, bhyt, bhtn}, com {bhxh, bhyt, bhtn}, personalDeduction, dependentDeduction, brackets [{upTo, rate}]}` (DEFAULT_PAYROLL_CONFIG trong `frontend/src/data/hrData2.js`); giao diện gộp lên mặc định. Không để trong `company_settings` vì bảng đó trang QS đọc / ghi chung. |
| `updated_by` | `nguoi_sua` | uuid | có |  | FK SET NULL | User who saved last; set null if the user is deleted. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `hr_pay_adjustments` (`hr_dieu_chinh_luong`)

Thưởng / phạt / doanh số theo tháng - migration 0026. **Bảng con** của `hr_employees` (db-map `tenant` qua `employee_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `employee_id` | `nhan_vien_id` | bigint | không |  | FK CASCADE | Employee; rows are deleted with it. |  |
| `pay_month` | `thang` | date | không |  | CHECK (ngày 1) | Pay month, always the first day of the month. | Bị khoá (service từ chối thêm / xoá) khi kỳ lương của tháng không còn `draft`. |
| `adjustment_kind` | `loai` | text | không |  | CHECK | bonus (added) / penalty (deducted) / sales (sales amount, commission = amount x commission rate). |  |
| `label` | `noi_dung` | text | không |  | CHECK | What it is for. |  |
| `amount_vnd` | `so_tien` | numeric(18,0) | không |  | CHECK | Amount, VND, always positive (the kind gives the sign). |  |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | User who entered it; set null if the user is deleted. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |

## `hr_payroll_runs` (`hr_ky_luong`)

Kỳ lương theo tháng (chốt công, duyệt, chi trả) - migration 0026. **Tenant-owned, bảng gốc**; chưa có dòng = nháp, chưa chốt công.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE, UNIQUE (company_id, pay_month) | Owning company; set from the login session, never from the client. |  |
| `pay_month` | `thang` | date | không |  | CHECK (ngày 1) | Pay month, always the first day of the month. |  |
| `run_status` | `trang_thai` | text | không | 'draft' | CHECK | draft / approved / paid. Adjustments of the month are locked unless draft. |  |
| `is_attendance_closed` | `chot_cong` | boolean | không | false |  | Attendance of the month is closed: attendance records of that month can no longer be written. | `true` -> service từ chối ghi `hr_attendance_logs` của tháng đó. Duyệt bảng lương tự chốt công. |
| `payslips` | `phieu_luong` | jsonb | có |  | CHECK | Snapshot taken at approval, read/written whole: {"<employee id>": {"emp": {...}, "att": {...}, "p": {...}}} - attendance summary and pay breakdown computed by the frontend (calcPay). Null while draft. | **B (snapshot)** lúc duyệt, do giao diện tính (`calcPay`): `{"<empId>": {"emp": {id, code, name, dept, position}, "att": {std, worked, paidLeave, unpaid, late, early, ot, total, ...}, "adj": [...], "p": {base, basePay, gross, ins, tax, net, ...}}}`; null khi nháp, xoá khi mở lại. Không đồng bộ lại tự động. |
| `approved_at` | `ngay_duyet` | timestamp with time zone | có |  |  | Approval time; kept when paid, cleared on reopen. |  |
| `approved_by` | `nguoi_duyet` | uuid | có |  | FK SET NULL | User who approved; set null if the user is deleted. |  |
| `paid_at` | `ngay_chi` | timestamp with time zone | có |  | CHECK | Time it was marked paid (no email / bank transfer is sent by the system). | Chỉ ghi nhận; hệ thống chưa gửi email phiếu lương hay chuyển khoản. |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `hr_unit_budgets` (`hr_dinh_phi`)

Định phí theo đơn vị (quỹ lương kế hoạch + khoản cố định khác) - migration 0026. **Bảng con** của `hr_org_units` (db-map `tenant` qua `unit_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `unit_id` | `don_vi_id` | bigint | không |  | FK CASCADE, UNIQUE | Org unit; the row is deleted with it. |  |
| `monthly_fund_vnd` | `quy_luong` | numeric(18,0) | không | 0 | CHECK | Planned payroll fund per month (salary, allowances, employer insurance), VND. |  |
| `cost_items` | `khoan_khac` | jsonb | không | '[]' | CHECK | Document read/written whole: [{"name": text, "amount": number}] - other fixed monthly costs, shown and summed only. | jsonb tài liệu nguyên khối: `[{"name": text, "amount": number}]`, chỉ hiển thị và cộng tổng. |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `hr_job_descriptions` (`hr_jd`)

Thư viện JD - migration 0027 (2026-11-03), module `backend/internal/modules/hr` (`talent.go`). **Tenant-owned, bảng gốc.**

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Owning company; set from the login session, never from the client. |  |
| `jd_code` | `ma` | text | không | '' |  | Short code (JD-TC-01...), free text. |  |
| `title` | `ten` | text | không |  | CHECK | Position title. |  |
| `dept_key` | `phong_ban` | text | không | '' |  | Soft reference to hr_org_units.unit_key of the same company (kept when the unit is removed); empty = none. | Tham chiếu mềm (quy tắc 9): JD cũ giữ được khi đơn vị bị xoá. |
| `job_level` | `cap_bac` | text | không | '' |  | Level (frontend JD_LEVELS). Open list. |  |
| `salary_text` | `luong` | text | không | '' |  | Salary range as shown (e.g. "18–25 triệu"), free text. |  |
| `summary` | `tom_tat` | text | không | '' |  | One-paragraph summary. |  |
| `duties` | `nhiem_vu` | text[] | không | '{}' |  | Duties, one per element (display only). | Danh sách chỉ để hiển thị (quy tắc 6), mỗi phần tử 1 dòng; tương tự `requirements`, `benefits`. |
| `requirements` | `yeu_cau` | text[] | không | '{}' |  | Requirements, one per element (display only). |  |
| `benefits` | `quyen_loi` | text[] | không | '{}' |  | Benefits, one per element (display only). |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service); shown as the JD update date. |  |

## `hr_job_openings` (`hr_tin_tuyen`)

Tin tuyển dụng đăng từ JD - migration 0027. **Tenant-owned, bảng gốc.** JD đang được tin dùng không xoá được (RESTRICT).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Owning company; set from the login session, never from the client. |  |
| `jd_id` | `jd_id` | bigint | không |  | FK RESTRICT | Source JD (same company, checked by the service); RESTRICT. |  |
| `title` | `ten` | text | không |  | CHECK | Position title (copied from the JD, renamed with it). | **B (snapshot)** từ JD, service đổi theo khi sửa tên / phòng ban JD. |
| `dept_key` | `phong_ban` | text | không | '' |  | Soft reference to hr_org_units.unit_key (copied from the JD). | Tham chiếu mềm; chép từ JD. |
| `quantity` | `so_luong` | integer | không | 1 | CHECK | Number of people to hire. |  |
| `work_site` | `noi_lam_viec` | text | không | '' |  | Work location (open list). |  |
| `salary_text` | `luong` | text | không | '' |  | Salary as advertised, free text. |  |
| `deadline_date` | `han_nop` | date | có |  |  | Application deadline; null = none. |  |
| `opening_status` | `trang_thai` | text | không | 'open' | CHECK | open / paused / closed. |  |
| `channels` | `kenh` | text[] | không | '{}' |  | Posting channels (LinkedIn, TopCV...), display only. Nothing is posted automatically. | Danh sách chỉ để hiển thị; hệ thống không tự đăng tin. |
| `description` | `mo_ta` | text | không | '' |  | Short description. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `hr_candidates` (`hr_ung_vien`)

Ứng viên của 1 tin, kèm đánh giá phỏng vấn và lịch phỏng vấn - migration 0027. **Bảng con** của `hr_job_openings` (db-map `tenant` qua `job_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `job_id` | `tin_id` | bigint | không |  | FK CASCADE | Job opening applied to; rows are deleted with it. |  |
| `full_name` | `ho_ten` | text | không |  | CHECK | Candidate name. |  |
| `email` | `email` | text | không | '' |  | Email, free text. |  |
| `phone` | `sdt` | text | không | '' |  | Phone, free text. |  |
| `lead_source` | `nguon` | text | không | '' |  | Where the CV came from (frontend SOURCES). Open list. |  |
| `stage` | `giai_doan` | text | không | 'applied' | CHECK | applied / screening / interview / offer / hired / rejected. |  |
| `applied_date` | `ngay_nop` | date | không |  |  | Application date. |  |
| `cv_name` | `cv` | text | không | '' |  | CV file name (name only, no upload yet). |  |
| `experience_note` | `kinh_nghiem` | text | không | '' |  | Short experience summary. |  |
| `reviews` | `danh_gia` | jsonb | không | '[]' | CHECK | Document appended by the service: [{"by","round","scores": {criterion: 1-5},"note","date"}] - interview evaluations, shown only. | jsonb tài liệu (quy tắc 19), service chỉ nối thêm: `[{"by","round","scores": {chuyenmon, kinhnghiem, giaotiep, vanhoa: 1-5},"note","date"}]`. `by` là tên hiển thị tại thời điểm (B). |
| `interviews` | `phong_van` | jsonb | không | '[]' | CHECK | Document appended by the service: [{"date","time","round","interviewer","mode","place"}] - interview schedule, shown only. No invitation is sent. | jsonb tài liệu, service chỉ nối thêm: `[{"date","time","round","interviewer","mode","place"}]`. GET /hr/talent trải ra danh sách `interviews` với id = id ứng viên x 1000 + vị trí. Chưa gửi thư mời. |
| `hired_employee_id` | `nhan_vien_id` | bigint | có |  | FK SET NULL | Employee profile created at onboarding (same company, checked by the service); set null if deleted. | Cùng công ty: service kiểm (đọc nhân sự có phạm vi công ty). Có giá trị thì không đổi giai đoạn được nữa. |
| `hired_date` | `ngay_nhan_viec` | date | có |  |  | Date the candidate was marked hired. |  |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | User who entered the candidate; set null if the user is deleted. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `hr_objectives` (`hr_muc_tieu`)

Mục tiêu OKR theo kỳ kèm kết quả then chốt - migration 0027. **Tenant-owned, bảng gốc.**

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Owning company; set from the login session, never from the client. |  |
| `period_label` | `ky` | text | không |  | CHECK | Period label (Q4/2026, Năm 2026...). Open list. |  |
| `title` | `ten` | text | không |  | CHECK | Objective. |  |
| `owner_employee_id` | `phu_trach_id` | bigint | có |  | FK (owner_employee_id, company_id) SET NULL (owner_employee_id) | Objective owner (same company); set null when deleted. |  |
| `dept_key` | `phong_ban` | text | không | '' |  | Soft reference to hr_org_units.unit_key: the owner's unit when created (snapshot). | **B (snapshot)** đơn vị của người phụ trách lúc tạo; tham chiếu mềm. |
| `key_results` | `ket_qua` | jsonb | không | '[]' | CHECK | Document read/written by the service: [{"id","title","target","current","unit","owner","inverse"}]; owner = soft reference to hr_employees.id; only "current" changes after creation. | jsonb tài liệu: `[{"id","title","target","current","unit","owner","inverse"}]`; `id` 1..n trong mục tiêu, `owner` tham chiếu mềm tới `hr_employees.id`; chỉ `current` đổi sau khi tạo (POST /hr/okrs/:id/kr). |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `hr_performance_reviews` (`hr_danh_gia`)

Đánh giá nhân sự theo kỳ (tự đánh giá -> quản lý) - migration 0027. **Bảng con** của `hr_employees` (db-map `tenant` qua `employee_id`). Giao diện dùng kỳ = quý hiện tại.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `employee_id` | `nhan_vien_id` | bigint | không |  | FK CASCADE, UNIQUE (employee_id, review_period) | Employee reviewed; rows are deleted with it. |  |
| `review_period` | `ky` | text | không |  |  | Period label (Q4/2026...). |  |
| `review_state` | `trang_thai` | text | không | 'self' | CHECK | self (waiting for self review) / manager (waiting for manager) / done. No row = not started. |  |
| `self_scores` | `tu_cham` | jsonb | có |  | CHECK | Document: {skill key: 1-5} (frontend REVIEW_SKILLS); null until self review. | jsonb: `{kq, cm, pp, kl, pt: 1-5}` (REVIEW_SKILLS); tương tự `manager_scores`. |
| `manager_scores` | `ql_cham` | jsonb | có |  | CHECK | Document: {skill key: 1-5}; null until manager review. |  |
| `self_note` | `tu_nhan_xet` | text | không | '' |  | Self review comment. |  |
| `manager_note` | `ql_nhan_xet` | text | không | '' |  | Manager comment. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `hr_course_enrollments` (`hr_ghi_danh`)

Ghi danh và tiến độ khoá học - migration 0027. **Bảng con** của `hr_employees` (db-map `tenant` qua `employee_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `employee_id` | `nhan_vien_id` | bigint | không |  | FK CASCADE, UNIQUE (employee_id, course_id) | Employee; rows are deleted with it. |  |
| `course_id` | `khoa_hoc_id` | integer | không |  | CHECK | Course id in the frontend catalog COURSES (catalog not stored in the database yet). | Mã trong danh mục cố định COURSES của giao diện (chưa có bảng khoá học); không khoá ngoại. |
| `progress_pct` | `tien_do_pct` | numeric(5,2) | không | 0 | CHECK | Progress, 0-100 (100 = completed). |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `hr_security_settings` (`hr_bao_mat`)

Ma trận quyền HR + ẩn lương theo công ty - migration 0028 (2026-11-03), module `backend/internal/modules/hr` (`access.go`). **Tenant-owned, bảng gốc**, 1 dòng / công ty. Cùng migration: `hr_employees.user_id` (tài khoản đăng nhập, unique khi có, SET NULL) và `hr_employees.hr_role` (sysadmin / hradmin / manager / employee). Nhật ký HR ghi vào `audit_logs` (action `hr.<phân hệ>.<thao tác>`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE, UNIQUE | Owning company; set from the login session, never from the client. |  |
| `perms` | `quyen` | jsonb | không |  | CHECK | Document read/written whole: {"hradmin"/"manager"/"employee": {"employees"/"attendance"/"payroll"/"recruit"/"performance"/"security": ["view","create","edit","delete","approve","export"]}}. sysadmin always has everything. | jsonb tài liệu nguyên khối (quy tắc 19): `{hradmin, manager, employee: {employees, attendance, payroll, recruit, performance, security: [view, create, edit, delete, approve, export]}}`; service chỉ nhận khoá / thao tác hợp lệ. Thiếu dòng = `DefaultPerms()` (= DEFAULT_PERMS giao diện). |
| `mask_salary` | `an_luong` | boolean | không | true |  | Hide salary amounts by default in the payroll screens. |  |
| `updated_by` | `nguoi_sua` | uuid | có |  | FK SET NULL | User who saved last; set null if the user is deleted. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `hr_courses` (`hr_khoa_hoc`)

Danh mục khoá học theo công ty - migration 0029. **Tenant-owned, bảng gốc.** `hr_course_enrollments.course_id` tham chiếu mềm tới bảng này (ghi danh của khoá đã xoá bị bỏ qua khi đọc). Cùng migration: `hr_candidates.cv_url` (link CV trong kho file).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key; referenced (soft) by hr_course_enrollments.course_id and hr_learning_paths.course_ids. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Owning company; set from the login session, never from the client. |  |
| `title` | `ten` | text | không |  | CHECK | Course title. |  |
| `category` | `nhom` | text | không | '' |  | Category (Bắt buộc, Chuyên môn...). Open list. |  |
| `hours` | `so_gio` | numeric(6,1) | không | 0 | CHECK | Duration, hours. |  |
| `course_format` | `hinh_thuc` | text | không | '' |  | Format (Trực tiếp, E-learning, Blended). Open list. |  |
| `is_mandatory` | `bat_buoc` | boolean | không | false |  | Mandatory course: counted in the training compliance KPI. |  |
| `tone` | `mau` | text | không | 'primary' |  | Colour tone (frontend palette key). |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `hr_learning_paths` (`hr_lo_trinh`)

Lộ trình học theo công ty - migration 0029. **Tenant-owned, bảng gốc.**

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Owning company; set from the login session, never from the client. |  |
| `title` | `ten` | text | không |  | CHECK | Path title. |  |
| `audience` | `doi_tuong` | text | không | '' |  | Who it is for (free text). |  |
| `course_ids` | `khoa_hoc_ids` | bigint[] | không | '{}' |  | Ordered hr_courses.id of the same company (soft references, checked by the service; removed when a course is deleted). Display / one-click enrollment only. | Danh sách tham chiếu mềm có thứ tự (quy tắc 6, 9): chỉ hiển thị / ghi danh 1 lần; service kiểm khoá học cùng công ty khi lưu và bỏ id khi xoá khoá; đọc bỏ id không còn. |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `hr_schedule_overrides` (`hr_lich_ngay`)

Lịch làm việc riêng từng ngày, thắng lịch tuần - migration 0029. **Bảng con** của `hr_employees` (db-map `tenant` qua `employee_id`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `employee_id` | `nhan_vien_id` | bigint | không |  | FK CASCADE, UNIQUE (employee_id, work_date) | Employee; rows are deleted with it. |  |
| `work_date` | `ngay` | date | không |  |  | Date overridden. |  |
| `shift_id` | `ca_id` | bigint | có |  | FK CASCADE | Shift that day (same company, checked by the service); null = day off. Deleted with the shift (back to the weekly pattern). | Cùng công ty với nhân sự: service kiểm. Null = nghỉ ngày đó. |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |

## `hr_work_sites` (`hr_dia_diem`)

Địa điểm làm việc theo công ty - migration 0030 (2026-11-03), module `backend/internal/modules/hr` (`attendance.go`). **Tenant-owned, bảng gốc.** Thay danh sách địa điểm / toạ độ mẫu cố định trong giao diện.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE, UNIQUE (company_id, site_name) | Owning company; set from the login session, never from the client. |  |
| `site_name` | `ten` | text | không |  | CHECK | Location name; hr_employees.work_site / hr_job_openings.work_site refer to it by name (soft reference). | `hr_employees.work_site`, `hr_job_openings.work_site` tham chiếu mềm theo tên; đổi tên thì service đổi theo ở 2 bảng đó. |
| `latitude` | `vi_do` | numeric(9,6) | có |  | CHECK | GPS latitude; null = no GPS check-in at this site. |  |
| `longitude` | `kinh_do` | numeric(9,6) | có |  | CHECK | GPS longitude; null together with latitude. |  |
| `radius_m` | `ban_kinh` | integer | không | 200 | CHECK | Check-in radius, metres. |  |
| `is_field_site` | `cong_truong` | boolean | không | false |  | Construction site: site allowance in payroll, Mon–Sat template schedule. | Giao diện: phụ cấp công trường (calcPay) và lịch mẫu T2–T7. |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Row creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time (set by the service). |  |

## `product_hvac_specs` (phần của `db_san_pham`)

Thông số ngành Điện lạnh (đề mục 3.2.7, nguồn `backend/internal/shared/specs/js/dl-spec.js`, chép từ QS Pro ea787b6) - migration 0017 (2026-10-28).
Bảng 1-1 với `products`, chỉ có dòng khi SP có ít nhất 1 thông số; đọc qua view `product_catalog` (cột s4), ghi tách theo `parts` của `db_san_pham` trong `db-map.json`.
**Xếp loại (quy tắc 25):** bảng con của `products` (công ty lấy qua sản phẩm, như các bảng thông số khác). 2 cột đổi tên so với QS Pro vì trùng cột ngành vệ sinh trong view: `hvac_power_supply` (nhãn ĐIỆN NGUỒN), `hvac_control_type` (nhãn ĐIỀU KHIỂN (REMOTE / WIFI)).

| Cột | Tên trong code | Kiểu | NULL | Ràng buộc | Ý nghĩa |
|---|---|---|---|---|---|
| `product_id` | `—` | bigint | không | PK, FK CASCADE | Product (products.id); row deleted with the product. |
| `unit_type` | `loai_may` | text | có |  | HVAC spec (code: loai_may) |
| `cooling_capacity_kw` | `cs_lanh_kw` | text | có |  | HVAC spec (code: cs_lanh_kw) |
| `capacity_hp` | `cs_hp` | text | có |  | HVAC spec (code: cs_hp) |
| `capacity_btu` | `cs_btu` | text | có |  | HVAC spec (code: cs_btu) |
| `operation_mode` | `che_do_van_hanh` | text | có |  | HVAC spec (code: che_do_van_hanh) |
| `compressor_type` | `may_nen` | text | có |  | HVAC spec (code: may_nen) |
| `refrigerant` | `moi_chat_lanh` | text | có |  | HVAC spec (code: moi_chat_lanh) |
| `hvac_power_supply` | `dien_nguon_dl` | text | có |  | HVAC spec (code: dien_nguon_dl) |
| `origin_country` | `xuat_xu` | text | có |  | HVAC spec (code: xuat_xu) |
| `power_input_kw` | `cs_dien_kw` | text | có |  | HVAC spec (code: cs_dien_kw) |
| `energy_efficiency` | `hieu_suat_nl` | text | có |  | HVAC spec (code: hieu_suat_nl) |
| `energy_label` | `nhan_nang_luong` | text | có |  | HVAC spec (code: nhan_nang_luong) |
| `airflow_m3h` | `luu_luong_gio` | text | có |  | HVAC spec (code: luu_luong_gio) |
| `indoor_noise_db` | `do_on_dan_lanh` | text | có |  | HVAC spec (code: do_on_dan_lanh) |
| `outdoor_noise_db` | `do_on_dan_nong` | text | có |  | HVAC spec (code: do_on_dan_nong) |
| `cooling_area` | `pham_vi_lam_lanh` | text | có |  | HVAC spec (code: pham_vi_lam_lanh) |
| `air_filtration` | `loc_khi` | text | có |  | HVAC spec (code: loc_khi) |
| `hvac_control_type` | `dk_dieu_hoa` | text | có |  | HVAC spec (code: dk_dieu_hoa) |
| `liquid_pipe` | `ong_long` | text | có |  | HVAC spec (code: ong_long) |
| `gas_pipe` | `ong_hoi` | text | có |  | HVAC spec (code: ong_hoi) |
| `max_pipe_length_m` | `ong_dai_max` | text | có |  | HVAC spec (code: ong_dai_max) |
| `max_height_diff_m` | `chenh_cao_max` | text | có |  | HVAC spec (code: chenh_cao_max) |
| `drain_pipe` | `ong_thoat_nuoc` | text | có |  | HVAC spec (code: ong_thoat_nuoc) |
| `power_cable` | `day_nguon` | text | có |  | HVAC spec (code: day_nguon) |
| `control_cable` | `day_dieu_khien` | text | có |  | HVAC spec (code: day_dieu_khien) |
| `panel_model` | `mat_na` | text | có |  | HVAC spec (code: mat_na) |
| `max_indoor_units` | `so_dan_lanh_max` | text | có |  | HVAC spec (code: so_dan_lanh_max) |
| `refrigerant_charge` | `gas_nap` | text | có |  | HVAC spec (code: gas_nap) |
| `indoor_unit_dimensions` | `kt_dan_lanh` | text | có |  | HVAC spec (code: kt_dan_lanh) |
| `indoor_unit_weight_kg` | `kl_dan_lanh` | text | có |  | HVAC spec (code: kl_dan_lanh) |
| `outdoor_unit_dimensions` | `kt_dan_nong` | text | có |  | HVAC spec (code: kt_dan_nong) |
| `outdoor_unit_weight_kg` | `kl_dan_nong` | text | có |  | HVAC spec (code: kl_dan_nong) |
| `panel_cutout_size` | `kt_mat_na` | text | có |  | HVAC spec (code: kt_mat_na) |
| `installation_location` | `vi_tri_lap_dat` | text | có |  | HVAC spec (code: vi_tri_lap_dat) |
| `outdoor_bracket` | `gia_do_dan_nong` | text | có |  | HVAC spec (code: gia_do_dan_nong) |
| `min_clearance` | `kc_lap_min` | text | có |  | HVAC spec (code: kc_lap_min) |
| `installation_note` | `gc_lap_dat` | text | có |  | HVAC spec (code: gc_lap_dat) |
| `material_spec` | `quy_cach_vt` | text | có |  | HVAC spec (code: quy_cach_vt) |

## `chat_users` (`chat_nguoi_dung`)

Tài khoản chat (danh tính = số điện thoại HOẶC email) - migration 0018 (2026-10-30), cột `email` từ 0019 (2026-11-02), module
`backend/internal/modules/chat` (Chat MVP, roadmap N8). Tài khoản tạo bằng email không có số (`phone` null) và ngược lại; CHECK
`ck_chat_users_phone_email`: phải có ít nhất một trong hai. Chưa liên kết email vào tài khoản số (hai tài khoản riêng, [decisions.md](decisions.md) D-16).
**Xếp loại (quy tắc 25) của 10 bảng `chat_*` (9 bảng của 0018 + `chat_media` của 0020): user-owned, không theo công ty** (riêng `chat_otp_codes`: hệ thống). Tài khoản chat KHÔNG phải
`users` của QS và dùng chung mọi công ty (như Zalo): không có `company_id`, không vào `TenantTables`, không khai `tenant` trong `db-map.json`;
module chat tự kiểm quyền theo `user_id` / `device_id` của access token chat (không dùng phiên QS). Module đọc / ghi bằng SQL thô qua
`database.DB.Pool()` với tên tiếng Anh (lý do: [decisions.md](decisions.md) D-15); khoá tiếng Việt `chat_*` trong `db-map.json` có đủ cho quy
tắc 17 nhưng code chat không dùng. Không bảng nào có cột `jsonb`. MVP không xoá tài khoản chat (khoá ngoại tới người tạo / người gửi là RESTRICT).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (user_id in the chat API). |  |
| `phone` | `sdt` | text | có |  | UNIQUE, CHECK | Phone number in E.164 form (+84901234567), normalized by the service; unique. Null = account created by email. | **NHẠY CẢM (PII)**. CHECK `^\+[1-9][0-9]{7,14}$`. Service chuẩn hoá trước (`chat/phone.go`): `0` + 9 số / `84` + 9 số -> `+84...`, di động VN phải đầu 3/5/7/8/9; sai -> `PHONE_INVALID`. Chỉ trả cho chính mình, bạn bè và kết quả tra đúng số (tra theo email không lộ số). NULL từ 0019 (tài khoản email). |
| `email` | `email` | text | có |  | UNIQUE, CHECK | Lowercase email address, normalized by the service; unique. Null = account created by phone. At least one of phone / email is set. | **NHẠY CẢM (PII)**. Migration 0019. CHECK `ck_chat_users_email`: chữ thường, <= 254 ký tự, khớp `^[^[:space:]@]+@[^[:space:]@]+\.[^[:space:]@]+$`. Service chuẩn hoá trước (`chat/email.go` `NormalizeEmail`, client `chatLogic.normalizeEmail` cho cùng kết quả): bỏ khoảng trắng hai đầu, chữ thường toàn bộ; phần trước `@` <= 64; không bỏ dấu chấm / `+tag`; sai -> `EMAIL_INVALID`. Unique `uq_chat_users_email` (tìm / tạo tài khoản khi xác thực OTP email, `GET /chat/users/search?email=`). Chỉ trả cho chính mình, bạn bè và kết quả tra đúng email (tra theo số không lộ email). |
| `phone_hash` | `sdt_hash` | text | có |  | GENERATED | Derived: lowercase hex SHA-256 of phone (null when phone is null); contact matching without sending raw numbers. | **C (dẫn xuất)**: `GENERATED ALWAYS AS (encode(sha256(phone::bytea), 'hex')) STORED` (quy tắc 14). Dùng `phone::bytea` vì `convert_to` là STABLE, không dùng được trong cột GENERATED; CHECK của `phone` chỉ cho `+` và chữ số nên kết quả = SHA-256 của chuỗi UTF-8. Index `idx_chat_users_phone_hash` (`POST /chat/contacts/match`). |
| `display_name` | `ten_hien_thi` | text | không |  | CHECK | Name shown to other users, 1..100 characters. | Tài khoản mới không gửi tên -> `Người dùng <4 số cuối>`; tài khoản email -> phần trước `@` (cắt 100 ký tự; rỗng thì `Người dùng`). |
| `show_read_receipts` | `hien_da_xem` | boolean | không | true |  | False: other members never see this user's read pointer (last_read_seq); the user's own devices still do. | Lệch quy tắc 16 (boolean nên bắt đầu `is_` / `has_`): giữ đúng khoá API `show_read_receipts` của CHAT.md. |
| `last_seen_at` | `truy_cap_cuoi` | timestamp with time zone | có |  |  | Time the user went offline (last connection closed + grace period); null = never. | Ghi khi người dùng offline (kết nối cuối đóng + 30 giây chống nhấp nháy) và lúc tắt server. |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Account creation time (first successful OTP verification, by SMS or email). |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last profile change time (set by the service). |  |

## `chat_devices` (`chat_thiet_bi`)

Thiết bị đã đăng nhập chat: 1 dòng / lần xác thực OTP thành công - migration 0018. User-owned (qua `user_id`). Đăng xuất = xoá dòng
(refresh token đi theo CASCADE, push token nằm trên chính dòng).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (device_id, also the "did" claim of the access token). |  |
| `user_id` | `nguoi_dung_id` | bigint | không |  | FK CASCADE | Owning chat account. | CASCADE: thiết bị không có nghĩa khi thiếu tài khoản (quy tắc 7). Index `idx_chat_devices_user_id` (thiết bị nhận push của một người). |
| `platform` | `nen_tang` | text | không |  | CHECK | ios / android / web / desktop. |  |
| `device_name` | `ten_thiet_bi` | text | không | '' | CHECK | Free-text label (browser / OS), at most 200 characters. |  |
| `push_kind` | `loai_push` | text | có |  | CHECK | Push channel of push_token: webpush / fcm / apns; null = no push for this device. | MVP chỉ nhận `webpush`; `fcm` / `apns` để sẵn cho app mobile (roadmap N8.2). CHECK `ck_chat_devices_push_token`: null cùng lúc với `push_token`. |
| `push_token` | `push_token` | text | có |  | CHECK | webpush: the PushSubscription JSON string; fcm / apns: the device token. Null together with push_kind. | **NHẠY CẢM**: endpoint là bí mật của subscription (log chỉ ghi tên máy). Chuỗi JSON `{"endpoint","keys":{"p256dh","auth"}}` lưu dạng `text`, đọc / ghi nguyên khối, không truy vấn phần tử (không cần `jsonb`, quy tắc 19). Endpoint phải là https của dịch vụ push đã biết (`fcm.googleapis.com`, `android.googleapis.com`, `*.push.services.mozilla.com`, `*.notify.windows.com`, `*.push.apple.com` - chống SSRF). Đăng ký lại cùng subscription thì gỡ khỏi thiết bị khác (index một phần `idx_chat_devices_push_token`); dịch vụ push trả 404 / 410 -> service đặt về null. |
| `last_seen_at` | `truy_cap_cuoi` | timestamp with time zone | có |  |  | Last token refresh or WebSocket authentication from this device. | Ghi lúc xác thực OTP, refresh token và gói `auth` của WebSocket. |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Login time. |  |

## `chat_refresh_tokens` (`chat_refresh_token`)

Refresh token của thiết bị chat, lưu băm, xoay vòng mỗi lần refresh - migration 0018. User-owned (qua `chat_devices`).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `device_id` | `thiet_bi_id` | bigint | không |  | FK CASCADE | Device the token belongs to. | CASCADE: đăng xuất / thu hồi thiết bị xoá mọi token của nó. Index `idx_chat_refresh_tokens_device_id`. |
| `token_hash` | `token_hash` | text | không |  | UNIQUE, CHECK | Lowercase hex SHA-256 of the opaque token (the token itself is never stored). | **NHẠY CẢM**. Token = 32 byte ngẫu nhiên base64url, chỉ client giữ; CHECK `^[0-9a-f]{64}$`. |
| `expires_at` | `het_han` | timestamp with time zone | không |  |  | Expiry (issue time + CHAT_REFRESH_TTL_DAYS). | **C (dẫn xuất)**: = lúc cấp + `CHAT_REFRESH_TTL_DAYS` (mặc định 30 ngày); nguồn chuẩn là lúc service cấp token. |
| `used_at` | `da_dung` | timestamp with time zone | có |  |  | Set when the token was rotated; null = still usable. | Trình lại token đã dùng: dưới 30 giây -> `REFRESH_RACE` (409, không thu hồi); cũ hơn -> xoá thiết bị -> `REFRESH_REUSED` (401). |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Issue time. |  |

## `chat_otp_codes` (`chat_otp`)

Mã OTP đăng nhập chat, đồng thời là nguồn đếm giới hạn gửi mã - migration 0018, cột `email` từ 0019. **Xếp loại: hệ thống, không theo công ty**
(mã tạm theo số điện thoại hoặc email, tài khoản có thể chưa tồn tại). Mỗi dòng gửi tới đúng MỘT đích: `phone` (SMS) hoặc `email` (CHECK
`ck_chat_otp_codes_phone_email`). Mã 6 số sống 5 phút, gửi lại sau 60 giây, tối đa 5 lần / giờ / số hoặc email và 20 lần / giờ / IP (đếm chung
cả số lẫn email); mỗi lần xin mã xoá dòng quá 24 giờ của số / email đó. MVP chưa gửi SMS thật: mã ghi vào log server (roadmap N8.1). Email gửi qua
SMTP (`SMTP_*`); chưa đặt `SMTP_HOST` thì mã email cũng ghi vào log.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `phone` | `sdt` | text | có |  | CHECK | E.164 phone the code was sent to; null when sent by email. Soft reference: the account may not exist yet, no FK. | **Tham chiếu mềm** tới `chat_users.phone` (quy tắc 9). **NHẠY CẢM (PII)**. Index `(phone, created_at desc)`: mã mới nhất, đếm theo số, khoá. NULL từ 0019 (mã gửi qua email). |
| `email` | `email` | text | có |  | CHECK | Lowercase email the code was sent to; null when sent by SMS. Exactly one of phone / email is set. | Migration 0019. **Tham chiếu mềm** tới `chat_users.email` (quy tắc 9). **NHẠY CẢM (PII)**. CHECK `ck_chat_otp_codes_email`: chữ thường, <= 254 ký tự. Index một phần `idx_chat_otp_codes_email_created_at (email, created_at desc) where email is not null`: mã mới nhất, đếm theo email, khoá. |
| `code_hash` | `ma_hash` | text | không |  |  | Lowercase hex HMAC-SHA256(server OTP secret, phone-or-email \|\| ':' \|\| code); the code itself is never stored. | **NHẠY CẢM**. Khoá OTP suy từ khoá JWT chat (`CHAT_JWT_SECRET`, trống thì từ `AUTH_SECRET`); so không lộ thời gian. |
| `request_ip` | `ip` | text | không | '' |  | Client IP of the request (rate limit per IP); empty when unknown. | **NHẠY CẢM (PII)**. Đứng sau reverse proxy phải đặt `TRUSTED_PROXIES`, không thì mọi client chung một IP. Index `(request_ip, created_at desc)`. |
| `attempts` | `so_lan_sai` | integer | không | 0 | CHECK | Wrong verification attempts against this code. | Sai lần 1-4 -> `OTP_INVALID`; lần 5 -> `OTP_LOCKED`. |
| `expires_at` | `het_han` | timestamp with time zone | không |  |  | created_at + 5 minutes. | **C (dẫn xuất)**: = lúc ghi + 5 phút (service ghi `now() + interval`). |
| `consumed_at` | `da_dung` | timestamp with time zone | có |  |  | Set when verified successfully; a consumed code is never accepted again. |  |
| `locked_until` | `khoa_den` | timestamp with time zone | có |  |  | Set when attempts reach 5: the phone / email cannot request or verify codes until then (15 minutes). |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Request time. |  |

## `chat_friendships` (`chat_ban_be`)

Quan hệ bạn bè / lời mời / chặn giữa hai tài khoản chat, CÓ HƯỚNG (user -> friend) - migration 0018. User-owned. Bạn bè = hai chiều đều
`accepted`; lời mời = một dòng `pending` của người gửi; chặn = dòng `blocked` của người chặn (dòng ngược lại bị xoá trừ khi người kia cũng chặn).
Bị người khác chặn thì API trả `relation = none` (không lộ).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `user_id` | `nguoi_dung_id` | bigint | không |  | PK, FK CASCADE | Account that owns this side of the relation. | CASCADE: quan hệ không có nghĩa khi thiếu một bên. |
| `friend_id` | `ban_id` | bigint | không |  | PK, FK CASCADE, CHECK | The other account. | CHECK `user_id <> friend_id`. Index `idx_chat_friendships_friend_id_status` (lời mời gửi tới tôi). |
| `status` | `trang_thai` | text | không |  | CHECK | pending / accepted / blocked. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Time the relation row was created (friend request time for pending). |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last status change (set by the service). |  |

## `chat_conversations` (`chat_hoi_thoai`)

Hội thoại 1-1 (`direct`) hoặc nhóm (`group`) - migration 0018. User-owned (thuộc các thành viên). Mọi tin của hội thoại được cấp `seq` tăng
dần từ `last_seq` trong transaction gửi (khoá dòng hội thoại = thứ tự tin).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (conversation_id). |  |
| `conversation_type` | `loai` | text | không |  | CHECK | direct / group. |  |
| `name` | `ten` | text | có |  | CHECK | Group name (1..100 characters); null for direct conversations. | CHECK `(conversation_type = 'group') = (name is not null)`. |
| `last_seq` | `seq_cuoi` | bigint | không | 0 | CHECK | Derived: seq of the newest message (= max(chat_messages.seq) of the conversation, 0 = none). Written only by the send path. | **C (tổng lưu sẵn)**: chỉ đường gửi tin ghi, bằng `UPDATE ... SET last_seq = last_seq + 1 RETURNING`. CHECK không tham chiếu được bảng khác; cách kiểm: `select c.id from chat_conversations c left join chat_messages m on m.conversation_id = c.id group by c.id having c.last_seq <> coalesce(max(m.seq), 0)` phải ra 0 dòng. |
| `last_message_at` | `tin_cuoi_luc` | timestamp with time zone | có |  |  | Derived: created_at of the newest message; null = no message yet. Orders the conversation list. | **C (dẫn xuất)**: = `created_at` của tin `seq = last_seq` (cùng một `clock_timestamp()` lấy dưới khoá dòng, nên `created_at` tăng theo `seq`). |
| `created_by` | `nguoi_tao` | bigint | không |  | FK RESTRICT | Account that created the conversation (chat accounts are not deleted in the MVP: restrict). | RESTRICT thay cho SET NULL của quy tắc 7 vì cột NOT NULL và MVP không xoá tài khoản chat. |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Bumped on every message, rename and membership change; drives GET /chat/sync. |  |

## `chat_conversation_members` (`chat_thanh_vien`)

Thành viên hội thoại kèm con trỏ đã nhận / đã xem (theo `seq`) - migration 0018. User-owned. Bảng trung gian N-N `chat_users` -
`chat_conversations` (quy tắc 11: khoá chính trên cặp). Dòng được GIỮ khi rời nhóm / bị xoá (`left_at`) để `/chat/sync` báo được việc rời.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `conversation_id` | `hoi_thoai_id` | bigint | không |  | PK, FK CASCADE | Conversation. |  |
| `user_id` | `nguoi_dung_id` | bigint | không |  | PK, FK CASCADE | Member account. | Index `idx_chat_conversation_members_user_id` (danh sách hội thoại, `/chat/sync`, tổng chưa đọc). |
| `member_role` | `vai_tro` | text | không | 'member' | CHECK | owner / admin / member (direct conversations: member). | Trưởng nhóm rời -> quyền chuyển cho phó nhóm vào sớm nhất, không có thì thành viên vào sớm nhất. |
| `last_read_seq` | `da_xem_seq` | bigint | không | 0 | CHECK | Every message with seq <= this was seen by the member. Never decreases while active. | Chưa đọc = `max(0, last_seq - last_read_seq)`; gửi tin đặt con trỏ của người gửi = `seq`. Người khác thấy null khi chủ con trỏ tắt `show_read_receipts`. |
| `last_delivered_seq` | `da_nhan_seq` | bigint | không | 0 | CHECK | Every message with seq <= this reached a device of the member. Never decreases; the service keeps it >= last_read_seq. | Không có CHECK `>= last_read_seq`: service giữ bất biến này (đánh dấu đã xem cũng nâng đã nhận). |
| `muted_until` | `tat_bao_den` | timestamp with time zone | có |  |  | No push for this conversation until then; 'infinity' = muted forever; null or past = not muted. | API trả `"forever"` cho `infinity`. |
| `left_at` | `roi_nhom_luc` | timestamp with time zone | có |  |  | Null = active member; set when the member left or was removed (re-adding clears it). | Thêm lại: xoá `left_at`, `joined_at = now()`, hai con trỏ = `last_seq` hiện tại (không thấy tin cũ là chưa đọc). |
| `joined_at` | `ngay_vao` | timestamp with time zone | không | now() |  | Time the member (re)joined; earliest-joined admin / member inherits ownership when the owner leaves. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Bumped when this member's pointers, mute or membership change; drives GET /chat/sync. |  |

## `chat_direct_pairs` (`chat_cap_1_1`)

Mỗi cặp tài khoản có tối đa 1 hội thoại 1-1 - migration 0018. User-owned. Dòng được chèn cùng transaction với hội thoại; khoá chính trên
(id nhỏ, id lớn) chặn hai lần tạo đồng thời ra hai hội thoại. **C (dẫn xuất)** từ 2 dòng thành viên của hội thoại `direct`, giữ để có ràng buộc duy nhất.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `user_low` | `nguoi_thap` | bigint | không |  | PK, FK CASCADE, CHECK | Smaller account id of the pair. | CHECK `user_low < user_high`. |
| `user_high` | `nguoi_cao` | bigint | không |  | PK, FK CASCADE | Larger account id of the pair. |  |
| `conversation_id` | `hoi_thoai_id` | bigint | không |  | FK CASCADE, UNIQUE | The direct conversation of the pair. | CASCADE theo hội thoại. |

## `chat_messages` (`chat_tin_nhan`)

Tin nhắn của mọi hội thoại chat - migration 0018. User-owned (thuộc hội thoại). MVP giữ ở PostgreSQL (CHAT.md mục 4 cho phép chuyển sang
Cassandra sau với cùng khoá); văn bản và tin hệ thống, từ 0020 (2026-11-02) thêm tin ảnh / video / tệp / thoại (mỗi tin tối đa 1 tệp
`chat_media` qua `media_id`); chưa sửa / xoá / thu hồi (roadmap N8.3).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (message_id). |  |
| `conversation_id` | `hoi_thoai_id` | bigint | không |  | FK CASCADE, UNIQUE | Conversation. | CASCADE: tin không có nghĩa khi thiếu hội thoại. |
| `seq` | `seq` | bigint | không |  | UNIQUE, CHECK | Position in the conversation: 1, 2, 3... without gaps (allocated from chat_conversations.last_seq). | `uq_chat_messages_conversation_id_seq` cũng là index đọc lịch sử (`before_seq` / `after_seq`) và tin cuối. CHECK `seq > 0`. |
| `client_msg_id` | `client_msg_id` | uuid | có |  | UNIQUE, CHECK | UUID generated by the sending client; resending the same id returns the stored message (idempotent). Null for system messages. | Chống trùng bằng `uq_chat_messages_conversation_id_sender_id_client_msg_id` (thay bảng `message_dedup` của CHAT.md, không có TTL). CHECK: null khi và chỉ khi `message_type = 'system'`. Service đổi về chữ thường. |
| `sender_id` | `nguoi_gui` | bigint | không |  | FK RESTRICT, UNIQUE | Sender (for system messages: the member who performed the action). | RESTRICT: tin là lịch sử, MVP không xoá tài khoản chat. |
| `message_type` | `loai` | text | không |  | CHECK | text / system / image / video / file / voice (system: group created, members added / removed / left, renamed, role changed). | `image` / `video` / `file` / `voice` từ 0020; phải bằng `chat_media.media_type` của tệp đính kèm (service kiểm, CHECK không tham chiếu được bảng khác). |
| `content` | `noi_dung` | text | không |  | CHECK | text/system: 1..4000 characters, not blank. image/video/file: optional caption 0..4000. voice: empty. | Tin hệ thống tiếng Việt do service sinh, vd `Lan đã thêm Bình, Châu vào nhóm` (quá 5 tên thì `... và N người khác`). CHECK `ck_chat_messages_content` (0020): <= 4000 ký tự; text/system không trống; voice = `''`. |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Time the message was stored (the "sent" time). | Service ghi `clock_timestamp()` lấy dưới khoá dòng hội thoại (trùng `last_message_at`). |
| `media_id` | `tep_id` | bigint | có |  | FK RESTRICT, CHECK | Attachment (chat_media) of an image / video / file / voice message; null for text / system. | Migration 0020. CHECK `ck_chat_messages_media_id`: có khi và chỉ khi `message_type` thuộc image / video / file / voice. RESTRICT: không xoá tệp còn tin dùng (janitor chỉ xoá tệp không còn tin nào trỏ tới). Index một phần `idx_chat_messages_media_id ... where media_id is not null` (quyền tải tệp `MediaGet`, janitor). Nhiều tin có thể dùng chung 1 tệp (chống trùng theo người tải). |
| `file_name` | `ten_tep` | text | có |  | CHECK | Type file only: display / download name for this message (a dedup hit reuses the object but keeps the new name). | Migration 0020. CHECK `ck_chat_messages_file_name`: null, hoặc `message_type = 'file'` và 1..255 ký tự, không có `/`, `\`, ký tự điều khiển. Service đặt bắt buộc cho tin `file` (mặc định = `chat_media.file_name`). |

## `chat_media` (`chat_tep`)

Tệp đính kèm chat (ảnh / video / tệp / tin thoại) - migration 0020 (2026-11-02), backend/CHAT.md mục 12, [decisions.md](decisions.md) D-17.
**Xếp loại: user-owned (thuộc người tải), không theo công ty.** Byte của tệp nằm trên MinIO (S3), KHÔNG qua API: client xin presigned PUT
(`POST /chat/media/upload-url`) lên khoá tạm `chat/in/...`, báo xong (`POST /chat/media/:id/complete`), server chép sang khoá cuối `chat/m/...`
rồi kiểm kích thước / loại / sha256 / quét virus; đọc bằng presigned GET 60 phút. Một dòng mỗi `(uploader_id, sha256, media_type)` (chống trùng
theo từng người tải, sha256 do server tính lại khi complete). Dọn dẹp (janitor `chat/service_media.go`): object của dòng `pending` / `failed`
xoá sau 2 giờ, `processing` treo quá 10 phút trả về `pending`, dòng `failed` / `pending` xoá sau 24 giờ, dòng `ready` không tin nào dùng xoá sau 24 giờ.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (media_id in the chat API, sent as attachments[] of a message). | identity |
| `uploader_id` | `nguoi_tai` | bigint | không |  | FK RESTRICT, UNIQUE | Account that requested the upload; only this account can attach it to a message. | RESTRICT: MVP không xoá tài khoản chat. Index `idx_chat_media_uploader_id_created_at (uploader_id, created_at)`: hạn mức dung lượng 24 giờ. |
| `media_type` | `loai` | text | không |  | CHECK, UNIQUE | image / video / file / voice; must equal chat_messages.message_type of every message using it (checked by the service). | **E**: `image`, `video`, `file`, `voice`. |
| `mime_type` | `mime` | text | không |  | CHECK | Lowercase MIME without parameters. Image: overwritten with the sniffed type at complete. File: informational only, always served as application/octet-stream. | CHECK `ck_chat_media_mime_type`: <= 100 ký tự, `^[a-z0-9.+-]+/[a-z0-9.+-]+$`; image -> `image/%`, video -> `video/%`, voice -> `audio/%`, file tuỳ ý. |
| `size_bytes` | `kich_thuoc` | bigint | không |  | CHECK | Declared size, signed into the presigned PUT (Content-Length) and re-checked by Stat at complete. | CHECK 1..209715200 (trần cứng 200 MB; mặc định cấu hình `CHAT_MEDIA_MAX_FILE_MB` = 100). |
| `sha256` | `sha256` | text | không |  | CHECK, UNIQUE | Lowercase hex SHA-256 declared by the client and re-computed by the server at complete (mismatch -> failed); per-uploader dedup key. | CHECK `^[0-9a-f]{64}$`. Unique `uq_chat_media_uploader_id_sha256_media_type` (`insert ... on conflict` ở `MediaUploadURL`). |
| `file_name` | `ten_tep` | text | có |  | CHECK | Sanitized file name of the first upload (no path, no control characters). Each message carries its own chat_messages.file_name. | CHECK: 1..255 ký tự, không `/`, `\`, ký tự điều khiển. |
| `object_key` | `khoa_tep` | text | không |  | UNIQUE, CHECK | Final object key chat/m/u<uploader_id>/<yyyymm>/<32 hex random>; never presigned for PUT. Staging key = same path under chat/in/. | CHECK `like 'chat/m/%'`. Khoá tạm `chat/in/...` có ILM hết hạn 1 ngày trên bucket. |
| `thumb_key` | `khoa_anh_nho` | text | có |  | CHECK | Image: server-made 320 px JPEG (<object_key>.t.jpg), null when the original is a JPEG of at most 320 px. Video: client poster copied to <object_key>.p.jpg. | CHECK: chỉ image / video. |
| `status` | `trang_thai` | text | không | 'pending' | CHECK | pending (URL issued) / processing (complete running) / ready / failed (size, type or hash mismatch, or expired) / blocked (virus scan). | **E**: `pending`, `processing`, `ready`, `failed`, `blocked`. Index `idx_chat_media_status_updated_at (status, updated_at)`: janitor. Chỉ `ready` mới gắn được vào tin. |
| `width` | `rong` | integer | có |  | CHECK | Pixel width as displayed (EXIF orientation applied). Image: measured by the server; video: client hint. | CHECK `ck_chat_media_width_height`: width / height cùng null hoặc cùng có, 1..100000. |
| `height` | `cao` | integer | có |  | CHECK | Pixel height as displayed, see width. |  |
| `duration_ms` | `thoi_luong_ms` | integer | có |  | CHECK | Video / voice length in milliseconds (client-provided). | CHECK 1..86400000; bắt buộc với voice (`ck_chat_media_voice`). |
| `waveform` | `dang_song` | smallint[] | có |  | CHECK | Voice only: 1..128 amplitude buckets 0..255, no nulls, for the waveform drawing. | CHECK `ck_chat_media_waveform`; bắt buộc với voice. |
| `blurhash` | `blurhash` | text | có |  | CHECK | Blurhash (4x3 components) of the image / poster, computed by the server. | CHECK: chỉ image / video, 6..100 ký tự. **C (dẫn xuất)** từ ảnh. |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Time the upload URL was first issued (service clock); never reset on re-issue; basis of the 24 h quota. | Service ghi `s.now()` (đồng hồ thử được trong test), không dựa vào default. |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last state change or dedup reuse (service clock). Janitor: objects of pending/failed removed after 2 h, processing reset after 10 min, failed/pending rows deleted after 24 h, unreferenced ready rows after 24 h. | Service ghi `s.now()`. |

## `audit_logs` (`audit_log`)

Nhật ký thao tác (chỉ thêm). 2933 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Audit entry primary key (identity) |  |
| `user_id` | `user_id` | uuid | có |  |  | User who performed the action (NULL for failed logins and system jobs) | **Tham chiếu mềm**: 13 dòng trỏ user đã xoá. |
| `username` | `username` | text | có |  |  | Snapshot of the actor's username at the time of the action ('hệ thống' for system jobs) | **Snapshot**: login_fail lưu nguyên chuỗi người dùng gõ. |
| `action` | `action` | text | có |  |  | Action key (login, them_sp, sua_sp, create_user, ...); values are stored as written by the app |  |
| `detail` | `detail` | text | có |  |  | Human-readable description of what happened |  |
| `created_at` | `created_at` | timestamp with time zone | không | now() |  | When the action happened |  |
| `company_id` | `cong_ty_id` | uuid | có |  |  | Company context of the action (NULL for system-wide / super admin actions) |  |

## `notifications` (`notifications`)

Thông báo trong app cho từng user. 26 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Notification primary key (identity) |  |
| `user_id` | `user_id` | uuid | có |  |  | Recipient user |  |
| `kind` | `kind` | text | có |  |  | Notification kind (delete_request, delete_approved, delete_rejected, purchase_request, purchase_approved, purchase_rejected, de_xuat, de_xuat_approved, de_xuat_rejected) |  |
| `title` | `title` | text | có |  |  | Short title shown in the notification list |  |
| `body` | `body` | text | có |  |  | Notification message text |  |
| `ref_id` | `ref_id` | text | có |  |  | Polymorphic reference to the related record, depending on kind: delete request id (as text), purchase order code or purchase proposal code | **Tham chiếu đa hình (text)**: id phiếu xoá, mã đơn, hoặc mã đề xuất tuỳ kind. |
| `is_read` | `is_read` | boolean | không | false |  | Whether the recipient has read the notification |  |
| `created_at` | `created_at` | timestamp with time zone | không | now() |  | When the notification was created |  |
| `company_id` | `cong_ty_id` | uuid | có |  | FK | Company the notification belongs to (tenant scope) |  |

## `delete_requests` (`delete_requests`)

Phiếu yêu cầu xoá sản phẩm chờ admin duyệt. 1 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Product delete request primary key (identity) |  |
| `requester_id` | `requester_id` | uuid | có |  |  | User who submitted the request |  |
| `requester_name` | `requester_name` | text | có |  |  | Snapshot of the requester's full name or username |  |
| `items` | `items` | text | có |  |  | JSON array (stored as text) of the products to delete: [{maSP, id, ten}] | **JSON trong cột text**: Mảng [{maSP, id, ten}]. |
| `status` | `status` | text | không | 'pending'::text | CHECK | Request status: pending, approved or rejected |  |
| `note` | `note` | text | có |  |  | Reason for the deletion given by the requester (optional, at most 500 characters); NULL = none given | Từ migration 0010 (M15.2): thôi DEPRECATED, ra khỏi danh sách xoá D-09. |
| `resolver_name` | `resolver_name` | text | có |  |  | Name of the admin who approved or rejected the request |  |
| `resolved_at` | `resolved_at` | timestamp with time zone | có |  |  | When the request was approved or rejected |  |
| `resolution_note` | `resolution_note` | text | có |  |  | Reason given by the admin when rejecting the request (optional); NULL = none given | **Chỉ bản Go**, migration 0010 (M15.2); ghi bằng lệnh riêng, chỉ khi có giá trị. |
| `created_at` | `created_at` | timestamp with time zone | không | now() |  | When the request was submitted |  |
| `company_id` | `cong_ty_id` | uuid | có |  | FK | Company the request belongs to (tenant scope) |  |

## `products` (`db_san_pham`)

Danh mục sản phẩm (đèn, thiết bị vệ sinh, sơn, công tắc - ổ cắm); mỗi dòng là 1 biến thể. 1093 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Surrogate primary key (identity); one row per product variant |  |
| `product_code` | `ma_sp` | text | có |  |  | Product code; NOT unique - variants share one code | **Khoá nghiệp vụ (không duy nhất)**: Dùng chung cho mọi biến thể; có thể NULL/rỗng. Không dùng làm khoá tham chiếu được. |
| `product_name` | `ten_sp` | text | không |  | CHECK | Product name (required by the entry form) |  |
| `product_line` | `dong_sp` | text | có |  |  | Product line / series |  |
| `category` | `hang_muc` | text | có |  |  | Category within the sector (e.g. toilet, interior paint, downlight) |  |
| `product_group` | `nhom_sp` | text | có |  |  | Product group (catalog sheet); falls back to product line when empty |  |
| `brand` | `thuong_hieu` | text | có |  |  | Brand |  |
| `supplier_name` | `nha_cung_cap` | text | có |  |  | Supplier name |  |
| `power_w` | `cong_suat_w` | text | có |  |  | Power in watts; free text (e.g. '2x5W'), variant axis | **Trục biến thể** |
| `color_temperature_k` | `nhiet_do_mau_k` | text | có |  |  | Color temperature in kelvin; text so lists like '3000, 4000' are allowed, variant axis | **Trục biến thể**: Thuộc unique index biến thể. |
| `luminous_flux_lm` | `quang_thong_lm` | numeric | có |  | CHECK | Luminous flux in lumens |  |
| `beam_angle_deg` | `goc_chieu_deg` | text | có |  |  | Beam angle in degrees; free text (e.g. '24/38'), variant axis | **Trục biến thể** |
| `tilt_angle_deg` | `goc_nghieng_deg` | text | có |  |  | Tilt angle in degrees; free text |  |
| `color` | `mau_sac` | text | có |  |  | Color / finish color, variant axis | **Trục biến thể (dùng chung mọi ngành)** |
| `material` | `chat_lieu` | text | có |  |  | Material |  |
| `height_mm` | `chieu_cao_mm` | numeric | có |  |  | Height in millimetres |  |
| `diameter_mm` | `duong_kinh_mm` | numeric | có |  | CHECK | Diameter in millimetres |  |
| `cutout_mm` | `cutout_mm` | text | có |  |  | Ceiling cut-out size in millimetres; free text |  |
| `ip_rating` | `chi_so_ip` | text | có |  |  | Ingress protection (IP) rating |  |
| `cri` | `cri` | text | có |  |  | Color rendering index; free text |  |
| `luminous_efficacy_lm_w` | `hieu_suat_lm_w` | numeric | có |  | CHECK | Luminous efficacy in lm/W |  |
| `ugr` | `ugr` | text | có |  |  | Unified glare rating |  |
| `sdcm` | `sdcm` | text | có |  |  | Color consistency (SDCM / MacAdam steps) |  |
| `coi` | `coi` | text | có |  |  | COI lighting index as entered on the form |  |
| `lifespan` | `tuoi_tho` | text | có |  |  | Rated lifespan; free text |  |
| `led_chip_type` | `loai_chip_led` | text | có |  |  | LED chip package type (COB / SMD / module) |  |
| `protection_class` | `class_rating` | text | có |  |  | Electrical protection class (Class I/II/III) |  |
| `has_separate_driver` | `lap_nguon_roi` | boolean | có |  |  | True when the luminaire uses a separately mounted driver |  |
| `driver_name` | `ten_bo_nguon` | text | có |  |  | Driver (power supply) name |  |
| `driver_code` | `ma_bo_nguon` | text | có |  |  | Driver model code |  |
| `driver_brand` | `hang_bo_nguon` | text | có |  |  | Driver manufacturer |  |
| `driver_mounting_position` | `vi_tri_lap_nguon` | text | có |  |  | Where the driver is mounted |  |
| `control_compatibility` | `dieu_khien` | text | có |  |  | Compatible control / dimming protocols |  |
| `max_output_current_ma` | `dong_ra_max_ma` | numeric | có |  | CHECK | Maximum driver output current in mA |  |
| `warranty_years` | `bao_hanh_nam` | numeric | có |  | CHECK | Warranty period in years |  |
| `unit` | `dvt` | text | có |  |  | Unit of measure (app shows 'Cái' when empty) |  |
| `retail_price` | `gia_ban_le` | numeric | có |  | CHECK | Retail list price (VND) |  |
| `dealer_discount_pct` | `ck_dai_ly_pct` | numeric | có |  | CHECK | Dealer discount percent off the retail price |  |
| `dealer_price` | `gia_dai_ly` | numeric | có |  | CHECK | Dealer (cost) price = round(retail_price * (1 - dealer_discount_pct/100)); never written by the app | **C - dẫn xuất**: Ở Supabase là cột GENERATED = round(retail_price*(1-dealer_discount_pct/100)). Trong qspro_en đang là cột thường -> LỖI cần sửa. |
| `image_urls` | `anh_sp` | text | có |  |  | Image URLs, newline separated; the first one is the main image | **Đa trị**: Nhiều URL cách nhau xuống dòng; URL đầu là ảnh chính. |
| `datasheet_url` | `link_datasheet` | text | có |  |  | Link to the datasheet / catalogue |  |
| `status` | `trang_thai` | text | có |  |  | Sales status (e.g. 'Đang kinh doanh') |  |
| `note` | `ghi_chu` | text | có |  |  | Free-form note, appended to the product description |  |
| `updated_at` | `ngay_cap_nhat` | timestamp with time zone | có | now() |  | Last update time (DEFAULT now(); inserts rely on the default) |  |
| `company_id` | `cong_ty_id` | uuid | có |  | FK | Owning company (tenant); NULL when the row was inserted without a company context (super admin session) |  |
| `is_approved` | `da_duyet` | boolean | có | false |  | True when the product has been approved; reset on content edits (DEFAULT false; inserts rely on the default) | **Trạng thái**: Tự về false khi nội dung bị sửa. |
| `approved_by` | `nguoi_duyet` | text | có |  |  | Username of the approver |  |
| `approved_at` | `ngay_duyet` | timestamp with time zone | có |  |  | Approval time |  |
| `created_by` | `nguoi_tao` | text | có |  |  | Username of the creator |  |
| `created_at` | `ngay_tao` | timestamp with time zone | có | now() |  | Creation time (DEFAULT now()) |  |
| `updated_by` | `nguoi_sua` | text | có |  |  | Username of the last editor |  |
| `led_chip_name` | `ten_chip_led` | text | có |  |  | LED chip maker / model (Bridgelux, Cree, ...) |  |
| `driver_price` | `gia_ban_bo_nguon` | numeric | có |  | CHECK | Selling price of the driver (VND) |  |
| `variant_group` | `nhom_bt` | text | có |  |  | User-defined variant group key (e.g. BT-1412); NULL = group by product code | **Khoá tổng hợp**: Chuỗi 'BT-<id sản phẩm>' gom biến thể khác mã. |
| `sector` | `nganh` | text | có |  |  | Product sector: 'den' lighting (assumed when NULL), 'vs' sanitary ware, 'son' paint | **Phân loại**: den / vs / ct / dl / gach / son2; quyết định nhóm cột thông số áp dụng. `son2` = Sơn nước (3.2.2), thay `son` cũ từ migration 0089: bảng không còn `son`, bản cũ trùng khoá cất ở `quarantine.products` + `quarantine.product_paint_specs`. Máy chủ đổi `son` -> `son2` ở cửa vào (`materials/son_nuoc.go`). |
| `size` | `kich_thuoc` | text | có |  |  | Dimensions or pack size (e.g. 'L580 x W380 x H335', '18L'); variant axis | **Trục biến thể (vs, son)** |
| `flush_system` | `he_thong_xa` | text | có |  |  | Sanitary: flush system (e.g. Tornado) |  |
| `flush_volume` | `luong_nuoc_xa` | text | có |  |  | Sanitary: flush water volume (e.g. 4.5/3L) |  |
| `design` | `thiet_ke` | text | có |  |  | Sanitary: design description |  |
| `rough_in_distance` | `tam_xa` | text | có |  |  | Sanitary: drain rough-in distance (e.g. 305 mm) |  |
| `water_pressure` | `ap_luc_nuoc` | text | có |  |  | Sanitary: working water pressure range |  |
| `caution` | `luu_y` | text | có |  |  | Usage / installation caution shown on the spec sheet |  |
| `features` | `tinh_nang` | text | có |  |  | Feature list, one bullet per line |  |
| `installation_type` | `kieu_lap_dat` | text | có |  |  | Installation / mounting type |  |
| `lid_type` | `loai_nap` | text | có |  |  | Sanitary: toilet lid / seat type |  |
| `faucet_type` | `loai_voi` | text | có |  |  | Sanitary: faucet type |  |
| `shower_type` | `loai_sen` | text | có |  |  | Sanitary: shower type |  |
| `control_type` | `kieu_dieu_khien` | text | có |  |  | Sanitary: control type (e.g. remote, side panel) |  |
| `massage_function` | `massage` | text | có |  |  | Sanitary: massage function (yes/no text) |  |
| `bowl_count` | `so_ho` | text | có |  |  | Sanitary: number of sink bowls (text option) |  |
| `flow_rate` | `luu_luong` | text | có |  |  | Sanitary: water flow rate (e.g. 6 L/min) |  |
| `valve_cartridge` | `loi_van` | text | có |  |  | Sanitary: valve cartridge |  |
| `shower_head_size` | `bat_sen` | text | có |  |  | Sanitary: shower head size |  |
| `spray_modes` | `che_do_phun` | text | có |  |  | Sanitary: spray modes |  |
| `faucet_hole_count` | `so_lo_voi` | text | có |  |  | Sanitary: number of faucet holes (text option) |  |
| `overflow_hole` | `xa_tran` | text | có |  |  | Sanitary: overflow hole (yes/no text) |  |
| `capacity` | `dung_tich` | text | có |  |  | Sanitary: capacity (e.g. 220 L) |  |
| `power_supply` | `nguon_dien` | text | có |  |  | Sanitary: electrical supply (e.g. 220V/50Hz) |  |
| `compatible_toilet` | `bon_cau_tuong_thich` | text | có |  |  | Sanitary: toilets the electronic seat fits |  |
| `thickness` | `do_day` | text | có |  |  | Material thickness (e.g. 1.2 mm) |  |
| `surface_finish` | `be_mat` | text | có |  |  | Surface finish (shared by sanitary ware and paint) |  |
| `spec_sheet_url` | `thong_so_file` | text | có |  |  | Link to the technical specification file |  |
| `installation_guide_url` | `huong_dan_lap_dat` | text | có |  |  | Link to the installation guide |  |
| `drawing_file_url` | `file_ban_ve` | text | có |  |  | Link to the drawing file |  |
| `coverage` | `do_phu` | text | có |  |  | Paint: coverage (e.g. 13 m2/litre/coat) |  |
| `drying_time` | `thoi_gian_kho` | text | có |  |  | Paint: drying time |  |
| `coat_count` | `so_lop` | text | có |  |  | Paint: recommended number of coats (text option 1/2/3) |  |
| `physical_state` | `trang_thai_vat_ly` | text | có |  |  | Paint SDS: physical state (liquid / powder / paste) |  |
| `odor` | `mui` | text | có |  |  | Paint SDS: odor |  |
| `odor_threshold` | `nguong_mui` | text | có |  |  | Paint SDS: odor threshold |  |
| `ph_value` | `do_ph` | text | có |  |  | Paint SDS: pH |  |
| `melting_freezing_point` | `diem_dong` | text | có |  |  | Paint SDS: melting / freezing point |  |
| `boiling_point` | `diem_soi` | text | có |  |  | Paint SDS: boiling point and range |  |
| `flash_point` | `diem_bung_chay` | text | có |  |  | Paint SDS: flash point |  |
| `flammability` | `kha_nang_chay` | text | có |  |  | Paint SDS: flammability |  |
| `explosive_limits` | `gioi_han_no` | text | có |  |  | Paint SDS: lower and upper explosive limits |  |
| `vapor_pressure` | `ap_suat_hoa_hoi` | text | có |  |  | Paint SDS: vapor pressure |  |
| `vapor_density` | `mat_do_hoi` | text | có |  |  | Paint SDS: relative vapor density |  |
| `water_solubility` | `do_hoa_tan` | text | có |  |  | Paint SDS: solubility in water |  |
| `viscosity` | `tinh_deo` | text | có |  |  | Paint SDS: viscosity (e.g. 2477 mm2/s) |  |
| `particle_characteristics` | `dac_tinh_hat` | text | có |  |  | Paint SDS: particle characteristics |  |
| `relative_density` | `mat_do_tuong_doi` | text | có |  |  | Paint SDS: relative density (distinct from vapor density) |  |
| `market_segment` | `phan_khuc_son` | text | có |  |  | Paint (son2): market segment (Phổ thông / Trung cấp / Cao cấp / Siêu cao cấp) | Migration 0073, ngành Sơn nước (`son2`, `son2-spec.js`) |
| `coat_role` | `vai_tro` | text | có |  |  | Paint (son2): role in the paint system (lót / phủ / bả / chống thấm / dung môi) | Migration 0073, ngành Sơn nước (`son2`, `son2-spec.js`) |
| `coverage_min` | `do_phu_min` | text | có |  |  | Paint (son2): minimum spreading rate (number, unit in coverage_unit) | Migration 0073, ngành Sơn nước (`son2`, `son2-spec.js`) |
| `coverage_max` | `do_phu_max` | text | có |  |  | Paint (son2): maximum spreading rate (number, unit in coverage_unit) | Migration 0073, ngành Sơn nước (`son2`, `son2-spec.js`) |
| `coverage_unit` | `dv_do_phu` | text | có |  |  | Paint (son2): coverage unit (m2/L or m2/kg) | Migration 0073, ngành Sơn nước (`son2`, `son2-spec.js`) |
| `coverage_basis` | `co_so_do_phu` | text | có |  |  | Paint (son2): coverage per coat or for all coats (Mỗi lớp / Tổng các lớp) | Migration 0073, ngành Sơn nước (`son2`, `son2-spec.js`) |
| `coverage_calc` | `do_phu_tinh` | text | có |  |  | Paint (son2): spreading rate used for take-off | Migration 0073, ngành Sơn nước (`son2`, `son2-spec.js`) |
| `consumption_rate` | `dinh_muc_m2` | text | có |  |  | Paint (son2): consumption per m2 used for take-off (e.g. 0.182) | Migration 0073, ngành Sơn nước (`son2`, `son2-spec.js`) |
| `consumption_unit` | `dv_dinh_muc` | text | có |  |  | Paint (son2): consumption unit (L/m2 or kg/m2) | Migration 0073, ngành Sơn nước (`son2`, `son2-spec.js`) |
| `coats_min` | `so_lop_min` | text | có |  |  | Paint (son2): minimum number of coats | Migration 0073, ngành Sơn nước (`son2`, `son2-spec.js`) |
| `coats_max` | `so_lop_max` | text | có |  |  | Paint (son2): maximum number of coats | Migration 0073, ngành Sơn nước (`son2`, `son2-spec.js`) |
| `component_type` | `thanh_phan` | text | có |  |  | Switch/socket spec (was: thanh_phan) |  |
| `socket_count` | `so_o_cam` | text | có |  |  | Switch/socket spec (was: so_o_cam) |  |
| `plug_type` | `kieu_chau` | text | có |  |  | Switch/socket spec (was: kieu_chau) |  |
| `gang_count` | `so_nut` | text | có |  |  | Switch/socket spec (was: so_nut) |  |
| `circuit_type` | `kieu_mach` | text | có |  |  | Switch/socket spec (was: kieu_mach) |  |
| `operation_type` | `kieu_thao_tac` | text | có |  |  | Switch/socket spec (was: kieu_thao_tac) |  |
| `indicator_light` | `den_bao` | text | có |  |  | Switch/socket spec (was: den_bao) |  |
| `safety_shutter` | `man_che` | text | có |  |  | Switch/socket spec (was: man_che) |  |
| `pack_quantity` | `quy_cach` | text | có |  |  | Switch/socket spec (was: quy_cach) |  |
| `rated_current_a` | `dong_dm_a` | text | có |  |  | Switch/socket spec (was: dong_dm_a) |  |
| `rated_voltage_v` | `dien_ap_v` | text | có |  |  | Switch/socket spec (was: dien_ap_v) |  |
| `max_power_w` | `cong_suat_max_w` | text | có |  |  | Switch/socket spec (was: cong_suat_max_w) |  |
| `max_load_power_w` | `cong_suat_tai_max_w` | text | có |  |  | Switch/socket spec (was: cong_suat_tai_max_w) |  |
| `min_load_power_w` | `cong_suat_tai_min_w` | text | có |  |  | Switch/socket spec (was: cong_suat_tai_min_w) |  |
| `load_type` | `loai_tai` | text | có |  |  | Switch/socket spec (was: loai_tai) |  |
| `operation_cycles` | `tuoi_tho_lan` | text | có |  |  | Switch/socket spec (was: tuoi_tho_lan) |  |
| `frequency_hz` | `tan_so_hz` | text | có |  |  | Switch/socket spec (was: tan_so_hz) |  |
| `contact_material` | `vat_lieu_tiep_diem` | text | có |  |  | Switch/socket spec (was: vat_lieu_tiep_diem) |  |
| `flame_resistance` | `chong_chay` | text | có |  |  | Switch/socket spec (was: chong_chay) |  |
| `standards` | `tieu_chuan` | text | có |  |  | Switch/socket spec (was: tieu_chuan) |  |
| `certifications` | `chung_nhan` | text | có |  |  | Switch/socket spec (was: chung_nhan) |  |
| `usb_a_port_count` | `so_usb_a` | text | có |  |  | Switch/socket spec (was: so_usb_a) |  |
| `usb_c_port_count` | `so_usb_c` | text | có |  |  | Switch/socket spec (was: so_usb_c) |  |
| `usb_charging_power_w` | `cong_suat_sac_w` | text | có |  |  | Switch/socket spec (was: cong_suat_sac_w) |  |
| `usb_output` | `usb_ra` | text | có |  |  | Switch/socket spec (was: usb_ra) |  |
| `signal_connector_type` | `loai_tin_hieu` | text | có |  |  | Switch/socket spec (was: loai_tin_hieu) |  |
| `smart_integration` | `thong_minh` | text | có |  |  | Switch/socket spec (was: thong_minh) |  |
| `connectivity_protocol` | `giao_thuc` | text | có |  |  | Switch/socket spec (was: giao_thuc) |  |
| `compatible_ecosystem` | `he_sinh_thai` | text | có |  |  | Switch/socket spec (was: he_sinh_thai) |  |
| `neutral_wire` | `day_trung_tinh` | text | có |  |  | Switch/socket spec (was: day_trung_tinh) |  |
| `sensor_type` | `loai_cam_bien` | text | có |  |  | Switch/socket spec (was: loai_cam_bien) |  |
| `smart_features` | `tinh_nang_tm` | text | có |  |  | Switch/socket spec (was: tinh_nang_tm) |  |
| `module_count` | `so_module` | text | có |  |  | Switch/socket spec (was: so_module) |  |
| `face_width_mm` | `rong_mm` | text | có |  |  | Switch/socket spec (was: rong_mm) |  |
| `face_height_mm` | `cao_mm` | text | có |  |  | Switch/socket spec (was: cao_mm) |  |
| `face_depth_mm` | `sau_mm` | text | có |  |  | Switch/socket spec (was: sau_mm) |  |
| `mounting_box_type` | `loai_de` | text | có |  |  | Switch/socket spec (was: loai_de) |  |
| `min_box_depth_mm` | `sau_hop_am_mm` | text | có |  |  | Switch/socket spec (was: sau_hop_am_mm) |  |
| `max_wire_cross_section` | `tiet_dien_day` | text | có |  |  | Switch/socket spec (was: tiet_dien_day) |  |

## `product_histories` (`db_san_pham_history`)

Lịch sử thay đổi sản phẩm (chỉ thêm), khoá theo MÃ sản phẩm dạng chữ. 3002 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Surrogate primary key (identity) |  |
| `product_code` | `ma_sp` | text | có |  |  | Product code the change belongs to (product name when the product has no code; may be empty); soft reference kept after the product is deleted | **Tham chiếu mềm**: Mã SP, hoặc TÊN SP khi sản phẩm không có mã. 366 dòng trỏ tới mã không còn. |
| `field` | `field` | text | có |  |  | Label of the changed field or event (e.g. 'GIÁ BÁN LẺ', 'TẠO SẢN PHẨM') |  |
| `old_value` | `old_value` | text | có |  |  | Value before the change, as text ('' when none) |  |
| `new_value` | `new_value` | text | có |  |  | Value after the change, as text ('' when none) |  |
| `changed_by_id` | `changed_by` | uuid | có |  | FK | users.id of the person who made the change; NULL when there is no actor |  |
| `changed_by_name` | `changed_by_name` | text | có |  |  | Username snapshot of the person who made the change ('ẩn danh' when unknown) |  |
| `changed_at` | `changed_at` | timestamp with time zone | không | now() |  | When the change happened (DEFAULT now(); never written by the app) |  |
| `company_id` | `cong_ty_id` | uuid | có |  | FK | Owning company (tenant); NULL when logged without a company context (super admin session) |  |

## `product_combos` (`sp_combo`)

Sản phẩm đi kèm (quan hệ N-N giữa 2 sản phẩm, có số lượng). 85 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Surrogate primary key (identity) |  |
| `company_id` | `cong_ty_id` | uuid | có |  | FK | Owning company (tenant); NULL when written by a super admin without company context |  |
| `product_id` | `sp_id` | bigint | không |  | FK, CHECK | Main product (products.id) |  |
| `companion_product_id` | `sp_kem_id` | bigint | không |  | FK, CHECK | Companion product sold/installed with the main one (products.id) |  |
| `quantity` | `so_luong` | numeric | có | 1 | CHECK | Companion units needed per one main product (DEFAULT 1) |  |
| `note` | `ghi_chu` | text | có |  |  | Note on the link, set by the product that owns the link (M10.2) | Từ 2026-10-15 (M10.2): React ghi ở form Cập nhật sản phẩm và hiện ở hộp xem sản phẩm; ra khỏi danh sách xoá D-09. Migration 0013 đổi chú thích cột (thôi `DEPRECATED`). |
| `sort_order` | `sort_no` | integer | có | 0 | CHECK | Display order of the companion within the main product's combo (DEFAULT 0) |  |
| `created_at` | `created_at` | timestamp with time zone | không | now() |  | Creation time (DEFAULT now()) |  |

## `favorite_products` (`sp_yeu_thich`)

Sản phẩm yêu thích theo CÔNG TY (không theo user). 18 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Surrogate primary key (identity) |  |
| `company_id` | `cong_ty_id` | uuid | có |  | FK | Company that marked the favorite; NULL when marked by a super admin without company context |  |
| `product_id` | `sp_id` | bigint | không |  |  | Favorited product (products.id); may belong to the shared Dezon catalog of another company |  |
| `product_code` | `ma_sp` | text | có |  |  | Product code copied at marking time for easy lookup | **D - dư thừa**: Bản sao mã SP lúc đánh dấu; không nơi nào đọc lại. |
| `created_by` | `nguoi_tao` | text | có |  |  | Username of the person who marked the favorite ('ẩn danh' when unknown) |  |
| `created_at` | `created_at` | timestamp with time zone | không | now() |  | When the favorite was marked (DEFAULT now()) |  |

## `projects` (`du_an`)

Dự án — thực chất mỗi dòng là 1 BẢN NHÁP; giao diện gom các dòng cùng tên thành 1 dự án. 30 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Surrogate primary key |  |
| `project_code` | `ma_da` | text | có |  | UNIQUE, CHECK | Natural project/draft code generated by the app (DA-YYYYMMDD-HHMMSS plus 2 random chars), globally unique; referenced by child tables | **Khoá nghiệp vụ**: DA-YYYYMMDD-HHMMSS + 2 ký tự; bất biến; mọi bảng con tham chiếu bằng mã này. |
| `project_name` | `ten_du_an` | text | có |  |  | Project name | **Khoá gom nhóm ngầm**: Giao diện gom các bản nháp thành 1 dự án theo lower(trim(tên)). |
| `customer_name` | `khach_hang` | text | có |  |  | Customer name |  |
| `address` | `dia_chi` | text | có |  |  | Project / customer address |  |
| `phone` | `sdt` | text | có |  |  | Customer phone number |  |
| `status` | `trang_thai` | text | có |  | CHECK | Project status: 'Bản nháp' (draft, default) \| 'Đang thực hiện' (in progress) \| 'Hoàn thành' (done) - list from public/app.js:2229 |  |
| `vat_pct` | `vat_pct` | numeric | có | 0 | CHECK | VAT rate in percent applied to the quotation | **Trùng lặp có chủ ý**: Đồng bộ 2 chiều với project_data_entries khoá ptVat. |
| `progress_pct` | `tien_do_pct` | numeric | có | 0 | CHECK | Project progress in percent (0-100) |  |
| `note` | `ghi_chu` | text | có |  |  | Free-text note |  |
| `project_scale` | `quy_mo` | text | có |  |  | Building scale / size description shown on the quotation cover (free text) |  |
| `total_area` | `tong_dt` | text | có |  |  | Total floor area in m2 (free text typed by the user) | **Gõ tay hoặc chép từ máy tính diện tích**: Kiểu text. |
| `quoted_area` | `dt_bao_gia` | text | có |  |  | Area used for the quotation in m2 (free text) | **Gõ tay hoặc chép từ máy tính diện tích**: Kiểu text. |
| `requirements` | `nhu_cau` | text | có |  |  | Customer needs / requirements shown on the cover |  |
| `segment` | `phan_khuc` | text | có |  |  | Market segment of the project shown on the cover |  |
| `quotation_code` | `ma_bao_gia` | text | có |  |  | Quotation number printed on the quotation |  |
| `custom_groups` | `nhom_tu_tao` | text | có |  |  | User-defined takeoff groups, '\|'-separated list | **Đa trị**: Tên nhóm tự tạo, nối bằng '\|'. |
| `custom_floors` | `tang_tu_tao` | text | có |  |  | User-defined floors / rooms in display order, '\|'-separated list (e.g. 'TẦNG 1\|TẦNG 2') | **Đa trị**: Tên tầng theo thứ tự, nối bằng '\|'; quotation_lines.floor phải khớp theo TÊN. |
| `created_at` | `ngay_tao` | timestamp with time zone | có | now() |  | Creation time |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | có | now() |  | Last update time (set by the app on every update) |  |
| `draft_name` | `ten_ban_nhap` | text | có |  |  | Custom name of this draft |  |
| `company_id` | `cong_ty_id` | uuid | có |  | FK | Owning company (tenant); NULL on 5 legacy rows created before multi-tenancy |  |
| `dezon_url` | `link_dezon` | text | có |  |  | URL of the project article on dezon.vn |  |
| `current_condition` | `hien_trang` | text | có |  |  | Current condition of the site / building shown on the quotation cover (free text); NULL = not entered | **Chỉ bản Go**, migration 0011 (M8.3); client `hienTrang`, chỉ ghi khi client gửi khoá. |

## `project_data_entries` (`du_an_data`)

Kho khoá/giá trị JSON theo dự án (phần thô, cấu hình báo giá, lịch sử phiên bản...) và theo công ty (mã giả __cty:<id>). 23 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `project_code` | `ma_da` | text | không |  | PK, CHECK | Scope of the entry: a project code (projects.project_code), or the sentinel '__cty:<company id>' (legacy '__cty') for company-wide entries. Part of the primary key | **Tham chiếu + mã giả**: Mã dự án, hoặc '__cty:<company_id>' cho dữ liệu cấp công ty. |
| `data_key` | `khoa` | text | không |  | PK | Kind of data stored: phanTho (rough-construction estimate), area (area table), ptInfo (work-item info, company-wide), ptVat (VAT of the rough-construction estimate), cpCfg (cost tab settings), bgCfg (quotation summary and terms), bgHist (finalised quotation versions), bgOrg (company info printed on the quotation, company-wide), mhPay (purchase payments), btFmt (sheet cell formats). Part of the primary key |  |
| `data_value` | `gia_tri` | jsonb | có |  |  | JSON payload for the key (array, object or number depending on data_key) | **Tài liệu JSON**: Cấu trúc từng khoá: xem data dictionary mục JSON. |
| `company_id` | `cong_ty_id` | uuid | có |  | FK | Owning company (tenant) |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last update time |  |
| `updated_by` | `nguoi_sua` | text | có |  |  | Username of the user who last saved this entry ('' when unknown) |  |

## `project_histories` (`du_an_history`)

Lịch sử sửa thông tin dự án, 1 dòng / trường đổi giá trị (nhãn tiếng Việt, cũ, mới, người sửa), khoá theo MÃ dự án dạng chữ. Từ migration 0080 (2026-12-06), thuộc công ty (`TenantTables`).
Ghi ở module projects (`service_history.go`: sửa thông tin dự án, duyệt yêu cầu sửa, nhập bổ sung từ dezon.vn), đọc ở báo cáo Lark (`larkreport/changes_projinfo.go`).
Không sửa dòng; xoá dự án (`DeleteProject`) xoá luôn lịch sử của mã đó trong cùng transaction (database chưa có bảng thì bỏ qua).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Surrogate primary key (identity) |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK | Owning company (tenant) = company of the project | Lấy theo dự án (super chưa chọn công ty vẫn ghi đúng). Xoá công ty -> CASCADE. |
| `project_code` | `ma_da` | text | không |  |  | Project code (projects.project_code). Soft reference - no FK by design: history outlives the project | **Tham chiếu mềm**: không khoá ngoại; xoá dự án qua ứng dụng thì xoá tay lịch sử cùng mã. |
| `field` | `field` | text | không |  |  | Vietnamese label of the changed field (e.g. 'Tên dự án', 'Trạng thái') |  |
| `old_value` | `old_value` | text | có |  |  | Value before the change, as text ('' when empty) |  |
| `new_value` | `new_value` | text | có |  |  | Value after the change, as text ('' when empty) |  |
| `changed_by_id` | `changed_by` | uuid | có |  | FK | users.id of the person who made the change; NULL when unknown or the account was deleted | Xoá tài khoản -> SET NULL. |
| `changed_by_name` | `changed_by_name` | text | có |  |  | Username snapshot of the person who made the change ('' when unknown) |  |
| `changed_at` | `changed_at` | timestamp with time zone | không | now() |  | When the change happened (DEFAULT now(); never written by the app) |  |

Index: `idx_project_histories_company_id_project_code_changed_at (company_id, project_code, changed_at)` (báo cáo Lark), `idx_project_histories_changed_by_id (changed_by_id)` (khoá ngoại).

## `project_enroll_requests` (`yeu_cau_ghi_danh`)

Phiếu ghi danh sản phẩm của nhà cung cấp vào dự án được chia sẻ, chờ Super Admin / Dev duyệt - migration 0108 (2026-12-23, N67), module `backend/internal/modules/takeoff` (`service_enroll_requests.go`), quy trình [QT-20](../../03-san-pham/flows/QT-20-ghi-danh-ncc-vao-du-an.md).
Thuộc công ty NHÀ CUNG CẤP gửi phiếu (`company_id`, có trong `TenantTables`); dự án đích thuộc công ty khác (`project_company_id`). Mỗi lần ghi danh 1 sản phẩm vào 1 dự án dùng chung = 1 phiếu; duyệt xong máy chủ mới thêm 1 dòng `quotation_lines` vào dự án đích dưới ngữ cảnh công ty sở hữu dự án.
Không xoá qua API; `approved` / `rejected` là trạng thái cuối.
Migration 0109 (N68) thêm cột `kind`: `ncc` = phiếu thêm 1 tên nhà cung cấp vào khoá `nccThem` (`project_data`) của dự án đích, duyệt xong máy chủ ghi dưới ngữ cảnh công ty sở hữu dự án, không tạo dòng bóc tách.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không | identity | PK | Primary key. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Supplier company that sent the request; set from the login session, never from the client. | Tenant. |
| `project_code` | `ma_du_an` | text | không |  |  | Target project (projects.project_code). Soft reference: the project belongs to another company and may be deleted; the request is kept as history. | **Tham chiếu mềm**: không khoá ngoại; duyệt phiếu của dự án đã xoá -> 404. |
| `project_company_id` | `cong_ty_du_an_id` | uuid | không |  | FK CASCADE | Company owning the target project; the line is added under this company on approval. |  |
| `product_code` | `ma_sp` | text | không |  |  | kind sp: product code (products.product_code) of the supplier company at send time. kind ncc: supplier name lower-cased with collapsed spaces (duplicate key). | Phiếu `ncc`: khoá chặn trùng. |
| `product_name` | `ten_sp` | text | không | '' |  | kind sp: product name at send time (snapshot, shown in lists / notifications). kind ncc: supplier name as typed. | B |
| `brand` | `thuong_hieu` | text | không | '' |  | Product brand at send time (snapshot). | B |
| `quantity` | `so_luong` | numeric | không | 1 | CHECK > 0 | Quantity to add to the project (> 0). |  |
| `product` | `san_pham` | jsonb | không | '{}' | CHECK object | Snapshot of the product fields used to build the quotation line (keys read by AddLine); hidden price groups of the requester are zeroed / removed. | B, dùng nguyên khối khi duyệt. |
| `requester_id` | `nguoi_gui_id` | uuid | có |  | FK SET NULL | User who sent the request; NULL after that user is deleted. |  |
| `requester_name` | `nguoi_gui_ten` | text | có |  |  | Display name of the requester when sent. | B |
| `status` | `trang_thai` | text | không | 'pending' | CHECK | pending \| approved (line added to the project) \| rejected (resolution_note = reason). |  |
| `resolution_note` | `ly_do` | text | không | '' |  | Rejection reason (required when rejecting, up to 500 characters). | Giới hạn 500 ký tự kiểm ở service. |
| `resolver_id` | `nguoi_duyet_id` | uuid | có |  | FK SET NULL | Super admin who approved / rejected; NULL after that user is deleted. |  |
| `resolver_name` | `nguoi_duyet_ten` | text | không | '' |  | Display name of the approver / rejecter. | B |
| `resolved_at` | `duyet_luc` | timestamp with time zone | có |  |  | When the request was approved / rejected. |  |
| `line_id` | `dong_id` | bigint | có |  |  | Quotation line (quotation_lines.id) created on approval of a kind sp request; NULL for kind ncc. Soft reference: the line may be deleted later in the project. | **Tham chiếu mềm** |
| `created_at` | `created_at` | timestamp with time zone | không | now() |  | When the request was sent. |  |
| `updated_at` | `updated_at` | timestamp with time zone | không | now() |  | Last change time. |  |
| `kind` | `loai` | text | không | 'sp' | CHECK | sp = enroll one product into the project (N67) \| ncc = add one supplier name to the project supplier list (project_data key nccThem, N68). | 0109; phiếu cũ nhận `sp`. |

Index: `idx_project_enroll_requests_company_id_status (company_id, status)` (danh sách phiếu của công ty nhà cung cấp), `idx_project_enroll_requests_status_created_at (status, created_at)` (danh sách của super),
`uq_project_enroll_requests_pending (company_id, kind, project_code, product_code) WHERE status = 'pending'` (tối đa 1 phiếu chờ duyệt / loại, 0109; cũng là index cho khoá ngoại `company_id`).

## `quote_requests` (`yeu_cau_bao_gia`)

Yêu cầu báo giá gửi cho nhà cung cấp - migration 0125 (2026-12-28, N73), cột `sent_columns` từ 0126 (2026-12-29), module `backend/internal/modules/quoterequests`, quy trình [QT-21](../../03-san-pham/flows/QT-21-gui-yeu-cau-bao-gia.md).
1 dòng = 1 yêu cầu gửi 1 nhà cung cấp; gửi cùng lúc nhiều nhà cung cấp thì chung `batch_id`. Thuộc công ty GỬI (`company_id`, có trong `TenantTables`); nhà cung cấp (`supplier_company_id`) đọc và báo giá bằng truy cập `NoScope` có điều kiện công ty của phiên.
Khi `quoted_at` còn null, giá và ghi chú của nhà cung cấp là nháp riêng, không trả cho bên gửi. Chỉ xoá được khi `sent` / `rejected`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không | identity | PK | Primary key (identity). |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Company that sent the request (tenant); set from the login session. | Tenant. |
| `batch_id` | `lo_gui` | uuid | không |  |  | Shared by the requests created in one send action, to compare suppliers. Never shown to the supplier. |  |
| `project_code` | `ma_du_an` | text | không |  |  | Source project (projects.project_code). Soft reference, kept as history when the project is deleted. Never shown to the supplier. | **Tham chiếu mềm** |
| `project_name` | `ten_du_an` | text | không |  |  | Project name when sent (snapshot, shown to the supplier). | B |
| `supplier_company_id` | `ncc_id` | uuid | không |  | FK CASCADE, CHECK khác company_id | Company (company_type = ncc) that receives and answers the request. |  |
| `supplier_name` | `ten_ncc` | text | không |  |  | Supplier company name when sent (snapshot). | B |
| `message` | `loi_nhan` | text | không | '' |  | Message from the sender to the supplier. |  |
| `deadline` | `han` | date | có |  |  | Date by which the sender wants the answer; late answers are still accepted. NULL = no deadline. |  |
| `status` | `trang_thai` | text | không | 'sent' | CHECK | sent \| quoted (supplier submitted prices) \| chosen (sender chose this supplier) \| rejected (see closed_by). |  |
| `closed_by` | `dong_boi` | text | có |  | CHECK | Who rejected: sender \| supplier (declined). NULL unless status = rejected. | Có giá trị khi và chỉ khi `status` = `rejected`. |
| `close_reason` | `ly_do` | text | không | '' |  | Reason of the rejection; required when the supplier declines. |  |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | Account that sent the request (users.id); NULL when the account was deleted. |  |
| `created_by_name` | `ten_nguoi_tao` | text | không |  |  | Display name snapshot of the sender account. | B |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | When the request was sent. |  |
| `viewed_at` | `xem_luc` | timestamp with time zone | có |  |  | First time the supplier opened the request. |  |
| `quoted_at` | `bao_gia_luc` | timestamp with time zone | có |  | CHECK | Last time the supplier submitted prices. While NULL, prices are a private draft of the supplier and are not returned to the sender. | Bắt buộc khi `status` là `quoted` / `chosen`. |
| `quoted_by_name` | `ten_nguoi_bao` | text | không | '' |  | Display name of the supplier account that last submitted prices. | B |
| `vat_pct` | `vat_pct` | numeric(5,2) | có |  | CHECK 0-100 | VAT percent quoted by the supplier, 0 to 100. NULL = not entered. |  |
| `delivery_note` | `giao_hang` | text | không | '' |  | Delivery time / terms written by the supplier. |  |
| `valid_until` | `hieu_luc` | date | có |  |  | Last day the quoted prices are valid. |  |
| `supplier_note` | `ghi_chu_ncc` | text | không | '' |  | General note of the supplier. |  |
| `subtotal_vnd` | `tam_tinh` | numeric(18,0) | có |  | CHECK >= 0 | Sum of round(quantity * unit price) before VAT, computed by the server on every supplier save. NULL = no priced line. | C, máy chủ tính lại mỗi lần nhà cung cấp lưu. |
| `version` | `phien_ban` | integer | không | 1 | CHECK >= 1 | Increased on every change; a write must send the version it saw (optimistic locking). |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time. |  |
| `sent_columns` | `cot_gui` | jsonb | không | '["image","productCode","brand","description","dimensions","unit"]' | CHECK là mảng | Item columns the sender chose to show to the supplier, JSON array of keys in display order: line columns, then sp.<column> for product specs. Product name and quantity are always shown. Other columns are blanked by the server. | Migration 0126. Tối đa 40 khoá (máy chủ kiểm). Yêu cầu gửi trước 0126 nhận giá trị mặc định. |
| `sent_price_kind` | `loai_gia_gui` | text | không | '' | CHECK trong '', retail, dealer, sale | Which project price the sender attached: retail, dealer or sale; empty = no price sent. Never shown to the supplier. | Migration 0127 |

Index: `idx_quote_requests_company_id_status_created_at (company_id, status, created_at)` (bảng Kanban / danh sách bên gửi), `idx_quote_requests_supplier_company_id_status_created_at (supplier_company_id, status, created_at)` (hộp yêu cầu của nhà cung cấp),
`idx_quote_requests_created_by (created_by)` (khoá ngoại).

## `quote_request_items` (`yeu_cau_bao_gia_dong`)

Dòng hàng của yêu cầu báo giá: bản chụp dòng bóc tách lúc gửi (không giá vốn / giá bán) + đơn giá nhà cung cấp báo. Migration 0125, N73; `product_type`, `floor`, `room`, `drawing_code`, `specs` từ 0126.
Luôn lưu đủ mọi cột cơ bản (`specs` chỉ lưu cột thông số đã chọn): luật ẩn hạng mục / giá của bên gửi cần chúng. Nhà cung cấp chỉ nhận cột có trong `quote_requests.sent_columns`, cột khác máy chủ trả chuỗi rỗng. Dòng gửi trước 0126 có 4 cột chữ mới rỗng, `specs` = `{}`.
**Bảng con** của `quote_requests` (không có `company_id`; db-map `tenant` qua `quote_request_id`, có trong `TenantTables`), xoá theo yêu cầu.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không | identity | PK | Primary key (identity). |  |
| `quote_request_id` | `yeu_cau_id` | bigint | không |  | FK CASCADE | Parent request (quote_requests.id); deleting the request deletes its lines. |  |
| `sort_no` | `thu_tu` | integer | không |  |  | Display order inside the request, from 1. |  |
| `line_id` | `dong_id` | bigint | có |  | CHECK trống khi và chỉ khi `is_added` | Source takeoff line (quotation_lines.id). Soft reference, never returned to the supplier. NULL only for lines added by the supplier (is_added). | **Tham chiếu mềm**; cho phép trống từ migration 0128 |
| `category_code` | `hang_muc` | text | không | '' |  | Category tree code of the source line (TREE). | B |
| `product_code` | `ma_sp` | text | không | '' |  | Product code when sent (snapshot). | B |
| `product_name` | `ten_sp` | text | không | '' |  | Product name when sent (snapshot). | B |
| `brand` | `thuong_hieu` | text | không | '' |  | Brand when sent (snapshot). | B |
| `description` | `mo_ta` | text | không | '' |  | Product description when sent (snapshot). | B |
| `dimensions` | `kich_thuoc` | text | không | '' |  | Dimensions when sent (snapshot). | B |
| `image_url` | `hinh_anh` | text | không | '' |  | Product image when sent (snapshot). | B |
| `unit` | `dvt` | text | không | '' |  | Unit of measure when sent (snapshot). | B |
| `quantity` | `so_luong` | numeric | không |  |  | Quantity asked for (snapshot), never changed by the supplier; for lines added by the supplier (is_added): their own quantity. | B |
| `unit_price_vnd` | `don_gia` | numeric(18,0) | có |  | CHECK >= 0 | Unit price before VAT entered by the supplier, whole VND. NULL = not priced. |  |
| `supplier_note` | `ghi_chu_ncc` | text | không | '' |  | Note of the supplier for this line. |  |
| `product_type` | `loai` | text | không | '' |  | Product type when sent (snapshot). | B, migration 0126 |
| `floor` | `tang` | text | không | '' |  | Floor when sent (snapshot). | B, migration 0126 |
| `room` | `phong` | text | không | '' |  | Room when sent (snapshot). | B, migration 0126 |
| `drawing_code` | `ma_so_ban_ve` | text | không | '' |  | Drawing code when sent (snapshot). | B, migration 0126 |
| `specs` | `thong_so` | jsonb | không | '{}' | CHECK là object | Product specs the sender chose, copied from the catalog when sent: JSON object {sp.<column>: text}. | B, migration 0126. Máy chủ chép từ danh mục người gửi được xem; `<column>` là tên cột trong code. |
| `sent_price_vnd` | `gia_gui` | numeric(18,0) | có |  | CHECK > 0 | Unit price (VND) the sender attached, kept unchanged; null = none. Copied into unit_price_vnd when sent so the supplier can edit it. | Migration 0127 |
| `is_added` | `ncc_them` | boolean | không | false |  | Line added by the supplier in the quote; it has no source takeoff line and is never written back to the takeoff. | Migration 0128. Tối đa 500 dòng mỗi yêu cầu (máy chủ kiểm) |
| `supplier_quantity` | `so_luong_ncc` | numeric | có |  | CHECK > 0, trống khi `is_added` | Quantity changed by the supplier on a line of the sender; NULL = the quantity asked for. Used for the amount when present. | Migration 0128 |
| `is_excluded` | `khong_bao_gia` | boolean | không | false |  | The supplier does not quote this line: no amount, not counted. | Migration 0128 |

Index: `idx_quote_request_items_quote_request_id_sort_no (quote_request_id, sort_no)` (đọc dòng theo thứ tự, khoá ngoại).

## `quotation_lines` (`db_bao_gia`)

Dòng bóc tách / báo giá của dự án (bản chụp sản phẩm + giá tại lúc thêm). 545 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Surrogate primary key (line id used by the UI) |  |
| `project_code` | `ma_du_an` | text | có |  | CHECK | Code of the project/draft this takeoff line belongs to (projects.project_code) |  |
| `line_no` | `stt` | text | có |  |  | Displayed ordinal of the line (text copy of sort_no) |  |
| `zone` | `khu_vuc` | text | có |  |  | Legacy area column from the first schema; never written by the app (all NULL) - the UI field 'Khu vực' is stored in room | **D - bỏ được**: Không nơi nào tham chiếu; khuVuc của API ánh xạ vào cột room. |
| `room` | `phong` | text | có |  |  | Room / area where the item is installed (app field khuVuc) |  |
| `drawing_code` | `ma_so_ban_ve` | text | có |  |  | Reference code of the item on the design drawing |  |
| `product_code` | `ma_sp` | text | có |  |  | Product code copied from the catalog (snapshot; empty for manual lines) | **B - snapshot / tham chiếu mềm**: Người dùng sửa được; không xác định duy nhất 1 sản phẩm. |
| `product_name` | `ten_sp` | text | có |  |  | Product / item name (snapshot) | **B - snapshot** |
| `brand` | `thuong_hieu` | text | có |  |  | Brand (snapshot) | **B - snapshot** |
| `unit` | `dvt` | text | có |  |  | Unit of measure (default 'Cái') | **B - snapshot** |
| `quantity` | `so_luong` | numeric | có | 0 | CHECK | Quantity |  |
| `dealer_price` | `gia_dai_ly` | numeric | có | 0 | CHECK | Cost price = list_price * (1 - dealer_discount_pct/100), rounded to VND | **C - dẫn xuất**: = round(retail_price*(1-dealer_discount_pct/100)). |
| `profit_pct` | `loi_nhuan_pct` | numeric | có | 0 |  | Profit percent applied on list price to get selling price (can be negative) | **C - bán dẫn xuất**: Làm tròn số nguyên, tính trên giá niêm yết. |
| `selling_price` | `gia_ban` | numeric | có | 0 | CHECK | Selling price per unit before customer discount | **A - giá trị gốc**: PHẢI lưu: profit_pct bị làm tròn nên không suy ngược được. |
| `customer_discount_pct` | `ck_khach_hang_pct` | numeric | có | 0 | CHECK | Discount percent given to the customer |  |
| `unit_price` | `don_gia` | numeric | có | 0 | CHECK | Net unit price = selling_price * (1 - customer_discount_pct/100) | **C - dẫn xuất**: = round(selling_price*(1-customer_discount_pct/100)); server đọc lại. |
| `amount` | `thanh_tien` | numeric | có | 0 | CHECK | Line total = quantity * unit_price (VND) | **C - dẫn xuất**: = round(quantity*unit_price); server đọc lại cho báo giá, tờ bìa. |
| `markup_pct` | `markup_pct` | numeric | có | 0 |  | Markup percent = (unit_price - dealer_price) / dealer_price * 100 | **D - dẫn xuất chỉ ghi**: Không nơi nào đọc. |
| `margin_pct` | `margin_pct` | numeric | có | 0 |  | Margin percent = (unit_price - dealer_price) / unit_price * 100 | **D - dẫn xuất chỉ ghi**: Không nơi nào đọc. |
| `profit_amount` | `loi_nhuan_vnd` | numeric | có | 0 |  | Profit in VND = (unit_price - dealer_price) * quantity (can be negative) | **D - dẫn xuất chỉ ghi**: Không nơi nào đọc. |
| `status` | `trang_thai` | text | có |  |  | Free-text status of the line (currently always empty) |  |
| `note` | `ghi_chu` | text | có |  |  | Free-text note |  |
| `sort_order` | `sort_no` | numeric | có | 0 |  | Sort position of the line inside the project (app field stt) |  |
| `created_at` | `created_at` | timestamp with time zone | có | now() |  | Creation time |  |
| `group_code` | `nhom` | text | có |  |  | Takeoff tree node of the line: cover-sheet item code such as '3.2.6.1' or a user-defined group name |  |
| `category` | `loai` | text | có |  |  | Product category / work item of the line, copied from the product's hang_muc (e.g. 'Thiết bị đèn', 'Thiết bị vệ sinh', 'Sơn nước') |  |
| `floor` | `tang` | text | có |  |  | Floor / room section the line is placed under (e.g. 'TẦNG 1', 'WC MASTER') | **Tham chiếu theo tên**: Phải khớp 1 phần tử của projects.custom_floors. |
| `supplier_name` | `nha_cung_cap` | text | có |  |  | Supplier name (snapshot) | **B - snapshot** |
| `description` | `mo_ta` | text | có |  |  | Product description / technical info (snapshot) | **B - snapshot**: Văn bản ghép từ thông số SP. |
| `size` | `kich_thuoc` | text | có |  |  | Dimensions / specification text (snapshot) | **B - snapshot** |
| `image_urls` | `hinh_anh` | text | có |  |  | Product image URLs (snapshot); one or several URLs separated by newlines | **B - snapshot**: Chỉ ảnh đầu của SP. |
| `retail_price` | `gia_ban_le` | numeric | có |  | CHECK | Supplier list / retail price per unit before dealer discount (app field donGiaVon) | **B - snapshot (giá gốc)**: API gọi là donGiaVon. |
| `dealer_discount_pct` | `ck_dai_ly_pct` | numeric | có |  | CHECK | Dealer discount percent received from the supplier | **B - snapshot** |
| `is_manual_entry` | `tu_nhap` | bigint | có |  | CHECK | 1 = line typed in manually (not picked from the catalog), 0 otherwise | **D - chết**: Luôn 0; client không đọc/ghi. |
| `is_saved_to_catalog` | `da_luu_dm` | bigint | có |  | CHECK | 1 = manual line already saved into the product catalog, 0 otherwise | **D - chết**: Luôn 0; client không đọc/ghi. |
| `extra` | `extra` | jsonb | có |  |  | Extra per-line attributes as JSON object (keys seen: nganh = trade, dxGiam) | **JSON**: Khoá: nganh, sheet (nc\|vt), dxGiam. |
| `supplier_discount_pct` | `giam_gia_ncc_pct` | numeric | có |  | CHECK | Extra discount percent from the supplier at purchase time |  |
| `company_id` | `cong_ty_id` | uuid | có |  | FK | Owning company (tenant); NULL on 165 legacy rows |  |

## `cost_estimate_lines` (`khai_toan`)

Tờ bìa / khái toán của dự án; mỗi lần lưu là thay toàn bộ. 104 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Surrogate primary key |  |
| `project_code` | `ma_da` | text | có |  | FK, CHECK | Code of the project this cover-sheet row belongs to (projects.project_code) |  |
| `item_no` | `stt` | text | có |  |  | Hierarchical item number of the cover-sheet row (e.g. '3.2.1'); matches takeoff group codes | **Mã phân cấp**: Chuỗi chấm '3.2.6'; cha/con xác định bằng tiền tố; trùng với mã cây bóc tách. |
| `item_name` | `hang_muc` | text | có |  |  | Work item / cost category name |  |
| `description` | `mo_ta` | text | có |  |  | Description of what the item covers |  |
| `cost` | `chi_phi` | numeric | có | 0 | CHECK | Estimated cost of the item in VND | **C - lai**: Dòng lá: tổng sống từ quotation_lines trừ khi bị đánh dấu nhập tay (bgCfg.tay); giá trị lưu chỉ được làm mới lúc xuất Excel. |
| `sort_order` | `sort_no` | numeric | có | 0 | CHECK | Row position on the cover sheet (0-based array index) |  |
| `company_id` | `cong_ty_id` | uuid | có |  | FK | Owning company (tenant) |  |

## `work_items` (`cong_tac`)

Thư viện công tác / đơn giá phần thô theo công ty. 217 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | uuid | không | gen_random_uuid() | PK | Primary key |  |
| `company_id` | `cong_ty_id` | uuid | có |  | FK | Owning company (tenant) |  |
| `quotation_type` | `loai` | text | không | 'kt_chitiet'::text | CHECK | Quotation library the work item belongs to: kt_chitiet (detailed estimate), kt_sobo (preliminary estimate), dt_nhancong (labour budget), dt_vattu (material budget) |  |
| `calculation_mode` | `che_do` | text | không | 'item'::text | CHECK | How the line is computed: item (direct quantity x price), area (quantity = area x coefficient), area0 (quantity = area x coefficient but not included in the quote, amount 0), none (listed only, not included) |  |
| `group_code` | `ma_nhom` | text | có |  |  | Group number, normally Roman numerals (I, II, III...) |  |
| `category` | `hang_muc` | text | không | ''::text |  | Work category / section heading the item is listed under |  |
| `name` | `ten` | text | không | ''::text | CHECK | Work item name |  |
| `unit` | `dvt` | text | có |  |  | Unit of measure |  |
| `quantity` | `khoi_luong` | numeric | có |  | CHECK | Default work quantity (volume) for item mode |  |
| `area` | `dien_tich` | numeric | có |  | CHECK | Default area for area modes |  |
| `coefficient` | `he_so` | numeric | có |  | CHECK | Multiplier applied to the area (quantity = area x coefficient) |  |
| `contractor_unit_price` | `don_gia_nha_thau` | numeric | có |  | CHECK | Contractor (cost) unit price |  |
| `unit_price` | `don_gia` | numeric | có |  | CHECK | Selling unit price |  |
| `note` | `ghi_chu` | text | có |  |  | Note / material description |  |
| `image_urls` | `hinh_anh` | text | có |  |  | Image URLs, one per line (several images allowed) |  |
| `specifications` | `thong_so` | text | có |  |  | Technical specifications |  |
| `scope` | `pham_vi` | text | có |  |  | Scope of work |  |
| `document_url` | `link_tai_lieu` | text | có |  |  | Link to reference documents |  |
| `is_approved` | `da_duyet` | boolean | không | false |  | Whether the work item is approved; reset to false on every edit |  |
| `approved_by` | `nguoi_duyet` | text | có |  |  | Username of the approver (cleared when approval is revoked or the item is edited) |  |
| `approved_at` | `ngay_duyet` | timestamp with time zone | có |  |  | When the item was approved |  |
| `created_by` | `nguoi_tao` | text | có |  |  | Username of the creator |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Creation time |  |
| `updated_by` | `nguoi_sua` | text | có |  |  | Username of the last editor |  |
| `updated_at` | `ngay_cap_nhat` | timestamp with time zone | có |  |  | Last update time |  |
| `sort_order` | `thu_tu` | integer | không | 0 | CHECK | Display order within the quotation type | **Chết thực tế**: Client không bao giờ gửi; luôn 0. |
| `supplier_name` | `nha_cung_cap` | text | có |  |  | Contractor / supplier name |  |
| `is_favorite` | `yeu_thich` | boolean | không | false |  | Marked as favourite for the company | **Theo công ty**: Không theo user. |
| `takeoff_section` | `de_muc` | text | có |  |  | Pinned take-off section code: empty = auto-detect from the category name, '0' = rough-work section (3.1) only, e.g. '3.2.2' = also shown under that section |  |
| `product_code` | `ma_sp` | text | có |  |  | Product / item code shown in the "Mã sản phẩm" column of the rough-work table (e.g. KSHT); NULL = not entered (migration 0076) |
| `cost_price` | `gia_cost` | numeric | có |  | CHECK | Contractor cost price (VND) before the contractor discount; NULL = not entered (migration 0077) | **Số nhạy cảm "pt"**: client `giaNCC`; bị ẩn thì máy chủ bỏ khoá khi đọc, bỏ qua khi ghi. |
| `contractor_discount_pct` | `ck_nha_thau_pct` | numeric | có |  | CHECK | Contractor discount, whole-number percent 0-100 (10 = 10%); dealer price = round(cost_price * (1 - pct/100)) (migration 0077) | **Số nhạy cảm "pt"**: client `ckNT`. |
| `target_markup_pct` | `ln_muc_tieu_pct` | numeric | có |  | CHECK | Target profit over cost, whole-number percent >= 0; unit price = MROUND(dealer price * (1 + pct/100), 1000) (migration 0077) | **Số nhạy cảm "pt"**: client `mkPct`. |
| `customer_discount_pct` | `ck_khach_pct` | numeric | có |  | CHECK | Discount for the customer, whole-number percent 0-100; NULL = not entered (migration 0077) | Client `ckKH`. |

## `work_item_histories` (`cong_tac_history`)

Lịch sử thay đổi công tác (chỉ thêm). 1 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Surrogate primary key |  |
| `work_item_id` | `cong_tac_id` | uuid | không |  |  | Work item the change belongs to (work_items.id); intentionally not a foreign key because a 'deleted' entry is written after the work item is removed |  |
| `field` | `field` | text | có |  |  | Human-readable (Vietnamese) label of the changed field or event, e.g. 'GHI CHÚ', 'TẠO CÔNG TÁC', 'XOÁ CÔNG TÁC' |  |
| `old_value` | `old_value` | text | có |  |  | Value before the change |  |
| `new_value` | `new_value` | text | có |  |  | Value after the change |  |
| `changed_by_id` | `changed_by` | uuid | có |  | FK | User who made the change (users.id) |  |
| `changed_by_name` | `changed_by_name` | text | có |  |  | Username snapshot of who made the change |  |
| `changed_at` | `changed_at` | timestamp with time zone | có | now() |  | When the change was made (default now()) |  |
| `company_id` | `cong_ty_id` | uuid | có |  | FK | Owning company (tenant) |  |

## `purchase_orders` (`don_mua_hang`)

Yêu cầu / đơn mua hàng gửi theo nhà cung cấp. 65 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Surrogate primary key |  |
| `order_code` | `ma_don` | text | có |  | UNIQUE, CHECK | Generated purchase order code (MH-...), unique; natural key referenced by order items | **Khoá nghiệp vụ**: MH-<base36>-<rand>; duy nhất toàn hệ thống; dùng trong thông báo, Lark. |
| `project_code` | `ma_du_an` | text | có |  |  | Code of the project draft the order was raised from (projects.project_code); kept after the project is deleted | **Tham chiếu mềm**: Đơn SỐNG SÓT sau khi dự án bị xoá (55/65 dòng). |
| `project_name` | `ten_du_an` | text | có |  |  | Project name snapshot at send time | **B - snapshot** |
| `category` | `hang_muc` | text | có |  |  | Name of the take-off category (node) the order was raised from, e.g. lighting equipment |  |
| `supplier_name` | `nha_cung_cap` | text | có |  |  | Supplier name (one order per supplier) |  |
| `product_count` | `so_sp` | integer | có | 0 | CHECK | Number of product lines in the order | **C - tổng lưu sẵn** |
| `subtotal_before_vat` | `tong_truoc_vat` | numeric | có | 0 | CHECK | Order total before VAT | **C - tổng lưu sẵn**: Tính lúc tạo, không bao giờ tính lại; khớp 100% chi tiết. |
| `vat_pct` | `vat_pct` | numeric | có | 0 | CHECK | VAT rate in percent |  |
| `vat_amount` | `vat` | numeric | có | 0 | CHECK | VAT amount | **C - tổng lưu sẵn** |
| `total_amount` | `tong_cong` | numeric | có | 0 | CHECK | Grand total = subtotal_before_vat + vat_amount | **C - tổng lưu sẵn**: Client tính, server không kiểm. |
| `status` | `trang_thai` | text | có | 'Đã gửi'::text | CHECK | Workflow status: Chờ duyệt (pending) -> Đã duyệt (approved) / Từ chối (rejected) -> Đã đặt hàng (ordered) -> Đã nhận hàng (received); 'Đã gửi' (sent) is the legacy column default |  |
| `send_channel` | `kenh_gui` | text | có | 'Lark'::text |  | Channel the request was sent through (Lark) | **Chỉ ghi**: Luôn 'Lark'. |
| `send_result` | `ket_qua_gui` | text | có |  |  | Result of sending to the channel (ok / pending) | **Chỉ ghi**: lưu đơn ghi 'pending' (hoặc `ketQua` client gửi); sau khi gửi thẻ Lark, server Go ghi bằng lệnh riêng 'ok' (đã gửi) / 'loi' (gửi lỗi) - M9.1. GIẢ ĐỊNH M9.1: các dòng 'ok' tạo trước bản này là giá trị mặc định lúc lưu (`strOr(ketQua,'ok')` cũ), không phải xác nhận đã tới Lark. Chú thích cột (COMMENT) đổi ở migration 0013 (nhắc cả 'loi'). |
| `sender_name` | `nguoi_gui` | text | có |  |  | Free-text name of the person who sent the order | **Gõ tay**: Không lấy từ tài khoản. |
| `department` | `phong_ban` | text | có |  |  | Sender's department |  |
| `note` | `ghi_chu` | text | có |  |  | Note |  |
| `sent_at` | `ngay_gui` | timestamp with time zone | có | now() |  | When the order was sent / created (default now()) |  |
| `requester_id` | `requester_id` | uuid | có |  |  | User who requested the order (users.id); notified on approval or rejection |  |
| `company_id` | `cong_ty_id` | uuid | có |  | FK | Owning company (tenant) |  |
| `resolver_name` | `nguoi_duyet` | text | có |  |  | Snapshot of the name of the admin who approved or rejected the order; NULL = not resolved yet, or resolved before migration 0009 | **Chỉ bản Go**, migration 0009 (M15.1); ghi bằng lệnh riêng sau khi đổi trạng thái. |
| `resolved_at` | `ngay_duyet` | timestamp with time zone | có |  |  | When the order was approved or rejected; NULL = not resolved yet, or resolved before migration 0009 | **Chỉ bản Go**, migration 0009 (M15.1). |

## `purchase_order_items` (`chi_tiet_mua_hang`)

Dòng hàng của đơn mua (bản chụp, không bao giờ sửa). 160 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Surrogate primary key |  |
| `order_code` | `ma_don` | text | có |  | FK | Parent purchase order code (purchase_orders.order_code) |  |
| `product_code` | `ma_sp` | text | có |  |  | Product code snapshot at send time (may be empty or no longer exist in products) | **B - snapshot**: 113/154 mã không còn trong danh mục. |
| `product_name` | `ten_sp` | text | có |  |  | Product name snapshot |  |
| `brand` | `thuong_hieu` | text | có |  |  | Brand snapshot |  |
| `room` | `phong` | text | có |  |  | Room(s) / location(s) in the project the product is for, comma-separated when merged from several lines | **Đa trị**: Danh sách vị trí nối bằng dấu phẩy. |
| `unit` | `dvt` | text | có |  |  | Unit of measure (app falls back to 'Cái') |  |
| `quantity` | `so_luong` | numeric | có | 0 | CHECK | Ordered quantity |  |
| `unit_price` | `don_gia` | numeric | có | 0 | CHECK | Purchase unit price |  |
| `amount` | `thanh_tien` | numeric | có | 0 | CHECK | Line amount = quantity * unit_price |  |
| `image_urls` | `hinh_anh` | text | có |  |  | Product image URL snapshot (first image only) |  |
| `sort_order` | `sort_no` | integer | có | 0 | CHECK | Zero-based position of the line within the order |  |
| `company_id` | `cong_ty_id` | uuid | có |  | FK | Owning company (tenant) |  |

## `purchase_proposals` (`de_xuat`)

Phiếu đề xuất: ck = xin chiết khấu NCC, tt = đề xuất thanh toán theo đợt. 2 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Surrogate primary key |  |
| `proposal_code` | `ma_de_xuat` | text | không |  | UNIQUE, CHECK | Generated proposal code (CK-... discount, TT-... payment), unique |  |
| `proposal_type` | `loai` | text | không | 'ck'::text | CHECK | Proposal type: 'ck' = discount proposal to supplier, 'tt' = instalment payment proposal |  |
| `project_code` | `ma_du_an` | text | có |  |  | Code of the project draft the proposal belongs to (projects.project_code) |  |
| `project_name` | `ten_du_an` | text | có |  |  | Project name snapshot |  |
| `category` | `hang_muc` | text | có |  |  | Name of the take-off category (node) the proposal was raised from |  |
| `supplier_name` | `nha_cung_cap` | text | có |  |  | Supplier name |  |
| `line_count` | `so_dong` | integer | có | 0 | CHECK | Number of detail lines (products for 'ck', instalments for 'tt') |  |
| `original_total` | `tong_goc` | numeric | có | 0 | CHECK | Value before the proposal is applied | **C - đa nghĩa**: ck: trước VAT; tt: đã gồm VAT. |
| `proposed_total` | `tong_de_xuat` | numeric | có | 0 | CHECK | Value after the proposal is applied, before VAT ('tt': sum of instalments) |  |
| `discount_amount` | `tien_giam` | numeric | có | 0 | CHECK | Amount saved = max(0, original_total - proposed_total) | **C - đa nghĩa**: tt: phần chưa phân bổ, không phải giảm giá. |
| `vat_pct` | `vat_pct` | numeric | có | 0 | CHECK | VAT rate in percent |  |
| `vat_amount` | `vat` | numeric | có | 0 | CHECK | VAT amount (0 for payment proposals) |  |
| `total_amount` | `tong_cong` | numeric | có | 0 | CHECK | Grand total = proposed_total + vat_amount |  |
| `status` | `trang_thai` | text | có | 'Chờ duyệt'::text | CHECK | Approval status: Chờ duyệt (pending), Đã duyệt (approved), Từ chối (rejected) |  |
| `sender_name` | `nguoi_gui` | text | có |  |  | Free-text name of the person who sent the proposal |  |
| `department` | `phong_ban` | text | có |  |  | Sender's department |  |
| `note` | `ghi_chu` | text | có |  |  | Note |  |
| `resolver_name` | `nguoi_duyet` | text | có |  |  | Display name of the admin who resolved the proposal; written on approval AND on rejection (de-xuat.service.js:44-45) | **Tên chép**: Không phải id người duyệt. |
| `resolved_at` | `ngay_duyet` | timestamp with time zone | có |  |  | When the proposal was approved or rejected |  |
| `requester_id` | `requester_id` | uuid | có |  | FK | User who submitted the proposal (users.id); notified of the decision |  |
| `company_id` | `cong_ty_id` | uuid | có |  | FK | Owning company (tenant) |  |
| `sent_at` | `ngay_gui` | timestamp with time zone | có | now() |  | When the proposal was sent / created (default now()) |  |

## `purchase_proposal_items` (`chi_tiet_de_xuat`)

Dòng của phiếu đề xuất — ĐA HÌNH: dòng sản phẩm (ck) hoặc đợt thanh toán (tt). 0 dòng.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Surrogate primary key |  |
| `proposal_code` | `ma_de_xuat` | text | không |  | FK | Parent proposal code (purchase_proposals.proposal_code) |  |
| `sort_order` | `sort_no` | integer | có | 0 | CHECK | Zero-based position of the line within the proposal |  |
| `product_code` | `ma_sp` | text | có |  |  | Product code snapshot ('ck' lines only) |  |
| `product_name` | `ten_sp` | text | có |  |  | Product name for 'ck' lines; instalment label ('Đợt n') for 'tt' lines | **Đa nghĩa**: tt: nhãn 'Đợt N'. |
| `brand` | `thuong_hieu` | text | có |  |  | Brand snapshot ('ck' lines) |  |
| `room` | `phong` | text | có |  |  | Room(s) / location(s) in the project the product is for ('ck' lines) |  |
| `unit` | `dvt` | text | có |  |  | Unit of measure ('ck' lines) |  |
| `quantity` | `so_luong` | numeric | có | 0 | CHECK | Quantity ('ck' lines) |  |
| `original_unit_price` | `don_gia_goc` | numeric | có | 0 | CHECK | Unit price before the proposed discount |  |
| `rate_pct` | `ty_le_pct` | numeric | có | 0 |  | 'ck': proposed discount percent; 'tt': percent of the total paid in this instalment | **Đa nghĩa**: ck: % chiết khấu; tt: % đợt thanh toán. |
| `unit_price` | `don_gia` | numeric | có | 0 | CHECK | Unit price after the proposed discount |  |
| `amount` | `thanh_tien` | numeric | có | 0 | CHECK | 'ck': quantity * unit_price; 'tt': instalment amount | **Đa nghĩa** |
| `expected_payment_date` | `ngay_du_kien` | date | có |  |  | Expected payment date of the instalment ('tt' lines only) |  |
| `note` | `ghi_chu` | text | có |  |  | Note (instalment note for 'tt' lines) |  |
| `image_urls` | `hinh_anh` | text | có |  |  | Product image URL snapshot (first image only) |  |
| `company_id` | `cong_ty_id` | uuid | có |  | FK | Owning company (tenant) |  |

## `floorplan_libraries` (`mb_thu_vien`)

Thư viện nội thất nhập vào của module Mặt bằng - migration 0067. **Tenant-owned**, module `backend/internal/modules/floorplan`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK | Owning company (tenant) |  |
| `name` | `ten` | text | không |  | CHECK | Library name |  |
| `source_note` | `nguon` | text | không |  |  | Data source / usage rights |  |
| `is_enabled` | `dang_dung` | boolean | không |  |  | Offered in the palette |  |
| `item_count` | `so_mon` | integer | không |  | CHECK | = jsonb_array_length(items) |  |
| `items` | `mon` | jsonb | không |  | CHECK | Whole document `[{id, name, kind, group, L, D, H (m), sym (data URI or empty)}]` |  |
| `created_by` | `nguoi_tao` | uuid | có |  | FK | Account that created it |  |
| `created_at` | `ngay_tao` | timestamptz | không |  |  | Creation time |  |
| `updated_at` | `cap_nhat` | timestamptz | không |  |  | Last change time |  |

## `floorplan_samples` (`mb_mau`)

Mặt bằng mẫu đã gắn nhãn - migration 0067. **Tenant-owned**.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK | Owning company (tenant) |  |
| `name` | `ten` | text | không |  | CHECK | Sample name |  |
| `width_m` | `rong` | numeric(6,2) | có |  | CHECK | Lot width; null = not labelled |  |
| `depth_m` | `sau` | numeric(6,2) | có |  | CHECK | Lot depth; null = not labelled |  |
| `floor_count` | `so_tang` | smallint | có |  | CHECK | Floors; null = not labelled |  |
| `bedroom_count` | `so_phong_ngu` | smallint | có |  | CHECK | Bedrooms; null = not labelled |  |
| `facing` | `huong` | text | không |  | CHECK | Facing direction; empty = not labelled |  |
| `image_url` | `anh` | text | không |  |  | /files/floorplan/...; empty = placeholder |  |
| `created_by` | `nguoi_tao` | uuid | có |  | FK | Account that created it |  |
| `created_at` | `ngay_tao` | timestamptz | không |  |  | Creation time |  |
| `updated_at` | `cap_nhat` | timestamptz | không |  |  | Last change time |  |

## `paint_colors` (`mau_son`)

Bảng màu sơn theo hãng (vd Dulux) cho bộ chọn màu ở Bóc tách - migration 0075. **Tenant-owned**, module `backend/internal/modules/paintcolors`.
Nhập lại 1 hãng = xoá mọi dòng của hãng đó trong công ty rồi chèn lại (`POST /api/v1/paint-colors/import`). Một mã màu có thể có nhiều dòng
(cùng mã khác RGB; cùng mã + RGB khác hiệu ứng / tên). Duy nhất: `uq_paint_colors_company_id_brand_code_effect_name_hex`
= (`company_id`, `brand`, `code`, `coalesce(effect,'')`, `lower(coalesce(name,''))`, `coalesce(hex,'')`). Loại dữ liệu: A (gốc, từ file của hãng).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK | Owning company (tenant) | ON DELETE CASCADE |
| `brand` | `thuong_hieu` | text | không |  | CHECK | Paint brand (e.g. Dulux) | Khác rỗng |
| `code` | `ma_mau` | text | không |  | CHECK | Colour code of the brand (e.g. 00YY 41/475) | Không duy nhất |
| `effect` | `hieu_ung` | text | có |  |  | Finish / effect (Thường, LINEN, MARBLE, METALLIC SILVER, METALLIC GOLD) | null = nguồn không ghi |
| `name` | `ten_mau` | text | có |  |  | Colour name shown in the picker |  |
| `original_name` | `ten_goc` | text | có |  |  | Name as written in the source (may include the effect) |  |
| `r` / `g` / `b` | `r` / `g` / `b` | integer | có |  | CHECK | RGB 0-255 | null cả 3 + `hex` khi nguồn thiếu RGB |
| `hex` | `hex` | text | có |  | CHECK | 6 upper-case hex digits, no `#`, matches r/g/b | Loại C so với r/g/b, máy chủ kiểm khớp khi nhập |
| `c` / `m` / `y` / `k` | `c` / `m` / `y` / `k` | numeric | có |  | CHECK | CMYK 0-1 as given by the source | Không tính lại |
| `status` | `tinh_trang` | text | có |  |  | Data quality note from the source ("Mã trùng, RGB khác", "Thiếu RGB") | Chữ tự do, không CHECK |
| `created_at` | `ngay_tao` | timestamptz | không | now() |  | Import time |  |

## Cấu trúc JSON trong `project_data_entries.data_value`

Khoá hợp lệ do server kiểm (`projDataKeys` trong `backend/internal/modules/projects/model.go`). Mỗi lần ghi thay toàn bộ giá trị. Số dòng thực tế ngày 2026-10-12 trong ngoặc.

| Khoá | Phạm vi | Kiểu | Cấu trúc | Quan hệ ngầm |
|---|---|---|---|---|
| `phanTho` (5) | dự án | mảng | Mục `{t, mode, loai, note, up, items[]}`; item theo mode: `{n, dvt, kl, dg, gc, dgnt}` / `{n, dvt, dt, hs, gc}` / `{n, dvt, gc}` | Bản sao công tác, KHÔNG có id; khớp lại thư viện bằng tên |
| `ptVat` (6) | dự án | số | % VAT phần thô | Trùng `projects.vat_pct` (đồng bộ 2 chiều) |
| `area` (0) | dự án | object | 9 khoá cố định, mỗi khoá `{count, dai, rong}` | Nguồn của `projects.total_area / quoted_area` khi bấm áp dụng |
| `bgCfg` (2) | dự án | object | `ck, ckKieu, ngay, hieuLuc, dot[[text,pct]], ghiChu, tay{stt:1}, an{stt:1}, mau, noiBo` | `tay`, `an` tham chiếu `cost_estimate_lines.item_no`; `dot` là lịch thanh toán |
| `bgHist` (5) | dự án | mảng (tối đa 20) | Phiên bản báo giá `{ver, ma, at, by, lyDo, tong, sub, n, key, snap}`; `snap` chứa bản sao dòng, tờ bìa, phần thô | Lịch sử phiên bản; 1 giá trị tới ~200 KB |
| `cpCfg` (2) | dự án | object | `{minBien, bienMT}` | Không |
| `mhPay` (1) | dự án | object | Khoá = TÊN nhà cung cấp, giá trị = mảng đợt `{pct, tien, ngay, gc, tay?}` | Lịch thanh toán theo NCC (khoá là chuỗi tự do) |
| `btFmt` (2) | dự án | object | `{<rowKey>: {<cột>: {b,i,u,wrap,c,bg,al}}}` | `rowKey` = `quotation_lines.id` hoặc vị trí `pt:<mục>:<dòng>` |
| `ptInfo` (0) | CÔNG TY (`__cty:<id>`) | object | Khoá = tên công tác viết thường; `{model, anh, ts, gc, pv, tl}` | Chồng lấn với cột của `work_items` |
| `bgOrg` (0) | CÔNG TY | object | `{ten, logo, diaChi, sdt, email, web, xuong}` | Hồ sơ công ty in trên báo giá |

`users.ui_preferences`: khoá cho phép `tkCols, cpCols, daCols, spCols, tkPresets, tkQuick, tkOrder, tkLastCols, bgBiaMau, ptCols, ptPresets, ptOrder, rfqCols` (`rfqCols` = cột gửi nhà cung cấp chọn lần trước, N73) (`prefKeys` trong `backend/internal/modules/auth/model.go`); dữ liệu thực ngày 2026-10-12 có thêm khoá cũ `tkColSets`.

## `sales_bid_registrations` (`kd_dang_ky_thau`)

Nhà thầu đăng ký dự án mời thầu trên bid.vuathau.com.vn (Vua Thầu) - migration 0062 (2026-12-02), module `backend/internal/modules/sales` (`service_bid.go`). **Bảng con** của `sales_leads` (không có `company_id`; db-map `tenant` qua `lead_id`, có trong `TenantTables`). Vua Thầu ghi về qua `POST /api/v1/public/bids/:id/registrations` (header `X-Bid-Key` = `BID_SYNC_KEY`; service ghi trong ngữ cảnh công ty Dezon nên tầng dữ liệu chặn khách công ty khác), thẻ Mời thầu của trang khách hàng đọc qua `GET /api/v1/sales/leads/:id/bid-registrations`. Chỉ thêm, không sửa / xoá qua API; xoá theo khách (cascade).

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key. |  |
| `lead_id` | `khach_hang_id` | bigint | không |  | FK CASCADE | Lead (bid invitation) the contractor registered for; rows are deleted with it. | Index `idx_sales_bid_registrations_lead_id_created_at` (danh sách của 1 khách, mới nhất trước). |
| `contractor_name` | `ten_nha_thau` | text | không |  | CHECK 2-200 ký tự | Contractor (company or person) name as typed on the public site. | A |
| `phone` | `sdt` | text | không |  | CHECK `^[0-9]{9,12}$` | Contact phone, digits only (spaces, dots and "+" removed by the service). | A |
| `ref` | `ma_tham_chieu` | text | không | '' | CHECK <= 100 ký tự | Reference of the registration on the public site (its own id / code); empty = none. | A, tham chiếu mềm sang hệ thống Vua Thầu. |
| `source` | `nguon` | text | không | '' | CHECK <= 100 ký tự | Site that sent the registration, e.g. "Vua Thầu"; empty = unknown. | A |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | When the registration was received. |  |

## `marketing_tasks` (`mk_cong_viec`)

Việc Head Marketing giao cho thành viên (trang /marketing, tab Nhiệm vụ). Có `company_id`, thuộc `TenantTables`. Xoá mềm: `deleted_at` có giá trị thì app không đọc nữa, chỉ hoàn tác được trong 30 giây. Migration 0110, cột đăng bài 0112, cột xoá 0114, cột hoàn thành 0116, module `backend/internal/modules/marketing`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (identity). |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Owning company (tenant); set from the login session, never from the client. |  |
| `title` | `tieu_de` | text | không |  | CHECK | Task title (1-300 characters). |  |
| `page_key` | `trang` | text | không |  | CHECK | Key of the fanpage the content is for; the list of pages is kept by the server (module marketing). |  |
| `type_key` | `loai` | text | không |  | CHECK | Key of the content type (post, video, long); the list is kept by the server (module marketing). |  |
| `status` | `trang_thai` | text | không | 'todo' | CHECK | todo / doing / review (waiting for approval) / fix (returned) / approved / posted. |  |
| `deadline` | `han` | date | không |  |  | Date the product must be submitted for approval. |  |
| `publish_date` | `ngay_dang` | date | có |  |  | Planned publishing date; NULL when not planned. |  |
| `publish_time` | `gio_dang` | text | không | '' |  | Planned publishing time as HH:MM; '' when not planned. Requires publish_date. |  |
| `description` | `mo_ta` | text | không | '' | CHECK | Brief ('' when empty, at most 5000 characters). |  |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | users.id of the lead who created the task; NULL when the account was deleted. |  |
| `created_by_name` | `ten_nguoi_tao` | text | không | '' |  | Display name snapshot of the creator. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | Creation time. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change time; used as the version for optimistic concurrency. |  |
| `post_url` | `link_bai` | text | không | '' | CHECK | Link of the published post (http/https, at most 2000 characters); '' until status is posted. |  |
| `posted_by` | `nguoi_dang` | uuid | có |  | FK SET NULL | users.id of the person who marked the task as posted; NULL when not posted or the account was deleted. |  |
| `posted_by_name` | `ten_nguoi_dang` | text | không | '' |  | Display name snapshot of the person who marked the task as posted. |  |
| `posted_at` | `dang_luc` | timestamp with time zone | có |  |  | When the task was marked as posted (server time). |  |
| `deleted_at` | `xoa_luc` | timestamp with time zone | có |  |  | When a lead deleted the task; NULL = live. Deleted tasks are hidden everywhere and kept for undo. |  |
| `deleted_by` | `nguoi_xoa` | uuid | có |  | FK SET NULL | users.id of the person who deleted the task; NULL when live or when the account was deleted. |  |
| `completed_at` | `hoan_thanh_luc` | timestamp with time zone | có |  | CHECK | Completion time used by performance figures: when the latest version was submitted, or when a lead moved a task without submissions to approved / posted. Set only while status is approved or posted. |  |
| `source_ref` | `ma_nguon` | text | có |  | CHECK, UNIQUE cùng company_id | Id of the task in the system it was imported from (lark:<id>), NULL for tasks created in the app. Only imported tasks may be posted without a link (migration 0119). |  |

## `marketing_task_members` (`mk_cong_viec_nguoi`)

Người làm và người viết content của việc. **Bảng con** của `marketing_tasks` (không có `company_id`; db-map `tenant` qua `task_id`, có trong `TenantTables`), xoá theo việc. Migration 0110, module `backend/internal/modules/marketing`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (identity). |  |
| `task_id` | `cong_viec_id` | bigint | không |  | FK CASCADE | Parent task (marketing_tasks.id); deleting the task deletes its members. |  |
| `user_id` | `tai_khoan_id` | uuid | có |  | FK SET NULL, CHECK không cùng staff_id | Assigned account (users.id); NULL for people without an account (see staff_id) or when the account was deleted. |  |
| `staff_id` | `nhan_su_id` | bigint | có |  | FK SET NULL, CHECK không cùng user_id | Staff row (marketing_staff.id) of a person without an account; NULL for accounts and for old rows whose name matched nobody. | Migration 0123 |
| `user_name` | `ten` | text | không |  | CHECK | Display name snapshot at assignment time, kept after the account is deleted. |  |
| `member_role` | `vai_tro` | text | không |  | CHECK | doer = does the task / content = writes the caption (at most one per task). The same account may have both. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | When the person was assigned. |  |

## `marketing_task_sessions` (`mk_phien_lam`)

Một lượt bấm giờ (Bắt đầu đến Tạm dừng). Mỗi tài khoản tối đa 1 lượt đang chạy. **Bảng con** của `marketing_tasks` (không có `company_id`; db-map `tenant` qua `task_id`, có trong `TenantTables`), xoá theo việc. Migration 0111, module `backend/internal/modules/marketing`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (identity). |  |
| `task_id` | `cong_viec_id` | bigint | không |  | FK CASCADE | Parent task (marketing_tasks.id); deleting the task deletes its sessions. |  |
| `user_id` | `tai_khoan_id` | uuid | có |  | FK SET NULL | Account that worked (users.id); NULL when the account was deleted. |  |
| `user_name` | `ten` | text | không |  | CHECK | Display name snapshot when the session started, kept after the account is deleted. |  |
| `started_at` | `bat_dau` | timestamp with time zone | không |  |  | When the person pressed start (server time). |  |
| `ended_at` | `ket_thuc` | timestamp with time zone | có |  |  | When the session ended (pause, another task started, or the task was submitted); NULL while running. |  |

## `marketing_task_submissions` (`mk_ban_nop`)

Một bản sản phẩm nộp duyệt và kết quả duyệt của bản đó. `attachments` là mảng `[{kind: "file" / "link", name, url, size}]`. **Bảng con** của `marketing_tasks` (không có `company_id`; db-map `tenant` qua `task_id`, có trong `TenantTables`), xoá theo việc. Migration 0111, cột duyệt 0112, module `backend/internal/modules/marketing`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (identity). |  |
| `task_id` | `cong_viec_id` | bigint | không |  | FK CASCADE | Parent task (marketing_tasks.id); deleting the task deletes its submissions. |  |
| `version_no` | `ban` | integer | không |  | CHECK | Version within the task: 1, 2, 3... |  |
| `caption` | `noi_dung` | text | không | '' | CHECK | Post text ('' when none, at most 10000 characters). |  |
| `note` | `ghi_chu` | text | không | '' | CHECK | Note for the lead ('' when none, at most 1000 characters). |  |
| `attachments` | `tep` | jsonb | không | '[]' | CHECK | Array read and written as a whole: [{kind: file / link, name, url, size (bytes or null)}], at most 20 items. |  |
| `submitted_by` | `nguoi_nop` | uuid | có |  | FK SET NULL | users.id of the person who submitted; NULL when the account was deleted. |  |
| `submitted_by_name` | `ten_nguoi_nop` | text | không |  | CHECK | Display name snapshot of the person who submitted. |  |
| `submitted_at` | `ngay_nop` | timestamp with time zone | không |  |  | When the version was submitted (server time). |  |
| `decision` | `ket_qua` | text | có |  | CHECK | Review result of this version: approved / returned; NULL while not reviewed. |  |
| `stars` | `sao` | smallint | có |  |  | Rating 1-5 given on approval; NULL otherwise. |  |
| `return_reason` | `ly_do_tra` | text | không | '' | CHECK | What must be fixed (1-1000 characters) when returned; '' otherwise. |  |
| `reviewed_by` | `nguoi_duyet` | uuid | có |  | FK SET NULL | users.id of the lead who reviewed; NULL when not reviewed or the account was deleted. |  |
| `reviewed_by_name` | `ten_nguoi_duyet` | text | không | '' |  | Display name snapshot of the reviewer; '' while not reviewed. |  |
| `reviewed_at` | `ngay_duyet` | timestamp with time zone | có |  |  | When the version was approved or returned (server time). |  |

## `marketing_task_comments` (`mk_trao_doi`)

Trao đổi trong việc, chỉ thêm. `mention_labels` là mảng chuỗi, các đoạn "@tên" đã gọi trúng, chỉ dùng để tô đậm. **Bảng con** của `marketing_tasks` (không có `company_id`; db-map `tenant` qua `task_id`, có trong `TenantTables`), xoá theo việc. Migration 0113, module `backend/internal/modules/marketing`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (identity), also the display order. |  |
| `task_id` | `cong_viec_id` | bigint | không |  | FK CASCADE | Parent task (marketing_tasks.id); deleting the task deletes its comments. |  |
| `author_id` | `nguoi_gui` | uuid | có |  | FK SET NULL | Account that wrote the message (users.id); NULL when the account was deleted. |  |
| `author_name` | `ten_nguoi_gui` | text | không |  | CHECK | Display name snapshot of the author, kept after the account is deleted. |  |
| `body` | `noi_dung` | text | không |  | CHECK | Plain text message, 1 to 2000 characters, line breaks kept. |  |
| `mention_labels` | `goi_ten` | jsonb | không | '[]' | CHECK | Array read and written as a whole: the @name fragments of body that matched an account, used for highlighting only. |  |
| `created_at` | `ngay_gui` | timestamp with time zone | không |  |  | When the message was sent (server time). |  |

## `marketing_task_costs` (`mk_phat_sinh`)

Chi phí phát sinh trong việc, mỗi khoản một dòng, không sửa (nhập sai thì xoá rồi thêm lại). **Bảng con** của `marketing_tasks` (không có `company_id`; db-map `tenant` qua `task_id`, có trong `TenantTables`), xoá theo việc. Migration 0124, module `backend/internal/modules/marketing`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (identity), also the display order. |  |
| `task_id` | `cong_viec_id` | bigint | không |  | FK CASCADE | Parent task (marketing_tasks.id); hard-deleting the task deletes its costs. |  |
| `cost_label` | `khoan` | text | không |  | CHECK | Vietnamese name of the cost, one of the fixed list costLabels in the marketing module. |  |
| `amount` | `so_tien` | numeric(12,0) | không |  | CHECK | VND, whole number, 1 to 10 billion. |  |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | Account that added the cost (users.id); NULL when the account was deleted. |  |
| `created_by_name` | `ten_nguoi_tao` | text | không |  | CHECK | Display name snapshot of the person who added it, kept after the account is deleted. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không |  |  | When the cost was added (server time). |  |

## `marketing_task_events` (`mk_lich_su`)

Lịch sử hoạt động của việc, chỉ thêm, ghi cùng transaction với thao tác. Câu tiếng Việt lưu sẵn, không chứa tên người thao tác. **Bảng con** của `marketing_tasks` (không có `company_id`; db-map `tenant` qua `task_id`, có trong `TenantTables`), xoá theo việc. Migration 0114, module `backend/internal/modules/marketing`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (identity), also the time order. |  |
| `task_id` | `cong_viec_id` | bigint | không |  | FK CASCADE | Parent task (marketing_tasks.id); hard-deleting the task deletes its history. |  |
| `actor_id` | `nguoi` | uuid | có |  | FK SET NULL | Account that did the action (users.id); NULL when the account was deleted. |  |
| `actor_name` | `ten_nguoi` | text | không |  | CHECK | Display name snapshot of the actor, kept after the account is deleted. |  |
| `summary` | `noi_dung` | text | không |  | CHECK | Vietnamese sentence written at the time of the action, with old and new values, without the actor name. |  |
| `created_at` | `ngay` | timestamp with time zone | không |  |  | When the action happened (server time). |  |

## `marketing_pages` (`mk_trang`)

Page của từng công ty; `marketing_tasks.page_key` trỏ tới `page_key` cùng công ty (không có khoá ngoại). Có `company_id`, thuộc `TenantTables`. Công ty mới bắt đầu trống. Migration 0114, module `backend/internal/modules/marketing`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (identity), also the display order. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Owner company (companies.id). |  |
| `page_key` | `khoa` | text | không |  | CHECK | Stable key stored in marketing_tasks.page_key; never changes. |  |
| `page_name` | `ten` | text | không |  | CHECK | Display name, unique per company ignoring case, at most 60 characters. |  |
| `team_key` | `nhom` | text | không |  | CHECK | Team that runs the page: BRANDS or THAU. |  |
| `page_code` | `ma` | text | không |  | CHECK | Short code used in task titles, e.g. D.F. |  |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | users.id of the person who added the page; NULL for seeded rows or when the account was deleted. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | When the page was added. |  |

## `marketing_task_types` (`mk_loai_viec`)

Loại việc công ty tự thêm; ba loại có sẵn `post`, `video`, `long` nằm trong code. Có `company_id`, thuộc `TenantTables`. Migration 0114, module `backend/internal/modules/marketing`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (identity), also the display order. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Owner company (companies.id). |  |
| `type_key` | `khoa` | text | không |  | CHECK | Stable key stored in marketing_tasks.type_key; never changes. |  |
| `type_name` | `ten` | text | không |  | CHECK | Display name, unique per company ignoring case, at most 60 characters. |  |
| `points` | `diem` | integer | không |  | CHECK | Conversion points of one task of this type, 0 to 1000. |  |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | users.id of the person who added the type; NULL when the account was deleted. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | When the type was added. |  |

## `marketing_staff` (`mk_nhan_su`)

Nhân sự phòng Marketing đã xếp vị trí, team, trạng thái; tài khoản chưa xếp thì không có dòng. Có `company_id`, thuộc `TenantTables`. Migration 0115, module `backend/internal/modules/marketing`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (identity), also the display order of people without an account. |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Owner company (companies.id). |  |
| `user_id` | `tai_khoan_id` | uuid | có |  | FK SET NULL, UNIQUE cùng company_id | Account of the person (users.id); NULL for people without an account or when the account was deleted. |  |
| `staff_name` | `ten` | text | không |  | CHECK | Full name; for accounts it is a snapshot, the current name comes from users. | Dữ liệu cá nhân |
| `position_key` | `vi_tri` | text | có |  | CHECK | Position key defined in code (content, media, ads, ctv, head...); NULL = not assigned yet. |  |
| `team_key` | `nhom` | text | có |  | CHECK | BRANDS, THAU, ALL (both teams) or ADS (only and always for position ads); NULL = not assigned yet. |  |
| `status` | `trang_thai` | text | không | 'work' | CHECK | work, trial or left. Does not lock the account. |  |
| `trial_end_date` | `het_thu_viec` | date | có |  | CHECK | Expected end of the trial period; only when status = trial, may be NULL. |  |
| `left_date` | `ngay_nghi` | date | có |  | CHECK | First day the person no longer works; required when status = left. |  |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | users.id of the person who added the row; NULL when the account was deleted. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | When the row was added. |  |
| `updated_by` | `nguoi_sua` | uuid | có |  | FK SET NULL | users.id of the last editor; NULL when the account was deleted. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change, compared on save to detect concurrent edits. |  |

## `marketing_salaries` (`mk_luong`)

Lương, giá job của nhân sự Marketing, mỗi lần đổi thêm một dòng (không sửa dòng cũ). Bảng con: công ty lấy qua `marketing_staff`, thuộc `TenantTables`. Migration 0120, module `backend/internal/modules/marketing`. Chỉ trả cho quản trị công ty và super.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (identity), also the order of changes of the same month. |  |
| `staff_id` | `nhan_su_id` | bigint | không |  | FK CASCADE | Staff row (marketing_staff.id). |  |
| `effective_month` | `thang` | date | không |  | CHECK ngày 1 | First day of the month the amount starts to apply. |  |
| `pay_kind` | `loai` | text | không |  | CHECK | month = monthly salary, job = price per job (position ctv). |  |
| `amount` | `so_tien` | numeric(12,0) | có |  | CHECK 0..1e10 | VND, whole number; 0 = no pay; NULL = not entered. | Nhạy cảm (lương) |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | users.id of the person who made the change; NULL when the account was deleted. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | When the change was made. |  |

## `marketing_items` (`mk_vat_dung`)

Thiết bị, phần mềm của phòng Marketing. Có `company_id`, thuộc `TenantTables`. Migration 0121, module `backend/internal/modules/marketing`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (identity). |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE | Owner company (companies.id). |  |
| `item_kind` | `loai` | text | không |  | CHECK | equipment (depreciated) or software (subscription). |  |
| `removed_month` | `bo_tu_thang` | date | có |  | CHECK ngày 1 | First day of the month (Vietnam time) from which the item no longer counts; NULL = still in use. |  |
| `created_by` | `nguoi_tao` | uuid | có |  | FK SET NULL | users.id of the creator; NULL when the account was deleted. |  |
| `created_at` | `ngay_tao` | timestamp with time zone | không | now() |  | When the item was added. |  |
| `updated_by` | `nguoi_sua` | uuid | có |  | FK SET NULL | users.id of the last editor; NULL when the account was deleted. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change of the item or any of its versions; used to detect concurrent edits. |  |

## `marketing_item_versions` (`mk_vat_dung_thang`)

Thông tin thiết bị, phần mềm theo tháng: mỗi mục một dòng cho mỗi tháng có đổi, áp dụng tới dòng kế tiếp. Bảng con: công ty lấy qua `marketing_items`, thuộc `TenantTables`. Migration 0121, module `backend/internal/modules/marketing`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (identity). |  |
| `item_id` | `vat_dung_id` | bigint | không |  | FK CASCADE, UNIQUE cùng effective_month | Parent item (marketing_items.id); company = company of that item. |  |
| `effective_month` | `thang` | date | không |  | CHECK ngày 1 | First day of the month (Vietnam time) these details start to apply. |  |
| `item_name` | `ten` | text | không |  | CHECK | Display name, 1 to 100 characters. |  |
| `price` | `gia` | numeric(12,0) | không |  | CHECK 1..1e10 | VND, whole number: unit price of equipment, or price of one billing cycle of software. |  |
| `quantity` | `so_luong` | integer | có |  | CHECK | Equipment only: number of units. |  |
| `depreciation_years` | `so_nam` | numeric(3,1) | có |  | CHECK | Equipment only: years of straight-line depreciation, multiples of 0.5. |  |
| `is_used_in_shoot` | `dung_quay` | boolean | có |  | CHECK | Equipment only: used in shooting sessions. |  |
| `billing_cycle` | `chu_ky` | text | có |  | CHECK | Software only: month or year. |  |

## `marketing_standard_hours` (`mk_gio_chuan`)

Giờ chuẩn của mỗi loại việc Marketing, dùng chung mọi tháng; chưa có dòng thì dùng số mặc định trong code. Có `company_id`, thuộc `TenantTables`. Migration 0121, module `backend/internal/modules/marketing`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (identity). |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE, UNIQUE cùng type_key | Owner company (companies.id). |  |
| `type_key` | `loai_viec` | text | không |  | CHECK | post, video, long or quay (shooting session). |  |
| `standard_hours` | `so_gio` | numeric(5,1) | không |  | CHECK | 0 to 1000, multiples of 0.5. |  |
| `updated_by` | `nguoi_sua` | uuid | có |  | FK SET NULL | users.id of the last editor; NULL when the account was deleted. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change. |  |

## `marketing_ads_kpis` (`mk_kpi_ads`)

KPI, page phụ trách của nhân sự chạy ads Marketing: mỗi người một dòng cho mỗi tháng có đổi, áp dụng tới dòng kế tiếp. Bảng con: công ty lấy qua `marketing_staff`, thuộc `TenantTables`. Migration 0122, module `backend/internal/modules/marketing`. Chỉ trả cho quản trị công ty và super.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (identity). |  |
| `staff_id` | `nhan_su_id` | bigint | không |  | FK CASCADE, UNIQUE cùng effective_month | Staff row (marketing_staff.id); company = company of that row. |  |
| `effective_month` | `thang` | date | không |  | CHECK ngày 1 | First day of the month (Vietnam time) the values start to apply. |  |
| `min_leads` | `lead_toi_thieu` | integer | không |  | CHECK | Leads of the month needed to receive the base salary. |  |
| `target_leads` | `lead_moc` | integer | không |  | CHECK | Leads of the month needed to receive the bonus. |  |
| `target_bonus` | `thuong_moc` | numeric(12,0) | không |  | CHECK | VND, bonus when target_leads is reached. | Nhạy cảm (thưởng) |
| `progressive_from` | `luy_tien_tu` | integer | không |  | CHECK | Leads above this number (x) add linear_rate * x + quadratic_rate * x^2. |  |
| `linear_rate` | `he_so_1` | numeric(12,0) | không |  | CHECK | VND per lead. | Nhạy cảm (thưởng) |
| `quadratic_rate` | `he_so_2` | numeric(12,0) | không |  | CHECK | VND per squared lead. | Nhạy cảm (thưởng) |
| `page_keys` | `trang` | jsonb | không | '[]'::jsonb | CHECK mảng | Array of page keys (soft reference to marketing_pages.page_key of the same company) whose leads count for this person. |  |
| `updated_by` | `nguoi_sua` | uuid | có |  | FK SET NULL | users.id of the last editor; NULL when the account was deleted. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change. |  |

## `marketing_targets` (`mk_chi_tieu`)

KPI tháng theo page, KPI buổi quay theo team và điểm quy đổi của phòng Marketing: mỗi ô một dòng cho mỗi tháng có đổi, áp dụng cho tới dòng kế tiếp; trước dòng đầu tiên dùng số mặc định trong code. Có `company_id`, thuộc `TenantTables`. Migration 0117, module `backend/internal/modules/marketing`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (identity). |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE, UNIQUE cùng target_kind, subject_key, type_key, effective_month | Owner company (companies.id). |  |
| `target_kind` | `loai` | text | không |  | CHECK | page_kpi, team_shoot or points. |  |
| `subject_key` | `doi_tuong` | text | không | '' | CHECK | Page key or team key; empty for points. | Tham chiếu mềm tới `marketing_pages.page_key` |
| `type_key` | `loai_viec` | text | không | '' | CHECK | Built-in task type: post, video, long; empty for team_shoot. |  |
| `effective_month` | `thang` | date | không |  | CHECK | First day of the month (Vietnam time) the value starts to apply. |  |
| `target_value` | `gia_tri` | numeric(5,1) | không |  | CHECK | 0 to 1000. KPI is a whole number, 0 = no KPI; points are multiples of 0.5. |  |
| `updated_by` | `nguoi_sua` | uuid | có |  | FK SET NULL | users.id of the last editor; NULL when the account was deleted. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change. |  |


## `marketing_team_writers` (`mk_content_nhom`)

Người viết content của mỗi team Marketing, mỗi công ty mỗi team tối đa một dòng; việc tạo sau khi chọn tự gắn người này. Có `company_id`, thuộc `TenantTables`. Migration 0118, module `backend/internal/modules/marketing`.

| Cột | Tên trong code | Kiểu | NULL | Mặc định | Ràng buộc | Ý nghĩa | Phân loại / ghi chú |
|---|---|---|---|---|---|---|---|
| `id` | `id` | bigint | không |  | PK | Primary key (identity). |  |
| `company_id` | `cong_ty_id` | uuid | không |  | FK CASCADE, UNIQUE cùng team_key | Owner company (companies.id). |  |
| `team_key` | `nhom` | text | không |  | CHECK | BRANDS or THAU, the team of a page. |  |
| `user_id` | `tai_khoan_id` | uuid | không |  | FK CASCADE | users.id of the content writer; the row is removed with the account. |  |
| `updated_by` | `nguoi_sua` | uuid | có |  | FK SET NULL | users.id of the last editor; NULL when the account was deleted. |  |
| `updated_at` | `cap_nhat` | timestamp with time zone | không | now() |  | Last change. |  |
