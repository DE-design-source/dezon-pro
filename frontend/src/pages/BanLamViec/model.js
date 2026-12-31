/* Hàm thuần của Bàn làm việc (không React, không gọi mạng) — dùng cho UI, kiểm contract và test fixture. */

export const TABS = [
  { id: 'overview', label: 'Tổng quan' },
  { id: 'tasks', label: 'Công việc' },
  { id: 'requests', label: 'Yêu cầu' },
]
export const TAB_IDS = TABS.map(t => t.id)

export const DEFAULT_WIDGETS = ['missions', 'hrAttendance', 'tasks', 'leave', 'todos', 'otherStats', 'hrRequests', 'approvals', 'notifications']
export const WIDGET_IDS = DEFAULT_WIDGETS
export const OVERVIEW_PREVIEW_LIMIT = 4

export const WIDGETS = {
  missions: { label: 'Nhiệm vụ của tôi', icon: 'target', sources: [] },
  leave: { label: 'Ngày phép', icon: 'sun', sources: [] },
  otherStats: { label: 'Thông số khác', icon: 'grid', sources: [] },
  tasks: { label: 'Công việc cần làm', icon: 'list', sources: ['sales', 'delivery', 'marketing', 'it'] },
  todos: { label: 'Việc cá nhân', icon: 'checkCircle', sources: ['todos'] },
  approvals: { label: 'Chờ xử lý', icon: 'shield', sources: ['hrApprovals', 'marketingReview', 'purchasing', 'qs'] },
  hrRequests: { label: 'Đơn HR của tôi', icon: 'fileText', sources: ['hrRequests'] },
  hrAttendance: { label: 'Chấm công tuần này', icon: 'clock', sources: ['hrAttendance'] },
  notifications: { label: 'Thông báo', icon: 'bell', sources: ['notifications'] },
}

export const SOURCE_KEYS = [
  'sales', 'delivery', 'marketing', 'it', 'todos',
  'hrRequests', 'hrAttendance', 'hrApprovals',
  'marketingReview', 'purchasing', 'qs', 'notifications',
]
export const SOURCE_LABELS = {
  sales: 'Kinh doanh',
  delivery: 'Tiến độ / Công việc',
  marketing: 'Marketing',
  it: 'IT',
  todos: 'Việc cá nhân',
  hrRequests: 'Đơn HR của tôi',
  hrAttendance: 'Chấm công',
  hrApprovals: 'Duyệt đơn HR',
  marketingReview: 'Duyệt Marketing',
  purchasing: 'Mua hàng',
  qs: 'QS / Dezon',
  notifications: 'Thông báo',
}
export const WIDGET_SOURCE_LIMIT = 9

/* shortcut: Sales quick-write chưa có hợp đồng CAS/version ở API nguồn; chỉ bật đồng thời BE+FE khi có version guard. */
export const SALES_QUICK_WRITE_ENABLED = false

/* Capability additive workbenchPrefs của overview; thiếu field = chưa hỗ trợ lưu tùy chọn. */
export function prefsSupported(caps) { return !!(caps && caps.workbenchPrefs === true) }

export const PRIORITY_LABELS = { high: 'Cao', med: 'Trung bình', low: 'Thấp' }
export const TODO_STATUS = [
  { id: 'open', label: 'Đang mở' },
  { id: 'done', label: 'Đã xong' },
  { id: 'all', label: 'Tất cả' },
]
export const HR_TYPES = [
  { id: 'leave', label: 'Nghỉ phép' },
  { id: 'late', label: 'Đi muộn / về sớm' },
  { id: 'ot', label: 'Tăng ca' },
]
export const LEAVE_KINDS = [
  { id: 'annual', label: 'Nghỉ phép năm' },
  { id: 'sick', label: 'Nghỉ ốm' },
  { id: 'unpaid', label: 'Nghỉ không lương' },
  { id: 'other', label: 'Nghỉ việc riêng' },
]
export const HR_STATUS_LABELS = { pending: 'Đang chờ xử lý', approved: 'Đã duyệt', rejected: 'Đã từ chối', unknown: 'Chưa rõ trạng thái' }
export const HR_STEP_LABELS = { done: 'Đã duyệt', active: 'Đang xử lý', waiting: 'Chưa tới lượt', rejected: 'Đã từ chối' }
export const HR_STEP_ICON = { done: 'check', active: 'clock', waiting: 'clock', rejected: 'x' }
export const HR_PROGRESS_FALLBACK = 'Chưa có chi tiết các bước'
export const HR_REQUEST_VIEWS = [
  { id: 'mine', label: 'Đơn của tôi' },
  { id: 'catalog', label: 'Tạo yêu cầu' },
  { id: 'inbox', label: 'Trong phạm vi xử lý' },
]
export const HR_REQUEST_VIEW_IDS = HR_REQUEST_VIEWS.map(x => x.id)
export const HR_REQUEST_STATUSES = [
  { id: 'all', label: 'Tất cả' },
  { id: 'pending', label: 'Chờ duyệt' },
  { id: 'approved', label: 'Đã duyệt' },
  { id: 'rejected', label: 'Từ chối' },
]
export const HR_REQUEST_STATUS_IDS = HR_REQUEST_STATUSES.map(x => x.id)
export const HR_REQUEST_SOURCE = 'hr'
export const HR_REQUEST_INT64_MAX = '9223372036854775807'
export const RESPONSE_LABELS = { yes: 'Tham gia', no: 'Từ chối', maybe: 'Có thể', pending: 'Chưa trả lời' }
export const APPROVAL_KIND_LABELS = {
  hrRequest: 'Đơn HR',
  marketingTask: 'Việc Marketing',
  purchaseOrder: 'Đơn mua hàng',
  purchaseProposal: 'Đề xuất mua hàng',
  projectEdit: 'Sửa thông tin dự án',
  projectReview: 'Duyệt dự án',
  supplierReview: 'Duyệt nhà cung cấp',
  productReview: 'Duyệt sản phẩm',
  productDelete: 'Xóa sản phẩm',
  projectEnroll: 'Ghi danh sản phẩm',
}
export const TASK_SOURCE_LABELS = { sales: 'Kinh doanh', delivery: 'Tiến độ', marketing: 'Marketing', it: 'IT' }
export const ATTENDANCE_DOW = ['T2', 'T3', 'T4', 'T5', 'T6', 'T7', 'CN']

/* Danh mục yêu cầu: 10 mẫu prototype HEAD + đề nghị thôi việc. Chỉ mô tả trạng thái thực tế, không mở form giả. */
export const REQUEST_CATALOG_GROUPS = [
  { key: 'nghi', label: 'Nghỉ phép & chấm công', types: ['leave', 'late', 'ot', 'attendance_explain', 'business_trip'] },
  { key: 'taichinh', label: 'Tài chính', types: ['advance', 'reimbursement', 'payment_request'] },
  { key: 'hanhchinh', label: 'Hành chính & tài sản', types: ['purchase_request', 'equipment_request'] },
]
export const REQUEST_CATALOG = {
  leave: {
    title: 'Xin nghỉ phép', desc: 'Nghỉ phép năm, nghỉ ốm, nghỉ không lương, nghỉ việc riêng', icon: 'calendar', tone: 'attendance',
    source: 'HR (loại đơn cơ bản)', hrCreate: true,
    note: 'Mẫu tạo đơn: loại nghỉ, từ ngày, đến ngày.',
  },
  late: {
    title: 'Đi muộn / về sớm', desc: 'Báo trước khi đến muộn hoặc về sớm', icon: 'logIn', tone: 'attendance',
    source: 'HR (loại đơn cơ bản)', hrCreate: true,
    note: 'Mẫu tạo đơn: đi muộn / về sớm, ngày, giờ dự kiến.',
  },
  ot: {
    title: 'Đăng ký tăng ca', desc: 'Làm thêm giờ ngoài ca, cuối tuần, ngày lễ', icon: 'moon', tone: 'qs',
    source: 'HR (loại đơn cơ bản)', hrCreate: true,
    note: 'Mẫu tạo đơn: ngày, từ giờ, đến giờ, dự án / công việc.',
  },
  attendance_explain: {
    title: 'Giải trình chấm công', desc: 'Quên chấm công, máy chấm lỗi, làm ngoài công trường', icon: 'fingerprint', tone: 'attendance',
    source: 'HR (chưa có loại này)',
    note: 'Chưa có biểu mẫu gửi; HR chưa có loại này.',
  },
  business_trip: {
    title: 'Đi công tác', desc: 'Công tác công trường, khảo sát, làm việc với đối tác', icon: 'plane', tone: 'primary',
    source: 'Chưa có nguồn tiếp nhận trong bản hiện tại',
    note: 'Chưa có biểu mẫu gửi trong Bàn làm việc.',
  },
  advance: {
    title: 'Tạm ứng', desc: 'Đề nghị tạm ứng lương / công tác phí', icon: 'wallet', tone: 'finance',
    source: 'Chưa có nguồn tài chính cá nhân trong bản hiện tại',
    note: 'Tài chính chỉ có dữ liệu tổng hợp; chưa có biểu mẫu gửi.',
  },
  reimbursement: {
    title: 'Hoàn ứng', desc: 'Quyết toán khoản đã tạm ứng trước đó', icon: 'rotate', tone: 'finance',
    source: 'Chưa có nguồn tài chính cá nhân trong bản hiện tại',
    note: 'Chưa có biểu mẫu gửi trong Bàn làm việc.',
  },
  payment_request: {
    title: 'Đề nghị thanh toán', desc: 'Thanh toán cho nhà cung cấp, thầu phụ, chi phí phát sinh', icon: 'receipt', tone: 'finance',
    source: 'Chưa có nguồn tài chính cá nhân trong bản hiện tại',
    note: 'Chưa có biểu mẫu gửi trong Bàn làm việc.',
  },
  purchase_request: {
    title: 'Đề xuất mua sắm', desc: 'Mua vật tư, dụng cụ, văn phòng phẩm', icon: 'cart', tone: 'qs',
    source: 'QS/Mua hàng (đơn theo dự án, không phải biểu mẫu này)',
    note: 'Mua hàng chỉ có đơn theo dự án; chưa có biểu mẫu gửi.',
  },
  equipment_request: {
    title: 'Cấp phát thiết bị', desc: 'Laptop, điện thoại, đồ bảo hộ, dụng cụ thi công', icon: 'laptop', tone: 'primary',
    source: 'Chưa có luồng yêu cầu trong bản hiện tại',
    note: 'Chưa có biểu mẫu gửi trong Bàn làm việc.',
  },
  resignation: {
    title: 'Đề nghị thôi việc', desc: 'Đề nghị nghỉ việc và bàn giao (bổ sung ngoài 10 mẫu prototype)', icon: 'logIn', tone: 'finance',
    source: 'HR (hồ sơ nhân sự, chưa có luồng đề nghị)',
    note: 'HR cập nhật trên hồ sơ nhân sự; chưa có biểu mẫu gửi.',
  },
}

/* ---------- 2026-12-30: Trung tâm yêu cầu liên phòng (spec 12) ---------- */
export const REQUEST_CENTER_SOURCE = 'requests'
export const REQUEST_CENTER_TYPES = [
  'attendance_explain', 'business_trip', 'advance', 'reimbursement', 'payment_request',
  'purchase_request', 'equipment_request', 'resignation',
]
export const REQUEST_CONFIG_VIEW = { id: 'config', label: 'Cấu hình duyệt' }
export const REQUEST_CENTER_STATUS_LABELS = {
  pending: 'Đang chờ xử lý', approved: 'Đã duyệt đề nghị', rejected: 'Đã từ chối', cancelled: 'Đã hủy', unknown: 'Chưa rõ trạng thái',
}
export const REQUEST_CENTER_STEP_LABELS = {
  waiting: 'Chưa tới lượt', active: 'Đang xử lý', done: 'Đã duyệt', rejected: 'Đã từ chối', skipped: 'Không tới lượt',
}
export const REQUEST_CENTER_STEP_ICON = { done: 'check', active: 'clock', waiting: 'clock', rejected: 'x', skipped: 'minus' }
export const REQUEST_CENTER_AMOUNT_MAX_DIGITS = 18

export function canConfigureRequestPolicies(me) {
  return !!me && (me.role === 'admin' || me.role === 'super')
}
export function requestViewIds(canConfigure = false) {
  return canConfigure ? [...HR_REQUEST_VIEW_IDS, REQUEST_CONFIG_VIEW.id] : HR_REQUEST_VIEW_IDS.slice()
}
export function validateCenterRequestId(raw) {
  // Cùng quy ước ID bigint dương dạng chuỗi của Workbench; không ép Number.
  return validateHrRequestId(raw)
}
export function requestCenterTypeLabel(type) {
  return (REQUEST_CATALOG[type] && REQUEST_CATALOG[type].title) || type || 'Yêu cầu'
}

const FIELD_MAX_TEXT = 300
const FIELD_MAX_LINE = 200
const FIELD_MAX_NOTE = 2000

/* Schema 8 loại mới: lấy tên field/nhãn từ REQUEST_FORM_PREVIEW (spec 12) + luật kiểm tra tối thiểu. */
export const REQUEST_CENTER_SCHEMAS = {
  attendance_explain: {
    type: 'attendance_explain', title: 'Giải trình chấm công', notice: 'Duyệt phiếu chỉ ghi nhận đề nghị giải trình; chưa tự sửa dữ liệu chấm công.',
    fields: [
      { key: 'from', label: 'Ngày cần giải trình', type: 'date', required: true },
      { key: 'start', label: 'Giờ vào thực tế', type: 'time', required: false },
      { key: 'end', label: 'Giờ ra thực tế', type: 'time', required: false },
    ],
    reasonLabel: 'Nội dung giải trình', reasonPlaceholder: 'Nhập nội dung giải trình', reasonRequired: true,
  },
  business_trip: {
    type: 'business_trip', title: 'Đi công tác', notice: 'Duyệt phiếu chỉ ghi nhận đề nghị chuyến công tác; chưa tự chi tạm ứng hay quyết toán chi phí.',
    fields: [
      { key: 'place', label: 'Địa điểm công tác', type: 'text', required: true, max: FIELD_MAX_TEXT, placeholder: 'VD: Công trường Lô B12 — Bình Chánh' },
      { key: 'from', label: 'Từ ngày', type: 'date', required: true },
      { key: 'to', label: 'Đến ngày', type: 'date', required: true },
      { key: 'amount', label: 'Dự trù chi phí (đ)', type: 'amount', required: false },
    ],
    reasonLabel: 'Mục đích công tác', reasonPlaceholder: 'Nhập mục đích công tác', reasonRequired: true,
  },
  advance: {
    type: 'advance', title: 'Tạm ứng', notice: 'Duyệt phiếu chỉ ghi nhận đề nghị tạm ứng; chưa thực hiện chi tiền hay ghi sổ kế toán.',
    fields: [
      { key: 'from', label: 'Ngày cần nhận', type: 'date', required: true },
      { key: 'amount', label: 'Số tiền đề nghị tạm ứng (đ)', type: 'amount', required: true },
    ],
    reasonLabel: 'Lý do tạm ứng', reasonPlaceholder: 'Nhập lý do tạm ứng', reasonRequired: true,
  },
  reimbursement: {
    type: 'reimbursement', title: 'Hoàn ứng', notice: 'Duyệt phiếu chỉ ghi nhận đề nghị hoàn ứng; chưa thực hiện chi tiền hay ghi sổ kế toán.',
    fields: [
      { key: 'from', label: 'Ngày hoàn ứng', type: 'date', required: true },
      { key: 'amount', label: 'Số tiền hoàn (đ)', type: 'amount', required: true },
      { key: 'advanceRefId', label: 'Mã phiếu tạm ứng tham chiếu', type: 'refId', required: false, placeholder: 'Không bắt buộc' },
    ],
    reasonLabel: 'Nội dung quyết toán', reasonPlaceholder: 'Nhập nội dung quyết toán', reasonRequired: true,
  },
  payment_request: {
    type: 'payment_request', title: 'Đề nghị thanh toán', notice: 'Duyệt phiếu chỉ ghi nhận đề nghị thanh toán; chưa thực hiện chi tiền hay tạo chứng từ kế toán.',
    fields: [
      { key: 'payee', label: 'Thanh toán cho', type: 'text', required: true, max: FIELD_MAX_LINE, placeholder: 'VD: Công ty Thép Hòa Phát' },
      { key: 'amount', label: 'Số tiền (đ)', type: 'amount', required: true },
      { key: 'from', label: 'Hạn thanh toán', type: 'date', required: true },
    ],
    reasonLabel: 'Nội dung thanh toán', reasonPlaceholder: 'Nhập nội dung thanh toán', reasonRequired: true,
  },
  purchase_request: {
    type: 'purchase_request', title: 'Đề xuất mua sắm', notice: 'Duyệt phiếu chỉ ghi nhận đề nghị mua sắm; chưa tự tạo đơn mua hàng hay đặt mua.',
    fields: [
      { key: 'item', label: 'Hàng hoá cần mua', type: 'text', required: true, max: FIELD_MAX_TEXT, placeholder: 'VD: Máy đo khoảng cách laser' },
      { key: 'qty', label: 'Số lượng', type: 'text', required: true, max: 100, placeholder: 'VD: 2 cái' },
      { key: 'amount', label: 'Dự toán (đ)', type: 'amount', required: false },
      { key: 'from', label: 'Cần trước ngày', type: 'date', required: true },
    ],
    reasonLabel: 'Mục đích sử dụng', reasonPlaceholder: 'Nhập mục đích sử dụng', reasonRequired: true,
  },
  equipment_request: {
    type: 'equipment_request', title: 'Cấp phát thiết bị', notice: 'Duyệt phiếu chỉ ghi nhận đề nghị cấp phát; chưa tự cấp tài sản hay cập nhật kho thiết bị.',
    fields: [
      { key: 'kind', label: 'Loại thiết bị', type: 'select', required: true, options: [
        { value: 'Laptop', label: 'Laptop' }, { value: 'Màn hình', label: 'Màn hình' }, { value: 'Điện thoại', label: 'Điện thoại' },
        { value: 'Đồ bảo hộ lao động', label: 'Đồ bảo hộ lao động' }, { value: 'Dụng cụ thi công', label: 'Dụng cụ thi công' }, { value: 'Khác', label: 'Khác' },
      ] },
      { key: 'item', label: 'Mô tả / cấu hình', type: 'text', required: true, max: FIELD_MAX_TEXT, placeholder: 'VD: Laptop chạy được Revit, RAM 32GB' },
      { key: 'from', label: 'Cần trước ngày', type: 'date', required: true },
    ],
    reasonLabel: 'Lý do cấp phát', reasonPlaceholder: 'Nhập lý do cấp phát', reasonRequired: true,
  },
  resignation: {
    type: 'resignation', title: 'Đề nghị thôi việc', notice: 'Duyệt phiếu chỉ ghi nhận đề nghị thôi việc; chưa tự chuyển hồ sơ nhân sự sang nghỉ việc hay khóa tài khoản.',
    fields: [
      { key: 'leaveDate', label: 'Ngày nghỉ việc mong muốn', type: 'date', required: true },
      { key: 'handoverNote', label: 'Ghi chú bàn giao', type: 'textarea', required: false, max: FIELD_MAX_NOTE },
    ],
    reasonLabel: 'Lý do nghỉ việc', reasonPlaceholder: 'Nhập lý do nghỉ việc', reasonRequired: false,
  },
}

/* ---------- 2026-12-30: cấu hình form tạo đơn theo đúng prototype gốc (DONTU_CONFIG) cho cả 11 loại ---------- */
export const HR_CREATE_TYPES = ['leave', 'late', 'ot']

const LEAVE_CREATE_KINDS = [
  { value: 'annual', label: 'Nghỉ phép năm' },
  { value: 'sick', label: 'Nghỉ ốm' },
  { value: 'unpaid', label: 'Nghỉ không lương' },
  { value: 'other', label: 'Nghỉ việc riêng có lương' },
]
const EQUIPMENT_CREATE_KINDS = [
  { value: 'Laptop', label: 'Laptop' },
  { value: 'Màn hình', label: 'Màn hình' },
  { value: 'Điện thoại', label: 'Điện thoại' },
  { value: 'Đồ bảo hộ lao động', label: 'Đồ bảo hộ lao động' },
  { value: 'Dụng cụ thi công', label: 'Dụng cụ thi công' },
  { value: 'Khác', label: 'Khác' },
]

/* Mặc định ngày theo ngày hiện tại giờ VN, không dùng ngày mẫu tĩnh của prototype. */
const formToday = () => todayVN()
const formTodayPlus = n => () => addDaysIso(todayVN(), n)

export const REQUEST_CREATE_FORMS = {
  leave: {
    title: 'Xin nghỉ phép', desc: 'Nghỉ phép năm, nghỉ ốm, nghỉ không lương', icon: 'calendar', tone: 'attendance', hr: true,
    fields: [
      { key: 'kind', label: 'Loại nghỉ', type: 'select', options: LEAVE_CREATE_KINDS },
      { key: 'from', label: 'Từ ngày', type: 'date', def: formToday },
      { key: 'to', label: 'Đến ngày', type: 'date', def: formToday },
    ],
    reasonLabel: 'Lý do xin nghỉ', reasonPlaceholder: 'Nhập nội dung...',
  },
  late: {
    title: 'Đi muộn / về sớm', desc: 'Báo trước khi đến muộn hoặc về sớm', icon: 'logIn', tone: 'attendance', hr: true,
    fields: [
      { key: 'kind', label: 'Loại', type: 'select', options: [{ value: 'late', label: 'Đi muộn' }, { value: 'early', label: 'Về sớm' }] },
      { key: 'from', label: 'Ngày', type: 'date', def: formToday },
      { key: 'time', label: 'Giờ dự kiến', type: 'time' },
    ],
    reasonLabel: 'Lý do', reasonPlaceholder: 'Nhập nội dung...',
  },
  ot: {
    title: 'Đăng ký tăng ca', desc: 'Làm thêm giờ ngoài ca, cuối tuần, ngày lễ', icon: 'moon', tone: 'qs', hr: true,
    fields: [
      { key: 'from', label: 'Ngày tăng ca', type: 'date', def: formToday },
      { key: 'start', label: 'Từ giờ', type: 'time' },
      { key: 'end', label: 'Đến giờ', type: 'time' },
      { key: 'project', label: 'Dự án / công việc', type: 'text', placeholder: 'VD: Đổ bê tông sàn tầng 3' },
    ],
    reasonLabel: 'Nội dung công việc', reasonPlaceholder: 'Nhập nội dung...',
  },
  attendance_explain: {
    title: 'Giải trình chấm công', desc: 'Quên chấm công, máy chấm lỗi, làm ngoài công trường', icon: 'fingerprint', tone: 'attendance',
    fields: [
      { key: 'from', label: 'Ngày cần giải trình', type: 'date', def: formToday },
      { key: 'start', label: 'Giờ vào thực tế', type: 'time' },
      { key: 'end', label: 'Giờ ra thực tế', type: 'time' },
    ],
    reasonLabel: 'Nội dung giải trình', reasonPlaceholder: 'Nhập nội dung...',
  },
  business_trip: {
    title: 'Đi công tác', desc: 'Công tác công trường, khảo sát, làm việc với đối tác', icon: 'plane', tone: 'primary',
    fields: [
      { key: 'place', label: 'Địa điểm công tác', type: 'text', placeholder: 'VD: Công trường Lô B12 — Bình Chánh' },
      { key: 'from', label: 'Từ ngày', type: 'date', def: formToday },
      { key: 'to', label: 'Đến ngày', type: 'date', def: formTodayPlus(1) },
      { key: 'amount', label: 'Dự trù chi phí (đ)', type: 'amount' },
    ],
    reasonLabel: 'Mục đích công tác', reasonPlaceholder: 'Nhập nội dung...',
  },
  advance: {
    title: 'Tạm ứng', desc: 'Đề nghị tạm ứng lương / công tác phí', icon: 'wallet', tone: 'finance',
    fields: [
      { key: 'from', label: 'Ngày cần nhận', type: 'date', def: formToday },
      { key: 'amount', label: 'Số tiền đề nghị tạm ứng (đ)', type: 'amount' },
    ],
    reasonLabel: 'Lý do tạm ứng', reasonPlaceholder: 'Nhập nội dung...',
  },
  reimbursement: {
    title: 'Hoàn ứng', desc: 'Quyết toán khoản đã tạm ứng trước đó', icon: 'rotate', tone: 'finance',
    fields: [
      { key: 'from', label: 'Ngày hoàn ứng', type: 'date', def: formToday },
      { key: 'amount', label: 'Số tiền hoàn (đ)', type: 'amount' },
    ],
    reasonLabel: 'Nội dung quyết toán', reasonPlaceholder: 'Nhập nội dung...',
  },
  payment_request: {
    title: 'Đề nghị thanh toán', desc: 'Thanh toán cho nhà cung cấp, thầu phụ, chi phí phát sinh', icon: 'receipt', tone: 'finance',
    fields: [
      { key: 'payee', label: 'Thanh toán cho', type: 'text', placeholder: 'VD: Công ty Thép Hòa Phát' },
      { key: 'amount', label: 'Số tiền (đ)', type: 'amount' },
      { key: 'from', label: 'Hạn thanh toán', type: 'date', def: formTodayPlus(7) },
    ],
    reasonLabel: 'Nội dung thanh toán', reasonPlaceholder: 'Nhập nội dung...',
  },
  purchase_request: {
    title: 'Đề xuất mua sắm', desc: 'Mua vật tư, dụng cụ, văn phòng phẩm', icon: 'cart', tone: 'qs',
    fields: [
      { key: 'item', label: 'Hàng hoá cần mua', type: 'text', placeholder: 'VD: Máy đo khoảng cách laser' },
      { key: 'qty', label: 'Số lượng', type: 'text', placeholder: 'VD: 2 cái' },
      { key: 'amount', label: 'Dự toán (đ)', type: 'amount' },
      { key: 'from', label: 'Cần trước ngày', type: 'date', def: formTodayPlus(7) },
    ],
    reasonLabel: 'Mục đích sử dụng', reasonPlaceholder: 'Nhập nội dung...',
  },
  equipment_request: {
    title: 'Cấp phát thiết bị', desc: 'Laptop, điện thoại, đồ bảo hộ, dụng cụ thi công', icon: 'laptop', tone: 'primary',
    fields: [
      { key: 'kind', label: 'Loại thiết bị', type: 'select', options: EQUIPMENT_CREATE_KINDS },
      { key: 'item', label: 'Mô tả / cấu hình', type: 'text', placeholder: 'VD: Laptop chạy được Revit, RAM 32GB' },
      { key: 'from', label: 'Cần trước ngày', type: 'date', def: formTodayPlus(7) },
    ],
    reasonLabel: 'Lý do cấp phát', reasonPlaceholder: 'Nhập nội dung...',
  },
  resignation: {
    title: 'Đề nghị thôi việc', desc: 'Đề nghị nghỉ việc và bàn giao (bổ sung ngoài 10 mẫu prototype)', icon: 'logIn', tone: 'finance',
    fields: [
      { key: 'leaveDate', label: 'Ngày nghỉ việc mong muốn', type: 'date' },
      { key: 'handoverNote', label: 'Ghi chú bàn giao', type: 'textarea' },
    ],
    reasonLabel: 'Lý do nghỉ việc', reasonPlaceholder: 'Nhập nội dung...', reasonRequired: false,
  },
}

export function normalizeRequestCatalog(raw) {
  const src = raw && typeof raw === 'object' && !Array.isArray(raw)
    ? (Array.isArray(raw.types) ? raw.types : Array.isArray(raw.items) ? raw.items : Array.isArray(raw.catalog) ? raw.catalog : [])
    : (Array.isArray(raw) ? raw : [])
  const map = {}
  for (const x of src) {
    if (!x || typeof x !== 'object') continue
    const type = typeof x.type === 'string' ? x.type : (typeof x.key === 'string' ? x.key : '')
    if (!REQUEST_CENTER_TYPES.includes(type) || map[type]) continue
    const configured = x.configured === true
    const canSubmit = x.canSubmit === true && configured
    const reasonCode = typeof x.reasonCode === 'string' ? x.reasonCode.trim().slice(0, 80) : ''
    const reason = typeof x.reason === 'string' ? x.reason.trim().slice(0, 300) : (typeof x.message === 'string' ? x.message.trim().slice(0, 300) : '')
    map[type] = { type, configured, canSubmit, reasonCode, reason }
  }
  return map
}

export function requestCenterStateFor(type, center, status) {
  if (status === 'loading' || status === 'idle') return { state: 'loading' }
  if (status === 'forbidden') return { state: 'forbidden' }
  if (status === 'error' || !center) return { state: 'error' }
  const x = center[type]
  if (!x) return { state: 'missing' }
  return { state: 'ok', ...x }
}

export function requestCatalogState(item, caps, capsKnown = true, loading = false, centerState) {
  if (item && item.hrCreate) {
    if (!capsKnown) {
      return {
        tone: 'muted',
        label: loading ? 'Đang kiểm tra khả năng gửi…' : 'Chưa rõ khả năng gửi',
        note: 'Chưa tải được capability tạo đơn từ máy chủ.',
        canLaunch: false,
      }
    }
    if (caps && caps.hrRequestCreate) {
      return {
        tone: 'success',
        label: 'Gửi được tại Workbench',
        note: 'Gửi được theo luồng HR hiện có; chưa hỗ trợ chọn người duyệt theo bước.',
        canLaunch: true,
      }
    }
    return {
      tone: 'muted',
      label: 'Chưa sẵn sàng gửi tại Workbench',
      note: 'Chưa thể gửi đơn HR tại Workbench lúc này. Chưa xác định được nguyên nhân cụ thể; kiểm tra quyền tạo đơn HR hoặc hồ sơ nhân sự gắn tài khoản.',
      canLaunch: false,
    }
  }
  if (item && REQUEST_CENTER_TYPES.includes(item.key) && centerState !== undefined) {
    if (centerState.state === 'loading') {
      return { tone: 'muted', label: 'Đang kiểm tra khả năng gửi…', note: 'Đang kiểm tra cấu hình quy trình duyệt của công ty.', canLaunch: false }
    }
    if (centerState.state === 'forbidden') {
      return { tone: 'muted', label: 'Chưa rõ khả năng gửi', note: 'Tài khoản không được xem cấu hình quy trình duyệt của loại này.', canLaunch: false }
    }
    if (centerState.state === 'error') {
      return { tone: 'muted', label: 'Chưa rõ khả năng gửi', note: 'Chưa tải được cấu hình quy trình duyệt từ máy chủ.', canLaunch: false }
    }
    if (centerState.state === 'missing') {
      return { tone: 'muted', label: 'Chưa thiết lập quy trình', note: 'Công ty chưa cấu hình người/bộ phận duyệt cho loại yêu cầu này.', canLaunch: false }
    }
    if (!centerState.configured) {
      return { tone: 'muted', label: 'Chưa thiết lập quy trình', note: 'Công ty chưa cấu hình người/bộ phận duyệt cho loại yêu cầu này.', canLaunch: false }
    }
    if (centerState.canSubmit) {
      return { tone: 'success', label: 'Gửi được tại Workbench', note: 'Quy trình duyệt đã được công ty cấu hình; bấm “Gửi yêu cầu” để mở phiếu thật.', canLaunch: true }
    }
    if (centerState.reasonCode === 'FORBIDDEN') {
      return { tone: 'muted', label: 'Chưa sẵn sàng gửi tại Workbench', note: 'Tài khoản chưa được cấp quyền gửi loại yêu cầu này tại Bàn làm việc.', canLaunch: false }
    }
    if (centerState.configured && centerState.reasonCode === 'POLICY_NOT_CONFIGURED') {
      return { tone: 'muted', label: 'Chưa sẵn sàng gửi tại Workbench', note: 'Quy trình đã cấu hình nhưng chưa có người duyệt khả dụng (hoặc chỉ còn chính bạn).', canLaunch: false }
    }
    return {
      tone: 'muted', label: 'Chưa sẵn sàng gửi tại Workbench',
      note: centerState.reason || 'Chưa thể gửi do chưa có người duyệt khả dụng hoặc tài khoản chưa đủ điều kiện.',
      canLaunch: false,
    }
  }
  return { tone: 'muted', label: 'Chưa sẵn sàng gửi tại Workbench', note: (item && item.note) || 'Chưa có biểu mẫu gửi tại Workbench.', canLaunch: false }
}

for (const [key, item] of Object.entries(REQUEST_CATALOG)) item.key = key

/* Biểu mẫu tham khảo theo 10 mẫu prototype HEAD + đề nghị thôi việc bổ sung.
   Chỉ dùng để xem trước UX; không tự động điền dữ liệu mẫu và không phải payload gửi thật. */
export const REQUEST_FORM_PREVIEW = {
  leave: {
    prototype: 'xinphep', title: 'Xin nghỉ phép', icon: 'calendar',
    fields: [
      { key: 'kind', type: 'select', label: 'Loại nghỉ', options: [{ value: 'annual', label: 'Nghỉ phép năm' }, { value: 'sick', label: 'Nghỉ ốm' }, { value: 'unpaid', label: 'Nghỉ không lương' }, { value: 'other', label: 'Nghỉ việc riêng có lương' }] },
      { key: 'from', type: 'date', label: 'Từ ngày' },
      { key: 'to', type: 'date', label: 'Đến ngày' },
    ],
    reasonLabel: 'Lý do xin nghỉ', reasonPlaceholder: 'Nhập lý do xin nghỉ',
  },
  late: {
    prototype: 'dimuon', title: 'Đi muộn / về sớm', icon: 'logIn',
    fields: [
      { key: 'kind', type: 'select', label: 'Loại', options: [{ value: 'late', label: 'Đi muộn' }, { value: 'early', label: 'Về sớm' }] },
      { key: 'from', type: 'date', label: 'Ngày' },
      { key: 'time', type: 'time', label: 'Giờ dự kiến' },
    ],
    reasonLabel: 'Lý do', reasonPlaceholder: 'Nhập lý do',
  },
  ot: {
    prototype: 'tangca', title: 'Đăng ký tăng ca', icon: 'moon',
    fields: [
      { key: 'from', type: 'date', label: 'Ngày tăng ca' },
      { key: 'start', type: 'time', label: 'Từ giờ' },
      { key: 'end', type: 'time', label: 'Đến giờ' },
      { key: 'project', type: 'text', label: 'Dự án / công việc', placeholder: 'VD: Đổ bê tông sàn tầng 3' },
    ],
    reasonLabel: 'Nội dung công việc', reasonPlaceholder: 'Nhập nội dung công việc',
  },
  attendance_explain: {
    prototype: 'chamcong', title: 'Giải trình chấm công', icon: 'fingerprint',
    fields: [
      { key: 'from', type: 'date', label: 'Ngày cần giải trình' },
      { key: 'start', type: 'time', label: 'Giờ vào thực tế' },
      { key: 'end', type: 'time', label: 'Giờ ra thực tế' },
    ],
    reasonLabel: 'Nội dung giải trình', reasonPlaceholder: 'Nhập nội dung giải trình',
  },
  business_trip: {
    prototype: 'congtac', title: 'Đi công tác', icon: 'plane',
    fields: [
      { key: 'place', type: 'text', label: 'Địa điểm công tác', placeholder: 'VD: Công trường Lô B12 — Bình Chánh' },
      { key: 'from', type: 'date', label: 'Từ ngày' },
      { key: 'to', type: 'date', label: 'Đến ngày' },
      { key: 'amount', type: 'amount', label: 'Dự trù chi phí (đ)' },
    ],
    reasonLabel: 'Mục đích công tác', reasonPlaceholder: 'Nhập mục đích công tác',
  },
  advance: {
    prototype: 'tamung', title: 'Tạm ứng', icon: 'wallet',
    fields: [
      { key: 'from', type: 'date', label: 'Ngày cần nhận' },
      { key: 'amount', type: 'amount', label: 'Số tiền đề nghị tạm ứng (đ)' },
    ],
    reasonLabel: 'Lý do tạm ứng', reasonPlaceholder: 'Nhập lý do tạm ứng',
  },
  reimbursement: {
    prototype: 'hoanung', title: 'Hoàn ứng', icon: 'rotate',
    fields: [
      { key: 'from', type: 'date', label: 'Ngày hoàn ứng' },
      { key: 'amount', type: 'amount', label: 'Số tiền hoàn (đ)' },
    ],
    reasonLabel: 'Nội dung quyết toán', reasonPlaceholder: 'Nhập nội dung quyết toán',
  },
  payment_request: {
    prototype: 'thanhtoan', title: 'Đề nghị thanh toán', icon: 'receipt',
    fields: [
      { key: 'payee', type: 'text', label: 'Thanh toán cho', placeholder: 'VD: Công ty Thép Hòa Phát' },
      { key: 'amount', type: 'amount', label: 'Số tiền (đ)' },
      { key: 'from', type: 'date', label: 'Hạn thanh toán' },
    ],
    reasonLabel: 'Nội dung thanh toán', reasonPlaceholder: 'Nhập nội dung thanh toán',
  },
  purchase_request: {
    prototype: 'muasam', title: 'Đề xuất mua sắm', icon: 'cart',
    fields: [
      { key: 'item', type: 'text', label: 'Hàng hoá cần mua', placeholder: 'VD: Máy đo khoảng cách laser' },
      { key: 'qty', type: 'text', label: 'Số lượng', placeholder: 'VD: 2 cái' },
      { key: 'amount', type: 'amount', label: 'Dự toán (đ)' },
      { key: 'from', type: 'date', label: 'Cần trước ngày' },
    ],
    reasonLabel: 'Mục đích sử dụng', reasonPlaceholder: 'Nhập mục đích sử dụng',
  },
  equipment_request: {
    prototype: 'capphat', title: 'Cấp phát thiết bị', icon: 'laptop',
    fields: [
      { key: 'kind', type: 'select', label: 'Loại thiết bị', options: [{ value: 'Laptop', label: 'Laptop' }, { value: 'Màn hình', label: 'Màn hình' }, { value: 'Điện thoại', label: 'Điện thoại' }, { value: 'Đồ bảo hộ lao động', label: 'Đồ bảo hộ lao động' }, { value: 'Dụng cụ thi công', label: 'Dụng cụ thi công' }, { value: 'Khác', label: 'Khác' }] },
      { key: 'item', type: 'text', label: 'Mô tả / cấu hình', placeholder: 'VD: Laptop chạy được Revit, RAM 32GB' },
      { key: 'from', type: 'date', label: 'Cần trước ngày' },
    ],
    reasonLabel: 'Lý do cấp phát', reasonPlaceholder: 'Nhập lý do cấp phát',
  },
  resignation: {
    prototype: null, title: 'Đề nghị thôi việc', icon: 'logIn',
    fields: [
      { key: 'leaveDate', type: 'date', label: 'Ngày nghỉ việc mong muốn' },
      { key: 'handoverNote', type: 'textarea', label: 'Ghi chú bàn giao' },
    ],
    reasonLabel: 'Lý do nghỉ việc', reasonPlaceholder: 'Nhập lý do nghỉ việc',
  },
}

export function requestPreviewNotice(item, caps, capsKnown = true, loading = false, centerState) {
  if (item && item.hrCreate) {
    if (!capsKnown) {
      return loading
        ? 'Đang kiểm tra khả năng gửi; chưa thể xác định lúc này. Biểu mẫu dưới đây chỉ để tham khảo.'
        : 'Chưa rõ khả năng gửi đơn HR; chưa thể xác định lúc này. Biểu mẫu dưới đây chỉ để tham khảo.'
    }
    if (caps && caps.hrRequestCreate) {
      return 'Đây là biểu mẫu tham khảo theo thiết kế. Để gửi đơn HR thật, đóng cửa sổ này và bấm “Gửi yêu cầu” để dùng biểu mẫu đúng hợp đồng hiện hành.'
    }
    return 'Chưa thể gửi đơn HR tại Workbench lúc này. Chưa xác định được nguyên nhân cụ thể; bạn có thể kiểm tra quyền tạo đơn HR hoặc hồ sơ nhân sự gắn tài khoản. Biểu mẫu dưới đây chỉ để tham khảo.'
  }
  if (item && REQUEST_CENTER_TYPES.includes(item.key) && centerState !== undefined) {
    if (centerState.state === 'loading') return 'Đang kiểm tra cấu hình quy trình duyệt; biểu mẫu dưới đây chỉ để tham khảo.'
    if (centerState.state === 'error' || centerState.state === 'forbidden') return 'Chưa tải được cấu hình quy trình duyệt; biểu mẫu dưới đây chỉ để tham khảo và chưa thể gửi.'
    if (centerState.state === 'missing' || !centerState.configured) return 'Công ty chưa thiết lập quy trình duyệt cho loại yêu cầu này; biểu mẫu dưới đây chỉ để tham khảo và chưa thể gửi.'
    if (centerState.canSubmit) return 'Đây là biểu mẫu tham khảo. Để gửi phiếu đề nghị thật, đóng cửa sổ này và bấm “Gửi yêu cầu”.'
    return 'Tài khoản chưa thể gửi loại yêu cầu này lúc này; biểu mẫu dưới đây chỉ để tham khảo. ' + (centerState.reason || '')
  }
  return 'Nguồn tiếp nhận chưa được kết nối tại Workbench; biểu mẫu chỉ để tham khảo và chưa thể gửi yêu cầu này.'
}

export function charLen(v) { return Array.from(String(v == null ? '' : v)).length }
export function pad2(n) { return String(n).padStart(2, '0') }

/* Ngày lịch YYYY-MM-DD kiểm đúng ngày thực (kể cả năm nhuận), không phụ thuộc múi giờ máy người dùng. */
export function parseIsoDate(s) {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(String(s || ''))
  if (!m) return null
  const y = Number(m[1]), mo = Number(m[2]), d = Number(m[3])
  if (y < 1000 || mo < 1 || mo > 12 || d < 1) return null
  const t = new Date(Date.UTC(y, mo - 1, d))
  if (t.getUTCFullYear() !== y || t.getUTCMonth() !== mo - 1 || t.getUTCDate() !== d) return null
  return { y, m: mo, d }
}
export function isValidIsoDate(s) { return !!parseIsoDate(s) }

export function todayVN(now = new Date()) {
  try {
    const parts = new Intl.DateTimeFormat('en-CA', {
      timeZone: 'Asia/Ho_Chi_Minh', year: 'numeric', month: '2-digit', day: '2-digit',
    }).formatToParts(now)
    const get = k => (parts.find(p => p.type === k) || {}).value || ''
    const y = get('year'), m = get('month'), d = get('day')
    if (y && m && d) return `${y}-${m}-${d}`
  } catch (e) { /* dùng UTC+7 dự phòng */ }
  const vn = new Date(now.getTime() + 7 * 3600 * 1000)
  return `${vn.getUTCFullYear()}-${pad2(vn.getUTCMonth() + 1)}-${pad2(vn.getUTCDate())}`
}

export function addDaysIso(iso, n) {
  const p = parseIsoDate(iso)
  if (!p) return ''
  const t = new Date(Date.UTC(p.y, p.m - 1, p.d + Number(n || 0)))
  return `${t.getUTCFullYear()}-${pad2(t.getUTCMonth() + 1)}-${pad2(t.getUTCDate())}`
}

export function daysInclusive(from, to) {
  const a = parseIsoDate(from), b = parseIsoDate(to)
  if (!a || !b) return 0
  return Math.round((Date.UTC(b.y, b.m - 1, b.d) - Date.UTC(a.y, a.m - 1, a.d)) / 86400000) + 1
}

export function weekOfIso(iso) {
  const p = parseIsoDate(iso)
  if (!p) return { from: '', to: '', days: [] }
  const d = new Date(Date.UTC(p.y, p.m - 1, p.d))
  const dow = (d.getUTCDay() + 6) % 7 // thứ Hai = 0
  const from = addDaysIso(iso, -dow)
  const days = Array.from({ length: 7 }, (_, i) => addDaysIso(from, i))
  return { from, to: days[6], days }
}

export function validateRangeParams(fromRaw, toRaw) {
  const from = String(fromRaw || '').trim()
  const to = String(toRaw || '').trim()
  if (!from && !to) return { ok: true, explicit: false, from: '', to: '', error: '' }
  if (!from || !to) return { ok: false, explicit: false, from: '', to: '', error: 'Khoảng ngày phải có đủ cả ngày bắt đầu và ngày kết thúc.' }
  if (!isValidIsoDate(from) || !isValidIsoDate(to)) return { ok: false, explicit: false, from: '', to: '', error: 'Ngày không hợp lệ (định dạng YYYY-MM-DD).' }
  if (from > to) return { ok: false, explicit: false, from: '', to: '', error: 'Ngày bắt đầu không được sau ngày kết thúc.' }
  if (daysInclusive(from, to) > 62) return { ok: false, explicit: false, from: '', to: '', error: 'Khoảng ngày tối đa là 62 ngày.' }
  return { ok: true, explicit: true, from, to, error: '' }
}

export function fmtDateVN(iso) {
  const p = parseIsoDate(iso)
  return p ? `${pad2(p.d)}/${pad2(p.m)}/${p.y}` : '—'
}
export function fmtDateTimeVN(ts) {
  if (!ts) return '—'
  const d = new Date(ts)
  if (Number.isNaN(d.getTime())) return String(ts)
  try {
    return new Intl.DateTimeFormat('vi-VN', {
      timeZone: 'Asia/Ho_Chi_Minh', day: '2-digit', month: '2-digit', year: 'numeric',
      hour: '2-digit', minute: '2-digit', hour12: false,
    }).format(d)
  } catch (e) { return d.toLocaleString('vi-VN') }
}
const ROLE_SHORT = {
  'Quản lý trực tiếp': 'QL', 'Nhân sự (HR)': 'HR', 'Kế toán trưởng': 'KT', 'Giám đốc': 'GĐ',
  'Trưởng phòng mua hàng': 'MH', 'Phòng IT': 'IT', 'Chỉ huy trưởng': 'CHT',
}
export function sortRequestsOldestFirst(items) {
  const ts = r => {
    const t = r && r.createdAt ? new Date(r.createdAt).getTime() : NaN
    return Number.isFinite(t) ? t : Number.MAX_SAFE_INTEGER
  }
  return (Array.isArray(items) ? items.slice() : []).sort((a, b) => {
    const diff = ts(a) - ts(b)
    if (diff !== 0) return diff
    return String((a && a.id) || '').localeCompare(String((b && b.id) || ''), undefined, { numeric: true })
  })
}
export function roleShort(role) {
  if (!role) return '?'
  const s = String(role).trim()
  if (!s) return '?'
  return ROLE_SHORT[s] || s.split(/\s+/).map(w => w[0]).join('').slice(0, 3).toUpperCase()
}
export function fmtHistoryStamp(ts) {
  if (!ts) return ''
  const d = new Date(ts)
  if (Number.isNaN(d.getTime())) return String(ts)
  try {
    const parts = new Intl.DateTimeFormat('vi-VN', {
      timeZone: 'Asia/Ho_Chi_Minh', day: '2-digit', month: '2-digit', year: 'numeric',
      hour: '2-digit', minute: '2-digit', hour12: false,
    }).formatToParts(d)
    const get = t => (parts.find(p => p.type === t) || {}).value || ''
    return `${get('day')}/${get('month')}/${get('year')} · ${get('hour')}:${get('minute')}`
  } catch (e) {
    return String(ts)
  }
}
export function fmtTimeVN(ts) {
  if (!ts) return '—'
  const d = new Date(ts)
  if (Number.isNaN(d.getTime())) return String(ts)
  try {
    return new Intl.DateTimeFormat('vi-VN', {
      timeZone: 'Asia/Ho_Chi_Minh', hour: '2-digit', minute: '2-digit', hour12: false,
    }).format(d)
  } catch (e) { return d.toTimeString().slice(0, 5) }
}

export function uuidV4() {
  if (globalThis.crypto && typeof globalThis.crypto.randomUUID === 'function') return globalThis.crypto.randomUUID()
  const b = new Uint8Array(16)
  if (globalThis.crypto && typeof globalThis.crypto.getRandomValues === 'function') globalThis.crypto.getRandomValues(b)
  else for (let i = 0; i < 16; i++) b[i] = Math.floor(Math.random() * 256)
  b[6] = (b[6] & 0x0f) | 0x40
  b[8] = (b[8] & 0x3f) | 0x80
  const h = [...b].map(x => x.toString(16).padStart(2, '0')).join('')
  return `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`
}
export function isUuidV4(v) {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(String(v || ''))
}

function cleanWidgetList(v) {
  if (!Array.isArray(v)) return []
  const out = []
  for (const x of v) if (typeof x === 'string' && WIDGET_IDS.includes(x) && !out.includes(x)) out.push(x)
  return out.slice(0, WIDGET_SOURCE_LIMIT)
}
export function defaultPrefs() { return { version: 1, hidden: [], order: [] } }
export function normalizePrefs(raw) {
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return defaultPrefs()
  if (raw.version !== 1) return defaultPrefs()
  return { version: 1, hidden: cleanWidgetList(raw.hidden), order: cleanWidgetList(raw.order) }
}
export function validatePrefsValue(raw) {
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return { ok: false, error: 'Giá trị tùy chọn không hợp lệ.' }
  const extra = Object.keys(raw).filter(k => !['version', 'hidden', 'order'].includes(k))
  if (extra.length) return { ok: false, error: 'Tùy chọn chứa trường không hợp lệ.' }
  if (raw.version !== 1) return { ok: false, error: 'Phiên bản tùy chọn phải là 1.' }
  for (const key of ['hidden', 'order']) {
    const list = raw[key]
    if (!Array.isArray(list) || list.length > WIDGET_SOURCE_LIMIT) return { ok: false, error: 'Danh sách widget không hợp lệ.' }
    const seen = new Set()
    for (const id of list) {
      if (typeof id !== 'string' || !WIDGET_IDS.includes(id) || seen.has(id)) return { ok: false, error: 'Danh sách widget không hợp lệ.' }
      seen.add(id)
    }
  }
  return { ok: true, error: '', value: { version: 1, hidden: raw.hidden.slice(), order: raw.order.slice() } }
}
export function orderWithDefaults(prefs) {
  const p = normalizePrefs(prefs)
  const out = p.order.slice()
  for (const id of DEFAULT_WIDGETS) if (!out.includes(id)) out.push(id)
  return out
}
export function effectiveWidgets(prefs, allowedIds) {
  const p = normalizePrefs(prefs)
  const allowed = allowedIds == null ? null : new Set(allowedIds)
  return orderWithDefaults(p).filter(id => !p.hidden.includes(id) && (!allowed || allowed.has(id)))
}
export function widgetColumns(prefs, allowedIds) {
  const visible = new Set(effectiveWidgets(prefs, allowedIds))
  const ordered = orderWithDefaults(prefs)
  return [0, 1].map(column => ordered.filter((id, index) => index % 2 === column && visible.has(id)))
}

export function sourceStateOf(overview, key) {
  const s = overview && overview.sources && overview.sources[key]
  if (s && s.state === 'ok') {
    const coverage = ['complete', 'truncated', 'unknown'].includes(s.coverage) ? s.coverage : 'unknown'
    return { state: 'ok', coverage }
  }
  if (s && s.state === 'forbidden') return { state: 'forbidden' }
  if (s && s.state === 'error') {
    return { state: 'error', code: typeof s.code === 'string' && s.code ? s.code : 'PROVIDER_UNAVAILABLE', retryable: s.retryable !== false }
  }
  return { state: 'error', code: 'PROVIDER_UNAVAILABLE', retryable: true }
}
export function groupSources(overview, keys) {
  const list = keys || []
  const okKeys = [], errorKeys = [], forbiddenKeys = [], completeKeys = [], incompleteKeys = []
  for (const key of list) {
    const st = sourceStateOf(overview, key)
    if (st.state === 'ok') {
      okKeys.push(key)
      if (st.coverage === 'complete') completeKeys.push(key)
      else incompleteKeys.push(key)
    } else if (st.state === 'forbidden') forbiddenKeys.push(key)
    else errorKeys.push(key)
  }
  return {
    keys: list.slice(), okKeys, errorKeys, forbiddenKeys, completeKeys, incompleteKeys,
    allowed: list.some(k => sourceStateOf(overview, k).state !== 'forbidden'),
    emptySafe: list.length > 0 && okKeys.length === list.length && completeKeys.length === list.length,
  }
}
export function widgetAllowed(overview, widgetId) {
  const w = WIDGETS[widgetId]
  return !!w && (w.sources.length === 0 || groupSources(overview, w.sources).allowed)
}

export function safeInternalPath(path) {
  if (typeof path !== 'string') return ''
  const p = path.trim()
  if (!p || p.length > 2048) return ''
  if (p[0] !== '/' || p.startsWith('//') || p.startsWith('/\\')) return ''
  if (/^[a-zA-Z][a-zA-Z0-9+.-]*:/.test(p)) return ''
  if (/[\\\u0000-\u001f\u007f]/.test(p)) return ''
  return p
}
export function sanitizeDestination(dest) {
  if (!dest || typeof dest !== 'object') return null
  const path = safeInternalPath(dest.path)
  if (!path) return null
  const kind = dest.kind === 'record' || dest.kind === 'page' ? dest.kind : 'page'
  const label = typeof dest.label === 'string' && dest.label.trim() ? dest.label.trim() : 'Mở'
  return { kind, path, label }
}

export function sourceLabel(key) { return SOURCE_LABELS[key] || key }
export function widgetLabel(id) { return (WIDGETS[id] && WIDGETS[id].label) || id }
export function approvalKindLabel(kind) { return APPROVAL_KIND_LABELS[kind] || kind || 'Hồ sơ' }

export function todoDepartment(todo) {
  const d = todo && todo.department
  if (!d || typeof d !== 'object' || d.id == null) return null
  const id = String(d.id).trim()
  if (!id) return null
  const name = d.name != null ? String(d.name).trim() : ''
  return { id, name: name || id }
}
export function todoDepartmentId(todo) {
  const d = todoDepartment(todo)
  return d ? d.id : ''
}

export function validateTodoDraft(draft) {
  const title = String(draft && draft.title != null ? draft.title : '').trim()
  const note = String(draft && draft.note != null ? draft.note : '')
  const dueRaw = String(draft && draft.dueDate != null ? draft.dueDate : '').trim()
  const priority = draft && draft.priority ? draft.priority : 'med'
  const departmentId = String(draft && draft.departmentId != null ? draft.departmentId : '').trim()
  if (!title) return { ok: false, errors: { title: 'Nhập tên việc.' }, error: 'Nhập tên việc.' }
  if (charLen(title) > 300) return { ok: false, errors: { title: 'Tên việc tối đa 300 ký tự.' }, error: 'Tên việc tối đa 300 ký tự.' }
  if (charLen(note) > 2000) return { ok: false, errors: { note: 'Ghi chú tối đa 2.000 ký tự.' }, error: 'Ghi chú tối đa 2.000 ký tự.' }
  if (dueRaw && !isValidIsoDate(dueRaw)) return { ok: false, errors: { dueDate: 'Hạn không hợp lệ.' }, error: 'Hạn không hợp lệ.' }
  if (!['high', 'med', 'low'].includes(priority)) return { ok: false, errors: { priority: 'Mức ưu tiên không hợp lệ.' }, error: 'Mức ưu tiên không hợp lệ.' }
  const values = { title, note, dueDate: dueRaw || null, priority }
  if (departmentId) values.departmentId = departmentId
  return { ok: true, errors: {}, error: '', values }
}
export function buildTodoPatch(base, draft) {
  const v = validateTodoDraft(draft)
  if (!v.ok) return { ok: false, errors: v.errors, error: v.error, changed: false, patch: null }
  const b = base || {}
  const patch = { version: b.version }
  let changed = false
  if (v.values.title !== (b.title || '')) { patch.title = v.values.title; changed = true }
  if (v.values.note !== (b.note || '')) { patch.note = v.values.note; changed = true }
  if ((v.values.dueDate || null) !== (b.dueDate || null)) { patch.dueDate = v.values.dueDate; changed = true }
  if (v.values.priority !== (b.priority || 'med')) { patch.priority = v.values.priority; changed = true }
  const curDept = todoDepartmentId(b)
  const nextDept = v.values.departmentId || ''
  // Bản ghi không có metadata phòng ban (kể cả bị ẩn do thiếu quyền) không bao giờ tự gửi null; null chỉ khi người dùng bỏ phòng ban đang thấy.
  if (curDept !== nextDept) { patch.departmentId = nextDept || null; changed = true }
  return { ok: true, errors: {}, error: '', changed, patch: changed ? patch : null, version: b.version }
}

export function parseDecimal(v) {
  const s = String(v == null ? '' : v).trim().replace(',', '.')
  if (!s) return null
  if (!/^-?\d+(?:\.\d+)?$/.test(s)) return null
  const n = Number(s)
  return Number.isFinite(n) ? n : null
}

export function validateHrRequestId(raw) {
  if (typeof raw !== 'string') return ''
  const s = raw.trim()
  if (!/^[1-9]\d*$/.test(s) || s.length > 19) return ''
  if (s.length === 19 && s > HR_REQUEST_INT64_MAX) return ''
  return s
}

export function isValidHrSteps(r) {
  if (!r || typeof r !== 'object' || r.progressState === 'unavailable') return false
  if (r.progressState && r.progressState !== 'available') return false
  if (r.status === 'unknown' && r.progressState !== 'available') return false
  if (!Array.isArray(r.steps) || r.steps.length === 0) return false
  return r.steps.every(step => {
    if (!step || typeof step !== 'object') return false
    const orderOk = (typeof step.order === 'number' && Number.isInteger(step.order) && step.order > 0) ||
      (typeof step.order === 'string' && /^[1-9]\d*$/.test(step.order.trim()))
    return orderOk && typeof step.state === 'string' && Object.prototype.hasOwnProperty.call(HR_STEP_LABELS, step.state)
  })
}

function cleanHrDetailText(value, max) {
  if (typeof value !== 'string' || value.includes('\u0000')) return ''
  const s = value.trim()
  if (!s || charLen(s) > max) return ''
  return s
}

export function isValidVnTimeText(value) {
  const s = cleanHrDetailText(value, 64)
  const m = /^(\d{2})\/(\d{2})\/(\d{4})\s*·\s*(\d{2}):(\d{2})$/.exec(s)
  if (!m) return ''
  const d = Number(m[1]), mo = Number(m[2]), y = Number(m[3]), h = Number(m[4]), mi = Number(m[5])
  if (y < 1000 || mo < 1 || mo > 12 || d < 1 || h > 23 || mi > 59) return ''
  const dt = new Date(Date.UTC(y, mo - 1, d))
  if (dt.getUTCFullYear() !== y || dt.getUTCMonth() !== mo - 1 || dt.getUTCDate() !== d) return ''
  return s
}

export function hrRequesterName(request) {
  return cleanHrDetailText(request && request.requesterName, 200)
}

export function hrRequestProgress(request) {
  if (!isValidHrSteps(request)) {
    return { available: false, steps: [], doneCount: 0, total: 0, text: HR_PROGRESS_FALLBACK }
  }
  const steps = request.steps.map(step => {
    const out = { order: String(step.order).trim(), state: step.state }
    const assigneeName = cleanHrDetailText(step.assigneeName, 200)
    const assigneeRole = cleanHrDetailText(step.assigneeRole, 200)
    if (assigneeName) out.assigneeName = assigneeName
    if (assigneeRole) out.assigneeRole = assigneeRole
    if (step.state === 'done' || step.state === 'rejected') {
      const handledBy = cleanHrDetailText(step.handledBy, 200)
      const handledAt = isValidVnTimeText(step.handledAt)
      const note = cleanHrDetailText(step.note, 2000)
      if (handledBy) out.handledBy = handledBy
      if (handledAt) out.handledAt = handledAt
      if (note) out.note = note
    }
    return out
  })
  return {
    available: true, steps,
    doneCount: steps.filter(step => step.state === 'done').length,
    total: steps.length,
    text: '',
  }
}

export function isValidTimestamp(value) {
  if (typeof value !== 'string' || !value.trim()) return false
  return !Number.isNaN(new Date(value).getTime())
}

export function validateHrDraft(draft, idempotencyKey) {
  const d = draft || {}
  const errors = {}
  const type = d.type
  if (!['leave', 'late', 'ot'].includes(type)) errors.type = 'Chọn loại đơn.'
  const from = String(d.from || '').trim()
  if (!isValidIsoDate(from)) errors.from = 'Chọn ngày hợp lệ.'
  const reason = String(d.reason == null ? '' : d.reason)
  if (charLen(reason) > 2000) errors.reason = 'Lý do tối đa 2.000 ký tự.'
  if (!isUuidV4(idempotencyKey)) errors.idempotencyKey = 'Mã chống trùng không hợp lệ.'
  const body = { type, from, idempotencyKey }
  if (reason.trim() !== '') body.reason = reason
  if (type === 'leave') {
    if (!['annual', 'sick', 'unpaid', 'other'].includes(d.leaveKind)) errors.leaveKind = 'Chọn loại nghỉ.'
    const days = parseDecimal(d.days)
    if (days == null || days < 0.5 || days > 366 || Math.round(days * 2) !== days * 2) errors.days = 'Số ngày từ 0,5 đến 366 theo bước 0,5.'
    const to = String(d.to || '').trim()
    if (to) {
      if (!isValidIsoDate(to)) errors.to = 'Ngày kết thúc không hợp lệ.'
      else if (isValidIsoDate(from) && to < from) errors.to = 'Ngày kết thúc không được trước ngày bắt đầu.'
    }
    body.leaveKind = d.leaveKind
    if (!errors.days) body.days = days
    if (to && !errors.to) body.to = to
  }
  if (type === 'ot') {
    const hours = parseDecimal(d.hours)
    if (hours == null || hours <= 0 || hours > 24) errors.hours = 'Số giờ tăng ca phải lớn hơn 0 và tối đa 24.'
    else body.hours = hours
  }
  const error = Object.keys(errors).length ? Object.values(errors)[0] : ''
  if (error) return { ok: false, errors, error, body: null }
  return { ok: true, errors: {}, error: '', body }
}

/* ---------- 2026-12-30: Validation 8 form liên phòng + helpers hiển thị ---------- */
const RE_TIME = /^([01]\d|2[0-3]):[0-5]\d$/

function cleanCenterText(raw, multiline) {
  if (typeof raw !== 'string') return ''
  const s = raw.replace(/\r\n?/g, '\n').trim()
  let out = ''
  for (const ch of s) {
    const c = ch.codePointAt(0)
    if (c < 0x20 && !(multiline && (ch === '\n' || ch === '\t'))) continue
    if (c === 0x7f) continue
    out += ch
  }
  return out
}

export function parseVndAmount(raw) {
  if (typeof raw !== 'string') return null
  if (!/^[1-9]\d{0,17}$/.test(raw)) return null
  if (raw.length > REQUEST_CENTER_AMOUNT_MAX_DIGITS) return null
  return raw
}

function hasBadControl(raw, multiline) {
  if (typeof raw !== 'string') return 0
  for (const ch of raw.replace(/\r\n?/g, '\n')) {
    const c = ch.codePointAt(0)
    if (c < 0x20 && !(multiline && (ch === '\n' || ch === '\t'))) return c
    if (c === 0x7f) return c
  }
  return 0
}

function validateDraftSteps(rawSteps, optObj, errors) {
  const reUuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
  const selfId = optObj.selfId == null ? '' : String(optObj.selfId).trim().toLowerCase()
  const steps = []
  rawSteps.slice(0, 10).forEach((st, idx) => {
    const labelRaw = st && st.label
    if (hasBadControl(labelRaw, false)) errors[`step-${idx}-label`] = 'Nhãn chứa ký tự điều khiển không hợp lệ.'
    const label = cleanCenterText(labelRaw, false)
    if (charLen(label) > 100) errors[`step-${idx}-label`] = 'Nhãn bước tối đa 100 ký tự.'
    const rawIds = st && Array.isArray(st.approverIds) ? st.approverIds : []
    const approverIds = []
    let dup = false
    for (const x of rawIds) {
      const id = String(x == null ? '' : x).trim()
      if (!id) continue
      if (approverIds.includes(id.toLowerCase())) { dup = true; continue }
      approverIds.push(id.toLowerCase())
    }
    const maxPerStep = optObj && optObj.maxApproversPerStep > 0 ? Math.min(50, optObj.maxApproversPerStep) : 50
    if (!approverIds.length || approverIds.length > maxPerStep || dup) errors[`step-${idx}-approvers`] = maxPerStep < 50 && approverIds.length > maxPerStep ? `Đơn HR chỉ hỗ trợ tối đa ${maxPerStep} người duyệt mỗi bước.` : 'Chọn từ 1 đến 50 người duyệt khác nhau cho bước này.'
    else {
      for (const id of approverIds) {
        if (!reUuid.test(id)) { errors[`step-${idx}-approvers`] = 'Người duyệt không hợp lệ.'; break }
        if (selfId && id === selfId) { errors[`step-${idx}-approvers`] = 'Không thể chọn chính mình làm người duyệt.'; break }
      }
    }
    steps.push({ label: label || `Người duyệt ${idx + 1}`, approverIds })
  })
  return steps
}

export function validateRequestCenterDraft(type, draft, idempotencyKey, opts = {}) {
  const schema = REQUEST_CENTER_SCHEMAS[type]
  const errors = {}
  if (!schema) return { ok: false, errors: { type: 'Loại yêu cầu không hợp lệ.' }, error: 'Loại yêu cầu không hợp lệ.', payload: null }
  if (!isUuidV4(idempotencyKey)) errors.idempotencyKey = 'Mã chống trùng không hợp lệ.'
  const d = draft && typeof draft === 'object' ? draft : {}
  const fields = {}
  for (const f of schema.fields) {
    const raw = d[f.key] == null ? '' : d[f.key]
    if (f.type === 'date') {
      const s = String(raw == null ? '' : raw).trim()
      if (!s) { if (f.required) errors[f.key] = `Chọn ${f.label.toLowerCase()}.`; continue }
      if (!isValidIsoDate(s)) { errors[f.key] = `${f.label} không hợp lệ.`; continue }
      fields[f.key] = s
    } else if (f.type === 'time') {
      const s = String(raw == null ? '' : raw).trim()
      if (!s) { if (f.required) errors[f.key] = `Nhập ${f.label.toLowerCase()}.`; continue }
      if (!RE_TIME.test(s)) { errors[f.key] = `${f.label} phải có dạng HH:MM.`; continue }
      fields[f.key] = s
    } else if (f.type === 'amount') {
      const s = String(raw == null ? '' : raw).trim()
      if (!s) { if (f.required) errors[f.key] = `Nhập ${f.label.toLowerCase()}.`; continue }
      const parsed = parseVndAmount(s)
      if (!parsed) { errors[f.key] = 'Số tiền phải là chuỗi số nguyên VND dương, tối đa 18 chữ số, không dấu chấm/phẩy.'; continue }
      fields[f.key] = parsed
    } else if (f.type === 'refId') {
      const s = String(raw == null ? '' : raw).trim()
      if (!s) continue
      if (!validateHrRequestId(s)) { errors[f.key] = 'Mã phiếu tạm ứng tham chiếu phải là số nguyên dương dạng chuỗi.'; continue }
      fields[f.key] = s
    } else if (f.type === 'select') {
      const s = String(raw == null ? '' : raw).trim()
      if (!s) { if (f.required) errors[f.key] = `Chọn ${f.label.toLowerCase()}.`; continue }
      if (!(f.options || []).some(o => o.value === s)) { errors[f.key] = `${f.label} không hợp lệ.`; continue }
      fields[f.key] = s
    } else if (f.type === 'textarea') {
      if (hasBadControl(raw, true)) { errors[f.key] = `${f.label} chứa ký tự điều khiển không hợp lệ.`; continue }
      const s = cleanCenterText(raw, true)
      if (!s) { if (f.required) errors[f.key] = `Nhập ${f.label.toLowerCase()}.`; continue }
      if (charLen(s) > (f.max || FIELD_MAX_NOTE)) { errors[f.key] = `${f.label} tối đa ${f.max || FIELD_MAX_NOTE} ký tự.`; continue }
      fields[f.key] = s
    } else {
      if (hasBadControl(raw, false)) { errors[f.key] = `${f.label} chứa ký tự điều khiển không hợp lệ.`; continue }
      const s = cleanCenterText(raw, false)
      if (!s) { if (f.required) errors[f.key] = `Nhập ${f.label.toLowerCase()}.`; continue }
      if (charLen(s) > (f.max || FIELD_MAX_TEXT)) { errors[f.key] = `${f.label} tối đa ${f.max || FIELD_MAX_TEXT} ký tự.`; continue }
      fields[f.key] = s
    }
  }
  if (type === 'attendance_explain') {
    if (!fields.start && !fields.end) errors.start = 'Nhập ít nhất giờ vào thực tế hoặc giờ ra thực tế.'
    else if (fields.start && fields.end && !(fields.end > fields.start)) errors.end = 'Giờ ra phải sau giờ vào.'
  }
  if (type === 'business_trip' && fields.from && fields.to && fields.to < fields.from) errors.to = 'Đến ngày không được trước từ ngày.'
  if (hasBadControl(d.reason, true)) errors.reason = 'Nội dung chứa ký tự điều khiển không hợp lệ.'
  const reason = cleanCenterText(d.reason, true)
  if (schema.reasonRequired && !reason) errors.reason = `Nhập ${(schema.reasonLabel || 'lý do').toLowerCase()}.`
  if (charLen(reason) > 2000) errors.reason = 'Nội dung tối đa 2.000 ký tự.'
  const payload = { type, fields, reason, idempotencyKey: String(idempotencyKey).toLowerCase() }
  const optObj = opts && typeof opts === 'object' ? opts : {}
  const rawSteps = Array.isArray(d.steps) ? d.steps : null
  if (optObj.requireSteps && !rawSteps) errors.steps = 'Cần ít nhất một bước duyệt.'
  if (rawSteps) {
    if (rawSteps.length < 1) errors.steps = 'Cần ít nhất một bước duyệt.'
    if (rawSteps.length > 10) errors.steps = 'Tối đa 10 bước duyệt.'
    payload.steps = validateDraftSteps(rawSteps, optObj, errors)
  }
  const keys = Object.keys(errors)
  if (keys.length) return { ok: false, errors, error: errors[keys[0]], payload: null }
  return { ok: true, errors: {}, error: '', payload }
}

/* Validate form tạo đơn theo đúng field prototype: 3 loại HR lái payload HR, 8 loại còn lại lái payload requests. */
export function validateRequestFormDraft(type, draft, idempotencyKey, opts = {}) {
  const cfg = REQUEST_CREATE_FORMS[type]
  if (!cfg) return { ok: false, errors: { type: 'Loại yêu cầu không hợp lệ.' }, error: 'Loại yêu cầu không hợp lệ.', payload: null }
  if (!cfg.hr) return validateRequestCenterDraft(type, draft, idempotencyKey, opts)
  const d = draft && typeof draft === 'object' ? draft : {}
  const errors = {}
  const optObj = opts && typeof opts === 'object' ? opts : {}
  if (!isUuidV4(idempotencyKey)) errors.idempotencyKey = 'Mã chống trùng không hợp lệ.'
  const reasonRaw = d.reason == null ? '' : d.reason
  if (hasBadControl(reasonRaw, true)) errors.reason = 'Nội dung chứa ký tự điều khiển không hợp lệ.'
  const reason = cleanCenterText(reasonRaw, true)
  if (!reason) errors.reason = `Nhập ${(cfg.reasonLabel || 'lý do').toLowerCase()}.`
  if (charLen(reason) > 2000) errors.reason = 'Nội dung tối đa 2.000 ký tự.'
  const from = String(d.from == null ? '' : d.from).trim()
  if (!isValidIsoDate(from)) errors.from = 'Chọn ngày hợp lệ.'
  const payload = { type, idempotencyKey: String(idempotencyKey).toLowerCase(), reason }
  if (type === 'leave') {
    const kind = String(d.kind == null ? '' : d.kind).trim()
    if (!LEAVE_CREATE_KINDS.some(x => x.value === kind)) errors.kind = 'Chọn loại nghỉ.'
    const toRaw = String(d.to == null ? '' : d.to).trim()
    let to = from
    if (toRaw) {
      if (!isValidIsoDate(toRaw)) errors.to = 'Chọn ngày hợp lệ.'
      else if (isValidIsoDate(from) && toRaw < from) errors.to = 'Đến ngày không được trước từ ngày.'
      else to = toRaw
    } else if (isValidIsoDate(from)) {
      to = from
    }
    if (!errors.from && isValidIsoDate(to)) {
      const days = daysInclusive(from, to)
      if (days < 1 || days > 366) errors.to = 'Khoảng ngày nghỉ tối đa 366 ngày.'
      payload.from = from
      payload.to = to
      payload.leaveKind = kind
      payload.days = days
    } else {
      payload.from = from
      payload.to = to
      payload.leaveKind = kind
    }
  } else if (type === 'late') {
    const kind = String(d.kind == null ? '' : d.kind).trim()
    if (kind !== 'late' && kind !== 'early') errors.kind = 'Chọn loại đi muộn hoặc về sớm.'
    const time = String(d.time == null ? '' : d.time).trim()
    if (!RE_TIME.test(time)) errors.time = 'Chọn giờ hợp lệ HH:MM.'
    payload.from = from
    payload.kind = kind
    payload.time = time
  } else if (type === 'ot') {
    const start = String(d.start == null ? '' : d.start).trim()
    const end = String(d.end == null ? '' : d.end).trim()
    const projectRaw = d.project == null ? '' : d.project
    if (hasBadControl(projectRaw, false)) errors.project = 'Dự án chứa ký tự không hợp lệ.'
    const project = cleanCenterText(projectRaw, false)
    if (charLen(project) > 300) errors.project = 'Dự án tối đa 300 ký tự.'
    if (!RE_TIME.test(start)) errors.start = 'Chọn giờ bắt đầu hợp lệ HH:MM.'
    if (!RE_TIME.test(end)) errors.end = 'Chọn giờ kết thúc hợp lệ HH:MM.'
    if (RE_TIME.test(start) && RE_TIME.test(end) && end <= start) errors.end = 'Giờ kết thúc phải sau giờ bắt đầu.'
    let hours = 0
    if (!errors.start && !errors.end) {
      const [sh, sm] = start.split(':').map(Number)
      const [eh, em] = end.split(':').map(Number)
      hours = Math.round(((eh * 60 + em) - (sh * 60 + sm)) / 6) / 10
      if (hours <= 0 || hours > 24) errors.end = 'Số giờ tăng ca phải lớn hơn 0 và tối đa 24.'
    }
    payload.from = from
    payload.start = start
    payload.end = end
    payload.project = project
    payload.hours = hours
  }
  const rawSteps = Array.isArray(d.steps) ? d.steps : null
  if (optObj.requireSteps && !rawSteps) errors.steps = 'Cần ít nhất một bước duyệt.'
  if (rawSteps) {
    if (rawSteps.length < 1) errors.steps = 'Cần ít nhất một bước duyệt.'
    if (rawSteps.length > 10) errors.steps = 'Tối đa 10 bước duyệt.'
    payload.steps = validateDraftSteps(rawSteps, { ...optObj, maxApproversPerStep: 1 }, errors)
  }
  const keys = Object.keys(errors)
  if (keys.length) return { ok: false, errors, error: errors[keys[0]], payload: null }
  return { ok: true, errors: {}, error: '', payload }
}

export function requestCenterErrorMessage(err) {
  const info = errorInfo(err)
  const code = info.code
  if (code === 'POLICY_NOT_CONFIGURED') return 'Công ty chưa thiết lập quy trình duyệt cho loại yêu cầu này hoặc chưa có người duyệt khả dụng. Chưa gửi phiếu.'
  if (code === 'IDEMPOTENCY_CONFLICT') return 'Mã chống trùng đã được dùng cho nội dung khác. Kiểm tra danh sách trước khi gửi lại.'
  if (code === 'IDEMPOTENCY_EXPIRED') return 'Mã chống trùng đã hết hạn. Kiểm tra danh sách; nếu chắc chắn phiếu chưa được gửi, xác nhận dùng mã mới.'
  if (code === 'VERSION_CONFLICT' || code === 'POLICY_VERSION_CONFLICT' || code === 'STEP_CONFLICT' || code === 'REQUEST_ALREADY_RESOLVED') return info.message || 'Phiếu đã được xử lý hoặc thay đổi ở nơi khác. Hãy tải lại trạng thái mới.'
  if (code === 'NOT_FOUND') return 'Không tìm thấy phiếu hoặc bạn không còn quyền xem.'
  if (code === 'FORBIDDEN') return info.message || 'Bạn không có quyền thực hiện thao tác này.'
  return info.message || 'Không thực hiện được thao tác.'
}

/* ---------- 2026-12-30: Chuẩn hoá DTO trung tâm yêu cầu + validate cấu hình duyệt ---------- */
function safeStr(v, max = 300) {
  if (typeof v !== 'string') return ''
  const s = v.trim()
  return s ? Array.from(s).slice(0, max).join('') : ''
}
function safeId(v) {
  if (typeof v === 'number' && Number.isFinite(v)) v = String(v)
  if (typeof v !== 'string') return ''
  const s = v.trim()
  return /^[1-9]\d{0,18}$/.test(s) ? s : ''
}
function normalizeStepState(v) {
  return ['waiting', 'active', 'done', 'rejected', 'skipped'].includes(v) ? v : 'waiting'
}
function normalizeRequestStatus(v) {
  return ['pending', 'approved', 'rejected', 'cancelled', 'unknown'].includes(v) ? v : 'unknown'
}

export function normalizeRequestAccount(raw) {
  if (!raw || typeof raw !== 'object') return null
  const id = safeStr(raw.id || raw.userId || raw.uid, 80)
  if (!id) return null
  const username = safeStr(raw.username || raw.userName, 120)
  const displayName = safeStr(raw.displayName || raw.name || raw.hoTen || raw.fullName || username || id, 200)
  const department = safeStr(raw.department || raw.phongBan || raw.dept, 200)
  return { id, username, department, displayName: displayName || id, label: displayName || username || id }
}

export function normalizeRequestAccountsPage(raw) {
  const src = raw && typeof raw === 'object' && Array.isArray(raw.items) ? raw.items : []
  const items = []
  const seen = new Set()
  for (const x of src) {
    const n = normalizeRequestAccount(x)
    if (!n || seen.has(n.id)) continue
    seen.add(n.id)
    items.push(n)
  }
  return { items, nextCursor: typeof raw?.nextCursor === 'string' && raw.nextCursor ? raw.nextCursor : null }
}

export function normalizeRequestTemplate(raw) {
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return null
  const type = typeof raw.type === 'string' ? raw.type : ''
  if (!REQUEST_CENTER_TYPES.includes(type)) return null
  const stepsRaw = Array.isArray(raw.steps) ? raw.steps : []
  const steps = stepsRaw.slice(0, 10).map(st => {
    const label = safeStr(st && (st.label || st.name), 100)
    const approvers = []
    const seen = new Set()
    for (const x of (st && Array.isArray(st.approvers) ? st.approvers : [])) {
      const acc = normalizeRequestAccount(x)
      if (!acc || seen.has(acc.id)) continue
      seen.add(acc.id)
      approvers.push(acc)
    }
    return { label, approvers }
  })
  const versionRaw = raw.version
  const version = Number.isInteger(versionRaw) && versionRaw >= 0 ? versionRaw : (Number.isInteger(Number(versionRaw)) && Number(versionRaw) >= 0 ? Number(versionRaw) : 0)
  return { type, label: safeStr(raw.label, 200) || requestTypeMeta(type).title, version, steps }
}

export function normalizeRequestPolicyList(raw) {
  const src = Array.isArray(raw) ? raw : (raw && typeof raw === 'object'
    ? (Array.isArray(raw.policies) ? raw.policies : Array.isArray(raw.items) ? raw.items : Array.isArray(raw.types) ? raw.types : [])
    : [])
  const accSrc = raw && typeof raw === 'object' && !Array.isArray(raw)
    ? (Array.isArray(raw.accounts) ? raw.accounts : Array.isArray(raw.users) ? raw.users : Array.isArray(raw.directory) ? raw.directory : [])
    : []
  const accounts = []
  const seenAcc = new Set()
  for (const a of accSrc) {
    const n = normalizeRequestAccount(a)
    if (!n || seenAcc.has(n.id)) continue
    if (a.active === false || a.isActive === false) continue
    seenAcc.add(n.id)
    accounts.push(n)
  }
  accounts.sort((a, b) => a.label.localeCompare(b.label, 'vi'))
  const byType = new Map()
  for (const p of src) {
    if (!p || typeof p !== 'object') continue
    const type = typeof p.type === 'string' ? p.type : (typeof p.key === 'string' ? p.key : '')
    if (!REQUEST_CENTER_TYPES.includes(type) || byType.has(type)) continue
    const stepsRaw = Array.isArray(p.steps) ? p.steps : []
    const steps = stepsRaw.slice(0, 10).map(st => {
      const label = safeStr(st && (st.label || st.name), 100)
      const idsRaw = st && (Array.isArray(st.approverIds) ? st.approverIds : Array.isArray(st.approvers) ? st.approvers : [])
      const approverIds = []
      for (const x of idsRaw) {
        const id = typeof x === 'string' ? safeStr(x, 80) : safeStr(x && (x.id || x.userId), 80)
        if (id && !approverIds.includes(id)) approverIds.push(id)
      }
      return { label, approverIds }
    })
    const versionRaw = p.version
    const version = Number.isInteger(versionRaw) && versionRaw >= 0 ? versionRaw : (Number.isInteger(Number(versionRaw)) && Number(versionRaw) >= 0 ? Number(versionRaw) : 0)
    byType.set(type, { type, enabled: p.enabled === true, version, steps, exists: true })
  }
  const items = REQUEST_CENTER_TYPES.map(type => byType.get(type) || { type, enabled: false, version: 0, steps: [], exists: false })
  return { items, accounts }
}

export function validateRequestPolicyDraft(draft, accounts = []) {
  const errors = {}
  const stepsRaw = draft && Array.isArray(draft.steps) ? draft.steps : []
  const enabled = !!(draft && draft.enabled)
  if (stepsRaw.length > 10) errors.steps = 'Tối đa 10 bước duyệt.'
  const ids = new Set((accounts || []).map(a => a && a.id).filter(Boolean))
  const reUuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
  const steps = []
  stepsRaw.forEach((st, idx) => {
    const labelRaw = st && st.label
    if (hasBadControl(labelRaw, false)) errors[`step-${idx}-label`] = 'Nhãn chứa ký tự điều khiển không hợp lệ.'
    const label = cleanCenterText(labelRaw, false)
    const approverIds = []
    const rawIds = st && Array.isArray(st.approverIds) ? st.approverIds : []
    let dup = false
    for (const x of rawIds) {
      const id = String(x == null ? '' : x).trim()
      if (!id) continue
      if (approverIds.includes(id)) { dup = true; continue }
      approverIds.push(id)
    }
    if (charLen(label) < 1 || charLen(label) > 100) errors[`step-${idx}-label`] = 'Nhãn bắt buộc, tối đa 100 ký tự.'
    if (!approverIds.length || approverIds.length > 50 || dup) errors[`step-${idx}-approvers`] = 'Chọn từ 1 đến 50 tài khoản duyệt khác nhau cho bước này.'
    for (const id of approverIds) {
      if (!reUuid.test(id) || !ids.has(id)) { errors[`step-${idx}-approvers`] = 'Có tài khoản không còn trong danh bạ khả dụng cùng công ty.'; break }
    }
    steps.push({ label, approverIds })
  })
  if (enabled && !stepsRaw.length) errors.steps = 'Cần ít nhất một bước duyệt khi bật quy trình.'
  const keys = Object.keys(errors)
  if (keys.length) return { ok: false, errors, error: errors[keys[0]], value: null }
  return { ok: true, errors: {}, error: '', value: { enabled, steps } }
}

export function normalizeRequestView(raw) {
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return null
  const id = safeId(raw.id)
  if (!id) return null
  const type = typeof raw.type === 'string' ? raw.type : ''
  const meta = requestTypeMeta(type)
  const status = normalizeRequestStatus(typeof raw.status === 'string' ? raw.status : '')
  const statusLabel = REQUEST_CENTER_STATUS_LABELS[status] || REQUEST_CENTER_STATUS_LABELS.unknown
  const typeLabel = safeStr(raw.typeLabel, 200) || meta.title
  const title = safeStr(raw.title, 500) || typeLabel
  let fields = {}
  if (raw.fields && typeof raw.fields === 'object' && !Array.isArray(raw.fields)) {
    for (const [k, v] of Object.entries(raw.fields)) {
      if (typeof v === 'string' || typeof v === 'number' || v === null) fields[k] = v
    }
  }
  const reason = typeof raw.reason === 'string' ? raw.reason : ''
  const actorOf = x => {
    if (!x || typeof x !== 'object') return null
    const aid = safeStr(x.id, 80)
    const name = safeStr(x.name, 200) || aid
    return aid || name ? { id: aid, name } : null
  }
  const stepsRaw = Array.isArray(raw.steps) ? raw.steps : []
  const steps = stepsRaw.slice(0, 50).map((st, i) => {
    if (!st || typeof st !== 'object') return null
    const state = normalizeStepState(st.state)
    const stepNoRaw = st.stepNo != null ? st.stepNo : (st.order != null ? st.order : i + 1)
    const stepNo = Number.isFinite(Number(stepNoRaw)) && Number(stepNoRaw) > 0 ? Number(stepNoRaw) : i + 1
    const label = safeStr(st.label || st.name || st.role, 100)
    const approvers = (Array.isArray(st.approvers) ? st.approvers : []).map(actorOf).filter(Boolean).map(x => ({ id: x.id, label: x.name }))
    const decidedActor = actorOf(st.decidedBy)
    return {
      stepNo, label, state, approvers,
      decidedBy: decidedActor ? decidedActor.name : '',
      decidedAt: typeof st.decidedAt === 'string' ? st.decidedAt : '',
      note: typeof st.note === 'string' ? st.note : '',
    }
  }).filter(Boolean).sort((a, b) => a.stepNo - b.stepNo)
  const timeline = (Array.isArray(raw.timeline) ? raw.timeline : []).slice(0, 200).map(ev => {
    if (!ev || typeof ev !== 'object') return null
    const event = typeof ev.event === 'string' && ['created', 'approved', 'rejected'].includes(ev.event) ? ev.event : ''
    if (!event) return null
    const actor = actorOf(ev.actor)
    if (!actor) return null
    const stepNo = Number.isFinite(Number(ev.stepNo)) && Number(ev.stepNo) > 0 ? Number(ev.stepNo) : null
    return { event, stepNo, actor, at: typeof ev.at === 'string' ? ev.at : '', note: typeof ev.note === 'string' ? ev.note : '' }
  }).filter(Boolean)
  const versionRaw = raw.version
  const version = Number.isInteger(versionRaw) && versionRaw >= 0 ? versionRaw : (Number.isInteger(Number(versionRaw)) && Number(versionRaw) >= 0 ? Number(versionRaw) : 0)
  const policyVersionRaw = raw.policyVersion
  const policyVersion = Number.isInteger(policyVersionRaw) && policyVersionRaw >= 0 ? policyVersionRaw : null
  const activeStep = steps.find(s => s.state === 'active') || null
  const canDecide = raw.canDecide === true && status === 'pending' && !!activeStep
  return {
    id, type, typeLabel, title, status, statusLabel, version, policyVersion, fields, reason, steps, timeline, activeStep,
    requesterId: safeStr(raw.requesterId, 80),
    requesterName: safeStr(raw.requesterName, 200),
    createdAt: typeof raw.createdAt === 'string' ? raw.createdAt : '',
    updatedAt: typeof raw.updatedAt === 'string' ? raw.updatedAt : '',
    resolvedAt: typeof raw.resolvedAt === 'string' ? raw.resolvedAt : '',
    capabilities: { canDecide, canCancel: false, canEdit: false, canRemind: false },
  }
}

export function normalizeRequestPage(raw) {
  const src = raw && typeof raw === 'object' ? raw : {}
  const list = Array.isArray(src.items) ? src.items : (Array.isArray(src.requests) ? src.requests : [])
  const items = list.map(normalizeRequestView).filter(Boolean)
  return { items, nextCursor: typeof src.nextCursor === 'string' && src.nextCursor ? src.nextCursor : null }
}

export function requestStatusTone(status) {
  return status === 'approved' ? 'success' : status === 'rejected' ? 'danger' : status === 'unknown' || status === 'cancelled' ? 'muted' : 'finance'
}
export function requestTypeMeta(type) {
  const item = REQUEST_CATALOG[type] || {}
  return { title: item.title || type || 'Yêu cầu', icon: item.icon || 'fileText', tone: item.tone || 'accent' }
}

export function errorInfo(err) {
  if (!err) return { kind: 'error', status: 0, code: '', message: 'Đã xảy ra lỗi.', uncertain: false }
  if (err.name === 'WorkbenchTimeoutError' || err.uncertain === true) {
    return { kind: 'uncertain', status: 0, code: 'REQUEST_TIMEOUT', message: err.message || 'Máy chủ chưa phản hồi. Kết quả có thể chưa được xác nhận.', uncertain: true }
  }
  if (err.name === 'QsAbortError' || err.name === 'AbortError') {
    return { kind: 'abort', status: 0, code: 'ABORTED', message: 'Đã huỷ yêu cầu.', uncertain: false }
  }
  const status = Number(err.status) || 0
  const code = typeof err.code === 'string' ? err.code : ''
  const raw = typeof err.message === 'string' && err.message.trim() ? err.message.trim() : ''
  if (err.name === 'QsAuthError' || status === 401 || code === 'NOAUTH') {
    return { kind: 'auth', status: 401, code: code || 'NOAUTH', message: raw || 'Phiên đã hết, mời đăng nhập lại.', uncertain: false }
  }
  if (err.name === 'QsNotConfiguredError') {
    return { kind: 'unconfigured', status: 0, code: 'NOT_CONFIGURED', message: raw || 'Chưa cấu hình địa chỉ máy chủ.', uncertain: false }
  }
  if (code === 'FORBIDDEN' || code === 'TENANT_REQUIRED' || status === 403) {
    return { kind: 'forbidden', status: status || 403, code: code || 'FORBIDDEN', message: raw || (code === 'TENANT_REQUIRED' ? 'Thiếu ngữ cảnh công ty hiện hành.' : 'Bạn không có quyền thực hiện thao tác này.'), uncertain: false }
  }
  if (code === 'NOT_FOUND' || status === 404) {
    return { kind: 'notfound', status: 404, code: code || 'NOT_FOUND', message: raw || 'Không tìm thấy dữ liệu hoặc bạn không được xem.', uncertain: false }
  }
  if (status === 409 || ['VERSION_CONFLICT', 'HR_PROFILE_REQUIRED', 'HR_PERIOD_CLOSED', 'IDEMPOTENCY_CONFLICT', 'IDEMPOTENCY_EXPIRED', 'IDEMPOTENCY_KEY_REQUIRED'].includes(code)) {
    return { kind: code === 'IDEMPOTENCY_KEY_REQUIRED' ? 'invalid' : 'conflict', status: status || 409, code, message: raw || 'Dữ liệu đã thay đổi hoặc chưa đủ điều kiện, hãy tải lại.', uncertain: false }
  }
  if (err.name === 'QsUnreachableError' || status === 0) {
    return { kind: 'network', status: 0, code: 'UNAVAILABLE', message: raw || 'Không kết nối được máy chủ.', uncertain: true }
  }
  if (status >= 500) {
    return { kind: 'server', status, code: code || (status === 503 ? 'UNAVAILABLE' : 'INTERNAL_ERROR'), message: raw || 'Máy chủ gặp lỗi, kết quả chưa rõ.', uncertain: true }
  }
  if (status === 400) return { kind: 'invalid', status: 400, code: code || 'INVALID_INPUT', message: raw || 'Dữ liệu gửi lên không hợp lệ.', uncertain: false }
  return { kind: 'error', status, code, message: raw || 'Đã xảy ra lỗi.', uncertain: false }
}

export function hrErrorMessage(info) {
  const code = info && info.code
  if (code === 'HR_PROFILE_REQUIRED') return 'Tài khoản chưa có hồ sơ nhân sự gắn trong công ty này. Liên hệ HR để gắn hồ sơ trước khi gửi đơn.'
  if (code === 'HR_PERIOD_CLOSED') return 'Kỳ công đã chốt nên không thể gửi đơn này. Liên hệ HR để được hỗ trợ.'
  if (code === 'IDEMPOTENCY_CONFLICT') return 'Mã chống trùng đã được dùng cho nội dung khác. Hãy kiểm tra danh sách đơn trước khi gửi lại.'
  if (code === 'IDEMPOTENCY_EXPIRED') return 'Mã chống trùng đã hết hạn. Hãy kiểm tra danh sách đơn; nếu chắc chắn đơn chưa được gửi, xác nhận dùng mã mới.'
  if (code === 'IDEMPOTENCY_KEY_REQUIRED') return 'Thiếu mã chống trùng khi gửi đơn. Hãy đóng và mở lại biểu mẫu.'
  return (info && info.message) || 'Không gửi được đơn.'
}
