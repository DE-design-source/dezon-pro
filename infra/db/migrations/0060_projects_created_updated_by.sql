-- 0060_projects_created_updated_by.sql
-- Người tạo / người sửa gần nhất của dự án (2026-11-30, roadmap N26): báo cáo Lark theo lịch ghi "Tạo bởi" / "Sửa bởi"
-- cho Dự án mới / Cập nhật dữ liệu dự án. Ghi từ nay (username tài khoản thao tác); dự án cũ để null.
-- Code: du_an.nguoi_tao / du_an.nguoi_sua (db-map.json).
-- Kiểm tra trước: 2 cột chưa có (add column báo lỗi nếu đã có -> cả file quay lui).
-- Quay lui: alter table projects drop column created_by, drop column updated_by;

-- Để trống được (null): bản Go chỉ ghi khi có tài khoản thao tác; test đối chiếu golden Node bỏ cột chỉ bản Go khi null.
alter table projects
  add column created_by text,
  add column updated_by text;

comment on column projects.created_by is 'Username of the account that created the project (null for projects created before 0060).';
comment on column projects.updated_by is 'Username of the account that last updated the project row (null when unknown).';

-- Xác minh sau
do $$
begin
  if (select count(*) from information_schema.columns
      where table_schema = 'public' and table_name = 'projects' and column_name in ('created_by', 'updated_by')) <> 2 then
    raise exception '0060: thiếu cột projects.created_by / updated_by';
  end if;
end $$;
