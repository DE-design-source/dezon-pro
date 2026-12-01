# Design System - chuẩn là tab QS

> **Tab QS (`/qs`) là chuẩn màu, font, cỡ chữ, hình khối của toàn bộ Dezon Pro.** Trang mới hoặc trang sửa lại phải nhìn
> như một tab của QS. Mẫu gần nhất: tab Bóc tách. Trang ngoài QS đã theo chuẩn: Mua hàng ▸ Tổng quan.
> Số px trong ba file `design/` là **giá trị ghi trong CSS của vùng QS** (khung hiện x 0,75, chữ hiện đúng số, xem mục Thu phóng).
>
> Nguồn giá trị: khối `.qs-page` và `html[data-theme="dark"] .qs-page` trong
> [QS.css](../../../frontend/src/pages/QS/QS.css). `.claude/hooks/config/tokens.json` là bản chụp để guard so; hai bên lệch
> nhau thì guard báo `DS-SYNC`. Đổi giá trị token phải được người dùng duyệt, rồi chạy `node .claude/hooks/config/build-tokens.mjs`.

## Màu (sáng / tối)

| Biến | Sáng | Tối | Dùng cho |
| --- | --- | --- | --- |
| `--dash-accent` | #13406E | #0088FF | **Màu chính**: nút chính, tab đang mở, viền focus, ô đánh dấu, số lượng |
| `--dash-accent-tint` | #E8EEF5 | #0B2238 | Nền tab / dòng / chip đang chọn, vòng focus, dòng tổng |
| `--dash-accent-border` | #A9BCD3 | #164A78 | Viền chip đang chọn, viền khi rê chuột |
| `--dash-navy` | #0B2545 | #0B2545 | Đầu băng navy, mục đang chọn (segment, chip lọc trên thanh công cụ), cột đang sắp xếp, đầu bảng nhỏ, ô tổng |
| `--dash-navy-2` | #13406E | #13406E | **Đầu bảng lớn** (Bóc tách, Chi phí, Danh sách sản phẩm), đầu phải băng navy, viền trên dòng tổng |
| `--dash-soft` | #FAFBFD | #1E222C | Nền thanh công cụ, đầu / chân thẻ, rê chuột trên dòng bảng |
| `--dash-bar` / `--dash-bar-2` | #173B6C / #2E6BC6 | #3D6FCB / #7FA8F5 | Cột, thanh biểu đồ |
| `--dash-profit` (`-tint`, `-border`) | #16A34A | #4ADE80 | Lợi nhuận, số tăng |
| `--dash-chip-bg` / `--dash-chip-bd` | gradient #15355A → #1D4673 / #4D6A8E | như sáng | Chip thương hiệu, nút tròn +, nút thêm dòng ở Bóc tách |
| `--bg` | #F3F4F7 | #12151C | Nền trang |
| `--surface` | #FFFFFF | #1A1E27 | Thẻ, bảng, header, ô nhập |
| `--surface-alt` | #EDEFF4 | #20242F | Rê chuột trên nút, dòng nhóm, ô bị khoá, nền thanh tiến độ, đầu cột danh sách ở Bảng điều khiển |
| `--border` | #E2E5EC | #2B303C | Mọi đường viền (`1px solid`) |
| `--text` / `--text-muted` | #161A22 / #6B7280 | #E7E9EE / #98A0B3 | Chữ chính / chữ phụ, STT |
| `--danger` (`-tint`) | #C0392B / #FBEBE9 | #E0685A / #3A211E | Lỗi, xoá |
| `--success` (`-tint`) | #1E8E5A / #E7F6EE | #4FC585 / #15301F | Đạt, đã duyệt |
| `--finance` (`-tint`) | #B7791F / #FBF1DC | #E0AC4F / #3A2E14 | Cảnh báo, chờ duyệt |

Màu cố định không có biến, được viết thẳng đúng ngữ cảnh: cột giá vốn (Giá bán lẻ, Chiết khấu, Giá đại lý) `#C2410C`, tối `#FB923C`;
trên băng navy: nhãn `#a9c2dd`, số đếm `#9fc0e3`, nút chưa chọn `#cfe0f3`, lãi `#7be3a4`, biên thấp `#fcd38a`, lỗ `#fca5a5`.
Các màu này nằm trong `colorAllow` của tokens.json; ngoài danh sách thì guard báo `DS-COLOR`.

Không phải màu chính, đừng dùng làm mẫu: `--primary` (xanh chung của app, đổi theo màu chủ đạo người dùng chọn; trong QS chỉ
Dezbot dùng) và `--qs` tím (chỉ còn ở nhãn / avatar quản trị, nhãn Kho SP Dezon, nhãn thẻ Báo cáo, nhãn đề mục Phần thô;
`.qs-btn .qs-link .qs-pill .qs-kpi` là CSS cũ không còn ai dùng).

**Quy tắc màu**

1. Không viết màu cứng trong CSS / JSX. Được phép: `#fff`, `rgba(255,255,255,x)` trên nền navy, `rgba(15,23,42,x)` / `rgba(11,37,69,x)` / `rgba(0,0,0,x)`
   cho bóng và lớp phủ, `color-mix()` của biến có sẵn, màu cố định ở trên, và `@media print`.
2. Công ty có thể đổi màu (`congTy.mauChinh`): `QS.jsx` gán `--primary`, `--blue`, `--dash-accent` ngay trên `.qs-page` (không đổi tint, border, navy;
   chỉ trong QS). Vì vậy luôn dùng biến, không ghi #13406E.
3. Biến `--dash-*` chỉ có trên `.qs-page` và `.mh-page`. Trang khác muốn dùng: khai lại đúng giá trị trên lớp gốc `.xx-page`
   cho cả sáng và tối, **đủ các biến mình dùng** (chép từ `QS.css:19-22` và `33-36`; `MuaHang/components/dashboard.css` chỉ là bản rút gọn).
4. Mọi màu phải đúng ở cả hai giao diện; chế độ tối là `html[data-theme="dark"]`.
5. Biến màu mới chỉ khai trên `.xx-page`, `:root` hoặc `html`, có đủ bản tối, và phải được người dùng duyệt.

**Băng navy** (băng dự án, đầu danh sách, đầu hộp lớn): `linear-gradient(90deg, var(--dash-navy), var(--dash-navy-2))`, chữ `#fff`;
ô con nền `rgba(255,255,255,.04)` viền `rgba(255,255,255,.18)`; chip và ô nhập nền `.08` viền `.2` đến `.25`, rê chuột nền `.14` viền `.55`;
mục đang chọn nền trắng chữ navy (giao diện tối: nền accent chữ trắng).

## Chữ

- **Montserrat** qua `var(--qs-font)` (trong QS) hoặc kế thừa; người dùng đổi được trong Cài đặt nên không ghi tên font cứng.
  Tự host ở `assets/styles/fonts.css`, chỉ có bản 400 / 500 / 700: 600 trở lên hiển thị bằng bản 700. Không dùng 550, 650, 900.
- Gốc 14px, line-height 1.5. Thang (px): 9 · 9.5 · 10 · 10.5 · 11 · 11.5 · 12 · 12.5 · 13 · 13.5 · 14 · 14.5 · 15 · 16 · 17 · 18 · 20 · 22 · 24 · 26.

| Vai trò | Cỡ / độ đậm |
| --- | --- |
| Tên trang ở header | 14.5 / 700 |
| Tab, nút, ô nhập | 13 / 600 (ô nhập 13 / 400) |
| Tiêu đề thẻ · hộp thoại | 13.5 đến 14.5 / 700 · 15 / 700 |
| Đầu bảng | Bảng tính: bằng cỡ bảng (mặc định 13) / 700 IN HOA; bảng lớn 12.5 / 700 IN HOA; bảng nhỏ 11 đến 11.5 / 600; chữ trắng |
| Ô bảng | 11.5 đến 13 / 400; tên và tiền có thể 600 |
| Nhãn ô nhập · chú thích | 12 đến 12.5 / 500 · 11 đến 12 muted |
| Chip, nhãn trạng thái | 10.5 đến 12 / 600 |
| Nhãn trên băng navy · số trên băng | 9 IN HOA / 500 · 12.5 / 800 (băng có `--fs` x .9 nên hiện 8.1 và 11.2) |
| Số KPI · số lớn thẻ tổng quan | 22 đến 26 / 600 hoặc 700 · `calc(var(--t-xl) * 2.2)` / 600 |

- Số liệu: căn phải, `font-variant-numeric: tabular-nums`; không dùng font đơn cách.
- **Cỡ chữ người dùng:** Vite tự nhân `font-size: 13px` thành `calc(13px * var(--fs,1))`. Vì vậy: không dùng shorthand `font:` (trừ `font: inherit`),
  không để cỡ chữ trong biến `--x: 13px` (nếu buộc phải thì viết `calc(var(--x) * var(--fs, 1))`), không tự nhân `--fs` lần hai
  (ngoại lệ có chủ ý: băng dự án, đầu Danh sách dự án đặt lại `--fs` x .9 cho cả vùng; thang `--t-*` của Bảng điều khiển và Dezbot).

## Khoảng cách, bo góc, bóng

- Khoảng cách (px): 1 đến 16, 18, 20, 22, 24, 26, 28, 30, 32, 34, 36, 40 (bỏ qua khi nằm trong `calc()`). Hay dùng 6 · 8 · 10 · 12 · 14. Khoảng cách giữa các khối: **12**.
- Bo góc: nút, ô nhập **8** · thẻ con **10** · khối / bảng **12** · `.qs-card` 14 · hộp thoại **16** · chip tròn **99** · nút tròn 50%.
- Chiều cao điều khiển: 26 (nhỏ) · 28 · 30 · **32 (nút chuẩn)** · 34 (ô nhập) · 38 (biểu mẫu lớn).
- Bóng: khối làm việc và bảng không bóng, chỉ viền. Riêng thẻ tổng quan (cột bên Bảng điều khiển, Thông tin dự án) bo 16 + `0 1px 2px rgba(15,23,42,.04), 0 8px 24px -12px rgba(15,23,42,.12)`. Popover `0 14px 40px rgba(15,23,42,.14)` · hộp thoại `0 24px 60px rgba(0,0,0,.28)` · focus `0 0 0 3px var(--dash-accent-tint)`.
- Lớp phủ hộp thoại `rgba(15,23,42,.45)` + blur 2px.
- z-index: trong bảng 2-6 · popover trong khối 15-40 · danh sách header 60 · thanh nổi 80-85 · hộp thoại dưới 88, hộp thoại 90 · toast, popover nổi (`.qsc-pop`) 95-96 · xem ảnh 99 · đăng nhập 100.

## Thu phóng (bắt buộc biết)

- Vùng `.qs-topbar, .qs-scroll, .qs-mroot` có `zoom: .75`; chữ được bù 4/3 nên **chữ hiện đúng px, còn khung / padding / icon
  hiện bằng 0,75 số ghi trong CSS**. Cột cố định phải chừa rộng thêm cho chữ.
- `vw` / `vh` trong QS viết `calc(92vw / var(--qs-vz, .75))`. Đo px bằng `getBoundingClientRect` phải tính zoom.
- Trang ngoài QS không có zoom .75: kích thước khung = số QS x 0,75 **làm tròn về thang** (7.5 → 8, 10.5 → 10, 13.5 → 14), cỡ chữ giữ nguyên
  (header 64, tab padding 8x16 bo 8, icon header 30, nút cao 24 đến 26). Bảng điều khiển dày số liệu được khai vùng `zoom: .75` +
  `--fs: calc(var(--fs-user, 1) * 1.3333)` như Mua hàng ▸ Tổng quan rồi dùng nguyên số QS; không làm cả hai.
- Toàn app còn `zoom: var(--z-app)` trên `<html>` (kích thước chuẩn x mật độ): ngoài QS viết `calc(92vw / var(--z-app, 1))`; `--qs-vz` đã gồm cả hai.

## Mã lỗi của guard (chỉ xét dòng mới thêm)

`DS-COLOR` màu viết cứng · `DS-SCALE` cỡ chữ, khoảng cách, bo góc ngoài thang · `DS-FONT` font / độ đậm sai, shorthand `font` ·
`DS-TOKEN` biến không tồn tại hoặc biến màu khai sai chỗ · `DS-SYNC` giá trị token lệch tab QS · `DS-ZOOM` vw/vh chưa chia zoom ·
`DS-IMPORTANT` dùng `!important` · `DS-CSS` scss / less · `UI-FETCH`, `UI-DIALOG`, `UI-PORTAL`, `UI-LOG` xem [components.md](components.md).
