-- Kinh doanh (H1/N62): bước tiếp theo bắt buộc khi ghi nhận chăm sóc - bước kế tiếp + hạn chót theo giờ.
-- Code: kd_cham_soc.buoc_tiep -> next_step, kd_cham_soc.han_buoc_tiep -> next_due_at (db-map.json); module
-- backend/internal/modules/sales (service_next_step.go: AddActivity / CreateRecording / UpdateTask / next-steps board).
-- Giữ tương thích cột cũ next_follow_up_date (hen_tiep) / next_note (ghi_chu_hen); dữ liệu cũ không backfill.
-- Kiểm tra trước: 2 cột và index chưa tồn tại.
-- Quay lui: drop index idx_sales_lead_activities_next_due; alter table sales_lead_activities drop column next_due_at, drop column next_step;
--           (mất bước tiếp theo + hạn chót đã lưu trên lần chăm sóc mới; lịch sử cũ giữ nguyên).

do $$ begin
  if exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'sales_lead_activities' and column_name = 'next_step') then
    raise exception '0101: cột sales_lead_activities.next_step đã có';
  end if;
  if exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'sales_lead_activities' and column_name = 'next_due_at') then
    raise exception '0101: cột sales_lead_activities.next_due_at đã có';
  end if;
  if to_regclass('public.idx_sales_lead_activities_next_due') is not null then
    raise exception '0101: index idx_sales_lead_activities_next_due đã có';
  end if;
end $$;

alter table sales_lead_activities add column next_step text not null default '';
alter table sales_lead_activities add column next_due_at timestamptz;
comment on column sales_lead_activities.next_step is 'Next step label chosen when logging care (required for active leads; empty on legacy rows / system logs / terminal stages).';
comment on column sales_lead_activities.next_due_at is 'Deadline of the next step (instant; entered as Vietnam date + time; required when next_step is required).';
-- Đọc bước tiếp theo theo hạn của 1 khách (NextStepSummary / UpdateTask / danh sách chờ việc tiếp theo - service_next_step.go).
create index idx_sales_lead_activities_next_due on sales_lead_activities (lead_id, next_due_at) where next_due_at is not null;

do $$ begin
  if not exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'sales_lead_activities' and column_name = 'next_step')
     or not exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'sales_lead_activities' and column_name = 'next_due_at')
     or to_regclass('public.idx_sales_lead_activities_next_due') is null then
    raise exception '0101: xác minh sau migration thất bại';
  end if;
end $$;
