-- Xoá / hoàn tác việc, lịch sử hoạt động, danh sách page và loại việc riêng của công ty (trang /marketing, tab Nhiệm vụ).
--   marketing_tasks: xoá mềm. deleted_at NULL = đang dùng; có giá trị = đã xoá, app không hiện, chỉ hoàn tác được trong ít giây.
--   marketing_task_events: mỗi thao tác là 1 dòng lịch sử, câu tiếng Việt lưu sẵn, không sửa.
--   marketing_pages: page của công ty. page_key là giá trị marketing_tasks.page_key đang trỏ tới.
--   marketing_task_types: loại việc công ty tự thêm; ba loại có sẵn (post, video, long) nằm ở code, không có dòng ở đây.
-- Dữ liệu chèn: 12 page trước nay nằm trong code, giữ nguyên khoá, cho công ty chính (companies.is_main) và công ty đã có việc; công ty khác
--   bắt đầu trống. Lịch sử của việc cũ: các mốc tạo, nộp, duyệt / trả lại, đăng (lần sửa cũ không có dữ liệu để dựng lại).
-- Code: mk_cong_viec, mk_lich_su, mk_trang, mk_loai_viec (db-map.json, TenantTables); module backend/internal/modules/marketing.
-- Kiểm tra trước: có marketing_tasks (0110), marketing_task_submissions có cột duyệt (0112), companies.is_main; bảng và cột mới chưa có.
-- Xác minh sau: bảng, cột, ràng buộc, index có đủ; mọi việc có page trong danh sách của công ty và có ít nhất 1 dòng lịch sử.
-- Quay lui: việc đã xoá sẽ hiện lại, nên xoá hẳn trước nếu cần (delete from marketing_tasks where deleted_at is not null); rồi
--   drop table marketing_task_events; drop table marketing_pages; drop table marketing_task_types; alter table marketing_tasks
--   drop column deleted_at, drop column deleted_by; rồi chạy bản server trước migration này (việc ở page / loại tự thêm sẽ hiện khoá thay cho tên).

do $$ begin
  if to_regclass('public.marketing_tasks') is null or to_regclass('public.marketing_task_submissions') is null then
    raise exception '0114: thiếu bảng marketing_tasks / marketing_task_submissions (chạy 0110, 0111 trước)';
  end if;
  if not exists (select 1 from information_schema.columns
                  where table_schema = 'public' and table_name = 'marketing_task_submissions' and column_name = 'decision') then
    raise exception '0114: thiếu cột duyệt của marketing_task_submissions (chạy 0112 trước)';
  end if;
  if not exists (select 1 from information_schema.columns
                  where table_schema = 'public' and table_name = 'companies' and column_name = 'is_main') then
    raise exception '0114: thiếu cột companies.is_main';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'marketing_tasks' and column_name in ('deleted_at', 'deleted_by')) then
    raise exception '0114: marketing_tasks đã có cột xoá';
  end if;
  if to_regclass('public.marketing_task_events') is not null or to_regclass('public.marketing_pages') is not null
     or to_regclass('public.marketing_task_types') is not null then
    raise exception '0114: bảng marketing_task_events / marketing_pages / marketing_task_types đã có';
  end if;
end $$;

alter table marketing_tasks
  add column deleted_at  timestamptz,
  add column deleted_by  uuid,
  add constraint fk_marketing_tasks_deleted_by foreign key (deleted_by) references users (id) on delete set null,
  add constraint ck_marketing_tasks_deleted_by check (deleted_by is null or deleted_at is not null);
-- Phục vụ: khoá ngoại deleted_by (xoá tài khoản -> SET NULL).
create index idx_marketing_tasks_deleted_by on marketing_tasks (deleted_by);

comment on column marketing_tasks.deleted_at is 'When a lead deleted the task; NULL = live. Deleted tasks are hidden everywhere and kept for undo.';
comment on column marketing_tasks.deleted_by is 'users.id of the person who deleted the task; NULL when live or when the account was deleted.';

create table marketing_task_events (
  id          bigint      generated always as identity,
  task_id     bigint      not null,
  actor_id    uuid,
  actor_name  text        not null,
  summary     text        not null,
  created_at  timestamptz not null,
  constraint pk_marketing_task_events primary key (id),
  constraint fk_marketing_task_events_task_id foreign key (task_id) references marketing_tasks (id) on delete cascade,
  constraint fk_marketing_task_events_actor_id foreign key (actor_id) references users (id) on delete set null,
  constraint ck_marketing_task_events_actor_name check (actor_name <> ''),
  constraint ck_marketing_task_events_summary check (char_length(summary) between 1 and 2000)
);

create table marketing_pages (
  id          bigint      generated always as identity,
  company_id  uuid        not null,
  page_key    text        not null,
  page_name   text        not null,
  team_key    text        not null,
  page_code   text        not null,
  created_by  uuid,
  created_at  timestamptz not null default now(),
  constraint pk_marketing_pages primary key (id),
  constraint fk_marketing_pages_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_marketing_pages_created_by foreign key (created_by) references users (id) on delete set null,
  constraint uq_marketing_pages_company_id_page_key unique (company_id, page_key),
  constraint ck_marketing_pages_page_key check (page_key <> ''),
  constraint ck_marketing_pages_page_name check (btrim(page_name) <> '' and char_length(page_name) <= 60),
  constraint ck_marketing_pages_team_key check (team_key in ('BRANDS', 'THAU')),
  constraint ck_marketing_pages_page_code check (char_length(page_code) between 1 and 10)
);

create table marketing_task_types (
  id          bigint      generated always as identity,
  company_id  uuid        not null,
  type_key    text        not null,
  type_name   text        not null,
  points      integer     not null,
  created_by  uuid,
  created_at  timestamptz not null default now(),
  constraint pk_marketing_task_types primary key (id),
  constraint fk_marketing_task_types_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_marketing_task_types_created_by foreign key (created_by) references users (id) on delete set null,
  constraint uq_marketing_task_types_company_id_type_key unique (company_id, type_key),
  constraint ck_marketing_task_types_type_key check (type_key <> '' and type_key not in ('post', 'video', 'long')),
  constraint ck_marketing_task_types_type_name check (btrim(type_name) <> '' and char_length(type_name) <= 60),
  constraint ck_marketing_task_types_points check (points between 0 and 1000)
);

-- Đưa bù lịch sử của việc cũ, theo thứ tự thời gian (id tăng dần = cũ trước)
insert into marketing_task_events (task_id, actor_id, actor_name, summary, created_at)
select task_id, actor_id, coalesce(nullif(actor_name, ''), '(không rõ)'), left(summary, 2000), at
  from (
    select id as task_id, created_by as actor_id, created_by_name as actor_name, 'tạo việc' as summary, created_at as at, 0 as step from marketing_tasks
    union all
    select task_id, submitted_by, submitted_by_name, 'gửi duyệt bản v' || version_no, submitted_at, 1 from marketing_task_submissions
    union all
    select task_id, reviewed_by, reviewed_by_name,
           case decision when 'approved' then 'duyệt bản v' || version_no || ', ' || stars || ' sao' else 'trả lại bản v' || version_no || ': ' || return_reason end,
           reviewed_at, 2
      from marketing_task_submissions where decision is not null
    union all
    select id, posted_by, posted_by_name, 'đánh dấu Đã đăng: ' || post_url, posted_at, 3 from marketing_tasks where status = 'posted'
  ) x
 order by at, task_id, step;

-- 12 page trước nay nằm trong code
insert into marketing_pages (company_id, page_key, page_name, team_key, page_code)
select c.id, p.page_key, p.page_name, p.team_key, p.page_code
  from companies c
 cross join (values
    (1, 'decox', 'Decox', 'BRANDS', 'D.F'), (2, 'design', 'Decox Design', 'BRANDS', 'DE.F'), (3, 'dezon', 'Dezon', 'BRANDS', 'Z'),
    (4, 'indust', 'Indust Design', 'BRANDS', 'ID.F'), (5, 'mas', 'MAS Architects', 'BRANDS', 'M.F'),
    (6, 'dc', 'Decox Construction', 'THAU', 'DC.F'), (7, 'kp', 'Kiến Phong Legend', 'THAU', 'KP'), (8, 'smt', 'Smart Cons Tech', 'THAU', 'SMT'),
    (9, 'hmc', 'HMcons', 'THAU', 'HMC'), (10, 'hmp', 'Hoàng Minh Phát', 'THAU', 'HMP'), (11, 'tn', 'Tín Nghĩa', 'THAU', 'TN'),
    (12, 'vt', 'Vua Thầu', 'THAU', 'VT')
  ) as p (sort_no, page_key, page_name, team_key, page_code)
 where c.is_main or exists (select 1 from marketing_tasks t where t.company_id = c.id)
 order by c.id, p.sort_no;

-- Phục vụ: đọc lịch sử mới nhất của 1 việc (marketing/postgres.go: Events) và khoá ngoại task_id.
create index idx_marketing_task_events_task_id_id on marketing_task_events (task_id, id);
-- Phục vụ: khoá ngoại actor_id (xoá tài khoản -> SET NULL).
create index idx_marketing_task_events_actor_id on marketing_task_events (actor_id);
-- Thực thi: mỗi công ty không có hai page / hai loại trùng tên (không phân biệt hoa thường), kể cả khi thêm cùng lúc.
create unique index uq_marketing_pages_company_id_page_name on marketing_pages (company_id, lower(page_name));
create unique index uq_marketing_task_types_company_id_type_name on marketing_task_types (company_id, lower(type_name));
-- Phục vụ: khoá ngoại created_by (xoá tài khoản -> SET NULL).
create index idx_marketing_pages_created_by on marketing_pages (created_by);
create index idx_marketing_task_types_created_by on marketing_task_types (created_by);

comment on table marketing_task_events is 'Activity history of a marketing task, one immutable row per action. Company = company of the parent task.';
comment on column marketing_task_events.id is 'Primary key (identity), also the time order.';
comment on column marketing_task_events.task_id is 'Parent task (marketing_tasks.id); hard-deleting the task deletes its history.';
comment on column marketing_task_events.actor_id is 'Account that did the action (users.id); NULL when the account was deleted.';
comment on column marketing_task_events.actor_name is 'Display name snapshot of the actor, kept after the account is deleted.';
comment on column marketing_task_events.summary is 'Vietnamese sentence written at the time of the action, with old and new values, without the actor name.';
comment on column marketing_task_events.created_at is 'When the action happened (server time).';

comment on table marketing_pages is 'Social pages a company assigns marketing tasks to.';
comment on column marketing_pages.id is 'Primary key (identity), also the display order.';
comment on column marketing_pages.company_id is 'Owner company (companies.id).';
comment on column marketing_pages.page_key is 'Stable key stored in marketing_tasks.page_key; never changes.';
comment on column marketing_pages.page_name is 'Display name, unique per company ignoring case, at most 60 characters.';
comment on column marketing_pages.team_key is 'Team that runs the page: BRANDS or THAU.';
comment on column marketing_pages.page_code is 'Short code used in task titles, e.g. D.F.';
comment on column marketing_pages.created_by is 'users.id of the person who added the page; NULL for seeded rows or when the account was deleted.';
comment on column marketing_pages.created_at is 'When the page was added.';

comment on table marketing_task_types is 'Task types added by a company, besides the built-in post, video, long (kept in code).';
comment on column marketing_task_types.id is 'Primary key (identity), also the display order.';
comment on column marketing_task_types.company_id is 'Owner company (companies.id).';
comment on column marketing_task_types.type_key is 'Stable key stored in marketing_tasks.type_key; never changes.';
comment on column marketing_task_types.type_name is 'Display name, unique per company ignoring case, at most 60 characters.';
comment on column marketing_task_types.points is 'Conversion points of one task of this type, 0 to 1000.';
comment on column marketing_task_types.created_by is 'users.id of the person who added the type; NULL when the account was deleted.';
comment on column marketing_task_types.created_at is 'When the type was added.';

-- Xác minh sau
do $$ begin
  if (select count(*) from information_schema.columns
       where table_schema = 'public' and table_name = 'marketing_tasks' and column_name in ('deleted_at', 'deleted_by')) <> 2 then
    raise exception '0114: thiếu cột xoá của marketing_tasks';
  end if;
  if (select count(*) from pg_constraint
       where conname in ('fk_marketing_tasks_deleted_by', 'ck_marketing_tasks_deleted_by',
                         'pk_marketing_task_events', 'fk_marketing_task_events_task_id', 'fk_marketing_task_events_actor_id',
                         'ck_marketing_task_events_actor_name', 'ck_marketing_task_events_summary',
                         'pk_marketing_pages', 'fk_marketing_pages_company_id', 'fk_marketing_pages_created_by',
                         'uq_marketing_pages_company_id_page_key', 'ck_marketing_pages_page_key', 'ck_marketing_pages_page_name',
                         'ck_marketing_pages_team_key', 'ck_marketing_pages_page_code',
                         'pk_marketing_task_types', 'fk_marketing_task_types_company_id', 'fk_marketing_task_types_created_by',
                         'uq_marketing_task_types_company_id_type_key', 'ck_marketing_task_types_type_key',
                         'ck_marketing_task_types_type_name', 'ck_marketing_task_types_points')) <> 22 then
    raise exception '0114: thiếu ràng buộc của xoá việc / lịch sử / page / loại việc';
  end if;
  if to_regclass('public.idx_marketing_tasks_deleted_by') is null
     or to_regclass('public.idx_marketing_task_events_task_id_id') is null
     or to_regclass('public.idx_marketing_task_events_actor_id') is null
     or to_regclass('public.uq_marketing_pages_company_id_page_name') is null
     or to_regclass('public.uq_marketing_task_types_company_id_type_name') is null
     or to_regclass('public.idx_marketing_pages_created_by') is null
     or to_regclass('public.idx_marketing_task_types_created_by') is null then
    raise exception '0114: thiếu index của lịch sử / page / loại việc';
  end if;
  if exists (select 1 from marketing_tasks t
              where not exists (select 1 from marketing_pages p where p.company_id = t.company_id and p.page_key = t.page_key)) then
    raise exception '0114: có việc trỏ tới page không nằm trong danh sách của công ty';
  end if;
  if exists (select 1 from marketing_tasks t where not exists (select 1 from marketing_task_events e where e.task_id = t.id)) then
    raise exception '0114: có việc chưa có dòng lịch sử';
  end if;
end $$;
