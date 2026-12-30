-- Bên gửi chọn gửi kèm giá trong yêu cầu báo giá (N73), mặc định không gửi.
--   quote_requests.sent_price_kind: loại giá đã gửi kèm: retail (giá bán lẻ), dealer (giá đại lý), sale (đơn giá bán); rỗng = không gửi giá.
--   quote_request_items.sent_price_vnd: đơn giá đã gửi kèm của dòng, giữ nguyên để đối chiếu; trống = không gửi. Lúc gửi máy chủ chép số này
--     vào unit_price_vnd để nhà cung cấp thấy giá điền sẵn và sửa được; quote_requests.subtotal_vnd vẫn trống tới khi nhà cung cấp lưu.
-- Code: yeu_cau_bao_gia.loai_gia_gui; yeu_cau_bao_gia_dong.gia_gui; module backend/internal/modules/quoterequests.
-- Kiểm tra trước: có hai bảng của 0125; các cột mới chưa có.
-- Xác minh sau: đủ cột và ràng buộc.
-- Quay lui: alter table quote_requests drop column sent_price_kind; alter table quote_request_items drop column sent_price_vnd;
--   rồi chạy bản server trước migration này (giá điền sẵn đã chép vào unit_price_vnd vẫn còn ở các yêu cầu đã gửi kèm giá).

do $$ begin
  if to_regclass('public.quote_requests') is null or to_regclass('public.quote_request_items') is null then
    raise exception '0127: thiếu bảng yêu cầu báo giá (chạy 0125 trước)';
  end if;
  if exists (select 1 from information_schema.columns
              where table_schema = 'public'
                and ((table_name = 'quote_requests' and column_name = 'sent_price_kind')
                  or (table_name = 'quote_request_items' and column_name = 'sent_price_vnd'))) then
    raise exception '0127: cột giá gửi kèm đã có';
  end if;
end $$;

alter table quote_requests
  add column sent_price_kind text not null default '',
  add constraint ck_quote_requests_sent_price_kind check (sent_price_kind in ('', 'retail', 'dealer', 'sale'));

alter table quote_request_items
  add column sent_price_vnd numeric(18,0),
  add constraint ck_quote_request_items_sent_price_vnd check (sent_price_vnd > 0);

comment on column quote_requests.sent_price_kind is 'Which project price the sender attached: retail, dealer or sale; empty = no price sent. Never shown to the supplier.';
comment on column quote_request_items.sent_price_vnd is 'Unit price (VND) the sender attached, kept unchanged; null = none. Copied into unit_price_vnd when sent so the supplier can edit it.';

-- Xác minh sau
do $$ begin
  if (select count(*) from information_schema.columns
       where table_schema = 'public'
         and ((table_name = 'quote_requests' and column_name = 'sent_price_kind' and data_type = 'text' and is_nullable = 'NO')
           or (table_name = 'quote_request_items' and column_name = 'sent_price_vnd' and data_type = 'numeric'))) <> 2 then
    raise exception '0127: thiếu cột giá gửi kèm';
  end if;
  if (select count(*) from pg_constraint
       where conname in ('ck_quote_requests_sent_price_kind', 'ck_quote_request_items_sent_price_vnd')) <> 2 then
    raise exception '0127: thiếu ràng buộc của giá gửi kèm';
  end if;
end $$;
