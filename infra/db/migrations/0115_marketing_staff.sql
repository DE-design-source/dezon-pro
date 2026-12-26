-- Nhân sự phòng Marketing (trang /marketing, tab Nhân sự & thiết lập): vị trí, team, trạng thái làm việc.
--   Tài khoản phòng Marketing chưa xếp vị trí thì không có dòng ở đây; dòng được tạo khi xếp lần đầu.
--   user_id NULL = người không có tài khoản (cộng tác viên...) hoặc tài khoản đã bị xoá, tên lấy ở staff_name.
--   Trạng thái ở đây không khoá tài khoản và không liên quan hồ sơ HR (hr_*).
-- Dữ liệu chèn: không, mọi công ty bắt đầu trống.
-- Code: mk_nhan_su (db-map.json, TenantTables); module backend/internal/modules/marketing.
-- Kiểm tra trước: có companies, users, marketing_tasks (0110); bảng mới chưa có.
-- Xác minh sau: bảng, ràng buộc, index có đủ.
-- Quay lui: drop table marketing_staff (mất vị trí, team, trạng thái đã xếp và người thêm tay); rồi chạy bản server trước migration này.

do $$ begin
  if to_regclass('public.companies') is null or to_regclass('public.users') is null or to_regclass('public.marketing_tasks') is null then
    raise exception '0115: thiếu bảng companies / users / marketing_tasks (chạy 0110 trước)';
  end if;
  if to_regclass('public.marketing_staff') is not null then
    raise exception '0115: bảng marketing_staff đã có';
  end if;
end $$;

create table marketing_staff (
  id              bigint      generated always as identity,
  company_id      uuid        not null,
  user_id         uuid,
  staff_name      text        not null,
  position_key    text,
  team_key        text,
  status          text        not null default 'work',
  trial_end_date  date,
  left_date       date,
  created_by      uuid,
  created_at      timestamptz not null default now(),
  updated_by      uuid,
  updated_at      timestamptz not null default now(),
  constraint pk_marketing_staff primary key (id),
  constraint fk_marketing_staff_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_marketing_staff_user_id foreign key (user_id) references users (id) on delete set null,
  constraint fk_marketing_staff_created_by foreign key (created_by) references users (id) on delete set null,
  constraint fk_marketing_staff_updated_by foreign key (updated_by) references users (id) on delete set null,
  constraint uq_marketing_staff_company_id_user_id unique (company_id, user_id),
  constraint ck_marketing_staff_staff_name check (btrim(staff_name) <> ''),
  constraint ck_marketing_staff_position_key check (position_key <> ''),
  constraint ck_marketing_staff_team_key check (team_key in ('BRANDS', 'THAU', 'ALL', 'ADS')),
  constraint ck_marketing_staff_ads_team check ((position_key is not distinct from 'ads') = (team_key is not distinct from 'ADS')),
  constraint ck_marketing_staff_status check (status in ('work', 'trial', 'left')),
  constraint ck_marketing_staff_trial_end_date check (trial_end_date is null or status = 'trial'),
  constraint ck_marketing_staff_left_date check ((left_date is not null) = (status = 'left'))
);

-- Phục vụ: khoá ngoại user_id, created_by, updated_by (xoá tài khoản -> SET NULL).
create index idx_marketing_staff_user_id on marketing_staff (user_id);
create index idx_marketing_staff_created_by on marketing_staff (created_by);
create index idx_marketing_staff_updated_by on marketing_staff (updated_by);

comment on table marketing_staff is 'Marketing department staff of a company: position, team and working status. Independent from accounts status and HR records.';
comment on column marketing_staff.id is 'Primary key (identity), also the display order of people without an account.';
comment on column marketing_staff.company_id is 'Owner company (companies.id).';
comment on column marketing_staff.user_id is 'Account of the person (users.id); NULL for people without an account or when the account was deleted.';
comment on column marketing_staff.staff_name is 'Full name; for accounts it is a snapshot, the current name comes from users.';
comment on column marketing_staff.position_key is 'Position key defined in code (content, media, ads, ctv, head...); NULL = not assigned yet.';
comment on column marketing_staff.team_key is 'BRANDS, THAU, ALL (both teams) or ADS (only and always for position ads); NULL = not assigned yet.';
comment on column marketing_staff.status is 'work, trial or left. Does not lock the account.';
comment on column marketing_staff.trial_end_date is 'Expected end of the trial period; only when status = trial, may be NULL.';
comment on column marketing_staff.left_date is 'First day the person no longer works; required when status = left.';
comment on column marketing_staff.created_by is 'users.id of the person who added the row; NULL when the account was deleted.';
comment on column marketing_staff.created_at is 'When the row was added.';
comment on column marketing_staff.updated_by is 'users.id of the last editor; NULL when the account was deleted.';
comment on column marketing_staff.updated_at is 'Last change, compared on save to detect concurrent edits.';

-- Xác minh sau
do $$ begin
  if (select count(*) from pg_constraint
       where conrelid = 'public.marketing_staff'::regclass and contype in ('p', 'f', 'u', 'c')
         and conname in ('pk_marketing_staff', 'fk_marketing_staff_company_id', 'fk_marketing_staff_user_id', 'fk_marketing_staff_created_by',
                         'fk_marketing_staff_updated_by', 'uq_marketing_staff_company_id_user_id', 'ck_marketing_staff_staff_name',
                         'ck_marketing_staff_position_key', 'ck_marketing_staff_team_key', 'ck_marketing_staff_ads_team',
                         'ck_marketing_staff_status', 'ck_marketing_staff_trial_end_date', 'ck_marketing_staff_left_date')) <> 13 then
    raise exception '0115: thiếu ràng buộc của marketing_staff';
  end if;
  if to_regclass('public.idx_marketing_staff_user_id') is null or to_regclass('public.idx_marketing_staff_created_by') is null
     or to_regclass('public.idx_marketing_staff_updated_by') is null then
    raise exception '0115: thiếu index của marketing_staff';
  end if;
end $$;
