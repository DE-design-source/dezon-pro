# Schema hiện hành

> Sinh tự động từ catalog của database `qspro_en2` ngày 2026-10-12 sau khi chạy 8 migration trong `infra/db/migrations/`. Không gõ tay.
> Cập nhật 2026-10-15: thêm các cột của migration 0009-0011 theo catalog của `qspro_gotest` sau `go run ./cmd/migrate`:
> `purchase_orders.resolver_name` / `resolved_at` (người và lúc duyệt / từ chối đơn), `delete_requests.resolution_note`
> (lý do admin từ chối), `projects.current_condition` (hiện trạng, in ở tờ bìa). `delete_requests.note` thôi DEPRECATED
> (0010): là lý do xoá do người gửi nhập. Số dòng của các bảng vẫn là số đếm trên `qspro_en2` ngày 2026-10-12.
> Cập nhật 2026-10-15 (0012, chỉ chú thích): `companies.last_reminder_date` / `reminder_milestone` thôi DEPRECATED, dùng cho
> nhắc gia hạn trong ứng dụng (M17.3, giả định): mốc đã nhắc trong {30,14,7,3,1,0}, giá trị ngoài tập coi như chưa nhắc; không CHECK.
> Cập nhật 2026-10-15 (0013, chỉ chú thích): `product_combos.note` thôi DEPRECATED (ghi chú liên kết sản phẩm đi kèm, M10.2);
> `purchase_orders.send_result` ghi rõ `pending` / `ok` / `loi` (M9.1).
> Cập nhật 2026-10-15 (0014): bảng mới `user_sessions` (`phien_dang_nhap`) - phiên đăng nhập lưu phía máy chủ, đăng xuất thu hồi
> token ngay (M1.2). Theo catalog của `qspro_gotest`; số dòng ghi 0 (bảng mới, `qspro_en2` chưa chạy 0014).
> Cập nhật 2026-10-30 (0018): 9 bảng `chat_*` của Chat MVP (tài khoản chat theo số điện thoại, KHÔNG theo công ty, không nối bảng QS nào),
> theo catalog của `qspro_chattest` sau `go run ./cmd/migrate`; số dòng ghi 0 (bảng mới). Mục 3 chỉ thêm 9 bảng này; các bảng của 0015-0017
> (`sales_*`, `delivery_*`, `product_hvac_specs`) chưa có trong file này, xem [data-dictionary.md](data-dictionary.md).
> Cập nhật 2026-11-02 (0019): chat đăng nhập / tìm bạn bằng email - `chat_users.email` (unique, chữ thường), `chat_users.phone` thôi NOT NULL
> (phải có phone HOẶC email); `chat_otp_codes.email`, `chat_otp_codes.phone` thôi NOT NULL (đúng MỘT trong hai). Theo catalog của `qspro_chattest`.
> Cập nhật 2026-11-02 (0020): chat gửi ảnh / video / tệp / tin thoại - bảng mới `chat_media` (`chat_tep`, tệp trên MinIO); `chat_messages`
> + `media_id` (FK RESTRICT -> `chat_media`), `file_name`; `message_type` thêm `image` / `video` / `file` / `voice`. Theo catalog của `qspro_chattest`.
> Cập nhật 2026-11-27 (0057, roadmap M14.7): `users.role` thêm giá trị `subadmin` (nhãn giao diện "Admin": quản lý tài khoản nhân viên
> công ty mình trong phạm vi quyền của chính mình) - tạo lại `ck_users_role`, đổi chú thích cột. Theo catalog của `qspro_gotest`.
> Cập nhật 2026-11-27 (0058, roadmap N25): bảng mới `sales_lead_scopes` (`kd_pham_vi_khach`, thuộc công ty, 1 dòng / tài khoản) - khách hàng
> 1 tài khoản nhân viên / subadmin được thấy ở Kinh doanh (`lead_ids bigint[]`; không có dòng = thấy hết). Cột: [data-dictionary.md](data-dictionary.md).
> Cập nhật 2026-11-29 (0059, roadmap N26): bảng mới `lark_report_channels` (`kenh_lark`, thuộc công ty, chỉ super quản lý) - kênh thông báo
> Lark theo lịch: Webhook bot + nội dung (`contents text[]`, CHECK tập khoá) + lịch tuần (`schedule jsonb`) + kết quả gửi gần nhất. Cột: [data-dictionary.md](data-dictionary.md).
> Cập nhật 2026-12-03 (0073): ngành "Sơn nước test · sản phẩm" (`nganh = 'son2'`): 11 cột text mới ở `product_paint_specs` (phân khúc, vai trò,
> độ phủ min / max / đơn vị / cơ sở / dùng tính, định mức + đơn vị, số lớp min / max); view `product_catalog` tạo lại, 208 cột.
> Cập nhật 2026-12-03 (0074): chỉ mục chống trùng sản phẩm thêm ngành: `uq_products_company_code_variant_brand_supplier` thay bằng
> `uq_products_company_code_variant_brand_supplier_sector` (thêm `coalesce(sector, '')`).
> Cập nhật 2026-12-03 (0075): bảng mới `paint_colors` (`mau_son`, thuộc công ty) - bảng màu sơn theo hãng (vd Dulux) cho bộ chọn màu ở Bóc tách:
> mã, hiệu ứng, tên, RGB + HEX, CMYK, tình trạng; duy nhất theo (công ty, hãng, mã, hiệu ứng, tên không phân biệt hoa / thường, HEX).
> Cột: [data-dictionary.md](data-dictionary.md). `infra/db/schema.sql` sinh lại bằng `pg_dump --schema-only` của `qspro_gotest` sau 0075.
> Cập nhật 2026-12-04 (0078): bảng mới `access_owner_grants` (`phan_quyen_chu`, thuộc công ty) - quyền theo người tạo: mục bị bỏ Xem / Sửa
> (`denied_items jsonb`) của tài khoản người xem trên các dòng do tài khoản chủ cùng công ty tạo; duy nhất theo (công ty, người xem, chủ),
> CHECK người xem khác chủ. Cột: [data-dictionary.md](data-dictionary.md). `infra/db/schema.sql` sinh lại bằng `pg_dump --schema-only` của `qspro_gotest` sau 0078.
> Cập nhật 2026-12-06 (0080): bảng mới `project_histories` (`du_an_history`, thuộc công ty, chỉ thêm; xoá dự án thì xoá luôn lịch sử của dự án đó) - lịch sử sửa thông tin dự án:
> 1 dòng / trường đổi (nhãn tiếng Việt, giá trị cũ / mới, người sửa); ghi ở module projects, đọc ở báo cáo Lark. `project_code` tham chiếu mềm.
> `infra/db/schema.sql` sinh lại bằng `pg_dump --schema-only` của `qspro_gotest` sau 0080.
> Cập nhật 2026-12-08 (0081): trang Lịch - bảng mới `calendar_events` (`lich_su_kien`, thuộc công ty) - sự kiện: ngày, giờ `HH:MM` ('' khi cả ngày),
> lặp lại none / daily / weekly / monthly, lịch (me / qs / finance / project / hr), link họp do máy chủ sinh, phòng, người tạo (chỉ người tạo sửa / xoá);
> bảng con `calendar_event_guests` (`lich_khach_moi`, công ty qua `event_id` -> `calendar_events`) - khách mời là tài khoản cùng công ty (`user_id`)
> hoặc khách bên ngoài (tên + email), mỗi khách 1 câu trả lời; duy nhất theo (sự kiện, tài khoản). Theo catalog của `qspro_gotest` sau `go run ./cmd/migrate`;
> `infra/db/schema.sql` thêm khối của hai bảng mới theo `pg_dump --schema-only`.
> Cập nhật 2026-12-08 (0082): `calendar_events` thêm cột `attachments` (`tep_dinh_kem`, jsonb not null, mặc định `[]`, CHECK là mảng) - tài liệu
> đính kèm của sự kiện, mỗi phần tử `{name, url, size}` (url do máy chủ cấp, vd `/files/...`; máy chủ kiểm tối đa 20 tệp). Theo catalog của
> `qspro_gotest` sau `go run ./cmd/migrate`; `infra/db/schema.sql` sửa khối `calendar_events` theo `pg_dump --schema-only`.
> Cập nhật 2026-12-02 (0062, Vua Thầu): `sales_leads` thêm 9 cột `bid_*` (`moi_thau_*`, thông tin đăng công khai, đều tuỳ chọn) + bảng con
> `sales_bid_registrations` (`kd_dang_ky_thau`, nhà thầu đăng ký, công ty qua `lead_id`). Khách của công ty chính (từ 0087 là cờ `is_main`, trước đó mã `dezon`) đang ở tab Mời thầu
> (`kdOptions.moiThau`) hiện trên bid.vuathau.com.vn qua `GET /api/v1/public/bids` (không đăng nhập); Vua Thầu ghi nhà thầu đăng ký về qua
> `POST /api/v1/public/bids/:id/registrations` (khoá `BID_SYNC_KEY`). Theo catalog sau `go run ./cmd/migrate` trên database thử. Cột: [data-dictionary.md](data-dictionary.md).
> Cập nhật 2026-12-10 (0086): `users.company_id` thôi cho NULL - mọi tài khoản, kể cả super, phải thuộc một công ty. Migration gán tài khoản
> chưa có công ty về công ty mã `dezon` (không có thì công ty `created_at` sớm nhất) rồi `SET NOT NULL`. Đã chạy trên `qspro_gotest`.
> Cập nhật 2026-12-10 (0087): `companies` thêm cột `is_main` (`la_cong_ty_chinh`, boolean not null, mặc định false) - cờ "công ty chính"
> (kho sản phẩm chung, mời thầu công khai Vua Thầu, báo cáo Lark, phạm vi nhà cung cấp) + unique index một phần `uq_companies_is_main`
> (`(is_main) WHERE is_main`: tối đa 1 công ty chính). Migration đánh dấu công ty mã `dezon`; không có thì không đánh dấu (tính năng của công ty
> chính tắt như trước). Code nhận ra công ty chính theo cờ (`la_cong_ty_chinh=is.true`), không theo mã, nên super sửa được mã công ty, kể cả
> công ty chính. Đã chạy trên `qspro_gotest`, `qspro_en2`; `infra/db/schema.sql` cập nhật theo.
> Cập nhật 2026-12-14 (0088): bảng mới `access_roles` (`phan_quyen_vai_tro`, KHÔNG thuộc công ty, không nằm trong `TenantTables`) - vai trò
> tự tạo dùng chung mọi công ty, chỉ super quản lý: tên duy nhất không phân biệt hoa thường (`uq_access_roles_lower_name`), cấp gốc cố định
> `admin` | `subadmin` | `staff`, bộ quyền jsonb cùng dạng `access_grants.grants`. `users` thêm `custom_role_id` (`vai_tro_id`, uuid null,
> khoá ngoại `fk_users_custom_role_id` -> `access_roles` ON DELETE RESTRICT, index `idx_users_custom_role_id`); tài khoản gắn vai trò có quyền
> = trần công ty ∩ quyền vai trò. `users.company_id` lại cho NULL (bỏ NOT NULL của 0086): tài khoản "Chưa thuộc công ty"; tài khoản không phải
> super chưa thuộc công ty vẫn không đăng nhập được. Đã chạy trên `qspro_gotest`, `qspro_en2`; `infra/db/schema.sql` cập nhật theo.
> Cập nhật 2026-12-14 (0089, roadmap N45): ngành `son2` (tên cũ "Sơn nước test") thành Sơn nước 3.2.2, thay `son` cũ. Bảng `public` không đổi cấu trúc, chỉ chuyển dữ liệu:
> dòng bóc tách 3.2.2.1 về 3.2.2 (tên đề mục "Sơn test" -> "Sơn nước"). Sản phẩm `son`, hoặc chưa đóng dấu ngành mà hạng mục là hạng mục sơn:
> đã có bản `son2` trùng khoá (công ty, mã, 5 trục biến thể, hãng, nhà cung cấp) thì combo, yêu thích, dòng bóc tách trỏ sang bản `son2`, bản cũ cất ở `quarantine`;
> chưa có (hoặc sản phẩm không có mã / công ty) thì đổi ngành tại chỗ thành `son2`, giữ nguyên id. Hai bảng mới `quarantine.products`, `quarantine.product_paint_specs` = các cột của bảng gốc
> + `quarantine_reason`, `quarantined_at` (khoá chính `id` / `product_id`, không khoá ngoại). Migration dừng lại, không đổi gì, nếu còn quyền đặt riêng cho 3.2.2.1
> (`access_grants`, `access_roles`, `access_owner_grants`) hoặc dự án có VAT riêng cho 3.2.2.1 (`project_data_entries`, khoá `vatHm`): bỏ đặt riêng rồi chạy lại.
> Đã chạy trên `qspro_gotest` (cất 0 sản phẩm), `qspro_en2` (cất 149); production chưa chạy. `infra/db/schema.sql` cập nhật theo `pg_dump --schema-only` của `qspro_gotest`.
> Cập nhật 2026-12-15 (0092, roadmap M17.6): `companies` thêm 5 cột cho đăng ký tự phục vụ: `company_type` (`phan_loai`, text null - khoá phân loại người dùng), `registrant_name` (`khach_hang`, text null - người điền đăng ký,
> cột Khách hàng), `manager_username` (`nguoi_phu_trach`, text null - username người duyệt hoặc người tạo, cột Người phụ trách), `approved_at`
> (`duyet_luc`, timestamptz null), `registration_status` (`trang_thai_dk`, text null, CHECK `pending` | `approved` | `rejected`; NULL = công ty super tạo tay).
> Công ty `pending` có `is_active = false`, tài khoản của công ty chưa đăng nhập được tới khi duyệt. Đã chạy trên `qspro_gotest`; `qspro_en2` và production chưa chạy.
> Cập nhật 2026-12-16 (0093): `access_supplier_scopes` (`quyen_ncc`) thêm 2 cột cho phân quyền 3 mức theo thương hiệu (thay "Giá theo nhà cung cấp" N47):
> `default_brand_level` (`muc_mac_dinh`, text not null, mặc định `view`, CHECK `hidden` | `view` | `price`) - mức của thương hiệu không đặt riêng;
> `brand_levels` (`muc_thuong_hieu`, jsonb not null, mặc định `{}`, CHECK là object và mọi giá trị là một trong 3 mức) - `{"<tên thương hiệu>": "<mức>"}`.
> `hidden` = không thấy sản phẩm của thương hiệu (`products.brand`), `view` = thấy, ẩn giá, `price` = thấy cả giá; không có dòng = `view`.
> Cột cũ `all_suppliers`, `suppliers`, `is_supplier_account` deprecated (giữ để quay lui, xoá ở lần phát hành sau). Chuyển dữ liệu: mặc định `price` nếu
> `all_suppliers`, `hidden` nếu `is_supplier_account`, còn lại `view`; dòng không `all_suppliers`: thương hiệu của sản phẩm thuộc nhà cung cấp đã mở
> (công ty của dòng + kho chung) -> `price`. Đã chạy trên `qspro_gotest`, `qspro_en2` (1 dòng: mặc định `view`, 1 thương hiệu `price`); production chưa chạy.
> `infra/db/schema.sql` sinh lại bằng `pg_dump --schema-only` của `qspro_gotest`.
> Cập nhật 2026-12-16 (0094): `access_roles` (`phan_quyen_vai_tro`) thêm `company_types` (`loai_cong_ty`, text[] not null, mặc định `{}`,
> CHECK `ck_access_roles_company_types` tối đa 50 phần tử) - vai trò tự tạo phân theo loại công ty (`companies.company_type`); `{}` = mọi loại
> (vai trò cũ giữ `{}`). Chỉ chặn khi gắn tài khoản vào vai trò ở công ty sai loại; đổi loại sau không gỡ. Đã chạy trên `qspro_gotest`;
> `qspro_en2` và production chưa chạy. `infra/db/schema.sql` sinh lại bằng `pg_dump --schema-only` của `qspro_gotest`.
> Cập nhật 2026-12-17 (0095): bảng mới `dezon_shares` (`chia_se_dezon`, thuộc công ty NHẬN, có trong `TenantTables`) - super đặt cho từng công ty
> không phải công ty chính được XEM gì của công ty chính (Dezon): dự án `projects_mode` (`che_do_du_an`: `none` | `all` | `selected`) +
> `project_codes` (`ma_du_an`, text[]) + phần được xem `project_parts` (`phan_du_an`, jsonb `{gia, von, khach, boc, anh, taiLieu}`), thương hiệu
> kho chung `default_brand_level` (`muc_mac_dinh`, mặc định `price`) + `brand_levels` (`muc_thuong_hieu`, jsonb). Tối đa 1 dòng / công ty
> (`uq_dezon_shares_company_id`), xoá công ty thì xoá theo (CASCADE). Không có dòng = không thấy dự án, thương hiệu `price` (như trước).
> Đã chạy trên `qspro_gotest`, `qspro_en2`; production chưa chạy. `infra/db/schema.sql` sinh lại bằng `pg_dump --schema-only` của `qspro_gotest`.
> Cập nhật 2026-12-17 (0096): `users` thêm `is_dev` (`la_dev`, boolean not null, mặc định false) - tài khoản Dev của Dezon Pro: super có mọi
> quyền trừ tạo / sửa / khoá / xoá / đặt lại mật khẩu Super Admin (super không có cờ). Ràng buộc `ck_users_is_dev` (`NOT is_dev OR role = 'super'`).
> Đã chạy trên `qspro_gotest`, `qspro_en2`; production chưa chạy. `infra/db/schema.sql` sinh lại bằng `pg_dump --schema-only` của `qspro_gotest`.
> Cập nhật 2026-12-17 (0097, N60): bảng mới `user_product_scopes` (`pham_vi_san_pham`, có trong `TenantTables`) - phạm vi Danh sách sản phẩm của
> từng tài khoản nhân viên: `mode` (`che_do`: `all` | `own` = chỉ sản phẩm của công ty do chính tài khoản nhập | `none`) + `show_dezon`
> (`thay_dezon`, thấy Kho SP Dezon). Tối đa 1 dòng / tài khoản (`uq_user_product_scopes_user_id`), xoá công ty / tài khoản thì xoá theo (CASCADE).
> Không có dòng = `all` + `true`. Đã chạy trên `qspro_gotest`, `qspro_en2`; production chưa chạy. `infra/db/schema.sql`: chèn phần bảng mới
> từ `pg_dump --schema-only` của `qspro_en2`.
> Cập nhật 2026-12-18 (0098): `dezon_shares` thêm `catalog_places` (`noi_sp`, jsonb not null, mặc định `{"sanpham": true, "boc": true}`,
> CHECK `ck_dezon_shares_catalog_places` là object) - nơi công ty nhận thấy sản phẩm kho chung Dezon: `sanpham` = tab Danh sách sản phẩm,
> `boc` = danh mục sản phẩm của Bóc tách; khoá thiếu = true. Tắt cả hai = máy chủ coi dòng kho chung như thương hiệu `hidden`; sản phẩm của
> chính công ty nhận luôn hiện. Đã chạy trên `qspro_gotest`, `qspro_en2`; production chưa chạy. `infra/db/schema.sql` sinh lại bằng
> `pg_dump --schema-only` của `qspro_gotest` (chỉ khác phần cột mới).
> Cập nhật 2026-12-21 (0101): `dezon_shares` thêm `is_on_dashboard` (`hien_bang_dk`, boolean not null, mặc định false) - dự án Dezon được chia sẻ
> hiện cả ở Bảng điều khiển của công ty nhận; false = chỉ ở Danh sách dự án. Đã chạy trên `qspro_gotest`, `qspro_en2`; production chưa chạy.
> Cập nhật 2026-12-21 (0102): `dezon_shares` thêm `own_suppliers` (`nha_cung_cap_rieng`, `text[]` not null, mặc định `{}`) - tên nhà cung cấp ghi trên
> sản phẩm của công ty chính (`products.supplier_name`) được chỉ định cho công ty nhà cung cấp: công ty đó thấy các sản phẩm này đủ giá ở mọi nơi,
> chỉ xem, không sao chép, không bị trần của loại công ty ẩn; hàng cùng thương hiệu của nhà cung cấp khác không đổi. Dòng chỉ để giữ `own_suppliers` có `project_parts` = `{}`, máy chủ coi như chưa có dòng (đúng trần).
> Đã chạy trên `qspro_gotest`; `qspro_en2`, production chưa chạy.
> Cập nhật 2026-12-18 (0100): bảng mới `dezon_reviews` (`duyet_dezon`, thuộc công ty TẠO, có trong `TenantTables`) - duyệt lên kho Dezon:
> sản phẩm / nhà cung cấp của công ty không phải công ty chính chỉ super duyệt; duyệt xong chép sang công ty chính. Cột `kind` (`loai`: `sp` | `ncc`),
> `ref_key` (`khoa`: id sản phẩm dạng chữ / tên nhà cung cấp chuẩn hoá), `ref_name` (`ten`), `status` (`trang_thai`: `pending` | `approved` | `rejected`,
> mặc định `pending`), `note` (`ly_do`), `requested_by` / `reviewed_by` / `reviewed_at` (`nguoi_gui` / `nguoi_duyet` / `ngay_duyet`), `main_ref`
> (`ma_dezon`: bản chép ở công ty chính). Một dòng / (công ty, loại, khoá) (`uq_dezon_reviews_company_id_kind_ref_key`), index
> `idx_dezon_reviews_company_id_kind_status`, xoá công ty thì xoá theo (CASCADE). Đã chạy trên `qspro_gotest`, `qspro_en2`; production chưa chạy.
> `infra/db/schema.sql` sinh lại bằng `pg_dump --schema-only` của `qspro_gotest` (chỉ khác phần bảng mới).
> Cập nhật 2026-12-21 (0103, N63): `dezon_reviews.kind` (`loai`) nhận thêm `da` (dự án xin lên Danh sách dự án: `ref_key` = mã dự án, `ref_name` = tên
> dự án); chỉ đổi CHECK `ck_dezon_reviews_kind`, không thêm cột. Production chưa chạy.
> Cập nhật 2026-12-21 (0104, N62): bảng mới `user_dezon_suppliers` (`chi_dinh_ncc`, có trong `TenantTables`) - nhà cung cấp trong kho công ty chính
> được chỉ định cho TỪNG TÀI KHOẢN của công ty nhà cung cấp, thay `dezon_shares.own_suppliers` (0102, theo cả công ty). Migration chép danh sách đang có
> của mỗi công ty sang mọi tài khoản của công ty đó (trừ super); cột `own_suppliers` giữ nguyên dữ liệu nhưng server không đọc, không ghi nữa, bỏ ở lần
> phát hành sau. Tối đa 1 dòng / tài khoản, xoá công ty / tài khoản thì xoá theo (CASCADE); không có dòng = không được chỉ định. Production chưa chạy.
> Cập nhật 2026-12-22 (0105, N65): cột mới `user_dezon_suppliers.supplier_brands` (`thuong_hieu_ncc`) jsonb not null mặc định `'{}'`, CHECK
> `ck_user_dezon_suppliers_supplier_brands` (`jsonb_typeof = 'object'`) - giới hạn thương hiệu theo từng nhà cung cấp được chỉ định. Dữ liệu cũ `{}` =
> không giới hạn (như trước). Đã chạy trên `qspro_en2`, `qspro_gotest`; production chưa chạy.
> Cập nhật 2026-12-23 (0108, N67): bảng mới `project_enroll_requests` (`yeu_cau_ghi_danh`, thuộc công ty NHÀ CUNG CẤP gửi phiếu, có trong `TenantTables`) -
> phiếu ghi danh 1 sản phẩm của công ty nhà cung cấp vào 1 dự án được chia sẻ (dự án Dezon / dự án chung của công ty khác), chỉ super duyệt; duyệt xong
> mới thêm dòng vào `quotation_lines` của dự án đích. Tối đa 1 phiếu chờ duyệt / (công ty, dự án, mã sản phẩm) (`uq_project_enroll_requests_pending`,
> unique một phần `WHERE status = 'pending'`). Đã chạy trên database thử tạm `qspro_tmp_n67` (dựng từ `schema.sql` + `--baseline` tới 0105, đã xoá sau khi thử);
> `qspro_gotest`, `qspro_en2`, production chưa chạy. `infra/db/schema.sql`: chèn phần bảng mới từ `pg_dump --schema-only` của `qspro_tmp_n67`.
> Cập nhật 2026-12-23 (0109, N68): cột mới `project_enroll_requests.kind` (`loai`) text not null mặc định `'sp'`, CHECK `ck_project_enroll_requests_kind`
> (`sp` = ghi danh sản phẩm, `ncc` = thêm nhà cung cấp vào khoá `nccThem` của dự án được chia sẻ). Phiếu `ncc`: `product_code` = tên nhà cung cấp viết thường,
> gọn khoảng trắng; `product_name` = tên như gõ; `product` = `{"ten": tên}`; `line_id` luôn null. `uq_project_enroll_requests_pending` đổi thành
> `(company_id, kind, project_code, product_code) WHERE status = 'pending'`. Phiếu cũ nhận `sp`. Đã thử trên database tạm `qspro_tmp_n68` (dựng từ `qspro_gotest`
> + 0108, 0109, đã xoá); `qspro_gotest`, `qspro_en2`, production chưa chạy. `infra/db/schema.sql`: sửa tay đúng phần `pg_dump` của `qspro_tmp_n68`.
> Cập nhật 2026-12-28 (0125, N73): hai bảng mới `quote_requests` (`yeu_cau_bao_gia`, thuộc công ty GỬI) và bảng con `quote_request_items` (`yeu_cau_bao_gia_dong`) -
> yêu cầu báo giá gửi cho công ty nhà cung cấp và đơn giá họ báo lại. Mục 3 viết theo file migration, chưa đối chiếu với catalog của database đã chạy 0125.
> Cập nhật 2026-12-29 (0126, N73): `quote_requests.sent_columns` (`cot_gui`, cột bên gửi cho nhà cung cấp thấy) và `quote_request_items.product_type` (`loai`), `floor` (`tang`),
> `room` (`phong`), `drawing_code` (`ma_so_ban_ve`), `specs` (`thong_so`, jsonb, thông số sản phẩm đã chọn gửi). Mục 3 viết theo file migration, chưa đối chiếu với catalog.
> Cập nhật 2026-12-29 (0127, N73): `quote_requests.sent_price_kind` (`loai_gia_gui`) và `quote_request_items.sent_price_vnd` (`gia_gui`): giá bên gửi chọn gửi kèm.
> Cập nhật 2026-12-29 (0128, N73): `quote_request_items.is_added` (`ncc_them`), `supplier_quantity` (`so_luong_ncc`), `is_excluded` (`khong_bao_gia`): nhà cung cấp thêm dòng,
> đổi số lượng, không báo giá một dòng; `line_id` cho phép trống, chỉ ở dòng nhà cung cấp thêm.
> Ý nghĩa từng cột: chú thích cột trong [infra/db/schema.sql](../../../infra/db/schema.sql).
> Đây là tài liệu mô tả cấu trúc ĐANG CHẠY. Bối cảnh và lý do: [ket-qua-trien-khai.md](ket-qua-trien-khai.md), [decisions.md](decisions.md).

## 1. Bảng và nhiệm vụ

| Module | Bảng (tên trong code) | Nhiệm vụ | Dòng | Thuộc công ty nào |
|---|---|---|---:|---|
| Công ty, tài khoản | `companies` (`cong_ty`) | Công ty (tenant) và gói dịch vụ | 3 | - |
| Công ty, tài khoản | `company_settings` (`cai_dat_cong_ty`) | Tài liệu cấu hình theo công ty (ptInfo, bgOrg) | 0 | trực tiếp: `company_id` -> `companies` |
| Công ty, tài khoản | `users` (`users`) | Tài khoản, vai trò, quyền | 8 | trực tiếp: `company_id` -> `companies` (null = chưa thuộc công ty, 0088) |
| Công ty, tài khoản | `access_roles` (`phan_quyen_vai_tro`) | Vai trò tự tạo dùng chung mọi công ty (0088) | 0 | không theo công ty (chỉ super, `NoScope`) |
| Công ty, tài khoản | `dezon_shares` (`chia_se_dezon`) | Dữ liệu của công ty chính được chia sẻ (chỉ xem) cho công ty khác (0095) | 0 | `company_id` (công ty nhận) |
| Công ty, tài khoản | `user_product_scopes` (`pham_vi_san_pham`) | Phạm vi Danh sách sản phẩm của tài khoản nhân viên (0097, N60) | 0 | trực tiếp: `company_id` -> `companies` |
| Công ty, tài khoản | `user_dezon_suppliers` (`chi_dinh_ncc`) | Nhà cung cấp trong kho công ty chính được chỉ định cho tài khoản nhà cung cấp (0104, N62) | 0 | trực tiếp: `company_id` -> `companies` |
| Công ty, tài khoản | `dezon_reviews` (`duyet_dezon`) | Duyệt sản phẩm / nhà cung cấp của công ty con lên kho Dezon (0100), duyệt dự án lên Danh sách dự án (0103) | 0 | trực tiếp: `company_id` -> `companies` (công ty tạo) |
| Công ty, tài khoản | `project_enroll_requests` (`yeu_cau_ghi_danh`) | Phiếu ghi danh sản phẩm (0108, N67) / thêm nhà cung cấp (0109, N68) của nhà cung cấp vào dự án được chia sẻ, chờ super duyệt | 0 | trực tiếp: `company_id` -> `companies` (công ty nhà cung cấp gửi) |
| Công ty, tài khoản | `user_sessions` (`phien_dang_nhap`) | Phiên đăng nhập: 1 dòng / lần đăng nhập, token mang id (M1.2) | 0 | xuyên công ty (chỉ truy cập `NoScope`); công ty = công ty của `users` |
| Nhật ký, thông báo | `audit_logs` (`audit_log`) | Nhật ký thao tác (chỉ thêm) | 2933 | `company_id` (tham chiếu mềm, không khoá ngoại) |
| Nhật ký, thông báo | `notifications` (`notifications`) | Thông báo cho từng user | 24 | trực tiếp: `company_id` -> `companies` |
| Danh mục sản phẩm | `products` (`db_san_pham`) | Sản phẩm / biến thể: định danh, giá, 5 trục biến thể, thuộc tính dùng chung, duyệt | 1093 | trực tiếp: `company_id` -> `companies` |
| Danh mục sản phẩm | `product_lighting_specs` | Thông số riêng ngành ĐÈN (1-1 với products) | 661 | qua bảng cha: `product_id` -> `products` |
| Danh mục sản phẩm | `product_sanitary_specs` | Thông số riêng ngành THIẾT BỊ VỆ SINH (1-1) | 172 | qua bảng cha: `product_id` -> `products` |
| Danh mục sản phẩm | `product_paint_specs` | Thông số riêng ngành SƠN (1-1) | 149 | qua bảng cha: `product_id` -> `products` |
| Danh mục sản phẩm | `product_switch_socket_specs` | Thông số riêng ngành CÔNG TẮC - Ổ CẮM (1-1) | 0 | qua bảng cha: `product_id` -> `products` |
| Danh mục sản phẩm | `product_histories` (`db_san_pham_history`) | Lịch sử thay đổi sản phẩm (chỉ thêm) | 3002 | trực tiếp: `company_id` -> `companies` |
| Danh mục sản phẩm | `product_combos` (`sp_combo`) | Sản phẩm đi kèm (N-N giữa 2 sản phẩm) | 85 | qua bảng cha: `product_id` -> `products` |
| Danh mục sản phẩm | `favorite_products` (`sp_yeu_thich`) | Sản phẩm yêu thích của công ty (N-N công ty - sản phẩm) | 14 | trực tiếp: `company_id` -> `companies` |
| Danh mục sản phẩm | `delete_requests` (`delete_requests`) | Phiếu xin xoá sản phẩm | 1 | trực tiếp: `company_id` -> `companies` |
| Dự án, bóc tách, báo giá | `projects` (`du_an`) | Bản nháp dự án | 30 | trực tiếp: `company_id` -> `companies` |
| Dự án, bóc tách, báo giá | `quote_requests` (`yeu_cau_bao_gia`) | Yêu cầu báo giá: 1 dòng / 1 nhà cung cấp, trạng thái, tổng tiền nhà cung cấp báo (0125, N73) | 0 | trực tiếp: `company_id` -> `companies` (công ty gửi); nhà cung cấp nhận: `supplier_company_id` |
| Dự án, bóc tách, báo giá | `quote_request_items` (`yeu_cau_bao_gia_dong`) | Dòng hàng của yêu cầu báo giá (bản chụp dòng bóc tách) + đơn giá nhà cung cấp báo (0125, N73) | 0 | qua bảng cha: `quote_request_id` -> `quote_requests` |
| Dự án, bóc tách, báo giá | `quotation_lines` (`db_bao_gia`) | Dòng bóc tách / báo giá của dự án | 529 | qua bảng cha: `project_code` -> `projects` |
| Dự án, bóc tách, báo giá | `cost_estimate_lines` (`khai_toan`) | Dòng tờ bìa / khái toán của dự án | 104 | qua bảng cha: `project_code` -> `projects` |
| Dự án, bóc tách, báo giá | `project_data_entries` (`du_an_data`) | Tài liệu JSON theo dự án (phần thô, cấu hình báo giá, lịch sử phiên bản...) | 23 | qua bảng cha: `project_code` -> `projects` |
| Dự án, bóc tách, báo giá | `project_histories` (`du_an_history`) | Lịch sử sửa thông tin dự án, 1 dòng / trường đổi (chỉ thêm; xoá theo dự án) | 0 | trực tiếp: `company_id` -> `companies` |
| Thư viện công tác | `work_items` (`cong_tac`) | Thư viện công tác của công ty | 217 | trực tiếp: `company_id` -> `companies` |
| Thư viện công tác | `work_item_histories` (`cong_tac_history`) | Lịch sử thay đổi công tác (chỉ thêm) | 1 | trực tiếp: `company_id` -> `companies` |
| Mua hàng | `purchase_orders` (`don_mua_hang`) | Đơn mua hàng | 65 | trực tiếp: `company_id` -> `companies` |
| Mua hàng | `purchase_order_items` (`chi_tiet_mua_hang`) | Dòng hàng của đơn mua (bản chụp) | 160 | qua bảng cha: `order_code` -> `purchase_orders` |
| Mua hàng | `purchase_proposals` (`de_xuat`) | Phiếu đề xuất (ck / tt) | 2 | trực tiếp: `company_id` -> `companies` |
| Mua hàng | `proposal_discount_items` (`chi_tiet_de_xuat_ck`) | Dòng sản phẩm của phiếu xin chiết khấu (ck) | 0 | qua bảng cha: `proposal_code` -> `purchase_proposals` |
| Mua hàng | `proposal_payment_installments` (`chi_tiet_de_xuat_tt`) | Đợt thanh toán của phiếu đề xuất thanh toán (tt) | 0 | qua bảng cha: `proposal_code` -> `purchase_proposals` |
| Chat | `chat_users` (`chat_nguoi_dung`) | Tài khoản chat, danh tính = số điện thoại HOẶC email (không phải `users` của QS) | 0 | không theo công ty (user-owned) |
| Chat | `chat_devices` (`chat_thiet_bi`) | Thiết bị đã đăng nhập chat + push token; xoá dòng = đăng xuất | 0 | không theo công ty: `user_id` -> `chat_users` |
| Chat | `chat_refresh_tokens` (`chat_refresh_token`) | Refresh token (lưu băm, xoay vòng) của thiết bị | 0 | không theo công ty: `device_id` -> `chat_devices` |
| Chat | `chat_otp_codes` (`chat_otp`) | Mã OTP đăng nhập qua SMS hoặc email (lưu băm) + nguồn đếm giới hạn gửi | 0 | không theo công ty (hệ thống; `phone` / `email` tham chiếu mềm) |
| Chat | `chat_friendships` (`chat_ban_be`) | Bạn bè / lời mời / chặn, có hướng | 0 | không theo công ty: 2 khoá ngoại -> `chat_users` |
| Chat | `chat_conversations` (`chat_hoi_thoai`) | Hội thoại 1-1 / nhóm, bộ đếm `last_seq` | 0 | không theo công ty |
| Chat | `chat_conversation_members` (`chat_thanh_vien`) | Thành viên + con trỏ đã nhận / đã xem | 0 | không theo công ty: -> `chat_conversations`, `chat_users` |
| Chat | `chat_direct_pairs` (`chat_cap_1_1`) | Tối đa 1 hội thoại 1-1 mỗi cặp tài khoản | 0 | không theo công ty: -> `chat_conversations`, `chat_users` |
| Chat | `chat_messages` (`chat_tin_nhan`) | Tin nhắn (văn bản / hệ thống / ảnh / video / tệp / thoại), `seq` tăng dần theo hội thoại | 0 | không theo công ty: -> `chat_conversations` |
| Chat | `chat_media` (`chat_tep`) | Tệp đính kèm chat trên MinIO (S3), chống trùng theo người tải + sha256 + loại | 0 | không theo công ty: `uploader_id` -> `chat_users` |
| Lịch | `calendar_events` (`lich_su_kien`) | Sự kiện của trang Lịch (ngày, giờ, lặp lại, link họp, phòng, người tạo) | 0 | trực tiếp: `company_id` -> `companies` |
| Lịch | `calendar_event_guests` (`lich_khach_moi`) | Khách mời của sự kiện (tài khoản cùng công ty hoặc khách bên ngoài) + câu trả lời | 0 | qua bảng cha: `event_id` -> `calendar_events` |
| Hệ thống | `schema_migrations` | Sổ ghi migration đã chạy | 8 | - |

View: `product_catalog` = `products` nối trái 4 bảng `product_*_specs`, trả đủ 141 cột; code đọc `db_san_pham` qua view này và ghi vào các bảng gốc.

**Quy tắc liên kết:** bảng con chỉ nối với bảng cha bằng khoá ngoại và không lặp lại `company_id`; công ty của dòng con là công ty của dòng cha. `company_id` chỉ có ở bảng gốc của công ty (khoá ngoại trực tiếp tới `companies`) và ở 3 bảng nhật ký / lịch sử phải sống lâu hơn bản ghi gốc.

## 2. Sơ đồ quan hệ (mọi khoá ngoại trong database)

```mermaid
erDiagram
    companies ||--o{ company_settings : "company_id CASCADE"
    projects ||--o{ cost_estimate_lines : "project_code CASCADE"
    companies ||--o{ delete_requests : "company_id CASCADE"
    users ||--o{ delete_requests : "requester_id SET NULL"
    companies ||--o{ favorite_products : "company_id CASCADE"
    products ||--o{ favorite_products : "product_id CASCADE"
    companies ||--o{ notifications : "company_id CASCADE"
    users ||--o{ notifications : "user_id CASCADE"
    users ||--o{ user_sessions : "user_id CASCADE"
    products ||--o{ product_combos : "companion_product_id CASCADE"
    products ||--o{ product_combos : "product_id CASCADE"
    users ||--o{ product_histories : "changed_by_id SET NULL"
    companies ||--o{ product_histories : "company_id CASCADE"
    products ||--o| product_lighting_specs : "product_id CASCADE"
    products ||--o| product_paint_specs : "product_id CASCADE"
    products ||--o| product_sanitary_specs : "product_id CASCADE"
    products ||--o| product_switch_socket_specs : "product_id CASCADE"
    companies ||--o{ products : "company_id CASCADE"
    projects ||--o{ project_data_entries : "project_code CASCADE"
    users ||--o{ project_histories : "changed_by_id SET NULL"
    companies ||--o{ project_histories : "company_id CASCADE"
    companies ||--o{ projects : "company_id CASCADE"
    purchase_proposals ||--o{ proposal_discount_items : "proposal_code CASCADE"
    purchase_proposals ||--o{ proposal_payment_installments : "proposal_code CASCADE"
    purchase_orders ||--o{ purchase_order_items : "order_code CASCADE"
    companies ||--o{ purchase_orders : "company_id CASCADE"
    users ||--o{ purchase_orders : "requester_id SET NULL"
    companies ||--o{ purchase_proposals : "company_id CASCADE"
    users ||--o{ purchase_proposals : "requester_id SET NULL"
    projects ||--o{ quotation_lines : "project_code CASCADE"
    companies ||--o{ users : "company_id CASCADE"
    access_roles ||--o{ users : "custom_role_id RESTRICT"
    companies ||--o| dezon_shares : "company_id CASCADE"
    companies ||--o{ user_product_scopes : "company_id CASCADE"
    companies ||--o{ user_dezon_suppliers : "company_id CASCADE"
    companies ||--o{ dezon_reviews : "company_id CASCADE"
    companies ||--o{ project_enroll_requests : "company_id CASCADE"
    companies ||--o{ project_enroll_requests : "project_company_id CASCADE"
    users ||--o{ project_enroll_requests : "requester_id SET NULL"
    users ||--o{ project_enroll_requests : "resolver_id SET NULL"
    companies ||--o{ quote_requests : "company_id CASCADE"
    companies ||--o{ quote_requests : "supplier_company_id CASCADE"
    users ||--o{ quote_requests : "created_by SET NULL"
    quote_requests ||--o{ quote_request_items : "quote_request_id CASCADE"
    users ||--o| user_product_scopes : "user_id CASCADE"
    users ||--o| user_dezon_suppliers : "user_id CASCADE"
    users ||--o{ work_item_histories : "changed_by_id SET NULL"
    companies ||--o{ work_item_histories : "company_id CASCADE"
    companies ||--o{ work_items : "company_id CASCADE"
    chat_users ||--o{ chat_devices : "user_id CASCADE"
    chat_devices ||--o{ chat_refresh_tokens : "device_id CASCADE"
    chat_users ||--o{ chat_friendships : "user_id CASCADE"
    chat_users ||--o{ chat_friendships : "friend_id CASCADE"
    chat_users ||--o{ chat_conversations : "created_by RESTRICT"
    chat_conversations ||--o{ chat_conversation_members : "conversation_id CASCADE"
    chat_users ||--o{ chat_conversation_members : "user_id CASCADE"
    chat_conversations ||--o| chat_direct_pairs : "conversation_id CASCADE"
    chat_users ||--o{ chat_direct_pairs : "user_low CASCADE"
    chat_users ||--o{ chat_direct_pairs : "user_high CASCADE"
    chat_conversations ||--o{ chat_messages : "conversation_id CASCADE"
    chat_users ||--o{ chat_messages : "sender_id RESTRICT"
    chat_users ||--o{ chat_media : "uploader_id RESTRICT"
    chat_media ||--o{ chat_messages : "media_id RESTRICT"
    companies ||--o{ calendar_events : "company_id CASCADE"
    users ||--o{ calendar_events : "created_by SET NULL"
    calendar_events ||--o{ calendar_event_guests : "event_id CASCADE"
    users ||--o{ calendar_event_guests : "user_id CASCADE"
```

Tham chiếu mềm (cố ý không có khoá ngoại): `purchase_orders.project_code`, `purchase_proposals.project_code`, `project_enroll_requests.project_code`, `project_enroll_requests.line_id`, `quote_requests.project_code`, `quote_request_items.line_id`, mọi `product_code` trên dòng báo giá / mua hàng / lịch sử, `audit_logs.user_id`, `audit_logs.company_id`, `work_item_histories.work_item_id`, `notifications.ref_id`, `chat_otp_codes.phone`, `chat_otp_codes.email`. Lý do ghi trong chú thích cột và ở [decisions.md](decisions.md) D-04 (`chat_otp_codes.phone` / `email`: tài khoản chat có thể chưa có khi xin mã).

## 3. Chi tiết từng bảng

### `companies` (`cong_ty`)

Công ty (tenant) và gói dịch vụ. 3 dòng.

- CHECK `ck_companies_user_limit`: `CHECK ((user_limit >= 0))`
- PK `pk_companies`: `PRIMARY KEY (id)`
- UNIQUE `uq_companies_code`: `UNIQUE (code)`
- UNIQUE INDEX `uq_companies_is_main`: `(is_main) WHERE is_main` (0087, tối đa 1 công ty chính)
- CHECK `ck_companies_registration_status`: `registration_status IN ('pending', 'approved', 'rejected')` (0092, NULL = công ty tạo tay)

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | uuid | không | gen_random_uuid() |
| `name` | text | không |  |
| `code` | text | có |  |
| `logo_url` | text | có |  |
| `primary_color` | text | có |  |
| `features` | text | có | ''::text |
| `user_limit` | integer | có | 10 |
| `is_active` | boolean | có | true |
| `expiry_date` | date | có |  |
| `note` | text | có |  |
| `created_at` | timestamp with time zone | có | now() |
| `email` | text | có |  |
| `phone` | text | có |  |
| `last_reminder_date` | date | có |  |
| `reminder_milestone` | integer | có |  |
| `has_dezon_catalog_access` | boolean | có | false |
| `is_main` | boolean | không | false |
| `company_type` | text | có |  |
| `registrant_name` | text | có |  |
| `manager_username` | text | có |  |
| `approved_at` | timestamp with time zone | có |  |
| `registration_status` | text | có |  |

### `company_settings` (`cai_dat_cong_ty`)

Tài liệu cấu hình theo công ty (ptInfo, bgOrg). 0 dòng.

- CHECK `ck_company_settings_setting_key`: `CHECK ((setting_key <> ''::text))`
- FK `fk_company_settings_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- PK `pk_company_settings`: `PRIMARY KEY (id)`
- UNIQUE `uq_company_settings_company_id_setting_key`: `UNIQUE NULLS NOT DISTINCT (company_id, setting_key)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `company_id` | uuid | có |  |
| `setting_key` | text | không |  |
| `setting_value` | jsonb | có |  |
| `updated_at` | timestamp with time zone | không | now() |
| `updated_by` | text | có |  |

### `users` (`users`)

Tài khoản, vai trò, quyền. 8 dòng.

- CHECK `ck_users_role`: `CHECK ((role = ANY (ARRAY['super'::text, 'admin'::text, 'subadmin'::text, 'staff'::text])))` (0057)
- CHECK `ck_users_username`: `CHECK ((username = lower(username)))`
- FK `fk_users_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- FK `fk_users_custom_role_id`: `FOREIGN KEY (custom_role_id) REFERENCES access_roles(id) ON DELETE RESTRICT` (0088)
- PK `pk_users`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_users_custom_role_id (custom_role_id)` (0088)
- INDEX `INDEX idx_users_username (username)`
- INDEX `UNIQUE INDEX uq_users_company_id_username (company_id, username)`
- INDEX `UNIQUE INDEX uq_users_lower_username (lower(username))`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | uuid | không | gen_random_uuid() |
| `username` | text | không |  |
| `full_name` | text | có | ''::text |
| `password_hash` | text | không |  |
| `role` | text | không | 'staff'::text |
| `is_active` | boolean | không | true |
| `created_at` | timestamp with time zone | không | now() |
| `last_login_at` | timestamp with time zone | có |  |
| `permissions` | text | có | ''::text |
| `company_id` | uuid | có (0088; 0086 đến 0087: không) |  |
| `email` | text | có |  |
| `department` | text | có |  |
| `ui_preferences` | jsonb | không | '{}'::jsonb |
| `custom_role_id` | uuid | có (0088) |  |

### `access_roles` (`phan_quyen_vai_tro`)

Vai trò tự tạo dùng chung mọi công ty (migration 0088). Không có `company_id`, không nằm trong `TenantTables`; chỉ super đọc / ghi (module access,
`NoScope`). Tài khoản gắn qua `users.custom_role_id`; xoá vai trò còn tài khoản bị khoá ngoại chặn (RESTRICT). Từ 0094 `company_types`
(`loai_cong_ty`): khoá loại công ty (`companies.company_type`) được dùng vai trò, `{}` = mọi loại; chỉ kiểm khi gắn tài khoản.

- CHECK `ck_access_roles_company_types`: `CHECK ((cardinality(company_types) <= 50))` (0094)
- CHECK `ck_access_roles_base_role`: `CHECK ((base_role = ANY (ARRAY['admin'::text, 'subadmin'::text, 'staff'::text])))`
- CHECK `ck_access_roles_grants`: `CHECK ((jsonb_typeof(grants) = 'object'::text))`
- CHECK `ck_access_roles_name`: `CHECK ((btrim(name) <> ''::text))`
- PK `pk_access_roles`: `PRIMARY KEY (id)`
- INDEX `UNIQUE INDEX uq_access_roles_lower_name (lower(name))`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | uuid | không | gen_random_uuid() |
| `name` | text | không |  |
| `base_role` | text | không |  |
| `grants` | jsonb | không | '{}'::jsonb |
| `sort_order` | integer | không | 0 |
| `created_by` | text | có |  |
| `created_at` | timestamp with time zone | không | now() |
| `updated_at` | timestamp with time zone | không | now() |
| `company_types` | text[] | không (0094) | '{}'::text[] |

### `dezon_shares` (`chia_se_dezon`)

Dữ liệu của công ty chính (`companies.is_main`) mà công ty `company_id` được XEM (migration 0095; chỉ xem, công ty nhận không ghi được dữ liệu
công ty chính). Chỉ super đặt (`GET` / `PUT /api/v1/companies/:id/dezon-share`, module access, `NoScope` + điều kiện công ty ghi rõ);
module khác đọc qua `contracts.DezonShareReader`. Không có dòng = dự án `none`, thương hiệu `price`, sản phẩm Dezon hiện ở mọi nơi.

- CHECK `ck_dezon_shares_brand_levels`: `CHECK (((jsonb_typeof(brand_levels) = 'object'::text) AND (NOT jsonb_path_exists(brand_levels, '$.*?(@.type() != "string" || (@ != "hidden" && @ != "view") && @ != "price")'::jsonpath))))`
- CHECK `ck_dezon_shares_catalog_places`: `CHECK ((jsonb_typeof(catalog_places) = 'object'::text))`
- CHECK `ck_dezon_shares_default_brand_level`: `CHECK ((default_brand_level = ANY (ARRAY['hidden'::text, 'view'::text, 'price'::text])))`
- CHECK `ck_dezon_shares_project_parts`: `CHECK ((jsonb_typeof(project_parts) = 'object'::text))`
- CHECK `ck_dezon_shares_projects_mode`: `CHECK ((projects_mode = ANY (ARRAY['none'::text, 'all'::text, 'selected'::text])))`
- FK `fk_dezon_shares_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- PK `pk_dezon_shares`: `PRIMARY KEY (id)`
- UNIQUE `uq_dezon_shares_company_id`: `UNIQUE (company_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | uuid | không | gen_random_uuid() |
| `company_id` | uuid | không |  |
| `projects_mode` | text | không | 'none'::text |
| `project_codes` | text[] | không | '{}'::text[] |
| `project_parts` | jsonb | không | '{}'::jsonb |
| `default_brand_level` | text | không | 'price'::text |
| `brand_levels` | jsonb | không | '{}'::jsonb |
| `updated_by` | text | có |  |
| `updated_at` | timestamp with time zone | không | now() |
| `catalog_places` | jsonb | không (0098) | '{"boc": true, "sanpham": true}'::jsonb |
| `place_brand_levels` | jsonb | không (0099) | '{}'::jsonb |
| `is_on_dashboard` | boolean | không (0101) | false |
| `own_suppliers` | text[] | không (0102; không còn dùng từ 0104) | '{}'::text[] |

### `user_product_scopes` (`pham_vi_san_pham`)

Phạm vi Danh sách sản phẩm của 1 tài khoản nhân viên (migration 0097, N60): `all` = mọi sản phẩm, `own` = chỉ sản phẩm của công ty do chính tài
khoản nhập (`products.created_by` = username), `none` = không thấy sản phẩm nào; `show_dezon` = thấy dòng Kho SP Dezon. Super, admin công ty, Mod
không bị giới hạn. Đặt qua `GET` / `PUT /api/v1/users/:id/product-scope` (module access); module khác đọc qua `contracts.ProductScopeReader`.
Không có dòng = `all` + `true`; đọc lọc theo cả `company_id` và `user_id`.

- CHECK `ck_user_product_scopes_mode`: `CHECK ((mode = ANY (ARRAY['all'::text, 'own'::text, 'none'::text])))`
- FK `fk_user_product_scopes_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- FK `fk_user_product_scopes_user_id`: `FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE`
- PK `pk_user_product_scopes`: `PRIMARY KEY (id)`
- UNIQUE `uq_user_product_scopes_user_id`: `UNIQUE (user_id)`
- INDEX `idx_user_product_scopes_company_id`: `(company_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | uuid | không | gen_random_uuid() |
| `company_id` | uuid | không |  |
| `user_id` | uuid | không |  |
| `mode` | text | không | 'all'::text |
| `show_dezon` | boolean | không | true |
| `updated_by` | text | có |  |
| `updated_at` | timestamp with time zone | không | now() |

### `user_dezon_suppliers` (`chi_dinh_ncc`)

Nhà cung cấp trong kho công ty chính được chỉ định cho 1 tài khoản của công ty nhà cung cấp (migration 0104, N62): tài khoản đó xem đủ sản phẩm có
`products.supplier_name` thuộc `supplier_names`, tài khoản khác cùng công ty không thấy theo. Chỉ super đặt
(`PUT /api/v1/supplier-accounts/:id/accounts/:userId/suppliers`, module companies gọi `contracts.SupplierAssigner` của access); module khác đọc qua
`contracts.DezonShareReader` (`OwnNcc`). Không có dòng = không được chỉ định; dòng của công ty cũ (tài khoản đã chuyển công ty) bị bỏ qua.
`supplier_brands` (migration 0105, N65): `{"<tên nhà cung cấp như trong supplier_names>": ["<thương hiệu>", ...]}`. Nhà cung cấp không có khoá
(hoặc danh sách rỗng) = mọi thương hiệu của nhà cung cấp đó, kể cả thương hiệu mới sau này; có khoá = chỉ sản phẩm có `products.brand` trong danh sách
(so không phân biệt hoa thường / khoảng trắng), sản phẩm không ghi thương hiệu của nhà cung cấp đó không thuộc phần chỉ định. Module khác đọc qua
`contracts.DezonShare.OwnNccBrands` / `OwnProductOf`. Chọn đủ mọi thương hiệu thì server không lưu khoá.

- CHECK `ck_user_dezon_suppliers_supplier_brands`: `jsonb_typeof(supplier_brands) = 'object'`

- FK `fk_user_dezon_suppliers_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- FK `fk_user_dezon_suppliers_user_id`: `FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE`
- PK `pk_user_dezon_suppliers`: `PRIMARY KEY (id)`
- UNIQUE `uq_user_dezon_suppliers_user_id`: `UNIQUE (user_id)`
- INDEX `idx_user_dezon_suppliers_company_id`: `(company_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | uuid | không | gen_random_uuid() |
| `company_id` | uuid | không |  |
| `user_id` | uuid | không |  |
| `supplier_names` | text[] | không | '{}'::text[] |
| `updated_by` | text | có |  |
| `updated_at` | timestamp with time zone | không | now() |
| `supplier_brands` | jsonb | không | '{}'::jsonb |

### `dezon_reviews` (`duyet_dezon`)

Duyệt lên kho Dezon (migration 0100): sản phẩm (`sp`) và nhà cung cấp (`ncc`) do công ty KHÔNG phải công ty chính tạo chỉ super duyệt / từ chối
ở Cài đặt > QS PRO > Yêu cầu; admin / nhân viên công ty đó chỉ xem trạng thái. Duyệt = CHÉP sang công ty chính (sản phẩm; nhà cung cấp: mục
`nccInfo` / `nccLogo` của `company_settings`), bản gốc giữ nguyên; `main_ref` trỏ bản chép để lần duyệt sau cập nhật đúng bản đó. Bỏ duyệt sản phẩm
gỡ bản chép. Công ty con sửa lại -> `pending`, xoá `note`. Route: `GET /api/v1/product-reviews`, `POST /api/v1/product-reviews/reject`,
`POST /api/v1/product-approvals` (materials), `GET /api/v1/supplier-reviews`, `POST /api/v1/supplier-reviews/resolve` (projects).

Dự án (`da`, migration 0103, N63): `ref_key` = mã dự án, `ref_name` = tên dự án. Công ty bấm Gửi duyệt mới có dòng; super duyệt thì mọi công ty xem
được ở Danh sách dự án (không có khách hàng và giá), không chép sang công ty chính. Route: `POST` / `DELETE /api/v1/projects/:id/list-request`,
`GET /api/v1/project-reviews`, `POST /api/v1/project-reviews/resolve` (projects). Quy trình: [QT-19](../../03-san-pham/flows/QT-19-duyet-du-an-len-danh-sach.md).

- CHECK `ck_dezon_reviews_kind`: `CHECK ((kind = ANY (ARRAY['sp'::text, 'ncc'::text, 'da'::text])))`
- CHECK `ck_dezon_reviews_status`: `CHECK ((status = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text])))`
- FK `fk_dezon_reviews_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- PK `pk_dezon_reviews`: `PRIMARY KEY (id)`
- UNIQUE `uq_dezon_reviews_company_id_kind_ref_key`: `UNIQUE (company_id, kind, ref_key)`
- INDEX `idx_dezon_reviews_company_id_kind_status`: `(company_id, kind, status)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint | không | nextval('dezon_reviews_id_seq'::regclass) |
| `company_id` | uuid | không |  |
| `kind` | text | không |  |
| `ref_key` | text | không |  |
| `ref_name` | text | có |  |
| `status` | text | không | 'pending'::text |
| `note` | text | có |  |
| `requested_by` | text | có |  |
| `reviewed_by` | text | có |  |
| `reviewed_at` | timestamp with time zone | có |  |
| `main_ref` | text | có |  |
| `created_at` | timestamp with time zone | không | now() |
| `updated_at` | timestamp with time zone | không | now() |

### `project_enroll_requests` (`yeu_cau_ghi_danh`)

Ghi danh sản phẩm vào dự án được chia sẻ (migration 0108, N67): tài khoản thuộc công ty loại nhà cung cấp (`companies.company_type = 'ncc'`) ghi danh
1 sản phẩm vào 1 dự án Dezon được chia sẻ cho công ty mình, hoặc dự án chung đã duyệt của công ty khác (N63) = 1 phiếu `pending`. Chỉ super (gồm Dev)
duyệt / từ chối (kèm lý do) ở Cài đặt > QS PRO > Yêu cầu; duyệt xong máy chủ thêm dòng vào `quotation_lines` của dự án đích dưới ngữ cảnh công ty sở hữu
(`project_company_id`), ghi `line_id`. Dự án của chính công ty nhà cung cấp vẫn ghi thẳng, không qua bảng này. `company_id` = công ty nhà cung cấp gửi phiếu.
`project_code` và `line_id` là tham chiếu mềm (dự án / dòng thuộc công ty khác, có thể bị xoá; phiếu giữ lại làm lịch sử). `product`: bản chụp các khoá
sản phẩm AddLine đọc (`ma, ten, thuongHieu, ncc, moTa, kichThuoc, hinhAnh, dvt, nhom, hangMuc, loai, donGiaVon, chietKhau, donGiaBan, lnPct, ckKhach, extra`),
nhóm số bị ẩn với người gửi đặt 0 / bỏ. Route: `POST /api/v1/projects/:id/enroll-requests`, `GET /api/v1/enroll-requests`,
`POST /api/v1/enroll-requests/:rid/resolve` (takeoff).
Cột `kind` (0109, N68): `sp` = ghi danh sản phẩm (như trên), `ncc` = thêm 1 tên nhà cung cấp vào khoá `nccThem` (`project_data`) của dự án đích khi duyệt
(`product_code` = tên viết thường gọn khoảng trắng, `product_name` = tên như gõ, `brand` = '', `quantity` = 1, `product` = `{"ten": tên}`, `line_id` null).
Route thêm: `POST /api/v1/projects/:id/supplier-requests`; `GET /api/v1/enroll-requests?kind=sp|ncc|all`.

- CHECK `ck_project_enroll_requests_kind`: `CHECK ((kind = ANY (ARRAY['sp'::text, 'ncc'::text])))`
- CHECK `ck_project_enroll_requests_product`: `CHECK ((jsonb_typeof(product) = 'object'::text))`
- CHECK `ck_project_enroll_requests_quantity`: `CHECK ((quantity > (0)::numeric))`
- CHECK `ck_project_enroll_requests_status`: `CHECK ((status = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text])))`
- FK `fk_project_enroll_requests_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- FK `fk_project_enroll_requests_project_company_id`: `FOREIGN KEY (project_company_id) REFERENCES companies(id) ON DELETE CASCADE`
- FK `fk_project_enroll_requests_requester_id`: `FOREIGN KEY (requester_id) REFERENCES users(id) ON DELETE SET NULL`
- FK `fk_project_enroll_requests_resolver_id`: `FOREIGN KEY (resolver_id) REFERENCES users(id) ON DELETE SET NULL`
- PK `pk_project_enroll_requests`: `PRIMARY KEY (id)`
- UNIQUE INDEX `uq_project_enroll_requests_pending`: `(company_id, kind, project_code, product_code) WHERE (status = 'pending'::text)`
- INDEX `idx_project_enroll_requests_company_id_status`: `(company_id, status)`
- INDEX `idx_project_enroll_requests_status_created_at`: `(status, created_at)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint | không | generated by default as identity |
| `company_id` | uuid | không |  |
| `project_code` | text | không |  |
| `project_company_id` | uuid | không |  |
| `product_code` | text | không |  |
| `product_name` | text | không | ''::text |
| `brand` | text | không | ''::text |
| `quantity` | numeric | không | 1 |
| `product` | jsonb | không | '{}'::jsonb |
| `requester_id` | uuid | có |  |
| `requester_name` | text | có |  |
| `status` | text | không | 'pending'::text |
| `resolution_note` | text | không | ''::text |
| `resolver_id` | uuid | có |  |
| `resolver_name` | text | không | ''::text |
| `resolved_at` | timestamp with time zone | có |  |
| `line_id` | bigint | có |  |
| `created_at` | timestamp with time zone | không | now() |
| `updated_at` | timestamp with time zone | không | now() |

### `user_sessions` (`phien_dang_nhap`)

Phiên đăng nhập lưu phía máy chủ (M1.2): 1 dòng / lần đăng nhập, token mang `id` (khoá `sid`); đăng xuất xoá dòng. 0 dòng.

- CHECK `ck_user_sessions_expires_at`: `CHECK ((expires_at > created_at))`
- FK `fk_user_sessions_user_id`: `FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE`
- PK `pk_user_sessions`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_user_sessions_user_id (user_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | uuid | không | gen_random_uuid() |
| `user_id` | uuid | không |  |
| `created_at` | timestamp with time zone | không | now() |
| `expires_at` | timestamp with time zone | không |  |

### `audit_logs` (`audit_log`)

Nhật ký thao tác (chỉ thêm). 2933 dòng.

- PK `pk_audit_logs`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_audit_logs_action_id (action, id)`
- INDEX `INDEX idx_audit_logs_company_id_created_at_desc (company_id, created_at DESC)`
- INDEX `INDEX idx_audit_logs_created_at_desc (created_at DESC)`
- INDEX `INDEX idx_audit_logs_user_id (user_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `user_id` | uuid | có |  |
| `username` | text | có |  |
| `action` | text | có |  |
| `detail` | text | có |  |
| `created_at` | timestamp with time zone | không | now() |
| `company_id` | uuid | có |  |

### `notifications` (`notifications`)

Thông báo cho từng user. 24 dòng.

- FK `fk_notifications_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- FK `fk_notifications_user_id`: `FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE`
- PK `pk_notifications`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_notifications_company_id (company_id)`
- INDEX `INDEX idx_notifications_user_id_is_read_created_at_desc (user_id, is_read, created_at DESC)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `user_id` | uuid | có |  |
| `kind` | text | có |  |
| `title` | text | có |  |
| `body` | text | có |  |
| `ref_id` | text | có |  |
| `is_read` | boolean | không | false |
| `created_at` | timestamp with time zone | không | now() |
| `company_id` | uuid | có |  |

### `products` (`db_san_pham`)

Sản phẩm / biến thể: định danh, giá, 5 trục biến thể, thuộc tính dùng chung, duyệt. 1093 dòng.

- CHECK `ck_products_dealer_discount_pct`: `CHECK (((dealer_discount_pct >= (0)::numeric) AND (dealer_discount_pct <= (100)::numeric)))`
- CHECK `ck_products_dealer_price`: `CHECK ((dealer_price >= (0)::numeric))`
- CHECK `ck_products_product_name`: `CHECK ((btrim(product_name) <> ''::text))`
- CHECK `ck_products_retail_price`: `CHECK ((retail_price >= (0)::numeric))`
- CHECK `ck_products_warranty_years`: `CHECK ((warranty_years >= (0)::numeric))`
- FK `fk_products_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- PK `pk_products`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_products_created_at (created_at)`
- INDEX `INDEX idx_products_product_code (product_code)`
- INDEX `INDEX idx_products_variant_group_part (variant_group) WHERE (variant_group IS NOT NULL)`
- INDEX `UNIQUE INDEX uq_products_company_code_variant_brand_supplier (company_id, product_code, COALESCE(color_temperature_k, ''::text), COALESCE(power_w, ''::text), COALESCE(beam_angle_deg, ''::text), COALESCE(color, ''::text), COALESCE(size, ''::text), COALESCE(brand, ''::text), COALESCE(supplier_name, ''::text))` (migration 0071)

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `product_code` | text | có |  |
| `product_name` | text | không |  |
| `product_line` | text | có |  |
| `category` | text | có |  |
| `product_group` | text | có |  |
| `brand` | text | có |  |
| `supplier_name` | text | có |  |
| `power_w` | text | có |  |
| `color_temperature_k` | text | có |  |
| `beam_angle_deg` | text | có |  |
| `color` | text | có |  |
| `material` | text | có |  |
| `ip_rating` | text | có |  |
| `warranty_years` | numeric | có |  |
| `unit` | text | có |  |
| `retail_price` | numeric | có |  |
| `dealer_discount_pct` | numeric | có |  |
| `image_urls` | text | có |  |
| `datasheet_url` | text | có |  |
| `status` | text | có |  |
| `note` | text | có |  |
| `updated_at` | timestamp with time zone | có | now() |
| `company_id` | uuid | có |  |
| `is_approved` | boolean | có | false |
| `approved_by` | text | có |  |
| `approved_at` | timestamp with time zone | có |  |
| `created_by` | text | có |  |
| `created_at` | timestamp with time zone | có | now() |
| `updated_by` | text | có |  |
| `variant_group` | text | có |  |
| `sector` | text | có |  |
| `size` | text | có |  |
| `caution` | text | có |  |
| `features` | text | có |  |
| `installation_type` | text | có |  |
| `surface_finish` | text | có |  |
| `spec_sheet_url` | text | có |  |
| `installation_guide_url` | text | có |  |
| `drawing_file_url` | text | có |  |
| `dealer_price` | numeric GENERATED | có | (tự tính) |

### `product_lighting_specs`

Thông số riêng ngành ĐÈN (1-1 với products). 661 dòng.

- CHECK `ck_product_lighting_specs_diameter_mm`: `CHECK ((diameter_mm >= (0)::numeric))`
- CHECK `ck_product_lighting_specs_driver_price`: `CHECK ((driver_price >= (0)::numeric))`
- CHECK `ck_product_lighting_specs_luminous_efficacy_lm_w`: `CHECK ((luminous_efficacy_lm_w >= (0)::numeric))`
- CHECK `ck_product_lighting_specs_luminous_flux_lm`: `CHECK ((luminous_flux_lm >= (0)::numeric))`
- CHECK `ck_product_lighting_specs_max_output_current_ma`: `CHECK ((max_output_current_ma >= (0)::numeric))`
- FK `fk_product_lighting_specs_product_id`: `FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE`
- PK `pk_product_lighting_specs`: `PRIMARY KEY (product_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `product_id` | bigint | không |  |
| `luminous_flux_lm` | numeric | có |  |
| `tilt_angle_deg` | text | có |  |
| `height_mm` | numeric | có |  |
| `diameter_mm` | numeric | có |  |
| `cutout_mm` | text | có |  |
| `cri` | text | có |  |
| `luminous_efficacy_lm_w` | numeric | có |  |
| `ugr` | text | có |  |
| `sdcm` | text | có |  |
| `coi` | text | có |  |
| `lifespan` | text | có |  |
| `led_chip_type` | text | có |  |
| `protection_class` | text | có |  |
| `has_separate_driver` | boolean | có |  |
| `driver_name` | text | có |  |
| `driver_code` | text | có |  |
| `driver_brand` | text | có |  |
| `driver_mounting_position` | text | có |  |
| `control_compatibility` | text | có |  |
| `max_output_current_ma` | numeric | có |  |
| `led_chip_name` | text | có |  |
| `driver_price` | numeric | có |  |

### `product_sanitary_specs`

Thông số riêng ngành THIẾT BỊ VỆ SINH (1-1). 172 dòng.

- FK `fk_product_sanitary_specs_product_id`: `FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE`
- PK `pk_product_sanitary_specs`: `PRIMARY KEY (product_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `product_id` | bigint | không |  |
| `flush_system` | text | có |  |
| `flush_volume` | text | có |  |
| `design` | text | có |  |
| `rough_in_distance` | text | có |  |
| `water_pressure` | text | có |  |
| `lid_type` | text | có |  |
| `faucet_type` | text | có |  |
| `shower_type` | text | có |  |
| `control_type` | text | có |  |
| `massage_function` | text | có |  |
| `bowl_count` | text | có |  |
| `flow_rate` | text | có |  |
| `valve_cartridge` | text | có |  |
| `shower_head_size` | text | có |  |
| `spray_modes` | text | có |  |
| `faucet_hole_count` | text | có |  |
| `overflow_hole` | text | có |  |
| `capacity` | text | có |  |
| `power_supply` | text | có |  |
| `compatible_toilet` | text | có |  |
| `thickness` | text | có |  |

### `product_paint_specs`

Thông số riêng ngành SƠN (1-1). 149 dòng.

- FK `fk_product_paint_specs_product_id`: `FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE`
- PK `pk_product_paint_specs`: `PRIMARY KEY (product_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `product_id` | bigint | không |  |
| `coverage` | text | có |  |
| `drying_time` | text | có |  |
| `coat_count` | text | có |  |
| `physical_state` | text | có |  |
| `odor` | text | có |  |
| `odor_threshold` | text | có |  |
| `ph_value` | text | có |  |
| `melting_freezing_point` | text | có |  |
| `boiling_point` | text | có |  |
| `flash_point` | text | có |  |
| `flammability` | text | có |  |
| `explosive_limits` | text | có |  |
| `vapor_pressure` | text | có |  |
| `vapor_density` | text | có |  |
| `water_solubility` | text | có |  |
| `viscosity` | text | có |  |
| `particle_characteristics` | text | có |  |
| `relative_density` | text | có |  |
| `market_segment` | text | có |  |
| `coat_role` | text | có |  |
| `coverage_min` | text | có |  |
| `coverage_max` | text | có |  |
| `coverage_unit` | text | có |  |
| `coverage_basis` | text | có |  |
| `coverage_calc` | text | có |  |
| `consumption_rate` | text | có |  |
| `consumption_unit` | text | có |  |
| `coats_min` | text | có |  |
| `coats_max` | text | có |  |

### `product_switch_socket_specs`

Thông số riêng ngành CÔNG TẮC - Ổ CẮM (1-1). 0 dòng.

- FK `fk_product_switch_socket_specs_product_id`: `FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE`
- PK `pk_product_switch_socket_specs`: `PRIMARY KEY (product_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `product_id` | bigint | không |  |
| `component_type` | text | có |  |
| `socket_count` | text | có |  |
| `plug_type` | text | có |  |
| `gang_count` | text | có |  |
| `circuit_type` | text | có |  |
| `operation_type` | text | có |  |
| `indicator_light` | text | có |  |
| `safety_shutter` | text | có |  |
| `pack_quantity` | text | có |  |
| `rated_current_a` | text | có |  |
| `rated_voltage_v` | text | có |  |
| `max_power_w` | text | có |  |
| `max_load_power_w` | text | có |  |
| `min_load_power_w` | text | có |  |
| `load_type` | text | có |  |
| `operation_cycles` | text | có |  |
| `frequency_hz` | text | có |  |
| `contact_material` | text | có |  |
| `flame_resistance` | text | có |  |
| `standards` | text | có |  |
| `certifications` | text | có |  |
| `usb_a_port_count` | text | có |  |
| `usb_c_port_count` | text | có |  |
| `usb_charging_power_w` | text | có |  |
| `usb_output` | text | có |  |
| `signal_connector_type` | text | có |  |
| `smart_integration` | text | có |  |
| `connectivity_protocol` | text | có |  |
| `compatible_ecosystem` | text | có |  |
| `neutral_wire` | text | có |  |
| `sensor_type` | text | có |  |
| `smart_features` | text | có |  |
| `module_count` | text | có |  |
| `face_width_mm` | text | có |  |
| `face_height_mm` | text | có |  |
| `face_depth_mm` | text | có |  |
| `mounting_box_type` | text | có |  |
| `min_box_depth_mm` | text | có |  |
| `max_wire_cross_section` | text | có |  |

### `product_histories` (`db_san_pham_history`)

Lịch sử thay đổi sản phẩm (chỉ thêm). 3002 dòng.

- FK `fk_product_histories_changed_by_id`: `FOREIGN KEY (changed_by_id) REFERENCES users(id) ON DELETE SET NULL`
- FK `fk_product_histories_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- PK `pk_product_histories`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_product_histories_changed_by_id (changed_by_id)`
- INDEX `INDEX idx_product_histories_company_id_product_code_changed_at_desc (company_id, product_code, changed_at DESC)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `product_code` | text | có |  |
| `field` | text | có |  |
| `old_value` | text | có |  |
| `new_value` | text | có |  |
| `changed_by_id` | uuid | có |  |
| `changed_by_name` | text | có |  |
| `changed_at` | timestamp with time zone | không | now() |
| `company_id` | uuid | có |  |

### `product_combos` (`sp_combo`)

Sản phẩm đi kèm (N-N giữa 2 sản phẩm). 85 dòng.

- CHECK `ck_product_combos_product_id`: `CHECK ((product_id <> companion_product_id))`
- CHECK `ck_product_combos_quantity`: `CHECK ((quantity > (0)::numeric))`
- CHECK `ck_product_combos_sort_order`: `CHECK ((sort_order >= 0))`
- FK `fk_product_combos_companion_product_id`: `FOREIGN KEY (companion_product_id) REFERENCES products(id) ON DELETE CASCADE`
- FK `fk_product_combos_product_id`: `FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE`
- PK `pk_product_combos`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_product_combos_companion_product_id (companion_product_id)`
- INDEX `UNIQUE INDEX uq_product_combos_product_id_companion_product_id (product_id, companion_product_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `product_id` | bigint | không |  |
| `companion_product_id` | bigint | không |  |
| `quantity` | numeric | có | 1 |
| `note` | text | có |  |
| `sort_order` | integer | có | 0 |
| `created_at` | timestamp with time zone | không | now() |

### `favorite_products` (`sp_yeu_thich`)

Sản phẩm yêu thích của công ty (N-N công ty - sản phẩm). 14 dòng.

- FK `fk_favorite_products_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- FK `fk_favorite_products_product_id`: `FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE`
- PK `pk_favorite_products`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_favorite_products_product_id (product_id)`
- INDEX `UNIQUE INDEX uq_favorite_products_company_id_product_id (company_id, product_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `company_id` | uuid | có |  |
| `product_id` | bigint | không |  |
| `product_code` | text | có |  |
| `created_by` | text | có |  |
| `created_at` | timestamp with time zone | không | now() |

### `delete_requests` (`delete_requests`)

Phiếu xin xoá sản phẩm. 1 dòng.

- CHECK `ck_delete_requests_status`: `CHECK ((status = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text])))`
- FK `fk_delete_requests_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- FK `fk_delete_requests_requester_id`: `FOREIGN KEY (requester_id) REFERENCES users(id) ON DELETE SET NULL`
- PK `pk_delete_requests`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_delete_requests_company_id_created_at_desc (company_id, created_at DESC)`
- INDEX `INDEX idx_delete_requests_requester_id (requester_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `requester_id` | uuid | có |  |
| `requester_name` | text | có |  |
| `items` | text | có |  |
| `status` | text | không | 'pending'::text |
| `note` | text | có |  |
| `resolver_name` | text | có |  |
| `resolved_at` | timestamp with time zone | có |  |
| `created_at` | timestamp with time zone | không | now() |
| `company_id` | uuid | có |  |
| `resolution_note` | text | có |  |

### `projects` (`du_an`)

Bản nháp dự án. 30 dòng.

- CHECK `ck_projects_progress_pct`: `CHECK (((progress_pct >= (0)::numeric) AND (progress_pct <= (100)::numeric)))`
- CHECK `ck_projects_project_code`: `CHECK ((project_code <> ''::text))`
- CHECK `ck_projects_status`: `CHECK ((status = ANY (ARRAY['Bản nháp'::text, 'Đang thực hiện'::text, 'Hoàn thành'::text])))`
- CHECK `ck_projects_vat_pct`: `CHECK (((vat_pct >= (0)::numeric) AND (vat_pct <= (100)::numeric)))`
- FK `fk_projects_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- PK `pk_projects`: `PRIMARY KEY (id)`
- UNIQUE `uq_projects_project_code`: `UNIQUE (project_code)`
- INDEX `INDEX idx_projects_company_id_created_at (company_id, created_at)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `project_code` | text | có |  |
| `project_name` | text | có |  |
| `customer_name` | text | có |  |
| `address` | text | có |  |
| `phone` | text | có |  |
| `status` | text | có |  |
| `vat_pct` | numeric | có | 0 |
| `progress_pct` | numeric | có | 0 |
| `note` | text | có |  |
| `project_scale` | text | có |  |
| `total_area` | text | có |  |
| `quoted_area` | text | có |  |
| `requirements` | text | có |  |
| `segment` | text | có |  |
| `quotation_code` | text | có |  |
| `custom_groups` | text | có |  |
| `custom_floors` | text | có |  |
| `created_at` | timestamp with time zone | có | now() |
| `updated_at` | timestamp with time zone | có | now() |
| `draft_name` | text | có |  |
| `company_id` | uuid | có |  |
| `dezon_url` | text | có |  |
| `current_condition` | text | có |  |

### `quote_requests` (`yeu_cau_bao_gia`)

Yêu cầu báo giá gửi cho nhà cung cấp (migration 0125, N73, module `quoterequests`, quy trình [QT-21](../../03-san-pham/flows/QT-21-gui-yeu-cau-bao-gia.md)): 1 dòng = 1 yêu cầu gửi 1 công ty nhà cung cấp
(`companies.company_type = 'ncc'`); các yêu cầu cùng lần gửi chung `batch_id`. `company_id` = công ty gửi. Trạng thái `sent` -> `quoted` -> `chosen`, hoặc `rejected`
(`closed_by` = bên đã từ chối). `version` tăng mỗi lần ghi để chặn ghi đè (409). `project_code` là tham chiếu mềm.

- CHECK `ck_quote_requests_closed`: `CHECK ((status = 'rejected') = (closed_by is not null))`
- CHECK `ck_quote_requests_closed_by`: `CHECK (closed_by in ('sender', 'supplier'))`
- CHECK `ck_quote_requests_quoted_at`: `CHECK (status not in ('quoted', 'chosen') or quoted_at is not null)`
- CHECK `ck_quote_requests_sent_columns`: `CHECK (jsonb_typeof(sent_columns) = 'array')`
- CHECK `ck_quote_requests_status`: `CHECK (status in ('sent', 'quoted', 'chosen', 'rejected'))`
- CHECK `ck_quote_requests_subtotal_vnd`: `CHECK (subtotal_vnd >= 0)`
- CHECK `ck_quote_requests_supplier_company_id`: `CHECK (supplier_company_id <> company_id)`
- CHECK `ck_quote_requests_vat_pct`: `CHECK (vat_pct between 0 and 100)`
- CHECK `ck_quote_requests_version`: `CHECK (version >= 1)`
- FK `fk_quote_requests_company_id`: `FOREIGN KEY (company_id) REFERENCES companies (id) ON DELETE CASCADE`
- FK `fk_quote_requests_created_by`: `FOREIGN KEY (created_by) REFERENCES users (id) ON DELETE SET NULL`
- FK `fk_quote_requests_supplier_company_id`: `FOREIGN KEY (supplier_company_id) REFERENCES companies (id) ON DELETE CASCADE`
- PK `pk_quote_requests`: `PRIMARY KEY (id)`
- INDEX `idx_quote_requests_company_id_status_created_at`: `(company_id, status, created_at)`
- INDEX `idx_quote_requests_supplier_company_id_status_created_at`: `(supplier_company_id, status, created_at)`
- INDEX `idx_quote_requests_created_by`: `(created_by)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint | không | generated always as identity |
| `company_id` | uuid | không |  |
| `batch_id` | uuid | không |  |
| `project_code` | text | không |  |
| `project_name` | text | không |  |
| `supplier_company_id` | uuid | không |  |
| `supplier_name` | text | không |  |
| `message` | text | không | ''::text |
| `deadline` | date | có |  |
| `status` | text | không | 'sent'::text |
| `closed_by` | text | có |  |
| `close_reason` | text | không | ''::text |
| `created_by` | uuid | có |  |
| `created_by_name` | text | không |  |
| `created_at` | timestamp with time zone | không | now() |
| `viewed_at` | timestamp with time zone | có |  |
| `quoted_at` | timestamp with time zone | có |  |
| `quoted_by_name` | text | không | ''::text |
| `vat_pct` | numeric(5,2) | có |  |
| `delivery_note` | text | không | ''::text |
| `valid_until` | date | có |  |
| `supplier_note` | text | không | ''::text |
| `subtotal_vnd` | numeric(18,0) | có |  |
| `version` | integer | không | 1 |
| `updated_at` | timestamp with time zone | không | now() |
| `sent_columns` | jsonb | không | '["image","productCode","brand","description","dimensions","unit"]'::jsonb |

### `quote_request_items` (`yeu_cau_bao_gia_dong`)

Dòng hàng của yêu cầu báo giá: bản chụp dòng bóc tách lúc gửi (luôn đủ cột cơ bản, nhà cung cấp chỉ nhận cột trong `quote_requests.sent_columns`; `specs` chỉ có cột thông số đã chọn) + đơn giá, ghi chú của nhà cung cấp. Bảng con, công ty lấy qua `quote_requests`. `line_id` là tham chiếu mềm, không trả cho nhà cung cấp.

- CHECK `ck_quote_request_items_line_id`: `CHECK (is_added = (line_id is null))`
- CHECK `ck_quote_request_items_supplier_quantity`: `CHECK (supplier_quantity is null or (supplier_quantity > 0 and not is_added))`
- CHECK `ck_quote_request_items_specs`: `CHECK (jsonb_typeof(specs) = 'object')`
- CHECK `ck_quote_request_items_unit_price_vnd`: `CHECK (unit_price_vnd >= 0)`
- FK `fk_quote_request_items_quote_request_id`: `FOREIGN KEY (quote_request_id) REFERENCES quote_requests (id) ON DELETE CASCADE`
- PK `pk_quote_request_items`: `PRIMARY KEY (id)`
- INDEX `idx_quote_request_items_quote_request_id_sort_no`: `(quote_request_id, sort_no)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint | không | generated always as identity |
| `quote_request_id` | bigint | không |  |
| `sort_no` | integer | không |  |
| `line_id` | bigint | có |  |
| `category_code` | text | không | ''::text |
| `product_code` | text | không | ''::text |
| `product_name` | text | không | ''::text |
| `brand` | text | không | ''::text |
| `description` | text | không | ''::text |
| `dimensions` | text | không | ''::text |
| `image_url` | text | không | ''::text |
| `unit` | text | không | ''::text |
| `quantity` | numeric | không |  |
| `unit_price_vnd` | numeric(18,0) | có |  |
| `supplier_note` | text | không | ''::text |
| `product_type` | text | không | ''::text |
| `floor` | text | không | ''::text |
| `room` | text | không | ''::text |
| `drawing_code` | text | không | ''::text |
| `specs` | jsonb | không | '{}'::jsonb |
| `sent_price_vnd` | numeric(18,0) | có |  |
| `is_added` | boolean | không | false |
| `supplier_quantity` | numeric | có |  |
| `is_excluded` | boolean | không | false |

### `quotation_lines` (`db_bao_gia`)

Dòng bóc tách / báo giá của dự án. 529 dòng.

- CHECK `ck_quotation_lines_amount`: `CHECK ((amount >= (0)::numeric))`
- CHECK `ck_quotation_lines_amount_formula`: `CHECK ((abs((amount - (quantity * unit_price))) <= GREATEST((1)::numeric, (abs((quantity * unit_price)) * 0.000000001))))`
- CHECK `ck_quotation_lines_customer_discount_pct`: `CHECK (((customer_discount_pct >= (0)::numeric) AND (customer_discount_pct <= (100)::numeric)))`
- CHECK `ck_quotation_lines_dealer_discount_pct`: `CHECK (((dealer_discount_pct >= (0)::numeric) AND (dealer_discount_pct <= (100)::numeric)))`
- CHECK `ck_quotation_lines_dealer_price`: `CHECK ((dealer_price >= (0)::numeric))`
- CHECK `ck_quotation_lines_dealer_price_formula`: `CHECK ((abs((dealer_price - (retail_price * ((1)::numeric - (dealer_discount_pct / 100.0))))) <= GREATEST((1)::numeric, (abs(retail_price) * 0.000000001))))`
- CHECK `ck_quotation_lines_is_manual_entry`: `CHECK ((is_manual_entry = ANY (ARRAY[(0)::bigint, (1)::bigint])))`
- CHECK `ck_quotation_lines_is_saved_to_catalog`: `CHECK ((is_saved_to_catalog = ANY (ARRAY[(0)::bigint, (1)::bigint])))`
- CHECK `ck_quotation_lines_project_code`: `CHECK ((project_code <> ''::text))`
- CHECK `ck_quotation_lines_quantity`: `CHECK ((quantity >= (0)::numeric))`
- CHECK `ck_quotation_lines_retail_price`: `CHECK ((retail_price >= (0)::numeric))`
- CHECK `ck_quotation_lines_selling_price`: `CHECK ((selling_price >= (0)::numeric))`
- CHECK `ck_quotation_lines_supplier_discount_pct`: `CHECK (((supplier_discount_pct >= (0)::numeric) AND (supplier_discount_pct <= (100)::numeric)))`
- CHECK `ck_quotation_lines_unit_price`: `CHECK ((unit_price >= (0)::numeric))`
- CHECK `ck_quotation_lines_unit_price_formula`: `CHECK ((abs((unit_price - (selling_price * ((1)::numeric - (customer_discount_pct / 100.0))))) <= GREATEST((1)::numeric, (abs(selling_price) * 0.000000001))))`
- FK `fk_quotation_lines_project_code`: `FOREIGN KEY (project_code) REFERENCES projects(project_code) ON DELETE CASCADE`
- PK `pk_quotation_lines`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_quotation_lines_project_code_sort_order (project_code, sort_order)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `project_code` | text | có |  |
| `line_no` | text | có |  |
| `zone` | text | có |  |
| `room` | text | có |  |
| `drawing_code` | text | có |  |
| `product_code` | text | có |  |
| `product_name` | text | có |  |
| `brand` | text | có |  |
| `unit` | text | có |  |
| `quantity` | numeric | có | 0 |
| `dealer_price` | numeric | có | 0 |
| `profit_pct` | numeric | có | 0 |
| `selling_price` | numeric | có | 0 |
| `customer_discount_pct` | numeric | có | 0 |
| `unit_price` | numeric | có | 0 |
| `amount` | numeric | có | 0 |
| `markup_pct` | numeric | có | 0 |
| `margin_pct` | numeric | có | 0 |
| `profit_amount` | numeric | có | 0 |
| `status` | text | có |  |
| `note` | text | có |  |
| `sort_order` | numeric | có | 0 |
| `created_at` | timestamp with time zone | có | now() |
| `group_code` | text | có |  |
| `category` | text | có |  |
| `floor` | text | có |  |
| `supplier_name` | text | có |  |
| `description` | text | có |  |
| `size` | text | có |  |
| `image_urls` | text | có |  |
| `retail_price` | numeric | có |  |
| `dealer_discount_pct` | numeric | có |  |
| `is_manual_entry` | bigint | có |  |
| `is_saved_to_catalog` | bigint | có |  |
| `extra` | jsonb | có |  |
| `supplier_discount_pct` | numeric | có |  |

### `cost_estimate_lines` (`khai_toan`)

Dòng tờ bìa / khái toán của dự án. 104 dòng.

- CHECK `ck_cost_estimate_lines_cost`: `CHECK ((cost >= (0)::numeric))`
- CHECK `ck_cost_estimate_lines_project_code`: `CHECK ((project_code <> ''::text))`
- CHECK `ck_cost_estimate_lines_sort_order`: `CHECK ((sort_order >= (0)::numeric))`
- FK `fk_cost_estimate_lines_project_code`: `FOREIGN KEY (project_code) REFERENCES projects(project_code) ON DELETE CASCADE`
- PK `pk_cost_estimate_lines`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_cost_estimate_lines_project_code_sort_order (project_code, sort_order)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `project_code` | text | có |  |
| `item_no` | text | có |  |
| `item_name` | text | có |  |
| `description` | text | có |  |
| `cost` | numeric | có | 0 |
| `sort_order` | numeric | có | 0 |

### `project_data_entries` (`du_an_data`)

Tài liệu JSON theo dự án (phần thô, cấu hình báo giá, lịch sử phiên bản...). 23 dòng.

- CHECK `ck_project_data_entries_project_code`: `CHECK ((project_code <> ''::text))`
- FK `fk_project_data_entries_project_code`: `FOREIGN KEY (project_code) REFERENCES projects(project_code) ON DELETE CASCADE`
- PK `pk_project_data_entries`: `PRIMARY KEY (project_code, data_key)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `project_code` | text | không |  |
| `data_key` | text | không |  |
| `data_value` | jsonb | có |  |
| `updated_at` | timestamp with time zone | không | now() |
| `updated_by` | text | có |  |

### `project_histories` (`du_an_history`)

Lịch sử sửa thông tin dự án (migration 0080): sửa dự án chỉ thêm dòng; xoá dự án thì xoá luôn lịch sử của dự án đó
(`projects` DeleteProject gọi `histDelete`, cùng transaction). `project_code` là tham chiếu mềm (không khoá ngoại tới `projects`). 0 dòng.

- FK `fk_project_histories_changed_by_id`: `FOREIGN KEY (changed_by_id) REFERENCES users(id) ON DELETE SET NULL`
- FK `fk_project_histories_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- PK `pk_project_histories`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_project_histories_changed_by_id (changed_by_id)`
- INDEX `INDEX idx_project_histories_company_id_project_code_changed_at (company_id, project_code, changed_at)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `company_id` | uuid | không |  |
| `project_code` | text | không |  |
| `field` | text | không |  |
| `old_value` | text | có |  |
| `new_value` | text | có |  |
| `changed_by_id` | uuid | có |  |
| `changed_by_name` | text | có |  |
| `changed_at` | timestamp with time zone | không | now() |

### `work_items` (`cong_tac`)

Thư viện công tác của công ty. 217 dòng.

- CHECK `ck_work_items_area`: `CHECK ((area >= (0)::numeric))`
- CHECK `ck_work_items_calculation_mode`: `CHECK ((calculation_mode = ANY (ARRAY['item'::text, 'area'::text, 'area0'::text, 'none'::text])))`
- CHECK `ck_work_items_coefficient`: `CHECK ((coefficient >= (0)::numeric))`
- CHECK `ck_work_items_contractor_discount_pct`: `CHECK (((contractor_discount_pct >= (0)::numeric) AND (contractor_discount_pct <= (100)::numeric)))` (migration 0077)
- CHECK `ck_work_items_contractor_unit_price`: `CHECK ((contractor_unit_price >= (0)::numeric))`
- CHECK `ck_work_items_cost_price`: `CHECK ((cost_price >= (0)::numeric))` (migration 0077)
- CHECK `ck_work_items_customer_discount_pct`: `CHECK (((customer_discount_pct >= (0)::numeric) AND (customer_discount_pct <= (100)::numeric)))` (migration 0077)
- CHECK `ck_work_items_name`: `CHECK ((name <> ''::text))`
- CHECK `ck_work_items_quantity`: `CHECK ((quantity >= (0)::numeric))`
- CHECK `ck_work_items_quotation_type`: `CHECK ((quotation_type = ANY (ARRAY['kt_chitiet'::text, 'kt_sobo'::text, 'dt_nhancong'::text, 'dt_vattu'::text])))`
- CHECK `ck_work_items_sort_order`: `CHECK ((sort_order >= 0))`
- CHECK `ck_work_items_target_markup_pct`: `CHECK ((target_markup_pct >= (0)::numeric))` (migration 0077)
- CHECK `ck_work_items_unit_price`: `CHECK ((unit_price >= (0)::numeric))`
- FK `fk_work_items_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- PK `pk_work_items`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_work_items_company_id_quotation_type_sort_order_created_at (company_id, quotation_type, sort_order, created_at)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | uuid | không | gen_random_uuid() |
| `company_id` | uuid | có |  |
| `quotation_type` | text | không | 'kt_chitiet'::text |
| `calculation_mode` | text | không | 'item'::text |
| `group_code` | text | có |  |
| `category` | text | không | ''::text |
| `name` | text | không | ''::text |
| `unit` | text | có |  |
| `quantity` | numeric | có |  |
| `area` | numeric | có |  |
| `coefficient` | numeric | có |  |
| `contractor_unit_price` | numeric | có |  |
| `unit_price` | numeric | có |  |
| `note` | text | có |  |
| `image_urls` | text | có |  |
| `specifications` | text | có |  |
| `scope` | text | có |  |
| `document_url` | text | có |  |
| `is_approved` | boolean | không | false |
| `approved_by` | text | có |  |
| `approved_at` | timestamp with time zone | có |  |
| `created_by` | text | có |  |
| `created_at` | timestamp with time zone | không | now() |
| `updated_by` | text | có |  |
| `updated_at` | timestamp with time zone | có |  |
| `sort_order` | integer | không | 0 |
| `supplier_name` | text | có |  |
| `is_favorite` | boolean | không | false |
| `takeoff_section` | text | có |  |
| `product_code` | text | có |  |
| `cost_price` | numeric | có |  |
| `contractor_discount_pct` | numeric | có |  |
| `target_markup_pct` | numeric | có |  |
| `customer_discount_pct` | numeric | có |  |

### `work_item_histories` (`cong_tac_history`)

Lịch sử thay đổi công tác (chỉ thêm). 1 dòng.

- FK `fk_work_item_histories_changed_by_id`: `FOREIGN KEY (changed_by_id) REFERENCES users(id) ON DELETE SET NULL`
- FK `fk_work_item_histories_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- PK `pk_work_item_histories`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_work_item_histories_changed_by_id (changed_by_id)`
- INDEX `INDEX idx_work_item_histories_company_id (company_id)`
- INDEX `INDEX idx_work_item_histories_work_item_id_changed_at (work_item_id, changed_at)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `work_item_id` | uuid | không |  |
| `field` | text | có |  |
| `old_value` | text | có |  |
| `new_value` | text | có |  |
| `changed_by_id` | uuid | có |  |
| `changed_by_name` | text | có |  |
| `changed_at` | timestamp with time zone | có | now() |
| `company_id` | uuid | có |  |

### `purchase_orders` (`don_mua_hang`)

Đơn mua hàng. 65 dòng.

- CHECK `ck_purchase_orders_order_code`: `CHECK ((order_code <> ''::text))`
- CHECK `ck_purchase_orders_product_count`: `CHECK ((product_count >= 0))`
- CHECK `ck_purchase_orders_status`: `CHECK ((status = ANY (ARRAY['Chờ duyệt'::text, 'Đã duyệt'::text, 'Từ chối'::text, 'Đã đặt hàng'::text, 'Đã nhận hàng'::text, 'Đã gửi'::text])))`
- CHECK `ck_purchase_orders_subtotal_before_vat`: `CHECK ((subtotal_before_vat >= (0)::numeric))`
- CHECK `ck_purchase_orders_total_amount`: `CHECK ((total_amount >= (0)::numeric))`
- CHECK `ck_purchase_orders_total_formula`: `CHECK ((abs((total_amount - (subtotal_before_vat + vat_amount))) <= GREATEST((1)::numeric, (abs(total_amount) * 0.000000001))))`
- CHECK `ck_purchase_orders_vat_amount`: `CHECK ((vat_amount >= (0)::numeric))`
- CHECK `ck_purchase_orders_vat_pct`: `CHECK (((vat_pct >= (0)::numeric) AND (vat_pct <= (100)::numeric)))`
- FK `fk_purchase_orders_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- FK `fk_purchase_orders_requester_id`: `FOREIGN KEY (requester_id) REFERENCES users(id) ON DELETE SET NULL`
- PK `pk_purchase_orders`: `PRIMARY KEY (id)`
- UNIQUE `uq_purchase_orders_order_code`: `UNIQUE (order_code)`
- INDEX `INDEX idx_purchase_orders_company_id_sent_at (company_id, sent_at)`
- INDEX `INDEX idx_purchase_orders_project_code (project_code)`
- INDEX `INDEX idx_purchase_orders_requester_id (requester_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `order_code` | text | có |  |
| `project_code` | text | có |  |
| `project_name` | text | có |  |
| `category` | text | có |  |
| `supplier_name` | text | có |  |
| `product_count` | integer | có | 0 |
| `subtotal_before_vat` | numeric | có | 0 |
| `vat_pct` | numeric | có | 0 |
| `vat_amount` | numeric | có | 0 |
| `total_amount` | numeric | có | 0 |
| `status` | text | có | 'Đã gửi'::text |
| `send_channel` | text | có | 'Lark'::text |
| `send_result` | text | có |  |
| `sender_name` | text | có |  |
| `department` | text | có |  |
| `note` | text | có |  |
| `sent_at` | timestamp with time zone | có | now() |
| `requester_id` | uuid | có |  |
| `company_id` | uuid | có |  |
| `resolver_name` | text | có |  |
| `resolved_at` | timestamp with time zone | có |  |

### `purchase_order_items` (`chi_tiet_mua_hang`)

Dòng hàng của đơn mua (bản chụp). 160 dòng.

- CHECK `ck_purchase_order_items_amount`: `CHECK ((amount >= (0)::numeric))`
- CHECK `ck_purchase_order_items_amount_formula`: `CHECK ((abs((amount - (quantity * unit_price))) <= GREATEST((1)::numeric, (abs((quantity * unit_price)) * 0.000000001))))`
- CHECK `ck_purchase_order_items_quantity`: `CHECK ((quantity >= (0)::numeric))`
- CHECK `ck_purchase_order_items_sort_order`: `CHECK ((sort_order >= 0))`
- CHECK `ck_purchase_order_items_unit_price`: `CHECK ((unit_price >= (0)::numeric))`
- FK `fk_purchase_order_items_order_code`: `FOREIGN KEY (order_code) REFERENCES purchase_orders(order_code) ON DELETE CASCADE`
- PK `pk_purchase_order_items`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_purchase_order_items_order_code_sort_order (order_code, sort_order)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `order_code` | text | có |  |
| `product_code` | text | có |  |
| `product_name` | text | có |  |
| `brand` | text | có |  |
| `room` | text | có |  |
| `unit` | text | có |  |
| `quantity` | numeric | có | 0 |
| `unit_price` | numeric | có | 0 |
| `amount` | numeric | có | 0 |
| `image_urls` | text | có |  |
| `sort_order` | integer | có | 0 |

### `purchase_proposals` (`de_xuat`)

Phiếu đề xuất (ck / tt). 2 dòng.

- CHECK `ck_purchase_proposals_discount_amount`: `CHECK ((discount_amount >= (0)::numeric))`
- CHECK `ck_purchase_proposals_line_count`: `CHECK ((line_count >= 0))`
- CHECK `ck_purchase_proposals_original_total`: `CHECK ((original_total >= (0)::numeric))`
- CHECK `ck_purchase_proposals_proposal_code`: `CHECK ((proposal_code <> ''::text))`
- CHECK `ck_purchase_proposals_proposal_type`: `CHECK ((proposal_type = ANY (ARRAY['ck'::text, 'tt'::text])))`
- CHECK `ck_purchase_proposals_proposed_total`: `CHECK ((proposed_total >= (0)::numeric))`
- CHECK `ck_purchase_proposals_status`: `CHECK ((status = ANY (ARRAY['Chờ duyệt'::text, 'Đã duyệt'::text, 'Từ chối'::text])))`
- CHECK `ck_purchase_proposals_total_amount`: `CHECK ((total_amount >= (0)::numeric))`
- CHECK `ck_purchase_proposals_vat_amount`: `CHECK ((vat_amount >= (0)::numeric))`
- CHECK `ck_purchase_proposals_vat_pct`: `CHECK (((vat_pct >= (0)::numeric) AND (vat_pct <= (100)::numeric)))`
- FK `fk_purchase_proposals_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- FK `fk_purchase_proposals_requester_id`: `FOREIGN KEY (requester_id) REFERENCES users(id) ON DELETE SET NULL`
- PK `pk_purchase_proposals`: `PRIMARY KEY (id)`
- UNIQUE `uq_purchase_proposals_proposal_code`: `UNIQUE (proposal_code)`
- INDEX `INDEX idx_purchase_proposals_company_id_sent_at (company_id, sent_at)`
- INDEX `INDEX idx_purchase_proposals_project_code (project_code)`
- INDEX `INDEX idx_purchase_proposals_requester_id (requester_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `proposal_code` | text | không |  |
| `proposal_type` | text | không | 'ck'::text |
| `project_code` | text | có |  |
| `project_name` | text | có |  |
| `category` | text | có |  |
| `supplier_name` | text | có |  |
| `line_count` | integer | có | 0 |
| `original_total` | numeric | có | 0 |
| `proposed_total` | numeric | có | 0 |
| `discount_amount` | numeric | có | 0 |
| `vat_pct` | numeric | có | 0 |
| `vat_amount` | numeric | có | 0 |
| `total_amount` | numeric | có | 0 |
| `status` | text | có | 'Chờ duyệt'::text |
| `sender_name` | text | có |  |
| `department` | text | có |  |
| `note` | text | có |  |
| `resolver_name` | text | có |  |
| `resolved_at` | timestamp with time zone | có |  |
| `requester_id` | uuid | có |  |
| `company_id` | uuid | có |  |
| `sent_at` | timestamp with time zone | có | now() |

### `proposal_discount_items` (`chi_tiet_de_xuat_ck`)

Dòng sản phẩm của phiếu xin chiết khấu (ck). 0 dòng.

- CHECK `ck_proposal_discount_items_amount`: `CHECK ((amount >= (0)::numeric))`
- CHECK `ck_proposal_discount_items_original_unit_price`: `CHECK ((original_unit_price >= (0)::numeric))`
- CHECK `ck_proposal_discount_items_quantity`: `CHECK ((quantity >= (0)::numeric))`
- CHECK `ck_proposal_discount_items_sort_order`: `CHECK ((sort_order >= 0))`
- CHECK `ck_proposal_discount_items_unit_price`: `CHECK ((unit_price >= (0)::numeric))`
- FK `fk_proposal_discount_items_proposal_code`: `FOREIGN KEY (proposal_code) REFERENCES purchase_proposals(proposal_code) ON DELETE CASCADE`
- PK `pk_proposal_discount_items`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_proposal_discount_items_proposal_code_sort_order (proposal_code, sort_order)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `proposal_code` | text | không |  |
| `sort_order` | integer | có | 0 |
| `product_code` | text | có |  |
| `product_name` | text | có |  |
| `brand` | text | có |  |
| `room` | text | có |  |
| `unit` | text | có |  |
| `quantity` | numeric | có | 0 |
| `original_unit_price` | numeric | có | 0 |
| `rate_pct` | numeric | có | 0 |
| `unit_price` | numeric | có | 0 |
| `amount` | numeric | có | 0 |
| `image_urls` | text | có |  |

### `proposal_payment_installments` (`chi_tiet_de_xuat_tt`)

Đợt thanh toán của phiếu đề xuất thanh toán (tt). 0 dòng.

- CHECK `ck_proposal_payment_installments_amount`: `CHECK ((amount >= (0)::numeric))`
- CHECK `ck_proposal_payment_installments_sort_order`: `CHECK ((sort_order >= 0))`
- FK `fk_proposal_payment_installments_proposal_code`: `FOREIGN KEY (proposal_code) REFERENCES purchase_proposals(proposal_code) ON DELETE CASCADE`
- PK `pk_proposal_payment_installments`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_proposal_payment_installments_proposal_code_sort_order (proposal_code, sort_order)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `proposal_code` | text | không |  |
| `sort_order` | integer | có | 0 |
| `label` | text | có |  |
| `rate_pct` | numeric | có | 0 |
| `amount` | numeric | có | 0 |
| `due_date` | date | có |  |
| `note` | text | có |  |

### `chat_users` (`chat_nguoi_dung`)

Tài khoản chat, danh tính = số điện thoại E.164 HOẶC email chữ thường (migration 0018, email từ 0019; không phải `users` của QS,
không theo công ty). Tài khoản tạo bằng email không có số và ngược lại. 0 dòng.

- CHECK `ck_chat_users_display_name`: `CHECK (((btrim(display_name) <> ''::text) AND (char_length(display_name) <= 100)))`
- CHECK `ck_chat_users_email`: `CHECK (((email IS NULL) OR ((email = lower(email)) AND (char_length(email) <= 254) AND (email ~ '^[^[:space:]@]+@[^[:space:]@]+\.[^[:space:]@]+$'::text))))`
- CHECK `ck_chat_users_phone`: `CHECK ((phone ~ '^\+[1-9][0-9]{7,14}$'::text))`
- CHECK `ck_chat_users_phone_email`: `CHECK (((phone IS NOT NULL) OR (email IS NOT NULL)))`
- PK `pk_chat_users`: `PRIMARY KEY (id)`
- UNIQUE `uq_chat_users_email`: `UNIQUE (email)`
- UNIQUE `uq_chat_users_phone`: `UNIQUE (phone)`
- INDEX `INDEX idx_chat_users_phone_hash (phone_hash)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `phone` | text | có |  |
| `phone_hash` | text (generated stored) | có | `encode(sha256((phone)::bytea), 'hex'::text)` |
| `display_name` | text | không |  |
| `show_read_receipts` | boolean | không | true |
| `last_seen_at` | timestamp with time zone | có |  |
| `created_at` | timestamp with time zone | không | now() |
| `updated_at` | timestamp with time zone | không | now() |
| `email` | text | có |  |

### `chat_devices` (`chat_thiet_bi`)

Thiết bị đã đăng nhập chat (1 dòng / lần xác thực OTP) + push token; xoá dòng = đăng xuất. 0 dòng.

- CHECK `ck_chat_devices_device_name`: `CHECK ((char_length(device_name) <= 200))`
- CHECK `ck_chat_devices_platform`: `CHECK ((platform = ANY (ARRAY['ios'::text, 'android'::text, 'web'::text, 'desktop'::text])))`
- CHECK `ck_chat_devices_push_kind`: `CHECK ((push_kind = ANY (ARRAY['webpush'::text, 'fcm'::text, 'apns'::text])))`
- CHECK `ck_chat_devices_push_token`: `CHECK (((push_kind IS NULL) = (push_token IS NULL)))`
- FK `fk_chat_devices_user_id`: `FOREIGN KEY (user_id) REFERENCES chat_users(id) ON DELETE CASCADE`
- PK `pk_chat_devices`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_chat_devices_push_token (push_token) WHERE (push_token IS NOT NULL)`
- INDEX `INDEX idx_chat_devices_user_id (user_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `user_id` | bigint | không |  |
| `platform` | text | không |  |
| `device_name` | text | không | ''::text |
| `push_kind` | text | có |  |
| `push_token` | text | có |  |
| `last_seen_at` | timestamp with time zone | có |  |
| `created_at` | timestamp with time zone | không | now() |

### `chat_refresh_tokens` (`chat_refresh_token`)

Refresh token của thiết bị chat (lưu sha256 hex, xoay vòng; dùng lại token đã xoay = thu hồi thiết bị). 0 dòng.

- CHECK `ck_chat_refresh_tokens_token_hash`: `CHECK ((token_hash ~ '^[0-9a-f]{64}$'::text))`
- FK `fk_chat_refresh_tokens_device_id`: `FOREIGN KEY (device_id) REFERENCES chat_devices(id) ON DELETE CASCADE`
- PK `pk_chat_refresh_tokens`: `PRIMARY KEY (id)`
- UNIQUE `uq_chat_refresh_tokens_token_hash`: `UNIQUE (token_hash)`
- INDEX `INDEX idx_chat_refresh_tokens_device_id (device_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `device_id` | bigint | không |  |
| `token_hash` | text | không |  |
| `expires_at` | timestamp with time zone | không |  |
| `used_at` | timestamp with time zone | có |  |
| `created_at` | timestamp with time zone | không | now() |

### `chat_otp_codes` (`chat_otp`)

Mã OTP đăng nhập chat gửi qua SMS (`phone`) hoặc email (`email`), đúng MỘT trong hai (lưu HMAC) + nguồn đếm giới hạn gửi theo số / email / IP;
`phone` / `email` là tham chiếu mềm (chưa chắc có tài khoản). 0 dòng.

- CHECK `ck_chat_otp_codes_attempts`: `CHECK ((attempts >= 0))`
- CHECK `ck_chat_otp_codes_email`: `CHECK (((email IS NULL) OR ((email = lower(email)) AND (char_length(email) <= 254))))`
- CHECK `ck_chat_otp_codes_phone`: `CHECK ((phone ~ '^\+[1-9][0-9]{7,14}$'::text))`
- CHECK `ck_chat_otp_codes_phone_email`: `CHECK (((phone IS NULL) <> (email IS NULL)))`
- PK `pk_chat_otp_codes`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_chat_otp_codes_email_created_at (email, created_at DESC) WHERE (email IS NOT NULL)`
- INDEX `INDEX idx_chat_otp_codes_phone_created_at (phone, created_at DESC)`
- INDEX `INDEX idx_chat_otp_codes_request_ip_created_at (request_ip, created_at DESC)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `phone` | text | có |  |
| `code_hash` | text | không |  |
| `request_ip` | text | không | ''::text |
| `attempts` | integer | không | 0 |
| `expires_at` | timestamp with time zone | không |  |
| `consumed_at` | timestamp with time zone | có |  |
| `locked_until` | timestamp with time zone | có |  |
| `created_at` | timestamp with time zone | không | now() |
| `email` | text | có |  |

### `chat_friendships` (`chat_ban_be`)

Quan hệ có hướng user -> friend: `pending` (lời mời), `accepted` (bạn bè, cả hai chiều), `blocked` (chặn). 0 dòng.

- CHECK `ck_chat_friendships_friend_id`: `CHECK ((user_id <> friend_id))`
- CHECK `ck_chat_friendships_status`: `CHECK ((status = ANY (ARRAY['pending'::text, 'accepted'::text, 'blocked'::text])))`
- FK `fk_chat_friendships_friend_id`: `FOREIGN KEY (friend_id) REFERENCES chat_users(id) ON DELETE CASCADE`
- FK `fk_chat_friendships_user_id`: `FOREIGN KEY (user_id) REFERENCES chat_users(id) ON DELETE CASCADE`
- PK `pk_chat_friendships`: `PRIMARY KEY (user_id, friend_id)`
- INDEX `INDEX idx_chat_friendships_friend_id_status (friend_id, status)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `user_id` | bigint | không |  |
| `friend_id` | bigint | không |  |
| `status` | text | không |  |
| `created_at` | timestamp with time zone | không | now() |
| `updated_at` | timestamp with time zone | không | now() |

### `chat_conversations` (`chat_hoi_thoai`)

Hội thoại 1-1 (`direct`) / nhóm (`group`); `last_seq` cấp `seq` cho tin mới bằng `UPDATE ... RETURNING` trong transaction gửi. 0 dòng.

- CHECK `ck_chat_conversations_conversation_type`: `CHECK ((conversation_type = ANY (ARRAY['direct'::text, 'group'::text])))`
- CHECK `ck_chat_conversations_last_seq`: `CHECK ((last_seq >= 0))`
- CHECK `ck_chat_conversations_name`: `CHECK ((((conversation_type = 'group'::text) = (name IS NOT NULL)) AND ((name IS NULL) OR ((btrim(name) <> ''::text) AND (char_length(name) <= 100)))))`
- FK `fk_chat_conversations_created_by`: `FOREIGN KEY (created_by) REFERENCES chat_users(id) ON DELETE RESTRICT`
- PK `pk_chat_conversations`: `PRIMARY KEY (id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `conversation_type` | text | không |  |
| `name` | text | có |  |
| `last_seq` | bigint | không | 0 |
| `last_message_at` | timestamp with time zone | có |  |
| `created_by` | bigint | không |  |
| `created_at` | timestamp with time zone | không | now() |
| `updated_at` | timestamp with time zone | không | now() |

### `chat_conversation_members` (`chat_thanh_vien`)

Thành viên hội thoại + con trỏ `last_delivered_seq` / `last_read_seq`; dòng giữ lại khi rời nhóm (`left_at`). 0 dòng.

- CHECK `ck_chat_conversation_members_last_delivered_seq`: `CHECK ((last_delivered_seq >= 0))`
- CHECK `ck_chat_conversation_members_last_read_seq`: `CHECK ((last_read_seq >= 0))`
- CHECK `ck_chat_conversation_members_member_role`: `CHECK ((member_role = ANY (ARRAY['owner'::text, 'admin'::text, 'member'::text])))`
- FK `fk_chat_conversation_members_conversation_id`: `FOREIGN KEY (conversation_id) REFERENCES chat_conversations(id) ON DELETE CASCADE`
- FK `fk_chat_conversation_members_user_id`: `FOREIGN KEY (user_id) REFERENCES chat_users(id) ON DELETE CASCADE`
- PK `pk_chat_conversation_members`: `PRIMARY KEY (conversation_id, user_id)`
- INDEX `INDEX idx_chat_conversation_members_user_id (user_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `conversation_id` | bigint | không |  |
| `user_id` | bigint | không |  |
| `member_role` | text | không | 'member'::text |
| `last_read_seq` | bigint | không | 0 |
| `last_delivered_seq` | bigint | không | 0 |
| `muted_until` | timestamp with time zone | có |  |
| `left_at` | timestamp with time zone | có |  |
| `joined_at` | timestamp with time zone | không | now() |
| `updated_at` | timestamp with time zone | không | now() |

### `chat_direct_pairs` (`chat_cap_1_1`)

Tối đa 1 hội thoại 1-1 cho mỗi cặp tài khoản (khoá chính trên id nhỏ, id lớn). 0 dòng.

- CHECK `ck_chat_direct_pairs_user_high`: `CHECK ((user_low < user_high))`
- FK `fk_chat_direct_pairs_conversation_id`: `FOREIGN KEY (conversation_id) REFERENCES chat_conversations(id) ON DELETE CASCADE`
- FK `fk_chat_direct_pairs_user_high`: `FOREIGN KEY (user_high) REFERENCES chat_users(id) ON DELETE CASCADE`
- FK `fk_chat_direct_pairs_user_low`: `FOREIGN KEY (user_low) REFERENCES chat_users(id) ON DELETE CASCADE`
- PK `pk_chat_direct_pairs`: `PRIMARY KEY (user_low, user_high)`
- UNIQUE `uq_chat_direct_pairs_conversation_id`: `UNIQUE (conversation_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `user_low` | bigint | không |  |
| `user_high` | bigint | không |  |
| `conversation_id` | bigint | không |  |

### `chat_messages` (`chat_tin_nhan`)

Tin nhắn văn bản / hệ thống / ảnh / video / tệp / thoại (media từ 0020); `(conversation_id, seq)` là thứ tự đọc, `(conversation_id, sender_id, client_msg_id)` chống gửi trùng. 0 dòng.
Index một phần `idx_chat_messages_media_id (media_id) where media_id is not null` (quyền tải tệp, janitor).

- CHECK `ck_chat_messages_client_msg_id`: `CHECK (((message_type = 'system'::text) = (client_msg_id IS NULL)))`
- CHECK `ck_chat_messages_content`: `CHECK (((char_length(content) <= 4000) AND CASE WHEN (message_type = ANY (ARRAY['text'::text, 'system'::text])) THEN (btrim(content) <> ''::text) WHEN (message_type = 'voice'::text) THEN (content = ''::text) ELSE true END))`
- CHECK `ck_chat_messages_file_name`: `CHECK (((file_name IS NULL) OR ((message_type = 'file'::text) AND ((char_length(file_name) >= 1) AND (char_length(file_name) <= 255)) AND (file_name !~ '[/\\[:cntrl:]]'::text))))`
- CHECK `ck_chat_messages_media_id`: `CHECK (((message_type = ANY (ARRAY['image'::text, 'video'::text, 'file'::text, 'voice'::text])) = (media_id IS NOT NULL)))`
- CHECK `ck_chat_messages_message_type`: `CHECK ((message_type = ANY (ARRAY['text'::text, 'system'::text, 'image'::text, 'video'::text, 'file'::text, 'voice'::text])))`
- CHECK `ck_chat_messages_seq`: `CHECK ((seq > 0))`
- FK `fk_chat_messages_conversation_id`: `FOREIGN KEY (conversation_id) REFERENCES chat_conversations(id) ON DELETE CASCADE`
- FK `fk_chat_messages_media_id`: `FOREIGN KEY (media_id) REFERENCES chat_media(id) ON DELETE RESTRICT`
- FK `fk_chat_messages_sender_id`: `FOREIGN KEY (sender_id) REFERENCES chat_users(id) ON DELETE RESTRICT`
- PK `pk_chat_messages`: `PRIMARY KEY (id)`
- UNIQUE `uq_chat_messages_conversation_id_sender_id_client_msg_id`: `UNIQUE (conversation_id, sender_id, client_msg_id)`
- UNIQUE `uq_chat_messages_conversation_id_seq`: `UNIQUE (conversation_id, seq)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `conversation_id` | bigint | không |  |
| `seq` | bigint | không |  |
| `client_msg_id` | uuid | có |  |
| `sender_id` | bigint | không |  |
| `message_type` | text | không |  |
| `content` | text | không |  |
| `created_at` | timestamp with time zone | không | now() |
| `media_id` | bigint | có |  |
| `file_name` | text | có |  |

### `chat_media` (`chat_tep`)

Tệp đính kèm chat (ảnh / video / tệp / thoại) trên MinIO, byte không qua API (migration 0020). Một dòng mỗi `(uploader_id, sha256, media_type)`. 0 dòng.
Index `idx_chat_media_uploader_id_created_at (uploader_id, created_at)` (hạn mức 24 giờ), `idx_chat_media_status_updated_at (status, updated_at)` (janitor).

- CHECK `ck_chat_media_blurhash`: `CHECK (((blurhash IS NULL) OR ((media_type = ANY (ARRAY['image'::text, 'video'::text])) AND ((char_length(blurhash) >= 6) AND (char_length(blurhash) <= 100)))))`
- CHECK `ck_chat_media_duration_ms`: `CHECK (((duration_ms IS NULL) OR ((duration_ms >= 1) AND (duration_ms <= 86400000))))`
- CHECK `ck_chat_media_file_name`: `CHECK (((file_name IS NULL) OR (((char_length(file_name) >= 1) AND (char_length(file_name) <= 255)) AND (file_name !~ '[/\\[:cntrl:]]'::text))))`
- CHECK `ck_chat_media_media_type`: `CHECK ((media_type = ANY (ARRAY['image'::text, 'video'::text, 'file'::text, 'voice'::text])))`
- CHECK `ck_chat_media_mime_type`: `CHECK (((char_length(mime_type) <= 100) AND (mime_type ~ '^[a-z0-9.+-]+/[a-z0-9.+-]+$'::text) AND ((media_type = 'file'::text) OR ((media_type = 'image'::text) AND (mime_type ~~ 'image/%'::text)) OR ((media_type = 'video'::text) AND (mime_type ~~ 'video/%'::text)) OR ((media_type = 'voice'::text) AND (mime_type ~~ 'audio/%'::text)))))`
- CHECK `ck_chat_media_object_key`: `CHECK ((object_key ~~ 'chat/m/%'::text))`
- CHECK `ck_chat_media_sha256`: `CHECK ((sha256 ~ '^[0-9a-f]{64}$'::text))`
- CHECK `ck_chat_media_size_bytes`: `CHECK (((size_bytes > 0) AND (size_bytes <= 209715200)))`
- CHECK `ck_chat_media_status`: `CHECK ((status = ANY (ARRAY['pending'::text, 'processing'::text, 'ready'::text, 'failed'::text, 'blocked'::text])))`
- CHECK `ck_chat_media_thumb_key`: `CHECK (((thumb_key IS NULL) OR (media_type = ANY (ARRAY['image'::text, 'video'::text]))))`
- CHECK `ck_chat_media_voice`: `CHECK (((media_type <> 'voice'::text) OR ((duration_ms IS NOT NULL) AND (waveform IS NOT NULL))))`
- CHECK `ck_chat_media_waveform`: `CHECK (((waveform IS NULL) OR ((media_type = 'voice'::text) AND ((cardinality(waveform) >= 1) AND (cardinality(waveform) <= 128)) AND (array_position(waveform, NULL::smallint) IS NULL) AND (0 <= ALL (waveform)) AND (255 >= ALL (waveform)))))`
- CHECK `ck_chat_media_width_height`: `CHECK ((((width IS NULL) = (height IS NULL)) AND ((width IS NULL) OR (((width >= 1) AND (width <= 100000)) AND ((height >= 1) AND (height <= 100000))))))`
- FK `fk_chat_media_uploader_id`: `FOREIGN KEY (uploader_id) REFERENCES chat_users(id) ON DELETE RESTRICT`
- PK `pk_chat_media`: `PRIMARY KEY (id)`
- UNIQUE `uq_chat_media_object_key`: `UNIQUE (object_key)`
- UNIQUE `uq_chat_media_uploader_id_sha256_media_type`: `UNIQUE (uploader_id, sha256, media_type)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `uploader_id` | bigint | không |  |
| `media_type` | text | không |  |
| `mime_type` | text | không |  |
| `size_bytes` | bigint | không |  |
| `sha256` | text | không |  |
| `file_name` | text | có |  |
| `object_key` | text | không |  |
| `thumb_key` | text | có |  |
| `status` | text | không | 'pending'::text |
| `width` | integer | có |  |
| `height` | integer | có |  |
| `duration_ms` | integer | có |  |
| `waveform` | smallint[] | có |  |
| `blurhash` | text | có |  |
| `created_at` | timestamp with time zone | không | now() |
| `updated_at` | timestamp with time zone | không | now() |

### `calendar_events` (`lich_su_kien`)

Sự kiện của trang Lịch (migration 0081, module `calendar`). Chỉ người tạo sửa / xoá; `updated_at` là phiên bản so khi sửa (lệch -> 409).
Sự kiện lặp lại lưu 1 dòng (ngày của lần đầu), máy chủ trải ra từng lần khi đọc. 0 dòng.

- CHECK `ck_calendar_events_title`: `CHECK (((title <> ''::text) AND (char_length(title) <= 300)))`
- CHECK `ck_calendar_events_description`: `CHECK ((char_length(description) <= 5000))`
- CHECK `ck_calendar_events_start_time`: `CHECK (((start_time = ''::text) OR (start_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'::text)))`
- CHECK `ck_calendar_events_end_time`: `CHECK (((end_time = ''::text) OR (end_time = '24:00'::text) OR (end_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'::text)))`
- CHECK `ck_calendar_events_start_time_end_time`: `CHECK (((start_time = ''::text) OR (end_time = ''::text) OR (end_time > start_time)))`
- CHECK `ck_calendar_events_color`: `CHECK (((color = ''::text) OR (color ~ '^#[0-9A-Fa-f]{6}$'::text)))`
- CHECK `ck_calendar_events_calendar_key`: `CHECK ((calendar_key = ANY (ARRAY['me'::text, 'qs'::text, 'finance'::text, 'project'::text, 'hr'::text])))`
- CHECK `ck_calendar_events_recurrence`: `CHECK ((recurrence = ANY (ARRAY['none'::text, 'daily'::text, 'weekly'::text, 'monthly'::text])))`
- CHECK `ck_calendar_events_meeting_provider`: `CHECK ((meeting_provider = ANY (ARRAY['none'::text, 'google'::text, 'lark'::text])))`
- CHECK `ck_calendar_events_room`: `CHECK ((char_length(room) <= 200))`
- CHECK `ck_calendar_events_guest_permission`: `CHECK ((guest_permission = ANY (ARRAY['invite'::text, 'see_guests'::text, 'view_only'::text])))`
- CHECK `ck_calendar_events_attachments`: `CHECK ((jsonb_typeof(attachments) = 'array'::text))`
- FK `fk_calendar_events_company_id`: `FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`
- FK `fk_calendar_events_created_by`: `FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL`
- PK `pk_calendar_events`: `PRIMARY KEY (id)`
- INDEX `INDEX idx_calendar_events_company_id_event_date (company_id, event_date)`
- INDEX `INDEX idx_calendar_events_created_by (created_by)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `company_id` | uuid | không |  |
| `title` | text | không |  |
| `description` | text | không | ''::text |
| `event_date` | date | không |  |
| `start_time` | text | không | ''::text |
| `end_time` | text | không | ''::text |
| `is_all_day` | boolean | không | false |
| `color` | text | không | ''::text |
| `calendar_key` | text | không | 'me'::text |
| `recurrence` | text | không | 'none'::text |
| `meeting_provider` | text | không | 'none'::text |
| `meeting_url` | text | không | ''::text |
| `room` | text | không | ''::text |
| `guest_permission` | text | không | 'invite'::text |
| `created_by` | uuid | có |  |
| `created_by_name` | text | không | ''::text |
| `created_at` | timestamp with time zone | không | now() |
| `updated_at` | timestamp with time zone | không | now() |
| `attachments` | jsonb | không | '[]'::jsonb |

### `calendar_event_guests` (`lich_khach_moi`)

Khách mời của sự kiện (migration 0081). Bảng con không có `company_id`: công ty = công ty của sự kiện cha (`tenant` trong `db-map.json`).
`user_id` NULL = khách bên ngoài (chỉ tên + email). 0 dòng.

- CHECK `ck_calendar_event_guests_guest_name`: `CHECK ((guest_name <> ''::text))`
- CHECK `ck_calendar_event_guests_response`: `CHECK ((response = ANY (ARRAY['pending'::text, 'yes'::text, 'no'::text, 'maybe'::text])))`
- FK `fk_calendar_event_guests_event_id`: `FOREIGN KEY (event_id) REFERENCES calendar_events(id) ON DELETE CASCADE`
- FK `fk_calendar_event_guests_user_id`: `FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE`
- PK `pk_calendar_event_guests`: `PRIMARY KEY (id)`
- UNIQUE `uq_calendar_event_guests_event_id_user_id`: `UNIQUE (event_id, user_id)`
- INDEX `INDEX idx_calendar_event_guests_user_id (user_id)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `id` | bigint identity | không |  |
| `event_id` | bigint | không |  |
| `user_id` | uuid | có |  |
| `guest_name` | text | không |  |
| `guest_email` | text | không | ''::text |
| `is_external` | boolean | không | false |
| `response` | text | không | 'pending'::text |
| `created_at` | timestamp with time zone | không | now() |

### `schema_migrations`

Sổ ghi migration đã chạy. 8 dòng trên `qspro_en2` (0001-0008, số đếm như bảng tổng ở đầu file); sau migration 0011 là 11 dòng (0001-0011).

- PK `schema_migrations_pkey`: `PRIMARY KEY (version)`

| Cột | Kiểu | NULL | Mặc định |
|---|---|---|---|
| `version` | text | không |  |
| `name` | text | không |  |
| `checksum` | text | không |  |
| `applied_at` | timestamp with time zone | không | now() |

