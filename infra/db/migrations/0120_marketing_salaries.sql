-- Lương, giá job của nhân sự phòng Marketing (trang /marketing, tab Nhân sự & thiết lập). Số tiền tách khỏi marketing_staff để chỉ đọc
--   khi người dùng được xem lương. Mỗi lần sửa thêm một dòng (giữ được ai đổi, của ai, lúc nào); không sửa, không xoá dòng cũ.
--   Giá trị áp dụng ở tháng M = dòng có effective_month <= M lớn nhất, cùng tháng thì dòng thêm sau. Loại tiền (month = lương tháng,
--   job = giá mỗi job của ctv) đi theo từng dòng, đổi vị trí không viết lại tháng cũ. amount NULL = chưa nhập.
-- Dữ liệu chèn: không.
-- Code: mk_luong (db-map.json, TenantTables qua dòng cha); module backend/internal/modules/marketing.
-- Kiểm tra trước: có marketing_staff (0115); bảng mới chưa có.
-- Xác minh sau: bảng, ràng buộc, index có đủ.
-- Quay lui: drop table marketing_salaries (mất lương đã nhập); rồi chạy bản server trước migration này.

do $$ begin
  if to_regclass('public.marketing_staff') is null or to_regclass('public.users') is null then
    raise exception '0120: thiếu bảng marketing_staff / users (chạy 0115 trước)';
  end if;
  if to_regclass('public.marketing_salaries') is not null then
    raise exception '0120: bảng marketing_salaries đã có';
  end if;
end $$;

create table marketing_salaries (
  id               bigint        generated always as identity,
  staff_id         bigint        not null,
  effective_month  date          not null,
  pay_kind         text          not null,
  amount           numeric(12,0),
  created_by       uuid,
  created_at       timestamptz   not null default now(),
  constraint pk_marketing_salaries primary key (id),
  constraint fk_marketing_salaries_staff_id foreign key (staff_id) references marketing_staff (id) on delete cascade,
  constraint fk_marketing_salaries_created_by foreign key (created_by) references users (id) on delete set null,
  constraint ck_marketing_salaries_effective_month check (extract(day from effective_month) = 1),
  constraint ck_marketing_salaries_pay_kind check (pay_kind in ('month', 'job')),
  constraint ck_marketing_salaries_amount check (amount between 0 and 10000000000)
);

-- Phục vụ: đọc các dòng của một người, xoá theo dòng nhân sự; xoá tài khoản -> SET NULL.
create index idx_marketing_salaries_staff_id_effective_month on marketing_salaries (staff_id, effective_month);
create index idx_marketing_salaries_created_by on marketing_salaries (created_by);

comment on table marketing_salaries is 'Pay of Marketing staff, append-only: one row per change. The value of month M is the latest row (by effective_month, then id) with effective_month <= M.';
comment on column marketing_salaries.id is 'Primary key (identity), also the order of changes of the same month.';
comment on column marketing_salaries.staff_id is 'Staff row (marketing_staff.id); the company of the pay is the company of that row.';
comment on column marketing_salaries.effective_month is 'First day of the month (Vietnam time) the amount starts to apply.';
comment on column marketing_salaries.pay_kind is 'month = monthly salary, job = price per job (position ctv).';
comment on column marketing_salaries.amount is 'VND, whole number; 0 = no pay; NULL = not entered (e.g. after the pay kind changed).';
comment on column marketing_salaries.created_by is 'users.id of the person who made the change; NULL when the account was deleted.';
comment on column marketing_salaries.created_at is 'When the change was made.';

-- Xác minh sau
do $$ begin
  if (select count(*) from pg_constraint
       where conrelid = 'public.marketing_salaries'::regclass
         and conname in ('pk_marketing_salaries', 'fk_marketing_salaries_staff_id', 'fk_marketing_salaries_created_by',
                         'ck_marketing_salaries_effective_month', 'ck_marketing_salaries_pay_kind', 'ck_marketing_salaries_amount')) <> 6 then
    raise exception '0120: thiếu ràng buộc của marketing_salaries';
  end if;
  if to_regclass('public.idx_marketing_salaries_staff_id_effective_month') is null or to_regclass('public.idx_marketing_salaries_created_by') is null then
    raise exception '0120: thiếu index của marketing_salaries';
  end if;
end $$;
