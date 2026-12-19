-- Duyệt lên kho Dezon: sản phẩm (SP) và nhà cung cấp (NCC) do công ty KHÔNG phải công ty chính (companies.is_main) tạo phải được
-- Dezon Pro (super) duyệt / từ chối ở Cài đặt > QS PRO > Yêu cầu. Duyệt xong hệ thống CHÉP sang công ty chính (kho Dezon: sản phẩm +
-- company_settings nccInfo / nccLogo); bản gốc ở công ty con giữ nguyên. Mỗi dòng = trạng thái duyệt của 1 SP / 1 NCC của 1 công ty,
-- main_ref = bản chép ở công ty chính, để lần duyệt sau (sau khi công ty con sửa lại) cập nhật đúng bản chép, không tạo bản trùng.
--   kind: 'sp' (ref_key = id sản phẩm dạng chữ) | 'ncc' (ref_key = tên NCC chuẩn hoá như nccTen của projects/dezon_ncc.go).
--   status: 'pending' (chờ duyệt) | 'approved' (đã duyệt, đã lên kho Dezon) | 'rejected' (từ chối, note = lý do).
-- Code: bảng duyet_dezon (id, cong_ty_id, loai, khoa, ten, trang_thai, ly_do, nguoi_gui, nguoi_duyet, ngay_duyet, ma_dezon,
--   created_at, updated_at) trong db-map.json, có trong TenantTables (company_id = công ty TẠO SP / NCC); module
--   backend/internal/modules/materials (duyệt SP, GET /api/v1/product-reviews, POST /api/v1/product-reviews/reject,
--   POST /api/v1/product-approvals), projects (GET /api/v1/supplier-reviews, POST /api/v1/supplier-reviews/resolve).
-- Kiểm tra trước: bảng companies có, bảng dezon_reviews chưa có.
-- Xác minh sau: bảng, khoá chính, ràng buộc duy nhất (company_id, kind, ref_key), khoá ngoại, các CHECK và index có.
-- Quay lui: drop table dezon_reviews; rồi chạy bản server trước migration này (SP / NCC của công ty con lại theo luật duyệt cũ,
--   không lên kho Dezon; bản đã chép sang công ty chính giữ nguyên, xoá tay nếu cần).

do $$ begin
  if to_regclass('public.companies') is null then
    raise exception '0100: thiếu bảng companies';
  end if;
  if to_regclass('public.dezon_reviews') is not null then
    raise exception '0100: bảng dezon_reviews đã có';
  end if;
end $$;

create table dezon_reviews (
  id           bigserial   not null,
  company_id   uuid        not null,
  kind         text        not null,
  ref_key      text        not null,
  ref_name     text,
  status       text        not null default 'pending',
  note         text,
  requested_by text,
  reviewed_by  text,
  reviewed_at  timestamptz,
  main_ref     text,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  constraint pk_dezon_reviews primary key (id),
  constraint uq_dezon_reviews_company_id_kind_ref_key unique (company_id, kind, ref_key),
  constraint fk_dezon_reviews_company_id foreign key (company_id) references companies (id) on delete cascade,
  constraint ck_dezon_reviews_kind check (kind in ('sp', 'ncc')),
  constraint ck_dezon_reviews_status check (status in ('pending', 'approved', 'rejected'))
);

create index idx_dezon_reviews_company_id_kind_status on dezon_reviews (company_id, kind, status);

comment on table dezon_reviews is 'Review by the system admin (super) of products and suppliers created by a non-main company before they enter the Dezon catalog (main company, companies.is_main). Approved items are COPIED to the main company; main_ref links the copy so later approvals update it instead of creating duplicates.';
comment on column dezon_reviews.id is 'Primary key.';
comment on column dezon_reviews.company_id is 'Company that created the product / supplier (never the main company).';
comment on column dezon_reviews.kind is 'sp = product, ncc = supplier.';
comment on column dezon_reviews.ref_key is 'Product: products.id as text. Supplier: normalized supplier name (NFC, collapsed whitespace, lower case).';
comment on column dezon_reviews.ref_name is 'Display name (product name or supplier name as typed).';
comment on column dezon_reviews.status is 'pending, approved (copied to the Dezon catalog) or rejected (note = reason).';
comment on column dezon_reviews.note is 'Rejection reason; cleared when the item goes back to pending.';
comment on column dezon_reviews.requested_by is 'Username who created / last edited the item (sent it for review).';
comment on column dezon_reviews.reviewed_by is 'Username of the super admin who approved or rejected.';
comment on column dezon_reviews.reviewed_at is 'Approval / rejection time.';
comment on column dezon_reviews.main_ref is 'Copy in the main company: product id as text (products.id) or supplier name (company_settings nccInfo key). Null = not copied yet or copy removed.';
comment on column dezon_reviews.created_at is 'Creation time.';
comment on column dezon_reviews.updated_at is 'Last change time.';

-- Xác minh sau
do $$ begin
  if to_regclass('public.dezon_reviews') is null then
    raise exception '0100: thiếu bảng dezon_reviews';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.dezon_reviews'::regclass
         and conname in ('pk_dezon_reviews', 'uq_dezon_reviews_company_id_kind_ref_key', 'fk_dezon_reviews_company_id',
                         'ck_dezon_reviews_kind', 'ck_dezon_reviews_status')) <> 5 then
    raise exception '0100: thiếu ràng buộc của dezon_reviews';
  end if;
  if to_regclass('public.idx_dezon_reviews_company_id_kind_status') is null then
    raise exception '0100: thiếu index idx_dezon_reviews_company_id_kind_status';
  end if;
end $$;
