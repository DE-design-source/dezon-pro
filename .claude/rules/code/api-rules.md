# API & Database Rules

Chi tiết: [API.md](../../../backend/docs/API.md), [ARCHITECTURE.md](../../../backend/docs/ARCHITECTURE.md),
[database-rules.md](../../../docs/02-ky-thuat/database/database-rules.md). File này là bản rút gọn bắt buộc nhớ.

## API

- Tính năng mới là route REST "chỉ bản Go" dưới `/api/v1`: `reg.RegisterGoRoute(...)` **và** route gin cùng method + path, middleware khớp `Perm`
  (Login → `RequireLogin`, Admin → `RequireAdmin`, Super → `RequireSuper`, Admin|Super → `RequireAdminSuper`, Public → không gắn).
  Quản lý nhân viên mở cho subadmin: khai Perm Admin, gắn `RequireStaffManager`. `SelfAuth` (chat): middleware riêng của module.
- Không thêm hàm `/api/:fn`, dòng `RestRoutes`, `RootRoutes`.
- Đường dẫn tiếng Anh, số nhiều, kebab-case; `GoRoute.Name` camelCase có tiền tố module; khoá JSON module mới camelCase tiếng Anh.
- Thành công luôn 200: `{"ok":true,"result":...}`. Lỗi: `{"error":"<câu tiếng Việt>"}`, có thể kèm `"code"`. Không dùng `{data, meta}`, 201, 204.
- Trả bằng `response.Result(c, r, err)` / `response.Error`, không `c.JSON`. Dữ liệu động dùng `omap` (giữ thứ tự khoá), không `map[string]any`.
- Danh sách bọc trong khoá có tên (`{"leads":[...]}`). Chưa có chuẩn phân trang: thêm thì chọn `limit` + `cursor` như chat.

| Mã | Khi nào |
| --- | --- |
| 400 | Dữ liệu gửi lên sai (`apperr.BadRequest`) |
| 401 | Chưa đăng nhập, `code: NOAUTH` |
| 403 | Không có quyền (`apperr.Forbidden`) |
| 404 | Không thấy, gồm cả bản ghi của công ty khác |
| 409 | Bản cũ / xung đột |
| 413, 415 | Quá lớn, sai loại |
| 429 | Gọi quá nhanh / hết lượt |
| 502, 503 | Dịch vụ ngoài lỗi, chưa cấu hình |
| 500 | Lỗi hệ thống; chi tiết chỉ trong log |

- Câu lỗi cũ giữ nguyên từng byte (golden). Không đổi, không xoá trường đã có; chỉ thêm, khoá mới đặt cuối.
- PATCH chỉ đụng khoá được gửi. Kiểm đầu vào ở service, **máy chủ là nơi quyết định**; giao diện kiểm để báo sớm.
- Ghi dữ liệu người dùng sửa song song: so phiên bản, lệch thì 409.

## Phân quyền

- Danh mục duy nhất: `backend/internal/modules/access/catalog.json` (module → tab → mục nhỏ). Thêm tab / cột QS thì thêm vào đây;
  khoá mục = khoá cột ở client (`lib/itemCols.js`), và khai trường trong `item_scope.go` / `access_items.go` của module để máy chủ cắt và chặn ghi.
  Vai trò: super, admin, subadmin, staff.
- Service gọi `Access.Can(...)` **trước khi** ghi. Riêng QS dùng cổng sẵn có `accGate` / `accMW` / `accRPC` (Can rồi `LegacyAny` cho tài khoản chưa phân quyền). Mục nhỏ: `contracts.ItemDenied`; nhóm số nhạy cảm (`von`, `giaNCC`, `pt`):
  đường đọc dùng `contracts.SecureHiddenErr` (lỗi thì trả lỗi, không trả số 0), đường ghi không đè số đang lưu. Áp cả xuất Excel.
- Ẩn nút chỉ là trải nghiệm, không phải bảo mật. Super không bị giới hạn.

## Nhiều công ty

- Bảng theo công ty phải có trong `TenantTables`; bảng con khai `tenant {via, parent, key}` trong `db-map.json` và cũng thêm vào `TenantTables`.
- Không nhận `company_id` từ client. `NoScope: true` phải có chú thích lý do ngay dòng gọi và điều kiện công ty tường minh.
- Đổi gì liên quan công ty phải có test cách ly A / B.

## Dữ liệu

- Qua `*database.DB` (`Select` / `Insert` / `Update` / `Remove`), tên bảng / cột tiếng Việt, không SQL thô.
- Ghi nhiều bảng trong một `db.Tx`; audit, thông báo, Lark, gọi mạng đặt **sau** Tx; khoá dòng cha trước dòng con.
- Tiền: Go `float64` làm tròn bằng `jsval.Round` / `qscore.Round0`; database `numeric`, không float. Thời gian `timestamptz` UTC, ngày nghiệp vụ theo giờ VN.

## Migration

- File mới `infra/db/migrations/NNNN_ten.sql`; mỗi file một transaction; có khối kiểm trước, xác minh sau, ghi cách quay lui; không `.down.sql`.
- **Không tự chạy khi server khởi động**: `go run ./cmd/migrate --url=<db>` (từ `backend/`) rồi khởi động lại server.
- Cùng lượt: sinh lại `infra/db/schema.sql`, thêm `db-map.json`, `TenantTables`, tạo lại view `product_catalog` khi đụng `products` / `product_*_specs`.
- Không sửa migration đã chạy. Xoá bảng / cột theo hai lần phát hành, có sao lưu và được duyệt.
