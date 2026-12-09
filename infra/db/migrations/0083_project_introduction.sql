-- Giới thiệu dự án (phiếu IT #89, tab Thông tin của trang chi tiết dự án): đoạn chữ dài giới thiệu công trình,
-- tách khỏi Ghi chú (ghi chú của bản nháp, in trên tờ bìa báo giá).
-- Code: du_an.gioi_thieu (db-map.json), client gioiThieu (khoá chỉ bản Go, nối cuối projMap). Dự án cũ giữ NULL.
-- Kiểm tra trước: cột chưa có (add column báo lỗi nếu đã có -> cả file quay lui).
-- Quay lui: alter table projects drop column introduction;

alter table projects
  add column introduction text;

comment on column projects.introduction is 'Project introduction (free multi-line text, shown on the project detail page); NULL = not entered';

-- Xác minh sau
do $$
begin
  if (select count(*) from information_schema.columns
      where table_schema = 'public' and table_name = 'projects' and column_name = 'introduction') <> 1 then
    raise exception '0083: thiếu cột introduction của projects';
  end if;
end $$;
