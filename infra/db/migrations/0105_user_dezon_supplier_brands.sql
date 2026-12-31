-- N65: chỉ định nhà cung cấp kho Dezon cho tài khoản theo cả THƯƠNG HIỆU. Thêm cột user_dezon_suppliers.supplier_brands (jsonb object):
-- khoá = tên nhà cung cấp như trong supplier_names, giá trị = mảng thương hiệu (products.brand) được chỉ định của nhà cung cấp đó. Nhà cung
-- cấp không có khoá = mọi thương hiệu (như trước, gồm cả thương hiệu mới sau này); có khoá = chỉ sản phẩm có thương hiệu trong danh sách,
-- sản phẩm không ghi thương hiệu của nhà cung cấp đó không thuộc phần chỉ định. Dữ liệu cũ: '{}' = không giới hạn, hành vi y như trước.
-- Code: cột thuong_hieu_ncc của bảng chi_dinh_ncc trong db-map.json; module backend/internal/modules/access (dezon_share_own.go),
--   companies (contracts.SupplierAssigner.SetOwnSupplierBrands), route PUT /api/v1/supplier-accounts/:id/accounts/:userId/suppliers
--   (khoá thuongHieuNcc).
-- Kiểm tra trước: bảng user_dezon_suppliers có (0104); cột supplier_brands chưa có.
-- Xác minh sau: cột có, kiểu jsonb, not null; ràng buộc ck_user_dezon_suppliers_supplier_brands có; mọi dòng là object.
-- Quay lui: alter table user_dezon_suppliers drop column supplier_brands; rồi chạy bản server trước migration này (server cũ không đọc
--   cột: tài khoản thấy mọi thương hiệu của nhà cung cấp được chỉ định, không mất dữ liệu nào khác).

do $$ begin
  if to_regclass('public.user_dezon_suppliers') is null then
    raise exception '0105: thiếu bảng user_dezon_suppliers (chạy 0104 trước)';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'user_dezon_suppliers' and column_name = 'supplier_brands') then
    raise exception '0105: cột user_dezon_suppliers.supplier_brands đã có';
  end if;
end $$;

alter table user_dezon_suppliers
  add column supplier_brands jsonb not null default '{}'::jsonb,
  add constraint ck_user_dezon_suppliers_supplier_brands check (jsonb_typeof(supplier_brands) = 'object');

comment on column user_dezon_suppliers.supplier_brands is 'Brand limits per designated supplier (N65): {"<supplier name as in supplier_names>": ["<brand>", ...]}. A supplier without a key (or with an empty list) = every brand of that supplier, including brands added later; with a key = only products whose brand is in the list (matched ignoring case and extra spaces), products of that supplier without a brand are not designated. {} = no limits.';

-- Xác minh sau
do $$ begin
  if not exists (select 1 from information_schema.columns
                  where table_schema = 'public' and table_name = 'user_dezon_suppliers' and column_name = 'supplier_brands'
                    and data_type = 'jsonb' and is_nullable = 'NO') then
    raise exception '0105: thiếu cột user_dezon_suppliers.supplier_brands (jsonb not null)';
  end if;
  if not exists (select 1 from pg_constraint
                  where conrelid = 'public.user_dezon_suppliers'::regclass and conname = 'ck_user_dezon_suppliers_supplier_brands') then
    raise exception '0105: thiếu ràng buộc ck_user_dezon_suppliers_supplier_brands';
  end if;
  if exists (select 1 from user_dezon_suppliers where jsonb_typeof(supplier_brands) <> 'object') then
    raise exception '0105: còn dòng có supplier_brands không phải object';
  end if;
end $$;
