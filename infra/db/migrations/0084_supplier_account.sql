-- Tài khoản nhà cung cấp (phiếu IT #103-#106, #108): cờ trên phạm vi giá theo nhà cung cấp (N47, migration 0079). Bật = tài khoản
-- chỉ THẤY sản phẩm của các nhà cung cấp đã mở (hoặc do chính mình tạo), và dự án do mình tạo / có dòng của nhà cung cấp đó.
-- Code: quyen_ncc.tai_khoan_ncc (db-map.json); module backend/internal/modules/access (supplier.go).
-- Kiểm tra trước: bảng 0079 có, cột chưa có.
-- Quay lui: alter table access_supplier_scopes drop column is_supplier_account; rồi chạy bản server trước cột này.

do $$ begin
  if to_regclass('public.access_supplier_scopes') is null then
    raise exception '0084: thiếu bảng access_supplier_scopes (chạy 0079 trước)';
  end if;
  if exists (select 1 from information_schema.columns where table_name = 'access_supplier_scopes' and column_name = 'is_supplier_account') then
    raise exception '0084: cột access_supplier_scopes.is_supplier_account đã có';
  end if;
end $$;

alter table access_supplier_scopes add column is_supplier_account boolean not null default false;

comment on column access_supplier_scopes.is_supplier_account is 'True = supplier account: sees only products of the opened suppliers (or created by itself), and only projects it created or that contain lines of those suppliers.';

-- Xác minh sau
do $$ begin
  if not exists (select 1 from information_schema.columns where table_name = 'access_supplier_scopes' and column_name = 'is_supplier_account') then
    raise exception '0084: thiếu cột access_supplier_scopes.is_supplier_account';
  end if;
end $$;
