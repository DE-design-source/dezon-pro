-- Sửa biểu thức CHECK title của workbench_personal_tasks để snapshot pg_dump không in ký tự khoảng trắng thô
-- (tránh trailing whitespace trong infra/db/schema.sql) mà vẫn giữ đúng tập khoảng trắng Unicode của Go strings.TrimSpace
-- như 0126. 0126 đã được áp dụng ở DB thử nên không sửa 0125; migration này thay constraint bằng biểu thức chr().
-- Kiểm tra trước: bảng và constraint cũ tồn tại.
-- Xác minh sau: constraint mới tồn tại, có btrim/chr và không còn ký tự điều khiển thô.
-- Quay lui: tạo lại constraint bằng biểu thức E'...' của 0126 (schema vẫn tương thích app cũ).

do $$ begin
  if to_regclass('public.workbench_personal_tasks') is null then
    raise exception '0127: thiếu bảng workbench_personal_tasks (chạy 0126 trước)';
  end if;
  if not exists (
    select 1 from pg_constraint
    where conrelid = 'public.workbench_personal_tasks'::regclass
      and conname = 'ck_workbench_personal_tasks_title'
  ) then
    raise exception '0127: thiếu constraint ck_workbench_personal_tasks_title';
  end if;
end $$;

alter table workbench_personal_tasks drop constraint ck_workbench_personal_tasks_title;
alter table workbench_personal_tasks add constraint ck_workbench_personal_tasks_title check (
  char_length(title) between 1 and 300
  and char_length(btrim(title,
    chr(9) || chr(10) || chr(11) || chr(12) || chr(13) || chr(32) ||
    chr(133) || chr(160) || chr(5760) ||
    chr(8192) || chr(8193) || chr(8194) || chr(8195) || chr(8196) ||
    chr(8197) || chr(8198) || chr(8199) || chr(8200) || chr(8201) || chr(8202) ||
    chr(8232) || chr(8233) || chr(8239) || chr(8287) || chr(12288)
  )) > 0
);

-- Xác minh sau
do $$ begin
  if not exists (
    select 1 from pg_constraint
    where conrelid = 'public.workbench_personal_tasks'::regclass
      and conname = 'ck_workbench_personal_tasks_title'
  ) then
    raise exception '0127: thiếu constraint ck_workbench_personal_tasks_title sau khi thay';
  end if;
  if not exists (
    select 1 from pg_constraint
    where conrelid = 'public.workbench_personal_tasks'::regclass
      and conname = 'ck_workbench_personal_tasks_title'
      and pg_get_constraintdef(oid) like '%btrim(title%'
      and pg_get_constraintdef(oid) like '%chr(133)%'
  ) then
    raise exception '0127: constraint title không đúng biểu thức trim Unicode';
  end if;
end $$;
