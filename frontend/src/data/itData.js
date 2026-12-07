/* Hằng số trang IT (yêu cầu hỗ trợ / thiết bị lấy từ máy chủ: pages/IT/api.js) */

/* Nhóm trạng thái hiển thị trên bộ lọc: [nhãn, màu chấm] — thứ tự như danh sách */
export const TICKET_GROUPS = [
  ['dangxuly', 'Đang làm', '#0E9F9A'],
  ['moi', 'Mở', '#16A34A'],
  ['chodoi', 'Chờ', '#E04848'],
  ['hoanthanh', 'Xong', '#8B3FD9'],
  ['dong', 'Đóng', '#8A8F98'],
]

export const PRIO_LABEL = { urgent: 'Khẩn cấp', high: 'Quan trọng', medium: 'Bình thường', low: 'Thấp' }
export const PRIO_COLOR = { urgent: '#C2185B', high: 'var(--danger)', medium: 'var(--warn)', low: 'var(--text-muted)' }
/* Hạng mục yêu cầu */
export const TICKET_CATEGORIES = [['hardware', 'Phần cứng'], ['software', 'Phần mềm'], ['network', 'Mạng & kết nối'], ['account', 'Tài khoản & quyền'], ['other', 'Khác']]

/* [nhãn, màu chữ, màu nền] */
export const TICKET_STATUS = {
  moi: ['Mới', 'var(--primary)', 'var(--primary-tint)'],
  dangxuly: ['Đang xử lý', 'var(--warn)', 'var(--warn-tint)'],
  chodoi: ['Chờ linh kiện', 'var(--danger)', 'var(--danger-tint)'],
  hoanthanh: ['Hoàn thành', 'var(--success)', 'var(--success-tint)'],
  dong: ['Đóng', 'var(--text-muted)', 'var(--surface-alt)'],
}

export const ASSET_STATUS = {
  active: ['Đang hoạt động', 'var(--success)', 'var(--success-tint)'],
  maintenance: ['Cần bảo trì', 'var(--warn)', 'var(--warn-tint)'],
  broken: ['Hỏng, chờ sửa', 'var(--danger)', 'var(--danger-tint)'],
}

export const isOpenTicket = t => t.status !== 'hoanthanh' && t.status !== 'dong'

/* ---------- Trang yêu cầu (kanban quy trình xử lý) ---------- */
const st = (key, label, color, depts, owners, extra = {}) => ({ key, label, color, depts, owners, ...extra })
export const IT_STAGES = [
  st('tiepnhan', 'Tiếp nhận', '#8A8F98', ['IT'], []),
  st('chandoan', 'Chẩn đoán & phân loại', '#3B82F6', ['IT'], []),
  st('xuly', 'Đang xử lý', '#F59E0B', ['IT'], []),
  st('cho', 'Chờ linh kiện / phản hồi', '#E04848', ['Mua hàng'], []),
  st('kiemtra', 'Kiểm tra & bàn giao', '#8B5CF6', ['IT'], []),
  st('xong', 'Hoàn thành', '#16A34A', [], [], { done: true }),
  st('huy', 'Hủy', '#64748B', [], [], { closed: true }),
]
export const IT_FLOW_TEMPLATES = [
  { key: 'standard', label: 'Tiêu chuẩn', desc: 'Tiếp nhận → chẩn đoán → xử lý → chờ → kiểm tra → hoàn thành', stages: IT_STAGES },
  { key: 'quick', label: 'Xử lý nhanh', desc: 'Yêu cầu đơn giản (mật khẩu, quyền truy cập): bỏ chẩn đoán & chờ', stages: [
    st('tiepnhan', 'Tiếp nhận', '#8A8F98', ['IT'], []),
    st('xuly', 'Đang xử lý', '#F59E0B', ['IT'], []),
    st('xong', 'Hoàn thành', '#16A34A', [], [], { done: true }),
    st('huy', 'Hủy', '#64748B', [], [], { closed: true }),
  ] },
  { key: 'purchase', label: 'Cần mua thiết bị', desc: 'Có đề xuất mua: duyệt chi phí → mua hàng → lắp đặt', stages: [
    st('tiepnhan', 'Tiếp nhận', '#8A8F98', ['IT'], []),
    st('chandoan', 'Khảo sát & đề xuất', '#3B82F6', ['IT'], []),
    st('duyet', 'Duyệt chi phí', '#D9822B', ['Khối vận hành (COO)', 'Tài chính - Kế toán'], []),
    st('cho', 'Mua hàng', '#E04848', ['Mua hàng'], []),
    st('xuly', 'Lắp đặt & cấu hình', '#F59E0B', ['IT'], []),
    st('kiemtra', 'Kiểm tra & bàn giao', '#8B5CF6', ['IT'], []),
    st('xong', 'Hoàn thành', '#16A34A', [], [], { done: true }),
    st('huy', 'Hủy', '#64748B', [], [], { closed: true }),
  ] },
]

/* Hạng mục của yêu cầu cũ (chưa có trường category) — suy ra từ nội dung */
export function categoryOf(t) {
  if (t.category) return t.category
  const x = String(t.issue || '').toLowerCase()
  if (/wifi|vpn|mạng|camera|tín hiệu|router/.test(x)) return 'network'
  if (/mật khẩu|tài khoản|quyền|chữ ký|dung lượng|khoá sau/.test(x)) return 'account'
  if (/cài|license|phần mềm|excel|outlook|teams|autocad|revit|chạy chậm|email/.test(x)) return 'software'
  return 'hardware'
}
/* Trạng thái yêu cầu suy ra từ công việc trên bảng */
export function statusFromTasks(tasks, stages, fallback) {
  const k = Object.fromEntries(stages.map(x => [x.key, x]))
  const live = tasks.filter(x => !k[x.stage]?.closed)
  if (!tasks.length) return fallback
  if (!live.length) return 'dong'
  if (live.every(x => k[x.stage]?.done)) return 'hoanthanh'
  if (live.some(x => /cho/.test(x.stage) || /chờ|mua hàng|duyệt/i.test(k[x.stage]?.label || ''))) return 'chodoi'
  if (live.some(x => !k[x.stage]?.done && x.stage !== 'tiepnhan')) return 'dangxuly'
  return live.some(x => k[x.stage]?.done) ? 'dangxuly' : 'moi'
}

/* ---------- Kéo thẻ sang cột trạng thái khác (Bảng điều khiển IT) ---------- */
const isWaitStage = s => !!s && (/cho/.test(s.key) || /chờ|mua hàng|duyệt/i.test(s.label || ''))
const pctDone = (tasks, k) => {
  const live = tasks.filter(x => !k[x.stage]?.closed)
  return live.length ? Math.round(live.filter(x => k[x.stage]?.done).length / live.length * 100) : 0
}
/* Đổi yêu cầu sang trạng thái `to`, giữ đúng statusFromTasks(tasks mới, stages, to) === to.
   Chưa có công việc: chỉ đổi trạng thái (Xong = 100%, Mở / Đang làm / Chờ = 0%, Đóng giữ tiến độ).
   Có công việc: dời công việc sang công đoạn hợp với cột đích (Mở -> Tiếp nhận, Đang làm -> công đoạn thường đầu tiên,
   Chờ -> công đoạn chờ, Xong -> công đoạn hoàn thành, Đóng -> công đoạn huỷ); công việc đã huỷ hết thì mở lại tất cả.
   Trả { status, tasks?, progress, moved, stage } hoặc { error } (câu báo người dùng). */
export function moveTicketStatus(t, to, stages = IT_STAGES) {
  const tasks = t.tasks || []
  if (!tasks.length) {
    const progress = to === 'hoanthanh' ? 100 : to === 'dong' ? Math.round(t.progress || 0) : 0
    return { status: to, progress, moved: 0, stage: null }
  }
  const k = Object.fromEntries(stages.map(s => [s.key, s]))
  const normal = s => !s.done && !s.closed
  const dest = {
    moi: k.tiepnhan && normal(k.tiepnhan) ? k.tiepnhan : null,
    dangxuly: stages.find(s => normal(s) && s.key !== 'tiepnhan' && !isWaitStage(s)),
    chodoi: (k.cho && normal(k.cho) && isWaitStage(k.cho) ? k.cho : null) || stages.find(s => normal(s) && isWaitStage(s)),
    hoanthanh: stages.find(s => s.done && !s.closed),
    dong: stages.find(s => s.closed),
  }[to]
  if (!dest) {
    const what = { moi: 'Tiếp nhận', dangxuly: 'xử lý', chodoi: 'chờ', hoanthanh: 'hoàn thành', dong: 'huỷ' }[to]
    return { error: `Không đổi được trạng thái #${t.id}: quy trình của yêu cầu không có công đoạn ${what || to}` }
  }
  const revive = to !== 'dong' && tasks.every(x => k[x.stage]?.closed)
  const live = x => revive || !k[x.stage]?.closed
  const notDone = x => live(x) && !k[x.stage]?.done
  let pick
  if (revive || to === 'moi' || to === 'dong') pick = live
  else if (to === 'hoanthanh') pick = notDone
  else if (to === 'chodoi') pick = tasks.some(notDone) ? notDone : live
  else {
    pick = x => live(x) && (x.stage === 'tiepnhan' || /cho/.test(x.stage) || isWaitStage(k[x.stage]))
    const after = tasks.map(x => (pick(x) ? dest.key : x.stage))
    if (after.every((s, i) => !live(tasks[i]) || k[s]?.done)) pick = live
  }
  let moved = 0
  const next = tasks.map(x => {
    if (!pick(x) || x.stage === dest.key) return x
    moved++
    return { ...x, stage: dest.key }
  })
  if (statusFromTasks(next, stages, to) !== to) {
    return { error: `Không đổi được trạng thái #${t.id}: công việc trên bảng xử lý không khớp với cột này` }
  }
  return { status: to, tasks: next, progress: pctDone(next, k), moved, stage: dest }
}
