-- Kinh doanh (H3/N64): khối "Phạm vi công việc" (chọn nhiều) + số liệu có cấu trúc trên hồ sơ khách.
-- Code: kd_khach_hang.pham_vi -> work_scope, pham_vi_khac -> work_scope_note, dien_tich_san -> floor_area_m2,
-- kich_thuoc -> dimensions (db-map.json); module backend/internal/modules/sales (fields/leadOut + service_scope_ai.go).
-- Giữ nguyên categories / scale_note / note / concept_note cũ; không backfill tự động.
-- Kiểm tra trước: 4 cột / ràng buộc chưa tồn tại.
-- Quay lui: alter table sales_leads drop constraint ck_sales_leads_floor_area, drop constraint ck_sales_leads_dimensions_len,
--           drop constraint ck_sales_leads_work_scope_note_len, drop constraint ck_sales_leads_work_scope_len;
--           alter table sales_leads drop column dimensions, drop column floor_area_m2, drop column work_scope_note, drop column work_scope;
--           (mất dữ liệu Phạm vi / Diện tích / Kích thước đã nhập; categories/note cũ giữ nguyên).

do $$ begin
  if exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'sales_leads' and column_name = 'work_scope') then
    raise exception '0102: cột sales_leads.work_scope đã có';
  end if;
  if exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'sales_leads' and column_name = 'floor_area_m2') then
    raise exception '0102: cột sales_leads.floor_area_m2 đã có';
  end if;
end $$;

alter table sales_leads
  add column work_scope text[] not null default '{}',
  add column work_scope_note text not null default '',
  add column floor_area_m2 numeric(12,2),
  add column dimensions text not null default '';

comment on column sales_leads.work_scope is 'Work scope keys chosen on the customer form (multi-select; max 10; keys validated by the service).';
comment on column sales_leads.work_scope_note is 'Free-text note when work_scope includes "khac" (max 300 chars).';
comment on column sales_leads.floor_area_m2 is 'Floor area in square metres (structured field; null = not set; 0..1,000,000).';
comment on column sales_leads.dimensions is 'Free-text dimensions, e.g. "4.6 x 18 m" (max 100 chars).';

alter table sales_leads
  add constraint ck_sales_leads_work_scope_len check (cardinality(work_scope) <= 10),
  add constraint ck_sales_leads_work_scope_note_len check (char_length(work_scope_note) <= 300),
  add constraint ck_sales_leads_floor_area check (floor_area_m2 is null or (floor_area_m2 >= 0 and floor_area_m2 <= 1000000)),
  add constraint ck_sales_leads_dimensions_len check (char_length(dimensions) <= 100);

do $$ begin
  if not exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'sales_leads' and column_name = 'work_scope')
     or not exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'sales_leads' and column_name = 'work_scope_note')
     or not exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'sales_leads' and column_name = 'floor_area_m2')
     or not exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'sales_leads' and column_name = 'dimensions')
     or not exists (select 1 from pg_constraint where conname = 'ck_sales_leads_work_scope_len') then
    raise exception '0102: xác minh sau migration thất bại';
  end if;
end $$;
