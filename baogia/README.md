# Báo giá (app của nhà cung cấp)

Trang Báo giá của nhà cung cấp, tách khỏi Dezon Pro (N73, đã thử trên local, chưa triển khai): xem yêu cầu báo giá gửi cho công ty mình, nhập giá, gửi hoặc từ chối.
React + Vite, chỉ có giao diện: dùng chung máy chủ Go (`backend/`), database và tài khoản với Dezon Pro (`frontend/`).
Không import code từ `frontend/`; phần cần dùng đã chép sang `src/`, sửa một bên thì xem bên kia có cần sửa theo không.

Quy trình nghiệp vụ: [QT-21](../docs/03-san-pham/flows/QT-21-gui-yeu-cau-bao-gia.md).

## Chạy

```bash
# từ baogia/, máy chủ Go đang chạy ở http://localhost:3000
npm install
cp .env.example .env.development   # lần đầu, rồi điền biến bên dưới (file này không commit)
npm run dev                        # http://localhost:5174 (cổng cố định)
npm run build                      # ra dist/
npm run test:quote                 # kiểm hàm đọc giá, cột hiện, dán / xuất Excel, ghép khi hai người cùng sửa
```

Đăng nhập bằng tài khoản của công ty loại nhà cung cấp, có quyền tab Yêu cầu báo giá. Tài khoản khác chỉ thấy màn báo lý do.

## Biến môi trường

Vite nhúng giá trị vào bản build: đổi thì phải build lại (khi dev thì chạy lại `npm run dev`). Địa chỉ không có dấu `/` ở cuối.

| Nơi khai | Biến | Ý nghĩa | Máy phát triển |
|---|---|---|---|
| `baogia/` | `VITE_API_URL` | Máy chủ Go. Trống = app báo chưa cấu hình | `http://localhost:3000` |
| `frontend/` | `VITE_BAOGIA_URL` | Địa chỉ app này, để `/bao-gia` của Dezon Pro chuyển sang | để trống = `http://localhost:5174` |
| `backend/` | `CORS_ORIGINS` | Phải có origin của app này, nếu không trình duyệt chặn mọi lời gọi API | `http://localhost:5173,http://localhost:5174` |

Đổi `CORS_ORIGINS` xong phải khởi động lại máy chủ Go. Origin tính cả cổng: `http://127.0.0.1:5174` khác `http://localhost:5174`.

## Cột của bảng báo giá

Bên gửi chọn cột cho nhà cung cấp thấy; máy chủ trả khoá `columns` (thiếu = các cột bật sẵn, `[]` = chỉ tên và số lượng) và để trống cột không được chọn.
Bảng trên màn hình và file Excel cùng dựng từ `SEND_COLS` ở `src/quote/sheetModel.js` (Ảnh không xuất ra Excel). Cột thông số của danh mục sản phẩm đến từ `specColumns` (nhãn) và `specs` của từng dòng, không khai ở app này.
Thêm cột cơ bản thì sửa ở đó và `SEND_COLS` của
`frontend/src/pages/QS/components/rfq/rfqModel.js`.

## Năm trang chép từ QS

Đơn vị thiết kế, Nhà cung cấp, Danh sách dự án, Danh sách sản phẩm, Nhập dữ liệu chạy ngay trong app này, không mở Dezon Pro.
Code ở `src/dezon/`, giữ nguyên cây thư mục của `frontend/src/`; `src/DezonPages.jsx` dựng trang và chỉ tải khi mở lần đầu.
Sửa một trong năm trang ở `frontend/` thì phải sửa cả bản ở đây (công thức giá `lib/calc.js` cũng có một bản ở đây).
Khác bản gốc: không có Bóc tách, Chi phí, Bảng điều khiển của QS nên bỏ các nút dẫn tới đó; "Thêm sản phẩm" của dự án mở Danh sách sản phẩm; không có chuyển nhanh tài khoản.

## Địa chỉ

`/?id=<mã yêu cầu>` mở thẳng Bảng báo giá của yêu cầu đó; `/?tab=bang` tự chọn yêu cầu đầu tiên còn chờ báo giá; `/?tab=` + `dsntk`, `dsncc`, `dsduan`, `sanpham`, `import` mở năm trang trên. Đường dẫn khác chuyển về `/`, giữ nguyên tham số.
Hai app khác origin nên đăng nhập riêng.
