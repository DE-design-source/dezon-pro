# [QT-21] Gửi yêu cầu báo giá cho nhà cung cấp, nhà cung cấp đăng nhập và báo giá

| Mục | Giá trị |
|-----|---------|
| Dự án | Dezon Pro (QS Pro) |
| Phiên bản | 1.5 - 2026-12-29 (nhà cung cấp thêm dòng, đổi số lượng, không báo giá dòng ngay trên Bảng báo giá). Phần này đã thử đầu-cuối bằng trình duyệt trên database thử (2026-12-29), chưa chạy migration 0128 ở app local đang dùng; bản 1.4 (một lần gửi chia dòng cho nhiều nhà cung cấp) đã thử trên app local; phần chọn cột của bản 1.3 chưa thử đầu-cuối |
| Người yêu cầu | Chủ sản phẩm (roadmap [N73](../roadmap.md#n73)) |
| Ưu tiên | Bình thường |
| Loại | Mới |

> Tài liệu viết theo thiết kế đã chốt; máy chủ đã có test tự động, **giao diện chưa đối chiếu với bản chạy thật**. Trạng thái làm và kiểm thử xem N73 ở roadmap.
> **Đã thử trên local, chưa triển khai:** trang Báo giá của nhà cung cấp là app riêng ở thư mục `baogia/`, chỉ khác giao diện, dùng chung máy chủ và database với Dezon Pro.
> Chủ sản phẩm đã chốt: thẻ bên trái là cả dự án đã bóc tách, các cột Kanban theo trạng thái, nhà cung cấp **đăng nhập tài khoản** để báo giá (không có link công khai).

## 1. Tóm tắt

Bóc tách xong một dự án, nhân viên QS mở tab **Yêu cầu báo giá**, chia các dòng cần hỏi giá cho một hay nhiều nhà cung cấp, chọn các cột họ được thấy rồi gửi một lần cho tất cả.
Mỗi nhà cung cấp nhận một yêu cầu riêng ở trang **Báo giá** của mình, điền đơn giá, có thể thêm dòng, đổi số lượng hoặc không báo giá một dòng, rồi gửi lại. Phần đổi chỉ là báo giá để bên gửi xem, **Bóc tách gốc không đổi**. Bên gửi theo dõi trên bảng Kanban hoặc danh sách,
so giá các dòng gửi chung cho nhiều nhà cung cấp trong cùng lần gửi rồi chọn. Mặc định nhà cung cấp không thấy giá vốn, giá bán (người gửi có thể bật gửi kèm một loại giá để họ sửa); không bao giờ thấy khách hàng, mã dự án hay nhà cung cấp khác.

## 2. Tác nhân & quyền

| Tác nhân | Vai trò hệ thống | Được làm gì trong quy trình |
|----------|-----------------|-----------------------------|
| Nhân viên QS (bên gửi) | Tài khoản công ty không phải nhà cung cấp, có quyền ở tab Yêu cầu báo giá | Gửi yêu cầu, xem giá đã báo, chọn / từ chối / mở lại, sửa hạn và lời nhắn, xoá |
| Nhà cung cấp | Tài khoản của công ty có loại nhà cung cấp (`ncc`) | Xem yêu cầu gửi cho công ty mình, lưu nháp, gửi báo giá, sửa giá đã gửi, thêm / xoá dòng của mình, đổi số lượng, không báo giá một dòng, từ chối |
| Super Admin, Dev | super | Như bên gửi, thấy yêu cầu của mọi công ty; đang Xem như một công ty thì chỉ thấy của công ty đó |
| Admin công ty | admin | Cấp quyền tab cho nhân viên; tự dùng được theo quyền của mình |

Quyền theo thao tác, tab `guibaogia` của module `qs`. Hai bên dùng chung một tab quyền, ý nghĩa khác nhau:

| Quyền | Bên gửi | Nhà cung cấp |
|-------|---------|--------------|
| Xem (`view`) | Xem bảng, chi tiết | Xem danh sách, chi tiết yêu cầu |
| Tạo (`create`) | Gửi yêu cầu | (không dùng) |
| Sửa (`edit`) | Chọn, từ chối, mở lại, sửa hạn / lời nhắn | Lưu nháp, gửi báo giá, thêm dòng, đổi số lượng, không báo giá dòng, từ chối |
| Xoá (`delete`) | Xoá yêu cầu | (không dùng) |
| Mục nhỏ "Giá nhà cung cấp báo" (`giaNcc`) | Bỏ quyền này thì không thấy đơn giá, thành tiền, tổng | Không áp dụng: nhà cung cấp luôn thấy giá của chính mình |

- Ai bị bỏ xem **Giá NCC** ở Bóc tách (dòng riêng hoặc trần công ty) thì cũng không thấy "Giá nhà cung cấp báo", dù mục này chưa bị bỏ.
  Chỉ xét khi bỏ cho cả Bóc tách; bỏ theo từng hạng mục thì chưa kéo theo.
- Tài khoản dùng quyền kiểu cũ: ai có Bóc tách thì có luôn tab này.
- Tài khoản đã được lưu phân quyền riêng: admin phải vào tick tab này, hệ thống không tự thêm.

## 3. Điều kiện trước

- Dự án thuộc công ty của người gửi và có ít nhất một dòng bóc tách. Dự án Dezon / dự án chung được chia sẻ không gửi được.
- Nhà cung cấp đã có công ty loại nhà cung cấp đang hoạt động trong hệ thống và có tài khoản để đăng nhập.
  Hồ sơ nhà cung cấp ở tab Nhà cung cấp (chỉ là tên thương hiệu) **không** phải tài khoản, không nhận được yêu cầu.
- Người gửi và người báo giá có quyền tương ứng ở mục 2.
- Mỗi dòng gửi đi có số lượng lớn hơn 0.

## 4. Luồng chính

| Bước | Ai | Hành động | Hệ thống xử lý | Kết quả người dùng thấy | Đã có / Mới |
|------|----|-----------|----------------|--------------------------|-------------|
| 1 | Bên gửi | Mở QS > Yêu cầu báo giá | Đọc dự án có dòng bóc tách và các yêu cầu đã gửi | Trái: "Dự án đã bóc tách". Phải: 4 cột Đã gửi, Đã báo giá, Đã chọn, Từ chối; đổi sang Danh sách được | Mới |
| 2 | Bên gửi | Kéo thẻ dự án sang bảng, hoặc bấm "Gửi yêu cầu" | Chưa tạo gì, chỉ mở hộp gửi | Hộp gửi 2 bước: Chia dòng cho nhà cung cấp, Lời nhắn và hạn | Mới |
| 3 | Bên gửi | Bước 1: bấm một nhà cung cấp ở cột trái rồi tick dòng cho họ ở bên phải, lần lượt từng nhà cung cấp trong cùng một lần mở hộp; một dòng chia được cho nhiều nhà cung cấp, "Chọn giống" chép danh sách của nhà cung cấp khác, "Chưa chia" lọc dòng chưa giao cho ai, cột "Gửi cho" ghi dòng đang giao cho ai. Tick theo hạng mục, theo sub (loại sản phẩm) hoặc từng dòng; có chọn tất cả, bỏ chọn hết; hạng mục và sub xếp hàng ngang phía trên bảng dòng. Nút **Cột** ở bước 1 mở dải chip ngay trên bảng để bật / tắt các cột nhà cung cấp được thấy, gồm cột thông số của danh mục (mục 8). Bước 2: hạn báo giá và lời nhắn chung cho cả lần gửi; mỗi nhà cung cấp có ô lời nhắn riêng, có chữ thì thay lời nhắn chung | Danh sách nhà cung cấp chỉ gồm công ty đang hoạt động, còn hạn, đã duyệt và có ít nhất một tài khoản đang hoạt động | Tên và số tài khoản; dòng chưa có số lượng không tick được; chưa chọn nhà cung cấp thì chưa tick được dòng nào; nhà cung cấp chưa có dòng nào thì không được gửi | Mới |
| 4 | Bên gửi | Bấm **Gửi** | Đọc lại dòng bóc tách ở máy chủ theo quyền người gửi, chụp đủ các cột cơ bản, chép thông số đã chọn từ danh mục sản phẩm, ghi lại cột đã chọn, tạo mỗi nhà cung cấp một yêu cầu chỉ gồm các dòng của họ (tất cả hoặc không yêu cầu nào) | Các thẻ mới ở cột Đã gửi | Mới |
| 5 | Hệ thống | Sau khi lưu | Báo mọi tài khoản đang hoạt động của từng nhà cung cấp | Nhà cung cấp thấy chuông | Mới |
| 6 | Nhà cung cấp | Mở app **Báo giá**, đăng nhập bằng tài khoản Dezon Pro, chọn yêu cầu | Ghi lần xem đầu tiên | Thông tin bên gửi, dự án, bảng hàng cần báo giá | Mới |
| 7 | Nhà cung cấp | Điền đơn giá, ghi chú từng dòng, VAT, thời gian giao, hiệu lực, ghi chú chung; bấm **Lưu nháp** nếu chưa xong | Tính thành tiền, tổng ở máy chủ; trạng thái không đổi | Tiến độ số dòng đã có giá; bên gửi **chưa thấy** giá | Mới |
| 7b | Nhà cung cấp | Nếu cần: thêm sản phẩm từ danh mục (của mình và kho chung Dezon được chia sẻ) hoặc gõ tay, đổi số lượng, chọn không báo giá một dòng | Ghi cùng lần lưu; giữ số lượng bên gửi yêu cầu để đối chiếu (BR-12, BR-13) | Dòng thêm xếp sau các dòng đang có; bên gửi **chưa thấy** khi còn là nháp | Mới |
| 8 | Nhà cung cấp | Bấm **Gửi báo giá** | Kiểm có ít nhất một dòng còn báo giá đã có đơn giá; ghi giờ và người báo giá; báo người gửi yêu cầu | Trạng thái Đã báo giá; bên gửi thấy giá và các dòng thêm, đổi số lượng, không báo giá | Mới |
| 9 | Bên gửi | Mở thẻ, so các nhà cung cấp cùng lần gửi | Lấy các yêu cầu cùng lần gửi | Bảng so sánh theo dòng gốc, đơn giá thấp nhất được đánh dấu; cách so ở BR-10 | Mới |
| 10 | Bên gửi | Kéo thẻ sang Đã chọn (hoặc Từ chối), xác nhận | Kiểm trạng thái và phiên bản; báo nhà cung cấp | Thẻ sang cột mới | Mới |

Chọn nhà cung cấp chỉ ghi nhận quyết định: **không** tự đổi giá ở Bóc tách và không tự tạo đơn mua hàng.

## 5. Sơ đồ

```mermaid
flowchart TD
  A[Dự án đã bóc tách] --> B[Chia dòng cho từng nhà cung cấp, hạn, lời nhắn]
  B --> K{Máy chủ kiểm tra}
  K -- Không đạt --> X[Báo lỗi, không tạo gì]
  K -- Đạt --> S[Mỗi nhà cung cấp 1 yêu cầu: Đã gửi]
  S --> N[Nhà cung cấp mở trang Báo giá]
  N -- Lưu nháp --> N
  N -- Từ chối, có lý do --> T[Từ chối]
  N -- Gửi báo giá --> Q[Đã báo giá, bên gửi thấy giá]
  Q -- Nhà cung cấp sửa giá, gửi lại --> Q
  Q -- Bên gửi chọn --> C[Đã chọn]
  Q -- Bên gửi từ chối --> T
```

## 6. Luồng phụ & lỗi

| Mã | Tình huống | Hệ thống phản hồi |
|----|-----------|-------------------|
| E1 | Tài khoản nhà cung cấp gọi chức năng của bên gửi, hoặc ngược lại | 403 |
| E2 | Không có quyền thao tác ở mục 2 | 403 |
| E3 | Dòng gửi lên không có trong dự án, hoặc người gửi không được xem | 400, không tạo yêu cầu nào |
| E3b | Dòng có số lượng bằng 0 hoặc âm | 400, nêu tên dòng, không tạo yêu cầu nào |
| E3c | Nhà cung cấp hết hạn, bị khoá, chờ duyệt hoặc không có tài khoản | 400, không tạo yêu cầu nào |
| E3d | Danh sách cột gửi có khoá lạ hoặc sai kiểu | 400 "Cột gửi cho nhà cung cấp không hợp lệ", không tạo yêu cầu nào |
| E3e | Chọn quá 40 cột | 400 "Mỗi yêu cầu gửi tối đa 40 cột", không tạo yêu cầu nào |
| E3f | Có nhà cung cấp trong lần gửi không có dòng nào, bị lặp, hoặc gửi `groups` kèm `lineIds` / `supplierIds` | 400, không tạo yêu cầu nào |
| E3g | Lời nhắn chung hoặc lời nhắn riêng không phải chữ, hoặc quá 2000 ký tự | 400, không tạo yêu cầu nào |
| E4 | Dự án của công ty khác (kể cả dự án được chia sẻ) | Từ chối |
| E5 | Nhà cung cấp mở yêu cầu không gửi cho công ty mình | 404, như không tồn tại |
| E6 | Gửi báo giá khi chưa dòng nào có giá | 400 |
| E7 | Đơn giá âm, không phải số nguyên đồng, hoặc dòng không thuộc yêu cầu | 400 |
| E7b | Số lượng không lớn hơn 0 hoặc quá 3 số lẻ; dòng thêm không có tên; quá 500 dòng thêm mỗi yêu cầu | 400, không ghi gì |
| E7c | Nhà cung cấp xoá dòng của bên gửi, hoặc sửa nội dung (tên, mã...) của dòng đó | 400, không ghi gì. Muốn bỏ dòng thì chọn không báo giá |
| E8 | Nhà cung cấp từ chối mà không ghi lý do | 400 |
| E9 | Người khác vừa đổi yêu cầu (phiên bản cũ), hoặc trạng thái không cho phép thao tác | 409, tải lại rồi làm tiếp |
| E10 | Xoá yêu cầu đang Đã báo giá hoặc Đã chọn | 409; muốn xoá thì từ chối trước (Đã chọn phải bỏ chọn trước) |
| E11 | Đọc quyền xem giá bị lỗi | Báo lỗi, không trả số 0 |
| P1 | Báo giá sau hạn | Vẫn nhận, giao diện ghi "Trễ hạn" |
| P2 | Chỉ báo giá một phần số dòng | Nhận; dòng chưa có giá để trống (không phải 0 đ), tổng chỉ cộng dòng có giá. Dòng không báo giá không tính là thiếu giá |
| P3 | Dự án hay dòng bóc tách bị sửa, xoá sau khi gửi | Yêu cầu giữ bản chụp lúc gửi. Muốn hỏi theo số mới thì gửi yêu cầu mới |
| P4 | Bên gửi không có quyền xem giá nhà cung cấp | Giá, tổng để trống, vẫn thấy trạng thái |
| P4b | Bên gửi bị giới hạn theo hạng mục, thương hiệu hoặc người tạo ở Bóc tách | Dòng thuộc hạng mục bị ẩn không hiện; dòng bị ẩn giá để trống giá; yêu cầu có dòng như vậy không hiện tổng |
| P5 | Nhà cung cấp rời trang khi chưa lưu | Hỏi lại trước khi rời |
| P6 | Bấm gửi hai lần liên tiếp | Chỉ gửi một lần |
| P7 | Nhà cung cấp đã từ chối nhưng đổi ý | Bên gửi không mở lại được; gửi yêu cầu mới |
| P8 | Gửi lại cùng dòng cho cùng nhà cung cấp | Không chặn: là một yêu cầu mới, thuộc lần gửi khác |
| P8b | Các nhà cung cấp cùng lần gửi không có dòng nào chung với yêu cầu đang mở | Phần So sánh cùng lần gửi báo không có dòng chung để so sánh |
| P9 | Bỏ hết các cột chọn được | Vẫn gửi được: nhà cung cấp chỉ thấy tên sản phẩm và số lượng |
| P10 | Cột thông số đã chọn nhưng dòng không có sản phẩm trong danh mục người gửi xem được, hoặc nhiều sản phẩm cùng mã khác giá trị | Vẫn gửi, ô đó để trống |

## 7. Trạng thái

```mermaid
stateDiagram-v2
  state "Đã gửi" as sent
  state "Đã báo giá" as quoted
  state "Đã chọn" as chosen
  state "Từ chối" as rejected
  [*] --> sent: bên gửi gửi
  sent --> quoted: nhà cung cấp gửi báo giá
  quoted --> quoted: nhà cung cấp sửa giá, gửi lại
  quoted --> chosen: bên gửi chọn
  chosen --> quoted: bên gửi bỏ chọn
  sent --> rejected: một trong hai bên từ chối
  quoted --> rejected: một trong hai bên từ chối
  rejected --> sent: bên gửi mở lại (chưa từng báo giá)
  rejected --> quoted: bên gửi mở lại (đã từng báo giá)
```

Giá trị trong API: `sent`, `quoted`, `chosen`, `rejected`; `closedBy` = `sender` / `supplier` cho biết ai từ chối.

| Từ | Sang | Khi nào | Ai được làm |
|----|------|---------|-------------|
| (không có) | Đã gửi | Gửi yêu cầu | Bên gửi |
| Đã gửi, Đã báo giá | Đã báo giá | Gửi báo giá, hoặc gửi lại giá đã sửa | Nhà cung cấp |
| Đã báo giá | Đã chọn | Chọn | Bên gửi |
| Đã chọn | Đã báo giá | Bỏ chọn | Bên gửi |
| Đã gửi, Đã báo giá | Từ chối | Bên gửi: lý do tuỳ ý. Nhà cung cấp: bắt buộc lý do | Cả hai |
| Từ chối (bên gửi từ chối) | Đã báo giá nếu đã từng báo giá, ngược lại Đã gửi | Mở lại | Bên gửi |
| Đã gửi, Từ chối | (xoá) | Xoá yêu cầu | Bên gửi |

Mọi bước chuyển khác bị từ chối (409). Lưu nháp chỉ làm được khi Đã gửi. Khi Đã chọn, nhà cung cấp không sửa giá và không từ chối được nữa.

## 8. Quy tắc nghiệp vụ

| Mã | Quy tắc |
|----|---------|
| BR-01 | Một yêu cầu = một nhà cung cấp. Gửi cùng lúc nhiều nhà cung cấp thì các yêu cầu chung một lần gửi, dùng để so sánh; mỗi nhà cung cấp nhận danh sách dòng riêng, một dòng gửi được cho nhiều nơi. |
| BR-02 | Bản nháp là của riêng nhà cung cấp: trước lần gửi báo giá đầu tiên, bên gửi không nhận đơn giá, tổng, ghi chú, dòng thêm, số lượng đổi hay dòng không báo giá nào; số lượng vẫn là số gốc. |
| BR-03 | Máy chủ quyết định trạng thái, quyền và phép tính. Ẩn nút ở giao diện chỉ để dễ dùng. |
| BR-04 | Thành tiền = làm tròn(số lượng x đơn giá). Tổng = làm tròn(tạm tính x (1 + VAT / 100)). Đơn giá là số nguyên đồng, chưa gồm VAT. |
| BR-05 | Mỗi lần ghi phải kèm phiên bản đã thấy; lệch thì 409, không ghi đè. Lần xem đầu tiên không làm tăng phiên bản. |
| BR-06 | Công ty nhà cung cấp lấy từ phiên đăng nhập, không nhận từ trình duyệt. |
| BR-07 | Không cấp quyền theo tên thương hiệu trùng nhau; yêu cầu gắn đích danh công ty nhà cung cấp. |
| BR-08 | Bên gửi chọn cột cho nhà cung cấp thấy, áp chung cho mọi dòng và mọi nhà cung cấp trong lần gửi. Cột không chọn bị bỏ trống ngay ở máy chủ, không chỉ ẩn ở giao diện. Bên gửi vẫn thấy đủ. Gửi rồi thì không đổi cột được, muốn đổi thì gửi yêu cầu mới. |
| BR-09 | Giá trị cột thông số do máy chủ đọc từ danh mục sản phẩm người gửi được xem lúc gửi, không nhận từ trình duyệt; sửa danh mục sau đó không đổi yêu cầu đã gửi. Tối đa 40 cột mỗi yêu cầu, không tính Sản phẩm và Số lượng. |
| BR-10 | So sánh cùng lần gửi khớp theo mã dòng bóc tách: dòng của yêu cầu đang mở trước, rồi dòng chỉ có ở nhà cung cấp khác. "Không gửi" là nhà cung cấp không được hỏi dòng đó, "—" là chưa có giá. Đơn giá thấp nhất chỉ xét khi từ 2 nhà cung cấp có giá ở dòng đó. Tổng thấp nhất chỉ xét giữa các nhà cung cấp nhận đúng cùng danh sách dòng với yêu cầu đang mở và báo đủ; khác danh sách thì ghi "Khác danh sách dòng". Yêu cầu có dòng hoặc giá bị ẩn với người xem thì không có tổng, không được xét. Yêu cầu đã từ chối không xét. |
| BR-11 | Lời nhắn theo từng nhà cung cấp: `groups[].message` có gửi (kể cả chuỗi rỗng) thì thay lời nhắn chung; không gửi hoặc null thì dùng `message` chung. Ở hộp gửi, ô riêng để trống = dùng lời nhắn chung. Nhà cung cấp chỉ thấy lời nhắn gửi cho mình |
| BR-12 | Dòng thêm, số lượng đổi, dòng không báo giá chỉ nằm trong báo giá đó. Bóc tách của bên gửi không đổi, kể cả khi báo giá được chọn. Sửa giá trên bảng không đổi giá trong danh mục của nhà cung cấp. |
| BR-13 | Số lượng bên gửi yêu cầu luôn được giữ để đối chiếu; bỏ số đã đổi thì trở lại số này. Thành tiền tính theo số lượng đang dùng. Dòng không báo giá không tính tiền, không tính vào số dòng cần báo giá. |
| BR-14 | So sánh khi nhà cung cấp có đổi: cột Số lượng là số bên gửi yêu cầu; đơn giá vẫn so từng dòng gốc, nơi nào báo theo số lượng khác thì ghi "Số lượng: n" dưới đơn giá; dòng không báo giá ghi "Không báo giá" và không xét thấp nhất. Dòng thêm liệt kê riêng theo từng nhà cung cấp, không so. Nhà cung cấp có thêm dòng, đổi số lượng hoặc không báo giá dòng nào thì tổng ghi rõ điều đó và không được xét tổng thấp nhất. |

### Cột gửi cho nhà cung cấp

| Cột (theo thứ tự hiện) | Khoá API | Mặc định |
|------------------------|----------|----------|
| Ảnh | `image` | Bật |
| Mã SP | `productCode` | Bật |
| Sản phẩm | (không có khoá) | Luôn gửi |
| Thương hiệu | `brand` | Bật |
| Loại sản phẩm | `productType` | Tắt |
| Thông tin chính | `description` | Bật |
| Thông số thiết kế | `dimensions` | Bật |
| Tầng | `floor` | Tắt |
| Phòng | `room` | Tắt |
| Mã số bản vẽ | `drawingCode` | Tắt |
| ĐVT | `unit` | Bật |
| Số lượng | (không có khoá) | Luôn gửi |

Ngoài các cột cơ bản trên, chọn thêm được **cột thông số** của danh mục sản phẩm (khoá `sp.<tên cột>`, mặc định tắt): cột chung (dòng, nhóm sản phẩm, bảo hành),
thiết bị đèn, thiết bị vệ sinh, sơn nước, công tắc - ổ cắm, điện lạnh, gạch ốp lát, cửa nội thất. Danh mục cột do máy chủ quyết định (`GET /quote-requests/columns`).
Ở trang nhà cung cấp và file Excel, các cột này đứng ngay sau Thông số thiết kế.

Dải chọn cột ở hộp gửi: ô tìm, chip bật / tắt, nút "Cột có dữ liệu", "Cột cơ bản"; bày sẵn mọi cột của các ngành có trong dự án (cột có dữ liệu đứng trước, kèm số dòng); cột của ngành khác nằm sau nút "Thêm n cột của ngành khác"; ô tìm thì tìm trong mọi cột.
Lựa chọn được nhớ theo tài khoản (`rfqCols`) cho lần gửi sau.

Không có trong danh sách, không chọn gửi được: giá, chiết khấu, nhà cung cấp, khách hàng, trạng thái, SKU, ghi chú, người tạo / sửa, ngày, file và link tài liệu, thông tin mở rộng của dòng.

### Nhà cung cấp thấy gì

| Thấy | Không thấy |
|------|------------|
| Tên dự án, tên công ty và người gửi, lời nhắn, hạn | Mã dự án, khách hàng, số điện thoại, địa chỉ |
| Tên, số lượng và các cột bên gửi đã chọn của các dòng được gửi (dòng bên gửi chọn theo hạng mục, sub là loại sản phẩm, hoặc từng dòng) | Cột bên gửi không chọn, dòng không được gửi, mã dòng gốc, hạng mục, thông tin mở rộng |
| Giá, ghi chú, tổng do chính mình nhập | Giá vốn, chiết khấu, giá bán, lợi nhuận, ghi chú nội bộ, nhà cung cấp ghi trên dòng |
| Trạng thái yêu cầu của mình, lý do từ chối | Có bao nhiêu nhà cung cấp khác, tên và giá của họ |

Lời nhắn, tên dự án, tên sản phẩm và chữ trong các cột đã chọn đi nguyên văn sang nhà cung cấp: đừng ghi tên khách, số điện thoại hay giá dự kiến vào đó.
Cột Thông tin chính của sản phẩm gồm cả ô Ghi chú trong danh mục: ghi chú nội bộ nằm ở đó thì bỏ cột này trước khi gửi.

## 9. Thông báo, realtime & nhật ký

Tab Yêu cầu báo giá có số nhỏ ở góc = số yêu cầu Đã báo giá mà người gửi chưa mở xem (đọc lại mỗi 30 giây); thẻ tương ứng có nhãn Mới. Mở chi tiết thì số giảm, chuông cũng giảm theo.
Không có realtime, không gửi email / Zalo. Thông báo trong ứng dụng (chuông), tạo sau khi đã lưu.

| Sự kiện | Ai nhận | Loại | Bấm vào mở |
|---------|---------|------|------------|
| Có yêu cầu mới | Mọi tài khoản đang hoạt động của nhà cung cấp | `rfq_new` | `/bao-gia?id=<mã yêu cầu>` |
| Đã báo giá | Người gửi yêu cầu | `rfq_quoted` | `/qs?rfq=<mã yêu cầu>` |
| Nhà cung cấp từ chối | Người gửi yêu cầu | `rfq_declined` | `/qs?rfq=<mã yêu cầu>` |
| Được chọn | Tài khoản của nhà cung cấp | `rfq_chosen` | `/bao-gia?id=<mã yêu cầu>` |
| Bên gửi đóng yêu cầu | Tài khoản của nhà cung cấp | `rfq_closed` | `/bao-gia?id=<mã yêu cầu>` |

`/bao-gia` của Dezon Pro (menu, chuông, link cũ, có hay không có mã công ty ở đầu) chuyển sang app Báo giá, giữ nguyên `id` và `tab`. Trong app Báo giá, bấm chuông mở thẳng yêu cầu đó.

## 10. Dữ liệu

| Thông tin | Bắt buộc | Ràng buộc |
|-----------|----------|-----------|
| Công ty gửi, người gửi, giờ gửi | Có | Hệ thống tự ghi |
| Dự án (mã, tên) | Có | Bản chụp lúc gửi |
| Nhà cung cấp nhận | Có | Công ty loại nhà cung cấp, khác công ty gửi |
| Dòng hàng | Ít nhất 1 cho mỗi nhà cung cấp | Bản chụp lúc gửi, đủ mọi cột ở mục 8, giữ thứ tự |
| Cột nhà cung cấp thấy | Không | Khoá ở mục 8; không gửi thì dùng các cột bật sẵn, danh sách rỗng là chỉ tên và số lượng |
| Hạn báo giá, lời nhắn chung | Không | Hạn là ngày; dùng chung cho cả lần gửi |
| Lời nhắn riêng từng nhà cung cấp | Không | Trống = dùng lời nhắn chung (BR-11) |
| Đơn giá, ghi chú từng dòng | Ít nhất 1 đơn giá khi gửi | Số nguyên đồng, từ 0 |
| VAT | Không | 0 đến 100 % |
| Thời gian giao, hiệu lực báo giá, ghi chú chung | Không | Hiệu lực là ngày |
| Lý do từ chối | Khi nhà cung cấp từ chối | - |

## 11. Màn hình liên quan

- QS > **Yêu cầu báo giá** (ngay sau Bóc tách): băng navy (số theo trạng thái, lọc dự án, Kanban / Danh sách, tìm), cột dự án, bảng 4 cột, hộp gửi, hộp chi tiết. Ẩn với công ty nhà cung cấp.
  Hộp chi tiết, sau khi đã báo giá: dòng tóm tắt "Nhà cung cấp thêm n dòng, đổi số lượng m dòng, không báo giá k dòng" (chỉ hiện khi có đổi); dòng thêm có nhãn "Thêm" và nằm cuối; số lượng đổi hiện số mới kèm "Yêu cầu: 4"; dòng không báo giá mờ, có nhãn "Không báo giá". Dòng thêm có ghi cột mà bên gửi không chọn thì bảng hiện thêm cột đó.
- **Báo giá** (app riêng `baogia/`, đã thử trên local; có màn đăng nhập riêng, không có thanh bên của Dezon Pro), chỉ cho công ty nhà cung cấp: tab Bảng điều khiển (số theo trạng thái, danh sách yêu cầu); bấm một yêu cầu thì mở thẳng tab **Bảng báo giá** (`/?id=<mã yêu cầu>`), không có màn chi tiết riêng; nút **Từ chối** nằm trên từng dòng của danh sách. Nút Lưu nháp, Gửi báo giá, Điều khoản (VAT, giao hàng, hiệu lực, ghi chú) ở cuối băng navy. Nhập giá trên bảng cao hết màn hình, lời nhắn của bên gửi tự mở một lần rồi xem lại bằng nút trên băng navy:
  - Chưa chọn yêu cầu nào thì tự mở yêu cầu đầu tiên còn chờ báo giá, không có thì yêu cầu mới nhất. Đổi yêu cầu ngay trên băng navy.
  - Cột: STT, rồi các cột bên gửi đã chọn (cơ bản và thông số) cùng Sản phẩm và Số lượng (mục 8), Đơn giá, Thành tiền, Ghi chú; đầu bảng và dòng tổng luôn thấy khi cuộn.
  - Bố cục theo tab Bóc tách: cột trái là sản phẩm của nhà cung cấp và kho chung Dezon (theo mức chia sẻ của mục Bóc tách) để bấm dấu cộng hoặc kéo thả vào báo giá; ô hạng mục trên băng mở cây hạng mục như Bóc tách, chọn thì lọc cả cột trái và bảng; bên phải là bảng theo tầng (không có tầng thì theo loại sản phẩm), có thanh công cụ.
    Dòng của bên gửi sửa được đơn giá, số lượng, ghi chú; dòng tự thêm sửa được cả nội dung. Định dạng chữ, màu là của riêng người xem, nhớ ở trình duyệt, không gửi đi.
  - Lọc theo từng cột (nút phễu ở đầu cột, có giá trị trống), lọc nhanh theo ô đang chọn, lọc theo từ khoá, tìm trong bảng (Ctrl+F); không cần gõ dấu.
    Đang lọc mà sửa ô thì dòng đó không biến mất ngay, chỉ tính lại khi đổi lọc.
  - Dán từ Excel: chép một cột giá, dán vào một ô đơn giá thì điền xuống các dòng đang hiện (dán được cả vùng nhiều cột); ô trống trong vùng dán xoá trắng ô đích, báo số ô đã dán và số dòng dư.
  - Tải Excel: mọi dòng của yêu cầu (không theo bộ lọc), các cột bên gửi đã gửi và cột nhà cung cấp bật thêm, trừ Ảnh; có cột Tình trạng khi có dòng thêm / đổi / không báo giá, với giá đang nhập trên màn hình, kèm cộng, VAT, tổng. Cần quyền Xuất, xem mục 15.
  - Đang nhập mà chưa lưu: về Bảng điều khiển hoặc đổi sang yêu cầu khác thì hỏi trước khi bỏ.
  Đầu trang có các nút Đơn vị thiết kế, Nhà cung cấp, Danh sách dự án, Danh sách sản phẩm, Nhập dữ liệu; mỗi nút chỉ hiện khi tài khoản có quyền tab đó
  và mở tab tương ứng của QS (`/qs?tab=<khoá>`) ở thẻ trình duyệt mới.
- Phân quyền tài khoản: tab Yêu cầu báo giá, mục nhỏ "Giá nhà cung cấp báo".
- Chuông thông báo.

## 12. Tiêu chí nghiệm thu

- **AC-01**: Cho dự án có dòng bóc tách / Khi kéo thẻ sang bảng rồi đóng hộp gửi / Thì không có yêu cầu nào được tạo.
- **AC-02**: Cho 3 dòng và 2 nhà cung cấp / Khi gửi / Thì có 2 yêu cầu Đã gửi, mỗi yêu cầu 3 dòng, tài khoản của cả hai nhận chuông.
- **AC-03**: Cho yêu cầu gửi nhà cung cấp A / Khi tài khoản nhà cung cấp B mở theo mã / Thì 404.
- **AC-04**: Cho phản hồi API phía nhà cung cấp / Khi kiểm nội dung / Thì không có mã dự án, giá vốn, giá bán, khách hàng, mã lần gửi, nhà cung cấp khác.
- **AC-05**: Cho nhà cung cấp lưu nháp giá / Khi bên gửi mở yêu cầu / Thì giá và ghi chú để trống, trạng thái vẫn Đã gửi.
- **AC-06**: Cho nhà cung cấp gửi báo giá / Khi bên gửi mở yêu cầu / Thì thấy giá đúng, trạng thái Đã báo giá, người gửi nhận chuông.
- **AC-07**: Cho yêu cầu quá hạn / Khi nhà cung cấp gửi báo giá / Thì vẫn nhận, có nhãn "Trễ hạn".
- **AC-08**: Cho yêu cầu Đã chọn / Khi nhà cung cấp gửi giá mới / Thì 409, giá không đổi.
- **AC-09**: Cho hai người cùng mở một yêu cầu / Khi người thứ hai lưu bản cũ / Thì 409, không ghi đè.
- **AC-10**: Cho yêu cầu nhà cung cấp đã từ chối / Khi bên gửi mở lại / Thì 409.
- **AC-11**: Cho nhân viên bị bỏ "Giá nhà cung cấp báo" / Khi mở yêu cầu Đã báo giá / Thì không có số giá nào, kể cả trong phản hồi API.
- **AC-12**: Cho tài khoản nhà cung cấp / Khi mở QS / Thì không có tab Yêu cầu báo giá; gọi thẳng API bên gửi thì 403.
- **AC-13**: Cho yêu cầu gửi không chọn cột Thương hiệu / Khi nhà cung cấp mở yêu cầu / Thì bảng không có cột đó và phản hồi API trả `brand` rỗng; bên gửi vẫn thấy thương hiệu.
- **AC-14**: Cho lần gửi có khoá cột lạ / Khi gửi / Thì 400, không có yêu cầu nào được tạo.
- **AC-15**: Cho yêu cầu chọn cột thông số Kiểu lắp đặt / Khi nhà cung cấp mở yêu cầu / Thì giá trị đúng như danh mục sản phẩm, và phản hồi API không có thông số nào khác.
- **AC-16**: Cho lần gửi có cột `sp.gia_ban_le`, `sp.ck_dai_ly_pct` hoặc `sp.nha_cung_cap`, hoặc hơn 40 cột / Khi gửi / Thì 400, không có yêu cầu nào được tạo.
- **AC-17**: Cho dòng 1, 2 chia cho nhà cung cấp A và dòng 2, 3 chia cho nhà cung cấp B / Khi gửi một lần / Thì có 2 yêu cầu cùng lần gửi, mỗi nhà cung cấp chỉ thấy dòng của mình; phản hồi API phía nhà cung cấp không có mã dòng gốc.
- **AC-18**: Cho hai yêu cầu ở AC-17 đã báo giá / Khi mở So sánh cùng lần gửi từ A / Thì chỉ dòng 2 đánh dấu đơn giá thấp nhất, ô không được hỏi ghi "Không gửi", tổng của B ghi "Khác danh sách dòng" và không tổng nào được đánh dấu thấp nhất.
- **AC-19**: Cho lời nhắn chung và lời nhắn riêng cho A, B để trống / Khi gửi một lần / Thì A chỉ thấy lời nhắn riêng, B chỉ thấy lời nhắn chung, không bên nào thấy lời của bên kia.
- **AC-20**: Cho yêu cầu 4 dòng / Khi nhà cung cấp thêm 1 dòng, đổi số lượng 1 dòng, không báo giá 1 dòng rồi lưu nháp / Thì bên gửi vẫn thấy đúng 4 dòng, số lượng gốc, không nhãn nào.
- **AC-21**: Cho nháp ở AC-20 / Khi nhà cung cấp gửi báo giá / Thì bên gửi thấy dòng tóm tắt, 1 dòng nhãn "Thêm" ở cuối, 1 dòng "Yêu cầu: n", 1 dòng "Không báo giá"; các dòng trong Bóc tách của dự án không đổi.
- **AC-22**: Cho báo giá ở AC-21 / Khi mở So sánh cùng lần gửi / Thì dòng thêm nằm riêng dưới tên nhà cung cấp, tổng của nhà cung cấp đó ghi rõ phần đã đổi và không bị đánh dấu thấp nhất.
- **AC-23**: Cho mã dòng của bên gửi / Khi nhà cung cấp gửi mã đó trong `removedItems` / Thì 400, dòng còn nguyên.

## 13. Ảnh hưởng tới phần có sẵn

- Bóc tách, Chi phí, Xuất báo giá, Mua hàng không đổi số liệu.
- Danh mục phân quyền có thêm tab `guibaogia`; quyền kiểu cũ của Bóc tách kéo theo tab này.
- Xoá công ty gửi hoặc công ty nhà cung cấp thì xoá luôn các yêu cầu giữa hai bên.

## 14. Giả định & câu hỏi mở

| Mã | Nội dung | Cần ai trả lời |
|----|----------|----------------|
| GD-01 | Chọn một nhà cung cấp không tự từ chối các nhà cung cấp còn lại cùng lần gửi; có thể chọn nhiều hơn một. | Chủ sản phẩm |
| GD-02 | Giá được chọn không tự đưa về Bóc tách hay Mua hàng. | Chủ sản phẩm |
| GD-03 | Nhà cung cấp chưa có tài khoản thì phải tạo trước; chưa có email / Zalo báo cho họ. | Chủ sản phẩm |
| GD-04 | Không lưu lịch sử các lần sửa giá, chỉ giữ giá gửi gần nhất. | Chủ sản phẩm |
| GD-05 | Bên gửi xoá yêu cầu thì nhà cung cấp không còn thấy yêu cầu đó. | Chủ sản phẩm |

## 15. Ghi chú kỹ thuật cho dev

- App nhà cung cấp: `baogia/` (cách chạy, biến môi trường: [baogia/README.md](../../../baogia/README.md)), gọi cùng máy chủ Go, không có API hay bảng riêng.
  Origin của app phải có trong `CORS_ORIGINS`; Dezon Pro biết địa chỉ app qua `VITE_BAOGIA_URL` (`frontend/src/components/layout/BaoGiaRedirect.jsx`).
- Bảng `quote_requests` (`yeu_cau_bao_gia`) và `quote_request_items` (`yeu_cau_bao_gia_dong`), migration 0125 và 0126 (cột gửi `sent_columns`; loại, tầng, phòng, mã số bản vẽ, thông số `specs` trên dòng), 0128 (`is_added`, `supplier_quantity`, `is_excluded`: phần nhà cung cấp đổi, không ghi vào dòng bóc tách), module `quoterequests`.
  Cột: [data-dictionary.md](../../02-ky-thuat/database/data-dictionary.md), ràng buộc: [schema-hien-hanh.md](../../02-ky-thuat/database/schema-hien-hanh.md).
- `company_id` là công ty **gửi** (tenant). Phía nhà cung cấp đọc bằng `NoScope` với điều kiện `supplier_company_id` lấy từ phiên; mã công ty rỗng thì từ chối.
- Bản chụp dòng lấy qua `contracts.LineViewer.GetLinesFor` (đúng quyền người gửi), chỉ các cột trong danh sách cho phép. Luôn lưu đủ cột cơ bản vì luật ẩn hạng mục / giá của bên gửi cần chúng; phía nhà cung cấp, cột cơ bản ngoài `columns` trả `""`, khoá vẫn có.
- Cột thông số: danh sách cho phép ở `quoterequests/spec_columns.go`, giá trị lấy qua `contracts.ProductViewer.GetProductsFor`, chỉ đọc danh mục khi có chọn cột `sp.*`. Tìm sản phẩm theo `extra.spId`, dòng không có `spId` mới theo mã SP.
- Route REST chỉ bản Go, đều `rpc.Login`:

| Bên | Route | Việc |
|-----|-------|------|
| Gửi | `GET /api/v1/quote-requests` | Danh sách, mới nhất trước |
| Gửi | `GET /api/v1/quote-requests/suppliers` | Nhà cung cấp gửi được: mã, tên, số tài khoản |
| Gửi | `GET /api/v1/quote-requests/columns` | Danh mục cột chọn được: `{key, label, group}` |
| Gửi | `POST /api/v1/quote-requests` | `{projectCode, groups: [{supplierId, lineIds, message?}], message, deadline, columns?, priceKind?}`, một Tx. `priceKind` (retail / dealer / sale, mặc định không gửi): gửi kèm đơn giá điền sẵn, nhà cung cấp sửa được; dạng cũ `{lineIds, supplierIds}` thay cho `groups` vẫn chạy |
| Gửi | `GET /api/v1/quote-requests/:id` | Chi tiết + dòng hàng (kèm `specs`, `lineId` chỉ bên gửi có, null với dòng added; `added`, `excluded`, `sentQuantity`; `quantity` là số đang dùng) + `columns` + `specColumns` |
| Gửi | `PATCH /api/v1/quote-requests/:id` | `{version, status?, reason?, deadline?, message?}` |
| Gửi | `DELETE /api/v1/quote-requests/:id?version=N` | Xoá |
| Nhà cung cấp | `GET /api/v1/supplier-quotes`, `GET /api/v1/supplier-quotes/:id` | Danh sách, chi tiết (kèm `columns`, `specColumns`, `specs`, `added`, `excluded`, `quantity`, `sentQuantity` từng dòng; dòng added trả đủ mọi cột cơ bản) |
| Nhà cung cấp | `POST /api/v1/supplier-quotes/:id/view` | Ghi lần xem đầu |
| Nhà cung cấp | `PUT /api/v1/supplier-quotes/:id` | `{version, submit, items, addedItems?, removedItems?, vatPct, deliveryNote, validUntil, note}`; `submit=false` là lưu nháp. `items[]` nhận thêm `quantity` (null = trở lại số bên gửi, không gửi = giữ), `excluded`; `addedItems[]` bắt buộc `productName`, `quantity`; `removedItems` là mã các dòng added cần xoá |
| Nhà cung cấp | `POST /api/v1/supplier-quotes/:id/decline` | `{version, reason}` |

- Tải Excel ở tab Bảng báo giá dùng `POST /export/bang` có sẵn, không thêm route. Máy chủ đòi thao tác Xuất (`export`) ở ít nhất một tab của module `qs`;
  tab `guibaogia` không có thao tác này, nên tài khoản hay công ty đã đặt phân quyền riêng phải được tick Xuất ở một tab QS khác (vd Xuất báo giá).
- Trường giá bị ẩn (nháp hoặc theo quyền) trả `null`, không trả 0.
- Thông báo tạo sau Tx, trong ngữ cảnh công ty của **người nhận**.
- Khi deploy: chạy migration 0125, 0126, 0127, 0128 trước, rồi khởi động lại server.
