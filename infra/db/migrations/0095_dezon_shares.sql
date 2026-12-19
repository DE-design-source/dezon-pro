-- Chia sẻ dữ liệu của công ty chính (Dezon, companies.is_main) cho từng công ty khác: quản trị hệ thống đặt cho mỗi công ty nhận
-- (không phải công ty chính) được XEM gì của công ty chính. Chỉ xem: công ty nhận không bao giờ ghi dữ liệu của công ty chính.
--   Dự án: projects_mode 'none' (không thấy) | 'all' (mọi dự án) | 'selected' (project_codes); project_parts = phần được xem
--   {"gia","von","khach","boc","anh","taiLieu": bool} (dòng mới: gia, boc, anh, taiLieu = true; von, khach = false).
--   Nhà cung cấp (thương hiệu của kho sản phẩm chung, chỉ có nghĩa khi companies.has_dezon_catalog_access): default_brand_level +
--   brand_levels {"<thương hiệu>": "hidden" | "view" | "price"} (hidden = không thấy thương hiệu và sản phẩm Dezon của nó, view = thấy,
--   bỏ mọi trường giá, price = thấy cả giá như trước). Sản phẩm / thương hiệu của chính công ty nhận không bị ảnh hưởng.
-- Không có dòng = dự án 'none', thương hiệu 'price' (giữ cách cũ). Một công ty nhận tối đa 1 dòng.
-- Code: bảng chia_se_dezon (cong_ty_id, che_do_du_an, ma_du_an, phan_du_an, muc_mac_dinh, muc_thuong_hieu, nguoi_sua, cap_nhat)
--   trong db-map.json, có trong TenantTables (company_id = công ty NHẬN); module backend/internal/modules/access (dezon_share.go),
--   route GET / PUT /api/v1/companies/:id/dezon-share (chỉ super).
-- Kiểm tra trước: bảng companies có, bảng dezon_shares chưa có.
-- Xác minh sau: bảng, khoá chính, ràng buộc duy nhất company_id, khoá ngoại và các CHECK có.
-- Quay lui: drop table dezon_shares; rồi chạy bản server trước migration này (công ty khác lại không thấy dự án của công ty chính,
--   kho chung lại thấy đủ giá như trước).

do $$ begin
  if to_regclass('public.companies') is null then
    raise exception '0095: thiếu bảng companies';
  end if;
  if to_regclass('public.dezon_shares') is not null then
    raise exception '0095: bảng dezon_shares đã có';
  end if;
end $$;

create table dezon_shares (
  id                  uuid        not null default gen_random_uuid(),
  company_id          uuid        not null,
  projects_mode       text        not null default 'none',
  project_codes       text[]      not null default '{}',
  project_parts       jsonb       not null default '{}'::jsonb,
  default_brand_level text        not null default 'price',
  brand_levels        jsonb       not null default '{}'::jsonb,
  updated_by          text,
  updated_at          timestamptz not null default now(),
  constraint pk_dezon_shares primary key (id),
  constraint uq_dezon_shares_company_id unique (company_id),
  constraint fk_dezon_shares_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint ck_dezon_shares_projects_mode check (projects_mode in ('none', 'all', 'selected')),
  constraint ck_dezon_shares_project_parts check (jsonb_typeof(project_parts) = 'object'),
  constraint ck_dezon_shares_default_brand_level check (default_brand_level in ('hidden', 'view', 'price')),
  constraint ck_dezon_shares_brand_levels check (
    jsonb_typeof(brand_levels) = 'object'
    and not jsonb_path_exists(brand_levels, '$.* ? (@.type() != "string" || (@ != "hidden" && @ != "view" && @ != "price"))'))
);

comment on table dezon_shares is 'What a recipient company may VIEW of the main company (companies.is_main) data: projects (mode, codes, visible parts) and shared catalog brands (hidden / view / price). Read only for the recipient. No row = no projects, every brand with prices (behaviour before 0095).';
comment on column dezon_shares.id is 'Primary key.';
comment on column dezon_shares.company_id is 'Recipient company (never the main company); one row per company.';
comment on column dezon_shares.projects_mode is 'Main company projects visible to the recipient: none, all, or selected (project_codes).';
comment on column dezon_shares.project_codes is 'Main company project codes (projects.project_code) shared when projects_mode = selected.';
comment on column dezon_shares.project_parts is 'Visible parts of shared projects {"gia","von","khach","boc","anh","taiLieu": bool}: sale prices, cost / supplier prices and margins, customer info, takeoff lines, project images, documents.';
comment on column dezon_shares.default_brand_level is 'Level of shared catalog brands without an own entry: hidden = brand and its main company products not visible, view = visible without prices, price = visible with prices.';
comment on column dezon_shares.brand_levels is 'Per-brand levels {"<brand name>": "hidden" | "view" | "price"}; names matched after NFC, whitespace collapsing and lower-casing; empty name = products without a brand.';
comment on column dezon_shares.updated_by is 'Username of the super admin who last changed the row.';
comment on column dezon_shares.updated_at is 'Last change time.';

-- Xác minh sau
do $$ begin
  if to_regclass('public.dezon_shares') is null then
    raise exception '0095: thiếu bảng dezon_shares';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.dezon_shares'::regclass
         and conname in ('pk_dezon_shares', 'uq_dezon_shares_company_id', 'fk_dezon_shares_company_id',
                         'ck_dezon_shares_projects_mode', 'ck_dezon_shares_project_parts',
                         'ck_dezon_shares_default_brand_level', 'ck_dezon_shares_brand_levels')) <> 7 then
    raise exception '0095: thiếu ràng buộc của dezon_shares';
  end if;
end $$;
