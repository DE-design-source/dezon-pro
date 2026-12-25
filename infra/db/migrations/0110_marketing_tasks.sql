-- Việc của phòng Marketing (trang /marketing, tab Nhiệm vụ): lead giao việc làm nội dung cho thành viên, lưu ở máy chủ thay cho dữ liệu
-- trong trình duyệt. Mỗi việc thuộc 1 page + 1 loại, có deadline gửi duyệt, có thể có lịch đăng, 1 hay nhiều người làm và tối đa 1 người
-- viết content.
--   status: todo (Cần làm) | doing (Đang làm) | review (Chờ duyệt) | fix (Cần sửa) | approved (Đã duyệt) | posted (Đã đăng).
--   page_key / type_key: khoá trong danh sách page, loại việc của máy chủ (module marketing), không có khoá ngoại.
-- Code: mk_cong_viec (marketing_tasks, thuộc công ty, TenantTables), mk_cong_viec_nguoi (marketing_task_members, bảng con không có
--   company_id: công ty xét qua dòng cha, khai tenant trong db-map.json); module backend/internal/modules/marketing.
-- Kiểm tra trước: bảng companies, users có; hai bảng mới chưa có.
-- Xác minh sau: hai bảng, ràng buộc và index có đủ.
-- Quay lui: drop table marketing_task_members; drop table marketing_tasks; rồi chạy bản server trước migration này (mất các việc đã giao).

do $$ begin
  if to_regclass('public.companies') is null then
    raise exception '0110: thiếu bảng companies';
  end if;
  if to_regclass('public.users') is null then
    raise exception '0110: thiếu bảng users';
  end if;
  if to_regclass('public.marketing_tasks') is not null then
    raise exception '0110: bảng marketing_tasks đã có';
  end if;
  if to_regclass('public.marketing_task_members') is not null then
    raise exception '0110: bảng marketing_task_members đã có';
  end if;
end $$;

create table marketing_tasks (
  id               bigint      generated always as identity,
  company_id       uuid        not null,
  title            text        not null,
  page_key         text        not null,
  type_key         text        not null,
  status           text        not null default 'todo',
  deadline         date        not null,
  publish_date     date,
  publish_time     text        not null default '',
  description      text        not null default '',
  created_by       uuid,
  created_by_name  text        not null default '',
  created_at       timestamptz not null default now(),
  updated_at       timestamptz not null default now(),
  constraint pk_marketing_tasks primary key (id),
  constraint fk_marketing_tasks_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_marketing_tasks_created_by foreign key (created_by) references users (id) on delete set null,
  constraint ck_marketing_tasks_title check (btrim(title) <> '' and char_length(title) <= 300),
  constraint ck_marketing_tasks_page_key check (page_key <> ''),
  constraint ck_marketing_tasks_type_key check (type_key <> ''),
  constraint ck_marketing_tasks_status check (status in ('todo', 'doing', 'review', 'fix', 'approved', 'posted')),
  constraint ck_marketing_tasks_publish_time check (publish_time = '' or (publish_date is not null and publish_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$')),
  constraint ck_marketing_tasks_description check (char_length(description) <= 5000)
);
-- Phục vụ: danh sách việc của công ty, deadline mới trước (marketing/postgres.go: Tasks); cũng là index cho khoá ngoại company_id.
create index idx_marketing_tasks_company_id_deadline on marketing_tasks (company_id, deadline);
-- Phục vụ: khoá ngoại created_by (xoá tài khoản -> SET NULL).
create index idx_marketing_tasks_created_by on marketing_tasks (created_by);

comment on table marketing_tasks is 'Content tasks assigned by a marketing lead to department members (Marketing page, Tasks tab).';
comment on column marketing_tasks.id is 'Primary key (identity).';
comment on column marketing_tasks.company_id is 'Owning company (tenant); set from the login session, never from the client.';
comment on column marketing_tasks.title is 'Task title (1-300 characters).';
comment on column marketing_tasks.page_key is 'Key of the fanpage the content is for; the list of pages is kept by the server (module marketing).';
comment on column marketing_tasks.type_key is 'Key of the content type (post, video, long); the list is kept by the server (module marketing).';
comment on column marketing_tasks.status is 'todo | doing | review (waiting for approval) | fix (returned) | approved | posted.';
comment on column marketing_tasks.deadline is 'Date the product must be submitted for approval.';
comment on column marketing_tasks.publish_date is 'Planned publishing date; NULL when not planned.';
comment on column marketing_tasks.publish_time is 'Planned publishing time as HH:MM; '''' when not planned. Requires publish_date.';
comment on column marketing_tasks.description is 'Brief ('''' when empty, at most 5000 characters).';
comment on column marketing_tasks.created_by is 'users.id of the lead who created the task; NULL when the account was deleted.';
comment on column marketing_tasks.created_by_name is 'Display name snapshot of the creator.';
comment on column marketing_tasks.created_at is 'Creation time.';
comment on column marketing_tasks.updated_at is 'Last change time; used as the version for optimistic concurrency.';

create table marketing_task_members (
  id           bigint      generated always as identity,
  task_id      bigint      not null,
  user_id      uuid,
  user_name    text        not null,
  member_role  text        not null,
  created_at   timestamptz not null default now(),
  constraint pk_marketing_task_members primary key (id),
  constraint fk_marketing_task_members_task_id foreign key (task_id) references marketing_tasks (id) on delete cascade,
  constraint fk_marketing_task_members_user_id foreign key (user_id) references users (id) on delete set null,
  constraint uq_marketing_task_members_task_id_member_role_user_id unique (task_id, member_role, user_id),
  constraint ck_marketing_task_members_user_name check (user_name <> ''),
  constraint ck_marketing_task_members_member_role check (member_role in ('doer', 'content'))
);
-- Khoá unique bắt đầu bằng task_id nên cũng phục vụ đọc người của việc và khoá ngoại task_id.
-- Thực thi: mỗi việc tối đa 1 người viết content.
create unique index uq_marketing_task_members_content on marketing_task_members (task_id) where member_role = 'content';
-- Phục vụ: khoá ngoại user_id (xoá tài khoản -> SET NULL).
create index idx_marketing_task_members_user_id on marketing_task_members (user_id);

comment on table marketing_task_members is 'People of a marketing task: doers and the content writer. Company = company of the parent task.';
comment on column marketing_task_members.id is 'Primary key (identity).';
comment on column marketing_task_members.task_id is 'Parent task (marketing_tasks.id); deleting the task deletes its members.';
comment on column marketing_task_members.user_id is 'Assigned account (users.id); NULL when the account was deleted.';
comment on column marketing_task_members.user_name is 'Display name snapshot at assignment time, kept after the account is deleted.';
comment on column marketing_task_members.member_role is 'doer = does the task | content = writes the caption (at most one per task). The same account may have both.';
comment on column marketing_task_members.created_at is 'When the person was assigned.';

-- Xác minh sau
do $$ begin
  if to_regclass('public.marketing_tasks') is null or to_regclass('public.marketing_task_members') is null then
    raise exception '0110: thiếu bảng marketing_tasks / marketing_task_members';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.marketing_tasks'::regclass
         and conname in ('pk_marketing_tasks', 'fk_marketing_tasks_company_id', 'fk_marketing_tasks_created_by', 'ck_marketing_tasks_title',
                         'ck_marketing_tasks_page_key', 'ck_marketing_tasks_type_key', 'ck_marketing_tasks_status',
                         'ck_marketing_tasks_publish_time', 'ck_marketing_tasks_description')) <> 9 then
    raise exception '0110: thiếu ràng buộc của marketing_tasks';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.marketing_task_members'::regclass
         and conname in ('pk_marketing_task_members', 'fk_marketing_task_members_task_id', 'fk_marketing_task_members_user_id',
                         'uq_marketing_task_members_task_id_member_role_user_id', 'ck_marketing_task_members_user_name',
                         'ck_marketing_task_members_member_role')) <> 6 then
    raise exception '0110: thiếu ràng buộc của marketing_task_members';
  end if;
  if to_regclass('public.idx_marketing_tasks_company_id_deadline') is null
     or to_regclass('public.idx_marketing_tasks_created_by') is null
     or to_regclass('public.uq_marketing_task_members_content') is null
     or to_regclass('public.idx_marketing_task_members_user_id') is null then
    raise exception '0110: thiếu index của bảng việc Marketing';
  end if;
end $$;
