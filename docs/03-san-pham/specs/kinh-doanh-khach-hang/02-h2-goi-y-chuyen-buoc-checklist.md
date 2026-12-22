# [N63] H2 — Gợi ý chuyển bước theo checklist

| Mục | Giá trị |
|---|---|
| Mã roadmap đề xuất | `N63` (chưa có trong roadmap trước 21/12/2026) |
| Nguồn | Ảnh H2 ngày 20/12/2026 — tiêu đề: *“Đã tư vấn nhưng vẫn ở Tiếp cận → gợi ý chuyển bước theo checklist”*; màn hình `pro.dezon.vn/dezon/kinh-doanh/352` |
| Ưu tiên | **Quan trọng** |
| Ước lượng | **8–10 pd** |
| Phụ thuộc | Dùng chung khái niệm “bước tiếp theo” của H1 (nếu làm sau H1); không bắt buộc về mặt kỹ thuật |
| Trạng thái | **Đã duyệt** — đã triển khai local 2026-12-21 (code + test Go + build + thử trình duyệt; chờ deploy production) |

---

## 1. Vấn đề & mục tiêu

### 1.1 Hiện trạng theo code

- `CdHeader.jsx` hiển thị dải **9 bước** (`FLOW` = `STAGES` bỏ 3 trạng thái kết thúc `khong-tham-gia`, `truot-thau`, `spam`):
  `tiep-can → giao-ns → tu-van → bao-gia → dam-phan → chot-hd → bao-gia-thi-cong → thiet-ke → thi-cong`.
- Bấm vào bất kỳ bước nào trên dải → gọi `onMove(l.id, stage)` → `moveLead()` trong `KinhDoanh.jsx` → `patchLead(lead.id, {stage: newStage})` → `PATCH /api/v1/sales/leads/:id`. Không có điều kiện/checklist.
- Nếu bước đích có trong `HANDOFF_CONFIG` (`tu-van`, `bao-gia`, `dam-phan`, `chot-hd`, `bao-gia-thi-cong`, `thiet-ke`, `thi-cong`), sau đó mở `HandoffModal` (phiếu gửi phòng hoặc tự báo giá); riêng `giao-ns` mở `StaffRequestModal`.
- `UpdateLead` trong `service.go` kiểm `stages` hợp lệ, cập nhật `giai_doan`, `ngay_doi_giai_doan`, `ngay_chot` (nếu vào nhóm `wonStages` = `chot-hd`, `thiet-ke`, `thi-cong`), không kiểm tra điều kiện chuyển bước.
- Hệ quả: khách đã được gọi/tư vấn nhưng giai đoạn vẫn “Tiếp cận”; nhân viên không biết khi nào nên chuyển bước; dời bước tuỳ tiện, không có lý do/ghi nhận.

### 1.2 Mục tiêu

1. Khi khách **đủ điều kiện sang bước kế tiếp**, hiển thị gợi ý kèm **checklist điều kiện** của bước đó.
2. Chỉ cho bấm **“Chuyển sang &lt;Bước&gt;”** khi các mục **bắt buộc (`*`)** đã đạt (tự động hoặc người dùng tích xác nhận).
3. Nếu chưa sẵn sàng, cho phép **“Ghi nhận & nhắc sau 3 ngày”** (tạo task nhắc, không đổi giai đoạn).
4. Mọi chuyển bước qua gợi ý được ghi nhận checklist/lý do ở máy chủ; không phá luồng kéo-thả Pipeline hiện có (trừ khi chốt siết).

### 1.3 Chỉ số thành công (đề xuất)

- Tỷ lệ khách có hoạt động gọi/tư vấn nhưng vẫn ở `tiep-can` giảm; ít nhất 80% khách đủ điều kiện được chuyển bước trong 3 ngày.
- 100% yêu cầu advance qua gợi ý thiếu mục bắt buộc bị server từ chối (422/400).
- 100% lần “nhắc sau 3 ngày” tạo được task trong Danh sách Task (không tạo trùng khi bấm nhiều lần).

---

## 2. Phạm vi

### Trong phạm vi
- Khối **Gợi ý chuyển bước** trên trang khách hàng (dưới dải giai đoạn/header hoặc trong `CustomerDashboard`): hiển thị bước hiện tại, bước gợi ý kế tiếp, checklist, lý do/evidence, nút chuyển bước, nút nhắc 3 ngày.
- Bộ **checklist theo từng bước** ở backend (một nguồn cấu hình) + endpoint tính trạng thái checklist từ dữ liệu khách (hoạt động, lịch hẹn, điểm, task).
- Endpoint **advance-stage** kiểm checklist/enforcement + quyền + phạm vi khách; ghi log/audit chuyển bước.
- Tích hợp luồng `HandoffModal`/`StaffRequestModal` hiện có sau khi chuyển bước thành công.
- Nút nhắc sau 3 ngày tạo task qua API task hiện có.

### Ngoài phạm vi (đề xuất)
- Tự động đổi giai đoạn không cần người dùng xác nhận (không làm).
- Thay đổi/thu gọn mô hình 12 giai đoạn hiện tại (giữ nguyên mã dữ liệu; nếu muốn hiển thị 6 bước như ảnh là việc thiết kế UI riêng — xem `Q-H2-1`).
- Workflow/approval nhiều cấp cho chuyển giai đoạn.
- Khóa cứng mọi đường đổi giai đoạn (kéo-thả Pipeline, form sửa khách, API cũ) ở v1 — xem `Q-H2-2`.

---

## 3. Tác nhân & quyền

| Tác nhân | Quyền | Hành vi |
|---|---|---|
| Admin / Super / Subadmin / Nhân viên | `kinhdoanh` × tab `pipeline` × `edit` | Xem gợi ý, tích checklist, chuyển bước, tạo nhắc |
| Chỉ có `view` | `readOnly` | Chỉ xem gợi ý/checklist trạng thái; không bấm chuyển/nhắc |
| Nhân viên giới hạn phạm vi khách (N25) | `leadVisible` | Chỉ thấy/ thao tác khách được phân |
| Hệ thống | — | Tính checklist tự động, ghi audit; task nhắc do người dùng tạo |

---

## 4. Thiết kế nghiệp vụ

### 4.1 Mô hình giai đoạn (giữ nguyên 12 giá trị)

- Giữ nguyên `STAGES` / `sales_leads.stage` để không phá dữ liệu, báo cáo, Pipeline, `HANDOFF_CONFIG`.
- Luồng tiến (`FLOW`): 9 bước như code hiện tại. **Gợi ý chuyển bước** chỉ gợi ý **bước kế tiếp** (next stage trong FLOW), không gợi ý nhảy cóc; vẫn cho phép người dùng bấm bước khác như hiện tại nếu chưa siết (Q-H2-2).
- Ghi chú: ảnh H2 đề xuất “6 bước” (Tiếp cận, Tư vấn, Báo giá, Đàm phán, Chốt HĐ, Kết quả); đây là **cách gom hiển thị**, chưa có chủ trương đổi dữ liệu — chốt `Q-H2-1` (khuyến nghị giữ 9 bước/mã hiện có, không đổi schema stage).

### 4.2 Cấu hình checklist theo bước đích (đề xuất v1 — chờ chủ sản phẩm chốt)

Mỗi mục có: `key`, `label`, `required` (`*`), `loai` = `auto` (tính từ dữ liệu) / `manual` (người dùng tích xác nhận), `dieuKien` mô tả.

| Chuyển sang | Mục checklist | Loại | Cách tính auto (dự kiến) |
|---|---|---|---|
| **Tư vấn** (`tu-van`) | `da_trao_doi`: Đã gọi/trao đổi nhu cầu thiết kế | auto | Có activity loại `call`/`meeting`/`site`/`zalo` sau `stage_changed_at` (hoặc ít nhất 1 activity không phải log hệ thống) |
| | `co_ghi_chu`: Có ghi chú/hình buổi trao đổi | auto/manual | Activity content/title không rỗng hoặc có đính kèm/ảnh; nếu dữ liệu không rõ → manual tick |
| | `hen_xem_mau`: Hẹn khách xem mẫu/khảo sát (tuỳ chọn) | manual, không required | — |
| **Báo giá** (`bao-gia`) | `khao_sat`: Đã khảo sát/đo đạc | auto/manual | Có appointment đã `done` hoặc activity loại `site`/`meeting`; hoặc manual |
| | `chot_nhu_cau`: Chốt nhu cầu & phong cách | manual/auto | Điểm `nhucau` có “Khách đã xem phương án 3D”/“sẵn sàng chọn concept” hoặc manual |
| | `hinh_y_tuong`: Có hình ảnh/ý tưởng/hồ sơ đầu vào (required?) | manual | Chốt required hay không với chủ sản phẩm |
| **Đàm phán** (`dam-phan`) | `da_bao_gia`: Đã gửi báo giá/khái toán | auto/manual | Có activity loại `quote`/`email`/`zalo` có báo giá hoặc manual |
| | `phan_hoi_gia`: Có phản hồi giá/nhu cầu từ khách | manual | — |
| **Chốt hợp đồng** (`chot-hd`) | `thong_nhat_dieu_khoan`: Thống nhất điều khoản/giá | manual | — |
| | `xac_nhan_nguoi_quyet_dinh`: Đúng người quyết định | auto/manual | Điểm `quyetdinh` hoặc manual |
| **Báo giá thi công** (`bao-gia-thi-cong`) | `ho_so_thi_cong`: Đủ hồ sơ/khảo sát thi công | manual | — |
| **Dự án thiết kế** (`thiet-ke`) / **Thi công** (`thi-cong`) | `xac_nhan_ban_giao`: Đã xác nhận bàn giao/hợp đồng | manual | Kết hợp `HANDOFF_CONFIG` sau chuyển bước |
| **Nhân sự KD phụ trách** (`giao-ns`) | Không dùng checklist này | — | Giữ luồng `StaffRequestModal` hiện có (bỏ qua panel gợi ý khi next = `giao-ns`) |

> Cấu hình cuối cùng phải do chủ sản phẩm duyệt (`Q-H2-3`). Khuyến nghị v1: **mỗi bước chỉ 2–3 mục**, tối đa 2 mục bắt buộc; item auto có thể tính bằng dữ liệu đang có (activities/appointments/score/attachments); item không auto được để người dùng tích xác nhận (server lưu lựa chọn).

### 4.3 Luật hiển thị & enable nút

- Panel gợi ý hiển thị khi:
  - Khách đang hoạt động và có bước kế tiếp trong `FLOW`; và
  - Không bị dismiss/snooze đến hạn (xem 4.5); nếu đã đủ điều kiện thì **ưu tiên hiện** kể cả đang snooze? (khuyến nghị: hiện lại khi đủ điều kiện).
- Tiêu đề: `Khách đã đủ điều kiện sang bước <Tên bước>` (nếu `eligible=true`) hoặc `Điều kiện chuyển bước <Tên bước>` (nếu chưa đủ).
- Mỗi mục checklist có checkbox:
  - Auto đạt → tích sẵn, khoá/sửa (hiện evidence: “Đã gọi 17/12”, “Có ghi chú 17/12”…).
  - Manual → người dùng tích; server lưu checklist ack khi gửi advance.
- Nút **“Chuyển sang &lt;Bước&gt;”** bật khi mọi mục `required` đạt (auto hoặc manual); nếu thiếu → disabled + tooltip/hint “Mục có * phải đạt…” (đúng ảnh).
- Nút phụ **“Ghi nhận & nhắc sau 3 ngày”** luôn cho phép khi chưa đủ điều kiện (hoặc cả khi đủ nhưng muốn trì hoãn) → tạo task nhắc + ẩn panel tạm thời.
- Trạng thái đang gửi: disable nút, spinner; lỗi server hiển thị inline (không dùng `alert` mới; có thể dùng `ConfirmDelete`/hộp thoại chuẩn hiện có).

### 4.4 Chuyển bước & đồng bộ luồng hiện có

1. Người dùng bấm “Chuyển sang X” → gọi `POST /api/v1/sales/leads/:id/advance-stage` với `toStage`, `checklistAck` (danh sách key manual đã tích), `note`.
2. Server kiểm quyền (`edit`, tab pipeline), `leadVisible`, `toStage` hợp lệ & là bước kế tiếp (hoặc rule chốt), tính lại checklist, kiểm mục `required`; nếu thiếu → 422 `CHECKLIST_INCOMPLETE` kèm `missing:[{key,label}]`.
3. Server cập nhật `stage`, `stage_changed_at`, `won_at` (nếu vào nhóm won) — tái dùng logic của `UpdateLead` (tách helper, không copy rời).
4. Server ghi nhận **lịch sử chuyển giai đoạn**: tạo activity/audit (đề xuất: activity loại `note`, `by` “Hệ thống”/tên người chuyển, tiêu đề bắt đầu `"Chuyển giai đoạn"` để không xoá được như hiện có; nội dung kèm checklist/note). Nếu dùng audit `audit_logs` thì kiểm module `users.Audit` hiện có; khuyến nghị ghi activity để hiện trong timeline chăm sóc.
5. Trả lead mới + `handoff` info nếu đích có `HANDOFF_CONFIG`; frontend **mở `HandoffModal`** đúng như `moveLead` hiện tại (không gọi `PATCH stage` lần nữa; cần điều chỉnh `KinhDoanh.jsx` để nhận callback sau advance). `giao-ns` vẫn đi luồng `StaffRequestModal` như cũ.
6. Nếu khách đích là `chot-hd`/`thiet-ke`/`thi-cong`: vẫn cập nhật `won_at`; không phá luồng tạo dự án delivery hiện có (do service xử lý).

### 4.5 Nhắc sau 3 ngày

- Bấm → gọi `POST /api/v1/sales/leads/:id/tasks` (API hiện có):
  - `title`: `"Nhắc chuyển bước: <Bước kế tiếp>"`
  - `dueDate`: `today + 3 ngày` (giờ VN)
  - `assignees`: `[người đang thao tác]` (nếu map được tên/username) hoặc để trống
  - `note`: `"Khách chưa đủ điều kiện chuyển sang <Bước> (còn thiếu: ...)"`
- Hiển thị toast xác nhận đã tạo nhắc; ẩn panel gợi ý trong phiên hiện tại (lưu `sessionStorage` theo lead + stage) hoặc ẩn nếu đã có task mở tiêu đề tương ứng (`Q-H2-4`). Reload vẫn thấy task trong Danh sách Task.
- Tránh bấm nhiều lần: disable nút trong khi gửi; nếu đã có task mở cùng tiêu đề cho khách đó → không tạo trùng, báo “Đã có nhắc”.

---

## 5. Hiện trạng code ↔ thay đổi dự kiến

| Lớp | File | Thay đổi |
|---|---|---|
| Backend | `sales/service_stage_checklist.go` (mới) | Định nghĩa cấu hình checklist theo cặp `from→to`, hàm `StageSuggestion(ctx, a, leadID)` trả trạng thái; `AdvanceStage(ctx, a, leadID, body)` kiểm & chuyển; helper đánh giá auto từ `ListActivities`/`ListAppointments`/score/attachments |
| Backend | `sales/service.go` | Tách helper cập nhật stage dùng chung với `UpdateLead` (giữ nguyên hành vi cũ); helper ghi activity “Chuyển giai đoạn”; `fields` giữ nguyên |
| Backend | `sales/handler.go` | `RegisterGoRoute` + `RegisterRoutes`: `GET /sales/leads/:id/stage-suggestion`, `POST /sales/leads/:id/advance-stage`; Swagger fields |
| Backend | `sales/repository.go`, `postgres.go` | Nếu cần truy vấn gộp (activity gần nhất, appointment, score) để tính checklist; ưu tiên tận dụng hàm hiện có. Không thêm bảng mới cho v1 (trừ khi chốt lưu checklist nháp — xem Q-H2-5) |
| Frontend | `.../customer/StageSuggestion.jsx` (mới) | Panel tiêu đề, danh sách checklist (auto/manual), evidence text, nút chuyển bước, nút nhắc 3 ngày, trạng thái loading/lỗi, `readOnly` |
| Frontend | `.../customer/CustomerDashboard.jsx` | Ghép `StageSuggestion` (dưới `CdHeader` hoặc đầu cột chính trước `CdProfile`), truyền `lead`, `onAdvance`, `readOnly`, callback reload lead |
| Frontend | `.../customer/CdHeader.jsx` | Bấm bước giai đoạn: giữ hành vi cũ cho bước đã qua/khác; nếu là bước kế tiếp và bật gợi ý → mở/scroll tới `StageSuggestion` thay vì chuyển ngay (hoặc hiện hộp xác nhận checklist). Chốt `Q-H2-2` |
| Frontend | `KinhDoanh.jsx` | Hàm `advanceLead` gọi API mới, cập nhật `leads`, mở `HandoffModal`/`StaffRequestModal` tương ứng như `moveLead`; `patchLead` giữ cho sửa thường/kéo Pipeline |
| Frontend | `customerApi.js` | `getStageSuggestion(id)`, `advanceStage(id, body)`; `addTask` dùng lại cho nhắc |
| Frontend | CSS `customer.css` / `care2.css` hoặc file mới `stage-suggestion.css` | Style khối gợi ý theo chuẩn QS/Kinh doanh, sáng/tối, responsive 375px |
| Test | `sales/service_stage_checklist_test.go` (mới), `service_test.go` cập nhật | Test cấu hình, auto check, advance đủ/thiếu checklist, quyền, scoped lead, nhắc task, không phá `UpdateLead` |
| Docs | `backend/docs/API.md`, roadmap N63 | Bổ sung route + mô tả |

> **Không cần migration** cho v1 nếu không lưu checklist nháp/snooze vào DB. Nếu chốt lưu trạng thái tick nháp hoặc snooze lâu dài → thêm migration `0102_...` (sau khi H1 dùng 0101) với cột JSONB/date và cập nhật `db-map.json`.

---

## 6. API đề xuất

### 6.1 `GET /api/v1/sales/leads/:id/stage-suggestion`

- Quyền: `allow(view)` + `leadVisible(id)`.
- Response:
```json
{
  "currentStage": "tiep-can",
  "currentLabel": "Tiếp cận",
  "nextStage": "tu-van",
  "nextLabel": "Tư vấn (Concept)",
  "eligible": true,
  "checklist": [
    {"key":"da_trao_doi","label":"Đã gọi/trao đổi nhu cầu thiết kế","required":true,"loai":"auto","met":true,"evidence":"Gọi điện 17/12"},
    {"key":"co_ghi_chu","label":"Có ghi chú/hình buổi trao đổi","required":true,"loai":"manual","met":false,"evidence":""},
    {"key":"hen_xem_mau","label":"Hẹn khách xem mẫu/khảo sát","required":false,"loai":"manual","met":false}
  ],
  "missing": ["co_ghi_chu"],
  "snoozedUntil": null,
  "updatedAt": "2026-12-21T03:00:00Z"
}
```
- Nếu khách ở bước cuối `thi-cong` hoặc giai đoạn kết thúc: `nextStage: ""`, `checklist: []`, `eligible: false` (UI ẩn panel).
- Lỗi: 403 thiếu quyền view; 404 khách ngoài phạm vi; 500 DB.

### 6.2 `POST /api/v1/sales/leads/:id/advance-stage`

Request:
```json
{
  "toStage": "tu-van",
  "checklistAck": ["co_ghi_chu"],
  "note": "Khách đã trao đổi concept, hẹn gửi 3D"
}
```
- Validate: `allow(edit, tab pipeline)` + `leadVisible`; `toStage` phải là bước kế tiếp theo cấu hình (chốt Q-H2-2: có cho phép `toStage` khác như bấm trực tiếp không); checklist `required` phải đạt (auto + manual ack); `note` ≤ 1000 ký tự.
- Lỗi:
  - `422` `CHECKLIST_INCOMPLETE` + `missing` (hoặc 400 tuỳ convention; chốt với team — khuyến nghị 422).
  - `400` `toStage` không hợp lệ / không phải bước kế tiếp.
  - `403`, `404` như trên.
- Response: `{lead: {...leadOut...}, suggestion: {...}}` (cùng object lead chuẩn để frontend `replaceLead`).
- Hành vi phụ: cập nhật `stage`, `stage_changed_at`, `won_at`; ghi activity hệ thống “Chuyển giai đoạn: Tiếp cận → Tư vấn” nội dung kèm checklist + note; trả cờ để frontend mở handoff (`HANDOFF_CONFIG` vẫn tính phía client như hiện tại — hoặc trả `handoffStage`).

### 6.3 API nhắc — dùng hiện có

- `POST /api/v1/sales/leads/:id/tasks` với `{title, dueDate, assignees, note}`; frontend kiểm tra trùng task mở qua `GET /tasks`.
- Không thêm endpoint `stage-reminder` ở v1 (trừ khi chốt).

---

## 7. UI/UX theo ảnh H2

- **Vị trí:** dưới dải giai đoạn trong `CdHeader` (hoặc đầu cột chính ngay trên `Cập nhật chăm sóc`) — chốt `Q-H2-1`/`Q-H2-6`; style thẻ nền sáng/viền giống `cd-card`, tiêu đề + mô tả ngắn.
- **Dải giai đoạn “6 bước”** trong ảnh là minh hoạ: nếu chủ sản phẩm muốn đổi cách hiển thị, làm task UI riêng sau; v1 giữ dải 9 bước hiện tại để không lệch dữ liệu (`Q-H2-1`).
- **Panel gợi ý** gồm:
  - Dòng trạng thái: `Khách đã đủ điều kiện sang bước Tư vấn` (xanh) hoặc `Còn thiếu 1 điều kiện để sang Tư vấn` (vàng).
  - Checklist: mỗi dòng checkbox + nhãn; mục auto có nhãn “Tự động” + evidence ngày/hoạt động; mục bắt buộc có dấu `*`; mục không bắt buộc chú thích nhẹ.
  - Hành động: nút chính **“Chuyển sang Tư vấn”** (disabled nếu thiếu mục `*`, tooltip lý do); nút phụ **“Ghi nhận & nhắc sau 3 ngày”**; link nhỏ “Bỏ qua hôm nay” nếu cần (ẩn cho tới lần mở sau — tuỳ chọn).
  - Hint cuối: “Mục có * phải đạt thì nút chuyển bước mới bật. Sau khi chuyển sẽ mở phiếu bàn giao nếu có.”
- **Sau khi chuyển:** panel biến mất/đổi nội dung bước kế tiếp; mở `HandoffModal` nếu đích có cấu hình; ghi nhận timeline chăm sóc có dòng hệ thống chuyển giai đoạn kèm checklist.
- **ReadOnly:** hiển thị checklist trạng thái (disable checkbox/nút), không gọi API ghi.
- **Mobile 375px:** panel chiếm full chiều ngang cột, nút xếp dọc; không tràn.

---

## 8. Tiêu chí nghiệm thu (Cho / Khi / Thì)

| # | Cho | Khi | Thì |
|---|---|---|---|
| AC-1 | Khách `tiep-can` có activity gọi điện sau `stage_changed_at` | Mở trang khách | Panel gợi ý hiện bước kế tiếp `Tư vấn`, mục auto `da_trao_doi` tích sẵn kèm evidence ngày; các mục còn lại trạng thái đúng |
| AC-2 | Panel còn mục bắt buộc chưa đạt | Người dùng xem nút “Chuyển sang Tư vấn” | Nút bị disabled, tooltip/hint giải thích; không gọi API |
| AC-3 | Mục bắt buộc đã đủ (auto + tick manual) | Bấm “Chuyển sang Tư vấn” | API 200, stage thành `tu-van`, `stage_changed_at`/`won_at` cập nhật đúng, timeline có dòng “Chuyển giai đoạn…”, `HandoffModal` mở (theo cấu hình hiện có) |
| AC-4 | Thiếu mục checklist gửi thẳng API | Gọi `POST advance-stage` | Server trả 422 `CHECKLIST_INCOMPLETE` + danh sách thiếu; DB không đổi giai đoạn |
| AC-5 | Nhân viên chỉ có quyền `view` | Gọi API advance bằng tay | 403; UI không có nút chuyển/nhắc; checkbox disabled |
| AC-6 | Nhân viên giới hạn khách (N25) | Gọi `stage-suggestion`/`advance-stage` với khách ngoài phạm vi | 404; không lộ dữ liệu khách |
| AC-7 | Khách chưa đủ điều kiện | Bấm “Ghi nhận & nhắc sau 3 ngày” | Tạo 1 task mới hạn hôm nay +3 ngày, tiêu đề “Nhắc chuyển bước: …”, có trong Danh sách Task; panel ẩn/đánh dấu đã nhắc; bấm lại không tạo trùng |
| AC-8 | Khách ở bước `thi-cong` hoặc giai đoạn kết thúc | Mở trang khách | Không hiện panel gợi ý chuyển bước |
| AC-9 | Khách `tiep-can` có `nextStage = giao-ns` | Bấm bước `giao-ns` | Giữ nguyên hành vi mở `StaffRequestModal` hiện có (không dùng checklist advance mới) |
| AC-10 | Dữ liệu cũ không có activity sau `stage_changed_at` | Mở trang khách | Checklist auto `false`, mục manual vẫn tick được; không lỗi |

---

## 9. Kế hoạch kiểm thử

- **Go unit (fake repo):** cấu hình checklist đúng map; tính auto từ activity/appointment/score; `AdvanceStage` thiếu required → lỗi; đủ → cập nhật stage + activity; quyền/scope; bước terminal không gợi ý; không phá `UpdateLead` cũ.
- **Go DB test (nếu có DB thử):** query activity gần nhất, appointment, score; transaction khi advance (stage + activity cùng thành công/thất bại).
- **Frontend kiểm tay:** các AC trên Chrome sáng/tối, 1366 & 375; thử handoff cho `tu-van`/`bao-gia`/`thiet-ke`; thử khách đã `giao-ns`; thử tick checklist, reload giữ trạng thái đúng (nếu v1 không lưu tick nháp → tick mất sau reload, ghi rõ hành vi/ Q-H2-5).
- **Regression:** click dải giai đoạn cũ, kéo-thả Pipeline, `HandoffModal`, `StaffRequestModal`, `CdScore` cập nhật khi chuyển bước.

---

## 10. Rủi ro & lưu ý

| Rủi ro | Mức | Giảm thiểu |
|---|---|---|
| Mâu thuẫn 9 bước hiện có vs 6 bước trong ảnh | Vừa | Chốt Q-H2-1; giữ dữ liệu 12 stage; đổi UI hiển thị tách task sau |
| Checklist quá khắt khe làm nhân viên bực, lách bằng kéo-thả Pipeline | Vừa | Chủ sản phẩm duyệt checklist ngắn gọn (2–3 mục); Q-H2-2 quyết có siết kéo-thả hay không; theo dõi bỏ qua |
| Server không chặn vì kéo-thả/API cũ vẫn đổi stage tự do | Vừa | V1 chỉ hiệu lực qua nút gợi ý; ghi rõ giới hạn trong release note; Phase sau siết `UpdateLead` nếu duyệt |
| Trùng logic cấu hình giữa FE/BE | Thấp | Một nguồn ở Go (`service_stage_checklist.go`), FE chỉ render dữ liệu API; không hardcode checklist ở FE |
| Múi giờ/ngày hôm nay sai | Thấp | Dùng `s.now().In(vn)` như code hiện có; test biên |
| Quên gọi `leadVisible` ở endpoint mới | Cao (bảo mật) | Bắt buộc gọi như các hàm hiện có; thêm test ca ngoài phạm vi/công ty khác |

---

## 11. Ước lượng chi tiết

| Hạng mục | Nội dung | pd |
|---|---|---|
| **Backend** | `service_stage_checklist.go` (config + auto eval + suggestion + advance), route/fields, helper stage dùng chung, activity log; test Go (fake + DB nếu có) | **4.0 – 5.0** |
| **Frontend** | `StageSuggestion` component + CSS, tích hợp `CustomerDashboard`, sửa `CdHeader`/`KinhDoanh`/`customerApi`, luồng nhắc 3 ngày, handoff sau advance; test tay | **3.0 – 4.0** |
| **QA / verify** | AC-1..AC-10 + regression handoff/Pipeline + responsive/theme | **1.0** |
| **Docs** | API docs, roadmap, ghi chú | **0.5** |
| **Tổng** | Không gồm migration (dự kiến không cần) | **8.5 – 10.5 pd** |

> Nếu chốt siết cả `PATCH /sales/leads/:id`/kéo-thả Pipeline phải qua checklist: cộng **1.5–2.5 pd** (sửa service + test + hộp xác nhận trên Pipeline).

---

## 12. Câu hỏi mở cần chốt (`Q-H2-*`)

| Mã | Câu hỏi | Khuyến nghị |
|---|---|---|
| Q-H2-1 | Giữ dải 9 bước/mã `STAGES` hiện tại hay đổi hiển thị theo 6 bước như ảnh? | Giữ nguyên 12 mã/9 bước để không phá dữ liệu & báo cáo; có thể gom nhãn hiển thị sau nếu chủ sản phẩm muốn |
| Q-H2-2 | Có chặn mọi đường đổi giai đoạn (kéo-thả Pipeline, form sửa khách, `PATCH /sales/leads/:id`) hay chỉ luồng “Gợi ý chuyển bước”? | V1 chỉ chặn ở endpoint advance mới; giữ `PATCH` cũ cho tương thích; phase sau siết nếu có yêu cầu |
| Q-H2-3 | Nội dung checklist cụ thể cho từng bước (bảng 4.2) ai chốt? Có cần sửa theo từng công ty/phòng không? | Chủ sản phẩm chốt bảng 4.2 (có thể điều chỉnh nhãn); v1 cấu hình trong Go dùng chung toàn hệ thống |
| Q-H2-4 | Nút “Ghi nhận & nhắc sau 3 ngày”: chỉ tạo task hay còn gửi thông báo/ẩn panel? | Tạo task qua API hiện có + ẩn panel trong phiên (sessionStorage); không cần bảng mới; chống tạo trùng task tiêu đề |
| Q-H2-5 | Có lưu trạng thái tick checklist nháp (trước khi chuyển bước) vào DB không? | Không ở v1 (chỉ lưu khi advance); nếu cần giữ sau reload → thêm cột JSONB migration `0102` |
| Q-H2-6 | Vị trí panel: dưới header hay trong cột phải/khối riêng? | Đặt ngay dưới dải giai đoạn, trước 2 cột nội dung (tầm nhìn rõ nhất, giống ảnh H2) |

---

## 13. Lịch sử thay đổi

| Ngày | Phiên bản | Nội dung |
|---|---|---|
| 2026-12-21 | 0.1 (nháp review) | Chuyển ảnh H2 thành spec; checklist dự kiến, API stage-suggestion/advance, nhắc 3 ngày, ước lượng 8–10 pd |
| 2026-12-21 | 0.2 | Chốt theo khuyến nghị Q-H2-1..6; triển khai local: `service_stage_checklist.go`, `GET stage-suggestion` + `POST advance-stage` (422 kèm missing), UI `StageSuggestion` + nhắc 3 ngày + `CdHeader`/`KinhDoanh`, test Go + Playwright (chờ deploy production) |
