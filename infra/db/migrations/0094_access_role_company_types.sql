-- Vai trò tự tạo phân theo loại công ty: mỗi vai trò (access_roles, 0088) có danh sách loại công ty được dùng (khoá như
-- companies.company_type, 0092: loại có sẵn ncc, xay-dung, thiet-ke, tk-xd, cty-khac, kts, ntk, qs, khach + loại quản trị hệ thống
-- tự thêm ở system_settings mục companyTypes). Mảng rỗng = mọi loại (kể cả công ty chưa phân loại); vai trò đang có giữ rỗng.
-- Máy chủ chỉ chặn khi GẮN tài khoản vào vai trò ở công ty có loại không thuộc danh sách; đổi loại công ty / đổi danh sách sau
-- không gỡ tài khoản đang theo vai trò. Quản trị công ty chỉ thấy (GET /access/staff-roles) vai trò dùng được cho loại công ty mình.
-- Code: phan_quyen_vai_tro.loai_cong_ty (db-map.json); module backend/internal/modules/access (roles.go, staff_roles.go).
-- Kiểm tra trước: bảng access_roles có (0088), cột company_types chưa có.
-- Xác minh sau: cột access_roles.company_types có, kiểu text[], không rỗng (NOT NULL).
-- Quay lui: alter table access_roles drop constraint ck_access_roles_company_types, drop column company_types;
--   rồi chạy bản server trước migration này (vai trò lại dùng chung mọi công ty).

do $$ begin
  if to_regclass('public.access_roles') is null then
    raise exception '0094: thiếu bảng access_roles (chạy 0088 trước)';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'access_roles' and column_name = 'company_types') then
    raise exception '0094: cột access_roles.company_types đã có';
  end if;
end $$;

alter table access_roles
  add column company_types text[] not null default '{}'::text[],
  add constraint ck_access_roles_company_types check (cardinality(company_types) <= 50);

comment on column access_roles.company_types is 'Company type keys (companies.company_type) allowed to use the role; empty = every type, unclassified companies included. Checked only when an account is linked to the role (migration 0094).';

do $$ begin
  if not exists (select 1 from information_schema.columns
                  where table_schema = 'public' and table_name = 'access_roles' and column_name = 'company_types'
                    and data_type = 'ARRAY' and udt_name = '_text' and is_nullable = 'NO') then
    raise exception '0094: thiếu cột access_roles.company_types (text[] not null)';
  end if;
  if not exists (select 1 from pg_constraint where conname = 'ck_access_roles_company_types') then
    raise exception '0094: thiếu ràng buộc ck_access_roles_company_types';
  end if;
end $$;
