-- Lịch: tài liệu đính kèm của sự kiện. Mỗi phần tử là 1 tệp đã tải lên kho file của máy chủ: {name, url, size}
-- (url là đường dẫn máy chủ cấp, vd /files/...; size tính bằng byte, có thể thiếu). Máy chủ kiểm tối đa 20 tệp, tên 1..200 ký tự.
-- Code: lich_su_kien.tep_dinh_kem (db-map.json), khoá JSON `attachments` của object sự kiện; module backend/internal/modules/calendar.
-- Sự kiện cũ nhận '[]' (không có tệp).
-- Kiểm tra trước: cột chưa có (add column báo lỗi nếu đã có -> cả file quay lui).
-- Quay lui: alter table calendar_events drop constraint ck_calendar_events_attachments, drop column attachments;
--   rồi chạy bản server trước khi có tệp đính kèm ở Lịch.

alter table calendar_events
  add column attachments jsonb not null default '[]'::jsonb,
  add constraint ck_calendar_events_attachments check (jsonb_typeof(attachments) = 'array');

comment on column calendar_events.attachments is 'Attached files as a JSON array of {name, url, size}: url is a server file path (e.g. /files/...), size in bytes (optional); at most 20 files, checked by the server.';

-- Xác minh sau
do $$
begin
  if not exists (select 1 from information_schema.columns
      where table_schema = 'public' and table_name = 'calendar_events' and column_name = 'attachments'
        and data_type = 'jsonb' and is_nullable = 'NO') then
    raise exception '0082: thiếu cột calendar_events.attachments (jsonb not null)';
  end if;
  if not exists (select 1 from pg_constraint
      where conrelid = 'public.calendar_events'::regclass and conname = 'ck_calendar_events_attachments') then
    raise exception '0082: thiếu ràng buộc ck_calendar_events_attachments';
  end if;
end $$;
