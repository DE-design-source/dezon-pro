-- Nhà cung cấp ghi trên sản phẩm của công ty chính (Dezon) được CHỈ ĐỊNH cho công ty nhận là nhà cung cấp (N62): tài khoản nhà cung cấp
-- thấy ngay sản phẩm ghi các tên này (đủ giá, chỉ xem, không sao chép) dù trần chia sẻ của loại công ty đang ẩn.
-- Theo TÊN NHÀ CUNG CẤP, không theo thương hiệu: nhiều nhà cung cấp bán chung một thương hiệu, hàng của nhà cung cấp khác vẫn theo cấu
-- hình của dòng và trần như trước. Mặc định rỗng = chưa chỉ định gì, không đổi kết quả đang có.
-- Dòng chỉ tạo để giữ own_suppliers (công ty chưa có cấu hình riêng) để project_parts = '{}': server coi như chưa có dòng, tức đúng
-- trần của loại công ty; dòng do quản trị hệ thống đặt luôn có đủ các phần trong project_parts.
-- Code: cột nha_cung_cap_rieng của bảng chia_se_dezon (db-map.json); module backend/internal/modules/access (dezon_share_own.go, khoá
--   "ownSuppliers" của GET /api/v1/companies/:id/dezon-share), companies (tài khoản nhà cung cấp, contracts.SupplierAssigner).
-- Kiểm tra trước: bảng dezon_shares có (0095), cột own_suppliers chưa có.
-- Xác minh sau: cột own_suppliers có, not null.
-- Quay lui: alter table dezon_shares drop column own_suppliers (mất danh sách chỉ định); server mới vẫn đọc được database chưa có cột
--   (coi như chưa chỉ định), lưu chỉ định thì báo lỗi thiếu migration.

do $$ begin
  if to_regclass('public.dezon_shares') is null then
    raise exception '0102: thiếu bảng dezon_shares (chạy 0095 trước)';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'dezon_shares' and column_name = 'own_suppliers') then
    raise exception '0102: cột dezon_shares.own_suppliers đã có';
  end if;
end $$;

alter table dezon_shares
  add column own_suppliers text[] not null default '{}'::text[];

comment on column dezon_shares.own_suppliers is 'Supplier names (products.supplier_name of the main company catalog) designated as the recipient supplier itself: products of these suppliers are always visible with prices in every place (read only, nothing copied), bypassing the company type ceiling. Same-brand products of other suppliers are not affected. Names matched ignoring case and extra spaces. A row holding only own_suppliers has project_parts = {} and counts as not configured.';

-- Xác minh sau
do $$ begin
  if not exists (select 1 from information_schema.columns
                  where table_schema = 'public' and table_name = 'dezon_shares' and column_name = 'own_suppliers'
                    and is_nullable = 'NO') then
    raise exception '0102: thiếu cột dezon_shares.own_suppliers';
  end if;
end $$;
