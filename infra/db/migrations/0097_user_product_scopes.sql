-- N60: phạm vi Danh sách sản phẩm theo tài khoản. Quản trị viên (super, admin công ty, Mod ở công ty được giao, Admin phụ trong phạm vi
-- của mình) đặt cho mỗi tài khoản nhân viên được thấy sản phẩm nào của danh mục:
--   mode 'all' (mọi sản phẩm, như trước) | 'own' (chỉ sản phẩm của công ty do chính tài khoản đó nhập: products.created_by = username)
--   | 'none' (không thấy sản phẩm nào); show_dezon = có thấy sản phẩm Kho SP Dezon (kho chung) hay không (mode 'none' thì không thấy gì).
-- Không có dòng = 'all' + show_dezon true. Super, admin công ty, Mod không bị giới hạn (không có dòng). Một tài khoản tối đa 1 dòng.
-- Chỉ cắt danh mục sản phẩm; dòng bóc tách đã có trong dự án không bị ẩn.
-- Code: bảng pham_vi_san_pham (cong_ty_id, nguoi_dung_id, che_do, thay_dezon, cap_nhat_boi, cap_nhat_luc) trong db-map.json, có trong
--   TenantTables; module backend/internal/modules/access (product_scope.go), route GET / PUT /api/v1/users/:id/product-scope.
-- Kiểm tra trước: bảng companies, users có; bảng user_product_scopes chưa có.
-- Xác minh sau: bảng, khoá chính, ràng buộc duy nhất user_id, khoá ngoại, CHECK và index company_id có.
-- Quay lui: drop table user_product_scopes; rồi chạy bản server trước migration này (mọi nhân viên lại thấy đủ danh mục sản phẩm).

do $$ begin
  if to_regclass('public.companies') is null or to_regclass('public.users') is null then
    raise exception '0097: thiếu bảng companies / users';
  end if;
  if to_regclass('public.user_product_scopes') is not null then
    raise exception '0097: bảng user_product_scopes đã có';
  end if;
end $$;

create table user_product_scopes (
  id          uuid        not null default gen_random_uuid(),
  company_id  uuid        not null,
  user_id     uuid        not null,
  mode        text        not null default 'all',
  show_dezon  boolean     not null default true,
  updated_by  text,
  updated_at  timestamptz not null default now(),
  constraint pk_user_product_scopes primary key (id),
  constraint uq_user_product_scopes_user_id unique (user_id),
  constraint fk_user_product_scopes_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_user_product_scopes_user_id foreign key (user_id) references users (id) on delete cascade,
  constraint ck_user_product_scopes_mode check (mode in ('all', 'own', 'none'))
);

create index idx_user_product_scopes_company_id on user_product_scopes (company_id);

comment on table user_product_scopes is 'Which catalog products a staff account may see (N60): all, only products the account created in its company (own), or none; plus whether shared Dezon catalog products are visible. No row = all + show_dezon true. Super, company admins and platform Mods are never limited.';
comment on column user_product_scopes.id is 'Primary key.';
comment on column user_product_scopes.company_id is 'Company of the account (users.company_id) when the row was saved; rows of another company are ignored.';
comment on column user_product_scopes.user_id is 'Staff account the scope applies to; one row per account.';
comment on column user_product_scopes.mode is 'all = every catalog product, own = only products of the company created by this account (products.created_by = username), none = no product.';
comment on column user_product_scopes.show_dezon is 'Whether shared Dezon catalog products are visible (ignored when mode = none).';
comment on column user_product_scopes.updated_by is 'Username of the account that last changed the row.';
comment on column user_product_scopes.updated_at is 'Last change time.';

-- Xác minh sau
do $$ begin
  if to_regclass('public.user_product_scopes') is null then
    raise exception '0097: thiếu bảng user_product_scopes';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.user_product_scopes'::regclass
         and conname in ('pk_user_product_scopes', 'uq_user_product_scopes_user_id', 'fk_user_product_scopes_company_id',
                         'fk_user_product_scopes_user_id', 'ck_user_product_scopes_mode')) <> 5 then
    raise exception '0097: thiếu ràng buộc của user_product_scopes';
  end if;
  if to_regclass('public.idx_user_product_scopes_company_id') is null then
    raise exception '0097: thiếu index idx_user_product_scopes_company_id';
  end if;
end $$;
