# Workbook BOQ giả lập

`ades_boq_synthetic.xlsx` được tạo mới hoàn toàn bằng Excelize để kiểm thử bộ đọc
Excel và quy tắc trích xuất BOQ. Không đọc hoặc sao chép workbook thật, dữ liệu
khách hàng, metadata, giá bán hay tài sản ảnh của bên thứ ba. Các tên/mã cố định
chỉ phục vụ contract kiểm thử; các dòng còn lại dùng mã `TEST-*` và thông số giả.
Ảnh nhúng là hình vuông màu 2 × 2 pixel do Go tự tạo trong bộ nhớ.

Từ thư mục `backend/`, chạy:

```sh
go run ./internal/modules/assistant/testdata/generate.go
```

Có thể truyền đường dẫn đầu ra làm đối số duy nhất. Workbook có hai sheet hiện
`Op 1`, `Op 2` và hai sheet ẩn; tiêu đề ở dòng 12, dữ liệu ở dòng 13–30,
dòng tổng 31, dòng sản phẩm bẫy 32 sau tổng và đoạn văn dài ở dòng 37.
Các cột ảnh E/F không có giá trị ô dù E13 có ảnh nhúng. Chuỗi Unicode phân rã
ở sản phẩm RW13506-02 được giữ nguyên để phát hiện việc chuẩn hóa ngoài ý muốn.
Việc sinh lại tái tạo nội dung và cấu trúc; không cam kết byte ZIP giống nhau.
