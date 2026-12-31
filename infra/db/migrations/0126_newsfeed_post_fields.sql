-- Bổ sung trường bài viết cho UI Newsfeed (tiêu đề, nền, địa điểm, cảm xúc, ghim, tiêu điểm) và tên tệp media.
--   social_posts: title, background, location, feeling, pinned, featured.
--   social_media: file_name (tên gốc để hiển thị/tải; không phải đường dẫn kho).
-- Code: nf_bai_viet (tieu_de, nen, dia_diem, cam_xuc, ghim, tieu_diem), nf_media (ten_tep); db-map.json.
-- Kiểm tra trước: có social_posts, social_media (0125); các cột mới chưa có.
-- Xác minh sau: cột, ràng buộc, index có đủ; không sửa/xoá dữ liệu hiện có.
-- Quay lui: alter table social_posts drop column ...; alter table social_media drop column file_name (mất dữ liệu các cột mới).

do $$ begin
  if to_regclass('public.social_posts') is null or to_regclass('public.social_media') is null then
    raise exception '0126: thiếu bảng social_posts / social_media (chạy 0125 trước)';
  end if;
  if exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'social_posts' and column_name = 'pinned')
     or exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'social_media' and column_name = 'file_name') then
    raise exception '0126: cột mới đã có';
  end if;
end $$;

alter table social_posts
  add column title       text    not null default '',
  add column background  text    not null default '',
  add column location    text    not null default '',
  add column feeling     text    not null default '',
  add column pinned      boolean not null default false,
  add column featured    boolean not null default false,
  add constraint ck_social_posts_title check (char_length(title) <= 300),
  add constraint ck_social_posts_background check (char_length(background) <= 40),
  add constraint ck_social_posts_location check (char_length(location) <= 120),
  add constraint ck_social_posts_feeling check (char_length(feeling) <= 60);

alter table social_media
  add column file_name text not null default '',
  add constraint ck_social_media_file_name check (char_length(file_name) <= 255);

-- Phục vụ: danh sách tiêu điểm / bài ghim (newsfeed/postgres.go: Highlights).
create index idx_social_posts_highlights on social_posts (company_id, created_at desc, id desc)
  where status = 'published' and deleted_at is null and (pinned or featured);

comment on column social_posts.title is 'Optional title (at most 300 characters).';
comment on column social_posts.background is 'Post background key for text-only posts (at most 40 characters; empty when none).';
comment on column social_posts.location is 'Optional location text (at most 120 characters).';
comment on column social_posts.feeling is 'Optional feeling text (at most 60 characters).';
comment on column social_posts.pinned is 'Pinned to top/highlights; always subject to current ACL.';
comment on column social_posts.featured is 'Editorial highlight; always subject to current ACL.';
comment on column social_media.file_name is 'Original client file name for display/download (sanitized; never a storage path).';

-- Xác minh sau
do $$ begin
  if (select count(*) from information_schema.columns
       where table_schema = 'public' and table_name = 'social_posts'
         and column_name in ('title', 'background', 'location', 'feeling', 'pinned', 'featured')) <> 6 then
    raise exception '0126: thiếu cột mới của social_posts';
  end if;
  if (select count(*) from information_schema.columns
       where table_schema = 'public' and table_name = 'social_media' and column_name = 'file_name') <> 1 then
    raise exception '0126: thiếu cột file_name của social_media';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.social_posts'::regclass
         and conname in ('ck_social_posts_title', 'ck_social_posts_background', 'ck_social_posts_location', 'ck_social_posts_feeling')) <> 4 then
    raise exception '0126: thiếu ràng buộc mới của social_posts';
  end if;
  if to_regclass('public.idx_social_posts_highlights') is null then
    raise exception '0126: thiếu index idx_social_posts_highlights';
  end if;
end $$;
