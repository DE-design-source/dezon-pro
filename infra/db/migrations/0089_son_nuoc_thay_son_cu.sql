-- "Sơn test" (ngành son2, đề mục 3.2.2.1) thay hẳn "Sơn nước" cũ (ngành son, đề mục 3.2.2): cây chỉ còn 3.2.2 Sơn nước, dùng ngành son2.
-- 1. Dòng bóc tách ở 3.2.2.1 chuyển về 3.2.2, tên đề mục "Sơn test" -> "Sơn nước".
-- 2. Sản phẩm ngành son (hoặc chưa đóng dấu ngành mà hạng mục là hạng mục sơn):
--    - đã có bản son2 cùng khoá chống trùng (công ty, mã, màu, kích thước, hãng, NCC...): combo, yêu thích, dòng bóc tách trỏ sang bản son2,
--      bản cũ cất vào quarantine.products + quarantine.product_paint_specs rồi bỏ khỏi products;
--    - chưa có bản son2: đổi ngành tại chỗ thành son2 (giữ nguyên id).
-- Kiểm tra trước: cột ngành, schema quarantine có; hai bảng quarantine mới chưa có. Xác minh cuối file: không còn son, không còn 3.2.2.1,
--   số sản phẩm sơn trước = sau + số bản đã cất.
-- Quay lui (phần sản phẩm): insert into products (<các cột của products trừ dealer_price (cột tự tính)>) overriding system value select <các cột đó> from quarantine.products
--   where quarantine_reason like '0089%'; tương tự product_paint_specs. Các bản đổi ngành tại chỗ, dòng bóc tách, combo, yêu thích: theo bản sao lưu
--   database trước khi chạy.

do $$ begin
  if not exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'products' and column_name = 'sector') then
    raise exception '0089: thiếu cột products.sector';
  end if;
  if to_regnamespace('quarantine') is null then raise exception '0089: thiếu schema quarantine'; end if;
  if to_regclass('quarantine.products') is not null or to_regclass('quarantine.product_paint_specs') is not null then
    raise exception '0089: quarantine.products / quarantine.product_paint_specs đã có';
  end if;
  -- Quyền xem đặt riêng cho 3.2.2.1 mà gộp im lặng thì dòng đang ẩn có thể hiện ra: dừng để quản trị viên đặt lại quyền trước
  if exists (select 1 from access_grants where grants::text like '%"3.2.2.1"%')
     or exists (select 1 from access_roles where grants::text like '%"3.2.2.1"%')
     or exists (select 1 from access_owner_grants where denied_items::text like '%"3.2.2.1"%') then
    raise exception '0089: còn quyền đặt riêng cho hạng mục 3.2.2.1, vào Phân quyền bỏ đặt riêng ở Sơn test rồi chạy lại';
  end if;
  -- VAT riêng (vatHm), cột báo giá riêng (bgCfg.colHm) của 3.2.2.1 mà bỏ qua thì báo giá đổi
  if exists (select 1 from project_data_entries where data_key in ('vatHm', 'bgCfg') and data_value::text like '%"3.2.2.1"%') then
    raise exception '0089: có dự án đặt VAT riêng hoặc cột báo giá riêng cho hạng mục 3.2.2.1, bỏ đặt riêng ở Sơn test rồi chạy lại';
  end if;
end $$;

-- Sản phẩm sơn cũ + khoá chống trùng (cùng biểu thức với uq_products_company_code_variant_brand_supplier_sector, trừ ngành)
create temp table _son on commit drop as
select p.id, coalesce(btrim(p.sector), '') as nganh,
  row(p.company_id, p.product_code, coalesce(p.color_temperature_k, ''), coalesce(p.power_w, ''), coalesce(p.beam_angle_deg, ''),
    coalesce(p.color, ''), coalesce(p.size, ''), coalesce(p.brand, ''), coalesce(p.supplier_name, ''))::text as khoa
from products p
where btrim(p.sector) in ('son', 'son2')
   or (coalesce(btrim(p.sector), '') = '' and lower(btrim(p.category)) in
     ('sơn nội thất', 'sơn ngoại thất', 'sơn lót', 'sơn chống thấm', 'sơn dầu', 'bả matit', 'sơn hiệu ứng', 'sơn sàn epoxy', 'dung môi & phụ gia'));

-- Mỗi khoá giữ 1 bản: ưu tiên son2, rồi son, rồi bản chưa đóng dấu. Không gộp khi mã trống (khoá chống trùng không áp cho mã null)
create temp table _bo on commit drop as
select s.id as cu, g.giu as moi
from _son s
join (select distinct on (khoa) khoa, id as giu from _son
      order by khoa, case nganh when 'son2' then 0 when 'son' then 1 else 2 end, id) g using (khoa)
join products p on p.id = s.id
where s.id <> g.giu and s.nganh <> 'son2' and p.product_code is not null and p.company_id is not null;

-- Bản son2 thay cho bản cũ phải cùng giá, chiết khấu, trạng thái duyệt; phiên bản báo giá đã chốt không được trỏ bản sắp cất
do $$
declare ds text;
begin
  select string_agg(b.cu || ' -> ' || b.moi, ', ') into ds
  from _bo b join products c on c.id = b.cu join products m on m.id = b.moi
  where (c.retail_price, c.dealer_discount_pct, c.is_approved) is distinct from (m.retail_price, m.dealer_discount_pct, m.is_approved);
  if ds is not null then raise exception '0089: bản son và son2 khác giá / chiết khấu / duyệt, chỉnh cho khớp rồi chạy lại: %', ds; end if;
  if exists (select 1 from project_data_entries d join _bo b on d.data_value::text like '%"spId": "' || b.cu || '"%' where d.data_key = 'bgHist') then
    raise exception '0089: phiên bản báo giá đã chốt còn trỏ sản phẩm ngành son sắp cất';
  end if;
end $$;

create table quarantine.products as
  select p.*, '0089: sơn nước cũ, đã có bản son2 id ' || b.moi as quarantine_reason, now() as quarantined_at
  from products p join _bo b on b.cu = p.id;
create table quarantine.product_paint_specs as
  select s.*, '0089: thông số sơn nước cũ, đã có bản son2 id ' || b.moi as quarantine_reason, now() as quarantined_at
  from product_paint_specs s join _bo b on b.cu = s.product_id;
alter table quarantine.products add constraint pk_quarantine_products primary key (id);
alter table quarantine.product_paint_specs add constraint pk_quarantine_product_paint_specs primary key (product_id);
comment on table quarantine.products is 'Products removed from the live catalog by a migration, kept for recovery (see quarantine_reason)';
comment on table quarantine.product_paint_specs is 'Paint specs of the rows in quarantine.products';

-- Combo và yêu thích trỏ sang bản giữ lại; đã có cặp đó rồi thì thôi. Dòng còn trỏ bản cũ tự mất theo khoá ngoại on delete cascade
insert into product_combos (product_id, companion_product_id, quantity, note, sort_order, created_at)
select distinct on (x.a, x.b) x.a, x.b, x.quantity, x.note, x.sort_order, x.created_at
from (select c.id, coalesce(m1.moi, c.product_id) a, coalesce(m2.moi, c.companion_product_id) b, c.quantity, c.note, c.sort_order, c.created_at
      from product_combos c left join _bo m1 on m1.cu = c.product_id left join _bo m2 on m2.cu = c.companion_product_id
      where m1.cu is not null or m2.cu is not null) x
where x.a <> x.b
order by x.a, x.b, x.id
on conflict (product_id, companion_product_id) do nothing;

insert into favorite_products (company_id, product_id, product_code, created_by, created_at)
select distinct on (f.company_id, b.moi) f.company_id, b.moi, f.product_code, f.created_by, f.created_at
from favorite_products f join _bo b on b.cu = f.product_id
order by f.company_id, b.moi, f.id
on conflict (company_id, product_id) do nothing;

-- Dòng bóc tách: nguồn sản phẩm (extra.spId), đề mục, tên đề mục
update quotation_lines l set extra = jsonb_set(l.extra, '{spId}', to_jsonb(b.moi::text))
from _bo b where l.extra ->> 'spId' = b.cu::text;
update quotation_lines set group_code = '3.2.2' || substr(group_code, length('3.2.2.1') + 1)
where group_code = '3.2.2.1' or group_code like '3.2.2.1.%';
update quotation_lines set category = 'Sơn nước' where category = 'Sơn test';
update quotation_lines set description = replace(description, 'Hạng mục: Sơn test', 'Hạng mục: Sơn nước')
where description like '%Hạng mục: Sơn test%';

delete from products p using _bo b where p.id = b.cu;
update products p set sector = 'son2' from _son s where s.id = p.id and p.sector is distinct from 'son2';

do $$
declare truoc int; sau int; cat int;
begin
  select count(*) into truoc from _son;
  select count(*) into sau from products p join _son s on s.id = p.id where p.sector = 'son2';
  select count(*) into cat from quarantine.products;
  if truoc <> sau + cat then raise exception '0089: lệch số sản phẩm sơn: trước %, sau %, đã cất %', truoc, sau, cat; end if;
  if exists (select 1 from products where btrim(sector) = 'son') then raise exception '0089: còn sản phẩm ngành son'; end if;
  if exists (select 1 from quotation_lines where group_code = '3.2.2.1' or group_code like '3.2.2.1.%') then
    raise exception '0089: còn dòng bóc tách ở 3.2.2.1';
  end if;
  if exists (select 1 from quotation_lines l join _bo b on l.extra ->> 'spId' = b.cu::text) then
    raise exception '0089: còn dòng bóc tách trỏ sản phẩm đã cất';
  end if;
end $$;
