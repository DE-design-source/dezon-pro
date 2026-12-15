/* Tổng quan Mua hàng: gom thông tin mua hàng của 3 bộ phận về 1 danh sách chung, chỉ đọc.
   - QS: đơn mua hàng + phiếu đề xuất CK / TT của mọi bản nháp, máy chủ trả gộp 1 lần (GET /purchase-overview).
   - Quản lý thiết kế (kind design) / Quản lý dự án (kind construction): purchaseItems trong công việc của mọi dự án
     (GET /delivery/purchase-items?kind=); bước quy trình lấy theo task.purchaseFlow || PO_STAGES.
   Mỗi nguồn tải riêng: lỗi / thiếu quyền ở 1 nguồn không chặn nguồn khác. Tiền luôn quy về đồng (delivery ghi triệu);
   value = null: tài khoản không được xem tiền của phiếu (máy chủ che, an: ['von'] hoặc ['chu']).
   Mở trang hiện ngay: kết quả lần trước nhớ trong bộ nhớ (hub) và IndexedDB (bootCache viewGet / viewPut), rồi tải bản mới ở nền. */
import { request, enc } from '../QS/api/http'
import { anTong_, anDong_ } from '../QS/lib/purchase'
import { getState, subscribe, viewKey, sessionMoved } from '../QS/state/store'
import { cacheKey, viewGet, viewPut } from '../QS/state/bootCache'
import { canTab } from '../../services/workSession'
import { can } from '../../services/accessService'
import { PO_STAGES } from '../../data/quanLyThietKeData'
import { poCalc } from '../QuanLyThietKe/components/PoDetailFields'

export const SOURCES = [
  { key: 'qs', label: 'QS', page: '/qs', pageLabel: 'QS', openTab: 'muahang' },
  { key: 'tk', label: 'Thiết kế', page: '/quan-ly-thiet-ke', pageLabel: 'Quản lý thiết kế', kind: 'design', tab: 'thietke', openTab: 'tiendo' },
  { key: 'da', label: 'Dự án', page: '/du-an', pageLabel: 'Quản lý dự án', kind: 'construction', tab: 'thicong', openTab: 'tiendo' },
]
export const SRC = Object.fromEntries(SOURCES.map(s => [s.key, s]))

/* Nhóm trạng thái chung (lọc + thống kê); nhãn gốc của từng nguồn giữ ở r.stLabel */
export const GROUPS = [
  { key: 'cho', label: 'Chờ duyệt' },
  { key: 'xuly', label: 'Đang xử lý' },
  { key: 'dat', label: 'Đã đặt hàng' },
  { key: 'xong', label: 'Hoàn tất' },
  { key: 'huy', label: 'Từ chối / huỷ' },
]
export const GRP = Object.fromEntries(GROUPS.map(g => [g.key, g]))

const QS_PO_GRP = { 'Chờ duyệt': 'cho', 'Đã duyệt': 'xuly', 'Đã đặt hàng': 'dat', 'Đã nhận hàng': 'xong', 'Từ chối': 'huy' }
const QS_DX_GRP = { 'Chờ duyệt': 'cho', 'Đã duyệt': 'xong', 'Từ chối': 'huy' }
const DX_TEN = { ck: 'Đề xuất chiết khấu', tt: 'Đề xuất thanh toán' }

/* Địa chỉ mở đúng phiếu (r.link): QS đọc ở state/qsLink.js, Thiết kế / Dự án đọc ở GanttTab.jsx */
const qsLink = (maDA, key, ma) => '/qs?da=' + enc(maDA) + '&tab=muahang' + (ma ? '&' + key + '=' + enc(ma) : '')
const deliveryLink = (s, t, it) => s.page + '?da=' + enc(t.projectId) + '&cv=' + enc(t.taskId) + '&don=' + enc(it.id) + '#tiendo'

const errMsg = e => (e && e.message) || 'Lỗi không rõ'

/* Gom theo mã dự án, giữ thứ tự máy chủ trả */
function byProject(list) {
  const m = new Map()
  ;(list || []).forEach(x => { if (m.has(x.maDA)) m.get(x.maDA).push(x); else m.set(x.maDA, [x]) })
  return m
}

/* Trả lời của máy chủ đủ khoá chưa; thiếu thì coi là lỗi, không vẽ thành 0 phiếu */
const full = (s, d) => !!d && (s.key === 'qs' ? [d.orders, d.proposals, d.projects] : [d.tasks]).every(Array.isArray)

/* ov.projects: dự án có phiếu mà người xem thấy, đúng thứ tự GET /projects; ov.soDuAn: tổng số dự án người xem thấy */
function rowsQs(ov) {
  const orders = byProject(ov.orders), proposals = byProject(ov.proposals)
  const rows = []
  ov.projects.forEach(p => {
    const project = [p.ten || p.maDA, p.tenBanNhap].filter(Boolean).join(' · ')
    ;(orders.get(p.maDA) || []).forEach(o => rows.push({
      id: 'qs-po-' + o.maDon, src: 'qs', kind: 'Đơn mua hàng', code: o.maDon, project, link: qsLink(p.maDA, 'po', o.maDon),
      title: o.hangMuc || '', supplier: o.ncc || '', value: anTong_(o) ? null : Number(o.tongCong) || 0, date: o.ngayGui || '', dateLabel: 'Ngày gửi',
      grp: QS_PO_GRP[o.trangThai] || 'xuly', stLabel: o.trangThai || '—', owner: o.nguoiGui || '', dept: o.phongBan || '', note: o.ghiChu || '',
      count: Number(o.soSP) || (o.items || []).length,
      items: (o.items || []).map(x => ({ name: x.ten, sub: [x.thuongHieu, x.khuVuc].filter(Boolean).join(' · '), qty: x.sl, unit: x.dvt, value: anDong_(x, 'thanhTien') ? null : x.thanhTien })),
    }))
    ;(proposals.get(p.maDA) || []).forEach(d => rows.push({
      id: 'qs-dx-' + d.ma, src: 'qs', kind: DX_TEN[d.loai] || 'Đề xuất', code: d.ma, project: d.project || project, link: qsLink(p.maDA, 'dx', d.ma),
      title: d.hangMuc || '', supplier: d.supplier || '', value: anTong_(d) ? null : Number(d.total) || 0, date: d.at || '', dateLabel: 'Ngày gửi',
      grp: QS_DX_GRP[d.status] || 'cho', stLabel: d.status || '—', owner: d.requester || '', dept: d.phongBan || '', note: d.ghiChu || '',
      count: Number(d.soDong) || (d.items || []).length,
      items: (d.items || []).map(x => ({ name: x.ten, sub: [x.thuongHieu, x.phong, x.ngay].filter(Boolean).join(' · '), qty: x.sl, unit: x.dvt, value: anDong_(x, 'thanhTien') ? null : x.thanhTien })),
    }))
  })
  return { rows, projects: Number(ov.soDuAn) || ov.projects.length }
}

function rowsDelivery(s, r) {
  const rows = []
  r.tasks.forEach(t => {
    const flow = Array.isArray(t.purchaseFlow) && t.purchaseFlow.length ? t.purchaseFlow : PO_STAGES
    ;(t.purchaseItems || []).forEach(it => {
      const st = flow.find(f => f.key === it.stage) || null
      const c = poCalc(it, st)
      const grp = st && st.closed ? 'huy' : st && st.received ? 'xong' : st && st === flow[0] ? 'cho' : 'xuly'
      rows.push({
        id: s.key + '-' + t.projectId + '-' + t.taskId + '-' + it.id, src: s.key, kind: 'Yêu cầu mua hàng', code: it.code || '', project: t.project || '',
        link: deliveryLink(s, t, it), title: it.item || '', task: t.task || '', supplier: it.supplier || '', value: (Number(it.value) || 0) * 1e6,
        date: it.due || '', dateLabel: 'Ngày cần hàng', grp, stLabel: (st && st.label) || it.stage || '—',
        level: grp === 'huy' || grp === 'xong' ? null : c.level, levelLabel: grp === 'huy' || grp === 'xong' ? '' : c.status || '',
        fromToday: c.fromToday, owner: [].concat(it.buyer || it.owner || []).join(', '), dept: it.dept || '', note: it.note || '',
        qty: it.qty || '', payment: it.payment || '', group: it.productGroup || '',
      })
    })
  })
  return { rows, projects: r.projects || 0 }
}

const RANK = Object.fromEntries(GROUPS.map((g, i) => [g.key, i]))

/* ---------- Kho số liệu của trang ----------
   hub = {k, at: {nguồn: {data, savedAt, rows, projects}}, err: {nguồn: câu lỗi lần tải gần nhất}, busy, doneAt}; k = hubKey() lúc tải.
   data = nguyên văn máy chủ trả (phần duy nhất ghi IndexedDB); rows dựng lại từ data nên mức gấp / số ngày còn lại tính theo hôm nay.
   Người dùng hub phải so hub.k với hubKey() hiện tại: khác = số của phiên / công ty / quyền khác, không được vẽ. */
const VIEW = 'purchase-hub'
let hub = null
const subs = new Set()
export const subscribeHub = fn => { subs.add(fn); return () => subs.delete(fn) }
export const hubSnap = () => hub
const setHub = h => { hub = h; subs.forEach(fn => fn()) }

/* Khoá của số đang vẽ. Chưa biết quyền (viewKey() null): '?' + phiên, chỉ dùng trong lúc mở trang, không đọc / ghi bản đệm.
   MOVED: tab khác vừa đổi công ty đang xem / tài khoản nên số tải về không phải của công ty ghi trên khung: không tải, không vẽ */
const isTemp = k => k[0] === '?'
export const MOVED = '!'
export const MOVED_MSG = 'Công ty đang xem đã đổi ở tab khác, tải lại trang'
export const hubKey = () => (sessionMoved() ? MOVED : viewKey() || '?' + cacheKey(getState().key))
/* Nguồn tài khoản không được xem, vd 'tk,da' */
export const offKeys = () => SOURCES.filter(s => s.tab && !canTab(s.tab)).map(s => s.key).join(',')
const isOff = (off, key) => off.split(',').indexOf(key) >= 0

const SLOW_MS = 10000   // quá chừng này chưa trả lời mà đang vẽ số lần trước: báo như chưa cập nhật được
const pack = (s, data, savedAt) => ({ data, savedAt, ...(s.key === 'qs' ? rowsQs(data) : rowsDelivery(s, data)) })
async function fetchSrc(s, signal) {
  const d = await (s.key === 'qs' ? request('GET', '/purchase-overview', { signal }) : request('GET', '/delivery/purchase-items', { query: { kind: s.kind }, signal }))
  if (!full(s, d)) throw new Error('Máy chủ trả thiếu dữ liệu, thử tải lại sau ít phút')
  return pack(s, d, Date.now())
}

/* Phiếu của mọi nguồn được xem: phiếu còn mở lên trước (Chờ duyệt -> Đang xử lý -> Đã đặt -> Hoàn tất -> Từ chối / huỷ), cùng nhóm thì ngày mới trước */
export function hubRows(at, off) {
  const rows = [].concat(...SOURCES.filter(s => at && at[s.key] && !isOff(off, s.key)).map(s => at[s.key].rows))
  return rows.sort((a, b) => RANK[a.grp] - RANK[b.grp] || String(b.date).localeCompare(String(a.date)))
}
/* -> {nguồn: {state, msg, savedAt, projects}}; state: 'off' không có quyền | 'load' chưa có số, đang tải | 'ok' | 'old' có số lần trước nhưng
   lần tải gần nhất lỗi / quá SLOW_MS chưa xong | 'err' lỗi, không có số */
export function hubSrc(h, off) {
  return Object.fromEntries(SOURCES.map(s => {
    if (isOff(off, s.key)) return [s.key, { state: 'off', msg: 'Tài khoản chưa có quyền vào ' + s.pageLabel }]
    const v = h && h.at[s.key], msg = (h && h.err[s.key]) || ''
    if (v) return [s.key, { state: msg ? 'old' : 'ok', msg, savedAt: v.savedAt, projects: v.projects }]
    return [s.key, !msg && (!h || h.busy) ? { state: 'load', msg: '' } : { state: 'err', msg: msg || 'Chưa tải xong' }]
  }))
}

/* Tải bản mới của mọi nguồn vào hub, không ném lỗi. Đang tải đúng khoá + quyền đó thì dùng chung lượt đang chạy.
   Nguồn chưa có số: xong nguồn nào hiện nguồn đó; nguồn đang có số cũ: thay một lượt khi đủ nguồn.
   Quá SLOW_MS: lời hứa trả về coi như xong, nguồn nào về thì hiện nguồn đó, gọi lại thì bỏ lượt đang treo và tải lượt mới. */
let run = null
export function loadPurchaseHub() {
  const k = hubKey(), off = offKeys()
  if (k === MOVED) {
    if (!hub || hub.k !== k) setHub({ k, at: {}, err: Object.fromEntries(SOURCES.map(s => [s.key, MOVED_MSG])), busy: false, doneAt: 0 })
    return Promise.resolve()
  }
  if (run && run.k === k && run.off === off && !run.slow) return run.p
  if (run) run.ctl.abort()
  const me = run = { k, off, slow: false, onSlow: null, ctl: new AbortController() }
  me.p = new Promise(res => {
    const t = setTimeout(() => { me.slow = true; if (me.onSlow) me.onSlow(); res() }, SLOW_MS)
    refresh(me).finally(() => { clearTimeout(t); if (run === me) run = null; res() })
  })
  return me.p
}
async function refresh(me) {
  const { k, off } = me
  const need = SOURCES.filter(s => !isOff(off, s.key))
  const live = () => run === me && hubKey() === k && !!hub && hub.k === k
  let at = hub && hub.k === k ? hub.at : {}
  if (Object.keys(at).some(x => isOff(off, x))) at = Object.fromEntries(Object.entries(at).filter(([x]) => !isOff(off, x)))
  // câu lỗi lần trước giữ tới khi có kết quả mới, trừ nguồn chưa có số (vẽ là đang tải)
  const was = hub && hub.k === k ? hub.err : {}
  setHub({ k, at, err: Object.fromEntries(Object.entries(was).filter(([x]) => at[x])), busy: true, doneAt: 0 })

  const recalled = !isTemp(k) && need.some(s => !at[s.key]) ? recall() : null
  const fresh = {}, err = {}
  me.onSlow = () => {
    if (!live()) return
    const cho = need.filter(s => !fresh[s.key] && !err[s.key] && hub.at[s.key]).map(s => [s.key, 'Máy chủ trả lời chậm'])
    setHub({ ...hub, at: { ...hub.at, ...fresh }, err: { ...hub.err, ...Object.fromEntries(Object.keys(fresh).map(x => [x, ''])), ...err, ...Object.fromEntries(cho) } })
  }
  await Promise.all(need.map(async s => {
    let v = null, e = null
    try { v = await fetchSrc(s, me.ctl.signal) } catch (x) { e = x }
    await recalled   // bản đệm đọc xong trước: không để số cũ đè số mới hay sống lại sau khi máy chủ từ chối
    if (!live()) return
    if (v) {
      fresh[s.key] = v
      if (me.slow || !hub.at[s.key]) setHub({ ...hub, at: { ...hub.at, [s.key]: v }, err: { ...hub.err, [s.key]: '' } })
      return
    }
    err[s.key] = errMsg(e)
    const denied = !!e && (e.status === 403 || e.status === 401)   // không còn quyền: bỏ số cũ ngay, cả trong bản đệm
    if (denied && !isTemp(k)) viewPut(VIEW, k, null)
    if (denied || !hub.at[s.key]) {
      setHub({ ...hub, at: Object.fromEntries(Object.entries(hub.at).filter(([x]) => x !== s.key)), err: { ...hub.err, [s.key]: err[s.key] } })
    }
  }))
  if (!live()) { if (run === me && hub) setHub({ ...hub, busy: false }); return }   // vẽ lại để trang thấy khoá đã đổi
  setHub({ k, at: { ...hub.at, ...fresh }, err, busy: false, doneAt: Date.now() })
  if (!isTemp(k) && need.every(s => fresh[s.key])) {
    viewPut(VIEW, k, Object.fromEntries(need.map(s => [s.key, { data: fresh[s.key].data, savedAt: fresh[s.key].savedAt }])))
  }

  async function recall() {
    const c = await viewGet(VIEW, k)
    if (!c || !live()) return
    const old = {}
    need.forEach(s => {
      const x = c.data[s.key]
      if (hub.at[s.key] || !x || !full(s, x.data)) return
      try { old[s.key] = pack(s, x.data, x.savedAt || c.savedAt) } catch (e) { /* bản đệm hỏng: chờ bản mới */ }
    })
    if (Object.keys(old).length) setHub({ ...hub, at: { ...hub.at, ...old } })
  }
}

/* Đăng xuất / hết phiên: không giữ số của phiên cũ trong bộ nhớ */
if (typeof window !== 'undefined') {
  window.addEventListener('dezon:auth', e => { if (e.detail && e.detail.state === 'login' && hub) setHub(null) })
}

/* Chờ biết phiên + quyền (GET /access/me) để có khoá bản đệm; quá 15 giây thì thôi */
const knownKey = () => new Promise(res => {
  if (viewKey()) { res(true); return }
  const end = ok => { clearTimeout(t); un(); res(ok) }
  const un = subscribe(() => { if (viewKey()) end(true) })
  const t = setTimeout(() => end(false), 15000)
})
/* Nạp trước khi người dùng chưa mở trang Mua hàng: vào bộ nhớ + bản đệm. Không ném lỗi; đang tải hoặc vừa tải trong 1 phút thì bỏ qua */
export async function preloadPurchase() {
  try {
    if (!(await knownKey()) || !can('muahang', 'main')) return
    if (hub && hub.k === hubKey() && (hub.busy || Date.now() - hub.doneAt < 60000)) return
    await loadPurchaseHub()
  } catch (e) { /* nạp trước hỏng: mở trang sẽ tải lại */ }
}
