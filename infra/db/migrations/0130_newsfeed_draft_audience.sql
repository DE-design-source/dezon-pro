-- Nháp được giữ phạm vi đã chọn; nháp cũ chưa chọn phạm vi vẫn hợp lệ.
-- Xóa mềm nháp cũ không được xóa cây phản hồi hay vi phạm ràng buộc.
alter table social_posts drop constraint ck_social_posts_audience;
alter table social_posts add constraint ck_social_posts_audience check (coalesce((
  (status in ('draft', 'deleted') and audience_type is null and audience_ref is null)
  or (audience_type = 'company' and audience_ref is null)
  or (audience_type = 'group' and audience_ref is not null)
), false));
