# [QT-20] Nhà cung cấp ghi danh sản phẩm vào dự án Dezon / dự án chung, Super Admin duyệt

| Mục | Giá trị |
|-----|---------|
| Dự án | Dezon Pro (QS Pro) |
| Phiên bản | 1.0 - 2026-12-23 |
| Người yêu cầu | Chủ sản phẩm (roadmap [N67](../roadmap.md#n67)) |
| Ưu tiên | Bình thường |
| Loại | Mới |

> Số QT-01 đến QT-18 đã cấp cho bộ quy trình cũ (xem đầu [roadmap](../roadmap.md)), QT-19 là duyệt dự án lên danh sách, nên file này lấy số 20.
> Đây là quy tắc đã chốt; trạng thái làm và kiểm thử xem N67 ở roadmap.

## 1. Tóm tắt

Tài khoản của nhà cung cấp (công ty loại nhà cung cấp) thấy dự án Dezon được chia sẻ ([N59](../roadmap.md#n59)) và dự án chung đã duyệt của
công ty khác ([QT-19](QT-19-duyet-du-an-len-danh-sach.md)), nhưng trước đây chỉ xem. Nay nhà cung cấp chọn được các dự án này khi
**Ghi danh** sản phẩm. Mỗi lần ghi danh một sản phẩm vào một dự án tạo một yêu cầu chờ duyệt. Super Admin hoặc Dev duyệt thì sản phẩm
mới được thêm vào Bóc tách của dự án đích. Dự án của chính nhà cung cấp vẫn ghi danh thẳng như cũ.

## 2. Tác nhân & quyền

| Tác nhân | Vai trò hệ thống | Được làm gì trong quy trình |
|----------|-----------------|-----------------------------|
| Người gửi | Tài khoản của công ty loại nhà cung cấp, có quyền thêm dòng Bóc tách | Ghi danh sản phẩm vào dự án Dezon / dự án chung, xem yêu cầu của công ty mình |
| Super Admin, Dev | super (Dev là super có cờ dev) | Xem yêu cầu của mọi công ty, duyệt, từ chối kèm lý do |
| Mod, admin của công ty sở hữu dự án | admin, subadmin | Không duyệt được; thấy dòng mới trong Bóc tách sau khi duyệt |
| Công ty không phải nhà cung cấp | Mọi vai trò | Không gửi được yêu cầu; dự án Dezon / dự án chung vẫn chỉ xem như cũ |

## 3. Điều kiện trước

- Công ty của phiên có phân loại là nhà cung cấp (`ncc`).
- Dự án đích là dự án Dezon được chia sẻ cho công ty này, hoặc dự án chung đã duyệt của công ty khác (dự án có nhãn dùng chung).
- Sản phẩm đã được duyệt (sản phẩm Chưa duyệt bị chặn như khi ghi danh thường).
- Người gửi có quyền thêm dòng ở Bóc tách.

## 4. Luồng chính

| Bước | Ai | Hành động | Hệ thống xử lý | Kết quả người dùng thấy | Đã có / Mới |
|------|----|-----------|----------------|--------------------------|-------------|
| 1 | Người gửi | Mở ô Ghi danh vào dự án (Danh sách sản phẩm, hộp sản phẩm, sau Nhập dữ liệu) | Với công ty nhà cung cấp, liệt kê thêm dự án dùng chung | Dự án dùng chung có nhãn nhỏ "Cần duyệt" | Mới |
| 2 | Người gửi | Chọn dự án (có thể lẫn dự án của mình và dự án cần duyệt), bấm Lưu | Dự án của mình: thêm dòng ngay. Dự án cần duyệt: kiểm loại công ty, dự án, sản phẩm, phiếu trùng rồi tạo yêu cầu chờ duyệt kèm bản chụp sản phẩm | Toast "Đã ghi danh vào X dự án" / "Đã gửi duyệt ghi danh vào Y dự án" | Mới (dự án của mình là Đã có) |
| 3 | Hệ thống | Sau khi lưu yêu cầu | Báo mọi super đang hoạt động | Super thấy chuông "Yêu cầu ghi danh sản phẩm vào dự án" | Mới |
| 4 | Super | Mở Cài đặt > QS PRO > Yêu cầu, thẻ "Ghi danh sản phẩm vào dự án" | Liệt kê yêu cầu chờ duyệt, mới nhất trước | Nhà cung cấp, sản phẩm (mã, tên, thương hiệu), dự án (mã, tên), số lượng, người gửi, ngày gửi | Mới |
| 5 | Super | Bấm **Duyệt** | Nhận yêu cầu (chỉ khi còn chờ), thêm 1 dòng vào Chưa phân tầng của dự án đích theo bản chụp, ghi người duyệt, ngày duyệt, mã dòng; báo người gửi | Yêu cầu rời danh sách chờ; dòng mới có ở Bóc tách của dự án đích | Mới |
| 5b | Super | Bấm **Từ chối**, nhập lý do | Ghi Từ chối, lý do, người duyệt; báo người gửi kèm lý do | Yêu cầu rời danh sách chờ | Mới |

## 5. Sơ đồ

```mermaid
flowchart TD
  A[Nhà cung cấp chọn dự án ở ô Ghi danh] --> M{Dự án của công ty mình?}
  M -- Có --> D[Thêm dòng ngay như cũ]
  M -- Không, dự án dùng chung --> K{Kiểm tra}
  K -- Không phải nhà cung cấp --> X1[403]
  K -- Sản phẩm chưa duyệt --> X2[Báo sản phẩm chưa duyệt]
  K -- Đã có yêu cầu đang chờ --> X3[409]
  K -- Đạt --> W[Chờ duyệt, báo mọi super]
  W --> S{Super / Dev xem}
  S -- Duyệt --> E[Thêm 1 dòng ở Chưa phân tầng, báo người gửi]
  S -- Từ chối, ghi lý do --> R[Từ chối, báo người gửi kèm lý do]
```

## 6. Luồng phụ & lỗi

| Mã | Tình huống | Hệ thống phản hồi | Thông báo cho người dùng |
|----|-----------|-------------------|--------------------------|
| E1 | Công ty của phiên không phải nhà cung cấp | Từ chối (403), không tạo yêu cầu | "Chỉ tài khoản nhà cung cấp gửi được yêu cầu ghi danh vào dự án Dezon" |
| E2 | Dự án là của công ty mình hoặc không có | Từ chối (400) | "Dự án này không cần duyệt, ghi danh trực tiếp" |
| E3 | Thiếu mã sản phẩm | Từ chối (400) | "Thiếu mã sản phẩm" |
| E4 | Sản phẩm chưa duyệt | Từ chối như ghi danh thường | Câu báo sản phẩm chưa duyệt sẵn có |
| E5 | Đã có yêu cầu đang chờ cùng công ty, dự án, mã sản phẩm | Từ chối (409) | "Sản phẩm này đã gửi duyệt ghi danh vào dự án, đang chờ duyệt" |
| E6 | Người không phải super gọi duyệt / từ chối | Từ chối (403) | Báo không có quyền |
| E7 | Từ chối mà thiếu lý do, hay lý do quá 500 ký tự | Không lưu (400) | "Nhập lý do từ chối" / "Lý do tối đa 500 ký tự" |
| E8 | Yêu cầu đã được người khác xử lý | Không ghi đè (409) | "Yêu cầu đã được xử lý" |
| E9 | Duyệt khi dự án đích đã bị xoá | Trả yêu cầu về Chờ duyệt (404) | Báo dự án không còn; super từ chối để đóng yêu cầu |
| E10 | Lỗi khác khi thêm dòng lúc duyệt | Trả yêu cầu về Chờ duyệt | Báo lỗi, duyệt lại được |
| P1 | Gửi thông báo cho super lỗi | Yêu cầu vẫn được lưu, chỉ ghi log | Người gửi vẫn thấy đã gửi duyệt |
| P2 | Chọn lẫn dự án của mình và dự án cần duyệt | Mỗi dự án đi đúng đường của nó | Toast tách hai phần |
| P3 | Bị từ chối | Yêu cầu giữ trạng thái Từ chối và lý do | Gửi lại bằng cách ghi danh lại (tạo yêu cầu mới) |

## 7. Trạng thái

```mermaid
stateDiagram-v2
  state "Chờ duyệt" as cho
  state "Đã duyệt" as daDuyet
  state "Từ chối" as tuChoi
  [*] --> cho: nhà cung cấp ghi danh
  cho --> daDuyet: super / Dev duyệt (thêm dòng)
  cho --> tuChoi: super / Dev từ chối, có lý do
  daDuyet --> [*]
  tuChoi --> [*]
```

Giá trị trong API: `pending`, `approved`, `rejected`.

| Từ | Sang | Khi nào | Ai được làm |
|----|------|---------|-------------|
| (không có) | Chờ duyệt | Ghi danh sản phẩm vào dự án dùng chung | Tài khoản công ty nhà cung cấp |
| Chờ duyệt | Đã duyệt | Duyệt, thêm dòng thành công | super (kể cả Dev) |
| Chờ duyệt | Từ chối | Từ chối, có lý do | super (kể cả Dev) |

Đã duyệt và Từ chối là trạng thái cuối; muốn gửi lại thì tạo yêu cầu mới.

## 8. Quy tắc nghiệp vụ

| Mã | Quy tắc |
|----|---------|
| BR-01 | Chỉ công ty có phân loại nhà cung cấp (`ncc`) gửi được yêu cầu. Công ty khác: dự án dùng chung vẫn chỉ xem. |
| BR-02 | Chỉ dự án dùng chung (dự án Dezon được chia sẻ, dự án chung đã duyệt của công ty khác) cần duyệt. Dự án của chính nhà cung cấp ghi danh thẳng. |
| BR-03 | Mỗi lần ghi danh một sản phẩm vào một dự án là một yêu cầu. Mỗi (công ty, dự án, mã sản phẩm) có tối đa một yêu cầu đang chờ. |
| BR-04 | Chỉ Super Admin và Dev duyệt / từ chối. Mod và admin công ty sở hữu dự án không duyệt. Máy chủ kiểm quyền, ẩn nút chỉ để dễ dùng. |
| BR-05 | Từ chối phải có lý do, tối đa 500 ký tự. |
| BR-06 | Duyệt thêm đúng một dòng mới ở tầng Chưa phân tầng của dự án đích, giá và thông tin theo bản chụp sản phẩm lúc gửi, số lượng theo yêu cầu (mặc định 1). |
| BR-07 | Bản chụp không mang số mà người gửi bị ẩn theo quyền (giá vốn, giá nhà cung cấp...): số đó để 0 như khi thêm dòng không có nguồn. |
| BR-08 | Chưa duyệt thì dự án đích không đổi gì. Duyệt lỗi thì yêu cầu trở về Chờ duyệt, không mất. |
| BR-09 | Super thấy yêu cầu của mọi công ty (trừ khi đang Xem như một công ty); người khác chỉ thấy yêu cầu của công ty mình. |

## 9. Thông báo, realtime & nhật ký

Không có realtime. Thông báo trong ứng dụng (chuông).

| Sự kiện | Ai nhận | Kênh | Nội dung | Loại |
|---------|---------|------|----------|------|
| Gửi yêu cầu | Mọi super đang hoạt động | Chuông | "Yêu cầu ghi danh sản phẩm vào dự án": tên nhà cung cấp, tên sản phẩm, mã dự án; bấm mở Cài đặt > Yêu cầu | `gd_cho_duyet` |
| Duyệt | Người gửi | Chuông | Sản phẩm đã được ghi danh vào dự án | `gd_duyet` |
| Từ chối | Người gửi | Chuông | Yêu cầu bị từ chối, kèm lý do | `gd_tu_choi` |

## 10. Dữ liệu

| Thông tin | Bắt buộc | Ràng buộc | Ví dụ |
|-----------|----------|-----------|-------|
| Công ty gửi | Có | Công ty của phiên, không nhận từ client | NCC Inax |
| Mã dự án đích | Có | Dự án thuộc công ty khác | `DA-001` |
| Công ty sở hữu dự án | Có | Hệ thống tự lấy khi mở dự án dùng chung | Dezon |
| Mã, tên, thương hiệu sản phẩm | Mã: Có | Sản phẩm đã duyệt | `BC-123`, Bồn cầu một khối, Inax |
| Số lượng | Có | Lớn hơn 0; không gửi hoặc không hợp lệ thì 1 | 2 |
| Bản chụp sản phẩm | Có | Chỉ các trường dùng khi thêm dòng | - |
| Trạng thái | Có | Chờ duyệt / Đã duyệt / Từ chối | Chờ duyệt |
| Lý do | Khi từ chối | Tối đa 500 ký tự | Sai hạng mục |
| Người gửi, ngày gửi | Có | Hệ thống tự ghi | - |
| Người duyệt, ngày duyệt, mã dòng tạo ra | Khi đã xử lý | Hệ thống tự ghi; mã dòng chỉ có khi duyệt | - |

## 11. Màn hình liên quan

- QS > Danh sách sản phẩm: ô Ghi danh vào dự án, hộp sản phẩm (chọn nhiều dự án / Thêm vào dự án).
- QS > Nhập dữ liệu: ghi danh sau khi nhập.
- Cài đặt > QS PRO > Yêu cầu: thẻ "Ghi danh sản phẩm vào dự án" (chỉ super), cộng vào bộ đếm chờ duyệt.
- Chuông thông báo.

## 12. Tiêu chí nghiệm thu

- **AC-01**: Cho tài khoản nhà cung cấp / Khi mở ô Ghi danh / Thì thấy thêm dự án dùng chung có nhãn "Cần duyệt".
- **AC-02**: Cho tài khoản công ty không phải nhà cung cấp / Khi mở ô Ghi danh / Thì không thấy dự án dùng chung; gọi thẳng API thì bị 403.
- **AC-03**: Cho nhà cung cấp ghi danh sản phẩm vào dự án Dezon / Khi lưu / Thì có yêu cầu Chờ duyệt, mọi super nhận chuông, Bóc tách của dự án chưa có dòng mới.
- **AC-04**: Cho yêu cầu đang chờ cùng sản phẩm, cùng dự án / Khi ghi danh lần nữa / Thì nhận 409 đúng câu máy chủ.
- **AC-05**: Cho yêu cầu đang chờ / Khi super duyệt / Thì dự án đích có thêm 1 dòng ở Chưa phân tầng đúng giá bản chụp, người gửi nhận chuông.
- **AC-06**: Cho yêu cầu đang chờ / Khi super từ chối mà không ghi lý do / Thì báo lỗi, vẫn Chờ duyệt.
- **AC-07**: Cho tài khoản admin / mod / Khi gọi duyệt / Thì bị 403, yêu cầu không đổi.
- **AC-08**: Cho hai super cùng mở một yêu cầu / Khi người thứ hai xử lý sau / Thì nhận 409.
- **AC-09**: Cho nhà cung cấp chọn cả dự án của mình và dự án cần duyệt / Khi lưu / Thì dự án của mình có dòng ngay, dự án kia có yêu cầu; toast tách hai phần.
- **AC-10**: Cho dự án đích đã bị xoá / Khi super duyệt / Thì báo 404, yêu cầu vẫn Chờ duyệt.

## 13. Ảnh hưởng tới phần có sẵn

- Ghi danh vào dự án của chính nhà cung cấp và của mọi công ty khác giữ nguyên.
- Dự án dùng chung vẫn chỉ xem với mọi thao tác khác (sửa dòng, xoá, đổi giá); chỉ thêm đường gửi yêu cầu.
- Trang Yêu cầu ([N61](../roadmap.md#n61), [QT-19](QT-19-duyet-du-an-len-danh-sach.md)) có thêm loại yêu cầu ghi danh.

## 14. Giả định & câu hỏi mở

| Mã | Nội dung | Cần ai trả lời |
|----|----------|----------------|
| GD-01 | Nhà cung cấp không rút được yêu cầu đang chờ; super từ chối để đóng. | Chủ sản phẩm |
| GD-02 | Duyệt dùng giá theo bản chụp lúc gửi, không đọc lại giá mới nhất của sản phẩm. | Chủ sản phẩm |
| GD-03 | Admin công ty sở hữu dự án không nhận thông báo khi có dòng mới từ nhà cung cấp. | Chủ sản phẩm |
| GD-04 | Duyệt không kiểm lại dự án còn được chia sẻ; Super/Dev tự quyết. | Chủ sản phẩm |

## 15. Ghi chú kỹ thuật cho dev

- Bảng `project_enroll_requests` (`yeu_cau_ghi_danh` trong code), migration 0108; có trong `TenantTables` theo `company_id` (công ty nhà cung cấp).
  `project_company_id` là công ty sở hữu dự án đích; `project_code` không có FK vì dự án thuộc công ty khác.
  Chặn trùng bằng partial unique `uq_project_enroll_requests_pending (company_id, project_code, product_code) WHERE status='pending'`.
  Xem [schema-hien-hanh.md](../../02-ky-thuat/database/schema-hien-hanh.md).
- Route REST chỉ bản Go, module `takeoff`:
  - `POST /api/v1/projects/:id/enroll-requests` `{product, soLuong}` (`takeoffEnrollRequest`, Login, cùng quyền thêm dòng Bóc tách), trả `{request}`.
  - `GET /api/v1/enroll-requests?status=pending|approved|rejected|all` (`takeoffEnrollRequests`, Login, mặc định `pending`, tối đa 500), trả `{requests}`.
  - `POST /api/v1/enroll-requests/:rid/resolve` `{approve, lyDo}` (`takeoffEnrollResolve`, Super), trả `{request}`.
- Đối tượng yêu cầu: `id, companyId, companyName, projectCode, projectName, productCode, productName, brand, quantity, status,
  requesterName, resolverName, resolutionNote, resolvedAt, createdAt, lineId`.
- Admin (và mọi tài khoản) công ty nhà cung cấp được giao diện nhận diện loại công ty qua khoá `companyType` của `GET /api/v1/access/me`
  (`ncc` thì ô Ghi danh liệt kê thêm dự án dùng chung).
- Loại công ty hỏi qua interface `contracts.CompanyTyper`, nối trong khối MODULE WIRING. Dự án dùng chung mở qua `contracts.SharedProjectOpener`.
- Duyệt thêm dòng dưới ngữ cảnh công ty sở hữu dự án; claim có điều kiện `status=eq.pending`, lỗi khi thêm dòng thì trả về `pending`.

## Lịch sử thay đổi

| Phiên bản | Ngày | Thay đổi |
|-----------|------|----------|
| 1.0 | 2026-12-23 | Tạo mới |
