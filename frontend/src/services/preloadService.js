/* Tải trước số liệu của 2 trang nặng (QS > Bảng điều khiển / Danh sách dự án, Mua hàng) lúc trình duyệt rảnh, để mở trang là có số.
   Chỉ chạy khi viewKey() khác null (đã đăng nhập VÀ đã biết quyền), mỗi phần 1 lần cho mỗi viewKey: đổi tài khoản / công ty đang xem /
   mục bị bỏ thì chạy lại, hỏi lại quyền định kỳ mà quyền không đổi thì không. Lỗi thì im: trang tự tải và tự báo khi được mở.
   Trang đang mở được ưu tiên: chờ WAIT ms, và chờ /qs nạp xong dữ liệu khởi động. Riêng 'stats' khi đang nạp /qs (inQs) thì gọi ngay,
   song song với /bootstrap: chính trang đang mở cần số này. */
import { getState, subscribe, viewKey, viewAsPending_, canTab } from '../pages/QS/state/store'
import { can } from './accessService'
import { canPage } from './workSession'

const WAIT = 1500
const idle = fn => (typeof requestIdleCallback === 'function' ? requestIdleCallback(fn, { timeout: 5000 }) : setTimeout(fn, 200))

/* Đúng điều kiện trang đang dùng để cho xem (QS.jsx, MuaHang.jsx) */
const qsTab = t => can('qs', t) && canTab(t)
const JOBS = [
  { id: 'stats', inQs: true, ok: () => qsTab('dash') || qsTab('dsduan'), run: () => import('../pages/QS/components/project/projectStats').then(m => m.preloadStats()) },
  { id: 'purchase', ok: () => canPage('muahang') && can('muahang', 'main'), run: () => import('../pages/MuaHang/api').then(m => m.preloadPurchase()) },
]

let ran = { k: null, ids: new Set() }
let timer = 0      // đang chờ WAIT + lúc rảnh
let running = false

const busy = s => s.boot === 'loading' || s.syncing
function next() {
  const k = getState().auth === 'ready' && !viewAsPending_() ? viewKey() : null
  if (k === null) return null
  if (ran.k !== k) ran = { k, ids: new Set() }
  return JOBS.find(j => !ran.ids.has(j.id) && j.ok()) || null
}
async function go() {
  timer = 0
  if (running) return
  running = true
  try {
    for (let j = next(); j && !busy(getState()); j = next()) {
      ran.ids.add(j.id)
      try { await j.run() } catch (e) { /* trang tự tải khi mở */ }
    }
  } finally { running = false }
}
function plan() {
  const j = busy(getState()) && next()
  if (j && j.inQs) { ran.ids.add(j.id); j.run().catch(() => { /* trang tự tải khi mở */ }) }
  if (timer || running || busy(getState()) || !next()) return
  timer = setTimeout(() => idle(go), WAIT)
}

/* Gọi 1 lần ở main.jsx. Store QS đổi rất nhiều lần (dòng, dự án...): chỉ xét lại khi phiên, công ty đang xem, quyền hoặc lượt nạp đổi */
const sigOf = s => [s.auth, s.key, s.me, s.viewAs, s.viewAsCt, s.accessVer, busy(s)]
let started = false
export function startPreload() {
  if (started) return
  started = true
  let last = sigOf(getState())
  subscribe(() => {
    const sig = sigOf(getState())
    if (sig.every((v, i) => v === last[i])) return
    last = sig
    plan()
  })
  plan()
}
