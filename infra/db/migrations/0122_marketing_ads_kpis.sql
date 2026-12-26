-- KPI và page phụ trách của nhân sự chạy ads phòng Marketing (trang /marketing, tab Nhân sự & thiết lập), một dòng cho mỗi tháng có đổi.
--   Giá trị ở tháng M = dòng có effective_month <= M lớn nhất; chưa có dòng nào thì dùng số mặc định trong code, chưa có page.
--   Thưởng = target_leads trở lên: target_bonus + linear_rate * x + quadratic_rate * x^2, x = số lead vượt progressive_from (không âm).
--   Lương cứng nằm ở marketing_salaries, chỉ nhận khi đủ min_leads.
-- Dữ liệu chèn: không.
-- Code: mk_kpi_ads (db-map.json, TenantTables qua dòng cha); module backend/internal/modules/marketing.
-- Kiểm tra trước: có marketing_staff (0115); bảng mới chưa có.
-- Xác minh sau: bảng, ràng buộc, index có đủ.
-- Quay lui: drop table marketing_ads_kpis (mất KPI Ads đã nhập); rồi chạy bản server trước migration này.

do $$ begin
  if to_regclass('public.marketing_staff') is null or to_regclass('public.users') is null then
    raise exception '0122: thiếu bảng marketing_staff / users (chạy 0115 trước)';
  end if;
  if to_regclass('public.marketing_ads_kpis') is not null then
    raise exception '0122: bảng marketing_ads_kpis đã có';
  end if;
end $$;

create table marketing_ads_kpis (
  id                bigint         generated always as identity,
  staff_id          bigint         not null,
  effective_month   date           not null,
  min_leads         integer        not null,
  target_leads      integer        not null,
  target_bonus      numeric(12,0)  not null,
  progressive_from  integer        not null,
  linear_rate       numeric(12,0)  not null,
  quadratic_rate    numeric(12,0)  not null,
  page_keys         jsonb          not null default '[]'::jsonb,
  updated_by        uuid,
  updated_at        timestamptz    not null default now(),
  constraint pk_marketing_ads_kpis primary key (id),
  constraint fk_marketing_ads_kpis_staff_id foreign key (staff_id) references marketing_staff (id) on delete cascade,
  constraint fk_marketing_ads_kpis_updated_by foreign key (updated_by) references users (id) on delete set null,
  constraint uq_marketing_ads_kpis_staff_id_effective_month unique (staff_id, effective_month),
  constraint ck_marketing_ads_kpis_effective_month check (extract(day from effective_month) = 1),
  constraint ck_marketing_ads_kpis_leads check (
    min_leads between 0 and 100000 and target_leads between 0 and 100000 and progressive_from between 0 and 100000),
  constraint ck_marketing_ads_kpis_amounts check (
    target_bonus between 0 and 10000000000 and linear_rate between 0 and 10000000000 and quadratic_rate between 0 and 10000000000),
  constraint ck_marketing_ads_kpis_page_keys check (jsonb_typeof(page_keys) = 'array')
);

-- Phục vụ: khoá ngoại updated_by (xoá tài khoản -> SET NULL).
create index idx_marketing_ads_kpis_updated_by on marketing_ads_kpis (updated_by);

comment on table marketing_ads_kpis is 'Bonus parameters and assigned pages of Marketing ads staff, one row per person and month of change. Month M uses the row with the greatest effective_month <= M; before the first row the defaults kept in code apply.';
comment on column marketing_ads_kpis.id is 'Primary key (identity).';
comment on column marketing_ads_kpis.staff_id is 'Staff row (marketing_staff.id); company = company of that row.';
comment on column marketing_ads_kpis.effective_month is 'First day of the month (Vietnam time) the values start to apply.';
comment on column marketing_ads_kpis.min_leads is 'Leads of the month needed to receive the base salary.';
comment on column marketing_ads_kpis.target_leads is 'Leads of the month needed to receive the bonus.';
comment on column marketing_ads_kpis.target_bonus is 'VND, bonus when target_leads is reached.';
comment on column marketing_ads_kpis.progressive_from is 'Leads above this number (x) add linear_rate * x + quadratic_rate * x^2.';
comment on column marketing_ads_kpis.linear_rate is 'VND per lead.';
comment on column marketing_ads_kpis.quadratic_rate is 'VND per squared lead.';
comment on column marketing_ads_kpis.page_keys is 'Array of page keys (soft reference to marketing_pages.page_key of the same company) whose leads count for this person.';
comment on column marketing_ads_kpis.updated_by is 'users.id of the last editor; NULL when the account was deleted.';
comment on column marketing_ads_kpis.updated_at is 'Last change.';

-- Xác minh sau
do $$ begin
  if (select count(*) from pg_constraint where conrelid = 'public.marketing_ads_kpis'::regclass and contype in ('p', 'f', 'u', 'c')) <> 8 then
    raise exception '0122: thiếu ràng buộc của marketing_ads_kpis';
  end if;
  if to_regclass('public.idx_marketing_ads_kpis_updated_by') is null then
    raise exception '0122: thiếu index của marketing_ads_kpis';
  end if;
end $$;
