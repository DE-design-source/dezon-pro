-- Kênh thông báo Lark (N26): thêm nội dung "Sản phẩm được ghi danh vào dự án" (khoá sp_ghi_danh) vào danh sách khoá hợp lệ
-- của lark_report_channels.contents. Code: kenh_lark (db-map.json); module backend/internal/modules/larkreport (types.go).
-- Kiểm tra trước: bảng và ràng buộc ck_lark_report_channels_contents đã có (0059).
-- Quay lui: update lark_report_channels set contents = array_remove(contents, 'sp_ghi_danh'); rồi tạo lại ràng buộc với 6 khoá cũ
-- (như 0059) và đặt lại chú thích cột.

do $$ begin
  if to_regclass('public.lark_report_channels') is null then
    raise exception '0072: thiếu bảng lark_report_channels';
  end if;
  if not exists (select 1 from pg_constraint where conname = 'ck_lark_report_channels_contents') then
    raise exception '0072: thiếu ràng buộc ck_lark_report_channels_contents';
  end if;
end $$;

alter table lark_report_channels drop constraint ck_lark_report_channels_contents;
alter table lark_report_channels add constraint ck_lark_report_channels_contents check (
  contents <@ array['du_an_moi', 'du_an_cap_nhat', 'sp_moi', 'sp_cap_nhat', 'ncc_moi', 'bao_gia_tuan', 'sp_ghi_danh']::text[]
);

comment on column lark_report_channels.contents is 'Content keys shown on the card, subset of du_an_moi, du_an_cap_nhat, sp_moi, sp_cap_nhat, ncc_moi, bao_gia_tuan, sp_ghi_danh.';

do $$ begin
  if not exists (select 1 from pg_constraint where conname = 'ck_lark_report_channels_contents'
                 and pg_get_constraintdef(oid) like '%sp_ghi_danh%') then
    raise exception '0072: ràng buộc ck_lark_report_channels_contents chưa có sp_ghi_danh';
  end if;
end $$;
