-- Cờ "công ty chính" (công ty chủ hệ thống: kho sản phẩm chung, Vua Thầu, báo cáo Lark, phạm vi nhà cung cấp).
-- Trước đây code nhận ra công ty chính bằng mã cứng 'dezon' nên không đổi được mã; nay nhận ra bằng cờ này, mã đổi tự do.
-- Code: cong_ty.la_cong_ty_chinh (db-map.json); filter la_cong_ty_chinh=is.true.
-- Kiểm tra trước: bảng companies có, cột is_main chưa có.
-- Quay lui: drop index uq_companies_is_main; alter table companies drop column is_main; rồi chạy bản server trước cột này
--   (bản cũ nhận ra công ty chính bằng mã 'dezon': đặt lại code = 'dezon' cho công ty chính nếu đã đổi).

do $$ begin
  if to_regclass('public.companies') is null then
    raise exception '0087: thiếu bảng companies';
  end if;
  if exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'companies' and column_name = 'is_main') then
    raise exception '0087: cột companies.is_main đã có';
  end if;
end $$;

alter table companies add column is_main boolean not null default false;

-- Công ty chính hiện tại: cùng quy tắc 0086 gán super - công ty mã 'dezon'; không có thì công ty duy nhất;
-- nhiều công ty mà không có 'dezon' thì không đánh dấu (chức năng của công ty chính tắt như trước, đặt tay bằng
-- update companies set is_main = true where code = '<mã>').
update companies set is_main = true where code = 'dezon';
update companies set is_main = true
 where not exists (select 1 from companies where code = 'dezon')
   and (select count(*) from companies) = 1;

-- Phục vụ: tìm công ty chính (Limit 1) + bảo đảm chỉ có tối đa 1 công ty chính.
create unique index uq_companies_is_main on companies (is_main) where is_main;

comment on column companies.is_main is 'Main (owner) company: shared product catalog, public bids, Lark product report, supplier scope. At most one row is true.';

do $$ begin
  if (select count(*) from companies where is_main) > 1 then
    raise exception '0087: có hơn 1 công ty chính';
  end if;
end $$;
