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

## Bóc tách ngay trong Bảng báo giá

Bảng báo giá dựng lại theo tab Bóc tách của QS (code riêng ở `src/quote/takeoff/`, class `bgt-`, CSS `src/styles/takeoff-*.css`), không mở hay import trang Bóc tách.
Nhà cung cấp thêm sản phẩm của mình, đổi số lượng, sửa đơn giá, chọn không báo giá một dòng:

- Chỉ áp dụng cho báo giá đang mở: không đổi giá trong danh mục, không đụng Bóc tách của bên gửi. Bên gửi thấy sau khi bấm Gửi báo giá, có đánh dấu dòng thêm / dòng đổi.
- Dòng của bên gửi chỉ sửa đơn giá, số lượng, ghi chú và không xoá được (chọn không báo giá); dòng tự thêm sửa và xoá được.
- Cột trái gồm sản phẩm của nhà cung cấp và kho chung Dezon đã duyệt, theo mức chia sẻ của mục Bóc tách (`placeCfg(noi, 'boc')`); mức ẩn thì chỉ còn sản phẩm của họ. Hạng mục có trong yêu cầu xếp trước, lọc được theo hạng mục.
- Ô hạng mục trên băng mở cây hạng mục (`takeoff/nodeModel.js`, dùng `TREE`), chọn thì bảng và danh mục chỉ còn hạng mục đó. Hạng mục của dòng suy từ Loại sản phẩm; máy chủ điền tên hạng mục khi ô này trống và cột được gửi.
- Kéo thẻ sản phẩm / biến thể thả vào bảng: vào tầng đang rê tới, cuối tầng. Kéo ô STT để đổi chỗ dòng hoặc cả nhóm; thứ tự chỉ nhớ ở máy người xem.
- Gửi qua `PUT /supplier-quotes/:id`: `items[].quantity`, `items[].excluded`, `addedItems`, `removedItems` (QT-21 mục 8 và 15). Tối đa 500 dòng thêm mỗi yêu cầu.
- Định dạng (cỡ chữ, màu, căn lề...) là của riêng người xem, nhớ ở trình duyệt theo mã yêu cầu.

## Năm trang chép từ QS

Đơn vị thiết kế, Nhà cung cấp, Danh sách dự án, Danh sách sản phẩm, Nhập dữ liệu chạy ngay trong app này, không mở Dezon Pro.
Code ở `src/dezon/`, giữ nguyên cây thư mục của `frontend/src/`; `src/DezonPages.jsx` dựng trang và chỉ tải khi mở lần đầu.
Sửa một trong năm trang ở `frontend/` thì phải sửa cả bản ở đây (công thức giá `lib/calc.js` cũng có một bản ở đây).
Khác bản gốc: không có Bóc tách, Chi phí, Bảng điều khiển của QS nên bỏ các nút dẫn tới đó; "Thêm sản phẩm" của dự án mở Danh sách sản phẩm; không có chuyển nhanh tài khoản.

## Địa chỉ

`/?id=<mã yêu cầu>` mở thẳng Bảng báo giá của yêu cầu đó; `/?tab=bang` tự chọn yêu cầu đầu tiên còn chờ báo giá; `/?tab=` + `dsntk`, `dsncc`, `dsduan`, `sanpham`, `import` mở năm trang trên. Đường dẫn khác chuyển về `/`, giữ nguyên tham số.
Hai app khác origin nên đăng nhập riêng.
