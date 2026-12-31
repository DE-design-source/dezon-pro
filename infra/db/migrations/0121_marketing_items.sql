-- Thiết bị, phần mềm và giờ chuẩn của phòng Marketing (trang /marketing, tab Nhân sự & thiết lập).
--   marketing_items: một thiết bị hoặc phần mềm; removed_month = từ tháng nào không còn (NULL = còn).
--   marketing_item_versions: thông tin theo tháng, một dòng mỗi tháng có đổi. Giá trị ở tháng M = dòng có effective_month <= M lớn nhất;
--   trước dòng đầu tiên thì mục đó chưa có.
--   marketing_standard_hours: giờ chuẩn của mỗi loại việc, một bộ số chung, không theo tháng; chưa có dòng thì dùng số mặc định trong code.
-- Dữ liệu chèn: không.
-- Code: mk_vat_dung, mk_vat_dung_thang, mk_gio_chuan (db-map.json, TenantTables); module backend/internal/modules/marketing.
-- Kiểm tra trước: có companies, users; ba bảng mới chưa có.
-- Xác minh sau: bảng, ràng buộc, index có đủ.
-- Quay lui: drop table marketing_item_versions, marketing_items, marketing_standard_hours (mất dữ liệu đã nhập); rồi chạy bản server trước.

do $$ begin
  if to_regclass('public.companies') is null or to_regclass('public.users') is null then
    raise exception '0121: thiếu bảng companies / users';
  end if;
  if to_regclass('public.marketing_items') is not null or to_regclass('public.marketing_item_versions') is not null
     or to_regclass('public.marketing_standard_hours') is not null then
    raise exception '0121: bảng marketing_items / marketing_item_versions / marketing_standard_hours đã có';
  end if;
end $$;

create table marketing_items (
  id             bigint       generated always as identity,
  company_id     uuid         not null,
  item_kind      text         not null,
  removed_month  date,
  created_by     uuid,
  created_at     timestamptz  not null default now(),
  updated_by     uuid,
  updated_at     timestamptz  not null default now(),
  constraint pk_marketing_items primary key (id),
  constraint fk_marketing_items_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_marketing_items_created_by foreign key (created_by) references users (id) on delete set null,
  constraint fk_marketing_items_updated_by foreign key (updated_by) references users (id) on delete set null,
  constraint ck_marketing_items_item_kind check (item_kind in ('equipment', 'software')),
  constraint ck_marketing_items_removed_month check (extract(day from removed_month) = 1)
);

create table marketing_item_versions (
  id                  bigint         generated always as identity,
  item_id             bigint         not null,
  effective_month     date           not null,
  item_name           text           not null,
  price               numeric(12,0)  not null,
  quantity            integer,
  depreciation_years  numeric(3,1),
  is_used_in_shoot    boolean,
  billing_cycle       text,
  constraint pk_marketing_item_versions primary key (id),
  constraint fk_marketing_item_versions_item_id foreign key (item_id) references marketing_items (id) on delete cascade,
  constraint uq_marketing_item_versions_item_id_effective_month unique (item_id, effective_month),
  constraint ck_marketing_item_versions_effective_month check (extract(day from effective_month) = 1),
  constraint ck_marketing_item_versions_item_name check (item_name <> '' and char_length(item_name) <= 100),
  constraint ck_marketing_item_versions_price check (price between 1 and 10000000000),
  constraint ck_marketing_item_versions_quantity check (quantity between 1 and 10000),
  constraint ck_marketing_item_versions_depreciation_years check (
    depreciation_years between 0.5 and 50 and depreciation_years * 2 = trunc(depreciation_years * 2)),
  constraint ck_marketing_item_versions_billing_cycle check (billing_cycle in ('month', 'year')),
  constraint ck_marketing_item_versions_kind_columns check (
    (billing_cycle is null and quantity is not null and depreciation_years is not null and is_used_in_shoot is not null)
    or (billing_cycle is not null and quantity is null and depreciation_years is null and is_used_in_shoot is null))
);

create table marketing_standard_hours (
  id              bigint        generated always as identity,
  company_id      uuid          not null,
  type_key        text          not null,
  standard_hours  numeric(5,1)  not null,
  updated_by      uuid,
  updated_at      timestamptz   not null default now(),
  constraint pk_marketing_standard_hours primary key (id),
  constraint fk_marketing_standard_hours_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_marketing_standard_hours_updated_by foreign key (updated_by) references users (id) on delete set null,
  constraint uq_marketing_standard_hours_company_id_type_key unique (company_id, type_key),
  constraint ck_marketing_standard_hours_type_key check (type_key in ('post', 'video', 'long', 'quay')),
  constraint ck_marketing_standard_hours_standard_hours check (
    standard_hours between 0 and 1000 and standard_hours * 2 = trunc(standard_hours * 2))
);

-- Phục vụ: danh sách của một công ty; xoá tài khoản -> SET NULL.
create index idx_marketing_items_company_id on marketing_items (company_id);
create index idx_marketing_items_created_by on marketing_items (created_by);
create index idx_marketing_items_updated_by on marketing_items (updated_by);
create index idx_marketing_standard_hours_updated_by on marketing_standard_hours (updated_by);

comment on table marketing_items is 'Equipment and software of the Marketing department; details per month in marketing_item_versions.';
comment on column marketing_items.id is 'Primary key (identity).';
comment on column marketing_items.company_id is 'Owner company (companies.id).';
comment on column marketing_items.item_kind is 'equipment (depreciated) or software (subscription).';
comment on column marketing_items.removed_month is 'First day of the month (Vietnam time) from which the item no longer counts; NULL = still in use.';
comment on column marketing_items.created_by is 'users.id of the creator; NULL when the account was deleted.';
comment on column marketing_items.created_at is 'When the item was added.';
comment on column marketing_items.updated_by is 'users.id of the last editor; NULL when the account was deleted.';
comment on column marketing_items.updated_at is 'Last change of the item or any of its versions; used to detect concurrent edits.';
comment on table marketing_item_versions is 'Details of a marketing item from a month on, one row per month of change. Month M uses the row with the greatest effective_month <= M; before the first row the item does not exist.';
comment on column marketing_item_versions.id is 'Primary key (identity).';
comment on column marketing_item_versions.item_id is 'Parent item (marketing_items.id); company = company of that item.';
comment on column marketing_item_versions.effective_month is 'First day of the month (Vietnam time) these details start to apply.';
comment on column marketing_item_versions.item_name is 'Display name, 1 to 100 characters.';
comment on column marketing_item_versions.price is 'VND, whole number: unit price of equipment, or price of one billing cycle of software.';
comment on column marketing_item_versions.quantity is 'Equipment only: number of units.';
comment on column marketing_item_versions.depreciation_years is 'Equipment only: years of straight-line depreciation, multiples of 0.5.';
comment on column marketing_item_versions.is_used_in_shoot is 'Equipment only: used in shooting sessions.';
comment on column marketing_item_versions.billing_cycle is 'Software only: month or year.';
comment on table marketing_standard_hours is 'Standard hours per task type of a company, one set for all months; types without a row use the defaults kept in code.';
comment on column marketing_standard_hours.id is 'Primary key (identity).';
comment on column marketing_standard_hours.company_id is 'Owner company (companies.id).';
comment on column marketing_standard_hours.type_key is 'post, video, long or quay (shooting session).';
comment on column marketing_standard_hours.standard_hours is '0 to 1000, multiples of 0.5.';
comment on column marketing_standard_hours.updated_by is 'users.id of the last editor; NULL when the account was deleted.';
comment on column marketing_standard_hours.updated_at is 'Last change.';

-- Xác minh sau
do $$ begin
  if (select count(*) from pg_constraint
       where conrelid in ('public.marketing_items'::regclass, 'public.marketing_item_versions'::regclass, 'public.marketing_standard_hours'::regclass)
         and contype in ('p', 'f', 'u', 'c')) <> 22 then
    raise exception '0121: thiếu ràng buộc';
  end if;
  if to_regclass('public.idx_marketing_items_company_id') is null or to_regclass('public.idx_marketing_items_created_by') is null
     or to_regclass('public.idx_marketing_items_updated_by') is null or to_regclass('public.idx_marketing_standard_hours_updated_by') is null then
    raise exception '0121: thiếu index';
  end if;
end $$;
