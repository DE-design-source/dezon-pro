-- Duyệt việc Marketing (trang /marketing, tab Nhiệm vụ): lead duyệt hoặc trả lại bản nộp, rồi đánh dấu bài đã đăng.
--   marketing_task_submissions: mỗi bản nộp được xét tối đa 1 lần. decision NULL = chưa xét | 'approved' (kèm stars 1-5) | 'returned' (kèm
--     return_reason). Nội dung đã nộp không sửa lại.
--   marketing_tasks: link bài đăng (mỗi việc 1 bài); việc ở trạng thái posted phải có post_url.
-- Code: mk_ban_nop, mk_cong_viec (db-map.json); module backend/internal/modules/marketing (service_review.go). Chỉ thêm cột, không có bảng
--   mới nên TenantTables giữ nguyên.
-- Kiểm tra trước: có hai bảng (0110, 0111); các cột mới chưa có; chưa việc nào ở trạng thái posted (trước bản này không có cách đăng).
-- Xác minh sau: cột, ràng buộc và index có đủ.
-- Quay lui: lưu lại post_url của các việc posted trước (cột bị xoá), rồi alter table marketing_task_submissions drop column decision, drop column stars, drop column return_reason,
--   drop column reviewed_by, drop column reviewed_by_name, drop column reviewed_at; alter table marketing_tasks drop column post_url,
--   drop column posted_by, drop column posted_by_name, drop column posted_at; rồi chạy bản server trước migration này (mất kết quả duyệt
--   và link bài; việc giữ trạng thái đang có). Muốn chạy lại 0112 thì đưa các việc posted về approved trước, nếu không khối kiểm trước chặn.

do $$ begin
  if to_regclass('public.marketing_tasks') is null or to_regclass('public.marketing_task_submissions') is null then
    raise exception '0112: thiếu bảng marketing_tasks / marketing_task_submissions (chạy 0110, 0111 trước)';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public'
                and ((table_name = 'marketing_task_submissions'
                      and column_name in ('decision', 'stars', 'return_reason', 'reviewed_by', 'reviewed_by_name', 'reviewed_at'))
                  or (table_name = 'marketing_tasks' and column_name in ('post_url', 'posted_by', 'posted_by_name', 'posted_at')))) then
    raise exception '0112: cột duyệt / đăng bài đã có';
  end if;
  if exists (select 1 from marketing_tasks where status = 'posted') then
    raise exception '0112: có việc đang ở trạng thái posted mà chưa có link bài';
  end if;
end $$;

alter table marketing_task_submissions
  add column decision          text,
  add column stars             smallint,
  add column return_reason     text        not null default '',
  add column reviewed_by       uuid,
  add column reviewed_by_name  text        not null default '',
  add column reviewed_at       timestamptz,
  add constraint fk_marketing_task_submissions_reviewed_by foreign key (reviewed_by) references users (id) on delete set null,
  add constraint ck_marketing_task_submissions_decision check (decision in ('approved', 'returned')),
  add constraint ck_marketing_task_submissions_return_reason check (char_length(return_reason) <= 1000),
  add constraint ck_marketing_task_submissions_review check (
    case
      when decision is null then stars is null and return_reason = '' and reviewed_by is null and reviewed_by_name = '' and reviewed_at is null
      when decision = 'approved' then stars is not null and stars between 1 and 5 and return_reason = '' and reviewed_by_name <> '' and reviewed_at is not null
      else stars is null and btrim(return_reason) <> '' and reviewed_by_name <> '' and reviewed_at is not null
    end);
-- Phục vụ: khoá ngoại reviewed_by (xoá tài khoản -> SET NULL).
create index idx_marketing_task_submissions_reviewed_by on marketing_task_submissions (reviewed_by);

alter table marketing_tasks
  add column post_url        text        not null default '',
  add column posted_by       uuid,
  add column posted_by_name  text        not null default '',
  add column posted_at       timestamptz,
  add constraint fk_marketing_tasks_posted_by foreign key (posted_by) references users (id) on delete set null,
  add constraint ck_marketing_tasks_post_url check (char_length(post_url) <= 2000),
  add constraint ck_marketing_tasks_posted check (
    case
      when status = 'posted' then post_url <> '' and posted_by_name <> '' and posted_at is not null
      else post_url = '' and posted_by is null and posted_by_name = '' and posted_at is null
    end);
-- Phục vụ: khoá ngoại posted_by (xoá tài khoản -> SET NULL).
create index idx_marketing_tasks_posted_by on marketing_tasks (posted_by);

comment on table marketing_task_submissions is 'Products submitted for approval of a marketing task, one row per version; the submitted content is never changed, only the review columns are filled once. Company = company of the parent task.';
comment on column marketing_task_submissions.decision is 'Review result of this version: approved | returned; NULL while not reviewed.';
comment on column marketing_task_submissions.stars is 'Rating 1-5 given on approval; NULL otherwise.';
comment on column marketing_task_submissions.return_reason is 'What must be fixed (1-1000 characters) when returned; '''' otherwise.';
comment on column marketing_task_submissions.reviewed_by is 'users.id of the lead who reviewed; NULL when not reviewed or the account was deleted.';
comment on column marketing_task_submissions.reviewed_by_name is 'Display name snapshot of the reviewer; '''' while not reviewed.';
comment on column marketing_task_submissions.reviewed_at is 'When the version was approved or returned (server time).';
comment on column marketing_tasks.post_url is 'Link of the published post (http/https, at most 2000 characters); '''' until status is posted.';
comment on column marketing_tasks.posted_by is 'users.id of the person who marked the task as posted; NULL when not posted or the account was deleted.';
comment on column marketing_tasks.posted_by_name is 'Display name snapshot of the person who marked the task as posted.';
comment on column marketing_tasks.posted_at is 'When the task was marked as posted (server time).';

-- Xác minh sau
do $$ begin
  if (select count(*) from information_schema.columns
       where table_schema = 'public'
         and ((table_name = 'marketing_task_submissions'
               and column_name in ('decision', 'stars', 'return_reason', 'reviewed_by', 'reviewed_by_name', 'reviewed_at'))
           or (table_name = 'marketing_tasks' and column_name in ('post_url', 'posted_by', 'posted_by_name', 'posted_at')))) <> 10 then
    raise exception '0112: thiếu cột duyệt / đăng bài';
  end if;
  if (select count(*) from pg_constraint
       where (conrelid = 'public.marketing_task_submissions'::regclass
              and conname in ('fk_marketing_task_submissions_reviewed_by', 'ck_marketing_task_submissions_decision',
                              'ck_marketing_task_submissions_return_reason', 'ck_marketing_task_submissions_review'))
          or (conrelid = 'public.marketing_tasks'::regclass
              and conname in ('fk_marketing_tasks_posted_by', 'ck_marketing_tasks_post_url', 'ck_marketing_tasks_posted'))) <> 7 then
    raise exception '0112: thiếu ràng buộc duyệt / đăng bài';
  end if;
  if to_regclass('public.idx_marketing_task_submissions_reviewed_by') is null
     or to_regclass('public.idx_marketing_tasks_posted_by') is null then
    raise exception '0112: thiếu index duyệt / đăng bài';
  end if;
end $$;
