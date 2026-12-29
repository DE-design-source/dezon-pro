# Roadmap QS Pro

> **Cập nhật:** 2026-12-29 · **Phiên bản mới nhất:** 1.0.0 (số cuối của `package.json` trước khi gỡ app Node; chưa có changelog)
>
> **Backlog từ 2026-10-15:** mục 2.1 làm trên server Go (`backend/`) + module QS React (`frontend/src/pages/QS`). Mục "cần chốt nghiệp vụ" được
> chọn phương án hợp lý nhất từ mã + quy trình QT, giả định ghi ngay trong dòng của mục đó (chủ sản phẩm có thể đổi).
>
> **Ký hiệu:** ✅ xong · 🟡 một phần · ⬜ chưa làm · 🔑 cần credential · 🏗 subsystem lớn
>
> **Nguồn của bản đầu tiên này:** dựng từ mã nguồn và 18 quy trình nghiệp vụ `docs/03-san-pham/flows/QT-*.md` ngày 2026-10-07 (18 file đó KHÔNG có
> trên nhánh hiện tại, chỉ còn trong git ở commit `727f800`: `git show 727f800:docs/03-san-pham/flows/<file>`; các mã QT-xx / Q-xx dưới đây trỏ tới đó).
> Trạng thái của bản đầu được xác định bằng **đọc mã nguồn, chưa chạy thử ứng dụng** — ✅ ở đây nghĩa là "có trong mã nguồn".
> Từ 2026-10-15 mã nguồn là server Go (`backend/`) + module QS React (`frontend/src/pages/QS`); các mục M*.x / N3 ghi ngày 2026-10-15 đã chạy thử trên
> hai phần này (database thử `qspro_gotest`). Tính năng ở mục 5 mà bản Go + React không có được ghi rõ ngay trong dòng và đưa lại vào mục 2.
> Backlog (mục 2) chỉ gồm tính năng mà mã nguồn / cơ sở dữ liệu / giao diện đã bắt đầu hoặc đã hứa nhưng chưa làm xong.
> Lỗi, thiếu kiểm tra quyền và câu hỏi thiết kế KHÔNG nằm ở đây — xem mục 14 của từng quy trình (227 câu hỏi mở).

---

## 1. Tổng quan tiến độ

### App User

| Module | Tên | Trạng thái | Còn lại |
|---|---|---|---|
| [M1](#xong-1) | Đăng nhập & phiên | ✅ | - |
| [M2](#xong-2) | Bảng điều khiển | 🟡 | [M2.1](#m2-1) |
| [M3](#xong-3) | Dự án | ✅ | - |
| [M4](#xong-4) | Bóc tách | ✅ | - |
| [M5](#xong-5) | Phần thô & công tác | 🟡 | [M5.5](#m5-5) |
| [M6](#xong-6) | Tờ bìa (khái toán) | ✅ | - |
| [M7](#xong-7) | Chi phí | ✅ | - |
| [M8](#xong-8) | Xuất báo giá | 🟡 | [M8.4](#m8-4), [M8.5](#m8-5) |
| [M9](#xong-9) | Mua hàng & đề xuất | 🟡 | [M9.2](#m9-2), [M9.3](#m9-3), [M9.4](#m9-4) |
| [M10](#xong-10) | Danh sách sản phẩm | 🟡 | [M10.3](#m10-3), [M10.4](#m10-4), [M10.5](#m10-5) |
| [M11](#xong-11) | Nhập dữ liệu | 🟡 | [M11.x](#m11-x) |
| [M12](#xong-12) | Tệp & ảnh | ✅ | - |
| [M13](#xong-13) | Thông báo | ✅ | - |

### App Admin

| Module | Tên | Trạng thái | Còn lại |
|---|---|---|---|
| [M14](#xong-14) | Tài khoản & phân quyền | 🟡 | [M14.2](#m14-2), [M14.3](#m14-3), [M14.4](#m14-4), [M14.5](#m14-5), [M14.6](#m14-6), [M14.7](#m14-7), [M14.8](#m14-8), [M14.9](#m14-9), [M14.10](#m14-10) |
| [M15](#xong-15) | Duyệt yêu cầu (xoá sản phẩm, mua hàng, đề xuất) | ✅ | - |
| [M16](#xong-16) | Nhật ký hoạt động | ✅ | - |
| [M17](#xong-17) | Công ty (quản trị hệ thống) | 🟡 | [M17.4](#m17-4), [M17.5](#m17-5), [M17.6](#m17-6), [M17.7](#m17-7) |
| [M18](#xong-18) | Báo cáo nhập sản phẩm qua Lark | ✅ | - |

### Tính năng mới (N)

| Mã | Tính năng | Trạng thái | Còn lại |
|---|---|---|---|
| [N1](#xong-n1) | Database PostgreSQL trực tiếp, tên bảng / cột tiếng Anh | 🟡 | [N1](#n1): thử tay trên trình duyệt, chuyển production |
| [N2](#xong-n2) | Server Go + Gin (`backend/`) | 🟡 | [N2](#n2): bật Lark, so vi sai phần còn mở |
| [N3](#xong-n3) | Tích hợp QS vào frontend React SiteFlow (`frontend/`) với API Go | ✅ | - |
| [N4](#xong-n4) | Kho file trên ổ đĩa máy chủ (`/files`) | ✅ | - |
| [N7](#xong-n7) | Ngành Điện lạnh (đề mục 3.2.7): thông số theo hạng mục, nhập liệu, file mẫu, bộ lọc | 🟡 | [N7](#n7): triển khai lên dezon.tech |
| [N9](#xong-n9) | HR (`/cham-cong`) chạy dữ liệu thật: hồ sơ nhân sự, sơ đồ tổ chức, kiêm nhiệm, chấm công & phép, lương & bảo hiểm, tuyển dụng, hiệu suất & đào tạo (API Go + PostgreSQL) | 🟡 | [N9](#n9): email / tích hợp bên ngoài, triển khai |
| [N10](#n10) | Trang Danh sách dự án (lưới thẻ) | 🟡 | [N10](#n10): chạy migration 0036 - 0039, thử trên app, ảnh bìa |
| [N11](#xong-n11) | Trang Nhà cung cấp | 🟡 | [N11](#n11): thử trên app |
| [N12](#n12) | Trang Nhà thiết kế (Kiến trúc sư / Studio) | 🟡 | [N12](#n12): thử trên app |
| [N13](#xong-n13) | Ngành Gạch ốp lát (đề mục 3.2.4 "Ốp lát") theo file "gạch edit.xlsx": thông số theo hạng mục, nhập liệu, file mẫu, bộ lọc, hiển thị | 🟡 | [N13](#n13): nhập dữ liệu gạch thật |
| [N14](#n14) | Cài đặt > Hiển thị: ẩn / hiện tab chính trên menu bên trái + module (tab đầu trang) trong từng trang theo người dùng | 🟡 | [N14](#n14): thử trên app, lưu theo tài khoản |
| [N16](#n16) | Cài đặt > Giao diện > Kích thước chuẩn: 1 tỉ lệ kích thước cho mọi tab | 🟡 | [N16](#n16): thử trên app, bù zoom cho các ô bật lên ngoài QS |
| [N17](#n17) | Cài đặt mặc định toàn hệ thống (Siêu quản trị viên) | 🟡 | [N17](#n17): chạy migration 0047, thử trên app |
| [N18](#n18) | Trang IT chạy dữ liệu thật: yêu cầu hỗ trợ, bảng xử lý, thiết bị, Báo lỗi lưu máy chủ, thông báo | 🟡 | [N18](#n18): deploy (migration 0048), thử bằng tài khoản không có quyền IT |
| [N19](#n19) | Chụp hình / chụp cuộn, ảnh -> chữ, quay màn hình trong Dezbot | 🟡 | [N19](#n19): thử trên app (quyền chia sẻ màn hình, chụp cuộn, tải dữ liệu OCR) |
| [N20](#n20) | Chat: hẹn giờ gửi tin (máy chủ tự gửi) | 🟡 | [N20](#n20): chạy migration 0049, thử trên app |
| [N22](#n22) | Kinh doanh: tab Cấu hình AI (soạn / thử / lưu prompt Đề xuất hành động) | 🟡 | [N22](#n22): thử trên app, deploy |
| [N23](#n23) | Kinh doanh - Live: AI gợi ý câu hỏi / câu trả lời cho nhân viên ngay trong lúc nói chuyện với khách | 🟡 | [N23](#n23): thử với micro thật trên production |
| [N24](#xong-n24) | QS - Nhập toàn bộ dự án từ dezon.vn vào Danh sách dự án (thông tin + ảnh nén) | ✅ | - |
| [N42](#n42) | Kinh doanh - Mặt bằng: nhập thư viện nội thất (CSV / JSON / DXF / SVG / ảnh / dán từ Excel) + kho mặt bằng mẫu dùng chung trong công ty | 🟡 | [N42](#n42): chạy migration 0067 trên dev + production, thử file DXF thật |
| [N43](#n43) | Kinh doanh - Pipeline > Danh sách: cột + bộ lọc Khởi công dự kiến (phiếu IT #71) | 🟡 | [N43](#n43): deploy |
| [N50](#xong-n50) | Kinh doanh: nút xoá ghi nhận chăm sóc, ô chưa tương tác theo mức ngày, dấu tích xác minh, lọc Mời thầu / nhân sự gồm Quản lý, Mời thầu xếp theo Sao, mặc định Danh sách, thẻ Mời thầu bỏ form "Thông tin đăng trên Vua Thầu" (link "Xem") | ✅ | - |
| [N51](#xong-n51) | Marketing giữ trạng thái giao diện khi rời trang / Back / F5 quay lại (tab, trang con, kỳ, bộ lọc, ô tìm, mẫu báo giá, vị trí cuộn) | ✅ | - |
| [N52](#n52) | Lịch: bấm / kéo vào chỗ trống để tạo nhanh sự kiện; form Tạo sự kiện giãn đủ bảng so lịch khách | 🟡 | [N52](#n52): thử trên trình duyệt (đã lưu máy chủ qua [N53](#n53)) |
| [N53](#n53) | Lịch có máy chủ: sự kiện lưu database theo công ty, khách mời là tài khoản trong công ty, xem lịch bận đồng nghiệp, lịch hẹn Kinh doanh hiện trong Lịch, đính kèm tài liệu | 🟡 | [N53](#n53): thử trên trình duyệt, chạy migration 0081 + 0082 dev + production, deploy |
| [N45](#n45) | QS ngành Sơn nước mới (mã nội bộ son2, hạng mục 3.2.2 Sơn nước, thay Sơn nước cũ `son`; bỏ 3.2.2.1 Sơn test): trường Sơn nước + 11 trường định mức / độ phủ, bảng màu sơn (Dulux) + 4 cột Mã màu / Màu / Hiệu ứng / Tên màu ở Bóc tách | 🟡 | [N45](#n45): kiểm việc thay Sơn nước cũ, thử trên app, deploy (migration 0073-0075, 0089, nhập bảng màu production) |
| [N46](#n46) | Quyền theo người tạo: admin chỉnh tài khoản A xem / sửa được những trường nào trên sản phẩm, công tác do tài khoản B tạo (và ngược lại) | 🟡 | [N46](#n46): deploy production (migration 0078) |
| [N47](#n47) | Thương hiệu được xem: admin đặt cho mỗi nhân viên / Admin phụ 3 mức theo từng thương hiệu (Ẩn / Thấy, không giá / Thấy, có giá) + mức mặc định (luôn thấy giá sản phẩm mình tạo) | 🟡 | [N47](#n47): deploy production (migration 0079, 0084, 0093) |
| [N44](#n44) | QS Nhập dữ liệu: bảng nhập hàng loạt chọn / xoá dòng, toàn màn hình, kéo thả + dán ảnh; thu gọn phần ghi nhận (phiếu IT #56, #50, #46, #39, #49) | 🟡 | [N44](#n44): deploy |
| [N30](#n30) | Loại dự án (Nhập dự án / chi tiết / lọc, migration 0068), Xuất xứ cho gạch, sửa SP chưa có mã, bảng SP chỉ hiện cột có dữ liệu, tab Nhà cung cấp trước Sản phẩm; Kinh doanh: nguồn "FB ...", tên KD phụ trách ở cột Chuyển tới (phiếu IT #38, #64, #1, #13, #12, #62, #16, #18) | 🟡 | [N30](#n30): deploy (cần migration 0067, 0068) |
| [N31](#n31) | Ô chọn dự án gõ để tìm, xếp tên A-Z (băng dự án, Sản phẩm trong dự án, Ghi danh vào dự án); nhãn Dezon.vn trên ảnh bìa không che chữ khi nhiều cột; Kinh doanh đính kèm video MP4/MOV (phiếu IT #77, #78, #79, #80, #84) | 🟡 | [N31](#n31): deploy |
| [N32](#xong-n32) | Bóc tách thêm nhiều biến thể cùng mã thành dòng riêng (dòng lưu id sản phẩm); Marketing Hiệu quả kênh: chọn thời gian giống bảng nhập (thêm Hôm nay / Hôm qua, 2026-12-07) + lọc lead theo sao / giá trị (chọn được nhiều mục, 2026-12-07); Kinh doanh lọc nhân sự theo vai trò (phiếu IT #81, #76, #75, #74) | ✅ | - |
| [N33](#n33) | Nhập dự án có ảnh + năm hoàn thiện; trang dự án thêm sản phẩm (mở Bóc tách) và thêm nhà cung cấp tay (dữ liệu nccThem); nhập file không mã vẫn ghi danh vào dự án (phiếu IT #51, #52, #53, #83, #68) | 🟡 | [N33](#n33): deploy |
| [N34](#n34) | Combo có sản phẩm đi kèm nhiều biến thể: chọn 1 biến thể / nhóm; Kinh doanh Hình đính kèm nhận video (phiếu IT #86, #85) | 🟡 | [N34](#n34): deploy |
| [N35](#n35) | QS Nhập dữ liệu: danh sách chờ tích chọn, báo dòng thiếu thông tin, lưu riêng dòng đã chọn, đưa dòng đã chọn về bảng nhập hàng loạt để sửa nhiều dòng (phiếu IT #57, #58, #59) | 🟡 | [N35](#n35): deploy |
| [N36](#n36) | QS Nhập dữ liệu: danh sách chờ lưu đồng bộ lên máy chủ theo tài khoản, đăng nhập máy khác vẫn thấy (/api/v1/import-drafts, migration 0069, phiếu IT #60) | 🟡 | [N36](#n36): deploy (cần migration 0069) |
| [N37](#n37) | Cột VAT (%) từng dòng ở Bóc tách (lưu extra.vatPct, để trống = theo VAT hạng mục / dự án); tổng VAT ở Bóc tách, Chi phí, Xuất báo giá (bản xem, tờ bìa, trang hạng mục, Excel) tính theo % từng dòng (phiếu IT #63) | 🟡 | [N37](#n37): deploy |
| [N38](#n38) | QS Nhập hàng loạt từ file: ô Tài liệu kỹ thuật / Thông số kỹ thuật / Hướng dẫn cài đặt / File bản vẽ kéo thả tệp, chọn tệp tải lên, dán link (phiếu IT #87) | 🟡 | [N38](#n38): deploy |
| [N39](#n39) | Danh sách sản phẩm > Trùng SP thêm nhóm nghi trùng: cùng tên + hạng mục, có bản không mã (nhập 2 lần từ 2 nguồn) để xem và đề xuất xoá (phiếu IT #66) | 🟡 | [N39](#n39): deploy |
| [N40](#n40) | Ngành Công tắc - ổ cắm thêm 2 hạng mục "Thiết bị đóng cắt" (CB / Aptomat: MCB, MCCB, RCBO, ELCB) và "Tủ điện / Vỏ tủ điện": 16 thông số mới (migration 0070), form nhập, nhập file theo mẫu Bang_Nhap_Lieu_Mau_CB_Va_Tu_Dien.xlsx (tự đổi tiêu đề "Mã SKU", "Số cực (Biến thể 1)"..., bỏ dòng "VD:"), file mẫu riêng theo hạng mục, panel chi tiết | 🟡 | [N40](#n40): deploy + migration 0070 |
| [N41](#n41) | Gom lô phiếu IT: chặn trùng tên dự án; nút Nhập Excel dự án (/api/v1/projects/excel-parse); Mã báo giá + Báo giá + link hồ sơ ở Thông tin cơ bản dự án; SP trùng mã khác thương hiệu / NCC tạo SP riêng (migration 0071); sửa hàng loạt SP không mã hết 409; ảnh SP nhận nhiều dạng link; link tài liệu thiếu https; hộp Tạo công ty không tự đóng khi bôi chữ; nút Khách đang phụ trách ở phạm vi lead; nút mục đích ở Đặt lịch hẹn (phiếu IT #82, #61, #20, #19, #15, #55, #2, #5, #45, #37, #6) | 🟡 | [N41](#n41): deploy + migration 0071 |
| [N25](#n25) | Kinh doanh: phân quyền theo từng khách hàng (nhân viên chỉ thấy khách được tích) | 🟡 | [N25](#n25): thử trên production |
| [N26](#n26) | Thông báo Lark theo lịch: nhiều kênh webhook / công ty, chọn nội dung + lịch gửi trong tuần | 🟡 | [N26](#n26): tạo kênh cho group thật trên production, theo dõi lần gửi tự động đầu; theo dõi mục "Sản phẩm được ghi danh vào dự án" + cột Link trên production; deploy bản sửa nút "Mở" + hộp "Nội dung cập nhật" (ai sửa, sửa gì, cũ -> mới, giá ẩn theo quyền), cột "Nội dung cập nhật" ở thẻ và Xem tất cả, API `GET /lark-reports/changes` (local 2026-12-06); deploy bản xem phiên bản báo giá từ link (`ver`) đúng khổ + xoá dự án xoá luôn lịch sử dự án (local 2026-12-06) |
| [N27](#n27) | Phân quyền cấp 4: mục nhỏ (cột, số liệu, khối) trong từng tab | 🟡 | [N27](#n27): deploy; các phân hệ ngoài QS |
| [N28](#n28) | Kinh doanh - Huấn luyện tư vấn: AI đóng vai khách, nhân viên luyện nói chuyện bằng giọng, xong được chấm điểm | 🟡 | [N28](#n28): thử với Google thật + micro thật, deploy |
| [N29](#n29) | Phân quyền theo hạng mục: ẩn cả hạng mục hoặc chọn cột hiện theo từng hạng mục ở Bóc tách, Chi phí, Xuất báo giá | 🟡 | [N29](#n29): thử trên production |
| [N15](#n15) | Báo lỗi từ Dezbot: chụp màn hình, vẽ đánh dấu, gửi phòng IT thành phiếu, theo dõi tiến độ | 🟡 | [N15](#n15): thử luồng chụp trên app, lưu máy chủ |
| [N48](#n48) | Trang IT dạng bàn xử lý yêu cầu (hàng đợi, danh sách / bảng, khung chi tiết); Báo lỗi sửa nét vẽ / chữ đã ghi, chọn "Người sửa lỗi" | 🟡 | [N48](#n48): thử hết trên app, deploy |
| [N49](#n49) | Tăng tốc mở QS: `GET /bootstrap` có stamp, tải song song, đệm, mount panel dần (mở từ link Lark 13,4 s -> 1,5 s ở local) | 🟡 | [N49](#n49): đo trên production, deploy |
| [N54](#n54) | Dezbot QS hỏi đáp bằng Gemini, trả lời về mọi tab QS (theo đúng quyền xem của người hỏi); đề xuất sửa / thêm / xoá có xác nhận | 🟡 | [N54](#n54): thử với khoá thật (cả đề xuất sửa), chọn model theo công ty, deploy |
| [N56](#n56) | Bảng điều khiển QS và Mua hàng tải gộp: máy chủ trả số liệu mọi dự án trong 1 lần thay vì gọi từng dự án | 🟡 | [N56](#n56): deploy |
| [N57](#n57) | Ngành Cửa nội thất (cửa giấu khuôn + phụ kiện cửa, đề mục 3.2.8.2) theo file mẫu An Cường: Nhập dữ liệu, Danh sách sản phẩm, Bóc tách | 🟡 | [N57](#n57): thử trên app, deploy |
| [N55](#n55) | Phân loại người dùng (Tổ chức / Cá nhân / Người dùng cuối, mỗi công ty một loại): nhãn, lọc, thống kê, gói tính năng mặc định theo loại, trang Đăng ký tự phục vụ | 🟡 | [N55](#n55): duyệt giao diện, máy chủ lưu phân loại + áp gói theo loại, verify đăng ký chờ duyệt ([M17.6](#m17-6)), deploy |
| [N58](#n58) | Trang riêng cho khách mua hàng (Người dùng cuối) | ⬜ | [N58](#n58) |
| [N59](#n59) | Chia sẻ dự án / nhà cung cấp của Dezon cho từng công ty (chỉ xem) | 🟡 | [N59](#n59) |
| [N60](#n60) | Phạm vi Danh sách sản phẩm theo tài khoản (tất cả / chỉ SP mình nhập / không thấy, bật tắt Kho SP Dezon) | 🟡 | [N60](#n60) (còn thử trình duyệt, migration 0097 production) |
| [N61](#n61) | Dezon Pro duyệt SP + NCC của công ty con ở trang Yêu cầu, duyệt xong đưa vào kho Dezon | 🟡 | [N61](#n61) (còn thử trình duyệt, migration 0100 production) |
| [N62](#n62) | Tạo tài khoản nhà cung cấp ở Quản trị Dezon Pro, tạo xong nhập sản phẩm ngay | 🟡 | [N62](#n62): deploy + migration 0104 |
| [N63](#xong-n63) | Duyệt dự án của công ty lên Danh sách dự án, duyệt xong mọi công ty xem được (không có khách hàng và giá) | ✅ | - |
| [N64](#xong-n64) | Tăng tốc tải trang: tách mỗi trang một gói JS, tải khi mở | ✅ | - |
| [N65](#xong-n65) | Chỉ định sản phẩm kho Dezon cho tài khoản nhà cung cấp theo nhà cung cấp + thương hiệu | ✅ | - |
| [~~N66~~](#n66) | ~~Kinh doanh - trang khách: bước tiếp theo bắt buộc khi ghi nhận, cột Việc tiếp theo, gợi ý chuyển bước theo checklist, 1 ô Phạm vi + AI điền số liệu~~ (bỏ, 2026-12-23) | - | - |
| [N67](#n67) | Nhà cung cấp ghi danh sản phẩm vào dự án Dezon / dự án chung của công ty khác, Super Admin / Dev duyệt | 🟡 | [N67](#n67): thử trên app (đã deploy 2026-12-23) |
| [N68](#n68) | Nhà cung cấp thêm nhà cung cấp vào dự án Dezon / dự án chung của công ty khác, Super Admin / Dev duyệt | 🟡 | [N68](#n68): migration 0109, thử trên app, deploy |
| [N69](#n69) | Marketing > Nhiệm vụ: Head giao việc cho thành viên, lưu ở máy chủ | 🟡 | [N69](#n69): reach / tương tác, tab Lịch; chạy migration 0110 đến 0114, 0124, 0125 khi deploy |
| [N70](#xong-n70) | Marketing > Hiệu suất: số thật từ việc ở tab Nhiệm vụ và khách ở Kinh doanh, thay số mẫu | 🟡 | [N70](#n70): xong code 6/6 lát, còn chạy lệnh nhập việc Lark vào database đang dùng; chạy migration 0116 đến 0119 khi deploy |
| [N71](#n71) | Marketing > Chi phí: quản lý chi phí bằng số thật, lưu ở máy chủ | 🟡 | [N71](#n71): thử với lương thật |
| [N72](#xong-n72) | Marketing > Nhân sự & thiết lập: nhân sự, lương, KPI Ads, thiết bị, phần mềm lưu ở máy chủ | ✅ | - (xong 5/5 lát; chạy migration 0115, 0120 đến 0123 khi deploy) |
| [N6](#xong-n6) | Kinh doanh, Quản lý thiết kế, Quản lý dự án chạy dữ liệu thật (API Go + PostgreSQL), liên kết với nhau | 🟡 | [N6](#n6): thử trên dữ liệu thật, phần còn dữ liệu mẫu |
| [N8](#xong-n8) | Chat realtime MVP: đăng nhập số điện thoại + OTP, danh bạ, kết bạn, chat 1-1 / nhóm, đã gửi / đã nhận / đã xem, online, đang soạn tin, push | 🟡 | [N8](#n8): thấy thông báo push trên Chrome thường, người dùng thử, triển khai production; [N8.1](#n8-1) SMS thật, [N8.2](#n8-2) FCM / APNs, [N8.3](#n8-3) giai đoạn 2-3 (giai đoạn 2 đã code: tệp, trả lời / chuyển tiếp / thu hồi / sửa, reaction, tìm kiếm, đa thiết bị + QR - còn thử trên trình duyệt; còn gọi, E2E), [N8.4](#n8-4) đăng nhập / kết bạn bằng email, [N8.5](#n8-5) chat nhóm nâng cao (đã code, còn thử trên trình duyệt) |

---

## 2. Backlog

### 2.1 Làm được ngay

| Mã | Tính năng | App | Trạng thái |
|---|---|---|---|
| <a id="m14-2"></a>M14.2 | Đăng nhập một lần cho cả web (màn đăng nhập chung ở mọi trang, bỏ khung đăng nhập riêng của QS / Kinh doanh / Thiết kế / Dự án / HR, đồng bộ đăng xuất giữa các tab) + phân quyền từng trang trên sidebar (form Thêm / Sửa tài khoản có nhóm "QS Pro" và "Các trang"; nhân viên chỉ thấy trang được tick, gõ thẳng đường dẫn bị chặn; admin / super thấy hết; Cài đặt luôn hiện) + Chat dùng tài khoản Dezon Pro (`POST /api/v1/chat/auth/dezon`, bỏ OTP / QR / đa tài khoản ở giao diện, cần quyền "chat", tự kết bạn đồng nghiệp cùng công ty, refresh kiểm lại quyền; migration 0045, 0046). Đã code + build + test Go (có DB thử), còn thử trên app thật | Toàn hệ thống | 🟡 |
| <a id="m14-3"></a>M14.3 | Cài đặt > Admin: bổ nhiệm tài khoản vào cơ cấu tổ chức HR - nút "Bổ nhiệm" trên từng tài khoản (công ty đang làm việc) mở hộp chọn phòng ban / đơn vị (cây đơn vị của Nhân sự > Cơ cấu tổ chức), chức danh, quản lý trực tiếp, làm trưởng đơn vị; tài khoản chưa có hồ sơ thì tạo hồ sơ mới (NVxxx) hoặc gắn hồ sơ có sẵn; lưu thẳng vào HR (`POST /hr/employees`, `/hr/org`, `/hr/security/user` - không thêm route), tên phòng ban của tài khoản đổi theo; cột "Bổ nhiệm" (đơn vị · chức danh · Trưởng) trong bảng tài khoản, nút mở Cơ cấu tổ chức (HR). Đã code + build + mở thử hộp trên app (chưa lưu thử vì database local chưa có đơn vị HR) | Admin | 🟡 |
| <a id="m14-4"></a>M14.4 | Cài đặt > QS Pro: tách thẻ Yêu cầu xóa sản phẩm + Yêu cầu mua hàng + Đề xuất mua hàng khỏi Admin sang mục riêng "Yêu cầu", thẻ Nhật ký hoạt động sang mục riêng "Nhật ký hoạt động"; nhóm "Siêu quản trị viên" (chỉ super) gồm Công ty + "Tài khoản siêu quản trị viên" (tài khoản super tách khỏi bảng Admin); mỗi thẻ có nút thu gọn (nhớ theo trình duyệt) (cùng dữ liệu / quyền admin; thông báo yêu cầu xoá / đơn mua hàng / đề xuất mở thẳng mục Yêu cầu) - đã build, chưa xem trên trình duyệt | Admin | 🟡 |
| <a id="m14-5"></a>M14.5 | Phân cấp quản trị tài khoản: chỉ quản trị hệ thống (super) tạo / sửa / đặt MK / khoá / xoá tài khoản quản trị công ty (admin); admin công ty chỉ tạo và phân quyền nhân viên của công ty mình, tự sửa / đặt MK cho chính mình, không tự đổi vai trò (máy chủ chặn ở `users/service_gated.go`, hàm lõi giữ như bản Node; giao diện ẩn lựa chọn / thao tác tương ứng). Kèm: hộp Thêm / Sửa tài khoản dạng từng bước, hộp Chi tiết tài khoản, bộ chọn Cột hiển thị bảng tài khoản, mục Yêu cầu / Nhật ký theo từng công ty (số yêu cầu / số hoạt động trên thẻ, lọc theo nhân viên), dải Thoát chế độ xem ở mọi trang. Đã code + build + test Go (có DB thử), còn thử trên app thật | Admin | 🟡 |
| <a id="m14-6"></a>M14.6 | Duyệt sản phẩm theo phân cấp: sản phẩm chưa duyệt bị ẩn khỏi Bóc tách và không đưa vào bóc tách được từ bất cứ đâu (máy chủ chặn thêm dòng: `takeoff.AddLineGated`); quyền duyệt: quản trị hệ thống luôn được, giao cho từng admin công ty (`users.has_product_approval`, migration 0051, công tắc trong hộp Sửa tài khoản), admin được giao mới cấp `sp_duyet` cho nhân viên; bỏ trường hợp nhân viên chưa cấu hình quyền vẫn duyệt được; 0051 duyệt sẵn toàn bộ sản phẩm cũ; route `/product-approval-rights`, `/users/product-approvers`, `/users/:id/product-approval`. Đã code + build + test Go (có DB thử), còn thử trên app thật Gộp vào src_N + deploy production 2026-11-27 (67f277f, migration 0051 duyệt sẵn 2539 SP chờ duyệt, 0052, 0057); chưa cấp quyền N21 cho ai (access_grants rỗng = cách cũ), còn thử trên production | Toàn hệ thống | 🟡 |
| <a id="m14-7"></a>M14.7 | Vai trò Admin (subadmin): tạo + phân quyền nhân viên trong phạm vi quyền của mình - vai trò mới `subadmin` (nhãn "Admin", migration 0057) giữa nhân viên và quản trị công ty: chỉ tạo / sửa / đặt MK / khoá / xoá / phân quyền tài khoản nhân viên của công ty mình, không cấp quá quyền của chính mình (ma trận N21, `sp_duyet`, `da_duyet`, mức sửa sản phẩm), không quản lý nhân viên có quyền lớn hơn mình, không đặt "Theo mặc định cũ"; không sửa cài đặt công ty, không tạo / sửa quản trị công ty / Admin khác, không tự đổi vai trò / quyền; quyền dữ liệu của chính nó như nhân viên; quyền nhân viên do nó cấp tự cắt theo quyền của nó. Chỉ qua REST `/api/v1/users*`, `/users/:id/access` (cổng `/api/admin*` giữ chỉ admin). Cài đặt > Admin hiện mục Admin cho vai trò này, ẩn Yêu cầu / Nhật ký hoạt động. Code + test xong, đã migrate bản ở máy; còn thử trên trình duyệt Gộp vào src_N + deploy production 2026-11-27 (67f277f, migration 0051 duyệt sẵn 2539 SP chờ duyệt, 0052, 0057); chưa cấp quyền N21 cho ai (access_grants rỗng = cách cũ), còn thử trên production | Toàn hệ thống | 🟡 |
| <a id="m14-8"></a>M14.8 | Vai trò tuỳ chỉnh (chỉ quản trị hệ thống): tạo / sửa / xoá vai trò riêng có tên, vai trò gốc (admin / subadmin / staff), thứ tự và bộ quyền đầy đủ (module > tab > thao tác > mục nhỏ, như ma trận phân quyền); `GET /api/v1/access/roles` trả `{roles:[{id,name,baseRole,grants,sortOrder,userIds}]}`; tài khoản gắn vai trò có quyền = trần công ty ∩ quyền vai trò, sửa quyền vai trò áp cho mọi tài khoản đang gắn; `PUT /api/v1/users/:id/access` trả 409 với tài khoản gắn vai trò (sửa ở vai trò). Đang code (2026-12-14, local), chưa thử trên trình duyệt | Admin | 🟡 |
| <a id="m14-9"></a>M14.9 | Tài khoản "Chưa thuộc công ty": tài khoản được phép không gắn công ty (không đăng nhập được, hiện ở nhóm riêng để quản trị hệ thống gán lại); đổi lại quy tắc "mọi tài khoản bắt buộc thuộc một công ty" ghi ở [mục 5](#xong-14) ngày 2026-12-10. Đang code (2026-12-14, local), chưa thử trên trình duyệt | Admin | 🟡 |
| <a id="m14-10"></a>M14.10 | Quản trị hai cấp ở Cài đặt > Siêu quản trị viên, hai mục riêng (tách 2026-12-15): "Quản trị Dezon Pro" (`/admin`, `?tab=qs-dezonpro`) gồm ba cột Super Admin, Dev, Mod (nhân viên Dezon Pro, mỗi người một tài khoản đuôi `.dezonpro`, được giao một số hoặc mọi công ty, đổi công ty ngay trên thanh trên cùng) và khối "Quyền truy cập mặc định" (MarkUp 2026-12-15: trần quyền công ty mới, tự điền ở bước Phân quyền khi tạo công ty; nhóm quyền theo phòng ban; gói tính năng công ty mới, có gói riêng theo loại; giao diện và cài đặt chung); mục "Công ty" là Quản lý công ty, đi theo bước (MarkUp 2026-12-15): chọn công ty ở lưới thẻ (lọc theo phân loại) -> trang công ty (Thông tin: xem dữ liệu, sửa, tính năng, xoá) -> trang Phân quyền (vai trò x tài khoản của riêng công ty đó, kèm cột Chưa thuộc công ty để chuyển tài khoản giữa công ty). Bảng phân cấp (2026-12-15, mới có giao diện, chờ duyệt rồi làm máy chủ): Super Admin, Dev (không đụng Super Admin; máy chủ đã có 2026-12-17: cờ `users.is_dev` migration 0096, khoá `dev` của tài khoản, chặn Dev tạo / sửa / khoá / xoá Super Admin, test Go + DB thử; thử API ở local 2026-12-17: Super tạo Dev đúng loại, Dev tạo Dev được, Dev tạo / sửa Super Admin bị chặn 403; chưa có nút đổi Dev <-> Super Admin trên giao diện), Mod (2026-12-17 local: Mod quản lý tài khoản Admin / Nhân viên ở công ty được giao, tạo Mod khác trong phạm vi công ty của mình; không tạo mới Admin phụ; đã thử API), Mod (tạo Admin / Nhân viên ở công ty được giao); cấp công ty chỉ tạo Admin, Nhân viên (Admin phụ cũ không tạo mới). Đã thử trên trình duyệt (local, 2026-12-14); cần migration 0091; chưa commit, chưa deploy | Admin | 🟡 |
| <a id="m17-4"></a>M17.4 | Cài đặt > Quản lý công ty: ma trận công ty × vai trò (mỗi ô là danh sách tài khoản của công ty theo vai trò gốc hoặc vai trò tuỳ chỉnh [M14.8](#m14-8), thêm nhóm "Chưa thuộc công ty" [M14.9](#m14-9)). Đang code (2026-12-14, local), chưa thử trên trình duyệt | Admin | 🟡 |
| <a id="m17-5"></a>M17.5 | Kéo thả tài khoản trong ma trận công ty × vai trò ([M17.4](#m17-4)): kéo sang ô khác để chuyển công ty và / hoặc vai trò (kể cả về "Chưa thuộc công ty"); tài khoản sang vai trò tuỳ chỉnh nhận quyền theo vai trò đó. Đang code (2026-12-14, local), chưa thử trên trình duyệt | Admin | 🟡 |
| <a id="m17-6"></a>M17.6 | Đăng ký tự phục vụ chờ duyệt + cột Khách hàng / Người phụ trách ở Cài đặt > Quản lý công ty (2026-12-15): trang `/dang-ky` gửi `POST /api/v1/auth/register` (công khai, giới hạn theo IP, quá nhiều lần báo "Gửi quá nhiều lần, thử lại sau ít phút") tạo công ty chưa kích hoạt, trạng thái chờ duyệt, Khách hàng = người điền đăng ký, kèm tài khoản Admin của công ty; tài khoản chưa đăng nhập được tới khi duyệt ("Đăng ký đang chờ Dezon duyệt"). Super duyệt / từ chối (`POST /api/v1/companies/:id/approve`, `/reject`): duyệt thì kích hoạt công ty, Người phụ trách = người duyệt (công ty tạo tay: người tạo); bảng công ty thêm cột Khách hàng, Người phụ trách, trạng thái Chờ duyệt / Đã từ chối. Migration 0092 (`companies.registrant_name`, `manager_username`, `approved_at`, `registration_status`). Áp gói + trần quyền theo loại từ Quản trị Dezon Pro (2026-12-16): công ty đăng ký nhận tính năng, giới hạn người dùng, trần quyền của hạng mục mình (`newCompany.theoLoai[loai]`, thiếu thì gói chung `newCompany`; trần quyền chỉ đặt riêng theo loại, loại chưa đặt dùng quyền theo gói tính năng - đã bỏ "Trần quyền chung" 2026-12-16), nên sau khi duyệt chỉ thấy đúng các quyền Quản trị Dezon Pro đặt cho loại đó. Đang code (local), chờ verify: test Go, build, thử trình duyệt | Admin | 🟡 |
| <a id="m17-7"></a>M17.7 | Gộp mục Cài đặt "Admin" vào "Công ty" (2026-12-21): super quản lý tài khoản (tạo, sửa, phân quyền, bổ nhiệm, đặt mật khẩu, khoá, xoá) ở bước "Người dùng" của từng công ty, có trang "Chưa thuộc công ty"; admin công ty, admin phụ, Mod thấy mục "Công ty" chỉ gồm công ty của mình; Super Admin, Dev, Mod chỉ hiện ở Quản trị Dezon Pro. Bảng điều khiển chỉ hiện dự án của công ty mình, dự án Dezon chia sẻ nằm ở Danh sách dự án (bật riêng ở [N59](#n59)). Bỏ bước "Tính năng" của hộp công ty: phân hệ suy từ bước Phân quyền, công tắc kho SP Dezon chuyển sang Chia sẻ Dezon. Đã thử trên trình duyệt ở local (super, admin công ty). Còn: thử lưu Bổ nhiệm (công ty có cơ cấu HR) và tài khoản Mod, deploy | Admin | 🟡 |
| <a id="m8-4"></a>M8.4 | Xuất báo giá - dàn trang A4 ngang: mọi trang cùng cỡ chữ gốc (chia trang theo chiều cao dòng đo thật thay vì thu nhỏ chữ), khối tổng ở cuối bảng hạng mục tờ bìa (1 module: tổng · chiết khấu · VAT · tổng gồm VAT + bằng chữ; Tuỳ biến > Khối tổng: nền 3 kiểu dòng, cỡ chữ, font), tờ bìa dài tự sang trang "(tiếp)", Tuỳ biến tiêu đề cột (nền, màu chữ, cỡ, font) + khung & nét áp cả hàng tiêu đề, Lưu làm mặc định / ô nhanh (1)(2)(3) áp được lên bản xem trước, VAT theo hạng mục (ô VAT ở đầu bảng Bóc tách, projData vatHm; báo giá cộng VAT theo % từng hạng mục, đầu trang mỗi hạng mục có Chưa VAT · VAT · Thành tiền (VAT); Excel: tờ bìa thêm VAT + Tổng gồm VAT, sheet hạng mục thêm VAT + Thành tiền (VAT)), tiến độ thanh toán + ghi chú + ô ký thành trang bìa sau (trang cuối riêng), thanh sheet ở chân vùng xem (mỗi phần / hạng mục 1 thẻ kèm khoảng trang, bấm nhảy tới trang đầu), mức 100% = trang rộng đúng khung xem. Đã code + build + thử dữ liệu giả, còn thử trên app thật; Excel chưa theo bố cục tờ bìa / trang bìa sau mới; Phần thô vẫn chia theo số dòng | User | 🟡 |
| <a id="m10-3"></a>M10.3 | Danh sách sản phẩm: chọn chế độ xem Bảng · Lưới thẻ · Danh sách (nhớ trong máy, `qs_splayout`; dạng thẻ có ảnh, giá, duyệt, yêu thích, thêm vào dự án, chọn nhiều) + tiêu đề bảng đồng bộ kiểu Bóc tách (IN HOA, căn giữa, xuống dòng, nút phễu mở menu sắp xếp / ẩn cột) + thanh công cụ / hàng chọn cột / bảng tách thành module riêng, thanh công cụ 1 dòng tự gọn khi hẹp (Yêu thích chỉ biểu tượng, "Tất cả" không lặp tên hạng mục). Đã code + build (`SpCards.jsx`, `list.css`), còn thử trên app thật | User | 🟡 |
| <a id="m10-5"></a>M10.5 | Modal Thông tin sản phẩm: nút "Ghi danh vào nhiều dự án" (tìm + tick nhiều dự án, số lượng, Lưu; trùng SP thì cộng số lượng, không thì thêm vào Chưa phân tầng). Đã code + build, còn thử trên app thật | User | 🟡 |
| <a id="m11-x"></a>M11.x | Nhập dữ liệu: panel Sản phẩm vừa nhập sang cột trái (rộng như cột trái các tab) + dashboard "Ghi nhận dữ liệu nhập" (kỳ Hôm nay / Tuần / Tháng / Quý / Năm / Tuỳ chọn, lọc Người nhập / Người duyệt / Thương hiệu, KPI, biểu đồ cột, top người nhập). Đã code + build, còn thử trên app thật | User | 🟡 |
| <a id="m10-4"></a>M10.4 | Danh sách sản phẩm: bộ cột theo hạng mục - dải chip / "Hiện tất cả cột" chỉ có cột của ngành trong hạng mục (Thiết bị điện = đèn + công tắc; hạng mục chưa có bộ thông số như Thạch cao, Cửa chỉ còn 25 cột chung thay vì 135; lọc "Hạng mục SP" = 1 loại có bộ thông số riêng như Bồn cầu, Lavabo, Ổ cắm thì chỉ còn thông số của loại đó); mỗi hạng mục nhớ cột đang hiện riêng (`qs_spcolcfg.byNode`, hạng mục chưa lưu thì dùng bộ theo ngành như cũ); bộ cột tự đặt tên và nút nhanh (1)(2) chỉ hiện ở hạng mục lúc tạo (bộ / nút cũ chưa gắn hạng mục chuyển về "Tất cả hạng mục"); bộ "Của tôi" vẫn theo tài khoản, dùng chung; khung "Chọn nhanh cột" bỏ bộ "Hiện tất cả cột" (trùng nút Hiện tất cả ở dải chip). Đã code + build (`ProductList.jsx`, `spModel.js`), còn thử trên app thật | User | 🟡 |
| <a id="m9-2"></a>M9.2 | Mua hàng: nút Edit trên thẻ nhà cung cấp (phòng mua hàng) - thêm hàng tay (tên · ĐVT · SL · đơn giá · ghi chú; cộng vào tổng / VAT / kế hoạch thanh toán và gửi kèm đơn NCC, ghi chú dòng nằm ở ô khu vực của dòng đơn), thêm / đổi tên / xoá cột tự đặt (giá trị từng dòng gửi kèm đơn ở ô khu vực), ghi chú riêng cho NCC (nối vào ghi chú đơn). Lưu ở projData `mhExtra` (thêm khoá vào danh sách cho phép của server Go). Đề xuất chiết khấu không gồm hàng thêm tay. Đã code + build + thử phép tính đơn, còn thử trên app thật | User | 🟡 |
| <a id="m2-1"></a>M2.1 | Danh sách dự án (Bảng điều khiển, dạng thanh): cột "Phụ trách" - nhân sự phụ trách từng dự án (ô tròn chữ cái đầu, 1 người kèm tên); quản trị bấm "+" gõ tìm + tích chọn nhiều nhân sự, ghi ngay vào dữ liệu công ty `__cty` khoá `daPhuTrach` (thêm khoá vào danh sách cho phép của server Go), người khác chỉ xem. Trang Thông tin dự án: cột trái "Báo cáo" - Nhân sự dự án 3 vai trò (Quản lý = cột Phụ trách · Người điều phối · Người thực hiện; `daPhuTrach[mã] = {ql, dp, th}`, bản cũ dạng mảng = Quản lý) + Báo cáo dự án (trạng thái, tiến độ, ngày tạo, số bản nháp, KTS, dòng SP, giá trị báo giá, lợi nhuận, NCC). Đã code + build + test Go, còn thử trên app thật; chưa lọc "Dự án của tôi" theo cột này | User | 🟡 |
| <a id="m8-5"></a>M8.5 | Xuất báo giá - khổ in A4 / A3 × ngang / dọc (`bgCfg.kho`, cột trái trên nút xuất): trang xem trước, chia trang theo chiều cao, thu phóng Vừa khung và cửa sổ in / PDF theo khổ. (2026-12-14, local) Sửa bản in: máy in dùng giấy khác khổ chọn (Letter, có lề) không còn tờ trắng xen kẽ, không cắt mép phải; file Excel: đủ tên font (hết vỡ dấu tiếng Việt ở WPS), trang in A4 vừa bề ngang, dòng / cột vừa chữ, ảnh đúng tỉ lệ, số lẻ, màu sơn, chiết khấu + VAT tờ bìa, tên sheet theo hạng mục; người chỉ có quyền Xuất cũng xuất được. Đã thử bằng báo giá thật ở local, còn: in qua hộp thoại in thật, deploy; file Excel luôn A4, chưa theo khổ A3 | User | 🟡 |
| <a id="m9-3"></a>M9.3 | Mua hàng: VAT riêng từng nhà cung cấp (chân bảng NCC: Tổng (chưa VAT) · VAT (%) ô nhập + nút xổ 10 / 8 / 5 / 0% + về VAT dự án · Tổng (VAT); lưu `mhExtra[ncc].vat`, chưa đặt = VAT dự án), tổng / kế hoạch thanh toán / đơn + đề xuất gửi NCC theo VAT riêng. Đã code + build, còn thử trên app thật | User | 🟡 |
| <a id="m9-4"></a>M9.4 | Trang Mua hàng - tab "Bảng điều khiển" (thay dữ liệu mẫu): gom thông tin mua hàng từ QS (đơn mua hàng + đề xuất CK / TT mọi dự án), Quản lý thiết kế và Quản lý dự án (phiếu mua hàng trong công việc) về 1 danh sách chỉ đọc; dáng Bảng điều khiển QS (cột trái: Giá trị mua hàng theo bộ phận / trạng thái, Cần xử lý, Nhà cung cấp; thanh danh sách nền xanh đậm, không tiêu đề, lọc nguồn / trạng thái / thời gian (menu kỳ + nhanh Ngày / Tháng / Quý, theo ngày phiếu, áp cả cột trái) / tìm; số tổng 1 dòng), 2 cách xem: Theo dự án (mặc định, bấm dự án xổ các phiếu của dự án) / Từng phiếu; bấm phiếu xem chi tiết + dòng hàng tại chỗ, nút mở trang gốc. Tải từ trình duyệt (gọi API từng dự án, 4 lệnh song song), chưa có API gom phía máy chủ. Kích thước / cỡ chữ đồng bộ Bảng điều khiển QS (cùng zoom .675, cột trái 440, hàng tiêu đề cột 76, chữ 13 / 11). Đã code + build + thử giao diện với API giả lập, còn thử trên app thật | User | 🟡 |
| <a id="m5-5"></a>M5.5 | Phân quyền cột giá mới của công tác - phần còn lại: form Nhập dữ liệu ngành công tác phần thô chưa có mục quyền cho Đơn giá / CK khách (tab import trong `catalog.json`); băng dự án tính Lợi nhuận với giá vốn = 0 khi tài khoản bị ẩn giá vốn (có từ trước, cả Bóc tách thường). Đã xong: máy chủ cắt giaNCC / ckNT / mkPct / _ttCost ở dòng Phần thô dự án và không cho ghi đè, CK khách theo quyền Đơn giá, cột Thành tiền giá đại lý / Markup / Margin / Lợi nhuận ở Bóc tách cần thêm quyền Giá đại lý (2026-12-04, local) | User | 🟡 |

### 2.2 Tính năng mới

| Mã | Tính năng | App | Trạng thái |
|---|---|---|---|
| <a id="n8"></a>N8 | Chat realtime MVP (đăng nhập số điện thoại + OTP, danh bạ, kết bạn, chat 1-1 / nhóm, đã gửi / đã nhận / đã xem, online, đang soạn tin, push): đã code ở máy phát triển 2026-10-30 - migration 0018 (9 bảng `chat_*`, tài khoản chat riêng, không theo công ty), module Go `chat` (REST `/api/v1/chat/...` + WebSocket `/api/v1/chat/ws`, quyền `rpc.SelfAuth`), Web Push VAPID (`platform/webpush`), trang Chat React nối máy chủ thật (giữ Dezbot); đã thử ở máy phát triển (xem [mục 5](#xong-n8)). Còn lại: thấy thông báo push hiện lên trên Chrome thường (headless chỉ kiểm được tới FCM nhận gói, 201), người dùng thử, production: đã lên dezon.tech 2026-11-05 (migration 0018-0023) nhưng TẮT tệp chat (`CHAT_S3_ENDPOINT=` trống) vì chưa có bản ghi DNS `s3.dezon.tech`; còn bật tệp chat, kiểm WebSocket qua Caddy, `/chat-sw.js`. Tài liệu: `backend/docs/API.md` mục 2.1 "Chat", `docs/02-ky-thuat/database/decisions.md` D-15. (2026-12-15) Hộp "Tin nhắn mới" hiện đồng nghiệp cùng công ty (kèm phòng ban, ai chưa vào Chat hiện mờ; `GET /api/v1/chat/colleagues`), rồi bạn bè khác; nhắn được cả đồng nghiệp chưa vào Chat (tạo sẵn tài khoản chat, cần quyền Chat; `POST /api/v1/chat/colleagues/:qs_user_id/direct`); bạn bè khác chỉ còn người có tài khoản Dezon Pro; tạo nhóm chọn đồng nghiệp trước - test Go (database thử) + build, còn thử trên app | Toàn hệ thống | 🟡 |
| <a id="n8-4"></a>N8.4 | Chat ([N8](#n8)): đăng nhập / thêm tài khoản bằng email (mã OTP 6 số gửi qua email, SMTP `SMTP_*`; chưa cấu hình thì mã ghi vào log) bên cạnh số điện thoại; tìm người dùng và gửi lời mời kết bạn bằng email. Tài khoản email là tài khoản riêng (chưa liên kết với tài khoản số điện thoại). Đã code + test API ở máy phát triển 2026-11-02 (xem [mục 5](#xong-n8)); còn thử giao diện trên trình duyệt, cấu hình SMTP thật (mailer mới có AUTH PLAIN), chạy migration 0019 ở database dev / production | Toàn hệ thống | 🟡 |
| <a id="n8-5"></a>N8.5 | Chat nhóm nâng cao ([N8](#n8), `backend/CHAT.md` mục 9): "Đã xem bởi N người" + danh sách đã xem / đã nhận, ghim tin nhắn (tối đa 5, migration 0021) đã code 2026-11-02; @nhắc tên, ảnh đại diện + mô tả nhóm, link mời vào nhóm (có duyệt), quyền quản trị (chuyển trưởng nhóm, giải tán, chỉ quản trị được nhắn / sửa thông tin / thêm người) đã code 2026-11-03 (migration 0022, xem [mục 5](#xong-n8)). Còn lại: thử giao diện trên trình duyệt; `data-dictionary.md` / `erd.md` cho 0021-0022; route ghim tin trong bảng `API.md` | Toàn hệ thống | 🟡 |
| <a id="n9"></a>N9 | HR: còn gửi phiếu lương qua email / chuyển khoản lương, gửi thư mời phỏng vấn, tự đăng tin lên kênh tuyển dụng (cần SMTP / tài khoản kênh 🔑); 2FA, SSO, giới hạn IP; tích hợp máy chấm công (cần API thiết bị 🔑); đã triển khai lên dezon.tech 2026-11-05 (migration 0024-0035; nhánh `src_N` đã có 0018-0023 của Chat nên HR đánh số từ 0024) | User | 🟡 |
| <a id="n12"></a>N12 | Trang "Nhà thiết kế" (nút trên thanh đầu QS, trước Nhà cung cấp; quyền = tab Dự án): 2 tab con Kiến trúc sư / Studio, gom từ cột Kiến trúc sư / Công ty của dự án + đối tác ở tab Đối tác của nhà cung cấp; thẻ: số dự án, nhà cung cấp đã dùng, tổng báo giá; chi tiết: Hồ sơ / Dự án / Nhà cung cấp đã dùng / Thương hiệu tin dùng; nút "Tạo hồ sơ" (hộp gần toàn màn hình: ảnh / logo, Kiến trúc sư / Studio, thông tin cơ bản theo loại, liên hệ, mạng xã hội, quan hệ hợp tác + đánh giá sao, chuyên môn dạng chip, giới thiệu; KTS có "Quá trình làm việc" kiểu LinkedIn - lưu dữ liệu công ty `ntkInfo`), sửa / xoá hồ sơ ở trang chi tiết. Đã code + build, còn thử trên app thật | User | 🟡 |
| <a id="n11"></a>N11 | Trang "Nhà cung cấp" (nút trên thanh đầu QS): nhà cung cấp = thương hiệu trong danh mục; lưới / danh sách thẻ (ảnh ghép sản phẩm, ngành hàng, số sản phẩm, khoảng giá, số dự án đang dùng), lọc ngành hàng, tìm; trang chi tiết tab Sản phẩm (lọc hạng mục, ô tìm sản phẩm theo tên / mã / hạng mục không dấu, bấm sản phẩm mở hộp Thông tin sản phẩm - ảnh, thông số, tài liệu - rồi mới Thêm vào dự án / Ghi danh) / Dự án đang dùng / Nhà phân phối / Giới thiệu / Đối tác ("Được tin dùng bởi" KTS, studio…; gợi ý từ KTS + studio của dự án đang dùng) / Catalogue (kéo thả file / cả thư mục, chọn file, chụp ảnh, dán Ctrl+V file / ảnh / link, dán link nhận biết Google Drive / OneDrive / Dropbox / flipbook, lấy từ tài liệu kỹ thuật của sản phẩm cùng thương hiệu; hàng đợi tải lên, lọc theo loại) - hồ sơ lưu dữ liệu công ty `nccInfo`. Đã code + build, còn thử trên app thật | User | 🟡 |
| <a id="n10"></a>N10 | Trang "Danh sách dự án" dạng lưới thẻ (tham khảo dezon.vn/du-an): ô tìm, lọc Nền tảng / Trạng thái / Khu vực / Phân khúc, chip "Dự án có báo giá"; bấm thẻ mở trang chi tiết dự án (ảnh ghép từ ảnh sản phẩm, bảng thông tin, tab Thông tin / Hình ảnh (ảnh gom theo phòng, mỗi phòng 1 dải ảnh cuộn ngang như dezon.vn; ảnh lưu `{url, phong}` trong `anhDuAn`; thêm ảnh bằng chọn ảnh / chọn thư mục (thư mục con = phòng) / kéo thả file, thư mục / Ctrl+V / dán link / ảnh sản phẩm trong dự án / chụp ảnh) / Sản phẩm / Nhà cung cấp / Dự án liên quan, nút Mở ở Bóc tách); liên kết từ bảng Ghi danh nhiều dự án (có nút "Ghi danh dự án mới": tạo dự án rồi ghi danh SP vào đó); nút "Nhập dự án" mở trang nhập đủ trường (chỉ thêm vào danh sách, không mở thành dự án đang làm), ô đầu là Kiến trúc sư (migration 0036 `projects.architect`): gợi ý dự án KTS đã tham gia, trùng KTS + tên thì chuyển về dự án đã có; khối BOQ (tải file PDF / Excel đính vào dự án, hoặc "Tạo BOQ từ Dezon Pro" = tạo dự án ở Bảng điều khiển rồi chuyển sang đó); trang chi tiết có nút Sửa thông tin / Yêu cầu sửa - sửa tại chỗ ngay trên bảng Thông tin của trang chi tiết (cùng các mục, thêm Studio = migration 0038 `projects.studio`; tab Thông tin = thẻ Thông tin cơ bản kiểu dezon.vn - Dự án, Công ty, Địa điểm, Nhóm thiết kế, Kiến trúc sư, Nhiếp ảnh gia, Nhà thầu thi công, Năm hoàn thiện (migration 0039) - + Thông tin nâng cao thu gọn) (migration 0037 `project_edit_requests`): admin / tài khoản có quyền `da_duyet` lưu thẳng, người khác gửi phiếu chờ duyệt (báo người duyệt, Duyệt & áp dụng / Từ chối ngay trên trang chi tiết); trường Nền tảng ở Thông tin dự án (migration 0050 `projects.platform`, ô chọn Dezon.vn / Dezon Pro, bộ lọc Nền tảng dùng giá trị đã chọn, chưa chọn thì theo link dezon.vn - đã chạy 0050 ở local, chưa lên production). Đã code + build + test Go, còn: chạy migration 0036 - 0039, sinh lại schema.sql, thử trên app thật, ảnh bìa dự án, trường người tạo dự án (cần migration) | User | 🟡 |
| <a id="n13"></a>N13 | Gạch ốp lát: còn nhập dữ liệu gạch thật (đã triển khai dezon.tech 2026-11-10, migration 0043) | User | 🟡 |
| <a id="n14"></a>N14 | Cài đặt > Hiển thị: người dùng bật / tắt từng tab chính trên menu bên trái (Kinh doanh, Marketing, ...; Cài đặt luôn hiện), nút "Hiện tất cả"; chỉ ẩn khỏi menu, không đổi quyền; lưu trên máy (`siteflow-nav-hidden`). Đã code + build (`DisplayTab.jsx`, `hooks/useNavHidden.js`, `Sidebar.jsx`), còn thử trên app thật; chưa lưu theo tài khoản. Thêm khối "Module trong từng trang": bật / tắt từng tab đầu trang của Marketing, Kinh doanh, Quản lý thiết kế, Quản lý dự án, Tài chính, QS, BIM, Mua hàng, Sản xuất, IT, R&D (mỗi trang giữ ít nhất 1 tab, tab đang mở bị ẩn thì sang tab hiện đầu tiên); danh sách tab ở `data/pageTabs.js`, lưu `siteflow-page-tabs-hidden` (`hooks/usePageTabs.js`). Đã code + build, chưa thử trên app | Toàn hệ thống | 🟡 |
| <a id="n15"></a>N15 | Báo lỗi từ Dezbot (chip "Báo lỗi" ở màn chào Dezbot của mọi trang có Dezbot - 17 trang, 1 hộp báo lỗi chung gắn ở AppShell, tên trang lấy theo menu; Gantt, Nhiệm vụ, Chấm công mobile chưa có Dezbot): chụp tab đang mở (Screen Capture API, trình duyệt hỏi quyền; hoặc tải / dán ảnh, hoặc gửi không ảnh) -> vẽ khung / mũi tên / mũi tên uốn A -> B (dáng S, kéo 2 nút giữa để uốn) / bút / chữ -> tên lỗi, mô tả, mức độ, hạng mục, người báo -> "Gửi phòng IT" thành phiếu ở Bảng điều khiển IT (nhãn "Báo lỗi", đứng đầu danh sách); IT mở phiếu = đã tiếp nhận, kéo công việc trên bảng quy trình = báo tiến độ (%) + trạng thái; người báo xem tiến độ ở tab "Đã gửi" (Đã gửi -> IT tiếp nhận -> Đang xử lý -> Hoàn thành). Đã code + build (`components/ui/BugReport.jsx`, `services/itTicketService.js`), đã thử phiếu hiện ở trang IT; còn: thử luồng chụp + gửi trên app thật, ~~lưu phiếu trên máy chủ~~ (xong 2026-11-16 cùng [N18](#n18): phiếu gửi POST /api/v1/it/tickets, tab Đã gửi đọc từ máy chủ) | Toàn hệ thống | 🟡 |
| <a id="n16"></a>N16 | Cài đặt > Giao diện > Kích thước chuẩn: 1 tỉ lệ (70-120%, mức Rất gọn 80 / Gọn 90 / Chuẩn 100 / Lớn 110) cho mọi tab, zoom trên `<html>` (`--z-app` = chuẩn x mật độ); QS bỏ tự thu nhỏ thêm 10% (`--qs-zoom` .675 -> .75, chữ QS = chữ các trang khác), bảng điều khiển Mua hàng cùng gốc với QS, vw / vh trong QS chia theo zoom thật (`--qs-vz`), ô chọn ngày dùng chung tự bù zoom. Đã code + build + thử phép bù zoom trên Chrome headless, còn thử trên app thật; các ô bật lên tự đặt toạ độ ngoài QS (menu Chat, Kinh doanh, Quản lý thiết kế, kéo thả...) còn lệch khi khác 100% | Toàn hệ thống | 🟡 |
| <a id="n17"></a>N17 | Cài đặt mặc định toàn hệ thống do Siêu quản trị viên (tài khoản nhà phát triển) lưu: giao diện mặc định, tính năng mặc định... áp cho mọi công ty / người dùng (người dùng tự đổi thì giá trị riêng vẫn thắng); cần bảng + route `/api/v1` mới (đọc: đăng nhập, ghi: super) - đã code: bảng `system_settings` (migration 0047), `GET /api/v1/system-defaults` + `PUT /api/v1/system-defaults/:section`, thanh "Lưu làm mặc định toàn hệ thống" (chỉ super) ở Giao diện / Hiển thị / các mục cài đặt chung; còn chạy migration 0047 trên database dev + production và thử trên app | Toàn hệ thống | 🟡 |
| <a id="n18"></a>N18 | Trang IT chạy dữ liệu thật (API Go + PostgreSQL, migration 0048 `it_tickets` / `it_assets`, module `backend/internal/modules/it`, REST `/api/v1/it/...`): yêu cầu hỗ trợ (tạo kèm ảnh lưu `/files/it/...`, người liên quan chọn từ tài khoản thật `GET /it/staff`, bảng quy trình xử lý lưu công việc / quy trình / trạng thái / tiến độ, mở yêu cầu = đã tiếp nhận, mở thẳng `/it?ticket=<id>`); tab Thiết bị & tài sản thêm / sửa / đổi trạng thái / xoá; nút Báo lỗi (N15) gửi lên máy chủ; thông báo `it_ticket` / `it_assign` tới người được giao (không ai thì nhân sự có quyền IT) qua chuông dùng chung `components/ui/NotifBell.jsx` (trang IT, Kinh doanh) + chuông QS; quyền: ai đăng nhập cũng gửi được yêu cầu và xem yêu cầu mình gửi, xử lý / thiết bị cần quyền trang IT hoặc admin, xoá hẳn yêu cầu chỉ admin; bỏ dữ liệu mẫu TICKETS / ASSETS. Đã: 9 test Go (có cách ly công ty trên Postgres thử), build, thử Chrome headless ở local (2026-11-16). Còn: deploy, thử bằng tài khoản không có quyền IT, Ghi chú cập nhật vẫn là nội dung tĩnh | Toàn hệ thống | 🟡 |
| <a id="n19"></a>N19 | Công cụ màn hình trong Dezbot mọi trang (18 Dezbot): Chụp hình (màn hình đang xem / chụp cuộn cả vùng nội dung, ghép 1 ảnh PNG dài), Ảnh -> chữ (tesseract.js trong trình duyệt, tiếng Việt + Anh, chọn / kéo thả / dán ảnh hoặc chụp màn hình rồi lấy chữ, tải .txt), Quay màn hình (MediaRecorder, tải WebM) - `components/ui/CaptureTools.jsx`, kết quả tải về máy; đã build, chưa thử trên trình duyệt | Toàn hệ thống | 🟡 |
| <a id="n20"></a>N20 | Chat: hẹn giờ gửi tin - nút đồng hồ cạnh nút Gửi (chọn nhanh / lịch + giờ kiểu macOS), thanh "n tin đã hẹn giờ" (đổi giờ / huỷ); máy chủ giữ tin (bảng `chat_scheduled_messages`, migration 0049, 4 route `/api/v1/chat/.../scheduled`) và tự gửi mỗi 15 giây kể cả khi người gửi tắt máy. Còn chạy migration 0049 trên dev + production, thử trên app | Toàn hệ thống | 🟡 |
| <a id="n21"></a>N21 | Phân quyền 3 cấp toàn hệ thống: quản trị hệ thống đặt trần quyền cho từng công ty và từng admin, admin cấp cho nhân viên trong phạm vi mình có (thu ở cấp trên thì cấp dưới mất theo); quyền theo Module > Tab > Thao tác (Xem / Thêm / Sửa / Xoá / Duyệt / Xuất) cho mọi trang (trang có máy chủ chặn cả ở máy chủ, trang dữ liệu mẫu chặn ở giao diện); bảng mới access_grants, màn hình phân quyền dạng bảng tiêu, "Hiển thị" chỉ ẩn thêm trong phạm vi quyền. Đã code + build + test Go (có DB thử, migration 0052 `access_grants`, module `access`, 6 route `/access/*`), còn thử trên app thật Gộp vào src_N + deploy production 2026-11-27 (67f277f, migration 0051 duyệt sẵn 2539 SP chờ duyệt, 0052, 0057); chưa cấp quyền N21 cho ai (access_grants rỗng = cách cũ), còn thử trên production | Toàn hệ thống | 🟡 |
| <a id="n7"></a>N7 | Điện lạnh: còn triển khai lên VPS dezon.tech (migration 0017) và thử nhập dữ liệu thật | User | 🟡 |
| <a id="n6"></a>N6 | Kinh doanh / Quản lý thiết kế / Quản lý dự án: còn lại người dùng thử trên dữ liệu thật ở dezon.tech; Kinh doanh (2026-11-09, đã code + build, còn thử trên app thật): form "Thêm khách hàng tiềm năng" mở thành trang đầy đủ, Người khởi tạo = tài khoản đang đăng nhập, Quản lý mặc định = trưởng phòng ban (dữ liệu HR mẫu), "Nhân sự phụ trách" + "Admin Kinh doanh" (lưu trong phu_trach vai trò Admin Kinh doanh), Nguồn / Quản lý là danh sách xổ tự thêm mục (`__cty` khoá `kdOptions`); Tổng quan có bộ lọc nguồn + thẻ "Nguồn khách hàng"; trang khách hàng: băng xanh 1 dòng, cột trái kiểu QS, thanh giai đoạn dạng bước; giai đoạn mới "Nhân sự KD phụ trách" (`giao-ns`, migration 0040, lead mới chưa có nhân sự phụ trách vào thẳng giai đoạn này); nhiệm vụ & điểm thưởng, ~~phiếu bàn giao qua Chat~~ (thẻ trong Chat bỏ, 2026-12-15), Dezbot, quy trình bước mua hàng (chỉ trong phiên) vẫn là dữ liệu mẫu; thử giao diện bản 8686a37 chạy dữ liệu thật trên trình duyệt. (2026-11-22) Trang khách hàng dạng dashboard: chấm điểm 6 tiêu chí, lịch hẹn, task, phân tích AI (Gemini, migration 0053-0054) - đã code + build + test Go, còn thử trên app thật. (2026-11-24) Trang khách hàng: giao diện mới 2 cột (Hồ sơ + Chăm sóc, Chỉ số, AI | Việc tiếp theo, Task, Phụ trách), nút Sửa cho mọi phần AI đề xuất (PATCH /sales/leads/:id/insights, ghi người sửa) - build + test Go, còn thử trên app. (2026-11-26) Nút Live ở đầu phần AI: khối ghi lại cuộc trò chuyện nhân viên - khách thành chữ (giọng nói -> chữ của trình duyệt Chrome / Edge, bấm Nhân viên / Khách để đổi người nói, sửa / đổi người / xoá từng câu, gõ tay thêm, bản ghi dở giữ khi tải lại trang), đồng thời ghi âm (MediaRecorder); Kết thúc & lưu tải âm thanh + bản chữ lên máy chủ (migration 0055-0056 `sales_lead_recordings`, REST `/sales/leads/:id/recordings`, `/sales/recordings/:recId`), Gemini nghe lại tự tách lời Nhân viên / Khách + tóm tắt, thẻ "Hội thoại đã ghi" dưới khối Live (nghe lại, đổi người nói, phân tích lại, xoá), ghi vào Cập nhật chăm sóc - build + test Go + thử Chrome thật (hội thoại 2 giọng, Gemini thật) ở local, đã deploy 2026-11-26 (d489062). (2026-11-26) Hồ sơ khách: link Facebook (kdOptions.geo.fb), link Google Maps / Facebook hiện gọn + Hiện / Ẩn + nút chép; mục Ảnh sổ đỏ (kdOptions.attach.so), AI đọc ảnh sổ đỏ (`POST /sales/land-cert/read`, Gemini) điền Diện tích đất / Dài / Rộng (kdOptions.land) - build + thử Chrome ở local, đã deploy 2026-11-26. (2026-11-30) Form khách hàng: Kênh mặc định Facebook, nguồn trùng khác hoa thường được gộp, nhắc chữ gõ dở, bộ lọc nguồn gộp; đủ Tỉnh + Địa chỉ thì tự tạo link Google Maps (chiều link -> địa chỉ chưa làm: cần khoá Google Geocoding); ô Phường / Xã nhập tay, Quy mô nhập tay + chọn đơn vị, ảnh nhận JFIF, không tạo kênh trùng, lưu xong mở trang khách - đã deploy 2026-11-30 (0b156db). (2026-11-30) Hỏi AI chuyển từ trang khách hàng vào khung Dezbot của Kinh doanh (đang mở khách nào hỏi khách đó, hoặc chọn khách); Live: khối gọn (Tạm dừng, Huỷ, Kết thúc & lưu), ô gợi ý trên Chỉ số đánh giá, luôn đủ 3 câu, chỉ đổi khi đã nói xong, lượt cũ đẩy xuống dưới và lưu lại (migration 0061 `sales_live_suggestions`), nói xong ~1 giây có câu đầu (nhận dần, `GEMINI_LIVE_MODEL`) - test Go + thử Chrome + Gemini thật ở local, đã deploy 2026-11-30 (1e137bb); Cấu hình AI chuyển từ tab Kinh doanh sang Cài đặt (dưới Admin, chỉ quản trị), thẻ Mời thầu (nhóm Nhà thầu tách khỏi Phụ trách) + công tắc Mời thầu + tab Pipeline nhà thầu (kdOptions.moiThau, 6 cột), đổi tab khi đang xem khách rồi quay lại mở đúng khách, đã deploy 2026-11-30 (1e137bb); Tên dự án bắt buộc theo dạng "Tên người - Tên nhà" (đổi thứ tự, đã deploy 2026-11-30 3cf7ced), đổi tên tab Pipeline khách hàng -> Khách hàng, Pipeline nhà thầu -> Mời thầu: đã deploy 2026-11-30 (9adc051). (2026-12-02) Vua Thầu: bid.vuathau.com.vn liệt kê đúng các khách của công ty Dezon đang ở tab Mời thầu (công tắc Mời thầu, `kdOptions.moiThau`; không có công tắc đăng riêng) qua API công khai `GET /api/v1/public/bids` (không SĐT / email / địa chỉ / ghi chú; tiêu đề, ngày mở, hạn 30 ngày tự tính khi trống; giai đoạn tab Mời thầu + đã đóng khi Chọn thầu / Không chọn); nhà thầu đăng ký trên trang đó ghi về qua `POST /api/v1/public/bids/:id/registrations` (khoá `BID_SYNC_KEY`, trống = tắt) và hiện trong thẻ Mời thầu ("Nhà thầu đăng ký (N)"), cùng form gọn "Thông tin đăng trên Vua Thầu" (9 ô tuỳ chọn, PATCH /sales/leads/:id) + link trang công khai; migration 0062 (9 cột `bid_*` + bảng `sales_bid_registrations`) - test Go (có database thử) + build + thử trình duyệt ở local trên database thử (gạt Mời thầu, ghi 2 nhà thầu qua POST, lưu thông tin đăng), chưa migrate / deploy; (2026-12-04) mỗi nhà thầu đăng ký ghi thêm 1 dòng vào Lark Sheet "Danh sách Đăng ký Thầu - Vua Thầu" (mới nhất trên cùng, có SĐT / email / Google map của khách, `BID_SHEET`); (2026-12-15) Ghi âm thành chữ ở Cập nhật chăm sóc: ghi âm song song, dừng thì AI (Gemini, `POST /sales/dictation`, không lưu) nghe lại để chỉnh chính tả và viết đúng từ tiếng Anh chen giữa câu - test Go + build, còn thử Chrome thật | User | 🟡 |
| <a id="n22"></a>N22 | Kinh doanh - tab "Cấu hình AI": quản trị công ty soạn hướng dẫn (prompt) cho khối "Đề xuất hành động" (Gemini) để tối ưu mỗi ngày; phần quy tắc cố định (chỉ trả JSON, định dạng ngày, dữ liệu khách không phải chỉ dẫn) không sửa được; xem prompt đầy đủ và chạy thử với 1 khách (không lưu kết quả); lưu theo công ty (`company_settings` khoá `kdAiConfig`) kèm lịch sử 20 phiên bản; REST `/api/v1/sales/ai-config` (+ `/preview`, `/test`; lưu / xem prompt / chạy thử cần quyền admin, tab chỉ hiện với admin / super); ô chọn "Model AI" theo công ty (danh sách model lấy từ Gemini ListModels, cache 1 giờ; chạy thử bằng model nháp; model không còn thì về `GEMINI_MODEL`). Đã code + build + test Go (2026-11-22), còn thử trên app thật, chưa deploy | User | 🟡 |
| <a id="n23"></a>N23 | Kinh doanh - Live (khối ghi cuộc trò chuyện, N6): trong lúc ghi, AI (Gemini) đọc bản chữ trực tiếp + hồ sơ khách + chỉ số 6 tiêu chí, nhận ra giai đoạn cuộc nói chuyện và điều khách vừa nói / băn khoăn, rồi gợi ý cho nhân viên: câu hỏi nên hỏi tiếp, gợi ý trả lời câu khách vừa hỏi, thông tin còn thiếu (ngân sách, người quyết định, đất & pháp lý, thời điểm...), cập nhật mỗi khi khách nói xong hoặc bấm "Gợi ý ngay". (2026-11-26) Đã code: REST `POST /sales/leads/:id/live-suggest` (không lưu, chống gọi dồn 3 giây), ô gợi ý to (tối đa 3: trả lời khách / câu nên hỏi + nhận định + còn thiếu) ở phần GỢI Ý của khối AI khi đang Live, khối Live chỉ còn nút Tự gợi ý / Gợi ý ngay (tự gợi ý sau khi ngừng nói 1 giây, cách nhau ≥ 5 giây; Gemini chế độ suy nghĩ ít `thinkingLevel: low` -> ~3,5 giây, tổng ~4,5 giây từ lúc khách nói xong), thẻ "Kiến thức bán hàng" ở tab Cấu hình AI (`GET/PUT /sales/live-knowledge`, `company_settings` khoá `kdLiveKnowledge`, chỉ quản trị sửa) - test Go + build + thử Chrome headless với Gemini thật ở local, đã deploy 2026-11-26; còn thử micro thật | User | 🟡 |
| <a id="n42"></a>N42 | Kinh doanh - Mặt bằng: nhập thư viện nội thất (CSV / JSON / DXF / SVG / ảnh / dán từ Excel) + kho mặt bằng mẫu, lưu máy chủ theo công ty (bảng `floorplan_libraries` / `floorplan_samples`, migration 0067, module `backend/internal/modules/floorplan`, REST `/api/v1/floorplan`); người vào được Kinh doanh xem và kéo vào mặt bằng, admin / subadmin thêm / sửa / xoá; bộ đọc file ở `components/matbang/thuVien.js`. Đã code + build + test Go (có DB thử) + thử trên app ở máy. Còn: chạy migration 0067 trên dev + production, thử file DXF thật từ AutoCAD, tìm mẫu gần nhất với yêu cầu khách, đơn giá / quy chuẩn phòng / khách tiềm năng vẫn ở trình duyệt | User | 🟡 |
| <a id="n43"></a>N43 | Kinh doanh - Pipeline > Danh sách: cột + bộ lọc Khởi công dự kiến (phiếu IT #71): ngày lấy từ kdOptions.timeline.start, sắp xếp theo cột, lọc theo khoảng tháng / đã qua / chưa có. Đã code + build + thử trên app ở máy (2026-11-30), còn deploy | User | 🟡 |
| <a id="n45"></a>N45 | QS ngành Sơn nước mới (mã nội bộ son2, trước gọi "Sơn nước test") theo file "sơn nước v2.xlsx": Nhập dữ liệu = trường Sơn nước + Phân khúc, Vai trò, Độ phủ min / max, Đơn vị / cơ sở độ phủ, Độ phủ dùng tính, Định mức (/m²), Đơn vị định mức, Số lớp min / max (son2-spec.js, migration 0073, file mẫu `GET /api/v1/product-templates/son-nuoc-test`); hạng mục 3.2.2 Sơn nước (thay Sơn nước cũ `son`, bỏ 3.2.2.1 Sơn test, cả ở Nhập dữ liệu); cùng mã khác ngành là 2 SP (migration 0074); bảng màu sơn theo hãng (migration 0075 `paint_colors`, `GET /api/v1/paint-colors`, `POST /api/v1/paint-colors/import`) + hộp chọn màu theo họ màu khi thêm SP son2 vào Bóc tách, 4 cột Mã màu / Màu / Hiệu ứng / Tên màu (lưu ở extra của dòng). (2026-12-03, local, chưa deploy) Đã code + test Go + build; local đã chép 149 SP Sơn nước sang son2, điền 11 trường từ file DECOX_Dulux (89 SP), nạp 5199 màu Dulux. (2026-12-14, local, đã thử trên app, chưa deploy) Thay Sơn nước cũ bằng son2: migration 0089 (đã chạy trên `qspro_gotest`, `qspro_en2`) chuyển dòng bóc tách 3.2.2.1 về 3.2.2, đổi SP `son` chưa có bản son2 sang son2 tại chỗ; SP `son` trùng khoá với bản son2 thì cất ở `quarantine.products` + `quarantine.product_paint_specs`, combo / yêu thích / dòng bóc tách trỏ sang bản son2. Migration dừng lại nếu còn quyền hoặc VAT đặt riêng cho 3.2.2.1: bỏ đặt riêng rồi chạy lại. Máy chủ đổi ngành `son` -> `son2` ở cửa vào (`backend/internal/modules/materials/son_nuoc.go`), hàm lõi giữ như golden. (2026-12-17, local) Công ty bật Kho SP Dezon thấy luôn bảng màu của công ty chính (chỉ xem, khoá `shared` của `GET /api/v1/paint-colors`); hãng tự nạp dùng bản riêng. Còn: quyền riêng cho 4 cột màu, Excel chưa tô màu ô, production cần nhập bảng màu | User | 🟡 |
| <a id="n46"></a>N46 | Quyền theo người tạo (phân quyền theo chủ dữ liệu): ở Phân quyền của tài khoản nhân viên / Admin phụ có khối "Quyền theo người tạo": chọn tài khoản chủ (người tạo dữ liệu) rồi bỏ Xem / Sửa từng trường (19 mục của sản phẩm: ảnh, mã, thương hiệu, nhà cung cấp, hạng mục, dòng / nhóm SP, giá bán lẻ - chiết khấu - giá đại lý, giá bán bộ nguồn, thông số, ĐVT, trạng thái, ghi chú, tài liệu, tính năng, giá nhà thầu / đơn giá công tác Phần thô); A -> B và B -> A đặt riêng. Máy chủ cắt số (giữ khoá, `_an`) và chặn ghi ở Danh sách SP, Bóc tách, Phần thô, bản chụp / lịch sử báo giá, tờ bìa, xuất Excel, Mua hàng (đơn, phiếu CK, phiếu thanh toán, kế hoạch thanh toán), Kinh doanh, Lark "Xem tất cả"; nguồn mơ hồ thì ẩn; chặn suy luận ngược (đổi mã / nguồn, sản phẩm mồi, dời / xoá dòng, xoá / đổi mã sản phẩm của chủ bị ẩn, xoá tài khoản đang là chủ trong luật). Admin công ty, super không bị giới hạn; Admin phụ lưu luật cho nhân viên thì tự gộp hạn chế của mình, tài khoản Admin phụ tạo thừa hưởng luật. Bảng `access_owner_grants` (migration 0078), `GET / PUT /api/v1/users/:id/owner-access`. (2026-12-04, local) Đã code + test Go (có DB thử) + 9 đợt sửa / rà rò rỉ (5 góc mỗi đợt) + thử API / trình duyệt ở local (2 lượt, 5 vùng). Kèm sửa lỗ có từ trước: combo đọc được sản phẩm công ty khác. Còn: deploy production; chốt có ẩn nhà cung cấp trên dòng bóc tách / đơn mua không (hiện chỉ ẩn ở Danh sách SP) | Toàn hệ thống | 🟡 |
| <a id="n47"></a>N47 | Giới hạn xem giá theo nhà cung cấp: ở Phân quyền của tài khoản nhân viên / Admin phụ có khối "Giá theo nhà cung cấp" (ô "Tất cả nhà cung cấp, kể cả NCC thêm sau", danh sách NCC tick có tìm, mục "Chưa ghi NCC", đếm đã mở x/y); mặc định chưa mở NCC nào = chỉ thấy giá (giá bán lẻ, %CK, giá đại lý, giá bộ nguồn) của sản phẩm do chính mình tạo, không sửa được NCC của sản phẩm bị ẩn giá; quản trị công ty / super không giới hạn; tài khoản do Admin phụ tạo kế thừa phạm vi NCC của Admin phụ. Bảng `access_supplier_scopes` (migration 0079), `GET / PUT /api/v1/users/:id/supplier-access`, dùng lại tầng cắt số của [N46](#n46). Đã code + test Go + rà 5 góc + thử API / trình duyệt ở local (2026-12-06), kèm chặn Admin phụ lách qua đặt lại mật khẩu, chặn tạo lại username của người tạo SP đã xoá. Thêm ô "Tài khoản nhà cung cấp" (phiếu IT #103-#106, #108, migration 0084, 2026-12-09 local): chỉ thấy sản phẩm của NCC đã mở / tự tạo, dự án tự tạo hoặc có dòng của NCC đó, ngành hàng có sản phẩm của mình. Đổi sang 3 mức theo THƯƠNG HIỆU (migration 0093, 2026-12-16 local): khối "Thương hiệu được xem" thay "Giá theo nhà cung cấp" (mức mặc định + mức riêng từng thương hiệu: Ẩn = bỏ hẳn sản phẩm, Thấy không giá, Thấy có giá; bỏ ô "Tài khoản nhà cung cấp" = mặc định Ẩn), `GET / PUT /api/v1/users/:id/brand-access` thay `supplier-access`, dữ liệu cũ tự chuyển sang thương hiệu; tab Nhà cung cấp ẩn thẻ thương hiệu bị Ẩn; dự án chỉ lọc khi mặc định Ẩn; dòng bóc tách của thương hiệu bị Ẩn vẫn còn, chỉ ẩn giá. Đã test Go + rà 3 góc + thử API / trình duyệt local. Còn: deploy production | Admin | 🟡 |
| <a id="n44"></a>N44 | QS Nhập dữ liệu: bảng nhập hàng loạt chọn / xoá dòng, toàn màn hình, kéo thả + dán ảnh; thu gọn phần ghi nhận (phiếu IT #56, #50, #46, #39, #49). Đã code + build + thử trên app ở máy (2026-11-30), còn deploy | User | 🟡 |
| <a id="n30"></a>N30 | Loại dự án (Nhập dự án / chi tiết / lọc, migration 0068), Xuất xứ cho gạch, sửa SP chưa có mã, bảng SP chỉ hiện cột có dữ liệu, tab Nhà cung cấp trước Sản phẩm; Kinh doanh: nguồn "FB ...", tên KD phụ trách ở cột Chuyển tới (phiếu IT #38, #64, #1, #13, #12, #62, #16, #18). Đã code + build + thử trên app ở máy (2026-12-02), còn deploy | User | 🟡 |
| <a id="n31"></a>N31 | Ô chọn dự án gõ để tìm, xếp tên A-Z (băng dự án, Sản phẩm trong dự án, Ghi danh vào dự án); nhãn Dezon.vn trên ảnh bìa không che chữ khi nhiều cột; Kinh doanh đính kèm video MP4/MOV (phiếu IT #77, #78, #79, #80, #84). Đã code + build + thử trên app ở máy (2026-12-02), còn deploy | User | 🟡 |
| <a id="n33"></a>N33 | Nhập dự án có ảnh + năm hoàn thiện; trang dự án thêm sản phẩm (mở Bóc tách) và thêm nhà cung cấp tay (dữ liệu nccThem); nhập file không mã vẫn ghi danh vào dự án (phiếu IT #51, #52, #53, #83, #68). Đã code + build + thử trên app ở máy (2026-12-02), còn deploy | User | 🟡 |
| <a id="n34"></a>N34 | Combo có sản phẩm đi kèm nhiều biến thể: chọn 1 biến thể / nhóm; Kinh doanh Hình đính kèm nhận video (phiếu IT #86, #85). Đã code + build + thử trên app ở máy (2026-12-03), còn deploy | User | 🟡 |
| <a id="n35"></a>N35 | QS Nhập dữ liệu: danh sách chờ tích chọn, báo dòng thiếu thông tin, lưu riêng dòng đã chọn, đưa dòng đã chọn về bảng nhập hàng loạt để sửa nhiều dòng (phiếu IT #57, #58, #59). Đã code + build + thử trên app ở máy (2026-12-03), còn deploy | User | 🟡 |
| <a id="n36"></a>N36 | QS Nhập dữ liệu: danh sách chờ lưu đồng bộ lên máy chủ theo tài khoản, đăng nhập máy khác vẫn thấy (/api/v1/import-drafts, migration 0069, phiếu IT #60). Đã code + build + test Go + thử trên app ở máy (2026-12-03), còn deploy | User | 🟡 |
| <a id="n37"></a>N37 | Cột VAT (%) từng dòng ở Bóc tách (lưu extra.vatPct, để trống = theo VAT hạng mục / dự án); tổng VAT ở Bóc tách, Chi phí, Xuất báo giá (bản xem, tờ bìa, trang hạng mục, Excel) tính theo % từng dòng (phiếu IT #63). Đã code + build + test Go + thử trên app ở máy (2026-12-03), còn deploy | User | 🟡 |
| <a id="n38"></a>N38 | QS Nhập hàng loạt từ file: ô Tài liệu kỹ thuật / Thông số kỹ thuật / Hướng dẫn cài đặt / File bản vẽ kéo thả tệp, chọn tệp tải lên, dán link (phiếu IT #87). Đã code + build + thử trên app ở máy (2026-12-03), còn deploy | User | 🟡 |
| <a id="n39"></a>N39 | Danh sách sản phẩm > Trùng SP thêm nhóm nghi trùng: cùng tên + hạng mục, có bản không mã (nhập 2 lần từ 2 nguồn) để xem và đề xuất xoá (phiếu IT #66). Đã code + build + thử trên app ở máy (2026-12-03), còn deploy | User | 🟡 |
| <a id="n40"></a>N40 | Ngành Công tắc - ổ cắm thêm 2 hạng mục "Thiết bị đóng cắt" (CB / Aptomat: MCB, MCCB, RCBO, ELCB) và "Tủ điện / Vỏ tủ điện": 16 thông số mới (migration 0070), form nhập, nhập file theo mẫu Bang_Nhap_Lieu_Mau_CB_Va_Tu_Dien.xlsx (tự đổi tiêu đề "Mã SKU", "Số cực (Biến thể 1)"..., bỏ dòng "VD:"), file mẫu riêng theo hạng mục, panel chi tiết. Đã code + test Go + thử nhập file trên app ở máy (2026-12-03), còn deploy (chạy migration 0070) | User | 🟡 |
| <a id="n41"></a>N41 | Gom lô phiếu IT: chặn trùng tên dự án; nút Nhập Excel dự án (/api/v1/projects/excel-parse); Mã báo giá + Báo giá + link hồ sơ ở Thông tin cơ bản dự án; SP trùng mã khác thương hiệu / NCC tạo SP riêng (migration 0071); sửa hàng loạt SP không mã hết 409; ảnh SP nhận nhiều dạng link; link tài liệu thiếu https; hộp Tạo công ty không tự đóng khi bôi chữ; nút Khách đang phụ trách ở phạm vi lead; nút mục đích ở Đặt lịch hẹn (phiếu IT #82, #61, #20, #19, #15, #55, #2, #5, #45, #37, #6). Đã code + go test + build (2026-12-03), còn deploy (chạy migration 0071) | User | 🟡 |
| <a id="n25"></a>N25 | Kinh doanh - phân quyền theo từng khách hàng: ở Phân quyền > Kinh doanh của tài khoản (thêm / sửa tài khoản) chọn "Tất cả khách" hoặc "Chỉ khách được chọn" + danh sách khách tích chọn; máy chủ lọc danh sách khách, Pipeline, Tổng quan, trang khách hàng và mọi dữ liệu con (lịch hẹn, task, ghi âm, AI); khách do chính nhân viên đó tạo tự vào danh sách được thấy; admin công ty / super luôn thấy hết. (2026-11-27) Đã code: migration 0058 `sales_lead_scopes`, `GET/PUT /api/v1/sales/lead-scopes/:userId`, lọc mọi API Kinh doanh + kdOptions, admin cấp dưới bị giới hạn không mở rộng được phạm vi người khác; test Go + thử API ở local (nhân viên 2/114 khách); chưa lọc trang Quản lý thiết kế / dự án; đã deploy production 2026-11-30 (a599f65, migration 0058) | User | 🟡 |
| <a id="n26"></a>N26 | Thông báo Lark theo lịch (siêu quản trị, trang Công ty): mỗi công ty nhiều kênh, mỗi kênh = Webhook URL bot Lark (chỉ open.larksuite.com / open.feishu.cn, lưu máy chủ, hiện dạng che) + nội dung chọn (dự án mới, dự án cập nhật, sản phẩm mới, sản phẩm cập nhật, nhà cung ứng mới, báo giá khởi tạo trong tuần) + lịch nhiều buổi / tuần (vd thứ 2 9:00, thứ 5 14:00, giờ VN); đến giờ máy chủ gom thay đổi từ lần gửi trước thành 1 thẻ Lark; nút Chạy thử (xem trước, không gửi) / Gửi ngay; tắt chung theo REPORT_JOB. (2026-11-29) Đã code: migration 0059 `lark_report_channels`, module Go `larkreport` (REST `/api/v1/lark-channels` + preview / send, chỉ super), job mỗi phút (mỗi buổi gửi 1 lần, bù trong 2 giờ), thẻ "Thông báo Lark theo lịch" ở Cài đặt > Công ty; kênh chưa gửi lần nào báo cáo 7 ngày gần nhất; test Go + thử API / giao diện ở local, gửi thật vào nhóm Lark thử thành công (2026-11-30). Mỗi dòng ghi "Tạo bởi" / "Sửa bởi" (migration 0060: projects.created_by / updated_by, ghi từ nay); sửa dòng bóc tách đã có chưa tính là cập nhật dự án. Thẻ dạng bảng 4 cột (tối đa 50 dòng, 10 dòng / trang), quá 5 bảng tách 2 thẻ. Đã deploy production 2026-11-30 (9008afc, migration 0059 + 0060), job bật bằng công tắc riêng LARK_JOB=1 (REPORT_JOB vẫn 0). (2026-12-03, local, chưa deploy) Thêm nội dung "Sản phẩm được ghi danh vào dự án" (khoá `sp_ghi_danh`, migration 0072: sản phẩm có dòng bóc tách mới thêm vào dự án, mỗi dự án + sản phẩm 1 dòng, cộng số lượng; bỏ sản phẩm đã có trong dự án / bản nháp từ trước) và cột Link ở mọi bảng của thẻ (mở `/qs?da=..&tab=..`, `?sp=..`, `?ncc=..`: đúng dự án / sản phẩm); nút "Xem tất cả N mục" thay dòng "…và N mục khác" (mở danh sách đầy đủ trên /qs, API `GET /lark-reports/items`, cần quyền xem tab, lọc hạng mục N29); Chạy thử / Gửi ngay chọn được khoảng thời gian (tối đa 31 ngày, không đổi mốc lịch gửi); thẻ tự giảm số dòng để dưới giới hạn kích thước của Lark; link theo APP_URL. Thẻ gửi vào nhóm không áp phân quyền hạng mục (như các mục cũ). Đã deploy production 2026-12-03 (cùng bản gộp M-build, migration 0067-0072). Sửa nút "Mở" (local 2026-12-06, chưa deploy): link sản phẩm kèm id (`sp=<mã>&spid=<id>`) nên mở đúng hộp "Thông tin sản phẩm" kể cả khi trùng mã / đang lọc hạng mục khác; chỉ tính đối tượng còn trong công ty (mục ghi danh khớp dòng với sản phẩm còn tồn tại, bỏ dòng tự nhập / SP đã xoá; báo giá tuần bỏ dự án đã xoá); link ghi danh mở thông tin sản phẩm thay vì Bóc tách; mở link chờ dữ liệu + quyền nạp xong rồi mới báo "không tìm thấy". "Mở" ở mục "Cập nhật dữ liệu dự án" mở tab Dự án đúng dự án, ở "Cập nhật dữ liệu sản phẩm" mở hộp Thông tin sản phẩm đúng id, rồi hiện hộp "Nội dung cập nhật" (ai sửa, sửa gì, lúc nào; sản phẩm có cũ -> mới, giá / trường ẩn theo quyền không hiện số); thẻ Lark và "Xem tất cả" thêm cột "Nội dung cập nhật" (chỉ tên phần / trường, không giá trị); API `GET /api/v1/lark-reports/changes` (local 2026-12-06, chưa deploy). Thêm (local 2026-12-06, chưa deploy, chưa thử hết): mở link phiên bản báo giá (`ver`) hiện bản xem đúng khổ; xoá dự án xoá luôn lịch sử dự án (`project_histories`) | Admin | 🟡 |
| <a id="n27"></a>N27 | Phân quyền cấp 4 (mục nhỏ trong tab): bảng Phân quyền mở tab ra từng cột / số liệu / khối, tích Xem và Sửa; mặc định thấy như cũ, lưu danh sách BỎ ở khoá `"!"` của grants (không migration). Đã làm 11 tab QS (248 mục, `access/catalog.json` items); nhóm số nhạy cảm (giá đại lý - chiết khấu - lợi nhuận, giá bán lẻ, giá nhà thầu Phần thô) bỏ hết ở mọi tab thì máy chủ không gửi số và không cho ghi đè; kèm hộp Công ty / Tài khoản gần trọn màn hình. Thử ở local (API 41, Chrome 16), chưa deploy. Còn: các phân hệ ngoài QS | Toàn hệ thống | 🟡 |
| <a id="n28"></a>N28 | Kinh doanh - Huấn luyện tư vấn: nút cạnh Live ở khối "1 · Timeline đề xuất", bấm là AI (Gemini Live, token tạm do máy chủ cấp) đọc hồ sơ, đóng vai đúng khách đó và nói chuyện hai chiều bằng giọng (ngắt lời được, phụ đề, 6 tình huống, giọng nam / nữ, tối đa 9 phút); kết thúc AI chấm 5 tiêu chí và gợi ý câu nên nói. Không lưu database. Đã code + test + thử giao diện với Gemini giả (2026-12-01); còn: thử Google thật và micro thật (nối lại sau 10 phút), deploy | User | 🟡 |
| <a id="n29"></a>N29 | Phân quyền theo hạng mục (mở rộng N21): trong ma trận phân quyền (trần công ty, từng tài khoản), tab Bóc tách / Chi phí / Xuất báo giá có nhóm "Hạng mục" theo cây TREE; mỗi hạng mục bỏ Xem (ẩn mọi dòng, không tính tổng, không xuất) hoặc bỏ Xem / Sửa từng cột; hạng mục con theo cha, đặt riêng được. Lưu khoá `"^"` trong `access_grants` (không cần migration); máy chủ bỏ dòng / che cột khi đọc, chặn ghi (403), lọc file xuất báo giá và tờ bìa. Đã code + test Go + build + thử trình duyệt local, deploy production 2026-12-03 (0865cd8); còn: thử trên production, chưa cấp cho ai | Toàn hệ thống | 🟡 |
| <a id="n48"></a>N48 | Trang IT + Báo lỗi (mở rộng [N18](#n18), [N15](#n15)). Thiết kế lại 2026-12-09 (kèm băng navy số liệu trên cùng: đang mở, xong tuần này, khẩn cấp, quá hạn, chưa tiếp nhận, phân bổ trạng thái, theo hạng mục; bấm ô số mở hàng đợi; bình luận trong khung chi tiết, kèm tối đa 8 ảnh, dán Ctrl + V, báo người yêu cầu / người được giao / người đã bình luận, migration 0085; ảnh đính kèm hiện lớn nguyên khung + dải ảnh nhỏ, ảnh thu nhỏ ở dòng danh sách, ảnh bìa thẻ lớn hơn; trang bảng xử lý thiết kế lại 2026-12-11: cột trái là khung chi tiết yêu cầu (đổi trạng thái, ảnh lớn, mô tả, thuộc tính, bình luận), cột phải là các bước công việc): Bảng điều khiển IT thành bàn xử lý yêu cầu kiểu helpdesk 3 cột: hàng đợi có số đếm (Đang mở, Giao cho tôi, Chưa giao, Chưa tiếp nhận, Quá hạn, Khẩn cấp, Tôi đã gửi, theo trạng thái), danh sách công việc gọn (mức độ, hạn còn / quá, người phụ trách, phím ↑ ↓ chuyển yêu cầu) hoặc Bảng kéo thả theo trạng thái, khung chi tiết bên phải (đổi trạng thái, thuộc tính, mô tả, ảnh, công việc, Mở bảng xử lý); màn vừa khung chi tiết nổi đè, di động phủ toàn màn; bỏ tab Thiết bị & tài sản và Cơ cấu phòng ban khỏi trang IT (API /it/assets, quyền thietbi ở máy chủ giữ nguyên, Dezbot IT vẫn đọc thiết bị); đã build + thử trên app ở máy với database thử (sáng / tối, 1920 / 1366 / 375). Trước đó: trang IT dạng bảng Trello, bấm thẻ mở hộp chi tiết yêu cầu (mô tả đầy đủ, ảnh bấm xem lớn); người có quyền IT kéo thả thẻ giữa các cột để đổi trạng thái (sang Đóng hỏi lại, công việc dời theo cho khớp; không dùng chuột thì đổi ở ô Trạng thái + nút Đổi trong hộp chi tiết; chưa hỗ trợ kéo bằng cảm ứng); hộp Báo lỗi chọn / di chuyển / sửa chữ đã ghi, chọn nhiều nét, nút xoá chỉ xoá nét đang chọn, "Xoá tất cả" hỏi lại; chọn "Người sửa lỗi" khi báo lỗi (người được giao nhận thông báo và thấy phiếu). Đã code ở máy (local 2026-12-06), chưa thử hết, chưa deploy | Toàn hệ thống | 🟡 |
| <a id="n49"></a>N49 | Tăng tốc mở QS: `GET /bootstrap` có stamp (dữ liệu không đổi thì không tải lại gói 26 MB), tải song song, đệm 2 khoá, mount panel dần, xếp tên dự án nhanh; mở QS từ link Lark khi đã có đệm 13,4 s -> 1,5 s (đo ở local 2026-12-06). Chưa đo trên production, chưa deploy | User | 🟡 |
| <a id="n52"></a>N52 | Lịch - tạo nhanh từ chỗ trống: bấm (30 phút) hoặc kéo chọn khung giờ trên lưới Tuần / Ngày, hiện khối "Sự kiện mới" + hộp tạo nhanh cạnh đó (tiêu đề, khách mời, ngày giờ, họp video, phòng, mô tả, lịch; Enter = Lưu, Esc = đóng), "Tùy chọn khác" mở form đầy đủ điền sẵn; form Tạo sự kiện: bảng so lịch khách giãn đủ cột, không bị cắt. Code xong ở local 2026-12-08, build đạt, chưa thử trên trình duyệt; họp video / phòng / mô tả chưa lưu (lịch vẫn là dữ liệu mẫu). (2026-12-08) Tạo nhanh / form đầy đủ nay lưu máy chủ (họp video, phòng, mô tả, khách mời) qua [N53](#n53) | User | 🟡 |
| <a id="n53"></a>N53 | Lịch có máy chủ: trang Lịch bỏ dữ liệu mẫu, chạy theo ngày thật (Ngày / Tuần / Tháng, Trước / Sau / Hôm nay); sự kiện lưu database theo công ty (migration 0081 `calendar_events`, `calendar_event_guests`), module Go `calendar` (REST `/api/v1/calendar/events`, `/calendar/busy`, `/calendar/people`, quyền `lich/main`); tạo / sửa / kéo thả / xoá (chỉ người tạo), lặp lại ngày / tuần / tháng, họp video tự sinh link, khách mời là tài khoản trong công ty hoặc email bên ngoài, khách trả lời Có / Không / Có thể; bảng so lịch + cảnh báo trùng lấy lịch bận thật; theo dõi lịch bận đồng nghiệp. Lịch hẹn Kinh doanh (của người đặt / người tham gia, theo phạm vi khách N25) hiện trong Lịch, bấm "Mở khách hàng" về đúng khách (`/kinh-doanh?lead=<id>`); khối Việc tiếp theo ở trang khách có link "Xem trong Lịch". (2026-12-08) Đính kèm tài liệu thật cho sự kiện (migration 0082 cột `attachments` jsonb, tải qua `/upload/file`, tối đa 20 tệp, xem / mở trong hộp chi tiết); bỏ nút "Tạo nhóm chat" mẫu ở form; khách mời chỉ thêm bằng ô tìm (gợi ý thả xuống), không liệt kê cả danh bạ. Code ở local 2026-12-08, chưa thử trên trình duyệt, chưa deploy | User | 🟡 |
| <a id="n54"></a>N54 | Dezbot QS hỏi đáp bằng Gemini, chỉ đọc: trả lời về dự án, bóc tách, sản phẩm (cả thống kê sản phẩm theo trạng thái duyệt / hạng mục / thương hiệu / NCC), công tác, tiến độ theo đúng quyền xem của người hỏi (không lộ giá vốn / giá NCC / giá nhà thầu khi bị ẩn), giới hạn 2 giây / 200 câu một ngày. Mở rộng 2026-12-08: trả lời về mọi tab QS (Bảng điều khiển, Bóc tách, Chi phí, Xuất báo giá, Mua hàng, Dự án, Danh sách sản phẩm, Nhập dữ liệu, Nhà cung cấp, Đơn vị thiết kế, Công ty), số bị ẩn trả "bị ẩn theo quyền". Mở rộng 2026-12-08: Dezbot ĐỀ XUẤT sửa / thêm / xoá dòng Bóc tách, Sản phẩm, Dự án, Mua hàng đúng quyền của người hỏi, chỉ ghi khi người dùng bấm Xác nhận. Mở rộng 2026-12-23: nhập sản phẩm mới từ chat hoặc file Excel qua bảng nhập. Đã code ở local (`POST /api/v1/assistant/qs/chat`, module `assistant`), chưa thử với khoá thật, chưa deploy; còn lại: thử khoá thật (cả đề xuất sửa), chọn model theo công ty | User | 🟡 |
| <a id="n56"></a>N56 | Bảng điều khiển QS và Mua hàng tải gộp: công ty có khoảng 1.390 dự án, trước đây giao diện gọi API từng dự án nên tải rất lâu; nay 3 API chỉ đọc trả gộp 1 lần: `GET /api/v1/project-stats`, `GET /api/v1/purchase-overview`, `GET /api/v1/delivery/purchase-items`, vẫn cắt theo quyền như API cũ, số truy vấn không tăng theo số dự án. Tài khoản nhà cung cấp chỉ nhận đơn / phiếu của dự án được thấy; `purchase-overview` trả kèm tên dự án có phiếu và số dự án để trang Mua hàng không phải tải `GET /projects`. Mở trang vẽ ngay số lần trước (bản đệm trình duyệt, gắn phiên + công ty + quyền) rồi cập nhật ở nền; tải trước sau đăng nhập. (2026-12-14) Đã thử trên app local bằng tài khoản super và nhân viên bị ẩn mục, chưa deploy | User | 🟡 |
| <a id="n57"></a>N57 | Ngành Cửa nội thất (khoá `cua`, đề mục 3.2.8.2 của cây hạng mục) theo file `Du_Lieu_Mau_Cua_Giau_Khuon_An_Cuong.xlsx`: 2 hạng mục Cửa nội thất / Phụ kiện cửa, thông số ở `cua-spec.js` (nhãn trùng ngành khác dùng chung cột cũ, 13 cột mới ở bảng `product_door_specs`, migration 0090, view `product_catalog`), trục biến thể theo cột "Biến thể n" của file; file mẫu `GET /api/v1/product-templates/cua` (mỗi hạng mục 1 sheet), nhập được nguyên file An Cường (2 sheet, Mã SKU, Link Catalogue, Thời gian bảo hành đổi ra số năm, Cửa nội thất mặc định đơn vị Bộ); Danh sách SP có bộ cột, sửa SP, tạo nhanh biến thể; Bóc tách 3.2.8.2 có bộ lọc thông số và khối Thông tin sản phẩm. (2026-12-15) Đã code + test Go + build, chưa thử trên app, chưa deploy | User | 🟡 |
| <a id="n55"></a>N55 | Phân loại người dùng (2026-12-15): mỗi công ty mang một loại (Tổ chức: Nhà cung cấp, Công ty xây dựng, Công ty thiết kế, Công ty thiết kế xây dựng, Công ty khác; Cá nhân = công ty một người: Kiến trúc sư, Nhà thiết kế, QS; Người dùng cuối: Khách mua hàng), danh mục ở `frontend/src/pages/QS/lib/companyTypes.js`. Giao diện đã có ở local: chọn Phân loại khi tạo / sửa công ty (tự điền gói của loại), nhãn loại trên thẻ công ty, lọc và đếm theo nhóm / loại ở Quản lý công ty, gói tính năng mặc định riêng theo loại (mục `newCompany.theoLoai` của mặc định hệ thống, hộp "Đặt gói"), trang Đăng ký `/dang-ky` (link ở màn đăng nhập). Còn lại: người dùng duyệt giao diện; máy chủ lưu `phanLoai` của công ty (migration), route `POST /api/v1/auth/register` (đã chốt 2026-12-15: chờ Dezon duyệt, xem [M17.6](#m17-6)), áp gói theo loại ở máy chủ (đang code 2026-12-16: đăng ký áp gói + trần quyền theo loại từ Quản trị Dezon Pro, `newCompany.theoLoai[loai].quyen`, chờ verify). Loại tự thêm (2026-12-16, local, đã thử trình duyệt): hộp "Trần quyền mặc định của công ty mới" có nút + cạnh từng nhóm, bấm mở hộp "Thêm loại công ty" để nhập tên rồi lưu (mục `companyTypes` của mặc định hệ thống); mỗi loại có nút Sửa (đổi tên / nhóm, cả loại có sẵn qua `companyTypes.sua`, không đổi khoá) và Xoá (chỉ loại tự thêm); bảng Quyền theo phòng ban có nút Xoá nhóm (khoá khi nhóm còn tài khoản), trang Đăng ký đọc danh sách qua `GET /api/v1/company-types` (công khai), máy chủ nhận loại tự thêm khi đăng ký. Quyền theo phòng ban theo loại công ty (2026-12-16, local, đã thử trình duyệt): vai trò tự tạo chọn loại công ty áp dụng (migration 0094 `access_roles.company_types`, rỗng = mọi loại), trang Phân quyền của công ty chỉ hiện vai trò đúng loại, `GET /api/v1/access/staff-roles` lọc theo loại, máy chủ chặn xếp / chuyển tài khoản vào vai trò khác loại | Admin | 🟡 |
| <a id="n58"></a>N58 | Trang riêng cho khách mua hàng (Người dùng cuối của [N55](#n55)): đăng ký, xem sản phẩm / báo giá dành cho khách; hiện trang Đăng ký báo "đang xây dựng" và khoá nút gửi | User | ⬜ |
| <a id="n59"></a>N59 | Chia sẻ dữ liệu Dezon theo từng công ty (chỉ xem), super cài trong hộp Sửa công ty: dự án Dezon (Không / Tất cả / Chọn dự án) kèm phần được xem (giá bán, giá vốn, khách hàng, bóc tách, ảnh, tài liệu); nhà cung cấp Dezon theo mức mặc định + từng hãng (Ẩn / Xem không giá / Xem cả giá). Bảng `dezon_shares` (migration 0095), `GET/PUT /api/v1/companies/:id/dezon-share`; dự án Dezon có nhãn và mở chỉ xem, ghi bị chặn 403; trang Nhà cung cấp lấy logo / hồ sơ của Dezon. (2026-12-17, local) Đã code + test Go, thử API và giao diện với test1 ở local; còn: deploy (migration 0095), chưa cho sửa dữ liệu Dezon. (2026-12-17, local) Quản trị Dezon Pro thêm "Tính năng công ty mới" (phân hệ + kho SP Dezon) và "Chia sẻ Dezon mặc định" đặt riêng theo từng loại công ty (`newCompany.theoLoai[loai].dungSpDezon / chiaSe`, `GET /api/v1/dezon-share/options`); công ty tự đăng ký nhận luôn, form Tạo công ty tự điền theo loại; đã thử API + giao diện sáng / tối. (2026-12-18, local) Thêm "Sản phẩm Dezon hiện ở": bật / tắt riêng ở Danh sách sản phẩm và Bóc tách (`spNoi`, cột `catalog_places`, migration 0098, `GET /api/v1/dezon-share/mine`); tắt cả hai thì máy chủ không gửi sản phẩm Dezon; đã test Go, chưa thử trình duyệt. (2026-12-18, local) Chia sẻ Dezon mặc định theo loại thành TRẦN áp ngay cho mọi công ty của loại (kể cả công ty đang có); công ty chỉ chỉnh hẹp hơn, lựa chọn vượt trần bị khoá; không còn chép khi tạo / đăng ký công ty. (2026-12-18, local) Nhà cung cấp Dezon chọn Ẩn / Không giá / Có giá RIÊNG theo 3 nơi (tab Nhà cung cấp có mức giá từ 2026-12-21): tab Nhà cung cấp, Danh sách sản phẩm, Bóc tách (`brandNoi`, cột `place_brand_levels`, migration 0099); bảng 3 cột thay ô tích "Sản phẩm Dezon hiện ở"; chưa thử trình duyệt (2026-12-21, local) Thêm "Nơi hiện dự án Dezon" ở bước Chia sẻ Dezon (Chỉ Danh sách dự án, mặc định / Cả Bảng điều khiển; cột `is_on_dashboard`, migration 0101), đã thử trình duyệt; còn deploy. (2026-12-21, local) Bỏ hộp "Tính năng công ty mới" (trùng Trần quyền công ty mới): công tắc "Cho dùng danh sách sản phẩm của Dezon" chuyển vào "Chia sẻ Dezon mặc định" (chỉ áp cho công ty mới), phân hệ của công ty suy từ trần quyền của loại, kể cả khi tự đăng ký. | Admin | 🟡 |
| <a id="n60"></a>N60 | Phạm vi Danh sách sản phẩm theo tài khoản nhân viên, đặt ở bước Phân quyền của tài khoản: Tất cả (mặc định) / Chỉ sản phẩm tài khoản này nhập / Không thấy sản phẩm nào, kèm công tắc thấy Kho SP Dezon; máy chủ cắt ở mọi đường đọc sản phẩm (danh sách, bootstrap, xuất Excel, chi tiết) và chặn sửa sản phẩm ngoài phạm vi (2026-12-17: máy chủ + giao diện xong ở local, test Go xanh; còn thử trình duyệt sáng / tối, chạy migration 0097 trên production) | User | 🟡 |
| <a id="n61"></a>N61 | Dezon Pro duyệt SP + NCC của công ty con ở trang Yêu cầu, duyệt xong đưa vào kho Dezon: công ty không phải công ty chính nhập sản phẩm (Chưa duyệt) / tạo nhà cung cấp (Chờ duyệt, vẫn hiện trong công ty kèm nhãn Chờ duyệt / Từ chối + lý do); chỉ super duyệt / từ chối ở Cài đặt > QS PRO > Yêu cầu (2 khối mới "Sản phẩm chờ duyệt", "Nhà cung cấp chờ duyệt", lưới Tất cả công ty), admin / nhân viên công ty con chỉ xem; công ty chính giữ luật duyệt cũ. Duyệt = chép sang công ty chính (kho Dezon, theo Chia sẻ Dezon), bản gốc giữ nguyên, lần duyệt sau cập nhật đúng bản chép (bảng `dezon_reviews`, migration 0100); bỏ duyệt SP gỡ bản chép; công ty con sửa lại -> về Chờ duyệt; công ty con không thấy SP của mình 2 lần. Còn: thử trình duyệt, migration 0100 production | User + Admin | 🟡 |
| <a id="n62"></a>N62 | Tạo tài khoản nhà cung cấp ở Cài đặt > Quản trị Dezon Pro (2026-12-21, chỉ super): mục mới gồm biểu mẫu tạo + danh sách nhà cung cấp (số sản phẩm, số chờ duyệt, tài khoản). Mỗi nhà cung cấp = một công ty riêng loại `ncc`, dùng được ngay, kho sản phẩm riêng bắt đầu trống (không chép sản phẩm Dezon), kèm tài khoản admin; tạo xong super nhập sản phẩm bằng tab Nhập dữ liệu của QS khi "Xem như công ty" đó, sản phẩm Chưa duyệt, lên kho Dezon khi super duyệt ([N61](#n61)). API `GET` / `POST /api/v1/supplier-accounts`, tạo tài khoản không cần migration. Khi tạo (hoặc sửa sau) super chỉ định được tên nhà cung cấp ghi trên sản phẩm kho Dezon cho TỪNG TÀI KHOẢN: đúng tài khoản đó thấy ngay các sản phẩm này, chỉ xem, không sao chép, tài khoản khác cùng công ty không thấy theo (`PUT /supplier-accounts/:id/accounts/:userId/suppliers`, bảng `user_dezon_suppliers`, migration 0104; trước đó 0102 lưu theo cả công ty). Nút Khoá chặn đăng nhập của cả nhà cung cấp. Đã thử trình duyệt ở local (tạo, nhập form + Excel, khoá / mở, sáng + tối); phần chỉ định theo tài khoản (2026-12-21) chờ kiểm; giới hạn thêm theo thương hiệu ở [N65](#xong-n65). Còn: deploy + migration 0104 | Admin | 🟡 |
| <a id="n66"></a>~~N66~~ | ~~Kinh doanh - trang khách hàng theo 3 slide đề xuất: bước tiếp theo bắt buộc khi ghi nhận, cột Việc tiếp theo, gợi ý chuyển bước theo checklist, nhắc quản lý khi ở lại 1 bước quá 3 ngày, 1 ô Phạm vi + AI điền số liệu~~ (bỏ, 2026-12-23: hoàn tác toàn bộ, chưa ra bản nào) | User | - |
| <a id="n67"></a>N67 | Nhà cung cấp ghi danh sản phẩm vào dự án Dezon được chia sẻ / dự án chung đã duyệt của công ty khác ([N59](#n59), [N63](#xong-n63)) (2026-12-23): tài khoản công ty loại `ncc` chọn được các dự án này ở ô Ghi danh (nhãn "Cần duyệt"); mỗi lần ghi danh 1 sản phẩm vào 1 dự án = 1 phiếu chờ duyệt (trùng phiếu đang chờ báo 409); chỉ Super Admin / Dev duyệt hoặc từ chối (kèm lý do, tối đa 500 ký tự) ở Cài đặt > QS PRO > Yêu cầu, thẻ "Ghi danh sản phẩm vào dự án"; duyệt xong mới thêm 1 dòng vào Chưa phân tầng của dự án đích theo bản chụp sản phẩm; dự án của chính công ty NCC vẫn ghi thẳng; client nhận diện công ty NCC qua khoá `companyType` của `GET /api/v1/access/me`; duyệt không kiểm lại dự án còn được chia sẻ (Super/Dev tự quyết). Bảng `project_enroll_requests` (migration 0108), `POST /api/v1/projects/:id/enroll-requests`, `GET /api/v1/enroll-requests`, `POST /api/v1/enroll-requests/:rid/resolve`; quy trình [QT-20](flows/QT-20-ghi-danh-ncc-vao-du-an.md). Đã code + deploy production 2026-12-23 (migration 0108), còn thử trên app | Toàn hệ thống | 🟡 |
| <a id="n68"></a>N68 | Nhà cung cấp thêm nhà cung cấp vào dự án Dezon được chia sẻ / dự án chung của công ty khác, Super Admin / Dev duyệt (2026-12-23, mở rộng [N67](#n67)): tài khoản công ty loại `ncc` đang xem dự án dùng chung (chỉ xem) bấm "Ghi danh" ở tab Nhà cung cấp của chi tiết dự án (nút ghi "Thêm nhà cung cấp" chỉ với Super Admin / Dev / Mod, mọi tài khoản khác ghi "Ghi danh") -> chọn tên -> tạo 1 phiếu chờ duyệt (không ghi thẳng); chỉ nhà cung cấp của chính tài khoản, danh sách = đúng các thẻ ở tab Nhà cung cấp của người đó: (a) thương hiệu của sản phẩm thuộc công ty (sản phẩm không có thương hiệu bị bỏ) + (b) thương hiệu của sản phẩm kho Dezon được chỉ định cho tài khoản ([N65](#xong-n65)), trống thì nhà cung cấp; tên nhà phân phối được chỉ định không tự vào danh sách, không có tên công ty (vd sản phẩm thương hiệu "Meanwell" ghi nhà cung cấp "Công ty TNHH Thiết bị điện Kim Quang" -> hiện "Meanwell"); nguồn đọc ở `materials` (`contracts.OwnSupplierNamer`), `takeoff` không còn đọc `OwnNcc` trực tiếp, danh sách rỗng báo "Công ty bạn chưa có nhà cung cấp nào - nhập sản phẩm có thương hiệu trước", gợi ý lấy từ `GET /api/v1/supplier-requests/options`, không có "Nhập tên khác…", tên ngoài danh sách báo 403 "Chỉ thêm được nhà cung cấp của công ty bạn"; phiếu đang chờ hiện thành thẻ mờ nhãn "Chờ duyệt" trong lưới nhà cung cấp; tên đã có trong dự án báo 409, trùng phiếu đang chờ báo 409; Super Admin / Dev duyệt ở Cài đặt > QS PRO > Yêu cầu, thẻ "Ghi danh sản phẩm / nhà cung cấp vào dự án" -> tên được thêm vào danh sách nhà cung cấp (`nccThem`) của dự án đích, dưới công ty sở hữu dự án; từ chối kèm lý do. Sửa lỗi thẻ duyệt trống dù có phiếu chờ (từ migration 0086 super thuộc công ty Dezon nên danh sách bị lọc theo công ty Dezon): super không Xem như công ty nào thấy phiếu của mọi công ty, Xem như công ty X thì chỉ thấy X, tài khoản khác chỉ thấy công ty mình. Dự án của chính mình và công ty không phải NCC: như cũ. Dùng chung bảng `project_enroll_requests` với cột mới `kind` (`sp` / `ncc`, migration 0109), `POST /api/v1/projects/:id/supplier-requests`, `GET /api/v1/enroll-requests?kind=`, duyệt qua `POST /api/v1/enroll-requests/:rid/resolve`; quy trình [QT-20](flows/QT-20-ghi-danh-ncc-vao-du-an.md) mục Thêm nhà cung cấp. Đã code, còn migration 0109 + thử trên app + deploy | Toàn hệ thống | 🟡 |
| <a id="n69"></a>N69 | Marketing > Nhiệm vụ: Head giao việc cho thành viên, lưu ở máy chủ (2026-12-25). Đã có: Head = ô "Tạo" ở phân quyền, tạo việc (nhiều người làm, người viết content, lịch đăng), cả phòng xem việc của công ty; migration 0110, module `marketing`; người được giao bấm giờ (mỗi người 1 việc đang chạy) và nộp file / link / caption để duyệt, migration 0111; Head duyệt (1-5 sao) hoặc trả lại kèm lý do, dán link bài để sang Đã đăng, migration 0112; chỉ Head sửa được thông tin việc, người khác chỉ xem; danh sách có giờ làm, thanh bấm giờ; chuông báo khi được giao, nộp, duyệt, trả lại, xong content, bấm vào mở đúng việc; trao đổi trong việc, gọi @tên, migration 0113; Head xoá việc (hoàn tác trong 10 giây), lịch sử hoạt động, page và loại việc riêng của từng công ty, migration 0114; Head đổi trạng thái bằng cách kéo thẻ giữa các cột hoặc bấm bước ở popup; chỉ tài khoản quản trị duyệt / trả lại, nhân viên (kể cả có ô "Tạo") chỉ kéo tới Chờ duyệt, bảng việc tự cập nhật mỗi 5 giây (2026-12-27); ghi, xoá chi phí phát sinh trong việc, migration 0124 (2026-12-27); loại việc Buổi quay: giờ quay, địa điểm, thiết bị mang theo, Sắp quay / Đang quay / Đã quay xong, hủy có lý do và khôi phục, không đăng bài, migration 0125 (2026-12-28); buổi quay nộp video để Head duyệt / trả lại như việc khác (2026-12-29, test Go + build, chưa thử trình duyệt), tính vào Hiệu suất từ 2026-12-29 ([N70](#n70)); điểm quy đổi của loại Buổi quay lưu ở máy chủ theo tháng, mặc định 3 (2026-12-29, test Go + build, chưa thử trình duyệt); ô Người thực hiện lọc theo team của page, popup việc cao cố định, Trao đổi tự cuộn (2026-12-29). Còn: reach / tương tác của bài, tab Lịch cho buổi quay; chi tiết ở `marketing-trang-thai.md` | User, Admin | 🟡 |
| <a id="n70"></a>N70 | Marketing > Hiệu suất: số thật thay số mẫu trong trình duyệt (2026-12-25): Head và quản trị xem cả phòng, nhân viên xem của mình; KPI tháng và điểm quy đổi lưu chung công ty; ai xem được tab đều thấy số lead theo page (chỉ số lượng); nhập một lần 361 việc cũ từ Lark; việc mới tự gắn người viết content của team. Không gồm tab Chi phí, reach / tương tác, tab Lịch và buổi quay. Đã có (2026-12-26): chỉ Head sửa việc; tổng quan, bảng nhân sự, KPI theo page tính từ việc thật, cắt theo quyền; Head sửa KPI tháng và điểm quy đổi, áp dụng từ tháng đang sửa, cả công ty dùng chung; số lead theo page và theo tuần; Head chọn người viết content của mỗi team, việc mới tự gắn; lệnh nhập việc cũ từ Lark (`backend/cmd/marketing-import`, đã thử trên database tạm); buổi Đã quay xong tính vào số buổi, điểm, giờ làm, đúng hạn, ô tổng quan và KPI buổi theo team (2026-12-29). Còn: chạy lệnh nhập vào database đang dùng | User, Admin | 🟡 |
| <a id="n71"></a>N71 | Marketing > Chi phí: quản lý chi phí bằng số thật thay số mẫu trong trình duyệt (2026-12-25): nhân sự, thiết bị, phần mềm, phát sinh, ads theo page. chỉ Head (tài khoản quản trị) xem được; khoản phát sinh ghi trong việc, không cần duyệt. Đã có (2026-12-27): `GET /marketing/costs`, chia lương theo điểm, Head theo team, Ads theo chi tiêu, thiết bị và phần mềm theo điểm, ads và lead theo nguồn, phát sinh theo tháng của việc (ngày hoàn thành, Chờ duyệt theo ngày nộp, còn lại theo hạn, buổi quay theo Ngày quay; 2026-12-29), CTV theo giá job; thiết bị dùng khi quay chia cho các buổi Đã quay xong đã chọn thiết bị, phần buổi quay dồn vào chi phí / video (2026-12-29). Còn: thử với lương thật. Đọc lương, thiết bị, phần mềm từ [N72](#xong-n72); số bài, điểm, lead từ [N70](#n70). Không gồm ngân sách, duyệt chi, nối Tài chính, chốt kỳ | User, Admin | 🟡 |
### 2.3 Cần credential 🔑

| Mã | Tính năng | App | Trạng thái |
|---|---|---|---|
| <a id="n8-1"></a>N8.1 | Chat ([N8](#n8)): nhà cung cấp SMS thật cho mã OTP (cài interface `chat.SMSSender`; hiện `logSender` chỉ ghi mã vào log server nên server thật chưa đăng nhập chat được nếu không xem log) | Toàn hệ thống | ⬜ |
| <a id="n8-2"></a>N8.2 | Chat ([N8](#n8)): push FCM / APNs cho app mobile (cột `chat_devices.push_kind` đã nhận `fcm` / `apns`, API hiện chỉ nhận `webpush`) | Toàn hệ thống | ⬜ |

### 2.4 Subsystem lớn 🏗

| Mã | Tính năng | App | Trạng thái |
|---|---|---|---|
| <a id="n8-3"></a>N8.3 | Chat giai đoạn 2-3 ([N8](#n8), `backend/CHAT.md` mục 1 và 16): ảnh / video / tệp / tin nhắn thoại đã code 2026-11-02 (MinIO + presigned URL, `CHAT.md` mục 12, xem [mục 5](#xong-n8), quyết định D-17); trả lời / chuyển tiếp / thu hồi / sửa tin, reaction, tìm tin không dấu, đa thiết bị (danh sách thiết bị, đăng xuất từ xa, đăng nhập web bằng QR) đã code 2026-11-03 (migration 0023, xem [mục 5](#xong-n8)). Còn lại: thử giao diện giai đoạn 2 trên trình duyệt (camera quét QR, panel tìm tin, menu tin); `data-dictionary.md` / `erd.md` / `decisions.md` cho 0023; gọi thoại / video, mã hoá đầu cuối (E2E); với media: CDN, lưu trữ lạnh sau 90 ngày, nén / chuyển mã video, quét virus thật (ClamAV), tệp trên 200 MB (multipart), triển khai production (MinIO, `CHAT_S3_*`, migration 0020) | Toàn hệ thống | 🟡 |
| <a id="n1"></a>N1 | Refactor database sang PostgreSQL trực tiếp (`DATABASE_URL`, backend Go dùng `pgx`): đã triển khai trên database local `qspro_en2`; mọi tab QS đã chạy thử tự động trên trình duyệt (React + Go, database thử `qspro_gotest`, xem [N3](#xong-n3)); 2026-10-24 đã nạp `qspro_en2` lên PostgreSQL của VPS CloudFly (xem [N2](#n2)); còn người dùng thử tay trên dữ liệu thật, xoá 8 cột `DEPRECATED` (D-09; `delete_requests.note`, `product_combos.note`, `companies.last_reminder_date` / `reminder_milestone` đã ra khỏi danh sách ngày 2026-10-15 vì M15.2 / M10.2 / M17.3 dùng lại; migration 0010 / 0012 / 0013 đổi chú thích cột) - xem `docs/02-ky-thuat/database/ket-qua-trien-khai.md` mục 8 | Toàn hệ thống | 🟡 |
| <a id="n2"></a>N2 | Server Go + Gin (`backend/`, đã commit ở `5fa5d52` / `033c421`): đã chuyển mã; cấu hình deploy VPS đã có (`infra/deploy/`: Docker Compose + Caddy HTTPS phục vụ React và chuyển tiếp route Go cùng tên miền, PostgreSQL 17, script sao lưu / khôi phục / tạo super; hướng dẫn `docs/04-van-hanh/trien-khai-vps-cloudfly.md`), đã chạy thử trọn bộ trên máy 2026-10-22; 2026-10-24 đã chạy trên VPS CloudFly bằng IP (`http://222.255.184.134/qs`, mã chép thẳng từ máy phát triển, chưa qua GitHub) và nạp dữ liệu `qspro_en2` + 1430 file, mở cổng 80/443 ở Cloud Firewall của CloudFly, vào được từ Internet; tối 2026-10-24 chuyển sang `https://dezon.tech` (chứng chỉ Let's Encrypt, `www` và `http` chuyển về); còn bật Lark (`REPORT_JOB` và webhook đang tắt / giả), so vi sai job báo cáo và các nhánh chỉ chạy khi database thiếu cột - xem `backend/docs/ARCHITECTURE.md` mục "Việc còn mở" | Toàn hệ thống | 🟡 |

---

## 3. Ưu tiên tiếp theo

> Thứ tự dưới đây là **gợi ý của Claude, chưa được duyệt** — xếp theo "chỉ còn thiếu nối giao diện" trước, "cần quyết định nghiệp vụ" sau.

1. Hai hạng mục lớn ở mục 2.4: [N2](#n2) (bật Lark trên VPS CloudFly theo `docs/04-van-hanh/trien-khai-vps-cloudfly.md`) và [N1](#n1) (người dùng thử trên dữ liệu thật, xoá cột D-09)
2. Chủ sản phẩm xác nhận các GIẢ ĐỊNH đã ghi trong mục 5 (gần nhất: M1.2, M6.1, M10.1, M17.3)

---

## 4. Cách thêm tính năng

- Việc thuộc module có sẵn → mục 2.1, mã `M<số module>.<số thứ tự>` (số kế tiếp trong module đó), anchor `m<module>-<số>`.
- Tính năng mới ngoài các module trên → mục 2.2, mã N tiếp theo (`hiện tại: N73`), anchor `n<số>`; dùng xong thì tăng số ở đây.
- Cần tài khoản / khoá bên thứ ba → mục 2.3. Hạng mục lớn cần làm riêng một đợt → mục 2.4.
- Quy tắc cập nhật đầy đủ: `.claude/rules/docs/roadmap-sync.md`.

---

## 5. Đã xong

### App User

<a id="xong-1"></a>
#### M1 - Đăng nhập & phiên

- Đăng nhập bằng tên đăng nhập hoặc email cùng mật khẩu
- Tự vào thẳng ứng dụng khi trình duyệt còn phiên hợp lệ
- 2026-11-16: Vào QS không còn màn chờ kiểu intro; từ lần thứ 2 trên cùng máy (kể cả F5 / tab mới) QS hiện ngay từ bản đệm IndexedDB (dự án + danh mục SP + dòng của dự án đang mở, theo phiên + công ty, xoá khi đăng xuất / hết phiên) rồi đồng bộ bản mới ở nền; trong lúc đồng bộ chặn thao tác (nhãn "Đang đồng bộ…", khoá ghi ở tầng API) - 🟡 đã thử Chrome headless ở local + 2 vòng rà soát, chưa deploy
- Phiên làm việc 7 ngày, một tài khoản dùng được nhiều máy cùng lúc
- Chặn đăng nhập khi tài khoản bị khoá, chưa thuộc công ty, công ty tạm khoá hoặc hết hạn
- Kiểm tra lại tài khoản và công ty ở mỗi thao tác, mất phiên trong tối đa 30 giây khi bị khoá
- Tự mã hoá mật khẩu đang lưu dạng chữ thường ở lần đăng nhập đầu
- Hiện tên, vai trò, công ty; đổi logo và tên trang theo công ty
- Ẩn các tab không được cấp, tự chuyển sang tab đầu tiên được phép
- Tự đổi mật khẩu (phải nhập đúng mật khẩu hiện tại)
- Lưu và xoá bộ cột "Của tôi" theo tài khoản, giữ khi sang máy khác
- Lưu các bảng cột đặt tên của Bóc tách theo tài khoản
- Phần thô 3.1 có cùng bộ sửa bộ cột như các đề mục khác: nút sửa ở dải chip (Tạo mới / Lưu đè / Huỷ) và ở khung "Chọn nhanh cột" (kéo sắp xếp, xoá, đặt mặc định); lưu theo tài khoản (`ui_prefs` khoá `ptCols` / `ptPresets` / `ptOrder`) - 🟡 build + test qua, chưa thử trên giao diện
- Dải nhắc "Đã có bản cập nhật mới" với nút Tải lại ở module QS React (M1.1): server Go gửi header `x-app-ver` trên mọi response `/api/v1` (kể cả 401 / 403 / 404 không có route), cùng giá trị với cổng `/api/:fn`; React thấy giá trị khác lần đầu thì hiện dải, bấm "Tải lại" để nạp bản mới; giao diện tối có nền dải sáng hơn để không lẫn vào thanh trên
- Đăng xuất làm phiên hết hiệu lực ngay ở máy chủ (M1.2): bảng phiên đăng nhập (migration 0014 `user_sessions`), token mang id phiên; đăng xuất chỉ thu hồi phiên đó, máy khác của cùng tài khoản vẫn dùng tiếp; tự đổi mật khẩu đóng các phiên khác; admin đặt lại mật khẩu thu hồi mọi phiên của tài khoản đó (tự đặt cho mình thì giữ phiên đang dùng); giao diện bị thu hồi phiên thì về màn đăng nhập với "Phiên đã hết, mời đăng nhập lại.". GIẢ ĐỊNH (chủ sản phẩm có thể đổi): token cấp trước 0014 (không có id phiên) bị từ chối, người dùng đăng nhập lại một lần; khoá tài khoản không xoá phiên (mở khoá thì token cũ dùng tiếp); chạy nhiều tiến trình server thì tiến trình khác còn nhận token đã thu hồi tối đa 30 giây (cache phiên). Database chưa chạy 0014 -> 500 báo đích danh bảng thiếu
- Ghi nhật ký đăng nhập, đăng nhập sai, đăng xuất, đổi mật khẩu

<a id="xong-2"></a>
#### M2 - Bảng điều khiển

- Phân loại Danh sách dự án: lọc Đang báo giá / Đang thực hiện / Đã thực hiện (theo ô Trạng thái của bản nháp; Bản nháp cũ = Đang báo giá, Hoàn thành = Đã thực hiện), chọn năm, danh sách chia khối theo năm
- Thẻ "Đang làm việc" cho bản nháp đang mở
- 5 ô số liệu: số dòng, giá vốn, giá bán chưa VAT, tổng thanh toán gồm VAT, lợi nhuận và biên
- Biểu đồ giá trị theo nhóm hạng mục
- Danh sách dự án gom các bản nháp cùng tên thành một thẻ
- Ô tìm kiếm dự án
- Tự mở bản nháp đầu danh sách khi vào ứng dụng
- Nút "Dùng" để chuyển sang bản nháp khác
- Đổi tên bản nháp ngay trên Bảng điều khiển
- Chip gắn / bỏ link Dezon của dự án
- Mở hộp "Thông tin dự án" từ thẻ dự án

<a id="xong-3"></a>
#### M3 - Dự án

- Xuất Excel Sản phẩm trong dự án / Bảng chi phí: nhúng ảnh sản phẩm, viền bảng, canh giữa theo chiều dọc, số nguyên không còn dấu chấm thừa, độ rộng cột theo màn hình (cờ `dep` của /export/bang, chỉ bản Go)
- Tạo dự án mới (tên, khách hàng, số điện thoại, địa chỉ, link Dezon, VAT)
- Thêm bản nháp mới cho một dự án
- Đặt bản chính cho dự án nhiều bản nháp: nút "Đặt bản chính" cạnh tên bản nháp (thẻ dự án + dạng thanh), bấm lại để bỏ; lưu chung công ty `__cty.daBanChinh` (2026-11-19, chưa thử trên trình duyệt) - 🟡
- Mở bản nháp và nạp dòng bóc tách cùng dữ liệu rời
- Sửa thông tin chung, áp cho mọi bản nháp của dự án
- Sửa thông tin riêng từng bản nháp (trạng thái, VAT, mã báo giá, quy mô, diện tích, ghi chú...)
- Cập nhật phần trăm tiến độ
- Nhân bản bản nháp, chọn phần sao chép (Bóc tách, Xuất báo giá, Phần thô)
- Xoá một bản nháp
- Xoá cả dự án
- Tự lưu dữ liệu rời của bản nháp lên máy chủ
- Tự đưa bản lưu cũ trên trình duyệt lên máy chủ
- Mỗi công ty chỉ thấy dự án của mình
- Ô chọn dự án và thẻ dự án phía trên các màn hình
- Lối mở "Thông tin dự án" (M3.1, QT-09 Q-12): hộp Thông tin dự án (cùng nội dung trang `v-project` cũ, không dựng trang riêng) mở từ thẻ dự án ở Bóc tách, Chi phí, Xuất báo giá, Mua hàng, Dự án và từ banner, thẻ dự án, dòng bản nháp ở Bảng điều khiển; kiểm bằng admin + nhân viên 2026-10-15
- Phiếu IT #89, #111 (2026-12-09, local, chưa deploy): Tổng diện tích / Diện tích báo giá không lặp đơn vị ("220m2" hiện "220 m²"), nhãn "Phân khúc" đổi "Loại dự án", thêm trường "Giới thiệu dự án" (migration 0083, cột `projects.introduction`); chip "Dự án có báo giá" giữ bề ngang khi đang đếm nên thanh công cụ Danh sách dự án không rung

<a id="xong-4"></a>
#### M4 - Bóc tách

- Chọn đề mục trong cây hạng mục, lọc bảng theo đề mục
- Thêm hạng mục 3.2.6.3 "CB - tủ điện" dưới Thiết bị điện (2026-12-15, local); SP ngành Công tắc - ổ cắm có hạng mục Thiết bị đóng cắt / Tủ điện chuyển sang 3.2.6.3 (máy chủ tự tính đề mục theo hạng mục, không cần migration), dòng Bóc tách cũ giữ đề mục cũ; danh sách Chọn ngành hàng bỏ chữ '· sản phẩm'; CB - tủ điện thành ngành riêng ở Nhập dữ liệu và Danh sách sản phẩm (lưu vẫn ngành ct + hạng mục CB)
- Thêm tầng / phòng và đặt tầng đang thêm
- Thêm sản phẩm từ danh mục (bấm dấu cộng hoặc kéo thả), tự cộng dồn số lượng khi trùng
- Thêm dòng trống để tự nhập
- Chọn sản phẩm cho dòng hoặc tạo sản phẩm mới vào danh mục
- Sửa ô trực tiếp, tự tính giá đại lý, đơn giá, thành tiền
- Gõ Markup, Margin hoặc Lợi nhuận (VND) để tính ngược giá bán
- Sửa hàng loạt: chuyển tầng, đặt lợi nhuận, sửa cột
- Sao chép, nhân bản, xoá nhiều dòng
- Kéo thả đổi vị trí dòng và thứ tự tầng, đổi tên tầng
- Sắp xếp và lọc theo cột
- Cập nhật dòng lệch so với danh mục (từng dòng hoặc cả bản nháp)
- Hộp "Cập nhật giá theo Danh sách sản phẩm": bấm từng dòng mở chi tiết (giá bán lẻ / CK đại lý cũ -> mới, người sửa cuối trong Danh sách SP, lịch sử sửa sản phẩm: trường, nội dung cũ -> mới, người sửa, thời gian); dòng chỉ đổi CK hiện "CK cũ -> CK mới"
- Chế độ Bảng tính và Bảng thường
- Hạng mục tự tạo trong cây

<a id="xong-5"></a>
#### M5 - Phần thô & công tác

- Nhập công tác bằng form (tên, hạng mục, đơn vị tính, giá, ảnh, ghi chú, thông số) với giá bán lẻ / chiết khấu / giá đại lý tự tính qua lại
- Danh sách chờ trên trình duyệt: sửa, xoá rồi lưu hàng loạt vào cơ sở dữ liệu, dòng lỗi ở lại kèm lý do
- Tuỳ chọn thêm luôn công tác vừa lưu vào bảng khái toán của dự án đang chọn
- Danh mục công tác ở 3.1 Phần thô: thẻ lọc Tất cả / Chưa duyệt / Đã duyệt / Yêu thích, tìm kiếm và bộ lọc
- Sửa công tác trong cửa sổ cập nhật, sửa nhanh từng ô trên bảng và sửa hàng loạt một trường
- Duyệt / bỏ duyệt công tác (từng dòng hoặc nhiều dòng); sửa nội dung tự đưa về Chưa duyệt
- Đánh dấu yêu thích dùng chung cho cả công ty
- Xoá một hoặc nhiều công tác
- Xem lịch sử thay đổi của từng công tác (200 dòng mới nhất)
- Tải danh sách công tác ra Excel (toàn bộ đang lọc hoặc các dòng đã chọn)
- Thư viện công tác trong tab Bóc tách theo 4 loại báo giá; thêm vào bảng Phần thô bằng dấu cộng, kéo thả, cả nhóm, một dự án mẫu có sẵn, bộ dự toán
- Bảng Phần thô tự tính khối lượng, thành tiền, lợi nhuận, VAT và tổng theo hạng mục
- Bảng Phần thô tự lưu theo dự án lên máy chủ
- Công tác có phân loại đề mục hiện thêm ở đề mục hoàn thiện 3.2.x và thêm được vào bảng bóc tách
- Nhập công tác từ file (M5.1): Nhập dữ liệu > Phần thô có "Tải file mẫu" (`/mau-nhap-cong-tac.xlsx`, byte = bản cuối trong git) và "Chọn file Excel/CSV"; máy chủ Go đọc file (`POST /api/v1/work-items/import/parse`, không ghi gì) rồi đưa vào danh sách chờ, lưu bằng đường lưu công tác sẵn có; dòng lỗi ở lại kèm "Dòng N: lý do" (đúng số dòng trong file), chỉ lưu được sau khi sửa trong form (Loại báo giá / Cách tính đọc không được thì để trống, bắt chọn lại); dòng "Ghi chú:" của file mẫu bị bỏ; file hỏng báo lỗi tiếng Việt. Giả định: cột "Thứ tự" tuỳ chọn; thiếu Hạng mục là lỗi như form nhập tay; số đọc kiểu VN như form ("450.000" = 450000), số âm / chữ là lỗi; tối đa 2000 công tác mỗi file
- Lọc thư viện theo nhà thầu (M5.2): ô "Tên nhà thầu" ở thư viện 3.1 = 4 nhà thầu cũ (H77, Decox, TTP, Unicons) ∪ nhà thầu có trong công tác của công ty, kèm số công tác theo loại báo giá đang chọn; chọn một nhà thầu thì thư viện chỉ còn công tác của nhà thầu đó (không phân biệt hoa thường / khoảng trắng), nhóm trống ghi "Nhà thầu X chưa có đơn giá cho mục này"; gợi ý ô Nhà thầu ở form nhập và hộp Cập nhật dùng cùng danh sách. Giả định: mỗi công tác gắn 1 nhà thầu với đơn giá riêng; chọn nhà thầu chỉ LỌC, không đổi giá dòng đã có trong bảng; công tác dựng sẵn (không thuộc dữ liệu công ty) không có nhà thầu nên bị ẩn khi chọn nhà thầu
- Ô "Thứ tự" của công tác (M5.3) ở form Nhập dữ liệu > Phần thô, hộp Cập nhật công tác và cột sửa nhanh ở Danh sách SP 3.1 (số nguyên ≥ 0, chỉ công tác của công ty); thư viện sắp theo loại báo giá rồi Thứ tự như máy chủ, đổi Thứ tự thấy ngay không cần tải lại; nhóm đứng theo công tác có thứ tự nhỏ nhất. Lưu ý: sửa Thứ tự cũng đưa công tác về Chưa duyệt như mọi lần sửa
- Thẻ công tác ở thư viện 3.1 hiện việc con (Thông số kỹ thuật) thành chip, 3 việc đầu + "+N việc"; bảng Phần thô co lại khi mở khung lọc / yêu thích / dự án mẫu (2026-11-26, chưa thử trên trình duyệt) - 🟡
- Bảng Phần thô theo bộ cột đầy đủ của file mẫu Prelim (28 cột: Mã số bản vẽ, Dòng / Mã sản phẩm, Nhà cung cấp, Hình ảnh, L / B / H, Giá cost + CK nhà thầu -> Giá đại lý, %LN/giá vốn mục tiêu -> Đơn giá, CK khách -> Đơn giá sau CK, Markup / Margin sau CK, Trạng thái); chip mặc định mở theo file; công thức đổi sang %LN trên giá vốn (Đơn giá = Giá đại lý × (1 + %)), khối lượng = L × B × H × Hệ số (dòng cũ vẫn Diện tích × Hệ số); báo giá in đơn giá sau CK (2026-11-26, chưa thử trên trình duyệt) - 🟡
- Công tác có ô "Mã sản phẩm" (migration 0055 `work_items.product_code`, form công tác, file nhập cột tuỳ chọn "Mã sản phẩm"); thêm vào bảng Phần thô thì mã vào cột Mã sản phẩm (2026-11-26, chưa thử trên trình duyệt) - 🟡
- Bảng Phần thô có cột "Mô tả" (sau Tên sản phẩm, mặc định mở) = các việc trong Hạng mục công việc / Thông số của công tác, mỗi việc 1 dòng, sửa được (2026-11-26, chưa thử trên trình duyệt) - 🟡
- Xuất báo giá: chọn "3.1 Phần thô" ở khung Bật / tắt từng cột -> chip cột riêng theo bộ cột Phần thô (`bgCfg.colPT`, mặc định Tên SP · Mô tả · ĐVT · KL · Đơn giá · Thành tiền · Ghi chú); cột giá vốn / lợi nhuận chỉ in khi xuất kèm cột nội bộ; file Excel chưa theo chip này. Chip giá vốn của bảng Phần thô tô đỏ (2026-11-26, chưa thử trên trình duyệt) - 🟡
- Nút + ở tên nhóm thư viện 3.1 mở hộp chọn: tick từng công tác + số lượng (Khối lượng / Diện tích) rồi "Thêm N đã chọn", hoặc "Thêm cả nhóm" như cũ (2026-11-26, chưa thử trên trình duyệt) - 🟡
- Nhóm "I. Prilem" (12 công tác từ file I.Prilem.xlsx) đứng đầu 3.1 Phần thô, các nhóm cũ đánh lại II..XVI; đã kiểm trên trình duyệt (2026-12-04, local, chưa deploy)
- Công tác có 4 trường giá mới (migration 0077 `work_items`: `cost_price` Giá cost nhà thầu, `contractor_discount_pct` CK nhà thầu, `target_markup_pct` LN/giá vốn mục tiêu, `customer_discount_pct` CK khách; khoá client `giaNCC` / `ckNT` / `mkPct` / `ckKH`); `giaNCC` / `ckNT` / `mkPct` ẩn theo nhóm số nhạy cảm như Giá đại lý; máy chủ kiểm khoảng (0-100%, không âm) và báo lỗi tiếng Việt (2026-12-04, local, chưa deploy; production cần `migrate` + khởi động lại server)
- Nhập dữ liệu > Xây dựng · công tác phần thô: form làm lại theo bảng Phần thô của Bóc tách (Thông tin sản phẩm: Dòng SP, Mã SP, Tên, NCC, ĐVT, KL; Mô tả · việc con mỗi dòng 1 việc; Hình ảnh; Giá: Giá cost -> CK NT -> Giá đại lý -> LN mục tiêu -> Đơn giá -> CK khách -> Đơn giá sau CK, tự tính như Bóc tách; Phân loại; Ghi chú · tài liệu), danh sách chờ có cột giá như bảng; đã thử trọn luồng trên trình duyệt: nhập form -> lưu -> thư viện 3.1 -> Danh sách SP -> thêm vào dự án, giá chép đúng vào dòng (2026-12-04, local, chưa deploy)
- Nhập file công tác (`POST /api/v1/work-items/import/parse`) nhận thêm file bày như bảng Phần thô (dòng nhóm như "I.Prilem" = Dòng sản phẩm, 1 công tác trải nhiều dòng gộp ô, mỗi dòng 1 việc con, ô % đọc đúng); file mẫu cũ không đổi hành vi; đã thử file I.Prilem đọc đủ 12 dòng (2026-12-04, local, chưa deploy)
- Thư viện 3.1: nút + ở tên nhóm mở khung "Chọn công tác" neo cạnh thư viện (như khung Thông tin sản phẩm) thay popover nổi: tick + khối lượng / diện tích, Chọn tất cả, Tạm tính, Thêm N đã chọn / Thêm cả nhóm, nút xem thông tin công tác; ô đã tick giữ theo dự án + nhóm (khoá theo tên, không theo vị trí). Danh sách SP 3.1: hộp "Thông tin công tác" bày lại 2 cột thẳng hàng, bỏ dòng lặp; đã thử trên trình duyệt sáng / tối (2026-12-04, local, chưa deploy)
- Thư viện 3.1 ở Bóc tách: thẻ hiện Mã SP trước tên; panel "Thông tin công tác" có khối giá đầy đủ (Giá cost, CK NT, Giá đại lý, LN mục tiêu, Đơn giá, CK khách, sau CK, lợi nhuận · markup) và khối "Mô tả · việc con" đánh số; thêm công tác vào bảng Phần thô chép Mã SP, NCC, Mô tả, Giá cost, CK NT, LN mục tiêu, CK khách; đã kiểm trình duyệt sáng / tối, 1920 / 1366 (2026-12-04, local, chưa deploy)
- Danh sách sản phẩm ngành Phần thô làm lại giống danh sách Sơn nước: băng navy (hạng mục, lọc, tìm, Tất cả / Chưa duyệt / Đã duyệt, Bảng / Lưới / Danh sách, Cột hiển thị), cột theo bảng Phần thô của Bóc tách (Mã SP, Dòng SP, Mô tả, NCC, Giá cost, CK NT, Giá đại lý, LN mục tiêu, Đơn giá, CK KH, Đơn giá sau CK, Markup, Margin, Lợi nhuận...), sửa nhanh trong ô tự tính lại giá, popup chi tiết (2026-12-04, local, chưa deploy; đã kiểm trình duyệt sáng / tối 1920 / 1366, 6 ngành khác không hồi quy)
- Tải Excel ở Danh sách SP Phần thô (M5.4): route mới `POST /api/v1/work-items/export`, 28 cột (thêm Thông số kỹ thuật nguyên văn), theo đúng thứ tự / bộ lọc của bảng, cột giá ẩn theo quyền; file nhập lại được ở Nhập dữ liệu; sửa nhanh giá không còn xoá Đơn giá của công tác cũ chưa có Giá đại lý, MROUND như Excel (2026-12-04, local, chưa deploy)

<a id="xong-6"></a>
#### M6 - Tờ bìa (khái toán)

- Tự dựng tờ bìa 26 mục từ mẫu chuẩn khi bản nháp chưa có tờ bìa
- Tự cộng tiền từng mục nhỏ từ các dòng bóc tách cùng mã hạng mục
- Cộng thêm bảng Phần thô vào mục 3.1
- Mục cha tự bằng tổng mục con, tổng tờ bìa và tỷ trọng % từng mục
- Sửa tay ô chi phí (lưu ngay) kèm nhãn "tự động" / "sửa tay"
- Bỏ sửa tay từng mục hoặc "Lấy lại số từ bóc tách" cho cả tờ bìa
- Sửa số thứ tự, tên, mô tả; thêm mục lớn / mục nhỏ; xoá mục (xoá mục và sửa tên mục lớn chỉ có ở Mẫu 2)
- Ẩn / hiện mục lớn trên tờ bìa, lưu theo bản nháp
- Sửa thông tin đầu tờ bìa (mã báo giá, khách hàng, quy mô, diện tích, nhu cầu, phân khúc)
- Nạp lại mẫu chuẩn và Lưu tờ bìa
- Hai kiểu trình bày Mẫu 1 / Mẫu 2, nhớ trên máy
- Bảng tính diện tích theo hệ số và nút "Áp vào tờ bìa"
- Tự lưu số đang hiện vào tờ bìa trước khi xuất Excel
- Đơn giá phần thô / m² đất (M6.1): khối "Bảng tính diện tích (hệ số)" ở Xuất báo giá > Chỉnh sửa có dòng chỉ đọc "Đơn giá phần thô / m² đất" = chi phí mục 3.1 trên tờ bìa ÷ diện tích khu đất (Dài × Rộng), kèm dòng ghi chú công thức. GIẢ ĐỊNH chờ chủ sản phẩm xác nhận: chỉ hiển thị (không lưu, không vào bản xem trước / Excel); diện tích 0, tờ bìa chưa có 3.1 hoặc 3.1 âm thì hiện "—"

<a id="xong-7"></a>
#### M7 - Chi phí

- Dải tổng đầu trang: vốn, giá bán, lợi nhuận, biên, VAT, tổng thanh toán
- Lọc theo hạng mục dùng chung cho mọi màn hình
- Cộng Phần thô và trừ chiết khấu báo giá khi xem tất cả hạng mục
- Thẻ Tổng quan chi phí kèm biểu đồ theo hạng mục và theo nhà cung cấp
- Tìm kiếm và chip cảnh báo: đang lỗ, biên thấp, chưa có giá bán, chưa có giá vốn
- Gom theo hạng mục / tầng / nhà cung cấp, có tổng từng nhóm
- Sắp xếp theo cột, bật tắt 14 cột hiển thị
- Sửa giá và số lượng ngay trong bảng, ghi thẳng vào dòng bóc tách
- Đặt nhanh lợi nhuận % cho nhiều dòng
- Đặt biên lợi nhuận mục tiêu để tính lại giá bán
- Biên tối thiểu theo bản nháp, tô vàng dòng biên thấp
- Sửa VAT của bản nháp
- So sánh các bản nháp của cùng dự án
- Xuất Excel đúng bảng đang xem; gợi ý khi hạng mục đang lọc trống

<a id="xong-8"></a>
#### M8 - Xuất báo giá

- Xem trước báo giá nhiều trang: trang 1 tờ bìa, từ trang 2 bảng chi tiết
- Chọn hạng mục đã bóc để đưa vào báo giá
- Chọn cột xuất, dùng chung với bảng Bóc tách
- Mặc định ẩn cột nội bộ, có lựa chọn "Xuất kèm (bản nội bộ)"
- Chỉnh trình bày: mỗi phần 1 trang, số dòng mỗi trang, mức phóng, kéo đổi thứ tự / độ rộng cột
- Tổng kết & điều khoản: chiết khấu tổng, ngày báo giá, hiệu lực, tiến độ thanh toán, ghi chú
- Thông tin công ty (tên, logo, địa chỉ, liên hệ) trên bản xem trước và bản in
- Xuất Excel nhiều trang tính: Tờ bìa, Tổng cộng, 3.2 Phần hoàn thiện, 3.1 Phần thô, chi tiết theo nhóm
- Nhúng ảnh sản phẩm vào file Excel (bỏ qua ảnh webp / gif / svg và ảnh trên 5 MB)
- Cảnh báo dòng đang dùng giá cũ trước khi xuất Excel
- Xuất PDF / In khổ A4 ngang qua trình duyệt
- Tự chốt phiên bản khi xuất, chốt tay, lịch sử phiên bản, xem lại và so sánh
- Cảnh báo khi tổng tờ bìa khác tổng trang cuối
- Nút xuất Excel ở các tab khác, tải danh sách sản phẩm và file mẫu nhập liệu
- Excel báo giá theo thông tin công ty, tiến độ thanh toán và ghi chú như bản xem trước (M8.1): tờ bìa có tên + địa chỉ / liên hệ công ty (logo nhúng nếu là ảnh PNG / JPG tải được), sheet "Tổng cộng" có Ngày báo giá · Hiệu lực, TIẾN ĐỘ THANH TOÁN (Đợt i: nội dung | số tiền | tỷ lệ %), GHI CHÚ & ĐIỀU KHOẢN, Người lập; không còn ghi cứng tên một công ty. Giả định: chữ / số lấy nguyên từ bản xem trước (máy chủ không tính lại), bố cục Excel của khối tổng kết là của bản Go; logo best-effort (logo mặc định `/logo.svg` là SVG nên không nhúng)
- Excel theo Mẫu 1 / Mẫu 2 của tờ bìa và thứ tự / độ rộng cột đã kéo ở bản xem trước (M8.2): Mẫu 1 có cột NỘI DUNG, ô NO / HẠNG MỤC gộp theo mục lớn, mục có con in đậm "(gồm các mục dưới)". Giả định: Mẫu 2 = bố cục Excel cũ; độ rộng chỉ áp cho cột người dùng đã kéo (cột khác giữ bề rộng cũ)
- Ô "Hiện trạng" của dự án (M8.3, cột `projects.current_condition`, migration 0011): nhập ở hộp Thông tin dự án và đầu tờ bìa (nhiều dòng), in ở bản xem trước và Excel (giữ xuống dòng). Giả định: chỉ ghi khi người dùng đổi ô này; Excel chỉ in khi giao diện gửi thông tin trình bày (React luôn gửi)

<a id="xong-9"></a>
#### M9 - Mua hàng & đề xuất

- Thêm dòng ngay trong nhóm NCC (vật tư phát sinh, thành dòng của dự án); cột "Ngày cần đặt" và "Tiến độ hàng" (Chưa đặt / Đã đặt / Đang sản xuất / Đang giao / Đã nhận đủ / Giao thiếu) cho từng dòng
- Hộp "Thêm dòng" chọn sản phẩm có sẵn trong danh mục (tìm không dấu, mặc định SP của NCC đó) hoặc vật tư ngoài danh mục; nhập luôn SL, ngày cần đặt, tiến độ hàng
- Xem sản phẩm bóc tách của dự án gom theo nhà cung cấp, có VAT và tổng tiền
- Nhập giảm giá nhà cung cấp theo từng dòng hoặc cho cả nhà cung cấp
- Chọn / bỏ chọn nhà cung cấp và gửi một hoặc nhiều đơn cùng lúc
- Bắt buộc nhập Người gửi và Phòng ban trước khi gửi
- Mỗi nhà cung cấp thành một đơn riêng ở trạng thái Chờ duyệt
- Báo admin trong ứng dụng và gửi thẻ yêu cầu mua hàng vào nhóm Lark
- Danh sách Đơn đã gửi theo dự án, có nút tải lại
- Đánh dấu Đã đặt hàng rồi Đã nhận hàng cho đơn đã duyệt
- Tải Excel của từng đơn
- Cảnh báo sản phẩm đã nằm trong đơn trước đó
- Lập đề xuất chiết khấu theo từng dòng và gửi phiếu
- Lập đề xuất thanh toán theo đợt (chia nhanh 2 / 3 / 4 đợt, lưu nháp) và gửi phiếu
- Danh sách và chi tiết Phiếu đề xuất đã gửi của dự án
- Người gửi nhận thông báo khi đơn hoặc phiếu được duyệt / từ chối
- Kết quả gửi Lark của đơn mua hàng (M9.1): máy chủ ghi "ok" / "loi" sau khi gửi thẻ Lark; chi tiết đơn có dòng "Kết quả gửi Lark" (Đã gửi / Lỗi gửi Lark / Chưa rõ), tab Mua hàng có chip "Lark: ..." ở từng đơn đã gửi, gửi đơn mà Lark lỗi thì hiện cảnh báo "Đã lưu đơn nhưng gửi Lark thất bại". Giả định: các đơn "ok" tạo trước bản này là giá trị mặc định lúc lưu, không phải xác nhận đã tới Lark (hiện là "Đã gửi")

<a id="xong-10"></a>
#### M10 - Danh sách sản phẩm

- Xem nhanh sản phẩm (ảnh lớn + thông số) từ panel "Sản phẩm trong dự án", ảnh dòng ở tab Dự án và bảng Bóc tách; khung xem ảnh lớn phóng to / thu nhỏ (lăn chuột, nút − / +, phím + − 0, bấm đúp, kéo ảnh)
- Cột "Mã sản phẩm" riêng (ngay sau Sản phẩm, bật sẵn): sửa mã hàng loạt ở chế độ Edit, rời ô là lưu
- Sửa hàng loạt: ô tìm trường (gõ không dấu được), danh sách trường xếp theo chữ cái
- Thanh tiến độ % khi sửa / xoá hàng loạt
- Sửa hàng loạt "giá trị cũ -> giá trị mới": chọn giá trị cũ (liệt kê giá trị đang có + số SP), chỉ sửa SP đang có đúng giá trị đó
- Tab "Trùng mã": lọc sản phẩm trùng mã + NCC, mỗi bản 1 dòng xếp cạnh nhau để xoá bản dư; form Nhập dữ liệu báo đỏ mã đã có (trùng cả NCC thì ghi rõ)
- Tab "Trùng mã" đổi thành "Trùng SP": chỉ tính trùng khi cùng mã + NCC + tên + mọi thông số kỹ thuật (biến thể cùng mã khác màu / kích thước / bề mặt không còn bị tính); so bỏ qua cách ghi (hoa / thường, dấu, khoảng trắng, đơn vị trong ngoặc: "600 x 600 (mm)" = "600x600"), bỏ qua giá / chiết khấu / link tài liệu / ghi chú
- Sửa nhanh: ô Ảnh tải / dán (Ctrl+V, kéo thả) / copy sang SP khác / xoá hình đại diện ngay trên bảng, không cần mở Cập nhật SP
- Cột hiển thị: ô tìm trường dữ liệu (gõ không dấu), Hiện / Ẩn tất cả cột khớp một lần
- Cột Nhóm sản phẩm (series) để trống tự hiện theo Dòng sản phẩm (sửa nhanh: hiện mờ trong ô, gõ vào mới lưu series riêng)
- Bộ lọc "Dòng sản phẩm" lấy đúng cột Dòng SP (trước lấy Nhóm SP / series nên lọc thiếu)
- Bộ lọc: chọn Thương hiệu thì ô Hạng mục / Dòng sản phẩm chỉ liệt kê giá trị của thương hiệu đó (Dòng SP lọc thêm theo Hạng mục đang chọn)
- Bấm ảnh SP ở bảng / thẻ (cả chế độ sửa nhanh) mở ảnh lớn, ←/→ lướt liên tục qua ảnh mọi SP trên trang, có tên · mã
- Biến thể dạng bảng (Nhập dữ liệu + Tạo nhanh biến thể ở Danh sách SP): mỗi dòng 1 biến thể, cột theo ngành (gạch: Kích thước · Bề mặt · Màu), Mã / Giá / Ảnh riêng, nhân bản dòng, dán bảng từ Excel
- Thông báo "Sản phẩm chờ duyệt" cho admin + tài khoản có quyền duyệt khi nhân viên thêm / sửa SP (gom 1 phút thành 1 thông báo, chỉ bản Go)
- Chế độ Edit đi bằng bàn phím như bảng tính: ↑ ↓ sang dòng trên / dưới cùng cột, Enter lưu + xuống dòng (Shift+Enter lên), ← → ở đầu / cuối chữ sang ô bên cạnh, Tab như cũ
- Xem danh mục theo bốn khung nhìn: Tất cả, Chưa duyệt, Đã duyệt, Yêu thích
- Sửa sản phẩm trong hộp Cập nhật, kèm lịch sử thay đổi từng trường
- Sửa nhanh ngay trên bảng và hoàn tác (Ctrl+Z, tối đa 50 bước)
- Sửa hàng loạt một trường cho nhiều sản phẩm
- Duyệt / bỏ duyệt từng sản phẩm, cả nhóm biến thể hoặc hàng loạt
- Lưu & duyệt trong một lần bấm
- Sản phẩm đã duyệt tự về Chưa duyệt khi bị sửa ở Danh sách sản phẩm (cập nhật đè qua Nhập dữ liệu thì không)
- Khai báo sản phẩm đi kèm (combo) hai chiều, có số lượng
- Gom biến thể khác mã thành nhóm; tự nhận biến thể cùng mã
- Tạo biến thể, tạo nhanh nhiều biến thể, sao chép thành sản phẩm mới
- Đánh dấu yêu thích từng sản phẩm hoặc hàng loạt
- Xem kho chung Dezon ở chế độ chỉ xem (khi công ty được bật)
- Tải danh sách sản phẩm ra Excel (theo dòng đã chọn hoặc theo bộ lọc)
- Nhân viên gửi yêu cầu xoá; admin xoá trực tiếp một hoặc nhiều sản phẩm
- Ghi chú cho từng sản phẩm đi kèm (M10.2): ô "Ghi chú" ở form Cập nhật sản phẩm cho liên kết do chính sản phẩm đặt; liên kết ngược (hai chiều) chỉ xem, kèm "Sửa ghi chú ở sản phẩm kia"; hiện "Ghi chú: …" ở hộp xem sản phẩm, dòng mở rộng của Danh sách sản phẩm, thẻ đi kèm ở thư viện Bóc tách và hộp chi tiết sản phẩm Bóc tách; lưu lại form (đổi số lượng) giữ nguyên ghi chú
- Tạo bản sao riêng từ sản phẩm kho chung Dezon (M10.1): nút "Tạo bản sao riêng" ở hộp xem sản phẩm và cột thao tác của dòng "Kho Dezon"; hỏi lại rồi chép sang công ty mình (Chưa duyệt; không chép combo, biến thể, yêu thích), tải lại danh mục và mở form Cập nhật của bản sao. Trùng mã + trục biến thể -> "Công ty bạn đã có sản phẩm mã X" (tìm được đúng 1 bản riêng thì mở form của bản đó). Bản riêng chỉ che dòng kho chung trùng đủ khoá kiểm trùng, kể cả kích thước (chép sơn 15L không làm mất 1L / 5L). GIẢ ĐỊNH: `SpPerms` cho MỌI nhân viên quyền sửa nên máy chủ lặp lại phép thử `canTab('sanpham')` của giao diện: công ty có danh sách tính năng thiếu "sanpham" thì không ai chép được; nhân viên cần tab "sanpham"; admin chỉ xét tính năng công ty; quản trị hệ thống được hết. Đây là điều kiện riêng của bản Go, các đường tạo / nhập / sửa sản phẩm khác không xét tab hay tính năng
- Phiếu IT #113 (2026-12-09, local, chưa deploy): bảng Bộ lọc của Danh sách sản phẩm giữ mở khi bấm ra ngoài (đóng bằng nút phễu, X, Xong, Esc)
- Phiếu IT #102 (2026-12-09, local, chưa deploy): ảnh sản phẩm dạng lưới ở Thông tin dự án và trang nhà cung cấp lấp kín khung vuông
- Phiếu IT #112 (2026-12-09, local, chưa deploy): cảnh báo tên dự án gần trùng so cả bản bỏ khoảng trắng ("Himlam Quận 6" ~ "Him Lam Quận 6"); kiểm bằng `node frontend/scripts/check-project-names.mjs`
- Phiếu IT #88 (2026-12-09, local, chưa deploy): lấy dự án từ dezon.vn bỏ năm hoàn thiện ở tương lai (dữ liệu sai sẵn trên dezon.vn phải sửa tay)

<a id="xong-11"></a>
#### M11 - Nhập dữ liệu

- Chọn ngành hàng: Thiết bị đèn, Thiết bị vệ sinh, Sơn nước
- Form nhập theo ngành, thông số hiện theo hạng mục
- Thương hiệu / Nhà cung cấp: gợi ý từ giá trị đã có, tự đổi về đúng chính tả đã có (khác hoa-thường / khoảng trắng); chưa có thì báo "Mới" và tạo thêm
- Thương hiệu: danh sách gợi ý chỉ hiện thương hiệu của ngành hàng đang chọn (ngành chưa có SP thì hiện tất cả); gõ thương hiệu mới vẫn được, đồng bộ chính tả vẫn so với mọi thương hiệu
- Hạng mục "Khác — tự điền" (mọi ngành có bộ thông số, cả modal Cập nhật SP): nhân sự gõ hạng mục chưa có (vd Remote máy lạnh), SP vẫn thuộc ngành đang nhập, không có bộ thông số riêng
- Thêm ảnh bằng chọn file, kéo-thả, dán Ctrl+V hoặc dán link
- Tải tài liệu hoặc dán link tài liệu cho sản phẩm
- Giá đại lý tự tính từ giá bán lẻ và % chiết khấu
- Chọn sản phẩm đi kèm ngay lúc nhập
- Ghi danh vào NHIỀU dự án cùng lúc cho 1 sản phẩm (chọn thêm từng dự án, tạo dự án mới kèm link Dezon / thông tin dự án, bỏ bằng ✕), số lượng áp cho mỗi dự án
- Ghi danh vào dự án: tạo dự án mới ngay trong ô chọn dự án ("＋ Tạo dự án mới…"), tạo xong chọn sẵn dự án và bật "Thêm sản phẩm này vào dự án"; hộp tạo dự án chỉ bắt buộc Tên (trước đây bắt nhập đủ mọi ô)
- Nhập biến thể: tự nhân tổ hợp thành nhiều sản phẩm
- Cập nhật sản phẩm: đổi NGÀNH HÀNG cho SP nhập nhầm ngành — form chuyển sang bộ trường của ngành mới (giữ ô chung, hạng mục chọn lại), lưu thì SP về đúng ngành / đề mục
- Cập nhật sản phẩm: chặn lưu khi ô có dấu * còn trống; báo trước khi sửa trùng mã + thông số với biến thể khác (thay lỗi database 23505)
- Bảng biến thể (mọi ngành): mỗi tổ hợp biến thể 1 dòng Ảnh · Mã sản phẩm · Giá bán lẻ riêng (để trống = theo ảnh / mã / giá chung); ảnh thành hình đại diện của SP biến thể; "Tạo nhanh biến thể" ở Danh sách SP cũng có cột Ảnh, cột Kích thước / Dung tích đổi tên theo ngành
- Danh sách chờ lưu: thêm, sửa, bỏ trước khi ghi vào danh mục
- Bảng thống kê nhập liệu: số SP đã nhập theo ngày × nhân sự, tách theo ngành, số đã duyệt, lọc khoảng ngày / nhân sự (tab Lịch sử nhập)
- Form đang gõ, danh sách chờ và danh sách vừa nhập được giữ khi tải lại trang (trình duyệt, theo tài khoản + công ty); tab "Lịch sử nhập" xem SP đã nhập theo ngày, lọc theo tài khoản (theo Người tạo / Ngày tạo trong Database)
- Tải file mẫu theo ngành (sơn nước theo hạng mục)
- Đọc file Excel/CSV, tự dò cột và tự nhận ngành
- Nhập file: ghi danh CẢ LÔ vào 1 / nhiều dự án (chọn hoặc tạo dự án mới), số lượng mỗi SP như nhau
- Bảng xem trước: sửa ô, gắn ảnh từng dòng, đánh dấu ô thiếu
- Cảnh báo trùng trước khi lưu, cho chọn cập nhật đè hoặc xem lại
- Lưu vào danh mục kèm ghi danh vào dự án; dòng lỗi ở lại kèm lý do
- Lưu một dòng bóc tách thành sản phẩm mới trong danh mục
- Phiếu IT #110 (2026-12-09, local, chưa deploy): ô Sản phẩm đi kèm (combo) gợi ý cả sản phẩm Chưa duyệt và dòng Chờ lưu (có nhãn); bấm Thêm sản phẩm thì lưu kèm dòng chờ được chọn rồi gắn combo bằng id thật

<a id="xong-12"></a>
#### M12 - Tệp & ảnh

- Tải ảnh sản phẩm: chọn file, kéo-thả, dán Ctrl+V
- Tự thu nhỏ và nén ảnh trước khi tải
- Ảnh tách nền (PNG trong suốt) nén ra nền trắng thay vì đen; lệnh `go run ./cmd/fixbg` đổi nền đen của ảnh đã đăng sang trắng (có sao lưu, mặc định chạy thử) (2026-12-09, local, chưa deploy)
- Tự thử lại khi tải ảnh lỗi mạng
- Dán link ảnh có sẵn thay cho tải lên
- Hình đại diện một ảnh, hình chi tiết nhiều ảnh
- Tải tài liệu sản phẩm (PDF, bản vẽ, file nén, Word, Excel), tối đa 300MB mỗi file
- Dán link tài liệu thay cho tải file
- Bốn ô tài liệu: tài liệu kỹ thuật, thông số, hướng dẫn cài đặt, bản vẽ
- Tải ảnh cho công tác phần thô
- Tải logo công ty
- Chờ ảnh tải xong (tối đa 15-20 giây) rồi mới lưu sản phẩm
- Hiển thị ảnh cũ lưu trên Lark

<a id="xong-13"></a>
#### M13 - Thông báo

- Chuông thông báo với số chưa đọc, tự đếm lại mỗi 30 giây
- Danh sách 30 thông báo mới nhất, làm nổi thông báo chưa đọc
- Bấm thông báo để đánh dấu đã đọc
- Nút "Đánh dấu đã đọc" cho toàn bộ thông báo
- Báo admin công ty khi có yêu cầu xoá sản phẩm
- Báo admin công ty khi có đơn mua hàng mới
- Báo admin công ty khi có đề xuất mua hàng mới
- Báo người gửi khi yêu cầu được duyệt hoặc bị từ chối
- Thông báo đơn mua hàng dẫn admin tới đúng chi tiết đơn, nhân viên tới tab Mua hàng
- Thông báo yêu cầu xoá dẫn admin tới đúng yêu cầu và nháy sáng
- Gửi thẻ vào nhóm Lark khi có đơn mua hàng hoặc đề xuất
- Báo cáo sản phẩm nhập mới gửi Lark tự động thứ 4 và thứ 7 lúc 8 giờ sáng
- Bấm thông báo về phiếu đề xuất mở đúng phiếu (M13.1): admin mở chi tiết phiếu ở tab Admin; người gửi mở chi tiết phiếu ở tab Mua hàng (kể cả khi chưa mở dự án, qua `GET /api/v1/my-proposals/:code` - chỉ phiếu của chính mình) và không thấy nút Duyệt / Từ chối; icon riêng cho thông báo đề xuất

### App Admin

<a id="xong-14"></a>
#### M14 - Tài khoản & phân quyền

- Danh sách tài khoản của công ty: vai trò, quyền, trạng thái, đăng nhập gần nhất
- Thêm tài khoản với tên đăng nhập, họ tên, phòng ban, mật khẩu
- Chọn vai trò Nhân viên hoặc Quản trị công ty
- Cấp quyền vào từng mục (8 mục), có Chọn tất cả / Bỏ hết
- Ba mức quyền trong Danh sách sản phẩm: không giới hạn, chỉ sửa, sửa và duyệt
- Sửa họ tên, phòng ban, vai trò, quyền của tài khoản (⚠ lưu biểu mẫu trên tài khoản quản trị hệ thống sẽ hạ vai trò xuống nhân viên - QT-03 Q-01)
- Đặt lại mật khẩu cho người khác
- Khoá và mở khoá tài khoản, người bị khoá mất phiên ngay
- Xoá tài khoản có xác nhận, không tự xoá được chính mình
- Luôn giữ ít nhất một admin đang hoạt động cho mỗi công ty
- Chặn tạo tài khoản khi công ty đã đủ số người dùng của gói
- Tên đăng nhập duy nhất trong toàn hệ thống
- Cài đặt > Tài khoản (giao diện React) hiện tài khoản Dezon Pro đang đăng nhập thay dữ liệu mẫu; tự sửa họ tên / email (`PATCH /api/v1/auth/me`, kiểm email như admin sửa), đổi mật khẩu, đăng xuất; tên đăng nhập / phòng ban / vai trò / công ty chỉ xem (2026-11-11)
- Quản trị hệ thống chọn công ty, chuyển công ty và gán công ty cho tài khoản chưa có
- Ghi nhật ký tạo, sửa, khoá, mở, đặt lại mật khẩu, xoá tài khoản
- Sửa email tài khoản ở hộp Sửa tài khoản tab Admin (M14.1): lưu chữ thường, để trống = xoá, báo "Email không hợp lệ" khi sai dạng; không trùng tài khoản khác trong CÙNG công ty (khác công ty được phép, đăng nhập tự chọn đúng tài khoản); email cũ sai dạng vẫn sửa được các mục khác; đăng nhập được bằng email mới. Giả định: đường tạo tài khoản giữ như cũ (kiểm dạng ở giao diện); email có `*`, `%`, `\` lưu được nhưng không dùng để đăng nhập (có cảnh báo)
- Chuyển nhanh tài khoản (phiếu IT #108, 2026-12-09, local, chưa deploy): nút Chuyển tài khoản ở khối tài khoản thanh bên, danh sách tài khoản đã đăng nhập trên trình duyệt (tối đa 5) + Đăng nhập thêm tài khoản, đổi không gõ lại mật khẩu
- Mọi tài khoản, kể cả super, bắt buộc thuộc một công ty (2026-12-10, local, chưa deploy): `users.company_id` NOT NULL (migration 0086: tài khoản cũ chưa có công ty gán về công ty mã `dezon`, không có thì công ty duy nhất, nhiều công ty mà không có `dezon` thì dừng; tài khoản không phải super được gán ở trạng thái khoá); super sửa tài khoản mà bỏ trống công ty bị chặn "Tài khoản phải thuộc một công ty — chọn công ty rồi lưu lại."; tạo tài khoản cho công ty mà id công ty rỗng bị chặn "Tài khoản phải thuộc một công ty — chọn công ty rồi tạo lại."; không xoá được công ty còn tài khoản super; super thuộc công ty chính (Decox), mặc định làm việc trên công ty của mình, xem công ty khác bằng "Xem như"; Kinh doanh / HR / Triển khai không còn bắt super "Xem như"; super không tính vào giới hạn tài khoản gói và số người dùng công ty; nhật ký thao tác của super ghi theo công ty bị tác động; thông báo của chính người dùng không lọc theo công ty hiện hành; tab Admin bỏ cảnh báo "chưa gán công ty"; `create-super.sh` chọn công ty: có `dezon` -> `dezon`, chưa có công ty nào -> tạo Dezon, đúng 1 công ty -> công ty đó, nhiều công ty không có `dezon` -> báo lỗi dừng. Đã kiểm bằng test Go trên `qspro_gotest`
- Quản trị hệ thống sửa được mã công ty của mọi công ty, kể cả công ty chính Decox (2026-12-10, local, chưa deploy): `PATCH /api/v1/companies/:id` nhận khoá `ma` từ super (chuẩn hoá, kiểm trùng như khi tạo công ty); công ty chính nhận ra bằng cờ `companies.is_main` (migration 0087, tối đa 1 công ty, đánh dấu sẵn công ty mã `dezon`) thay cho mã cứng `dezon`, nên kho sản phẩm chung, khách Mời thầu công khai (Vua Thầu), báo cáo Lark sản phẩm, phạm vi nhà cung cấp vẫn chạy sau khi đổi mã; không có công ty chính thì các chức năng này tắt như trước; không xoá được công ty chính; `create-super.sh` gắn super mới vào công ty chính theo cờ `is_main` (đúng 1 công ty mà chưa có công ty chính -> đánh dấu công ty đó; nhiều công ty chưa có công ty chính -> báo lỗi dừng)
- Tên đăng nhập đuôi mã công ty (2026-12-10, local, chưa deploy - 🟡 chưa thử trên trình duyệt): tài khoản không phải super có tên dạng `<tên>.<mã công ty>` (`dung.decox`), máy chủ tự nối đuôi khi tạo / đổi tên, giao diện hiện sẵn đuôi cạnh ô nhập; super miễn; tài khoản cũ giữ nguyên tên; super đổi mã công ty thì tên đuôi mã cũ đổi theo trong cùng một lần lưu (hộp xác nhận báo trước số tài khoản bị đổi), chuyển tài khoản sang công ty khác thì đổi đuôi theo công ty mới
- Đường link theo công ty (2026-12-10, local, chưa deploy - 🟡 chưa thử trên trình duyệt): đăng nhập tài khoản công ty nào thì URL có tiền tố mã công ty đó (`https://pro.dezon.vn/decox/qs`, `/decox/cai-dat`), super đang "Xem như" thì theo công ty đang xem; `dezon.tech/<mã>/...` tự chuyển về pro.dezon.vn giữ đường dẫn; mã công ty không được trùng đường dẫn của app / máy chủ

<a id="xong-15"></a>
#### M15 - Duyệt yêu cầu (xoá sản phẩm, mua hàng, đề xuất)

- Ô thống kê Đơn mua hàng chờ duyệt và Đề xuất chờ duyệt (đếm trong 200 đơn / phiếu mới nhất)
- Danh sách Yêu cầu mua hàng của công ty kèm số chờ duyệt
- Xem chi tiết đơn mua hàng: sản phẩm, tạm tính, VAT, tổng thanh toán
- Duyệt hoặc từ chối đơn mua hàng (từ chối có hỏi xác nhận)
- Chặn xử lý lại đơn đã được duyệt / từ chối
- Danh sách Đề xuất mua hàng (chiết khấu, thanh toán) của công ty
- Xem chi tiết phiếu đề xuất chiết khấu và thanh toán theo đợt
- Duyệt hoặc từ chối phiếu đề xuất, lưu người duyệt và ngày duyệt
- Báo lại người gửi trong ứng dụng khi duyệt / từ chối
- Ghi nhật ký hoạt động khi duyệt / từ chối
- Bấm thông báo đơn mua hàng mở thẳng chi tiết đơn
- Chỉ admin công ty và quản trị hệ thống được duyệt
- Admin nhận thông báo trên chuông khi có yêu cầu xoá mới
- Bấm thông báo mở thẳng đúng yêu cầu ở tab Admin
- Danh sách yêu cầu xoá kèm người gửi, sản phẩm, thời điểm, trạng thái
- Ô đếm số yêu cầu đang chờ duyệt
- Duyệt & xoá: xoá đúng các sản phẩm trong yêu cầu
- Từ chối yêu cầu (hỏi lý do, tuỳ chọn; Huỷ = không từ chối)
- Mỗi yêu cầu chỉ xử lý được một lần
- Báo kết quả cho người gửi (đã xoá X/N hoặc bị từ chối)
- Hiện người xử lý
- Yêu cầu chỉ hiện trong công ty của người gửi
- Người duyệt / ngày duyệt đơn mua hàng (M15.1, migration 0009): ghi lúc duyệt / từ chối; hiện ở chi tiết đơn, thẻ đơn ở tab Admin ("Xử lý bởi ... · ngày") và danh sách đơn đã gửi ở tab Mua hàng ("Duyệt bởi" / "Từ chối bởi")
- Lý do xoá và lý do từ chối yêu cầu xoá sản phẩm (M15.2, migration 0010): nhân viên gửi yêu cầu được hỏi lý do (tuỳ chọn; Huỷ = không gửi), Admin từ chối được hỏi lý do; thẻ yêu cầu hiện "Lý do" và "Lý do từ chối", cả hai nối vào thông báo; tối đa 500 ký tự (kiểm ở giao diện và máy chủ, quá dài thì hộp mở lại giữ nội dung đã gõ)

<a id="xong-16"></a>
#### M16 - Nhật ký hoạt động

- Tự ghi nhật ký cho các thao tác quan trọng: ai làm, hành động, chi tiết, thời gian, công ty
- Thẻ "Nhật ký hoạt động" ở tab Admin với 120 dòng mới nhất
- Admin công ty chỉ thấy nhật ký của công ty mình
- Quản trị hệ thống thấy toàn hệ thống hoặc theo công ty đang xem
- Ghi nhật ký đăng nhập, tài khoản, công ty
- Ghi nhật ký sản phẩm, công tác, mua hàng, đề xuất, yêu cầu xoá
- Tự ghi lỗi giao diện trên máy người dùng vào nhật ký (kèm tên tab)
- Ghi nhật ký báo cáo tự động gửi Lark
- Ghi nhật ký lỗi không làm hỏng thao tác chính

<a id="xong-17"></a>
#### M17 - Công ty (quản trị hệ thống)

- Danh sách công ty dạng thẻ kèm bốn ô thống kê
- Tạo công ty với tên, mã, email, điện thoại, logo
- Tải logo lên hoặc dùng đường dẫn ảnh
- Đặt số người dùng tối đa, hạn dùng, trạng thái, ghi chú (chưa bỏ được hạn dùng đã đặt)
- Bật/tắt từng tính năng (8 mục) cho công ty
- Cho công ty dùng danh sách sản phẩm của Dezon
- Tạo kèm tài khoản quản trị khi tạo công ty (⚠ tên đăng nhập sai dạng thì công ty vẫn được tạo mà không có quản trị - QT-02 Q-03)
- Sửa thông tin, gia hạn, tạm khoá và mở lại công ty
- Công ty tạm khoá hoặc hết hạn thì người dùng bị chặn
- Xem danh sách người dùng của một công ty và thêm tài khoản
- "Xem dữ liệu" như một công ty và thoát chế độ xem
- Xoá công ty cùng toàn bộ dữ liệu, phải gõ đúng mã xác nhận
- Ghi nhật ký tạo, sửa, xoá công ty
- Thẻ "Thông tin công ty" ở tab Admin (M17.1): admin sửa tên, logo, email, điện thoại, màu chính của công ty mình, áp ngay (thanh trên đổi màu, không tải lại); quản trị hệ thống sửa khi đang xem một công ty (không đổi công ty đang dùng của chính mình); ô "Hạn dùng" chỉ xem ("Không giới hạn", "Còn N ngày · dd/mm/yyyy", "Hết hạn dd/mm/yyyy", "Đến dd/mm/yyyy")
- Ô chọn màu chính (bảng màu + mã hex + Mặc định) ở thẻ trên và tab Thông tin của hộp Tạo / Sửa công ty (M17.2); máy chủ chỉ nhận trống, `#RGB` hoặc `#RRGGBB`, báo "Màu chính phải dạng #RRGGBB"
- Nhắc gia hạn trong ứng dụng (M17.3): admin đang hoạt động nhận thông báo "Công ty sắp hết hạn sử dụng" ở các mốc còn 30/14/7/3/1/0 ngày (mỗi mốc 1 lần) và thấy dải nhắc đầu trang khi còn ≤ 30 ngày (ẩn trong ngày được; bấm thông báo mở tab Admin và hiện lại dải); job nền 8h05 giờ VN mỗi ngày + gửi bù khi khởi động, chung công tắc `REPORT_JOB`; quản trị hệ thống "Chạy thử" / "Gửi nhắc ngay" ở thẻ "Nhắc gia hạn công ty" tab Công ty. Chống trùng bằng UPDATE có điều kiện (an toàn nhiều tiến trình); không gửi được thì trả mốc; route chỉ gửi thật khi `dryRun=false`. GIẢ ĐỊNH (bản Lark đã gỡ ở 42af44d; chủ sản phẩm có thể huỷ): chỉ trong ứng dụng, không Lark, không email; giá trị mốc cũ ngoài tập coi như chưa nhắc; đổi hạn dùng thì xoá mốc. Migration 0012 chỉ đổi chú thích 2 cột
- Cột Phân hệ ở Quản lý công ty đếm đủ 17 phân hệ theo trần phân quyền (x/17), ma trận Phân quyền công ty bấm là tự Tuỳ chỉnh (M17.8, 2026-12-22, local, chưa deploy)
- Quản trị Dezon Pro > Quyền: Danh sách quyền theo loại công ty (trần riêng / mặc định chung, phân hệ x/17, số quyền), nút Tạo quyền mới, Bỏ trần riêng ngay trên dòng (M17.9, 2026-12-22, local, chưa deploy)
- Tạo quyền mới thành hộp 2 bước: (1) chọn nhóm có sẵn hoặc tạo nhóm mới, rồi đặt tên loại mới / chọn loại có sẵn; (2) phân trần quyền cho loại đó. Máy chủ nhận nhóm tự thêm (companyTypes.nhomThem, nhóm hết loại tự bỏ) (M17.9, 2026-12-22, local, chưa deploy) - 🟡 chưa thử trên trình duyệt
- Quản lý công ty: nút "Sửa bảng" sửa Tên, Khách hàng, Người phụ trách, Phân loại, Hạn dùng ngay trên danh sách; bỏ thẻ Tài khoản nhà cung cấp (chỉ định làm ở QS). Quản trị Dezon Pro > Tài khoản thành một bảng chia nhóm Super Admin / Dev / Mod như tab Quyền, một nút "Thêm tài khoản" chọn loại, bấm dòng mở hộp sửa (M17.9, 2026-12-22, local, chưa deploy) - 🟡 chưa thử trên trình duyệt
- Chi tiết tài khoản: hiện đủ thao tác từng tab, mục ẩn / chỉ xem theo tên, sản phẩm kho Dezon được chỉ định cho tài khoản nhà cung cấp, không cắt chữ (M17.10, 2026-12-22, local, chưa deploy)
- Hộp Đặt lại mật khẩu: nhập 2 lần, chặn trình duyệt tự điền, báo lỗi trong hộp (sửa lỗi đặt mật khẩu bị nối mật khẩu đã lưu) (M17.11, 2026-12-22, local, chưa deploy)

<a id="xong-18"></a>
#### M18 - Báo cáo nhập sản phẩm qua Lark

- Tự gửi báo cáo lúc 8 giờ sáng thứ Tư và thứ Bảy (giờ Việt Nam)
- Gửi bù khi máy chủ khởi động lại trong ngày gửi
- Chống gửi trùng trong cùng một ngày
- Kỳ báo cáo tính từ lần gửi theo lịch liền trước
- Mỗi công ty một thẻ Lark "Sản phẩm nhập mới"
- Thống kê số sản phẩm, nhà cung cấp, người nhập
- Bảng theo ngành hàng
- Bảng theo người nhập và ngày, kèm phòng ban
- Cảnh báo số sản phẩm chưa ghi nhận người nhập
- Gom sản phẩm chưa gắn công ty vào thẻ riêng
- Ghi nhật ký hoạt động sau khi gửi
- Dùng đường Lark riêng cho báo cáo, chưa đặt thì dùng chung với mua hàng
- Thẻ "Báo cáo sản phẩm nhập mới (Lark)" ở tab Công ty, chỉ quản trị hệ thống (M18.1): chọn Từ ngày (tính từ 0h giờ Việt Nam) hoặc để trống = kỳ hiện tại; Chạy thử xem số sản phẩm theo từng công ty và theo người nhập; Gửi ngay có hỏi lại; kết quả Đã gửi / Lỗi gửi Lark từng công ty (chi tiết lỗi chỉ ở log máy chủ). Lần gửi tay thành công tính là lần gửi của hôm nay (lịch 8h cùng ngày bỏ qua; có cảnh báo trên thẻ)

### Tính năng mới (N)

<a id="xong-n1"></a>
#### N1 - Database PostgreSQL trực tiếp

- Server đọc / ghi PostgreSQL trực tiếp qua `DATABASE_URL`; ảnh / tài liệu nằm trên ổ đĩa máy chủ (xem [N4](#xong-n4))
- Tên bảng / cột trong database sang tiếng Anh, `db-map.json` ánh xạ hai chiều với tên trong code (`backend/internal/platform/database/db-map.json`)
- Tách bảng sản phẩm thành bảng lõi + 4 bảng thông số theo ngành; cấu hình cấp công ty sang bảng `company_settings`; phiếu đề xuất tách 2 bảng dòng
- Bảng con bỏ cột công ty, lấy công ty qua bảng cha; thêm khoá ngoại và CHECK công thức
- Migration đánh số trong `infra/db/migrations/`, chạy bằng `go run ./cmd/migrate` (trong `backend/`)
- Dữ liệu sai chuyển sang schema `quarantine`, không xoá hẳn
- Test `npm run test:db` (61 đạt) và `npm run test:api` (96 đạt) trên database local `qspro_en2` (2026-10-12, app Node trước khi gỡ)
- Transaction cho thao tác nhiều bước (D-13, bản Go, 2026-10-15): lưu đơn mua hàng (mỗi đơn), lưu đề xuất, xoá / nhân bản dự án, lưu tờ bìa, tạo / xoá công ty, ghi combo / biến thể / xoá sản phẩm; lỗi giữa chừng không còn dữ liệu dở dang, thành công giữ nguyên kết quả. Gộp cả lần gửi nhiều đơn vào 1 transaction chưa làm (cần `clock_timestamp()`) - chi tiết `backend/docs/ARCHITECTURE.md` mục 3.5
- 🟡 phần còn lại ở 2.4

<a id="xong-n2"></a>
#### N2 - Server Go + Gin

- Bản chuyển `server/` sang Go + Gin trong `backend/`, chạy độc lập; app Node (`server/`, `public/`) đã gỡ khỏi repo, file tĩnh cần cho React (thông số ngành, logo, file mẫu) nhúng trong binary Go
- Giữ `POST /api/<tênHàm>`, thêm REST dưới `/api/v1`
- Migration (`go run ./cmd/migrate`) và chạy bằng Docker
- Cấu hình triển khai VPS `infra/deploy/` (Docker Compose + Caddy + PostgreSQL 17, sao lưu hằng ngày), chạy thử trọn bộ trên máy 2026-10-22
- Chạy trên VPS CloudFly (2026-10-24): Ubuntu 24.04, `setup-server.sh` + `deploy.sh --no-pull` (mã chép từ máy phát triển), chạy bằng IP `http://222.255.184.134` (`DOMAIN=http://<IP>`, `PUBLIC_URL`), nạp `qspro_en2` + kho file bằng `restore-db.sh`; kiểm từ Internet sau khi mở cổng 80/443 ở Cloud Firewall: `/healthz`, `/qs`, ảnh `/files` trả 200, trang đăng nhập QS hiện, giao diện gọi được API. Tối cùng ngày chuyển sang tên miền `https://dezon.tech/qs`: `DOMAIN=dezon.tech`, `WWW_DOMAIN=www.dezon.tech` (Caddy trả 301 về tên miền chính), chứng chỉ Let's Encrypt; kiểm từ Internet: `/healthz`, `/qs`, ảnh `/files` trả 200, `http://` trả 308 sang `https://`. `setup-server.sh` giữ file cấu hình nhà cung cấp khi nâng cấp gói (trước đó dừng ở câu hỏi `cloud.cfg` của cloud-init)
- 🟡 phần còn lại ở 2.4

<a id="xong-n3"></a>
#### N3 - Tích hợp QS vào frontend React SiteFlow

- Module QS của frontend React (`frontend/src/pages/QS`, bản clone giao diện cũ) dùng dữ liệu thật qua REST `/api/v1` của server Go; đăng nhập riêng cho QS, bỏ toàn bộ dữ liệu giả
- Bổ sung phần bản clone còn thiếu: nhập dữ liệu, sửa sản phẩm (combo, biến thể, lịch sử), phần thô, quản trị tài khoản, công ty, thông báo
- Server Go tự phục vụ thông số ngành (`*-spec.js`), logo, file mẫu nhập hàng loạt và file mẫu công tác `/mau-nhap-cong-tac.xlsx` (nhúng trong binary, byte = bản cuối trong git), không cần thư mục file tĩnh riêng; kiểm lại 2026-10-15 với `STATIC_DIR` trống
- Chạy React với server Go: đặt `CORS_ORIGINS` của server Go đúng origin của frontend (cấu hình chạy, không phải phần mã còn thiếu; deploy production thuộc [N2](#n2))
- Backlog mục 2.1 (2026-10-15, 3 đợt) làm trên server Go + module QS React, mục 2.1 nay trống; mỗi việc ghi ở module của nó trong mục 5 (mã M). Kiểm tích hợp sau đợt 3: Go build / vet / gofmt / test toàn bộ đạt trên `qspro_gotest` (migration tới 0013), mọi tab QS chạy với admin / staff / super không lỗi trang
- Kiểm thử 2026-10-15: build OK, 62.658 golden test công thức đạt (chạy lại sau backlog: 62.658 đạt / 0 khác; 2 ca thư viện công tác "giả", "mẫu+giả" nay đưa danh sách theo thứ tự máy chủ trả vì M5.3 sắp lại công tác ở máy), so từng tab với bản gốc không thiếu số tiền nào (admin, staff, super), file Excel báo giá trùng bản gốc, 20 trang SiteFlow khác không đổi pixel nào, chạy được không có thư mục file tĩnh riêng (cả bản Docker)
- Phiếu IT #109 (2026-12-09, local, chưa deploy): đáy thanh bên luôn có khối tài khoản (chữ đầu, tên, vai trò · công ty, mở Cài đặt > Tài khoản) + nút Đăng xuất, mọi mức thu gọn

<a id="xong-n4"></a>
#### N4 - Kho file trên ổ đĩa máy chủ

- Ảnh / tài liệu tải lên ghi vào thư mục `UPLOAD_DIR` trên máy chạy backend (mặc định `uploads`; Docker: `/app/uploads`, volume `uploads`), đường dẫn lưu trong database là `/files/<đường dẫn>`; backend Go phục vụ `GET/HEAD /files/...` không cần đăng nhập; Caddy chuyển `/files/*` sang backend; đường dẫn Lark cũ vẫn qua `/media`
- Mã backend Go (2026-10-24): `platform/storage` ghi file qua `os.Root` (chặn đường dẫn thoát khỏi thư mục), `/files` trả 404 khi thiếu file, không liệt kê thư mục, file SVG kèm CSP sandbox; xuất Excel đọc ảnh / logo `/files/...` thẳng từ đĩa; giao diện React thêm `VITE_API_URL` trước `/files/...`; bỏ hết biến và mã kho file cũ. Kiểm: Go build / vet / gofmt / test đạt; chạy thử bộ Docker trên máy: 170 ảnh `/files` trên trang Bóc tách hiện đủ, 0 ảnh lỗi
- File cũ chuyển một lần (2026-10-24, ngoài repo, không có lệnh `migrate-files`): tải 1430 file về, đổi đường dẫn trong bản sao `qspro_en2` thành `/files/...`, nạp lên VPS bằng `restore-db.sh <dump> <kho-file.tar.gz>`
- Sao lưu hằng ngày gồm cả kho file (`qspro-files-<thời điểm>.tar.gz`), `restore-db.sh` khôi phục được database và/hoặc kho file; gỡ script đồng bộ dữ liệu từ hệ thống cũ (`infra/scripts/`)

<a id="xong-n5"></a>
#### N5 - Bố cục mới trang QS

- Thanh xanh trên cùng (`components/project/QsBar.jsx`) thay thanh tab + băng dự án: dự án ▾ (thông tin khách hàng, sửa, tìm / đổi dự án, tạo dự án), trạng thái bản nháp ▾, Chưa VAT / VAT (sửa được) / Tổng của hạng mục đang bóc (tab Bóc tách) + Bán / LN của dự án (các tab của dự án; thanh hẹp thì ẩn dần), ô tìm sản phẩm (lọc danh mục Bóc tách; ở Danh sách SP lọc bảng sản phẩm), Chế độ xem ▾ (mọi tab theo quyền), vòng tròn tài khoản (thông báo, sáng / tối, đổi mật khẩu, đăng xuất) (2026-10-22)
- Bóc tách: cột trái 3 thẻ (tiêu đề + Bộ lọc · Hạng mục sản phẩm / Đèn trong dự án · danh sách SP; Phần thô 3.1 thêm thẻ bộ lọc riêng), đầu bảng 1 thanh mỏng (hạng mục, nút Tầng / phòng + Hạng mục - bỏ dòng đáy của bảng, kiểu bảng, bộ cột; tổng tiền chuyển lên thanh xanh), bảng tính chiếm phần còn lại
- Bảng "Bộ lọc" cạnh cột trái (cùng chỗ panel Thông tin sản phẩm, thay hộp Bộ lọc + ô xổ): mỗi nút mở đúng phần của nó (nút Bộ lọc -> các khối lọc Công suất … Khoảng giá, các khối này không còn ở cột trái; ô Hạng mục sản phẩm -> danh sách hạng mục; ô Đèn / Thiết bị trong dự án -> danh sách dự án); Xoá lọc / Bỏ chọn, Esc để đóng (2026-10-22)
- Mở Dezbot: trang co lại và các bố cục hẹp bật theo bề rộng thật của trang (`@container qs`), khung chat không đổ bóng; ~~bấm nút tròn sidebar mở hẳn sidebar~~ (bỏ nút tròn nổi, 2026-12-27: ẩn / hiện thanh menu bằng icon cạnh tên trang)
- Kiểm 2026-10-22 trên trình duyệt với API giả (Playwright, không đụng database): bố cục khớp bản phác ở 1536px, mở Dezbot không tràn, giao diện tối, Phần thô 3.1, các menu thả xuống; `vite build` đạt
- Phần còn lại (sắp lại các tab khác theo cột thẻ trái, thử trên dữ liệu thật) bỏ khỏi backlog theo yêu cầu người dùng (2026-10-24)

<a id="xong-n6"></a>
#### N6 - Kinh doanh, Quản lý thiết kế, Quản lý dự án chạy dữ liệu thật

- Migration 0015 (`sales_leads`, `sales_lead_activities`) và 0016 (`delivery_projects` + thành viên, thầu phụ, đề mục, công việc, bình luận); module Go `sales`, `delivery` (REST chỉ bản Go `/api/v1/sales/...`, `/api/v1/delivery/...`)
- Kinh doanh: khách hàng, kéo-thả giai đoạn, bảng con Thiết kế / Thi công, người phụ trách, lịch sử chăm sóc lưu trên máy chủ; gắn dự án QS (giá trị lấy theo tổng báo giá); Tổng quan tính từ dữ liệu thật (doanh số theo ngày chốt)
- Khách gửi tới phòng nào thì chỉ có dự án ở trang phòng đó (2026-11-11, migration 0044): phiếu bàn giao gửi Phòng Thiết kế -> Quản lý thiết kế, Phòng Thi công -> Quản lý dự án; chưa có phiếu (hoặc gửi QS) thì cột Dự án (Thiết kế) / (Thi công) vào trang của cột, Tư vấn / Đàm phán chưa vào trang nào (tạo / cập nhật tên, khách, giá trị ước tính; rời trang hoặc xoá khách thì gỡ, dự án đã có dữ liệu chỉ ẩn / bỏ liên kết; cùng transaction) - 🟡 đã kiểm bằng test + dữ liệu local, chưa thử kéo thẻ trên giao diện
- Quản lý thiết kế / Quản lý dự án dùng chung component: danh sách dự án, thiết lập chung, nhân sự, thầu phụ, tiến độ Gantt (đề mục, công việc, mốc thu chi, kéo giãn, khung mẫu dời về hôm nay), bình luận; "hôm nay" là ngày thật
- 2026-11-04: giao diện 2 trang trả về đúng bản 8686a37 (component riêng của Quản lý dự án, chọn dự án "Chung cư Riverside / Giai đoạn 2", chip lọc giai đoạn, kanban mua hàng, KPI), chỉ thay dữ liệu mẫu bằng API; migration 0032 (trạng thái "Thiết kế", tiến độ nhập tay + màu thanh ở danh sách, sơ đồ tổ chức theo dự án, đơn mua hàng của công việc); `infra/scripts/seed-demo-delivery.mjs` nạp dữ liệu mẫu bản cũ vào công ty demo - 🟡 chưa thử trên trình duyệt
- 2026-11-10: Tiến độ - bấm công việc "Mua hàng & cung ứng" mở "Phiếu thông tin mua hàng" ở khung phải (timeline vẫn hiện); phiếu chi tiết đơn mua hàng theo bộ trường Lark (From Today, Status, Pc/Sm/Pm Order, Mua hàng đặt hàng, Order Due Kế Toán tính lùi từ Start At Site / Lead Time / Bù trừ; ngày thực tế, PM / Thu mua / Kế toán / CHT/GS / PC, tệp đính kèm, Thanh toán), 3 chế độ xem Default / Columns / Groups - 🟡 chưa thử trên dữ liệu thật
- Triển khai VPS dezon.tech 2026-11-10 (src_N 4fba0e8 = thanhv2 + feat/hr, `deploy.sh --no-pull`, giữ Caddyfile vuathau + thêm /gach-spec.js; sao lưu `qspro-20261110-161103.dump` trước migration 0040 - 0043); kiểm từ Internet: /healthz, /qs, /kinh-doanh, /marketing, /quan-ly-thiet-ke, /gach-spec.js trả 200; site vuathau vẫn chạy - giao diện chưa thử bằng tài khoản thật
- 2026-11-10: Marketing ↔ Kinh doanh - "Nguồn khách hàng" có 2 chip (Marketing = kênh quảng cáo `mkAds.kenh` | Khác); "+ thêm kênh" ở bảng chi tiêu gợi ý từ Nguồn khách hàng; thẻ "Hiệu quả kênh: chi tiêu ↔ khách hàng tiềm năng" (chi tiêu, số lead, chi phí / lead, đã chốt, tỉ lệ chốt, giá trị cơ hội theo kỳ đang xem) - 🟡 chưa thử trên dữ liệu thật
- 2026-11-16: Phiếu "Nhân sự KD phụ trách" chọn người từ tài khoản thật của công ty (`GET /api/v1/sales/staff`, người có quyền Kinh doanh xếp trước), lưu kèm `username` trong người phụ trách; người vừa được giao nhận thông báo (kind `kd_assign`, chuông mới ở trang Kinh doanh + chuông QS, bấm mở đúng khách `/kinh-doanh?lead=<id>`); Concept / Ghi chú nội bộ giữ xuống dòng khi hiển thị - 🟡 test Go + build ở local, đã thử ô chọn tài khoản trên trình duyệt, thông báo chưa thử trên trình duyệt, chưa deploy
- 2026-11-16 (chưa thử trên trình duyệt): Kinh doanh - thẻ kanban có quy mô m², nguồn, tỉnh thành; form khách hàng thêm Tên dự án, Quy mô dự án, Thời gian dự án (khởi công / hoàn công), Hình + Tệp đính kèm (tải lên `/upload/file`); trang khách hàng: tiêu đề = tên dự án, dòng Tên khách hàng / Tỉnh thành, "Trạng thái giao tiếp" chỉ còn sao, cột Chi tiết (mở bằng nút ›, mục thu gọn được), nút Đặt lịch hẹn (ngày, giờ, địa điểm, nội dung -> Lịch chăm sóc sắp tới). Dữ liệu mới lưu ở `kdOptions` của công ty (projName, attach, timeline, appt), chưa có cột riêng. Marketing - Hiệu quả kênh có bộ lọc Chọn kênh + combo riêng. - 🟡 thử trên app
- 2026-11-18 (chưa thử trên trình duyệt): Kinh doanh - Pipeline: thanh công cụ + tiêu đề cột Danh sách cố định khi cuộn; ô tìm nhanh (tên, SĐT kể cả +84, email, địa chỉ, nguồn, tên dự án); Danh sách thêm cột Địa chỉ, Sao, Ngày tạo, SĐT dưới tên, nguồn tô màu; bấm tiêu đề cột để sắp xếp tăng / giảm (lưu trên máy); chế độ "Ưu tiên chăm sóc" kéo thả dòng, lưu chung công ty `kdOptions.careOrder` (khách mới chưa xếp lên đầu). Thẻ kanban: bỏ ô chọn giai đoạn, địa chỉ công trình đậm / to, nguồn tô màu riêng (Kiến Phong xanh lá, Decox xanh dương, Vua Thầu vàng...), nhãn "⚠ Trùng n". Form khách hàng: báo trùng theo SĐT (nhiều số / ô) / email / tên, nút Mở khách cũ / Gộp vào khách này (thêm SĐT, điền ô trống, gộp đính kèm, ghi lịch sử chăm sóc), hỏi lại khi lưu lead trùng; Ghi chú nội bộ / Concept tự giãn; Hình / Tệp đính kèm nhận dán Ctrl+V và kéo ảnh từ trang web khác, chặn lưu khi tệp đang tải. - 🟡 build + review, chưa thử trên trình duyệt, chưa deploy
- 2026-11-19 (chưa thử trên trình duyệt): Kinh doanh - Pipeline: bộ lọc Thời gian / Sao / Nhân sự thu thành nút icon (tooltip, chấm cam khi đang lọc), nút Kanban / Danh sách dời lên cạnh ô tìm; lọc "Phòng KD Dự Án": Danh sách có cột Chủ đầu tư (đầu tiên), Người phụ trách (= tên khách, người bên CĐT), Chức vụ, Phòng ban phụ trách (bên CĐT), bỏ cột Phòng ban, thêm bộ lọc Chủ đầu tư; thẻ kanban hiện Tên dự án / Chủ đầu tư / Người phụ trách · chức vụ; form khách hàng thêm ô Chủ đầu tư (`kdOptions.investor`), khách Dự Án thêm Chức vụ + Phòng ban phụ trách (`kdOptions.cdtContact`); trang khách hàng Dự Án: Thông tin liên hệ hiện Chủ đầu tư -> Người phụ trách -> Chức vụ -> Phòng ban phụ trách; form khách hàng: bước đầu chọn Phòng KD Dân dụng / Dự Án (bắt buộc khi tạo mới), các ô CĐT chỉ hiện khi chọn Dự Án; thẻ kanban Dự Án có gạch chia phần
- 2026-12-03: Nguồn khách hàng chỉ còn 1 ô Kênh (bỏ Trang / Thương hiệu), danh sách = kênh ở Marketing ▸ Chi tiêu quảng cáo + Zalo, Hotline + Nguồn khác, chỉ sửa ở Marketing; Kinh doanh thêm / xoá được nguồn riêng (`kdOptions.srcKenh`, hiện riêng ở Tổng quan Kinh doanh), bên Marketing nguồn không thuộc kênh nào tính là Nguồn khác (form, thẻ Nguồn khách hàng ở Tổng quan, Hiệu quả kênh, ô số Chi tiêu quảng cáo dùng chung `KinhDoanh/nguon.js`); Hiệu quả kênh: Zalo, Hotline có ô tích; đổi tên kênh giữ tên cũ (`mkAds.biDanh`) để khách cũ vẫn tính - 🟡 build + review, chưa thử trên trình duyệt
- Quyền tab mới `kinhdoanh`, `thietke`, `thicong` (admin cấp cho nhân viên; tính năng công ty), kiểm ở máy chủ; đăng nhập dùng chung token với QS
- Test Go: quyền, kiểm dữ liệu vào, cách ly công ty trên PostgreSQL thật (`TestCachLyCongTyDB`, `TestDuAnTrienKhaiDB`); thử trên trình duyệt ở máy phát triển 2026-10-28
- Triển khai VPS dezon.tech 2026-10-28 (`deploy.sh --no-pull`, sao lưu `qspro-20261028-105708.dump` trước migration 0015-0016); kiểm từ Internet: `/healthz`, `/kinh-doanh`, `/quan-ly-thiet-ke`, `/du-an` trả 200, API mới trả 401 khi chưa đăng nhập, dữ liệu cũ giữ nguyên (3 công ty, 32 dự án)
- 🟡 phần còn lại ở 2.2

<a id="xong-n13"></a>
#### N13 - Ngành Gạch ốp lát (đề mục 3.2.4)

- `gach-spec.js` (chỉ bản Go): 4 hạng mục Gạch lát nền / ốp tường / ngoài trời / trang trí - Mosaic, chung 8 thông số theo file "gạch edit.xlsx": Kích thước*, Bề mặt, Xương gạch, Màu sắc / Vân, Độ dày, Độ hút nước, Chống trơn, Quy cách đóng hộp; hạng mục ghi chung "Gạch", "Ốp lát" vẫn nhận là ngành gạch (`specs.GachLaChung`)
- Bảng bóc tách: THÔNG TIN CHÍNH = Bề mặt · Xương gạch · Màu sắc / Vân · Dòng SP · Hạng mục · Bảo hành (cột M); THÔNG SỐ THIẾT KẾ = Kích thước · Độ dày · Độ hút nước · Chống trơn · Quy cách đóng hộp (cột O)
- Bảng `product_tile_specs` (4 cột riêng) + view `product_catalog` 183 cột (migration 0043, số 0032 trên nhánh feat/hr); Kích thước / Bề mặt / Độ dày / Màu sắc dùng chung cột có sẵn; file mẫu `GET /api/v1/product-templates/gach`
- Giao diện: ngành "Gạch ốp lát · sản phẩm" ở Nhập dữ liệu (form, biến thể theo kích thước / màu, nút tải file mẫu), bộ lọc Bóc tách 3.2.4, bộ cột Danh sách SP, panel thông tin SP, modal Mua hàng
- Bóc tách: hộp "Quy đổi gạch" (nút ở ô Số lượng dòng gạch / menu chuột phải): khổ gạch (chọn khổ của biến thể khác thì đổi sang SP đó), viên / hộp, m² / hộp, diện tích + % hao hụt -> số hộp chẵn, m² mua, số viên; ghi Số lượng theo m² / Hộp / Viên, đổi đơn vị thì đơn giá quy đổi theo; thông số lưu ở `extra.gach`
- Thử trên máy phát triển 2026-11-10 (database thử): nhập 1 SP gạch qua form, giá đại lý tự tính, lưu đúng bảng tách; file mẫu tải về đúng cột
- 🟡 phần còn lại ở 2.2

<a id="xong-n9"></a>
#### N9 - HR chạy dữ liệu thật (lát 1: hồ sơ + sơ đồ tổ chức; lát 2: chấm công & phép; lát 3: lương & bảo hiểm; lát 4: tuyển dụng, hiệu suất & đào tạo; lát 5: phân quyền thật + bổ sung)

- Migration 0024 (`hr_org_units`, `hr_employees`, `hr_unit_members`); khoá ngoại ghép `(…, company_id)` giữ phòng ban, quản lý, trưởng đơn vị trong cùng công ty; module Go `hr` (REST chỉ bản Go `/api/v1/hr`)
- Hồ sơ nhân sự: thêm, sửa, cho nghỉ việc (cấp dưới tự chuyển cho quản lý cấp trên), xoá; chi tiết hồ sơ (học vấn, hợp đồng, BHXH, thuế, giấy tờ...) lưu nguyên khối
- Sơ đồ tổ chức: thêm / sửa / xoá / kéo đơn vị, trưởng đơn vị, kiêm nhiệm (tổng tối đa 90%), công ty con kèm ban kiểm soát / ban chiến lược - mỗi lần thiết lập là 1 transaction; nút "Khởi tạo cơ cấu mẫu" cho công ty chưa có đơn vị
- Nhận việc từ Tuyển dụng tạo hồ sơ thật trên máy chủ
- Chấm công & phép (migration 0025: `hr_shifts`, `hr_work_patterns`, `hr_attendance_logs`, `hr_requests`): ca làm việc, lịch tuần lặp lại, nút "Khởi tạo ca & lịch mẫu"; bảng công hôm nay (ngày thật) với import CSV và HR bổ sung giờ; đơn nghỉ / đi muộn / OT tạo ngay trong HR, duyệt theo quản lý trực tiếp -> Nhân sự; Tổng hợp công & phép (và số công dùng ở Lương) tính từ lịch, chấm công, đơn đã duyệt thay công thức mẫu
- Lương & bảo hiểm (migration 0026: `hr_payroll_settings`, `hr_pay_adjustments`, `hr_payroll_runs`, `hr_unit_budgets`): cấu hình công thức (lưu sau khi ngừng gõ), thưởng / phạt / doanh số, chốt công (khoá ghi chấm công tháng đó), duyệt bảng lương lưu bản chụp phiếu lương, đánh dấu chi trả, mở lại; định phí theo đơn vị
- Tuyển dụng + hiệu suất & đào tạo (migration 0027: `hr_job_descriptions`, `hr_job_openings`, `hr_candidates`, `hr_objectives`, `hr_performance_reviews`, `hr_course_enrollments`): thư viện JD (tin dùng JD đổi tên theo, JD đang dùng không xoá được), tin tuyển dụng, ứng viên kéo-thả giai đoạn, đánh giá và lịch phỏng vấn, nhận việc gắn hồ sơ nhân sự; mục tiêu OKR theo kỳ (quý hiện tại / quý sau / năm, theo ngày thật), cập nhật tiến độ KR, đợt đánh giá tự đánh giá -> quản lý, ghi danh và tiến độ khoá học
- Phân quyền thật (migration 0028-0029): gắn tài khoản đăng nhập với hồ sơ + vai trò HR (System Admin / HR Admin / Trưởng phòng / Nhân viên), ma trận quyền theo công ty, máy chủ kiểm quyền mọi lệnh và lọc dữ liệu theo phạm vi (ẩn lương khi không có quyền), nhật ký HR vào `audit_logs`; chấm công GPS "của bạn" chạy khi đã gắn hồ sơ. Rà soát 2026-11-03 (4 reviewer độc lập) và sửa: lương chia theo ngày làm, người nghỉ việc còn ở tháng cuối, chặn NaN, đếm công / phép thống nhất, nhận việc nguyên khối, không lộ / không ghi đè số tiền khi không có quyền xem lương, tuyển dụng theo phòng, GPS theo giờ máy chủ, khoá tháng đã chốt, duyệt đúng người từng bước, nghỉ việc gỡ chức / kiêm nhiệm, nút theo đúng phạm vi, kỳ đánh giá các quý trước, tên công ty thật trên sơ đồ, dự báo chi phí theo tháng thật, giấy tờ nhận việc tải lên kho file, địa điểm làm việc + toạ độ GPS theo công ty (migration 0030) Bổ sung: CV ứng viên tải lên kho file, danh mục khoá học / lộ trình lưu máy chủ (sửa được, có danh mục mẫu), lịch làm việc riêng từng ngày (chế độ "Tuần cụ thể")
- Quyền tab mới `hr` (admin cấp cho nhân viên; tính năng công ty), kiểm ở máy chủ; đăng nhập dùng chung token với QS
- Test Go trên PostgreSQL thật: quyền, cơ cấu + hồ sơ, cách ly công ty (`TestCachLyCongTyDB`); thử trên trình duyệt ở máy phát triển 2026-10-30 (database thử): khởi tạo cơ cấu mẫu, tạo hồ sơ, thêm đơn vị kèm trưởng đơn vị, tải lại trang; 2026-10-31: khởi tạo ca & lịch mẫu, tạo + duyệt đơn nghỉ, Tổng hợp công ra đúng số; 2026-11-03: thêm thưởng, duyệt bảng lương tháng 10 (bản chụp + tự chốt công), sửa cấu hình lương; thêm JD, đăng tin, thêm ứng viên, mở đợt đánh giá Q4/2026; gắn tài khoản với hồ sơ, khởi tạo danh mục khoá học mẫu
- 🟡 phần còn lại ở 2.2

<a id="xong-n7"></a>
#### N7 - Ngành Điện lạnh (đề mục 3.2.7)

- Chuyển từ QS Pro (commit ea787b6) sang bản Go + React: `dl-spec.js` (9 hạng mục: Điều hoà không khí 4 khối thông số; vật tư / phụ kiện / thông gió: Quy cách · Xuất xứ), golden `gen-specs.js` gồm cả `laChung` / `doanHM` / `dong`
- Tự nhận ngành theo hạng mục (cả hạng mục ghi chung "Điện lạnh", "Máy lạnh"...) và đoán hạng mục con theo tên SP khi lưu / nhập file (`specs.DLDoanHM`)
- Bảng `product_hvac_specs` + view `product_catalog` 179 cột (migration 0017); file mẫu `GET /api/v1/product-templates/dien-lanh`
- Giao diện: ngành "Điện lạnh · sản phẩm" ở Nhập dữ liệu (form 4 khối, nút tải file mẫu), bộ lọc Bóc tách 3.2.7, bộ cột Danh sách SP, panel thông tin SP, modal Mua hàng
- Thử trên máy phát triển 2026-10-28: lưu SP qua API (hạng mục "Điện lạnh" + tên "Ống đồng dẫn gas" tự thành hạng mục Ống đồng dẫn gas), đề mục 3.2.7 hiện SP, panel chi tiết, form nhập
- 🟡 phần còn lại ở 2.2

<a id="xong-n8"></a>
#### N8 - Chat realtime MVP (theo `backend/CHAT.md` giai đoạn MVP)

- Migration 0018: 9 bảng `chat_*` (tài khoản chat riêng theo số điện thoại, không theo công ty); module Go `chat` (REST `/api/v1/chat/...`, quyền `rpc.SelfAuth`), gateway WebSocket `chat/realtime` (1 gateway trong bộ nhớ), Web Push VAPID `platform/webpush` + `go run ./cmd/vapid`
- Đăng ký / đăng nhập số điện thoại + OTP (giới hạn gửi theo số và IP, sai 5 lần khoá 15 phút; chưa có SMS thật - mã ghi vào log), access token 15 phút + refresh token xoay vòng, phát hiện dùng lại
- Danh bạ: tìm theo số, đồng bộ danh bạ (số hoặc hash SHA-256), lời mời kết bạn, chặn; chat 1-1 và nhóm (vai trò, thêm / xoá / rời, đổi tên, tin hệ thống), tắt thông báo
- Đã gửi / đã nhận / đã xem (con trỏ seq, tuỳ chọn ẩn "đã xem"), online / truy cập lần cuối, đang soạn tin, đồng bộ sau khi mất mạng + outbox, push khi người nhận offline
- Trang Chat React nối máy chủ thật (giữ Dezbot, ~~SiteFlow Bot~~ (bỏ, 2026-12-15)), huy hiệu sidebar = tổng chưa đọc thật
- Thử trên máy phát triển 2026-10-30 (database `qspro_chattest`): test Go gói chat / realtime / webpush / server đạt cả `-race`; E2E `backend/tests/chat-e2e/chat-e2e.js` 299/299 với server Go thật; 3 người dùng trên trình duyệt (Playwright) qua các luồng chính; review 4 mảng, 32 lỗi đã xác nhận đều đã sửa
- Nhiều tài khoản trong một trình duyệt (mỗi tab một tài khoản): kho `chat_accounts` + tài khoản của tab (sessionStorage), bộ chọn tài khoản (thêm / đổi / đăng xuất từng tài khoản), làm mới token theo từng tài khoản, tự chuyển phiên kiểu cũ vào kho, push dùng chung một subscription (gói có `user_id`, bấm thông báo thì tab đổi đúng tài khoản); thử trên máy phát triển 2026-10-30 (3 tab cùng cửa sổ, Playwright + push thật qua FCM)
- Đăng nhập / thêm tài khoản bằng email + OTP qua email, tìm và kết bạn bằng email ([N8.4](#n8-4)): migration 0019 (`chat_users.email`, `chat_otp_codes.email`, `phone` thành nullable), gửi thư SMTP `platform/mailer` (`SMTP_*`, chưa đặt thì mã ghi vào log), cùng giới hạn OTP với số; email chỉ hiện với chính mình, bạn bè và người tra đúng email; thử trên máy phát triển 2026-11-02 (database `qspro_chattest`): test Go đạt, smoke API email 20/20, `chat-e2e.js` 286/286, chuẩn hoá email Go / JS khớp 1094/1094 ca - 🟡 phần còn lại ở 2.2
- Gửi ảnh / video / tệp / tin nhắn thoại ([N8.3](#n8-3), `backend/CHAT.md` mục 12, D-17): migration 0020 (bảng `chat_media`, cột `chat_messages.media_id` / `file_name`), gói `platform/objstore` (MinIO, presigned PUT vào khoá tạm `chat/in/` rồi server chép sang `chat/m/`, presigned GET 60 phút), `POST /chat/media/upload-url` + `/chat/media/:id/complete` (kiểm kích thước / loại / sha256, ảnh thu nhỏ 320 px), chống trùng theo từng người tải, giới hạn mặc định 100 MB (trần 200 MB), dọn tệp treo / không dùng; giao diện chọn tệp, xem ảnh lớn, phát video / tin thoại, ghi âm; đã code ở máy phát triển 2026-11-02 (database `qspro_chattest`, MinIO local `qspro-minio`); kiểm thử: test Go của chat / objstore / server / config đạt (MinIO thật), `chat-e2e.js` 332 đạt / 0 lỗi (bước s16 đạt 33/33), `npm run build` đạt; CHƯA thử giao diện trên trình duyệt và CHƯA triển khai VPS (`S3_DOMAIN`, HTTPS) - 🟡 phần còn lại ở 2.4
- Chat nhóm: "Đã xem bởi N người" + hộp danh sách đã xem / đã nhận (chỉ frontend, cập nhật trực tiếp theo `receipt.update`, ẩn người tắt chia sẻ đã xem); ghim tin nhắn ([N8.5](#n8-5)): migration 0021 (`chat_pinned_messages`), `GET/POST /chat/conversations/:id/pins`, `DELETE .../pins/:message_id`, sự kiện WS `pins.updated`, trưởng / phó nhóm ghim (chat 1-1: cả hai), tối đa 5, tin hệ thống "đã ghim một tin nhắn", thanh tin ghim đầu hội thoại; đã code 2026-11-02, test Go chat đạt (`TestPinsDB`), `chat-e2e.js` 332 đạt / 0 lỗi, `npm run build` đạt; CHƯA thử trên trình duyệt - 🟡 phần còn lại ở 2.2
- Chat nhóm quản trị ([N8.5](#n8-5)): migration 0022 (`chat_conversations.description` / `avatar_media_id` / 3 cờ quyền / `disbanded_at`, `chat_messages.mentions`, `chat_conversation_members.last_mention_seq`, bảng `chat_group_invite_links` (chỉ lưu sha256 token) và `chat_group_join_requests`); @nhắc tên (gợi ý khi gõ @, `@Tất cả` chỉ trưởng / phó nhóm, push cả khi tắt thông báo, dấu @ ở danh sách hội thoại); ảnh đại diện + mô tả nhóm (ảnh qua MinIO); link mời `/chat/join/<token>` (hạn dùng, chế độ cần duyệt, hàng chờ duyệt); chuyển trưởng nhóm, giải tán (lịch sử giữ lại chỉ đọc, mọi thao tác ghi trả 410 `GROUP_DISBANDED`), cờ chỉ quản trị được nhắn / sửa thông tin / thêm người; danh sách ghim tải lại sau khi kết nối lại; đã code 2026-11-03, test Go chat / server / platform đạt (213 test), `chat-e2e.js` 526 đạt / 0 lỗi (s17-s20 mới), `npm run build` đạt; CHƯA thử trên trình duyệt - 🟡 phần còn lại ở 2.2
- Chat giai đoạn 2 ([N8.3](#n8-3), `backend/docs/API.md` mục "Giai đoạn 2"): migration 0023 (`chat_messages.reply_to_message_id` / `is_forwarded` / `edited_at` / `recalled_at` / `recalled_by` / `updated_at`, bảng `chat_message_reactions` và `chat_qr_login_sessions`, hàm bỏ dấu `chat_search_fold` + index GIN tìm tin, `chat_devices.user_agent` / `last_ip` / `login_method`); trả lời (khung trích dẫn, nhảy tới tin gốc), chuyển tiếp tới 1-20 hội thoại (dùng lại tệp), thu hồi (24 giờ; trưởng / phó nhóm thu hồi tin người khác, xoá hẳn nội dung), sửa tin văn bản (24 giờ), reaction 6 loại, tìm tin không dấu trong một / mọi hội thoại + nhảy tới tin (`around_seq`), đồng bộ thay đổi giữa thiết bị (`message.updated`, `reactions.updated`, `GET .../messages/changes`), danh sách thiết bị + đăng xuất từ xa (`devices.updated`), đăng nhập web bằng QR (poll, mã 2 phút dùng một lần); 17 route REST mới; đã code 2026-11-03, test Go chat / realtime / server / platform đạt, `chat-e2e.js` 679 đạt / 0 lỗi (s21-s23 mới), `npm run build` đạt; CHƯA thử trên trình duyệt - 🟡 phần còn lại ở 2.4
- 🟡 phần còn lại ở 2.2

<a id="xong-n11"></a>
#### N11 - Trang Nhà cung cấp

- Tạo nhà cung cấp tay ở QS > Nhà cung cấp: tên, logo, xuất xứ, liên hệ, giới thiệu; thẻ hiện cả khi chưa có sản phẩm; xoá được nhà cung cấp tạo tay chưa có sản phẩm; hộp Tạo nhà cung cấp lớn hơn (2026-12-15, local, chưa deploy) - 🟡 phần còn lại ở 2.2

<a id="xong-n24"></a>
#### N24 - QS: nhập toàn bộ dự án từ dezon.vn vào Danh sách dự án

- Nút "Nhập từ Dezon.vn" (admin / super đã chọn "Xem dữ liệu" công ty) ở Danh sách dự án: job nền `POST/GET /api/v1/projects/import-dezonvn` đọc REST `wp-json/wp/v2/project` + trang chi tiết dezon.vn (bảng thông tin, breadcrumb, ảnh khung trượt + phòng, phòng tải thêm qua admin-ajax); tạo dự án mới (Hoàn thành, nền tảng Dezon.vn, khu vực = tỉnh) hoặc chỉ điền ô trống của dự án đã có cùng link Dezon
- Ảnh bìa + 6 ảnh đầu nén JPEG 1280px lưu `UPLOAD_DIR/dezonvn/` (không vào sao lưu hằng đêm, `restore-db.sh` giữ nguyên thư mục này), ảnh còn lại giữ link dezon.vn; trình xem ảnh lớn đọc đúng ảnh gắn phòng
- Chạy lại không tạo trùng, không tạo lại dự án đã xoá, không điền lại ô / ảnh người dùng đã xoá (`company_settings` khoá `dezonDaNhap`)
- Danh sách dự án / Bảng điều khiển tải số liệu dần theo phần đang xem; Nhà cung cấp / Đơn vị thiết kế với hơn 150 dự án chờ bấm "Đếm"
- Deploy 2026-11-27 (src_N 06a18a7); chạy trên production cho công ty Dezon: 1.349/1.349 dự án (tạo 1.341, bổ sung 8, lỗi 0), 8.895 ảnh, 1,3 GB, khoảng 40 phút
- Nhà cung cấp và sản phẩm của dự án trên dezon.vn (mục "Nhà cung cấp": tên, mô tả, link shop.dezon.vn - khoá `nccDezon`; mục "Sản phẩm dùng trong dự án": tên, ảnh, thương hiệu, nhóm hàng, link - khoá `spDezon`) hiện ở tab Sản phẩm / Nhà cung cấp của trang chi tiết dự án như dòng báo giá (không có SL / giá), tính vào bộ lọc Nhà cung cấp và trang Nhà cung cấp (so tên không phân biệt hoa thường / dấu); chạy lại lượt nhập thì điền cho dự án đã nhập chưa có (2026-11-27)
- Lấy logo thương hiệu / ảnh KTS - studio từ dezon.vn về kho file của mình, nút ở trang Nhà cung cấp và Đơn vị thiết kế; logo NCC chuẩn hoá 16:10: cắt lề thừa, nền theo màu logo, PNG nét; lần lấy sau thay logo cũ; logo hiện đủ không bị cắt (2026-12-15)

<a id="xong-n32"></a>
#### N32 - Biến thể cùng mã thành dòng riêng, Marketing chọn thời gian + lọc lead, Kinh doanh lọc nhân sự

- Bóc tách thêm nhiều biến thể cùng mã thành dòng riêng (dòng lưu id sản phẩm); Marketing Hiệu quả kênh: chọn thời gian giống bảng nhập (thêm Hôm nay / Hôm qua, 2026-12-07) + lọc lead theo sao / giá trị (chọn được nhiều mục, 2026-12-07); Kinh doanh lọc nhân sự theo vai trò (phiếu IT #81, #76, #75, #74)
- Lọc sao / giá trị chọn nhiều mục: deploy 2026-12-07 (src_N b4e7781); Hôm nay / Hôm qua: deploy 2026-12-07 (src_N 46b9a20)

<a id="xong-n50"></a>
#### N50 - Kinh doanh: xoá ghi nhận chăm sóc, mức chưa tương tác, tích xác minh, lọc Mời thầu

- Kinh doanh - trang khách hàng, khối "Cập nhật chăm sóc": nút thùng rác ở từng ghi nhận (ẩn với log hệ thống, cần quyền Xoá ở tab ghi khách như xoá task), hỏi lại bằng hộp xác nhận của trang; máy chủ `DELETE /api/v1/sales/leads/:id/activities/:actId` (kiểm công ty, phạm vi khách N25, ghi nhận đúng khách; hội thoại ghi lại gắn kèm giữ nguyên). Cùng đợt: ô "chưa tương tác" hiện theo mức Dưới 1 / 3 / 5 / 7 / 10 / 14 ngày, Từ 14 ngày (màu xanh / vàng / đỏ); dấu tích xác minh cạnh tên khách ở danh sách (khách đã xác minh); tab Khách hàng lọc Đã mời / Chưa mời thầu (nhớ trong phiên); lọc nhân sự phụ trách tính cả ô Quản lý; tab Mời thầu vào trang xếp theo Sao giảm dần; Khách hàng / Mời thầu mặc định Danh sách; thẻ Mời thầu ở trang khách bỏ form "Thông tin đăng trên Vua Thầu", link trang công khai đổi chữ thành "Xem"
- Form Đặt / Dời lịch hẹn ở trang khách đổi sang cùng kiểu trang (màu, chữ, nút), không đổi dữ liệu gửi lên
- Deploy 2026-12-07 (src_N 46b9a20)
- Phiếu IT #107 (2026-12-09, local, chưa deploy): form "Ghi nhận tương tác mới" bỏ hàng nút chọn chủ đề (Gọi điện, Gặp mặt...), loại lấy theo nút ghi nhận nhanh

<a id="xong-n51"></a>
#### N51 - Marketing giữ trạng thái giao diện khi rời trang

- Marketing giữ trạng thái giao diện trong phiên (sessionStorage): rời trang / Back / F5 quay lại đúng tab đang mở, chiến dịch đang xem chi tiết / báo giá, trang con + kỳ + người xem + ngày nhập nhanh + vị trí cuộn bảng của Chi tiêu quảng cáo, kỳ của Hiệu quả kênh, lọc trạng thái + ô tìm của Chiến dịch, ô tìm + nhóm của Danh mục, mẫu báo giá đang chọn, tab con của Công việc; giá trị hỏng / không còn thì về mặc định
- Thử trình duyệt: menu, Back / Forward, F5, tab mới (36/36), giá trị hỏng về mặc định; deploy 2026-12-07 (src_N 46b9a20)

<a id="xong-n54"></a>
#### N54 - Dezbot QS hỏi đáp bằng Gemini (chỉ đọc)

- Máy chủ: module `assistant`, `GET /api/v1/assistant/qs/status` + `POST /api/v1/assistant/qs/chat`; Gemini tự gọi công cụ đọc `listProjects`, `getProject`, `lineSummary` (tổng bóc tách chưa VAT theo hạng mục / nhà cung cấp), `searchProducts`, `searchWorkItems` qua hàm `...For` đã cắt theo quyền; số bị ẩn (vốn, giá NCC, giá nhà thầu) hoặc mục bị bỏ xem thì bỏ hẳn khoá; không lưu hội thoại, log không ghi câu hỏi / câu trả lời; giới hạn 1 câu đang chạy, 2 giây, 200 câu / ngày mỗi tài khoản; chưa đặt `GEMINI_API_KEY` thì 503 (2026-12-08, local) - 🟡 phần còn lại ở 2.2
- Thống kê sản phẩm theo trạng thái duyệt: công cụ `productStats` (tổng, đã / chưa duyệt, theo hạng mục kèm ngành, thương hiệu / NCC top N; lọc hạng mục theo mã cây như 3.2.6.1, ngành, thương hiệu, NCC, từ khoá, trạng thái duyệt), `searchProducts` thêm lọc `trangThaiDuyet` + hạng mục theo mã cây; đếm trên đúng danh sách của tab Danh sách sản phẩm (đối chiếu local: Dezon 4167 / 3465 / 702, hạng mục 3.2.6.1 1806 / 1113 / 693), mục Trạng thái duyệt / Thương hiệu / NCC bị bỏ xem thì không có số / nhóm đó (2026-12-08, local)
- Trả lời về mọi tab QS: danh bạ công cụ (`assistant/toolset.go`, gửi Gemini công cụ chung + công cụ của tab đang mở mà người hỏi có quyền), thêm `dashKpi`, `costSummary`, `projectDetail`, `projectEditRequests`, `listQuotes`, `getQuote`, `purchaseOrders`, `purchaseOrder`, `proposals`, `purchaseLate`, `productDetail`, `workItemHistory`, `importDraft`, `listSuppliers`, `listDesigners`, `companyInfo` (chỉ super), `qsHelp`; body nhận `tab` + `context.projectCode`; số bị ẩn trả "bị ẩn theo quyền" (không 0, không cặp bán + lãi khi ẩn vốn), không gửi SĐT / email / địa chỉ / MST / tài khoản; chip gợi ý Dezbot đổi theo tab (2026-12-08, local, test bằng đồ giả; chưa thử khoá thật) - 🟡 phần còn lại ở 2.2
- Đề xuất sửa có xác nhận: công cụ `propose*` (dòng Bóc tách: sửa số lượng / đơn giá / ghi chú / phòng / tầng, xoá dòng, thêm sản phẩm; Sản phẩm: sửa thông tin / giá, duyệt, xoá hoặc gửi yêu cầu xoá; Dự án: sửa thông tin hoặc gửi yêu cầu sửa chờ duyệt; Mua hàng: sửa % đề xuất giảm / giảm giá NCC / ngày cần đặt / tiến độ, chuyển bước đơn đặt hàng) chỉ trả thẻ đề xuất, máy chủ không ghi; quyền giống hệt tài khoản đang hỏi (thao tác theo tab, mục nhỏ, số bị ẩn, ẩn theo người tạo); thẻ trong khung Dezbot có bảng Trước / Sau, Huỷ / Xác nhận, xoá hỏi lại bằng hộp đỏ; khi xác nhận ghi qua đúng hàm của giao diện QS (kiểm phiên bản, hoàn tác, store), dữ liệu đã đổi / quá 10 phút / đổi dự án thì không ghi; kết quả gửi lại cho Dezbot ở lượt sau; lời dặn không làm theo lệnh nằm trong dữ liệu (2026-12-08, local, test Go + Playwright giả API; chưa thử khoá thật) - 🟡 phần còn lại ở 2.2
- Hỏi số màu / những màu nào (vd "Sơn Dulux có bao nhiêu màu"): `productStats` đếm màu khác nhau trên toàn bộ sản phẩm khớp, theo màu ghi trong danh mục công ty, không lộ khi bị bỏ xem mục Thông số (2026-12-23, local, test Go; chưa thử khoá thật) - 🟡 phần còn lại ở 2.2
- Thẻ sản phẩm trong khung chat chia 3 cột (ảnh | thông tin | nút); bấm thẻ đi theo tab đang mở: Bóc tách tới cột danh mục, Danh sách sản phẩm tới bảng sản phẩm (2026-12-23: build đạt, xem bố cục bằng dữ liệu giả, chưa thử điều hướng trên app) - 🟡
- Dezbot chỉ tìm ra sản phẩm chờ duyệt ở Danh sách sản phẩm, Nhập dữ liệu và Nhà cung cấp; các tab khác chỉ tìm, gợi ý và đề xuất sửa sản phẩm đã duyệt (2026-12-23: test Go đạt, chưa thử trên app) - 🟡
- Bấm Dừng / Hội thoại mới thì máy chủ huỷ luôn câu đang chạy, hỏi câu mới được ngay (2026-12-23: test Go đạt, chưa thử trên app) - 🟡
- Nhập sản phẩm mới qua Dezbot: yêu cầu trong chat (công cụ `openProductForm`) hoặc đính kèm file Excel / CSV thì hiện bảng nhập điền sẵn theo ngành và hạng mục, chỉ lưu khi người dùng bấm Thêm sản phẩm (cùng đường ghi với tab Nhập dữ liệu); file theo mẫu không tốn lượt AI, file báo giá bất kỳ đọc qua `POST /api/v1/assistant/qs/product-import`; giá bị ẩn theo quyền không điền sẵn (2026-12-23, local: test Go và trình duyệt với Gemini giả, database tạm; chưa thử khoá thật) - 🟡 phần còn lại ở 2.2
- "Thêm sản phẩm" hiểu theo tab đang mở: Danh sách sản phẩm, Nhập dữ liệu, Nhà cung cấp thì mở bảng tạo sản phẩm mới; Bóc tách và các tab khác thì thêm vào bóc tách của dự án (2026-12-23, local: test Go và build đạt; chưa thử khoá thật) - 🟡 phần còn lại ở 2.2
- Dezbot chỉ thêm vào bóc tách sản phẩm / công tác đã có trong danh mục, không còn tạo dòng tự nhập từ câu chat; gặp sản phẩm lạ thì trả một câu hướng dẫn thêm vào danh mục trước (2026-12-23, local: test Go đạt; chưa thử khoá thật) - 🟡 phần còn lại ở 2.2

<a id="xong-n63"></a>
#### N63 - Duyệt dự án lên Danh sách dự án

- Dự án của công ty phải được Dezon Pro (super) duyệt mới lên Danh sách dự án: công ty bấm "Gửi duyệt" ở Bảng điều khiển, duyệt xong mọi công ty xem được (chỉ xem, không có khách hàng và giá); dự án của công ty chính được miễn (bảng `dezon_reviews` loại `da`, migration 0103; quy trình [QT-19](flows/QT-19-duyet-du-an-len-danh-sach.md)). Lên production 2026-12-22.

<a id="xong-n64"></a>
#### N64 - Tăng tốc tải trang

- Mỗi trang là một gói JS riêng, chỉ tải khi mở (`React.lazy`, `frontend/src/App.jsx`), lúc rảnh tải trước các trang còn lại, gói trang cũ mất sau deploy thì tự tải lại một lần; CSS vẫn nạp từ đầu đúng thứ tự cũ (`assets/styles/pageStyles.js`). Gói JS đầu trên production 1,45 MB còn 167 KB (đã nén). Lên production 2026-12-22.

<a id="xong-n65"></a>
#### N65 - Chỉ định sản phẩm kho Dezon cho tài khoản nhà cung cấp theo nhà cung cấp + thương hiệu

- Mở rộng phần chỉ định theo tài khoản của [N62](#n62) (App Admin, chỉ super): khi tạo hoặc sửa chỉ định, chọn từng thương hiệu của mỗi nhà cung cấp, ô chọn đếm số sản phẩm theo thương hiệu và tổng theo giới hạn; không chọn giới hạn (hoặc chọn đủ) = mọi thương hiệu của nhà cung cấp, kể cả thương hiệu thêm sau; sản phẩm không ghi thương hiệu không thuộc nhà cung cấp có giới hạn. Cột `user_dezon_suppliers.supplier_brands` (migration 0105); API `GET /api/v1/supplier-accounts/supplier-options` thêm `thuongHieuSp`, `POST /api/v1/supplier-accounts` và `PUT /api/v1/supplier-accounts/:id/accounts/:userId/suppliers` nhận `thuongHieuNcc`, `GET /api/v1/dezon-share/mine` thêm `ownNccBrands`; máy chủ và giao diện chỉ mở sản phẩm có thương hiệu trong giới hạn. Đã test Go, thử API 13 ca và thử trình duyệt sáng + tối, 1920 + 1366 ở local (2026-12-22). Chưa deploy: lên production phải chạy migration 0105
- Trang chi tiết Nhà cung cấp: nút Chỉ định (Super Admin, Dev, Mod - Mod chỉ công ty được giao) chỉ định theo thương hiệu của trang cho tài khoản nhà cung cấp (mọi nhà cung cấp kho Dezon có thương hiệu đó) được thấy sản phẩm của hãng (2026-12-22, local, chưa deploy)

<a id="xong-n70"></a>
#### N70 - Marketing > Hiệu suất chạy bằng số thật

- Tổng quan, bảng nhân sự, KPI theo page, số lead theo page và theo tuần tính ở máy chủ; Head sửa KPI tháng, điểm quy đổi, content theo team (migration 0116 đến 0118); lệnh nhập việc cũ từ Lark (migration 0119) - 🟡 phần còn lại ở [2.2](#n70)
- Buổi Đã quay xong tính vào số buổi, điểm, giờ làm, đúng hạn của từng người, ô tổng quan và KPI buổi theo team (2026-12-29)

<a id="xong-n72"></a>
#### N72 - Marketing > Nhân sự & thiết lập lưu ở máy chủ

- Nhân sự (tài khoản phòng Marketing + người thêm tay), nối người thêm tay với tài khoản; lương, giá job theo tháng chỉ Head (tài khoản quản trị) thấy; thiết bị, phần mềm theo tháng, giờ chuẩn; KPI Ads theo số lead thật; giao việc cho CTV không có tài khoản, Head nộp bài được ở mọi việc (migration 0115, 0120 đến 0123)
