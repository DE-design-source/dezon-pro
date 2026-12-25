-- Làm việc trên việc Marketing (trang /marketing, tab Nhiệm vụ): người được giao bấm giờ và nộp sản phẩm để duyệt.
--   marketing_task_sessions: mỗi lần Bắt đầu -> Tạm dừng là 1 dòng; ended_at NULL = đang chạy. Mỗi tài khoản tối đa 1 dòng đang chạy
--     (uq_marketing_task_sessions_running), kể cả khi bấm cùng lúc ở hai nơi.
--   marketing_task_submissions: mỗi lần nộp duyệt là 1 bản v1, v2..., không sửa lại. attachments đọc / ghi nguyên khối:
--     [{"kind": "file" | "link", "name": "...", "url": "/files/..." | "https://...", "size": số byte | null}].
-- Code: mk_phien_lam (marketing_task_sessions), mk_ban_nop (marketing_task_submissions): bảng con không có company_id, công ty xét qua
--   dòng cha marketing_tasks (khai tenant trong db-map.json, TenantTables); module backend/internal/modules/marketing.
-- Kiểm tra trước: có marketing_tasks (0110), users; hai bảng mới chưa có.
-- Xác minh sau: hai bảng, ràng buộc và index có đủ.
-- Quay lui: drop table marketing_task_submissions; drop table marketing_task_sessions; rồi chạy bản server trước migration này (mất giờ
--   đã bấm và các bản đã nộp; việc đang Đang làm / Chờ duyệt giữ trạng thái đó).

do $$ begin
  if to_regclass('public.marketing_tasks') is null then
    raise exception '0111: thiếu bảng marketing_tasks (chạy 0110 trước)';
  end if;
  if to_regclass('public.users') is null then
    raise exception '0111: thiếu bảng users';
  end if;
  if to_regclass('public.marketing_task_sessions') is not null then
    raise exception '0111: bảng marketing_task_sessions đã có';
  end if;
  if to_regclass('public.marketing_task_submissions') is not null then
    raise exception '0111: bảng marketing_task_submissions đã có';
  end if;
end $$;

create table marketing_task_sessions (
  id          bigint      generated always as identity,
  task_id     bigint      not null,
  user_id     uuid,
  user_name   text        not null,
  started_at  timestamptz not null,
  ended_at    timestamptz,
  constraint pk_marketing_task_sessions primary key (id),
  constraint fk_marketing_task_sessions_task_id foreign key (task_id) references marketing_tasks (id) on delete cascade,
  constraint fk_marketing_task_sessions_user_id foreign key (user_id) references users (id) on delete set null,
  constraint ck_marketing_task_sessions_user_name check (user_name <> ''),
  constraint ck_marketing_task_sessions_ended_at check (ended_at is null or ended_at >= started_at)
);
-- Thực thi: mỗi tài khoản chỉ 1 việc đang chạy giờ. Cũng phục vụ đọc lượt đang chạy của 1 người (marketing/postgres.go: RunningSessions).
create unique index uq_marketing_task_sessions_running on marketing_task_sessions (user_id) where ended_at is null;
-- Phục vụ: đọc giờ của 1 việc (marketing/postgres.go: Sessions) và khoá ngoại task_id.
create index idx_marketing_task_sessions_task_id on marketing_task_sessions (task_id);
-- Phục vụ: khoá ngoại user_id (xoá tài khoản -> SET NULL).
create index idx_marketing_task_sessions_user_id on marketing_task_sessions (user_id);

comment on table marketing_task_sessions is 'Working time of a marketing task: one row per start-pause interval of one person. Company = company of the parent task.';
comment on column marketing_task_sessions.id is 'Primary key (identity).';
comment on column marketing_task_sessions.task_id is 'Parent task (marketing_tasks.id); deleting the task deletes its sessions.';
comment on column marketing_task_sessions.user_id is 'Account that worked (users.id); NULL when the account was deleted.';
comment on column marketing_task_sessions.user_name is 'Display name snapshot when the session started, kept after the account is deleted.';
comment on column marketing_task_sessions.started_at is 'When the person pressed start (server time).';
comment on column marketing_task_sessions.ended_at is 'When the session ended (pause, another task started, or the task was submitted); NULL while running.';

create table marketing_task_submissions (
  id                 bigint      generated always as identity,
  task_id            bigint      not null,
  version_no         integer     not null,
  caption            text        not null default '',
  note               text        not null default '',
  attachments        jsonb       not null default '[]'::jsonb,
  submitted_by       uuid,
  submitted_by_name  text        not null,
  submitted_at       timestamptz not null,
  constraint pk_marketing_task_submissions primary key (id),
  constraint fk_marketing_task_submissions_task_id foreign key (task_id) references marketing_tasks (id) on delete cascade,
  constraint fk_marketing_task_submissions_submitted_by foreign key (submitted_by) references users (id) on delete set null,
  constraint uq_marketing_task_submissions_task_id_version_no unique (task_id, version_no),
  constraint ck_marketing_task_submissions_version_no check (version_no >= 1),
  constraint ck_marketing_task_submissions_caption check (char_length(caption) <= 10000),
  constraint ck_marketing_task_submissions_note check (char_length(note) <= 1000),
  constraint ck_marketing_task_submissions_attachments check (jsonb_typeof(attachments) = 'array'),
  constraint ck_marketing_task_submissions_submitted_by_name check (submitted_by_name <> '')
);
-- Khoá unique bắt đầu bằng task_id nên cũng phục vụ đọc các bản nộp của việc và khoá ngoại task_id.
-- Phục vụ: khoá ngoại submitted_by (xoá tài khoản -> SET NULL).
create index idx_marketing_task_submissions_submitted_by on marketing_task_submissions (submitted_by);

comment on table marketing_task_submissions is 'Products submitted for approval of a marketing task, one immutable row per version. Company = company of the parent task.';
comment on column marketing_task_submissions.id is 'Primary key (identity).';
comment on column marketing_task_submissions.task_id is 'Parent task (marketing_tasks.id); deleting the task deletes its submissions.';
comment on column marketing_task_submissions.version_no is 'Version within the task: 1, 2, 3...';
comment on column marketing_task_submissions.caption is 'Post text ('''' when none, at most 10000 characters).';
comment on column marketing_task_submissions.note is 'Note for the lead ('''' when none, at most 1000 characters).';
comment on column marketing_task_submissions.attachments is 'Array read and written as a whole: [{kind: file | link, name, url, size (bytes or null)}], at most 20 items.';
comment on column marketing_task_submissions.submitted_by is 'users.id of the person who submitted; NULL when the account was deleted.';
comment on column marketing_task_submissions.submitted_by_name is 'Display name snapshot of the person who submitted.';
comment on column marketing_task_submissions.submitted_at is 'When the version was submitted (server time).';

-- Xác minh sau
do $$ begin
  if to_regclass('public.marketing_task_sessions') is null or to_regclass('public.marketing_task_submissions') is null then
    raise exception '0111: thiếu bảng marketing_task_sessions / marketing_task_submissions';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.marketing_task_sessions'::regclass
         and conname in ('pk_marketing_task_sessions', 'fk_marketing_task_sessions_task_id', 'fk_marketing_task_sessions_user_id',
                         'ck_marketing_task_sessions_user_name', 'ck_marketing_task_sessions_ended_at')) <> 5 then
    raise exception '0111: thiếu ràng buộc của marketing_task_sessions';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.marketing_task_submissions'::regclass
         and conname in ('pk_marketing_task_submissions', 'fk_marketing_task_submissions_task_id', 'fk_marketing_task_submissions_submitted_by',
                         'uq_marketing_task_submissions_task_id_version_no', 'ck_marketing_task_submissions_version_no',
                         'ck_marketing_task_submissions_caption', 'ck_marketing_task_submissions_note',
                         'ck_marketing_task_submissions_attachments', 'ck_marketing_task_submissions_submitted_by_name')) <> 9 then
    raise exception '0111: thiếu ràng buộc của marketing_task_submissions';
  end if;
  if to_regclass('public.uq_marketing_task_sessions_running') is null
     or to_regclass('public.idx_marketing_task_sessions_task_id') is null
     or to_regclass('public.idx_marketing_task_sessions_user_id') is null
     or to_regclass('public.idx_marketing_task_submissions_submitted_by') is null then
    raise exception '0111: thiếu index của giờ làm / bản nộp Marketing';
  end if;
end $$;
