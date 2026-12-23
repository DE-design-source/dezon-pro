# [QT-20] Nhà cung cấp ghi danh sản phẩm / thêm nhà cung cấp vào dự án Dezon / dự án chung, Super Admin duyệt

| Mục | Giá trị |
|-----|---------|
| Dự án | Dezon Pro (QS Pro) |
| Phiên bản | 1.3 - 2026-12-23 |
| Người yêu cầu | Chủ sản phẩm (roadmap [N67](../roadmap.md#n67), [N68](../roadmap.md#n68)) |
| Ưu tiên | Bình thường |
| Loại | Mới |

> Số QT-01 đến QT-18 đã cấp cho bộ quy trình cũ (xem đầu [roadmap](../roadmap.md)), QT-19 là duyệt dự án lên danh sách, nên file này lấy số 20.
> Đây là quy tắc đã chốt; trạng thái làm và kiểm thử xem N67, N68 ở roadmap. Luồng thêm nhà cung cấp vào dự án (N68) ở [mục 16](#16-luồng-thêm-nhà-cung-cấp-vào-dự-án-n68).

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
| BR-09 | Super thấy yêu cầu của mọi công ty (trừ khi đang Xem như một công ty thì chỉ thấy yêu cầu của công ty đó), dù super thuộc công ty Dezon; người khác chỉ thấy yêu cầu của công ty mình. Áp cho cả phiếu `sp` và `ncc` (mục 16). |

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
  Chặn trùng bằng partial unique `uq_project_enroll_requests_pending (company_id, kind, project_code, product_code) WHERE status='pending'` (cột `kind` thêm ở migration 0109, xem mục 16.5).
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

## 16. Luồng thêm nhà cung cấp vào dự án (N68)

Cùng cơ chế phiếu chờ duyệt ở trên, áp cho tab **Nhà cung cấp** của chi tiết dự án. Phiếu loại `ncc` (phiếu ghi danh sản phẩm là loại `sp`).

### 16.1 Luồng chính

| Bước | Ai | Hành động | Hệ thống xử lý | Kết quả người dùng thấy | Đã có / Mới |
|------|----|-----------|----------------|--------------------------|-------------|
| 1 | Người gửi (công ty nhà cung cấp) | Mở chi tiết dự án dùng chung (chỉ xem), tab Nhà cung cấp | Hiện nút "Ghi danh" chỉ với công ty nhà cung cấp (nút ghi "Thêm nhà cung cấp" chỉ với Super Admin, Dev, Mod; mọi tài khoản khác ghi "Ghi danh"); ẩn nút "Thêm sản phẩm ở Bóc tách" | Lưới nhà cung cấp của dự án + phiếu đang chờ của công ty mình (thẻ mờ, nhãn "Chờ duyệt") | Mới |
| 2 | Người gửi | Bấm "Ghi danh", chọn trong gợi ý (chỉ nhà cung cấp của công ty mình, BR-17; không có "Nhập tên khác…") | Kiểm loại công ty, dự án dùng chung, tên, tên thuộc nhà cung cấp của mình, tên đã có trong dự án, phiếu trùng; tạo phiếu `ncc` | Toast 'Đã gửi duyệt thêm nhà cung cấp "X"'; thẻ "Chờ duyệt" hiện trong lưới | Mới |
| 3 | Hệ thống | Sau khi lưu phiếu | Báo mọi super đang hoạt động | Chuông "Yêu cầu thêm nhà cung cấp vào dự án" | Mới |
| 4 | Super / Dev | Cài đặt > QS PRO > Yêu cầu, thẻ "Ghi danh sản phẩm / nhà cung cấp vào dự án" | Liệt kê chung phiếu `sp` và `ncc` đang chờ | Dòng "Thêm nhà cung cấp <tên>", nhà cung cấp gửi, dự án, người gửi, ngày gửi (không có giá, số lượng) | Mới |
| 5 | Super / Dev | Bấm **Duyệt**, xác nhận "Thêm nhà cung cấp X vào dự án Y" | Nhận phiếu (chỉ khi còn chờ), thêm tên vào danh sách nhà cung cấp của dự án đích dưới công ty sở hữu dự án; báo người gửi | Phiếu rời danh sách chờ; tên có ở tab Nhà cung cấp của dự án | Mới |
| 5b | Super / Dev | Bấm **Từ chối**, nhập lý do | Ghi Từ chối, lý do; báo người gửi kèm lý do | Phiếu rời danh sách chờ; thẻ "Chờ duyệt" của người gửi biến mất | Mới |

Dự án của chính công ty nhà cung cấp, công ty không phải nhà cung cấp và super: thêm nhà cung cấp như cũ (ghi thẳng, hoặc chỉ xem với dự án dùng chung).

### 16.2 Lỗi

| Mã | Tình huống | Hệ thống phản hồi | Thông báo cho người dùng |
|----|-----------|-------------------|--------------------------|
| N-E1 | Công ty của phiên không phải nhà cung cấp | Từ chối (403) | Câu kiểu E1, nói "thêm nhà cung cấp" |
| N-E2 | Dự án là của công ty mình hoặc không phải dự án dùng chung | Từ chối (400) | "Dự án này không cần duyệt, thêm trực tiếp" |
| N-E3 | Tên rỗng (sau khi bỏ khoảng trắng) | Từ chối (400) | "Nhập tên nhà cung cấp" |
| N-E4 | Tên quá 200 ký tự | Từ chối (400) | "Tên nhà cung cấp tối đa 200 ký tự" |
| N-E9 | Tên không thuộc nhà cung cấp của công ty mình (BR-17) | Từ chối (403) | "Chỉ thêm được nhà cung cấp của công ty bạn" |
| N-E10 | Danh sách BR-17 rỗng (tab Nhà cung cấp của người đó chưa có thẻ nào: công ty chưa có sản phẩm có thương hiệu và không có sản phẩm kho Dezon nào được chỉ định cho tài khoản) | Không mở ô chọn | "Công ty bạn chưa có nhà cung cấp nào - nhập sản phẩm có thương hiệu trước" |
| N-E5 | Tên đã có trong dự án (không phân biệt hoa thường); chỉ kiểm khi nhà cung cấp được chia sẻ phần Bóc tách (BR-15) | Từ chối (409) | "Nhà cung cấp đã có trong dự án" |
| N-E6 | Đã có phiếu đang chờ cùng công ty, dự án, tên | Từ chối (409) | "Nhà cung cấp này đã gửi duyệt, đang chờ duyệt" |
| N-E7 | Máy chủ chưa nối phần ghi nhà cung cấp lúc duyệt | Từ chối (503), phiếu vẫn Chờ duyệt | "Chưa sẵn sàng thêm nhà cung cấp" |
| N-E8 | Dự án đích không còn / lỗi khác lúc duyệt | Trả phiếu về Chờ duyệt | Báo lỗi; super từ chối để đóng hoặc duyệt lại |
| N-P1 | Tải phiếu đang chờ ở tab Nhà cung cấp lỗi | Bỏ qua lặng lẽ | Trang vẫn dùng được, chỉ không thấy thẻ "Chờ duyệt" |
| N-P2 | Lúc duyệt, tên đã được thêm vào dự án bằng đường khác | Không thêm lần hai, phiếu vẫn Đã duyệt | Không có gì khác |

E6 đến E8 (quyền duyệt, lý do từ chối, phiếu đã được xử lý) áp nguyên cho phiếu `ncc`.

### 16.3 Quy tắc

| Mã | Quy tắc |
|----|---------|
| BR-10 | Chỉ công ty nhà cung cấp tạo phiếu `ncc`, chỉ cho dự án dùng chung. Dự án của mình thêm thẳng như cũ. |
| BR-11 | Tên so trùng sau khi viết thường và gọn khoảng trắng; mỗi (công ty, dự án, tên) có tối đa một phiếu đang chờ. Phiếu `sp` và `ncc` không chặn trùng lẫn nhau. |
| BR-12 | Duyệt thêm đúng một mục `{ten, at}` vào danh sách nhà cung cấp (`nccThem`) của dự án đích, dưới công ty sở hữu dự án; tên đã có thì không thêm. |
| BR-13 | Chưa duyệt thì dự án đích không đổi gì. Người gửi chỉ thấy phiếu đang chờ của công ty mình. |
| BR-14 | Chỉ Super Admin / Dev duyệt; từ chối phải có lý do (BR-04, BR-05). |
| BR-15 | Nhà cung cấp không được chia sẻ phần Bóc tách của dự án đích thì lúc gửi không kiểm tên đã có (N-E5 không áp). Lúc duyệt vẫn chống trùng: so tên với cả `nccThem` và `nccDezon` của dự án đích, đã có thì không thêm (N-P2). |
| BR-16 | Giao diện đọc lại `nccThem` mới nhất của dự án trước khi ghi danh sách nhà cung cấp, để không ghi đè mất tên vừa được duyệt. |
| BR-17 | Công ty nhà cung cấp chỉ thêm được **nhà cung cấp của chính mình**: đăng nhập là nhà cung cấp nào thì hiện nhà cung cấp đó. Danh sách = **đúng các thẻ ở tab Nhà cung cấp của người đó**, gom như tab đó: (a) thương hiệu của sản phẩm thuộc công ty, sản phẩm không có thương hiệu bị bỏ (không lấy nhà cung cấp ghi trên sản phẩm) ∪ (b) sản phẩm kho Dezon được chỉ định cho tài khoản (N65): lấy thương hiệu, sản phẩm không có thương hiệu thì lấy nhà cung cấp ghi trên sản phẩm. Tên nhà phân phối được chỉ định không tự vào danh sách; sản phẩm kho Dezon không được chỉ định không vào. Không có tên công ty. Ví dụ: công ty "abcd" có sản phẩm thương hiệu "Meanwell", nhà cung cấp ghi trên sản phẩm "Công ty TNHH Thiết bị điện Kim Quang" -> danh sách = "Meanwell"; tài khoản được chỉ định nhà phân phối Dezon "B", kho Dezon có sản phẩm thương hiệu "Panasonic" do "B" phân phối -> thêm "Panasonic", không có "B". Tên so sau khi bỏ khoảng trắng hai đầu, gọn khoảng trắng, không phân biệt hoa thường; bỏ trùng, giữ cách viết gặp đầu tiên, xếp A-Z. Máy chủ kiểm khi gửi (N-E9); tên lưu theo cách viết trong danh sách. Ô gợi ý chỉ hiện danh sách này, bỏ tên đã có trong dự án hoặc đang chờ duyệt. |

Thông báo dùng lại loại `gd_cho_duyet` / `gd_duyet` / `gd_tu_choi` (mục 9), nội dung nói về nhà cung cấp.

### 16.4 Tiêu chí nghiệm thu

- **AC-11**: Cho tài khoản nhà cung cấp mở dự án Dezon được chia sẻ / Khi vào tab Nhà cung cấp / Thì thấy nút "Ghi danh", không thấy "Thêm sản phẩm ở Bóc tách".
- **AC-12**: Cho tài khoản công ty không phải nhà cung cấp / Khi mở cùng dự án / Thì tab Nhà cung cấp chỉ xem như cũ; gọi thẳng API thì 403.
- **AC-13**: Cho nhà cung cấp chọn tên "X" / Khi gửi / Thì có phiếu Chờ duyệt, thẻ mờ "Chờ duyệt" hiện trong lưới, mọi super nhận chuông, danh sách nhà cung cấp của dự án chưa có "X".
- **AC-14**: Cho tên đã có trong dự án (khác hoa thường) / Khi gửi / Thì 409 "Nhà cung cấp đã có trong dự án".
- **AC-15**: Cho phiếu "X" đang chờ / Khi gửi lại "x" / Thì 409 "Nhà cung cấp này đã gửi duyệt, đang chờ duyệt".
- **AC-16**: Cho phiếu đang chờ / Khi super duyệt / Thì "X" có trong tab Nhà cung cấp của dự án đích (xem bằng công ty sở hữu), người gửi nhận chuông, thẻ "Chờ duyệt" mất.
- **AC-17**: Cho phiếu đang chờ / Khi super từ chối kèm lý do / Thì dự án không đổi, người gửi nhận chuông kèm lý do.
- **AC-18**: Cho thẻ duyệt ở Cài đặt > Yêu cầu / Khi có cả phiếu `sp` và `ncc` / Thì phiếu `ncc` hiện "Thêm nhà cung cấp <tên>", không có dòng giá / số lượng; phiếu `sp` hiện như cũ.
- **AC-19**: Cho tài khoản công ty nhà cung cấp "abcd" được chỉ định nhà phân phối Dezon "B" (kho Dezon có sản phẩm thương hiệu "Panasonic" do "B" phân phối, sản phẩm không có thương hiệu do "B" phân phối, sản phẩm thương hiệu "Toto" do "D" phân phối), có sản phẩm thương hiệu "Meanwell" ghi nhà cung cấp "Công ty TNHH Thiết bị điện Kim Quang" / Khi bấm "Ghi danh" / Thì gợi ý đúng bằng các thẻ ở tab Nhà cung cấp của người đó: "B" (sản phẩm Dezon được chỉ định không có thương hiệu), "Meanwell", "Panasonic" xếp A-Z (trừ tên đã có trong dự án hoặc đang chờ); không có "Toto" (không được chỉ định), không có "Công ty TNHH Thiết bị điện Kim Quang", không có "abcd", không có nhà cung cấp của công ty khác, không có "Nhập tên khác…". Bỏ sản phẩm Dezon không có thương hiệu thì gợi ý không còn "B" dù vẫn được chỉ định "B".
- **AC-19b**: Cho tài khoản công ty nhà cung cấp "abcd" không có sản phẩm kho Dezon nào được chỉ định, có sản phẩm thương hiệu "Meanwell" ghi nhà cung cấp "Công ty TNHH Thiết bị điện Kim Quang" và sản phẩm không có thương hiệu ghi nhà cung cấp "C" / Khi bấm "Ghi danh" / Thì gợi ý chỉ có "Meanwell"; sản phẩm không có thương hiệu bị bỏ nên không có "C", không có "Công ty TNHH Thiết bị điện Kim Quang", không có "abcd".
- **AC-20**: Cho tên "C" không thuộc nhà cung cấp của công ty / Khi gọi thẳng `POST /projects/:id/supplier-requests` / Thì 403 "Chỉ thêm được nhà cung cấp của công ty bạn", không tạo phiếu.
- **AC-21**: Cho tài khoản công ty nhà cung cấp không có sản phẩm kho Dezon nào được chỉ định và tab Nhà cung cấp của người đó chưa có thẻ nào / Khi bấm "Ghi danh" / Thì thấy câu "Công ty bạn chưa có nhà cung cấp nào - nhập sản phẩm có thương hiệu trước", không có ô chọn. Công ty chỉ có sản phẩm không có thương hiệu cũng vậy; được chỉ định nhà phân phối Dezon mà kho Dezon không có sản phẩm nào thuộc phần được chỉ định cũng vậy.
- **AC-22**: Cho gửi "a" khi danh sách có "A" / Khi tạo phiếu / Thì phiếu lưu tên "A".

### 16.5 Ghi chú kỹ thuật

- Migration 0109: cột `kind` (`sp` mặc định, `ncc`; `loai` trong code), unique một phần đổi thành `(company_id, kind, project_code, product_code) WHERE status='pending'`.
  Phiếu `ncc`: `product_code` = tên viết thường gọn khoảng trắng, `product_name` = tên theo cách viết trong danh sách BR-17, `brand` rỗng, `quantity` 1, `product` = `{"ten": tên}`.
- `POST /api/v1/projects/:id/supplier-requests` `{ten}` (`takeoffSupplierRequest`, Login), trả `{request}`; tên ngoài BR-17 -> 403.
  `GET /api/v1/supplier-requests/options` (`takeoffSupplierOptions`, Login) trả `{names}` theo BR-17; không phải nhà cung cấp -> `{names: []}`.
  Danh sách BR-17 = đúng các thẻ ở tab Nhà cung cấp của người gọi (`SupplierPage.jsx` gom). `ownSupplierNames` (`service_supplier_requests.go`) chỉ gọi `OwnSuppliers` (`contracts.OwnSupplierNamer`, nối vào `takeoff` trong MODULE WIRING); `takeoff` không đọc `OwnNcc` trực tiếp.
  Cài ở `materials/own_suppliers.go` (`OwnSupplierNames` -> `ownDezonSupplierNames`, `ownSupplierNamesOf(ctx, rows, extra)`): (a) đọc `db_san_pham` của công ty của phiên (lọc công ty tự động, không `NoScope`), lấy `thuong_hieu`, sản phẩm có `thuong_hieu` trống bị bỏ (không lấy `nha_cung_cap`) ∪ (b) dòng `db_san_pham` của công ty chính (Dezon; `NoScope` + lọc `cong_ty_id` tường minh) được chỉ định cho tài khoản (`DezonShare.OwnProductOf(thuong_hieu, nha_cung_cap)`, đọc `DezonShare` qua `contracts.DezonShareReader`): lấy `thuong_hieu`, trống thì `nha_cung_cap` (như `isOwnRow` trong `lib/dezonPlace.js`). Tên nhà phân phối trong `OwnNcc` không tự vào danh sách. Không đọc tên công ty (`cong_ty.ten`).
  `GET /api/v1/enroll-requests` thêm `kind=sp|ncc|all` (mặc định `all`); đối tượng phiếu thêm khoá `kind` ở cuối, phiếu `ncc` có giá = 0.
  Danh sách phiếu (`ListEnroll(ctx, status, kind, limit, all)`): super không gửi `x-view-company` đọc `NoScope` mọi công ty (BR-09; từ migration 0086 super thuộc công ty Dezon, lọc theo công ty thì mất phiếu của công ty nhà cung cấp); super có `x-view-company` chỉ thấy công ty đó; tài khoản khác chỉ thấy công ty mình. Test `TestEnrollListSuperAllCompanies`.
- Duyệt phiếu `ncc` gọi `contracts.ProjectSupplierWriter` (cài ở module `projects`, nối vào `takeoff` bằng `SetProjectSuppliers` trong MODULE WIRING).

## Lịch sử thay đổi

| Phiên bản | Ngày | Thay đổi |
|-----------|------|----------|
| 1.0 | 2026-12-23 | Tạo mới |
| 1.1 | 2026-12-23 | Thêm mục 16: nhà cung cấp thêm nhà cung cấp vào dự án dùng chung, Super Admin / Dev duyệt (N68) |
| 1.2 | 2026-12-23 | Mục 16: công ty nhà cung cấp chỉ thêm được nhà cung cấp của chính mình (BR-17, N-E9, N-E10, AC-19 đến AC-22), bỏ "Nhập tên khác…" |
| 1.3 | 2026-12-23 | BR-17: danh sách = đúng các thẻ ở tab Nhà cung cấp của người đó: thương hiệu của sản phẩm thuộc công ty (sản phẩm không có thương hiệu bị bỏ) + thương hiệu của sản phẩm kho Dezon được chỉ định cho tài khoản (trống thì nhà cung cấp); tên nhà phân phối được chỉ định không tự vào danh sách, không có tên công ty; nguồn đọc ở `materials` (`contracts.OwnSupplierNamer`), `takeoff` không đọc `OwnNcc` trực tiếp (N-E10 câu mới, AC-19, AC-19b, AC-21); nút ghi "Ghi danh" với tài khoản ngoài Super Admin, Dev, Mod. Sửa lỗi BR-09: thẻ "Ghi danh sản phẩm / nhà cung cấp vào dự án" ở Cài đặt > QS PRO > Yêu cầu trống dù có phiếu chờ (từ migration 0086 super thuộc công ty Dezon nên danh sách bị lọc theo công ty Dezon); nay super không Xem như công ty nào thấy phiếu của mọi công ty |
