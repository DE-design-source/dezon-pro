-- Kinh doanh: đăng khách hàng thành dự án mời thầu công khai trên bid.vuathau.com.vn (2026-12-02, SPEC.md của repo DE-design-source/moi-thau).
-- Sale bật "Đăng mời thầu (Vua Thầu)" ở trang khách hàng và nhập tiêu đề, địa điểm, các mốc ngày, mô tả, kết quả; API công khai
-- GET /api/v1/public/bids (không đăng nhập) chỉ trả khách đang bật đăng của công ty Dezon, KHÔNG trả SĐT / email / địa chỉ / ghi chú.
-- Code: kd_khach_hang.moi_thau, moi_thau_* (db-map.json); module backend/internal/modules/sales (service_bid.go).
-- Kiểm tra trước: bảng sales_leads đã có, các cột bid_* chưa có.
-- Quay lui: alter table sales_leads drop column bid_published, drop column bid_title, drop column bid_province,
--   drop column bid_ward, drop column bid_description, drop column bid_result, drop column bid_open_date,
--   drop column bid_deadline, drop column bid_start_date, drop column bid_finish_date, drop column bid_published_at;
--   (mất nội dung mời thầu đã nhập; trang bid.vuathau.com.vn hết dự án).

do $$ begin
  if to_regclass('public.sales_leads') is null then
    raise exception '0062: thiếu bảng sales_leads';
  end if;
  if exists (select 1 from information_schema.columns
             where table_schema = 'public' and table_name = 'sales_leads' and column_name like 'bid\_%') then
    raise exception '0062: bảng sales_leads đã có cột bid_*';
  end if;
end $$;

-- Dòng cũ nhận giá trị mặc định: chưa đăng, chữ rỗng, ngày null. Bật đăng bắt buộc có tiêu đề, tỉnh / thành phố, hạn đóng thầu
-- (kiểm ở service, báo lỗi tiếng Việt).
alter table sales_leads
  add column bid_published    boolean     not null default false,
  add column bid_title        text        not null default '',
  add column bid_province     text        not null default '',
  add column bid_ward         text        not null default '',
  add column bid_description  text        not null default '',
  add column bid_result       text        not null default '',
  add column bid_open_date    date,
  add column bid_deadline     date,
  add column bid_start_date   date,
  add column bid_finish_date  date,
  add column bid_published_at timestamptz;

comment on column sales_leads.bid_published is 'true = listed publicly as a bid invitation on bid.vuathau.com.vn (only leads of the Dezon company are exposed).';
comment on column sales_leads.bid_title is 'Public project title of the bid invitation (required while bid_published).';
comment on column sales_leads.bid_province is 'Province / city shown publicly (required while bid_published).';
comment on column sales_leads.bid_ward is 'Ward / commune shown publicly; never the detailed address.';
comment on column sales_leads.bid_description is 'Public description: lines "1. ..." are headings, lines "- ..." are bullets.';
comment on column sales_leads.bid_result is 'Public announcement of the bid result; empty = not announced.';
comment on column sales_leads.bid_open_date is 'Date bidding opens (business date, Vietnam time); null = not set.';
comment on column sales_leads.bid_deadline is 'Last day to join the bid (business date, Vietnam time; required while bid_published).';
comment on column sales_leads.bid_start_date is 'Expected construction start date; null = not set.';
comment on column sales_leads.bid_finish_date is 'Expected completion date; null = not set.';
comment on column sales_leads.bid_published_at is 'When bid_published last switched from false to true (set by the service); null = never published.';

-- Xác minh sau
do $$ begin
  if (select count(*) from information_schema.columns
      where table_schema = 'public' and table_name = 'sales_leads' and column_name in ('bid_published', 'bid_title', 'bid_province',
        'bid_ward', 'bid_description', 'bid_result', 'bid_open_date', 'bid_deadline', 'bid_start_date', 'bid_finish_date', 'bid_published_at')) <> 11 then
    raise exception '0062: thiếu cột bid_* của sales_leads';
  end if;
end $$;
