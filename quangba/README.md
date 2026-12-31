# Website Dezon (quangba)

Website riêng gồm bốn trang chép từ app `baogia/`. Chỉ có giao diện (React + Vite): dùng chung máy chủ Go (`backend/`), database và tài khoản với Dezon Pro.

| Đường dẫn | Trang |
|---|---|
| `/` | Đơn vị thiết kế (trang chủ) |
| `/nha-cung-cap` | Nhà cung cấp |
| `/du-an` | Dự án |
| `/san-pham` | Sản phẩm |
| `/nhap-du-lieu` | Nhập dữ liệu: không có trên thanh, mở từ nút Thêm sản phẩm |

Đường dẫn khác chuyển về `/`. Phải đăng nhập; trang nào tài khoản không có quyền thì không hiện trên thanh.

## Chạy

```bash
# từ quangba/, máy chủ Go đang chạy ở http://localhost:3000
npm install
npm run dev        # http://localhost:5175 (cổng cố định)
npm run build      # ra dist/
npm run test:ntk   # kiểm hàm chuẩn hoá khu vực
```

## Gọi máy chủ

Để trống `VITE_API_URL` thì website gọi API cùng địa chỉ với chính nó, Vite chuyển tiếp sang `API_PROXY` (mặc định `http://localhost:3000`), không cần sửa `CORS_ORIGINS`.
Khi triển khai: máy chủ web phải chuyển tiếp các đường dẫn trong `API_PATHS` (`vite.config.js`) sang máy chủ Go và trả `index.html` cho đường dẫn còn lại;
hoặc build với `VITE_API_URL` là địa chỉ máy chủ Go và thêm origin của website vào `CORS_ORIGINS`.

## Code

- `src/SitePage.jsx`: thanh đầu trang, đường dẫn, quyền xem trang. `src/DezonPages.jsx`: dựng các trang.
- `src/dezon/`: chép từ `baogia/src/dezon/` (gốc là `frontend/src/`), giữ nguyên cây thư mục. Không import chéo: sửa một bên thì xem bên kia có cần sửa theo không.
- `src/styles/web/`: giao diện website (đen trắng, nút viên), nạp sau mọi CSS chép từ QS. `base.css` có biến `--wb-*` và khối dùng chung; mỗi trang một file, `detail.css` cho trang chi tiết và hộp thoại.
  Trong `.wb-page` 1px CSS = 1px thật; ngoài nó vẫn theo vùng thu phóng .75 của QS.
- `src/navCounts.js`: số trên thanh đầu trang, lấy từ `use...Count.js` của từng trang; chưa biết thì hiện "…".
- `src/session.js`, `src/api/`, `src/ui/`: đăng nhập, gọi API và phần giao diện của khung.
