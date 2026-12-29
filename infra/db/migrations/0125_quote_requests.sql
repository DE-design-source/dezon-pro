-- Gửi yêu cầu báo giá cho nhà cung cấp (N73): công ty gửi chọn dòng bóc tách của 1 dự án, gửi cho từng nhà cung cấp; nhà cung cấp đăng nhập
-- tài khoản công ty loại nhà cung cấp (companies.company_type = 'ncc') và điền đơn giá ở trang Báo giá.
--   quote_requests: 1 dòng = 1 yêu cầu gửi 1 nhà cung cấp; gửi cùng lúc nhiều nhà cung cấp thì chung batch_id.
--     company_id = công ty GỬI (tenant); supplier_company_id = công ty nhà cung cấp nhận.
--   quote_request_items: bản chụp dòng hàng lúc gửi (chỉ cột nhà cung cấp được xem, không giá vốn / giá bán / lợi nhuận) + đơn giá báo.
-- Code: yeu_cau_bao_gia (có company_id), yeu_cau_bao_gia_dong (bảng con, khai tenant trong db-map.json); cả hai có trong TenantTables;
--   module backend/internal/modules/quoterequests.
-- Kiểm tra trước: có companies, users; hai bảng mới chưa có.
-- Xác minh sau: bảng, ràng buộc và index có đủ.
-- Quay lui: drop table quote_request_items; drop table quote_requests; rồi chạy bản server trước migration này (mất các yêu cầu và giá đã báo).

do $$ begin
  if to_regclass('public.companies') is null then
    raise exception '0125: thiếu bảng companies';
  end if;
  if to_regclass('public.users') is null then
    raise exception '0125: thiếu bảng users';
  end if;
  if to_regclass('public.quote_requests') is not null then
    raise exception '0125: bảng quote_requests đã có';
  end if;
  if to_regclass('public.quote_request_items') is not null then
    raise exception '0125: bảng quote_request_items đã có';
  end if;
end $$;

create table quote_requests (
  id                   bigint         generated always as identity,
  company_id           uuid           not null,
  batch_id             uuid           not null,
  project_code         text           not null,
  project_name         text           not null,
  supplier_company_id  uuid           not null,
  supplier_name        text           not null,
  message              text           not null default '',
  deadline             date,
  status               text           not null default 'sent',
  closed_by            text,
  close_reason         text           not null default '',
  created_by           uuid,
  created_by_name      text           not null,
  created_at           timestamptz    not null default now(),
  viewed_at            timestamptz,
  quoted_at            timestamptz,
  quoted_by_name       text           not null default '',
  vat_pct              numeric(5,2),
  delivery_note        text           not null default '',
  valid_until          date,
  supplier_note        text           not null default '',
  subtotal_vnd         numeric(18,0),
  version              integer        not null default 1,
  updated_at           timestamptz    not null default now(),
  constraint pk_quote_requests primary key (id),
  constraint fk_quote_requests_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint fk_quote_requests_supplier_company_id foreign key (supplier_company_id) references companies (id) on delete cascade,
  constraint fk_quote_requests_created_by foreign key (created_by) references users (id) on delete set null,
  constraint ck_quote_requests_supplier_company_id check (supplier_company_id <> company_id),
  constraint ck_quote_requests_status check (status in ('sent', 'quoted', 'chosen', 'rejected')),
  constraint ck_quote_requests_closed_by check (closed_by in ('sender', 'supplier')),
  constraint ck_quote_requests_closed check ((status = 'rejected') = (closed_by is not null)),
  constraint ck_quote_requests_quoted_at check (status not in ('quoted', 'chosen') or quoted_at is not null),
  constraint ck_quote_requests_vat_pct check (vat_pct between 0 and 100),
  constraint ck_quote_requests_subtotal_vnd check (subtotal_vnd >= 0),
  constraint ck_quote_requests_version check (version >= 1)
);
-- Phục vụ: bảng Kanban / danh sách của công ty gửi (quoterequests/postgres.go: Requests) và khoá ngoại company_id.
create index idx_quote_requests_company_id_status_created_at on quote_requests (company_id, status, created_at);
-- Phục vụ: hộp yêu cầu của nhà cung cấp (quoterequests/postgres.go: SupplierRequests) và khoá ngoại supplier_company_id.
create index idx_quote_requests_supplier_company_id_status_created_at on quote_requests (supplier_company_id, status, created_at);
-- Phục vụ: khoá ngoại created_by (xoá tài khoản -> SET NULL).
create index idx_quote_requests_created_by on quote_requests (created_by);

create table quote_request_items (
  id                bigint         generated always as identity,
  quote_request_id  bigint         not null,
  sort_no           integer        not null,
  line_id           bigint         not null,
  category_code     text           not null default '',
  product_code      text           not null default '',
  product_name      text           not null default '',
  brand             text           not null default '',
  description       text           not null default '',
  dimensions        text           not null default '',
  image_url         text           not null default '',
  unit              text           not null default '',
  quantity          numeric        not null,
  unit_price_vnd    numeric(18,0),
  supplier_note     text           not null default '',
  constraint pk_quote_request_items primary key (id),
  constraint fk_quote_request_items_quote_request_id foreign key (quote_request_id) references quote_requests (id) on delete cascade,
  constraint ck_quote_request_items_unit_price_vnd check (unit_price_vnd >= 0)
);
-- Phục vụ: đọc dòng hàng của yêu cầu theo thứ tự gửi (quoterequests/postgres.go: Items) và khoá ngoại quote_request_id.
create index idx_quote_request_items_quote_request_id_sort_no on quote_request_items (quote_request_id, sort_no);

comment on table quote_requests is 'Request for quotation sent by one company (tenant) to one supplier company, one row per supplier. The supplier answers on the same row.';
comment on column quote_requests.id is 'Primary key (identity).';
comment on column quote_requests.company_id is 'Company that sent the request (tenant); set from the login session.';
comment on column quote_requests.batch_id is 'Shared by the requests created in one send action, to compare suppliers. Never shown to the supplier.';
comment on column quote_requests.project_code is 'Source project (projects.project_code). Soft reference, kept as history when the project is deleted. Never shown to the supplier.';
comment on column quote_requests.project_name is 'Project name when sent (snapshot, shown to the supplier).';
comment on column quote_requests.supplier_company_id is 'Company (company_type = ncc) that receives and answers the request.';
comment on column quote_requests.supplier_name is 'Supplier company name when sent (snapshot).';
comment on column quote_requests.message is 'Message from the sender to the supplier.';
comment on column quote_requests.deadline is 'Date by which the sender wants the answer; late answers are still accepted. NULL = no deadline.';
comment on column quote_requests.status is 'sent | quoted (supplier submitted prices) | chosen (sender chose this supplier) | rejected (see closed_by).';
comment on column quote_requests.closed_by is 'Who rejected: sender | supplier (declined). NULL unless status = rejected.';
comment on column quote_requests.close_reason is 'Reason of the rejection; required when the supplier declines.';
comment on column quote_requests.created_by is 'Account that sent the request (users.id); NULL when the account was deleted.';
comment on column quote_requests.created_by_name is 'Display name snapshot of the sender account.';
comment on column quote_requests.created_at is 'When the request was sent.';
comment on column quote_requests.viewed_at is 'First time the supplier opened the request.';
comment on column quote_requests.quoted_at is 'Last time the supplier submitted prices. While NULL, prices are a private draft of the supplier and are not returned to the sender.';
comment on column quote_requests.quoted_by_name is 'Display name of the supplier account that last submitted prices.';
comment on column quote_requests.vat_pct is 'VAT percent quoted by the supplier, 0 to 100. NULL = not entered.';
comment on column quote_requests.delivery_note is 'Delivery time / terms written by the supplier.';
comment on column quote_requests.valid_until is 'Last day the quoted prices are valid.';
comment on column quote_requests.supplier_note is 'General note of the supplier.';
comment on column quote_requests.subtotal_vnd is 'Sum of round(quantity * unit price) before VAT, computed by the server on every supplier save. NULL = no priced line.';
comment on column quote_requests.version is 'Increased on every change; a write must send the version it saw (optimistic locking).';
comment on column quote_requests.updated_at is 'Last change time.';

comment on table quote_request_items is 'Lines of a quote request: snapshot of the takeoff line plus the unit price of the supplier. Company = company of the parent request.';
comment on column quote_request_items.id is 'Primary key (identity).';
comment on column quote_request_items.quote_request_id is 'Parent request (quote_requests.id); deleting the request deletes its lines.';
comment on column quote_request_items.sort_no is 'Display order inside the request, from 1.';
comment on column quote_request_items.line_id is 'Source takeoff line (quotation_lines.id). Soft reference, never returned to the supplier.';
comment on column quote_request_items.category_code is 'Category tree code of the source line (TREE).';
comment on column quote_request_items.product_code is 'Product code when sent (snapshot).';
comment on column quote_request_items.product_name is 'Product name when sent (snapshot).';
comment on column quote_request_items.brand is 'Brand when sent (snapshot).';
comment on column quote_request_items.description is 'Product description when sent (snapshot).';
comment on column quote_request_items.dimensions is 'Dimensions when sent (snapshot).';
comment on column quote_request_items.image_url is 'Product image when sent (snapshot).';
comment on column quote_request_items.unit is 'Unit of measure when sent (snapshot).';
comment on column quote_request_items.quantity is 'Quantity asked for (snapshot).';
comment on column quote_request_items.unit_price_vnd is 'Unit price before VAT entered by the supplier, whole VND. NULL = not priced.';
comment on column quote_request_items.supplier_note is 'Note of the supplier for this line.';

-- Xác minh sau
do $$ begin
  if to_regclass('public.quote_requests') is null or to_regclass('public.quote_request_items') is null then
    raise exception '0125: thiếu bảng yêu cầu báo giá';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.quote_requests'::regclass
         and conname in ('pk_quote_requests', 'fk_quote_requests_company_id', 'fk_quote_requests_supplier_company_id',
                         'fk_quote_requests_created_by', 'ck_quote_requests_supplier_company_id', 'ck_quote_requests_status',
                         'ck_quote_requests_closed_by', 'ck_quote_requests_closed', 'ck_quote_requests_quoted_at',
                         'ck_quote_requests_vat_pct', 'ck_quote_requests_subtotal_vnd', 'ck_quote_requests_version')) <> 12 then
    raise exception '0125: thiếu ràng buộc của quote_requests';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.quote_request_items'::regclass
         and conname in ('pk_quote_request_items', 'fk_quote_request_items_quote_request_id',
                         'ck_quote_request_items_unit_price_vnd')) <> 3 then
    raise exception '0125: thiếu ràng buộc của quote_request_items';
  end if;
  if to_regclass('public.idx_quote_requests_company_id_status_created_at') is null
     or to_regclass('public.idx_quote_requests_supplier_company_id_status_created_at') is null
     or to_regclass('public.idx_quote_requests_created_by') is null
     or to_regclass('public.idx_quote_request_items_quote_request_id_sort_no') is null then
    raise exception '0125: thiếu index của yêu cầu báo giá';
  end if;
end $$;
