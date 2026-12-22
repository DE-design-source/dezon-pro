# Database

PostgreSQL, kết nối bằng `DATABASE_URL`. Tầng truy cập là `internal/platform/database` (`Select` / `Insert` / `Update` / `Remove` với chuỗi lọc kiểu PostgREST).

## Tên tiếng Việt trong code, tên tiếng Anh trong database

Code gọi bảng / cột bằng tên tiếng Việt không dấu (`du_an`, `ma_da`, `db_san_pham`...). Database dùng tên tiếng Anh
(`projects`, `project_code`, `products`...). File `internal/platform/database/db-map.json` (bản DUY NHẤT,
nhúng vào binary bằng `go:embed`) là bảng đối chiếu hai chiều: tầng dữ liệu dịch tên khi gửi truy vấn và dịch ngược khi trả kết quả.

Thêm bảng / cột thì sửa thẳng `internal/platform/database/db-map.json`, cùng lúc với migration.

Mỗi mục trong db-map.json:

| Khoá | Ý nghĩa |
|---|---|
| `table` | bảng thật |
| `columns` | cột Việt -> cột Anh (cột không khai báo dùng nguyên tên) |
| `view` + `parts` | bảng tách: đọc qua view nối sẵn, ghi thì tách cột về bảng lõi và các bảng vệ tinh 1-1 (`db_san_pham` = `products` + `product_*_specs`, đọc qua `product_catalog`) |
| `tenant` | bảng con không có `company_id`: `cong_ty_id` là cột ảo tra theo dòng cha (`via` -> `parent`.`key`) |

Danh mục bảng / cột thật được nạp từ `information_schema` ở truy vấn đầu tiên và nạp lại khi gặp bảng / cột lạ
(vừa chạy migration lúc server đang chạy).

## Ngữ cảnh công ty (multi-tenant)

Các bảng trong `database.TenantTables` tự được lọc theo công ty của người đăng nhập (`tenant.TenantID(ctx)`):

`du_an, db_bao_gia, khai_toan, db_san_pham, db_san_pham_history, don_mua_hang, chi_tiet_mua_hang, notifications,
delete_requests, audit_log, users, sp_combo, sp_yeu_thich, cong_tac, de_xuat, chi_tiet_de_xuat_ck, chi_tiet_de_xuat_tt,
cong_tac_history, du_an_data, cai_dat_cong_ty`

- Không có ngữ cảnh (đang login, job nền): không lọc.
- Tài khoản thuộc một công ty; từ migration 0088 `users.company_id` lại cho phép rỗng (tài khoản "Chưa thuộc công ty" do super kéo ra
  hoặc tạo chưa gán, 0086 từng đặt NOT NULL). Tài khoản không phải super chưa thuộc công ty vẫn không đăng nhập được. Super chưa chọn
  "Xem như" thì lọc theo công ty của mình, chọn "Xem như" (header `x-view-company`) thì lọc theo công ty đó.
- Ngữ cảnh không phải super mà không có công ty: lỗi `Tài khoản chưa gắn với công ty nào`.
- Vai trò tự tạo (`phan_quyen_vai_tro` -> `access_roles`, migration 0088) dùng chung mọi công ty: KHÔNG có `cong_ty_id`, không nằm trong
  `TenantTables`; module access đọc / ghi với `NoScope: true` (chỉ super). Tài khoản gắn vai trò qua `users.vai_tro_id`
  (`custom_role_id`, khoá ngoại ON DELETE RESTRICT, index `idx_users_custom_role_id`). Từ 0094 vai trò có `loai_cong_ty`
  (`company_types`, text[] not null mặc định `{}`, tối đa 50): `{}` = mọi loại công ty; có phần tử thì chỉ gắn được tài khoản ở công ty có
  `companies.company_type` thuộc mảng (kiểm khi gắn, không gỡ khi đổi sau).
- Tài khoản Dev của Dezon Pro: `users.la_dev` (`is_dev`, migration 0096, ràng buộc `ck_users_is_dev`: chỉ đi với `role = 'super'`). Phiên nạp
  cờ vào `actor.Actor.Dev` (auth `SessionUser`); module users chặn Dev đụng tài khoản super không có cờ (`service_dev.go`).
- Công ty chính (kho sản phẩm chung, mời thầu công khai, báo cáo Lark, phạm vi nhà cung cấp) nhận theo cờ `cong_ty.la_cong_ty_chinh`
  (`companies.is_main`, migration 0087, unique index một phần `uq_companies_is_main`: tối đa 1 công ty), KHÔNG theo mã `dezon`:
  `Select(ctx, "cong_ty", SelectOpt{Select: "id", Filter: "la_cong_ty_chinh=is.true", Limit: 1, NoScope: true})`. Vì vậy super sửa được
  mã của mọi công ty, kể cả công ty chính. Không có công ty chính thì các tính năng đó tắt / rỗng.
- Chia sẻ dữ liệu của công ty chính (`chia_se_dezon` -> `dezon_shares`, migration 0095, có trong `TenantTables`, `cong_ty_id` = công ty NHẬN,
  tối đa 1 dòng / công ty): super đặt công ty khác được XEM dự án nào của công ty chính (`che_do_du_an` `none` | `all` | `selected` +
  `ma_du_an` text[]), phần nào (`phan_du_an` jsonb `{gia, von, khach, boc, anh, taiLieu}`) và mức của từng thương hiệu kho chung
  (`muc_mac_dinh` + `muc_thuong_hieu`: `hidden` | `view` | `price`), nơi hiện sản phẩm kho chung (`noi_sp` -> `catalog_places`, migration 0098,
  jsonb `{sanpham, boc}`: tab Danh sách sản phẩm, danh mục Bóc tách; khoá thiếu = true; tắt cả hai = materials coi dòng kho chung như `hidden`;
  database chưa migrate 0098: access đọc không kèm cột, coi như mọi nơi hiện), mức thương hiệu theo nơi (`muc_noi` -> `place_brand_levels`,
  migration 0099, jsonb `{"ncc" | "sanpham" | "boc": {default, levels}}`: tab Nhà cung cấp, Danh sách sản phẩm, Bóc tách; nơi thiếu = theo
  `muc_mac_dinh` / `muc_thuong_hieu`; database chưa migrate 0099: access đọc không kèm cột, coi như chưa đặt),
  dự án Dezon có hiện ở Bảng điều khiển không (`hien_bang_dk` -> `is_on_dashboard`, migration 0101, mặc định false = chỉ ở Danh sách dự án),
  `nha_cung_cap_rieng` (-> `own_suppliers`, migration 0102) KHÔNG còn dùng từ 0104 (server không đọc, không ghi; cột bỏ ở lần phát hành sau):
  chỉ định nhà cung cấp nay theo tài khoản, xem mục dưới. Dòng có `phan_du_an` = `{}` (0102 từng tạo chỉ để giữ danh sách) được coi như chưa có
  dòng. Chỉ xem: công ty nhận không ghi dữ liệu công ty chính. Module access
  đọc / ghi với `NoScope` + điều kiện công ty ghi rõ; module khác đọc qua `contracts.DezonShareReader.ShareOf(ctx)` (công ty hiện hành
  `tenant.TenantID(ctx)`, gọi TRƯỚC khi đổi công ty trong ctx). Không có dòng = không thấy dự án, thương hiệu `price`, sản phẩm Dezon hiện ở mọi nơi (như trước 0095).
- Nhà cung cấp chỉ định cho tài khoản (`chi_dinh_ncc` -> `user_dezon_suppliers`, migration 0104, N62, có trong `TenantTables`; tối đa 1 dòng / tài khoản):
  `nha_cung_cap` text[] = tên nhà cung cấp ghi trên sản phẩm kho công ty chính mà tài khoản `nguoi_dung_id` của công ty nhà cung cấp `cong_ty_id` được
  xem: sản phẩm ghi các tên này luôn mức `price` ở mọi nơi, không qua trần của loại công ty; hàng cùng thương hiệu của nhà cung cấp khác không đổi, lọc
  sản phẩm bằng `DezonShare.ProductLevelOf`. Không có dòng = không được chỉ định. `ShareOf(ctx)` trả `OwnNcc` theo NGƯỜI trong ctx; hợp mọi tài khoản đang
  thuộc công ty khi super "xem như" công ty, Mod, hoặc ctx không có UID (job Lark). Chỉ có hiệu lực khi công ty là loại `ncc`; dòng có `cong_ty_id` khác
  công ty hiện tại của tài khoản bị bỏ qua. Ghi qua `contracts.SupplierAssigner`, `PUT dezon-share` không đụng tới. Bộ nhớ đệm trong tiến trình khoá theo
  công ty (danh mục 5 phút của materials) chỉ được giữ bản CHƯA áp `OwnNcc`.
- Duyệt lên kho Dezon (`duyet_dezon` -> `dezon_reviews`, migration 0100, có trong `TenantTables`, `cong_ty_id` = công ty TẠO sản phẩm / nhà cung cấp):
  sản phẩm và nhà cung cấp của công ty KHÔNG phải công ty chính chỉ super duyệt / từ chối (Cài đặt > QS PRO > Yêu cầu; `materials.SpApprovalRights`:
  admin / nhân viên công ty đó chỉ xem). Một dòng / (công ty, `loai` `sp` | `ncc`, `khoa`) (`uq_dezon_reviews_company_id_kind_ref_key`):
  `khoa` = id sản phẩm dạng chữ hoặc tên nhà cung cấp chuẩn hoá (như `nccTen` của projects), `ten` = tên hiển thị, `trang_thai` `pending` |
  `approved` | `rejected`, `ly_do` = lý do từ chối, `nguoi_gui`, `nguoi_duyet`, `ngay_duyet`, `ma_dezon` = bản chép ở công ty chính (id sản phẩm
  hoặc tên nhà cung cấp trong `cai_dat_cong_ty` nccInfo / nccLogo). Duyệt = CHÉP sang công ty chính (bản gốc giữ nguyên, `da_duyet` = true); lần duyệt
  sau cập nhật đúng bản chép theo `ma_dezon`; bỏ duyệt sản phẩm = gỡ bản chép. Công ty con sửa lại -> dòng về `pending`, xoá `ly_do`.
  Ghi vào công ty chính đổi tenant của ctx sang công ty chính (hoặc `NoScope` có điều kiện công ty ghi rõ).
  Loại `da` (migration 0103, N63): dự án xin lên Danh sách dự án, `khoa` = `ma_da`, `ten` = tên lúc gửi (hiển thị đọc tên đang có), `ma_dezon` luôn null.
  Duyệt KHÔNG chép: mọi công ty đọc thẳng dự án gốc, chỉ xem, đã cắt khách và giá (`projects/shared_peer.go`). Lệnh đọc dòng đã duyệt của mọi công ty và
  dự án gốc dùng `NoScope` + điều kiện tường minh (`loai=eq.da&trang_thai=eq.approved`, mã đã duyệt, chỉ cột được phép), nhớ trong request (`reqcache`); index
  `idx_dezon_reviews_ref_key` (một phần, đúng điều kiện đó). Xoá dự án xoá dòng duyệt cùng transaction; dòng mồ côi hoặc sai công ty sở hữu không mở được gì.
  Mỗi module chỉ đọc loại của mình: `sp` materials, `ncc` và `da` projects.
- `NoScope: true`: bỏ lọc cho lệnh gọi đó.
- INSERT tự gắn `cong_ty_id` cho dòng chưa có; bảng con thì kiểm tra dòng cha thuộc công ty (sai -> lỗi 409 / 23503, không chèn dòng nào).
- 9 bảng `chat_*` (migration 0018, Chat MVP) KHÔNG thuộc công ty và không nằm trong `TenantTables`: tài khoản chat theo số điện thoại HOẶC
  email (0019: `chat_users.email` unique chữ thường, `phone` thôi NOT NULL; `chat_otp_codes` ghi `phone` hoặc `email`, đúng một trong hai), dùng
  chung mọi công ty. Module chat không đi qua tầng này mà viết SQL thô qua `DB.Pool()` (ngoại lệ duy nhất, lý do ở `ARCHITECTURE.md` mục 10.4);
  9 mục `chat_*` trong `db-map.json` chỉ để danh mục tên, không khai `tenant`.

## Chuỗi lọc kiểu PostgREST

`cot=eq.x&cot2=in.(1,2)&or=(a.eq.1,b.is.null)`

Toán tử: `eq neq gt gte lt lte like ilike` (`*` là ký tự đại diện), `is.null|true|false`, `in.(...)`, tiền tố `not.`,
nhóm `and=(...)` / `or=(...)` / `not.and=(...)` lồng nhau được. Giá trị mã hoá bằng `encodeURIComponent` (`database.Eq`).
Sắp xếp: `cot.asc|desc[.nullsfirst|nullslast]`, nhiều cột cách nhau dấu phẩy; tầng dữ liệu tự thêm `id.asc` làm khoá phụ.
UPDATE / DELETE không có điều kiện lọc bị từ chối.

## Lỗi

Lỗi database giữ dạng của PostgREST vì nghiệp vụ nhận biết lỗi theo mã / chuỗi:

```
DB <GET|POST|PATCH|DELETE> <bảng> -> <status> {"code":"...","details":...,"hint":...,"message":"..."}
```

`database.CodeOf(err)` trả mã (`23505`, `42703`, `PGRST100`, `PGRST204`, `PGRST205`...), `database.StatusOf(err)` trả status
(23xxx -> 409, 42501 -> 401, 42P01 -> 404, còn lại 400).

## Kiểu dữ liệu trả về

Kết quả do Postgres dựng thành JSON (`json_agg`) rồi đọc về `[]*omap.Map`: số là `float64`, boolean là `bool`,
`timestamptz` là chuỗi `2026-10-13T04:45:22.349392+00:00` (phiên làm việc đặt `timezone=UTC`), `date` là `YYYY-MM-DD`,
`jsonb` là `*omap.Map` / `[]any`, `uuid` là chuỗi. Thứ tự khoá = thứ tự cột trong database (hoặc thứ tự trong `Select`).

Pool chạy ở chế độ simple protocol của pgx: tham số gửi dạng chữ để Postgres tự suy kiểu theo cột.

## Migration

- `backend/` KHÔNG giữ bản sao migration: `cmd/migrate` đọc thẳng `infra/db/migrations/NNNN_ten.sql` ở gốc repo (nguồn duy nhất).
  Bảng `schema_migrations` lưu file đã chạy kèm checksum: sửa một file đã chạy thì checksum báo lệch.
  Chưa có file `.down.sql`: các migration hiện tại chỉ quay lui được bằng bản sao lưu.
- `infra/db/schema.sql`: toàn bộ cấu trúc hiện tại, dùng để dựng database mới.

```
go run ./cmd/migrate --status      # liệt kê
go run ./cmd/migrate               # chạy các file chưa áp dụng (mỗi file 1 transaction)
go run ./cmd/migrate --baseline    # database dựng từ schema.sql: đánh dấu mọi file là đã áp dụng
go run ./cmd/migrate --url=postgresql://...   # không dùng DATABASE_URL trong .env
go run ./cmd/migrate --dir=duong/dan          # thư mục file SQL (mặc định "../infra/db/migrations", tính từ thư mục đang đứng; biến môi trường MIGRATIONS_DIR đổi mặc định, --dir thắng cả hai; image Docker đặt MIGRATIONS_DIR=/app/migrations)
```

Chạy từ `backend/`. Trong image Docker: `/app/qspro-migrate [--status|--baseline]` (thư mục làm việc `/app` đã có `migrations/`).
Không truyền `--url=` (hoặc truyền rỗng) thì công cụ đọc `.env` rồi `../.env` để lấy `DATABASE_URL`.

Thông báo lỗi thiếu cột / bảng (`HDMig` trong `internal/shared/errors`) là hằng đóng băng (golden kiểm), còn ghi lệnh cũ:
`Hãy chạy "npm run migrate" rồi khởi động lại server.` Lệnh đó không tồn tại; lệnh thật là
`go run ./cmd/migrate` (từ `backend/`) hoặc `/app/qspro-migrate` trong image Docker.

Migration của chat: `0020_chat_media.sql` (chat gửi ảnh / video / tệp / tin thoại: bảng `chat_media` + cột `chat_messages.media_id` /
`file_name`, `message_type` thêm `image` / `video` / `file` / `voice`), trước đó `0019_chat_email.sql` (chat đăng nhập / tìm bạn bằng email:
cột `email` của `chat_users` / `chat_otp_codes`) và `0018_chat.sql` (9 bảng `chat_*`). Database chưa chạy 0018 thì lúc nạp danh mục server ghi log
`Database thiếu bảng của: chat_... — có vẻ CHƯA chạy migration` (QS vẫn chạy, route chat lỗi 500); chưa chạy 0019 thì đăng nhập / tra bằng email
lỗi 500 (cột `email` chưa có); chưa chạy 0020 thì route `/chat/media/*` và tin có tệp lỗi 500 (bảng `chat_media` chưa có).
`qspro_gotest` / `qspro_chattest` phải migrate tới 0020 trước lượt `go test ./...` đầy đủ.

Thêm thay đổi cấu trúc: viết file mới `infra/db/migrations/NNNN_ten.sql` (không sửa file đã chạy), chạy `go run ./cmd/migrate`, sinh lại `infra/db/schema.sql`,
thêm tên vào `internal/platform/database/db-map.json` (bảng theo công ty: thêm vào `TenantTables` trong `postgres.go`); nếu thêm cột vào
`products` / `product_*_specs` thì tạo lại view `product_catalog` trong cùng migration.

## Database thử

Test tích hợp dùng database `qspro_gotest` trong container `qspro-postgres` (cổng 5434 trên máy), đặt lại từ file seed
`/tmp/qspro_seed.sql` trong container (bản sao bền: `infra/export/qspro_seed.sql`). Test Go có database phải chạy với `-p 1` vì mọi gói dùng chung `qspro_gotest`.
Chi tiết: mục Kiểm thử của `backend/README.md`.

## Golden của tầng dữ liệu

`tests/fixtures/db-diff-cases.json` có 110 ca (bảng thường, bảng thuộc công ty có / không lọc, bảng tách kể cả cột vệ tinh,
bảng con với `cong_ty_id` ảo, mọi toán tử lọc, sắp xếp + giới hạn, các ca lỗi). Kết quả mong đợi (đã che id và thời điểm sinh tự động)
nằm trong golden đóng băng `tests/fixtures/db-diff-golden.txt`; `TestDiffGolden` so tầng dữ liệu với golden đó. Cách chạy: mục 9 của
`ARCHITECTURE.md` (đường dẫn `DIFF_OUT` / `DIFF_GOLDEN` phải tuyệt đối; `TestDiffGolden` chỉ khớp trên database vừa đặt lại về seed).
