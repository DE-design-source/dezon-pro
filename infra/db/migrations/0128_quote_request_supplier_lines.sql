-- Nhà cung cấp tự bóc tách trong Bảng báo giá (N73): thêm dòng, đổi số lượng, không báo giá một dòng.
--   quote_request_items.is_added: dòng do nhà cung cấp thêm; line_id trống vì không có dòng bóc tách gốc (dòng của bên gửi vẫn bắt buộc có line_id).
--   quote_request_items.supplier_quantity: số lượng nhà cung cấp sửa trên dòng của bên gửi; quantity giữ nguyên số bên gửi yêu cầu; trống = không sửa.
--     Dòng do nhà cung cấp thêm ghi thẳng vào quantity nên cột này trống.
--   quote_request_items.is_excluded: nhà cung cấp không báo giá dòng này: không tính tiền, không đếm.
-- Các thay đổi này chỉ nằm trong báo giá, không ghi vào quotation_lines của bên gửi.
-- Code: yeu_cau_bao_gia_dong.ncc_them, so_luong_ncc, khong_bao_gia; module backend/internal/modules/quoterequests.
-- Kiểm tra trước: có bảng của 0125; các cột mới chưa có.
-- Xác minh sau: đủ cột và ràng buộc, line_id cho phép trống.
-- Quay lui: delete from quote_request_items where is_added; alter table quote_request_items drop column is_added (ràng buộc line_id, supplier_quantity
--   xoá theo), drop column if exists supplier_quantity, drop column is_excluded, alter column line_id set not null; rồi chạy bản server trước migration này
--   (mất dòng nhà cung cấp thêm và số lượng họ sửa; tạm tính đã lưu của các yêu cầu đó không khớp dòng còn lại cho tới khi nhà cung cấp lưu lại).

do $$ begin
  if to_regclass('public.quote_request_items') is null then
    raise exception '0128: thiếu bảng yêu cầu báo giá (chạy 0125 trước)';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public' and table_name = 'quote_request_items'
                and column_name in ('is_added', 'supplier_quantity', 'is_excluded')) then
    raise exception '0128: cột dòng của nhà cung cấp đã có';
  end if;
end $$;

alter table quote_request_items
  add column is_added          boolean not null default false,
  add column supplier_quantity numeric,
  add column is_excluded       boolean not null default false,
  alter column line_id drop not null,
  add constraint ck_quote_request_items_line_id check (is_added = (line_id is null)),
  add constraint ck_quote_request_items_supplier_quantity check (supplier_quantity is null or (supplier_quantity > 0 and not is_added));

comment on column quote_request_items.line_id is 'Source takeoff line (quotation_lines.id). Soft reference, never returned to the supplier. NULL only for lines added by the supplier (is_added).';
comment on column quote_request_items.quantity is 'Quantity asked for (snapshot), never changed by the supplier; for lines added by the supplier (is_added): their own quantity.';
comment on column quote_request_items.is_added is 'Line added by the supplier in the quote; it has no source takeoff line and is never written back to the takeoff.';
comment on column quote_request_items.supplier_quantity is 'Quantity changed by the supplier on a line of the sender; NULL = the quantity asked for. Used for the amount when present.';
comment on column quote_request_items.is_excluded is 'The supplier does not quote this line: no amount, not counted.';

-- Xác minh sau
do $$ begin
  if (select count(*) from information_schema.columns
       where table_schema = 'public' and table_name = 'quote_request_items'
         and ((column_name in ('is_added', 'is_excluded') and data_type = 'boolean' and is_nullable = 'NO')
           or (column_name = 'supplier_quantity' and data_type = 'numeric' and is_nullable = 'YES')
           or (column_name = 'line_id' and is_nullable = 'YES'))) <> 4 then
    raise exception '0128: thiếu cột dòng của nhà cung cấp';
  end if;
  if (select count(*) from pg_constraint
       where conrelid = 'public.quote_request_items'::regclass
         and conname in ('ck_quote_request_items_line_id', 'ck_quote_request_items_supplier_quantity')) <> 2 then
    raise exception '0128: thiếu ràng buộc dòng của nhà cung cấp';
  end if;
end $$;
