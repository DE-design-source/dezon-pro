# Bộ spec cải tiến trang khách hàng Kinh doanh (H1–H3)

| Mục | Giá trị |
|---|---|
| Ngày lập | 2026-12-21 |
| Nhánh | `feature/kd-customer-improvements` (từ `src_N` commit `81ebfaa`) |
| Nguồn yêu cầu | 3 ảnh UX audit ngày 20/12/2026, màn `pro.dezon.vn/dezon/kinh-doanh/352` (công ty Dezon, khách ID `352`) |
| Trạng thái | **Đã duyệt** — H1/N62, H2/N63, H3/N64 đã triển khai local 2026-12-21 (chờ deploy production) |
| Phân hệ | Kinh doanh (`sales`) → trang khách hàng dạng dashboard (`/kinh-doanh/:leadId?`) |
| Mã roadmap đề xuất | [N62](../../roadmap.md) H1 · [N63](../../roadmap.md) H2 · [N64](../../roadmap.md) H3 (đã thêm vào roadmap 21/12/2026) |

> Đây là 3 **đề xuất cải tiến UX + nghiệp vụ**, không phải bug môi trường. Code hiện tại mới có nền tảng: ghi nhận chăm sóc, lịch hẹn, task, dời giai đoạn, ghi chú, phân tích AI. Các hành vi “bắt buộc bước tiếp theo”, “checklist chuyển bước” và “AI tách số liệu phạm vi” **chưa được lập trình** — spec này chốt phạm vi, thiết kế, file sửa và ước lượng để review.

---

## 1. Tóm tắt 3 đề xuất

| Mã | Tên đề xuất (theo ảnh) | Ưu tiên ảnh | Vấn đề hiện tại | Kết quả mong muốn | Ước lượng (pd) |
|---|---|---|---|---|---|
| **H1 → N62** | Khách 5 sao chưa có việc tiếp theo → bắt buộc hẹn bước kế tiếp | Quan trọng | Ghi nhận chăm sóc / hoàn thành task vẫn để trống “Việc tiếp theo”; khách bị bỏ quên | Bắt buộc chọn Bước tiếp theo + Hạn chót khi ghi nhận; chặn tick xong task cuối khi chưa có việc tiếp theo; có danh sách khách quá hạn / thiếu việc tiếp theo | 8–10 (MVP 5–7) |
| **H2 → N63** | Đã tư vấn nhưng vẫn ở Tiếp cận → gợi ý chuyển bước theo checklist | Quan trọng | Khách đã gọi/tư vấn nhưng giai đoạn vẫn “Tiếp cận”; đổi bước tự do không có điều kiện | Gợi ý bước kế tiếp theo checklist bắt buộc; nút “Chuyển sang …” chỉ bật khi đủ mục có `*`; có “Ghi nhận & nhắc sau 3 ngày” | 8.5–10.5 |
| **H3 → N64** | Phạm vi “Trọn gói” trải hồ sơ, ghi chú lấp số → 1 ô Phạm vi, AI điền số liệu | Trung bình | Hạng mục, phạm vi, quy mô rải rác; ghi chú lẫn số liệu (diện tích, kích thước); AI chưa tách số | 1 khối “Phạm vi công việc” chọn nhiều; AI tách số từ ghi chú/tương tác thành ô có cấu trúc để người dùng xác nhận; ghi chú chỉ còn ý định tính | 10–13 |
| | | | | **Tổng** | **26.5–33.5 pd** (≈ 27–34 pd) |

Chi tiết từng task:
- [01-h1-buoc-tiep-theo-bat-buoc.md](01-h1-buoc-tiep-theo-bat-buoc.md)
- [02-h2-goi-y-chuyen-buoc-checklist.md](02-h2-goi-y-chuyen-buoc-checklist.md)
- [03-h3-pham-vi-ai-tach-so-lieu.md](03-h3-pham-vi-ai-tach-so-lieu.md)

---

## 2. Hiện trạng code liên quan (đo từ nhánh `src_N` 81ebfaa)

### 2.1 Frontend — trang khách hàng Kinh doanh

| Thành phần | File | Đang làm gì (liên quan H1–H3) |
|---|---|---|
| Toàn trang khách hàng | `frontend/src/pages/KinhDoanh/components/customer/CustomerDashboard.jsx` | Ghép `CdHeader`, `CdProfile`, `CdCare`, `CdNext`, `CdTasks`, `CdScore`, `CdAi`, `CdLive`… |
| Header + dải giai đoạn | `.../customer/CdHeader.jsx` | Hiển thị `STAGE_LABEL[l.stage]`, `FLOW` 9 bước; bấm 1 bước gọi `onMove(l.id, s)` ngay lập tức (H2) |
| Hồ sơ khách | `.../customer/CdProfile.jsx` | Hiển thị `categories` (Hạng mục quan tâm), `scale` (Quy mô), `concept`, `notes` (Ghi chú nội bộ), tài liệu… (H3) |
| Form khách hàng | `.../components/LeadModal.jsx` | Sửa `categories` (chọn từ `LEAD_CATEGORIES`), `scale` + đơn vị, `concept`, `notes`; chưa có khối “Phạm vi công việc” + trường số liệu riêng (H3) |
| Cập nhật chăm sóc | `.../customer/CdCare.jsx` | Form đầy đủ có “Hẹn chăm sóc tiếp” (`form.next`, date) + “Việc cần làm” (`form.nextNote`) **không bắt buộc**; ghi nhanh `quick()` gửi `next:''`, `nextNote:''`; gọi `POST /sales/leads/:id/activities` qua `onAddInteraction` (H1) |
| Việc tiếp theo | `.../customer/CdNext.jsx` | Lịch hẹn (`/appointments`) + đọc các mốc `next` / `nextNote` của lịch sử chăm sóc (`follow`, `followLate`) hiển thị mục “Hẹn chăm sóc tiếp”; hiện chỉ date, chưa có giờ hạn / bước chuẩn hoá (H1) |
| Danh sách Task | `.../customer/CdTasks.jsx` | Tick xong gọi `updateTask({done:true})` không kiểm tra còn việc tiếp theo hay không (H1) |
| Chỉ số đánh giá | `.../customer/CdScore.jsx` + `backend/internal/modules/sales/service_score.go` | Câu “Phạm vi” là câu con thứ 1 của tiêu chí `nhucau`, có 5 lựa chọn; lưu `sales_lead_scores` (H3) |
| Khối AI | `.../customer/CdAi.jsx`, `CdAiChat.jsx`, `service_insight*.go` | Đã có Gemini cho phân tích/hỏi đáp/đọc sổ đỏ/chính tả; chưa có endpoint tách số liệu phạm vi (H3) |
| Hành vi trang | `frontend/src/pages/KinhDoanh/KinhDoanh.jsx` | `patchLead()` gọi `PATCH /sales/leads/:id`; `addInteraction()` gọi `POST .../activities`; `moveLead()` gọi `patchLead({stage})` rồi mở `HandoffModal` theo `HANDOFF_CONFIG`; `confirmStaffReq()` ghi activity `next:''` |
| API client | `frontend/src/pages/KinhDoanh/customerApi.js` | `listAppointments/addAppointment`, `listTasks/addTask/updateTask`, `generateInsights/chatInsight/readLandCert`… |
| Hằng số giai đoạn | `frontend/src/data/kinhDoanhData.js` | `STAGES` 12 giá trị, `STAGE_LABEL`, `HANDOFF_CONFIG`; danh mục hạng mục `LEAD_CATEGORY_GROUPS` |
| Quyền UI | `frontend/src/services/accessService.js` | Module `kinhdoanh` × tab `pipeline` (Khách hàng) × action `view/create/edit/delete/export` |

### 2.2 Backend — module `sales`

| Thành phần | File | Đang làm gì |
|---|---|---|
| Khung module | `backend/internal/modules/sales/service.go` | `stages` 12 giá trị; `AddActivity()` đọc `next`/`nextNote` **tuỳ chọn**; `UpdateLead()` xử lý `stage` (kể cả `stage_changed_at`, `won_at`); `fields()` map `categories`, `scale`, `concept`, `notes`; `leadOut()`; `activityOut()` |
| Lịch hẹn & task | `service_plan.go` | CRUD `sales_lead_appointments` và `sales_lead_tasks`; `UpdateTask` tick xong không kiểm điều kiện việc tiếp theo |
| Điểm số | `service_score.go` | `criteria` 6 tiêu chí; `itemOptions["nhucau"][0]` = 5 lựa chọn “Phạm vi” |
| Routes | `handler.go` | Khai `RegisterGoRoute` + `RegisterRoutes` cho toàn bộ REST `/api/v1/sales/...`; không có hàm `/api/:fn` |
| AI | `service_insight.go`, `service_insight_chat.go`, `service_land_ocr.go`, `service_dictation.go` | Dùng `AIClient` (`Gemini`) sẵn có; cần tái dùng cơ chế che dữ liệu nhạy cảm/giới hạn tần suất |
| Phạm vi khách (N25) | `service_lead_scope.go`, `leadVisible()` | Mọi thao tác đọc/ghi phải gọi `leadVisible()`; khách ngoài phạm vi trả 404 |
| Quyền | `allow(ctx, a, action, tabsLeadWrite...)` | Tab `kinhdoanh`, ghi cần `create/edit/delete` trên `pipeline`/`tasks` (xem hằng số trong `service.go`) |
| Mapping DB | `backend/internal/platform/database/db-map.json` | Mục `kd_khach_hang`, `kd_cham_soc`, `kd_lich_hen`, `kd_nhiem_vu_kh`… |

### 2.3 Database hiện có

| Bảng code (DB) | Cột liên quan H1–H3 |
|---|---|
| `kd_khach_hang` → `sales_leads` | `stage`, `board_stage`, `project_type`, `scale_note`, `categories`, `concept_note`, `note`, `stage_changed_at`, `won_at`, `updated_at` |
| `kd_cham_soc` → `sales_lead_activities` | `activity_date`, `activity_kind`, `title`, `content`, `outcome`, `next_follow_up_date`, `next_note`, `author_name` |
| `kd_lich_hen` → `sales_lead_appointments` | `appointment_date`, `start_time`, `end_time`, `title`, `meeting_mode`, `place`, `goal`, `members`, `prep_items`, `status` |
| `kd_nhiem_vu_kh` → `sales_lead_tasks` | `title`, `due_date`, `assignees`, `note`, `is_done`, `done_at`, `task_source` (chỉ `''`/`'ai'`) |
| `kd_diem_khach` (?) → `sales_lead_scores` | `tieu_chi` JSONB chứa `checks` và `options` (trong đó có 5 lựa chọn Phạm vi) |

Migration hiện tại: **0100 là cuối cùng** (`infra/db/migrations/0100_dezon_reviews.sql`); migration cho các task nên đánh số tiếp theo **0101+** theo thứ tự thực sự triển khai (không chạy song song 2 migration cùng số).

### 2.4 Quyền & đối tượng

- Người dùng cần quyền **module `kinhdoanh`**, tab **`pipeline`** (Khách hàng): xem `view`, ghi `create`/`edit`, xoá `delete`.
- Ngoài ra phải qua **phạm vi khách N25** (`leadVisible`): nhân viên bị giới hạn khách chỉ thao tác được khách trong danh sách được cấp; khách ngoài phạm vi = 404.
- `readOnly` (không có quyền Sửa) ở giao diện: ẩn/disable nút sửa; máy chủ vẫn là nơi quyết định.
- Super/Admin luôn có quyền theo gói; vẫn phải gọi `allow()` ở service (không chỉ ẩn UI).

---

## 3. Nguyên tắc chung khi triển khai bộ spec

1. **REST Go-only:** thêm/ sửa route dưới `/api/v1/sales/...` bằng `reg.RegisterGoRoute` + `RegisterRoutes`; **không** thêm hàm `/api/:fn`, không đụng `RestRoutes`/`RootRoutes`, không sửa fixture/golden đóng băng trừ khi đúng quy trình.
2. **Máy chủ quyết định:** kiểm `allow()` + `leadVisible()` + validate dữ liệu ở service, không chỉ ẩn nút ở frontend. Mọi lỗi tiếng Việt rõ ràng, có mã code nếu cần (`apperr`).
3. **Migration mới:** chỉ thêm file `infra/db/migrations/NNNN_ten.sql` mới; không sửa migration đã chạy; cập nhật `db-map.json`; chạy trên DB local rồi sinh lại `infra/db/schema.sql`; bảng mới theo công ty phải thêm `TenantTables` (các bảng con `sales_*` đã có tenant qua cha).
4. **Không phá tương thích:** giữ nguyên các khoá/response cũ; khoá mới thêm vào cuối object (`omap.Of`) đúng thứ tự; không đổi ý nghĩa `PATCH /sales/leads/:id` hiện tại nếu chưa được duyệt; cập nhật test hiện có khi thêm điều kiện bắt buộc.
5. **AI riêng tư:** dùng `AIClient` sẵn có; không ghi log câu hỏi/nội dung khách; che SĐT/email/số tài khoản trước khi gửi Gemini (tái dùng helper hiện có trong module); không tự ghi DB khi người dùng chưa bấm xác nhận.
6. **UI chuẩn QS:** không thêm thư viện UI; tiền tố CSS theo khối (`.cd-*` / `.kd-*`), sáng/tối, tối thiểu 1366px + 375px cho màn mobile; không dùng `alert/confirm` mới; dùng component/hộp thoại hiện có (`DatePicker`, `ConfirmDelete`…).
7. **DoD chung:** code + test Go (`go test ./internal/modules/sales/...`) + build FE + verify trình duyệt + cập nhật `docs/03-san-pham/roadmap.md` (chỉ đánh ✅ sau verify) + chạy `node .claude/hooks/validate.mjs`.

---

## 4. Thứ tự & phụ thuộc triển khai

```
H1 (N62) ──┬──► H2 (N63)   (H2 dùng khái niệm "bước tiếp theo" của H1 cho nút nhắc 3 ngày)
           └──► H3 (N64)   (độc lập, có thể làm song song sau khi chốt schema)
```

| Bước đề xuất | Nội dung | Điều kiện vào |
|---|---|---|
| **P0 · Chốt spec (1–2 ngày)** | Trả lời các câu hỏi `Q-*` ở từng spec; chốt schema/migration; chốt checklist H2; chốt nguồn AI H3 | Chủ sản phẩm duyệt |
| **P1 · H1 MVP (5–7 pd)** | Migration + API bắt buộc next step + UI Cập nhật chăm sóc / Việc tiếp theo / Task + test | P0 xong |
| **P2 · H2 (6–8 pd)** | Endpoint stage-suggestion + checklist + UI panel + nhắc 3 ngày + test | P1 xong (dùng chung helper next step) |
| **P3 · H3 (8–11 pd)** | Migration scope + trường số liệu + AI extract endpoint + UI khối Phạm vi + test | P0 xong; có thể song song P2 |
| **P4 · QA & deploy** | Test tay sáng/tối 1366/1920/375; regression toàn trang khách; cập nhật roadmap; deploy | Từng task xong |

> Ước lượng trong từng spec chi tiết theo FE/BE/test/docs. Ước lượng không gồm thời gian chờ duyệt/credential hoặc thay đổi ngoài phạm vi.

---

## 5. Bộ file dự kiến sửa (tổng hợp)

### Frontend
- `frontend/src/pages/KinhDoanh/components/customer/CdCare.jsx` (H1)
- `.../customer/CdNext.jsx` (H1; hiển thị follow-up + giờ/quá hạn)
- `.../customer/CdTasks.jsx` (H1; chặn tick xong khi thiếu việc tiếp theo)
- `.../customer/CdHeader.jsx` (H2; thay click bước tự do bằng luồng gợi ý/checklist hoặc giữ + thêm panel)
- `.../customer/CdProfile.jsx` (H3; khối Phạm vi + số liệu AI)
- `.../customer/CustomerDashboard.jsx` (H2/H3; ghép panel `StageSuggestion`, truyền callbacks)
- `.../components/LeadModal.jsx` (H3; form thêm/sửa khách có khối Phạm vi + trường mới)
- `frontend/src/pages/KinhDoanh/KinhDoanh.jsx` (H1/H2/H3; `addInteraction`, `moveLead`, `patchLead`, mở handoff sau khi advance)
- `frontend/src/pages/KinhDoanh/customerApi.js` (API mới H1/H2/H3)
- `frontend/src/data/kinhDoanhData.js` (H2/H3; hằng checklist/label phạm vi nếu cần)
- File mới đề xuất:
  - `.../components/customer/NextStepFields.jsx` (dùng chung H1)
  - `.../components/customer/NextStepsBoard.jsx` (H1, nếu chốt hiển thị danh sách khách chờ)
  - `.../components/customer/StageSuggestion.jsx` (H2)
  - `.../components/customer/ScopeBlock.jsx` (H3)
  - CSS: `care2.css` / `side2.css` / `profile2.css` (chỉ thêm class tiền tố `cd-*`; kiểm tra sáng/tối)
- `frontend/src/pages/KinhDoanh/components/customer/CdLive.jsx` (H1 nếu chốt Live lưu cũng phải kèm bước tiếp theo)

### Backend (`backend/internal/modules/sales/`)
- `service.go` — `AddActivity`, `UpdateLead`/`fields` (H1/H3), helper dùng chung
- `service_plan.go` — `UpdateTask` (H1), maybe helper next-step summary
- `service_score.go` — đồng bộ “Phạm vi” nếu chốt (H3)
- `handler.go` — khai route + field mới (H1/H2/H3) + Swagger `GoRoute`
- `service_next_step.go` (mới, H1): validate next step, tổng hợp next-step summary, board
- `service_stage_checklist.go` (mới, H2): cấu hình checklist + đánh giá + advance stage
- `service_scope_ai.go` (mới, H3): prompt Gemini + parse JSON + fallback rules
- `postgres.go` / `repository.go` (nếu cần truy vấn/list mới)
- Test: `service_test.go` (cập nhật), `service_dashboard_test.go`, `service_plan` test hiện có, thêm `service_next_step_test.go`, `service_stage_checklist_test.go`, `service_scope_ai_test.go` (dùng fake AI như `service_insight_chat_test.go`)
- Tài liệu: `backend/docs/API.md` (nếu cần), `docs/02-ky-thuat/database/...` (khi có migration)

### Database
- `infra/db/migrations/0101_sales_next_step.sql` (H1)
- `infra/db/migrations/0102_sales_work_scope.sql` (H3; H2 dự kiến không cần migration)
- `infra/db/schema.sql` (sinh lại sau khi chạy migration local)
- `backend/internal/platform/database/db-map.json` (cột mới)
- `TenantTables`: các bảng `sales_lead_*` đã là tenant qua cha `sales_leads`; nếu thêm bảng mới phải kiểm.

### Tài liệu & roadmap
- `docs/03-san-pham/roadmap.md`: thêm N62/N63/N64 mục 2.2 (trạng thái ⬜ / 🟡 khi làm), cập nhật số N tiếp theo (N65), cập nhật ngày header.
- `docs/README.md`: thêm dòng index bộ spec này.
- `docs/03-san-pham/specs/kinh-doanh-khach-hang/*.md` (chính bộ spec này).

---

## 6. Câu hỏi cần chốt chung trước khi code (`Q-00`)

| Mã | Câu hỏi | Khuyến nghị (mặc định nếu không trả lời) |
|---|---|---|
| Q-00-1 | Bộ 3 việc này làm theo từng PR/tách 3 nhánh hay 1 nhánh? | 3 task độc lập, mỗi task 1 commit/PR; branch hiện tại `feature/kd-customer-improvements` |
| Q-00-2 | Có cần giấy phép thư viện/thay đổi thư viện ngoài không? | Không thêm thư viện; dùng React + CSS + Gemini client sẵn có |
| Q-00-3 | Ai duyệt nội dung checklist H2, danh mục phạm vi H3 và mẫu câu bước tiếp theo H1? | Chủ sản phẩm Kinh doanh xác nhận trước khi code |
| Q-00-4 | Có môi trường/staging để test migration `0101/0102` trước production? | Chỉ chạy DB local `qspro_dev` & `qspro_gotest`; chưa chạm production |

---

## 7. Lịch sử thay đổi

| Ngày | Phiên bản | Nội dung |
|---|---|---|
| 2026-12-21 | 0.1 (nháp để review) | Viết bộ spec H1–H3 từ 3 ảnh UX audit 20/12/2026; chưa code |
