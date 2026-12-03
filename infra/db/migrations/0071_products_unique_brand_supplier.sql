-- Phiếu IT #19: cho nhập sản phẩm trùng mã khi KHÁC thương hiệu hoặc nhà cung cấp (vd mã T2408 của Aura Lighting và Ades).
-- Unique index của products thêm brand + supplier_name (coalesce '' như các trục biến thể). Index mới chỉ nới lỏng index cũ
-- nên dữ liệu đang có luôn thoả. Code: SaveDbProduct (materials/service_write.go) tìm dòng trùng theo mã + biến thể rồi
-- lọc tiếp theo thương hiệu / NCC (locTheoHang).
-- Quay lui (chỉ chạy được khi chưa có 2 SP cùng mã + biến thể khác hãng):
--   create unique index uq_products_company_id_product_code_coalesce_color_temp_2a8f830 on products (company_id, product_code,
--     coalesce(color_temperature_k, ''), coalesce(power_w, ''), coalesce(beam_angle_deg, ''), coalesce(color, ''), coalesce(size, ''));
--   drop index uq_products_company_code_variant_brand_supplier;

create unique index uq_products_company_code_variant_brand_supplier on products (company_id, product_code,
  coalesce(color_temperature_k, ''), coalesce(power_w, ''), coalesce(beam_angle_deg, ''), coalesce(color, ''), coalesce(size, ''),
  coalesce(brand, ''), coalesce(supplier_name, ''));

drop index if exists uq_products_company_id_product_code_coalesce_color_temp_2a8f830;
