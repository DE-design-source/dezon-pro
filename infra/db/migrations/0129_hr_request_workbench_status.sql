-- Phân loại trạng thái đơn HR cho bộ lọc server-side của Bàn làm việc (Workbench).
--   workbench_status là cột dẫn xuất (GENERATED ALWAYS ... STORED) từ approval_steps:
--     unknown   = thiếu/không phải mảng, phần tử không phải object, thiếu state/chuỗi hoặc state lạ
--     rejected  = mọi bước hợp lệ và có ít nhất một bước rejected
--     pending   = mọi bước hợp lệ, không rejected, có active hoặc waiting
--     approved  = mọi bước hợp lệ và đều done
--   Không lưu bản sao approval_steps; DB tự tính lại khi bước duyệt thay đổi. Cột không nhận ghi từ client/module.
--   Index phục vụ danh sách của tôi lọc status trước limit/cursor (hr/workbench.go):
--     (employee_id, workbench_status, created_at DESC, id DESC) và (employee_id, created_at DESC, id DESC).
-- Kiểm tra trước: có hr_requests; hàm/cột/ràng buộc/index chưa tồn tại.
-- Xác minh sau: hàm, cột generated stored, CHECK và 2 index đúng; thử phân loại các ca mẫu.
-- Quay lui: app cũ vẫn chạy trên schema mở rộng; nếu buộc bỏ thì
--   drop index idx_hr_requests_employee_created_id;
--   drop index idx_hr_requests_employee_workbench_status_created_id;
--   alter table hr_requests drop constraint ck_hr_requests_workbench_status;
--   alter table hr_requests drop column workbench_status;
--   drop function public.hr_request_workbench_status(jsonb);
--   (mất trạng thái dẫn xuất phục vụ lọc; bản thân approval_steps không đổi).

do $$ begin
  if to_regclass('public.hr_requests') is null then
    raise exception '0129: thiếu bảng hr_requests (chạy 0025 trước)';
  end if;
  if to_regprocedure('public.hr_request_workbench_status(jsonb)') is not null then
    raise exception '0129: hàm hr_request_workbench_status(jsonb) đã tồn tại';
  end if;
  if exists (
    select 1 from information_schema.columns
    where table_schema = 'public' and table_name = 'hr_requests' and column_name = 'workbench_status'
  ) then
    raise exception '0129: cột hr_requests.workbench_status đã tồn tại';
  end if;
  if to_regclass('public.idx_hr_requests_employee_workbench_status_created_id') is not null
     or to_regclass('public.idx_hr_requests_employee_created_id') is not null then
    raise exception '0129: index Workbench của hr_requests đã tồn tại';
  end if;
end $$;

create function public.hr_request_workbench_status(steps jsonb)
returns text
language sql
immutable
parallel safe
as $$
  select case
    when jsonb_typeof(steps) is distinct from 'array' or jsonb_array_length(steps) = 0 then 'unknown'
    when exists (
      select 1 from jsonb_array_elements(steps) as e(v)
      where jsonb_typeof(e.v) is distinct from 'object'
         or jsonb_typeof(e.v -> 'state') is distinct from 'string'
         or (e.v ->> 'state') not in ('done', 'active', 'waiting', 'rejected')
    ) then 'unknown'
    when exists (
      select 1 from jsonb_array_elements(steps) as e(v)
      where e.v ->> 'state' = 'rejected'
    ) then 'rejected'
    when exists (
      select 1 from jsonb_array_elements(steps) as e(v)
      where e.v ->> 'state' in ('active', 'waiting')
    ) then 'pending'
    else 'approved'
  end
$$;

comment on function public.hr_request_workbench_status(jsonb) is 'Derives Workbench status of an HR request approval_steps JSONB; returns pending/approved/rejected/unknown. Immutable because classification depends only on the JSONB value.';

alter table public.hr_requests
  add column workbench_status text
  generated always as (public.hr_request_workbench_status(approval_steps)) stored;

alter table public.hr_requests
  add constraint ck_hr_requests_workbench_status
  check (workbench_status in ('pending', 'approved', 'rejected', 'unknown'));

create index idx_hr_requests_employee_workbench_status_created_id
  on public.hr_requests (employee_id, workbench_status, created_at desc, id desc);

create index idx_hr_requests_employee_created_id
  on public.hr_requests (employee_id, created_at desc, id desc);

comment on column public.hr_requests.workbench_status is 'Generated Workbench status from approval_steps (pending/approved/rejected/unknown); used for server-side filtering before pagination.';

do $$ begin
  if to_regprocedure('public.hr_request_workbench_status(jsonb)') is null then
    raise exception '0129: thiếu hàm hr_request_workbench_status';
  end if;
  if not exists (
    select 1 from information_schema.columns
    where table_schema = 'public' and table_name = 'hr_requests' and column_name = 'workbench_status'
  ) then
    raise exception '0129: thiếu cột workbench_status';
  end if;
  if not exists (
    select 1 from pg_attribute
    where attrelid = 'public.hr_requests'::regclass and attname = 'workbench_status'
      and attgenerated = 's' and not attisdropped
  ) then
    raise exception '0129: workbench_status phải là cột generated stored';
  end if;
  if not exists (
    select 1 from pg_constraint
    where conrelid = 'public.hr_requests'::regclass
      and conname = 'ck_hr_requests_workbench_status' and contype = 'c'
  ) then
    raise exception '0129: thiếu CHECK workbench_status';
  end if;
  if to_regclass('public.idx_hr_requests_employee_workbench_status_created_id') is null
     or to_regclass('public.idx_hr_requests_employee_created_id') is null then
    raise exception '0129: thiếu index Workbench hr_requests';
  end if;
  if public.hr_request_workbench_status('[{"state":"done"},{"state":"done"}]'::jsonb) <> 'approved'
     or public.hr_request_workbench_status('[{"state":"active"}]'::jsonb) <> 'pending'
     or public.hr_request_workbench_status('[{"state":"active"},{"state":"rejected"}]'::jsonb) <> 'rejected'
     or public.hr_request_workbench_status('[{"state":"bogus"}]'::jsonb) <> 'unknown'
     or public.hr_request_workbench_status('["x"]'::jsonb) <> 'unknown'
     or public.hr_request_workbench_status('[]'::jsonb) <> 'unknown' then
    raise exception '0129: phân loại workbench_status sai ca mẫu';
  end if;
end $$;
