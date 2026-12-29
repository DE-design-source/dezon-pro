-- Bên gửi chọn cột nhà cung cấp được thấy trong yêu cầu báo giá (N73).
--   quote_requests.sent_columns: mảng khoá cột đã chọn, theo thứ tự hiện. Tên sản phẩm và số lượng luôn gửi nên không có trong mảng.
--     Yêu cầu đã gửi trước migration này nhận mặc định = đúng các cột nhà cung cấp đang thấy.
--   quote_request_items: thêm loại sản phẩm, tầng, phòng, mã số bản vẽ vào bản chụp (yêu cầu cũ để trống). Bản chụp luôn lưu đủ mọi cột;
--     cột không được chọn do máy chủ xoá nội dung khi trả cho nhà cung cấp.
--   quote_request_items.specs: thông số sản phẩm đã chọn, {"sp.<cột trong code>": chữ}, máy chủ chép từ danh mục lúc gửi (yêu cầu cũ: {}).
-- Code: yeu_cau_bao_gia.cot_gui; yeu_cau_bao_gia_dong.loai, tang, phong, ma_so_ban_ve, thong_so; module backend/internal/modules/quoterequests.
-- Kiểm tra trước: có hai bảng của 0125; các cột mới chưa có.
-- Xác minh sau: đủ cột, NOT NULL, có ràng buộc kiểu mảng / đối tượng.
-- Quay lui: alter table quote_requests drop column sent_columns; alter table quote_request_items drop column product_type, drop column floor,
--   drop column room, drop column drawing_code, drop column specs; rồi chạy bản server trước migration này (mất lựa chọn cột: nhà cung cấp lại thấy đủ các cột cũ).

do $$ begin
  if to_regclass('public.quote_requests') is null or to_regclass('public.quote_request_items') is null then
    raise exception '0126: thiếu bảng yêu cầu báo giá (chạy 0125 trước)';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public'
                and ((table_name = 'quote_requests' and column_name = 'sent_columns')
                  or (table_name = 'quote_request_items' and column_name in ('product_type', 'floor', 'room', 'drawing_code', 'specs')))) then
    raise exception '0126: cột mới của yêu cầu báo giá đã có';
  end if;
end $$;

alter table quote_requests
  add column sent_columns jsonb not null default '["image","productCode","brand","description","dimensions","unit"]',
  add constraint ck_quote_requests_sent_columns check (jsonb_typeof(sent_columns) = 'array');

alter table quote_request_items
  add column product_type text not null default '',
  add column floor        text not null default '',
  add column room         text not null default '',
  add column drawing_code text not null default '',
  add column specs        jsonb not null default '{}',
  add constraint ck_quote_request_items_specs check (jsonb_typeof(specs) = 'object');

comment on column quote_requests.sent_columns is 'Item columns the sender chose to show to the supplier, JSON array of keys in display order: image, productCode, brand, productType, description, dimensions, floor, room, drawingCode, unit, then sp.<column> for product specs. Product name and quantity are always shown. Other columns are blanked by the server.';
comment on column quote_request_items.product_type is 'Product type when sent (snapshot).';
comment on column quote_request_items.floor is 'Floor when sent (snapshot).';
comment on column quote_request_items.room is 'Room when sent (snapshot).';
comment on column quote_request_items.drawing_code is 'Drawing code when sent (snapshot).';
comment on column quote_request_items.specs is 'Product specs the sender chose, copied from the catalog when sent: JSON object {sp.<column>: text}.';

-- Xác minh sau
do $$ begin
  if (select count(*) from information_schema.columns
       where table_schema = 'public' and is_nullable = 'NO'
         and ((table_name = 'quote_requests' and column_name = 'sent_columns' and data_type = 'jsonb')
           or (table_name = 'quote_request_items' and column_name in ('product_type', 'floor', 'room', 'drawing_code') and data_type = 'text')
           or (table_name = 'quote_request_items' and column_name = 'specs' and data_type = 'jsonb'))) <> 6 then
    raise exception '0126: thiếu cột của yêu cầu báo giá';
  end if;
  if not exists (select 1 from pg_constraint
                  where conrelid = 'public.quote_requests'::regclass and conname = 'ck_quote_requests_sent_columns') then
    raise exception '0126: thiếu ràng buộc ck_quote_requests_sent_columns';
  end if;
  if not exists (select 1 from pg_constraint
                  where conrelid = 'public.quote_request_items'::regclass and conname = 'ck_quote_request_items_specs') then
    raise exception '0126: thiếu ràng buộc ck_quote_request_items_specs';
  end if;
end $$;
