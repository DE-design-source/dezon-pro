-- Loại việc "Buổi quay" của Marketing (chi tiết việc ở trang /marketing): giờ quay, địa điểm, thiết bị mang theo, và trạng thái Đã hủy.
--   marketing_tasks: thêm shoot_time, shoot_place, shoot_items (mã thiết bị trong marketing_items), cancel_reason, cancelled_by,
--   cancelled_by_name, cancelled_at; trạng thái thêm 'cancel' (chỉ buổi quay hủy được, có lý do và người hủy).
-- Code: mk_cong_viec (db-map.json), module backend/internal/modules/marketing.
-- Kiểm tra trước: có marketing_tasks (0110), chưa có cột shoot_time.
-- Xác minh sau: đủ cột và ràng buộc mới.
-- Quay lui: update marketing_tasks set status = 'todo' where status = 'cancel';
--   alter table marketing_tasks drop constraint ck_marketing_tasks_cancel, drop constraint ck_marketing_tasks_status,
--     add constraint ck_marketing_tasks_status check (status in ('todo', 'doing', 'review', 'fix', 'approved', 'posted')),
--     drop column shoot_time, drop column shoot_place, drop column shoot_items, drop column cancel_reason,
--     drop column cancelled_by, drop column cancelled_by_name, drop column cancelled_at;
--   rồi chạy bản server trước migration này (mất giờ quay, địa điểm, thiết bị, lý do hủy đã ghi).

do $$ begin
  if to_regclass('public.marketing_tasks') is null then
    raise exception '0125: thiếu bảng marketing_tasks (chạy 0110 trước)';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'marketing_tasks' and column_name = 'shoot_time') then
    raise exception '0125: cột shoot_time đã có';
  end if;
end $$;

alter table marketing_tasks
  add column shoot_time        text        not null default '',
  add column shoot_place       text        not null default '',
  add column shoot_items       jsonb       not null default '[]'::jsonb,
  add column cancel_reason     text        not null default '',
  add column cancelled_by      uuid,
  add column cancelled_by_name text        not null default '',
  add column cancelled_at      timestamptz,
  add constraint fk_marketing_tasks_cancelled_by foreign key (cancelled_by) references users (id) on delete set null,
  add constraint ck_marketing_tasks_shoot_time check (shoot_time = '' or shoot_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
  add constraint ck_marketing_tasks_shoot_place check (char_length(shoot_place) <= 300),
  add constraint ck_marketing_tasks_shoot_items check (jsonb_typeof(shoot_items) = 'array'),
  drop constraint ck_marketing_tasks_status,
  add constraint ck_marketing_tasks_status check (status in ('todo', 'doing', 'review', 'fix', 'approved', 'posted', 'cancel')),
  add constraint ck_marketing_tasks_cancel check (
    case when status = 'cancel' then cancel_reason <> '' and char_length(cancel_reason) <= 1000 and cancelled_by_name <> '' and cancelled_at is not null
         else cancel_reason = '' and cancelled_by is null and cancelled_by_name = '' and cancelled_at is null end);

-- Phục vụ: khoá ngoại cancelled_by (xoá tài khoản -> SET NULL).
create index idx_marketing_tasks_cancelled_by on marketing_tasks (cancelled_by);

comment on column marketing_tasks.shoot_time is 'Buổi quay: giờ quay HH:MM, rỗng với loại việc khác.';
comment on column marketing_tasks.shoot_place is 'Shoot: place of the shoot (free text, up to 300 characters); empty for other task types.';
comment on column marketing_tasks.shoot_items is 'Shoot: JSON array of marketing_items.id (equipment) brought to the shoot; [] for other task types.';
comment on column marketing_tasks.cancel_reason is 'Why the shoot was cancelled; non-empty exactly when status is cancel.';
comment on column marketing_tasks.cancelled_by is 'Account that cancelled the shoot (users.id); NULL when the account was deleted or the task is not cancelled.';
comment on column marketing_tasks.cancelled_by_name is 'Display name snapshot of the person who cancelled, kept after the account is deleted.';
comment on column marketing_tasks.cancelled_at is 'When the shoot was cancelled (server time); NULL unless status is cancel.';

-- Xác minh sau
do $$ begin
  if (select count(*) from information_schema.columns
       where table_schema = 'public' and table_name = 'marketing_tasks'
         and column_name in ('shoot_time', 'shoot_place', 'shoot_items', 'cancel_reason', 'cancelled_by', 'cancelled_by_name', 'cancelled_at')) <> 7 then
    raise exception '0125: thiếu cột của marketing_tasks';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.marketing_tasks'::regclass
         and conname in ('fk_marketing_tasks_cancelled_by', 'ck_marketing_tasks_shoot_time', 'ck_marketing_tasks_shoot_place',
                         'ck_marketing_tasks_shoot_items', 'ck_marketing_tasks_status', 'ck_marketing_tasks_cancel')) <> 6 then
    raise exception '0125: thiếu ràng buộc của marketing_tasks';
  end if;
end $$;
