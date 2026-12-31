-- Thông báo: khoá chống trùng để worker outbox ghi idempotent (retry không nhân đôi thông báo).
--   notifications.dedupe_key nullable; unique (user_id, dedupe_key) where dedupe_key is not null.
-- Không sửa semantics thông báo cũ (dòng cũ dedupe_key NULL, không bị ràng buộc).
-- Kiểm tra trước: có bảng notifications; cột mới chưa có.
-- Xác minh sau: cột + unique index có đủ; không mất dữ liệu cũ.
-- Quay lui: drop index, alter table notifications drop column dedupe_key (mất khoá chống trùng của thông báo mới).

do $$ begin
  if to_regclass('public.notifications') is null then
    raise exception '0128: thiếu bảng notifications';
  end if;
  if exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'notifications' and column_name = 'dedupe_key') then
    raise exception '0128: cột notifications.dedupe_key đã có';
  end if;
end $$;

alter table notifications add column dedupe_key text;

create unique index uq_notifications_user_id_dedupe_key on notifications (user_id, dedupe_key)
  where dedupe_key is not null;

comment on column notifications.dedupe_key is 'Optional idempotency key for outbox-created notifications; unique per recipient when not null.';

do $$ begin
  if (select count(*) from information_schema.columns
       where table_schema = 'public' and table_name = 'notifications' and column_name = 'dedupe_key') <> 1 then
    raise exception '0128: thiếu cột notifications.dedupe_key';
  end if;
  if to_regclass('public.uq_notifications_user_id_dedupe_key') is null then
    raise exception '0128: thiếu index uq_notifications_user_id_dedupe_key';
  end if;
end $$;
