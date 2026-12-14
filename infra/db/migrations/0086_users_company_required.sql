-- Mọi tài khoản phải thuộc 1 công ty (kể cả super): không còn tài khoản "chưa gán công ty".
-- Tài khoản đang rỗng công ty được gán về công ty chính: công ty mã 'dezon'; không có thì công ty duy nhất đang có;
--   nhiều công ty mà không có 'dezon' thì dừng (chọn tay công ty chính, đặt code = 'dezon' rồi chạy lại).
-- Super giữ nguyên is_active. Tài khoản KHÔNG phải super bị khoá (is_active = false): trước đây chúng không đăng nhập được,
--   nay admin xem lại rồi mở khoá (hoặc chuyển công ty).
-- Code: users.cong_ty_id (db-map.json); máy chủ chặn gỡ công ty ở backend/internal/modules/users (AdminUpdateUser, msgCtRequired).
-- Kiểm tra trước: bảng users, companies có; còn tài khoản rỗng công ty thì chọn được công ty chính; gán xong không trùng (company_id, username).
-- Xác minh sau: users.company_id NOT NULL.
-- Quay lui (cách 1): lấy danh sách trong NOTICE "0086: đã gán ..." (mỗi mục username [role, is_active cũ]) rồi chạy
--     alter table users alter column company_id drop not null;
--     update users set company_id = null, is_active = <is_active cũ> where username = '<username>';   -- từng tài khoản trong danh sách
-- Quay lui (cách 2): khôi phục bản sao lưu database do infra/deploy/deploy.sh tạo ngay trước bước migration (infra/scripts/restore-db.sh).

do $$
declare
  v_main uuid;
  v_n    int;
  v_dup  text;
  v_list text;
begin
  if to_regclass('public.users') is null or to_regclass('public.companies') is null then
    raise exception '0086: thiếu bảng users hoặc companies';
  end if;
  if exists (select 1 from users where company_id is null) then
    select id into v_main from companies where code = 'dezon';
    if v_main is null then
      select count(*) into v_n from companies;
      if v_n = 0 then
        raise exception '0086: còn tài khoản chưa có công ty mà chưa có công ty nào để gán về';
      elsif v_n > 1 then
        raise exception '0086: có % công ty mà không có công ty mã ''dezon'': đặt code = ''dezon'' cho công ty chính rồi chạy lại', v_n;
      end if;
      select id into v_main from companies;
    end if;
    select string_agg(u.username, ', ' order by u.username) into v_dup
      from users u
     where u.company_id is null
       and exists (select 1 from users o where o.company_id = v_main and o.username = u.username);
    if v_dup is not null then
      raise exception '0086: tài khoản trùng tên đăng nhập với công ty chính, đổi tên trước rồi chạy lại: %', v_dup;
    end if;
    select string_agg(format('%s [%s, is_active cũ = %s]', username, role, is_active), ', ' order by username) into v_list
      from users where company_id is null;
    update users
       set company_id = v_main,
           is_active = case when role = 'super' then is_active else false end
     where company_id is null;
    raise notice '0086: đã gán về công ty % (tài khoản không phải super bị khoá): %', v_main, v_list;
  end if;
end $$;

alter table users alter column company_id set not null;

comment on column users.company_id is 'Company the user belongs to; required for every account, super included (migration 0086).';

do $$ begin
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'users' and column_name = 'company_id' and is_nullable = 'YES') then
    raise exception '0086: users.company_id vẫn cho phép rỗng';
  end if;
end $$;
