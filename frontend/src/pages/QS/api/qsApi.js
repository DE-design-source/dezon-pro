/* Một hàm cho mỗi tên RPC của bản gốc, giữ đúng thứ tự tham số (api('updateLine', id, f) -> qsApi.updateLine(id, f)),
   ánh xạ sang REST /api/v1 (backend/internal/server/rest.go:13-94, survey-api 2.1-2.11).
   Tham số cuối (tuỳ chọn) của mọi hàm là AbortSignal.
   Cờ approve/on luôn gửi tường minh: server hiểu "thiếu" khác nhau tuỳ endpoint (thiếu = true ở duyệt/yêu thích,
   = false ở các endpoint resolve). Khoá sản phẩm: truyền recordId nếu có (chuỗi toàn số = id dòng). */
import { request, requestForm, enc, readToken, readViewAs } from './http'
import { downloadPost } from './files'

/* ct (tuỳ chọn, luôn đứng sau signal): công ty xem riêng cho 1 request (x-view-company, chỉ super / Mod); bỏ trống = theo phiên */
const get = (path, query, signal, ct) => request('GET', path, { query, signal, viewAs: ct })
const post = (path, body, signal, ct) => request('POST', path, { body: body === undefined ? {} : body, signal, viewAs: ct })
const put = (path, body, signal, ct) => request('PUT', path, { body: body === undefined ? {} : body, signal, viewAs: ct })
const patch = (path, body, signal, ct) => request('PATCH', path, { body: body === undefined ? {} : body, signal, viewAs: ct })
const del = (path, signal, ct) => request('DELETE', path, { signal, viewAs: ct })
const yes = v => v !== false
const truthy = v => !!v
/* Lý do tuỳ chọn (chỉ bản Go, M15.2): chỉ gửi khoá lyDo khi có chữ */
const withLyDo = (body, lyDo) => (String(lyDo == null ? '' : lyDo).trim() ? { ...body, lyDo: String(lyDo).trim() } : body)

/* ---- Auth / phiên ---- */
export const login = (username, password, signal) => post('/auth/login', { username, password }, signal)
export const me = signal => get('/auth/me', null, signal)
export const logout = signal => post('/auth/logout', {}, signal)
export const changePassword = (oldPw, newPw, signal) => post('/auth/change-password', { oldPw, newPw }, signal)
/* Tự sửa hồ sơ (chỉ bản Go): fields = {hoTen?, email?} -> tài khoản sau khi sửa */
export const updateMe = (fields, signal) => patch('/auth/me', fields, signal)
export const setMyPref = (key, value, signal) => put('/auth/me/prefs/' + enc(key), { value: value === undefined ? null : value }, signal)
export const logClientError = (info, signal) => post('/client-errors', info || {}, signal)

/* ---- Thông báo ---- */
export const notifCount = signal => get('/notifications/unread-count', null, signal)
export const notifList = (n, signal) => get('/notifications', { limit: n }, signal)
export const notifRead = (id, signal) => post('/notifications/' + enc(id) + '/read', {}, signal)
export const notifReadAll = signal => post('/notifications/read-all', {}, signal)

/* ---- Dự án / dữ liệu dự án ---- */
/* stamp (tuỳ chọn): dấu bản đệm đang có; có tham số này thì gửi kèm v=3 -> kết quả có "stamp" ở cuối, khớp thì chỉ {unchanged, stamp};
   v=3: raw của sản phẩm bỏ ô trống, tên các cột đã bỏ ở "rawBlank" (state/bootCache.js rawBlank_) */
export const bootstrap = (maDA, signal, stamp) =>
  get('/bootstrap', stamp === undefined ? (maDA ? { maDA } : null) : { maDA: maDA || null, stamp: stamp || null, v: 3 }, signal)
export const getProjects = signal => get('/projects', null, signal)
export const createProject = (d, signal) => post('/projects', d || {}, signal)
/* Nhập hàng loạt dự án từ Excel (phiếu IT #61): máy chủ chỉ đọc file -> {headers, mapped, rows, skipped} */
export const projectExcelParse = (base64, ext, signal) => post('/projects/excel-parse', { base64, ext }, signal)
export const updateProject = (maDA, fields, signal) => patch('/projects/' + enc(maDA), fields || {}, signal)
export const deleteProject = (maDA, signal) => del('/projects/' + enc(maDA), signal)
export const duplicateProject = (maDA, opts, signal) => post('/projects/' + enc(maDA) + '/duplicate', opts || {}, signal)
export const getProjData = (maDA, signal) => get('/projects/' + enc(maDA) + '/data', null, signal)
/* Cài đặt công ty ('__cty', ~2 MB) để HIỂN THỊ lúc mở trang: các nơi gọi cùng lúc trong một phiên dùng chung một request.
   Đọc trước khi ghi hoặc nạp lại sau khi ghi phải dùng getProjData('__cty') để có bản mới nhất. */
let ctyLoad = null
export function getCtyData() {
  const k = readToken() + '|' + readViewAs()
  if (ctyLoad && ctyLoad.k === k) return ctyLoad.p
  const o = { k, p: getProjData('__cty').finally(() => { if (ctyLoad === o) ctyLoad = null }) }
  ctyLoad = o
  return o.p
}
/* an (tuỳ chọn): các nhóm số máy chủ đã che (_an) khi đọc giá trị này -> máy chủ giữ số đang lưu của các nhóm đó */
export const setProjData = (maDA, khoa, giaTri, signal, an) =>
  put('/projects/' + enc(maDA) + '/data/' + enc(khoa), { giaTri: giaTri === undefined ? null : giaTri, ...(an && an.length ? { an } : null) }, signal)
/* Yêu cầu sửa thông tin dự án (chỉ bản Go, migration 0037): người duyệt -> {applied, project}; người khác -> {pending, id} */
export const requestProjectEdit = (maDA, fields, lyDo, signal) =>
  post('/projects/' + enc(maDA) + '/edit-requests', withLyDo({ fields: fields || {} }, lyDo), signal)
/* -> {canApprove, items[{id, maDA, tenDA, requester, changes, oldValues, status, lyDo, at, resolver, resolvedAt, lyDoTuChoi}]} */
export const listProjectEditRequests = (maDA, status, signal) =>
  get('/project-edit-requests', { ...(maDA ? { maDA } : {}), ...(status ? { status } : {}) }, signal)
export const resolveProjectEditRequest = (id, approve, lyDo, signal) =>
  post('/project-edit-requests/' + enc(id) + '/resolve', withLyDo({ approve: truthy(approve) }, lyDo), signal)
/* Nhập toàn bộ dự án của dezon.vn (chỉ bản Go, admin/super): opts = {limit?, dryRun?} -> trạng thái job; GET đọc trạng thái hiện tại */
export const importDezonvn = (opts, signal) => post('/projects/import-dezonvn', opts || {}, signal)
export const getImportDezonvn = signal => get('/projects/import-dezonvn', null, signal)
/* Lấy logo thương hiệu / đơn vị thiết kế từ dezon.vn (chỉ bản Go, admin/super): target = 'suppliers' | 'designers'
   -> {target, total, matched, saved, skipped, failed, errors}; chỉ điền mục chưa có logo */
export const dezonvnLogos = (target, signal) => post('/projects/dezonvn-logos', { target }, signal)
/* Dòng gọn + dữ liệu công thức + ảnh bìa + nhà cung cấp của mọi dự án trong 1 lần gọi (chỉ bản Go):
   {projects: {maDA: {lines, data, anh, nAnh, ncc}}, shared}; dự án vắng mặt = không có gì */
export const getProjectStats = signal => get('/project-stats', null, signal)

/* ---- Dòng bóc tách ---- */
export const getLines = (maDA, signal) => get('/projects/' + enc(maDA) + '/lines', null, signal)
export const addLine = (maDA, product, soLuong, signal) => post('/projects/' + enc(maDA) + '/lines', { product: product || {}, soLuong }, signal)
export const addBlankLine = (maDA, opts, signal) => post('/projects/' + enc(maDA) + '/lines/blank', opts || {}, signal)
export const updateLine = (id, fields, signal) => patch('/lines/' + enc(id), fields || {}, signal)
export const deleteLine = (id, signal) => del('/lines/' + enc(id), signal)
export const saveLineAsProduct = (line, signal) => post('/lines/save-as-product', line || {}, signal)
/* Ghi danh SP vào dự án Dezon / dự án chung của công ty khác (N67, chỉ bản Go, tài khoản nhà cung cấp): 1 phiếu chờ Super Admin duyệt,
   duyệt xong máy chủ mới thêm dòng -> {request}; listEnrollRequests(status = pending | approved | rejected | all) -> {requests: [...]} */
export const requestEnroll = (maDA, product, soLuong, signal) => post('/projects/' + enc(maDA) + '/enroll-requests', { product: product || {}, soLuong }, signal)
export const listEnrollRequests = (status, signal, kind) => {
  const q = {}
  if (status) q.status = status
  if (kind) q.kind = kind   // sp | ncc | all (N68), bỏ trống = all
  return get('/enroll-requests', Object.keys(q).length ? q : null, signal)
}
/* NCC thêm nhà cung cấp vào dự án Dezon / dự án chung (N68): 1 phiếu chờ Super Admin duyệt -> {request} */
export const requestProjectSupplier = (maDA, ten, signal) =>
  post('/projects/' + enc(maDA) + '/supplier-requests', { ten: String(ten == null ? '' : ten).trim() }, signal)
/* Nhà cung cấp của chính công ty NCC (tên ncc của sản phẩm công ty + nhà cung cấp Dezon được chỉ định) -> {names: [...]} */
export const supplierRequestOptions = signal => get('/supplier-requests/options', null, signal)
export const resolveEnrollRequest = (id, approve, lyDo, signal) =>
  post('/enroll-requests/' + enc(id) + '/resolve', { approve: truthy(approve), lyDo: String(lyDo == null ? '' : lyDo).trim() }, signal)
/* Bảng màu sơn của hãng (chỉ bản Go): {colors: [{code, effect, name, hex, r, g, b, c, m, y, k}], brands: [tên hãng]} */
export const PAINT_COLORS_PATH = '/paint-colors'
export const paintColors = (brand, signal) => get(PAINT_COLORS_PATH, { brand }, signal)

/* ---- Gửi yêu cầu báo giá (N73, chỉ bản Go; bên gửi). Phía nhà cung cấp ở app riêng baogia/ ----
   Mỗi yêu cầu = 1 nhà cung cấp; các yêu cầu cùng lần gửi chung batchId. Giá chưa gửi / bị ẩn theo quyền = null (không phải 0).
   version lệch (người khác vừa đổi) hoặc trạng thái không đổi được -> 409 */
export const listQuoteRequests = signal => get('/quote-requests', null, signal)
export const listQuoteSuppliers = signal => get('/quote-requests/suppliers', null, signal)
export const listQuoteColumns = signal => get('/quote-requests/columns', null, signal)   // {columns: [{key, label, group}]}: cột gửi được, group '' = cơ bản; prices: [{key, label}]: loại giá được gửi kèm
export const sendQuoteRequests = (d, signal) => post('/quote-requests', d || {}, signal)   // {projectCode, groups: [{supplierId, lineIds, message?: lời nhắn riêng, có thì thay message chung}] (dạng cũ: lineIds + supplierIds, không gửi kèm groups), message, deadline, columns?: [khoá của listQuoteColumns, tối đa 40], thiếu = các cột bật sẵn, priceKind?: loại giá gửi kèm (prices), thiếu = không gửi giá}
export const getQuoteRequest = (id, signal) => get('/quote-requests/' + enc(id), null, signal)
export const unreadQuoteRequests = signal => get('/quote-requests/unread', null, signal)   // {ids}: yêu cầu có báo giá mới mình chưa mở xem
export const viewQuoteRequest = id => post('/quote-requests/' + enc(id) + '/view', {})
export const patchQuoteRequest = (id, d, signal) => patch('/quote-requests/' + enc(id), d || {}, signal)   // {version, status?, reason?, deadline?, message?}
export const deleteQuoteRequest = (id, version, signal) => del('/quote-requests/' + enc(id) + '?version=' + enc(version), signal)

/* ---- Sản phẩm ---- */
export const getProducts = signal => get('/products', null, signal)
// Danh sách chờ lưu của Nhập dữ liệu theo tài khoản (phiếu IT #60): {items, updatedAt} / ghi đè -> {count, updatedAt}
export const getImportDraft = signal => request('GET', '/import-drafts', { signal, noLog: true })
export const saveImportDraft = (items, signal) => request('PUT', '/import-drafts', { body: { items: items || [] }, signal, noLog: true })
export const getDbProduct = (key, signal) => get('/products/' + enc(key), null, signal)
export const updateDbProductTracked = (key, data, signal) => patch('/products/' + enc(key), data || {}, signal)
export const saveDbProduct = (data, signal) => post('/products', data || {}, signal)
export const deleteDbProduct = (key, signal) => del('/products/' + enc(key), signal)
export const getCombo = (key, signal) => get('/products/' + enc(key) + '/combo', null, signal)
export const setCombo = (key, items, signal) => put('/products/' + enc(key) + '/combo', { items: items || [] }, signal)
export const getBienThe = (key, signal) => get('/products/' + enc(key) + '/variants', null, signal)
export const setBienThe = (key, ids, signal) => put('/products/' + enc(key) + '/variants', { ids: ids || [] }, signal)
export const getProductHistory = (maSP, signal) => get('/products/' + enc(maSP) + '/history', null, signal)
// ct (tuỳ chọn): công ty xem riêng cho request này (x-view-company, chỉ super) - duyệt SP công ty khác ở Cài đặt > Yêu cầu
export const setSpDuyet = (keys, approve, signal, ct) =>
  request('POST', '/product-approvals', { body: { keys: keys || [], approve: yes(approve) }, signal, viewAs: ct })
export const setYeuThich = (keys, on, signal) => post('/product-favorites', { keys: keys || [], on: yes(on) }, signal)
export const spMyPerms = signal => get('/product-permissions', null, signal)
// Duyệt sản phẩm theo phân cấp (M14.6, chỉ bản Go): quyền của tài khoản đang đăng nhập {duyet, giaoDuyet};
// danh sách admin được giao duyệt [{id, duocDuyetSp}]; super bật / tắt quyền duyệt của 1 tài khoản admin
export const getSpApprovalRights = (signal, ct) => get('/product-approval-rights', null, signal, ct)
export const listProductApprovers = (signal, ct) => get('/users/product-approvers', null, signal, ct)
export const setProductApproval = (id, on, signal, ct) => put('/users/' + enc(id) + '/product-approval', { on: truthy(on) }, signal, ct)
/* Duyệt SP / NCC của công ty không phải công ty chính lên kho Dezon (chỉ bản Go): danh sách {items, duyet} theo công ty
   (ct = x-view-company của super); từ chối SP cần lý do; NCC chỉ super duyệt / từ chối */
export const listProductReviews = (signal, ct) => request('GET', '/product-reviews', { signal, viewAs: ct })
export const rejectProductReviews = (ids, note, ct, signal) =>
  request('POST', '/product-reviews/reject', { body: { ids: (ids || []).map(String), note: String(note == null ? '' : note).trim() }, signal, viewAs: ct })
export const listSupplierReviews = (signal, ct) => request('GET', '/supplier-reviews', { signal, viewAs: ct })
export const resolveSupplierReview = (ten, approve, note, ct, signal) =>
  request('POST', '/supplier-reviews/resolve', { body: { ten: String(ten || ''), approve: truthy(approve), note: String(note == null ? '' : note).trim() }, signal, viewAs: ct })
/* Duyệt dự án của công ty (không phải công ty chính) lên Danh sách dự án chung (N63, chỉ bản Go): công ty gửi / rút yêu cầu hoặc gỡ dự án
   khỏi danh sách; {items, duyet} theo công ty (ct = x-view-company của super); chỉ super duyệt / từ chối / gỡ */
export const requestListProject = (maDA, signal) => request('POST', '/projects/' + enc(maDA) + '/list-request', { body: {}, signal })
// trangThai = trạng thái đang hiện trên màn hình; máy chủ đã đổi (vd vừa được duyệt) thì trả 409, không gỡ nhầm
export const cancelListProject = (maDA, trangThai, signal) => request('DELETE', '/projects/' + enc(maDA) + '/list-request?trangThai=' + enc(trangThai || ''), { signal })
export const listProjectReviews = (signal, ct) => request('GET', '/project-reviews', { signal, viewAs: ct })
export const resolveProjectReview = (maDA, approve, note, ct, signal) =>
  request('POST', '/project-reviews/resolve', { body: { maDA: String(maDA || ''), approve: truthy(approve), note: String(note == null ? '' : note).trim() }, signal, viewAs: ct })
export const requestDeleteProducts = (items, lyDo, signal) => post('/product-delete-requests', withLyDo({ items: items || [] }, lyDo), signal)
export const uploadImage = (base64, fileName, signal) => post('/uploads/images', { base64, fileName }, signal)
export const uploadFile = (base64, fileName, signal) => post('/uploads/files-base64', { base64, fileName }, signal)
export const importParse = (base64, ext, nganh, signal) => post('/product-imports/parse', { base64, ext, nganh }, signal)
export const importCommit = (products, signal) => post('/product-imports/commit', { products: products || [] }, signal)
/* Route chỉ bản Go (M10.1): bản sao riêng của SP kho chung Dezon (key = recordId) -> {ok, id, ma, ten} */
export const privateCopyProduct = (key, signal) => post('/products/' + enc(key) + '/private-copy', {}, signal)

/* ---- Công tác (phần thô) ---- */
export const ctList = signal => get('/work-items', null, signal)
export const ctSave = (data, signal) => post('/work-items', data, signal)
export const ctUpdate = (id, p, signal) => patch('/work-items/' + enc(id), p || {}, signal)
export const ctHistory = (id, signal) => get('/work-items/' + enc(id) + '/history', null, signal)
export const ctFav = (ids, on, signal) => post('/work-items/favorites', { ids, on: yes(on) }, signal)
export const ctDuyet = (ids, approve, signal) => post('/work-items/approval', { ids, approve: yes(approve) }, signal)
export const ctDelete = (ids, signal) => post('/work-items/delete', { ids }, signal)
/* Route chỉ bản Go: tải Excel thư viện công tác, đủ cột như bảng Phần thô (cột giá theo quyền, máy chủ cắt), nhập lại được.
   rows: {id} = công tác CSDL (máy chủ đọc lại), object không id = công tác dựng sẵn. Trả {rowCount} */
export const ctExportXlsx = (rows, signal) => downloadPost('/api/v1/work-items/export', { rows }, 'cong-tac-xay-dung.xlsx', signal)

/* ---- Báo giá / tờ bìa ---- */
export const getCoverOrInit = (maDA, signal) => get('/projects/' + enc(maDA) + '/cover', null, signal)
export const buildCoverFromTemplate = (maDA, signal) => get('/projects/' + enc(maDA) + '/cover/template', null, signal)
export const saveCover = (maDA, rows, signal) => put('/projects/' + enc(maDA) + '/cover', { rows: rows || [] }, signal)
/* Trả {name, mimeType, base64} trong envelope (không phải tải file nhị phân) */
export const exportBaoGia = (maDA, cols, format, nodes, phanTho, anMuc, tong, org, signal) =>
  post('/projects/' + enc(maDA) + '/quotation/export', { cols, format, nodes, phanTho, anMuc, tong, org }, signal)

/* ---- Mua hàng / đề xuất ---- */
export const sendPurchaseRequest = (order, signal) => post('/purchase-orders', order || {}, signal)
export const getPurchaseOrders = (maDA, signal) => get('/projects/' + enc(maDA) + '/purchase-orders', null, signal)
export const setPurchaseStatus = (code, status, signal) => patch('/purchase-orders/' + enc(code) + '/status', { status }, signal)
export const sendDeXuat = (dx, signal) => post('/proposals', dx || {}, signal)
export const getDeXuatList = (maDA, signal) => get('/projects/' + enc(maDA) + '/proposals', null, signal)
export const getDeXuat = (ma, signal) => get('/proposals/' + enc(ma), null, signal)
/* Route chỉ bản Go (M13.1): phiếu của chính mình; admin / super: mọi phiếu của công ty */
export const getMyDeXuat = (code, signal) => get('/my-proposals/' + enc(code), null, signal)
export const listDeXuat = (loai, signal, ct) => request('GET', '/proposals', { query: loai ? { loai } : null, signal, viewAs: ct })
export const resolveDeXuat = (ma, approve, signal, ct) => request('POST', '/proposals/' + enc(ma) + '/resolve', { body: { approve: truthy(approve) }, signal, viewAs: ct })

/* ---- Admin ---- */
export const adminListUsers = (signal, ct) => get('/users', null, signal, ct)
export const adminCreateUser = (data, signal, ct) => post('/users', data || {}, signal, ct)
export const adminUpdateUser = (id, fields, signal, ct) => patch('/users/' + enc(id), fields || {}, signal, ct)
export const adminSetPassword = (id, newPassword, signal, ct) => put('/users/' + enc(id) + '/password', { newPassword }, signal, ct)
export const adminSetActive = (id, active, signal, ct) => put('/users/' + enc(id) + '/active', { active: truthy(active) }, signal, ct)
export const adminDeleteUser = (id, signal, ct) => del('/users/' + enc(id), signal, ct)
export const getAuditLog = (n, signal, ct) => request('GET', '/audit-log', { query: { limit: n }, signal, viewAs: ct })
export const listDeleteRequests = (signal, ct) => request('GET', '/product-delete-requests', { signal, viewAs: ct })
export const resolveDeleteRequest = (id, approve, lyDo, signal, ct) =>
  request('POST', '/product-delete-requests/' + enc(id) + '/resolve', { body: withLyDo({ approve: truthy(approve) }, approve ? '' : lyDo), signal, viewAs: ct })
export const listPurchaseRequests = (signal, ct) => request('GET', '/purchase-orders', { signal, viewAs: ct })
export const getPurchaseOrder = (code, signal) => get('/purchase-orders/' + enc(code), null, signal)
export const resolvePurchaseRequest = (code, approve, signal, ct) => request('POST', '/purchase-orders/' + enc(code) + '/resolve', { body: { approve: truthy(approve) }, signal, viewAs: ct })

/* ---- Công ty (super) ---- */
export const listCongTy = signal => get('/companies', null, signal)
export const createCongTy = (d, signal) => post('/companies', d || {}, signal)
export const updateCongTy = (id, d, signal) => patch('/companies/' + enc(id), d || {}, signal)
export const deleteCongTy = (id, signal) => del('/companies/' + enc(id), signal)
// Duyệt / từ chối công ty tự đăng ký (super; chỉ khi đang chờ duyệt), trả object công ty
export const approveCongTy = (id, signal) => post('/companies/' + enc(id) + '/approve', {}, signal)
export const rejectCongTy = (id, signal) => post('/companies/' + enc(id) + '/reject', {}, signal)
export const listCongTyUsers = (id, signal) => get('/companies/' + enc(id) + '/users', null, signal)
export const createCongTyUser = (id, d, signal) => post('/companies/' + enc(id) + '/users', d || {}, signal)
/* Tài khoản nhà cung cấp (chỉ super): mỗi nhà cung cấp là một công ty loại 'ncc' có kho sản phẩm riêng, bắt đầu trống.
   list -> {suppliers: [{id, ten, ma, active, trangThaiDk, dungSpDezon, soSp, choDuyet, taiKhoan: [{id, username, hoTen, role, active,
     nhaCungCap: [nhà cung cấp trong kho Dezon chỉ định cho tài khoản đó], soChiDinh: số sản phẩm của họ ở kho đó, thuongHieuNcc}],
     nhaCungCap, soChiDinh, thuongHieuNcc}]} (các khoá ở cấp công ty = hợp mọi tài khoản; soSp chỉ đếm sản phẩm của chính công ty);
   create d = {ten, ma, username, hoTen, email, sdt, password, nhaCungCap?, thuongHieuNcc?} -> {company, user: {id, username, hoTen},
     nhaCungCap, soChiDinh, thuongHieuNcc}, nhaCungCap chỉ định cho đúng tài khoản vừa tạo;
   supplier-options -> {suppliers: [{ten, soSp, thuongHieu: [tên], thuongHieuSp: [{ten, soSp}]}]}; setSupplierAssign thay cả danh sách
     của MỘT tài khoản -> {nhaCungCap, soChiDinh, congTy: {nhaCungCap, soChiDinh, dungSpDezon, thuongHieuNcc}, thuongHieuNcc}.
   thuongHieuNcc (N65) = {"<nhà cung cấp>": ["<thương hiệu>"]}: chỉ nhà cung cấp có giới hạn, thiếu khoá = mọi thương hiệu (cả thương hiệu
     mới về sau); soChiDinh đếm theo giới hạn. Máy chủ cũ thiếu thuongHieuSp / thuongHieuNcc. Hàm thuần: lib/supplierAssign.js.
   Chỉ định = cho tài khoản đó thấy ngay sản phẩm ở kho Dezon (chỉ xem), không sao chép */
export const listSupplierAccounts = signal => get('/supplier-accounts', null, signal)
export const createSupplierAccount = (d, signal) => post('/supplier-accounts', d || {}, signal)
export const getSupplierOptions = signal => get('/supplier-accounts/supplier-options', null, signal)
export const setSupplierAssign = (congTyId, userId, nhaCungCap, thuongHieuNcc, signal) => put('/supplier-accounts/' + enc(congTyId) + '/accounts/' + enc(userId) + '/suppliers',
  { nhaCungCap: nhaCungCap || [], thuongHieuNcc: thuongHieuNcc || {} }, signal)
/* Bảng vai trò x công ty (tab Công ty, chỉ super): tài khoản chưa thuộc công ty, tạo tài khoản vào một ô, kéo thả đổi công ty / vai trò.
   congTyId null = chưa thuộc công ty; roleId = vai trò tự tạo (máy chủ đặt role theo cấp của vai trò) hoặc null */
export const listUnassignedUsers = signal => get('/users/unassigned', null, signal)
export const createPlacedUser = (d, signal) => post('/users/placed', d || {}, signal)
export const placeUser = (id, d, signal) => put('/users/' + enc(id) + '/placement',
  { congTyId: (d && d.congTyId) || null, role: d && d.role, roleId: (d && d.roleId) || null }, signal)

/* Cấp hệ thống "Quản trị Dezon Pro" (chỉ super): {admins: [quản trị hệ thống], mods: [Mod + roleId, allCompanies, companyIds]}.
   Mod d = {username, password (khi tạo), hoTen, email, roleId, allCompanies, companyIds} */
export const listPlatformUsers = signal => get('/users/platform', null, signal)
export const createMod = (d, signal) => post('/users/platform', d || {}, signal)
export const updateMod = (id, d, signal) => put('/users/' + enc(id) + '/platform', d || {}, signal)
/* Nhóm quyền phòng ban (vai trò tự tạo cấp Nhân viên do Dezon Pro đặt): quản trị công ty đọc tên [{id, name, allowed, companyTypes}]
   (máy chủ chỉ trả nhóm áp cho loại công ty của người xem) và xếp nhân viên vào; roleId null = bỏ nhóm quyền */
export const listStaffRoles = (signal, ct) => get('/access/staff-roles', null, signal, ct)
export const setDepartmentRole = (id, roleId, signal, ct) => put('/users/' + enc(id) + '/department-role', { roleId: roleId || null }, signal, ct)

/* ---- Phân quyền 3 cấp (N21, chỉ bản Go; services/accessService.js) ----
   grants = {"<module>": {"<tab>" | "*": ["view","create","edit","delete","approve","export"]}}; null = bỏ phân quyền riêng (về cách cũ) */
export const getAccessCatalog = signal => get('/access/catalog', null, signal)
export const getMyAccess = (signal, ct) => get('/access/me', null, signal, ct)
export const getCompanyAccess = (id, signal, ct) => get('/companies/' + enc(id) + '/access', null, signal, ct)
export const setCompanyAccess = (id, grants, signal) => put('/companies/' + enc(id) + '/access', { grants: grants == null ? null : grants }, signal)
/* Phân hệ (module của catalog) mỗi công ty được dùng theo trần hiệu lực (chỉ super): {modules: [{key, label}],
   companies: [{id, modules: [khoá], custom}]}; custom = false khi công ty chưa đặt trần riêng (theo gói tinhNang) */
export const getCompanyModules = signal => get('/access/company-modules', null, signal)
/* Chia sẻ dữ liệu Dezon cho công ty id (chỉ super, chỉ xem). GET trả {share: {projects: "none" | "all" | "selected", projectCodes,
   parts: {gia, von, khach, boc, anh, taiLieu}, brandDefault: "hidden" | "view" | "price", brandLevels: {"<thương hiệu>": mức}, spNoi: {sanpham, boc}} | null,
   options: {projects: [{maDA, ten}], brands: [...]}, isMain}. PUT nhận cùng dạng share (khoá không gửi = giữ), trả thẳng share */
export const getDezonShare = (id, signal) => get('/companies/' + enc(id) + '/dezon-share', null, signal)
export const setDezonShare = (id, body, signal) => put('/companies/' + enc(id) + '/dezon-share', body || {}, signal)
export const getDezonShareOptions = signal => get('/dezon-share/options', null, signal)
/* Sản phẩm Dezon của công ty phiên theo nơi (mọi tài khoản đăng nhập): {spNoi: {sanpham, boc}, brandNoi: {sanpham: {default, levels},
   boc: {...}}, ownNcc: [tên], ownNccBrands: {"<tên>": [thương hiệu]}} - brandNoi là mức hiệu lực (đã tính nơi tắt, mức chung, trần); ownNcc = nhà cung cấp được chỉ định cho
   chính tài khoản đang gọi (N62; đang xem như công ty: hợp mọi tài khoản): sản phẩm của họ luôn hiện, có giá. ownNccBrands (N65) = giới hạn
   thương hiệu, chỉ nhà cung cấp có giới hạn (thiếu khoá = mọi thương hiệu). Máy chủ cũ thiếu brandNoi / ownNcc / ownNccBrands. Đọc: lib/dezonPlace.js */
export const getMyDezonShare = signal => get('/dezon-share/mine', null, signal)
export const getUserAccess = (id, signal, ct) => get('/users/' + enc(id) + '/access', null, signal, ct)
export const setUserAccess = (id, grants, signal, ct) => put('/users/' + enc(id) + '/access', { grants: grants == null ? null : grants }, signal, ct)
/* Quyền theo người tạo: rules = [{ownerId, denied: {"qs": {"sanpham": {"<mục>": ["view" | "edit"]}}}}]; PUT thay toàn bộ, [] = xoá hết.
   Trả {rules: [{ownerId, ownerName, fullName, denied}], items: [{module, tab, key}]} */
export const getUserOwnerAccess = (id, signal, ct) => get('/users/' + enc(id) + '/owner-access', null, signal, ct)
export const setUserOwnerAccess = (id, rules, signal, ct) => put('/users/' + enc(id) + '/owner-access', { rules: rules || [] }, signal, ct)
/* Mức xem theo thương hiệu: {defaultLevel: "hidden" | "view" | "price", brands: [{name, level}] (thương hiệu đặt riêng, "" = Chưa ghi thương hiệu),
   options: [thương hiệu đang có trên sản phẩm, "" đứng đầu]}. PUT thay toàn bộ, trả như GET */
export const getUserBrandAccess = (id, signal, ct) => get('/users/' + enc(id) + '/brand-access', null, signal, ct)
export const setUserBrandAccess = (id, v, signal, ct) => put('/users/' + enc(id) + '/brand-access',
  { defaultLevel: (v && v.defaultLevel) || 'view', brands: (v && v.brands) || [] }, signal, ct)
/* Phạm vi Danh sách sản phẩm của nhân viên (N60): {mode: "all" | "own" | "none", dezon: true | false}.
   own = chỉ sản phẩm tài khoản tự nhập; dezon = thấy Kho SP Dezon. PUT trả như GET; "all" + dezon true = bỏ giới hạn */
export const getUserProductScope = (id, signal, ct) => get('/users/' + enc(id) + '/product-scope', null, signal, ct)
export const setUserProductScope = (id, v, signal, ct) => put('/users/' + enc(id) + '/product-scope',
  { mode: (v && v.mode) || 'all', dezon: !(v && v.dezon === false) }, signal, ct)
/* Vai trò tự tạo (chỉ super): {roles: [{id, name, baseRole, grants, sortOrder, userIds, companyTypes}]}.
   companyTypes = khoá loại công ty dùng được vai trò ([] = mọi loại, kể cả chưa phân loại); POST / PATCH nhận companyTypes
   (PATCH chỉ đổi khi có gửi), gắn tài khoản của công ty khác loại thì máy chủ từ chối (400).
   baseRole cố định sau khi tạo; quyền thực của tài khoản theo vai trò = trần công ty ∩ grants của vai trò */
export const listRoles = signal => get('/access/roles', null, signal)
export const createRole = (d, signal) => post('/access/roles', d || {}, signal)
export const updateRole = (id, d, signal) => patch('/access/roles/' + enc(id), d || {}, signal)
export const deleteRole = (id, signal) => del('/access/roles/' + enc(id), signal)

/* ---- Báo cáo (super) ---- */
export const baoCaoNhapSP = (opts, signal) => post('/reports/new-products', opts || {}, signal)

/* ---- Thẻ Lark: toàn bộ mục của 1 phần (nút "Xem tất cả"), from / to = giây unix ---- */
export function larkReportItems(key, from, to, signal) {
  return get('/lark-reports/items', { key, from, to }, signal)
}
/* Nội dung cập nhật của 1 dự án ({da}) hoặc 1 sản phẩm ({spid}) trong khoảng from / to (giây unix) của link thẻ Lark */
export function getLarkChanges(q, signal) {
  const x = q || {}
  return get('/lark-reports/changes', { da: x.da, spid: x.spid, from: x.from, to: x.to }, signal)
}

/* ---- Trợ lý Dezbot (N54, chỉ đọc): body {projectCode, tab, messages: [{role: 'user' | 'ai', text}]} -> {reply, engine, model, projectCode, tools, remaining};
   status -> {aiEnabled, model, maxMessages, maxText, dailyLimit, remaining} ---- */
export const askDezbot = (body, signal) => post('/assistant/qs/chat', body, signal)
export const getDezbotStatus = signal => get('/assistant/qs/status', undefined, signal)
export function spellcheckDezbotExcel(file, note, tab, signal) {
  const fd = new FormData()
  fd.append('file', file)
  if (note) fd.append('note', note)
  if (tab) fd.append('tab', tab)
  return requestForm('/assistant/qs/spellcheck', fd, { signal })
}
/* File Excel / CSV bất kỳ -> bảng nhập sản phẩm mới của Dezbot {productForm: {nganh, rows: [{nguon, raw}], canhBao}}; máy chủ không lưu gì */
export function readProductExcel(file, note, tab, signal) {
  const fd = new FormData()
  fd.append('file', file)
  if (note) fd.append('note', note)
  if (tab) fd.append('tab', tab)
  return requestForm('/assistant/qs/product-import', fd, { signal })
}
