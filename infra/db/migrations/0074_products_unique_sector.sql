-- Ngành Sơn nước test (son2, migration 0073) sao từ Sơn nước (son): cùng mã + màu + kích thước + hãng + NCC nhưng khác ngành
-- phải là 2 sản phẩm riêng. Thêm coalesce(sector, '') vào chỉ mục chống trùng của 0071.
-- Dữ liệu cũ đã duy nhất theo khoá hẹp hơn nên chắc chắn duy nhất theo khoá mới (thêm cột không làm sinh trùng).
-- Kiểm tra trước: chỉ mục của 0071 đang có.
-- Quay lui: drop index uq_products_company_code_variant_brand_supplier_sector; tạo lại chỉ mục của 0071
--   (lỗi nếu đã có 2 sản phẩm chỉ khác ngành: phải xoá / đổi mã bản son2 trước).

do $$ begin
  if to_regclass('public.uq_products_company_code_variant_brand_supplier') is null then
    raise exception '0074: thiếu chỉ mục uq_products_company_code_variant_brand_supplier (0071)';
  end if;
end $$;

drop index uq_products_company_code_variant_brand_supplier;

create unique index uq_products_company_code_variant_brand_supplier_sector on products (company_id, product_code,
  coalesce(color_temperature_k, ''), coalesce(power_w, ''), coalesce(beam_angle_deg, ''), coalesce(color, ''), coalesce(size, ''),
  coalesce(brand, ''), coalesce(supplier_name, ''), coalesce(sector, ''));

do $$ begin
  if to_regclass('public.uq_products_company_code_variant_brand_supplier_sector') is null then
    raise exception '0074: tạo chỉ mục không thành công';
  end if;
end $$;
