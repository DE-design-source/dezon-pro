-- Chat: danh tính tạo trước bởi Newsfeed (quan hệ bạn bè dùng chung) chưa hoàn tất onboarding Chat.
-- - chat_users.onboarding_pending: true = danh tính mới được Newsfeed provision, chưa đăng nhập Chat lần đầu.
--   Lần DezonLogin đầu tiên chạy auto-friend đồng nghiệp đúng một lần trong cùng transaction/lock rồi đặt false.
--   Mặc định false: mọi danh tính lịch sử (trước migration) coi như đã onboarding, không tự kết bạn lại.
-- - chat_friend_suppressions: cặp (user_low, user_high) đã từ chối / hủy lời mời / hủy kết bạn / chặn trước khi
--   hoàn tất onboarding; onboarding bỏ qua cặp này để không hồi sinh quan hệ. Bảng chỉ lưu cặp ID, không tạo graph bạn bè thứ hai.
-- Code: backend/internal/modules/chat (service_dezon.go, service_contacts.go, service_friend_port.go); db-map.json.
-- Kiểm tra trước: đã có chat_users / chat_friendships; chưa có cột/bảng mới.
-- Xác minh sau: cột, bảng, ràng buộc, index có đủ; không sửa dữ liệu quan hệ hiện có.
-- Quay lui: drop table chat_friend_suppressions; alter table chat_users drop column onboarding_pending;
--   chỉ an toàn khi không còn identity đang onboarding_pending hoặc chấp nhận mất marker (danh tính đó sẽ bỏ qua onboarding).
--   Không chạy code Chat cũ khi đã có identity onboarding_pending: bản cũ thấy row đã tồn tại và bỏ qua auto-friend.

do $$ begin
  if to_regclass('public.chat_users') is null or to_regclass('public.chat_friendships') is null then
    raise exception '0131: thiếu bảng chat_users / chat_friendships';
  end if;
  if exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'chat_users' and column_name = 'onboarding_pending') then
    raise exception '0131: cột chat_users.onboarding_pending đã có';
  end if;
  if to_regclass('public.chat_friend_suppressions') is not null then
    raise exception '0131: bảng chat_friend_suppressions đã có';
  end if;
end $$;

alter table chat_users add column onboarding_pending boolean not null default false;

comment on column chat_users.onboarding_pending is 'True = identity provisioned by Newsfeed before first Chat login; first DezonLogin runs colleague auto-friend once (respecting existing block/pending/accepted and chat_friend_suppressions) then clears it. False = legacy or already onboarded identity.';

create table chat_friend_suppressions (
  user_low   bigint      not null,
  user_high  bigint      not null,
  created_at timestamptz not null default now(),
  constraint pk_chat_friend_suppressions primary key (user_low, user_high),
  constraint ck_chat_friend_suppressions_order check (user_low < user_high),
  constraint fk_chat_friend_suppressions_user_low foreign key (user_low) references chat_users (id) on delete cascade,
  constraint fk_chat_friend_suppressions_user_high foreign key (user_high) references chat_users (id) on delete cascade
);

comment on table chat_friend_suppressions is 'Canonical pairs that must not be auto-friended when a Newsfeed-provisioned chat_users identity completes Chat onboarding; set when a pair is rejected/cancelled/unfriended/blocked.';

do $$ begin
  if not exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'chat_users' and column_name = 'onboarding_pending') then
    raise exception '0131: thiếu chat_users.onboarding_pending';
  end if;
  if (select count(*) from pg_constraint where conrelid = 'public.chat_friend_suppressions'::regclass
       and conname in ('pk_chat_friend_suppressions', 'ck_chat_friend_suppressions_order',
                       'fk_chat_friend_suppressions_user_low', 'fk_chat_friend_suppressions_user_high')) <> 4 then
    raise exception '0131: thiếu ràng buộc của chat_friend_suppressions';
  end if;
end $$;
