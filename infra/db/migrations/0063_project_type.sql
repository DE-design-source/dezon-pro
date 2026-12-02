-- Trường "Loại dự án" (nhà phố, biệt thự, căn hộ, văn phòng, nhà hàng...) ở trang Nhập dự án / chi tiết dự án (phiếu IT #38).
-- Code: du_an.loai_hinh (db-map.json), client loaiHinh. Chữ tự do như các cột thông tin khác của projects; chỉ ghi khi client
-- gửi khoá, dự án cũ giữ NULL.
-- Kiểm tra trước: cột chưa có (add column báo lỗi nếu đã có -> cả file quay lui).
-- Quay lui: alter table projects drop column project_type;

alter table projects add column project_type text;

comment on column projects.project_type is 'Kind of building (townhouse, villa, apartment, office...), free text; NULL = not entered';

-- Xác minh sau
do $$
begin
  if not exists (select 1 from information_schema.columns
      where table_schema = 'public' and table_name = 'projects' and column_name = 'project_type') then
    raise exception '0063: thiếu cột projects.project_type';
  end if;
end $$;
