-- Ngành "Sơn nước test · sản phẩm" (nganh = 'son2', đề mục 3.2.2.1 "Sơn test", chỉ bản Go): mọi thông số Sơn nước + khối
-- định mức / độ phủ theo file "sơn nước v2.xlsx" (khối "Key Product Info"), nguồn backend/internal/shared/specs/js/son2-spec.js.
-- 11 cột thông số mới vào product_paint_specs (chữ tự do, như các cột thông số sơn khác) + tạo lại view product_catalog kèm các cột này.
-- Thông số trùng Sơn nước dùng lại cột có sẵn (ĐỘ PHỦ = "Độ phủ gốc (TDS)" -> coverage, SỐ LỚP -> coat_count...).
-- Code: db_san_pham.columns (db-map.json): phan_khuc_son, vai_tro, do_phu_min, do_phu_max, dv_do_phu, co_so_do_phu, do_phu_tinh,
--   dinh_muc_m2, dv_dinh_muc, so_lop_min, so_lop_max.
-- Kiểm tra trước: view product_catalog đang có đủ 197 cột (sau 0070), các cột chưa có (add column báo lỗi nếu đã có -> cả file quay lui).
-- Quay lui: drop view product_catalog; tạo lại view theo 0070_ct_cb_tu_dien.sql (hoặc infra/db/schema.sql trước migration này);
--   alter table product_paint_specs drop column market_segment, drop column coat_role, drop column coverage_min,
--     drop column coverage_max, drop column coverage_unit, drop column coverage_basis, drop column coverage_calc,
--     drop column consumption_rate, drop column consumption_unit, drop column coats_min, drop column coats_max;

do $$
declare n int;
begin
  if to_regclass('public.product_catalog') is null then raise exception '0073: thiếu view product_catalog'; end if;
  select count(*) into n from information_schema.columns where table_schema = 'public' and table_name = 'product_catalog';
  if n <> 197 then raise exception '0073: view product_catalog có % cột, cần 197 (chạy 0070 trước)', n; end if;
end $$;

alter table product_paint_specs
  add column market_segment text,
  add column coat_role text,
  add column coverage_min text,
  add column coverage_max text,
  add column coverage_unit text,
  add column coverage_basis text,
  add column coverage_calc text,
  add column consumption_rate text,
  add column consumption_unit text,
  add column coats_min text,
  add column coats_max text;

comment on column product_paint_specs.market_segment is 'Market segment of a paint product (Phổ thông / Trung cấp / Cao cấp / Siêu cao cấp), free text';
comment on column product_paint_specs.coat_role is 'Role of the product in a paint system (lót / phủ / bả / chống thấm / dung môi), free text';
comment on column product_paint_specs.coverage_min is 'Minimum spreading rate as a number (unit in coverage_unit), free text';
comment on column product_paint_specs.coverage_max is 'Maximum spreading rate as a number (unit in coverage_unit), free text';
comment on column product_paint_specs.coverage_unit is 'Unit of coverage_min / coverage_max / coverage_calc (m2/L or m2/kg), free text';
comment on column product_paint_specs.coverage_basis is 'Whether the coverage figures are per coat or for all coats (Mỗi lớp / Tổng các lớp), free text';
comment on column product_paint_specs.coverage_calc is 'Spreading rate used for quantity take-off (unit in coverage_unit), free text';
comment on column product_paint_specs.consumption_rate is 'Consumption per m2 used for quantity take-off (unit in consumption_unit), free text';
comment on column product_paint_specs.consumption_unit is 'Unit of consumption_rate (L/m2 or kg/m2), free text';
comment on column product_paint_specs.coats_min is 'Minimum number of coats (1 / 2 / 3), free text; coat_count stays the single recommended value';
comment on column product_paint_specs.coats_max is 'Maximum number of coats (1 / 2 / 3), free text';

drop view product_catalog;
create view product_catalog as
 SELECT p.id,
    p.product_code,
    p.product_name,
    p.product_line,
    p.category,
    p.product_group,
    p.brand,
    p.supplier_name,
    p.power_w,
    p.color_temperature_k,
    p.beam_angle_deg,
    p.color,
    p.material,
    p.ip_rating,
    p.warranty_years,
    p.unit,
    p.retail_price,
    p.dealer_discount_pct,
    p.image_urls,
    p.datasheet_url,
    p.status,
    p.note,
    p.updated_at,
    p.company_id,
    p.is_approved,
    p.approved_by,
    p.approved_at,
    p.created_by,
    p.created_at,
    p.updated_by,
    p.variant_group,
    p.sector,
    p.size,
    p.caution,
    p.features,
    p.installation_type,
    p.surface_finish,
    p.spec_sheet_url,
    p.installation_guide_url,
    p.drawing_file_url,
    p.dealer_price,
    s0.luminous_flux_lm,
    s0.tilt_angle_deg,
    s0.height_mm,
    s0.diameter_mm,
    s0.cutout_mm,
    s0.cri,
    s0.luminous_efficacy_lm_w,
    s0.ugr,
    s0.sdcm,
    s0.coi,
    s0.lifespan,
    s0.led_chip_type,
    s0.protection_class,
    s0.has_separate_driver,
    s0.driver_name,
    s0.driver_code,
    s0.driver_brand,
    s0.driver_mounting_position,
    s0.control_compatibility,
    s0.max_output_current_ma,
    s0.led_chip_name,
    s0.driver_price,
    s1.flush_system,
    s1.flush_volume,
    s1.design,
    s1.rough_in_distance,
    s1.water_pressure,
    s1.lid_type,
    s1.faucet_type,
    s1.shower_type,
    s1.control_type,
    s1.massage_function,
    s1.bowl_count,
    s1.flow_rate,
    s1.valve_cartridge,
    s1.shower_head_size,
    s1.spray_modes,
    s1.faucet_hole_count,
    s1.overflow_hole,
    s1.capacity,
    s1.power_supply,
    s1.compatible_toilet,
    s1.thickness,
    s2.coverage,
    s2.drying_time,
    s2.coat_count,
    s2.physical_state,
    s2.odor,
    s2.odor_threshold,
    s2.ph_value,
    s2.melting_freezing_point,
    s2.boiling_point,
    s2.flash_point,
    s2.flammability,
    s2.explosive_limits,
    s2.vapor_pressure,
    s2.vapor_density,
    s2.water_solubility,
    s2.viscosity,
    s2.particle_characteristics,
    s2.relative_density,
    s3.component_type,
    s3.socket_count,
    s3.plug_type,
    s3.gang_count,
    s3.circuit_type,
    s3.operation_type,
    s3.indicator_light,
    s3.safety_shutter,
    s3.pack_quantity,
    s3.rated_current_a,
    s3.rated_voltage_v,
    s3.max_power_w,
    s3.max_load_power_w,
    s3.min_load_power_w,
    s3.load_type,
    s3.operation_cycles,
    s3.frequency_hz,
    s3.contact_material,
    s3.flame_resistance,
    s3.standards,
    s3.certifications,
    s3.usb_a_port_count,
    s3.usb_c_port_count,
    s3.usb_charging_power_w,
    s3.usb_output,
    s3.signal_connector_type,
    s3.smart_integration,
    s3.connectivity_protocol,
    s3.compatible_ecosystem,
    s3.neutral_wire,
    s3.sensor_type,
    s3.smart_features,
    s3.module_count,
    s3.face_width_mm,
    s3.face_height_mm,
    s3.face_depth_mm,
    s3.mounting_box_type,
    s3.min_box_depth_mm,
    s3.max_wire_cross_section,
    s4.unit_type,
    s4.cooling_capacity_kw,
    s4.capacity_hp,
    s4.capacity_btu,
    s4.operation_mode,
    s4.compressor_type,
    s4.refrigerant,
    s4.hvac_power_supply,
    s4.origin_country,
    s4.power_input_kw,
    s4.energy_efficiency,
    s4.energy_label,
    s4.airflow_m3h,
    s4.indoor_noise_db,
    s4.outdoor_noise_db,
    s4.cooling_area,
    s4.air_filtration,
    s4.hvac_control_type,
    s4.liquid_pipe,
    s4.gas_pipe,
    s4.max_pipe_length_m,
    s4.max_height_diff_m,
    s4.drain_pipe,
    s4.power_cable,
    s4.control_cable,
    s4.panel_model,
    s4.max_indoor_units,
    s4.refrigerant_charge,
    s4.indoor_unit_dimensions,
    s4.indoor_unit_weight_kg,
    s4.outdoor_unit_dimensions,
    s4.outdoor_unit_weight_kg,
    s4.panel_cutout_size,
    s4.installation_location,
    s4.outdoor_bracket,
    s4.min_clearance,
    s4.installation_note,
    s4.material_spec,
    s5.tile_body,
    s5.water_absorption,
    s5.slip_resistance,
    s5.box_packing,
    s3.pole_count,
    s3.breaking_capacity,
    s3.residual_current,
    s3.trip_curve,
    s3.overall_dimensions,
    s3.mounting_method,
    s3.endurance_cycles,
    s3.operating_temperature,
    s3.weight_text,
    s3.warranty_text,
    s3.module_capacity,
    s3.cutout_dimensions,
    s3.material_thickness,
    s3.included_accessories,
    s2.market_segment,
    s2.coat_role,
    s2.coverage_min,
    s2.coverage_max,
    s2.coverage_unit,
    s2.coverage_basis,
    s2.coverage_calc,
    s2.consumption_rate,
    s2.consumption_unit,
    s2.coats_min,
    s2.coats_max
   FROM ((((((public.products p
     LEFT JOIN public.product_lighting_specs s0 ON ((s0.product_id = p.id)))
     LEFT JOIN public.product_sanitary_specs s1 ON ((s1.product_id = p.id)))
     LEFT JOIN public.product_paint_specs s2 ON ((s2.product_id = p.id)))
     LEFT JOIN public.product_switch_socket_specs s3 ON ((s3.product_id = p.id)))
     LEFT JOIN public.product_hvac_specs s4 ON ((s4.product_id = p.id)))
     LEFT JOIN public.product_tile_specs s5 ON ((s5.product_id = p.id)));

comment on view product_catalog is 'products + the 6 per-sector spec tables, one row per product with every column. Read-only: writes go to the base tables (the data layer splits them). Recreate this view (drop + create) whenever a column is added to products or to any product_*_specs table.';

-- Xác minh sau
do $$
declare n int;
begin
  select count(*) into n from information_schema.columns where table_schema = 'public' and table_name = 'product_catalog';
  if n <> 208 then raise exception '0073: view product_catalog có % cột, cần 208', n; end if;
  select count(*) into n from information_schema.columns where table_schema = 'public' and table_name = 'product_catalog'
    and column_name in ('market_segment', 'coat_role', 'coverage_min', 'coverage_max', 'coverage_unit', 'coverage_basis', 'coverage_calc',
      'consumption_rate', 'consumption_unit', 'coats_min', 'coats_max');
  if n <> 11 then raise exception '0073: view product_catalog thiếu cột sơn nước test (% / 11)', n; end if;
end $$;
