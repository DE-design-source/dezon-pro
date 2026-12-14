-- Vai trò tự tạo (toàn hệ thống, chỉ quản trị hệ thống quản lý) + tài khoản "Chưa thuộc công ty".
-- Vai trò: tên (duy nhất, không phân biệt hoa thường), cấp gốc cố định sau khi tạo (admin | subadmin | staff) và bộ quyền
--   (cùng dạng access_grants.grants). Tài khoản gắn vai trò: quyền thực = trần công ty ∩ quyền của vai trò (bỏ qua dòng
--   access_grants riêng và chuỗi người cấp); users.role luôn bằng cấp gốc của vai trò khi đang gắn.
-- users.company_id lại cho phép rỗng (bỏ NOT NULL của 0086): tài khoản "Chưa thuộc công ty" do quản trị hệ thống kéo ra khỏi công ty
--   hoặc tạo chưa gán; tài khoản không phải super chưa thuộc công ty vẫn không đăng nhập được (máy chủ chặn như trước 0086).
-- Code: bảng phan_quyen_vai_tro (ten, cap, quyen, thu_tu, nguoi_tao, ngay_tao, cap_nhat), cột users.vai_tro_id (db-map.json);
--   bảng KHÔNG thuộc công ty (không có company_id, không nằm trong TenantTables).
-- Kiểm tra trước: bảng users, companies có; bảng access_roles, cột users.custom_role_id chưa có.
-- Xác minh sau: bảng + chỉ mục tên duy nhất + khoá ngoại users.custom_role_id có; users.company_id cho phép rỗng.
-- Quay lui (chỉ khi chưa có tài khoản nào bị đưa về "Chưa thuộc công ty", nếu có thì gán lại công ty trước):
--     alter table users drop constraint fk_users_custom_role_id;
--     drop index idx_users_custom_role_id;
--     alter table users drop column custom_role_id;
--     drop table access_roles;
--     alter table users alter column company_id set not null;
--     comment on column users.company_id is 'Company the user belongs to; required for every account, super included (migration 0086).';
--   rồi chạy bản server trước migration này.

do $$ begin
  if to_regclass('public.users') is null or to_regclass('public.companies') is null then
    raise exception '0088: thiếu bảng users hoặc companies';
  end if;
  if to_regclass('public.access_roles') is not null then
    raise exception '0088: bảng access_roles đã có';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'users' and column_name = 'custom_role_id') then
    raise exception '0088: cột users.custom_role_id đã có';
  end if;
end $$;

create table access_roles (
  id         uuid        not null default gen_random_uuid(),
  name       text        not null,
  base_role  text        not null,
  grants     jsonb       not null default '{}'::jsonb,
  sort_order integer     not null default 0,
  created_by text,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  constraint pk_access_roles primary key (id),
  constraint ck_access_roles_base_role check (base_role in ('admin', 'subadmin', 'staff')),
  constraint ck_access_roles_name check (btrim(name) <> ''),
  constraint ck_access_roles_grants check (jsonb_typeof(grants) = 'object')
);

-- Phục vụ: tên vai trò duy nhất không phân biệt hoa thường (máy chủ báo 409 trước, chỉ mục chặn 2 lần lưu cùng lúc).
create unique index uq_access_roles_lower_name on access_roles (lower(name));

comment on table access_roles is 'Custom access roles shared by every company, managed by super admins only. An account linked to a role gets company ceiling ∩ role grants (its own access_grants row and granter chain are ignored); users.role equals the role base tier while linked.';
comment on column access_roles.id is 'Primary key.';
comment on column access_roles.name is 'Role name shown in the Company tab; unique case-insensitively.';
comment on column access_roles.base_role is 'Fixed base tier of the role: admin, subadmin or staff (users.role of linked accounts).';
comment on column access_roles.grants is 'Role grants, same shape as access_grants.grants {"<module>": {"<tab>" | "*": [actions], "!": {...}}}.';
comment on column access_roles.sort_order is 'Display order (ascending).';
comment on column access_roles.created_by is 'Username of the creator.';
comment on column access_roles.created_at is 'Creation time.';
comment on column access_roles.updated_at is 'Last change time.';

alter table users add column custom_role_id uuid;
alter table users add constraint fk_users_custom_role_id foreign key (custom_role_id) references access_roles (id) on delete restrict;

-- Phục vụ: danh sách tài khoản theo vai trò (GET /access/roles) + kiểm vai trò còn dùng trước khi xoá.
create index idx_users_custom_role_id on users (custom_role_id);

comment on column users.custom_role_id is 'Custom access role (access_roles); null = permissions from access_grants / legacy permissions as before.';

alter table users alter column company_id drop not null;

comment on column users.company_id is 'Company the user belongs to; null = not assigned to any company (non-super accounts cannot log in until assigned, migration 0088).';

do $$ begin
  if to_regclass('public.uq_access_roles_lower_name') is null or to_regclass('public.idx_users_custom_role_id') is null then
    raise exception '0088: thiếu chỉ mục của access_roles / users.custom_role_id';
  end if;
  if not exists (select 1 from pg_constraint where conname = 'fk_users_custom_role_id') then
    raise exception '0088: thiếu khoá ngoại fk_users_custom_role_id';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'users' and column_name = 'company_id' and is_nullable = 'NO') then
    raise exception '0088: users.company_id vẫn bắt buộc';
  end if;
end $$;
