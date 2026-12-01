# Danh sách kiểm schema (Dezon Pro)

## Trước khi thiết kế

- [ ] Đã tìm bảng / cột có sẵn trong `schema.sql`, `db-map.json`
- [ ] Viết được mục đích bảng trong một câu
- [ ] Biết truy vấn chính và màn hình dùng nó

## Bảng và cột

- [ ] Khoá chính ổn định (`bigint identity` / `uuid`), không dùng tên, email, mã sửa được
- [ ] Tên đúng quy ước; không `data`, `value`, `type` trần
- [ ] Tiền, số lượng `numeric`; thời điểm `timestamptz`; ngày `date`; cờ `boolean`
- [ ] `not null` cho cột bắt buộc; cho null thì có lý do
- [ ] `check` cho trạng thái, khoảng giá trị; `unique` cho cái phải duy nhất
- [ ] `jsonb` chỉ cho tài liệu đọc / ghi nguyên khối, có mô tả cấu trúc
- [ ] Không cột dư thừa; cột dẫn xuất có công thức và cách kiểm

## Quan hệ

- [ ] Khoá ngoại thật, `on delete` có lý do
- [ ] Bảng con không lặp `company_id`
- [ ] Nhiều-nhiều qua bảng trung gian, unique trên cặp khoá
- [ ] Tham chiếu mềm ghi rõ "soft reference" trong chú thích cột

## Đa công ty

- [ ] Đã xếp loại bảng
- [ ] `TenantTables` và `tenant` trong `db-map.json`
- [ ] Có test: công ty A không đọc / sửa / xoá được của B

## Index

- [ ] Mỗi index có "Phục vụ: ..."
- [ ] Khoá ngoại hay truy vấn / cascade có index
- [ ] Có số đo nếu tuyên bố nhanh hơn

## Migration

- [ ] File mới, số tiếp theo, không sửa file cũ, không `.down.sql`
- [ ] Kiểm trước, xác minh sau, ghi cách quay lui
- [ ] Không `begin` / `commit` trong file
- [ ] Đã chạy trên database thử bằng `cmd/migrate`
- [ ] Đã sinh lại `schema.sql`, cập nhật `db-map.json`, view `product_catalog` (nếu đụng sản phẩm)
- [ ] Phá vỡ thì chia hai lần phát hành; xoá thì có bằng chứng không còn nơi dùng + sao lưu

## Bảo mật và tài liệu

- [ ] Không secret, không dữ liệu khách hàng trong migration
- [ ] `NoScope` mới có chú thích lý do
- [ ] Cập nhật `data-dictionary.md`, `erd.md`
