-- Việc cá nhân của Bàn làm việc (Workbench, lát 1): mỗi dòng là một việc, không đại diện cho đối tượng nguồn.
--   workbench_personal_tasks: bảng gốc tenant (company_id), chủ sở hữu là user_id; xem/ghi luôn lọc cả hai.
--   Code: wb_viec_ca_nhan (db-map.json); module backend/internal/modules/workbench.
--   FK company_id/user_id: theo 05-database.md đề xuất RESTRICT nhưng vòng đời xoá/chuyển tài khoản-công ty
--   (C2/C5) chưa được chốt; để tránh đổi hành vi xoá hiện có, hai cột là tham chiếu mềm cho tới migration riêng.
-- Kiểm tra trước: có companies, users; bảng chưa tồn tại.
-- Xác minh sau: bảng, ràng buộc và index có đủ.
-- Quay lui: app cũ vẫn chạy trên schema mở rộng; nếu buộc bỏ bảng thì drop table workbench_personal_tasks
--   (mất việc cá nhân đã ghi; sao lưu trước theo runbook).

do $$ begin
  if to_regclass('public.companies') is null then
    raise exception '0126: thiếu bảng companies';
  end if;
  if to_regclass('public.users') is null then
    raise exception '0126: thiếu bảng users';
  end if;
  if to_regclass('public.workbench_personal_tasks') is not null then
    raise exception '0126: bảng workbench_personal_tasks đã có';
  end if;
end $$;

create table workbench_personal_tasks (
  id          bigint      generated always as identity,
  company_id  uuid        not null,
  user_id     uuid        not null,
  title       text        not null,
  note        text        not null default '',
  due_date    date,
  priority    text        not null default 'med',
  is_done     boolean     not null default false,
  done_at     timestamptz,
  version     integer     not null default 1,
  created_at  timestamptz not null,
  updated_at  timestamptz not null,
  constraint pk_workbench_personal_tasks primary key (id),
  constraint ck_workbench_personal_tasks_title check (
    char_length(title) between 1 and 300
    and char_length(btrim(title, E' \t\n\r\f\v\u0085\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000')) > 0
  ),
  constraint ck_workbench_personal_tasks_note check (char_length(note) <= 2000),
  constraint ck_workbench_personal_tasks_priority check (priority in ('high', 'med', 'low')),
  constraint ck_workbench_personal_tasks_done_at check (is_done = (done_at is not null)),
  constraint ck_workbench_personal_tasks_version check (version > 0)
);

-- Phục vụ: liệt kê việc của đúng công ty + chủ theo created_at DESC, id DESC (keyset cursor).
create index idx_workbench_personal_tasks_company_id_user_id_created_at_id
  on workbench_personal_tasks (company_id, user_id, created_at desc, id desc);

comment on table workbench_personal_tasks is 'Personal workbench tasks owned by one user inside one company; company_id/user_id are soft references pending C2/C5 lifecycle decision.';
comment on column workbench_personal_tasks.id is 'Primary key (identity bigint); API returns decimal string.';
comment on column workbench_personal_tasks.company_id is 'Company scope; soft reference to companies(id), FK lifecycle pending C2/C5.';
comment on column workbench_personal_tasks.user_id is 'Owner account (users.id); soft reference, FK lifecycle pending C2/C5.';
comment on column workbench_personal_tasks.title is 'Trimmed title, 1..300 Unicode characters.';
comment on column workbench_personal_tasks.note is 'Optional note, 0..2000 Unicode characters, stored as-is.';
comment on column workbench_personal_tasks.due_date is 'Optional business due date.';
comment on column workbench_personal_tasks.priority is 'high | med | low.';
comment on column workbench_personal_tasks.is_done is 'Done flag; done_at is non-null iff is_done is true.';
comment on column workbench_personal_tasks.done_at is 'Server time when marked done; null when open.';
comment on column workbench_personal_tasks.version is 'Optimistic locking version, starts at 1, increments on real changes.';
comment on column workbench_personal_tasks.created_at is 'Server time when created.';
comment on column workbench_personal_tasks.updated_at is 'Server time of last real change.';

-- Xác minh sau
do $$ begin
  if to_regclass('public.workbench_personal_tasks') is null then
    raise exception '0126: thiếu bảng workbench_personal_tasks';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.workbench_personal_tasks'::regclass
         and conname in ('pk_workbench_personal_tasks', 'ck_workbench_personal_tasks_title', 'ck_workbench_personal_tasks_note',
                         'ck_workbench_personal_tasks_priority', 'ck_workbench_personal_tasks_done_at',
                         'ck_workbench_personal_tasks_version')) <> 6 then
    raise exception '0126: thiếu ràng buộc của workbench_personal_tasks';
  end if;
  if to_regclass('public.idx_workbench_personal_tasks_company_id_user_id_created_at_id') is null then
    raise exception '0126: thiếu index của workbench_personal_tasks';
  end if;
end $$;
