# [QT-19] Duyệt dự án của công ty lên Danh sách dự án

| Mục | Giá trị |
|-----|---------|
| Dự án | Dezon Pro (QS Pro) |
| Phiên bản | 1.0 - 2026-12-21 |
| Người yêu cầu | Chủ sản phẩm (roadmap [N63](../roadmap.md#n63)) |
| Ưu tiên | Bình thường |
| Loại | Mới |

> Số QT-01 đến QT-18 đã cấp cho bộ quy trình cũ (xem đầu [roadmap](../roadmap.md)), nên file này lấy số 19.
> Đây là quy tắc đã chốt; trạng thái làm và kiểm thử xem N63 ở roadmap.

## 1. Tóm tắt

Công ty (hoặc cá nhân có công ty riêng) tạo dự án ở Bảng điều khiển. Muốn dự án có trong Danh sách dự án thì bấm **Gửi duyệt**
và chờ quản trị Dezon Pro duyệt. Duyệt xong, mọi công ty đều xem được dự án, nhưng không thấy thông tin khách hàng và giá.

## 2. Tác nhân & quyền

| Tác nhân | Vai trò hệ thống | Được làm gì trong quy trình |
|----------|-----------------|-----------------------------|
| Người gửi | admin, subadmin, staff có quyền sửa dự án của công ty | Gửi duyệt, rút yêu cầu, gửi lại, gỡ dự án của công ty mình |
| Người của công ty tạo dự án | admin, subadmin | Xem danh sách yêu cầu của công ty mình, không duyệt được |
| Quản trị Dezon Pro | super | Duyệt, từ chối, gỡ dự án đã duyệt khỏi danh sách |
| Người xem | Tài khoản của mọi công ty, kể cả công ty chính | Chỉ xem dự án đã duyệt, theo quyền Danh sách dự án của mình |

## 3. Điều kiện trước

- Dự án thuộc một công ty không phải công ty chính (Dezon) và đã có ở Bảng điều khiển.
- Người gửi có quyền sửa dự án.
- Dự án của công ty chính không phải duyệt, vào Danh sách dự án như trước.

## 4. Luồng chính

| Bước | Ai | Hành động | Hệ thống xử lý | Kết quả người dùng thấy | Đã có / Mới |
|------|----|-----------|----------------|--------------------------|-------------|
| 1 | Người của công ty | Tạo dự án ở Bảng điều khiển | Lưu dự án, chưa gửi duyệt gì | Dự án có ở Bảng điều khiển, chưa có ở Danh sách dự án | Đã có (việc chưa vào danh sách là Mới) |
| 2 | Người gửi | Bấm **Gửi duyệt** | Kiểm quyền, ghi trạng thái Chờ duyệt, báo cho super | Nhãn Chờ duyệt | Mới |
| 3 | Super | Mở Cài đặt > QS PRO > Yêu cầu | Liệt kê yêu cầu, dự án chờ duyệt lên đầu | Tên, khu vực, số sản phẩm, người gửi, ngày gửi | Mới |
| 4 | Super | Bấm **Duyệt** | Ghi trạng thái Đã duyệt, người duyệt, ngày duyệt, báo người gửi | Dự án rời nhóm chờ duyệt | Mới |
| 5 | Người xem | Mở Danh sách dự án | Trả thêm dự án chung đã cắt khách hàng và giá | Xem được dự án, không sửa được | Mới |

## 5. Sơ đồ

```mermaid
flowchart TD
  A[Tạo dự án ở Bảng điều khiển] --> M{Công ty chính?}
  M -- Có --> D[Có ngay ở Danh sách dự án]
  M -- Không --> B[Chỉ ở Bảng điều khiển]
  B --> C[Bấm Gửi duyệt]
  C --> W[Chờ duyệt]
  W -- Rút yêu cầu --> B
  W --> S{Super xem}
  S -- Duyệt --> E[Mọi công ty xem được, không có khách và giá]
  S -- Từ chối, ghi lý do --> R[Từ chối]
  R -- Gửi lại --> W
  E -- Công ty tự gỡ --> B
  E -- Super gỡ, ghi lý do --> R
```

### Công ty khác thấy gì

| Thấy | Không thấy |
|------|------------|
| Tên dự án, ảnh | Thông tin khách hàng |
| Khu vực | Giá bán, giá vốn, chiết khấu, lợi nhuận, tổng tiền |
| Sản phẩm trong dự án | Tài liệu của dự án |
| Nhà cung cấp | Nút sửa, xoá, gửi duyệt |

- Dự án chung không hiện ở Bảng điều khiển của công ty xem.
- Công ty tạo dự án vẫn thấy và sửa đầy đủ dự án của mình.

## 6. Luồng phụ & lỗi

| Mã | Tình huống | Hệ thống phản hồi | Thông báo cho người dùng |
|----|-----------|-------------------|--------------------------|
| E1 | Người gửi không có quyền sửa dự án | Từ chối (403), không đổi gì | Báo không có quyền |
| E2 | Người không phải super gọi duyệt / từ chối | Từ chối (403) | Báo không có quyền |
| E3 | Dự án không có, hoặc của công ty khác | Không gửi / không gỡ được | Báo không tìm thấy dự án |
| E4 | Từ chối hoặc gỡ mà thiếu lý do, hay lý do quá 500 ký tự | Không lưu (400) | Báo cần nhập lý do / lý do quá dài |
| E5 | Yêu cầu đã được người khác xử lý | Không ghi đè (409) | Báo yêu cầu đã được xử lý, tải lại |
| P1 | Rút yêu cầu đang chờ | Xoá trạng thái chờ | Dự án về Chưa gửi |
| P2 | Bị từ chối | Giữ lý do để công ty xem | Nhãn Từ chối kèm lý do; sửa xong bấm Gửi duyệt lại, hoặc xoá nhãn |
| P3 | Công ty tự gỡ dự án đã duyệt | Trạng thái về Chưa gửi | Dự án rời Danh sách dự án của mọi công ty; muốn lên lại phải gửi duyệt lại |
| P4 | Super gỡ dự án đã duyệt | Trạng thái thành Từ chối, bắt buộc có lý do | Người gửi nhận thông báo kèm lý do |
| P5 | Dự án bị xoá | Dự án không còn trong danh sách của công ty nào | Không còn thấy dự án |
| P6 | Công ty xem đặt "Không hiện dự án Dezon" ở Chia sẻ Dezon | Không trả dự án chung nào | Chỉ còn dự án của công ty mình |
| P7 | Dự án đã có từ trước, chưa duyệt | Rời Danh sách dự án, dữ liệu giữ nguyên | Vẫn đủ ở Bảng điều khiển, bấm Gửi duyệt để đưa lên |

## 7. Trạng thái

```mermaid
stateDiagram-v2
  state "Chưa gửi" as chuaGui
  state "Chờ duyệt" as cho
  state "Đã duyệt" as daDuyet
  state "Từ chối" as tuChoi
  [*] --> chuaGui
  chuaGui --> cho: gửi duyệt
  cho --> chuaGui: rút yêu cầu
  cho --> daDuyet: super duyệt
  cho --> tuChoi: super từ chối
  tuChoi --> cho: gửi lại
  tuChoi --> chuaGui: xoá nhãn
  daDuyet --> chuaGui: công ty tự gỡ
  daDuyet --> tuChoi: super gỡ
```

Giá trị trong API: `''` (chưa gửi), `cho`, `daDuyet`, `tuChoi`.

| Từ | Sang | Khi nào | Ai được làm |
|----|------|---------|-------------|
| Chưa gửi, Từ chối | Chờ duyệt | Bấm Gửi duyệt | Người có quyền sửa dự án của công ty |
| Chờ duyệt | Chưa gửi | Rút yêu cầu | Người có quyền sửa dự án của công ty |
| Chờ duyệt | Đã duyệt | Duyệt | super |
| Chờ duyệt | Từ chối | Từ chối, có lý do | super |
| Đã duyệt | Từ chối | Gỡ khỏi danh sách, có lý do | super |
| Đã duyệt, Từ chối | Chưa gửi | Công ty gỡ dự án / xoá nhãn từ chối | Người có quyền sửa dự án của công ty |

## 8. Quy tắc nghiệp vụ

| Mã | Quy tắc |
|----|---------|
| BR-01 | Không tự gửi duyệt. Chỉ khi công ty bấm Gửi duyệt mới có yêu cầu. |
| BR-02 | Chỉ super duyệt, từ chối, gỡ dự án của công ty khác. Máy chủ kiểm quyền, ẩn nút chỉ để dễ dùng. |
| BR-03 | Dự án chưa duyệt không có ở Danh sách dự án, kể cả với công ty tạo ra nó, nhưng còn nguyên ở Bảng điều khiển. |
| BR-04 | Dự án của công ty chính được miễn duyệt. |
| BR-05 | Máy chủ cắt thông tin khách hàng và giá trước khi trả cho công ty khác. |
| BR-06 | Dự án chung chỉ xem; công ty khác không sửa, không xoá được. |
| BR-07 | Công ty xem có chế độ dự án Dezon là "Không hiện dự án Dezon" thì không thấy dự án chung nào. Chế độ "Tất cả" hoặc "Chọn dự án" thì thấy mọi dự án chung. Công ty chưa ai cấu hình chia sẻ Dezon (chưa đặt riêng, loại công ty cũng không đặt) vẫn thấy dự án chung. Quyền xem dự án được chia sẻ của từng tài khoản vẫn áp dụng. |
| BR-08 | Từ chối và gỡ phải có lý do, tối đa 500 ký tự. |

## 9. Thông báo, realtime & nhật ký

Không có realtime. Thông báo trong ứng dụng (chuông), mỗi thông báo gắn mã dự án. Nhật ký: xem GD-02.

| Sự kiện | Ai nhận | Kênh | Nội dung | Loại |
|---------|---------|------|----------|------|
| Gửi duyệt, gửi lại | Mọi super | Chuông | Có dự án chờ duyệt | `da_cho_duyet` |
| Duyệt | Người gửi | Chuông | Dự án đã được duyệt | `da_duyet` |
| Từ chối, super gỡ | Người gửi | Chuông | Dự án bị từ chối / bị gỡ, kèm lý do | `da_tu_choi` |
| Rút yêu cầu, công ty tự gỡ | Không ai | - | - | - |

## 10. Dữ liệu

| Thông tin | Bắt buộc | Ràng buộc | Ví dụ |
|-----------|----------|-----------|-------|
| Mã dự án | Có | Mỗi dự án của một công ty có tối đa một dòng duyệt | `DA-001` |
| Tên dự án | Không | Để hiển thị ở danh sách yêu cầu | Biệt thự Thảo Điền |
| Trạng thái | Có | Chờ duyệt / Đã duyệt / Từ chối; chưa gửi thì API trả chuỗi rỗng | Chờ duyệt |
| Lý do | Khi từ chối hoặc gỡ | Tối đa 500 ký tự | Ảnh chưa rõ |
| Người gửi, ngày gửi | Có | Hệ thống tự ghi | - |
| Người duyệt, ngày duyệt | Khi đã xử lý | Hệ thống tự ghi | - |

## 11. Màn hình liên quan

- QS > Bảng điều khiển: nút Gửi duyệt, nhãn trạng thái, lý do từ chối.
- QS > Danh sách dự án: dự án đã duyệt của công ty mình và dự án chung.
- Cài đặt > QS PRO > Yêu cầu: danh sách dự án chờ duyệt.

## 12. Tiêu chí nghiệm thu

- **AC-01**: Cho công ty A có dự án chưa gửi / Khi mở Danh sách dự án / Thì không thấy dự án đó, còn ở Bảng điều khiển vẫn đủ dữ liệu.
- **AC-02**: Cho dự án của A đang chờ / Khi super duyệt / Thì công ty B và công ty chính thấy dự án, không có khách hàng và giá, không sửa được.
- **AC-03**: Cho tài khoản admin của A / Khi gọi duyệt dự án của chính mình / Thì bị từ chối 403, trạng thái không đổi.
- **AC-04**: Cho nhân viên không có quyền sửa dự án / Khi bấm Gửi duyệt / Thì bị từ chối 403.
- **AC-05**: Cho yêu cầu đang chờ / Khi super từ chối mà không ghi lý do / Thì báo lỗi, vẫn là Chờ duyệt.
- **AC-06**: Cho hai super cùng mở một yêu cầu / Khi người thứ hai xử lý sau / Thì nhận lỗi 409.
- **AC-07**: Cho dự án đã duyệt / Khi công ty A gỡ / Thì mọi công ty không còn thấy; gửi lại thì phải chờ duyệt lại.
- **AC-08**: Cho công ty B đặt "Không hiện dự án Dezon" / Khi mở Danh sách dự án / Thì không có dự án chung nào.
- **AC-09**: Cho dự án của công ty chính / Khi mở Danh sách dự án / Thì có ngay, không có nút Gửi duyệt.

## 13. Ảnh hưởng tới phần có sẵn

- Dự án cũ của mọi công ty không phải công ty chính sẽ rời Danh sách dự án cho tới khi được duyệt. Nên báo trước cho các công ty.
- Chia sẻ dự án Dezon ([N59](../roadmap.md#n59)) giữ nguyên; dự án chung dùng cùng cách hiển thị chỉ xem.
- Trang Yêu cầu ([N61](../roadmap.md#n61)) có thêm loại yêu cầu là dự án. Khác sản phẩm và nhà cung cấp: duyệt dự án không chép sang công ty chính.

## 14. Giả định & câu hỏi mở

| Mã | Nội dung | Cần ai trả lời |
|----|----------|----------------|
| GD-01 | Sửa dự án sau khi duyệt không làm mất trạng thái Đã duyệt; công ty khác thấy bản mới nhất. | Chủ sản phẩm |
| GD-02 | Gửi, rút, duyệt, từ chối, gỡ đều ghi Nhật ký hoạt động như khi duyệt nhà cung cấp. | Chủ sản phẩm |

## 15. Ghi chú kỹ thuật cho dev

- Bảng `dezon_reviews` (`duyet_dezon`), loại `da`: `ref_key` = mã dự án, `ref_name` = tên dự án. Migration 0103 mở rộng CHECK loại.
  Xem [schema-hien-hanh.md](../../02-ky-thuat/database/schema-hien-hanh.md).
- `POST /api/v1/projects/:id/list-request`: gửi duyệt, trả `{trangThai:'cho'}`. `DELETE` cùng đường dẫn: rút / xoá nhãn / gỡ, trả `{trangThai:''}`.
- `GET /api/v1/project-reviews`: admin, super; trả `{items, duyet}`, `duyet` = người gọi được duyệt. Dự án đang chờ lên đầu.
- `POST /api/v1/project-reviews/resolve` `{maDA, approve, note}`: chỉ super.
- Dự án của công ty không phải công ty chính có thêm khoá cuối `duyetDS: {trangThai, lyDo}`; dự án của công ty chính không có khoá này.
- Dự án chung: `dungChung: true`, `duAnChung: true`, `hienBangDK: false`,
  `phanChiaSe: {gia:false, von:false, khach:false, boc:true, anh:true, taiLieu:false}`.

## Lịch sử thay đổi

| Phiên bản | Ngày | Thay đổi |
|-----------|------|----------|
| 1.0 | 2026-12-21 | Tạo mới |
