# Coding Rules

## Chung

- Chú thích và chuỗi giao diện tiếng Việt có dấu. Tên theo [naming-conventions.md](naming-conventions.md).
- Giữ kiểu viết và kiểu xuống dòng (CRLF / LF) của file đang sửa; không chạy Prettier lên `frontend/` hay `backend/`.
- Sửa tối thiểu, không refactor lan. File mới nên dưới 400 dòng, mỗi file một nhiệm vụ; không tách file cũ khi không được yêu cầu.
- Không code chết, không `console.log`, không TODO mồ côi.
- Thư viện phải có trong `.claude/hooks/config/allowed-deps.json`; thêm mới phải hỏi.

## React (`frontend/`)

- JavaScript + JSX (không TypeScript), component hàm + hook. Không thêm framework CSS, thư viện store hay thư viện gọi API.
- Dữ liệu máy chủ lấy qua `request` của `pages/QS/api/http.js`; huỷ bằng `AbortSignal` khi đổi dự án / rời trang; bỏ kết quả về trễ.
- Trạng thái QS ở `state/store.js`; trạng thái riêng dùng `useState`. Không lưu dữ liệu nghiệp vụ vào `localStorage`.
- Dữ liệu chưa nạp xong khác với dữ liệu rỗng: không hiện 0 hay "không có" khi đang tải hoặc lỗi, không ghi đè khi chưa đọc được.
- Style ở file CSS cạnh component; inline style chỉ cho giá trị tính động (rộng cột, vị trí popup).
- Link và HTML từ dữ liệu: qua `safeUrl_`; không `dangerouslySetInnerHTML` với dữ liệu người dùng.
- Giao diện mới phải theo [design-system.md](../design/design-system.md), [ui-rules.md](../design/ui-rules.md), [components.md](../design/components.md).

## Go (`backend/`)

- `gofmt`, `go vet` sạch. `context.Context` là tham số đầu của hàm có I/O, dùng ctx của request.
- Lỗi nghiệp vụ: `apperr`; lỗi khác trả lên, không nuốt. Ép kiểu dữ liệu động bằng `jsval`, không `strconv` / `fmt.Sprint`.
- Handler chỉ đọc tham số rồi gọi service. Module không import module khác (trừ `categories`): qua `internal/shared/contracts`, nối ở MODULE WIRING.
- Không SQL thô, `DB.Pool()`, `os.Getenv`, `c.JSON` trong module (ngoại lệ có sẵn: `chat`, `users/postgres.go`).
- Không sửa tay golden / fixture đóng băng; không `go mod tidy`.

## Bất biến dễ vỡ

- Công thức giá: `takeoff/service.go` ↔ `lib/calc.js`. Đọc số: `qscore.ToNumber` ↔ `tkNum_`. Mã tờ bìa = `TREE`.
- Thông số ngành chỉ sửa ở `*-spec.js` (skill `thiet-bi-ve-sinh`), rồi `gen-specs.js`.
- Xem thêm mục "Bất biến dễ vỡ" trong `CLAUDE.md` gốc.

## Test

- Go: test service + HTTP với repo giả; test database bỏ qua khi thiếu `TEST_DATABASE_URL` (nêu tên biến trên dòng `t.Skip`), chỉ chạy trên database thử,
  dữ liệu tiền tố `ZZ_`, dọn bằng `t.Cleanup`.
- Sửa lỗi phải thêm test tái hiện lỗi. Đổi quyền / công ty phải có test bị từ chối.
- Giao diện: `npm run build`, rồi mở thật bằng trình duyệt; hàm thuần quan trọng có script kiểm trong `frontend/scripts/`.
- Không thử bằng cách ghi qua server đang nối database thật.
