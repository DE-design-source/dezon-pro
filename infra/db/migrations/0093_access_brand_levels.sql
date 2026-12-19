-- Phân quyền 3 mức theo thương hiệu (thay "Giá theo nhà cung cấp" N47): quản trị viên đặt cho mỗi tài khoản nhân viên / Admin phụ
-- mức xem sản phẩm theo THƯƠNG HIỆU (products.brand): 'hidden' = không thấy sản phẩm của thương hiệu đó, 'view' = thấy sản phẩm, ẩn giá,
-- 'price' = thấy cả giá. Mỗi tài khoản có 1 mức mặc định (thương hiệu không đặt riêng, kể cả thương hiệu thêm sau) + mức riêng từng
-- thương hiệu (tên so khớp: NFC, gộp khoảng trắng, chữ thường; '' = sản phẩm chưa ghi thương hiệu). Không có dòng = mặc định 'view'.
-- Sản phẩm do chính tài khoản tạo luôn thấy cả giá. Admin công ty, super, Mod Dezon Pro không bị giới hạn.
-- Code: quyen_ncc.muc_mac_dinh, quyen_ncc.muc_thuong_hieu (db-map.json); module backend/internal/modules/access (supplier.go).
-- Chuyển dữ liệu cũ: mặc định = 'price' nếu all_suppliers, 'hidden' nếu is_supplier_account, còn lại 'view'; dòng không all_suppliers:
-- mọi thương hiệu có ít nhất 1 sản phẩm thuộc nhà cung cấp đã mở (trong công ty của dòng hoặc kho chung công ty đó dùng) -> 'price'.
-- Cột cũ all_suppliers, suppliers, is_supplier_account giữ nguyên (deprecated since 0093; xoá ở lần phát hành sau).
-- Kiểm tra trước: bảng 0079 + cột 0084 có, cột mới chưa có.
-- Quay lui: alter table access_supplier_scopes drop column brand_levels, drop column default_brand_level; rồi chạy bản server trước 0093
-- (cột cũ không bị đổi nên phạm vi nhà cung cấp cũ còn nguyên).

do $$ begin
  if to_regclass('public.access_supplier_scopes') is null then
    raise exception '0093: thiếu bảng access_supplier_scopes (chạy 0079 trước)';
  end if;
  if not exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'access_supplier_scopes'
                 and column_name = 'is_supplier_account') then
    raise exception '0093: thiếu cột access_supplier_scopes.is_supplier_account (chạy 0084 trước)';
  end if;
  if exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'access_supplier_scopes'
             and column_name in ('default_brand_level', 'brand_levels')) then
    raise exception '0093: cột default_brand_level / brand_levels đã có';
  end if;
end $$;

alter table access_supplier_scopes
  add column default_brand_level text  not null default 'view',
  add column brand_levels        jsonb not null default '{}'::jsonb,
  add constraint ck_access_supplier_scopes_default_brand_level check (default_brand_level in ('hidden', 'view', 'price')),
  add constraint ck_access_supplier_scopes_brand_levels check (
    jsonb_typeof(brand_levels) = 'object'
    and not jsonb_path_exists(brand_levels, '$.* ? (@.type() != "string" || (@ != "hidden" && @ != "view" && @ != "price"))'));

-- Chuyển dữ liệu: mặc định theo cờ cũ.
update access_supplier_scopes
   set default_brand_level = case when all_suppliers then 'price' when is_supplier_account then 'hidden' else 'view' end;

-- Thương hiệu được xem giá: so tên nhà cung cấp như server cũ (nccNorm: NFC, gộp khoảng trắng, chữ thường; '' khớp NULL / rỗng);
-- 1 tên / thương hiệu (dạng so khớp), giữ cách viết nhỏ nhất. Công ty kho chung: như access/postgres.go SharedCatalogCompany.
with scope as (
  select s.id, s.company_id, s.suppliers,
         (select d.id from companies c, companies d
           where c.id = s.company_id and c.has_dezon_catalog_access is true and d.is_main is true and d.id <> c.id
           limit 1) as shared_company_id
    from access_supplier_scopes s
   where not s.all_suppliers
), opened as (
  select sc.id, lower(regexp_replace(normalize(btrim(x), nfc), '\s+', ' ', 'g')) as supplier_key
    from scope sc, unnest(sc.suppliers) as x
), brands as (
  select distinct on (sc.id, lower(regexp_replace(normalize(btrim(coalesce(p.brand, '')), nfc), '\s+', ' ', 'g')))
         sc.id, btrim(coalesce(p.brand, '')) as brand
    from scope sc
    join products p on p.company_id = sc.company_id or p.company_id = sc.shared_company_id
   where exists (select 1 from opened o
                  where o.id = sc.id
                    and o.supplier_key = lower(regexp_replace(normalize(btrim(coalesce(p.supplier_name, '')), nfc), '\s+', ' ', 'g')))
   order by sc.id, lower(regexp_replace(normalize(btrim(coalesce(p.brand, '')), nfc), '\s+', ' ', 'g')), btrim(coalesce(p.brand, ''))
), agg as (
  select id, jsonb_object_agg(brand, 'price') as levels from brands group by id
)
update access_supplier_scopes s
   set brand_levels = agg.levels
  from agg
 where s.id = agg.id;

comment on column access_supplier_scopes.default_brand_level is 'Default brand level for brands without an own entry (including brands added later): hidden = products not visible, view = products visible without prices, price = products and prices visible. Products created by the account itself always show prices.';
comment on column access_supplier_scopes.brand_levels is 'Per-brand levels {"<brand name as chosen by the admin>": "hidden" | "view" | "price"}; names matched after NFC, whitespace collapsing and lower-casing; empty name = products without a brand. Entries equal to the default are not stored.';
comment on column access_supplier_scopes.all_suppliers is 'Deprecated since 0093 (replaced by default_brand_level / brand_levels; kept for rollback, drop in a later release). True = may view prices of every supplier.';
comment on column access_supplier_scopes.suppliers is 'Deprecated since 0093 (replaced by default_brand_level / brand_levels; kept for rollback, drop in a later release). Opened supplier names (products.supplier_name).';
comment on column access_supplier_scopes.is_supplier_account is 'Deprecated since 0093 (now default_brand_level = hidden; kept for rollback, drop in a later release). True = supplier account.';
comment on table access_supplier_scopes is 'Per-account brand levels (hidden / view / price) for staff / sub-admin accounts; since 0093 the supplier columns are deprecated. No row = default view (products visible, prices only of products the account created). Company admins and super admins are never limited.';

-- Xác minh sau
do $$ begin
  if not exists (select 1 from pg_constraint where conname = 'ck_access_supplier_scopes_default_brand_level') then
    raise exception '0093: thiếu ràng buộc ck_access_supplier_scopes_default_brand_level';
  end if;
  if not exists (select 1 from pg_constraint where conname = 'ck_access_supplier_scopes_brand_levels') then
    raise exception '0093: thiếu ràng buộc ck_access_supplier_scopes_brand_levels';
  end if;
  if exists (select 1 from access_supplier_scopes
              where default_brand_level <> case when all_suppliers then 'price' when is_supplier_account then 'hidden' else 'view' end) then
    raise exception '0093: mức mặc định chuyển sai';
  end if;
  if exists (select 1 from access_supplier_scopes where all_suppliers and brand_levels <> '{}'::jsonb) then
    raise exception '0093: dòng Tất cả nhà cung cấp không được có mức riêng';
  end if;
  if exists (select 1 from access_supplier_scopes s, jsonb_each_text(s.brand_levels) e where e.value <> 'price') then
    raise exception '0093: mức riêng chuyển từ dữ liệu cũ phải là price';
  end if;
end $$;
