-- Đăng ký tự phục vụ + cột Khách hàng / Người phụ trách ở danh sách công ty (Cài đặt > Công ty).
-- Khách điền trang /dang-ky (POST /api/v1/auth/register): tạo công ty chờ duyệt (is_active = false, registration_status = 'pending')
--   + tài khoản admin của công ty; quản trị hệ thống duyệt (POST /companies/:id/approve) hoặc từ chối (POST /companies/:id/reject).
-- Cột mới của companies (code: cong_ty.*, db-map.json):
--   company_type        (phan_loai)       khoá phân loại người dùng (frontend/src/pages/QS/lib/companyTypes.js), rỗng = chưa phân loại
--   registrant_name     (khach_hang)      họ tên người điền đăng ký = cột "Khách hàng"
--   manager_username    (nguoi_phu_trach) tên đăng nhập người duyệt / người tạo = cột "Người phụ trách"
--   approved_at         (duyet_luc)       lúc duyệt đăng ký
--   registration_status (trang_thai_dk)   'pending' | 'approved' | 'rejected'; NULL = công ty do quản trị hệ thống tạo tay
-- Code: module companies (service_register.go), auth (chặn đăng nhập công ty chờ duyệt).
-- Kiểm tra trước: bảng companies có, các cột mới chưa có.
-- Xác minh sau: đủ 5 cột + ràng buộc ck_companies_registration_status; công ty cũ không bị đánh dấu đăng ký.
-- Quay lui: chạy bản server trước migration này rồi
--     alter table companies drop constraint ck_companies_registration_status;
--     alter table companies drop column registration_status, drop column approved_at, drop column manager_username,
--       drop column registrant_name, drop column company_type;
--   (công ty còn chờ duyệt vẫn is_active = false: bản cũ báo "đang bị tạm khoá" khi đăng nhập).

do $$ begin
  if to_regclass('public.companies') is null then
    raise exception '0092: thiếu bảng companies';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'companies'
                and column_name in ('company_type', 'registrant_name', 'manager_username', 'approved_at', 'registration_status')) then
    raise exception '0092: cột đăng ký của companies đã có';
  end if;
end $$;

alter table companies add column company_type text;
alter table companies add column registrant_name text;
alter table companies add column manager_username text;
alter table companies add column approved_at timestamptz;
alter table companies add column registration_status text;
alter table companies add constraint ck_companies_registration_status
  check (registration_status is null or registration_status in ('pending', 'approved', 'rejected'));

comment on column companies.company_type is 'User classification key (ncc, xay-dung, thiet-ke, tk-xd, cty-khac, kts, ntk, qs, khach); NULL or empty = not classified.';
comment on column companies.registrant_name is 'Full name of the person who filled in the self-service registration form (shown as "Khách hàng").';
comment on column companies.manager_username is 'Username of the super admin in charge: who approved the registration or created the company (shown as "Người phụ trách").';
comment on column companies.approved_at is 'Time the self-service registration was approved.';
comment on column companies.registration_status is 'Self-service registration state: pending, approved, rejected; NULL = company created by a super admin.';

-- Xác minh sau
do $$ begin
  if (select count(*) from information_schema.columns
       where table_schema = 'public' and table_name = 'companies'
         and column_name in ('company_type', 'registrant_name', 'manager_username', 'approved_at', 'registration_status')) <> 5 then
    raise exception '0092: thiếu cột đăng ký của companies';
  end if;
  if not exists (select 1 from pg_constraint where conname = 'ck_companies_registration_status') then
    raise exception '0092: thiếu ràng buộc ck_companies_registration_status';
  end if;
  if exists (select 1 from companies where registration_status is not null) then
    raise exception '0092: có công ty bị đánh dấu đăng ký ngoài ý muốn';
  end if;
end $$;
