---
name: new-feature
description: Xây một chức năng / module / trang mới của Dezon Pro đúng kiến trúc backend Go, phân quyền, đa công ty và đúng giao diện chuẩn tab QS. Dùng khi người dùng yêu cầu thêm trang, tab, module, CRUD hoặc API mới.
---

1. **Hiểu yêu cầu:** ai dùng, dữ liệu, thao tác, màn hình. Đọc `docs/03-san-pham/flows/` nếu đã có quy trình; kiểm roadmap xem đã có mã chưa.
   Chỉ hỏi khi thiếu thông tin làm thay đổi thiết kế.
2. **Đọc mẫu:** module backend gần nhất (nhỏ, đủ bộ file: `settings`; đầy đủ: `purchasing`, `sales`) và tab QS gần nhất về bố cục
   (bảng nhập liệu: Bóc tách; bảng xem + lọc: Danh sách sản phẩm; tổng quan: Bảng điều khiển; biểu mẫu nhiều bước: `pages/QS/components/congty/CongTyForm.jsx`, mở ở Cài đặt).
3. **Database (nếu cần):** skill `database-schema-designer` → migration mới → `go run ./cmd/migrate --url=<database local>` (luôn có `--url`: thiếu thì chạy vào `DATABASE_URL` của `.env`) → `schema.sql` → `db-map.json` → `TenantTables`.
4. **Backend:** `repository.go` / `postgres.go` → `service.go` (kiểm quyền đầu hàm, kiểm đầu vào, `Tx`) → `handler.go`
   (`RegisterGoRoute` + route gin) → nối ở MODULE WIRING → test (nghiệp vụ, bị từ chối quyền, cách ly công ty).
5. **Phân quyền:** thêm tab và mục nhỏ vào `access/catalog.json`; cột nhạy cảm gắn `secure`; áp cả đường xuất file.
6. **Giao diện:** `api.js` qua `request` → trang dựng theo `.claude/rules/design/` (header, băng navy, thanh công cụ, bảng đầu navy)
   → đủ trạng thái tải / lỗi / rỗng / cấm → sáng + tối → khai đủ chỗ theo `components.md` mục Thêm mới (`App.jsx`, `navigation.js` có `perm`, `store.js`, `pageTabs.js`).
7. **Thử thật:** chạy local (`REPORT_JOB=0`, `LARK_JOB` trống, webhook giả), mở trình duyệt so cạnh tab Bóc tách, thử tài khoản bị hạn chế quyền; xoá dữ liệu thử.
8. **Kiểm tra:** `node .claude/hooks/validate.mjs`, sửa tới khi đạt.
9. **Tài liệu:** roadmap (và `docs/README.md` nếu thêm file).
10. **Báo cáo:** đã làm gì, cách dùng, kết quả kiểm tra, việc còn lại. Không tự deploy.
