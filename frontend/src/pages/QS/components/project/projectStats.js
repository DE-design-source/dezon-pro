import * as api from '../../api/qsApi'
import { anhUrl_ } from './ProjectImages'
import { projCtx_ } from './projectShell'
import { getState, subscribe, viewKey } from '../../state/store'
import { viewGet, viewPut } from '../../state/bootCache'
import { readToken, readViewAs } from '../../api/http'
import { dashTotals_ } from '../../lib/totals.js'
import { anCount } from '../../lib/lineOwner.js'

/* Số dòng báo giá + tổng tiền bán của từng dự án (nhớ trong phiên, dùng chung mọi trang).
   "Dự án có báo giá" = dự án đã có ít nhất 1 dòng (database chưa có cột đánh dấu đã báo giá, mã báo giá đều trống).
   Cần nhiều dự án: GET /project-stats trả gộp mọi dự án 1 lần; vài dự án (đọc lại sau khi sửa): đọc riêng dòng + dữ liệu rời.
   cu = vừa sửa, số này chờ đọc lại. */
export const statCache = {}
const nccN_ = ls => {
  const m = {}
  ls.forEach(l => { const k = String(l.thuongHieu || '').trim(); if (k) m[k] = (m[k] || 0) + 1 })
  return m
}
const nccOf_ = m => Object.keys(m).sort((a, b) => m[b] - m[a] || a.localeCompare(b, 'vi'))
/* Số của 1 dự án, dùng cho cả đường đọc riêng lẫn đường gộp: ls = dòng, pd = dữ liệu rời (Phần thô, CK báo giá...),
   ex = {cover, nAnh, ncc: tên nhà cung cấp + thương hiệu sản phẩm ghi trên dezon.vn} */
export function buildStat_(x, ls, pd, ex) {
  const nccN = nccN_(ls)   // {thương hiệu: số dòng} - trang Nhà cung cấp hiện số sản phẩm của hãng trong từng dự án
  const ncc = nccOf_(nccN)
  // tên ghi trên dezon.vn thêm sau thương hiệu của dòng báo giá (không có số dòng)
  const low = new Set(ncc.map(n => n.toLowerCase()))
  ex.ncc.forEach(t => {
    const n = String(t || '').trim()
    if (n && !low.has(n.toLowerCase())) { low.add(n.toLowerCase()); ncc.push(n) }
  })
  // an = số dòng bị ẩn giá theo người tạo / NCC (số 0 giả): tong thiếu, nơi hiện phải đánh dấu
  const tinh = p => dashTotals_(ls, projCtx_(p, pd))   // số đủ như Bảng điều khiển (Phần thô, CK báo giá, VAT) - cột trái cộng theo bộ lọc
  return { n: ls.length, tong: ls.reduce((t, l) => t + (Number(l.thanhTienBan) || 0), 0), an: anCount(ls), cover: ex.cover, nAnh: ex.nAnh, ncc, nccN,
    tinh, vat: vatOf_(x), t: tinh(x) }
}
const vatOf_ = x => Number(x.vat) || 0
/* Số đủ của dự án x theo VAT HIỆN TẠI của x (vừa sửa thông tin, danh sách mới về sau bản đệm): VAT khác lúc đếm thì tính lại,
   không phải đọc lại. null = chưa đếm / lỗi */
export function statT_(x) {
  const st = statCache[x.maDA]
  if (!st || st.err) return null
  if (st.vat !== vatOf_(x)) { st.vat = vatOf_(x); st.t = st.tinh(x) }
  return st.t
}
const errStat_ = () => ({ n: 0, tong: 0, err: true, errAt: Date.now() })
const arr_ = v => (Array.isArray(v) ? v : [])
/* Token / công ty "xem như" trong trình duyệt còn đúng phiên của store không (tab khác vừa đăng nhập tài khoản khác thì không) */
const dungPhien_ = () => getState().key === readToken() + '|' + readViewAs()
async function readOne_(x) {
  try {
    const [ls, pd] = await Promise.all([api.getLines(x.maDA), api.getProjData(x.maDA).catch(() => ({}))])
    if (!dungPhien_()) return errStat_()
    const d = pd || {}
    const anh = arr_(d.anhDuAn)
    return buildStat_(x, ls || [], d, { cover: anhUrl_(anh[0]), nAnh: anh.length,
      ncc: arr_(d.nccDezon).map(o => o && o.ten).concat(arr_(d.spDezon).map(o => o && o.thuongHieu)) })
  } catch (e) { return errStat_() }
}
/* Số của dự án x trong bản gộp b (b.r = trả lời của GET /project-stats); dự án vắng mặt = chưa có dòng / ảnh / nhà cung cấp.
   data của dự án đè cài đặt chung của công ty (shared), như GET /projects/:id/data */
function statOf_(b, x) {
  const p = b.r.projects[x.maDA] || {}
  try {
    return buildStat_(x, p.lines || [], { ...b.r.shared, ...p.data }, { cover: p.anh || '', nAnh: p.nAnh || 0, ncc: p.ncc || [] })
  } catch (e) { return errStat_() }
}

/* Bản gộp: hiện ngay số lần trước, tải bản mới ở nền.
   tho  = bản gộp đang dùng {r, at, luot, known, old}: lấy từ bản đệm trình duyệt (old) hoặc máy chủ vừa trả.
   mang = lần gọi máy chủ đang chạy (cùng kiểu, r chưa có) + p = lời hứa xong.
   sua  = mã -> lượt sửa gần nhất; b.luot = lượt lúc gọi: dự án sửa sau lúc gọi thì không lấy số của b.
   tre  = lần gọi đang chạy quá CHAM ms chưa trả lời mà đang hiện số lần trước: báo như chưa cập nhật được, có số mới thì tự hết. */
const VIEW = 'project-stats'
const ERR_RETRY = 30000     // lỗi (mạng / máy chủ bận): sau chừng này lần gọi sau mới đọc lại, không nhớ số 0 cả phiên
const FRESH = 60000         // mở lại trang mà bản gộp cũ hơn thì làm mới ở nền
const CHAM = 10000
const SKEW = 600000         // đồng hồ máy khách lệch máy chủ
let tho = null
let mang = null
let demP = null             // lần đọc bản đệm của phiên này
let hongAt = 0              // lần làm mới gần nhất bị lỗi (0 = không lỗi)
let tre = false
let khoa = null             // khoá bản đệm của phiên này
let choNap = false          // preloadStats() gọi khi chưa biết quyền: chờ
let luot = 0
const sua = new Map()
const nguyen_ = (ma, b) => (sua.get(ma) || 0) <= b.luot
/* Dự án vắng mặt trong bản gộp chỉ coi là "chưa có gì" khi nó đã có lúc gọi; dự án tạo sau đó thì phải đọc */
const co_ = (x, b) => nguyen_(x.maDA, b) && (!!b.r.projects[x.maDA] || daCo_(x, b))
const daCo_ = (x, b) => b.known.has(x.maDA) || !(Date.parse(x.ngayTao) > b.at - SKEW)
/* Dự án của Dezon được chia sẻ (dungChung) cũng có trong bản gộp (máy chủ cắt theo phần chia sẻ như khi đọc riêng): xử lý như dự án
   thường, vắng mặt = chưa có gì */
const have_ = m => { const st = statCache[m]; return !!st && !st.cu && (!st.err || Date.now() - (st.errAt || 0) < ERR_RETRY) }

/* Việc đang chờ: jobs = mã -> {x, subs (người chờ), running, gop (chờ lần gộp đang chạy), luot}; queue = mã chưa bắt đầu đọc.
   Nhiều trang cùng xin 1 mã thì chỉ đọc 1 lần. Hàng chờ quá BULK_MIN mã -> 1 lần đọc gộp, còn lại đọc riêng từng dự án. */
const BULK_MIN = 3
/* Đọc riêng tối đa chừng này dự án cùng lúc: công ty được chia sẻ hàng trăm dự án Dezon mà gửi hết một lần thì trình duyệt
   từ chối (ERR_INSUFFICIENT_RESOURCES) và các dự án đó báo lỗi số liệu */
const MAX_ONE = 6
let dangDoc = 0
const jobs = new Map()
let queue = []
let gen = 0   // tăng khi đổi tài khoản / công ty / quyền: kết quả đang tải của phiên cũ bỏ hết
const bao_ = w => { try { w.fn() } catch (e) { /* trang chờ đã đóng */ } if (w.left <= 0) w.done() }
/* Việc của mã ma đã có số: ghi người chờ vào wake (báo 1 lần sau khi xong cả lượt) */
function xong_(ma, wake) {
  const j = jobs.get(ma)
  if (!j) return
  jobs.delete(ma)
  j.subs.forEach(w => { w.left--; wake.add(w) })
}
/* Lấp số từ bản gộp b cho mọi dự án + việc đang chờ. moi: b vừa về từ máy chủ, thay cả số đang có; không thì chỉ lấp chỗ trống */
function ap_(b, moi) {
  const wake = new Set(), da = new Set()
  const lay = x => {
    const ma = x.maDA, st = statCache[ma]
    if (da.has(ma) || !co_(x, b)) return
    da.add(ma)
    if (moi || !st || st.err) statCache[ma] = statOf_(b, x)
  }
  jobs.forEach(j => lay(j.x))
  ;(getState().projects || []).forEach(lay)
  da.forEach(ma => xong_(ma, wake))
  queue = queue.filter(ma => jobs.has(ma))
  wake.forEach(bao_)
}
/* Đọc bản đệm 1 lần mỗi phiên, dùng khi máy chủ chưa trả */
function docDem_(k) {
  if (!k || tho) return Promise.resolve()
  if (!demP) {
    const g = gen
    demP = viewGet(VIEW, k).then(c => {
      if (g !== gen || tho || viewKey() !== k || !c || !c.data.projects) return
      tho = { r: c.data, at: c.savedAt, luot: 0, known: new Set(), old: true }
      ap_(tho, false)
      notify_()
    }).catch(() => undefined)
  }
  return demP
}
/* Gọi máy chủ lấy bản gộp mới (đang gọi thì dùng chung), song song với đọc bản đệm. Số đang hiện giữ nguyên tới khi có số mới */
function lamMoi_() {
  if (mang) return
  const g = gen, k = viewKey()
  const b = mang = { r: null, at: Date.now(), luot, known: new Set([...jobs.keys()].concat((getState().projects || []).map(x => x.maDA))) }
  const dem = docDem_(k)
  b.ctl = new AbortController()
  const t = setTimeout(() => { if (mang === b) { tre = true; if (tho) notify_() } }, CHAM)
  api.getProjectStats(b.ctl.signal).catch(() => null).then(async r => {
    clearTimeout(t)
    const ok = !!(r && r.projects) && dungPhien_()
    if (!ok) await dem   // có số lần trước thì hiện số đó, không báo lỗi trước
    if (g !== gen || mang !== b || khop_()) return   // quyền đổi giữa chừng: khop_ đã bỏ hết, trang tự xin lại; Thử lại: đã có lượt gọi khác
    mang = null
    tre = false
    if (ok) {
      b.r = r
      tho = b
      hongAt = 0
      if (k && viewKey() === k) viewPut(VIEW, k, r)
      ap_(b, true)
    } else hongAt = Date.now()
    const wake = new Set()
    jobs.forEach((j, ma) => {
      if (!j.gop) return
      j.gop = j.running = false
      if (ok || !nguyen_(ma, b)) { queue.push(ma); return }   // dự án mới tạo / vừa sửa: đọc lượt sau
      statCache[ma] = errStat_()
      xong_(ma, wake)
    })
    wake.forEach(bao_)
    pump_()
    notify_()
  })
}
const canMoi_ = () => (!tho || tho.old || Date.now() - tho.at > FRESH) && Date.now() - hongAt >= ERR_RETRY
function pump_() {
  if (queue.length > BULK_MIN) {
    if (mang) return   // lượt gộp đang chạy xong thì gọi tiếp
    lamMoi_()
    queue.forEach(ma => { const j = jobs.get(ma); j.running = j.gop = true })
    queue = []
  }
  const g = gen
  while (queue.length && dangDoc < MAX_ONE) {
    const ma = queue.shift(), j = jobs.get(ma)
    if (!j) continue
    dangDoc++
    j.running = true
    j.luot = luot
    readOne_(j.x).then(st => {
      dangDoc--
      if (g !== gen || jobs.get(ma) !== j) { pump_(); return }
      if (!nguyen_(ma, j)) { j.running = false; queue.push(ma); pump_(); return }   // sửa giữa lúc đọc: đọc lại rồi mới báo
      statCache[ma] = st
      const wake = new Set()
      xong_(ma, wake)
      wake.forEach(bao_)
      pump_()
    })
  }
}
/* Đếm các dự án của list chưa có trong statCache; onOne() gọi mỗi khi có thêm số (đọc gộp: 1 lần cho mọi dự án).
   Trả Promise xong khi đủ hoặc khi huỷ. opts.signal (AbortSignal): huỷ = thôi chờ, mã chưa bắt đầu đọc mà không ai cần nữa thì bỏ.
   Danh sách lớn mà bản gộp đã cũ: làm mới ở nền, xong thì báo qua onStatsReset. */
export function loadStats_(list, onOne, opts) {
  const sig = opts && opts.signal
  if (sig && sig.aborted) return Promise.resolve()
  khop_()
  const need = new Map()
  let lap = false
  ;(list || []).forEach(x => {
    if (!x || !x.maDA || have_(x.maDA)) return
    if (tho && co_(x, tho)) { statCache[x.maDA] = statOf_(tho, x); lap = true } else need.set(x.maDA, x)
  })
  if (tho && (list || []).length > BULK_MIN && canMoi_()) lamMoi_()
  if (lap && onOne) onOne()
  if (!need.size) return Promise.resolve()
  return new Promise(resolve => {
    const mine = []
    const stop = () => {
      const drop = new Set()
      mine.forEach(j => {
        j.subs.delete(w)
        if (!j.subs.size && !j.running && jobs.get(j.x.maDA) === j) { jobs.delete(j.x.maDA); drop.add(j.x.maDA) }
      })
      if (drop.size) queue = queue.filter(m => !drop.has(m))
      resolve()
    }
    const w = { left: need.size, fn: onOne, done: () => { if (sig) sig.removeEventListener('abort', stop); resolve() } }
    need.forEach((x, ma) => {
      let j = jobs.get(ma)
      if (!j) {
        j = { x, subs: new Set(), running: false, gop: false }
        jobs.set(ma, j)
        if (mang && nguyen_(ma, mang) && daCo_(x, mang)) j.running = j.gop = true; else queue.push(ma)
      } else j.x = x   // danh sách dự án vừa nạp lại
      j.subs.add(w)
      mine.push(j)
    })
    if (sig) sig.addEventListener('abort', stop, { once: true })
    pump_()
  })
}
/* Nạp trước (gọi ngay sau đăng nhập, chưa cần danh sách dự án): bản thô giữ ở tho, có danh sách dự án là lấp số luôn */
export function preloadStats() {
  try {
    khop_()
    choNap = !viewKey()
    if (!choNap && canMoi_()) lamMoi_()
  } catch (e) { /* nạp trước hỏng thì trang tự đọc khi mở */ }
}
/* Số đã đếm của 1 dự án không còn đúng (vừa sửa xong), kể cả số đang đọc dở: lần xin sau đọc lại, trong lúc đó vẫn hiện số cũ;
   không báo các trang */
export function dropStat_(ma) {
  if (!ma) return
  sua.set(ma, ++luot)
  const st = statCache[ma]
  if (st && st.err) delete statCache[ma]; else if (st) st.cu = true
}
/* Dòng báo giá của các dự án vừa đổi (Ghi danh / Thêm vào bóc tách): bỏ số đã đếm rồi báo trang đang mở (Nhà cung cấp,
   Danh sách dự án) đếm lại - tab "Dự án đang dùng", chip Nhà cung cấp cập nhật ngay. Số vừa làm mới ở nền cũng báo qua đây */
const resetSubs = new Set()
export function onStatsReset(fn) { resetSubs.add(fn); return () => { resetSubs.delete(fn) } }
function notify_() { resetSubs.forEach(fn => fn()) }
export function resetStats(maDAs) {
  ;(maDAs || []).forEach(dropStat_)
  notify_()
}
/* Dòng của dự án ma vừa đổi trong store (Bóc tách): bỏ số đã đếm; chỉ báo các trang khi có số để bỏ (gõ liên tiếp báo 1 lần) */
export const lineChanged_ = ma => { if (statCache[ma] && !statCache[ma].cu) resetStats([ma]); else dropStat_(ma) }
/* Số dự án của list đọc lỗi (số 0 giả: nơi hiện phải báo lỗi) + nút "Thử lại": đọc lại ngay, không chờ ERR_RETRY */
export const statErr_ = list => (list || []).reduce((n, x) => n + (statCache[x.maDA] && statCache[x.maDA].err ? 1 : 0), 0)
export function retryStats_() {
  const cu = hongAt
  hongAt = 0
  Object.keys(statCache).filter(m => statCache[m].err).forEach(dropStat_)
  // lượt gọi bị treo: bỏ, gọi lượt mới (việc đang chờ bản gộp nhận số của lượt mới)
  const treo = tre && mang
  if (treo) { mang = null; tre = false; treo.ctl.abort() }
  if ((cu || treo) && tho) lamMoi_()
  notify_()
}
/* Đang hiện số lần trước mà làm mới bị lỗi / máy chủ chậm trả lời -> câu báo cho người dùng; '' = không có gì phải báo */
export function statOld_() {
  if (!tho || !(hongAt || tre)) return ''
  const d = new Date(tho.at), p = n => String(n).padStart(2, '0')
  return 'Số lưu lúc ' + p(d.getHours()) + ':' + p(d.getMinutes()) + ' ' + p(d.getDate()) + '/' + p(d.getMonth() + 1) + ', chưa cập nhật được'
}

/* Số theo quyền của phiên cũ bỏ hết, người đang chờ được báo để vẽ lại */
function boHet_() {
  gen++
  tho = mang = demP = khoa = null
  hongAt = 0
  tre = false
  queue = []
  sua.clear()
  Object.keys(statCache).forEach(m => { delete statCache[m] })
  const wait = new Set()
  jobs.forEach(j => j.subs.forEach(w => wait.add(w)))
  jobs.clear()
  wait.forEach(w => { w.left = 0; bao_(w) })
}
/* Cùng phiên mà mục bị bỏ theo quyền đổi (khoá bản đệm đổi): số đang có theo quyền cũ -> bỏ, báo trang xin lại. Trả true khi vừa bỏ */
function khop_() {
  const k = viewKey()
  if (!k || k === khoa) return false
  const doi = khoa !== null
  if (doi) boHet_()
  khoa = k
  if (doi) notify_()
  return doi
}
/* Đăng xuất, đổi tài khoản, đổi công ty đang xem (S.key = token|công ty xem): bỏ hết. Danh sách dự án vừa nạp: lấp số từ bản gộp
   đã có trước khi trang vẽ */
let seen = getState()
subscribe(() => {
  const S = getState(), cu = seen
  seen = S
  if (S.key !== cu.key) boHet_()
  if (S.accessVer !== cu.accessVer) khop_()
  if (tho && S.projects !== cu.projects) ap_(tho, false)
  if (choNap && viewKey()) { choNap = false; Promise.resolve().then(preloadStats) }
})
