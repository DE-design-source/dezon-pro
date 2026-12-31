-- Bài hỏi đáp: người hỏi chọn 1 bình luận làm câu trả lời đúng.
--   social_posts.answer_comment_id: soft reference tới social_comments.id cùng bài/công ty (service kiểm cùng post/tenant).
-- Code: nf_bai_viet.binh_luan_tra_loi_id (db-map.json); module backend/internal/modules/newsfeed.
-- Kiểm tra trước: có social_posts, social_comments (0125); cột mới chưa có.
-- Xác minh sau: cột, ràng buộc, index có đủ; không sửa/xoá dữ liệu hiện có.
-- Quay lui: alter table social_posts drop column answer_comment_id (mất lựa chọn câu trả lời đã lưu).

do $$ begin
  if to_regclass('public.social_posts') is null or to_regclass('public.social_comments') is null then
    raise exception '0127: thiếu bảng social_posts / social_comments (chạy 0125 trước)';
  end if;
  if exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'social_posts' and column_name = 'answer_comment_id') then
    raise exception '0127: cột social_posts.answer_comment_id đã có';
  end if;
end $$;

alter table social_posts
  add column answer_comment_id bigint,
  add constraint fk_social_posts_answer_comment_id foreign key (answer_comment_id) references social_comments (id) on delete set null;

create index idx_social_posts_answer_comment_id on social_posts (answer_comment_id);

comment on column social_posts.answer_comment_id is 'Chosen answer comment (social_comments.id) for a question post; service verifies same post/company; NULL when none.';

-- Xác minh sau
do $$ begin
  if (select count(*) from information_schema.columns
       where table_schema = 'public' and table_name = 'social_posts' and column_name = 'answer_comment_id') <> 1 then
    raise exception '0127: thiếu cột answer_comment_id';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.social_posts'::regclass and conname = 'fk_social_posts_answer_comment_id') <> 1 then
    raise exception '0127: thiếu ràng buộc fk_social_posts_answer_comment_id';
  end if;
  if to_regclass('public.idx_social_posts_answer_comment_id') is null then
    raise exception '0127: thiếu index idx_social_posts_answer_comment_id';
  end if;
end $$;
