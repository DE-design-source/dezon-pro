-- N62: nhà cung cấp trong kho sản phẩm của công ty chính (Dezon) được chỉ định cho TỪNG TÀI KHOẢN của công ty nhà cung cấp, thay cho
-- chỉ định theo cả công ty (dezon_shares.own_suppliers, 0102): tài khoản thấy đủ sản phẩm ghi các tên này (chỉ xem, không sao chép) dù
-- trần chia sẻ của loại công ty đang ẩn; tài khoản khác cùng công ty không thấy theo. Một tài khoản tối đa 1 dòng, không có dòng = chưa
-- chỉ định. Dòng có company_id khác công ty hiện tại của tài khoản (tài khoản đã chuyển công ty) không được tính.
-- Dữ liệu cũ: own_suppliers của mỗi công ty được chép cho MỌI tài khoản của công ty đó (trừ super) để không ai mất sản phẩm đang thấy.
-- Cột own_suppliers giữ nguyên dữ liệu nhưng server mới không đọc, không ghi; xoá cột ở lần phát hành sau. Dòng dezon_shares có
-- project_parts = '{}' (0102 tạo) vẫn được coi như chưa cấu hình.
-- Code: bảng chi_dinh_ncc (cong_ty_id, nguoi_dung_id, nha_cung_cap, cap_nhat_boi, cap_nhat_luc) trong db-map.json, có trong TenantTables;
--   module backend/internal/modules/access (dezon_share_own.go), companies (contracts.SupplierAssigner), route
--   PUT /api/v1/supplier-accounts/:id/accounts/:userId/suppliers.
-- Kiểm tra trước: bảng companies, users, cột dezon_shares.own_suppliers có; bảng user_dezon_suppliers chưa có.
-- Xác minh sau: bảng, khoá chính, ràng buộc duy nhất user_id, khoá ngoại và index company_id có; mọi tài khoản phải chép đều có dòng.
-- Quay lui: drop table user_dezon_suppliers; rồi chạy bản server trước migration này (đọc lại own_suppliers: mất các thay đổi chỉ định
--   sau migration này).

do $$ begin
  if to_regclass('public.companies') is null or to_regclass('public.users') is null then
    raise exception '0104: thiếu bảng companies / users';
  end if;
  if not exists (select 1 from information_schema.columns
                  where table_schema = 'public' and table_name = 'dezon_shares' and column_name = 'own_suppliers') then
    raise exception '0104: thiếu cột dezon_shares.own_suppliers (chạy 0102 trước)';
  end if;
  if to_regclass('public.user_dezon_suppliers') is not null then
    raise exception '0104: bảng user_dezon_suppliers đã có';
  end if;
end $$;

create table user_dezon_suppliers (
  id              uuid        not null default gen_random_uuid(),
  company_id      uuid        not null,
  user_id         uuid        not null,
  supplier_names  text[]      not null default '{}'::text[],
  updated_by      text,
  updated_at      timestamptz not null default now(),
  constraint pk_user_dezon_suppliers primary key (id),
  constraint uq_user_dezon_suppliers_user_id unique (user_id),
  constraint fk_user_dezon_suppliers_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_user_dezon_suppliers_user_id foreign key (user_id) references users (id) on delete cascade
);

create index idx_user_dezon_suppliers_company_id on user_dezon_suppliers (company_id);

comment on table user_dezon_suppliers is 'Suppliers of the main company catalog designated to one account of a supplier company (N62): the account always sees products of these suppliers with prices in every place (read only, nothing copied), bypassing the company type ceiling. Other accounts of the company are not affected. No row = nothing designated. Only effective while companies.company_type = ncc.';
comment on column user_dezon_suppliers.id is 'Primary key.';
comment on column user_dezon_suppliers.company_id is 'Company of the account (users.company_id) when the row was saved; rows of another company are ignored.';
comment on column user_dezon_suppliers.user_id is 'Account the suppliers are designated to; one row per account.';
comment on column user_dezon_suppliers.supplier_names is 'Supplier names (products.supplier_name of the main company catalog), matched ignoring case and extra spaces. Same-brand products of other suppliers are not affected.';
comment on column user_dezon_suppliers.updated_by is 'Username of the account that last changed the row.';
comment on column user_dezon_suppliers.updated_at is 'Last change time.';

insert into user_dezon_suppliers (company_id, user_id, supplier_names, updated_by, updated_at)
select s.company_id, u.id, s.own_suppliers, s.updated_by, s.updated_at
  from dezon_shares s
  join users u on u.company_id = s.company_id
 where u.role <> 'super' and cardinality(s.own_suppliers) > 0;

comment on column dezon_shares.own_suppliers is 'No longer used since migration 0104 (replaced by user_dezon_suppliers, one row per account): not read or written by the server, kept for rollback and dropped in a later release. A row created only to hold own_suppliers has project_parts = {} and counts as not configured.';

-- Xác minh sau
do $$ begin
  if to_regclass('public.user_dezon_suppliers') is null then
    raise exception '0104: thiếu bảng user_dezon_suppliers';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.user_dezon_suppliers'::regclass
         and conname in ('pk_user_dezon_suppliers', 'uq_user_dezon_suppliers_user_id', 'fk_user_dezon_suppliers_company_id',
                         'fk_user_dezon_suppliers_user_id')) <> 4 then
    raise exception '0104: thiếu ràng buộc của user_dezon_suppliers';
  end if;
  if to_regclass('public.idx_user_dezon_suppliers_company_id') is null then
    raise exception '0104: thiếu index idx_user_dezon_suppliers_company_id';
  end if;
  if exists (select 1 from dezon_shares s join users u on u.company_id = s.company_id
              where u.role <> 'super' and cardinality(s.own_suppliers) > 0
                and not exists (select 1 from user_dezon_suppliers d
                                 where d.user_id = u.id and d.company_id = s.company_id and d.supplier_names = s.own_suppliers)) then
    raise exception '0104: còn tài khoản chưa được chép chỉ định từ dezon_shares.own_suppliers';
  end if;
end $$;
