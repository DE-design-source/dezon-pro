-- Khóa chống gửi trùng tạo đơn HR qua Workbench (POST /workbench/hr/requests).
--   hr_request_idempotency: bảng tenant gốc (company_id), unique (company_id, actor_id, idempotency_key).
--   Code: hr_khoa_don_tu (db-map.json); module backend/internal/modules/hr (workbench_create.go).
--   request_id/employee_id/actor_id là tham chiếu mềm có chủ đích: phải giữ tombstone khóa khi đơn/hồ sơ bị xóa
--   để không tạo lại đơn cũ; chính sách retention/cleanup chờ C2/C5 (mặc định giữ khóa).
-- Kiểm tra trước: có companies, users, hr_requests; bảng chưa tồn tại.
-- Xác minh sau: bảng, unique, check, index có đủ.
-- Quay lui: app cũ vẫn chạy trên schema mở rộng; nếu buộc bỏ bảng thì drop table hr_request_idempotency
--   (xóa tombstone khóa; chỉ làm khi đã có quyết định retention và sao lưu).

do $$ begin
  if to_regclass('public.companies') is null then raise exception '0127: thiếu bảng companies'; end if;
  if to_regclass('public.users') is null then raise exception '0127: thiếu bảng users'; end if;
  if to_regclass('public.hr_requests') is null then raise exception '0127: thiếu bảng hr_requests (chạy 0025 trước)'; end if;
  if to_regclass('public.hr_request_idempotency') is not null then
    raise exception '0127: bảng hr_request_idempotency đã có';
  end if;
end $$;

create table hr_request_idempotency (
  id              bigint      generated always as identity,
  company_id      uuid        not null,
  actor_id        uuid        not null,
  idempotency_key uuid        not null,
  fingerprint     text        not null,
  request_id      bigint      not null,
  employee_id     bigint      not null,
  created_at      timestamptz not null default now(),
  expires_at      timestamptz not null,
  constraint pk_hr_request_idempotency primary key (id),
  constraint uq_hr_request_idempotency_company_actor_key unique (company_id, actor_id, idempotency_key),
  constraint ck_hr_request_idempotency_fingerprint check (char_length(fingerprint) > 0),
  constraint ck_hr_request_idempotency_request_id check (request_id > 0),
  constraint ck_hr_request_idempotency_employee_id check (employee_id > 0),
  constraint ck_hr_request_idempotency_expires_after_created check (expires_at > created_at)
);

create index idx_hr_request_idempotency_company_actor_key
  on hr_request_idempotency (company_id, actor_id, idempotency_key);

comment on table hr_request_idempotency is 'Workbench HR request idempotency keys/tombstones per company+actor; soft references preserve keys after request/employee deletion pending C2/C5 retention decision.';
comment on column hr_request_idempotency.id is 'Primary key (identity bigint).';
comment on column hr_request_idempotency.company_id is 'Owning company (tenant); never from client body.';
comment on column hr_request_idempotency.actor_id is 'Authenticated users.id that submitted the request.';
comment on column hr_request_idempotency.idempotency_key is 'Client UUID v4 idempotency key; unique per company+actor; never logged.';
comment on column hr_request_idempotency.fingerprint is 'SHA-256 of normalized business payload (algorithm version in prefix).';
comment on column hr_request_idempotency.request_id is 'Soft reference to hr_requests.id; kept as tombstone if request is deleted.';
comment on column hr_request_idempotency.employee_id is 'Soft reference to hr_employees.id resolved from UID/company at creation.';
comment on column hr_request_idempotency.created_at is 'Server time when key was claimed.';
comment on column hr_request_idempotency.expires_at is 'Retry window end (default created_at + 7 days); expired keys are rejected as IDEMPOTENCY_EXPIRED.';

do $$ begin
  if to_regclass('public.hr_request_idempotency') is null then
    raise exception '0127: thiếu bảng hr_request_idempotency';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.hr_request_idempotency'::regclass
         and conname in ('pk_hr_request_idempotency',
                         'uq_hr_request_idempotency_company_actor_key',
                         'ck_hr_request_idempotency_fingerprint',
                         'ck_hr_request_idempotency_request_id',
                         'ck_hr_request_idempotency_employee_id',
                         'ck_hr_request_idempotency_expires_after_created')) <> 6 then
    raise exception '0127: thiếu ràng buộc của hr_request_idempotency';
  end if;
  if to_regclass('public.idx_hr_request_idempotency_company_actor_key') is null then
    raise exception '0127: thiếu index của hr_request_idempotency';
  end if;
end $$;
