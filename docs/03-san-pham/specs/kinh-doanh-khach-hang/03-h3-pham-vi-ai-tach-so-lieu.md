# [N64] H3 — 1 khối “Phạm vi công việc”, AI tách số liệu từ ghi chú/tương tác

| Mục | Giá trị |
|---|---|
| Mã roadmap đề xuất | `N64` (chưa có trong roadmap trước 21/12/2026) |
| Nguồn | Ảnh H3 ngày 20/12/2026 — tiêu đề: *“Phạm vi "Trọn gói" trải hồ sơ, ghi chú lấp số → 1 ô Phạm vi, AI điền số liệu”*; màn hình `pro.dezon.vn/dezon/kinh-doanh/352` |
| Ưu tiên | **Trung bình** |
| Ước lượng | **10–13 pd** (MVP thủ công không AI: **5–6 pd**; AI extract: **+5–7 pd**) |
| Phụ thuộc | Độc lập với H1/H2; dùng Gemini + mẫu AI hiện có trong module `sales` |
| Trạng thái | **Đã duyệt** — đã triển khai local 2026-12-21 (code + test Go + build + thử trình duyệt; chờ deploy production) |

---

## 1. Vấn đề & mục tiêu

### 1.1 Hiện trạng theo code

- `sales_leads` đang có:
  - `categories` (code `hang_muc`): **Hạng mục quan tâm** — mảng nhãn lấy từ `LEAD_CATEGORY_GROUPS` / `LEAD_CATEGORIES` trong `frontend/src/data/kinhDoanhData.js`:
    - Thiết kế: `Thiết kế kiến trúc`, `Thiết kế nội thất`, `Thiết kế cảnh quan`
    - Thi công: `Thi công phần thô`, `Thi công phần hoàn thiện cơ bản`, `Thi công nội thất`, `Cung cấp đồ rời`, `Thi công trọn gói (chìa khóa trao tay)`
  - `scale_note` (code `quy_mo`): chuỗi “Quy mô dự án” tự do + đơn vị (`m²`, …), nhân viên gõ lẫn số liệu.
  - `concept_note` (code `concept`): Concept / ý tưởng thiết kế.
  - `note` (code `ghi_chu`): **Ghi chú nội bộ** — rich text (in đậm), hiện thường bị dùng làm nơi ghi cả diện tích, kích thước, quy mô, nhu cầu…
- `sales_lead_scores` (`service_score.go`): tiêu chí `nhucau` — câu 0 **“Phạm vi”** có 5 lựa chọn con (`itemOptions["nhucau"][0]`), lưu `checks`/`options` JSONB. Đây là nơi “Phạm vi” bị tách rời khỏi hồ sơ.
- Form `LeadModal.jsx` có các trường: Hạng mục quan tâm (popover chọn nhiều), Quy mô dự án (input + select đơn vị), Concept, Ghi chú nội bộ; **chưa có** trường `Phạm vi công việc` dạng chọn nhiều kiểu chip, `Diện tích sàn`, `Kích thước`.
- `CdProfile.jsx` hiển thị `l.categories` (chips) + ghi chú/concept; `CdScore.jsx` hiển thị câu “Phạm vi” riêng trong bảng điểm.
- AI hiện có trong `sales`: `generateInsights` (phân tích khách), `chatInsight` (hỏi AI), `readLandCert` (đọc ảnh sổ đỏ), `fixDictation` (chính tả), `LiveSuggest`, `Training` — **chưa có** endpoint tách số liệu/điền hồ sơ từ ghi chú hay tương tác.

### 1.2 Mục tiêu

1. Gom cách nhập phạm vi thành **1 khối “Phạm vi công việc”** dạng chọn nhiều (chip), thống nhất với cách nhân viên tư duy: `Thiết kế kiến trúc`, `Thi công phần thô`, `Thi công hoàn thiện cơ bản`, `Nội thất`, `Khác`…
2. Tách các **số liệu** (diện tích sàn, kích thước/dài×rộng, số tầng nếu có) khỏi ghi chú nội bộ vào các ô có cấu trúc; ghi chú chỉ giữ **ý định tính** (gia đình, nhu cầu, lưu ý).
3. Cung cấp nút/trình **AI tách số liệu** từ ghi chú + lịch sử tương tác (tùy chọn) → hiển thị **đề xuất** để nhân viên sửa/xác nhận; **không tự ghi đè** dữ liệu khi chưa bấm xác nhận.
4. Không làm mất dữ liệu cũ: giữ `categories`, `scale_note`, ghi chú hiện có; có thể đồng bộ/liên kết về sau.

### 1.3 Chỉ số thành công (đề xuất)

- 100% khách mới/ sửa hồ sơ có thể chọn Phạm vi bằng chip trong 1 chỗ; không bắt gõ lại hạng mục vào ghi chú.
- 100% đề xuất AI không tự động lưu nếu người dùng không xác nhận; số đã xác nhận lưu đúng vào trường cấu trúc.
- Giảm ghi chú nội bộ chứa số liệu rời rạc (đo tay 10 khách mẫu trước/sau).

---

## 2. Phạm vi

### Trong phạm vi
- **Khối “Phạm vi công việc”** (multi-select chip) + trường `Diện tích sàn (m²)`, `Kích thước` (text/nhập `D × R`, ví dụ `4.6 x 18 m`) + liên kết/hiển thị gọn trong `CdProfile` và `LeadModal`.
- Backend lưu/đọc các trường mới trên `sales_leads` (migration), validate; giữ tương thích `categories`/`scale_note`.
- **API AI extract** `POST /api/v1/sales/leads/:id/scope-extract`: lấy dữ liệu từ ghi chú (`note`/`concept_note`) + hoạt động chăm sóc (text) → gọi Gemini (nếu có) hoặc fallback regex → trả **suggestion** gồm phạm vi, ngân sách (`budgetVnd`), ngày khởi công dự kiến (`startDate`), diện tích sàn, kích thước, thông số đất (`land`), hạng mục, ghi chú tóm tắt + danh sách trích dẫn/độ tin cậy; không ghi DB.
- UI “AI tách số liệu” trong khối Phạm vi: hiển thị từng ô đề xuất **Ngân sách / Khởi công dự kiến / Diện tích sàn / Đất** kèm nhãn AI, cho sửa tại chỗ, nút **Xác nhận** từng ô (lưu ngay khi xác nhận: `PATCH /sales/leads/:id` cho ngân sách/diện tích/kích thước, `kdOptions.timeline` cho khởi công, `kdOptions.land` cho đất); chip Phạm vi chọn/bỏ lưu ngay; nếu ghi chú ghi “chưa làm nội thất” mà chọn phạm vi có nội thất/trọn gói thì hỏi lại trước khi thêm.
- Cập nhật `CdProfile` hiển thị gọn; cập nhật `LeadModal` form thêm/sửa khách giữ đồng bộ; (tuỳ chọn) đồng bộ “Phạm vi” với câu điểm `nhucau` — xem `Q-H3-3`.
- Test Go (fake AI + DB nếu có), build FE, kiểm tay sáng/tối 1366/375.

### Ngoài phạm vi (đề xuất)
- AI tự động đọc ảnh/PDF/ghi âm mới (đã có `land-cert/read` và `recordings` riêng) — v1 chỉ dùng text ghi chú + activities; nếu muốn thêm transcripts/ảnh là phase sau.
- Tự động viết lại/xoá ghi chú nội bộ của người dùng (không tự xoá; chỉ gợi ý).
- Đồng bộ ngược từ bảng điểm `sales_lead_scores` sang `work_scope` 2 chiều hoàn toàn (v1 một chiều hoặc giữ độc lập — Q-H3-3).
- Thay đổi schema `sales_lead_scores`/logic tính điểm hiện tại (trừ khi chốt đồng bộ).
- Bóc tách tự động nhiều khách hàng hàng loạt; nhập file.

---

## 3. Tác nhân & quyền

| Tác nhân | Quyền | Hành vi |
|---|---|---|
| Admin / Super / Subadmin / Nhân viên | `kinhdoanh` × `pipeline` × `edit` | Sửa Phạm vi/ô số liệu; bấm AI tách; áp dụng đề xuất |
| Nhân viên chỉ `view` | `readOnly` | Chỉ xem khối Phạm vi/số liệu; ẩn nút sửa/AI; API trả 403 nếu gọi |
| Nhân viên giới hạn khách N25 | `leadVisible` | Chỉ khách được thấy; ngoài phạm vi 404 |
| Admin cấu hình AI (nếu dùng prompt công ty) | `kinhdoanh/ai-config` admin | Có thể tái dùng cấu hình hiện có; không bắt buộc v1 |

---

## 4. Thiết kế dữ liệu

### 4.1 Trường mới trên `sales_leads` (migration `0102_sales_work_scope.sql` hoặc số kế tiếp thực tế)

| Cột DB đề xuất | Tên code (`db-map.json`) | Kiểu | Ý nghĩa / validate |
|---|---|---|---|
| `work_scope text[] not null default '{}'` | `pham_vi` | mảng nhãn/ khoá phạm vi | Chọn nhiều; giới hạn ≤ 10; giá trị thuộc danh mục chuẩn (đề xuất lưu **khoá chuẩn**: `thiet-ke-kien-truc`, `thiet-ke-noi-that`, `thi-cong-phan-tho`, `thi-cong-hoan-thien-co-ban`, `thi-cong-noi-that`, `cung-cap-do-roi`, `tron-goi`, `khac`; nếu “Khác” kèm `work_scope_note` hoặc cho phép nhãn tự do — chốt Q-H3-2) |
| `work_scope_note text` (tuỳ chọn) | `pham_vi_khac` | text | Mô tả thêm nếu chọn “Khác” (≤300 ký tự) |
| `floor_area_m2 numeric(12,2)` | `dien_tich_san` | số ≥0, ≤1.000.000 | Diện tích sàn (m²); null = chưa nhập |
| `dimensions text` | `kich_thuoc` | text ≤100 | Kích thước dạng hiển thị `4.6 x 18 m` (hoặc lưu riêng dài/rộng — chốt Q-H3-4; v1 text cho linh hoạt) |
| `scope_ai_meta jsonb` (tuỳ chọn) | `pham_vi_ai` | JSONB | Lưu vết lần AI tách gần nhất: `{at, model, fields, sourceHash}` nếu cần audit; không bắt buộc nếu không cần |

- Giữ nguyên `categories` (Hạng mục quan tâm), `scale_note`, `note`, `concept_note` để không phá dữ liệu/tính năng hiện tại. Có thể map `work_scope` từ `categories` cho dữ liệu cũ trong migration (tuỳ chọn — xem Q-H3-1) hoặc chỉ để trống và người dùng tự chọn.
- Cập nhật `db-map.json` mục `kd_khach_hang.columns`; `sales_leads` đã nằm trong tenant; không cần `TenantTables` mới.
- Sinh lại `infra/db/schema.sql` sau migration local.

### 4.2 Đề xuất giá trị “Phạm vi công việc”

| Key đề xuất | Nhãn hiển thị | Ghi chú so với `LEAD_CATEGORIES` hiện tại |
|---|---|---|
| `thiet-ke-kien-truc` | Thiết kế kiến trúc | Có sẵn |
| `thiet-ke-noi-that` | Thiết kế nội thất | Có sẵn |
| `thi-cong-phan-tho` | Thi công phần thô | Có sẵn |
| `thi-cong-hoan-thien-co-ban` | Thi công hoàn thiện cơ bản | tương ứng `Thi công phần hoàn thiện cơ bản` |
| `thi-cong-noi-that` | Thi công nội thất | Có sẵn |
| `cung-cap-do-roi` | Cung cấp đồ rời | Có sẵn |
| `tron-goi` | Trọn gói (chìa khoá trao tay) | tương ứng `Thi công trọn gói (chìa khóa trao tay)` |
| `noi-that` | Nội thất | Có thể gộp/đổi tên theo ảnh (“+ Nội thất”) — chốt Q-H3-2 |
| `khac` | Khác… | Kèm `work_scope_note` |

> Ảnh H3 hiển thị chip “Thiết kế kiến trúc”, “Thi công phần thô”, “Thi công hoàn thiện cơ bản”, “+ Nội thất”; spec để danh mục chuẩn hoá theo `LEAD_CATEGORIES` hiện có để tránh tạo thêm hệ nhãn thứ 3; chủ sản phẩm chốt lại danh sách/nhãn.

---

## 5. Luồng AI tách số liệu

### 5.1 Nguồn dữ liệu đưa vào AI

- **Bắt buộc/nguồn chính:** `sales_leads.note` (Ghi chú nội bộ), `sales_leads.concept_note` (Concept), `sales_leads.scale_note`, `sales_leads.categories`.
- **Tuỳ chọn v1:** tối đa 10 hoạt động chăm sóc gần nhất (`sales_lead_activities.title/content`), **không** gửi ghi âm/transcript ở v1 (phase sau).
- **Không gửi:** SĐT, email, địa chỉ chi tiết, số tài khoản, thông tin nhân sự — phải che (mask) trước khi gọi Gemini, tái dùng helper/mẫu của `service_insight.go`/`service_land_ocr.go`; nếu không có `GEMINI_API_KEY` hoặc lỗi → fallback regex/rules (không lỗi 500).
- Không lưu nội dung prompt vào log; chỉ log metadata (model, ms, số field tách được, lỗi ngắn).

### 5.2 Cấu trúc output AI (JSON schema)

Trả về **đề xuất** (suggestion), không phải dữ liệu đã lưu:
```json
{
  "suggestion": {
    "workScope": ["thiet-ke-kien-truc", "thi-cong-phan-tho"],
    "floorAreaM2": 165.6,
    "dimensions": "4.6 x 18 m",
    "budgetVnd": 2000000000,
    "startDate": "2027-07-01",
    "land": {"area": 69, "dai": 4.6, "rong": 15},
    "categories": ["Thiết kế kiến trúc"],
    "notesKeep": "Gia đình 2 vợ chồng + 1 bé, cần giếng trời, 2-3 phòng ngủ",
    "warnings": ["Ghi chú có số liệu nên tách sang ô Diện tích/Kích thước"],
    "evidence": [
      {"field":"floorAreaM2","text":"Diện tích sàn xây dựng = 165.6 m2","from":"note"}
    ]
  },
  "engine": "gemini",
  "model": "gemini-3.5-flash-lite",
  "ms": 1200
}
```
- `floorAreaM2`: số; nếu không chắc hoặc nhiều giá trị → `null` + warning/evidence để người dùng tự điền.
- `dimensions`: chuẩn hoá nhẹ dạng text; không tự bịa nếu không có.
- `budgetVnd`: số nguyên VND từ ngân sách khách nêu (“2 tỷ”, “500 triệu”, “2 tỷ 500 triệu”); nhiều giá trị mâu thuẫn → `null` + warning.
- `startDate`: ngày khởi công dự kiến `YYYY-MM-DD` (chấp nhận dd/mm/yyyy, yyyy-mm-dd, “ngày d tháng m năm yyyy”); không có/không chắc → `""`.
- `land`: `{area, dai, rong}` (m² / m) từ diện tích đất hoặc dài × rộng/“đất … m2”; không có → `null`; nếu có dài × rộng mà chưa có diện tích thì tính diện tích hình chữ nhật.
- `workScope`: chỉ trả các key thuộc danh mục chuẩn; không chắc → bỏ hoặc `khac`; cụm “chưa làm nội thất / không thi công nội thất” không tự gợi ý phạm vi nội thất.
- `notesKeep`: bản gợi ý ghi chú chỉ giữ ý định tính (không bao giờ tự ghi đè `note`; chỉ hiển thị để người dùng tham khảo/apply nếu muốn — có thể bỏ khỏi v1 để giảm rủi ro).
- Nếu AI lỗi/không có key: fallback regex tách diện tích sàn, diện tích đất, kích thước/dài × rộng, ngân sách, ngày khởi công; `engine: "rules"`.

### 5.3 Hành vi UI

1. Trong khối **Phạm vi công việc** (`ScopeBlock` / `CdProfile`):
   - Chip phạm vi chọn/bỏ lưu ngay (`PATCH /sales/leads/:id` với `workScope`); nếu ghi chú/concept ghi “chưa làm nội thất” mà chọn phạm vi có nội thất/trọn gói thì hiện cảnh báo **“Hồ sơ đang ghi ‘chưa làm nội thất’. Khách đã đổi ý?”** với nút **Đúng, thêm vào / Không**.
   - Nút **“AI tách số liệu”** gọi `POST /sales/leads/:id/scope-extract` (body `{includeActivities?:boolean}`).
2. Kết quả hiển thị dạng bảng 4 dòng cố định: **Ngân sách**, **Khởi công dự kiến**, **Diện tích sàn**, **Đất**:
   - Mỗi dòng có giá trị (bấm để sửa tại chỗ), nhãn **AI**, trích dẫn `evidence` (nếu có) và nút **Xác nhận** (hoặc **✓ Đã xác nhận** sau khi lưu).
   - Bấm **Xác nhận** chỉ lưu đúng ô đó: Ngân sách → `PATCH valueVnd`; Khởi công dự kiến → `kdOptions.timeline[id].start`; Diện tích sàn → `PATCH floorAreaM2`; Đất → `kdOptions.land[id]` (+ `PATCH dimensions` nếu có dài × rộng).
   - Không hiển thị cảnh báo “ghi chú còn chứa số liệu” trong danh sách cảnh báo AI (phần Ghi chú nội bộ đã có dòng nhắc tĩnh); chỉ cảnh báo số liệu mâu thuẫn/không chắc chắn.
   - Không tự sửa/xoá ghi chú nội bộ; không dùng `alert`; lỗi lưu hiện inline.
3. Chế độ `readOnly`: ẩn nút AI, nút xác nhận và chip không bấm được; chỉ hiển thị dữ liệu.
4. Khối **Ghi chú nội bộ** (cột Tài liệu & ghi chú) có nhãn “Ghi chú nội bộ: chỉ giữ ý không có ô riêng” và dòng nhắc “Không chép lại ngân sách, diện tích, ngày khởi công (đã có ô)”.

---

## 6. API đề xuất

### 6.1 Mở rộng lead input/output (hiện có)

- `PATCH /api/v1/sales/leads/:id` (và `POST /sales/leads`, `GET /sales/leads...`) chấp nhận/trả thêm:
  - `workScope` (array string key; tối đa 10; validate thuộc danh mục; `[]` để xoá hết)
  - `workScopeNote` (string ≤300, cho “Khác”)
  - `floorAreaM2` (number ≥0 ≤1e6 hoặc null)
  - `dimensions` (string ≤100)
- `leadOut` nối thêm các khoá mới vào **cuối** object (giữ nguyên thứ tự khoá cũ; golden/test của sales nếu có so sánh cần cập nhật theo test hiện có, không sửa fixture đóng băng khác module).
- Validate màu/tối: lỗi `400` `"Phạm vi công việc không hợp lệ"`, `"Diện tích sàn không hợp lệ"`, `"Kích thước quá dài"`.
- Không bắt buộc các trường này khi tạo khách mới (nullable/empty).

### 6.2 `POST /api/v1/sales/leads/:id/scope-extract` (mới)

- Quyền: `allow(view)` + `leadVisible` (chỉ đọc dữ liệu khách; có thể cho `edit` mới bấm? Đề xuất cần `edit` vì mục đích điền hồ sơ; nhưng là thao tác chỉ đọc/đề xuất → có thể `view` + rate limit; chốt `Q-H3-5`. Khuyến nghị `edit` để tránh lạm dụng).
- Request: `{ "includeActivities": true }` (mặc định true; tối đa 10 activity gần nhất).
- Rate limit: giống các endpoint AI hiện có (ví dụ 10–20 lần / phút / người, theo pattern `liveAt`/`chatAt` trong module); không lộ chi tiết giới hạn nội bộ.
- Response:
```json
{
  "suggestion": {
    "workScope": ["thiet-ke-kien-truc"],
    "floorAreaM2": 165.6,
    "dimensions": "4.6 x 18 m",
    "categories": ["Thiết kế kiến trúc"],
    "warnings": [...],
    "evidence": [{"field":"floorAreaM2","text":"...","from":"note"}]
  },
  "engine": "gemini",
  "model": "gemini-3.5-flash-lite",
  "ms": 950
}
```
- Lỗi: `400` thiếu dữ liệu nguồn (không có ghi chú/hoạt động) → có thể trả suggestion rỗng + warning; `403`; `404`; `429` quá nhanh; `503` nếu chốt AI bắt buộc (khuyến nghị fallback rules thay vì 503).
- Không lưu DB, không ghi log nội dung.

### 6.3 Đồng bộ “Phạm vi” trong bảng điểm (tuỳ chọn — Q-H3-3)

- Hiện `service_score.go` `itemOptions["nhucau"][0]` có 5 lựa chọn lưu trong `sales_lead_scores.tieu_chi`. Nếu chủ sản phẩm muốn 1 nguồn: khi lưu `workScope`/score, server map tương ứng (ví dụ `tron-goi` ↔ “Trọn gói chìa khoá trao tay”; `thiet-ke-*` ↔ “Chỉ quan tâm thiết kế”…). Chưa làm ở v1 nếu chưa chốt; ghi rõ 2 nơi đang độc lập.

---

## 7. UI/UX theo ảnh H3

- **Vị trí:** trang khách hàng `CdProfile` — khối “Phạm vi công việc” thay/kế bên khối hiện có; `LeadModal` — thêm cùng khối trong form (tab/bước Dự án/Cơ bản tùy bố cục hiện tại).
- **Thành phần khối Phạm vi:**
  - Hàng chip chọn nhiều: `Thiết kế kiến trúc`, `Thi công phần thô`, `Thi công hoàn thiện cơ bản`, `Nội thất`, `Cung cấp đồ rời`, `Trọn gói`, `Khác…`; chip chọn có trạng thái `on`; bấm chip chọn/bỏ; `Khác…` mở ô nhập ngắn.
  - Hàng số liệu: `Diện tích sàn (m²)` input số (hiển thị `165,6` hoặc `165.6` theo locale VN; lưu số), `Kích thước` input text (`4.6 x 18 m`).
  - Liên kết/không mất dữ liệu cũ: nếu `categories` cũ khác `workScope` hiển thị nhẹ hoặc gợi ý đồng bộ (không tự xoá).
  - Nút **“Lưu”** cho khối (trong `CdProfile` sửa tại chỗ giống cách `CdProfile` đang sửa trường khác; hoặc nút “Sửa” mở form) + nút **“AI tách số liệu”**.
  - Hộp đề xuất AI như mục 5.3: dòng gợi ý, trích dẫn, nút Áp dụng/Bỏ từng dòng, nút “Lưu vào hồ sơ”.
  - Cảnh báo khi ghi chú nội bộ có số liệu: hiển thị gợi ý (không chặn lưu ghi chú).
- **Khối Ghi chú nội bộ:** giữ trường `note` hiện tại; placeholder/nhắc “Chỉ ghi ý định tính; số liệu nhập ở ô Phạm vi”; không tự xoá nội dung cũ.
- **Responsive/theme:** chip wrap nhiều dòng; mobile 375px; dùng biến màu `--cd-*`/`--kd-*` sáng/tối; focus rõ; các ô có `aria-label`.

---

## 8. Tiêu chí nghiệm thu (Cho / Khi / Thì)

| # | Cho | Khi | Thì |
|---|---|---|---|
| AC-1 | Nhân viên có quyền `edit`, khách 352 có ghi chú chứa “Diện tích sàn 165,6 m2, kích thước 4.6 x 18m” | Bấm “AI tách số liệu” | API trả suggestion `floorAreaM2: 165.6`, `dimensions` chuẩn hóa; UI hiện đề xuất + evidence; **chưa** ghi DB |
| AC-2 | Hộp đề xuất đang mở | Bấm “Lưu vào hồ sơ” | `PATCH` cập nhật `workScope`, `floorAreaM2`, `dimensions`; reload trang dữ liệu còn đúng; ghi chú không tự bị xoá |
| AC-3 | Hộp đề xuất đang mở | Bấm Huỷ / Bỏ áp dụng | Không có request ghi DB; dữ liệu cũ giữ nguyên |
| AC-4 | Khách có `work_scope` = `["thiet-ke-kien-truc","thi-cong-phan-tho"]` | Gọi `PATCH /sales/leads/:id` với `workScope` chứa key lạ hoặc >10 phần tử | 400 lỗi tiếng Việt; DB không đổi |
| AC-5 | Không có `GEMINI_API_KEY`/AI lỗi | Bấm AI tách | Trả đề xuất từ rules (regex) hoặc suggestion rỗng + warning; không lỗi 500; UI vẫn dùng được |
| AC-6 | Tài khoản chỉ `view` | Gọi `PATCH` hoặc `POST scope-extract` bằng tay | 403 (khuyến nghị) / UI ẩn nút sửa + AI |
| AC-7 | Tài khoản giới hạn phạm vi khách (N25) | Gọi API với khách ngoài phạm vi | 404; không lộ dữ liệu khách |
| AC-8 | Ghi chú chứa SĐT/email | Bấm AI tách | Payload gửi Gemini không chứa SĐT/email thô (mask); test kiểm |
| AC-9 | Khách cũ chỉ có `categories`/`scale_note` | Mở trang khách | Hiển thị bình thường (khối Phạm vi trống hoặc mapping tuỳ chọn); không lỗi |
| AC-10 | Form `LeadModal` thêm khách mới | Chọn Phạm vi + nhập DT/KT + lưu | Khách lưu có đủ `workScope`, `floorAreaM2`, `dimensions`; mở `CdProfile` hiển thị đúng |

---

## 9. Kế hoạch kiểm thử

- **Go unit (fake AI / fake repo):** parse JSON suggestion; fallback rules khi AI lỗi/thiếu key; validate `workScope`/`floorAreaM2`/`dimensions`; quyền + scope; mask dữ liệu nhạy cảm; `leadOut` có trường mới; rate limit.
- **Go DB test (nếu có DB thử):** migration thêm cột; `PATCH` đọc/ghi; dữ liệu cũ null/empty không lỗi; tìm kiếm/list vẫn chạy.
- **Frontend kiểm tay:** AC-1..AC-10; sáng/tối; 1366/1920/375; `LeadModal` create/edit; `CdProfile` edit in place; trạng thái loading AI, lỗi mạng, AI trả rỗng; chip wrap; không dùng `alert`.
- **Regression:** form tạo khách, `CdScore` câu Phạm vi, AI insights/chat vẫn hoạt động, không vỡ trang `CdProfile` (tab Tài liệu & ghi chú).

---

## 10. Rủi ro & lưu ý

| Rủi ro | Mức | Giảm thiểu |
|---|---|---|
| AI bịa/đọc sai số (diện tích, kích thước) rồi lưu sai | Cao | Không tự lưu; bắt buộc người dùng xác nhận; hiển thị **evidence** đoạn gốc; để trống nếu không chắc; test số mẫu |
| Trùng khái niệm `categories` vs `work_scope` vs score “Phạm vi” | Vừa | Chốt Q-H3-1/Q-H3-2/Q-H3-3; v1 thêm cột mới, không tự xoá/ghi đè dữ liệu cũ; có thể map/backfill nếu duyệt |
| Dữ liệu nhạy cảm gửi Gemini (SĐT/email/mã… trong ghi chú) | Cao | Mask trước khi gửi; không gửi ghi âm/đính kèm; viết test mask; tái dùng pattern AI hiện có |
| Ghi chú nội bộ rich text (có thẻ in đậm) khó parse/tách | Vừa | V1 đưa plain text (strip markdown/HTML) cho AI; kết quả chỉ đề xuất; không sửa `note` tự động |
| Migration cột mới ảnh hưởng `leadOut`/test cũ | Vừa | Nối khoá mới cuối object; cập nhật test module; kiểm tra các nơi serialize lead (Lark? export?) |
| Gemini quá tải/không có key | Vừa | Fallback rules; UI proposal rỗng + warning; không chặn lưu tay |
| `numeric` trả về float/chuỗi khác JS | Thấp | Dùng `jsval.ToNumber`/`ToNumberOrNull`; test làm tròn hiển thị |

---

## 11. Ước lượng chi tiết

| Hạng mục | Nội dung | pd |
|---|---|---|
| **DB + Backend (MVP thủ công)** | Migration cột mới, `db-map.json`, `fields()`/`leadOut` mở rộng, validate, route/cập nhật Swagger, test Go | **3.0 – 3.5** |
| **Frontend (MVP thủ công)** | `ScopeBlock`, tích hợp `CdProfile` + `LeadModal`, CSS sáng/tối/responsive, API client | **2.0 – 2.5** |
| **AI extract (backend + prompt)** | `service_scope_ai.go`, prompt + JSON parse, fallback rules, rate limit, mask, test fake AI | **3.0 – 3.5** |
| **AI extract (frontend)** | Hộp đề xuất, áp dụng từng dòng, sửa trước lưu, cảnh báo ghi chú số liệu, trạng thái lỗi/loading | **1.5 – 2.0** |
| **QA / verify** | AC-1..AC-10 + regression + responsive/theme | **1.5** |
| **Docs** | API docs, roadmap, migration note | **0.5** |
| **Tổng** | MVP thủ công: **5–6 pd**; tổng đủ AI: **10–13 pd** (khoảng điển hình 11.5 pd) | **10 – 13** |

---

## 12. Câu hỏi mở cần chốt (`Q-H3-*`)

| Mã | Câu hỏi | Khuyến nghị |
|---|---|---|
| Q-H3-1 | Có backfill `work_scope` từ `categories`/score “Phạm vi” cũ không? | Không backfill tự động ở v1 (tránh gán sai); có thể map nhãn hiển thị khi xem khách cũ; người dùng chọn lại nếu muốn |
| Q-H3-2 | Danh mục chip “Phạm vi công việc” chuẩn gồm những gì (có “Nội thất” riêng như ảnh hay gộp)? Lưu key hay nhãn? | Dùng key chuẩn hoá theo bảng 4.2 + nhãn hiển thị; thêm `khac` có ghi chú; chủ sản phẩm chốt danh mục |
| Q-H3-3 | Có đồng bộ với câu “Phạm vi” trong bảng điểm 6 tiêu chí không (1 nguồn hay 2 nơi)? | V1 để độc lập, hiển thị nhắc; phase sau chọn 1 nguồn (`work_scope`) và cập nhật `CdScore`/`service_score.go` nếu duyệt |
| Q-H3-4 | `Kích thước` lưu text tự do (`4.6 x 18 m`) hay tách số `dài`/`rộng` (numeric)? Có cần số tầng? | V1 lưu text chuẩn hoá nhẹ (linh hoạt với dữ liệu sale gõ); nếu cần tính toán sau → thêm cột `length_m`/`width_m`/`floors` ở phase sau |
| Q-H3-5 | Endpoint AI extract cần quyền `edit` hay chỉ `view`? | Khuyến nghị `edit` (chỉ người sửa hồ sơ mới dùng AI điền) + rate limit |
| Q-H3-6 | Nguồn AI v1 gồm ghi chú + concept + scale + tối đa 10 hoạt động; có cần ghi âm/transcript/ảnh sổ đỏ không? | V1 chỉ text như mục 5.1; ghi âm/transcript phase sau (đã có `readLandCert` riêng cho sổ đỏ) |
| Q-H3-7 | Có cần lưu lịch sử AI đã đề xuất gì (`scope_ai_meta`) không? | Không bắt buộc v1; chỉ cần toast/kết quả; thêm cột JSONB nếu muốn audit |
| Q-H3-8 | Có tự gợi ý `notesKeep` (ghi chú chỉ giữ ý định tính) và cho áp dụng thay `note` không? | V1 chỉ hiển thị gợi ý/cảnh báo, không tự ghi đè `note`; để phase sau |

---

## 13. Lịch sử thay đổi

| Ngày | Phiên bản | Nội dung |
|---|---|---|
| 2026-12-21 | 0.1 (nháp review) | Chuyển ảnh H3 thành spec; trường mới, AI extract endpoint + fallback, UI 2 bước xác nhận, ước lượng 10–13 pd (MVP 5–6 pd) |
| 2026-12-21 | 0.2 | Chốt theo khuyến nghị Q-H3-1..8; triển khai local: migration 0102, `fields`/`leadOut` + `POST scope-extract` (Gemini/fallback, che SĐT/email), `ScopeBlock` trong `CdProfile` + `LeadModal`, test Go + Playwright (chờ deploy production) |
| 2026-12-22 | 0.3 | Chỉnh UI/UX theo mẫu: chip Phạm vi lưu ngay + hỏi lại khi ghi chú ghi “chưa làm nội thất”; AI tách thêm **Ngân sách** (`budgetVnd`), **Khởi công dự kiến** (`startDate`), **Đất** (`land`) ngoài diện tích sàn/kích thước; mỗi ô có nhãn AI, sửa tại chỗ, bấm **Xác nhận** từng ô mới lưu; ghi chú nội bộ có chú thích “chỉ giữ ý không có ô riêng”; hiểu ngày Việt Nam `9/6/2027`; bỏ cảnh báo “ghi chú còn số liệu” khỏi danh sách cảnh báo AI |
| 2026-12-22 | 0.4 | Bỏ hiển thị cảnh báo “Ghi chú nội bộ vẫn còn chứa số liệu” trong khối AI (backend không sinh, frontend lọc bỏ); chỉ giữ dòng nhắc tĩnh ở khối Ghi chú nội bộ |
