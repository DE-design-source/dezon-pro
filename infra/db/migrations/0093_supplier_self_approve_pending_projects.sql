-- Tài khoản nhà cung cấp (phiếu IT #114, #118):
--   #114: access_supplier_scopes.can_self_approve - tài khoản nhà cung cấp tự duyệt / bỏ duyệt sản phẩm của các nhà cung cấp đã mở
--         (chỉ những sản phẩm đó). Mặc định bật; quản trị tắt được ở hộp Tài khoản > Giá theo nhà cung cấp.
--   #118: projects.is_pending_approval / approved_by / approved_at - dự án do tài khoản nhà cung cấp tạo ở trạng thái "Chờ duyệt"
--         tới khi nhân sự Dezon (admin / super / quyền da_duyet, không phải tài khoản nhà cung cấp) duyệt.
-- Code: quyen_ncc.tu_duyet_sp, du_an.cho_duyet / nguoi_duyet / ngay_duyet (db-map.json); module access (supplier.go),
--   materials (service_approve_ncc.go), projects (supplier_projects.go).
-- Kiểm tra trước: bảng có, cột chưa có. Xác minh sau: 4 cột có.
-- Quay lui: alter table access_supplier_scopes drop column can_self_approve;
--   alter table projects drop column is_pending_approval, drop column approved_by, drop column approved_at;
--   rồi chạy bản server trước migration này.

do $$ begin
  if to_regclass('public.access_supplier_scopes') is null or to_regclass('public.projects') is null then
    raise exception '0093: thiếu bảng access_supplier_scopes / projects';
  end if;
  if exists (select 1 from information_schema.columns where table_schema = 'public'
              and ((table_name = 'access_supplier_scopes' and column_name = 'can_self_approve')
                or (table_name = 'projects' and column_name in ('is_pending_approval', 'approved_by', 'approved_at')))) then
    raise exception '0093: cột đã có';
  end if;
end $$;

alter table access_supplier_scopes add column can_self_approve boolean not null default true;
comment on column access_supplier_scopes.can_self_approve is 'Supplier account may approve / unapprove products of its opened suppliers (only those). Ignored when is_supplier_account = false.';

alter table projects add column is_pending_approval boolean not null default false;
alter table projects add column approved_by text;
alter table projects add column approved_at timestamptz;
comment on column projects.is_pending_approval is 'True = created by a supplier account, waiting for approval by platform staff (non-supplier admin / super / da_duyet).';
comment on column projects.approved_by is 'Username of the staff who approved a supplier-created project.';
comment on column projects.approved_at is 'When a supplier-created project was approved.';

-- Xác minh sau
do $$ begin
  if (select count(*) from information_schema.columns where table_schema = 'public'
       and ((table_name = 'access_supplier_scopes' and column_name = 'can_self_approve')
         or (table_name = 'projects' and column_name in ('is_pending_approval', 'approved_by', 'approved_at')))) <> 4 then
    raise exception '0093: thiếu cột sau khi thêm';
  end if;
end $$;
