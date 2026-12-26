-- Việc Marketing: ngày hoàn thành (trang /marketing, tab Hiệu suất tính điểm, số bài, KPI theo ngày này).
--   Việc Đã duyệt / Đã đăng luôn có ngày: lúc nộp bản mới nhất; việc chưa có bản nộp thì lúc lead chuyển sang trạng thái đó.
--   Trạng thái khác thì NULL.
-- Dữ liệu cũ: điền theo lúc nộp bản mới nhất, không có thì lúc đăng, không có nữa thì lần sửa cuối (gần đúng). Không đổi updated_at.
-- Code: mk_cong_viec.hoan_thanh_luc (db-map.json); module backend/internal/modules/marketing.
-- Chạy trước khi khởi động bản server mới; bản server cũ không ghi cột này nên sẽ bị chặn khi duyệt / đăng việc.
-- Kiểm tra trước: có marketing_tasks, marketing_task_submissions; cột chưa có.
-- Xác minh sau: cột, ràng buộc, index có đủ.
-- Quay lui: alter table marketing_tasks drop column completed_at (ràng buộc và index đi theo); rồi chạy bản server trước migration này.

do $$ begin
  if to_regclass('public.marketing_tasks') is null or to_regclass('public.marketing_task_submissions') is null then
    raise exception '0116: thiếu bảng marketing_tasks / marketing_task_submissions (chạy 0110, 0111 trước)';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'marketing_tasks' and column_name = 'completed_at') then
    raise exception '0116: cột marketing_tasks.completed_at đã có';
  end if;
end $$;

alter table marketing_tasks add column completed_at timestamptz;

update marketing_tasks t
   set completed_at = coalesce((select s.submitted_at from marketing_task_submissions s
                                 where s.task_id = t.id order by s.version_no desc limit 1), t.posted_at, t.updated_at)
 where t.status in ('approved', 'posted');

alter table marketing_tasks
  add constraint ck_marketing_tasks_completed_at check ((completed_at is not null) = (status in ('approved', 'posted')));

-- Phục vụ: đọc việc hoàn thành trong kỳ của công ty (marketing/postgres.go: CompletedTasks).
create index idx_marketing_tasks_company_id_completed_at on marketing_tasks (company_id, completed_at) where completed_at is not null;

comment on column marketing_tasks.completed_at is 'Completion time used by performance figures: when the latest version was submitted, or when a lead moved a task without submissions to approved / posted. Set only while status is approved or posted.';

-- Xác minh sau
do $$ begin
  if not exists (select 1 from pg_constraint
                  where conrelid = 'public.marketing_tasks'::regclass and conname = 'ck_marketing_tasks_completed_at') then
    raise exception '0116: thiếu ràng buộc ck_marketing_tasks_completed_at';
  end if;
  if to_regclass('public.idx_marketing_tasks_company_id_completed_at') is null then
    raise exception '0116: thiếu index idx_marketing_tasks_company_id_completed_at';
  end if;
end $$;
