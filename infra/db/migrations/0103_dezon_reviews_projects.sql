-- Duyệt dự án lên Danh sách dự án (N63): công ty KHÔNG phải công ty chính (companies.is_main) gửi duyệt dự án của mình, chỉ Dezon Pro (super)
-- duyệt / từ chối. Duyệt xong mọi công ty xem được dự án ở Danh sách dự án (chỉ xem, không có thông tin khách, giá, ghi chú); dự án KHÔNG
-- bị chép: đọc thẳng dự án gốc của công ty sở hữu. Chưa duyệt thì dự án chỉ còn ở Bảng điều khiển của công ty sở hữu.
-- Bảng dezon_reviews (0100) thêm loại 'da': ref_key = projects.project_code, ref_name = tên dự án lúc gửi (nơi hiện đọc tên đang có),
--   main_ref luôn null. Không có dòng = chưa gửi duyệt. Xoá dự án thì server xoá dòng cùng transaction; dòng mồ côi không mở được gì vì
--   server luôn kiểm dự án còn thật và đúng công ty của dòng duyệt.
-- Index uq bắt đầu bằng company_id không dùng được cho lần đọc "mọi dự án đã duyệt" của mọi công ty -> thêm index một phần, chỉ gồm dòng
--   dự án đã duyệt.
-- Code: bảng duyet_dezon (db-map.json không đổi); module backend/internal/modules/projects (project_reviews.go: POST / DELETE
--   /api/v1/projects/:id/list-request, GET /api/v1/project-reviews, POST /api/v1/project-reviews/resolve; shared_peer.go: đọc dự án chung).
-- Kiểm tra trước: bảng dezon_reviews có (0100), ràng buộc ck_dezon_reviews_kind chưa cho 'da', index chưa có.
-- Xác minh sau: ck_dezon_reviews_kind cho 'da', index idx_dezon_reviews_ref_key có.
-- Quay lui: delete from dezon_reviews where kind = 'da'; drop index idx_dezon_reviews_ref_key; đổi ck_dezon_reviews_kind về
--   check (kind in ('sp', 'ncc')); rồi chạy bản server trước migration này (mọi dự án lại hiện ở Danh sách dự án của chính công ty).

do $$ begin
  if to_regclass('public.dezon_reviews') is null then
    raise exception '0103: thiếu bảng dezon_reviews (chạy 0100 trước)';
  end if;
  if not exists (select 1 from pg_constraint
                  where conrelid = 'public.dezon_reviews'::regclass and conname = 'ck_dezon_reviews_kind') then
    raise exception '0103: thiếu ràng buộc ck_dezon_reviews_kind';
  end if;
  if exists (select 1 from pg_constraint
              where conrelid = 'public.dezon_reviews'::regclass and conname = 'ck_dezon_reviews_kind'
                and pg_get_constraintdef(oid) like '%''da''%') then
    raise exception '0103: ck_dezon_reviews_kind đã cho loại da';
  end if;
  if to_regclass('public.idx_dezon_reviews_ref_key') is not null then
    raise exception '0103: index idx_dezon_reviews_ref_key đã có';
  end if;
end $$;

alter table dezon_reviews drop constraint ck_dezon_reviews_kind;
alter table dezon_reviews add constraint ck_dezon_reviews_kind check (kind in ('sp', 'ncc', 'da'));

create index idx_dezon_reviews_ref_key on dezon_reviews (ref_key) where kind = 'da' and status = 'approved';

comment on table dezon_reviews is 'Review by the system admin (super) of products, suppliers and projects created by a non-main company. Approved products / suppliers are COPIED to the main company catalog (companies.is_main); main_ref links the copy so later approvals update it instead of creating duplicates. Approved projects are not copied: every company can view the original read only, without customer data and prices.';
comment on column dezon_reviews.company_id is 'Company that created the product / supplier / project (never the main company).';
comment on column dezon_reviews.kind is 'sp = product, ncc = supplier, da = project (listing in the shared project list).';
comment on column dezon_reviews.ref_key is 'Product: products.id as text. Supplier: normalized supplier name (NFC, collapsed whitespace, lower case). Project: projects.project_code.';
comment on column dezon_reviews.ref_name is 'Display name (product name, supplier name as typed, or project name when it was sent).';
comment on column dezon_reviews.status is 'pending, approved (product / supplier copied to the Dezon catalog; project listed for every company) or rejected (note = reason).';
comment on column dezon_reviews.main_ref is 'Copy in the main company: product id as text (products.id) or supplier name (company_settings nccInfo key). Null = not copied yet or copy removed; always null for projects.';

-- Xác minh sau
do $$ begin
  if not exists (select 1 from pg_constraint
                  where conrelid = 'public.dezon_reviews'::regclass and conname = 'ck_dezon_reviews_kind'
                    and pg_get_constraintdef(oid) like '%''da''%') then
    raise exception '0103: ck_dezon_reviews_kind chưa cho loại da';
  end if;
  if to_regclass('public.idx_dezon_reviews_ref_key') is null then
    raise exception '0103: thiếu index idx_dezon_reviews_ref_key';
  end if;
end $$;
