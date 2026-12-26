-- KPI tháng và điểm quy đổi của phòng Marketing (trang /marketing, tab Hiệu suất và Nhân sự & thiết lập), mỗi ô một dòng cho mỗi tháng có đổi.
--   Giá trị áp dụng từ effective_month cho tới dòng kế tiếp của cùng ô; tháng trước dòng đầu tiên dùng số mặc định trong code.
--   page_kpi: subject_key = page, type_key = loại việc. team_shoot (KPI buổi quay): subject_key = team. points: type_key = loại việc.
-- Dữ liệu chèn: không, mọi công ty bắt đầu bằng số mặc định trong code.
-- Code: mk_chi_tieu (db-map.json, TenantTables); module backend/internal/modules/marketing.
-- Kiểm tra trước: có companies, users, marketing_pages (0114); bảng mới chưa có.
-- Xác minh sau: bảng, ràng buộc, index có đủ.
-- Quay lui: drop table marketing_targets (mất KPI, điểm đã sửa, trở về số mặc định); rồi chạy bản server trước migration này.

do $$ begin
  if to_regclass('public.companies') is null or to_regclass('public.users') is null or to_regclass('public.marketing_pages') is null then
    raise exception '0117: thiếu bảng companies / users / marketing_pages (chạy 0114 trước)';
  end if;
  if to_regclass('public.marketing_targets') is not null then
    raise exception '0117: bảng marketing_targets đã có';
  end if;
end $$;

create table marketing_targets (
  id               bigint       generated always as identity,
  company_id       uuid         not null,
  target_kind      text         not null,
  subject_key      text         not null default '',
  type_key         text         not null default '',
  effective_month  date         not null,
  target_value     numeric(5,1) not null,
  updated_by       uuid,
  updated_at       timestamptz  not null default now(),
  constraint pk_marketing_targets primary key (id),
  constraint fk_marketing_targets_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_marketing_targets_updated_by foreign key (updated_by) references users (id) on delete set null,
  constraint uq_marketing_targets_cell_month unique (company_id, target_kind, subject_key, type_key, effective_month),
  constraint ck_marketing_targets_target_kind check (target_kind in ('page_kpi', 'team_shoot', 'points')),
  constraint ck_marketing_targets_keys check (
    (subject_key <> '') = (target_kind in ('page_kpi', 'team_shoot')) and (type_key <> '') = (target_kind in ('page_kpi', 'points'))),
  constraint ck_marketing_targets_effective_month check (extract(day from effective_month) = 1),
  constraint ck_marketing_targets_target_value check (
    target_value between 0 and 1000 and case when target_kind = 'points' then target_value * 2 = trunc(target_value * 2) else target_value = trunc(target_value) end)
);

-- Phục vụ: khoá ngoại updated_by (xoá tài khoản -> SET NULL).
create index idx_marketing_targets_updated_by on marketing_targets (updated_by);

comment on table marketing_targets is 'Monthly KPI and conversion points of the Marketing department, one row per cell and month of change. A value applies from its month until the next row of the same cell; before the first row the defaults kept in code apply.';
comment on column marketing_targets.id is 'Primary key (identity).';
comment on column marketing_targets.company_id is 'Owner company (companies.id).';
comment on column marketing_targets.target_kind is 'page_kpi (tasks per month of a page), team_shoot (shooting sessions per month of a team) or points (conversion points of a task type).';
comment on column marketing_targets.subject_key is 'Page key (soft reference to marketing_pages.page_key of the same company, pages are never deleted) or team key; empty for points.';
comment on column marketing_targets.type_key is 'Built-in task type: post, video, long; empty for team_shoot.';
comment on column marketing_targets.effective_month is 'First day of the month (Vietnam time) the value starts to apply.';
comment on column marketing_targets.target_value is '0 to 1000. KPI is a whole number, 0 = no KPI; points are multiples of 0.5.';
comment on column marketing_targets.updated_by is 'users.id of the last editor; NULL when the account was deleted.';
comment on column marketing_targets.updated_at is 'Last change.';

-- Xác minh sau
do $$ begin
  if (select count(*) from pg_constraint
       where conrelid = 'public.marketing_targets'::regclass
         and conname in ('pk_marketing_targets', 'fk_marketing_targets_company_id', 'fk_marketing_targets_updated_by', 'uq_marketing_targets_cell_month',
                         'ck_marketing_targets_target_kind', 'ck_marketing_targets_keys', 'ck_marketing_targets_effective_month',
                         'ck_marketing_targets_target_value')) <> 8 then
    raise exception '0117: thiếu ràng buộc của marketing_targets';
  end if;
  if to_regclass('public.idx_marketing_targets_updated_by') is null then
    raise exception '0117: thiếu index idx_marketing_targets_updated_by';
  end if;
end $$;
