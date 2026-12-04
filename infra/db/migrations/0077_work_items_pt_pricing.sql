-- Đầu vào giá của công tác (thư viện Phần thô) giống bảng Phần thô ở Bóc tách: giá cost nhà thầu, chiết khấu nhà thầu,
-- lợi nhuận / giá vốn mục tiêu, chiết khấu khách hàng. Code: cong_tac.gia_cost / ck_nha_thau_pct / ln_muc_tieu_pct / ck_khach_pct
-- (db-map.json), client giaNCC / ckNT / mkPct / ckKH. Phần trăm ghi số nguyên (10 = 10%). Máy chủ chỉ lưu; client tính
-- Giá đại lý = round(giaNCC * (1 - ckNT/100)), Đơn giá = MROUND(Giá đại lý * (1 + mkPct/100), 1000). Công tác cũ giữ NULL.
-- Kiểm tra trước: cột chưa có (add column báo lỗi nếu đã có -> cả file quay lui).
-- Quay lui: alter table work_items drop column cost_price, drop column contractor_discount_pct,
--   drop column target_markup_pct, drop column customer_discount_pct;

alter table work_items
  add column cost_price numeric,
  add column contractor_discount_pct numeric,
  add column target_markup_pct numeric,
  add column customer_discount_pct numeric,
  add constraint ck_work_items_cost_price check (cost_price >= 0),
  add constraint ck_work_items_contractor_discount_pct check (contractor_discount_pct between 0 and 100),
  add constraint ck_work_items_target_markup_pct check (target_markup_pct >= 0),
  add constraint ck_work_items_customer_discount_pct check (customer_discount_pct between 0 and 100);

comment on column work_items.cost_price is 'Contractor cost price (VND) before the contractor discount; NULL = not entered. Hidden with the "pt" secure group';
comment on column work_items.contractor_discount_pct is 'Contractor discount, whole-number percent (10 = 10%); dealer price = round(cost_price * (1 - pct/100)). Hidden with the "pt" secure group';
comment on column work_items.target_markup_pct is 'Target profit over cost, whole-number percent; unit price = MROUND(dealer price * (1 + pct/100), 1000). Hidden with the "pt" secure group';
comment on column work_items.customer_discount_pct is 'Discount for the customer, whole-number percent; NULL = not entered';

-- Xác minh sau
do $$
declare
  c text;
begin
  foreach c in array array['cost_price', 'contractor_discount_pct', 'target_markup_pct', 'customer_discount_pct'] loop
    if not exists (select 1 from information_schema.columns
        where table_schema = 'public' and table_name = 'work_items' and column_name = c) then
      raise exception '0077: thiếu cột work_items.%', c;
    end if;
  end loop;
  if (select count(*) from pg_constraint where conrelid = 'public.work_items'::regclass and conname in (
      'ck_work_items_cost_price', 'ck_work_items_contractor_discount_pct',
      'ck_work_items_target_markup_pct', 'ck_work_items_customer_discount_pct')) <> 4 then
    raise exception '0077: thiếu ràng buộc CHECK của work_items';
  end if;
end $$;
