-- Tài khoản Dev của Dezon Pro: quản trị hệ thống (role super) có cờ users.is_dev.
-- Dev có mọi quyền của super, trừ: không tạo Super Admin (tài khoản super không phải Dev); không sửa, khoá, mở khoá, xoá, đặt lại mật khẩu,
--   đổi cờ Dev của Super Admin; không đổi Dev thành Super Admin. Chỉ Super Admin (super không phải Dev) bật / tắt cờ Dev.
-- Code: users.la_dev (db-map.json); module users (service_dev.go), auth (SessionActor nạp Actor.Dev).
-- Kiểm tra trước: 0091 đã chạy (users.is_platform_mod); cột is_dev chưa có.
-- Xác minh sau: cột và ràng buộc ck_users_is_dev có, chưa tài khoản nào là Dev.
-- Quay lui: bản server cũ coi Dev là Super Admin thường (mất giới hạn của Dev), nên khoá các tài khoản Dev trước nếu cần, rồi
--     alter table users drop constraint ck_users_is_dev;
--     alter table users drop column is_dev;
--   rồi chạy bản server trước migration này.

do $$ begin
  if not exists (select 1 from information_schema.columns
                  where table_schema = 'public' and table_name = 'users' and column_name = 'is_platform_mod') then
    raise exception '0096: thiếu cột users.is_platform_mod (migration 0091)';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'users' and column_name = 'is_dev') then
    raise exception '0096: cột users.is_dev đã có';
  end if;
end $$;

alter table users add column is_dev boolean not null default false;

-- Dev luôn là quản trị hệ thống: chặn cả khi có lệnh ghi bỏ qua module users.
alter table users add constraint ck_users_is_dev check (not is_dev or role = 'super');

comment on column users.is_dev is 'Dezon Pro developer: a super admin (role super) that cannot create, edit, lock, delete or reset the password of super admins without this flag. Only super admins without this flag may set or clear it.';

-- Xác minh sau
do $$ begin
  if not exists (select 1 from pg_constraint where conname = 'ck_users_is_dev') then
    raise exception '0096: thiếu ràng buộc ck_users_is_dev';
  end if;
  if exists (select 1 from users where is_dev) then
    raise exception '0096: có tài khoản bị đánh dấu Dev ngoài ý muốn';
  end if;
end $$;
