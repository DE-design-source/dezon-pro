# Component dùng chung (có thật trong code)

Bảng "Trong trang QS": đường dẫn tính từ `frontend/src/pages/QS/` (`common/` = `components/common/`). Bảng "Dùng chung mọi trang": tính từ `frontend/src/`.
Tìm ở đây trước khi viết mới.
Không có thư viện giao diện ngoài, không có component `Button` / `Table` dùng chung: nút là `<button>` + class chuẩn, bảng là `<table>` + class của trang.

## Trong trang QS

| Nhu cầu | Dùng | Không dùng |
| --- | --- | --- |
| Nút | `.qsc-btn` (+ `.blue` chính, `.red` xoá); header `.qs-top-btn` (+ `.primary .icon .on`); thanh công cụ `.qs-bd-tb-btn`; phần quản trị / công ty `.qsa-btn` (+ `.blue .danger .sm .xs`) | `.qs-btn` cũ (tím), họ nút mới |
| Bảng tính lớn | `components/breakdown/SheetGrid.jsx` | Tự viết lưới sửa ô |
| Bảng thường | theo mẫu `.qspl-table` (sản phẩm), `.qsa-tbl` (quản trị), `.qs-po-table` (mua hàng) | Đầu bảng nền sáng (trừ danh sách ở Bảng điều khiển), zebra |
| Thẻ | `.qs-card`; thẻ có đầu `.qsa-card` | Thẻ có bóng (trừ thẻ tổng quan) |
| Dải chọn kiểu xem | `.qs-bd-seg` | Nhóm radio |
| Hộp thoại | `<MrootPortal>` + `.qsc-ov` > `.qsc-dlg`; quản trị / công ty: `components/admin/AdmDlg.jsx` (`.qsa-dlg`, cố ý không đóng bằng Esc) | Portal ra `document.body` (mất biến màu + zoom; `UI-PORTAL`) |
| Popover neo vào nút | `components/breakdown/sheet/Pop.jsx` (`Pop`, `PopHead`; tự tính zoom, tự lật, Esc) | Tự tính vị trí |
| Xác nhận / báo lỗi / hỏi nhập | `qsConfirm`, `qsAlert`, `qsAsk` (`common/dialogs.js`), hoặc `useQs()` → `{ toast, confirm, ask }` | `window.confirm / alert / prompt` (`UI-DIALOG`) |
| Báo nhanh | `qsToast` | Toast riêng, `console.log` (`UI-LOG`) |
| Chọn có tìm | `common/SearchSelect` (bỏ dấu, nhiều lựa chọn) | `<select>` cho danh sách dài |
| Đang tải, rỗng, lỗi, cấm | `common/StatusView` (`kind`, `onRetry`) | Dòng chữ tự viết |
| Lỗi vẽ một vùng | `common/ErrorBoundary` | |
| Icon | `common/QsIcon` (trong QS), `src/components/ui/Icon` (mọi nơi): 24x24, nét 2 (dấu tích 3), cỡ 12 đến 18, nút nhỏ 10 đến 11 | Thư viện icon, emoji |
| Ảnh sản phẩm / xem ảnh / tài liệu | `common/ProductThumb`, `ImgViewer`, `DocsPopover` | |
| Nén + tải ảnh lên | `components/importer/imgUpload.js` (`uploadImg_`, `upFile`, `pickFiles_`) | Upload riêng |
| Biến thể sản phẩm | `common/VariantTable` | |
| Co chữ theo bề ngang / cuộn tới đâu hiện tới đó | `useFitLevel`, `useMoreOnScroll` | |
| Quyền | `useQsCan()`, `denyQs(tab, action)`, `useQsItem()` (`state/qsAccess.js`); cột: `lib/itemCols.js`; khối: `components/project/itemAccess.js` (`itemOff`, `useItemOff`); ghi: `state/qsGuard.js` | Tự đọc grants |
| Trạng thái chung | `state/store.js` (`useQsStore`, `getState`, `selectProject`, `showTab`) | Store mới, thư viện store |
| Định dạng, đọc số, tìm bỏ dấu, link an toàn | `lib/format.js`: `money`, `fmtDate`, `tkNum_`, `pctIn_`, `qbNorm_`, `safeUrl_` | `toLocaleString` rải rác |
| Công thức giá | `lib/calc.js` (phải khớp `takeoff/service.go`) | Công thức thứ hai |

`qsConfirm / qsAlert / qsAsk / qsToast` và `MrootPortal` **chỉ chạy nơi có `<ModalHost>`** (trang `/qs` và phần QS trong Cài đặt). Trang khác gọi sẽ
treo, không hiện gì: dùng hộp thoại sẵn có của trang đó, dựng theo cùng hình dáng.

## Dùng chung mọi trang

| Nhu cầu | Dùng |
| --- | --- |
| Gọi API | `request`, `requestStream`, `enc` của `pages/QS/api/http.js` (không kèm `/api/v1`); hàm đặt ở `api.js` của trang. Không `fetch` thẳng (`UI-FETCH`) |
| Phiên đăng nhập, quyền vào trang | `services/workSession.js` `useWorkSession()`: `me`, `congTy`, `canTab`, `canPage`, `logout` |
| Tải / xem file | `pages/QS/api/files.js`: `downloadPost` (đường dẫn từ gốc, route mới ghi đủ `/api/v1/...`), `saveBlob`, `mediaUrl`, `uploadRaw` |
| Chọn ngày | `components/ui/DatePicker` (YYYY-MM-DD), không `<input type="date">` mới |
| Khung trang, quyền vào trang | `AppShell`, `PageGuard`; trang nghiệp vụ bọc `components/ui/WorkGate` |
| Quyền theo tab / mục | `services/accessService.js`: `useAccess()`, `can`, `canItem` |
| Tab ẩn theo quyền / người dùng | `hooks/usePageTabs.js`: `usePageTabsHidden`, `useTabFallback` |
| Hàng tab header | `.hdr-tabs` > `.hdr-tab` (global.css); trang mới ghi đè `.xx-page .hdr-tab.active { background: var(--dash-accent-tint); color: var(--dash-accent) }` (khai `--dash-*` trên `.xx-page`) |
| Giao diện sáng / tối, cỡ chữ | `useTheme()` (ThemeContext); không tự gán `data-theme` |
| Chuông thông báo | trang thường `components/ui/NotifBell`; trong QS `pages/QS/components/notifications/NotificationBell`. KHÔNG dùng `components/layout/NotificationBell` (dữ liệu mẫu) |
| Báo lỗi, chụp màn hình | `components/ui/BugReport`, `CaptureTools` |
| Tab "Cơ cấu phòng ban" | `components/hr/DeptStaff` |
| Kanban giai đoạn | `components/kanban/FlowBoard` |
| Lưu ở trình duyệt | `services/storageService.js`, `hooks/useLocalStorage.js` |

## Thêm mới

1. **Trang:** `pages/<Trang>/<Trang>.jsx` + `.css` → `<Route>` trong `App.jsx` → mục trong `data/navigation.js` **có `perm: '<khoá module>'`**
   (thiếu thì ai cũng vào được; trang không ở thanh bên thêm `EXTRA_PERMS`) → khoá module trong `PAGE_TABS` / `WORK_TABS` của
   `pages/QS/state/store.js` (danh mục quyền) → tab trong `data/pageTabs.js` (khoá tab trùng `backend/internal/modules/access/catalog.json`).
2. **CSS:** file cạnh component, lớp gốc `.xx-page`, mọi class có tiền tố riêng của trang (bảng tiền tố ở
   [naming-conventions.md](../code/naming-conventions.md)). Không CSS Modules, không scss, không `@import`.
3. **Component chung mới:** chỉ khi từ 2 nơi dùng; đặt ở `common/` (trong QS) hoặc `components/<nhóm>/`, và thêm dòng vào bảng trên.
4. **Tab QS mới:** khai đủ ở `TABS`, `FALLBACK_TABS`, `PANEL_LAYOUT` (`QS.jsx`), `PERM_TABS` (`state/store.js`), tab QS trong `data/pageTabs.js`, module `qs` trong
   `catalog.json`; panel luôn mount, ẩn bằng `display`, bọc `ErrorBoundary`, tự tải dữ liệu khi được mở.
