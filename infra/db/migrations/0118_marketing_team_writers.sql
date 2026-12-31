-- Người viết content của mỗi team Marketing (trang /marketing, tab Nhân sự & thiết lập): việc tạo sau khi chọn tự gắn người này.
--   Mỗi công ty mỗi team tối đa một dòng; bỏ chọn thì xoá dòng.
-- Dữ liệu chèn: không, công ty chưa chọn thì việc không tự gắn content.
-- Code: mk_content_nhom (db-map.json, TenantTables); module backend/internal/modules/marketing.
-- Kiểm tra trước: có companies, users; bảng mới chưa có.
-- Xác minh sau: bảng, ràng buộc, index có đủ.
-- Quay lui: drop table marketing_team_writers (mất lựa chọn content theo team, việc đã tạo giữ nguyên); rồi chạy bản server trước migration này.

do $$ begin
  if to_regclass('public.companies') is null or to_regclass('public.users') is null then
    raise exception '0118: thiếu bảng companies / users';
  end if;
  if to_regclass('public.marketing_team_writers') is not null then
    raise exception '0118: bảng marketing_team_writers đã có';
  end if;
end $$;

create table marketing_team_writers (
  id          bigint       generated always as identity,
  company_id  uuid         not null,
  team_key    text         not null,
  user_id     uuid         not null,
  updated_by  uuid,
  updated_at  timestamptz  not null default now(),
  constraint pk_marketing_team_writers primary key (id),
  constraint fk_marketing_team_writers_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_marketing_team_writers_user_id foreign key (user_id) references users (id) on delete cascade,
  constraint fk_marketing_team_writers_updated_by foreign key (updated_by) references users (id) on delete set null,
  constraint uq_marketing_team_writers_company_id_team_key unique (company_id, team_key),
  constraint ck_marketing_team_writers_team_key check (team_key in ('BRANDS', 'THAU'))
);

-- Phục vụ: khoá ngoại user_id, updated_by (xoá tài khoản).
create index idx_marketing_team_writers_user_id on marketing_team_writers (user_id);
create index idx_marketing_team_writers_updated_by on marketing_team_writers (updated_by);

comment on table marketing_team_writers is 'Content writer of each Marketing team: tasks created for a page of the team get this account as content writer.';
comment on column marketing_team_writers.id is 'Primary key (identity).';
comment on column marketing_team_writers.company_id is 'Owner company (companies.id).';
comment on column marketing_team_writers.team_key is 'BRANDS or THAU, the team of a page (marketing_pages.team_key).';
comment on column marketing_team_writers.user_id is 'users.id of the content writer; the row is removed with the account.';
comment on column marketing_team_writers.updated_by is 'users.id of the last editor; NULL when the account was deleted.';
comment on column marketing_team_writers.updated_at is 'Last change.';

-- Xác minh sau
do $$ begin
  if (select count(*) from pg_constraint
       where conrelid = 'public.marketing_team_writers'::regclass
         and conname in ('pk_marketing_team_writers', 'fk_marketing_team_writers_company_id', 'fk_marketing_team_writers_user_id',
                         'fk_marketing_team_writers_updated_by', 'uq_marketing_team_writers_company_id_team_key', 'ck_marketing_team_writers_team_key')) <> 6 then
    raise exception '0118: thiếu ràng buộc của marketing_team_writers';
  end if;
  if to_regclass('public.idx_marketing_team_writers_user_id') is null or to_regclass('public.idx_marketing_team_writers_updated_by') is null then
    raise exception '0118: thiếu index của marketing_team_writers';
  end if;
end $$;
