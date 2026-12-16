-- Đơn vị thiết kế của tài khoản nhà cung cấp (phiếu IT #115): tài khoản nhà cung cấp mặc định chỉ thấy kiến trúc sư / studio đã
-- hợp tác (dự án được thấy, đối tác ghi ở hồ sơ nhà cung cấp của mình); tab "Kiến trúc sư, studio khác" cho chọn thêm vào danh sách.
-- Danh sách chọn thêm lưu trên dòng phạm vi nhà cung cấp của tài khoản (migration 0079 / 0084).
-- Code: quyen_ncc.ntk_kts, quyen_ncc.ntk_studio (db-map.json); module backend/internal/modules/access (supplier_designers.go).
-- Kiểm tra trước: bảng 0079 có, cột chưa có.
-- Quay lui: alter table access_supplier_scopes drop column picked_architects, drop column picked_studios;
-- rồi chạy bản server trước phiếu #115.

do $$ begin
  if to_regclass('public.access_supplier_scopes') is null then
    raise exception '0096: thiếu bảng access_supplier_scopes (chạy 0079 trước)';
  end if;
  if exists (select 1 from information_schema.columns where table_name = 'access_supplier_scopes'
             and column_name in ('picked_architects', 'picked_studios')) then
    raise exception '0096: cột picked_architects / picked_studios đã có';
  end if;
end $$;

alter table access_supplier_scopes
  add column picked_architects text[] not null default '{}',
  add column picked_studios    text[] not null default '{}',
  add constraint ck_access_supplier_scopes_picked_architects check (array_position(picked_architects, null) is null),
  add constraint ck_access_supplier_scopes_picked_studios check (array_position(picked_studios, null) is null);

comment on column access_supplier_scopes.picked_architects is 'Supplier account only: architect names the supplier added to its own designer list (besides the ones it already worked with).';
comment on column access_supplier_scopes.picked_studios is 'Supplier account only: studio / design company names the supplier added to its own designer list.';

-- Xác minh sau
do $$ begin
  if (select count(*) from information_schema.columns where table_name = 'access_supplier_scopes'
      and column_name in ('picked_architects', 'picked_studios')) <> 2 then
    raise exception '0096: thiếu cột picked_architects / picked_studios';
  end if;
end $$;
