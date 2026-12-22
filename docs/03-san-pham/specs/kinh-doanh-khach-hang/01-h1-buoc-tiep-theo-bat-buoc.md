# [N62] H1 — Bắt buộc bước tiếp theo khi ghi nhận chăm sóc / hoàn thành task

| Mục | Giá trị |
|---|---|
| Mã roadmap đề xuất | `N62` (chưa có trong roadmap trước 21/12/2026) |
| Nguồn | Ảnh H1 ngày 20/12/2026 — tiêu đề: *“Khách 5 sao chưa có việc tiếp theo → bắt buộc hẹn bước kế tiếp”*; màn hình `pro.dezon.vn/dezon/kinh-doanh/352` |
| Ưu tiên | **Quan trọng** |
| Ước lượng | **8–10 pd** (MVP: 5–7 pd) |
| Phụ thuộc | Không phụ thuộc H2/H3; H2 dùng lại khái niệm “bước tiếp theo” cho nút nhắc 3 ngày |
| Trạng thái | **Đã duyệt** — đã triển khai local 2026-12-21 (code + test Go + build + thử trình duyệt; chờ deploy production) |

---

## 1. Vấn đề & mục tiêu

### 1.1 Hiện trạng (theo ảnh + code)

- Trong khối **“Cập nhật chăm sóc”** (`CdCare.jsx`), form đầy đủ có 2 ô **“Hẹn chăm sóc tiếp”** (`form.next`, chỉ ngày) và **“Việc cần làm”** (`form.nextNote`) nhưng **không bắt buộc**. Ghi nhanh (`quick()`) gửi `next: ''`, `nextNote: ''`.
- Backend `AddActivity` (`service.go`) nhận `next` (`yyyy-mm-dd`) và `nextNote` tuỳ chọn; lưu `sales_lead_activities.next_follow_up_date` / `next_note`.
- Khối **“Việc tiếp theo”** (`CdNext.jsx`) đã hiển thị lịch hẹn (`sales_lead_appointments`) và các mốc `next`/`nextNote` từ lịch sử chăm sóc (mục “Hẹn chăm sóc tiếp”, có nhãn quá hạn).
- Khối **“Danh sách Task”** (`CdTasks.jsx`): tick xong (`updateTask({done:true})`) mà không kiểm tra khách còn việc tiếp theo nào hay không.
- Kết quả: khách (đặc biệt khách 5 sao) có thể đã ghi nhận chăm sóc / xong task nhưng **không còn lịch hẹn hay bước kế tiếp nào**, dễ bị bỏ quên.

### 1.2 Mục tiêu

1. Mọi lần ghi nhận chăm sóc do người dùng tạo (gọi điện, gặp, khảo sát, Zalo, email, báo giá, ghi chú) trên khách **chưa chốt/không còn ở giai đoạn kết thúc** phải có **Bước tiếp theo** + **Hạn chót**.
2. Hoàn thành task cuối cùng của khách phải có việc tiếp theo (hoặc phải tạo ngay việc tiếp theo).
3. Hiển thị rõ **Việc tiếp theo** (bước + hạn chót + quá hạn) và có **danh sách khách đang chờ việc tiếp theo** (quá hạn / chưa có) để nhân viên xử lý.

### 1.3 Chỉ số thành công (đề xuất đo)

- 0 khách đang hoạt động (không ở `khong-tham-gia`/`truot-thau`/`spam`) có lần chăm sóc gần nhất hoặc task vừa xong mà thiếu bước tiếp theo trong dữ liệu mới.
- 100% yêu cầu ghi chăm sóc thiếu `nextStep`/`nextDueAt` bị server từ chối.
- Danh sách “Khách hàng chờ Việc tiếp theo” phản ánh đúng quá hạn / chưa có (đối chiếu thủ công 20 khách demo).

---

## 2. Phạm vi

### Trong phạm vi
- Form **Cập nhật chăm sóc** đầy đủ (`CdCare`), ghi nhanh (`quick`), và luồng lưu hội thoại Live nếu chốt cũng tính là ghi nhận chăm sóc.
- Khối **Việc tiếp theo** (`CdNext`) hiển thị bước + hạn chót (có giờ) + trạng thái quá hạn.
- Khối **Danh sách Task** (`CdTasks`) khi tick hoàn thành.
- Endpoint ghi nhận hoạt động + danh sách khách chờ việc tiếp theo + API cập nhật task (kiểm điều kiện).
- Migration bổ sung cột thời hạn theo giờ cho hoạt động.
- Giao diện sáng/tối, 1366/1920/375; quyền `readOnly` (không có quyền Sửa) vẫn xem được bước tiếp theo nhưng không sửa.

### Ngoài phạm vi (đề xuất để sau)
- Hệ thống nhắc tự động push/Lark/email khi tới hạn (hiện chỉ hiển thị trạng thái quá hạn; nếu muốn thông báo đẩy là hạng mục riêng).
- Bắt buộc bước tiếp theo cho các **log hệ thống** tự sinh (phân công nhân sự, chuyển giai đoạn, bàn giao) và ghi chú hệ thống.
- Thay đổi quy luật giao diện Khách hàng/Pipeline ngoài trang khách hàng.
- Backfill dữ liệu cũ thành bước tiếp theo (chỉ hiển thị theo dữ liệu cũ, không tự bịa hạn).

---

## 3. Tác nhân & quyền

| Tác nhân | Vai trò | Được làm gì |
|---|---|---|
| Admin / Super / Subadmin / Nhân viên có quyền | `module=kinhdoanh`, tab `pipeline`, action `create` (ghi chăm sóc, tạo task), `edit` (sửa task, đổi bước tiếp theo) | Ghi chăm sóc kèm bước tiếp theo, tick xong task, tạo nhắc, xem danh sách khách chờ |
| Nhân viên chỉ có `view` | `readOnly` ở giao diện | Chỉ xem lịch sử / việc tiếp theo; không ghi, không tick task, không gọi API ghi |
| Tài khoản bị giới hạn phạm vi khách (N25) | `leadVisible` chỉ trả khách được cấp | Không thấy / không thao tác được khách ngoài phạm vi (404) |
| Khách bị khoá / công ty khác | — | 404 hoặc 403 theo quy tắc hiện có |

---

## 4. Luật nghiệp vụ

### 4.1 Khái niệm “Bước tiếp theo”

Mỗi lần ghi nhận chăm sóc tạo ra tối đa **1 bước tiếp theo** gồm:
- **`nextStep`** (bắt buộc với tương tác người dùng trên khách đang hoạt động): nhãn bước kế tiếp, chuỗi tối đa 200 ký tự. Gợi ý chuẩn (có thể chọn nhanh hoặc gõ khác):
  - `Gửi phương án 3D`
  - `Gửi báo giá`
  - `Gọi lại`
  - `Hẹn khảo sát`
  - `Hẹn gặp khách`
  - `Chốt hợp đồng`
  - `Chăm sóc sau`
  - `Khác…`
  > Danh sách này lấy từ ảnh H1; chốt lại với chủ sản phẩm (`Q-H1-4`).
- **`nextDueAt`** (bắt buộc): thời điểm hạn chót gồm **ngày + giờ** (giờ Việt Nam khi nhập; server lưu UTC `timestamptz`). Trong ảnh ví dụ: *“T3 22/12 9:00”*.

### 4.2 Khi nào bắt buộc?

- **Bắt buộc** khi khách đang ở giai đoạn **hoạt động**: `tiep-can`, `giao-ns`, `tu-van`, `bao-gia`, `dam-phan`, `chot-hd`, `bao-gia-thi-cong`, `thiet-ke`, `thi-cong`.
- **Miễn** khi khách ở giai đoạn kết thúc: `khong-tham-gia`, `truot-thau`, `spam` (khi đó `nextStep`/`nextDueAt` có thể rỗng; không xoá giá trị cũ nếu có).
- **Miễn** với log hệ thống tự sinh (hiện `confirmStaffReq` tạo note “Yêu cầu nhân sự KD phụ trách”; nếu khoá này dùng chung endpoint `POST activities`, cần cờ/điều kiện phân biệt — xem `Q-H1-3`).
- **Quy tắc áp dụng cho task**: khi `PATCH /api/v1/sales/tasks/:taskId` đặt `done: true` (chuyển từ chưa xong sang xong), nếu khách đang hoạt động và **không còn** việc tiếp theo tương lai nào (xem 4.3) và body không kèm `nextStep`/`nextDueAt` hợp lệ → trả **409** `code: "NEXT_STEP_REQUIRED"` (hoặc 400 theo quy ước module — xem `Q-H1-3`). Nếu trong body có `nextStep` + `nextDueAt`, hệ thống tạo luôn bước tiếp theo cho task đó (tạo activity? hoặc lưu task tiếp theo? — xem `Q-H1-2`). Khuyến nghị: frontend mở hộp “Tạo việc tiếp theo” trước khi tick xong; server chặn nếu thiếu.

### 4.3 Thế nào là “có việc tiếp theo”?

Một khách đang hoạt động được coi là **có việc tiếp theo** nếu có ít nhất một trong các điều kiện còn hiệu lực (tính theo `now` giờ VN):
1. Có **lịch hẹn** `sales_lead_appointments.status = 'planned'` với `appointment_date` + `start_time` >= hiện tại (hoặc trong hôm nay chưa qua giờ); hoặc
2. Bản ghi chăm sóc mới nhất (hoặc bất kỳ bản ghi nào chưa hoàn tất) có `next_due_at >= now`; hoặc
3. Có **task chưa xong** (`sales_lead_tasks.is_done = false`) có `due_date >= hôm nay` (task chưa hạn có thể vẫn tính là đang mở — chốt `Q-H1-5`).

“**Quá hạn**” (overdue): có việc tiếp theo (lịch hẹn hoặc `next_due_at`) nhưng thời điểm đã qua `now`; cách hiển thị badge “Quá hạn N ngày” như ảnh.
“**Chưa có việc tiếp theo**” (missing): khách đang hoạt động nhưng không thoả điều kiện 4.3 nào.

### 4.4 Quy tắc validate

| Trường | Luật | Lỗi trả về |
|---|---|---|
| `nextStep` | Bắt buộc khi bắt buộc; trim; 1..200 ký tự | `"Vui lòng chọn hoặc nhập bước tiếp theo"` |
| `nextDueAt` | Bắt buộc; ISO 8601 (`YYYY-MM-DDTHH:mm` giờ VN hoặc RFC3339); phải > thời điểm hiện tại | `"Hạn chót bước tiếp theo không hợp lệ"` / `"Hạn chót phải sau thời điểm hiện tại"` |
| Ngày hẹn `next` cũ | Giữ tương thích: nếu client cũ gửi `next` (date) + `nextNote`, server map sang `next_due_at = 09:00 VN ngày đó` (nếu chưa có `nextDueAt`) để không phá API cũ; client mới ưu tiên `nextDueAt` | — |
| Task tick xong | Kiểm tra việc tiếp theo theo 4.3 trước khi cho `done=true` | 409 `NEXT_STEP_REQUIRED` |

### 4.5 “Tạo nhắc” và danh sách chờ

- Nút **“Tạo nhắc”** (nếu giữ như ảnh) tạo **task** trong `sales_lead_tasks` với `title = "Nhắc: <bước tiếp theo>"`, `due_date = ngày của hạn chót`, ghi chú ghi rõ giờ + tên khách; dùng API task hiện có (`POST /sales/leads/:id/tasks`), không cần bảng mới. Nếu chốt không cần task riêng, chỉ lưu trên activity và hiển thị ở `CdNext` (`Q-H1-2`).
- **Danh sách Khách hàng chờ Việc tiếp theo** (trong ảnh H1): trả các khách trong phạm vi được thấy, đang hoạt động, gồm:
  - `missing`: chưa có việc tiếp theo (đặc biệt ưu tiên 5 sao / stage có sao cao);
  - `overdue`: có việc tiếp theo nhưng quá hạn;
  - mỗi dòng: khách, tên dự án, stage, bước tiếp theo, hạn chót, số ngày quá hạn, nhãn (Quá hạn N ngày / Chưa có việc tiếp theo).
  - Vị trí hiển thị: chốt `Q-H1-1` (đề xuất đặt trong khối `Việc tiếp theo` hoặc bảng phụ ở trang Kinh doanh/Tổng quan).

---

## 5. Hiện trạng code ↔ thay đổi dự kiến

| Lớp | File | Thay đổi |
|---|---|---|
| Frontend | `.../customer/CdCare.jsx` | Thay 2 ô tuỳ chọn bằng cụm **Bắt buộc** `Bước tiếp theo *` (combobox gợi ý + cho gõ) + `Hạn chót *` (ngày + giờ, dùng `DatePicker` + `TimeWheel`/`<input type=time>`); hiện lỗi khi thiếu; ghi nhanh mở nhanh bước tiếp theo; `saveForm()` gửi `nextStep`, `nextDueAt` (và giữ `next`, `nextNote` để tương thích nếu cần) |
| Frontend | `.../customer/CdNext.jsx` | Hiển thị follow-up lấy từ `nextStep`/`nextDueAt` (fallback dữ liệu cũ `next`/`nextNote`); hiển thị giờ hạn, badge quá hạn N ngày; hiện trạng thái “Chưa có việc tiếp theo” cho khách đang hoạt động; nút tạo nhắc |
| Frontend | `.../customer/CdTasks.jsx` | Khi tick xong: kiểm tra lead còn việc tiếp theo không (từ dữ liệu cha hoặc gọi API summary); nếu không → mở hộp `NextStepDialog` (dùng chung `NextStepFields`) yêu cầu nhập bước + hạn hoặc tạo task mới trước khi `PATCH done=true`; xử lý lỗi 409 `NEXT_STEP_REQUIRED` nếu server chặn |
| Frontend | `.../customer/NextStepFields.jsx` (mới) | Component dùng chung: chọn/gõ bước tiếp theo + hạn chót; props value/onChange/required; accessible label |
| Frontend | `.../customer/NextStepsBoard.jsx` (mới, nếu chốt) | Danh sách khách chờ việc tiếp theo; nhóm Quá hạn / Chưa có; bấm mở khách (`navigate('/kinh-doanh/' + id)`) |
| Frontend | `.../KinhDoanh.jsx` | `addInteraction`, `moveLead`/`patchLead` xử lý lỗi mới; `confirmStaffReq` gửi `internal`/bỏ qua bắt buộc theo Q-H1-3; `CustomerPage`/`lead` truyền thêm dữ liệu việc tiếp theo nếu cần |
| Frontend | `.../customer/CdLive.jsx` | Nếu chốt Live lưu cũng là ghi nhận chăm sóc: hộp “Lưu” phải hỏi bước tiếp theo + hạn (dùng `NextStepFields`) trước khi gọi `onAddInteraction` |
| Frontend | `customerApi.js` | Thêm `getNextStepBoard()` (nếu cần), cập nhật kiểu dữ liệu activity; `addActivity` vẫn gọi endpoint cũ với body mở rộng |
| Backend | `sales/service.go` | `AddActivity`: validate `nextStep`/`nextDueAt`; map lưu cột mới; `activityOut` thêm `nextStep`, `nextDueAt` (giữ `next`, `nextNote`); helper `nextStepRequired(lead)` theo stage; xử lý `next` cũ |
| Backend | `sales/service_next_step.go` (mới) | `NextStepSummary(ctx, a, leadID)`, `ListNextStepBoard(ctx, a, filter)`; kiểm tra khách còn việc tiếp theo không dùng chung cho `UpdateTask`; truy vấn DB (appointments/activities/tasks) có `leadVisible` + `allow(view)` |
| Backend | `sales/service_plan.go` | `UpdateTask`: khi `done=true` kiểm tra điều kiện 4.3; nhận `nextStep`/`nextDueAt` nếu tạo kèm; trả `409` `NEXT_STEP_REQUIRED` khi thiếu; không phá hành vi cũ với `done=false` |
| Backend | `sales/handler.go` | Cập nhật mô tả field `nextStep`, `nextDueAt` cho `kdAddActivity`; thêm `RegisterGoRoute` cho `GET /sales/leads/next-steps` (nếu có) và route mới; thêm field docs |
| DB | `infra/db/migrations/0101_sales_next_step.sql` | `ALTER TABLE sales_lead_activities ADD COLUMN next_step text, ADD COLUMN next_due_at timestamptz;` + index phục vụ truy vấn (`lead_id, next_due_at` hoặc `next_due_at`); không sửa migration cũ |
| DB | `db-map.json` | Thêm `next_step`, `next_due_at` trong `kd_cham_soc.columns` |
| Test | `sales/service_test.go`, `service_dashboard_test.go`, `service_calendar_tasks_test.go`; thêm `service_next_step_test.go` | Test validate, terminal exemptions, task done block, board; cập nhật test cũ gọi `AddActivity`/`UpdateTask` nếu bị ảnh hưởng theo Q-H1-3 |

---

## 6. API đề xuất

### 6.1 Mở rộng `POST /api/v1/sales/leads/:id/activities`

Request (giữ các trường cũ, thêm mới):
```json
{
  "type": "call",
  "title": "Gọi trao đổi nhu cầu",
  "content": "Khách muốn phương án 3D...",
  "date": "2026-12-22",
  "outcome": "good",
  "nextStep": "Gửi phương án 3D",
  "nextDueAt": "2026-12-22T09:00:00+07:00",
  "by": "Nguyễn Văn A"
}
```
- Response `result` giữ nguyên cấu trúc `activityOut`, bổ sung:
```json
{
  "next": "2026-12-22",
  "nextNote": "Gửi phương án 3D",
  "nextStep": "Gửi phương án 3D",
  "nextDueAt": "2026-12-22T02:00:00Z"
}
```
- Lỗi: `400` thiếu bước / hạn chót / hạn quá khứ / quá 200 ký tự; `403` thiếu quyền `create`; `404` khách ngoài phạm vi / không tồn tại.
- Tương thích: query/response cũ `next`, `nextNote` vẫn hoạt động; client cũ chỉ gửi `next` + `nextNote` được chấp nhận nhưng nếu khách đang hoạt động và thiếu => có thể chặn theo `Q-H1-3` (khuyến nghị chặn ở API, cập nhật test).

### 6.2 `GET /api/v1/sales/leads/next-steps` (danh sách chờ) — nếu chốt phạm vi

Query: `filter=waiting|overdue|missing` (mặc định `waiting`), `limit` (mặc định 20, tối đa 100), `offset` hoặc cursor.
Response:
```json
{
  "summary": {"overdue": 2, "missing": 3},
  "items": [
    {
      "leadId": 352,
      "name": "Anh Hà",
      "projectName": "Nhà phố Biên Hòa",
      "stage": "tu-van",
      "stageLabel": "Tư vấn (Concept)",
      "nextStep": "Gửi phương án 3D",
      "nextDueAt": "2026-12-20T02:00:00Z",
      "overdueDays": 2,
      "status": "overdue"
    }
  ]
}
```
- Quyền: `allow(view)` module `kinhdoanh`; lọc theo `leadVisible` (N25); không trả khách của công ty khác.
- Không cần migration mới ngoài 0101.

### 6.3 Mở rộng `PATCH /api/v1/sales/tasks/:taskId` (hoặc tách endpoint)

- Khi `done: true` và thiếu việc tiếp theo: trả `409`:
```json
{"error":"Cần tạo việc tiếp theo trước khi hoàn thành task","code":"NEXT_STEP_REQUIRED"}
```
- Nếu client gửi kèm `nextStep` + `nextDueAt` (chỉ khi `done:true`): tạo activity loại `note` (hoặc lưu vào task? xem Q-H1-2) rồi mới cập nhật task. Khuyến nghị v1: **frontend mở hộp tạo task mới / chọn bước rồi gọi API task mới**, server chỉ trả 409 hướng dẫn; đơn giản, không đổi schema task.
- `GET /api/v1/sales/tasks/:taskId` chưa có route riêng; dùng `GET /sales/leads/:id/tasks`.

---

## 7. UI/UX theo ảnh H1 (chi tiết triển khai)

### 7.1 Form “Cập nhật chăm sóc” (`CdCare`)

- Thay cụm `Hẹn chăm sóc tiếp` / `Việc cần làm` hiện tại (label + input date/text) bằng:
  - **Bước tiếp theo \***: combobox/select có gợi ý `Gửi phương án 3D`, `Gửi báo giá`, `Gọi lại`, `Hẹn khảo sát`, `Hẹn gặp khách`, `Chốt hợp đồng`, `Khác…`; chọn “Khác…” cho gõ tự do (hoặc cho gõ trực tiếp — chốt chi tiết UI).
  - **Hạn chót \***: ngày (dùng `DatePicker` hiện có) + giờ (HH:MM; mặc định 09:00 nếu chưa chọn). Hiển thị định dạng `T3 22/12 9:00` giống ảnh ở phần preview/nút.
  - Nút **“Lưu tương tác”** disabled khi thiếu bước / hạn (hoặc bật nhưng báo lỗi inline); không dùng `alert`.
- **Ghi nhanh** (`quick()`): khi bấm `+ Ghi nhận`, nếu thiếu bước tiếp theo mở popover/hộp nhỏ ngay dưới ô ghi nhanh để chọn nhanh bước + hạn (hoặc chuyển sang form đầy đủ điền sẵn nội dung) — tránh lưu thiếu.
- Sau khi lưu: item mới trong timeline hiển thị dòng “Bước tiếp theo: Gửi phương án 3D · Hạn 22/12 09:00”.
- Nếu `readOnly`: không hiện form/ô ghi nhanh (giữ như hiện tại).

### 7.2 Khối “Việc tiếp theo” (`CdNext`)

- Mục follow-up từ activity: lấy `nextDueAt` (fallback `next` cũ) + `nextStep` (fallback `nextNote`); hiển thị:
  - Ngày + giờ hạn `T3 · 22/12 · 09:00`
  - Tên bước tiếp theo đậm
  - Badge **Quá hạn N ngày** nếu đã qua và không có tương tác mới hơn; badge **Hẹn tiếp** nếu còn hạn.
  - Nếu khách đang hoạt động và không có lịch hẹn planned + không có follow-up + không có task chưa xong due >= hôm nay: hiện trạng thái **“Chưa có việc tiếp theo”** màu cảnh báo + nút gợi ý đặt lịch/ghi nhận.
- Nút “Tạo nhắc” (nếu giữ): tạo task với tiêu đề `Nhắc: <bước tiếp theo>` + hạn ngày + ghi chú giờ; sau khi tạo, hiển thị trong Danh sách Task; tránh tạo trùng trong cùng phiên.
- Link “Xem trong Lịch” giữ nguyên.

### 7.3 Khối “Danh sách Task” (`CdTasks`)

- Khi tick checkbox xong:
  - Nếu task chưa phải task mở cuối cùng và còn task/lịch hẹn/follow-up tương lai → cho tick như cũ.
  - Nếu sau khi tick không còn việc tiếp theo nào (theo 4.3) → không gửi PATCH ngay; mở hộp thoại **“Tạo việc tiếp theo”** (dùng `NextStepFields` hoặc chọn “Thêm task mới” / “Đặt lịch hẹn”): nhập bước + hạn → lưu task/next step → sau đó mới tick xong task cũ. Nếu huỷ hộp thoại: không đổi task.
  - Nếu server trả 409 `NEXT_STEP_REQUIRED` (do race hoặc client khác): hiện thông báo lỗi thân thiện + mở hộp tạo việc tiếp theo, rollback trạng thái tick trên UI.
- Màu/nhãn: task có gắn bước tiếp theo hiện badge nhỏ “Bước tiếp theo” nếu cần.

### 7.4 Danh sách “Khách hàng chờ Việc tiếp theo” (nếu chốt)

- Nhóm 1: **Quá hạn** (sắp xếp quá hạn lâu nhất lên đầu), nhãn đỏ `Quá hạn N ngày`.
- Nhóm 2: **Chưa có việc tiếp theo** (ưu tiên khách 5 sao / stage đang hoạt động lâu), nhãn vàng `Chưa có việc tiếp theo`.
- Mỗi dòng: tên khách · tên dự án · giai đoạn · bước tiếp theo/hạn; bấm mở `/kinh-doanh/<id>`.
- Trạng thái rỗng: “Tất cả khách đã có việc tiếp theo”.

### 7.5 Responsive / theme

- Desktop: giữ bố cục 2 cột hiện tại; form `CdCare` đủ chỗ cho 2 ô mới (grid 2 cột, mobile 1 cột).
- Sáng/tối: dùng biến CSS hiện có (`--cd-*`), không hardcode màu; focus rõ ràng; nhãn `*` có `aria-required`, lỗi `role=alert`.

---

## 8. Tiêu chí nghiệm thu (Cho / Khi / Thì)

| # | Cho | Khi | Thì |
|---|---|---|---|
| AC-1 | Khách ở giai đoạn `tu-van`, nhân viên có quyền `create` | Gửi form Cập nhật chăm sóc thiếu `nextStep` hoặc `nextDueAt` | API trả 400, giao diện không lưu, báo lỗi tiếng Việt; dữ liệu cũ không đổi |
| AC-2 | Như trên | Gửi đủ `nextStep` + `nextDueAt` > hiện tại | Lưu activity thành công, response có `nextStep`/`nextDueAt`, `CdNext` hiển thị bước + hạn + đúng giờ |
| AC-3 | Khách ở `spam`/`truot-thau`/`khong-tham-gia` | Gửi activity không kèm bước tiếp theo | Lưu thành công (miễn bắt buộc) |
| AC-4 | Khách có task cuối chưa xong và không có lịch hẹn/follow-up tương lai | Tick xong task | Giao diện mở hộp yêu cầu tạo việc tiếp theo; API `PATCH task done=true` không kèm next trả 409 `NEXT_STEP_REQUIRED`; task giữ nguyên chưa xong |
| AC-5 | Như AC-4 | Nhập bước tiếp theo + hạn và xác nhận | Tạo được bước tiếp theo (activity/task) và task cũ được đánh dấu xong; `CdNext` có mục mới |
| AC-6 | Nhân viên chỉ có quyền `view` | Gọi API ghi chăm sóc/ tick task bằng tay (curl) | 403 (hoặc không có nút trên UI); không có dữ liệu thay đổi |
| AC-7 | Nhân viên bị giới hạn khách (N25) | Gọi API với khách ngoài danh sách được thấy | 404; không lộ tên/khách |
| AC-8 | Khách đang hoạt động không có việc tiếp theo | Gọi `GET /sales/leads/next-steps?filter=missing` | Khách xuất hiện trong danh sách (nếu chốt endpoint), đúng phạm vi; `overdue` trả khách quá hạn kèm `overdueDays` |
| AC-9 | Activity cũ chỉ có `next` + `nextNote` | Mở trang khách / gọi list activities | Vẫn hiển thị bình thường (fallback); không lỗi parse |
| AC-10 | Live lưu hội thoại (nếu chốt áp dụng) | Kết thúc & lưu khi thiếu bước tiếp theo | Hộp lưu yêu cầu bước + hạn hoặc không cho lưu cho tới khi chọn |

---

## 9. Kế hoạch kiểm thử

- **Go unit (fake repo / fake AI):** `AddActivity` required/optional theo stage; validate thời gian quá khứ; fallback next cũ; `UpdateTask` done block + có next; board filter & scope; permission denied (view-only, lead scoped); không gọi nhầm khách công ty khác.
- **Go DB test (nếu có `TEST_DATABASE_URL`):** migration 0101 áp dụng; đọc/ghi cột mới; query board với dữ liệu mẫu.
- **Frontend kiểm tay (Chrome sáng/tối 1366/1920/375):**
  1. Form đầy đủ thiếu bước → lỗi; nhập đủ → lưu; xem timeline & `CdNext`.
  2. Ghi nhanh → popover bước tiếp theo → lưu.
  3. Tick task cuối → hộp tạo việc tiếp theo → lưu → task cũ xong.
  4. Khách terminal → ghi chăm sóc không cần bước.
  5. Tài khoản không có quyền Sửa (`readOnly`) → không thấy nút ghi/tick.
  6. Giới hạn khách (user scope N25) → không thấy khách ngoài phạm vi.
- **Regression:** `CdCare` ghi âm/chỉnh tả, gọi điện/Live lưu, lịch hẹn, task AI, chấm điểm, tìm kiếm/lọc khách.

---

## 10. Rủi ro & lưu ý

| Rủi ro | Mức | Giảm thiểu |
|---|---|---|
| Thay đổi API bắt buộc làm hỏng client cũ / test hiện có (`AddActivity` nhiều test gọi `next:''`) | Cao | Chốt Q-H1-3; cập nhật test có chủ đích; giai đoạn đầu có thể chỉ bắt buộc khi `nextStep` mode? Ghi rõ migration hành vi trong changelog/API docs |
| Quên luồng ghi chăm sóc khác (Live, ghi nhanh, ghi chú hệ thống, `confirmStaffReq`, nhập liệu AI) | Vừa | Tập trung logic validate ở service + component `NextStepFields`; rà toàn bộ nơi gọi `POST activities` |
| Hiểu sai “5 sao” (nguồn lưu rating) | Vừa | Chỉ dùng trong danh sách ưu tiên; xác nhận rating lấy từ đâu (trường `RatingStars` đang lưu ở đâu) trước khi lọc |
| Múi giờ / so sánh ngày giờ sai | Vừa | Server lưu UTC, so sánh theo `now()`; hiển thị theo giờ VN; test biên 23:59/00:00 |
| Tạo nhắc trùng task | Thấp | Kiểm tra task mở cùng title trong 24h / vô hiệu nút sau khi bấm; hoặc chỉ tạo khi người dùng bấm rõ |

---

## 11. Ước lượng chi tiết

| Hạng mục | Nội dung | pd |
|---|---|---|
| **DB + Backend** | Migration 0101, `db-map.json`, `service.go` validate + output, `service_next_step.go` (summary/board), `service_plan.go` chặn done task, routes, test Go | **3.5 – 4.5** |
| **Frontend** | `NextStepFields`, sửa `CdCare` (form + quick), `CdNext` (hiển thị giờ/quá hạn/trống), `CdTasks` (hộp bước tiếp theo + 409), `KinhDoanh.jsx`, `customerApi.js`, CSS sáng/tối; tùy chọn `NextStepsBoard` | **3.0 – 4.0** |
| **QA / verify** | Kịch bản AC-1..AC-10, test tay + có thể test DB thử | **1.0** |
| **Docs/roadmap** | Cập nhật API/roadmap/changelog, ghi chú migration | **0.5** |
| **Tổng** | (chưa gồm chờ duyệt) | **8.0 – 10.0 pd** (MVP bỏ board/endpoint list: **5–7 pd**) |

> Ước lượng dựa trên đội 2 dev full-stack quen code; nếu người mới làm cần cộng 30–50% thời gian đọc/hiểu. Chưa gồm thời gian deploy production/migration production.

---

## 12. Câu hỏi mở cần chốt (`Q-H1-*`)

| Mã | Câu hỏi | Khuyến nghị |
|---|---|---|
| Q-H1-1 | “Danh sách Khách hàng chờ Việc tiếp theo” đặt ở đâu (cột phải trang khách / tab Pipeline / Tổng quan)? Tiêu chí lọc: tất cả khách hay chỉ khách 5 sao / stage nào? | V1: khối nhỏ trong `CdNext` (trang khách) + endpoint `next-steps`; lọc true theo phạm vi khách; ưu tiên 5 sao trước |
| Q-H1-2 | “Bước tiếp theo” lưu trên activity (đơn giản, giữ lịch sử) hay phải tạo task/lịch hẹn? Nút “Tạo nhắc” = tạo task tự động hay chỉ khi bấm? | Lưu `nextStep` + `nextDueAt` trên activity (dùng `CdNext` follow-up hiện có); “Tạo nhắc” tạo task thủ công (một bấm), không tự nhân bản |
| Q-H1-3 | Quy tắc chặn server cho **client cũ/tests** (gửi `next`/`nextNote` cũ hoặc rỗng) xử lý sao? Có nên miễn trừ `note` nội bộ / log hệ thống / Live? | Bắt buộc khi `nextStep` mới hoặc khi `nextDueAt` có mặt; khuyến nghị bắt buộc cả client cũ với khách hoạt động (cập nhật test); miễn log hệ thống tự sinh & giai đoạn terminal; Live cũng phải chọn bước tiếp theo |
| Q-H1-4 | Danh sách gợi ý “Bước tiếp theo” chuẩn gồm những gì? Có cho gõ tự do không? | 8 mục gợi ý trong spec + cho gõ “Khác…” tối đa 200 ký tự; chủ sản phẩm chốt danh sách |
| Q-H1-5 | Task không có hạn (`due_date` rỗng) có tính là “đang có việc tiếp theo” không? | Có tính là đang mở (không coi là thiếu), nhưng cảnh báo nhẹ “chưa có hạn” |
| Q-H1-6 | Hạn chót bắt buộc phải > hiện tại hay cho phép quá khứ (ghi bù)? | Chỉ cho phép > hiện tại (giờ VN), báo lỗi rõ |
| Q-H1-7 | Có cần bảng riêng cho lịch sử “bước tiếp theo” hay chỉ đọc từ activity? | V1 đọc từ activity (đơn giản, đủ); bảng riêng chỉ khi cần thống kê/hoàn thành follow-up |

---

## 13. Lịch sử thay đổi

| Ngày | Phiên bản | Nội dung |
|---|---|---|
| 2026-12-21 | 0.1 (nháp review) | Chuyển ảnh H1 thành spec; mapping code, API, migration 0101, ước lượng 8–10 pd (MVP 5–7 pd) |
| 2026-12-21 | 0.2 | Chốt theo khuyến nghị Q-H1-1..7; triển khai local: migration 0101, API `next-steps` / `next-step` + 409 task + inline next, UI `NextStepFields` / `CdCare` / `CdNext` / `CdTasks` / `CdLive` / `NextStepsBoard`, test Go + Playwright (chờ deploy production) |
