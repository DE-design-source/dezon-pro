-- Người làm việc Marketing không có tài khoản (cộng tác viên): gắn dòng người của việc với đúng dòng nhân sự, không ghép theo tên.
--   marketing_task_members.staff_id: chỉ có ở người không có tài khoản; có tài khoản thì dùng user_id.
-- Dữ liệu sửa: dòng cũ không có tài khoản được gắn khi tên khớp đúng MỘT người không có tài khoản của cùng công ty; trùng tên hoặc không
--   thấy thì để trống, vẫn hiện theo tên đã lưu như trước.
-- Code: mk_cong_viec_nguoi.nhan_su_id (db-map.json); module backend/internal/modules/marketing.
-- Kiểm tra trước: có marketing_task_members (0110), marketing_staff (0115); cột mới chưa có.
-- Xác minh sau: cột, ràng buộc, index có đủ; dòng đã gắn cùng công ty với việc.
-- Quay lui: alter table marketing_task_members drop column staff_id (việc của người không có tài khoản trở lại theo tên); rồi chạy bản
--   server trước migration này.

do $$ begin
  if to_regclass('public.marketing_task_members') is null or to_regclass('public.marketing_staff') is null then
    raise exception '0123: thiếu bảng marketing_task_members / marketing_staff (chạy 0110, 0115 trước)';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'marketing_task_members' and column_name = 'staff_id') then
    raise exception '0123: cột marketing_task_members.staff_id đã có';
  end if;
end $$;

alter table marketing_task_members
  add column staff_id bigint,
  add constraint fk_marketing_task_members_staff_id foreign key (staff_id) references marketing_staff (id) on delete set null,
  add constraint ck_marketing_task_members_one_person check (user_id is null or staff_id is null);

update marketing_task_members m
   set staff_id = s.id
  from marketing_tasks t,
       (select company_id, lower(btrim(staff_name)) as name_key, min(id) as id
          from marketing_staff where user_id is null
         group by company_id, lower(btrim(staff_name)) having count(*) = 1) s
 where t.id = m.task_id and m.user_id is null
   and s.company_id = t.company_id and s.name_key = lower(btrim(m.user_name));

-- Phục vụ: khoá ngoại staff_id (xoá dòng nhân sự -> SET NULL), việc của một người không có tài khoản.
create index idx_marketing_task_members_staff_id on marketing_task_members (staff_id);

comment on column marketing_task_members.staff_id is 'Staff row (marketing_staff.id) of a person without an account; NULL for accounts and for old rows whose name matched nobody.';
comment on column marketing_task_members.user_id is 'Assigned account (users.id); NULL for people without an account (see staff_id) or when the account was deleted.';

-- Xác minh sau
do $$ begin
  if (select count(*) from pg_constraint
       where conrelid = 'public.marketing_task_members'::regclass
         and conname in ('fk_marketing_task_members_staff_id', 'ck_marketing_task_members_one_person')) <> 2
     or to_regclass('public.idx_marketing_task_members_staff_id') is null then
    raise exception '0123: thiếu ràng buộc / index của marketing_task_members.staff_id';
  end if;
  if exists (select 1 from marketing_task_members m join marketing_tasks t on t.id = m.task_id join marketing_staff s on s.id = m.staff_id
              where s.company_id <> t.company_id) then
    raise exception '0123: có dòng gắn với nhân sự của công ty khác';
  end if;
end $$;
