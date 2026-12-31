-- Phân loại phòng ban cho việc cá nhân Bàn làm việc (Workbench).
--   workbench_personal_tasks.department_id: tham chiếu mềm tới hr_org_units.id (cùng công ty lấy từ
--   phiên); không đặt FK vì khác module và vòng đời xoá/lưu trữ HR chưa chốt. Không lưu bản sao tên:
--   API chỉ trả department khi nguồn HR còn cho phép đọc đơn vị đó, tránh lộ tên sau khi xoá/thu hồi quyền.
--   Giá trị nullable để việc cũ và việc không chọn phòng ban tiếp tục hợp lệ.
-- Kiểm tra trước: có bảng workbench_personal_tasks; cột chưa tồn tại.
-- Xác minh sau: cột + CHECK đúng.
-- Quay lui: app cũ vẫn chạy trên schema mở rộng; nếu cần bỏ cột thì
--   alter table workbench_personal_tasks drop column department_id (mất liên kết phòng ban của việc).

do $$ begin
  if to_regclass('public.workbench_personal_tasks') is null then
    raise exception '0129: thiếu bảng workbench_personal_tasks (chạy 0125 trước)';
  end if;
  if exists (
    select 1 from information_schema.columns
    where table_schema = 'public' and table_name = 'workbench_personal_tasks' and column_name = 'department_id'
  ) then
    raise exception '0129: cột department_id đã tồn tại';
  end if;
end $$;

alter table workbench_personal_tasks
  add column department_id bigint;

alter table workbench_personal_tasks
  add constraint ck_workbench_personal_tasks_department_id
  check (department_id is null or department_id > 0);

comment on column workbench_personal_tasks.department_id is 'Optional soft reference to hr_org_units.id within the same company; name is resolved from HR only while the actor may see that department.';

do $$ begin
  if not exists (
    select 1 from information_schema.columns
    where table_schema = 'public' and table_name = 'workbench_personal_tasks' and column_name = 'department_id'
  ) then
    raise exception '0129: thiếu cột department_id';
  end if;
  if not exists (
    select 1 from pg_constraint
    where conrelid = 'public.workbench_personal_tasks'::regclass
      and conname = 'ck_workbench_personal_tasks_department_id'
      and contype = 'c'
  ) then
    raise exception '0129: thiếu CHECK department_id';
  end if;
end $$;
