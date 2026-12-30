# API

Hai lối vào dùng chung một tầng service: cổng tương thích `POST /api/<tênHàm>` và REST `/api/v1`.

## 1. Cổng tương thích: `POST /api/<tênHàm>`

Cổng gọi hàm theo tên, giữ cho client cũ; giao diện React không dùng lối này. Tập hàm, quyền và hành vi đóng băng
(80 hàm, `tests/fixtures/registry.json`, test `TestRegistryParity`).

Request:

```
POST /api/getLines
Authorization: Bearer <token>          (hoặc "token" trong thân JSON, cạnh "args")
x-view-company: <id công ty>           (chỉ có tác dụng với super)
Content-Type: application/json

{"args": ["DA-001"]}
```

- `args` là mảng tham số theo đúng thứ tự tham số của hàm (không tính actor; tên và thứ tự: `GET /api-docs.json`).
- Token ở header được ưu tiên hơn `token` trong thân.

Response (luôn kèm header `x-app-ver`):

| Trường hợp | Mã | Thân |
|---|---|---|
| Thành công | 200 | `{"ok":true,"result":<giá trị>}` (hàm không trả gì -> `null`) |
| Tên hàm không có | 404 | `{"error":"Không hỗ trợ hàm: <tên>"}` |
| Chưa đăng nhập / token sai / tài khoản bị khoá / phiên đã đăng xuất hoặc bị thu hồi (M1.2) | 401 | `{"error":"Chưa đăng nhập","code":"NOAUTH"}` |
| Database chưa chạy migration 0014 (thiếu bảng phiên) và request có token | 500 | `{"error":"Cơ sở dữ liệu chưa có bảng \"user_sessions\" (phiên đăng nhập, migration 0014). Hãy chạy \"go run ./cmd/migrate\" rồi khởi động lại server."}` |
| Hàm chỉ Admin | 403 | `{"error":"Không có quyền (chỉ Admin)"}` |
| Hàm chỉ quản trị hệ thống | 403 | `{"error":"Chỉ quản trị hệ thống"}` |
| Hàm báo lỗi | 500 | `{"error":"<thông báo>"}` (không có thông báo -> `Lỗi máy chủ`) |
| Thân JSON hỏng | 400 | trang lỗi HTML (`Bad Request`) |
| Thân JSON quá 30 MB | 413 | trang lỗi HTML (`Payload Too Large`) |

Cổng này LUÔN trả 500 cho lỗi của hàm, kể cả khi service trả lỗi có mã 4xx.

### Phiên đăng nhập (M1.2)

Áp dụng như nhau cho `/api/<fn>`, `/api/v1` và route lẻ cần đăng nhập (`/export/*`, `/upload/file`).

- `login` mở một phiên (1 dòng bảng `user_sessions`, migration 0014) và trả token có thêm khoá `sid` (id phiên) trong payload.
  Token vẫn sống 7 ngày; phiên hết hạn cùng lúc.
- Mỗi request: token đúng chữ ký + chưa hết hạn + tài khoản / công ty còn mở + **phiên còn dòng và chưa quá hạn**. Kết quả giữ
  30 giây trong bộ nhớ của tiến trình (như trước), nhưng đăng xuất / đổi mật khẩu / admin đặt lại mật khẩu bỏ cache ngay trên
  tiến trình xử lý.
- `logout` xoá đúng phiên của token đang gửi: request kế tiếp bằng token đó -> 401 `NOAUTH`. Phiên ở máy / trình duyệt
  khác của cùng tài khoản vẫn chạy.
- `changePassword` thu hồi mọi phiên KHÁC của tài khoản; phiên đang dùng giữ nguyên.
- Khoá tài khoản / đổi vai trò / đổi công ty / xoá tài khoản: có hiệu lực ngay như trước (bỏ cache). Khoá KHÔNG xoá phiên:
  mở khoá lại thì token cũ dùng tiếp. Xoá tài khoản xoá luôn phiên (khoá ngoại `ON DELETE CASCADE`).
- Xoá tài khoản (`adminDeleteUser`, `DELETE /users/:id`) đang là chủ dữ liệu trong Quyền theo người tạo (bỏ ít nhất 1 mục) của
  N tài khoản khác -> 409 `Tài khoản này đang được dùng trong Quyền theo người tạo của N tài khoản. Gỡ các luật đó hoặc khoá tài khoản thay vì xoá.`,
  không xoá, không cắt sẵn quyền gì (khoá ngoại của `access_owner_grants` xoá luật theo chủ, dữ liệu khớp chủ theo username:
  xoá chủ là người xem thấy lại mục đã bị bỏ). Lỗi đọc luật -> không xoá.
- Tạo tài khoản (`adminCreateUser`, `POST /users`, kể cả khi tạo công ty) với username đang là người tạo (`created_by`, không phân biệt
  hoa thường) của sản phẩm ở bất kỳ công ty nào (tài khoản cũ đã xoá) -> 409 `Tên đăng nhập "<username>" từng thuộc một tài khoản đã xoá và còn
  là người tạo sản phẩm. Chọn tên khác để tài khoản mới không thấy giá các sản phẩm đó.` (N47: người tạo luôn thấy giá sản phẩm
  của mình). Lỗi đọc -> không tạo.
- Admin đặt lại mật khẩu (`adminSetPassword`, `PUT /users/:id/password`) thu hồi MỌI phiên của tài khoản đó (mật khẩu cũ có thể
  đã lộ: khoá -> đặt lại mật khẩu -> mở khoá thì token kẻ gian đang giữ không dùng tiếp được). Admin tự đặt lại cho chính mình
  thì giữ phiên đang dùng, các phiên khác bị thu hồi.
- Token phát trước 0014 (không có `sid`) bị từ chối: 401 `NOAUTH`, người dùng đăng nhập lại một lần sau khi nâng cấp.
- Chạy nhiều tiến trình server: tiến trình khác có thể còn nhận token đã đăng xuất tối đa 30 giây (cache cục bộ).
- Database chưa chạy 0014: đăng nhập và mọi request có token trả 500 kèm thông báo đích danh ở bảng trên (không phải 401 mù mờ).
  Phải chạy `go run ./cmd/migrate` TRƯỚC khi chạy bản server có M1.2.

### Lỗi giữa chừng (D-13)

Áp dụng như nhau cho `/api/<fn>` và route REST tương ứng. Khi thành công: kết quả và dữ liệu ghi giữ nguyên như trước. Khi lỗi:
lỗi trả về giữ nguyên, nhưng phần đã ghi của thao tác được huỷ (transaction), không còn dữ liệu dở dang.

- `sendPurchaseRequest` (bước lưu): mỗi đơn (phiếu + dòng hàng) ghi trọn hoặc không; đơn đã lưu trước đơn hỏng được xoá bù như cũ (lỗi xoá bị bỏ qua).
  Cả lần gửi nhiều đơn chưa nguyên tử: lệnh xoá bù hỏng thì các đơn trước vẫn còn, nhưng không còn phiếu thiếu dòng hàng.
- `sendDeXuat` (bước lưu): phiếu + dòng chiết khấu + đợt thanh toán ghi trọn hoặc không.
- `deleteProject`: 4 lệnh xoá ghi trọn hoặc không (lỗi xoá dữ liệu phụ của dự án vẫn bị bỏ qua như cũ).
- `duplicateProject`: lỗi -> không còn dự án bản sao dở.
- `saveCover`, `PUT /api/v1/projects/:id/cover`: lỗi -> tờ bìa giữ nguyên bản cũ (không còn cảnh bản cũ + bản mới cùng lúc).
- `createCongTy`: tạo tài khoản chủ lỗi -> công ty cũng không được tạo (không còn công ty mồ côi).
- `deleteCongTy`: lỗi -> dữ liệu các bảng của công ty không bị xoá dở (lỗi xoá từng bảng vẫn bị bỏ qua như cũ).
- `setCombo`, `setBienThe`, `deleteDbProduct`: phần ghi trọn hoặc không; lịch sử, nhật ký, xoá cache chạy sau khi lưu xong.
  Hai lời gọi `setBienThe` / `setCombo` cùng lúc gặp deadlock: 1 bên lưu, bên kia nhận lỗi "Có người khác đang sửa cùng các sản phẩm này..."
  (không thay đổi gì, máy chủ không tự chạy lại).

### Quyền của từng hàm (đóng băng trong `tests/fixtures/registry.json`)

- Không cần đăng nhập: `login`.
- Chỉ super: `listCongTy`, `createCongTy`, `deleteCongTy`, `listCongTyUsers`, `createCongTyUser`, `baoCaoNhapSP`.
- Chỉ admin (super cũng được): `adminListUsers`, `adminCreateUser`, `adminUpdateUser`, `adminSetPassword`, `adminSetActive`,
  `adminDeleteUser`, `getAuditLog`, `listDeleteRequests`, `resolveDeleteRequest`, `listPurchaseRequests`, `getPurchaseOrder`,
  `resolvePurchaseRequest`, `listDeXuat`, `getDeXuat`, `resolveDeXuat`, `deleteDbProduct`, `updateCongTy`.
  Vai trò `subadmin` (nhãn "Admin", M14.7) KHÔNG qua nhóm này: `POST /api/admin*` vẫn trả 403 `Không có quyền (chỉ Admin)`;
  subadmin quản lý tài khoản chỉ qua REST `/api/v1/users*` (mục 2.2).
- Còn lại: chỉ cần đăng nhập.

Danh sách hàm đang đăng ký trên server đang chạy: `Registry.Names()` (xem `internal/server/rpc`).
Tham số của từng hàm: `GET /api-docs.json`.

## 2. REST: `/api/v1`

Cùng cách xác thực (`Authorization: Bearer <token>`, `x-view-company`), cùng phong bì:

- thành công: `{"ok":true,"result":...}`
- lỗi: `{"error":"...","code":"..."}`; mã HTTP lấy từ lỗi của service (4xx nếu service đặt), lỗi thường là 500
- chưa đăng nhập 401 `{"error":"Chưa đăng nhập","code":"NOAUTH"}`; sai quyền 403 như cổng rpc
- mọi response REST (kể cả 401 / 403 và 404 khi đường dẫn `/api/v1/...` không có route) có header `x-app-ver`, cùng giá trị với cổng `/api/:fn` (`RENDER_GIT_COMMIT`, không đặt thì là thời điểm khởi động);
  giao diện React QS so giá trị này để nhắc "Đã có bản cập nhật mới" (M1.1). Khi bật `CORS_ORIGINS`, header nằm trong `Access-Control-Expose-Headers`

Mỗi route gọi đúng phương thức service mà hàm rpc tương ứng gọi, nên kết quả và quy tắc nghiệp vụ giống nhau.
Ngoại lệ: `PUT /projects/:id/cover` đổi lỗi chi phí âm thành 400 tiếng Việt (mục 2.1); rpc `saveCover` vẫn trả lỗi ràng buộc DB (500).

Quy ước truyền tham số:

- Tham số đường dẫn (`:id`, `:key`, `:code`, `:khoa`) ứng với các tham số ĐẦU của hàm rpc, theo thứ tự.
- Tham số còn lại: `GET` lấy từ query string, phương thức khác lấy từ thân JSON theo tên tham số
  (tên tham số từng route: `GET /api-docs.json`; hàm nhận nguyên một object thì thân JSON chính là object đó).
- Phương thức dùng: `GET` đọc, `POST` tạo / thao tác, `PATCH` sửa một phần, `PUT` ghi đè một giá trị, `DELETE` xoá.

Bảng route đầy đủ (80 route, sinh từ `RestRoutes` trong `internal/server/rest.go`; quyền lấy từ `tests/fixtures/registry.json`).
Quyền `admin` nghĩa là admin hoặc super. Test `TestRestRoutes` buộc bảng trong `rest.go` khớp với route thật.

| Phương thức | Đường dẫn (sau `/api/v1`) | Hàm rpc | Quyền |
|---|---|---|---|
| `GET` | `/audit-log` | `getAuditLog` | admin |
| `POST` | `/auth/change-password` | `changePassword` | đăng nhập |
| `POST` | `/auth/login` | `login` | không cần đăng nhập |
| `POST` | `/auth/logout` | `logout` | đăng nhập |
| `GET` | `/auth/me` | `me` | đăng nhập |
| `PUT` | `/auth/me/prefs/:key` | `setMyPref` | đăng nhập |
| `GET` | `/bootstrap` | `bootstrap` | đăng nhập |
| `POST` | `/client-errors` | `logClientError` | đăng nhập |
| `GET` | `/companies` | `listCongTy` | super |
| `POST` | `/companies` | `createCongTy` | super |
| `DELETE` | `/companies/:id` | `deleteCongTy` | super |
| `PATCH` | `/companies/:id` | `updateCongTy` | admin |
| `GET` | `/companies/:id/users` | `listCongTyUsers` | super |
| `POST` | `/companies/:id/users` | `createCongTyUser` | super |
| `DELETE` | `/lines/:id` | `deleteLine` | đăng nhập |
| `PATCH` | `/lines/:id` | `updateLine` | đăng nhập |
| `POST` | `/lines/save-as-product` | `saveLineAsProduct` | đăng nhập |
| `GET` | `/notifications` | `notifList` | đăng nhập |
| `POST` | `/notifications/:id/read` | `notifRead` | đăng nhập |
| `POST` | `/notifications/read-all` | `notifReadAll` | đăng nhập |
| `GET` | `/notifications/unread-count` | `notifCount` | đăng nhập |
| `POST` | `/product-approvals` | `setSpDuyet` | đăng nhập |
| `GET` | `/product-delete-requests` | `listDeleteRequests` | admin |
| `POST` | `/product-delete-requests` | `requestDeleteProducts` | đăng nhập |
| `POST` | `/product-delete-requests/:id/resolve` | `resolveDeleteRequest` | admin |
| `POST` | `/product-favorites` | `setYeuThich` | đăng nhập |
| `POST` | `/product-imports/commit` | `importCommit` | đăng nhập |
| `POST` | `/product-imports/parse` | `importParse` | đăng nhập |
| `GET` | `/product-permissions` | `spMyPerms` | đăng nhập |
| `GET` | `/products` | `getProducts` | đăng nhập |
| `POST` | `/products` | `saveDbProduct` | đăng nhập |
| `DELETE` | `/products/:key` | `deleteDbProduct` | admin |
| `GET` | `/products/:key` | `getDbProduct` | đăng nhập |
| `PATCH` | `/products/:key` | `updateDbProductTracked` | đăng nhập |
| `GET` | `/products/:key/combo` | `getCombo` | đăng nhập |
| `PUT` | `/products/:key/combo` | `setCombo` | đăng nhập |
| `GET` | `/products/:key/history` | `getProductHistory` | đăng nhập |
| `GET` | `/products/:key/variants` | `getBienThe` | đăng nhập |
| `PUT` | `/products/:key/variants` | `setBienThe` | đăng nhập |
| `GET` | `/projects` | `getProjects` | đăng nhập |
| `POST` | `/projects` | `createProject` | đăng nhập |
| `DELETE` | `/projects/:id` | `deleteProject` | đăng nhập |
| `PATCH` | `/projects/:id` | `updateProject` | đăng nhập |
| `GET` | `/projects/:id/cover` | `getCoverOrInit` | đăng nhập |
| `PUT` | `/projects/:id/cover` | `saveCover` | đăng nhập |
| `GET` | `/projects/:id/cover/template` | `buildCoverFromTemplate` | đăng nhập |
| `GET` | `/projects/:id/data` | `getProjData` | đăng nhập |
| `PUT` | `/projects/:id/data/:khoa` | `setProjData` | đăng nhập |
| `POST` | `/projects/:id/duplicate` | `duplicateProject` | đăng nhập |
| `GET` | `/projects/:id/lines` | `getLines` | đăng nhập |
| `POST` | `/projects/:id/lines` | `addLine` | đăng nhập |
| `POST` | `/projects/:id/lines/blank` | `addBlankLine` | đăng nhập |
| `GET` | `/projects/:id/proposals` | `getDeXuatList` | đăng nhập |
| `GET` | `/projects/:id/purchase-orders` | `getPurchaseOrders` | đăng nhập |
| `POST` | `/projects/:id/quotation/export` | `exportBaoGia` | đăng nhập |
| `GET` | `/proposals` | `listDeXuat` | admin |
| `POST` | `/proposals` | `sendDeXuat` | đăng nhập |
| `GET` | `/proposals/:code` | `getDeXuat` | admin |
| `POST` | `/proposals/:code/resolve` | `resolveDeXuat` | admin |
| `GET` | `/purchase-orders` | `listPurchaseRequests` | admin |
| `POST` | `/purchase-orders` | `sendPurchaseRequest` | đăng nhập |
| `GET` | `/purchase-orders/:code` | `getPurchaseOrder` | admin |
| `POST` | `/purchase-orders/:code/resolve` | `resolvePurchaseRequest` | admin |
| `PATCH` | `/purchase-orders/:code/status` | `setPurchaseStatus` | đăng nhập |
| `POST` | `/reports/new-products` | `baoCaoNhapSP` | super |
| `POST` | `/uploads/files-base64` | `uploadFile` | đăng nhập |
| `POST` | `/uploads/images` | `uploadImage` | đăng nhập |
| `GET` | `/users` | `adminListUsers` | admin; subadmin, Mod ở công ty được giao (chỉ REST, mục 2.2, 2.3) |
| `POST` | `/users` | `adminCreateUser` | admin; subadmin, Mod ở công ty được giao (chỉ REST, mục 2.2, 2.3) |
| `DELETE` | `/users/:id` | `adminDeleteUser` | admin; subadmin, Mod ở công ty được giao (chỉ REST, mục 2.2, 2.3) |
| `PATCH` | `/users/:id` | `adminUpdateUser` | admin; subadmin, Mod ở công ty được giao (chỉ REST, mục 2.2, 2.3) |
| `PUT` | `/users/:id/active` | `adminSetActive` | admin; subadmin, Mod ở công ty được giao (chỉ REST, mục 2.2, 2.3) |
| `PUT` | `/users/:id/password` | `adminSetPassword` | admin; subadmin, Mod ở công ty được giao (chỉ REST, mục 2.2, 2.3) |
| `GET` | `/work-items` | `ctList` | đăng nhập |
| `POST` | `/work-items` | `ctSave` | đăng nhập |
| `PATCH` | `/work-items/:id` | `ctUpdate` | đăng nhập |
| `GET` | `/work-items/:id/history` | `ctHistory` | đăng nhập |
| `POST` | `/work-items/approval` | `ctDuyet` | đăng nhập |
| `POST` | `/work-items/delete` | `ctDelete` | đăng nhập |
| `POST` | `/work-items/favorites` | `ctFav` | đăng nhập |

Không có route `GET /projects/:id` (chi tiết một dự án): dùng `GET /bootstrap?maDA=` hoặc các route con của dự án.

`GET /bootstrap` có thêm tham số chỉ bản Go `stamp` (dấu bản, `projects/bootstrap_stamp.go`): gửi `?stamp=` (rỗng) hoặc `?v=2`
thì kết quả như cũ, thêm khoá `"stamp"` ở cuối (32 ký tự hex đầu của sha256 trên đúng byte JSON `projects` + `products` trả cho
người xem này, đã cắt theo quyền và công ty). Gửi `?stamp=<s>` mà dấu bản mới bằng `s` thì kết quả chỉ là
`{"unchanged":true,"stamp":"<s>"}` (không có `projects`, `products`, `lines`, `catSheets`, `sheetCols`): client giữ bản đệm.
`?v=3` (giao diện đang dùng): như `v=2` nhưng `products[].raw` bỏ các ô `""`, thêm khoá `"rawBlank"` (tên các cột đã bỏ) ngay trước
`"stamp"`; cột có trong `rawBlank` mà thiếu ở `raw` nghĩa là `""`. Dấu bản của `v=3` khác của `v=2`.
Không gửi `stamp` / `v`, và cổng rpc `bootstrap`, giữ đúng byte cũ.

`GET /bootstrap` và rpc `bootstrap` cắt theo quyền xem (N21, chỉ bản Go, `projects/item_scope_boot.go`): `projects` + `lines` chỉ
có khi người xem xem được ít nhất một tab QS `dash`, `boc`, `chiphi`, `export`, `muahang`, `duan`, `sanpham`, `import`, `dsduan`,
`dsntk`; `products` + `catSheets` chỉ có khi xem được `dash`, `boc`, `chiphi`, `export`, `muahang`, `duan`, `sanpham`, `import`.
Không có thì mảng rỗng (giữ đủ khoá, đúng thứ tự). Tài khoản chưa phân quyền theo N21 tính theo quyền cũ (`perms`); super không bị
cắt; đọc quyền lỗi thì trả lỗi.

Cổng ghi QS (`accGate` / `accMW` / `accRPC` của takeoff, materials, estimates, projects, quotations): `Can(qs, tab, thao tác)` trước;
trượt thì chỉ admin / subadmin chưa phân quyền N21 (`CanManageStaff`) còn được mở theo `LegacyAny` (vào được QS là ghi được, cách cũ).
Nhân viên chưa phân quyền chỉ ghi ở tab có trong `users.perms` (vd perms `dash` / `sanpham` / `import` không còn thêm / sửa / xoá dòng
Bóc tách; perms `duan` vẫn xoá được dòng vì tab Dự án có bảng dòng).

Ngành Sơn nước (từ migration 0089, `materials/son_nuoc.go`): `son` đổi thành `son2` ngay ở cửa vào, cả REST lẫn cổng rpc.
- `POST /products`, `POST /product-imports/commit`, `POST /lines/save-as-product`: ngành `son`, hoặc ngành trống mà hạng mục là hạng mục sơn.
- `PATCH /products/:key`: chỉ khi thân có gửi ngành `son`.
- Hàm lõi `SaveDbProduct` / `ImportCommit` không đổi, giữ như golden.

### 2.1 REST chỉ bản Go

Tính năng mới KHÔNG thêm hàm `POST /api/<tênHàm>` (cổng rpc giữ đúng 80 hàm, test `TestRegistryParity` so với
`tests/fixtures/registry.json`) và KHÔNG thêm dòng vào bảng `RestRoutes`. Tính năng mới là route REST "chỉ bản Go" (`rpc.GoRoute`,
tên nhóm trong tài liệu Swagger) dưới `/api/v1`, do chính module khai ở hai chỗ:

1. Trong `RegisterRPC`: `reg.RegisterGoRoute(rpc.GoRoute{...})` - tên, method, đường dẫn, quyền, nhóm tài liệu, tham số.
   Trùng `Name`, trùng `Method + Path`, hoặc `Name` trùng một hàm rpc -> panic lúc khởi động.
2. Trong `RegisterRoutes`: route gin CÙNG method + đường dẫn, với middleware khớp `Perm`:

| `Perm` | Middleware | Chặn |
|---|---|---|
| `rpc.Login` | `middleware.RequireLogin()` | 401 `{"error":"Chưa đăng nhập","code":"NOAUTH"}` |
| `rpc.Admin` | `middleware.RequireAdmin()` | 401 như trên; nhân viên 403 `{"error":"Không có quyền (chỉ Admin)"}` |
| `rpc.Super` | `middleware.RequireSuper()` | 401 như trên; nhân viên / admin 403 `{"error":"Chỉ quản trị hệ thống"}` |
| `rpc.Admin\|rpc.Super` | `middleware.RequireAdminSuper()` | như `Admin` rồi `Super` |
| `rpc.Public` | (không gắn) | không chặn |
| `rpc.SelfAuth` | middleware RIÊNG của module (chat: `requireChat()`), không dùng phiên QS | module tự trả 401 (chat: `{"error":"Phiên chat đã hết, mời đăng nhập lại","code":"CHAT_NOAUTH"}`) |

```go
// internal/modules/<tên>/handler.go
func (s *Service) RegisterRPC(reg *rpc.Registry) {
    // ... các reg.Register(...) cũ giữ nguyên ...
    reg.RegisterGoRoute(rpc.GoRoute{
        Name: "copySharedProduct", Method: "POST", Path: "/products/:key/private-copy", Perm: rpc.Login,
        Tag: "Sản phẩm", Summary: "Tạo bản sao riêng của sản phẩm kho chung Dezon cho công ty mình -> {ok, id, ma, ten}",
        Fields: []rpc.GoField{
            {Name: "key", In: "path", Type: "string", Required: true, Desc: "id dòng của sản phẩm trong kho chung Dezon"},
        },
    })
}

func (s *Service) RegisterRoutes(v1 *gin.RouterGroup) {
    v1.POST("/products/:key/private-copy", middleware.RequireLogin(), func(c *gin.Context) {
        r, err := s.CopySharedProduct(c.Request.Context(), actor.FromGin(c), c.Param("key"))
        response.Result(c, r, err)
    })
}
```

(Rút gọn từ route M10.1 thật, `internal/modules/materials/handler.go`: module gắn route trên nhóm `/products` của nó.)

- `GoField.In`: `path` | `query` | `body` (body = một khoá của thân JSON object); `Type` là kiểu OpenAPI, bỏ trống được.
  Tham số đường dẫn không khai trong `Fields` vẫn được ghi vào tài liệu (kiểu `string`); field `In: "path"` luôn bắt buộc
  (`Required` bỏ qua). `RegisterGoRoute` panic khi: field `path` không có `:ten` tương ứng trong `Path`, trùng cặp (`In`, `Name`),
  `Path` có đoạn `*` / `:` không tên / tham số trùng.
- Phong bì như mọi route REST: `{"ok":true,"result":...}` / `{"error":"...","code":"..."}` (dùng `response.Result` / `response.Fail`).
- Tài liệu `/api-docs.json` tự có thao tác của route: nhóm `REST - <Tag> (chỉ bản Go)` (`Tag` trống -> `Khác`),
  `operationId` = `v1go_<Name>`. Không sửa `internal/server/apidocs/*` (dữ liệu đóng băng).
- Test `TestRestRoutes` coi route `/api/v1` ngoài bảng `RestRoutes` là hợp lệ khi đã khai bằng `RegisterGoRoute`, và kiểm 401 / 403 theo `Perm`
  (người không đủ quyền bị chặn đúng thân; người đủ quyền KHÔNG bị middleware chặn - gắn middleware chặt hơn `Perm` cũng hỏng test);
  route gắn mà không khai, hoặc khai mà không gắn, đều làm test hỏng. Ca đủ quyền chạy handler thật với request đã huỷ context
  và server không có database: handler không được ghi gì ngoài database / dịch vụ ngoài khi đó.
  Route `rpc.SelfAuth`: test chỉ đòi route có thật và KHÔNG trả thân chặn của QS với mọi loại token QS (không token, nhân viên, admin,
  super); gắn nhầm `RequireLogin` cũng bị bắt (`TestSelfAuthGoRoutes`). `reg.Register` (cổng `/api/:fn`) với `SelfAuth` -> panic lúc khởi động.
- Hàm rpc cũ (80 hàm) chỉ được thêm tham số TUỲ CHỌN ở CUỐI `args`, hoặc nối khoá MỚI vào CUỐI object kết quả; không đổi tên, quyền,
  thứ tự tham số, kiểu kết quả của hàm cũ.
- Cột database mới: chạy `go run ./cmd/migrate` TRƯỚC khi chạy bản server mới (server không tự migrate). Lệnh ghi cột mới là lệnh RIÊNG,
  chạy sau lệnh chính; gặp lỗi `42703` (database chưa migrate) thì ghi log và bỏ qua, không làm hỏng thao tác chính.

Route chỉ bản Go hiện có (danh sách đầy đủ luôn ở `/api-docs.json`, nhóm `(chỉ bản Go)`):

| Method | Đường dẫn | `Name` | `Perm` | Module | Ý nghĩa |
|---|---|---|---|---|---|
| `GET` | `/my-proposals/:code` | `getMyDeXuat` | `rpc.Login` | purchasing | Chi tiết phiếu đề xuất của chính mình (M13.1) |
| `GET` | `/purchase-overview` | `purchaseOverview` | `rpc.Login` | purchasing | Mọi đơn mua hàng và phiếu đề xuất của công ty, đọc gộp 1 lần (N56, `service_overview.go`) -> `{orders: [...], proposals: [...], projects: [{maDA, ten, tenBanNhap}], soDuAn}`. Phần tử `orders` / `proposals` giống hệt `GET /projects/:id/purchase-orders` và `GET /projects/:id/proposals` (cùng khoá, cùng cắt giá theo quyền), riêng `orders` thêm khoá cuối `maDA`; thứ tự trong cùng dự án như hai API đó. Quyền: xem Mua hàng. Tài khoản nhà cung cấp (migration 0084): chỉ đơn / phiếu của dự án được thấy (dự án tự tạo hoặc có dòng của nhà cung cấp đã mở), bỏ cả loại không gắn dự án. `projects`: các dự án có đơn / phiếu mà người xem thấy ở `GET /projects` (cùng phép lọc, cùng thứ tự), `soDuAn`: số dự án người xem thấy ở đó; cả hai không tính mã bắt đầu `__`. Đơn / phiếu có `maDA` không nằm trong `projects` (dự án đã xoá, không được thấy, không gắn dự án) thì giao diện không hiện |
| `POST` | `/work-items/import/parse` | `ctImportParse` | `rpc.Login` | estimates | Đọc file nhập công tác -> `{rows, loi}` (M5.1) |
| `POST` | `/work-items/export` | `ctExportXlsx` | `rpc.Login` | estimates | Tải Excel thư viện công tác ở Danh sách sản phẩm (Phần thô): đủ cột như bảng, cột giá theo quyền, nhập lại được qua `/work-items/import/parse` -> file `.xlsx` (xem mục dưới) |
| `POST` | `/products/:key/private-copy` | `copySharedProduct` | `rpc.Login` | materials | Tạo bản sao riêng từ sản phẩm kho chung Dezon (M10.1) |
| `GET` | `/product-reviews` | `spReviewList` | `rpc.Admin` | materials | Danh sách duyệt sản phẩm ở Cài đặt > QS PRO > Yêu cầu (migration 0100, `service_product_reviews.go`; super xem công ty khác bằng `x-view-company`) -> `{items: [{id, ma, ten, thuongHieu, ncc, hangMuc, anh, nguoiTao, ngayTao, trangThai: "cho" \| "tuChoi" \| "daDuyet", lyDo, nguoiDuyet, ngayDuyet, daLenDezon: bool}], duyet: bool}`: sản phẩm Chưa duyệt (`da_duyet` false; `cho` / `tuChoi` theo dòng `duyet_dezon`) + tối đa 50 sản phẩm duyệt gần nhất, tổng tối đa 300 dòng, không trả giá; `duyet` = người gọi được duyệt ở công ty này (`SpApprovalRights`: công ty KHÔNG phải công ty chính thì chỉ super) |
| `POST` | `/product-reviews/reject` | `spReviewReject` | `rpc.Admin` | materials | Từ chối sản phẩm chờ duyệt `{ids: [id], note}` -> `{n}` (số sản phẩm bị từ chối). Cùng quyền với duyệt (`SpApprovalRights`); sản phẩm giữ Chưa duyệt, dòng `duyet_dezon` = `rejected` + lý do, báo người tạo (thông báo `sp_tu_choi`). Lỗi: không có quyền 403 `Tài khoản không có quyền duyệt sản phẩm`; thiếu lý do 400 `Nhập lý do từ chối.`; không chọn 400 `Chưa chọn sản phẩm.`; quá 300 400 `Tối đa 300 sản phẩm mỗi lần.`; không còn sản phẩm chờ duyệt 400 `Không có sản phẩm chờ duyệt nào trong danh sách đã chọn.`. Duyệt vẫn qua `POST /product-approvals` (`setSpDuyet`, client gửi kèm `x-view-company`): công ty không phải công ty chính + `approve` = CHÉP sản phẩm sang công ty chính (kho Dezon, bản gốc giữ nguyên, `duyet_dezon` = `approved`, `ma_dezon` = id bản chép, lần duyệt sau cập nhật đúng bản chép); bỏ duyệt = gỡ bản chép khỏi kho Dezon. Công ty con sửa sản phẩm đã duyệt / bị từ chối -> về Chờ duyệt |
| `GET` | `/supplier-reviews` | `listSupplierReviews` | `rpc.Login` | projects | Trạng thái duyệt nhà cung cấp lên kho Dezon của công ty hiện hành (migration 0100, `supplier_reviews.go`; super xem công ty khác bằng `x-view-company`) -> `{items: [{ten, trangThai, lyDo, nguoiGui, ngayGui, nguoiDuyet, ngayDuyet, daLenDezon}], duyet: bool}`; `duyet` = người gọi là super. Nhà cung cấp chờ duyệt vẫn hiện trong công ty tạo, gắn nhãn Chờ duyệt / Từ chối (kèm lý do); duyệt xong nhãn mất. Tạo nhà cung cấp ở công ty không phải công ty chính báo mọi super (thông báo `ncc_cho_duyet`) |
| `POST` | `/supplier-reviews/resolve` | `resolveSupplierReview` | `rpc.Super` | projects | Duyệt / từ chối nhà cung cấp `{ten, approve: bool, note}` của công ty hiện hành (`x-view-company`). Duyệt = chép mục `nccInfo[ten]` + `nccLogo[ten]` sang cài đặt công ty (`company_settings`) của công ty chính (kho Dezon), `duyet_dezon` = `approved`, `ma_dezon` = tên ở công ty chính; báo người gửi (`ncc_duyet`). Từ chối: `note` bắt buộc (tối đa 500 ký tự), báo người gửi (`ncc_tu_choi`). Lỗi: không phải super 403 `Chỉ Dezon Pro được duyệt nhà cung cấp lên kho Dezon`; 400 `Chọn công ty cần duyệt`, `Thiếu tên nhà cung cấp`, `Nhập lý do từ chối`, `Lý do tối đa 500 ký tự`, `Nhà cung cấp của công ty chính không cần duyệt`, `Nhà cung cấp không còn trong công ty, không duyệt được`; 404 `Không tìm thấy yêu cầu duyệt nhà cung cấp`; 409 `Yêu cầu đã được xử lý`; chưa có công ty chính `Chưa có công ty chính (kho Dezon)`; chưa migrate 0100 `Chưa có bảng duyệt kho Dezon (migration 0100_dezon_reviews). ...` |
| `POST` | `/projects/:id/list-request` | `requestListProject` | `rpc.Login` | projects | Gửi duyệt dự án của công ty lên Danh sách dự án (N63, migration 0103, `project_reviews.go`; không tự gửi) -> `{trangThai: "cho"}`, báo mọi super (thông báo `da_cho_duyet`, `refId` = mã dự án). Gửi lại được sau khi bị từ chối. Quyền: sửa thuộc tính dự án (như `PATCH /projects/:id`). Lỗi: 400 `Chọn công ty của dự án`, `Thiếu mã dự án`, `Dự án của công ty chính không cần duyệt`; 404 `Không tìm thấy dự án` (không thuộc công ty của phiên, hoặc tài khoản bị giới hạn không được thấy); 409 `Dự án đang chờ duyệt`, `Dự án đã được duyệt`; chưa migrate 0103 báo lỗi thiếu migration |
| `DELETE` | `/projects/:id/list-request` | `cancelListProject` | `rpc.Login` | projects | Rút yêu cầu đang chờ / bỏ kết quả từ chối / gỡ dự án đã duyệt của mình khỏi Danh sách dự án -> `{trangThai: ""}` (chưa gửi cũng trả vậy); dự án vẫn nguyên ở Bảng điều khiển. `?trangThai=cho\|tuChoi\|daDuyet` (tuỳ chọn) = trạng thái người bấm đang thấy, đã đổi thì 409. Quyền và lỗi 400 / 404 như trên |
| `GET` | `/project-reviews` | `listProjectReviews` | `rpc.Admin` | projects | Dự án đã gửi duyệt của công ty của phiên (super xem công ty khác bằng `x-view-company`) -> `{items: [{maDA, ten, khuVuc, nSP, trangThai: "cho" \| "tuChoi" \| "daDuyet", lyDo, nguoiGui, ngayGui, nguoiDuyet, ngayDuyet}], duyet: bool}`, chờ duyệt trước; `ten`, `khuVuc`, `nSP` (số dòng bóc tách) đọc từ dự án đang có, dự án đã xoá thì bỏ; `duyet` = người gọi là super |
| `POST` | `/project-reviews/resolve` | `resolveProjectReview` | `rpc.Super` | projects | Duyệt / từ chối / gỡ dự án `{maDA, approve: bool, note}` của công ty của phiên (`x-view-company`) -> `{maDA, ten, trangThai}`. `approve: true` chỉ từ chờ duyệt; `approve: false` từ chờ duyệt (từ chối) hoặc đã duyệt (gỡ khỏi danh sách), `note` bắt buộc, tối đa 500 ký tự. Báo người gửi (`da_duyet` / `da_tu_choi`, `refId` = mã dự án). Lỗi: 403 `Chỉ Dezon Pro được duyệt dự án lên Danh sách dự án`; 400 như trên, `Nhập lý do từ chối`, `Lý do tối đa 500 ký tự`; 404 `Không tìm thấy dự án`, `Không tìm thấy yêu cầu duyệt dự án`; 409 `Yêu cầu đã được xử lý`. Kết quả với các API đọc: mục "Dự án chung" dưới bảng |
| `POST` | `/projects/:id/enroll-requests` | `takeoffEnrollRequest` | `rpc.Login` | takeoff | Nhà cung cấp ghi danh 1 sản phẩm vào dự án Dezon được chia sẻ / dự án chung đã duyệt của công ty khác (N67, migration 0108, `service_enroll_requests.go`): thân `{product, soLuong}` như `POST /projects/:id/lines` -> `{request}` (phiếu chờ duyệt, chưa thêm dòng), báo mọi super đang hoạt động (thông báo `gd_cho_duyet`, `refId` = id phiếu). Chỉ công ty loại `ncc` (`cong_ty.phan_loai`); dự án của chính công ty vẫn ghi thẳng bằng `POST /projects/:id/lines`. Bản chụp sản phẩm chỉ giữ khoá `AddLine` đọc, tầng = "" (Chưa phân tầng); nhóm số bị ẩn với người gửi lấy theo sản phẩm trong danh mục, không thấy -> 0. `soLuong` <= 0 / bỏ trống = 1. Middleware như thêm dòng (`accMW create` QS). Lỗi: 403 `Chỉ tài khoản nhà cung cấp gửi được yêu cầu ghi danh vào dự án Dezon`; 400 `Dự án này không cần duyệt, ghi danh trực tiếp`, `Thiếu mã sản phẩm`, `Sản phẩm chưa được duyệt — không đưa vào bóc tách được`; 409 `Sản phẩm này đã gửi duyệt ghi danh vào dự án, đang chờ duyệt` (cùng công ty + dự án + mã sản phẩm đang chờ); chưa migrate 0108 báo lỗi thiếu migration |
| `POST` | `/projects/:id/supplier-requests` | `takeoffSupplierRequest` | `rpc.Login` | takeoff | Nhà cung cấp xin thêm 1 nhà cung cấp vào tab Nhà cung cấp của dự án Dezon được chia sẻ / dự án chung của công ty khác (N68, migration 0109, `service_supplier_requests.go`): thân `{ten}` -> `{request}` (phiếu `kind = ncc` chờ duyệt, chưa ghi `nccThem`), báo mọi super đang hoạt động (thông báo `gd_cho_duyet`, `refId` = id phiếu). Chỉ công ty loại `ncc`; dự án của chính công ty vẫn ghi thẳng bằng `POST /projects/:id/data` khoá `nccThem`. Phiếu lưu `productCode` = tên viết thường gọn khoảng trắng (khoá trùng), `productName` = tên theo cách viết trong danh sách, `quantity` = 1. Middleware như ghi danh sản phẩm. Chỉ thêm được nhà cung cấp của chính tài khoản: tên phải thuộc danh sách của `GET /supplier-requests/options` (đúng các thẻ ở tab Nhà cung cấp của người gửi: thương hiệu của sản phẩm thuộc công ty, sản phẩm không có thương hiệu bị bỏ, + thương hiệu của sản phẩm kho Dezon được chỉ định cho tài khoản, trống thì nhà cung cấp; tên nhà phân phối được chỉ định không tự vào danh sách; không có tên công ty) (so sau khi bỏ khoảng trắng hai đầu, gọn khoảng trắng, không phân biệt hoa thường); tên lưu theo cách viết trong danh sách. Lỗi: 403 `Chỉ tài khoản nhà cung cấp gửi được yêu cầu thêm nhà cung cấp vào dự án Dezon`; 400 `Dự án này không cần duyệt, thêm trực tiếp`, `Nhập tên nhà cung cấp`, `Tên nhà cung cấp tối đa 200 ký tự`; 403 `Chỉ thêm được nhà cung cấp của công ty bạn` (tên không thuộc danh sách, kiểm sau các lỗi trên); 409 `Nhà cung cấp đã có trong dự án` (so `nccThem` + `nccDezon` của dự án, không phân biệt hoa thường, gọn khoảng trắng; người xem dự án Dezon không được chia sẻ phần Bóc tách thì không kiểm tên đã có lúc gửi, dự án chung luôn kiểm; lúc duyệt tên đã có trong `nccThem` thì không thêm lần nữa), `Nhà cung cấp này đã gửi duyệt, đang chờ duyệt`; 503 `Chưa nối database` (kho phiếu), `Chưa sẵn sàng thêm nhà cung cấp` (chưa nối `contracts.ProjectSupplierWriter`); chưa migrate 0109 báo lỗi thiếu migration. Duyệt ở `POST /enroll-requests/:rid/resolve` |
| `GET` | `/supplier-requests/options` | `takeoffSupplierOptions` | `rpc.Login` | takeoff | Tên nhà cung cấp mà công ty nhà cung cấp của phiên được xin thêm vào dự án dùng chung (N68, `service_supplier_requests.go`) -> `{"names": [...]}`. Danh sách = đúng các thẻ ở tab Nhà cung cấp của người gọi, gom như `SupplierPage.jsx`; đọc ở `materials` (`contracts.OwnSupplierNamer`, `OwnSupplierNames` trong `materials/own_suppliers.go`), `takeoff` không đọc `OwnNcc` trực tiếp: (a) thương hiệu (`thuong_hieu`) của sản phẩm thuộc công ty của phiên, sản phẩm không có thương hiệu bị bỏ (không lấy cột `nha_cung_cap`) ∪ (b) dòng kho chung của công ty chính (Dezon) được chỉ định cho tài khoản đang đăng nhập (`DezonShare.OwnProductOf(thuong_hieu, nha_cung_cap)`, N65): lấy thương hiệu, trống thì `nha_cung_cap` (như `isOwnRow` của `lib/dezonPlace.js`). Tên nhà phân phối trong `DezonShare.OwnNcc` không tự vào danh sách; dòng kho Dezon không được chỉ định không vào. Không có tên công ty. Bỏ trùng (bỏ khoảng trắng hai đầu, gọn khoảng trắng, không phân biệt hoa thường), giữ cách viết gặp đầu tiên, xếp A-Z. Công ty không phải loại `ncc` -> `{"names": []}`. Middleware như `POST /projects/:id/supplier-requests` |
| `GET` | `/enroll-requests` | `takeoffEnrollRequests` | `rpc.Login` | takeoff | Phiếu ghi danh sản phẩm (N67) và thêm nhà cung cấp (N68), mới nhất trước, tối đa 500. Tham số: `?status=pending` (mặc định) `\| approved \| rejected \| all`; `?kind=sp \| ncc \| all` (mặc định all; giá trị sai coi như mặc định). Trả `{"requests": [...]}`, mỗi phiếu có khoá theo thứ tự `id, companyId, companyName, projectCode, projectName, productCode, productName, brand, quantity, status, requesterName, resolverName, resolutionNote, resolvedAt, createdAt, lineId, costPrice, discountPct, salePrice, kind`. Phiếu `ncc`: `productName` = tên nhà cung cấp, `productCode` = tên viết thường, `brand` = "", `quantity` = 1, giá = 0, `lineId` null; phiếu trước migration 0109 là `sp`. Super không gửi `x-view-company` (không "xem như" công ty nào): phiếu của mọi công ty (đọc không lọc công ty, dù super thuộc công ty Dezon từ migration 0086); super có `x-view-company`: chỉ phiếu của công ty đó; tài khoản khác: phiếu của công ty mình. `companyName` = tên công ty nhà cung cấp, `projectName` đọc ở công ty sở hữu dự án; không đọc được -> "" |
| `POST` | `/enroll-requests/:rid/resolve` | `takeoffEnrollResolve` | `rpc.Super` | takeoff | Super (Super Admin, Dev; Mod không) duyệt / từ chối phiếu `{approve: bool, lyDo}` -> `{request}`. Giành phiếu bằng update có điều kiện `status = pending`, rồi ghi dự án đích dưới ngữ cảnh công ty sở hữu trong cùng transaction; ghi lỗi thì phiếu trở về chờ duyệt. Phiếu `kind = sp` (N67): duyệt = thêm dòng vào bóc tách của dự án đích (`lineId` = id dòng). Phiếu `kind = ncc` (N68): duyệt = thêm `{ten, at}` vào `nccThem` của dự án đích (`contracts.ProjectSupplierWriter`, cài ở projects `project_suppliers.go`; tên đã có trong `nccThem` thì bỏ qua), `lineId` = null, không kiểm duyệt sản phẩm; chưa nối -> 503 `Chưa sẵn sàng thêm nhà cung cấp`. Báo người gửi (`gd_duyet` / `gd_tu_choi` kèm lý do, `refId` = id phiếu). Lỗi: 403 `Chỉ Dezon Pro được duyệt yêu cầu ghi danh sản phẩm vào dự án` (middleware: `Chỉ quản trị hệ thống`); 400 `Nhập lý do từ chối`, `Lý do tối đa 500 ký tự`, `Sản phẩm chưa được duyệt — không đưa vào bóc tách được`; 404 `Không tìm thấy yêu cầu ghi danh`, dự án đích không còn (câu `DA_MAT`); 409 `Yêu cầu đã được xử lý` |
| `GET` | `/project-stats` | `projectStats` | `rpc.Login` | projects | Số liệu của mọi dự án được thấy trong 1 lần gọi (N56, `service_stats.go`; cho Bảng điều khiển, Danh sách dự án) -> `{projects: {"<mã dự án>": {lines, data, anh, nAnh, ncc}}, shared}`. Chỉ có dự án có dữ liệu, khoá rỗng của dự án thì bỏ. `lines` = dòng của `GET /projects/:id/lines` sau khi cắt quyền, chỉ giữ khoá công thức tiền cần (`extra` chỉ còn `vatPct`). `data` (riêng dự án) và `shared` (cài đặt công ty) chỉ gồm `phanTho`, `ptVat`, `bgCfg`, `cpCfg`, `_an`; client ghép `{...shared, ...data}`. `anh` = ảnh bìa, `nAnh` = số ảnh, `ncc` = tên từ `nccDezon` rồi thương hiệu từ `spDezon` (bỏ trùng). Công ty được chia sẻ dự án Dezon (N59): `projects` có thêm mọi dự án Dezon được chia sẻ mà người xem thấy (`service_stats_shared.go`), mỗi dự án đúng bằng bản `?maDA=` của nó (cắt theo phần chia sẻ và quyền người xem); `shared` vẫn của công ty đang xem. Dự án chung của công ty khác (N63) cũng có, đọc gộp theo công ty sở hữu (số truy vấn theo số công ty có dự án chung). Số truy vấn không tăng theo số dự án |
| `POST` | `/projects/import-dezonvn` | `importDezonvn` | `rpc.Admin` | projects | Bắt đầu lượt nhập nền dự án từ website dezon.vn cho công ty đang làm việc, thân `{limit?: số (0 = tất cả), dryRun?: bool}` -> trạng thái lượt nhập; đang chạy -> 409; super chưa chọn công ty (`x-view-company`) -> 400. Phân quyền 3 cấp như tạo dự án: cần quyền Thêm ở QS > Dự án / Bóc tách / Danh sách dự án, thiếu -> 403. Xem mục "Nhập dự án từ dezon.vn" |
| `GET` | `/projects/import-dezonvn` | `importDezonvnStatus` | `rpc.Admin` | projects | Trạng thái lượt nhập gần nhất của công ty (chưa chạy -> số 0, `running: false`); cần quyền Xem ở cùng các tab trên, thiếu -> 403 |
| `POST` | `/projects/dezonvn-logos` | `importDezonvnLogos` | `rpc.Admin` | projects | Lấy logo thương hiệu (shop.dezon.vn, `target: "suppliers"`) hoặc ảnh KTS - studio (dezon.vn, `target: "designers"`) về kho file của mình cho các tên đang có trong QS, chỉ điền chỗ còn trống (đã có ảnh thì giữ nguyên); logo NCC chuẩn hoá khung 16:10 (cắt lề thừa, nền theo màu logo, lưu PNG nét), lần lấy sau thay logo cũ do chính tính năng lưu. Thân `{target}`; thiếu / sai -> 400 "Thiếu hoặc sai loại cần lấy ảnh". Chạy đồng bộ (không job nền), giới hạn tổng khoảng 3 phút -> `{target, total, matched, saved, skipped, failed, errors: [{name, message}]}` (`total` = số tên trong QS, `matched` = số khớp trên dezon.vn, `saved` = ảnh mới lưu, `skipped` = đã có ảnh, `failed` = tải lỗi, `errors` tối đa 30). Phân quyền 3 cấp: cần quyền Sửa ở QS > Dự án / Bóc tách / Danh sách dự án, thiếu -> 403 |
| `POST` | `/projects/excel-parse` | `projectExcelParse` | `rpc.Login` | projects | Nhập hàng loạt dự án từ Excel (phiếu IT #61, `service_import_excel.go`): thân `{base64, ext: xlsx\|csv}`, đọc sheet đầu, dò dòng tiêu đề (trong 15 dòng đầu, phải có cột Tên dự án) và cột theo tiêu đề -> `{headers, mapped: [{col, header, key}], rows: [{dong, ten, diaChi, ...}], skipped}`; KHÔNG ghi gì, giao diện tạo từng dự án qua `POST /projects`. Cần quyền Thêm như tạo dự án, thiếu -> 403 |
| `POST` | `/companies/expiry-reminders` | `nhacGiaHan` | `rpc.Super` | companies | Nhắc gia hạn công ty trong ứng dụng: chạy thử / gửi tay (M17.3) |
| `POST` | `/auth/register` | `dangKyCongTy` | `rpc.Public` | companies | Đăng ký tự phục vụ: tạo công ty chờ duyệt + tài khoản admin (migration 0092, xem mục "Đăng ký công ty") |
| `POST` | `/companies/:id/approve` | `duyetCongTy` | `rpc.Super` | companies | Duyệt đăng ký: mở công ty, người duyệt thành người phụ trách |
| `POST` | `/companies/:id/reject` | `tuChoiCongTy` | `rpc.Super` | companies | Từ chối đăng ký: công ty giữ khoá |
| `GET` | `/supplier-accounts` | `dsTaiKhoanNcc` | `rpc.Super` | companies | Tài khoản nhà cung cấp: mọi công ty loại `ncc`, mới nhất trước (N62, xem mục "Tài khoản nhà cung cấp"); super hoặc Mod (`RequireSuperOrMod`, Mod chỉ thấy công ty được giao) |
| `POST` | `/supplier-accounts` | `taoTaiKhoanNcc` | `rpc.Super` | companies | Tạo nhà cung cấp: công ty loại `ncc` + tài khoản admin trong 1 transaction, kèm nhà cung cấp chỉ định trong kho Dezon (N62) và giới hạn thương hiệu `thuongHieuNcc` (N65) |
| `GET` | `/supplier-accounts/supplier-options` | `dsNccChiDinh` | `rpc.Super` | companies | Nhà cung cấp ghi trên sản phẩm kho Dezon để chỉ định cho tài khoản nhà cung cấp (N62), kèm số sản phẩm theo từng thương hiệu `thuongHieuSp` (N65); super hoặc Mod (`RequireSuperOrMod`) |
| `PUT` | `/supplier-accounts/:id/accounts/:userId/suppliers` | `datNccChiDinh` | `rpc.Super` | companies | Thay danh sách nhà cung cấp trong kho Dezon (kèm giới hạn thương hiệu `thuongHieuNcc`, N65) chỉ định cho MỘT tài khoản của công ty nhà cung cấp (N62, `:id` = công ty); super hoặc Mod (`RequireSuperOrMod`, Mod chỉ công ty được giao) |
| `GET` | `/lark-channels` | `larkChannels` | `rpc.Super` | larkreport | Kênh thông báo Lark theo lịch của 1 công ty (N26, bảng `lark_report_channels`, migration 0059), `?companyId=<uuid>` bắt buộc (thiếu / sai -> 400) -> `{channels: [kênh `{id, companyId, name, webhookMasked, contents, schedule: [{dow, time}], active, lastSentAt, lastStatus, lastError, nextRunAt, createdAt, updatedAt}` (KHÔNG bao giờ trả Webhook URL thật; `nextRunAt` = buổi tới theo giờ VN, null khi kênh tắt)]}` |
| `POST` | `/lark-channels` | `larkCreateChannel` | `rpc.Super` | larkreport | Thêm kênh: `{companyId, name (<= 80 ký tự), webhookUrl, contents: [khoá], schedule: [{dow: 1 (Thứ 2) .. 7 (Chủ nhật), time: "HH:MM"}], active?: bool (mặc định true)}` -> kênh. `webhookUrl` chỉ nhận `https://open.larksuite.com/open-apis/bot/v2/hook/<mã>` hoặc `https://open.feishu.cn/...` (không cổng / query); `contents` >= 1 khoá trong `du_an_moi`, `du_an_cap_nhat`, `sp_moi`, `sp_cap_nhat`, `ncc_moi`, `bao_gia_tuan`, `sp_ghi_danh`; `schedule` 1-14 buổi. Sai -> 400, công ty không có -> 404 |
| `PATCH` | `/lark-channels/:id` | `larkUpdateChannel` | `rpc.Super` | larkreport | Sửa kênh, chỉ khoá gửi lên (kiểm như POST); `webhookUrl` bỏ trống / `""` = giữ nguyên -> kênh. Không có -> 404 "Không tìm thấy kênh Lark" |
| `DELETE` | `/lark-channels/:id` | `larkDeleteChannel` | `rpc.Super` | larkreport | Xoá kênh -> `{ok: true}` |
| `POST` | `/lark-channels/:id/preview` | `larkPreviewChannel` | `rpc.Super` | larkreport | Chạy thử, KHÔNG gửi: thẻ của khoảng từ lần gửi thành công trước (chưa gửi = lúc tạo kênh; tối đa 7 ngày) tới bây giờ -> `{from, to, counts: {khoá: số}, text, card}`. Body tuỳ chọn `{from, to}` (ISO 8601, vd `2026-12-01T08:00:00+07:00`): khoảng tự chọn thay cho khoảng theo lần gửi trước, mọi mục (kể cả `bao_gia_tuan`) dùng đúng `[from, to)`; `to` bỏ trống = bây giờ; `from` rỗng / không có = như cũ. Sai định dạng -> 400 "Thời điểm không hợp lệ"; `from >= to` -> 400 "Thời điểm bắt đầu phải trước thời điểm kết thúc"; `to` sau hiện tại quá 1 phút -> 400 "Thời điểm kết thúc không được sau hiện tại"; dài quá 31 ngày -> 400 "Khoảng thời gian tối đa 31 ngày" |
| `POST` | `/lark-channels/:id/send` | `larkSendChannel` | `rpc.Super` | larkreport | Gửi ngay 1 thẻ (kể cả kênh đang tắt), khoảng như preview -> `{ok, sentAt, error}`; gửi lỗi vẫn trả 200 với `ok: false`, ghi `lastStatus` / `lastError`; thành công thì `lastSentAt` = cuối khoảng. Job nền (REPORT_JOB) mỗi phút gửi các buổi tới hạn theo lịch (giờ VN), giành buổi bằng `last_slot` nên không gửi trùng. POST tới webhook: hết 10 giây, không theo chuyển hướng, Lark trả `code != 0` -> lỗi kèm `msg`. Body tuỳ chọn `{from, to}` như preview: gửi riêng lần đó theo khoảng tự chọn, KHÔNG ghi `lastSentAt` / `lastStatus` / `lastError` của kênh, `sentAt` = `to` |
| `GET` | `/lark-reports/items` | `larkReportItems` | `rpc.Login` | larkreport | Nút "Xem tất cả" trên thẻ Lark: toàn bộ dòng (tối đa 2000, mới nhất trước) của 1 mục trong khoảng, công ty đang xem. Query `key` (khoá nội dung), `from`, `to` (giây Unix, tối đa 31 ngày). Cần quyền xem tab: dự án -> Dự án, sản phẩm / nhà cung ứng -> Danh sách sản phẩm, báo giá -> Xuất báo giá, `sp_ghi_danh` -> Bóc tách (bỏ dòng thuộc hạng mục bị ẩn). Quyền theo người tạo (`qs/sanpham`): mã SP / thương hiệu của sản phẩm do chủ bị bỏ Xem -> chuỗi rỗng, giữ dòng (`title` đang là mã SP, `extra` / `title` là thương hiệu; `link` bỏ tham số `sp`, giữ `spid`; link nhà cung ứng bỏ hẳn); nhà cung ứng mới chỉ ẩn khi mọi sản phẩm của thương hiệu đều do chủ bị bỏ; dòng ghi danh lấy chủ theo sản phẩm nguồn. Quyền mục nhỏ của tab (`ItemDenied`): bỏ Xem `ma_sp` / `thuong_hieu` ở tab Danh sách sản phẩm (dòng ghi danh xét thêm `maSP` / `thuongHieu` của tab Bóc tách) -> cắt như trên cho mọi dòng của mục (nhà cung ứng mới: `title`, `link` rỗng, giữ dòng). Dự án cập nhật: nhãn "Bóc tách: thêm N dòng" không đếm dòng thuộc hạng mục bị ẩn ở Bóc tách, dự án chỉ có dòng bị ẩn thì bỏ (giảm `count`), `at` / `link` theo thay đổi còn thấy. Thẻ gửi Lark theo lịch không đổi. `link` (cũng là cột Link của thẻ, `<APP_URL>/qs?<link>`): dự án `da=<mã>&tab=duan`, báo giá `da=<mã>&tab=export&ver=<số phiên bản mới nhất trong khoảng>`, sản phẩm (mới, cập nhật, ghi danh) `sp=<mã SP>&spid=<id sản phẩm>` (mã có thể trùng giữa các sản phẩm, mở theo id; mã trống chỉ còn `spid`), nhà cung ứng `ncc=<tên>`. Mọi mục chỉ tính đối tượng còn trong công ty lúc đọc: sản phẩm / dự án đã xoá không có dòng; dòng ghi danh phải khớp được sản phẩm còn trong công ty hoặc kho chung Dezon công ty được dùng (bỏ bản kho chung bị sản phẩm riêng đè, như danh mục ở Bóc tách): dòng có `extra.spId` chỉ khớp đúng id đó (id bản kho chung bị đè -> bản riêng đè nó; id đã xoá -> không tính, không khớp lại theo mã); dòng không `spId` theo mã, dòng không mã theo tên (trùng mã chọn sản phẩm khớp tên > thương hiệu > nhà cung cấp > kích thước); dòng tự nhập (`tu_nhap`) không tính. `title` / thương hiệu dòng ghi danh lấy theo sản phẩm khớp được (trùng hộp "Thông tin sản phẩm" mà link mở). Mục cập nhật (`du_an_cap_nhat`, `sp_cap_nhat`): `link` thêm khoảng của báo cáo `cf=<from>&ct=<to>` (giây Unix, `ct` làm tròn lên; tham số sắp theo tên, vd `cf=..&ct=..&da=<mã>&tab=duan`, `cf=..&ct=..&sp=<mã>&spid=<id>`) để giao diện hiện hộp "Nội dung cập nhật"; khoá `changes` (mảng chuỗi, khoá cuối của dòng, chỉ có khi khác rỗng) = các phần đã đổi trong khoảng, tối đa 6 nhãn (dư -> nhãn cuối "+k mục khác"), chỉ tên phần / tên trường, không có giá trị: dự án theo thứ tự "Thông tin dự án" (có lịch sử dự án thì "Thông tin dự án: <tên trường>, <tên trường>"; lịch sử trong khoảng vẫn tính khi dự án được sửa tiếp sau `to`), nhãn dữ liệu dự án (`du_an_data.khoa`, sắp theo chữ, "Dữ liệu khác" cuối; khoá chỉ là cách hiện bảng như `btFmt` không tính, dự án chỉ có thay đổi đó không là cập nhật), "Bóc tách: thêm N dòng", "Thêm bản nháp" (dữ liệu / dòng ghi trong 1 phút sau lúc tạo bản nháp mới = chép khi tạo, gộp vào "Thêm bản nháp"); `link` dự án mở bản nháp có thay đổi mới nhất trong nhóm; sản phẩm = tên trường lịch sử (`db_san_pham_history.field` trong khoảng, bỏ "TẠO SẢN PHẨM", "XOÁ SẢN PHẨM" (sản phẩm khác cùng mã), không lặp, viết thường hoa chữ đầu; lịch sử chỉ lưu mã nên các sản phẩm trùng mã dùng chung), không có lịch sử -> "Sửa sản phẩm". Thẻ Lark của 2 mục này có thêm cột "Nội dung cập nhật" (nhãn nối ", "). Dòng ghi danh (`sp_ghi_danh`): cột Dự án = tên bản nháp có dòng (mới nhất), khoá `projectLink` (khoá cuối, chỉ khi có) = `da=<mã bản nháp>&tab=duan`; thẻ Lark: cột Dự án là link mở dự án đó. -> `{key, label, from, to, cols, count, items: [{title, extra, who, at, link[, changes][, projectLink]}]}`. Sai khoá / khoảng, super chưa chọn công ty -> 400; không quyền -> 403 |
| `GET` | `/lark-reports/changes` | `larkReportChanges` | `rpc.Login` | larkreport | Nút "Mở" của mục cập nhật trên thẻ Lark / "Xem tất cả" (link mang `cf`, `ct`): nội dung cập nhật của 1 đối tượng trong khoảng, công ty đang xem. Query `da` (mã dự án) HOẶC `spid` (id sản phẩm), `from`, `to` (giây Unix; `to` trống = bây giờ, `from` trống = 7 ngày trước `to`, tối đa 31 ngày). Dự án cần quyền xem tab Dự án, sản phẩm cần tab Danh sách sản phẩm (như `/lark-reports/items`: `Can` rồi `LegacyAny`). Dự án (gộp các bản nháp cùng tên): "Tạo dự án" / "Thêm bản nháp" (`ngay_tao`), từng trường thông tin đã sửa theo lịch sử dự án (`what` = tên trường, `detail` = "<cũ> → <mới>"), "Thông tin dự án" (`cap_nhat`, `who` = người sửa; chỉ khi bản nháp không có dòng lịch sử nào trong khoảng), mỗi khoá `du_an_data` ghi trong khoảng (`what` = nhãn khoá; bỏ `btFmt` = chỉ cách hiện bảng), dòng bóc tách thêm gộp theo ngày (giờ VN) + hạng mục (`what` "Bóc tách", `detail` "Thêm N dòng ở <tên hạng mục>", tên theo mục tờ bìa, mã sâu hơn ghi "<tên mục cha> (<mã>)", hạng mục tự tạo giữ nguyên; bỏ hạng mục bị ẩn ở Bóc tách); nhiều bản nháp thì `detail` ghi tên bản nháp; thông tin / dữ liệu / dòng bóc tách ghi trong 1 phút quanh lúc tạo dự án / bản nháp (trong khoảng) = chép khi tạo, không liệt kê (cùng luật với nhãn `changes` của `/lark-reports/items` và thẻ). Sản phẩm (của công ty hoặc kho chung Dezon công ty được dùng): từng dòng lịch sử theo MÃ (`db_san_pham_history`, các sản phẩm trùng mã dùng chung lịch sử), `what` = tên trường, `detail` = "<cũ> → <mới>" (ảnh: "N ảnh → M ảnh"; tài liệu: tên file, link ngoài: "Đã đổi link"; chữ dài quá 160 ký tự cắt "…"), `who` = họ tên (không có thì tên đăng nhập); bỏ dòng "XOÁ SẢN PHẨM" (sản phẩm khác cùng mã bị xoá; vẫn dùng để xét quyền). Sản phẩm kho chung theo mức thương hiệu Dezon: mức `hidden` -> 404; có sản phẩm khác cùng mã ở mức thấp hơn thì lịch sử theo mức thấp nhất (`hidden` -> `changes: []`, `view` -> ẩn chi tiết giá); tài khoản được chỉ định nhà cung cấp trong kho Dezon (`ownNcc`) mà lịch sử của mã có dòng xoá sản phẩm / đổi mã (mọi thời điểm) -> `changes: []`. Chi tiết bị ẩn với người xem -> `detail: ""` + `hidden: true` (không bao giờ trả số đang ẩn): nhóm số nhạy cảm `von` / `giaNCC`, mục bị bỏ Xem ở tab Danh sách sản phẩm, quyền theo người tạo / giới hạn NCC (chủ = mọi sản phẩm mang mã, như lịch sử ở Danh sách sản phẩm; không chắc chủ -> ẩn ba giá); ẩn một giá là ẩn cả ba (giá bán lẻ, %CK, giá đại lý); trường lạ có vẻ là giá bị ẩn khi có giá bị ẩn; mã SP bị ẩn thì `title` (đang là mã) rỗng. -> `{kind: "project"\|"product", title, from, to, changes: [{at, who, what, detail, hidden?}]}` (`from`, `to`, `at` dạng ISO), mới nhất trước, tối đa 200 dòng. Thiếu / thừa đối tượng, sai khoảng, super chưa chọn công ty -> 400; không quyền tab -> 403; dự án / sản phẩm không thuộc công ty -> 404 |
| `GET` | `/product-templates/dien-lanh` | `mauNhapDienLanh` | `rpc.Public` | categories | File mẫu nhập hàng loạt ngành Điện lạnh (`?hm=` hạng mục); bảng route gốc `/mau-nhap-*.xlsx` (`RootRoutes`) đóng băng nên ngành mới đi dưới `/api/v1` |
| `GET` | `/product-templates/gach` | `mauNhapGach` | `rpc.Public` | categories | File mẫu nhập hàng loạt ngành Gạch ốp lát (`?hm=` hạng mục) |
| `GET` | `/product-templates/son-nuoc-test` | `mauNhapSonNuocTest` | `rpc.Public` | categories | File mẫu nhập hàng loạt ngành Sơn nước (3.2.2, mã nội bộ `son2`, trước gọi "Sơn nước test"; `son2-spec.js`; `?hm=` hạng mục, trống = mọi hạng mục) -> `Mau-nhap-son-nuoc-DezonQS.xlsx` (có hạng mục: `Mau-nhap-<hạng mục>-DezonQS.xlsx`, tên bỏ dấu); đường dẫn đã công bố nên giữ `-test` |
| `GET` | `/product-templates/cb-tu-dien` | `mauNhapCbTuDien` | `rpc.Public` | categories | File mẫu nhập hàng loạt ngành giao diện "CB - tủ điện" (đề mục 3.2.6.3): chỉ các hạng mục CB của `ct-spec.js` (`loai` `cb` / `td`: Thiết bị đóng cắt, Tủ điện / Vỏ tủ điện), lưu là ngành `ct`. `?hm=` 1 hạng mục CB, trống / hạng mục khác = cả hai -> `Mau-nhap-cb-tu-dien-DezonQS.xlsx`. File mẫu ct (`/mau-nhap-cong-tac-o-cam.xlsx`) không chọn hạng mục thì không gồm 2 hạng mục này; `?hm=` là hạng mục CB thì trả nội dung như route này |
| `GET` | `/product-templates/cua` | `mauNhapCua` | `rpc.Public` | categories | File mẫu nhập hàng loạt ngành Cửa nội thất (đề mục 3.2.8.2, `cua-spec.js`): mỗi hạng mục 1 sheet ("Cửa nội thất", "Phụ kiện cửa") + sheet "Hướng dẫn"; `?hm=` 1 hạng mục thì chỉ sheet đó, trống / hạng mục lạ = cả hai -> `Mau-nhap-cua-noi-that-DezonQS.xlsx`. Nhập file (`importParse` ngành `cua`) nhận cả tiêu đề của file mẫu An Cường ("Mã SKU", "Chất liệu cốt cánh (Biến thể 1)"... qua `ALIAS` của spec); `BẢO HÀNH (năm)` trống thì lấy từ `THỜI GIAN BẢO HÀNH` ("12 tháng" = 1) |
| `GET` | `/system-defaults` | `getSystemDefaults` | `rpc.Login` | settings | Cài đặt mặc định toàn hệ thống `{appearance, general, display, updatedAt, updatedBy}` (mục chưa lưu = null; chưa migrate 0047 -> toàn null, ghi log); thêm khoá cuối `newCompany` khi đã lưu gói công ty mới, `companyTypes` khi đã lưu hạng mục công ty (dạng ở dòng PUT dưới); không phải super thì `newCompany` bỏ khoá `chiaSe` (gốc và từng `theoLoai[loai]`: có mã dự án, tên thương hiệu của công ty chính) |
| `PUT` | `/system-defaults/:section` | `saveSystemDefault` | `rpc.Super` | settings | Lưu mặc định 1 mục (`appearance` / `general` / `display` / `newCompany` / `companyTypes`), thân `{value: object \| null}` (null / thiếu = xoá, tối đa 64 KB) -> `{ok}`; bảng `system_settings` (migration 0047, không theo công ty). `newCompany` (Quản trị Dezon Pro, gói công ty mới): `{tinhNang: [khoá tính năng], gioiHanUser: n, theoLoai?: {<hạng mục phanLoai>: {tinhNang, gioiHanUser, quyen?: <trần quyền của loại, cùng dạng PUT /companies/:id/access>, dungSpDezon?: bool, chiaSe?: <cùng dạng thân PUT /companies/:id/dezon-share>}}, dungSpDezon?, chiaSe?}`; `theoLoai[loai].quyen` thiếu thì không đặt trần (quyền theo gói tính năng), có thì `tinh_nang` của công ty tự đăng ký suy từ trần này (bỏ qua `tinhNang` của loại; giao diện không còn đặt `tinhNang` theo loại từ 2026-12-21); `dungSpDezon` (dùng kho SP Dezon) / `chiaSe` (chia sẻ dữ liệu Dezon) đọc từng khoá, `theoLoai[loai]` trước rồi gốc, thiếu / null = chưa đặt (không dùng kho chung, không đặt chia sẻ). Lưu `newCompany` kiểm 2 khoá này ở gốc và mọi `theoLoai[loai]`: 400 `Dùng kho SP Dezon[ của hạng mục <loai>] phải là true hoặc false`, `Chia sẻ Dezon[ của hạng mục <loai>] phải là object`, `Chia sẻ Dezon[ của hạng mục <loai>]: <câu lỗi hình dạng của PUT dezon-share>` (access kiểm qua `contracts.DezonShareChecker`, không đọc database: mã dự án chỉ lọc khi áp); khoá `quyen` ở gốc (trần quyền chung) đã bỏ, còn trong dữ liệu cũ cũng không có tác dụng. Chỉ áp cho công ty tạo / đăng ký sau khi lưu, công ty đang có không đổi; riêng `chiaSe` còn là TRẦN áp ngay cho mọi công ty thuộc loại, kể cả công ty đang có (xem `GET /companies/:id/dezon-share`). `companyTypes` (hạng mục / loại công ty, `settings/service_companytypes.go`): `{them: [{key, ten, nhom}], sua?: {<khoá loại có sẵn>: {ten, nhom}}}`; `them` = loại super tự thêm (`key` chữ thường không dấu, số, gạch ngang, tối đa 40 ký tự, không trùng khoá có sẵn; tối đa 50 mục); `sua` = đổi tên / đổi nhóm loại có sẵn (`contracts.BuiltinCompanyTypes`), khoá giữ nguyên nên công ty, vai trò, gói `newCompany.theoLoai` đang trỏ khoá vẫn đúng; loại tự thêm sửa thẳng trong `them`. `ten` 1-60 ký tự (gộp khoảng trắng), `nhom` = `to-chuc` \| `ca-nhan` \| `end-user`. Thiếu / null / rỗng `sua` hợp lệ; mục `sua` trùng đúng tên + nhóm mặc định bị bỏ khi lưu; lưu chuẩn hoá thành `{them, sua}` (`sua` theo thứ tự loại có sẵn). Tên hiệu lực (loại có sẵn sau khi đổi + loại tự thêm) không trùng nhau, không phân biệt hoa thường. Lỗi 400: sai dạng `them` `Hạng mục công ty phải có dạng {"them": [...]}` (nguyên câu ở `msgCtShape`), quá 50 `Quá nhiều hạng mục tự thêm (tối đa 50)`, khoá sai `Khoá hạng mục chỉ gồm chữ thường không dấu, số và dấu gạch ngang (tối đa 40 ký tự): <khoá>`, tên `Tên hạng mục phải có từ 1 đến 60 ký tự`, nhóm `Nhóm hạng mục không hợp lệ: <nhóm>`, trùng khoá / tên `Hạng mục bị trùng: <tên>`; `sua` (hoặc 1 mục của nó) không phải object `Phần sửa hạng mục có sẵn phải có dạng {"sua": {"<khoá hạng mục có sẵn>": {"ten": "...", "nhom": "to-chuc" \| "ca-nhan" \| "end-user"}}}`, khoá `sua` không phải loại có sẵn (kể cả loại tự thêm) `Chỉ đổi tên / nhóm được hạng mục có sẵn, không có hạng mục có sẵn: <khoá>` |
| `GET` | `/company-types` | `settingsCompanyTypes` | `rpc.Public` | settings | Hạng mục công ty cho trang Đăng ký / Quản trị Dezon Pro: `{groups: [{key, ten, items: [{key, ten, custom}]}], them: [{key, ten, nhom}], sua: {<khoá>: {ten, nhom}}}`; `groups` theo thứ tự `contracts.CompanyTypeGroups`, mỗi nhóm: loại có sẵn (tên / nhóm hiệu lực sau `sua`; đổi nhóm thì nằm ở nhóm mới, vẫn `custom: false`) rồi loại tự thêm (`custom: true`); `them` / `sua` = mục `companyTypes` đang lưu (`sua` = `{}` khi không có). Dữ liệu lưu hỏng / chưa có bảng -> chỉ loại có sẵn mặc định |
| `GET` | `/sales/leads` | `kdListLeads` | `rpc.Login` | sales | Danh sách khách hàng Kinh doanh, kèm `quote` = tổng báo giá QS nếu đã gắn dự án |
| `GET` | `/sales/staff` | `kdListStaff` | `rpc.Login` | sales | Tài khoản đang hoạt động của công ty để giao phụ trách (`{staff: [{username, name, department, role, sales}]}`); người được giao lưu kèm `username` trong `assignees` |
| `POST` | `/sales/leads` | `kdCreateLead` | `rpc.Login` | sales | Thêm khách hàng (`createdAt` / `wonAt` yyyy-mm-dd tuỳ chọn, chỉ khi tạo: nạp dữ liệu mẫu) |
| `PATCH` | `/sales/leads/:id` | `kdUpdateLead` | `rpc.Login` | sales | Sửa 1 phần (kéo-thả giai đoạn, bảng con, người phụ trách, form); thông tin đăng trên Vua Thầu (migration 0062, đều tuỳ chọn): `bidTitle`, `bidProvince`, `bidWard`, `bidDescription`, `bidResult`, `bidOpenDate` / `bidDeadline` / `bidStartDate` / `bidFinishDate` (yyyy-mm-dd, `""` = bỏ; ngày sai -> 400) |
| `DELETE` | `/sales/leads/:id` | `kdDeleteLead` | `rpc.Login` | sales | Xoá khách hàng + lịch sử chăm sóc + hội thoại đã ghi (file ghi âm trong kho xoá sau khi commit) |
| `GET` | `/sales/leads/:id/activities` | `kdListActivities` | `rpc.Login` | sales | Lịch sử chăm sóc |
| `POST` | `/sales/leads/:id/activities` | `kdAddActivity` | `rpc.Login` | sales | Ghi 1 lần chăm sóc |
| `DELETE` | `/sales/leads/:id/activities/:actId` | `kdDeleteActivity` | `rpc.Login` | sales | Xoá 1 lần chăm sóc (quyền Xoá ở tab ghi khách; log hệ thống không xoá được; hội thoại ghi lại gắn kèm giữ nguyên) |
| `GET` | `/sales/leads/:id/score` | `kdGetScore` | `rpc.Login` | sales | Chỉ số chính 6 tiêu chí × 4 câu (`{checks, criteria, critScore, dealScore, locks, prevWeek, updatedAt, updatedBy}`) |
| `PUT` | `/sales/leads/:id/score` | `kdSaveScore` | `rpc.Login` | sales | Lưu `checks` (mỗi câu chỉ nhận `true` / `false`) + thêm 1 điểm lịch sử khi điểm deal đổi (`prevWeek` = điểm mới nhất tại / trước 7 ngày trước) |
| `GET` | `/sales/leads/:id/appointments` | `kdListAppointments` | `rpc.Login` | sales | Lịch hẹn (`{appointments: [...]}`) |
| `POST` | `/sales/leads/:id/appointments` | `kdAddAppointment` | `rpc.Login` | sales | Thêm lịch hẹn (`date`, `title` bắt buộc) |
| `PATCH` | `/sales/appointments/:apptId` | `kdUpdateAppointment` | `rpc.Login` | sales | Sửa 1 phần lịch hẹn |
| `DELETE` | `/sales/appointments/:apptId` | `kdDeleteAppointment` | `rpc.Login` | sales | Xoá lịch hẹn |
| `GET` | `/sales/leads/:id/tasks` | `kdListTasks` | `rpc.Login` | sales | Task của khách (`{tasks: [...]}`) |
| `POST` | `/sales/leads/:id/tasks` | `kdAddTask` | `rpc.Login` | sales | Thêm task (`title` bắt buộc; `source` `ai` = từ gợi ý AI) |
| `PATCH` | `/sales/tasks/:taskId` | `kdUpdateTask` | `rpc.Login` | sales | Sửa 1 phần task (`done` ghi kèm `doneAt`) |
| `DELETE` | `/sales/tasks/:taskId` | `kdDeleteTask` | `rpc.Login` | sales | Xoá task |
| `GET` | `/sales/leads/:id/insights` | `kdGetInsights` | `rpc.Login` | sales | Bản phân tích mới nhất (`{insight: ...\|null}`) |
| `POST` | `/sales/leads/:id/insights/generate` | `kdGenerateInsights` | `rpc.Login` | sales | Lập phân tích bằng Gemini (`GEMINI_API_KEY`); không có khoá / lỗi -> theo quy tắc (`engine: rules`, `warning`); lập lại trong 45 giây -> trả bản vừa lập, giữ 20 bản mới nhất / khách |
| `PATCH` | `/sales/leads/:id/insights` | `kdUpdateInsight` | `rpc.Login` | sales | Sửa tay bản phân tích mới nhất (`{content: {actions, strategy, ideas, roadmap}, generatedAt?}`): chuẩn hoá như kết quả Gemini, phần thiếu giữ nguyên, mảng rỗng = xoá hết; ghi đè đúng dòng đó kèm `editedBy` / `editedAt`; chưa có bản -> 404, `generatedAt` lệch bản mới nhất -> 409, thiếu hành động chính -> 400 |
| `POST` | `/sales/leads/:id/insights/chat` | `kdInsightChat` | `rpc.Login` | sales | Hỏi AI về khách / bản phân tích hoặc nhờ sửa 1 phần, không lưu gì: `{messages: [{role: user\|ai, text}], generatedAt?}` (giữ 20 tin gần nhất, mỗi tin 2000 ký tự; rỗng / tin cuối không phải `user` -> 400 "Thiếu câu hỏi") -> `{reply, proposal, engine: "gemini", model}`; `proposal` = `null` hoặc `{section: actions\|strategy\|ideas\|roadmap, summary, content: {actions, strategy, ideas, roadmap}, generatedAt, editedAt}` dựa trên bản phân tích mới nhất (`generatedAt` / `editedAt` của bản đó, `editedAt` null nếu chưa sửa tay; phần khác giữ nguyên; mảng AI trả sai dạng -> `proposal` null, không thành xoá hết; áp dụng bằng `kdUpdateInsight` kèm `generatedAt` này, giao diện so cả `editedAt` để không ghi đè bản sửa tay mới hơn); chưa có bản phân tích -> `proposal` luôn null. Dữ liệu khách + bản phân tích + cuộc trò chuyện nằm trong vùng dữ liệu; hướng dẫn và model công ty như phân tích. Không có AI -> 503, Gemini lỗi -> 502, cùng người trong 2 giây -> 429 |
| `GET` | `/sales/ai-config` | `kdGetAiConfig` | `rpc.Login` | sales | Cấu hình AI của công ty (`cai_dat_cong_ty` khoá `kdAiConfig`): `{instructions, defaultInstructions, custom, fixedRules, outputShape, aiEnabled, model, modelChoice, defaultModel, models, modelsError, updatedAt, updatedBy, canEdit, maxLength, history}`; `model` = model đang dùng thật (`modelChoice` còn hợp lệ, không thì `defaultModel` = `GEMINI_MODEL`; không có AI -> ""), `models` = `[{id, label, desc}]` từ Gemini ListModels (cache 1 giờ; lỗi -> `[]` + `modelsError`), `history[]` = `{instructions, model, at, by}` |
| `PUT` | `/sales/ai-config` | `kdSaveAiConfig` | `rpc.Admin` | sales | Lưu hướng dẫn cho AI (`instructions` bắt buộc là chuỗi, thiếu / null -> 400; tối đa 8000 ký tự); chuỗi rỗng / trùng mặc định -> dùng mặc định; `model?` thiếu / null = giữ, "" = mặc định máy chủ, khác "" phải có trong `models` (không lấy được danh sách: khớp `^gemini-[a-z0-9][a-z0-9.\-]{0,60}$`), sai -> 400 "Model AI không hợp lệ"; bản tuỳ chỉnh cũ (hướng dẫn hoặc model) vào `history` (20 bản), đổi model cũng là 1 phiên bản; trả như GET. Phân tích (`kdGenerateInsights`) dùng bản đã lưu + quy tắc cố định và model đã lưu (không còn hợp lệ -> mặc định máy chủ; `model` của bản phân tích = model đã dùng thật) |
| `POST` | `/sales/ai-config/preview` | `kdPreviewAiPrompt` | `rpc.Admin` | sales | `{leadId, instructions?}` -> `{system, prompt}` sẽ gửi Gemini; không gọi AI; khách không có -> 404 |
| `POST` | `/sales/ai-config/test` | `kdTestAiPrompt` | `rpc.Admin` | sales | `{leadId, instructions?, model?}` -> chạy thử, không lưu phân tích: `{content, engine, model, warning, ms, raw}` (`model` = model đã dùng thật); `model` thiếu / null = model đã lưu, "" = mặc định máy chủ, kiểm như PUT (sai -> 400, không tính lượt); cùng người trong 5 giây -> 429 |
| `GET` | `/sales/leads/:id/recordings` | `kdListRecordings` | `rpc.Login` | sales | Hội thoại đã ghi từ khối Live (bảng `sales_lead_recordings`, migration 0055), mới nhất trước, tối đa 200: `{recordings: [Rec]}`; `Rec` = `{id, leadId, kind, title, durationSec, status, engine, model, error, summary, lines, liveLines, audioUrl, audioMime, audioBytes, staffName, customerName, authorName, activityId, createdAt, updatedAt}`; `status` `processing` / `done` / `failed` (`processing` quá 10 phút trả `failed` + `error` nhắc Thử lại), `engine` `gemini` / `live`, `lines` / `liveLines` = `[{who: nv|kh, t, at}]` (`at` = giây từ đầu cuộc trò chuyện; câu dài quá 2000 ký tự tách thành nhiều câu cùng `who` / `at`, tối đa 2000 câu), `audioUrl` = `/files/kd-rec/<khách>/<id>-<32 hex>.<đuôi>` (kho file công khai, tên không đoán được) hoặc "" |
| `POST` | `/sales/leads/:id/recordings` | `kdAddRecording` | `rpc.Login` | sales | `multipart/form-data`: `meta` = chuỗi JSON `{kind: meeting|call, durationSec, staffName, customerName, liveLines: [{who, t, at}], audioComplete}` + file `audio` tuỳ chọn (tối đa 20 MB, `audio/webm` / `ogg` / `mp4` / `mpeg` / `wav` / `x-wav`, được kèm `;codecs=`) -> `Rec`. Cần `liveLines` khác rỗng hoặc có file, sai -> 400 tiếng Việt, file quá lớn -> 413. Tạo ngay 1 lần chăm sóc (`type` = `kind`, tiêu đề "Ghi lại cuộc trò chuyện (Live)" + " · N phút" / " · dưới 1 phút", nội dung từ `liveLines`). Có Gemini -> `processing`, AI chạy nền (5 phút): có file + `audioComplete` -> gửi âm thanh + bản chép tạm làm gợi ý, không thì chỉ chữ; xong -> `done` + `summary` (tối đa 380 ký tự), nội dung lần chăm sóc = "Tóm tắt: ..." + lời thoại "[mm:ss] Nhân viên (tên): ..." / "[mm:ss] Khách (tên): ..."; lỗi -> `failed` + `error`, giữ `lines` / `summary` đang có (chưa có câu nào -> `lines` = `liveLines`). Không có Gemini -> `done`, `engine: live`, `lines` = `liveLines` |
| `PATCH` | `/sales/recordings/:recId` | `kdUpdateRecording` | `rpc.Login` | sales | Sửa tay lời thoại `{lines: [{who, t, at}]}` (không rỗng) -> `Rec`; ghi lại nội dung lần chăm sóc gắn kèm; đang xử lý (chưa quá 10 phút) -> 409 |
| `POST` | `/sales/recordings/:recId/reprocess` | `kdReprocessRecording` | `rpc.Login` | sales | Chạy lại AI (gửi âm thanh khi lúc tạo có `audioComplete`, lưu ở cột `audio_complete` - migration 0056; không thì chỉ chữ, chỉ dùng file khi không có `liveLines`) -> `Rec` `processing`; đang xử lý chưa quá 10 phút -> 409, chưa cấu hình Gemini -> 400 |
| `DELETE` | `/sales/recordings/:recId` | `kdDeleteRecording` | `rpc.Login` | sales | Xoá hội thoại + file ghi âm trong kho -> `{ok: true}`; lần chăm sóc đã tạo giữ nguyên |
| `GET` | `/sales/leads/:id/live-suggestions` | `kdListLiveSuggestions` | `rpc.Login` | sales | Các lượt gợi ý Live đã lưu (bảng `sales_live_suggestions`, migration 0061), mới nhất trước, tối đa 100: `{suggestions: [{id, stage, insight, answers, ask, missing, model, at}]}` |
| `POST` | `/sales/leads/:id/live-suggest` + `/stream` | `kdLiveSuggest / kdLiveSuggestStream` | `rpc.Login` | sales | `{lines, elapsedSec}` -> gợi ý khi Live `{stage, insight, answers, ask, missing, ...}`; `/stream` trả NDJSON: `{part: {answers, ask}}` mỗi khi AI viết xong thêm 1 câu, dòng cuối `{ok, result}` hoặc `{error}` |
| `GET` | `/sales/training/options` | `kdTrainingOptions` | `rpc.Login` | sales | Huấn luyện tư vấn (AI đóng vai khách, quyền thêm khách hàng): `{aiEnabled, maxSec, scenarios: [{id, label, desc}], voices: [{id, label}]}` |
| `POST` | `/sales/leads/:id/training/session` | `kdTrainingSession` | `rpc.Login` | sales | `{scenario?, voice?}` (trống = `tu-nhien`, giọng theo giới tính khách) -> `{token, wsUrl, model, kickoff, maxSec, expiresAt, scenario: {id, label}}`: token Gemini Live dùng 1 lần, chỉ dẫn vai khoá ở máy chủ; `no-store`; sai tham số 400, khách không thấy 404, cùng người trong 2 giây / quá 40 lượt mỗi người hoặc 300 lượt mỗi công ty trong 24 giờ 429 (lượt lỗi không tính), chưa cấu hình 503, Gemini lỗi 502 |
| `POST` | `/sales/leads/:id/training/review` | `kdTrainingReview` | `rpc.Login` | sales | `{scenario?, durationSec, lines: [{who: nv\|kh, t, at}]}` -> `{score, summary, criteria: [{label, score, note}], strengths, improvements: [{issue, suggestion}], engine, model, at}`, không lưu; chưa có câu nào của nhân viên 400 |
| `GET` | `/sales/lead-scopes/:userId` | `kdGetLeadScope` | `rpc.Login` | sales | Khách hàng 1 tài khoản được thấy ở Kinh doanh (N25, bảng `sales_lead_scopes`, migration 0058): `{userId, restricted, leadIds, updatedAt, updatedBy}`; `restricted: false` (không có dòng, hoặc tài khoản là quản trị công ty) = thấy mọi khách, `leadIds` = `[]`. Người gọi: super (đã chọn công ty) / quản trị công ty với mọi tài khoản của công ty; subadmin chỉ với tài khoản `staff` (`leadIds` chỉ gồm khách subadmin thấy); người khác 403; tài khoản không có / công ty khác / `userId` không phải uuid -> 404 "Không tìm thấy tài khoản". Khi bị giới hạn, mọi route `/sales/...` theo khách (danh sách, trang khách, lịch hẹn, task, ghi âm, AI) chỉ trả khách trong `leadIds`, khách ngoài phạm vi -> 404 "Không tìm thấy khách hàng"; quản trị công ty / super / khoá API chỉ đọc không bao giờ bị giới hạn; nhân viên bị giới hạn tạo khách -> id tự nối vào phạm vi |
| `PUT` | `/sales/lead-scopes/:userId` | `kdSaveLeadScope` | `rpc.Login` | sales | `{restricted: bool, leadIds?: [số]}` (quyền như GET) -> như GET. `restricted` không phải boolean / `leadIds` không phải mảng -> 400; `restricted: false` = xoá dòng (bỏ giới hạn); `true` với quản trị công ty -> 400. Id lặp / không phải số nguyên dương / không còn trong công ty bị bỏ, lưu tăng dần. Subadmin đang bị giới hạn chỉ đặt được khách chính mình thấy; khách nó không thấy mà tài khoản đang có thì giữ nguyên |
| `GET` | `/companies/:id/dezon-share` | `companyDezonShare` | `rpc.Super` | access | Dữ liệu của công ty chính (Dezon, `cong_ty.la_cong_ty_chinh`) mà công ty `:id` được XEM (bảng `dezon_shares`, migration 0095; `access/dezon_share.go`) -> `{share: {projects: "none" \| "all" \| "selected", projectCodes: [mã], parts: {gia, von, khach, boc, anh, taiLieu: bool}, brandDefault: "hidden" \| "view" \| "price", brandLevels: {"<thương hiệu>": mức}, spNoi: {sanpham: bool, boc: bool}, brandNoi: {"ncc" \| "sanpham" \| "boc": {default: mức, levels: {"<thương hiệu>": mức}}}, projectDash: bool}, options: {projects: [{maDA, ten}] (dự án của công ty chính, theo tên), brands: [thương hiệu trên sản phẩm của công ty chính, bỏ lặp theo dạng chuẩn]}, isMain: false, ceiling: <cùng dạng share> \| null, typeKey: "<cong_ty.phan_loai>"}`. **Trần theo loại công ty** (`access/dezon_share_ceiling.go`): `ceiling` = chia sẻ mặc định của loại ở Quản trị Dezon Pro (`newCompany.theoLoai[typeKey].chiaSe`, không có thì gốc `newCompany.chiaSe`; mã dự án không còn thuộc công ty chính bị bỏ), `null` = chưa đặt (không có trần, như cũ); `typeKey` = loại công ty (`""` = chưa phân loại). Trần áp NGAY cho mọi công ty thuộc loại, kể cả công ty đang có: hiệu lực (`ShareOf`, mọi module đọc qua `contracts.DezonShareReader`) = chưa có dòng thì đúng trần, có dòng thì dòng của công ty cắt bởi trần (dự án: trần `none` -> `none`, trần `all` -> theo công ty, trần `selected` -> giao với công ty (công ty `all` = mã của trần); `parts` / `spNoi` từng khoá AND; thương hiệu: mặc định và mức từng tên (so theo dạng chuẩn) lấy mức thấp hơn; `brandNoi`: khi trần hoặc công ty có, mỗi nơi lấy mức thấp hơn giữa mức hiệu lực của hai bên ở nơi đó (nơi chưa đặt = mức chung của bên đó), kết quả đặt đủ 3 nơi). `share` = giá trị lưu riêng của công ty (chưa cắt, để super sửa; giao diện tự cắt hiển thị theo `ceiling`); chưa có dòng mà có trần -> `share` = trần. Lỗi đọc mặc định hệ thống -> trả lỗi (không bỏ trần). Chưa có dòng, không có trần = `projects: "none"`, `parts` mặc định (`gia`, `boc`, `anh`, `taiLieu` bật; `von`, `khach` tắt), `brandDefault: "price"`, `brandLevels: {}`, `spNoi: {sanpham: true, boc: true}`, `brandNoi: {}`, `projectDash: false`; `projectCodes` chỉ gồm mã còn là dự án của công ty chính. Công ty `:id` là công ty chính -> `{share: null, options: {projects: [], brands: []}, isMain: true, ceiling: null, typeKey}`. Không có công ty -> 404 `Không tìm thấy công ty`. Phần: `gia` = giá bán, thành tiền bán, tổng bán; `von` = giá vốn, giá NCC / đại lý, chiết khấu, lợi nhuận; `khach` = khách hàng, SĐT, địa chỉ, người liên hệ; `boc` = bảng bóc tách (tắt = chỉ thẻ / thông tin dự án); `anh` = ảnh dự án; `taiLieu` = tài liệu BOQ / file. Thương hiệu (kho sản phẩm chung, chỉ có nghĩa khi công ty dùng kho chung): `hidden` = không thấy thương hiệu và sản phẩm Dezon của nó, `view` = thấy, bỏ mọi trường giá, `price` = thấy cả giá; sản phẩm của chính công ty nhận không bị ảnh hưởng. `spNoi` (cột `catalog_places`, migration 0098): nơi hiện sản phẩm kho chung Dezon, `sanpham` = tab Danh sách sản phẩm, `boc` = danh mục sản phẩm của Bóc tách; tắt cả hai = máy chủ coi mọi dòng kho chung như mức `hidden` ở mọi đường đọc của materials (danh mục, combo, sao chép riêng, xuất file); tắt một nơi = máy chủ vẫn gửi, giao diện bỏ dòng kho chung ở nơi đó (đọc qua `GET /dezon-share/mine`); sản phẩm của chính công ty luôn hiện. `brandNoi` (cột `place_brand_levels`, migration 0099; khoá cuối, chỉ gồm nơi đã đặt): mức thương hiệu riêng theo nơi, `ncc` = tab Nhà cung cấp (chỉ hiện / ẩn: `view` và `price` đều là hiện), `sanpham`, `boc` như `spNoi`; nơi chưa đặt = theo `brandDefault` / `brandLevels` (`contracts.DezonShare.LevelAt`; nơi `sanpham` / `boc` tắt ở `spNoi` -> `hidden`). Máy chủ áp dòng kho chung theo mức cao nhất của `sanpham`, `boc` và `ncc` (`ncc` chỉ tính khi đặt riêng trong `brandNoi`; `ProductLevel`), giao diện cắt tiếp ở từng nơi (đọc qua `GET /dezon-share/mine`); tab Nhà cung cấp ẩn thương hiệu có mức `ncc` là `hidden`. Module khác đọc qua `contracts.DezonShareReader` (`ShareOf(ctx)`: nil = không có công ty / chưa có công ty chính / đang ở công ty chính; đã cắt theo trần của loại). `projectDash` (cột `is_on_dashboard`, migration 0101; khoá cuối): dự án Dezon hiện cả ở tab Bảng điều khiển; `false` (mặc định) = chỉ ở Danh sách dự án; trần tắt thì công ty bật cũng không hiện. Dự án được chia sẻ trong `GET /projects`, `GET /bootstrap` mang khoá cuối `hienBangDK` theo giá trị hiệu lực, giao diện lọc theo đó. `ownSuppliers` (bảng `user_dezon_suppliers`, migration 0104; khoá cuối của cả kết quả): tên nhà cung cấp trong kho Dezon được chỉ định cho các tài khoản của công ty này (hợp mọi tài khoản), chỉ đọc, đặt cho từng tài khoản ở `PUT /supplier-accounts/:id/accounts/:userId/suppliers`; sản phẩm ghi các tên đó (nhà cung cấp có giới hạn thương hiệu, cột `supplier_brands`, migration 0105, N65: chỉ sản phẩm có thương hiệu trong giới hạn) luôn ở mức `price` với đúng tài khoản được chỉ định (`contracts.DezonShare.OwnProductOf`), không theo trần, mức thương hiệu, `spNoi` |
| `GET` | `/dezon-share/options` | `dezonShareOptions` | `rpc.Super` | access | Danh sách chọn của chia sẻ dữ liệu Dezon, không gắn công ty nhận (hộp Chia sẻ Dezon mặc định theo loại công ty ở Quản trị Dezon Pro, bước Chia sẻ Dezon khi tạo công ty) -> `{projects: [{maDA, ten}], brands: [...]}`, như `options` của `GET /companies/:id/dezon-share`; chưa có công ty chính -> rỗng; chưa migrate 0095 -> lỗi `msgShareMig` |
| `GET` | `/dezon-share/mine` | `accessDezonShareMine` | `rpc.Login` | access | Nơi hiện sản phẩm kho chung Dezon của công ty hiện hành (công ty của phiên, super đang "xem như" thì công ty đó; `ShareOf`) -> `{spNoi: {sanpham: bool, boc: bool}, brandNoi: {sanpham: {default: mức, levels: {"<thương hiệu>": mức}}, boc: {...}, ncc: {...}}, ownNcc: [tên], ownNccBrands: {"<tên nhà cung cấp>": ["<thương hiệu>"]}}`; `sanpham` = tab Danh sách sản phẩm, `boc` = danh mục sản phẩm của Bóc tách, `ncc` = tab Nhà cung cấp. Giao diện bỏ dòng kho chung (`spChung`) ở nơi bị tắt; sản phẩm của chính công ty luôn hiện. `brandNoi` luôn đủ 3 nơi `sanpham`, `boc`, `ncc` ở dạng HIỆU LỰC (đã tính `spNoi`, mức chung khi nơi chưa đặt, trần theo loại): `default` = mức của thương hiệu không có mức riêng, `levels` = mọi tên có mức riêng ở nơi đó hoặc ở mức chung (theo dạng chuẩn, xếp theo tên); giao diện bỏ dòng `hidden`, ẩn giá dòng `view`; tab Nhà cung cấp không gom dòng kho chung của thương hiệu có mức `ncc` là `hidden` vào thẻ nhà cung cấp. Chưa đặt / công ty chính / chưa có công ty chính / không có công ty -> cả hai `true`, `brandNoi` mỗi nơi `{default: "price", levels: {}}`. `ownNcc` (migration 0104): tên nhà cung cấp trong kho Dezon được chỉ định cho CHÍNH tài khoản đang gọi (`[]` khi không có, kể cả khi tài khoản khác cùng công ty có); super đang "xem như" công ty và Mod nhận hợp mọi tài khoản của công ty; giao diện luôn giữ dòng kho chung ghi các tên này, đủ giá; `spNoi`, `brandNoi` không đổi theo chỉ định. `ownNccBrands` (khoá cuối, migration 0105, N65): `{"<tên nhà cung cấp>": ["<thương hiệu>"]}` của người gọi (cùng cách hợp như `ownNcc`), chỉ nhà cung cấp có giới hạn (không có khoá = mọi thương hiệu; `{}` khi không có giới hạn nào hoặc không có chia sẻ); giao diện chỉ giữ dòng kho chung của nhà cung cấp được chỉ định khi thương hiệu nằm trong giới hạn (so như `ownNcc`; sản phẩm không ghi thương hiệu thì không thuộc) |
| `PUT` | `/companies/:id/dezon-share` | `setCompanyDezonShare` | `rpc.Super` | access | `{projects?, projectCodes?, parts?, brandDefault?, brandLevels?, spNoi?, brandNoi?, projectDash?}` -> `share` như GET (không bọc). Khoá không gửi = giữ như đang có (chưa có dòng: mặc định); `projectCodes` / `brandLevels` null = rỗng, `parts` / `spNoi` null = mặc định, `parts` / `spNoi` chỉ gửi vài khoá thì các khoá khác giữ. Mã dự án bỏ khoảng trắng đầu cuối, bỏ lặp; `brandLevels` lặp tên theo dạng chuẩn giữ mục sau cùng, mục bằng `brandDefault` bị bỏ. Lỗi: không phải super -> 403; công ty không có -> 404; sai dạng (chế độ / mức lạ, phần lạ, giá trị phần không phải boolean, `projectCodes` không phải mảng chuỗi, `brandLevels` không phải object) -> 400 `Chia sẻ dữ liệu Dezon phải có dạng {...}` (nguyên câu ở `msgShareShape`); quá 2000 mã / thương hiệu -> 400 `Quá nhiều dự án hoặc thương hiệu (tối đa 2000)`; mã không phải dự án của công ty chính -> 400 `Dự án không thuộc công ty chính (Dezon): <mã>, ...` (tối đa 5 mã rồi `...`); `:id` là công ty chính -> 400 `Không chia sẻ dữ liệu Dezon cho chính công ty chính`; chưa có công ty chính -> 400 `Chưa có công ty chính (Dezon) để chia sẻ dữ liệu`; database chưa migrate 0095 -> lỗi `Chưa có bảng chia sẻ dữ liệu Dezon (migration 0095_dezon_shares). ...`; `spNoi` không phải object, khoá con lạ hoặc giá trị không phải boolean -> 400 `Nơi hiện sản phẩm Dezon phải có dạng {"spNoi": {"sanpham": true \| false, "boc": true \| false}}` (`msgShareSpNoi`); database chưa migrate 0098 mà tắt một nơi -> lỗi `Chưa có cột nơi hiện sản phẩm Dezon (migration 0098_dezon_share_places). ...` (bật cả hai thì lưu không kèm cột). `brandNoi`: null = bỏ hết cấu hình theo nơi; nơi không gửi = giữ; nơi null = bỏ nơi đó (theo mức chung); nơi gửi `{default?, levels?}` = thay cả nơi (`default` thiếu = `brandDefault`; `levels` lặp tên theo dạng chuẩn giữ mục sau cùng, mục bằng `default` của nơi bị bỏ, tối đa 2000); nơi lạ, khoá lạ, mức lạ, `levels` không phải object -> 400 `Mức nhà cung cấp theo nơi phải có dạng {...}` (`msgShareBrandNoi`); database chưa migrate 0099 mà có cấu hình theo nơi -> lỗi `Chưa có cột mức nhà cung cấp theo nơi (migration 0099_dezon_share_brand_places). ...` (không có thì lưu không kèm cột). Lưu đúng giá trị gửi lên kể cả khi rộng hơn trần của loại công ty (không chặn, phản hồi là giá trị lưu); hiệu lực luôn cắt theo trần khi đọc (xem `GET`). Không ghi audit (như `PUT /companies/:id/access`). `projectDash`: boolean, null = `false`, sai dạng -> 400; database chưa migrate 0101 mà bật -> lỗi `Chưa có cột hiện dự án Dezon ở Bảng điều khiển (migration 0101_dezon_share_dashboard). ...` (tắt thì lưu không kèm cột) |
| `GET` | `/users/:id/owner-access` | `userOwnerAccess` | `rpc.Admin` (gắn `RequireStaffManager`) | access | Quyền theo người tạo (phân quyền theo chủ dữ liệu, bảng `access_owner_grants`, migration 0078) của tài khoản `:id` (người xem); ai xem được như `GET /users/:id/access` -> `{rules: [{ownerId, ownerName (username), fullName, denied: {"qs": {"sanpham": {"<mục>": ["view"] \| ["edit"]}}}}], items: [{module, tab, key}]}` (`items` = các mục dùng được: tab `qs/sanpham` gồm `thumb, ma_sp, thuong_hieu, nha_cung_cap, hang_muc, dong_sp, nhom_sp, gia_ban_le, ck_dai_ly_pct, giaDaiLy, gia_ban_bo_nguon, thongSo, dvt, trang_thai, ghi_chu, taiLieu, tinh_nang, ptDgnt, ptDg`). Module khác hỏi luật qua `contracts.OwnerRulesOf` (đọc 1 lần mỗi request; chủ so theo username không phân biệt hoa thường; bỏ Xem 1 trong `gia_ban_le` / `ck_dai_ly_pct` / `giaDaiLy` = bỏ Xem cả 3). Luật chỉ áp cho người xem là nhân viên (staff) và Admin phụ (subadmin); super và admin công ty không bao giờ bị giới hạn (`OwnerRules` trả nil). Xoá tài khoản đang là chủ trong luật của người khác -> 409 (mục 1, `DELETE /users/:id`); chủ không còn tài khoản (xoá thẳng database / xoá xen giữa hai lần đọc) -> `ownerName` rỗng, `fullName` = `(tài khoản đã xoá)`. Đọc sản phẩm (`GET /products/:key` dòng thô, `getProducts` / combo / biến thể kể cả `raw`) cho người có luật: sau `"_an"` (khoá đã ẩn) có thể có khoá cuối `"_khoa"` = khoá bị bỏ quyền Sửa (không bị ẩn) theo người tạo, cùng kiểu tên với `"_an"` (dòng thô / `raw`: tên cột, vd `["ma_sp","ten_sp","thuong_hieu","ghi_chu"]`; `getProducts`: khoá prodToObj, vd `["ma","ten","thuongHieu","moTa"]`); gồm cả mã / tên / thương hiệu khi bị ẩn ít nhất 1 mục; chỉ có khi không rỗng. `PUT /products/:key/variants` đổi nhóm biến thể của sản phẩm khác (gửi lên hoặc đang trong nhóm) do chủ bị bỏ Xem 1 mục / bỏ Sửa `variants` -> 403 |
| `PUT` | `/users/:id/owner-access` | `setUserOwnerAccess` | `rpc.Admin` (gắn `RequireStaffManager`) | access | `{rules: [{ownerId, denied}]}` thay TOÀN BỘ luật của người xem `:id` (`rules: []` = xoá hết; mục không bỏ gì = không có dòng; A -> B và B -> A là 2 dòng riêng) -> như GET. Ai sửa được như `PUT /users/:id/access`. Người xem super -> 400 `Không phân quyền cho tài khoản quản trị hệ thống (luôn có mọi quyền)`; người xem admin công ty -> 400 `Quyền theo người tạo chỉ áp cho nhân viên và Admin phụ`. Người gọi là subadmin: máy chủ tự gộp thêm mọi hạn chế subadmin đang chịu vào luật lưu (trừ luật có chủ là chính người xem), không báo lỗi. Subadmin tạo tài khoản: tài khoản mới nhận đúng luật subadmin đang chịu (`InheritOwnerRules`; lỗi -> xoá tài khoản vừa tạo, xoá không được thì khoá). Thiếu `rules` -> 400 `Thiếu rules (gửi [] để bỏ hết quyền theo người tạo)`; chủ không có / khác công ty người xem / trùng người xem / là super / lặp, phân hệ / mục ngoài `items`, thao tác khác `view` / `edit`, `edit` ở mục chỉ có Xem -> 400 tiếng Việt; bỏ `view` = bỏ luôn `edit` (lưu `["view"]`); 2 lần lưu cùng lúc trùng khoá -> 409 |
| `GET` | `/users/:id/brand-access` | `userBrandAccess` | `rpc.Admin` (gắn `RequireStaffManager`) | access | Mức xem theo thương hiệu (thay "Giá theo nhà cung cấp" N47; bảng `access_supplier_scopes`, migration 0093, cột `default_brand_level`, `brand_levels`) của tài khoản `:id`; ai xem được như `GET /users/:id/access` -> `{defaultLevel: "hidden" \| "view" \| "price", brands: [{name, level}], options: [tên]}` (`brands` = mức riêng khác mặc định, xếp theo dạng chuẩn; `options` = thương hiệu (`thuong_hieu`) đang có trên sản phẩm của công ty, kèm sản phẩm kho chung khi công ty được dùng kho chung, bỏ lặp theo dạng chuẩn: NFC, gộp khoảng trắng, không phân biệt hoa thường; `""` = "Chưa ghi thương hiệu" đứng đầu). Chưa có dòng = `defaultLevel: "view", brands: []`; tài khoản admin công ty / super: `"price", []`. Mức: `hidden` = không thấy sản phẩm của thương hiệu (bỏ cả dòng, `OwnerRules.HidesRow`), `view` = thấy sản phẩm, ẩn GIÁ (`gia_ban_le`, `ck_dai_ly_pct`, `giaDaiLy`, `gia_ban_bo_nguon` của tab `qs/sanpham`, bỏ Xem) và không Sửa được `thuong_hieu`, `price` = thấy cả giá; thương hiệu không đặt riêng (kể cả thêm sau) theo `defaultLevel`. Sản phẩm do chính mình tạo luôn thấy cả giá; admin công ty, super, Mod Dezon Pro không bị giới hạn. Áp qua `contracts.OwnerRulesOf`: module truyền khoá chủ `contracts.OwnerKey(người tạo, thương hiệu)` cho sản phẩm (dòng bóc tách: `OwnerKey("", thương hiệu)`; công tác giữ username), `OwnerRules` không còn nil khi mặc định khác `price` hoặc có mức riêng; `SupplierAccount()` = mặc định `hidden` (projects lọc danh sách dự án). Đọc 1 lần mỗi request; lỗi đọc trả lỗi; database chưa migrate 0093 -> lỗi `Chưa có cột mức xem theo thương hiệu (migration 0093_access_brand_levels). ...` |
| `PUT` | `/users/:id/brand-access` | `setUserBrandAccess` | `rpc.Admin` (gắn `RequireStaffManager`) | access | `{defaultLevel, brands?: [{name, level}]}` ghi đè mức của tài khoản `:id` (`brands` null / thiếu = `[]`; tên bỏ khoảng trắng đầu cuối; lặp tên theo dạng chuẩn -> giữ mục sau cùng; mục có `level` bằng `defaultLevel` bị bỏ) -> như GET. Ai sửa được như `PUT /users/:id/access`. Thiếu `defaultLevel` / mức lạ / `brands` không phải mảng `{name: chuỗi, level}` -> 400 `Thương hiệu được xem phải có dạng {"defaultLevel": "hidden" \| "view" \| "price", "brands": [{"name": "tên thương hiệu", "level": "hidden" \| "view" \| "price"}]}`; quá 2000 thương hiệu -> 400 `Quá nhiều thương hiệu (tối đa 2000)`; tài khoản đích là admin công ty / super -> 400 `Mức xem theo thương hiệu chỉ áp cho nhân viên và Admin phụ`. Người gọi là subadmin còn bị giới hạn (mặc định khác `price` hoặc có mức riêng): mức mới (mặc định, rồi từng thương hiệu có mức riêng ở subadmin / đích / thân gửi) cao hơn cả mức của subadmin lẫn mức đích đang có (thứ tự `hidden` < `view` < `price`) -> 403 `Bạn chỉ cấp được mức xem thương hiệu trong phạm vi của mình: <tên \| Mức mặc định> (<Ẩn \| Thấy, không giá \| Thấy, có giá>)`; subadmin sửa cho chính mình -> 403. Subadmin tạo tài khoản: tài khoản mới nhận đúng mặc định + mức riêng của subadmin (`InheritOwnerRules`). Subadmin đặt lại mật khẩu / đăng nhập thay (`CheckUserWithin`): đích có mức (mặc định hoặc thương hiệu) cao hơn subadmin, hoặc đích là admin -> 403 `Tài khoản này có quyền vượt quá quyền của bạn: Thương hiệu được xem > <tên> (<mức>)`; đích đã tự tạo sản phẩm (công ty của đích + kho chung) có thương hiệu mà subadmin không ở mức `price` -> 403 `... > <tên> (sản phẩm do <username> tạo)`; lỗi đọc -> từ chối. Route cũ `GET` / `PUT /users/:id/supplier-access` đã bỏ |
| `GET` | `/users/:id/product-scope` | `userProductScope` | `rpc.Admin` (gắn `RequireStaffManager`) | access | N60: phạm vi Danh sách sản phẩm của tài khoản `:id` (bảng `user_product_scopes`, migration 0097) -> `{mode: "all" \| "own" \| "none", dezon: bool}`. Ai xem được như `GET /users/:id/brand-access`; tài khoản khác công ty đang làm việc (kể cả super đang xem công ty khác qua `x-view-company`) -> 404 `Không tìm thấy tài khoản`. Chưa có dòng, admin công ty, super, Mod: `{mode: "all", dezon: true}`. `all` = mọi sản phẩm, `own` = chỉ sản phẩm của công ty do chính tài khoản nhập (người tạo = username), `none` = không thấy sản phẩm nào (kể cả Kho SP Dezon); `dezon` = thấy dòng Kho SP Dezon. Module khác đọc qua `contracts.ProductScopeReader` (`ProductScopeOf`, 1 lần mỗi request, lỗi đọc trả lỗi) |
| `PUT` | `/users/:id/product-scope` | `setUserProductScope` | `rpc.Admin` (gắn `RequireStaffManager`) | access | `{mode, dezon?}` ghi phạm vi của tài khoản `:id` (`dezon` thiếu / null = `true`; `all` + `true` = xoá dòng) -> như GET. Ai sửa được như `PUT /users/:id/brand-access`. `mode` khác `all` / `own` / `none` -> 400 `Phạm vi sản phẩm phải là all, own hoặc none`; `dezon` không phải boolean -> 400 `Thấy Kho SP Dezon phải là true hoặc false`; đích là admin công ty / super / Mod -> 400 `Chỉ đặt phạm vi sản phẩm cho tài khoản nhân viên`; khác công ty -> 404; nhân viên gọi -> 403. Người gọi là subadmin: phạm vi mới rộng hơn phạm vi của chính mình (`none` < `own` < `all`, Kho Dezon) và khác phạm vi đích đang có -> 403 `Bạn chỉ cấp được phạm vi sản phẩm trong phạm vi của mình`; subadmin sửa cho chính mình -> 403 |
| `GET` | `/access/company-modules` | `accessCompanyModules` | `rpc.Super` (gắn `RequireSuper`) | access | Phân hệ mỗi công ty được dùng, cho cột "Phân hệ" ở Cài đặt > Quản lý công ty (đếm x/<số phân hệ>, khớp ma trận Phân quyền công ty) -> `{modules: [{key, label}], companies: [{id, modules: [khoá module], custom: bool}]}`. `modules` = mọi module của danh mục quyền (`access/catalog.json`) theo thứ tự danh mục, `label` = tên module hiện ở ma trận. `companies` = mọi công ty (như `listCongTy`); `modules` của công ty = module có ít nhất một tab được thao tác `view` trong trần HIỆU LỰC của công ty, theo thứ tự danh mục: công ty có trần riêng (dòng `access_grants` của công ty, không gắn tài khoản; như `PUT /companies/:id/access`) thì theo dòng đó, `custom: true`; chưa có thì suy từ `companies.features` (`tinh_nang`, cách cũ `legacyCompany`: danh sách rỗng = mọi phân hệ), `custom: false` - cùng nguồn module access dùng để quyết định quyền. Đọc theo lô (không đọc từng công ty). Lỗi đọc -> trả lỗi (không trả danh sách rỗng hay số 0). Không phải super -> 403 `{"error":"Chỉ quản trị hệ thống"}` |
| `GET` | `/public/bids` | `kdPublicBids` | `rpc.Public` | sales | Công khai cho bid.vuathau.com.vn: khách của công ty chính (`companies.is_main`, migration 0087; không có công ty chính -> danh sách rỗng) đang ở tab Mời thầu (công tắc Mời thầu = cài đặt công ty `kdOptions.moiThau`), mới gạt trước, `Cache-Control: public, max-age=60` -> `[{id, code, slug, title, customer, province, ward, projectType, stage, bidStage, closed, categories, scale, valueVnd, publishedAt, openDate, deadline, startDate, finishDate, description, result, photos, files}]`; `code` = VT-{TK thiết kế / TC thi công / TB thiết bị / DA}-{mã khách 6 số} theo hạng mục đầu, `province` trống = "Tỉnh thành" ở Hồ sơ khách hàng (`kdOptions.geo[mã].tinh`, không lấy vị trí bản đồ), `title` trống = "loại công trình – tên khách", `publishedAt` = lúc gạt (+07:00), `openDate` trống = ngày gạt, `deadline` trống = ngày gạt + 30, `bidStage` = giai đoạn ở tab Mời thầu, `closed` = Chọn thầu / Không chọn; `description` trống = Ghi chú đã bỏ SĐT / email / link / dòng Lark, liên hệ, địa chỉ; `photos` = hình đính kèm `[{url, caption: "Ảnh N"}]` (url trong kho `/files/` công khai), `files` = `[{name: "Tệp N (PDF)"}]` (không link, không tên gốc); ảnh sổ đỏ không bao giờ ra; không bao giờ có SĐT, email, địa chỉ, ghi chú, người phụ trách, file BOQ |
| `POST` | `/public/bids/:id/registrations` | `kdRegisterBid` | `rpc.Public` | sales | bid.vuathau.com.vn ghi 1 nhà thầu đăng ký (không đăng nhập; header `X-Bid-Key` = `BID_SYNC_KEY`, so thời gian hằng). Thân `{name (2-200 ký tự), phone (9-12 chữ số sau khi bỏ dấu cách / "." / "+"), ref?, source? (<= 100 ký tự)}` -> `{id}`. Thân sai -> 400 (kiểm trước khoá, không đụng database); `BID_SYNC_KEY` trống / thiếu / sai khoá -> 403; khách không thuộc công ty chính (`is_main`) hoặc không ở tab Mời thầu -> 404. Có `BID_SHEET` + `LARK_APP_ID` / `LARK_APP_SECRET`: ghi nền thêm 1 dòng vào Lark Sheet chăm sóc (chèn ở dòng 2, kế thừa định dạng dòng dưới; A:I = STT, thời gian, tên + SĐT nhà thầu, tên gói thầu có link trang dự án, SĐT / email / Google map của khách, mã dự án; `service_bid_sheet.go`), Lark lỗi chỉ ghi log |
| `GET` | `/sales/leads/:id/bid-registrations` | `kdListBidRegistrations` | `rpc.Login` | sales | Nhà thầu đã đăng ký mời thầu của khách (bảng `sales_bid_registrations`), mới nhất trước -> `[{id, name, phone, ref, source, createdAt}]`; quyền / phạm vi khách như các route `/sales/leads/:id/...` |
| `GET` | `/it/tickets` | `itListTickets` | `rpc.Login` | it | Yêu cầu hỗ trợ IT mới nhất trước (`{tickets, canManage}`): quyền IT (admin / perms `it`) thấy cả công ty, người khác thấy yêu cầu mình gửi + yêu cầu có tên đăng nhập của mình trong `roles` (`?mine=1`: chỉ yêu cầu mình gửi); mỗi yêu cầu có `mine`, `assigned` |
| `POST` | `/it/tickets` | `itCreateTicket` | `rpc.Login` | it | Tạo yêu cầu (trang IT / nút Báo lỗi, `source=report`, `page`); ảnh `data:image/...;base64` lưu vào kho file `/files/it/...` (tối đa 8 ảnh, 8 MB); mọi tài khoản đăng nhập (kể cả không có quyền IT) gửi được `roles` (vd chọn người sửa lỗi); `username` không phải tài khoản đang hoạt động của công ty thì bị bỏ (giữ tên); báo người trong `roles` có `username` (trừ người tạo); không còn ai nhận (không giao ai, chỉ giao chính mình, hoặc mọi người được chọn bị bỏ) thì báo nhân viên có perms `it`. Thông báo `it_ticket` dẫn tới `/it?ticket=<id>`: người không vào được trang IT được giao diện mở hộp Báo lỗi ở tab "Được giao cho tôi" |
| `PATCH` | `/it/tickets/:id` | `itUpdateTicket` | `rpc.Login` | it | Sửa 1 phần (quyền IT): `tasks` / `stages` (bảng xử lý), `status`, `progress` 0-100, `received`, thông tin; báo người VỪA được thêm vào `roles` (người mới thêm phải là tài khoản đang hoạt động của công ty, không thì bỏ `username`) |
| `DELETE` | `/it/tickets/:id` | `itDeleteTicket` | `rpc.Login` | it | Xoá hẳn yêu cầu (chỉ admin) |
| `GET` | `/it/staff` | `itStaff` | `rpc.Login` | it | Tài khoản đang hoạt động của công ty để chọn người (`{staff: [{username, name, department, role, it}]}`), người có quyền IT xếp trước |
| `GET / POST` | `/it/assets` | `itListAssets / itCreateAsset` | `rpc.Login` | it | Thiết bị & tài sản CNTT (quyền IT): danh sách / thêm (`name` bắt buộc, `status` `active` / `maintenance` / `broken`) |
| `PATCH / DELETE` | `/it/assets/:id` | `itUpdateAsset / itDeleteAsset` | `rpc.Login` | it | Sửa / xoá thiết bị (quyền IT) |
| `GET` | `/floorplan` | `mbLoad` | `rpc.Login` | floorplan | Mặt bằng: `{libraries: [{id, name, source, enabled, count, createdAt}], samples: [{id, name, w, d, f, b, dir, image, createdAt}], canEdit}`. Xem: vào được Kinh doanh; mọi route ghi bên dưới: admin / subadmin vào được Kinh doanh (403 nếu không) |
| `GET` | `/floorplan/libraries/:id` | `mbGetLibrary` | `rpc.Login` | floorplan | Một thư viện kèm `items: [{id, name, kind, group, L, D, H, sym}]` (m; `sym` = data URI hình mặt bằng hoặc rỗng) |
| `POST` | `/floorplan/libraries` | `mbCreateLibrary` | `rpc.Login` | floorplan | Lưu thư viện `{name, source, items}`: tối đa 50 thư viện / công ty, 2000 món, hình 2 MB / món và 12 MB / thư viện |
| `PATCH / DELETE` | `/floorplan/libraries/:id` | `mbUpdateLibrary / mbDeleteLibrary` | `rpc.Login` | floorplan | Bật / tắt (`enabled`), đổi `name`, `source` / xoá |
| `POST` | `/floorplan/samples` | `mbCreateSample` | `rpc.Login` | floorplan | Thêm mặt bằng mẫu `{name, w, d, f, b, dir, image}`; ảnh `data:image/png,jpeg,webp;base64` tối đa 5 MB lưu `/files/floorplan/...`; tối đa 500 mẫu / công ty |
| `PATCH / DELETE` | `/floorplan/samples/:id` | `mbUpdateSample / mbDeleteSample` | `rpc.Login` | floorplan | Sửa nhãn (số 0 = bỏ nhãn) / xoá mẫu và ảnh |
| `GET` | `/paint-colors` | `paintColorsList` | `rpc.Login` | paintcolors | Bảng màu sơn của công ty đang đăng nhập (bộ chọn màu ở Bóc tách; bảng `paint_colors`, migration 0075). Query `brand` (vd `Dulux`; trống = mọi hãng, xếp theo hãng rồi mã) -> `{colors: [{code, effect, name, hex, r, g, b, c, m, y, k, status}], brands: [tên hãng], shared: [hãng lấy từ bảng màu chung]}`, xếp theo mã màu rồi thứ tự nhập. Công ty bật Kho SP Dezon (`dung_sp_dezon`, không phải công ty chính) thấy thêm bảng màu của công ty chính (chỉ xem); hãng công ty tự nạp thì dùng bản riêng. Mọi tài khoản của công ty loại `ncc` (kể cả tài khoản chưa được chỉ định nhà cung cấp nào), hoặc công ty có chia sẻ Dezon ẩn mọi thương hiệu (mức chung và mọi nơi trong `brandNoi` đều `hidden`, không thương hiệu nào mức cao hơn): bỏ hãng của bảng màu chung có mức `hidden` ở mọi nơi (`ProductLevel`), trừ hãng thuộc phần được chỉ định cho tài khoản đó; còn lại thấy mọi hãng. Chữ thiếu = `""`, số thiếu = `null`; `hex` 6 ký tự HOA không có `#`, mã thiếu RGB có `hex: ""` + `r/g/b: null` (`status` "Thiếu RGB"); C, M, Y, K từ 0 đến 1. Một mã có thể nhiều dòng (khác RGB, hoặc cùng RGB khác hiệu ứng / tên). Super chưa chọn công ty -> 400, tài khoản không gắn công ty -> 403 |
| `POST` | `/paint-colors/import` | `paintColorsImport` | `rpc.Admin` | paintcolors | Nhập bảng màu 1 hãng `{brand, colors: [{code, effect, name, originalName, r, g, b, hex, c, m, y, k, status}]}` (1-20000 dòng): xoá mọi màu của hãng đó trong công ty rồi chèn lại, trong 1 transaction -> `{brand, count, duplicates}`. `code` bắt buộc (chuỗi hoặc số); `hex` nhận có / không `#`, hoa / thường; chỉ có HEX -> tự tính R, G, B, chỉ có R, G, B -> tự tính HEX, có cả hai phải khớp; không có cả hai = thiếu RGB. Dòng trùng hẳn (cùng mã + hiệu ứng + tên không phân biệt hoa / thường + HEX) giữ dòng đầu, đếm vào `duplicates`. Sai -> 400 "Dòng N: ..." (vd "Dòng 3: mã HEX phải gồm 6 ký tự 0-9, A-F") |
| `GET` | `/calendar/events` | `calListEvents` | `rpc.Login` | calendar | Lịch (bảng `calendar_events`, `calendar_event_guests`, migration 0081; quyền `lich/main`: đọc = `view`). Query `from`, `to` (YYYY-MM-DD, `to >= from`, tối đa 62 ngày; sai -> 400 `Khoảng ngày không hợp lệ`) -> `{events: [...]}`: sự kiện của công ty mình tạo hoặc được mời, sự kiện lặp lại (`daily` / `weekly` / `monthly`: cùng số ngày, tháng không có ngày đó thì bỏ) trải ra từng lần trong khoảng, cộng lịch hẹn Kinh doanh của mình (`contracts.CalendarAppointmentSource`, không có quyền Kinh doanh / lỗi -> bỏ qua), sắp theo ngày, giờ. Mỗi phần tử: `{id, source ("calendar" / "sales"), occurrence (ngày của lần này), date (ngày gốc), title, description, start, end ("HH:MM", "24:00"; "" khi cả ngày), allDay, color, calendar (me / qs / finance / project / hr / sales), recur, meet (none / google / lark), meetUrl (link người dùng nhập khi tạo / sửa, http(s), máy chủ không tự sinh), room, guestPerm (invite / see_guests / view_only), guests: [{userId (null = khách ngoài), name, email, external, response (pending / yes / no / maybe)}], createdBy, createdByName, mine, canEdit (mình tạo + quyền edit), myResponse ("" = không phải khách), updatedAt, leadId, leadName, place, status, attachments: [{name, url (/files/... do /upload/file cấp), size}]}` (migration 0082; tạo / sửa gửi `attachments` tối đa 20 tệp, url ngoài / có `..` -> 400 `Tệp đính kèm không hợp lệ`); lần lặp giữ `id` gốc. `guestPerm = view_only`: khách chỉ thấy dòng của chính mình trong `guests`. Lịch hẹn Kinh doanh: `id = "sales-<id lịch hẹn>"`, `calendar = "sales"`, `canEdit = false`, `guests = []`, `description` = mục tiêu, `createdByName` = người ghi, có giờ bắt đầu mà thiếu giờ kết thúc -> + 1 giờ. Super chưa chọn công ty -> `events: []` |
| `POST` | `/calendar/events` | `calCreateEvent` | `rpc.Login` | calendar | Tạo sự kiện (quyền `create`) `{title, description, date, start, end, allDay, color, calendar, recur, meet, room, guestPerm, guests}` -> object sự kiện như trên. 400: `Thiếu tiêu đề sự kiện`, `Ngày sự kiện không hợp lệ`, `Thiếu giờ bắt đầu hoặc giờ kết thúc`, `Giờ không hợp lệ (HH:MM)`, `Giờ kết thúc phải sau giờ bắt đầu`, giá trị lạ của `calendar` / `recur` / `meet` / `guestPerm` / `color`. `meet` khác `none` -> máy chủ sinh `meetUrl` (`https://meet.google.com/xxx-xxxx-xxx` / `https://lark.com/meeting/<10 số>`). `guests`: `{userId}` = tài khoản đang hoạt động cùng công ty (không thì 400 `Khách mời không thuộc công ty`; người tạo, trùng bỏ qua) hoặc `{name, email}` khách bên ngoài (tối đa 100). Ghi sự kiện + khách trong 1 transaction. Super chưa chọn công ty -> 400 |
| `PATCH / DELETE` | `/calendar/events/:id` | `calUpdateEvent / calDeleteEvent` | `rpc.Login` | calendar | Chỉ người tạo (403 `Chỉ người tạo được sửa sự kiện` / `Chỉ người tạo được xoá sự kiện`; quyền `edit` / `delete`). PATCH chỉ đụng khoá gửi lên (kiểm trên trạng thái sau khi gộp), `guests` = thay toàn bộ (khách còn lại giữ câu trả lời), `version` = `updatedAt` đã đọc, lệch -> 409 `Sự kiện vừa được người khác sửa, tải lại rồi thử lại` -> object sự kiện. DELETE -> `{ok: true}` (khách xoá theo). Không thấy / công ty khác -> 404 `Không tìm thấy sự kiện` |
| `PUT` | `/calendar/events/:id/response` | `calRespond` | `rpc.Login` | calendar | Khách trả lời lời mời `{response: yes / no / maybe / pending}` (quyền `view`) -> object sự kiện; không phải khách -> 404; giá trị lạ -> 400. Không đổi `updatedAt` của sự kiện |
| `GET` | `/calendar/busy` | `calBusy` | `rpc.Login` | calendar | Lịch bận (quyền `view`): query `from`, `to` như trên, `users` = tối đa 20 mã tài khoản cách nhau dấu phẩy (hơn -> 400) -> `{busy: [{userId, date, start, end, allDay}]}` (không có tiêu đề) từ sự kiện họ tạo hoặc được mời (bỏ lời mời đã từ chối), có trải lặp lại; tài khoản không thuộc công ty / ngừng hoạt động bị bỏ |
| `GET` | `/calendar/people` | `calPeople` | `rpc.Login` | calendar | Tài khoản đang hoạt động của công ty đang làm việc để mời / theo dõi (quyền `view`) -> `{people: [{id, name (họ tên, trống = tên đăng nhập), email}]}`, theo tên |
| `GET` | `/calendar/tasks` | `calListTasks` | `rpc.Login` | calendar | Tab Nhiệm vụ của trang Lịch (quyền `lich/main` `view`): query `from`, `to` như `/calendar/events` (sai -> 400 `Khoảng ngày không hợp lệ`) -> `{tasks: [{id ("sales-<id>" / "delivery-<id>"), source ("sales" / "delivery"), title, due (YYYY-MM-DD, "" = không hạn), done, context (tên khách / tên dự án), contextId, note, overdue (chưa xong và hạn < hôm nay giờ VN)}]}`. Gom từ mọi nguồn `contracts.CalendarTaskSource` (việc Kinh doanh `sales_lead_tasks`, việc Dự án triển khai `delivery_tasks`): việc mình tạo hoặc được giao có hạn trong khoảng, cộng việc chưa xong quá hạn; mỗi nguồn tự kiểm quyền xem + phạm vi của module mình (không có quyền -> không có việc). Nguồn lỗi 403 bỏ qua, lỗi khác ghi log rồi bỏ qua. Sắp: chưa xong trước, rồi theo hạn (không hạn cuối). Super chưa chọn công ty -> `tasks: []` |
| `PUT` | `/calendar/tasks/:id/done` | `calSetTaskDone` | `rpc.Login` | calendar | Đánh dấu xong / chưa xong 1 việc (quyền `lich/main` `view`) `{done: true / false}` (thiếu / khác boolean -> 400) -> `{ok: true}`. `:id` dạng `<nguồn>-<id gốc>`; nguồn tự kiểm quyền sửa việc + phạm vi như route sửa việc sẵn có của module. Tiền tố không có nguồn / thiếu id -> 404 `Không tìm thấy việc` |
| `GET` | `/marketing/tasks` | `mktListTasks` | `rpc.Login` | Marketing | Việc của phòng Marketing (bảng `marketing_tasks`, `marketing_task_members`, migration 0110; quyền `marketing/tasks`: xem = `view`, **giao / sửa / xoá việc = `create`**, **duyệt, trả lại = tài khoản `admin` có `create`, hoặc super**; quyền kiểu cũ có Marketing chỉ được `view`) -> `{tasks: [...], pages: [{id, name, team (BRANDS / THAU), code}] (page của công ty, bảng `marketing_pages`, có thể trống), types: [{id, name, points}] (ba loại có sẵn `points` null, rồi loại công ty tự thêm, bảng `marketing_task_types`; migration 0114), canCreate, running, canApprove}`: `canApprove` = được duyệt, trả lại; `running` = `{taskId, startedAt}` việc người gọi đang bấm giờ (null = không có); mọi việc của công ty, deadline mới trước, tối đa 2000. Riêng danh sách này mỗi việc có thêm khoá cuối `work: {doneMs, openAt, myMs, myLastAt}`: tổng mili giây các lượt đã đóng (mọi người / người gọi), giờ bắt đầu các lượt đang chạy, lần dừng gần nhất của người gọi (null = chưa có). Mỗi việc: `{id, title, page, type (khoá trong `types`), status (todo / doing / review / fix / approved / posted), deadline, publishDate, publishTime, description, postedNoLink (chỉ có, bằng true, khi đã đăng mà không có link: việc nhập từ Lark), assignees: [{id, username, name}], contentBy (như một người hoặc null), createdBy, createdByName, createdAt, updatedAt}`; tài khoản đã xoá: `id` null, `name` = tên lưu lúc giao. Super chưa chọn công ty -> danh sách rỗng, `canCreate` false. Không có `view` -> 403 |
| `POST` | `/marketing/tasks` | `mktCreateTask` | `rpc.Login` | Marketing | Head giao việc `{title (1-300 ký tự), page, type, assignees (1-20 mã tài khoản, bỏ trùng), deadline (YYYY-MM-DD), contentBy (không gửi khoá = người viết content của team theo page, xem `/marketing/team-writers`; `null` / rỗng = không cần), publishDate, publishTime (HH:MM, phải có ngày), description (tối đa 5000)}` -> object việc như trên, trạng thái `todo`. Người làm và người viết content phải đang hoạt động, cùng công ty, phòng ban Marketing / MKT; sai -> 400 nêu trường sai. Không phải Head -> 403. Super chưa chọn công ty -> 400. `assignees` nhận cả "s:<mã nhân sự>" của cộng tác viên không có tài khoản chưa nghỉ (`ctvs` của `/marketing/members`); người của công ty khác, đã nghỉ, không phải CTV -> 400. `contentBy` chỉ nhận tài khoản |
| `GET` | `/marketing/tasks/:id` | `mktGetTask` | `rpc.Login` | Marketing | Chi tiết 1 việc: các khoá của việc như trên + `sessions: [{user: {id, username, name}, startedAt, endedAt (null = đang chạy)}]` (cũ trước), `submissions: [{version, caption, note, items: [{kind (file / link), name, url, size}], by, at, review}]` (v1 trước; `review` = `{decision (approved / returned), stars, reason, by, at}`, null = chưa xét), `canWork` (người gọi bấm giờ / nộp được lúc này), `post` = `{url, by, at}` (null = chưa đăng), `comments: [{id, by, at, text, mentions (các đoạn "@tên" đã gọi trúng)}]` (500 trao đổi mới nhất, cũ trước), `history: [{at, by, text}]` (200 dòng lịch sử mới nhất, mới trước; `text` là câu tiếng Việt không có tên người). Bảng `marketing_task_sessions`, `marketing_task_submissions` (migration 0111, cột duyệt / đăng 0112), `marketing_task_comments` (0113), `marketing_task_events` (0114). Không có `view` -> 403; việc không có, của công ty khác, super chưa chọn công ty -> 404. Việc nhập từ Lark đã đăng không có link: `post.url` rỗng. `canSubmit` = người gọi nộp được, gồm tài khoản quản trị (`admin` có `create`, super) với mọi việc, và người có `create` khi việc có người làm không có tài khoản (`canWork` chỉ của người của việc, dùng cho bấm giờ). Người không có tài khoản mang `id` "s:<mã nhân sự>", `username` rỗng `costs: [{id, label, amount, by, at, canRemove}]` = các khoản phát sinh, cũ trước (`marketing_task_costs`, migration 0124; mọi người có `view` đều thấy), `canAddCost` = người gọi ghi được khoản mới |
| `PATCH` | `/marketing/tasks/:id` | `mktEditTask` | `rpc.Login` | Marketing | Head sửa thông tin việc, ở mọi trạng thái `{updatedAt (bắt buộc: của bản đang thấy), title, page, type, assignees, deadline, contentBy, publishDate, publishTime, description}` (chỉ đổi khoá được gửi, giới hạn như khi tạo; bỏ ngày đăng thì bỏ luôn giờ) -> chi tiết việc. Người đang có trong việc giữ được dù đã khoá / đổi phòng, người thêm mới phải giao được; ai rời hẳn việc thì đồng hồ của họ ở việc này dừng. Dữ liệu sai -> 400; việc đã đổi sau `updatedAt` -> 409, không ghi gì; không phải Head (kể cả người của việc) -> 403; việc không có / của công ty khác -> 404. Đổi sang page của team khác mà không gửi `contentBy` -> content theo team mới (chưa chọn ai thì bỏ trống) |
| `DELETE` | `/marketing/tasks/:id?updatedAt=` | `mktDeleteTask` | `rpc.Login` | Marketing | Head xoá việc ở mọi trạng thái, mọi đồng hồ của việc dừng -> `{id}`. `updatedAt` bắt buộc (của bản đang thấy, phải mã hoá URL vì có dấu `+`): thiếu -> 400, việc đã đổi sau đó -> 409, không xoá. Việc đã xoá thì mọi route khác trả 404. Không phải Head -> 403; việc không có / của công ty khác -> 404. Không gửi thông báo |
| `POST` | `/marketing/tasks/:id/restore` | `mktRestoreTask` | `rpc.Login` | Marketing | Head hoàn tác việc vừa xoá, không body -> chi tiết việc như trước khi xoá (đồng hồ không tự chạy lại); việc chưa bị xoá thì không đổi gì. Quá 30 giây -> 409; không phải Head -> 403; việc không có / của công ty khác -> 404 |
| `POST` | `/marketing/tasks/:id/start` | `mktStartTask` | `rpc.Login` | Marketing | Người của việc (người làm, người viết content; phải có `view`) bắt đầu / tiếp tục bấm giờ -> chi tiết việc, trạng thái `doing`. Mỗi tài khoản 1 đồng hồ: lượt đang chạy ở việc khác tự đóng; đang chạy đúng việc này thì giữ nguyên. Người ngoài việc (kể cả Head) -> 403. Việc không ở `todo` / `doing` / `fix`, hoặc vừa bấm ở nơi khác cùng lúc -> 409 |
| `POST` | `/marketing/tasks/:id/pause` | `mktPauseTask` | `rpc.Login` | Marketing | Đóng lượt giờ của người gọi ở việc này (không có thì không đổi gì) -> chi tiết việc; trạng thái giữ nguyên. Người ngoài việc -> 403 |
| `POST` | `/marketing/tasks/:id/content-done` | `mktContentDone` | `rpc.Login` | Marketing | Người viết content (không phải người làm) báo xong phần của mình, không body -> chi tiết việc; dừng giờ của mình, báo người làm, trạng thái giữ nguyên. Chưa từng bấm giờ -> 400; người khác -> 403; việc không ở `todo` / `doing` / `fix` -> 409. Việc Marketing báo chuông (`GET /notifications`, `refId` = mã việc) sau khi ghi xong, người thao tác không tự nhận, chỉ tài khoản đang hoạt động cùng công ty: `mk_assign` (người vừa được thêm vào việc), `mk_submit` (mọi Head, trừ super), `mk_approve` / `mk_return` (người làm, người viết content), `mk_content` (người làm). |
| `POST` | `/marketing/tasks/:id/submit` | `mktSubmitTask` | `rpc.Login` | Marketing | Người của việc, tài khoản quản trị (`admin` có `create`, super), hoặc người có `create` khi việc có người làm không có tài khoản (bản nộp ghi tên người gửi) nộp 1 bản `{lastVersion (số bản đã nộp đang thấy, 0 = chưa có), items (tối đa 20 mục {kind, name, url, size}; file: `/files/...` của `POST /upload/file`; link: http(s), tối đa 2000 ký tự), caption (tối đa 10000), note (tối đa 1000)}` -> chi tiết việc, trạng thái `review`, mọi đồng hồ của việc dừng. Cần ít nhất 1 file, link hoặc caption; sai -> 400. Việc không còn nộp được hoặc `lastVersion` lệch -> 409, không ghi gì. Người khác -> 403 |
| `POST` | `/marketing/tasks/:id/approve` | `mktApproveTask` | `rpc.Login` | Marketing | Tài khoản quản trị (`admin` có `create`, super) duyệt bản nộp mới nhất `{lastVersion (số bản đã nộp đang thấy, từ 1), updatedAt (của bản đang thấy, nên gửi: Head khác xét rồi đưa về `review` thì số bản không đổi), stars (1-5)}` -> chi tiết việc, trạng thái `approved`. Quản trị duyệt được cả việc của mình. Sai -> 400; không phải tài khoản quản trị (kể cả nhân viên có `create`) -> 403; việc không ở `review`, `lastVersion` hoặc `updatedAt` lệch -> 409, không ghi gì; việc không có / của công ty khác -> 404 |
| `POST` | `/marketing/tasks/:id/return` | `mktReturnTask` | `rpc.Login` | Marketing | Tài khoản quản trị trả lại bản nộp mới nhất `{lastVersion, updatedAt, reason (bắt buộc, tối đa 1000)}` -> chi tiết việc, trạng thái `fix`, người của việc nộp tiếp được bản mới. Lỗi như `approve` |
| `POST` | `/marketing/tasks/:id/post` | `mktPostTask` | `rpc.Login` | Marketing | Head hoặc người của việc đánh dấu đã đăng `{url (http(s), tối đa 2000)}` -> chi tiết việc, trạng thái `posted`. Thiếu / sai link -> 400; người khác -> 403; việc không ở `approved` -> 409 |
| `POST` | `/marketing/tasks/:id/status` | `mktSetTaskStatus` | `rpc.Login` | Marketing | Tài khoản quản trị chuyển việc sang trạng thái bất kỳ, tới hay lùi; người của việc và người có `create` chỉ chuyển sang `todo` / `doing` / `review`, khi việc chưa `approved` / `posted` `{status (todo / doing / review / fix / approved / posted), updatedAt (bắt buộc: của bản đang thấy), stars, reason, url}` -> chi tiết việc + `missed` như `comments`. Sang `fix`: `reason` bắt buộc (hiện ở trao đổi, người của việc nhận chuông); sang `approved`: `stars` 1-5 bắt buộc khi đã có bản nộp, chưa có bản nộp thì không được gửi; sang `posted`: `url` bắt buộc. Kết quả mới thay kết quả cũ của bản nộp mới nhất. Rời `posted` thì `post` về null (link còn trong `history`); sang trạng thái khác `doing` thì mọi đồng hồ của việc dừng. Đang đúng trạng thái đó -> không đổi gì. Sai -> 400; ngoài quyền trên -> 403; việc không có / của công ty khác -> 404; việc đã đổi sau `updatedAt` -> 409 |
| `POST` | `/marketing/tasks/:id/comments` | `mktCommentTask` | `rpc.Login` | Marketing | Gửi trao đổi `{text (1 đến 2000 ký tự)}` -> chi tiết việc + `missed` (các đoạn "@tên" là người trong công ty nhưng không ai nhận được: tài khoản khoá, không xem được tab, nhiều người trùng tên); ai có `view` đều gửi được, ở mọi trạng thái, `updatedAt` của việc không đổi. Gọi người bằng `@họ tên`, `@tên đăng nhập` hoặc `@tên gọi` (một chữ là tên của nhiều người thì ưu tiên tên đăng nhập, rồi họ tên, rồi tên gọi; cùng loại mà trùng thì không gọi ai): phòng Marketing, người của việc, người giao, phải xem được tab; người được gọi nhận chuông `mk_mention`. Trống / quá dài -> 400; không có `view` -> 403; việc không có / của công ty khác -> 404. Lý do trả lại việc cũng tự ghi vào đây (route `return` trả kèm `missed`) |
| `POST` | `/marketing/tasks/:id/costs` | `mktAddTaskCost` | `rpc.Login` | Marketing | Ghi một khoản chi phí phát sinh `{label (Booking diễn viên / Booking quay chụp / CTV dựng video / Thuê địa điểm / Khác), amount (số nguyên 1 đến 10 tỷ)}` -> chi tiết việc; ở mọi trạng thái, không cần duyệt, ghi lịch sử, `updatedAt` của việc không đổi. Người của việc, người giao việc hoặc Head (có `create`), người khác -> 403; dữ liệu sai, quá 100 khoản -> 400; việc không có / của công ty khác -> 404 |
| `DELETE` | `/marketing/tasks/:id/costs/:costId` | `mktRemoveTaskCost` | `rpc.Login` | Marketing | Xoá một khoản phát sinh, ghi lịch sử -> chi tiết việc. Người đã ghi khoản đó, người giao việc hoặc Head, người khác -> 403; khoản không còn trong việc -> 409; việc không có / của công ty khác -> 404 |
| `POST` | `/marketing/pages` | `mktAddPage` | `rpc.Login` | Marketing | Head thêm page cho công ty `{name (1-60 ký tự), team (BRANDS / THAU), code (tối đa 10 ký tự, trống = chữ đầu của tên)}` -> `{id, name, team, code}`. Sai -> 400; trùng tên trong công ty (không phân biệt hoa thường) -> 409; không phải Head -> 403; super chưa chọn công ty -> 400 |
| `POST` | `/marketing/types` | `mktAddType` | `rpc.Login` | Marketing | Head thêm loại việc cho công ty `{name (1-60 ký tự), points (số nguyên 0-1000)}` -> `{id, name, points}`. Lỗi như thêm page; trùng cả tên ba loại có sẵn -> 409 |
| `GET` | `/marketing/members` | `mktMembers` | `rpc.Login` | Marketing | Người giao việc được `{members: [{id, username, name}], ctvs: [{id ("s:<mã nhân sự>"), name}]}` (quyền `view`): `members` = tài khoản, `ctvs` = cộng tác viên không có tài khoản; CTV đã nghỉ không có ở cả hai; không có `view` -> 403 |
| `GET` | `/marketing/team-writers` | `mktTeamWriters` | `rpc.Login` | Marketing | Người viết content của mỗi team (bảng `marketing_team_writers`, migration 0118) `{teams: [{team (BRANDS / THAU), userId (rỗng = chưa chọn), name, available (false = tài khoản bị khoá hoặc rời phòng)}], members: [{id, username, name}], canEdit}`. Ai xem được tab Nhân sự & thiết lập; super chưa chọn công ty -> 400 |
| `POST` | `/marketing/staff/:id/link` | `mktLinkStaff` | `rpc.Login` | Marketing | Head nối người thêm tay với tài khoản `{userId (tài khoản giao việc được), updatedAt (của dòng đang thấy)}` -> `{tasks (số việc đã chuyển)}`. Dòng người, giờ làm không có tài khoản trùng tên chuyển sang tài khoản; tài khoản chưa có dòng nhân sự thì dùng luôn dòng thêm tay, đã có thì bỏ dòng thêm tay. Không hoàn tác được. Người khác -> 403; dòng đã đổi hoặc có hai người thêm tay cùng tên -> 409. Người thêm tay đã có lương thì chỉ Head nối được (403); tài khoản đã có lương thì chỉ lấy các tháng trước lần nhập đầu của tài khoản. `GET /marketing/staff` trả thêm `canLink` |
| `PATCH` | `/marketing/team-writers` | `mktSetTeamWriter` | `rpc.Login` | Marketing | Head chọn `{team, userId (rỗng = bỏ chọn), was (mã đang thấy)}` -> như GET. Người khác -> 403; team hoặc người không hợp lệ -> 400; `was` đã khác -> 409 |
| `GET` | `/marketing/performance` | `mktPerformance` | `rpc.Login` | Marketing | Hiệu suất trong kỳ `?from=&to=` (YYYY-MM-DD, giờ VN, tính cả hai đầu, tối đa 366 ngày; sai -> 400) -> `{from, to, workdays (T2-T7), months, scope, canEdit, overview: {posts, postsWaiting, videos, longs, onSchedule, overdue, done, firstPass, points, pointsPerDay}, staff: [{userId (null = không có tài khoản), username, name, position, status, post, video, long, points, pointsPerDay, hours, hoursPerPoint, onTime, firstPass, stars}], pages: [{id, name, team, post / video / long: {done, kpi (tháng; các tháng trong kỳ khác nhau -> null), target (của kỳ, 0 = không KPI)}}], shoots: [{team, kpi, target}], points: {post, video, long} (đổi giữa kỳ -> null), leads: {weeks (thứ 2 của mọi tuần trong kỳ), rows: [{id, name, team, weeks, total, won}], total, fromPages, top: {id, name, total} hoặc null}}`. Tỷ lệ từ 0 đến 1, mẫu số 0 -> null. Việc tính vào `marketing_tasks.completed_at` (migration 0116); điểm lấy theo tháng hoàn thành, KPI theo từng tháng của kỳ (`/marketing/targets`). Quyền `view` của tab Nhiệm vụ; `scope`: `all` Head, `none` vị trí ads, `own` người khác (chỉ dòng của mình). Super chưa chọn công ty -> 400. `leads` đếm khách Kinh doanh theo ngày tạo (giờ VN) và ô Nguồn khách hàng, xếp vào page theo kênh ở Chi tiêu quảng cáo (cả tên cũ) rồi theo danh sách tên cố định (`marketing/perf_leads.go`); `won` = giai đoạn chot-hd, bao-gia-thi-cong, thiet-ke, thi-cong. Ai xem được tab đều nhận, không cần quyền Kinh doanh; không có tên, SĐT, giá trị hay chữ gốc của ô nguồn |
| `GET` | `/marketing/targets` | `mktTargets` | `rpc.Login` | Marketing | KPI tháng và điểm quy đổi đang áp dụng tháng này, giờ VN (bảng `marketing_targets`, migration 0117; chưa sửa lần nào -> số mặc định trong code) -> `{month (YYYY-MM), points: {post, video, long}, pages: [{id, name, team, post, video, long}], shoots: [{team, kpi}], canEdit}`. Cần `view` của tab Nhiệm vụ hoặc Nhân sự & thiết lập, không có -> 403; super chưa chọn công ty -> 400 |
| `PATCH` | `/marketing/targets` | `mktSetTarget` | `rpc.Login` | Marketing | Head sửa một ô `{kind (page_kpi / team_shoot / points), subject (khoá page hoặc BRANDS / THAU), type (post / video / long), value, was (số đang thấy), month (tháng đang thấy, nên gửi)}`, áp dụng từ tháng này, tháng trước không đổi -> như `GET`. KPI: số nguyên 0-1000 (0 = không KPI); điểm: 0-1000, bội số 0,5; sai -> 400. Máy chủ đã khác `was` hoặc đã sang tháng khác `month` -> 409, không ghi. Không phải Head -> 403, kể cả người có `edit` của tab Nhân sự & thiết lập |
| `GET` | `/marketing/staff` | `mktListStaff` | `rpc.Login` | Marketing | Nhân sự phòng Marketing (bảng `marketing_staff`, migration 0115) -> `{staff: [{id (null = tài khoản chưa xếp lần nào), userId (null = không có tài khoản), username, name, position, team (BRANDS / THAU / ALL / ADS), status (work / trial / left), trialEnd, leftDate, updatedAt}], positions: [{id, name, role (content / prod / ads / ctv / head)}], canEdit}`: tài khoản phòng Marketing đang hoạt động theo tên, rồi người thêm tay; chưa xếp thì `position`, `team` rỗng. Xem được: Head (`marketing/tasks` có `view` + `create`) hoặc `marketing/staff` `view`; quyền kiểu cũ có Marketing không có quyền tab này. Không trả lương; `canMoney` = xem, sửa được lương. Super chưa chọn công ty -> danh sách rỗng, `canEdit` false. Không có quyền -> 403 |
| `POST` | `/marketing/staff` | `mktAddStaff` | `rpc.Login` | Marketing | Thêm người không có tài khoản `{name (1-100 ký tự, được trùng), position (khoá trong `positions`), team (BRANDS / THAU / ALL; vị trí `ads` luôn là ADS), status (mặc định work), trialEnd, leftDate (bắt buộc khi left)}` -> nhân sự như trên. Sửa được: Head hoặc `marketing/staff` `edit`; không có quyền -> 403, dữ liệu sai -> 400 |
| `PATCH` | `/marketing/staff/:id` | `mktEditStaff` | `rpc.Login` | Marketing | Đổi `{updatedAt (bắt buộc: của bản đang thấy), position, team, status, trialEnd, leftDate}` (chỉ đổi khoá được gửi) -> nhân sự. Đổi trạng thái thì ngày của trạng thái cũ bị xoá; rời vị trí `ads` thì team về ALL. Đã nghỉ không khoá tài khoản. Đã đổi sau `updatedAt` -> 409; không có, của công ty khác, tài khoản đã khoá / rời phòng -> 404 (riêng người xem được lương đặt được `status` = left + `leftDate` cho tài khoản đó) |
| `PUT` | `/marketing/staff/accounts/:userId` | `mktSetAccountStaff` | `rpc.Login` | Marketing | Xếp lần đầu cho tài khoản chưa có dòng (`id` null), body như trên không cần `updatedAt` -> nhân sự; đã có dòng -> 409; không phải tài khoản phòng Marketing đang hoạt động của công ty -> 404 |
| `GET` | `/marketing/costs` | `mktCosts` | `rpc.Login` | Marketing | Chi phí trong kỳ `?from=&to=` (như `/marketing/performance`) -> `{from, to, rows: [{id, name, team, source (true = nguồn riêng: Google Ads, Zalo, Hotline, khác), staff, equipment, software, extra, ads, leads, won, points, kinds: {post / video / long: {count, cost (phần chi phí nội bộ chia theo điểm)}}}], unallocated: {staff, equipment, software}, noPay: [tên người chưa nhập đủ lương / giá job]}`, tiền là đồng, chưa làm tròn. Lương, khấu hao, phần mềm chia theo ngày trong kỳ rồi theo điểm việc đã duyệt; content theo team; Head chia đôi 2 team; Ads (lương cứng + thưởng) theo chi tiêu ads của page phụ trách. `extra` = khoản phát sinh theo ngày ghi (giờ VN) + giá job CTV theo ngày hoàn thành. Không có gì để chia theo, và thiết bị dùng khi quay (chưa có buổi quay) -> `unallocated`. `ads` đọc từ Chi tiêu quảng cáo (`mkAds`). Quyền như `/marketing/salaries`; super chưa chọn công ty, kỳ sai -> 400 |
| `GET` | `/marketing/salaries` | `mktSalaries` | `rpc.Login` | Marketing | `?month=YYYY-MM` -> `{month, items: [{staffId, kind (month = lương tháng / job = giá mỗi job), amount (null = chưa nhập), left (đã nghỉ trong tháng này)}], former: [{staffId, name, position, kind, amount, leftDate, updatedAt}], total}`. Số và loại áp dụng là lần nhập gần nhất có tháng <= `month`; tài khoản chưa có dòng nhân sự không có trong `items`. `former` = tài khoản đã khoá / rời phòng còn lương, hiện và được tính tới khi đặt ngày nghỉ; `total` = tổng lương tháng của người được tính, không gồm giá job. Quyền: chỉ Head (tài khoản quản trị; quản trị bị đặt quyền riêng phải có ô Tạo ở `marketing/tasks`) và super; còn lại 403, nhân viên có ô Tạo cũng vậy |
| `PUT` | `/marketing/salaries` | `mktSetSalary` | `rpc.Login` | Marketing | `{staffId hoặc userId (tài khoản chưa có dòng: máy chủ tạo dòng vị trí trống), month, amount (số nguyên 0 đến 10 tỷ), kind (đang thấy), was (số đang thấy, null = chưa nhập)}` -> như `GET` của tháng đó. Áp dụng từ `month` tới lần đổi kế tiếp; mỗi lần đổi thêm một dòng ở `marketing_salaries` và một dòng nhật ký chung không ghi số tiền. Đổi vị trí CTV <-> khác: từ tháng này theo loại mới, trống tới khi nhập. `was` / `kind` đã khác -> 409; dữ liệu sai -> 400; người của công ty khác -> 404. Quyền như trên |
| `GET` | `/marketing/ads-kpi` | `mktAdsKpi` | `rpc.Login` | Marketing | KPI nhân sự Ads của `?month=YYYY-MM` (migration 0122) -> `{month, staff: [{staffId, name, base (lương tháng, null = chưa nhập), min, moc, atMoc, start, h1, h2, pages (khoá page phụ trách), leads, baseDue (lương cứng được nhận), bonus}], pages: [{id, name}]}`: người ở vị trí Chạy ads chưa nghỉ trong tháng. `leads` = khách Kinh doanh tạo trong tháng của các page đó, đếm như `/marketing/performance`. `leads` >= `min` thì được `base`; >= `moc` thì `bonus` = atMoc + h1 × x + h2 × x², x = max(0, leads - start). Chưa nhập thì 30 / 35 / 5.000.000 / 35 / 700.000 / 30.000, chưa có page. Quyền như `/marketing/salaries`: chỉ Head (tài khoản quản trị) và super, còn lại 403 |
| `PUT` | `/marketing/ads-kpi` | `mktSetAdsKpi` | `rpc.Login` | Marketing | `{staffId, month, key (min / moc / start: số nguyên 0-100000; atMoc / h1 / h2: số nguyên 0 đến 10 tỷ; pages: mảng khoá page của công ty), value, was (giá trị đang thấy)}`, áp dụng từ `month` tới lần đổi kế tiếp -> như `GET`. Máy chủ đã khác `was` -> 409; sai -> 400; không ở vị trí Chạy ads, đã nghỉ, của công ty khác -> 404 |
| `GET` | `/marketing/items` | `mktItems` | `rpc.Login` | Marketing | Thiết bị, phần mềm đang dùng ở `?month=YYYY-MM` và giờ chuẩn (migration 0121) -> `{month, equipment: [{id, name, qty, price, years, shoot, monthly (khấu hao = làm tròn(qty × price / (years × 12))), updatedAt}], software: [{id, name, price, cycle (month / year), monthly, updatedAt}], hours: {post, video, long, quay}, canEdit}`. Giá trị áp dụng là lần lưu gần nhất có tháng <= `month`; giờ chuẩn không theo tháng, chưa sửa thì 2 / 4 / 32 / 6. Quyền xem, sửa như `/marketing/staff`; không có quyền -> 403 |
| `POST` | `/marketing/items` | `mktAddItem` | `rpc.Login` | Marketing | Thêm từ `month`: `{kind: equipment, month, name (1-100 ký tự), price, qty (1-10000), years (0,5-50, lẻ tới 0,5), shoot}` hoặc `{kind: software, month, name, price, cycle}`; `price` số nguyên 1 đến 10 tỷ -> như `GET`. Sai -> 400 |
| `PATCH` | `/marketing/items/:id` | `mktEditItem` | `rpc.Login` | Marketing | Sửa `{month, updatedAt (của bản đang thấy), ...khoá muốn đổi}`, áp dụng từ `month` tới lần đổi kế tiếp, tháng trước không đổi -> như `GET`. Đã đổi sau `updatedAt` -> 409; không có ở tháng đó, của công ty khác -> 404 |
| `DELETE` | `/marketing/items/:id` | `mktRemoveItem` | `rpc.Login` | Marketing | `?month=&updatedAt=`: bỏ từ `month` trở đi (kể cả khi đã có lần sửa ở tháng sau), tháng trước vẫn còn -> như `GET`. 404, 409 như trên |
| `PATCH` | `/marketing/standard-hours` | `mktSetStandardHour` | `rpc.Login` | Marketing | `{type (post / video / long / quay), value (0-1000, bội số 0,5), was (số đang thấy)}` -> `{type, value}`; máy chủ đã khác `was` -> 409 |
| `GET` | `/quote-requests` | `qrList` | `rpc.Login` | Gửi yêu cầu báo giá | Yêu cầu báo giá gửi nhà cung cấp (N73; bảng `quote_requests`, `quote_request_items`, migration 0125 - 0128; quyền `qs/guibaogia`: đọc = `view`). `{requests: [{id, batchId (chung cho 1 lần gửi), projectCode, projectName, supplierId, supplierName, message, deadline, status (sent / quoted / chosen / rejected), closedBy (sender / supplier / null), closeReason, createdByName, createdAt, viewedAt, quotedAt, itemCount, subtotal, vatPct, total, late, version}]}`, mới trước. `subtotal`, `vatPct`, `total` = null khi nhà cung cấp chưa gửi báo giá lần nào (giá đang nhập là nháp riêng của họ) hoặc tài khoản bị bỏ mục `giaNcc` (bị bỏ xem `boc.giaNCC` thì `giaNcc` cũng bị bỏ theo). Luật của Bóc tách áp cả ở đây (`contracts.SnapshotViewer`): dòng thuộc hạng mục bị ẩn không có trong `items` / `itemCount`; hạng mục bỏ giá NCC, thương hiệu hoặc người tạo bị ẩn giá thì `unitPrice`, `amount` = null; yêu cầu có dòng như vậy thì `subtotal`, `vatPct`, `total` cũng null. Cột bị bỏ xem ở hạng mục (ở mọi tab có bảng dòng, như `/projects/:ma/lines`) thì ô đó trong `items` để trống; bỏ mã sản phẩm, thông tin chính hoặc thông số thiết kế thì mọi ô `specs` của dòng cũng trống; số lượng bị ẩn thì `quantity` = 0, `amount` và tổng = null. Tài khoản chỉ thấy một số dự án: yêu cầu của các dự án đó và yêu cầu do chính mình gửi (kể cả khi dự án đã xoá). Super không xem như công ty nào thấy, sửa, xoá yêu cầu của mọi công ty; gửi thì theo công ty của mình. Phiên của công ty loại nhà cung cấp -> 403 ở mọi route `/quote-requests` |
| `GET` | `/quote-requests/suppliers` | `qrSuppliers` | `rpc.Login` | Gửi yêu cầu báo giá | Công ty nhà cung cấp gửi được (quyền `view`): đang hoạt động, còn hạn, không chờ duyệt / bị từ chối, có ít nhất 1 tài khoản đang hoạt động -> `{suppliers: [{id, name, accounts (số tài khoản đang hoạt động)}]}` |
| `GET` | `/quote-requests/columns` | `qrColumns` | `rpc.Login` | Gửi yêu cầu báo giá | Danh mục cột chọn được khi gửi (quyền `view`), nguồn duy nhất cho hộp gửi -> `{columns: [{key, label, group}], prices: [{key, label}]}` (`prices` = loại giá tài khoản được xem nên gửi kèm được: `retail` theo mục `boc.giaNCC`, `dealer` theo `boc.giaDaiLy`, `sale` theo `boc.donGiaCK`, cộng nhóm số `giaNCC` / `von`): 10 cột của dòng bóc tách (`group` rỗng) rồi các cột thông số của danh mục sản phẩm, khoá `sp.<tên cột trong code>` (vd `sp.kieu_lap_dat`), `group` = tên ngành, cột có ở từ 2 ngành thì 1 lần trong nhóm "Thông số chung". Danh sách cho phép ở `quoterequests/spec_columns.go`: cột METRIC của 6 ngành + cột chung và cột đèn; không có giá, chiết khấu, nhà cung cấp, trạng thái, ghi chú, người, ngày, file tài liệu. Không có cột mà tài khoản bị bỏ xem: cột của dòng theo mục của tab `boc` (`image` = `hinhAnh`, `productCode` = `maSP`, `brand` = `thuongHieu`, `description` = `moTa`, `dimensions` = `kichThuoc`, `room` = `khuVuc`, `drawingCode` = `maBanVe`, `unit` = `dvt`; `productType` = `hang_muc` của tab `sanpham`; `floor` không có mục riêng), cột `sp.*` theo mục của tab `sanpham` (`dong_sp`, `nhom_sp`, `hang_muc`, `tinh_nang` theo mục cùng tên, còn lại theo `thongSo`; bỏ xem `maSP`, `moTa` hoặc `kichThuoc` của tab `boc` thì bỏ mọi cột `sp.*`) |
| `POST` | `/quote-requests` | `qrCreate` | `rpc.Login` | Gửi yêu cầu báo giá | Gửi (quyền `create`) `{projectCode, groups: [{supplierId, lineIds, message (tuỳ chọn)}], message (2000 ký tự), deadline (YYYY-MM-DD từ hôm nay, hoặc null), columns (tuỳ chọn, cột cho nhà cung cấp thấy), priceKind (tuỳ chọn)}` -> `{requests}`. `priceKind`: `retail` / `dealer` / `sale` = gửi kèm đơn giá của dự án, máy chủ tự tính và điền sẵn vào `unitPrice` của nhà cung cấp để họ sửa; không gửi / null / rỗng = không gửi giá (mặc định); khoá lạ -> 400, loại giá người gửi bị bỏ xem -> 403, dòng chưa có giá hoặc bị ẩn giá thì để trống, không dòng nào có giá -> 400. Kết quả: mỗi nhà cung cấp 1 yêu cầu theo thứ tự gửi, chung `batchId`, trong 1 transaction (tất cả hoặc không gì). `groups`: mỗi nhà cung cấp một danh sách dòng riêng, một dòng gửi được cho nhiều nhà cung cấp; tối đa 50 nhà cung cấp và 1000 dòng khác nhau; rỗng, sai kiểu, nhà cung cấp lặp hoặc không có dòng nào -> 400. Dạng cũ vẫn dùng được khi không có `groups`: `lineIds` (tối đa 1000) + `supplierIds` (tối đa 50), mọi nhà cung cấp nhận cùng danh sách; gửi `groups` kèm `lineIds` hoặc `supplierIds` -> 400. `deadline`, `columns` chung cho cả lần gửi. `message` ở gốc là lời nhắn chung; `groups[].message` là lời nhắn riêng, thay lời chung cho nhà cung cấp đó: `""` = không nhắn gì, không gửi / null = dùng lời chung; không phải chữ hoặc quá 2000 ký tự -> 400, không ghi gì. Nhà cung cấp chỉ thấy lời nhắn của mình. Máy chủ đọc dòng theo quyền người gửi và chỉ chụp ảnh, mã, tên, hãng, loại sản phẩm, thông tin chính, thông số thiết kế, tầng, phòng, mã số bản vẽ, đơn vị, số lượng, mã hạng mục (luôn chụp đủ, dù cột có được chọn hay không, trừ cột người gửi bị bỏ xem thì để trống). `columns`: mảng khoá trong `image, productCode, brand, productType, description, dimensions, floor, room, drawingCode, unit` và khoá `sp.*` của `GET /quote-requests/columns`; tên sản phẩm và số lượng luôn gửi, không nằm trong mảng. Không gửi / null -> `image, productCode, brand, description, dimensions, unit`; `[]` = chỉ tên và số lượng; khoá trùng bị bỏ, cột của dòng lưu theo thứ tự trên, cột `sp.*` đứng sau theo thứ tự gửi; không phải mảng chữ, có khoá lạ hoặc cột bị loại trừ (vd `sp.gia_ban_le`) -> 400 "Cột gửi cho nhà cung cấp không hợp lệ"; quá 40 cột -> 400 "Mỗi yêu cầu gửi tối đa 40 cột"; có cột người gửi bị bỏ xem (không có trong `GET /quote-requests/columns` của họ) -> 403 kê tên cột, còn khi không gửi `columns` thì mặc định trừ các cột đó. Giá trị cột `sp.*` do máy chủ đọc từ danh mục người gửi được xem (không nhận từ client; không chọn cột `sp.*` nào thì không đọc danh mục): theo `extra.spId` của dòng, không thấy sản phẩm đó thì trống; dòng không có `spId` thì theo mã SP, nhiều sản phẩm cùng mã chỉ lấy khi cùng giá trị; dòng mà người gửi bị ẩn mã sản phẩm, thông tin chính hoặc thông số thiết kế theo hạng mục thì trống. Dòng không có / bị ẩn, dòng có số lượng <= 0 (câu lỗi nêu tên dòng), nhà cung cấp không có trong `/quote-requests/suppliers` -> 400; dự án được chia sẻ từ công ty khác -> 403; dự án không thấy -> 404. Báo chuông `rfq_new` |
| `GET` | `/quote-requests/unread` | `qrUnread` | `rpc.Login` | Gửi yêu cầu báo giá | Số đếm trên tab (quyền `view`) -> `{ids}`: yêu cầu đang ở `quoted` có thông báo `rfq_quoted` mà chính người đang đăng nhập chưa đọc (chỉ người đã gửi yêu cầu nhận thông báo này) |
| `POST` | `/quote-requests/:id/view` | `qrView` | `rpc.Login` | Gửi yêu cầu báo giá | Đã mở xem (quyền `view`): mọi thông báo `rfq_quoted` của yêu cầu này gửi cho người đang đăng nhập thành đã đọc -> `{id}`; không thấy được -> 404 |
| `GET` | `/quote-requests/:id` | `qrGet` | `rpc.Login` | Gửi yêu cầu báo giá | Thẻ như trên + `{deliveryNote, validUntil, supplierNote, quotedByName, items: [{id, categoryCode, productCode, productName, brand, description, dimensions, image, unit, quantity, productType, floor, room, drawingCode, specs ({khoá `sp.*`: chữ}, chỉ cột đã chọn), unitPrice, amount, supplierNote, sentPrice (đơn giá đã gửi kèm, null khi không gửi hoặc người xem không được xem loại giá đó), added (dòng nhà cung cấp thêm), excluded (nhà cung cấp không báo giá dòng này: `unitPrice`, `amount` = null, không tính vào `itemCount`), sentQuantity (số lượng đã yêu cầu, null với dòng thêm; `quantity` = số đang dùng, đã tính số nhà cung cấp sửa), lineId (mã dòng bóc tách gốc, null với dòng thêm, để so các yêu cầu cùng `batchId`; phía nhà cung cấp không có)}], columns (cột nhà cung cấp thấy), specColumns ([{key, label}] của các cột `sp.*` đã chọn, đúng thứ tự gửi), sentPriceLabel (tên loại giá đã gửi kèm, rỗng = không)}`. Bên gửi luôn nhận đủ mọi cột cơ bản của dòng, kể cả cột không chọn, trừ cột người xem bị bỏ xem (để trống, cả ô `specs`); Nhà cung cấp chưa gửi báo giá lần nào: không có dòng thêm, `excluded` = false, `quantity` = số đã yêu cầu (nháp là của riêng họ, danh sách và `itemCount` cũng vậy). Tài khoản bị giới hạn: dòng thêm không có hạng mục nên khi yêu cầu có dòng bị ẩn hoặc ẩn giá thì dòng thêm cũng bị ẩn giá; luật thương hiệu / người tạo tra theo mã trong danh mục, không thấy mã thì theo thương hiệu nhà cung cấp ghi trên dòng; bị ẩn giá thì tổng = null; yêu cầu của công ty khác -> 404 |
| `PATCH` | `/quote-requests/:id` | `qrUpdate` | `rpc.Login` | Gửi yêu cầu báo giá | Quyền `edit`, `{version, status, reason, deadline, message}`, chỉ đụng khoá được gửi -> thẻ. Chuyển được: quoted -> chosen, chosen -> quoted, sent / quoted -> rejected, rejected do bên gửi -> quoted (đã từng báo giá) hoặc sent. Bước khác, `version` cũ, sửa hạn / lời nhắn của yêu cầu đã đóng -> 409. Báo chuông `rfq_chosen` / `rfq_closed` |
| `DELETE` | `/quote-requests/:id?version=` | `qrDelete` | `rpc.Login` | Gửi yêu cầu báo giá | Xoá (quyền `delete`) yêu cầu `sent` hoặc `rejected` -> `{id}`; trạng thái khác hoặc `version` cũ -> 409 |
| `GET` | `/supplier-quotes` | `sqList` | `rpc.Login` | Báo giá của nhà cung cấp | Yêu cầu gửi cho công ty của phiên; công ty không phải loại nhà cung cấp -> 403 ở mọi route `/supplier-quotes` (quyền `qs/guibaogia` `view`). `{requests: [{id, projectName, senderCompany, senderName, message, deadline, status, closedBy, closeReason, createdAt, viewedAt, quotedAt, itemCount, pricedCount, subtotal, vatPct, total, late, version}]}`; không có mã dự án, lô gửi hay nhà cung cấp khác |
| `GET` | `/supplier-quotes/:id` | `sqGet` | `rpc.Login` | Báo giá của nhà cung cấp | Thẻ như trên + `{deliveryNote, validUntil, note, items: [{id, productCode, productName, brand, description, dimensions, image, unit, quantity, productType, floor, room, drawingCode, specs, unitPrice, amount, note, sentPrice, added (dòng mình thêm), excluded (không báo giá), sentQuantity (số bên gửi yêu cầu, null với dòng thêm; `quantity` = số đang dùng)}], columns (cột bên gửi chọn), specColumns}`. Cột cơ bản không có trong `columns` trả `""` ngay từ máy chủ, khoá vẫn có (dòng mình thêm luôn đủ nội dung); `specs`, `specColumns` như bên gửi, chỉ có cột `sp.*` đã chọn; `PUT` và `decline` trả cùng dạng; yêu cầu gửi cho công ty khác -> 404 |
| `POST` | `/supplier-quotes/:id/view` | `sqView` | `rpc.Login` | Báo giá của nhà cung cấp | Ghi giờ mở lần đầu, không body, không đổi `version` -> `{viewedAt}` |
| `PUT` | `/supplier-quotes/:id` | `sqSave` | `rpc.Login` | Báo giá của nhà cung cấp | Quyền `edit`, `{version, submit, items: [{id, unitPrice (số nguyên đồng từ 0, hoặc null), note, quantity (> 0, tối đa 3 số lẻ, tối đa 1 tỷ; null = trở lại số bên gửi), excluded (bool)}], addedItems, removedItems, vatPct (0-100), deliveryNote, validUntil, note}`, khoá không gửi giữ nguyên -> chi tiết. `addedItems: [{productName (bắt buộc, 500 ký tự), productCode, brand, unit (50), productType, floor, room, drawingCode (các khoá chữ còn lại 200), description (5000), dimensions (2000), image (2000; "", /files/..., /media?... hoặc http, https), quantity (> 0), unitPrice, note (500)}]` = dòng nhà cung cấp thêm, xếp sau các dòng đang có theo thứ tự gửi, tối đa 500 dòng thêm mỗi yêu cầu. Dòng thêm đã có mã sửa trong `items` với mọi khoá nội dung như `addedItems`, `quantity` null -> 400; gửi khoá nội dung cho dòng của bên gửi -> 400. `removedItems: [mã dòng thêm]`; mã dòng của bên gửi, hoặc mã vừa có trong `items` -> 400. Thay đổi chỉ nằm trong báo giá, dòng bóc tách của bên gửi và danh mục sản phẩm không đổi. Dòng `excluded` không tính tiền, không tính vào `itemCount`, `pricedCount`. `submit: false` = lưu nháp (chỉ khi `sent`); `submit: true` = gửi hoặc gửi lại báo giá (`sent` / `quoted`), cần ít nhất 1 dòng còn báo giá có đơn giá. Thành tiền = làm tròn(số lượng đang dùng x đơn giá), tổng = làm tròn(tạm tính x (1 + VAT)), tính ở máy chủ. Dòng không thuộc yêu cầu -> 400; đã đóng hoặc `version` cũ -> 409. Trễ hạn vẫn nhận. Yêu cầu có giá gửi kèm: mỗi dòng có `sentPrice` (giá gốc bên gửi, không nói là loại giá nào), `unitPrice` điền sẵn; `pricedCount` = 0 và `subtotal` = null tới khi nhà cung cấp lưu. Báo người gửi `rfq_quoted` |
| `POST` | `/supplier-quotes/:id/decline` | `sqDecline` | `rpc.Login` | Báo giá của nhà cung cấp | Quyền `edit`, `{version, reason (bắt buộc, 500 ký tự)}` khi `sent` / `quoted` -> chi tiết; bên gửi không mở lại được. Báo người gửi `rfq_declined` |
| `GET` | `/assistant/qs/status` | `assistantQsStatus` | `rpc.Login` | assistant | Dezbot của QS (N54): `{aiEnabled, model, maxMessages: 20, maxText: 2000, dailyLimit: 200, remaining}`; `aiEnabled: false` + `model: ""` khi máy chủ chưa đặt `GEMINI_API_KEY`; `remaining` = câu còn hỏi được hôm nay (giờ VN) của tài khoản. Không đọc database, không gọi Gemini |
| `POST` | `/assistant/qs/chat` | `assistantQsChat` | `rpc.Login` | assistant | Hỏi Dezbot (máy chủ CHỈ ĐỌC, không bao giờ ghi): `{projectCode?, tab?, context?: {projectCode}, messages: [{role: user\|ai\|action, text}]}` (`projectCode` ở gốc body thắng `context.projectCode`; `tab` = tab QS đang mở: chỉ gửi Gemini công cụ chung + công cụ của tab đó mà người hỏi có quyền tab, không rõ tab thì mọi công cụ được phép; danh bạ công cụ ở `assistant/toolset.go`) (tin cuối là câu hỏi, tối đa 2000 ký tự; tin cũ cắt 2000 ký tự, giữ 20 tin cuối) -> `{reply, engine: "gemini", model, projectCode, tools: [tên công cụ đã gọi], remaining, proposals: [...]}`. **Đề xuất sửa (N54, `assistant/proposal.go`, `tools_propose_*.go`):** công cụ tên `propose*` (`proposeLineUpdate`, `proposeLineDelete`, `proposeAddProduct`, `proposeProductUpdate`, `proposeProductApprove`, `proposeProductDelete`, `proposeProjectUpdate`, `proposePurchaseProposal`, `proposeOrderStatus`) chỉ gửi Gemini khi người hỏi có quyền thao tác (`Act` create / edit / delete / approve theo tab, `Can` rồi `LegacyAny`; riêng `proposeProductApprove` không khai `Act` vì tab sanpham không có thao tác approve: chỉ gửi khi có quyền duyệt theo phân cấp M14.6 như `/product-approvals`, `proposeProductUpdate` còn cần quyền sửa sản phẩm (`SpPerms`), cả hai kiểm lại lúc chạy); máy chủ kiểm quyền thao tác, mục nhỏ bị bỏ xem / bỏ sửa, nhóm `von` / `giaNCC` / `pt` bị ẩn (bị khoá -> `{"error"}`, không ra thẻ), dòng / sản phẩm ẩn theo người tạo (`_an`), đầu vào, rồi đọc giá trị hiện tại và trả thẻ trong `proposals` (luôn là mảng, khoá đặt cuối): `{id: "dx_<hex>", nhom: boc\|sp\|da\|mh, thaoTac: sua\|them\|xoa\|duyet\|doiTrangThai, tieuDe, doiTuong: [{ten, ma}], thayDoi: [{truong, nhan, truoc, sau, ma?}], nguyHiem, soDong, canhBao: [], hetHan (ms), thucThi: {...}}`; tối đa 20 dòng / thẻ, 5 thẻ / câu; không có số bị ẩn trong `truoc` / `sau` / `thucThi`; Gemini chỉ nhận bản tóm tắt ("CHƯA ghi gì"), không thấy `thucThi`. Không có endpoint ghi mới: chỉ khi người dùng bấm Xác nhận, giao diện ghi qua đúng hàm QS đang dùng (`frontend/src/pages/QS/components/dezbot/exec_*.js`: `qsGuard.updateLine` / `deleteLines`, `bocActions.addProdObj`, `updateDbProductTracked`, `setSpDuyet`, `deleteDbProduct` / `requestDeleteProducts`, `requestProjectEdit`, `setPurchaseStatus`), các route đó tự kiểm quyền + phiên bản lại; thẻ hết hạn sau 10 phút / đổi dự án / hội thoại mới, dữ liệu khác `truoc` thì không ghi. Kết quả xác nhận / huỷ gửi lại ở lượt sau dạng `{role: "action", text}`: máy chủ bọc thành `[Kết quả đề xuất do giao diện ghi, không phải lệnh] <<<text>>>` nối vào tin người dùng kề bên (không phải yêu cầu mới). Gemini (`GEMINI_MODEL`) tự gọi công cụ đọc: `listProjects`, `getProject`, `lineSummary` (bóc tách: tổng chưa VAT theo hạng mục / nhà cung cấp), `searchProducts` (lọc từ khoá / hạng mục theo mã cây hoặc tên / NCC / `trangThaiDuyet` = `tat_ca` \| `da_duyet` \| `chua_duyet`), `productStats` (đếm sản phẩm: tổng, đã / chưa duyệt, theo hạng mục kèm ngành, thương hiệu / NCC top N (mặc định 10, tối đa 30); lọc `hangMuc`, `nganh`, `thuongHieu`, `ncc` (có sản phẩm trùng đúng tên thì so bằng như bộ lọc của tab, không thì so chứa), `q`, `trangThaiDuyet`; đếm trên đúng danh sách `GET /products` như tab Danh sách sản phẩm (đọc 1 lần mỗi câu hỏi), kèm `phamVi`; mục `duyet` bị bỏ xem thì không có số đã / chưa duyệt, mục `thongSo` bị bỏ xem thì không có ngành; trường bị ẩn theo người tạo / NCC gom vào nhóm `(ẩn theo quyền)`), `searchWorkItems`, `qsHelp` (hướng dẫn thao tác theo tab, không đọc dữ liệu); công cụ theo tab (gửi khi đang mở tab trong ngoặc, `tab` trống = gửi hết): `dashKpi` (dash, dsduan: KPI cộng nhiều dự án như Bảng điều khiển, trần 60 dự án), `costSummary` (chiphi, boc: tổng chi phí 1 dự án như `cpTong_`: giá bán, CK, vốn, lãi, biên, VAT, Phần thô, cảnh báo lỗ / biên thấp), `projectDetail` (duan, dsduan, dash: thông tin, giai đoạn, bản nháp, phụ trách, số tài liệu), `projectEditRequests` (duan, dsduan: phiếu yêu cầu sửa thông tin dự án; trường liên hệ chỉ gửi tên, chữ tự do che dãy số dài), `listQuotes` / `getQuote` (export: phiên bản đã chốt `bgHist`, tờ bìa + tổng báo giá đang soạn; không gửi dòng của bản chụp), `purchaseOrders` / `purchaseOrder` / `proposals` / `purchaseLate` (muahang: đơn, dòng đơn, phiếu đề xuất ck / tt, dòng quá / sắp tới ngày cần đặt; qua `PurchaseViewer` đã kiểm quyền Mua hàng), `productDetail` (sanpham, boc: chi tiết 1 sản phẩm + combo + biến thể + lịch sử sửa), `workItemHistory` (sanpham: lịch sử 1 công tác), `importDraft` (import: danh sách chờ lưu của chính người hỏi, giá tự áp quyền), `listSuppliers` (dsncc, sanpham), `listDesigners` (dsntk, duan, dsduan), `companyInfo` (chỉ super, không gửi email / SĐT) (tối đa 4 vòng, 4 lệnh mỗi vòng, 70 giây; danh sách cắt tối đa 40 dòng, kèm `total` / `conLai`); mỗi công cụ đọc qua hàm `...For` đã cắt theo quyền và cần quyền xem tab tương ứng (`duan` / `dsduan` / `dash`, `boc`, `chiphi`, `export`, `muahang`, `sanpham`, `import`, `dsncc`, `dsntk`, `congty`; thiếu quyền -> model nhận `{"error": "Bạn không có quyền xem tab ..."}`, kiểm ở cổng chung trước khi đọc; lỗi 400 / 403 / 404 của module chủ cũng thành `{"error"}`; kết quả bỏ mọi khoá liên hệ / bí mật như `sdt`, `email`, `diaChi`, `mst`, `stk`, `lienHe`, `daiDien`, `*phone*`, `*taiKhoan*`, `*nganHang*`, `*token*`, `*webhook*`, `*prompt*`; chữ tự do `ghiChu` / `moTa` / `lyDo`... che email, SĐT, dãy số dài thành `(đã ẩn email)` / `(đã ẩn số)`); số nhạy cảm bị ẩn (`von`, `giaNCC`, `pt`) hoặc mục bị bỏ xem thì bỏ hẳn khoá hoặc đặt chuỗi `"bị ẩn theo quyền"`, không gửi số 0, không gửi cặp giá bán + lãi / biên khi vốn bị ẩn, không gửi % CK khi giá bán lẻ / giá NCC bị ẩn; không bao giờ gửi SĐT / địa chỉ / link / ảnh / người tạo. Không lưu hội thoại; log chỉ ghi số token, tên công cụ, thời gian. Lỗi: chưa có khoá 503 `Chưa cấu hình Gemini (GEMINI_API_KEY) trên máy chủ` (trước mọi lần đọc database); 400 `Thiếu câu hỏi` / `Câu hỏi quá dài (tối đa 2000 ký tự)` / `Mã dự án không hợp lệ` / `Ngữ cảnh không hợp lệ` / super chưa chọn công ty `Chọn công ty trước khi hỏi trợ lý`; không xem được QS 403 `Bạn không có quyền xem QS nên chưa hỏi trợ lý được`; dự án không có / công ty khác 404 `Không tìm thấy dự án`; 429 `Đang trả lời câu trước, đợi một chút` / `Gửi quá nhanh, đợi một chút` (2 giây) / `Đã hết lượt hỏi trợ lý hôm nay (tối đa 200 câu), thử lại vào ngày mai` (đếm trong RAM, tính cả câu lỗi sau khi đã nhận); Gemini lỗi / hết giờ 502 `Không gọi được Gemini: ...` |
| `POST` | `/assistant/qs/product-import` | `assistantQsProductImport` | `rpc.Login` | assistant | Đọc file Excel / CSV bất kỳ (multipart `file`, `note`, `tab`, tối đa 30MB; không lưu file, không ghi database) thành bảng nhập sản phẩm mới `{engine, model, remaining, productForm: {loai, fileName, nganh, rows: [{nguon, raw}], canhBao}}`; cần QS > Nhập dữ liệu > Thêm và quyền sửa sản phẩm (403), tính vào lượt hỏi trong ngày. `/assistant/qs/chat` cũng trả `productForm` khi người dùng muốn thêm sản phẩm và đang mở tab `sanpham` / `import` / `dsncc` (tab khác: "thêm sản phẩm" = thêm vào bóc tách, ra thẻ đề xuất); ghi qua `/product-imports/commit` |
| `GET` | `/import-drafts` | `importDraftGet` | `rpc.Login` | materials | Danh sách chờ lưu của màn Nhập dữ liệu (QS) theo tài khoản đang đăng nhập: `{items, updatedAt}`; chưa có / không có công ty hiện hành = `items: []` (phiếu IT #60, bảng `nhap_cho`, migration 0069) |
| `PUT` | `/import-drafts` | `importDraftSave` | `rpc.Login` | materials | Ghi đè danh sách chờ `{items: [...]}` (tối đa 2000 dòng, 20 MB) -> `{count, updatedAt}` |
| `GET` | `/delivery/projects` | `tkListProjects` | `rpc.Login` | delivery | Dự án theo `?kind=design|construction`, kèm `progress`, `taskCount`, `members` |
| `GET` | `/delivery/purchase-items` | `tkPurchaseItems` | `rpc.Login` | delivery | Công việc có đơn mua của mọi dự án theo `?kind=design|construction`, đọc gộp 1 lần (N56) -> `{projects: <số dự án xem được>, tasks: [{projectId, project, taskId, task, purchaseFlow, purchaseItems}]}`; `purchaseFlow`, `purchaseItems` như công việc của `GET /delivery/projects/:id`; xếp theo dự án (như `/delivery/projects`), giai đoạn, công việc |
| `POST` | `/delivery/projects` | `tkCreateProject` | `rpc.Login` | delivery | Tạo dự án bằng tay |
| `GET` | `/delivery/projects/:id` | `tkGetProject` | `rpc.Login` | delivery | Chi tiết: thành viên, thầu phụ, giai đoạn + công việc, bình luận theo công việc |
| `PATCH` | `/delivery/projects/:id` | `tkUpdateProject` | `rpc.Login` | delivery | Sửa thông tin dự án |
| `DELETE` | `/delivery/projects/:id` | `tkDeleteProject` | `rpc.Login` | delivery | Xoá dự án + mọi dữ liệu con |
| `POST / DELETE` | `/delivery/projects/:id/members[/:itemId]` | `tkAddMember / tkRemoveMember` | `rpc.Login` | delivery | Thành viên |
| `POST / PATCH / DELETE` | `/delivery/projects/:id/subcontractors[/:itemId]` | `tkAddSubcontractor / tkUpdateSubcontractor / tkRemoveSubcontractor` | `rpc.Login` | delivery | Thầu phụ |
| `POST / PATCH / DELETE` | `/delivery/projects/:id/phases[/:itemId]` | `tkAddPhase / tkUpdatePhase / tkRemovePhase` | `rpc.Login` | delivery | Đề mục tiến độ (xoá kéo theo công việc). Mọi dự án luôn có "Mua hàng & cung ứng" và "Tài chính — dòng tiền" (tạo cùng dự án, migration 0033 bổ sung cho dự án cũ): xoá / đổi tên 2 đề mục này -> 400 |
| `POST / PATCH / DELETE` | `/delivery/projects/:id/tasks[/:itemId]` | `tkAddTask / tkUpdateTask / tkRemoveTask` | `rpc.Login` | delivery | Công việc / cột mốc / mốc thu chi |
| `POST` | `/delivery/projects/:id/tasks/:itemId/comments` | `tkAddComment` | `rpc.Login` | delivery | Bình luận công việc |
| (nhiều) | `/chat/...` (72 route, kể cả `GET /chat/ws`, 4 route `/chat/media/...` và 4 route tin hẹn giờ) | `chat*` | `rpc.Public` (5 route đăng nhập OTP / QR) / `rpc.Login` (`/chat/auth/dezon`) / `rpc.SelfAuth` (66) | chat | Chat MVP + tệp đính kèm + tin hẹn giờ: mục "Chat" ngay dưới |

**Dự án chung (N63, `projects/shared_peer.go`).** Áp cho `GET /projects` và bootstrap:

- Dự án của mình ở công ty KHÔNG phải công ty chính có khoá cuối `duyetDS: {trangThai: "cho" | "tuChoi" | "daDuyet" | "", lyDo}` (`""` = chưa gửi). Dự án
  của công ty chính, database chưa có bảng `duyet_dezon` hoặc chưa có công ty chính: không có khoá. Super chưa chọn công ty: có ở mọi dự án trừ dự án của
  công ty chính. `POST` / `PATCH /projects` không trả khoá này.
- Dự án đã duyệt của công ty KHÁC nối vào cuối danh sách, đủ khoá như dự án thường, khoá không được phép là `""` / `0`, thêm `dungChung: true`,
  `phanChiaSe: {gia: false, von: false, khach: false, boc: true, anh: true, taiLieu: false}`, `hienBangDK: false`, `duAnChung: true`. `diaChi` chỉ còn khu
  vực (đoạn sau dấu phẩy cuối). Công ty chính cũng thấy; công ty có chia sẻ dự án `none` không thấy; trùng mã thì dự án của mình, rồi dự án Dezon, thắng.
- Đọc theo mã (dòng bóc tách, tờ bìa, dữ liệu rời, `project-stats?maDA=`): dòng chỉ còn vị trí, sản phẩm, thương hiệu, nhà cung cấp, số lượng (tiền, %
  = 0 và ghi ở `_an`; ghi chú, mã bản vẽ, `extra` rỗng); tờ bìa `chiPhi` = 0, bỏ mô tả tự gõ; dữ liệu rời chỉ có `anhDuAn`, `nccDezon`, `spDezon`,
  `nccThem`, không giá, liên hệ. Không có khách hàng, SĐT, địa chỉ, ghi chú, tài liệu, Phần thô, mua hàng, lịch sử.
- Mọi lệnh ghi 403 `Dự án của công ty khác chỉ được xem, không sửa được`; xuất báo giá 403 `Dự án của công ty khác chỉ được xem, không xuất được báo giá`.

Kinh doanh (`sales`) và dự án triển khai (`delivery`, trang Quản lý thiết kế / Quản lý dự án), migration 0015-0016:
- Route chỉ cần đăng nhập; quyền kiểm trong service như `canTab` của giao diện: super phải gửi `x-view-company` (không thì 400),
  công ty có `tinh_nang` mà thiếu tab -> 403, admin được, nhân viên cần tab trong `perms`: `kinhdoanh` (sales), `thietke` (`kind=design`),
  `thicong` (`kind=construction`). Route theo `:id` dự án kiểm quyền theo `kind` của chính dự án đó.
- Dòng con (`:itemId`) phải thuộc đúng dự án `:id`, không thì 404. Dữ liệu công ty khác: 404 (lớp dữ liệu lọc theo công ty).
- Khách ở giai đoạn `tu-van` / `dam-phan` / `thiet-ke` có dự án ở CẢ `design` lẫn `construction`. Chỉ đồng bộ khi giai đoạn qua ranh giới
  nhóm này hoặc tên / loại công trình / quy mô đổi; sửa thứ khác (người phụ trách, bảng con, ghi chú, giá trị...) không đụng dự án.
  Khách VÀO nhóm (tạo mới hoặc kéo từ ngoài vào): chưa có dự án thì tạo (tên: `type` có "—" thì lấy `type`, không thì `tên — type`; chép
  khách, liên hệ, loại công trình, mã dự án QS, giá trị = `valueVnd` khách nhập lúc đó), có rồi (kể cả đang ẩn) thì chỉ hiện lại, không
  ghi đè. Vẫn trong nhóm mà đổi tên / loại: chỉ đổi tên dự án còn đúng tên sinh từ khách cũ (đội chưa tự đặt), tên khách còn đúng tên cũ;
  giá trị HĐ không bao giờ bị ghi đè. Dự án người dùng đã xoá chỉ tạo lại khi khách rời nhóm rồi vào lại.
  Khách RỜI nhóm (kể cả `thi-cong`): dự án ẩn khỏi danh sách (`is_lead_detached`, migration 0035), giữ `leadId` để quay lại hiện đúng dự án
  cũ. Khách bị xoá: bỏ liên kết (`leadId` = null), dự án hiện như tạo tay. Cả hai trường hợp chỉ xoá dự án còn nguyên như lúc tạo (chưa sửa
  thông tin, chỉ 2 đề mục cốt lõi chưa gán người, không công việc / thành viên / thầu phụ / bình luận). Cùng transaction.
- Đã chốt (`wonAt`): `chot-hd`, `thiet-ke`, `thi-cong`. Danh sách khách: cũ trước (`ngay_tao` tăng dần).
- Tiền gửi / trả bằng đồng (`valueVnd`, `contractValueVnd`, `amountVnd`); ngày dạng `yyyy-mm-dd`.
- Delivery (migration 0032, giao diện bản 8686a37): dự án mới từ Kinh doanh có `status: thiet-ke`; dự án có `progress` nhập tay (danh sách dùng
  khi chưa có công việc thường), `barColor`, `orgChart {parallel, children}` (icon là tên khoá, không nhận SVG); công việc có `purchaseItems`
  (đơn mua hàng của bảng kanban, `value` tính bằng triệu) và `purchaseFlow` (migration 0034: các bước kanban `[{key, label, color, depts, owners,
  received, closed}]`, 1-30 bước, key duy nhất; `null` = quy trình mặc định). `progress` ở danh sách = trung bình % công việc trừ mốc và dòng thu / chi (= KPI "TB" của Gantt).

| Method | Route | Tên | Quyền | Module | Ghi chú |
|---|---|---|---|---|---|
| `GET` | `/hr` | `hrLoad` | `rpc.Login` | hr | Toàn bộ dữ liệu HR của công ty: `units`, `heads {key: id}`, `members {key: [{id, pct, title, allowance}]}`, `employees` |
| `POST` | `/hr/employees` | `hrCreateEmployee` | `rpc.Login` | hr | Thêm hồ sơ; trả `{id, ...dữ liệu HR}` |
| `PATCH` | `/hr/employees/:id` | `hrUpdateEmployee` | `rpc.Login` | hr | Sửa 1 phần; `status: left` chuyển cấp dưới cho quản lý cấp trên |
| `DELETE` | `/hr/employees/:id` | `hrDeleteEmployee` | `rpc.Login` | hr | Xoá hồ sơ (cấp dưới chuyển lên, kiêm nhiệm xoá theo, trưởng đơn vị -> trống) |
| `GET` | `/hr/attendance?from=&to=` | `hrAttendance` | `rpc.Login` | hr | Ca, lịch tuần `{empId: [7 mã ca \| off]}`, chấm công trong khoảng (tối đa 400 ngày), 2000 đơn mới nhất |
| `POST` | `/hr/shifts` | `hrSaveShifts` | `rpc.Login` | hr | 1 transaction: thêm / sửa ca (`orig` = mã cũ), `deleteShifts`, ghi đè lịch tuần `schedule` |
| `POST` | `/hr/logs` | `hrSaveLogs` | `rpc.Login` | hr | Ghi chấm công 1 dòng / người / ngày, chỉ sửa khoá gửi lên (tối đa 2000 dòng); tự chấm GPS: đã có giờ vào + gửi `out` = chấm ra |
| `POST` | `/hr/requests` | `hrCreateRequest` | `rpc.Login` | hr | Tạo đơn nghỉ / đi muộn / OT; bước duyệt: quản lý trực tiếp -> Nhân sự |
| `POST` | `/hr/requests/:id/decide` | `hrDecideRequest` | `rpc.Login` | hr | Duyệt / từ chối bước đang chờ (`approve`, `note` bắt buộc khi từ chối) |
| `GET` | `/hr/payroll` | `hrPayroll` | `rpc.Login` | hr | Lương: `config` (null = mặc định giao diện), `adjustments {tháng: {empId: [...]}}`, `runs {tháng: {status, closed, payslips, approvedAt, paidAt}}`, `fixed {unitKey: {fund, items}}` |
| `POST` | `/hr/payroll/config` | `hrSavePayrollConfig` | `rpc.Login` | hr | Ghi đè cấu hình công thức lương (tài liệu, tối đa 64 KB) |
| `POST / DELETE` | `/hr/payroll/adjustments[/:id]` | `hrAddAdjustment / hrDeleteAdjustment` | `rpc.Login` | hr | Thưởng / phạt / doanh số (thêm trả `{ok, id}`); từ chối khi bảng lương của tháng đã duyệt |
| `POST` | `/hr/payroll/runs` | `hrRunAction` | `rpc.Login` | hr | `close` / `open` chốt công (chỉ khi nháp), `approve` (kèm `payslips` bản chụp, tự chốt công), `pay`, `reopen` |
| `POST` | `/hr/payroll/budgets` | `hrSaveBudget` | `rpc.Login` | hr | Định phí của 1 đơn vị `{unit, fund, items}` |
| `GET` | `/hr/talent` | `hrTalent` | `rpc.Login` | hr | Tuyển dụng + hiệu suất: `jds`, `jobs`, `candidates`, `interviews`, `okrs`, `reviews {kỳ: {empId: ...}}`, `enroll {empId: {courseId: %}}` |
| `POST / DELETE` | `/hr/jds[/:id]` | `hrSaveJD / hrDeleteJD` | `rpc.Login` | hr | Thêm / sửa JD (tin dùng JD đổi tên theo); xoá JD chưa có tin dùng |
| `POST` | `/hr/jobs` | `hrSaveJob` | `rpc.Login` | hr | Thêm / sửa tin tuyển dụng từ JD |
| `POST` | `/hr/candidates` | `hrCreateCandidate` | `rpc.Login` | hr | Thêm ứng viên vào 1 tin |
| `PATCH` | `/hr/candidates/:id` | `hrUpdateCandidate` | `rpc.Login` | hr | Đổi giai đoạn / thêm đánh giá / thêm lịch phỏng vấn / nhận việc (`hiredEmployeeId`) |
| `POST` | `/hr/okrs`, `/hr/okrs/:id/kr` | `hrCreateOKR / hrSetKR` | `rpc.Login` | hr | Tạo mục tiêu; cập nhật tiến độ 1 kết quả then chốt |
| `POST` | `/hr/reviews` | `hrReviewAction` | `rpc.Login` | hr | `launch {empIds}` / `self` / `mgr {empId, scores 1-5, note}` theo `period` |
| `POST` | `/hr/enroll` | `hrEnroll` | `rpc.Login` | hr | Ghi danh / tiến độ khoá học `{empId, courses {courseId: %}}` |
| `GET / POST` | `/hr/security` | `hrSecurity / hrSaveSecurity` | `rpc.Login` | hr | Ma trận quyền, ẩn lương, tài khoản công ty, nhật ký HR; lưu chỉ System Admin |
| `POST` | `/hr/security/user` | `hrSetUserRole` | `rpc.Login` | hr | Gắn tài khoản với hồ sơ / đặt vai trò HR |
| `POST` | `/hr/audit` | `hrAddAudit` | `rpc.Login` | hr | Nhật ký thao tác do giao diện ghi (`audit_logs`, action `hr.ui`); đọc lại ở `GET /hr/security` -> `uiAudit` |
| `POST` | `/hr/reset` | `hrReset` | `rpc.Login` | hr | Xoá toàn bộ dữ liệu HR của công ty đang đăng nhập (admin công ty, `confirm: XOA_DU_LIEU_HR`) - nạp lại dữ liệu mẫu |
| `POST / DELETE` | `/hr/courses[/:id]`, `/hr/paths[/:id]` | `hrSaveCourse / hrDeleteCourse / hrSavePath / hrDeletePath` | `rpc.Login` | hr | Danh mục khoá học, lộ trình (HR Admin) |
| `POST` | `/hr/org` | `hrSaveOrg` | `rpc.Login` | hr | Thiết lập cơ cấu trong 1 transaction: `units` -> `employees` -> `deleteMembers` -> `members` -> `deleteUnits` |

HR (`hr`, trang `/cham-cong`), migration 0024-0031 (chấm công tháng đã chốt thì `POST /hr/logs` bị từ chối):
- Quyền: tab `hr` (như `sales`) + vai trò HR. Admin / super công ty là System Admin; tài khoản khác phải được gắn với 1 hồ sơ
  (`/hr/security/user`), vai trò quyết định phạm vi (toàn công ty / phòng ban / bản thân) và quyền theo ma trận (`hr_security_settings`).
  Mọi lệnh kiểm quyền phân hệ theo ma trận (thao tác cấp công ty không đòi thêm phạm vi); dữ liệu đọc lọc theo phạm vi: `employees` có đủ người
  cho sơ đồ tổ chức nhưng người ngoài phạm vi chỉ có thông tin công khai (mã, tên, phòng, chức danh, cấp bậc, trạng thái, quản lý, nơi làm việc, ngày vào / nghỉ, giới tính);
  không có quyền xem lương thì `salary` = null. Lệnh ghi ghi nhật ký `audit_logs` (`hr.*`).
- `GET /hr` trả thêm `me {role, scope, employeeId, perms, maskSalary}`. `/hr/attendance` trả thêm `overrides {empId: {ngày: mã ca | off}}`;
  `/hr/shifts` nhận thêm `overrides [{empId, date, shift: mã | off | '' (bỏ)}]`. `/hr/talent` trả thêm `courses`, `paths`; ứng viên có `cvUrl`.
- Không có quyền xem lương: hồ sơ không có `salary`, lương trong `contracts`, `insurance.base`; `members` không có `allowance`; lệnh sửa
  bỏ qua `salary` / `contracts` / `insurance.base` / `allowance` (không ghi đè). Thư viện JD dùng chung cả công ty; trưởng phòng chỉ thấy và thao tác
  tin / ứng viên của phòng mình. Mở đợt đánh giá: HR Admin / System Admin; chấm điểm quản lý: HR Admin / System Admin, hoặc trưởng phòng cho cấp dưới trực tiếp và người cùng phòng.
- `POST /hr/employees` nhận `candidateId`: cần quyền duyệt tuyển dụng (trưởng phòng chỉ tuyển vào phòng mình), đánh dấu ứng viên Nhận việc trong cùng
  transaction (ứng viên đã nhận việc -> 400, không tạo hồ sơ). Hồ sơ mới cấp Trưởng phòng / Giám đốc có vai trò HR mặc định Trưởng phòng.
- Tự chấm GPS (`source: gps`, `empId` = hồ sơ của mình, chỉ cần vào được HR): chỉ hôm nay, giờ vào / ra lấy theo đồng hồ máy chủ (giờ VN), không chấm vào 2 lần.
- Chốt công / duyệt lương không giới hạn ngày; duyệt lương tự chốt công. Tháng đã chốt công: không ghi chấm công, không tạo / duyệt đơn chạm tháng đó, không đặt lịch riêng ngày;
  còn tháng chốt mà chưa duyệt lương thì không đổi lịch tuần. `/hr/attendance` trả thêm `closedMonths {yyyy-mm: trạng thái kỳ lương}` và `sites`.
- Duyệt đơn: người có quyền duyệt chấm công duyệt bước đang chờ của đơn người trong phạm vi (không tự duyệt đơn mình). Đơn đi muộn / về sớm chỉ 1 bước
  quản lý trực tiếp (không có quản lý -> Nhân sự); nghỉ phép / OT: quản lý trực tiếp rồi Nhân sự.
- Nghỉ việc (`status: left`): cấp dưới chuyển lên quản lý cấp trên (trưởng đơn vị, kiêm nhiệm giữ nguyên); không chọn người đã nghỉ làm quản lý / trưởng đơn vị / kiêm nhiệm.
  Xoá đơn vị: chỉ đếm người đang làm; hồ sơ đã nghỉ chuyển sang đơn vị cấp trên.
- `/hr/shifts` nhận thêm `sites [{orig?, name, lat, lng, radius, isField}]` (đổi tên -> hồ sơ, tin tuyển dụng đổi theo) và `deleteSites [tên]`.
- Đơn vị nhận diện bằng `key` (không đổi được); `parent` = key cấp trên | `__holding` | `__mother` | null. Nhân sự: khoá cột
  (`code, name, dept, status, joinDate, dob, leaveDate, managerId, salary, gender, position, level, site, contractType, phone, email`),
  khoá khác lưu vào tài liệu `details` (gộp theo khoá khi sửa; tối đa 100 khoá / 512 KB).
- Service chặn: trùng mã NV, phòng ban / quản lý / trưởng đơn vị / thành viên không thuộc công ty, vòng quản lý, đơn vị nằm dưới chính nó,
  xoá đơn vị còn nhân sự hoặc đơn vị con, tổng kiêm nhiệm của 1 người > 90%.

#### Nhập dự án từ dezon.vn (`/api/v1/projects/import-dezonvn`, module `projects`, `service_dezonvn.go`)

- Trạng thái (POST và GET trả cùng dạng): `{running, dryRun, limit, total, done, created, updated, skipped, failed, images, imagesFailed,
  startedAt, finishedAt, current, errors: [{title, link, error}]}` (`errors` tối đa 50; `startedAt` / `finishedAt` null khi chưa có).
  Trạng thái chỉ giữ trong bộ nhớ của tiến trình (khởi động lại server thì mất; lượt đang chạy dừng).
- Mỗi công ty 1 lượt cùng lúc (409 `Đang nhập dự án từ dezon.vn cho công ty này...`). Lượt chạy nền tối đa 3 giờ, với công ty của
  người gọi (super: công ty đang xem như).
- Nguồn: REST `https://dezon.vn/wp-json/wp/v2/project` (100 bài / trang, `orderby=id&order=asc`) rồi trang chi tiết `link` của từng bài.
  Trang có nút "Xem thêm" phòng (`#btn-ajax-load-more` `data-post-id` / `data-offset`) thì tải thêm các phòng còn lại bằng
  `POST https://dezon.vn/wp-admin/admin-ajax.php` (form `action=load_more_rooms&post_id&offset`, trả `{success, data: {html, remaining}}`;
  mỗi lần offset +3, tới khi `remaining <= 0`, tối đa 10 lần, tổng 3 MB; lỗi thì dừng, giữ phần đã có).
  Chỉ tải từ `dezon.vn` / `www.dezon.vn` (chuyển hướng sang host khác bị chặn), User-Agent `QSPro-Dezon-Import/1.0`, 3 yêu cầu cùng lúc,
  cách nhau tối thiểu 200 ms, thử lại 2 lần khi lỗi mạng / quá giờ / HTTP 5xx / 429. Giới hạn: trang danh sách 30 s, trang dự án 30 s
  và 3 MB, ảnh 60 s và 30 MB.
- Trường dự án: `ten` = tiêu đề; `linkDezon` = link; `nenTang` = `Dezon.vn`; `trangThai` = `Hoàn thành`; `phanKhuc` = breadcrumb cuối
  (nhiều danh mục -> danh mục đầu; thiếu -> `project_category-*` của `class_list`); `diaChi` = tỉnh / thành (dự án Việt Nam, để bộ lọc
  Khu vực ra tỉnh), nước ngoài `<tỉnh>, <nước>` hoặc `<nước>`; `tongDT` / `kienTrucSu` (KIẾN TRÚC SƯ, thiếu thì KIẾN TRÚC SƯ CHỦ TRÌ) /
  `nhaThauThiCong` / `studio` (CÔNG TY) / `namHoanThien` / `nhomThietKe` / `nhiepAnhGia` theo bảng thông tin (mẫu trang cũ: bảng
  `jtable` trong `project_content`, ô nhãn không có `fw-bold`); `ghiChu` = phần giới thiệu (bỏ HTML, mỗi đoạn 1 dòng, tối đa 4000 ký tự).
  `khachHang` để trống.
- Ghép với dự án có sẵn theo link dezon.vn đã chuẩn hoá (bỏ scheme, `www.`, `?query`, `/` cuối; chữ thường): có thì CHỈ điền ô còn trống,
  không thì tạo mới. Chạy lại không tạo trùng. Dòng dự án và `anhDuAn` đọc lại từ database ngay trước khi tính phần điền / ghi ảnh
  (người dùng sửa trong lúc lượt nhập chạy thì không bị đè; dự án đã xoá trong lúc chạy -> `skipped`).
- Ảnh (`anhDuAn`, chỉ ghi khi dự án chưa có ảnh): ảnh bìa (`project_thumb`, có trong thư viện thì lấy bản gốc; không có thì ảnh đầu của
  thư viện) + 6 ảnh đầu của thư viện (dải trượt đầu trang rồi mục Hình ảnh, không lấy ảnh của khối dự án liên quan; bỏ trùng bản thu nhỏ
  `-WxH` và ảnh `-scaled`) được tải, xoay theo EXIF, thu cạnh dài về 1280 px, lưu JPEG chất lượng 78 ở
  `UPLOAD_DIR/dezonvn/<id bài>/<16 hex>.jpg` (tên = 16 hex đầu của sha1 khoá ảnh gốc, không theo vị trí; URL `/files/dezonvn/...`);
  file của đúng ảnh đó đã có thì không tải lại. Ảnh còn lại giữ link `https://dezon.vn/wp-content/uploads/...`. Phần tử có phòng thì là
  `{url, phong}`. Ảnh tải hỏng thì giữ link dezon.vn (đếm vào `imagesFailed`); chạy lại lượt nhập sẽ tải lại các ô ảnh bìa / 6 ảnh đầu
  còn giữ đúng link dezon.vn đó và chỉ thay các ô ấy (ô người dùng đã thay giữ nguyên).
- Dự án đã có `anhDuAn` trỏ tới `/files/dezonvn/<id bài>/<16 hex>.jpg` mà file không còn (khôi phục bản sao lưu:
  `infra/scripts/backup-db.sh` KHÔNG sao lưu thư mục `dezonvn/`) -> chạy lại lượt nhập sẽ tải lại đúng file đó (tìm ảnh nguồn theo tên
  file trong ảnh bìa + thư viện hiện tại), `anhDuAn` giữ nguyên.
- `dryRun: true`: đọc danh sách + trang chi tiết, đếm `created` / `updated` / `skipped`, không ghi database, không tải ảnh.

#### Chat (`/api/v1/chat`, module `chat`, migration 0018 - 0023, 0045, 0049)

Chat MVP theo `backend/CHAT.md`: tài khoản riêng theo số điện thoại HOẶC email (bảng `chat_users`; tài khoản email không có số và ngược
lại, chưa liên kết hai loại) hoặc gắn tài khoản Dezon Pro (`chat_users.qs_user_id`, migration 0045, chỉ tạo qua `POST /auth/dezon`), KHÔNG phải phiên QS, không theo công ty (`x-view-company` không có tác dụng). Lý do thiết kế:
`docs/02-ky-thuat/database/decisions.md` D-15, D-16; ảnh / video / tệp / tin thoại (migration 0020, bảng `chat_media`): D-17 và
mục "Tệp đính kèm" bên dưới.
- Khoá JSON `snake_case` như CHAT.md mục 5; phong bì như mọi route REST; mọi response có `Cache-Control: no-store`. Thời điểm là chuỗi
  RFC3339 UTC có mili giây (`2026-10-30T03:04:05.123Z`).
- Thân phải là JSON object (tối đa 1 MB), hỏng / sai kiểu -> 400 `BAD_REQUEST`. Lỗi database -> 500 `{"error":"Lỗi máy chủ","code":"INTERNAL"}`
  (chi tiết chỉ ghi log).

**Token.** Gửi `Authorization: Bearer <access_token>`.

| Token | Dạng | Hạn | Phía máy chủ |
|---|---|---|---|
| access | JWT HS256 `{"sub":"<user id>","did":<device id>,"typ":"chat","iat","exp"}`; chỉ nhận `alg` = HS256 | `CHAT_ACCESS_TTL_MIN` (mặc định 15 phút) | không lưu; ký bằng `CHAT_JWT_SECRET` (trống = suy từ `AUTH_SECRET`) |
| refresh | 32 byte ngẫu nhiên, base64url | `CHAT_REFRESH_TTL_DAYS` (mặc định 30 ngày) | sha256 hex trong `chat_refresh_tokens`, gắn với 1 thiết bị |

- Middleware chat kiểm chữ ký, `typ`, `exp` và thiết bị còn tồn tại (cache 30 giây, bỏ ngay khi đăng xuất / thu hồi); sai -> 401 `CHAT_NOAUTH`.
  Middleware QS bỏ qua token chat (token QS dạng `body.sig`, JWT 3 đoạn không bao giờ khớp, không đọc database); token QS gửi vào route chat -> 401 `CHAT_NOAUTH`.
- Refresh xoay vòng: mỗi lần đổi, token cũ được đánh dấu đã dùng và cặp mới được cấp. Trình lại token đã dùng dưới 30 giây -> 409
  `REFRESH_RACE` (hai tab refresh cùng lúc: đọc lại token đã lưu, không thu hồi); cũ hơn -> xoá thiết bị (mọi token, push token, đóng
  WebSocket bằng `force_logout`) -> 401 `REFRESH_REUSED`. Token lạ / hết hạn -> 401 `REFRESH_INVALID`.

**Đăng nhập bằng tài khoản Dezon Pro** (migration 0045, `chat/service_dezon.go`, CHAT.md 6.7): giao diện web dùng một đăng nhập duy nhất -
trang Chat đổi phiên Dezon Pro lấy phiên chat bằng `POST /auth/dezon` (quyền `rpc.Login`, gin `middleware.RequireLogin()`), không OTP.
- Quyền: admin / super luôn được; nhân viên cần khoá `chat` trong `users.perms`, thiếu -> 403
  `{"error":"Tài khoản chưa được cấp quyền Chat. Nhờ quản trị viên cấp quyền.","code":"CHAT_NO_PERM"}`. Tài khoản Dezon Pro đã khoá / không
  còn -> 401 `NOAUTH`. `device.platform` sai -> 400 `BAD_REQUEST` (trống = `web`).
- Mỗi `users.id` gắn đúng một tài khoản chat (`qs_user_id` unique, không khoá ngoại). Lần đầu: tạo tài khoản không số / email (`is_new = true`,
  `phone` / `email` của Me là `null`), tên = họ tên Dezon Pro (trống = username, tối đa 100 ký tự) và kết bạn sẵn (accepted hai chiều) với
  tài khoản chat gắn Dezon Pro của mọi người đang hoạt động cùng công ty; các lần sau: cùng tài khoản, đồng bộ lại tên, không kết bạn lại
  (người đã huỷ kết bạn / chặn giữ nguyên) - trừ khi `users.company_id` khác `chat_users.qs_company_id` (migration 0046, đã chuyển công ty):
  bỏ kết bạn accepted với tài khoản gắn Dezon Pro thuộc công ty cũ, kết bạn đồng nghiệp công ty mới (bỏ qua người đã có dòng quan hệ bất kỳ),
  ghi công ty mới; bạn OTP / bạn công ty khác / dòng blocked giữ nguyên. Không tự gắn tài khoản OTP cũ trùng email.
- Mỗi lần gọi tạo một thiết bị (`login_method = "dezon"`) + refresh token, gửi `devices.updated {reason: "login"}`; đăng xuất / WebSocket
  như tài khoản OTP. `POST /auth/refresh` kiểm lại tài khoản Dezon Pro (còn, đang hoạt động, admin / super hoặc quyền `chat`): không đạt
  -> xoá thiết bị, 401 `REFRESH_INVALID`. Route OTP / QR giữ nguyên (app di động, tài khoản cũ).

**Route** (đường dẫn tính từ `/api/v1/chat`; `Name` là `operationId` `v1go_<Name>` trong `/api-docs.json`, nhóm `REST - Chat (chỉ bản Go)`):

| Method | Đường dẫn | `Name` | Quyền | Thân / query -> kết quả |
|---|---|---|---|---|
| `POST` | `/auth/otp/request` | `chatOtpRequest` | Public | `{phone}` hoặc `{email}` -> `{phone?, email?, expires_in: 300, resend_after: 60, dev_code?}` (đúng một trong `phone` / `email`, đã chuẩn hoá); `dev_code` chỉ khi `CHAT_OTP_DEV=1`. Có `email` -> gửi mã qua SMTP (chưa đặt `SMTP_HOST` thì ghi log); gửi cả hai -> 400 `BAD_REQUEST` |
| `POST` | `/auth/otp/verify` | `chatOtpVerify` | Public | `{phone \| email, otp, device: {platform, name}, display_name?}` -> `{access_token, refresh_token, expires_in, device_id, user: Me, is_new}`; số / email chưa có tài khoản thì tạo (tên mặc định của tài khoản email = phần trước `@`) |
| `POST` | `/auth/dezon` | `chatDezonLogin` | Login | Header `Authorization: Bearer <token Dezon Pro>` (phiên QS, KHÔNG phải token chat), `{device?: {platform, name}}` -> như verify (`{access_token, refresh_token, expires_in, device_id, user: Me, is_new}`); tìm / tạo tài khoản chat gắn `users.id` (xem "Đăng nhập bằng tài khoản Dezon Pro" bên dưới). Chưa đăng nhập Dezon Pro -> 401 `{"error":"Chưa đăng nhập","code":"NOAUTH"}`; nhân viên thiếu quyền `chat` -> 403 `CHAT_NO_PERM`; 30 lần / 10 phút / tài khoản -> 429 `RATE_LIMIT` |
| `POST` | `/auth/refresh` | `chatRefresh` | Public | `{refresh_token}` -> như verify, không có `is_new` |
| `POST` | `/auth/logout` | `chatLogout` | SelfAuth | xoá thiết bị hiện tại (refresh + push token), đóng WebSocket của thiết bị -> `{}` |
| `GET` / `PATCH` | `/me` | `chatMe` / `chatUpdateMe` | SelfAuth | Me; PATCH `{display_name?, show_read_receipts?}` -> Me |
| `GET` | `/users/search?phone=` hoặc `?email=` | `chatSearchUser` | SelfAuth | `{user: User \| null}` - đúng số / đúng email (đã chuẩn hoá); gửi cả hai -> 400 `BAD_REQUEST` |
| `POST` | `/contacts/match` | `chatMatchContacts` | SelfAuth | `{phones?, phone_hashes?}` (mỗi loại ≤ 1000; hash = sha256 hex của số E.164) -> `{users: [User + matched]}` |
| `GET` | `/friends` | `chatListFriends` | SelfAuth | `{friends: [User]}` sắp theo tên |
| `GET` | `/colleagues` | `chatListColleagues` | SelfAuth | `{colleagues: [User + department], not_joined: [{qs_user_id, name, department}], friends: [User]}` sắp theo tên: `colleagues` = đồng nghiệp đang hoạt động cùng công ty Dezon Pro đã có tài khoản chat; `not_joined` = đồng nghiệp chưa vào Chat (`qs_user_id` = `users.id`, dùng cho route dưới); `friends` = bạn bè khác còn tài khoản Dezon Pro. Không gồm tài khoản chỉ có số / email hay tài khoản Dezon Pro đã xoá |
| `POST` | `/colleagues/:qs_user_id/direct` | `chatDirectColleague` | SelfAuth | Nhắn 1-1 với đồng nghiệp cùng công ty, kể cả người chưa vào Chat (tạo sẵn tài khoản chat cho họ như lần đầu `/auth/dezon`, kết bạn sẵn đồng nghiệp) -> ConversationDetail như `POST /conversations` `{type: "direct"}`. Công ty khác / không hoạt động -> 404 `Không tìm thấy đồng nghiệp này trong công ty`; người kia thiếu quyền `chat` -> 403 `Người này chưa được cấp quyền Chat nên chưa nhắn được. Nhờ quản trị viên cấp quyền Chat cho họ.` |
| `DELETE` | `/friends/:user_id` | `chatUnfriend` | SelfAuth | huỷ kết bạn (xoá cả hai chiều) -> `{}` |
| `GET` | `/friend-requests` | `chatListFriendRequests` | SelfAuth | `{incoming, outgoing}`, mỗi phần tử = User + `requested_at` |
| `POST` | `/friend-requests` | `chatSendFriendRequest` | SelfAuth | `{user_id}` -> `{status: "pending" \| "accepted"}` (người kia đã mời mình thì thành bạn ngay) |
| `POST` | `/friend-requests/:user_id/accept` | `chatAcceptFriendRequest` | SelfAuth | `{status: "accepted"}` |
| `POST` | `/friend-requests/:user_id/reject` | `chatRejectFriendRequest` | SelfAuth | `{}` |
| `DELETE` | `/friend-requests/:user_id` | `chatCancelFriendRequest` | SelfAuth | rút lời mời mình đã gửi -> `{}` |
| `GET` / `POST` | `/blocks` | `chatListBlocks` / `chatBlockUser` | SelfAuth | `{users: [User]}`; POST `{user_id}` -> `{}` |
| `DELETE` | `/blocks/:user_id` | `chatUnblockUser` | SelfAuth | bỏ chặn -> `{}` |
| `GET` | `/conversations?cursor=&limit=` | `chatListConversations` | SelfAuth | `{conversations: [Conversation], next_cursor, sync_cursor}`; tin mới nhất trước; `limit` 50 (tối đa 100) |
| `POST` | `/conversations` | `chatCreateConversation` | SelfAuth | `{type: "direct", user_id}` (cặp đã có thì trả hội thoại cũ) hoặc `{type: "group", name, member_ids}` (≥ 1 người, đều là bạn bè) -> ConversationDetail |
| `GET` / `PATCH` | `/conversations/:id` | `chatGetConversation` / `chatRenameConversation` | SelfAuth | ConversationDetail (403 nếu không còn là thành viên); PATCH `{name}` (trưởng / phó nhóm) |
| `POST` | `/conversations/:id/members` | `chatAddMembers` | SelfAuth | `{user_ids}`: thành viên bất kỳ thêm bạn bè của mình (nhóm tối đa 1000) -> ConversationDetail |
| `DELETE` | `/conversations/:id/members/:user_id` | `chatRemoveMember` | SelfAuth | chính mình = rời nhóm; người khác: trưởng nhóm xoá mọi người, phó nhóm xoá thành viên thường -> `{}` |
| `PATCH` | `/conversations/:id/members/:user_id` | `chatSetMemberRole` | SelfAuth | `{role: "admin" \| "member"}` (chỉ trưởng nhóm) -> ConversationDetail |
| `PUT` | `/conversations/:id/mute` | `chatMuteConversation` | SelfAuth | `{until: RFC3339 \| "forever" \| null}` -> Conversation |
| `GET` | `/conversations/:id/messages` | `chatListMessages` | SelfAuth | `?before_seq=` hoặc `?after_seq=`, `limit` 50 (tối đa 100) -> `{messages (tăng theo seq), has_more}`; không có cả hai = trang mới nhất |
| `POST` / `GET` | `/conversations/:id/scheduled` | `chatCreateScheduled` / `chatListScheduled` | SelfAuth | POST `{content, send_at (RFC3339), mentions?, reply_to_message_id?}` -> Scheduled; GET -> `{items: [Scheduled]}` tin đang chờ của tôi, sớm trước. Mục "Tin hẹn giờ" |
| `PATCH` / `DELETE` | `/scheduled/:sid` | `chatUpdateScheduled` / `chatCancelScheduled` | SelfAuth | PATCH `{content?, send_at?, mentions?}` -> Scheduled; DELETE -> `{ok: true}` (chỉ người hẹn, chỉ khi `pending`) |
| `GET` | `/sync?cursor=` | `chatSync` | SelfAuth | `{conversations (kể cả dòng left: true), sync_cursor, truncated}`: dòng đổi từ `cursor` - 10 giây (client gộp idempotent), tối đa 500. Dòng `left: true` chỉ còn dữ liệu của mình: `name` null, `last_message` / `last_message_at` null, `member_count` 0, `last_seq` = `last_delivered_seq` của mình, `updated_at` = lúc rời (client giữ tên đã biết) |
| `GET` | `/push/config` | `chatPushConfig` | SelfAuth | `{enabled, vapid_public_key}` |
| `POST` / `DELETE` | `/devices/push` | `chatSetPushToken` / `chatClearPushToken` | SelfAuth | POST `{push_kind: "webpush", push_token: JSON.stringify(PushSubscription)}` (endpoint https của dịch vụ push đã biết): subscription đó bị gỡ khỏi thiết bị KHÁC của CÙNG người dùng (đăng nhập lại), thiết bị của người dùng khác vẫn giữ (một trình duyệt nhiều tài khoản, mỗi tab một tài khoản, dùng chung một subscription) / DELETE gỡ khỏi thiết bị hiện tại -> `{}` |
| `GET` | `/media/config` | `chatMediaConfig` | SelfAuth | `{enabled, max_bytes: {image, video, file, voice}, max_voice_ms, max_poster_bytes, mimes: {image, video, voice}, denied_ext}`; máy chủ tắt tệp -> chỉ `{enabled: false}`. Client lấy giới hạn ở đây, không tự đặt |
| `POST` | `/media/upload-url` | `chatMediaUploadURL` | SelfAuth | `{type, mime, size, sha256, file_name?, width?, height?, duration_ms?, waveform?, poster?: {mime, size}}` -> `{media_id, dedup, upload?: Target, poster_upload?: Target, media?: Media}`; Target = `{url, method: "PUT", headers: {"Content-Type"}, expires_at}` (15 phút). `dedup: true` = đã có tệp `ready` cùng nội dung của chính mình: không có `upload`, có `media`. 60 lần / phút / người |
| `POST` | `/media/:id/complete` | `chatMediaComplete` | SelfAuth | thân rỗng, chỉ người tải; tối đa 60 giây -> `{media: Media}` (`status: "ready"`); gọi lại khi đã `ready` trả lại đúng kết quả |
| `GET` | `/media/:id?download=0\|1&message_id=` | `chatMediaGet` | SelfAuth | `{media: Media}` kèm URL đọc mới (JSON, không chuyển hướng 302 vì `<img src>` không gửi được Bearer). Người tải hoặc thành viên đang ở trong hội thoại có tin dùng tệp; không có quyền -> 404 `MEDIA_NOT_FOUND`. `download=1` -> URL `attachment`; `message_id` (tin xem được) -> tên tải về = `file_name` của tin đó |
| `GET` | `/ws` | `chatWebSocket` | SelfAuth | nâng cấp WebSocket (bên dưới); gateway chưa bật / đang tắt -> 503 `UNAVAILABLE` |

Object (CHAT.md mục 5; kiểu Go trong `internal/modules/chat/dto.go`):
- **User** `{id, display_name, phone, email, relation, online}`: `phone` chỉ có với chính mình, bạn bè và kết quả tra / đối chiếu đúng số (còn lại null);
  `email` chỉ có với chính mình, bạn bè và kết quả tra đúng email (còn lại null: lời mời, thành viên nhóm, đã chặn...); tra theo email không
  trả `phone` và ngược lại; tài khoản email có `phone` null, tài khoản số có `email` null;
  `online` chỉ đúng với bạn bè và `peer` của chat 1-1 mà người đó đã nhắn ít nhất một tin (không ai chặn ai), còn lại luôn false;
  `relation` = `self | friend | outgoing | incoming | blocked | none` (`blocked` = mình chặn họ; bị họ chặn hiện `none`).
  **Me** = User + `show_read_receipts`, `created_at`.
- **Message** `{id, conversation_id, seq, client_msg_id, sender_id, sender_name, msg_type: "text" | "system" | "image" | "video" | "file" |
  "voice", content, created_at, attachments?}`: `attachments` = `[Media]` (đúng 1 phần tử) chỉ có ở tin image / video / file / voice, tin
  text / system không có khoá này; `content` của tin tệp là chú thích (có thể rỗng, tin thoại luôn rỗng). `last_message` của Conversation
  cũng là Message nên mang `attachments` như vậy.
- **Media** `{id, type: "image" | "video" | "file" | "voice", mime, size, file_name?, width?, height?, duration_ms?, waveform?, blurhash?,
  status: "pending" | "processing" | "ready" | "failed" | "blocked", url?, thumb_url?, expires_at?}` (`MediaDTO`, `dto_media.go`):
  trong tin nhắn `file_name` là tên của CHÍNH tin đó (`chat_messages.file_name`); `url` / `thumb_url` là presigned GET hết hạn lúc
  `expires_at`, chỉ có khi tệp `ready` và máy chủ bật tệp (tắt tệp: tin cũ vẫn liệt kê, không có URL). `waveform` 1..128 số 0..255
  (tin thoại); `thumb_url` = ảnh nhỏ 320 px (ảnh) / ảnh bìa (video), không có khi ảnh gốc đã đủ nhỏ.
- **Conversation** `{id, type, name, peer, member_count, role, last_seq, last_read_seq, last_delivered_seq, unread, last_message, last_message_at,
  muted_until, left, created_at, updated_at}`: `peer` (User) chỉ ở chat 1-1; `unread = max(0, last_seq - last_read_seq)`; `muted_until` vĩnh viễn =
  `"forever"`. **ConversationDetail** = Conversation + `members: [{user_id, display_name, role, last_read_seq, last_delivered_seq, joined_at}]`
  (thành viên đang hoạt động; `last_read_seq` null khi người đó tắt "đã xem" và không phải mình).

Giới hạn: OTP 5 lần / giờ / số hoặc email, 20 lần / giờ / IP (đếm chung số lẫn email), gửi lại sau 60 giây, mã sống 5 phút, xin mã mới thì mã cũ
hết dùng, sai 5 lần (cộng mọi mã của số / email trong 1 giờ) khoá số / email 15 phút; 30 lời mời kết bạn / giờ; 60 lần tra số / email + đối chiếu
danh bạ / phút và 5000 SỐ / email được tra / ngày (mỗi số / hash hợp lệ khác nhau trong `contacts/match` là 1, `users/search` là 1); 30 chat 1-1 MỚI với người chưa là bạn / giờ; 20 tin / giây (các bộ
đếm sau OTP nằm trong bộ nhớ của tiến trình).

**Mã lỗi** (REST: khoá `code`; WebSocket: `data.code` của gói `error`; thông báo tiếng Việt):

| Mã | HTTP | Khi nào |
|---|---|---|
| `BAD_REQUEST` | 400 | thân / tham số sai, tin rỗng / quá 4000 ký tự, thao tác chỉ dành cho nhóm |
| `PHONE_INVALID` | 400 | số điện thoại không chuẩn hoá được |
| `EMAIL_INVALID` | 400 | email không hợp lệ (`Email không hợp lệ`): rỗng sau khi bỏ khoảng trắng, > 254 ký tự, phần trước `@` > 64, có khoảng trắng / ký tự điều khiển / ký tự đặc biệt `"(),:;<>[]` hay dấu gạch ngược (chặn dạng `1<victim@corp.vn>`: net/mail sẽ gửi tới hộp thư khác), dấu chấm ở đầu / cuối / liền nhau ở một trong hai phần, không khớp `x@y.z` |
| `OTP_INVALID` | 400 | sai mã (lần 1-4, đếm cộng dồn mọi mã của số / email trong 1 giờ) |
| `OTP_EXPIRED` | 400 | mã hết hạn hoặc số / email chưa xin mã |
| `OTP_RATE_LIMIT` | 429 | gửi lại trước 60 giây, quá 5 lần / giờ / số hoặc email, hoặc 20 lần / giờ / IP |
| `OTP_LOCKED` | 429 | sai lần thứ 5 (xin mã mới không đếm lại): số / email bị khoá 15 phút (cả xin mã lẫn xác thực) |
| `CHAT_NOAUTH` | 401 | access token thiếu / sai / hết hạn, hoặc thiết bị đã đăng xuất |
| `REFRESH_INVALID` | 401 | refresh token lạ / hết hạn |
| `REFRESH_REUSED` | 401 | token đã xoay hơn 30 giây bị trình lại: thiết bị bị thu hồi |
| `REFRESH_RACE` | 409 | token vừa xoay dưới 30 giây (request song song): đọc lại token đã lưu rồi gọi lại |
| `FORBIDDEN` | 403 | không còn là thành viên, không đủ vai trò, thêm người không phải bạn bè, người kia đã chặn mình (`Không thể gửi lời mời`) |
| `BLOCKED` | 403 | chat 1-1 / gửi tin khi một trong hai bên đã chặn; mời kết bạn người mình đang chặn |
| `NOT_FOUND` | 404 | người dùng / hội thoại không có |
| `RATE_LIMIT` | 429 | vượt 20 tin / giây, 30 lời mời / giờ, 60 lần tra số / email / phút, 5000 số / email được tra / ngày, 30 chat 1-1 mới với người chưa là bạn / giờ |
| `INTERNAL` | 500 | lỗi máy chủ; không gửi được SMS / email mã OTP (`Không gửi được mã xác thực, thử lại sau`) |
| `UNAVAILABLE` | 503 | `GET /chat/ws` khi gateway chưa bật hoặc server đang tắt; route tệp khi kho tệp đang khởi động (`Kho tệp đang khởi động, thử lại sau`) hoặc chưa quét virus được (`Chưa kiểm tra được tệp, thử lại sau`, dòng trả về `pending`) |
| `MEDIA_DISABLED` | 503 | máy chủ chưa bật tệp (`CHAT_S3_ENDPOINT` trống / thiếu khoá): mọi route `/media/...` trừ `config`, và `message.send` tin tệp |
| `MEDIA_TYPE` | 415 | MIME không cho phép theo loại (ảnh HEIC / SVG -> `Loại ảnh này không gửi được, hãy gửi dạng tệp`), đuôi tệp bị chặn, nội dung dò ra khác loại đã khai (lúc `complete`), ảnh bìa không phải JPEG / WebP |
| `MEDIA_TOO_LARGE` | 413 | vượt giới hạn theo loại hoặc ảnh bìa > 512 KB (`Tệp quá lớn (tối đa N MB)`) |
| `MEDIA_QUOTA` | 429 | tổng `size` đã khai trong 24 giờ vượt `CHAT_MEDIA_DAILY_MB` |
| `MEDIA_NOT_FOUND` | 404 | tệp không có / của người khác / không có quyền xem; tin gửi kèm tệp không phải của mình |
| `MEDIA_NOT_UPLOADED` | 409 | `complete` khi chưa PUT xong (không thấy object ở khoá tạm) |
| `MEDIA_MISMATCH` | 422 | kích thước hoặc sha256 của object khác giá trị đã khai: dòng thành `failed` |
| `MEDIA_NOT_READY` | 409 | gửi tin với tệp chưa `ready`; `upload-url` / `complete` khi tệp đang `processing` (gọi lại `complete` sau) |
| `MEDIA_BLOCKED` | 422 | bộ quét báo có mã độc; cùng nội dung tải lại vẫn bị chặn |
| `AUTH_FAILED`, `UNAUTHENTICATED`, `UNKNOWN_TYPE` | - | chỉ trong gói `error` của WebSocket |

**WebSocket** `ws(s)://<máy chủ>/api/v1/chat/ws` (`internal/modules/chat/realtime`). Mỗi gói là `{"type":"...","req_id"?: chuỗi | số,"data":{...}}`;
`req_id` được trả nguyên dạng trong `ack` / `error`. Origin: cùng host với API luôn được, thêm các host của `CORS_ORIGINS` (bỏ scheme).
Khung tối đa 32 KiB; gói của một kết nối xử lý lần lượt; `device_id`, `conversation_id`, `user_ids` nhận cả số lẫn chuỗi số.

Client -> server:

| Gói | `data` | Trả lời |
|---|---|---|
| `auth` (BẮT BUỘC là gói đầu, trong 10 giây) | `{access_token, device_id}` (`device_id` BẮT BUỘC, phải đúng thiết bị của token; thiếu / 0 / khác -> sai) | `auth.ok {user_id, server_time}`; sai (kể cả thiết bị vừa đăng xuất / bị thu hồi) -> `error` `AUTH_FAILED` rồi đóng 4401 |
| `ping` (client gửi mỗi 25 giây) | - | `pong` |
| `message.send` | `{conversation_id, client_msg_id (UUID), msg_type: "text" \| "image" \| "video" \| "file" \| "voice", content, attachments?: [media_id], file_name?}` (luật từng loại: bảng dưới) | `ack {conversation_id, client_msg_id, message_id, seq, created_at, duplicate, attachments?}` hoặc `error`; gửi lại cùng `client_msg_id` -> ack của tin cũ (kể cả `attachments` của tin cũ, dù lần gửi lại kèm tệp khác), `duplicate: true` |
| `message.delivered` / `message.read` | `{conversation_id, seq}` | `ack {conversation_id, delivered_seq, read_seq}`; `seq` bị kẹp về `last_seq`, con trỏ không lùi, đã xem nâng luôn đã nhận |
| `typing.start` / `typing.stop` | `{conversation_id}` | chuyển `typing` cho các thành viên khác; `typing.start` lặp lại dưới 1 giây bị bỏ |
| `presence.subscribe` | `{user_ids: [...]}` (≤ 100, thay tập đang theo dõi) | ngay 1 `presence.update` cho mỗi người được xem (không ai chặn ai, và là bạn bè hoặc chung nhóm hoặc chung chat 1-1 mà người đó đã nhắn ít nhất một tin), sau đó đẩy khi đổi |

`ack` chỉ gửi khi gói có `req_id` (`typing.*`, `presence.subscribe` có `req_id` thì nhận `ack {}`; lỗi của `typing.*` chỉ báo khi có `req_id`).
Chưa xác thực mà gửi gói khác -> `error` `UNAUTHENTICATED` + đóng 4401; JSON hỏng -> `BAD_REQUEST` (trước `auth`: kèm đóng 4401);
loại gói lạ -> `UNKNOWN_TYPE`; gửi `auth` lần hai -> `BAD_REQUEST`.

Luật `message.send` theo `msg_type` (`validateSend`, sai -> `BAD_REQUEST` trừ khi ghi khác):

| `msg_type` | `attachments` | `content` | `file_name` |
|---|---|---|---|
| `text` | phải rỗng | 1..4000 ký tự sau khi bỏ khoảng trắng, không NUL | phải rỗng |
| `image` / `video` | đúng 1 id > 0 | chú thích 0..4000 | phải rỗng |
| `file` | đúng 1 id > 0 | chú thích 0..4000 | tuỳ chọn: làm sạch như `upload-url`, đuôi bị chặn -> `MEDIA_TYPE`; trống = tên lúc tải lên |
| `voice` | đúng 1 id > 0 | phải rỗng | phải rỗng |
| `system` / khác | `BAD_REQUEST` | | |

Sau kiểm thành viên, chống trùng và chặn, tệp được khoá (`for share`) trong cùng transaction gửi tin: máy chủ tắt tệp -> `MEDIA_DISABLED`;
tệp không có / không phải của người gửi -> `MEDIA_NOT_FOUND`; chưa `ready` -> `MEDIA_NOT_READY`; loại tệp khác `msg_type` -> `BAD_REQUEST`.
Một `media_id` dùng được cho nhiều tin (gửi lại cùng ảnh); mỗi tin giữ `file_name` riêng.

Server -> client:

| Gói | `data` | Khi nào |
|---|---|---|
| `auth.ok` | `{user_id, server_time}` | xác thực xong (client gọi `GET /chat/sync` rồi gửi outbox) |
| `pong` | - | trả `ping` |
| `ack` | theo gói gửi lên | gói có `req_id` |
| `error` | `{code, message}` | lỗi của một gói |
| `message.new` | Message (tin tệp kèm `attachments` có URL đọc) | tin mới / tin hệ thống, tới mọi kết nối của thành viên (cả kết nối khác của người gửi; người vừa bị xoá / rời nhóm cũng nhận tin hệ thống); client khử trùng theo `(conversation_id, seq)` |
| `receipt.update` | `{conversation_id, user_id, delivered_seq, read_seq}` | con trỏ của một thành viên tăng; người khác nhận `read_seq: null` khi chủ con trỏ tắt `show_read_receipts`; chat 1-1 đang chặn: chỉ các thiết bị của chính mình nhận |
| `presence.update` | `{user_id, online, last_seen}` | trạng thái online đổi (`last_seen` null khi đang online; offline sau 30 giây không còn kết nối); thôi được xem (chặn, huỷ kết bạn, rời / bị xoá khỏi hội thoại chung cuối cùng) -> 1 gói `{online: false, last_seen: null}` rồi gỡ đăng ký |
| `typing` | `{conversation_id, user_id, is_typing}` | thành viên khác soạn / thôi soạn (chat 1-1 đang chặn: không chuyển, không báo lỗi) |
| `reconnect` | `{}` | server sắp tắt; đóng 1012 ngay sau đó |
| `force_logout` | `{}` | thiết bị đã đăng xuất / bị thu hồi; đóng 4403 ngay sau đó |

Mã đóng kết nối:

| Mã | Khi nào | Client nên |
|---|---|---|
| 4401 | `auth` sai, hoặc gói đầu không phải `auth` / JSON hỏng | refresh token qua REST rồi kết nối lại |
| 4408 | không gửi `auth` trong 10 giây | kết nối lại |
| 4403 | sau `force_logout` | xoá token, về màn đăng nhập |
| 1012 | sau `reconnect` (server khởi động lại) | kết nối lại có backoff |
| không có mã ứng dụng | client chậm (256 gói chờ ghi), không nhận gói nào trong 60 giây, khung quá 32 KiB (thư viện gửi 1009) | kết nối lại rồi `GET /chat/sync` |

Tin được lưu (commit) TRƯỚC khi phân phối. Client phát hiện hở `seq` thì tải `GET /chat/conversations/:id/messages?after_seq=`; sau mỗi `auth.ok`
gọi `GET /chat/sync?cursor=<sync_cursor>`. Push (Web Push, khi đặt đủ `CHAT_VAPID_*`): gửi cho thành viên khác người gửi đang offline và không
tắt thông báo, payload `{title, body, user_id, conversation_id, seq, badge, tag: "conv-<user_id>-<id>", url: "/chat?u=<user_id>#c<id>"}`
(`user_id` = người nhận: một subscription có thể thuộc nhiều tài khoản trong cùng trình duyệt; trang mở từ `url` chuyển tab sang tài khoản đó),
header `Topic: c<user_id>-<id>` (bỏ khi quá 32 ký tự) để hai tài khoản trên một subscription không đè thông báo chờ giao của nhau
(gộp tin cùng hội thoại trong 3 giây; dịch vụ push trả 404 / 410 thì gỡ token của thiết bị). Chỉ gửi tới thiết bị còn phiên (còn refresh
token chưa hết hạn): thiết bị của phiên đã hết / đăng xuất lúc mất mạng vẫn giữ subscription chung của trình duyệt nhưng không nhận push.
`body` của push (tối đa 100 ký tự, `previewBody` trong `media_preview.go`; giao diện dựng cùng chuỗi cho dòng xem trước, thêm "Bạn: "):
text = nội dung; `[Hình ảnh]` / `[Video]` (+ chú thích nếu có); `[Tệp] <file_name của tin>`; `[Tin nhắn thoại] m:ss` (làm tròn lên);
không đọc được tệp / máy chủ tắt tệp -> `[Tệp đính kèm]`.

**Tệp đính kèm** (ảnh / video / tệp / tin thoại, `CHAT.md` mục 12, D-17; code `service_media.go`, kho `platform/objstore`):

Byte của tệp KHÔNG đi qua server Go. Luồng:
1. `GET /media/config` lấy giới hạn. Client nén ảnh (trừ khi chọn "Gửi ảnh gốc"), làm ảnh bìa video (cạnh dài 640 px, ≤ 512 KB), tính
   sha256 cả tệp (`crypto.subtle`, nên trang phải là HTTPS hoặc localhost).
2. `POST /media/upload-url`: kiểm giới hạn + hạn mức, tạo dòng `chat_media` `pending` (hoặc dùng lại dòng cũ), ký PUT tới khoá tạm.
3. Trình duyệt `PUT` thẳng lên MinIO đúng `url` + `headers` (không gửi Bearer). URL ký `Content-Type` và `Content-Length`: khác loại / khác
   số byte -> MinIO trả 403 và không tạo object. Có `poster_upload` thì PUT ảnh bìa như vậy.
4. `POST /media/:id/complete`: server giành dòng (`processing`), chép phía server khoá tạm -> khoá cuối, xoá khoá tạm, rồi trên khoá cuối kiểm
   kích thước, dò loại theo 512 byte đầu (ảnh: `mime` lưu = loại dò được), tính lại sha256 theo luồng + quét virus, ảnh làm ảnh nhỏ JPEG
   320 px + blurhash (ảnh trên 40 triệu điểm ảnh chỉ lưu kích thước), video kiểm ảnh bìa -> `ready`.
5. `message.send` kèm `attachments: [media_id]`; người nhận đọc `url` / `thumb_url` trong Message. URL sắp hết hạn -> `GET /media/:id`.

| Loại | MIME khai được (bỏ tham số, chữ thường) | Giới hạn |
|---|---|---|
| `image` | `image/jpeg`, `image/png`, `image/webp`, `image/gif` (GIF dùng khung đầu cho ảnh nhỏ) | `CHAT_MEDIA_MAX_IMAGE_MB` (mặc định 25) |
| `video` | `video/mp4`, `video/webm`, `video/quicktime`; `width` / `height` / `duration_ms` chỉ là gợi ý | `CHAT_MEDIA_MAX_FILE_MB` (mặc định 100, trần 200) |
| `voice` | `audio/webm`, `audio/ogg`, `audio/mp4`, `audio/aac`, `audio/mpeg` (MP3 phải bắt đầu bằng thẻ ID3); `duration_ms` 1..600000 + `waveform` bắt buộc | 10 MB |
| `file` | mọi MIME hợp lệ (trống = `application/octet-stream`); `file_name` bắt buộc; chặn đuôi `.exe .msi .bat .cmd .com .scr .ps1 .vbs .js .jar` (so chữ thường, bỏ dấu chấm / khoảng trắng cuối: `A.EXE.` cũng bị chặn) | `CHAT_MEDIA_MAX_FILE_MB` |

- `sha256` = 64 ký tự hex của nội dung. `file_name` được làm sạch: bỏ phần trước `/` hoặc `\` cuối cùng, bỏ ký tự điều khiển, cắt khoảng
  trắng / dấu chấm cuối, tối đa 255 ký tự, rỗng -> `tep`. `poster` chỉ cho video (`image/jpeg` / `image/webp`; WebP được đổi sang JPEG).
- Hạn mức: tổng `size` ĐÃ KHAI của mọi dòng (kể cả `failed`) tạo trong 24 giờ ≤ `CHAT_MEDIA_DAILY_MB` (mặc định 2048); `upload-url`
  60 lần / phút / người (`RATE_LIMIT`).
- Chống trùng theo `(người tải, sha256, loại)`: dòng `ready` còn object -> `dedup: true`, cùng `media_id`, không tải lại (tên trong
  request bị bỏ qua, tin mang tên riêng); `pending` / `failed` -> cùng khoá, URL mới (`size` phải khớp, không thì `BAD_REQUEST`);
  `processing` -> `MEDIA_NOT_READY`; `blocked` -> `MEDIA_BLOCKED`. Không chống trùng giữa hai người dùng.
- `complete`: chưa PUT -> `MEDIA_NOT_UPLOADED` (dòng về `pending`, PUT rồi gọi lại); kích thước / sha256 lệch hoặc dò loại sai -> dòng
  `failed`, object bị xoá (`MEDIA_MISMATCH` / `MEDIA_TYPE`); có mã độc -> `blocked`. Không giữ transaction trong lúc làm việc với kho.
- Khoá object: tạm `chat/in/u<uid>/<yyyymm>/<hex32>` (+ `.p.jpg` ảnh bìa; chỉ khoá tạm được ký PUT, ILM xoá sau 1 ngày); cuối
  `chat/m/u<uid>/<yyyymm>/<hex32>`, ảnh nhỏ `<khoá cuối>.t.jpg`, ảnh bìa `<khoá cuối>.p.jpg`. Bucket riêng tư, không có quyền ẩn danh.
- URL đọc: presigned GET sống `CHAT_MEDIA_URL_TTL_MIN` phút (mặc định 60, ép trong 5..720), ký kèm `response-cache-control: private,
  max-age=<hạn>`; image / video / voice `inline` đúng MIME đã dò; `file` LUÔN `application/octet-stream` + `attachment; filename*=UTF-8''...`.
  URL được cache trong tiến trình nửa hạn (chuỗi không đổi -> cache trình duyệt trúng). URL là link mang quyền: người rời nhóm vẫn mở được URL
  đã nhận tới khi hết hạn. Tin `file`: `attachments[].url` ký theo `file_name` của chính tin (tải về đúng tên hiển thị);
  `GET /media/:id?download=1&message_id=<id tin>` cũng trả link `attachment` đúng tên đó (giao diện dùng đường này).
- Dọn tệp (janitor 30 phút / lần): `processing` quá 10 phút -> `pending`; `pending` / `failed` không đổi quá 2 giờ -> `failed` + xoá object
  (≤ 200 dòng / lượt); dòng `pending` / `failed` tạo quá 24 giờ bị xoá (tới lúc đó vẫn tính vào hạn mức); tệp `ready` không tin nào dùng quá
  24 giờ bị xoá cùng object; dòng `blocked` giữ lại. Dòng còn tin dùng không bao giờ bị đánh `failed` / xoá; object xoá trong lúc
  giữ khoá dòng (upload-url cấp lại URL cùng khoá phải chờ); một bước lỗi không chặn các bước sau.
- Máy chủ tắt tệp: `config` -> `{enabled: false}`, route tệp khác + tin tệp -> 503 `MEDIA_DISABLED`; tin tệp cũ vẫn đọc được (không có URL).
  Kho chưa sẵn sàng (đang kiểm / tạo bucket) -> 503 `UNAVAILABLE`. Biến môi trường: `ARCHITECTURE.md` mục 10.4, `backend/README.md`.

**Quản trị nhóm** (migration 0022: @nhắc tên, ảnh + mô tả nhóm, link mời, hàng chờ duyệt, chuyển trưởng nhóm, giải tán, cài đặt quyền;
kiểu Go trong `dto_group.go` + các khoá mới trong `dto.go`, mã lỗi trong `errors.go`). Mọi thứ dưới đây chỉ áp dụng cho nhóm
(`type: "group"`); gọi trên chat 1-1 -> 400 `BAD_REQUEST` `Thao tác này chỉ dành cho nhóm` (như `errNotGroup`).

Route mới / đổi (đường dẫn tính từ `/api/v1/chat`, đều `SelfAuth`, thân JSON object; `:request_id` = id yêu cầu vào nhóm):

| Method | Đường dẫn | `Name` | Ai được | Thân -> kết quả |
|---|---|---|---|---|
| `PATCH` | `/conversations/:id` | `chatRenameConversation` (giữ tên rpc, mở rộng thân) | owner / admin; member khi `admins_only_edit_info` = false | `{name?, description?, avatar_media_id?}` -> ConversationDetail. Khoá vắng = giữ nguyên; `description` `""` / null = xoá; `avatar_media_id` null = xoá ảnh. Không có khoá nào -> 400 `Không có gì để cập nhật` |
| `PATCH` | `/conversations/:id/settings` | `chatUpdateGroupSettings` | owner / admin | `{admins_only_send?, admins_only_edit_info?, admins_only_add_members?}` (boolean) -> ConversationDetail. Không có khoá nào -> 400 `Không có gì để cập nhật` |
| `POST` | `/conversations/:id/owner` | `chatTransferOwnership` | owner | `{user_id}` -> ConversationDetail. Người nhận thành `owner`, trưởng nhóm cũ thành `admin` |
| `POST` | `/conversations/:id/disband` | `chatDisbandGroup` | owner | thân rỗng -> `{}` (ngữ nghĩa: mục "Giải tán" bên dưới) |
| `GET` | `/conversations/:id/invite-link` | `chatGetInviteLink` | mọi thành viên đang hoạt động | -> `{invite_link: InviteLink \| null}` (KHÔNG có `token` / `url_path`); null khi chưa có link hiệu lực hoặc nhóm đã giải tán |
| `POST` | `/conversations/:id/invite-link` | `chatCreateInviteLink` | owner / admin; member khi `admins_only_add_members` = false | `{requires_approval?: bool (mặc định false), expires_in?: số giây 3600..2592000 \| null (null / vắng = không hết hạn)}` -> `{invite_link: InviteLink}` CÓ `token` + `url_path`. Link hiệu lực cũ (nếu có) bị thu hồi trong cùng transaction (= "tạo lại link"); member chỉ tạo lại được khi link hiệu lực là của chính mình (link của người khác -> 403 `Bạn không có quyền thu hồi link này`) |
| `DELETE` | `/conversations/:id/invite-link` | `chatRevokeInviteLink` | owner / admin; member chỉ link do mình tạo | -> `{}`; không có link hiệu lực -> `{}` (idempotent) |
| `GET` | `/invites/:token` | `chatInvitePreview` | mọi tài khoản chat đã đăng nhập | -> InvitePreview |
| `POST` | `/invites/:token/join` | `chatJoinByInvite` | mọi tài khoản chat đã đăng nhập | thân rỗng -> `{status: "joined" \| "pending" \| "already_member", conversation_id: id \| null, request_id: id \| null}`; `conversation_id` có khi `joined` / `already_member`, `request_id` có khi `pending` (đã có yêu cầu chờ -> trả lại yêu cầu đó, không tạo mới) |
| `GET` | `/conversations/:id/join-requests` | `chatListJoinRequests` | owner / admin | -> `{requests: [JoinRequest]}` chỉ yêu cầu `pending`, cũ trước, tối đa 500 |
| `POST` | `/conversations/:id/join-requests/:request_id/approve` | `chatApproveJoinRequest` | owner / admin | -> `{status: "approved"}` |
| `POST` | `/conversations/:id/join-requests/:request_id/reject` | `chatRejectJoinRequest` | owner / admin | -> `{status: "rejected"}` (không có tin hệ thống, người xin không được báo) |

Route cũ đổi hành vi: `POST /conversations/:id/members` (`chatAddMembers`) member bị chặn khi `admins_only_add_members` = true
(403 `Chỉ trưởng / phó nhóm được thêm thành viên`); người được thêm có yêu cầu `pending` -> yêu cầu thành `cancelled`.
`DELETE /conversations/:id/members/:user_id` với `user_id` = mình trên nhóm ĐÃ GIẢI TÁN = gỡ nhóm khỏi danh sách của mình (không tin hệ thống).
`GET /media/:id` (`chatMediaGet`): thêm quyền đọc cho thành viên (đang hoạt động hoặc chỉ đọc sau giải tán) của nhóm có
`avatar_media_id` = id. Janitor tệp (`janitorOnce`) PHẢI bỏ qua tệp đang là `avatar_media_id` của một hội thoại (khoá ngoại `restrict`).

Object mới / khoá mới:
- **Mention** `{user_id, offset, length}` (mục "Định dạng @nhắc tên").
- **Message** thêm `mentions?: [Mention]` (sắp theo `offset`; tin không nhắc ai không có khoá này). `last_message` của Conversation cũng mang `mentions`.
- **Conversation** thêm `description` (chuỗi \| null), `avatar` (Media \| null, ảnh `ready` kèm `url` / `thumb_url`), `settings`
  (`{admins_only_send, admins_only_edit_info, admins_only_add_members}` \| null), `disbanded` (bool), `last_mention_seq` (số, 0 = chưa có),
  `unread_mention` (bool = `last_mention_seq > last_read_seq`). `description` / `avatar` / `settings` = null với chat 1-1 và dòng `left: true`;
  dòng `left: true` có `disbanded: false`, `last_mention_seq: 0`, `unread_mention: false`.
- **ConversationDetail** thêm `pending_join_requests` (số yêu cầu `pending`; chỉ owner / admin thấy số thật, người khác 0).
- **InviteLink** `{id, conversation_id, requires_approval, expires_at (\| null), expired (bool, đã quá expires_at), use_count, created_by,
  created_by_name, created_at, token?, url_path?}`. `token` (43 ký tự base64url = 32 byte ngẫu nhiên) và `url_path` (`/chat/join/<token>`)
  CHỈ có trong kết quả `POST .../invite-link`: server chỉ lưu sha256 hex của token. Giao diện tự lưu token vừa tạo (localStorage
  `chat_invite:<user_id>:<conversation_id>`) để hiện / sao chép lại; không còn token thì chỉ còn nút "Tạo link mới" (thu hồi link cũ).
  Link đầy đủ = `location.origin + url_path`.
- **InvitePreview** `{group: {name, description, avatar, member_count}, requires_approval, expires_at, membership: "none" \| "member" \|
  "pending", conversation_id}`: `conversation_id` chỉ khác null khi `membership = "member"`; không lộ danh sách / id thành viên.
- **JoinRequest** `{id, conversation_id, user: User, created_at}`.

Mặc định cờ của nhóm (cả nhóm cũ sau 0022): `admins_only_send = false`, `admins_only_edit_info = true` (giữ hành vi cũ: chỉ trưởng / phó
nhóm đổi tên), `admins_only_add_members = false`.

**Ma trận quyền** (kiểm ở server - REST và `message.send` - giao diện ẩn / khoá nút theo cùng bảng; `owner` = trưởng nhóm, `admin` =
phó nhóm, `member` = thành viên thường):

| Hành động | owner | admin | member |
|---|---|---|---|
| Gửi tin (`message.send`) | có | có | chỉ khi `admins_only_send` = false (không: 403 `FORBIDDEN` `Chỉ trưởng / phó nhóm được gửi tin trong nhóm này`) |
| `typing.start` / `typing.stop` | có | có | khi `admins_only_send` = true: không chuyển cho ai, không báo lỗi (có `req_id` -> `ack {}`) |
| Đổi tên / ảnh / mô tả | có | có | chỉ khi `admins_only_edit_info` = false (403 `Chỉ trưởng / phó nhóm được đổi thông tin nhóm`) |
| Thêm thành viên, tạo link mời | có | có | chỉ khi `admins_only_add_members` = false (403 `Chỉ trưởng / phó nhóm được thêm thành viên` / `... được tạo link mời`) |
| Xem link mời hiện hành | có | có | có |
| Thu hồi link mời | có | có | chỉ link do mình tạo (403 `Bạn không có quyền thu hồi link này`) |
| Xem / duyệt / từ chối yêu cầu vào nhóm | có | có | không (403 `Chỉ trưởng / phó nhóm được duyệt thành viên`) |
| Đổi cài đặt nhóm | có | có | không (403 `Chỉ trưởng / phó nhóm được đổi cài đặt nhóm`) |
| `@Tất cả` | có | có | không (403 `Chỉ trưởng / phó nhóm được nhắc cả nhóm`) |
| Ghim / bỏ ghim (0021, không đổi) | có | có | không |
| Đặt / bỏ phó nhóm (không đổi) | có | không | không |
| Chuyển trưởng nhóm, giải tán nhóm | có | không | không (403 `Chỉ trưởng nhóm được chuyển quyền trưởng nhóm` / `Chỉ trưởng nhóm được giải tán nhóm`) |
| Xoá thành viên (không đổi) | mọi người | chỉ member | không |

**Định dạng @nhắc tên.** `content` vẫn là văn bản thuần chứa đúng chữ hiển thị (`@Tên` lúc gửi, `@Tất cả` cho cả nhóm); vị trí nằm
riêng trong `mentions`:

```json
{"msg_type": "text", "content": "@Bình @Tất cả họp lúc 9h",
 "mentions": [{"user_id": 12, "offset": 0, "length": 5}, {"user_id": 0, "offset": 6, "length": 7}]}
```

- `offset` / `length` tính theo **đơn vị UTF-16** (đúng chỉ số chuỗi JavaScript, `content.slice(offset, offset + length)`), trên `content`
  ĐÃ cắt khoảng trắng hai đầu. Client PHẢI gửi `content` đã `trim()` và tính offset trên chuỗi đó. Server (Go: đổi sang `[]uint16` bằng
  `utf16.Encode([]rune(content))`) vẫn phòng thủ: sau `strings.TrimSpace` trừ số đơn vị UTF-16 đã cắt ở đầu khỏi mọi `offset`.
- `user_id` = id thành viên, hoặc `0` = `@Tất cả`. Đoạn được đánh dấu gồm `@` + tên, KHÔNG gồm khoảng trắng sau. Chữ trong đoạn là bản chụp
  tên lúc gửi (đổi tên sau không sửa tin cũ); giao diện tô đậm đúng đoạn đó, đoạn có `user_id` = mình hoặc 0 tô nổi hơn.
- Luật kiểm (`message.send`, theo thứ tự; sai -> 400 `BAD_REQUEST` trừ khi ghi khác): chỉ nhóm (`Chỉ nhắc tên được trong nhóm`); không với
  `msg_type: "voice"`; tối đa 50 phần tử (`Tối đa 50 lượt nhắc tên mỗi tin`); mỗi phần tử `user_id >= 0`, `offset >= 0`, `length >= 2`,
  `offset + length <=` độ dài UTF-16 của `content`, ký tự tại `offset` là `@`; server sắp theo `offset`, hai đoạn chồng nhau -> lỗi
  (`Vị trí nhắc tên không hợp lệ`); `user_id = 0` mà người gửi là member -> 403 `FORBIDDEN` `Chỉ trưởng / phó nhóm được nhắc cả nhóm`.
  `user_id > 0` không phải thành viên đang hoạt động hoặc là chính người gửi -> phần tử đó bị BỎ (chữ vẫn giữ trong `content`, không lỗi).
  Sau khi bỏ mà rỗng -> lưu NULL (Message không có `mentions`).
- Lưu `chat_messages.mentions` (jsonb, mảng đã chuẩn hoá). Cùng transaction gửi tin: `last_mention_seq = seq` cho mọi người được nhắc
  (`@Tất cả`: mọi thành viên đang hoạt động trừ người gửi). `ack` của `message.send` thêm `mentions` như đã lưu; gửi trùng trả `mentions`
  của tin gốc.
- Client cập nhật dấu `@` theo thời gian thực: `message.new` có phần tử `user_id` = mình hoặc 0 (và người gửi khác mình) -> `last_mention_seq
  = seq`; `unread_mention` = `last_mention_seq > last_read_seq` (đọc tới tin đó thì tắt). Danh sách hội thoại hiện dấu `@` khi `unread_mention`.
- Ô soạn: gõ `@` mở danh sách thành viên đang hoạt động (trừ mình) lọc theo chữ gõ sau `@` (không dấu, không phân biệt hoa thường); owner /
  admin thấy thêm dòng đầu `@Tất cả`. Chọn -> chèn `@<display_name> ` và ghi vị trí; sửa chữ bên trong một đoạn đã chèn thì bỏ phần tử đó.

**Push** (bổ sung mục Push ở trên): người nhận = thành viên đang hoạt động khác người gửi, không có kết nối WebSocket, và (không tắt thông
báo HOẶC được nhắc - tên riêng hay `@Tất cả`). Người được nhắc nhận `body` = `Nhắc đến bạn: ` + `previewBody(...)` (cắt 100 ký tự như cũ),
`title` như cũ, và KHÔNG bị gộp 3 giây (job push riêng cho nhóm người được nhắc). Người không được nhắc giữ luật cũ.

**Giải tán** (`POST /conversations/:id/disband`, chỉ owner). Chọn GIỮ tin (chỉ đọc), không xoá: xoá hàng loạt tin / ghim / tệp của nhóm
1000 người dưới khoá dòng hội thoại tốn và không lấy lại được, tệp còn tin dùng không được janitor xoá, và người dùng vẫn cần tra lại lịch sử.
Trong MỘT transaction (khoá dòng hội thoại): chèn tin hệ thống `A đã giải tán nhóm` (khi mọi người còn là thành viên) -> `disbanded_at =
clock_timestamp()` -> mọi thành viên đang hoạt động `left_at = disbanded_at` (GIỮ `member_role`), `updated_at` -> thu hồi link hiệu lực
-> yêu cầu `pending` thành `cancelled`. Sau commit: `message.new` của tin hệ thống tới mọi thành viên cũ, rồi `conversation.updated`
(`disbanded: true`) tới họ, bỏ cache thành viên.
- Dòng "chỉ đọc" = `left_at = disbanded_at` (người rời TRƯỚC khi giải tán có `left_at` nhỏ hơn, vẫn là dòng `left` thường). Dòng chỉ đọc: hiện
  trong `GET /conversations` / `/sync` như hội thoại thường (tên, ảnh, tin cuối...) với `disbanded: true`, `left: false`, `member_count: 0`,
  `unread: 0`, `unread_mention: false`, `settings` của lúc giải tán; không tính vào badge push. Đọc được: `GET /conversations/:id` (`members: []`,
  `pending_join_requests: 0`), `/messages`, `/pins`, `GET /media/:id` của tin / ảnh nhóm, `GET .../invite-link` (luôn null).
- Mọi thao tác ghi khác trên nhóm đã giải tán -> 410 `GROUP_DISBANDED` `Nhóm đã bị giải tán`: `message.send`, `message.delivered` /
  `message.read` (client không gửi con trỏ cho nhóm `disbanded`), PATCH thông tin / cài đặt, thêm / xoá người khác / đổi vai trò, chuyển trưởng
  nhóm, giải tán lần nữa, link mời, duyệt yêu cầu, ghim / bỏ ghim, `PUT .../mute`. `typing.*`: bỏ qua im lặng.
  410 chỉ dành cho dòng chỉ đọc; người đã rời / bị xoá trước khi giải tán hoặc đã gỡ nhóm khỏi danh sách nhận 403 `FORBIDDEN` như
  người ngoài (kể cả `message.send` / con trỏ qua WS).
- Gỡ khỏi danh sách: `DELETE /conversations/:id/members/<mình>` -> `left_at = now()` (khác `disbanded_at`), không tin hệ thống -> `{}`;
  sau đó dòng thành `left: true`, `disbanded: false` như rời nhóm thường (hết đọc lịch sử). Giao diện: nút "Xoá khỏi danh sách" thay ô soạn
  tin, dòng chữ `Nhóm đã bị giải tán`.

**Link mời / tham gia.**
- `GET /invites/:token` và `POST /invites/:token/join`: token phải khớp `^[A-Za-z0-9_-]{43}$`, không khớp -> 404 `INVITE_INVALID` (không
  đọc DB); tra theo sha256 hex; không có / đã thu hồi (kể cả do giải tán) -> 404 `INVITE_INVALID` `Link mời không tồn tại hoặc đã bị thu hồi`;
  quá `expires_at` -> 410 `INVITE_EXPIRED` `Link mời đã hết hạn`. Preview 60 lần / phút / người, join 20 lần / giờ / người (`RATE_LIMIT`).
- Join, theo thứ tự sau các kiểm trên (khoá dòng hội thoại): đã là thành viên đang hoạt động -> `already_member`; có quan hệ chặn (hai chiều)
  giữa người xin với trưởng nhóm HOẶC người tạo link -> 403 `BLOCKED` `Bạn không thể tham gia nhóm này`; link `requires_approval` -> tạo
  (hoặc trả lại) yêu cầu `pending`, gửi `join_requests.updated` -> `pending`; nhóm đủ 1000 người -> 409 `GROUP_FULL`
  `Nhóm đã đủ 1000 thành viên`; còn lại vào nhóm như `AddMembers` (vai trò member, con trỏ đã nhận / đã xem = `last_seq`, xoá `muted_until`,
  người đã rời được vào lại) + tin hệ thống + `use_count + 1` -> `joined`. KHÔNG cần là bạn bè của ai.
- Duyệt: yêu cầu không có / không còn `pending` / thuộc nhóm khác -> 404 `NOT_FOUND` `Yêu cầu không còn chờ duyệt`; người xin đã là thành viên
  -> yêu cầu `approved`, không tin hệ thống; kiểm lại chặn như lúc xin vào (chặn phát sinh sau khi xin) -> 403 `BLOCKED`
  `Bạn không thể tham gia nhóm này` (yêu cầu vẫn chờ); nhóm đủ -> 409 `GROUP_FULL`; còn lại vào nhóm như join + tin hệ thống + `use_count + 1` của link
  đã dùng. Duyệt / từ chối gửi `join_requests.updated`. Yêu cầu `pending` vẫn duyệt được sau khi link bị thu hồi.
- Tạo link: 30 lần / giờ / người (`RATE_LIMIT`); `expires_in` ngoài 3600..2592000 -> 400 `expires_in phải từ 3600 đến 2592000 giây`.
  Tạo / thu hồi link KHÔNG sinh tin hệ thống. Tối đa 1 link hiệu lực mỗi nhóm (unique index một phần).

**Gói WebSocket mới / đổi** (server -> client; gửi qua bộ chạy tuần tự theo hội thoại, SAU `message.new` của tin hệ thống cùng thao tác):

| Gói | `data` | Khi nào / tới ai |
|---|---|---|
| `message.send` (client -> server) | thêm `mentions?: [Mention]` | luật ở "Định dạng @nhắc tên"; `ack` thêm `mentions` |
| `conversation.updated` | `{conversation_id, name, description, avatar, settings, disbanded, updated_at}` (giống nhau với mọi người nhận) | đổi tên / ảnh / mô tả, đổi cài đặt, giải tán; tới mọi thành viên đang hoạt động (giải tán: mọi thành viên lúc giải tán). Client ghi đè các khoá này của hội thoại |
| `members.updated` | `{conversation_id, member_count}` | thêm người, xoá / rời, đổi vai trò, chuyển trưởng nhóm, vào qua link, được duyệt; tới thành viên đang hoạt động (sau thay đổi). Client cập nhật `member_count`; đang mở chi tiết / bảng thông tin thì tải lại `GET /conversations/:id` (vai trò của chính mình có thể đã đổi) |
| `join_requests.updated` | `{conversation_id, pending_count}` | có yêu cầu mới, duyệt, từ chối, huỷ (do thêm trực tiếp / giải tán); chỉ tới owner / admin đang hoạt động |

Người được duyệt / vào qua link nhận `message.new` của tin hệ thống như thành viên mới (client chưa biết hội thoại thì tải `GET
/conversations/:id` như với `chatAddMembers`). `/sync` thấy mọi thay đổi trên vì mỗi thao tác đều chèn tin hệ thống (đẩy `updated_at`) hoặc
đổi dòng thành viên. Sau mỗi `auth.ok` + `/sync`, client tải lại ghim (`GET .../pins`) của hội thoại đang mở (gói `pins.updated` có thể đã
lỡ khi mất kết nối).

**Tin hệ thống** (`message_type: "system"`, người gửi = người thao tác; mỗi thay đổi một tin, PATCH đổi nhiều khoá thì theo thứ tự
tên -> ảnh -> mô tả; giá trị như cũ thì không có tin):

| Thao tác | Nội dung |
|---|---|
| Đổi tên (không đổi) | `A đã đổi tên nhóm thành “N”` |
| Đặt / đổi ảnh nhóm | `A đã đổi ảnh đại diện nhóm` |
| Xoá ảnh nhóm | `A đã xoá ảnh đại diện nhóm` |
| Đặt / đổi mô tả | `A đã cập nhật mô tả nhóm` |
| Xoá mô tả | `A đã xoá mô tả nhóm` |
| Bật / tắt `admins_only_send` | `A đã bật chế độ chỉ trưởng / phó nhóm được gửi tin` / `A đã tắt chế độ chỉ trưởng / phó nhóm được gửi tin` |
| Bật / tắt `admins_only_edit_info` | `A đã bật chế độ chỉ trưởng / phó nhóm được đổi thông tin nhóm` / `A đã tắt chế độ ...` (cùng đuôi) |
| Bật / tắt `admins_only_add_members` | `A đã bật chế độ chỉ trưởng / phó nhóm được thêm thành viên` / `A đã tắt chế độ ...` (cùng đuôi) |
| Chuyển trưởng nhóm | `A đã chuyển quyền trưởng nhóm cho B` |
| Giải tán | `A đã giải tán nhóm` |
| Vào qua link (không cần duyệt) | `B đã tham gia nhóm qua link mời` (người gửi = B) |
| Duyệt yêu cầu | `A đã duyệt B vào nhóm` |

**Kiểm đầu vào khác:**
- `description`: cắt khoảng trắng hai đầu, rỗng -> xoá; > 500 ký tự (rune) hoặc có NUL -> 400 `Mô tả nhóm tối đa 500 ký tự`.
- `avatar_media_id`: tệp phải của chính người đổi, `media_type = "image"`, `status = "ready"`: không có / của người khác -> 404 `MEDIA_NOT_FOUND`;
  chưa ready -> 409 `MEDIA_NOT_READY`; không phải ảnh -> 400 `Ảnh nhóm phải là tệp ảnh`; máy chủ tắt tệp (chỉ khi đặt ảnh, xoá ảnh luôn được)
  -> 503 `MEDIA_DISABLED`. Client tải ảnh qua `upload-url` / `complete` (loại `image`, nên cắt vuông ≤ 512 px trước) rồi PATCH.
- `chatTransferOwnership`: `user_id` thiếu / ≤ 0 -> 400 `Thiếu user_id`; là mình -> 400 `Bạn đã là trưởng nhóm`; không phải thành viên
  đang hoạt động -> 404 `NOT_FOUND` `Người này không còn trong nhóm`.

**Mã lỗi mới:**

| Mã | HTTP | Khi nào |
|---|---|---|
| `GROUP_DISBANDED` | 410 | thao tác ghi / `message.send` / con trỏ trên nhóm đã giải tán |
| `GROUP_FULL` | 409 | vào qua link / duyệt khi nhóm đã 1000 thành viên đang hoạt động |
| `INVITE_INVALID` | 404 | token sai dạng / không có / đã thu hồi |
| `INVITE_EXPIRED` | 410 | link quá `expires_at` |

**Giới hạn:** mô tả 500 ký tự; 50 lượt nhắc tên / tin; nhóm 1000 thành viên (kể cả vào qua link); link hết hạn sau 1 giờ..30 ngày hoặc không
hết hạn; tối đa 1 link hiệu lực / nhóm; tạo link 30 lần / giờ, preview 60 lần / phút, join 20 lần / giờ mỗi người; hàng chờ trả tối đa 500.

**Giao diện - đường dẫn tham gia:** `/chat/join/:token` (thêm `<Route path="chat/join/:token" element={<Chat />} />` cạnh route `chat`
trong `frontend/src/App.jsx`; Caddy đã `try_files {path} /index.html`). Trang gọi `GET /invites/:token` bằng tài khoản đang chọn của tab,
hiện ảnh, tên, mô tả, số thành viên và nút `Tham gia nhóm` / `Gửi yêu cầu tham gia` (theo `requires_approval`); `membership: "member"` ->
nút `Mở nhóm`, `"pending"` -> `Đang chờ duyệt`. Chưa đăng nhập chat: giữ token ở sessionStorage `chat_join_token`, qua màn đăng nhập rồi quay
lại. Vào được (`joined` / `already_member`) -> `navigate('/chat#c' + conversation_id, {replace: true})`.

**Giai đoạn 2: trả lời, chuyển tiếp, thu hồi, sửa, reaction, tìm kiếm, đa thiết bị** (migration 0023; kiểu Go trong `dto_phase2.go` + khoá
mới trong `dto.go`, mã lỗi trong `errors.go`, giới hạn là hằng trong `dto_phase2.go`). Thao tác trên tin đi qua REST (lỗi rõ ràng,
idempotent); chỉ `message.send` của WebSocket đổi (thêm `reply_to_message_id`). Mọi thay đổi được đẩy tới MỌI thiết bị của mọi thành
viên đang hoạt động (kể cả các thiết bị khác của người thao tác) qua gói WebSocket mới, và bù được khi mất kết nối qua `/sync` + `changes`.

Route mới / đổi (đường dẫn tính từ `/api/v1/chat`; `:message_id` = id tin (duy nhất toàn hệ thống), `:device_id` = id thiết bị):

| Method | Đường dẫn | `Name` | Quyền | Thân / query -> kết quả |
|---|---|---|---|---|
| `PATCH` | `/messages/:message_id` | `chatEditMessage` | SelfAuth | `{content, mentions?}` -> Message sau khi sửa (có `edited_at`, `reactions`). Luật: "Sửa tin" |
| `POST` | `/messages/:message_id/recall` | `chatRecallMessage` | SelfAuth | thân rỗng -> Message đã thu hồi (`recalled: true`). Đã thu hồi rồi -> trả lại Message đó (idempotent). Luật: "Thu hồi" |
| `POST` | `/messages/:message_id/forward` | `chatForwardMessage` | SelfAuth | `{targets: [{conversation_id, client_msg_id}]}` (1..20, không trùng hội thoại) -> `{results: [{conversation_id, ok, ack?, error?: {code, message}}]}` đúng thứ tự `targets`. Luật: "Chuyển tiếp" |
| `PUT` | `/messages/:message_id/reaction` | `chatSetReaction` | SelfAuth | `{reaction: "like" \| "love" \| "haha" \| "wow" \| "sad" \| "angry"}` -> ReactionSummary của tin (đặt mới hoặc thay reaction cũ của mình; giống cũ -> không đổi gì) |
| `DELETE` | `/messages/:message_id/reaction` | `chatRemoveReaction` | SelfAuth | -> ReactionSummary (chưa thả -> giữ nguyên, idempotent) |
| `GET` | `/messages/:message_id/reactions` | `chatListReactions` | SelfAuth | -> `{message_id, reactions: [{user_id, display_name, reaction, created_at}]}` mới trước (tối đa 1000 = cỡ nhóm) |
| `GET` | `/conversations/:id/messages?around_seq=` | `chatListMessages` (thêm query) | SelfAuth | `around_seq` (+ `limit`, mặc định 50, tối đa 100): tin quanh seq đó -> `{messages, has_more, has_newer}`. Luật: "Nhảy tới tin" |
| `GET` | `/conversations/:id/messages/changes?since=&cursor=&limit=` | `chatMessageChanges` | SelfAuth | tin đã sửa / thu hồi / đổi reaction sau mốc -> `{messages: [Message], next_cursor}`. Luật: "Đồng bộ thay đổi" |
| `GET` | `/conversations/:id/messages/search?q=&cursor=&limit=` | `chatSearchConversationMessages` | SelfAuth | tìm trong một hội thoại -> `{hits: [SearchHit], next_cursor}` |
| `GET` | `/search/messages?q=&cursor=&limit=` | `chatSearchMessages` | SelfAuth | tìm trong mọi hội thoại tôi xem được -> `{hits: [SearchHit], next_cursor}` |
| `GET` | `/devices` | `chatListDevices` | SelfAuth | -> `{devices: [Device]}` (thiết bị hiện tại trước, rồi `last_seen_at` mới trước) |
| `DELETE` | `/devices/:device_id` | `chatRevokeDevice` | SelfAuth | đăng xuất từ xa một thiết bị khác của tôi -> `{}` |
| `POST` | `/devices/logout-others` | `chatRevokeOtherDevices` | SelfAuth | đăng xuất mọi thiết bị khác của tôi -> `{revoked: n}` |
| `POST` | `/auth/qr/start` | `chatQrStart` | Public | `{device: {platform, name}}` -> `{qr_id, code, poll_token, expires_in: 120, poll_interval: 2}` |
| `POST` | `/auth/qr/poll` | `chatQrPoll` | Public | `{qr_id, poll_token}` -> `{status, expires_in, approver?: {display_name} (chỉ khi approved), auth?: AuthResult}` |
| `POST` | `/auth/qr/scan` | `chatQrScan` | SelfAuth | `{code}` -> QRSession (thông tin máy đang chờ, cho màn xác nhận) |
| `POST` | `/auth/qr/approve` | `chatQrApprove` | SelfAuth | `{code}` -> `{status: "approved"}` |
| `POST` | `/auth/qr/reject` | `chatQrReject` | SelfAuth | `{code}` -> `{status: "rejected"}` |

Route cũ đổi hành vi: `POST /auth/otp/verify` ghi thêm `user_agent` (header `User-Agent`, cắt 500 ký tự), `last_ip` (IP request),
`login_method = "otp"` cho thiết bị mới và gửi `devices.updated {reason: "login"}` tới các thiết bị khác của tài khoản; `POST /auth/refresh`
cập nhật `last_ip` (Go: `RefreshFrom(ctx, token, ip)`, `Refresh` = `RefreshFrom(..., "")`); `POST /auth/logout` gửi `devices.updated
{reason: "logout"}` tới các thiết bị còn lại. Tổng route REST chat tăng 17 (bảng trên trừ `chatListMessages`).

Object mới / khoá mới (khoá vắng = false / null; JSON chỉ thêm khoá, không đổi khoá cũ):
- **Message** thêm: `reply_to?: ReplyPreview`, `forwarded?: true`, `edited_at?: thời điểm`, `recalled?: true`, `recalled_by?: user_id`,
  `reactions?: ReactionSummary`. `reactions` CHỈ có ở REST (`messages` mọi chế độ, `changes`, kết quả sửa / thu hồi) và chỉ khi tin có
  ít nhất một reaction; `message.new` không có (tin mới chưa có reaction), `message.updated` không có (giữ reaction đang có).
  Tin đã thu hồi: `content: ""`, không `attachments` / `mentions` / `reply_to` / `edited_at`, `forwarded` false, `recalled: true`,
  `recalled_by`. `last_message` của Conversation mang đủ các khoá trên trừ `reactions` và `reply_to`.
- **ReplyPreview** `{message_id, seq, sender_id, sender_name, msg_type, content, file_name?, recalled}`: dựng lúc đọc từ tin gốc
  (luôn là bản mới nhất: tin gốc sửa thì preview đổi theo); `content` văn bản thuần tối đa 200 ký tự (không mentions; tin tệp = chú thích,
  có thể rỗng), `file_name` chỉ tin `file`; tin gốc đã thu hồi -> `recalled: true`, `content: ""`, không `file_name`.
- **ReactionSummary** `{counts: {"like": 2, "love": 1}, total, mine}`: `counts` chỉ chứa code > 0; `mine` = code của người xem hoặc null.
  Giao diện: like 👍 `Thích`, love ❤️ `Yêu thích`, haha 😆 `Haha`, wow 😮 `Wow`, sad 😢 `Buồn`, angry 😡 `Phẫn nộ`.
- **SearchHit** `{conversation_id, conversation_type, conversation_name, message_id, seq, sender_id, sender_name, msg_type, content,
  file_name?, created_at}`: `conversation_name` = tên nhóm / tên người kia của chat 1-1; `content` đầy đủ (client tự cắt đoạn quanh từ khớp
  và tô đậm bằng cùng luật bỏ dấu); không có `attachments`.
- **Device** `{id, platform, name, user_agent, last_ip, login_method: "otp" | "qr" | "dezon", push, online, current, last_seen_at, created_at}`:
  `online` = thiết bị đang có kết nối WebSocket (gateway cài `OnlineDevices`); `current` = thiết bị của chính request.
- **QRSession** `{qr_id, status, platform, device_name, user_agent, request_ip, created_at, expires_at, expires_in}`.

`message.send` thêm `reply_to_message_id?: id` (0 / vắng = không trả lời): tin phải cùng hội thoại (khác / không có -> 404 `NOT_FOUND`
`Không tìm thấy tin nhắn`), không phải tin hệ thống (400 `Không trả lời được tin hệ thống`), chưa thu hồi (410 `MESSAGE_RECALLED`). Dùng được
với mọi `msg_type`. `ack` thêm `reply_to` (như đã lưu); gửi trùng `client_msg_id` -> `reply_to` của tin cũ. Push của tin trả lời như tin thường.

Gói WebSocket server -> client mới (gửi qua bộ chạy tuần tự theo hội thoại SAU commit, nên đúng thứ tự với `message.new` của cùng hội thoại;
tới mọi kết nối của thành viên đang hoạt động, gồm các thiết bị khác của người thao tác):

| Gói | `data` | Khi nào |
|---|---|---|
| `message.updated` | `{conversation_id, action: "edit" \| "recall", message: Message}` (`message` không có `reactions`) | tin được sửa / thu hồi. Client thay tin theo `(conversation_id, seq)`, giữ `reactions` cũ (recall: xoá); sửa `reply_to` của các tin đang trích tin này (edit: `content`; recall: `recalled: true`, `content: ""`); cập nhật `last_message` nếu trùng id |
| `reactions.updated` | `{conversation_id, message_id, seq, counts, total, user_id, reaction}` (`reaction` null = vừa bỏ) | reaction của một tin đổi. Client thay `counts` / `total`; `user_id` là mình thì `mine = reaction` |
| `devices.updated` | `{reason: "login" \| "logout" \| "revoked", device_id}` | CHỈ tới các kết nối của chính tài khoản: có thiết bị mới đăng nhập (OTP / QR), thiết bị đăng xuất, bị đăng xuất từ xa. Bảng thiết bị đang mở thì tải lại `GET /devices` |
| `force_logout` (không đổi) | `{}` | thiết bị bị đăng xuất từ xa / thu hồi; đóng 4403 ngay sau đó (client đã xử lý: xoá phiên của tài khoản đó) |
| `pins.updated` (không đổi) | | thêm hai trường hợp: tin đang ghim bị thu hồi (bỏ ghim, không tin hệ thống), tin đang ghim được sửa (nội dung mới) |
| `receipt.update` (không đổi) | | đã có: con trỏ đã nhận / đã xem đổi -> gửi cả tới các thiết bị khác của chính mình (đồng bộ chưa đọc giữa điện thoại và máy tính) |

**Ma trận quyền** (kiểm ở server; giao diện ẩn nút theo cùng bảng). "Đang hoạt động" = thành viên chưa rời; nhóm đã giải tán -> 410
`GROUP_DISBANDED` cho mọi thao tác ghi dưới đây (đọc / tìm / xem reaction vẫn được với dòng chỉ đọc); đã rời / không là thành viên -> 403
`FORBIDDEN` `Bạn không còn trong cuộc trò chuyện này`; tin không thuộc hội thoại nào tôi xem được -> 404 `NOT_FOUND` `Không tìm thấy tin nhắn`
(không lộ tin tồn tại).

| Thao tác | Ai được | Điều kiện khác |
|---|---|---|
| Trả lời | ai gửi được tin vào hội thoại (luật `message.send`, gồm `admins_only_send`, chặn) | tin gốc cùng hội thoại, không phải tin hệ thống, chưa thu hồi |
| Sửa | CHỈ người gửi, thành viên đang hoạt động | `msg_type = "text"` (ảnh / video / tệp / thoại / hệ thống -> 400 `Chỉ sửa được tin nhắn văn bản`); trong 24 giờ từ `created_at` (quá -> 403 `MESSAGE_TOO_OLD` `Chỉ sửa được tin nhắn gửi trong vòng 24 giờ`); chưa thu hồi (410); nhóm bật `admins_only_send` mà mình là member -> 403 như gửi tin; chat 1-1 đang chặn -> 403 `BLOCKED` |
| Thu hồi tin của mình | người gửi (mọi vai trò, cả chat 1-1) | trong 24 giờ (quá -> 403 `MESSAGE_TOO_OLD` `Chỉ thu hồi được tin nhắn gửi trong vòng 24 giờ`); thu hồi được cả khi đang bị chặn / `admins_only_send` |
| Thu hồi tin người khác (kiểm duyệt nhóm) | owner: tin của mọi người khác; admin: tin của người có vai trò hiện tại `member` hoặc đã rời nhóm | KHÔNG giới hạn thời gian; chỉ trong nhóm (chat 1-1 -> 403 `Bạn chỉ thu hồi được tin của mình`); admin thu hồi tin của owner / admin khác -> 403 `Bạn không có quyền thu hồi tin này` |
| Chuyển tiếp | người đọc được tin nguồn (thành viên đang hoạt động hoặc dòng chỉ đọc của nhóm đã giải tán) | từng đích theo đúng luật `message.send` của đích |
| Reaction | thành viên đang hoạt động (kể cả member khi nhóm bật `admins_only_send`) | không với tin hệ thống (400 `Không thả cảm xúc cho tin hệ thống`) / tin đã thu hồi (410); chat 1-1 đang chặn -> 403 `BLOCKED` |
| Tìm tin, xem reaction, nhảy tới tin, `changes` | thành viên đang hoạt động hoặc dòng chỉ đọc của nhóm đã giải tán | |

**Sửa tin** (`PATCH /messages/:message_id`): `content` cắt khoảng trắng hai đầu, 1..4000 ký tự, không NUL (sai -> 400 như `message.send`);
`mentions` kiểm lại TOÀN BỘ như `message.send` (offset trên content mới; chỉ nhóm; `@Tất cả` chỉ owner / admin); content và mentions như cũ ->
trả tin, không đổi gì, không gói. Có đổi: ghi `content`, `mentions`, `edited_at = now()`, `updated_at = now()`, `chat_conversations.updated_at
= now()` trong một transaction; người MỚI được nhắc có `last_mention_seq` nâng lên seq của tin (không hạ của người bị bỏ nhắc); KHÔNG push,
KHÔNG tin hệ thống. Sau commit: `message.updated {action: "edit"}`, và `pins.updated` nếu tin đang ghim. Hạn mức: sửa + thu hồi 30 lần / phút /
người (429 `RATE_LIMIT` `Bạn thao tác quá nhanh, thử lại sau`).

**Thu hồi** (`POST /messages/:message_id/recall`): một transaction (khoá dòng hội thoại): `content = ''`, `mentions`, `media_id`, `file_name`
-> null (XOÁ thật, không lấy lại được; tệp không còn tin nào dùng sẽ bị janitor dọn sau 24 giờ), `recalled_at = now()`, `recalled_by`,
`updated_at = now()`, `chat_conversations.updated_at = now()`; xoá reaction của tin; bỏ ghim nếu đang ghim. `edited_at` giữ nguyên trong DB nhưng
không trả ra. Không tin hệ thống, không push; push đang xếp hàng (cửa sổ gộp 3 giây) của tin này bị bỏ (`runPush` kiểm `recalled_at`).
`seq`, con trỏ đã nhận / đã xem, số chưa đọc KHÔNG đổi; `last_mention_seq` không hạ. Tin đã thu hồi không chuyển tiếp / trả lời / sửa /
thả cảm xúc được (410 `MESSAGE_RECALLED`), không ghim được (410), không ra trong tìm kiếm. Sau commit: `message.updated {action: "recall"}`,
`pins.updated` nếu vừa bỏ ghim.

**Chuyển tiếp** (`POST /messages/:message_id/forward`): tin nguồn phải đọc được (404 / 403 như ma trận), không phải tin hệ thống (400
`Không chuyển tiếp được tin hệ thống`), chưa thu hồi (410). `targets` rỗng / > 20 -> 400 `Chọn từ 1 đến 20 cuộc trò chuyện`; trùng
`conversation_id` -> 400 `Mỗi cuộc trò chuyện chỉ chọn một lần`; `client_msg_id` không phải UUID -> 400 (cả request). Mỗi đích là MỘT tin mới
(transaction riêng, lỗi của đích này không chặn đích khác): cùng `msg_type`, `content` (chú thích), `file_name`, `media_id` của tin nguồn
(KHÔNG tải lại tệp: dùng chung object; tệp phải `ready`, máy chủ tắt tệp -> lỗi `MEDIA_DISABLED` ở đích đó), `is_forwarded = true`,
không `mentions`, không `reply_to`. Mỗi đích kiểm như `message.send` (thành viên, giải tán 410, `admins_only_send`, chặn) và tốn 1 lượt
hạn mức gửi tin (20 / giây; hết -> lỗi `RATE_LIMIT` ở các đích còn lại). Gửi lại cùng `client_msg_id` cho cùng đích -> `ack` của tin cũ
(`duplicate: true`). Mỗi tin mới phân phối như tin thường (`message.new` + push, body push như tin thường). Quyền đọc tệp của người nhận có
sẵn (thành viên hội thoại có tin dùng `media_id`). Lỗi của một đích: `{ok: false, error: {code, message}}` cùng mã / câu như REST.

**Nhảy tới tin** (`around_seq`): `around_seq` > 0 (khác -> 400), không dùng cùng `before_seq` / `after_seq` (400 `Chỉ dùng một trong
before_seq / after_seq / around_seq`). Trả tin seq trong khoảng `[S - floor(limit/2), ...]` gồm S (S lớn hơn `last_seq` -> kẹp về `last_seq`),
tăng dần theo seq, tối đa `limit`; `has_more` = còn tin cũ hơn, `has_newer` = còn tin mới hơn (khoá `has_newer` chỉ có ở chế độ này).
Client thay danh sách cục bộ bằng trang này khi S nằm ngoài khoảng đang có (rồi lấp chỗ hở bằng `after_seq` như cũ), cuộn tới S và tô sáng 2 giây.

**Đồng bộ thay đổi** (`GET /conversations/:id/messages/changes`): `since` = `sync_cursor` (mili giây) mà client đã dùng cho lần `/sync`
trước (máy chủ trừ 10 giây chồng lấn như `/sync`), hoặc `cursor` = `next_cursor` của trang trước (`cursor` thắng `since`; thiếu cả hai /
sai dạng -> 400). Trả tin có `updated_at >= mốc`, cũ trước theo `(updated_at, id)`, `limit` mặc định 100, tối đa 200; còn nữa thì
`next_cursor` (chuỗi mờ) khác null. Sau mỗi `auth.ok` + `/sync`: với mỗi hội thoại trong kết quả `/sync` mà client đang giữ tin trong bộ
nhớ, gọi `changes` (lặp theo `next_cursor`) rồi thay các tin đã có theo `seq` (KHÔNG chèn tin chưa có - tránh tạo chỗ hở). Sửa / thu hồi /
reaction đều đẩy `chat_conversations.updated_at` nên `/sync` luôn trả hội thoại đó.

**Xem trước / chữ hiển thị** (giao diện; máy chủ không dựng chữ trừ push):
- Bong bóng: tin thu hồi `Tin nhắn đã bị thu hồi` (`recalled_by` khác `sender_id`: `Tin nhắn đã bị trưởng / phó nhóm thu hồi`); nhãn nhỏ
  `Đã chỉnh sửa` (có `edited_at`), `Đã chuyển tiếp` (có `forwarded`); khung trích dẫn = `sender_name` + `content` (rỗng: nhãn tệp như
  `previewBody` - `[Hình ảnh]`, `[Video]`, `[Tệp] <tên>`, `[Tin nhắn thoại]`) hoặc `Tin nhắn đã bị thu hồi`; bấm khung -> nhảy tới tin gốc.
- Danh sách hội thoại: `last_message` thu hồi -> `Tin nhắn đã bị thu hồi` với tiền tố như cũ (`Bạn: ` / `Lan: `); đã sửa -> nội dung mới.
- Thanh soạn tin: đang trả lời `Đang trả lời <tên>` + đoạn trích + nút huỷ; đang sửa `Chỉnh sửa tin nhắn` + nút huỷ (Esc).
- Menu tin: `Trả lời`, `Chuyển tiếp`, `Sao chép`, `Chỉnh sửa`, `Thu hồi`, `Ghim` / `Bỏ ghim`; hỏi lại trước khi thu hồi:
  `Thu hồi tin nhắn này với mọi người?`.
- Push: không có push cho sửa / thu hồi / reaction.

**Tìm tin** (`GET /search/messages`, `GET /conversations/:id/messages/search`; code `service_search.go`):
- Chuẩn hoá (giống hệt ở SQL `chat_search_fold`, Go `foldVN`, giao diện): chữ thường -> bỏ dấu tổ hợp U+0300..U+036F (chuỗi NFD) -> chữ
  có dấu dựng sẵn về không dấu, `đ` -> `d` -> mọi chuỗi ký tự không phải chữ / số thành một khoảng trắng.
- `q`: tối đa 100 ký tự (quá -> 400 `Từ khoá tối đa 100 ký tự`); sau chuẩn hoá tách theo khoảng trắng, lấy 8 từ đầu; tổng số ký tự các từ
  < 2 -> 400 `Nhập ít nhất 2 ký tự để tìm`. Mỗi từ khớp TIỀN TỐ của một từ trong tin, mọi từ phải có (AND), không phân biệt dấu / hoa
  thường, thứ tự tuỳ ý: `bao gi` khớp `Báo giá`, `nguyen` khớp `NGUYỄN`, `xlsx` khớp tệp `bao_gia.xlsx`. tsquery = `'tu1':* & 'tu2':*`
  với `to_tsquery('simple', ...)`; tài liệu = `to_tsvector('simple', chat_search_fold(content || ' ' || coalesce(file_name, '')))` - đúng
  biểu thức của index GIN `idx_chat_messages_content_file_name` (hằng `searchDocSQL` / `searchFilterSQL`).
- Phạm vi: tin trong hội thoại mà tôi đang hoạt động hoặc là dòng chỉ đọc của nhóm đã giải tán (như `GET .../messages`; đã rời thì không
  tìm được tin cũ); trong một hội thoại: không xem được -> 403. Bỏ tin hệ thống và tin đã thu hồi; khớp nội dung văn bản, chú thích ảnh /
  video / tệp và tên tệp (tin thoại không có chữ).
- Thứ tự: MỚI TRƯỚC (`message_id` giảm dần) - không xếp hạng độ khớp (người dùng chat tìm tin gần đây; phân trang ổn định).
  `limit` mặc định 20, tối đa 50; `cursor` = `next_cursor` của trang trước (chuỗi mờ; sai dạng -> 400); hết thì `next_cursor` null.
- Hạn mức 30 lần tìm / phút / người (429 `RATE_LIMIT` `Bạn tìm kiếm quá nhanh, thử lại sau`).
- Bấm một kết quả -> mở hội thoại + `around_seq` = `seq` của kết quả.

**Đa thiết bị** (`CHAT.md` mục 11):
- `GET /devices`: thiết bị của tôi còn phiên (có refresh token chưa hết hạn, chưa dùng) + thiết bị hiện tại; `push` = có push token.
- `DELETE /devices/:device_id`: thiết bị không phải của tôi / không có -> 404 `NOT_FOUND` `Không tìm thấy thiết bị`; là thiết bị hiện tại
  -> 400 `Dùng Đăng xuất để thoát thiết bị này`. Xoá dòng `chat_devices` (kéo theo refresh token + push token), bỏ cache thiết bị, gateway
  `CloseDevice` -> gói `force_logout` + đóng 4403 mọi kết nối của thiết bị đó (access token còn hạn bị từ chối ngay vì middleware kiểm thiết
  bị còn tồn tại; refresh -> 401 `REFRESH_INVALID`), rồi `devices.updated {reason: "revoked", device_id}` tới các thiết bị còn lại.
- `POST /devices/logout-others`: như trên cho mọi thiết bị khác thiết bị hiện tại -> `{revoked: n}`.
- Đồng bộ giữa thiết bị: `message.new` tới mọi thiết bị của người nhận và các thiết bị khác của người gửi; `receipt.update` tới các thiết bị
  của chính mình; `message.updated` / `reactions.updated` / `pins.updated` / `conversation.updated` tới mọi thiết bị của thành viên; lỡ gói
  khi mất mạng -> `/sync` + `changes` + `after_seq`. Thiết bị mới tải lịch sử từ máy chủ (không đồng bộ máy - máy).

**Đăng nhập bằng QR** (`CHAT.md` mục 11 bước 3; code `service_qrlogin.go`, bảng `chat_qr_login_sessions`):

1. Máy mới (web / desktop, chưa đăng nhập) gọi `POST /auth/qr/start {device: {platform, name}}` -> `{qr_id, code, poll_token, expires_in:
   120, poll_interval: 2}`. `code` = 10 ký tự Crockford base32 (`0-9 A-Z` bỏ `I L O U`, 50 bit ngẫu nhiên, `crypto/rand`), hiển thị
   `ABCDE-FGHJK`; máy chủ chỉ lưu HMAC-SHA256(khoá máy chủ, code). `poll_token` = 32 byte ngẫu nhiên base64url, chỉ máy mới giữ (lưu
   sha256), KHÔNG nằm trong QR. Máy chủ ghi `platform`, `name`, `User-Agent`, IP. Giới hạn 20 phiên / 10 phút / IP (429 `RATE_LIMIT`);
   phiên cũ hơn 24 giờ bị xoá ở lần start kế tiếp. Nội dung QR (giao diện dựng): `<origin>/chat/qr#<code>` - camera thường của điện thoại
   mở thẳng trang xác nhận trên web; mã nằm sau `#` nên không vào log máy chủ.
2. Máy mới hiện QR + mã gõ tay, đếm ngược, poll `POST /auth/qr/poll {qr_id, poll_token}` mỗi 2 giây (nhanh hơn 3 lần / 3 giây / qr_id ->
   429). `qr_id` / `poll_token` sai -> 404 `QR_INVALID`. Kết quả `status`: `pending` (chờ quét), `scanned` (KHÔNG kèm tên người quét - mở link tự gọi scan chưa phải đồng ý; hiện
   `Đã quét. Hãy xác nhận trên điện thoại`), `rejected` (`Đăng nhập đã bị từ chối`), `expired` (quá `expires_at`: `Mã đã hết hạn` +
   nút `Tạo mã mới`), `approved` + `auth` (= kết quả `otp/verify` không có `is_new`) - CHỈ một lần: cùng transaction (khoá dòng phiên) tạo
   `chat_devices` (`login_method = "qr"`, `platform` / `device_name` / `user_agent` / `last_ip` của phiên) + refresh token, chuyển phiên sang
   `consumed`; các lần poll sau -> `consumed` không có `auth`. Máy mới lưu phiên như sau `otp/verify` (`saveSession` + `signIn`).
3. Điện thoại / máy đã đăng nhập: quét QR (camera trong app: `BarcodeDetector`, không có thì thư viện `jsqr`) hoặc mở link, hoặc gõ mã
   (`Quét mã QR đăng nhập` trong menu tài khoản) -> `POST /auth/qr/scan {code}` (chấp nhận chữ thường, gạch nối, khoảng trắng, `O` -> `0`,
   `I` / `L` -> `1`, hoặc cả URL). Sai dạng / không có -> 404 `QR_INVALID`; hết hạn -> 410 `QR_EXPIRED`; đã được người khác quét hoặc đã
   duyệt / từ chối / dùng -> 409 `QR_USED`; người đã quét gọi lại -> trả lại thông tin (idempotent). Thành công: `pending -> scanned`, ghi
   `user_id` = người quét, trả QRSession. Hạn mức 20 lần quét / phút / người, tính cả mã sai (chống dò mã).
4. Màn xác nhận: `Đăng nhập Dezon Chat trên thiết bị mới?` + `device_name`, `platform`, `user_agent`, `request_ip`, giờ tạo + cảnh báo
   `Chỉ xác nhận nếu chính bạn đang đăng nhập trên thiết bị này. Không quét mã do người khác gửi.`; nút `Xác nhận đăng nhập` ->
   `POST /auth/qr/approve {code}`, `Từ chối` -> `POST /auth/qr/reject {code}`. Chỉ người đã quét (cùng `user_id`) duyệt / từ chối được (người
   khác -> 409 `QR_USED`); chưa quét -> 400 `Hãy quét mã trước`; hết hạn -> 410. Duyệt: `scanned -> approved`, `expires_at = greatest(expires_at,
   now() + 60 giây)` để máy mới kịp nhận; duyệt lại -> trả `approved` (idempotent).
5. Máy mới nhận token ở lần poll kế tiếp; máy chủ gửi `devices.updated {reason: "login", device_id}` tới các thiết bị khác của tài khoản.
An toàn: mã sống 2 phút, dùng một lần (khoá dòng + chuyển trạng thái), token chỉ trao cho bên có `poll_token` (người thấy QR không lấy được
phiên), người quét thấy thông tin thiết bị trước khi đồng ý, mọi lần quét / duyệt cần access token của tài khoản sẽ được đăng nhập.

**Mã lỗi mới:**

| Mã | HTTP | Khi nào |
|---|---|---|
| `MESSAGE_RECALLED` | 410 | sửa / trả lời / chuyển tiếp / thả cảm xúc / ghim tin đã thu hồi |
| `MESSAGE_TOO_OLD` | 403 | sửa / thu hồi tin của mình quá 24 giờ |
| `QR_INVALID` | 404 | mã QR sai dạng / không có; `qr_id` / `poll_token` sai |
| `QR_EXPIRED` | 410 | quét / duyệt / từ chối phiên quá `expires_at` |
| `QR_USED` | 409 | phiên đã được người khác quét, hoặc đã duyệt / từ chối / dùng |

**Giới hạn:** sửa / thu hồi tin của mình trong 24 giờ; sửa + thu hồi 30 lần / phút; chuyển tiếp tới 1..20 hội thoại / lần (mỗi đích 1 lượt
của 20 tin / giây); reaction 60 lần / phút; 1 reaction / người / tin, 6 loại; trích dẫn 200 ký tự; tìm 30 lần / phút, `q` 100 ký tự, 8 từ,
trang 20..50; `changes` trang 100..200; QR sống 2 phút (+60 giây sau duyệt), 20 phiên / 10 phút / IP, poll 3 lần / 3 giây, quét 20 lần / phút.
Không làm ở giai đoạn này: "xoá ở phía tôi", sửa chú thích ảnh / tệp, lịch sử các lần sửa, ảnh nhỏ trong khung trích dẫn, push khi có reaction.

**Giao diện - đường dẫn xác nhận QR:** `/chat/qr` (thêm `<Route path="chat/qr" element={<Chat />} />` cạnh `chat/join/:token`); trang
đọc mã sau `#`, chưa đăng nhập chat thì qua cổng đăng nhập rồi quay lại (như link mời), rồi mở màn xác nhận (bước 3-4).

**Tin hẹn giờ** (migration 0049, bảng `chat_scheduled_messages`; code `service_scheduled.go`): hẹn một tin VĂN BẢN, tới `send_at` máy chủ
gửi hộ đúng như tôi tự gửi (`message.send`: lưu tin, `message.new` tới mọi thành viên kể cả các thiết bị của tôi, push), kể cả khi tôi offline.
- Scheduled = `{id, conversation_id, content, mentions: [Mention] ([] = không nhắc ai), reply_to_message_id: số | null, send_at, status, created_at}`;
  gói `scheduled.updated` có thêm `message_id` (đã gửi) / `error` (lỗi). `status`: `pending` / `sent` / `canceled` / `failed`.
- Tạo / sửa: cổng như `message.send` (thành viên đang hoạt động, `admins_only_send`, chặn 1-1, nhóm giải tán -> cùng mã lỗi), `content` cắt
  khoảng trắng 1..4000 ký tự, `mentions` / `reply_to_message_id` cùng luật (offset trên content đã cắt), `send_at` RFC3339 từ bây giờ + 30 giây
  tới + 1 năm (`Giờ hẹn phải sau thời điểm hiện tại ít nhất 30 giây`, `Giờ hẹn tối đa 1 năm kể từ bây giờ`, sai dạng -> `send_at phải là
  thời điểm RFC3339 ...`; đều 400 `BAD_REQUEST`). Tối đa 50 tin `pending` / người / hội thoại -> 409 `SCHEDULED_LIMIT`.
- PATCH: khoá vắng = giữ nguyên; đổi `content` mà không gửi `mentions` = bỏ hết nhắc tên; chỉ gửi `mentions` = kiểm trên content hiện tại.
  Tin của người khác / không có -> 404 `NOT_FOUND` (`Không tìm thấy tin hẹn giờ`); đã gửi / huỷ / lỗi -> 409 `SCHEDULED_DONE`. DELETE như vậy
  (status -> `canceled`).
- Mỗi lần tạo / sửa / huỷ / gửi / lỗi: gói WebSocket `scheduled.updated` (data = Scheduled) tới mọi thiết bị của người hẹn.
- Worker (`StartScheduler`, bật ở `cmd/api` qua `Server.StartChatScheduler`, mỗi 15 giây, dừng khi server tắt): lấy từng tin `pending`
  tới hạn bằng `FOR UPDATE SKIP LOCKED` (tối đa 100 / lượt), gửi qua đường của `message.send` với `client_msg_id` = UUID cố định suy từ `id`
  (nhiều instance / chết giữa chừng -> ack trùng, không thêm tin), KHÔNG tính giới hạn 20 tin / giây. Kiểm lại mọi luật lúc gửi: lỗi nghiệp
  vụ (đã rời nhóm, bị chặn, nhóm giải tán, @Tất cả mà không còn là trưởng / phó, tin trả lời đã thu hồi...) -> `failed` + `error` = thông báo
  lỗi; lỗi database -> giữ `pending`, lượt sau thử lại.

`GET /my-proposals/:code` (tag "Mua hàng"):
- admin / super: như `GET /proposals/:code` (`getDeXuat`) - mọi phiếu của công ty; không có -> `Không tìm thấy đề xuất`.
- người khác: chỉ phiếu có `requester_id` = uid của phiên; không có HOẶC của người khác -> `Không tìm thấy phiếu` (cùng một câu, không lộ
  phiếu của người khác có tồn tại). Lỗi nghiệp vụ trả HTTP 500 như mọi lỗi `apperr` khác, không phải 404.
- Kết quả = đúng object của `getDeXuat` (đầu phiếu + `items`). `GET /proposals/:code` vẫn chỉ Admin (nhân viên 403).

`POST /work-items/import/parse` (tag "Công tác"): quyền như `ctSave` (`spPerms.edit`, không có -> `Tài khoản không có quyền thêm dữ liệu`,
HTTP 500 như `ctSave`). Thân `{base64: string (bắt buộc), ext: "xlsx" | "csv" (mặc định xlsx)}` -> `{rows: [...], loi: [{dong, msg, ten, row}]}`.
Máy chủ KHÔNG ghi gì; lưu vẫn qua `POST /work-items` (`ctSave`).
- Chỉ đọc sheet đầu (`qscore.SheetRows`, cùng bộ đọc với `importParse`). Dòng tiêu đề tìm trong 15 dòng đầu, so không phân biệt hoa thường
  và khoảng trắng (chuẩn hoá NFC). 16 cột của file mẫu `/mau-nhap-cong-tac.xlsx`: Nội dung công việc->`ten`, Hạng mục->`hangMuc`,
  Số hạng mục->`maNhom`, Loại báo giá->`loai`, Cách tính->`mode`, ĐVT->`dvt`, Khối lượng->`kl`, Diện tích->`dt`, Hệ số->`hs`,
  Nhà thầu->`ncc`, Giá bán lẻ->`dg`, Đơn giá nhà thầu->`dgnt`, Ghi chú->`gc`, Thông số kỹ thuật->`thongSo`, Phạm vi ứng dụng->`phamVi`,
  Ảnh->`hinhAnh`. Cột "Thứ tự"->`thuTu` tuỳ chọn (file mẫu không có): số nguyên ≥ 0, sai thì vào `loi`.
- Loại báo giá: Khái toán chi tiết / Khái toán sơ bộ / Dự toán · Nhân công / Dự toán · Vật tư; Cách tính: Khối lượng × đơn giá /
  Diện tích × hệ số / Chỉ tính khối lượng / Chỉ liệt kê. Hai cột này cũng nhận thẳng mã (`kt_chitiet`, `item`...). Ô trống ->
  `kt_chitiet` / `item`. Nhãn lạ -> `loi`, trường đó để trống trong `row`.
- Bỏ qua: dòng không có tên, dòng có cột A bắt đầu "Ghi chú:" mà các ô khác trống (dòng 5 của file mẫu). Thiếu Hạng mục -> `loi`.
  Tối đa 2000 công tác; quá số đó thêm 1 `loi` không kèm `row`.
- Số (`kl`, `dt`, `hs`, `dg`, `dgnt`): ô số của xlsx giữ nguyên; chuỗi (mọi ô CSV, ô chữ xlsx) đọc kiểu VN như form (`qscore.N`):
  `"450.000"` = 450000, `"1.234,5"` = 1234.5; bỏ khoảng trắng và đuôi đ / ₫ / vnđ / vnd; `1.2E+03` đọc như số JS; ô trống -> `""`.
  Chữ khác -> `"<Tiêu đề cột> 'abc' không phải số"`; số âm -> `"<Tiêu đề cột> '-5' không được âm"` (ràng buộc `ck_work_items_* >= 0`); ô sai
  để `""` trong `row`.
- `dong` = số dòng thật trong file, tính cả dòng trống xen giữa (xlsx: `<row r>` của sheet đầu; CSV: đếm cả dòng trống và ô xuống dòng
  trong ngoặc kép).
- Lỗi file trả HTTP 400: `Chưa có nội dung file`, `Không tìm thấy dòng tiêu đề có cột 'Nội dung công việc' - hãy dùng file mẫu`,
  `File không có sheet dữ liệu`, `Không đọc được file Excel (.xlsx) - file hỏng hoặc không phải .xlsx. ...`, `Không đọc được file CSV - ...`.

`POST /work-items/export` (tag "Công tác", `service_export_list.go` `ExportWorkItemsXlsx`): quyền Xuất ở QS (`accMW("export", "QS", accQS)`, như
`/export/cong-tac`; thiếu -> 403 `Tài khoản không có quyền xuất ở QS`). Thân `{rows: [...]}` theo đúng thứ tự xuất, tối đa 5000 dòng (thừa bị cắt):
- `{id}` = công tác trong database: máy chủ đọc lại bằng `CtListFor` (lọc theo công ty, cắt giá như đường đọc), bỏ mọi giá trị client gửi;
  id không có / thuộc công ty khác -> bỏ dòng. Object không có `id` = công tác dựng sẵn của giao diện: lấy giá trị client gửi (khoá như `ctSave`).
- Không còn dòng nào -> 400 `{"error":"Không có dòng nào để xuất"}`. Thành công: 200, thân là file `.xlsx` (không bọc phong bì),
  `Content-Disposition: attachment; filename="cong-tac-xay-dung.xlsx"`, `X-Row-Count` = số dòng đã ghi.
- Cột (tiêu đề khớp bộ đọc của `/work-items/import/parse`, file nhập lại được): STT, Mã sản phẩm, Dòng sản phẩm, Tên sản phẩm, Mô tả (các việc
  của Thông số kỹ thuật, bỏ dòng `## ...`, đánh số `1.`), Nhà cung cấp / nhà thầu, Đơn vị tính, Khối lượng, Giá cost nhà thầu, Chiết khấu của
  nhà thầu (%), Giá đại lý (giá Dezon), Lợi nhuận/giá vốn mục tiêu (%), Đơn giá (Dezon), Chiết khấu cho khách hàng (%), Đơn giá (sau chiết khấu),
  LN sau CK/giá vốn - Markup (%), LN sau CK/giá bán - Margin (%), Lợi nhuận (VND), Ghi chú, Loại báo giá, Cách tính, Số hạng mục, Diện tích, Hệ số,
  Thứ tự, Phạm vi ứng dụng, Hình ảnh, Thông số kỹ thuật (nguyên văn, giữ dòng `## ...`; cột cuối). Cột tính ra (Đơn giá sau CK, Markup, Margin,
  Lợi nhuận) chỉ có ở dòng "Khối lượng × đơn giá" và bị bộ đọc bỏ qua; %LN mục tiêu chỉ ghi số đã lưu (NULL -> ô trống, không suy từ Đơn giá
  và Giá đại lý: số suy ra có thể âm, nhập lại báo lỗi).
- Quyền số: nhóm `pt` bị ẩn (`SecureHiddenErr`, lỗi đọc quyền -> trả lỗi) hoặc bỏ quyền xem mục `ptDgnt` -> không có 4 cột phía giá vốn và 3 cột
  lợi nhuận; bỏ quyền xem mục `ptDg` -> không có Đơn giá, CK khách, Đơn giá sau CK và 3 cột lợi nhuận. Áp cho mọi dòng, kể cả dòng dựng sẵn.
- Nhập lại: file có cột "Tên sản phẩm" / "Dòng sản phẩm" nên đọc theo bố cục bảng Phần thô. Ô Thông số kỹ thuật có giá trị -> `thongSo` nguyên
  văn, bỏ qua Mô tả (file xuất trước khi có cột này: Mô tả -> `## Thông tin chính` + các việc). Mã sản phẩm giữ nguyên: chỉ file có cột
  "Mã số bản vẽ" (kiểu I.Prilem) mới lọc mã không trông như mã (`ctLaMa`). Đơn giá trống mà có Giá đại lý + %LN: MROUND như Excel (làm tròn
  1e-6 trước: 100000 × 1,255 -> 126000).

`POST /products/:key/private-copy` (tag "Sản phẩm", `materials/service_private_copy.go` `CopySharedProduct`). Thân: không có (bỏ qua).
Kết quả `{ok: true, id, ma, ten}` (`id` = id dòng mới). Lỗi nghiệp vụ trả HTTP 500 `{error}` như mọi lỗi `apperr.New` của module.
- `:key` = id dòng (toàn chữ số) của sản phẩm trong kho chung Dezon (`recordId` của dòng `spChung` trong `GET /products`). Mã SP không dùng
  làm khoá (nhiều biến thể cùng mã); khoá không phải số -> `Không tìm thấy sản phẩm trong kho chung`.
- Quyền = `canTab('sanpham')` của giao diện, làm lại ở máy chủ (GIẢ ĐỊNH M10.1): super được; công ty có danh sách tính năng (`tinh_nang`)
  mà thiếu `sanpham` -> không ai được (kể cả admin); admin được; nhân viên cần `SpPerms.edit` VÀ tab `sanpham` trong perms. Không đủ ->
  `Tài khoản không có quyền thêm dữ liệu`. Điều kiện này chỉ có ở route này: `createProductGated` / `importGated` / `updateProductGated`
  không xét tab hay tính năng.
- Công ty hiện hành không bật `dung_sp_dezon` / chính là Dezon -> `Công ty chưa được dùng kho chung Dezon` (vế "super không xem công ty
  nào" không còn xảy ra từ migration 0086: super luôn có công ty hiện hành).
- Đọc `db_san_pham` (noScope) `id=:key` và `cong_ty_id` = id công ty chính (`la_cong_ty_chinh=is.true`, cột `companies.is_main`, migration
  0087; trước đó là công ty mã `dezon`); không có -> `Không tìm thấy sản phẩm trong kho chung`.
- Sản phẩm được chỉ định cho riêng tài khoản (`ownNcc`, N62; giới hạn thương hiệu `ownNccBrands`, N65) chỉ xem: xét theo mức thương hiệu của công ty, không tính chỉ định: `hidden` -> 403
  `Sản phẩm được chỉ định chỉ xem, không sao chép`, `view` -> bản sao không có giá, `price` -> chép như thường.
- Dòng mới chép mọi cột có giá trị TRỪ `id`, `cong_ty_id`, `da_duyet`, `nguoi_duyet`, `ngay_duyet`, `nguoi_tao`, `ngay_tao`, `nguoi_sua`,
  `ngay_cap_nhat`, `nhom_bt`, `gia_dai_ly` (cột sinh); công ty = công ty hiện hành, `da_duyet` mặc định false (Chưa duyệt), `nguoi_tao` /
  `ngay_tao` = người chép (như `SaveDbProduct`, cùng nhánh thiếu cột). Không chép combo, biến thể (`nhom_bt`), yêu thích.
- Trùng mã SP + trục biến thể (`nhiet_do_mau_k`, `cong_suat_w`, `goc_chieu_deg`, `mau_sac`, thêm `kich_thuoc` khi ngành vs / son hoặc có
  `kich_thuoc`; ngành trống thì suy từ hạng mục như `SaveDbProduct`; `''` = null) trong công ty hiện hành -> `Công ty bạn đã có sản phẩm mã <mã>`,
  không ghi gì. Hai yêu cầu cùng qua phép kiểm thì lần chèn sau vấp unique index (23505) và trả đúng câu đó. SP kho chung không có mã thì
  không kiểm trùng.
- Ghi thêm: lịch sử `db_san_pham_history` trường `SAO CHÉP TỪ KHO DEZON` (`<tên> (từ SP #<key> kho Dezon) (bởi <user>)`); nhật ký
  `sao_chep_sp_dezon`; xoá cache danh mục. Sau đó `GET /products` của công ty trả bản riêng và ẩn dòng kho chung trùng ĐỦ khoá kiểm trùng ở
  trên (`ARCHITECTURE.md` mục 10.4). Bản sao sửa / xoá / duyệt như sản phẩm thường.

`POST /companies/expiry-reminders` (tag "Công ty", `companies/expiry.go`; không có hàm `/api/:fn` tương ứng, parity 80 hàm giữ nguyên):
- Thân `{dryRun?: boolean}`. CHỈ gửi thật khi `dryRun === false` (boolean); thiếu `dryRun`, thân rỗng / `{}` / không phải object, hay
  giá trị khác (vd chuỗi `"false"`) = CHẠY THỬ: không gửi, không ghi gì.
- Quét mọi công ty `active` khác false có `han_dung` trong [hôm nay, hôm nay + 30] (giờ VN), không giới hạn số dòng.
- Kết quả `{dryRun, ngay: "YYYY-MM-DD" (giờ VN), soCongTy (số công ty tới mốc chưa nhắc), soThongBao (số thông báo đã gửi),
  ds: [{id, ten, hanDung, conLai, moc, mocCu, soAdmin, canGui, daGui, loi?}]}`, `ds` sắp theo `conLai` tăng dần. `mocCu` null khi chưa nhắc
  hoặc giá trị cũ ngoài tập {30,14,7,3,1,0}. `loi` có thể là `Không gửi được thông báo: ...` (mốc đã được trả lại, lần sau gửi lại),
  `Chỉ gửi được k/n admin: ...` (giữ mốc), `Không ghi được mốc, chưa gửi: ...`, `Không đọc được danh sách admin`.
- Thông báo kind `expiry_notice` cho mỗi admin đang hoạt động (role admin, active) của công ty: tiêu đề `Công ty sắp hết hạn sử dụng`
  (ngày 0: `Công ty hết hạn hôm nay`), thân `Gói của <tên> hết hạn ngày dd/mm/yyyy (còn N ngày). Liên hệ quản trị hệ thống để gia hạn.`,
  `refId` = id công ty. Nhật ký `audit_log` action `nhac_gia_han` (công ty = công ty được nhắc).
- Job nền gọi cùng hàm lúc 8h05 giờ VN mỗi ngày (`ARCHITECTURE.md` mục 10.4).

Đăng ký công ty (tag "Công ty", `companies/service_register.go`, migration 0092_company_registration; không có hàm `/api/:fn` tương ứng):
- Cột mới của `cong_ty` (code -> database): `phan_loai` -> `company_type` (khoá phân loại người dùng của `frontend/src/pages/QS/lib/companyTypes.js`),
  `khach_hang` -> `registrant_name` (Khách hàng = người điền đăng ký), `nguoi_phu_trach` -> `manager_username` (Người phụ trách = tên đăng nhập
  người duyệt / người tạo), `duyet_luc` -> `approved_at`, `trang_thai_dk` -> `registration_status` (`pending` | `approved` | `rejected`;
  NULL = công ty do super tạo tay).
- Object công ty của REST `GET /companies` (sau `soUser`), `POST /companies`, `PATCH /companies/:id`, `POST /companies/:id/approve|reject`
  thêm 6 khoá cuối: `phanLoai`, `khachHang`, `nguoiPhuTrach` (username), `nguoiPhuTrachTen` (họ tên tra từ `users`, không có thì `""`),
  `trangThaiDk` (`""` khi tạo tay), `duyetLuc` (thời điểm hoặc `""`). Hàm rpc `listCongTy` / `createCongTy` / `updateCongTy`, `congTy` lúc
  đăng nhập / `GET /auth/me` giữ nguyên khoá cũ (golden).
- `POST /auth/register` (công khai, giới hạn riêng 1 lần / 5 giây mỗi IP, vượt -> 429 `Quá nhiều yêu cầu, vui lòng thử lại sau`). Thân
  `{phanLoai, ten, ma?, email, sdt, hoTen, username, password}` -> `{username, choDuyet: true}`. Tạo trong 1 transaction công ty
  (`active` false, `trang_thai_dk` pending, `khach_hang` = hoTen) + tài khoản role admin của công ty
  (`username` chưa có đuôi `.<mã>` thì máy chủ nối; mật khẩu băm như tạo tài khoản thường); tạo tài khoản lỗi thì không còn công ty.
  Gói theo hạng mục đặt ở Quản trị Dezon Pro (mặc định hệ thống `newCompany`, `contracts.NewCompanyDefaulter`): `tinh_nang`,
  `gioi_han_user` lấy từ `newCompany.theoLoai[phanLoai]`, không có thì gói chung `newCompany` (chưa đặt gì: `tinh_nang` rỗng = đủ tính năng,
  `gioi_han_user` 10); loại có trần quyền riêng thì `tinh_nang` suy từ trần (`CeilingFeatures`: tab / phân hệ được xem), trần không mở
  phân hệ nào thì giữ danh sách của gói; trần quyền công ty lấy `theoLoai[phanLoai].quyen` (không có thì không đặt trần), ghi cùng transaction
  (`contracts.CompanyCeilingSetter`, như `PUT /companies/:id/access`; không có = không đặt trần). Sau khi duyệt, tài khoản của công ty chỉ thấy
  các quyền trong trần đó.
  `dungSpDezon` true của gói -> `dung_sp_dezon` true (thiếu cột -> lỗi `Chưa bật được kho SP chung: ...`; sau commit bỏ danh mục đệm);
  `chiaSe` của gói -> đặt chia sẻ dữ liệu Dezon cùng transaction (`contracts.DezonShareSetter`, access, người sửa `he-thong`, luật như
  `PUT /companies/:id/dezon-share` nhưng mã dự án không còn thuộc công ty chính bị bỏ thay vì báo lỗi; chưa có công ty chính -> bỏ qua),
  lỗi thì huỷ cả công ty. Gói không đặt 2 khoá này: như cũ. Super tạo / sửa công ty không bị áp (form Tạo công ty tự điền ở giao diện).
  Nhật ký `register_company` (công ty = công ty mới) sau commit. Lỗi 400: `Phân loại người dùng không hợp lệ` (thiếu / lạ),
  `Khách mua hàng chưa đăng ký được ở trang này. Vui lòng liên hệ Dezon.` (`khach`), `Chưa nhập tên tổ chức`, `Chưa nhập họ tên`,
  `Thông tin đăng ký quá dài`, `Mã phải có chữ hoặc số`, mã dành riêng (câu như tạo công ty), `Chưa nhập email`, `Email không hợp lệ`,
  `Chưa nhập số điện thoại`, `Số điện thoại không hợp lệ` (chỉ số, `+().-` và khoảng trắng, >= 9 chữ số), `Mật khẩu tối thiểu 4 ký tự`,
  `Chưa nhập tên đăng nhập`, lỗi tên đăng nhập của module users; 409: `Mã công ty "<mã>" đã tồn tại`,
  `Tên đăng nhập "<tên>" đã có người dùng — chọn tên khác`.
- Đăng nhập tài khoản của công ty đang khoá: `trang_thai_dk` pending -> `Đăng ký đang chờ Dezon duyệt`; rejected ->
  `Đăng ký đã bị Dezon từ chối — liên hệ Dezon để biết thêm`; còn lại câu cũ `Công ty "<tên>" đang bị tạm khoá`.
- `POST /companies/:id/approve` (super): chỉ khi đang chờ duyệt (ghi có điều kiện, hai người bấm cùng lúc chỉ một người ghi được):
  `active` true, `trang_thai_dk` approved, `nguoi_phu_trach` = người bấm, `duyet_luc` = bây giờ -> object công ty. `POST /companies/:id/reject`:
  `trang_thai_dk` rejected, giữ `active` false. Không chờ duyệt -> 409 `Công ty này không ở trạng thái chờ duyệt`; không có -> 404
  `Không tìm thấy công ty`; admin / subadmin / nhân viên -> 403 `Chỉ quản trị hệ thống`. Nhật ký `approve_company` / `reject_company`.
- `POST /companies` (super) nhận thêm `phanLoai`, `khachHang`, `nguoiPhuTrach` (thiếu = người tạo). `PATCH /companies/:id` chỉ đụng khoá gửi
  lên: `phanLoai`, `khachHang` (chỉ super, người khác gửi thì bỏ qua như trường gói dịch vụ), `nguoiPhuTrach` (chỉ super, người khác -> 403
  `Chỉ quản trị hệ thống mới giao được người phụ trách`; phải là tài khoản có thật, `""` = bỏ giao; không có -> 400
  `Không có tài khoản "<tên>" để giao phụ trách`). `phanLoai` lạ -> 400 `Phân loại người dùng không hợp lệ`.

Tài khoản nhà cung cấp (N62, tag "Công ty", `companies/service_supplier.go`; tạo chỉ super; xem danh sách, lựa chọn và chỉ định (nút Chỉ định ở
QS > Nhà cung cấp) cho super hoặc Mod của Dezon Pro (`middleware.RequireSuperOrMod`, Perm khai `rpc.Super`): Mod chỉ thấy / sửa công ty nhà cung cấp
được giao (`actor.Cts`), công ty khác như không có (danh sách bỏ, chỉ định 404 `Không tìm thấy nhà cung cấp`); người khác 403 `Chỉ quản trị hệ thống`,
chưa đăng nhập 401 `NOAUTH`; phần chỉ định
cần migration 0104 `user_dezon_suppliers`, chưa chạy thì đọc như chưa chỉ định ai, lưu báo lỗi thiếu migration; giới hạn thương hiệu (N65) cần
migration 0105 cột `supplier_brands`; không có hàm `/api/:fn`):
- `POST /supplier-accounts`, thân `{ten, ma?, username, hoTen?, email?, sdt?, password, nhaCungCap?: [tên], thuongHieuNcc?: {tên: [thương hiệu]}}`
  -> `{company: <object công ty>, user: {id, username, hoTen}, nhaCungCap, soChiDinh, thuongHieuNcc}`.
  Tạo trong 1 transaction công ty loại `ncc` (`active` true, `dung_sp_dezon` chỉ true khi có `nhaCungCap`, kể cả khi gói bật, người phụ trách = người tạo) +
  tài khoản admin; `nhaCungCap` chỉ định cho đúng tài khoản admin này. `ma` trống = sinh từ `ten`; `username` thiếu đuôi `.<mã>` thì máy chủ nối; `hoTen` trống = `ten`. Gói (tính năng, giới hạn
  tài khoản, trần quyền) theo loại `ncc` của `newCompany`; gói có danh sách tính năng thì luôn thêm `sanpham`, `import`; không áp `chiaSe`.
  Nhật ký `create_supplier_account`. Lỗi 400: thiếu / sai dữ liệu (`Chưa nhập tên nhà cung cấp`, các câu như `POST /auth/register`); 409: trùng
  mã công ty hoặc tên đăng nhập.
- `GET /supplier-accounts` -> `{suppliers: [{id, ten, ma, active, trangThaiDk, dungSpDezon, soSp, choDuyet, taiKhoan: [{id, username, hoTen,
  role, active, nhaCungCap, soChiDinh, thuongHieuNcc}], nhaCungCap, soChiDinh, thuongHieuNcc}]}`: gồm cả nhà cung cấp tự đăng ký; `soSp` = sản phẩm của chính công ty đó, `choDuyet` = số chưa duyệt; `taiKhoan` không
  gồm super, cũ nhất trước. Hai khoá cuối ở mỗi tài khoản: `nhaCungCap` (tên nhà cung cấp trong kho Dezon chỉ định cho tài khoản đó, `[]`
  khi chưa có), `soChiDinh` (số sản phẩm kho Dezon ghi các tên đó, không cộng vào `soSp`; không tính bản chép ở kho Dezon của sản phẩm do chính
  công ty đó tạo, vì tài khoản đó đã thấy bản gốc; nhà cung cấp có giới hạn thương hiệu chỉ đếm sản phẩm các thương hiệu đó). Khoá cuối
  `thuongHieuNcc` (N65): `{"<tên nhà cung cấp>": ["<thương hiệu>"]}`, chỉ nhà cung cấp có giới hạn, `{}` khi không có. Ba khoá cùng tên ở cấp
  công ty = hợp mọi tài khoản, mỗi sản phẩm đếm một lần; nhà cung cấp có tài khoản không giới hạn thì không giới hạn, còn lại hợp các thương hiệu.
- Chỉ định theo tên nhà cung cấp ghi trên sản phẩm (`nha_cung_cap`), không chỉ theo thương hiệu vì một thương hiệu có thể do nhiều nhà cung cấp bán;
  mỗi nhà cung cấp được giới hạn thêm theo thương hiệu (N65, `thuongHieuNcc`): nhà cung cấp không có khoá = mọi thương hiệu của nó (kể cả thương
  hiệu thêm sau), có khoá = chỉ sản phẩm có thương hiệu trong danh sách (so không phân biệt hoa thường / khoảng trắng; sản phẩm không ghi thương
  hiệu thì không thuộc), chọn đủ mọi thương hiệu = không giới hạn (không lưu khoá):
  sản phẩm kho Dezon ghi các tên đó hiện thẳng ở tài khoản được chỉ định, chỉ xem, đủ giá, không sao chép (`contracts.SupplierAssigner`, access;
  chỉ định cho TỪNG TÀI KHOẢN: tài khoản khác cùng công ty không thấy theo, kể cả admin; super đang "xem như" công ty, Mod và job Lark theo công ty
  thấy hợp mọi tài khoản; tài khoản chuyển công ty thì chỉ định cũ hết hiệu lực;
  vượt trần chia sẻ của loại công ty; chỉ có hiệu lực khi công ty còn là loại `ncc`, đổi loại thì theo trần của loại mới, đổi lại thì dùng tiếp); hàng cùng thương hiệu của nhà cung cấp khác giữ mức cũ. Công ty chưa dùng kho Dezon thì bật
  `dung_sp_dezon` trong cùng transaction và mọi sản phẩm, dự án khác của Dezon lưu là ẩn; đã dùng thì phần chia sẻ còn lại giữ nguyên.
  - `GET /supplier-accounts/supplier-options` -> `{suppliers: [{ten, soSp, thuongHieu: [tên thương hiệu trên sản phẩm], thuongHieuSp: [{ten, soSp}]}]}`,
    sắp theo tên; `thuongHieuSp` (khoá cuối, N65) = số sản phẩm của nhà cung cấp đó theo từng thương hiệu, xếp theo tên (sản phẩm không ghi
    thương hiệu không tính).
  - `PUT /supplier-accounts/:id/accounts/:userId/suppliers` (`:id` = công ty), thân `{nhaCungCap: [tên], thuongHieuNcc?: {tên: [thương hiệu]}}`
    (thay cả danh sách của tài khoản đó, `[]` = bỏ hết, giữ `dung_sp_dezon`; `thuongHieuNcc` thiếu / null = không giới hạn) -> `{nhaCungCap,
    soChiDinh, congTy: {nhaCungCap, soChiDinh, dungSpDezon, thuongHieuNcc}, thuongHieuNcc}` (`nhaCungCap`, `soChiDinh`, `thuongHieuNcc` ngoài
    cùng là của tài khoản, `thuongHieuNcc` = giới hạn đã lưu, viết như trong kho; `congTy` = hợp mọi tài khoản của công ty). 400: thiếu khoá /
    không phải mảng chuỗi (`Danh sách nhà cung cấp chỉ định không hợp lệ`), tên không có trong kho Dezon; `thuongHieuNcc` không phải object hoặc
    giá trị không phải mảng chuỗi (`Thương hiệu chỉ định phải theo dạng {tên nhà cung cấp: [thương hiệu]}`), khoá không phải nhà cung cấp trong
    `nhaCungCap` (`Thương hiệu chỉ định phải thuộc nhà cung cấp được chỉ định`), danh sách rỗng, thương hiệu không có trên sản phẩm của nhà cung
    cấp đó (câu do access trả); cùng các câu cho `POST /supplier-accounts`; 404 `Không tìm thấy nhà cung cấp`: không có, không phải loại `ncc`, hoặc Mod không được giao công ty đó;
    404 `Không tìm thấy tài khoản`: `:userId` không thuộc công ty đó, là super hoặc Mod.
  - Cả tạo lẫn sửa: sau commit xoá danh mục sản phẩm đệm, nhật ký `set_supplier_assign` (ghi rõ tài khoản và công ty; nhà cung cấp có giới hạn
    ghi kèm thương hiệu, vd `Lyk (Lyk)`).
- Kho sản phẩm riêng bắt đầu trống. Super nhập sản phẩm bằng các route sẵn có với `x-view-company` = công ty vừa tạo; sản phẩm Chưa duyệt, chỉ lên
  kho Dezon khi super duyệt (`/product-reviews`, N61).

Tham số / kiểm tra mới trên route cũ (chi tiết ở `ARCHITECTURE.md` mục 10.4):

- `PATCH /users/:id` (`adminUpdateUser`): khoá thân `email` (tuỳ chọn). Trùng email đang lưu (trim + chữ thường) = không đổi, không ghi.
  Đổi: trim + chữ thường; `""` / null = xoá; sai dạng -> `Email không hợp lệ`; trùng tài khoản khác cùng công ty ->
  `Email đã dùng cho tài khoản khác trong công ty`. `POST /users` (`adminCreateUser`) không đổi.
- `PATCH /users/:id` (`adminUpdateUser`, 2026-12-10, migration 0086 `users.company_id` NOT NULL): super gửi khoá `congTyId` rỗng
  (`""` / null / false) -> `Tài khoản phải thuộc một công ty — chọn công ty rồi lưu lại.`; không gửi khoá thì giữ công ty cũ.
  Mọi tài khoản, kể cả super, luôn thuộc một công ty.
- `POST /companies/:id/users` (`createCongTyUser`, chỉ bản Go 2026-12-10): id công ty (`:id`, rpc args[0]) rỗng / trắng -> `Tài khoản phải thuộc một công ty — chọn
  công ty rồi tạo lại.`, không ghi gì.
- `DELETE /companies/:id` (`deleteCongTy`, chỉ bản Go 2026-12-10): công ty còn tài khoản super -> `Công ty này đang chứa tài khoản quản
  trị hệ thống — chuyển tài khoản đó sang công ty khác trước khi xoá.`, không xoá gì.
- `DELETE /companies/:id` (`deleteCongTy`, chỉ bản Go 2026-12-10, migration 0087): công ty chính (`is_main` = true) bị từ chối, không xoá
  gì (câu lỗi ở `companies/model.go`). Công ty chính giữ kho sản phẩm chung, khách Mời thầu công khai, báo cáo Lark, phạm vi nhà cung cấp.
- `PATCH /companies/:id` (`updateCongTy`, chỉ bản Go 2026-12-10, migration 0087): super gửi được khoá `ma` (mã công ty) cho MỌI công ty,
  kể cả công ty chính. Mã được chuẩn hoá và kiểm trùng như khi tạo (`createCongTy`: `slugMa`, trùng công ty khác -> lỗi, không ghi gì;
  câu lỗi ở `companies/model.go` / `service.go`). Đổi mã không ảnh hưởng công ty chính: máy chủ nhận ra công ty chính bằng cờ `companies.is_main`
  (`la_cong_ty_chinh` trong code), không còn bằng mã cứng `dezon`. Không có công ty chính -> các tính năng của công ty chính tắt / rỗng
  như trước khi không có công ty mã `dezon`.
- Tên đăng nhập đuôi mã công ty (2026-12-10): tài khoản không phải super có username dạng `<tên>.<mã công ty>` (công ty mã `decox` ->
  `dung.decox`). Áp cho `POST /users` (`adminCreateUser`), `PATCH /users/:id` (`adminUpdateUser`) khi đổi username hoặc khi super chuyển
  công ty, `POST /companies/:id/users` (`createCongTyUser`) và admin tạo kèm khi `POST /companies` (`createCongTy`). Máy chủ quyết định:
  username gửi lên chưa có đuôi `.<mã>` thì tự nối thêm (giao diện chỉ cho gõ phần đầu, đuôi hiện sẵn cạnh ô nhập); kết quả vẫn qua luật
  username cũ (chữ thường, `^[a-z0-9._-]{3,}$`, duy nhất toàn hệ thống). Super miễn (đặt tên tự do). Tài khoản đang có không theo quy tắc
  giữ nguyên tên, chỉ bị áp khi đổi username. Super chuyển tài khoản sang công ty khác: username đuôi `.<mã cũ>` đổi thành `.<mã mới>`.
  Câu lỗi ở `users/model.go` / `users/service.go`.
- `PATCH /companies/:id` (`updateCongTy`) đổi khoá `ma` (2026-12-10): mọi tài khoản của công ty đó có username đuôi `.<mã cũ>` đổi thành
  `.<mã mới>` trong CÙNG transaction với lệnh đổi mã; một tên mới trùng tài khoản khác -> 409, không đổi gì (cả mã lẫn username).
  Đăng nhập bằng email không ảnh hưởng. Mã công ty là đoạn đầu đường dẫn giao diện (`https://<tên miền>/<mã>/qs`, xem
  `frontend/src/services/companyPath.js`), nên `createCongTy` / `updateCongTy` từ chối (400) mã trùng đoạn đầu route của app
  (`ROUTE_SEGS`: `qs`, `chat`, `cai-dat`...) hoặc đường dẫn máy chủ (`api`, `files`, `media`, `export`, `upload`, `healthz`, `api-docs`,
  `assets`...). Danh sách và câu lỗi ở `companies/model.go`.
- Super (từ 0086 thuộc một công ty) không tính vào giới hạn tài khoản của gói (`user_limit`, kiểm khi tạo tài khoản) và số người dùng
  của công ty (danh sách / thống kê công ty).
- Nhật ký thao tác (`audit_log`) của super ghi theo công ty bị tác động (công ty của tài khoản / công ty được sửa), không theo công ty
  riêng của super.
- Thông báo của chính người dùng (đọc / đánh dấu đã đọc) lọc theo người nhận, không theo công ty hiện hành: super đang "Xem như" công
  ty khác vẫn thấy thông báo của mình.
- Các nhánh "super chưa chọn công ty -> 400 / danh sách rỗng" ghi ở bảng route trên vẫn còn trong code nhưng không còn xảy ra với phiên
  hợp lệ từ migration 0086 (super không "Xem như" thì làm việc trên công ty của mình).
- `POST /companies`, `PATCH /companies/:id` (`createCongTy`, `updateCongTy`): `mauChinh` khác null phải là `""`, `#RGB` hoặc `#RRGGBB`,
  khác -> `Màu chính phải dạng #RRGGBB`. `createCongTy` không lưu màu: lưu bằng `updateCongTy` sau khi tạo.
- `PATCH /companies/:id` (`updateCongTy`), M17.3: patch có `hanDung` thì đọc `cong_ty` trước khi update (lỗi đọc bỏ qua); super đổi `hanDung`
  sang ngày khác thì một lệnh RIÊNG đặt `nhac_moc` = `nhac_lan_cuoi` = NULL (chỉ khi đang khác null; lỗi chỉ ghi log). Kết quả trả về và
  nhật ký không đổi.
- `POST /product-delete-requests` (`requestDeleteProducts`): khoá thân `lyDo` (rpc args[1]), tuỳ chọn. Trim; rỗng / thiếu / không phải chuỗi
  = không ghi gì (lệnh chèn như khi không có lý do). Có chữ: ghi `delete_requests.note` trong CÙNG lệnh chèn và nối `": <lyDo>"` vào thông báo gửi admin.
  > 500 ký tự (đếm theo ký tự Unicode) -> `Lý do tối đa 500 ký tự`.
- `POST /product-delete-requests/:id/resolve` (`resolveDeleteRequest`): khoá thân `lyDo` (rpc args[2]), tuỳ chọn, chỉ dùng khi
  `approve = false`. Có chữ: lệnh RIÊNG (sau lệnh giành quyền) ghi `resolution_note`, lỗi lệnh này (vd 42703 khi chưa chạy 0010) chỉ ghi
  log; nối `": <lyDo>"` vào thông báo `delete_rejected`. Kiểm độ dài như trên, TRƯỚC khi giành quyền.
- `GET /product-delete-requests` (`listDeleteRequests`): mỗi dòng nối cuối `lyDo` (cột `note`), `lyDoTuChoi` (cột `resolution_note`).
- `POST /purchase-orders/:code/resolve` (`resolvePurchaseRequest`): sau khi đổi trạng thái thành công, lệnh RIÊNG ghi `nguoi_duyet`
  (ho_ten || username của người duyệt; không đọc được tài khoản -> username của phiên) + `ngay_duyet` (ISO). Lỗi chỉ ghi log
  `[mua hàng] ghi người duyệt lỗi: ...`, việc duyệt vẫn trả `{ok:true}`.
- `POST /purchase-orders` (`sendPurchaseRequest`): sau khi gửi thẻ Lark, lệnh RIÊNG ghi `ket_qua_gui` = `"ok"` (lark = true) / `"loi"`
  (webhook lỗi, không có URL, thẻ không dựng được) cho MỌI mã vừa lưu (đè `"pending"` mặc định hoặc `ketQua` client gửi). Lỗi chỉ ghi log
  `[mua hàng] ghi kết quả gửi Lark lỗi: ...`. Kết quả trả về không đổi.
- Khoá kết quả mới (nối CUỐI object): `getPurchaseOrders` (`GET /projects/:id/purchase-orders`) `nguoiDuyet`, `ngayDuyet`, `ketQuaGui`
  (chuỗi, `""` khi null); `getPurchaseOrder` (`GET /purchase-orders/:code`) `kenhGui`, `ketQuaGui`; `listPurchaseRequests`
  (`GET /purchase-orders`) `resolver`, `resolvedAt` (nguyên dạng, null khi chưa duyệt).
- `POST /projects/:id/quotation/export` (`exportBaoGia`): khoá thân `opts` (tuỳ chọn; rpc: tham số thứ 9, 8 tham số cũ giữ nguyên thứ tự):
  `{coverMau: 'm1'|'m2', org: {ten, logo, lines: [string]}, tongKet: {ngay: 'dd/mm/yyyy', hieuLuc: số ngày, dot: [{noiDung, pct, soTien}],
  ghiChu: [string], nguoi}}`. Client dựng mọi chữ / số bằng đúng hàm của bản xem trước (`bgOrg_`, `bgTongKetData_` trong `lib/quote.js`);
  máy chủ chỉ in, không tính lại. Có `opts`: tờ bìa có tên + dòng địa chỉ / liên hệ công ty (logo nhúng nếu tải được PNG/JPG qua http(s)
  hoặc `/media?token=`; SVG, địa chỉ nội bộ, `data:` -> bỏ, không lỗi), dòng "Hiện trạng" (nhiều dòng giữ xuống dòng), Mẫu 1 khi
  `coverMau='m1'` (6 cột NO | HẠNG MỤC | NỘI DUNG | CHI PHÍ DỰ KIẾN | TỶ TRỌNG | MÔ TẢ, ô NO / HẠNG MỤC gộp dọc theo mục lớn);
  `cols[i].w` (px) -> bề rộng cột sheet chi tiết (px/7); sheet "Tổng cộng" thêm "Ngày báo giá · Hiệu lực", TIẾN ĐỘ THANH TOÁN, GHI CHÚ &
  ĐIỀU KHOẢN, Người lập. Giới hạn: chuỗi ≤ 500 ký tự, ≤ 10 dòng công ty, ≤ 20 đợt, ≤ 30 ghi chú, w ≤ 2000 px. Không có `opts` (thiếu / null /
  không phải object): file giống TỪNG BYTE như trước (`w` trong `cols` bị bỏ qua).
  `opts.chiPhiBia` `{stt: số}`: người chỉ có quyền Xuất (không lưu được tờ bìa) gửi chi phí mục lá tự tính; chỉ nhận số hữu hạn ≥ 0, mục lá có sẵn,
  không ghi database; bỏ qua mục bị ẩn chi phí và khi tài khoản có luật theo hạng mục / người tạo (dùng số tính theo quyền).
- `PUT /projects/:id/cover` (`saveCover`): dòng có `chiPhi` < 0 -> HTTP 400 `Chi phí dự kiến không được âm (mục <stt>).`
  (`(dòng <n>)` khi thiếu stt), không ghi gì. Chỉ route REST; rpc `saveCover` giữ lỗi ràng buộc của DB (golden `save-neg`).
  Đổi lỗi SAU khi gọi `saveCover` (lỗi ràng buộc `ck_cost_estimate_lines_cost` -> 400) nên thứ tự kiểm giống rpc: dự án không tồn tại /
  khác công ty vẫn báo `Bản nháp không còn tồn tại...` trước, kể cả khi có chi phí âm.
- Object dự án (`getProjects`, `getProject`, `createProject`, `updateProject`, `duplicateProject`, `bootstrap.projects`, REST `/projects*`):
  nối cuối khoá `hienTrang` (cột `projects.current_condition`, migration 0011). `updateProject` chỉ ghi khi client gửi khoá `hienTrang`
  (kể cả rỗng); `createProject` ghi khi khác rỗng.

Tài liệu Swagger của 80 route cũ là dữ liệu đóng băng nên KHÔNG ghi các khoá mới này.

### 2.2 Vai trò `subadmin` (nhãn giao diện "Admin", M14.7, migration 0057)

`users.role` = `subadmin`: giữa nhân viên (`staff`) và quản trị công ty (`admin`). Quản lý tài khoản NHÂN VIÊN của công ty mình,
chỉ trong phạm vi quyền thực của chính mình; quyền dữ liệu của chính nó tính như nhân viên (`access_grants` / `users.permissions`,
giao với trần công ty). `actor.IsAdmin()` = false; `actor.CanManageStaff()` = admin hoặc subadmin (super cũng qua; Mod ở công ty
được giao cũng qua, mục 2.3).
Từ 2026-12-17 vai trò này ĐÓNG: không ai (kể cả super) tạo mới hay nâng tài khoản lên `subadmin` qua `POST` / `PATCH /users`
(-> 400 `Không tạo mới hay nâng tài khoản lên vai trò Admin phụ (subadmin) được nữa: chọn quản trị công ty hoặc nhân viên`, không ghi
gì); gửi lại `role: "subadmin"` cho tài khoản đang là subadmin vẫn được; tài khoản subadmin đang có hoạt động như dưới đây. Xếp tài
khoản (`/users/placed`, `/users/:id/placement`, chỉ super) giữ như cũ.

- Middleware `middleware.RequireStaffManager()`: không token -> 401 `NOAUTH`; nhân viên -> 403 `{"error":"Không có quyền (chỉ Admin)"}`
  (giống từng byte `RequireAdmin`); subadmin / admin / super qua. Route dùng nó vẫn khai `Perm: rpc.Admin`. Gắn ở nhóm `/users` và ở
  `GET` / `PUT /users/:id/access`, `GET` / `PUT /users/:id/owner-access`, `GET` / `PUT /users/:id/brand-access`, `GET` / `PUT /users/:id/product-scope`. Trong nhóm `/users`: `GET /users/product-approvers` gắn thêm `RequireAdmin()`,
  `PUT /users/:id/product-approval` gắn `RequireAdmin()` + `RequireSuper()`; `GET /audit-log` giữ `RequireAdmin()` -> subadmin 403.
- Cổng `/api/<fn>`: 80 hàm giữ nguyên quyền (`tests/fixtures/registry.json` đóng băng): subadmin gọi `adminListUsers`, `adminCreateUser`...
  -> 403 `Không có quyền (chỉ Admin)`. `role` trong `/api-docs.json` (đóng băng) vẫn ghi `staff | admin | super`.
- `GET /users`: subadmin chỉ thấy tài khoản `staff` của công ty mình + chính mình.
- `POST /users`: subadmin chỉ tạo `staff` (gửi `role` khác `staff` -> 403 `Admin chỉ tạo / sửa được tài khoản nhân viên`); công ty
  luôn là công ty của phiên, giới hạn số tài khoản theo gói vẫn áp. `perms` phải trong quyền của chính mình; thêm `da_duyet` khi chính
  mình không có -> `Bạn chưa có quyền duyệt sửa thông tin dự án nên không cấp được quyền này cho nhân viên`; mức sản phẩm "sửa không
  cần duyệt" (không `sp_edit`, không `sp_duyet`) khi chính mình chỉ có `sp_edit` -> `Bạn chỉ được sửa sản phẩm (chờ duyệt) nên không
  cấp được quyền sửa sản phẩm không cần duyệt`; `sp_duyet` không cấp được (`duoc_duyet_sp` chỉ có hiệu lực với `role = admin`).
  Tạo xong (và sau khi subadmin sửa `perms` của nhân viên) server ghi dòng `access_grants` với `granted_by` = subadmin nếu tài khoản
  chưa có dòng, nên quyền của nhân viên luôn bị cắt theo quyền của subadmin.
- `PATCH /users/:id`, `PUT /users/:id/password`, `PUT /users/:id/active`, `DELETE /users/:id`: chỉ tài khoản `staff` cùng công ty
  (admin / subadmin khác -> `Admin chỉ tạo / sửa được tài khoản nhân viên`; super: không tìm thấy như trước). `role` chỉ giữ / đặt
  `staff`. Nhân viên có quyền ma trận vượt quá subadmin -> 403 `Tài khoản này có quyền vượt quá quyền của bạn: <Module> > <Tab> > <Thao tác>`;
  nhân viên có `sp_duyet` / `da_duyet` / mức sản phẩm mà subadmin không có -> 403
  `Tài khoản này có quyền duyệt mà bạn không có nên bạn không quản lý được`.
- Tự sửa chính mình: đổi `hoTen`, `email`, `phongBan` và đặt mật khẩu; khoá `perms` bị bỏ qua (không báo lỗi); `role` khác `subadmin`
  -> `Không thể tự đổi vai trò của tài khoản đang đăng nhập`.
- `GET /users/:id/access`: nhân viên cùng công ty hoặc chính mình. `PUT /users/:id/access`: chỉ nhân viên KHÁC cùng công ty
  (chính mình / subadmin khác -> 403 `Admin chỉ phân quyền được cho tài khoản nhân viên khác trong công ty`; admin -> 403
  `Chỉ quản trị hệ thống mới phân quyền được cho quản trị công ty` như trước); `grants: null` -> 403
  `Admin phải chọn quyền cụ thể, không đặt được theo mặc định cũ`; quyền hiện có của người nhận vượt quá -> `Tài khoản này có quyền vượt
  quá quyền của bạn: ...`; quyền muốn cấp vượt quá -> `Không cấp được quyền vượt quá quyền của bạn: ...` như admin.
- `GET /access/me`: `grantable` của subadmin = quyền thực của chính nó (trần ma trận trong hộp tài khoản). Nhân viên / subadmin (không phải Mod)
  có mức theo thương hiệu mặc định `hidden` thêm `supplierAccount: true`; còn bị giới hạn theo thương hiệu thêm khoá
  `brandScope: {defaultLevel, brands: {"<tên>": "<mức>"}}` (giao diện ẩn thẻ thương hiệu mức `hidden` ở tab Nhà cung cấp).
  Khoá cuối luôn có (N67): `companyType` = `cong_ty.phan_loai` của công ty đang làm việc (vd `"ncc"`: công ty nhà cung cấp, áp cả admin
  công ty đó; Mod = công ty được giao đang chọn); super chỉ có giá trị khi "xem như" (`x-view-company`), không thì `""`; công ty
  chưa phân loại / không còn -> `""`; lỗi đọc -> trả lỗi.
- Dòng quyền do subadmin cấp (`granted_by` = subadmin) bị cắt theo quyền THỰC của subadmin (đệ quy lên admin; vòng lặp hoặc sâu
  quá 3 cấp -> rỗng). Subadmin bị xoá / hạ vai trò / đổi vai trò -> các dòng nó đã cấp bị cắt theo quyền lúc đó (`FreezeGrantsBy`).
- Subadmin KHÔNG: sửa thông tin công ty (`updateCongTy`) / trần quyền công ty (`/companies/:id/access` chỉ super), duyệt mua hàng,
  đề xuất, yêu cầu xoá sản phẩm, `deleteDbProduct`, xem nhật ký; không tính là admin khi giữ admin cuối cùng của công ty; không nhận
  thông báo / nhắc gia hạn dành cho admin.
- Admin sửa / hạ subadmin đang có được; tạo mới / nâng lên subadmin đã đóng (xem đầu mục); chỉ super (và Mod, mục 2.3) nâng lên `admin`.
- Database phải chạy 0053 TRƯỚC khi tạo subadmin, không thì lỗi ràng buộc `ck_users_role`.

### 2.3 Mod của Dezon Pro quản lý tài khoản (module users, 2026-12-17)

Mod (`users.mod_he_thong`, role lưu `staff`, `actor.Mod`; công ty làm việc = header `x-view-company`, phải thuộc công ty được giao,
middleware auth `modCompany`) dùng ĐÚNG các route của quản trị công ty: `GET` / `POST /users`, `PATCH` / `DELETE /users/:id`,
`PUT /users/:id/password`, `PUT /users/:id/active`, `GET` / `PUT /users/:id/access`, `/owner-access`, `/brand-access`. Công ty luôn là
công ty đang làm việc.

- `actor.ModInCompany()` = Mod có `ct` thuộc `Cts`; `actor.CanManageStaff()` tính cả nó nên `RequireStaffManager()` cho qua. Mod không
  còn công ty / gọi thẳng service với công ty không giao -> 403 `Công ty này không được giao cho bạn`. Cổng `/api/admin*` vẫn chặn Mod.
- Trong công ty đó Mod làm như quản trị công ty và thêm: tạo `admin` / `staff`, sửa / hạ / nâng lên `admin`, đặt mật khẩu, khoá, xoá
  tài khoản quản trị công ty (vẫn giữ admin đang hoạt động cuối cùng). `perms` / phân quyền do Mod cấp không vượt quyền thực của Mod
  (trần công ty giao với vai trò của Mod); `sp_duyet` mới không cấp được (như admin chưa được giao duyệt). `PUT /users/:id/access` cho
  tài khoản quản trị công ty: Mod đặt được (admin công ty vẫn 403 `Chỉ quản trị hệ thống mới phân quyền được cho quản trị công ty`),
  `grants` phải nằm trong quyền thực của Mod; bỏ phân quyền riêng (`null`) = admin có trọn trần công ty, rộng hơn Mod thì 403
  `Không cấp được quyền vượt quá quyền của bạn: ...`. `/owner-access`, `/brand-access` vẫn không áp cho admin (400 như cũ).
- `GET /access/staff-roles` gắn `RequireStaffManager()`, service cho admin, super và Mod ở công ty được giao (phạm vi = công ty đang
  làm việc, `allowed` theo quyền thực của Mod); subadmin -> 403 `Không có quyền phân quyền`. `CheckStaffRole` (xếp nhân viên vào nhóm quyền
  khi Mod tạo / sửa) cũng nhận Mod.
- `/auth/me`, đăng nhập của Mod thêm khoá cuối `modTatCaCt` (`users.mod_tat_ca_ct`): true = được giao mọi công ty, giao diện cho chọn
  "Tất cả công ty" khi Mod tạo Mod khác.
- Bị chặn (không ghi gì): `role: "super"` hoặc `dev` truthy khi tạo / sửa -> 403 `Mod không tạo, sửa, khoá hay xoá được tài khoản Super
  Admin hoặc Dev`; đích là super (Super Admin, Dev) -> cùng câu 403; đích là Mod (kể cả chính mình) -> 403 `Tài khoản Mod chỉ sửa ở khối
  Quản trị Dezon Pro`; `congTyId` khác công ty đang làm việc: không được giao -> 403 `Công ty này không được giao cho bạn`, được giao ->
  400 `Mod chỉ quản lý tài khoản của công ty đang làm việc: chọn công ty đó ở thanh trên cùng rồi thử lại` (Mod không chuyển tài khoản
  sang công ty khác); tài khoản công ty khác -> `Không tìm thấy tài khoản` như admin; `role: "subadmin"` mới -> 400 (mục 2.2).
- `POST /users/platform`, `PUT /users/:id/platform` (`usersCreateMod`, `usersUpdateMod`): `Perm: rpc.Login` + `RequireLogin()`, service
  kiểm: super hoặc Mod, người khác -> 403 `Chỉ quản trị hệ thống hoặc Mod của Dezon Pro`. Thân như super (`username, password, hoTen,
  email, roleId, allCompanies, companyIds`). Mod: công ty giao cho Mod mới / Mod được sửa phải nằm trong công ty của chính mình (Mod
  "tất cả công ty" giao được mọi phạm vi kể cả `allCompanies: true`) -> không thì 403 `Chỉ giao cho Mod các công ty bạn đang được giao`;
  sửa Mod đang có công ty ngoài phạm vi của mình (hoặc "tất cả" khi mình không có) -> 403 `Mod này được giao công ty ngoài phạm vi của
  bạn nên bạn không sửa được`; sửa chính mình -> 403 `Không tự sửa vai trò hay công ty được giao của chính mình`. `roleId` vẫn phải là
  vai trò cấp Nhân viên. `GET /users/platform`, `/users/placed`, `/users/:id/placement` giữ như cũ.
- `PUT /users/:id/department-role` (`usersDepartmentRole`): middleware đổi sang `RequireStaffManager()` (Perm vẫn `rpc.Admin`); service
  nhận quản trị công ty hoặc Mod ở công ty được giao (xếp nhân viên của công ty đang làm việc, nhóm quyền không vượt quyền của Mod);
  subadmin qua middleware nhưng bị service chặn 403 `Chỉ quản trị công ty xếp được nhóm quyền cho nhân viên`.

### Tài khoản: xếp vào công ty / vai trò (module users, 2026-12-14)

Route chỉ bản Go, `Perm: rpc.Super`, gắn thẳng trên `/api/v1` với `middleware.RequireSuper()` (không qua nhóm `/users`): admin /
subadmin / nhân viên -> 403 `{"error":"Chỉ quản trị hệ thống"}`. Tài khoản có thể "Chưa thuộc công ty" (`users.company_id` null; tài khoản
không phải super chưa thuộc công ty vẫn không đăng nhập được). `role` nhận `admin` | `subadmin` | `staff`; có `roleId` (vai trò tự tạo,
`access_roles`) thì vai trò = cấp gốc của vai trò đó và `users.custom_role_id` = `roleId` (`roleId: null` = bỏ liên kết).

| Method | Đường dẫn | Tên | Mô tả |
| --- | --- | --- | --- |
| `GET` | `/users/unassigned` | `usersUnassigned` | Tài khoản chưa thuộc công ty (không gồm super) -> `{users: [tài khoản như GET /users]}` |
| `POST` | `/users/placed` | `usersCreatePlaced` | `{username, hoTen, email, password, congTyId (null = chưa thuộc công ty), role, roleId}` -> `{user}`. Có công ty thì tên đăng nhập nối đuôi `.<mã công ty>`, không có thì giữ tên trần. Lỗi: tên / mật khẩu / vai trò / công ty sai 400; vai trò tự tạo không có 400 `Không tìm thấy vai trò đã chọn - tải lại trang rồi thử lại.`; trùng tên (toàn hệ thống), tên là người tạo sản phẩm của tài khoản đã xoá, trùng email trong công ty, đủ suất gói 409 |
| `PUT` | `/users/:id/placement` | `usersPlacement` | `{congTyId (null = chưa thuộc công ty), role, roleId}` -> `{user}`. Đổi công ty: bỏ đuôi `.<mã cũ>` (tài khoản chưa thuộc công ty: bỏ đuôi `.<x>` khi `x` là mã một công ty đang có) rồi nối `.<mã mới>`, đổi tên kéo theo dữ liệu mang tên cũ (cùng transaction); kiểm suất gói và trùng email ở công ty mới; xoá quyền riêng của tài khoản ở công ty cũ (`DropUserAccess`). Admin / subadmin rời công ty hoặc đổi cấp: cắt sẵn quyền nhân viên do nó cấp (`FreezeGrantsBy`). Không đổi gì -> trả tài khoản hiện tại. Lỗi: tài khoản super 400 `Không chuyển tài khoản quản trị hệ thống bằng cách kéo thả.`; không có 404; admin đang hoạt động cuối cùng của công ty cũ rời đi / bị hạ 409 `Phải còn ít nhất 1 admin đang hoạt động`; trùng tên / email / đủ suất 409 |

`PATCH /users/:id` đổi `role` khác cấp gốc của vai trò tự tạo tài khoản đang theo -> server bỏ `custom_role_id` sau khi lưu.

### Tài khoản Dev của Dezon Pro (module users, migration 0096, 2026-12-17)

Dev = tài khoản `role: "super"` có cờ `users.is_dev` (code `la_dev`). Dev qua mọi route `RequireSuper` như super, trừ các luật dưới đây
(máy chủ quyết định, `users/service_dev.go`). Super Admin = super không có cờ Dev.

- Kết quả tài khoản (`GET /users`, `GET /users/platform` mục `admins`, `POST` / `PATCH /users`, `GET /auth/me`, `user` của đăng nhập): thêm
  khoá cuối `"dev": true` khi là Dev; không phải Dev thì KHÔNG có khoá (không gửi `false`).
- `POST /users` (`adminCreateUser`, cả `POST /companies/:id/users`): khoá thân `dev` (boolean). Chỉ đi với `role: "super"`; `dev` true
  với vai trò khác -> 400 `Chỉ tài khoản Super Admin mới đặt được cờ Dev`. Dev tạo `role: "super"` mà không gửi `dev: true` -> 403
  `Dev không tạo, sửa, khoá hay xoá được tài khoản Super Admin`.
- `PATCH /users/:id` (`adminUpdateUser`): khoá thân `dev` tuỳ chọn; không gửi = giữ nguyên cờ. Chỉ Super Admin đổi cờ (`dev: false` = Dev thành
  Super Admin, `dev: true` cho super = thành Dev; cho tài khoản không phải super -> 400 như trên). Dev gửi `dev` không truthy -> 403;
  Dev nâng tài khoản lên `role: "super"` -> tài khoản ra Dev. Người không phải super gửi `dev` -> bỏ qua.
- Dev sửa (`PATCH /users/:id`), đặt mật khẩu (`PUT /users/:id/password`), khoá / mở khoá (`PUT /users/:id/active`), xoá (`DELETE /users/:id`),
  đổi vai trò phòng ban (`PUT /users/:id/department-role`) một Super Admin -> 403 `Dev không tạo, sửa, khoá hay xoá được tài khoản Super Admin`,
  chặn trước mọi lệnh ghi. Với Dev khác và tài khoản không phải super: như super.

### Vai trò tự tạo (module access, migration 0088, 2026-12-14)

Vai trò dùng chung mọi công ty (bảng `access_roles`, code `phan_quyen_vai_tro`, KHÔNG thuộc công ty, không nằm trong `TenantTables`), chỉ
quản trị hệ thống quản lý. Route chỉ bản Go, `Perm: rpc.Super`, gắn trong nhóm `/access` (`RequireLogin`) thêm `middleware.RequireSuper()`:
chưa đăng nhập 401 `NOAUTH`, admin / subadmin / nhân viên -> 403 `{"error":"Chỉ quản trị hệ thống"}`.
Vai trò: `{id, name, baseRole, grants, sortOrder, userIds, companyTypes}` - `baseRole` (`admin` | `subadmin` | `staff`) cố định sau khi tạo,
`grants` cùng dạng `PUT /users/:id/access` (kiểm bằng danh mục quyền như ở đó), `userIds` = id tài khoản (mọi công ty) đang theo vai trò,
`companyTypes` (migration 0094, cột `access_roles.company_types`, code `loai_cong_ty`) = khoá loại công ty (`companies.company_type`) được dùng vai
trò; `[]` = mọi loại, kể cả công ty chưa phân loại (vai trò cũ giữ `[]`).

| Method | Đường dẫn | Tên | Mô tả |
| --- | --- | --- | --- |
| `GET` | `/access/roles` | `accessRoles` | `{roles: [vai trò]}` theo `sortOrder` rồi ngày tạo |
| `POST` | `/access/roles` | `accessCreateRole` | `{name, baseRole, grants, sortOrder?, companyTypes?}` -> `{role}` (`grants` null / thiếu = không quyền nào; thiếu `sortOrder` = xếp cuối; `companyTypes` null / thiếu = `[]`). Lỗi: tên rỗng 400 `Thiếu tên vai trò`, quá 80 ký tự 400 `Tên vai trò tối đa 80 ký tự`; `baseRole` sai 400 `Cấp gốc của vai trò phải là admin, subadmin hoặc staff`; `grants` sai danh mục 400 như `PUT /users/:id/access`; `sortOrder` không phải số 400 `Thứ tự vai trò phải là số`; trùng tên (không phân biệt hoa thường, chỉ mục `uq_access_roles_lower_name`) 409 `Vai trò "<tên>" đã có.`; `companyTypes` (cắt khoảng trắng, bỏ trùng): không phải mảng 400 `Loại công ty của vai trò phải là danh sách khoá loại`, khoá không phải loại có sẵn (`contracts.BuiltinCompanyTypes`) hay loại tự thêm (mục `companyTypes` của mặc định hệ thống) 400 `Loại công ty không hợp lệ: <khoá>`, quá 50 loại 400 `Vai trò áp cho tối đa 50 loại công ty` |
| `PATCH` | `/access/roles/:id` | `accessUpdateRole` | `{name?, grants?, sortOrder?, companyTypes?}` chỉ đụng khoá gửi lên -> `{role}`; `companyTypes` kiểm như POST (`null` = `[]`), đổi không gỡ tài khoản đang theo vai trò. Module trong `grants` không gửi `"!"` / `"^"` giữ danh sách đang lưu (như `PUT /users/:id/access`). `baseRole` khác cấp đang lưu 400 `Không đổi được cấp gốc của vai trò sau khi tạo` (gửi đúng cấp đang lưu thì bỏ qua). Không có 404 `Không tìm thấy vai trò`; tên trùng 409 như POST |
| `DELETE` | `/access/roles/:id` | `accessDeleteRole` | -> `{id}`. Còn tài khoản theo vai trò 409 `Vai trò còn N tài khoản - chuyển các tài khoản này sang vai trò khác rồi xoá lại.` (khoá ngoại `fk_users_custom_role_id` ON DELETE RESTRICT chặn cả khi có tài khoản được gắn xen giữa); không có 404 |

Quyền thực của tài khoản theo vai trò (`users.custom_role_id`, code `vai_tro_id`) = trần công ty ∩ `grants` của vai trò; dòng
`access_grants` riêng của tài khoản và chuỗi người cấp bị bỏ qua (dòng cũ vẫn giữ, có hiệu lực lại khi gỡ vai trò). Nhân viên do một admin
theo vai trò cấp bị cắt theo `grants` của vai trò đó. Sửa `grants` của vai trò có hiệu lực ngay (chỉ bộ đệm trong 1 request). Tài khoản theo
vai trò không phải tài khoản "cách cũ" (`LegacyAny` = false). Vai trò mất (dữ liệu hỏng) -> không có quyền gì.

- `GET /users/:id/access` của tài khoản theo vai trò: `grants` = `grants` của vai trò, thêm 2 khoá cuối `roleId`, `roleName`.
- `PUT /users/:id/access` cho tài khoản theo vai trò (kể cả super) -> 409 `Tài khoản đang theo vai trò "<tên>" - sửa quyền ở vai trò trong tab Công ty.`
  `owner-access` / `brand-access` vẫn đặt riêng theo tài khoản (vai trò không có hai phần này).
- `contracts.CustomRoleReader` (`CustomRoleBase`) và `contracts.UserAccessDropper` (`DropUserAccess`: xoá dòng `access_grants`,
  `access_owner_grants` theo người xem, `access_supplier_scopes` của (công ty cũ, tài khoản) trong 1 transaction; luật có CHỦ là tài khoản đó giữ
  nguyên) do access cài, module users gọi khi tạo / chuyển tài khoản. Database chưa migrate 0088: route vai trò báo
  `Chưa có bảng vai trò (migration 0088_access_roles). ...`; đọc tài khoản bỏ cột `vai_tro_id` (coi như chưa gắn vai trò).
- Loại công ty (0094): chỉ chặn khi GẮN tài khoản vào vai trò - `POST /users/placed`, `PUT /users/:id/placement` (gắn vai trò mới, hoặc kéo sang
  công ty khác mà vẫn giữ vai trò), `PUT /users/:id/department-role`, super đổi `congTyId` qua `adminUpdateUser` (tài khoản đang theo
  vai trò): công ty đích có `company_type` không thuộc `companyTypes` của vai trò
  (vai trò có danh sách thì công ty chưa phân loại cũng bị chặn) -> 400 `Vai trò "<tên>" không dùng cho loại công ty này`, không ghi gì. Tài
  khoản chưa thuộc công ty không bị kiểm. Đổi loại công ty / đổi `companyTypes` sau đó không gỡ tài khoản, quyền vẫn tính như cũ.
  `contracts.RoleCompanyChecker` (`CheckRoleCompany(ctx, roleID, companyID)`) do access cài, users gọi; access nhận loại tự thêm qua
  `contracts.CompanyTypeChecker` của settings (`SetCompanyTypeChecker`, nối trong MODULE WIRING). Database chưa migrate 0094: đọc vai trò
  bỏ cột (mọi vai trò = mọi loại), tạo vai trò không gửi loại vẫn được, ghi `companyTypes` báo
  `Chưa có cột loại công ty của vai trò (migration 0094_access_role_company_types). ...`.
- `GET /access/staff-roles` (`accessStaffRoles`, `rpc.Admin`, middleware `RequireStaffManager()`, Mod ở công ty được giao dùng được: mục 2.3): nhóm quyền phòng ban (vai trò cấp `staff`) để quản trị công ty xếp nhân viên
  -> `{roles: [{id, name, allowed, companyTypes}]}`; `allowed` = false khi vai trò vượt quyền người xem. Quản trị công ty chỉ thấy vai trò dùng
  được cho loại công ty mình (`companyTypes` rỗng hoặc chứa `company_type` của công ty); super thấy hết. `PUT /users/:id/department-role`
  với vai trò sai loại -> 400 như trên.

## 3. Route khác

Route lẻ của nghiệp vụ (đóng băng, bảng `RootRoutes` trong `rest.go`):

| Route | Đăng nhập | Ý nghĩa |
|---|---|---|
| `GET /media?token=` | không | tải ảnh cũ từ Lark |
| `POST /export/cong-tac` | có | xuất Excel công tác (header `X-Row-Count`) |
| `POST /export/san-pham` | có | xuất Excel sản phẩm (header `X-Row-Count`) |
| `POST /export/bang` | có | xuất Excel một bảng bất kỳ |
| `POST /upload/file` | có | tải file lên kho (tối đa 300 MB; ghi theo luồng qua tệp tạm `UPLOAD_DIR/.tmp`, hạn đọc thân 30 phút) |
| `GET /mau-nhap-thiet-bi-ve-sinh.xlsx` | không | file mẫu nhập thiết bị vệ sinh |
| `GET /mau-nhap-cong-tac-o-cam.xlsx` | không | file mẫu nhập công tắc - ổ cắm |
| `GET /mau-nhap-son-nuoc.xlsx` | không | file mẫu nhập sơn nước cũ (`son-spec.js`); mẫu đang dùng: `GET /api/v1/product-templates/son-nuoc-test` |
| `GET /healthz` | không | `{"ok":true}` |

Route lẻ cần đăng nhập nhận token ở header hoặc `token` trong thân; thiếu thì trả 401 `{"error":"Chưa đăng nhập"}` (không có `code`).
Token đã đăng xuất / bị thu hồi cũng 401 như vậy (kiểm phiên như mục 1, M1.2).

Tài liệu API (Swagger): `SWAGGER_DOCS=0` tắt; `NODE_ENV=production` thì cần `SWAGGER_DOCS=1` mới bật.
Image Docker đặt sẵn `NODE_ENV=production`, nên trong image các route dưới đây trả 404 cho tới khi đặt `SWAGGER_DOCS=1`.
| Route | Ý nghĩa |
|---|---|
| `GET /api-docs.json` | spec OpenAPI: phần cố định (80 path `/api/<fn>` + 9 route lẻ, đóng băng) cộng 80 thao tác REST `/api/v1` và thao tác của các route chỉ bản Go (mục 2.1) |
| `/api-docs` | chuyển hướng 301 sang `/api-docs/` |
| `/api-docs/*` | Swagger UI nhúng sẵn (không gọi CDN); `*/package.json` trả 404 `Not Found` |

`/api-docs` và mọi đường dẫn con trả lời MỌI phương thức và không phân biệt hoa thường.

Giao diện:

| Route | Ý nghĩa |
|---|---|
| `GET /vs-spec.js`, `/son-spec.js`, `/ct-spec.js`, `/dl-spec.js` | spec ngành (UMD) nhúng trong binary, `application/javascript; charset=UTF-8`, `Cache-Control: no-cache`; không cần đăng nhập |
| `GET /logo.svg` | logo mặc định nhúng trong binary, `image/svg+xml`, `Cache-Control: public, max-age=0` |
| `GET /mau-nhap-hang-loat.xlsx` | file mẫu nhập hàng loạt sản phẩm nhúng trong binary, `Cache-Control: public, max-age=0` |
| `GET /mau-nhap-cong-tac.xlsx` | file mẫu nhập công tác (Phần thô) nhúng trong binary (module estimates), `Cache-Control: public, max-age=0` |
| `GET /` và file trong `STATIC_DIR` | TUỲ CHỌN (chỉ khi đặt `STATIC_DIR`): giao diện cũ (HTML / JS / CSS luôn `Cache-Control: no-cache`) |
| `GET /vendor/jspreadsheet/*`, `/vendor/formula/*`, `/vendor/jsuites/*` | TUỲ CHỌN (chỉ khi đặt `STATIC_DIR`): thư viện bảng tính lấy từ `VENDOR_DIR`, cache 7 ngày |

File nhúng: GET / HEAD, `Accept-Ranges: bytes`, ETag yếu theo nội dung (gửi lại `If-None-Match` -> 304), không có `Last-Modified`.

## 4. Lỗi chung cho mọi route

| Trường hợp | Mã | Thân |
|---|---|---|
| Đường dẫn không có (kể cả dưới `/api/v1`) hoặc sai phương thức | 404 | trang HTML: `Cannot <METHOD> <đường dẫn>` |
| Thân JSON quá 30 MB gửi tới `/upload/file` | 413 | JSON `{"error":"File quá lớn (tối đa 300MB) — hãy dán link thay vì tải lên."}` |
| Thân JSON quá 30 MB gửi tới route khác | 413 | trang HTML `Payload Too Large` |
| `Content-Encoding` hoặc charset không hỗ trợ | 415 | trang HTML `Unsupported Media Type` |
| Vượt giới hạn tần suất (chỉ khi đặt `RATE_LIMIT_RPS` > 0) | 429 | `{"error":"Quá nhiều yêu cầu, vui lòng thử lại sau"}` + header `Retry-After: 1` |
| Panic ngoài cổng rpc | 500 | trang HTML `Internal Server Error` |

Khớp đường dẫn: `HEAD` dùng handler của `GET`; phần cố định không phân biệt hoa thường; cho phép thừa một dấu `/` cuối.
