-- Nơi hiện sản phẩm kho chung Dezon (dòng kho sản phẩm chung của công ty chính) cho từng công ty nhận: quản trị hệ thống chọn
-- riêng từng chỗ: "sanpham" = tab Danh sách sản phẩm, "boc" = khung danh mục sản phẩm của Bóc tách. Sản phẩm của chính công ty
-- nhận luôn hiện ở cả hai chỗ. Tắt cả hai = máy chủ coi mọi dòng kho chung như mức thương hiệu 'hidden' (không gửi về);
-- tắt một chỗ = máy chủ vẫn gửi, giao diện bỏ dòng kho chung ở chỗ đó. Công tắc companies.has_dezon_catalog_access giữ nguyên
-- (tắt thì không thấy kho chung ở mọi nơi).
-- Code: cột noi_sp của bảng chia_se_dezon (db-map.json); module backend/internal/modules/access (dezon_share.go, khoá "spNoi"
--   của GET / PUT /api/v1/companies/:id/dezon-share, GET /api/v1/dezon-share/mine), backend/internal/modules/materials (dezon_share.go).
-- Kiểm tra trước: bảng dezon_shares có (0095), cột catalog_places chưa có.
-- Xác minh sau: cột catalog_places có, not null, và ràng buộc ck_dezon_shares_catalog_places có.
-- Quay lui: alter table dezon_shares drop constraint ck_dezon_shares_catalog_places, drop column catalog_places; rồi chạy bản
--   server trước migration này (sản phẩm kho chung lại hiện ở mọi chỗ như trước; server mới vẫn đọc được database chưa có cột,
--   coi như cả hai chỗ đều hiện).

do $$ begin
  if to_regclass('public.dezon_shares') is null then
    raise exception '0098: thiếu bảng dezon_shares (chạy 0095 trước)';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'dezon_shares' and column_name = 'catalog_places') then
    raise exception '0098: cột dezon_shares.catalog_places đã có';
  end if;
end $$;

alter table dezon_shares
  add column catalog_places jsonb not null default '{"sanpham": true, "boc": true}'::jsonb,
  add constraint ck_dezon_shares_catalog_places check (jsonb_typeof(catalog_places) = 'object');

comment on column dezon_shares.catalog_places is 'Where the recipient sees shared catalog (main company) products {"sanpham": bool, "boc": bool}: product list tab, takeoff catalog panel. Missing key = true. Both false = shared catalog rows treated as brand level hidden; the recipient''s own products are always visible.';

-- Xác minh sau
do $$ begin
  if not exists (select 1 from information_schema.columns
                  where table_schema = 'public' and table_name = 'dezon_shares' and column_name = 'catalog_places'
                    and is_nullable = 'NO') then
    raise exception '0098: thiếu cột dezon_shares.catalog_places';
  end if;
  if not exists (select 1 from pg_constraint
                  where conrelid = 'public.dezon_shares'::regclass and conname = 'ck_dezon_shares_catalog_places') then
    raise exception '0098: thiếu ràng buộc ck_dezon_shares_catalog_places';
  end if;
end $$;
