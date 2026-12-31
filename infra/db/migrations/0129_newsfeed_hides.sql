-- Ẩn bài viết cá nhân (state riêng của người ẩn, không xoá bài của tác giả, không ảnh hưởng người khác).
--   social_post_hides: 1 dòng / (bài, tài khoản); công ty lấy qua dòng cha social_posts (khai tenant trong db-map.json).
-- Code: nf_an_bai; module backend/internal/modules/newsfeed.
-- Kiểm tra trước: có social_posts, users; bảng mới chưa có.
-- Xác minh sau: bảng, ràng buộc, index có đủ; không sửa dữ liệu hiện có.
-- Quay lui: drop table social_post_hides (mất trạng thái ẩn cá nhân).

do $$ begin
  if to_regclass('public.social_posts') is null or to_regclass('public.users') is null then
    raise exception '0129: thiếu bảng social_posts / users (chạy 0125 trước)';
  end if;
  if to_regclass('public.social_post_hides') is not null then
    raise exception '0129: bảng social_post_hides đã có';
  end if;
end $$;

create table social_post_hides (
  id          bigint       generated always as identity,
  post_id     bigint       not null,
  user_id     uuid         not null,
  created_at  timestamptz  not null default now(),
  constraint pk_social_post_hides primary key (id),
  constraint uq_social_post_hides_post_id_user_id unique (post_id, user_id),
  constraint fk_social_post_hides_post_id foreign key (post_id) references social_posts (id) on delete cascade,
  constraint fk_social_post_hides_user_id foreign key (user_id) references users (id) on delete cascade
);
create index idx_social_post_hides_user_id on social_post_hides (user_id);

comment on table social_post_hides is 'Personal hidden posts per account; company = company of the parent post.';
comment on column social_post_hides.id is 'Primary key (identity).';
comment on column social_post_hides.post_id is 'Hidden post (social_posts.id).';
comment on column social_post_hides.user_id is 'Account that hid the post (users.id).';
comment on column social_post_hides.created_at is 'Hide time.';

do $$ begin
  if (select count(*) from pg_constraint where conrelid = 'public.social_post_hides'::regclass
       and conname in ('pk_social_post_hides', 'uq_social_post_hides_post_id_user_id',
                       'fk_social_post_hides_post_id', 'fk_social_post_hides_user_id')) <> 4 then
    raise exception '0129: thiếu ràng buộc của social_post_hides';
  end if;
  if to_regclass('public.idx_social_post_hides_user_id') is null then
    raise exception '0129: thiếu index idx_social_post_hides_user_id';
  end if;
end $$;
