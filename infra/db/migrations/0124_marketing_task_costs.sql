-- Chi phí phát sinh trong việc Marketing (trang /marketing, chi tiết việc): booking diễn viên, thuê địa điểm...
--   marketing_task_costs: mỗi khoản 1 dòng, không sửa; nhập sai thì xoá rồi thêm lại (lịch sử của việc giữ cả hai lần).
-- Code: mk_phat_sinh: bảng con không có company_id, công ty xét qua dòng cha marketing_tasks (khai tenant trong db-map.json, TenantTables);
--   module backend/internal/modules/marketing.
-- Kiểm tra trước: có marketing_tasks (0110), users; bảng mới chưa có.
-- Xác minh sau: bảng, ràng buộc và index có đủ.
-- Quay lui: drop table marketing_task_costs; rồi chạy bản server trước migration này (mất các khoản đã ghi).

do $$ begin
  if to_regclass('public.marketing_tasks') is null then
    raise exception '0124: thiếu bảng marketing_tasks (chạy 0110 trước)';
  end if;
  if to_regclass('public.users') is null then
    raise exception '0124: thiếu bảng users';
  end if;
  if to_regclass('public.marketing_task_costs') is not null then
    raise exception '0124: bảng marketing_task_costs đã có';
  end if;
end $$;

create table marketing_task_costs (
  id               bigint         generated always as identity,
  task_id          bigint         not null,
  cost_label       text           not null,
  amount           numeric(12,0)  not null,
  created_by       uuid,
  created_by_name  text           not null,
  created_at       timestamptz    not null,
  constraint pk_marketing_task_costs primary key (id),
  constraint fk_marketing_task_costs_task_id foreign key (task_id) references marketing_tasks (id) on delete cascade,
  constraint fk_marketing_task_costs_created_by foreign key (created_by) references users (id) on delete set null,
  constraint ck_marketing_task_costs_cost_label check (char_length(cost_label) between 1 and 60),
  constraint ck_marketing_task_costs_amount check (amount between 1 and 10000000000),
  constraint ck_marketing_task_costs_created_by_name check (created_by_name <> '')
);
-- Phục vụ: đọc các khoản của 1 việc theo thứ tự thêm (marketing/postgres.go: Costs) và khoá ngoại task_id.
create index idx_marketing_task_costs_task_id_id on marketing_task_costs (task_id, id);
-- Phục vụ: khoá ngoại created_by (xoá tài khoản -> SET NULL).
create index idx_marketing_task_costs_created_by on marketing_task_costs (created_by);

comment on table marketing_task_costs is 'Extra costs of a marketing task, one immutable row per cost. Company = company of the parent task.';
comment on column marketing_task_costs.id is 'Primary key (identity), also the display order.';
comment on column marketing_task_costs.task_id is 'Parent task (marketing_tasks.id); hard-deleting the task deletes its costs.';
comment on column marketing_task_costs.cost_label is 'Vietnamese name of the cost, one of the fixed list costLabels in the marketing module.';
comment on column marketing_task_costs.amount is 'VND, whole number, 1 to 10 billion.';
comment on column marketing_task_costs.created_by is 'Account that added the cost (users.id); NULL when the account was deleted.';
comment on column marketing_task_costs.created_by_name is 'Display name snapshot of the person who added it, kept after the account is deleted.';
comment on column marketing_task_costs.created_at is 'When the cost was added (server time).';

-- Xác minh sau
do $$ begin
  if to_regclass('public.marketing_task_costs') is null then
    raise exception '0124: thiếu bảng marketing_task_costs';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.marketing_task_costs'::regclass
         and conname in ('pk_marketing_task_costs', 'fk_marketing_task_costs_task_id', 'fk_marketing_task_costs_created_by',
                         'ck_marketing_task_costs_cost_label', 'ck_marketing_task_costs_amount',
                         'ck_marketing_task_costs_created_by_name')) <> 6 then
    raise exception '0124: thiếu ràng buộc của marketing_task_costs';
  end if;
  if to_regclass('public.idx_marketing_task_costs_task_id_id') is null
     or to_regclass('public.idx_marketing_task_costs_created_by') is null then
    raise exception '0124: thiếu index của marketing_task_costs';
  end if;
end $$;
