-- IT report: lưu thông tin người tạo yêu cầu (tài khoản đăng nhập bấm gửi / tạo) tại thời điểm tạo để hiển thị và giữ lịch sử
-- kể cả khi tài khoản bị xoá / đổi username. created_by (UUID) vẫn giữ cho phân quyền; 3 cột dưới là snapshot hiển thị.
-- Yêu cầu cũ được điền lại từ bảng users theo created_by (tài khoản đã xoá thì để rỗng -> giao diện hiện "Không rõ").
-- Code: it_tickets.creator_name / creator_username / creator_department trong db-map.json; module backend/internal/modules/it
--   (service.go: creatorInfo, ticketOut; RenameUsername cập nhật creator_username).
-- Kiểm tra trước: bảng it_tickets có; 3 cột chưa có.
-- Xác minh sau: 3 cột tồn tại + kiểu text not null default ''; các dòng có created_by khớp users đã được điền creator_username.
-- Quay lui: alter table it_tickets drop column creator_department, drop column creator_username, drop column creator_name;
--   rồi chạy bản server trước migration này (ticketOut không còn đọc 3 cột; dữ liệu yêu cầu cũ giữ nguyên).

do $$ begin
  if to_regclass('public.it_tickets') is null then
    raise exception '0105: thiếu bảng it_tickets (chạy 0048 trước)';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'it_tickets' and column_name = 'creator_name') then
    raise exception '0105: cột it_tickets.creator_name đã có';
  end if;
end $$;

alter table it_tickets
  add column creator_name       text not null default '',
  add column creator_username   text not null default '',
  add column creator_department text not null default '';

update it_tickets t
   set creator_name       = coalesce(nullif(trim(u.full_name), ''), u.username, ''),
       creator_username   = coalesce(u.username, ''),
       creator_department = coalesce(u.department, '')
  from users u
 where u.id = t.created_by;

comment on column it_tickets.creator_name is 'Display name of the creating account at creation time (snapshot; fallback username); empty = unknown / deleted account for old rows.';
comment on column it_tickets.creator_username is 'Login name of the creating account at creation time (snapshot, updated on username rename); empty = unknown.';
comment on column it_tickets.creator_department is 'Department of the creating account at creation time (snapshot); may be empty.';

-- Xác minh sau
do $$ begin
  if (select count(*) from information_schema.columns
       where table_schema = 'public' and table_name = 'it_tickets'
         and column_name in ('creator_name', 'creator_username', 'creator_department')) <> 3 then
    raise exception '0105: thiếu cột snapshot người tạo của it_tickets';
  end if;
  if exists (select 1 from it_tickets t join users u on u.id = t.created_by
              where t.creator_username <> coalesce(u.username, '')) then
    raise exception '0105: còn yêu cầu chưa điền creator_username từ users';
  end if;
end $$;
