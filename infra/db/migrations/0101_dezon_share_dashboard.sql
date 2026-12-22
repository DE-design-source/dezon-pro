-- Dự án Dezon chia sẻ cho công ty nhận có hiện ở Bảng điều khiển không: mặc định KHÔNG, công ty chỉ xem được ở Danh sách dự án.
-- Quản trị hệ thống bật riêng từng công ty (hộp sửa công ty, bước Chia sẻ Dezon) trong trần của loại công ty.
-- Code: cột hien_bang_dk của bảng chia_se_dezon (db-map.json); module backend/internal/modules/access (dezon_share.go, khoá "projectDash"
--   của GET / PUT /api/v1/companies/:id/dezon-share), projects (shared_project.go, khoá "hienBangDK" của dự án được chia sẻ).
-- Kiểm tra trước: bảng dezon_shares có (0095), cột is_on_dashboard chưa có.
-- Xác minh sau: cột is_on_dashboard có, not null.
-- Quay lui: alter table dezon_shares drop column is_on_dashboard; server mới vẫn đọc được database chưa có cột (coi như không hiện).

do $$ begin
  if to_regclass('public.dezon_shares') is null then
    raise exception '0101: thiếu bảng dezon_shares (chạy 0095 trước)';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'dezon_shares' and column_name = 'is_on_dashboard') then
    raise exception '0101: cột dezon_shares.is_on_dashboard đã có';
  end if;
end $$;

alter table dezon_shares
  add column is_on_dashboard boolean not null default false;

comment on column dezon_shares.is_on_dashboard is 'Shared projects also appear on the dashboard tab of the receiving company; false = project list tab only.';

-- Xác minh sau
do $$ begin
  if not exists (select 1 from information_schema.columns
                  where table_schema = 'public' and table_name = 'dezon_shares' and column_name = 'is_on_dashboard'
                    and is_nullable = 'NO') then
    raise exception '0101: thiếu cột dezon_shares.is_on_dashboard';
  end if;
end $$;
