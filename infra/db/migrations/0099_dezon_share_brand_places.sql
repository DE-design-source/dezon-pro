-- Mức thương hiệu kho chung Dezon theo từng nơi cho công ty nhận: quản trị hệ thống chọn thương hiệu (nhà cung cấp) nào hiện / ẩn
-- RIÊNG ở 3 nơi: "ncc" = tab Nhà cung cấp (chỉ hiện / ẩn), "sanpham" = tab Danh sách sản phẩm, "boc" = khung chọn sản phẩm của
-- Bóc tách (hidden | view | price). Nơi chưa đặt = theo default_brand_level / brand_levels chung (như trước). Máy chủ gửi dòng kho chung
-- theo mức cao hơn giữa "sanpham" và "boc"; giao diện cắt tiếp ở từng nơi.
-- Code: cột muc_noi của bảng chia_se_dezon (db-map.json); module backend/internal/modules/access (dezon_share.go, khoá "brandNoi"
--   của GET / PUT /api/v1/companies/:id/dezon-share, GET /api/v1/dezon-share/mine), materials (dezon_share.go), projects (dezon_ncc.go).
-- Kiểm tra trước: bảng dezon_shares có (0095), cột place_brand_levels chưa có.
-- Xác minh sau: cột place_brand_levels có, not null, và ràng buộc ck_dezon_shares_place_brand_levels có.
-- Quay lui: alter table dezon_shares drop constraint ck_dezon_shares_place_brand_levels, drop column place_brand_levels; rồi chạy
--   bản server trước migration này (mọi nơi lại theo mức chung; server mới vẫn đọc được database chưa có cột, coi như chưa đặt).

do $$ begin
  if to_regclass('public.dezon_shares') is null then
    raise exception '0099: thiếu bảng dezon_shares (chạy 0095 trước)';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'dezon_shares' and column_name = 'place_brand_levels') then
    raise exception '0099: cột dezon_shares.place_brand_levels đã có';
  end if;
end $$;

alter table dezon_shares
  add column place_brand_levels jsonb not null default '{}'::jsonb,
  add constraint ck_dezon_shares_place_brand_levels check (jsonb_typeof(place_brand_levels) = 'object');

comment on column dezon_shares.place_brand_levels is 'Shared catalog brand levels per place {"ncc" | "sanpham" | "boc": {"default": level, "levels": {"<brand name>": level}}}, level = hidden | view | price: suppliers tab (hidden or shown only), product list tab, takeoff catalog panel. Missing place = default_brand_level / brand_levels. Brand names matched like brand_levels.';

-- Xác minh sau
do $$ begin
  if not exists (select 1 from information_schema.columns
                  where table_schema = 'public' and table_name = 'dezon_shares' and column_name = 'place_brand_levels'
                    and is_nullable = 'NO') then
    raise exception '0099: thiếu cột dezon_shares.place_brand_levels';
  end if;
  if not exists (select 1 from pg_constraint
                  where conrelid = 'public.dezon_shares'::regclass and conname = 'ck_dezon_shares_place_brand_levels') then
    raise exception '0099: thiếu ràng buộc ck_dezon_shares_place_brand_levels';
  end if;
end $$;
