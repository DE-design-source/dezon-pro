-- Phiếu chờ duyệt của nhà cung cấp có thêm loại "thêm nhà cung cấp vào dự án" (N68): tài khoản thuộc công ty loại nhà cung cấp
-- (companies.company_type = 'ncc') đang xem dự án Dezon được chia sẻ / dự án chung của công ty khác bấm "Thêm nhà cung cấp" thì máy chủ
-- tạo 1 phiếu chờ duyệt trong project_enroll_requests (không ghi thẳng). Super (gồm tài khoản Dev) duyệt -> tên được thêm vào khoá nccThem
-- của dự án đích (project_data) dưới ngữ cảnh công ty sở hữu dự án; từ chối kèm lý do.
--   kind = 'sp': ghi danh sản phẩm (N67, như cũ). kind = 'ncc': thêm nhà cung cấp; product_code = tên nhà cung cấp viết thường, gọn
--   khoảng trắng (khoá chặn trùng), product_name = tên như gõ, brand = '', quantity = 1, product = {"ten": tên}, line_id luôn NULL.
--   Phiếu có từ trước migration này là ghi danh sản phẩm: nhận default 'sp'.
-- Unique một phần uq_project_enroll_requests_pending đổi thành (company_id, kind, project_code, product_code) WHERE status = 'pending' để
--   tên nhà cung cấp không đụng mã sản phẩm trùng chữ; vẫn bắt đầu bằng company_id nên vẫn là index cho khoá ngoại company_id.
-- Code: cột loai của bảng yeu_cau_ghi_danh trong db-map.json; module backend/internal/modules/takeoff
--   (POST /api/v1/projects/:id/supplier-requests, GET /api/v1/enroll-requests?kind=sp|ncc|all, POST /api/v1/enroll-requests/:rid/resolve).
-- Kiểm tra trước: bảng project_enroll_requests có (0108), cột kind chưa có, index uq_project_enroll_requests_pending có.
-- Xác minh sau: cột kind NOT NULL default 'sp', CHECK ck_project_enroll_requests_kind, index unique một phần mới có đủ 4 cột.
-- Quay lui: delete from project_enroll_requests where kind = 'ncc'; drop index uq_project_enroll_requests_pending;
--   create unique index uq_project_enroll_requests_pending on project_enroll_requests (company_id, project_code, product_code)
--   where status = 'pending'; alter table project_enroll_requests drop column kind; rồi chạy bản server trước migration này
--   (mất các phiếu thêm nhà cung cấp; tên nhà cung cấp đã thêm khi duyệt giữ nguyên trong project_data).

do $$ begin
  if to_regclass('public.project_enroll_requests') is null then
    raise exception '0109: thiếu bảng project_enroll_requests (migration 0108)';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'project_enroll_requests' and column_name = 'kind') then
    raise exception '0109: cột project_enroll_requests.kind đã có';
  end if;
  if to_regclass('public.uq_project_enroll_requests_pending') is null then
    raise exception '0109: thiếu index uq_project_enroll_requests_pending';
  end if;
end $$;

alter table project_enroll_requests
  add column kind text not null default 'sp',
  add constraint ck_project_enroll_requests_kind check (kind in ('sp', 'ncc'));

-- Thực thi: tối đa 1 phiếu chờ duyệt / (công ty, loại, dự án, mã sản phẩm hoặc tên nhà cung cấp viết thường); cũng là index cho khoá ngoại company_id.
drop index uq_project_enroll_requests_pending;
create unique index uq_project_enroll_requests_pending on project_enroll_requests (company_id, kind, project_code, product_code)
  where status = 'pending';

comment on column project_enroll_requests.kind is 'sp = enroll one product into the project (N67) | ncc = add one supplier name to the project supplier list (project_data key nccThem, N68).';
comment on column project_enroll_requests.product_code is 'kind sp: product code (products.product_code) of the supplier company at send time. kind ncc: supplier name lower-cased with collapsed spaces (duplicate key).';
comment on column project_enroll_requests.product_name is 'kind sp: product name at send time (snapshot, shown in lists / notifications). kind ncc: supplier name as typed.';
comment on column project_enroll_requests.line_id is 'Quotation line (quotation_lines.id) created on approval of a kind sp request; NULL for kind ncc. Soft reference: the line may be deleted later in the project.';

-- Xác minh sau
do $$ begin
  if not exists (select 1 from information_schema.columns
                  where table_schema = 'public' and table_name = 'project_enroll_requests' and column_name = 'kind'
                    and is_nullable = 'NO' and data_type = 'text' and column_default like '''sp''%') then
    raise exception '0109: cột project_enroll_requests.kind sai hoặc thiếu';
  end if;
  if not exists (select 1 from pg_constraint
                  where conrelid = 'public.project_enroll_requests'::regclass and conname = 'ck_project_enroll_requests_kind') then
    raise exception '0109: thiếu ràng buộc ck_project_enroll_requests_kind';
  end if;
  if not exists (select 1 from pg_index i
                  where i.indexrelid = 'public.uq_project_enroll_requests_pending'::regclass
                    and i.indisunique and i.indnatts = 4 and i.indpred is not null) then
    raise exception '0109: index uq_project_enroll_requests_pending chưa đổi sang 4 cột';
  end if;
end $$;
