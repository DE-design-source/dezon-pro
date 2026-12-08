-- Lịch (trang /lich): sự kiện của công ty + khách mời. Mỗi sự kiện có người tạo (chỉ người tạo sửa / xoá), ngày, giờ bắt đầu /
-- kết thúc dạng 'HH:MM' ('' khi cả ngày), lặp lại theo ngày / tuần / tháng, link họp video do máy chủ sinh, phòng họp.
-- Khách mời: tài khoản cùng công ty (user_id) hoặc khách bên ngoài (chỉ tên + email), mỗi khách 1 câu trả lời.
-- Code: lich_su_kien (calendar_events, thuộc công ty, TenantTables), lich_khach_moi (calendar_event_guests, bảng con không có
-- company_id: công ty xét qua dòng cha calendar_events, khai tenant trong db-map.json); module backend/internal/modules/calendar.
-- Kiểm tra trước: hai bảng chưa tồn tại.
-- Quay lui: drop table calendar_event_guests; drop table calendar_events; rồi chạy bản server trước khi có module Lịch
-- (bản có module Lịch thiếu bảng sẽ báo lỗi khi mở trang Lịch, các trang khác vẫn chạy).

do $$ begin
  if to_regclass('public.calendar_events') is not null then
    raise exception '0081: bảng calendar_events đã có';
  end if;
  if to_regclass('public.calendar_event_guests') is not null then
    raise exception '0081: bảng calendar_event_guests đã có';
  end if;
end $$;

create table calendar_events (
  id                bigint      generated always as identity,
  company_id        uuid        not null,
  title             text        not null,
  description       text        not null default '',
  event_date        date        not null,
  start_time        text        not null default '',
  end_time          text        not null default '',
  is_all_day        boolean     not null default false,
  color             text        not null default '',
  calendar_key      text        not null default 'me',
  recurrence        text        not null default 'none',
  meeting_provider  text        not null default 'none',
  meeting_url       text        not null default '',
  room              text        not null default '',
  guest_permission  text        not null default 'invite',
  created_by        uuid,
  created_by_name   text        not null default '',
  created_at        timestamptz not null default now(),
  updated_at        timestamptz not null default now(),
  constraint pk_calendar_events primary key (id),
  constraint fk_calendar_events_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_calendar_events_created_by foreign key (created_by) references users (id) on delete set null,
  constraint ck_calendar_events_title check (title <> '' and char_length(title) <= 300),
  constraint ck_calendar_events_description check (char_length(description) <= 5000),
  constraint ck_calendar_events_start_time check (start_time = '' or start_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
  constraint ck_calendar_events_end_time check (end_time = '' or end_time = '24:00' or end_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
  constraint ck_calendar_events_start_time_end_time check (start_time = '' or end_time = '' or end_time > start_time),
  constraint ck_calendar_events_color check (color = '' or color ~ '^#[0-9A-Fa-f]{6}$'),
  constraint ck_calendar_events_calendar_key check (calendar_key in ('me', 'qs', 'finance', 'project', 'hr')),
  constraint ck_calendar_events_recurrence check (recurrence in ('none', 'daily', 'weekly', 'monthly')),
  constraint ck_calendar_events_meeting_provider check (meeting_provider in ('none', 'google', 'lark')),
  constraint ck_calendar_events_room check (char_length(room) <= 200),
  constraint ck_calendar_events_guest_permission check (guest_permission in ('invite', 'see_guests', 'view_only'))
);
-- Phục vụ: đọc sự kiện của công ty trong khoảng ngày (calendar/postgres.go: ListEvents, Busy).
create index idx_calendar_events_company_id_event_date on calendar_events (company_id, event_date);
-- Phục vụ: sự kiện do 1 tài khoản tạo + khoá ngoại created_by (xoá tài khoản -> SET NULL).
create index idx_calendar_events_created_by on calendar_events (created_by);

comment on table calendar_events is 'Calendar events of a company (Calendar page). Only the creator may edit or delete an event; invited guests are in calendar_event_guests.';
comment on column calendar_events.id is 'Primary key (identity).';
comment on column calendar_events.company_id is 'Owning company (tenant).';
comment on column calendar_events.title is 'Event title (1-300 characters).';
comment on column calendar_events.description is 'Free-text description ('''' when empty, at most 5000 characters).';
comment on column calendar_events.event_date is 'Date of the event; for recurring events, the date of the first occurrence.';
comment on column calendar_events.start_time is 'Start time as HH:MM (00:00-23:59), '''' for all-day events.';
comment on column calendar_events.end_time is 'End time as HH:MM or ''24:00'' (end of day), '''' for all-day events; later than start_time when both are set.';
comment on column calendar_events.is_all_day is 'True = all-day event (no start / end time).';
comment on column calendar_events.color is 'Display color #RRGGBB, '''' = color of the calendar.';
comment on column calendar_events.calendar_key is 'Calendar the event belongs to: me, qs, finance, project, hr.';
comment on column calendar_events.recurrence is 'Repeat rule: none, daily, weekly, monthly (same day of month; months without that day are skipped).';
comment on column calendar_events.meeting_provider is 'Video meeting provider: none, google, lark.';
comment on column calendar_events.meeting_url is 'Video meeting link generated by the server ('''' when none).';
comment on column calendar_events.room is 'Meeting room name ('''' when none, at most 200 characters).';
comment on column calendar_events.guest_permission is 'What guests may do: invite (invite others), see_guests (see the guest list), view_only.';
comment on column calendar_events.created_by is 'users.id of the creator; NULL when the account was deleted.';
comment on column calendar_events.created_by_name is 'Display name snapshot of the creator.';
comment on column calendar_events.created_at is 'Creation time.';
comment on column calendar_events.updated_at is 'Last change time; used as the version for optimistic concurrency (409 on mismatch).';

create table calendar_event_guests (
  id           bigint      generated always as identity,
  event_id     bigint      not null,
  user_id      uuid,
  guest_name   text        not null,
  guest_email  text        not null default '',
  is_external  boolean     not null default false,
  response     text        not null default 'pending',
  created_at   timestamptz not null default now(),
  constraint pk_calendar_event_guests primary key (id),
  constraint fk_calendar_event_guests_event_id foreign key (event_id) references calendar_events (id) on delete cascade,
  constraint fk_calendar_event_guests_user_id foreign key (user_id) references users (id) on delete cascade,
  constraint uq_calendar_event_guests_event_id_user_id unique (event_id, user_id),
  constraint ck_calendar_event_guests_guest_name check (guest_name <> ''),
  constraint ck_calendar_event_guests_response check (response in ('pending', 'yes', 'no', 'maybe'))
);
-- Khoá unique (event_id, user_id) phục vụ đọc khách của 1 sự kiện (calendar/postgres.go).
-- Phục vụ: sự kiện 1 tài khoản được mời + khoá ngoại user_id (xoá tài khoản).
create index idx_calendar_event_guests_user_id on calendar_event_guests (user_id);

comment on table calendar_event_guests is 'Guests invited to a calendar event: an account of the same company (user_id) or an external guest (name + email). Company = company of the parent event.';
comment on column calendar_event_guests.id is 'Primary key (identity).';
comment on column calendar_event_guests.event_id is 'Parent event (calendar_events.id); deleting the event deletes its guests.';
comment on column calendar_event_guests.user_id is 'Invited account (users.id); NULL = external guest.';
comment on column calendar_event_guests.guest_name is 'Display name of the guest (snapshot for accounts).';
comment on column calendar_event_guests.guest_email is 'Email of the guest ('''' when unknown).';
comment on column calendar_event_guests.is_external is 'True = guest outside the company (no account).';
comment on column calendar_event_guests.response is 'Guest answer: pending, yes, no, maybe.';
comment on column calendar_event_guests.created_at is 'When the guest was added.';

-- Xác minh sau
do $$
begin
  if to_regclass('public.calendar_events') is null then
    raise exception '0081: thiếu bảng calendar_events';
  end if;
  if to_regclass('public.calendar_event_guests') is null then
    raise exception '0081: thiếu bảng calendar_event_guests';
  end if;
  if to_regclass('public.idx_calendar_events_company_id_event_date') is null then
    raise exception '0081: thiếu index idx_calendar_events_company_id_event_date';
  end if;
  if not exists (select 1 from pg_constraint where conname = 'uq_calendar_event_guests_event_id_user_id') then
    raise exception '0081: thiếu ràng buộc uq_calendar_event_guests_event_id_user_id';
  end if;
  if not exists (select 1 from pg_constraint where conname = 'ck_calendar_events_start_time_end_time') then
    raise exception '0081: thiếu ràng buộc ck_calendar_events_start_time_end_time';
  end if;
end $$;
