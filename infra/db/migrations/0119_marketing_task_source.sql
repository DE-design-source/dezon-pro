-- Nhập việc cũ của phòng Marketing từ Lark: đánh dấu nguồn để chạy lại không tạo trùng, và cho việc nhập được ở trạng thái
--   Đã đăng dù không có link bài (Lark không lưu link). Việc tạo trên app vẫn bắt buộc có link.
-- Dữ liệu chèn: không (lệnh backend/cmd/marketing-import chèn).
-- Code: cột ma_nguon của mk_cong_viec (db-map.json); module backend/internal/modules/marketing.
-- Kiểm tra trước: có marketing_tasks với ck_marketing_tasks_posted (0112); cột source_ref chưa có.
-- Xác minh sau: cột, ràng buộc có đủ.
-- Quay lui: phải xoá việc đã nhập trước (delete from marketing_tasks where source_ref is not null), rồi drop column source_ref
--   (mất cả uq_marketing_tasks_company_id_source_ref) và tạo lại ck_marketing_tasks_posted như 0112.

do $$ begin
  if not exists (select 1 from pg_constraint where conrelid = 'public.marketing_tasks'::regclass and conname = 'ck_marketing_tasks_posted') then
    raise exception '0119: thiếu ck_marketing_tasks_posted (chạy 0112 trước)';
  end if;
  if exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'marketing_tasks' and column_name = 'source_ref') then
    raise exception '0119: cột source_ref đã có';
  end if;
end $$;

alter table marketing_tasks
  add column source_ref text,
  add constraint uq_marketing_tasks_company_id_source_ref unique (company_id, source_ref),
  add constraint ck_marketing_tasks_source_ref check (source_ref <> ''),
  drop constraint ck_marketing_tasks_posted,
  add constraint ck_marketing_tasks_posted check (
    case when status = 'posted' then (post_url <> '' or source_ref is not null) and posted_by_name <> '' and posted_at is not null
         else post_url = '' and posted_by is null and posted_by_name = '' and posted_at is null end);

comment on column marketing_tasks.source_ref is 'Id of the task in the system it was imported from (lark:<id>), NULL for tasks created in the app. Only imported tasks may be posted without a link.';

-- Xác minh sau
do $$ begin
  if (select count(*) from pg_constraint
       where conrelid = 'public.marketing_tasks'::regclass
         and conname in ('uq_marketing_tasks_company_id_source_ref', 'ck_marketing_tasks_source_ref', 'ck_marketing_tasks_posted')) <> 3 then
    raise exception '0119: thiếu ràng buộc của marketing_tasks';
  end if;
end $$;
