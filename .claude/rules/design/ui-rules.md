# UI Rules - bố cục và hành vi theo tab QS

> Số px là giá trị CSS trong vùng QS (hiện x 0,75); số có chữ "thật" là px nhìn thấy. Luật áp cho code mới; code QS cũ còn chỗ lệch thì không chép.

## Bố cục trang

Thứ tự chuẩn từ trên xuống: **header + tab → băng navy (ngữ cảnh + số liệu) → thanh công cụ / bộ lọc → nội dung**.

1. **Header** cao 64 thật (trong QS ghi 85.33): ô icon nền `--dash-accent-tint`, tên trang 14.5/700, vạch dọc, hàng tab, nhóm nút bên phải.
   Tab đang mở: nền `--dash-accent-tint`, chữ `--dash-accent`, bo 8 thật, không gạch chân. Thiếu chỗ thì nút rồi tab co còn icon.
2. **Băng navy**: chọn dự án / khách, trạng thái, bộ chọn kiểu xem, số tổng (nhãn IN HOA nhỏ, số 800). Một trang tối đa một băng.
3. **Thanh công cụ**: nền `--dash-soft`, nút icon 28 đến 30 bo 7, vạch ngăn 1x20; đang bật = nền tint chữ accent.
4. **Nội dung** nền `--bg`, các khối là thẻ `--surface` viền `--border` bo 12, cách nhau 12. Bảng và danh sách cuộn trong khung, trang không cuộn ngang.
5. Cột trái (danh mục, bộ lọc) và vùng chính là hai khối riêng, cùng chiều cao.

## Bảng

1. Bảng dữ liệu: đầu bảng nền `--dash-navy-2` (cột đang sắp xếp `--dash-navy`), chữ trắng 700, dính trên cùng khi cuộn, vạch cột `rgba(255,255,255,.14)`.
   Bảng nhỏ trong thẻ: nền `--dash-navy`, chữ 11 đến 11.5 / 600. Danh sách dự án ở Bảng điều khiển: đầu cột nền `--surface-alt` chữ muted.
2. Dòng có viền dưới `--border`, **không zebra** (trừ bảng xem trước nhập hàng loạt); rê chuột `--dash-soft`; dòng chọn `--dash-accent-tint`; ô chọn viền 2px accent.
3. Dòng nhóm nền `--surface-alt` chữ 700. Dòng tổng nền tint, viền trên 2px `--dash-navy-2`.
4. Số và tiền căn phải (không chữ "đ" trong ô), STT màu muted, đơn vị in nghiêng, số lượng màu accent.
   Cột giá vốn (Giá bán lẻ, Chiết khấu, Giá đại lý) màu cam `#C2410C` / tối `#FB923C`.
5. Lãi màu `--dash-profit`, lỗ màu `--danger`, biên thấp màu `--finance`.
6. Cột ghim có vạch ngăn bên phải. Bảng nhiều cột phải cho ẩn / hiện cột và nhớ theo người dùng.
7. Ẩn cột theo quyền ở tầng tính cột hiện (`allowedCols`), không sửa tuỳ chọn đã lưu.

## Nút, ô nhập, chip

1. Nút chuẩn cao 32, bo 8, 13/600, viền `--border`. Mỗi vùng **một** nút chính (nền accent chữ trắng). Rê chuột: `brightness(1.08)` với nút đặc,
   `--surface-alt` với nút viền. Nút chính trên băng navy: nền trắng chữ navy; nút xuất file: nền `--dash-profit`. Khoá: opacity .55. Focus bàn phím: viền 2px accent.
2. Nút xoá dùng kiểu nguy hiểm (`.qsc-btn.red`, hoặc chữ `--danger`) và luôn hỏi lại, nói rõ tên đối tượng và hậu quả:
   trong QS `qsConfirm({ ..., nguyHiem: true })`, trang khác dùng hộp thoại xác nhận của trang đó.
3. Nút chỉ có icon phải có `title` / `aria-label` nói rõ đối tượng ("Xoá dòng 1.2").
4. Ô nhập cao 34, bo 8 (biểu mẫu lớn 38, bo 9); focus viền accent + vòng 3px tint; lỗi viền danger và câu lỗi ngay dưới ô; khoá nền `--surface-alt`.
5. Chip lọc dạng viên cao 24 đến 32: trong bảng Bộ lọc, đang bật = viền + chữ accent, nền tint; trên thanh công cụ, đang bật = nền navy chữ trắng (tối: accent). Dải chọn 2 đến 4 kiểu xem dùng segment, mục chọn nền navy chữ trắng.
6. Nhãn trạng thái 10.5 đến 11/600, nền `-tint` + chữ cùng màu: chờ = finance, đạt = success, từ chối = danger, khoá = surface-alt.

## Hộp thoại và phản hồi

1. Hộp thoại bo 16, đầu 15/700, chân nền `--dash-soft` nút bên phải (Huỷ trái, nút chính phải). Nhiều bước: hai cột, cột trái là các bước.
   Hộp có ma trận / bảng lớn mở gần trọn màn hình (`qsco-xl`).
2. Báo nhanh: toast đáy giữa, một câu. Lỗi: nói đúng nguyên nhân bằng tiếng Việt, kèm cách xử lý, có nút Thử lại.
3. Mọi danh sách có đủ: đang tải, lỗi + Thử lại, rỗng (nói cách thêm), không tìm thấy, không có quyền, có dữ liệu.
4. Nút Lưu khoá khi đang gửi; bấm nhanh hai lần không tạo hai bản ghi; lỗi không làm mất dữ liệu đang nhập.
5. Đang nhập dở mà đóng: hỏi lại.

## Chữ và số

1. Giao diện toàn tiếng Việt có dấu, câu ngắn, không thuật ngữ lập trình, không emoji.
2. Tiền `money(n)` (thêm ` đ` ở số tổng), ngày `fmtDate`, số lượng `ptQty`: hàm trong `pages/QS/lib/format.js`.
   Phần trăm dấu phẩy, một chữ số lẻ (`29,8%`): `(Math.round(x * 10) / 10).toLocaleString('vi-VN') + '%'`.
3. Số người dùng gõ đọc bằng `tkNum_` (phải khớp `qscore.ToNumber` ở máy chủ).

## Kiểm trước khi báo xong

1. Mở thật bằng trình duyệt: sáng và tối, 1920 và 1366, cỡ chữ lớn, thu phóng 90%. Trang có bản di động thì thêm 375px.
2. Đặt cạnh tab Bóc tách: cùng màu, cùng font, cùng cỡ chữ, cùng bo góc.
3. Tài khoản bị bỏ quyền: cột / khối biến mất hẳn, không để khoảng trống, không chỉ làm mờ.
4. Class mới không chứa `-page -modal -menu -popover -drawer -ai-panel -mono` (trừ lớp gốc trang): CSS toàn cục bắt theo chuỗi này.
5. Ảnh người dùng gửi chỉ để lấy **bố cục**; màu, font, khoảng cách lấy theo QS. Muốn đổi màu thật thì hỏi và đổi token.
