-- Trung tâm yêu cầu liên phòng request-only (8 loại) — spec 12/13.
--   request_policies: cấu hình theo công ty + loại (bật/tắt, bước, danh sách UID duyệt, version CAS).
--   request_submissions: phiếu của người gửi trong công ty; snapshot policy_version + requester_name.
--   8 bảng chi tiết con của request_submissions (mỗi loại một bảng riêng theo quy tắc database).
--   request_approval_steps: snapshot bước/người duyệt lúc gửi; trạng thái active/done/rejected/skipped.
--   request_events: nhật ký sự kiện chỉ thêm trong transaction (created/approved/rejected).
--   request_idempotency: khóa chống gửi trùng theo company+actor+key, gắn FK cascade phiếu.
-- Không tạo hiệu ứng HR/Tài chính/Mua hàng/IT, không file, không outbox/thông báo.
-- Kiểm tra trước: có companies/users/request tables chưa tồn tại.
-- Xác minh sau: đủ bảng, FK/unique/check/index; thử constraint trạng thái/tiền/ngày.
-- Quay lui: app cũ vẫn chạy trên schema mở rộng; nếu buộc bỏ thì drop các bảng mới theo thứ tự con -> cha
--   (mất toàn bộ phiếu/cấu hình request-only; sao lưu trước).

do $$ begin
  if to_regclass('public.companies') is null then raise exception '0131: thiếu bảng companies'; end if;
  if to_regclass('public.users') is null then raise exception '0131: thiếu bảng users'; end if;
  if to_regclass('public.request_policies') is not null
     or to_regclass('public.request_submissions') is not null
     or to_regclass('public.request_idempotency') is not null then
    raise exception '0131: bảng request_* đã tồn tại';
  end if;
end $$;

create table request_policies (
  id            bigint      generated always as identity,
  company_id    uuid        not null,
  request_type  text        not null,
  enabled       boolean     not null default false,
  steps         jsonb       not null default '[]'::jsonb,
  version       integer     not null,
  updated_by    uuid,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  constraint pk_request_policies primary key (id),
  constraint fk_request_policies_company_id foreign key (company_id) references companies(id) on delete cascade,
  constraint uq_request_policies_company_type unique (company_id, request_type),
  constraint ck_request_policies_type check (request_type in (
    'attendance_explain','business_trip','advance','reimbursement',
    'payment_request','purchase_request','equipment_request','resignation'
  )),
  constraint ck_request_policies_steps_array check (jsonb_typeof(steps) = 'array' and jsonb_array_length(steps) <= 10),
  constraint ck_request_policies_version check (version > 0)
);

comment on table request_policies is 'Company-scoped request-type approval policy; default off (no row = disabled). steps is a bounded JSON array [{label, approverIds}] validated by backend.';
comment on column request_policies.id is 'Primary key (identity bigint).';
comment on column request_policies.company_id is 'Owning company (tenant); from session/effective company, never client body.';
comment on column request_policies.request_type is 'One of the 8 request-only types.';
comment on column request_policies.enabled is 'Whether employees may submit this type; false by default.';
comment on column request_policies.steps is 'Ordered approval steps snapshot source: [{label, approverIds:[uuid]}]; max 10; active same-company users validated by service.';
comment on column request_policies.version is 'Optimistic locking version for PUT; starts at 1.';
comment on column request_policies.updated_by is 'Soft reference to users.id of the last company admin; null when deleted.';
comment on column request_policies.created_at is 'Row creation time.';
comment on column request_policies.updated_at is 'Last policy change time.';

create table request_submissions (
  id              bigint      generated always as identity,
  company_id      uuid        not null,
  request_type    text        not null,
  requester_id    uuid        not null,
  requester_name  text        not null,
  title           text        not null,
  reason          text        not null default '',
  status          text        not null,
  version         integer     not null default 1,
  policy_version  integer     not null,
  created_at      timestamptz not null,
  updated_at      timestamptz not null,
  resolved_at     timestamptz,
  constraint pk_request_submissions primary key (id),
  constraint fk_request_submissions_company_id foreign key (company_id) references companies(id) on delete cascade,
  constraint ck_request_submissions_type check (request_type in (
    'attendance_explain','business_trip','advance','reimbursement',
    'payment_request','purchase_request','equipment_request','resignation'
  )),
  constraint ck_request_submissions_status check (status in ('pending','approved','rejected')),
  constraint ck_request_submissions_version check (version > 0),
  constraint ck_request_submissions_policy_version check (policy_version > 0),
  constraint ck_request_submissions_title check (char_length(title) between 1 and 500),
  constraint ck_request_submissions_reason check (char_length(reason) <= 2000),
  constraint ck_request_submissions_requester_name check (char_length(requester_name) between 1 and 200),
  constraint ck_request_submissions_resolved check (
    (status = 'pending' and resolved_at is null)
    or (status in ('approved','rejected') and resolved_at is not null)
  )
);

comment on table request_submissions is 'Request-only submissions by one company user; source of truth for status/version. Effects to HR/finance/purchasing/IT are intentionally absent.';
comment on column request_submissions.id is 'Primary key (identity bigint); API returns decimal string.';
comment on column request_submissions.company_id is 'Owning company (tenant); set from session/effective company.';
comment on column request_submissions.request_type is 'Type key (8 allowed values).';
comment on column request_submissions.requester_id is 'Soft reference to users.id (submitter snapshot; may outlive account).';
comment on column request_submissions.requester_name is 'Display-name snapshot of submitter at creation.';
comment on column request_submissions.title is 'Server-generated summary shown in lists; never accepted from client.';
comment on column request_submissions.reason is 'Trimmed reason/description, 0..2000 Unicode code points.';
comment on column request_submissions.status is 'pending -> approved | rejected.';
comment on column request_submissions.version is 'Optimistic locking version; starts at 1, increments on each decision.';
comment on column request_submissions.policy_version is 'Snapshot of policy version used when submitted.';
comment on column request_submissions.created_at is 'Submission time (UTC).';
comment on column request_submissions.updated_at is 'Last status/step change time (UTC).';
comment on column request_submissions.resolved_at is 'Decision finish time; non-null iff status is approved/rejected.';

create index idx_request_submissions_company_requester_created_id
  on request_submissions (company_id, requester_id, created_at desc, id desc);
create index idx_request_submissions_company_requester_status_created_id
  on request_submissions (company_id, requester_id, status, created_at desc, id desc);

create table request_attendance_corrections (
  request_id  bigint primary key references request_submissions(id) on delete cascade,
  work_date   date   not null,
  check_in    text,
  check_out   text,
  constraint ck_request_attendance_corrections_check_in check (check_in is null or check_in ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
  constraint ck_request_attendance_corrections_check_out check (check_out is null or check_out ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
  constraint ck_request_attendance_corrections_any check (check_in is not null or check_out is not null),
  constraint ck_request_attendance_corrections_order check (check_in is null or check_out is null or check_out > check_in)
);
comment on table request_attendance_corrections is 'Request-only attendance explanation details (one row per submission); does not edit attendance logs.';

create table request_trips (
  request_id              bigint primary key references request_submissions(id) on delete cascade,
  place                   text not null,
  from_date               date not null,
  to_date                 date not null,
  estimated_amount_vnd    numeric(18,0),
  constraint ck_request_trips_place check (char_length(place) between 1 and 300),
  constraint ck_request_trips_dates check (to_date >= from_date),
  constraint ck_request_trips_amount check (estimated_amount_vnd is null or estimated_amount_vnd > 0)
);
comment on table request_trips is 'Request-only business trip details (one row per submission).';

create table request_advances (
  request_id     bigint primary key references request_submissions(id) on delete cascade,
  needed_date    date not null,
  amount_vnd     numeric(18,0) not null,
  constraint ck_request_advances_amount check (amount_vnd > 0)
);
comment on table request_advances is 'Request-only advance details (one row per submission); no ledger/payroll effect.';

create table request_reimbursements (
  request_id          bigint primary key references request_submissions(id) on delete cascade,
  event_date          date not null,
  amount_vnd          numeric(18,0) not null,
  related_advance_id  bigint,
  constraint ck_request_reimbursements_amount check (amount_vnd > 0),
  constraint ck_request_reimbursements_advance check (related_advance_id is null or related_advance_id > 0)
);
comment on table request_reimbursements is 'Request-only reimbursement details; related_advance_id is a soft reference to an owned advance submission in the same company.';

create table request_payments (
  request_id   bigint primary key references request_submissions(id) on delete cascade,
  payee        text not null,
  amount_vnd   numeric(18,0) not null,
  due_date     date not null,
  constraint ck_request_payments_payee check (char_length(payee) between 1 and 300),
  constraint ck_request_payments_amount check (amount_vnd > 0)
);
comment on table request_payments is 'Request-only payment request details; not supplier purchase payment proposals.';

create table request_purchase_details (
  request_id              bigint primary key references request_submissions(id) on delete cascade,
  item                    text not null,
  quantity_text           text not null,
  estimated_amount_vnd    numeric(18,0),
  need_by_date            date not null,
  constraint ck_request_purchase_details_item check (char_length(item) between 1 and 300),
  constraint ck_request_purchase_details_qty check (char_length(quantity_text) between 1 and 100),
  constraint ck_request_purchase_details_amount check (estimated_amount_vnd is null or estimated_amount_vnd > 0)
);
comment on table request_purchase_details is 'Request-only purchase request details; does not create purchase orders/proposals.';

create table request_asset_details (
  request_id      bigint primary key references request_submissions(id) on delete cascade,
  asset_kind      text not null,
  description     text not null,
  need_by_date    date not null,
  constraint ck_request_asset_details_kind check (asset_kind in ('Laptop','Màn hình','Điện thoại','Đồ bảo hộ lao động','Dụng cụ thi công','Khác')),
  constraint ck_request_asset_details_desc check (char_length(description) between 1 and 300)
);
comment on table request_asset_details is 'Request-only equipment assignment details; does not touch it_assets or holder.';

create table request_resignations (
  request_id          bigint primary key references request_submissions(id) on delete cascade,
  requested_last_day  date not null,
  handover_note       text,
  constraint ck_request_resignations_note check (handover_note is null or char_length(handover_note) <= 2000)
);
comment on table request_resignations is 'Request-only resignation notice details; does not change employee profile/account/payroll.';

create table request_approval_steps (
  id              bigint      generated always as identity,
  request_id      bigint      not null,
  step_no         integer     not null,
  label           text        not null,
  state           text        not null,
  approvers       jsonb       not null,
  requester_id    uuid        not null,
  request_created_at timestamptz not null,
  decided_by      uuid,
  decided_by_name text,
  decided_at      timestamptz,
  note            text,
  constraint pk_request_approval_steps primary key (id),
  constraint fk_request_approval_steps_request_id foreign key (request_id) references request_submissions(id) on delete cascade,
  constraint uq_request_approval_steps_request_step unique (request_id, step_no),
  constraint ck_request_approval_steps_step_no check (step_no > 0),
  constraint ck_request_approval_steps_label check (char_length(label) between 1 and 200),
  constraint ck_request_approval_steps_state check (state in ('waiting','active','done','rejected','skipped')),
  constraint ck_request_approval_steps_approvers check (jsonb_typeof(approvers) = 'array' and jsonb_array_length(approvers) > 0),
  constraint ck_request_approval_steps_note check (note is null or char_length(note) <= 2000),
  constraint ck_request_approval_steps_decision check (
    (state in ('done','rejected') and decided_by is not null and decided_by_name is not null
      and char_length(decided_by_name) between 1 and 200 and decided_at is not null)
    or (state in ('waiting','active','skipped') and decided_by is null and decided_by_name is null
      and decided_at is null and note is null)
  )
);
comment on table request_approval_steps is 'Snapshot of approval steps at submission time; approvers is [{id,name}] (requester removed), state transitions are transactional.';
comment on column request_approval_steps.requester_id is 'Immutable snapshot of parent requester_id; used to exclude own requests from inbox without joining.';
comment on column request_approval_steps.request_created_at is 'Immutable snapshot of parent created_at; used for inbox server-side ordering/cursor.';
comment on column request_approval_steps.approvers is 'JSON array [{id, name}] of active same-company users assigned at submit time; requester excluded.';

create index idx_request_approval_steps_inbox
  on request_approval_steps (state, request_created_at desc, request_id desc);
create index idx_request_approval_steps_approvers_gin
  on request_approval_steps using gin (approvers jsonb_path_ops);

create table request_events (
  id          bigint      generated always as identity,
  request_id  bigint      not null,
  event       text        not null,
  step_no     integer,
  actor_id    uuid        not null,
  actor_name  text        not null,
  note        text,
  created_at  timestamptz not null default now(),
  constraint pk_request_events primary key (id),
  constraint fk_request_events_request_id foreign key (request_id) references request_submissions(id) on delete cascade,
  constraint ck_request_events_event check (event in ('created','approved','rejected')),
  constraint ck_request_events_step_no check (step_no is null or step_no > 0),
  constraint ck_request_events_step check ((event = 'created' and step_no is null) or (event in ('approved','rejected') and step_no is not null)),
  constraint ck_request_events_actor_name check (char_length(actor_name) between 1 and 200),
  constraint ck_request_events_note check (note is null or char_length(note) <= 2000)
);
comment on table request_events is 'Append-only request audit events written in the same transaction as create/decision; no PII payload beyond actor name snapshot/note.';
create index idx_request_events_request_created_id on request_events (request_id, created_at asc, id asc);

create table request_idempotency (
  id              bigint      generated always as identity,
  company_id      uuid        not null,
  actor_id        uuid        not null,
  idempotency_key uuid        not null,
  fingerprint     text        not null,
  request_id      bigint      not null,
  created_at      timestamptz not null default now(),
  constraint pk_request_idempotency primary key (id),
  constraint fk_request_idempotency_company_id foreign key (company_id) references companies(id) on delete cascade,
  constraint fk_request_idempotency_request_id foreign key (request_id) references request_submissions(id) on delete cascade,
  constraint uq_request_idempotency_company_actor_key unique (company_id, actor_id, idempotency_key),
  constraint ck_request_idempotency_fingerprint check (char_length(fingerprint) > 0),
  constraint ck_request_idempotency_request_id check (request_id > 0)
);
comment on table request_idempotency is 'Per company+actor+idempotency key claim for request creation; fingerprint hides payload.';
create index idx_request_idempotency_request_id on request_idempotency (request_id);

do $$ begin
  if to_regclass('public.request_policies') is null
     or to_regclass('public.request_submissions') is null
     or to_regclass('public.request_attendance_corrections') is null
     or to_regclass('public.request_trips') is null
     or to_regclass('public.request_advances') is null
     or to_regclass('public.request_reimbursements') is null
     or to_regclass('public.request_payments') is null
     or to_regclass('public.request_purchase_details') is null
     or to_regclass('public.request_asset_details') is null
     or to_regclass('public.request_resignations') is null
     or to_regclass('public.request_approval_steps') is null
     or to_regclass('public.request_events') is null
     or to_regclass('public.request_idempotency') is null then
    raise exception '0131: thiếu bảng request_*';
  end if;
  if (select count(*) from pg_constraint
      where conrelid = 'public.request_approval_steps'::regclass
        and conname in ('fk_request_approval_steps_request_id','uq_request_approval_steps_request_step',
                        'ck_request_approval_steps_state','ck_request_approval_steps_decision')) <> 4 then
    raise exception '0131: thiếu ràng buộc request_approval_steps';
  end if;
  if to_regclass('public.idx_request_approval_steps_inbox') is null
     or to_regclass('public.idx_request_approval_steps_approvers_gin') is null
     or to_regclass('public.idx_request_submissions_company_requester_created_id') is null
     or to_regclass('public.uq_request_idempotency_company_actor_key') is null then
    raise exception '0131: thiếu index/unique request_*';
  end if;
end $$;
