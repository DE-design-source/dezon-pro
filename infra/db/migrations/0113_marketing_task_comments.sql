-- Trao đổi trong việc Marketing (trang /marketing, tab Nhiệm vụ): ai xem được tab đều gửi được, gọi người khác bằng @tên.
--   marketing_task_comments: mỗi lần gửi là 1 dòng, không sửa, không xoá riêng. Lý do trả lại việc cũng ghi thêm 1 dòng ở đây.
--   mention_labels đọc / ghi nguyên khối: các đoạn "@tên" trong body đã gọi trúng người, chỉ để tô đậm, vd ["@Trần My"].
-- Code: mk_trao_doi: bảng con không có company_id, công ty xét qua dòng cha marketing_tasks (khai tenant trong db-map.json, TenantTables);
--   module backend/internal/modules/marketing.
-- Kiểm tra trước: có marketing_tasks (0110), users; bảng mới chưa có.
-- Xác minh sau: bảng, ràng buộc và index có đủ.
-- Quay lui: drop table marketing_task_comments; rồi chạy bản server trước migration này (mất các trao đổi đã gửi).

do $$ begin
  if to_regclass('public.marketing_tasks') is null then
    raise exception '0113: thiếu bảng marketing_tasks (chạy 0110 trước)';
  end if;
  if to_regclass('public.users') is null then
    raise exception '0113: thiếu bảng users';
  end if;
  if to_regclass('public.marketing_task_comments') is not null then
    raise exception '0113: bảng marketing_task_comments đã có';
  end if;
end $$;

create table marketing_task_comments (
  id              bigint      generated always as identity,
  task_id         bigint      not null,
  author_id       uuid,
  author_name     text        not null,
  body            text        not null,
  mention_labels  jsonb       not null default '[]'::jsonb,
  created_at      timestamptz not null,
  constraint pk_marketing_task_comments primary key (id),
  constraint fk_marketing_task_comments_task_id foreign key (task_id) references marketing_tasks (id) on delete cascade,
  constraint fk_marketing_task_comments_author_id foreign key (author_id) references users (id) on delete set null,
  constraint ck_marketing_task_comments_author_name check (author_name <> ''),
  constraint ck_marketing_task_comments_body check (char_length(body) between 1 and 2000),
  constraint ck_marketing_task_comments_mention_labels check (jsonb_typeof(mention_labels) = 'array')
);
-- Phục vụ: đọc các trao đổi mới nhất của 1 việc (marketing/postgres.go: Comments) và khoá ngoại task_id.
create index idx_marketing_task_comments_task_id_id on marketing_task_comments (task_id, id);
-- Phục vụ: khoá ngoại author_id (xoá tài khoản -> SET NULL).
create index idx_marketing_task_comments_author_id on marketing_task_comments (author_id);

comment on table marketing_task_comments is 'Discussion of a marketing task, one immutable row per message. Company = company of the parent task.';
comment on column marketing_task_comments.id is 'Primary key (identity), also the display order.';
comment on column marketing_task_comments.task_id is 'Parent task (marketing_tasks.id); deleting the task deletes its comments.';
comment on column marketing_task_comments.author_id is 'Account that wrote the message (users.id); NULL when the account was deleted.';
comment on column marketing_task_comments.author_name is 'Display name snapshot of the author, kept after the account is deleted.';
comment on column marketing_task_comments.body is 'Plain text message, 1 to 2000 characters, line breaks kept.';
comment on column marketing_task_comments.mention_labels is 'Array read and written as a whole: the @name fragments of body that matched an account, used for highlighting only.';
comment on column marketing_task_comments.created_at is 'When the message was sent (server time).';

-- Xác minh sau
do $$ begin
  if to_regclass('public.marketing_task_comments') is null then
    raise exception '0113: thiếu bảng marketing_task_comments';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.marketing_task_comments'::regclass
         and conname in ('pk_marketing_task_comments', 'fk_marketing_task_comments_task_id', 'fk_marketing_task_comments_author_id',
                         'ck_marketing_task_comments_author_name', 'ck_marketing_task_comments_body',
                         'ck_marketing_task_comments_mention_labels')) <> 6 then
    raise exception '0113: thiếu ràng buộc của marketing_task_comments';
  end if;
  if to_regclass('public.idx_marketing_task_comments_task_id_id') is null
     or to_regclass('public.idx_marketing_task_comments_author_id') is null then
    raise exception '0113: thiếu index của marketing_task_comments';
  end if;
end $$;
