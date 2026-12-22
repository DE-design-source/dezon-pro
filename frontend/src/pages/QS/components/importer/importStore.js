/* Trạng thái tab Nhập dữ liệu, giữ ở cấp module (như S._pending / S._sessionAdded / S._impLoai của bản gốc, PUB/nhap.js).
   Rời /qs rồi quay lại vẫn còn form đang gõ, danh sách chờ và danh sách "vừa nhập" (PLAN 1.5: tab này giữ form chưa lưu).
   Đổi tài khoản / công ty đang xem hoặc đăng xuất thì xoá sạch, như tải lại trang ở bản gốc. */
import { useSyncExternalStore } from 'react'
import { getState as qsGet, subscribe as qsSub, viewAsNcc_ } from '../../state/store'
import * as api from '../../api/qsApi'
import { chuanNganh_ } from '../../lib/productFields'
import { chuanNode_, nodeName } from '../../lib/tree'
import { impHideLabel } from '../products/list/spItems'

let formSeq = 0
let pendSeq = 0
/* Super đang nhập hộ 1 nhà cung cấp (viewAsNcc_): Thương hiệu + Nhà cung cấp điền sẵn = tên công ty đó, sửa được; công ty khác -> {} */
const NCC_LB = ['THƯƠNG HIỆU', 'NHÀ CUNG CẤP']
export function nccMacDinh_() {
  const c = viewAsNcc_(), d = {}
  if (c) NCC_LB.forEach(lb => { if (!impHideLabel(lb)) d[lb] = c.ten })
  return d
}
export function emptyForm_() {
  // ghi.ds = danh sách mã dự án ghi danh; null = theo dự án đang mở (bản gốc chọn sẵn S.cur lúc vẽ form)
  return { seq: ++formSeq, vals: nccMacDinh_(), imgMain: '', imgList: [], combo: [], varRows: [], ghi: { on: false, ds: null, qty: '1' } }
}
function initial(key) {
  return {
    key,
    loai: 'sp',
    form: emptyForm_(),
    pending: [],
    sessionAdded: [],
    pendEdit: null,
    committing: false,
    commitText: '',
    imgUploading: 0,
    bulk: { products: [], headers: [], nganh: '', res: null, msg: null, ver: 0, fileSeq: 0, ghi: { on: false, ds: null, qty: '1' } },
    // Số công tác đang chờ lưu của form Phần thô (importer/pt, Batch 3B ghi vào đây) -> cảnh báo rời trang như S._ctPending
    ctPendingN: 0,
  }
}

/* Giữ qua TẢI LẠI TRANG (localStorage, theo tài khoản + công ty đang xem): ngành đang chọn, form đang gõ, danh sách chờ lưu,
   danh sách "vừa nhập". Không giữ: bảng xem trước nhập file (có thể rất lớn), trạng thái đang lưu / đang tải ảnh.
   Ảnh tạm data: (chưa tải xong) bị bỏ khi ghi. Đầy bộ nhớ trình duyệt thì thôi không ghi, trang vẫn chạy như cũ. */
const LS_ = key => 'qs_imp_' + key
const noData_ = v => (typeof v === 'string' && v.indexOf('data:') === 0 ? '' : v)
function snap_(s) {
  const f = s.form || {}
  return { v: 1, loai: s.loai, pending: s.pending, pendAt: s.pendAt || 0, sessionAdded: s.sessionAdded,
    form: { ...f, imgMain: noData_(f.imgMain), imgList: (f.imgList || []).filter(x => noData_(x)), varRows: (f.varRows || []).map(r => ({ ...r, anh: noData_(r.anh) })) } }
}
/* Dòng chờ lưu từ trước khi Sơn nước chuyển sang ngành son2: đổi ngành cũ 'son' và đề mục ghi danh 3.2.2.1 về mã đang dùng */
const NG_LB = 'NGÀNH HÀNG'
const doiNg_ = (o, k) => (o && o[k] && chuanNganh_(o[k]) !== o[k] ? { ...o, [k]: chuanNganh_(o[k]) } : o)
function pendChuan_(it) {
  if (!it || typeof it !== 'object') return it
  const r = { ...doiNg_(it, 'nganh') }
  if (r.data) r.data = doiNg_(r.data, NG_LB)
  if (r.prod) { r.prod = { ...doiNg_(r.prod, '_nganh') }; if (r.prod._raw) r.prod._raw = doiNg_(r.prod._raw, NG_LB) }
  const g = r.ghi && r.ghi.prod
  if (g && chuanNode_(g.nhom) !== g.nhom) {
    const ten = nodeName(g.nhom)
    r.ghi = { ...r.ghi, prod: { ...g, nhom: chuanNode_(g.nhom), ...(g.hangMuc ? { hangMuc: ten } : {}), ...(g.loai ? { loai: ten } : {}) } }
  }
  return r
}
function restore_(key) {
  if (!key) return null
  try {
    const j = JSON.parse(localStorage.getItem(LS_(key)) || 'null')
    if (!j || j.v !== 1) return null
    const s = initial(key)
    if (j.loai) s.loai = chuanNganh_(j.loai)
    if (Array.isArray(j.pending)) s.pending = j.pending.map(pendChuan_)
    s.pendAt = Number(j.pendAt) || 0
    if (Array.isArray(j.sessionAdded)) s.sessionAdded = j.sessionAdded
    if (j.form && typeof j.form === 'object') s.form = { ...emptyForm_(), ...j.form, seq: ++formSeq }
    // uid dòng chờ khôi phục: đặt bộ đếm cao hơn để dòng mới không trùng uid
    s.pending.forEach(x => { const n = Number(String(x.uid || '').slice(1)); if (n > pendSeq) pendSeq = n })
    return s
  } catch (e) { return null }
}
let saveT = null
function saveNow_() {
  clearTimeout(saveT); saveT = null
  try { localStorage.setItem(LS_(S.key), JSON.stringify(snap_(S))) } catch (e) { /* đầy / bị chặn: bỏ qua */ }
}
function saveSoon_() {
  if (!S.key) return
  clearTimeout(saveT)
  saveT = setTimeout(saveNow_, 400)
}
/* Sắp đổi công ty đang xem: ghi ngay phần còn chờ 400 ms, không thì đổi khoá là mất lần sửa cuối */
export function impFlush_() { if (S.key && saveT) saveNow_() }

let S = initial('')
const subs = new Set()
export function impGet() { return S }
export function impSet(patch) {
  const old = S.pending
  S = { ...S, ...(typeof patch === 'function' ? patch(S) : patch) }
  if (S.pending !== old) S.pendAt = Date.now()
  subs.forEach(fn => fn())
  saveSoon_()
  syncSoon_()
}

/* Đồng bộ danh sách chờ lên máy chủ theo tài khoản (phiếu IT #60, /api/v1/import-drafts): đăng nhập máy khác vẫn thấy.
   Mở trang: bản máy chủ mới hơn bản trong trình duyệt thì lấy bản máy chủ, ngược lại đẩy bản trong trình duyệt lên.
   Sau đó mỗi lần danh sách đổi thì ghi đè lên máy chủ (gom 1,5 giây). Lỗi mạng: bỏ qua, bản trong trình duyệt vẫn còn. */
let draftKey = '', draftReady = false, lastSynced = null, syncT = null
function syncSoon_() {
  if (!S.key || !draftReady || draftKey !== S.key || S.pending === lastSynced) return
  clearTimeout(syncT)
  syncT = setTimeout(() => {
    const p = S.pending, k = S.key
    if (p === lastSynced || k !== draftKey) return
    api.saveImportDraft(p).then(() => { if (S.key === k && S.pending === p) lastSynced = p }, () => { /* mạng lỗi: lần đổi sau thử lại */ })
  }, 1500)
}
function loadDraft_(key) {
  draftKey = key; draftReady = false; lastSynced = null
  if (!key) return
  api.getImportDraft().then(r => {
    if (S.key !== key) return
    const items = (Array.isArray(r && r.items) ? r.items : []).map(pendChuan_)
    const at = r && r.updatedAt ? Date.parse(r.updatedAt) || 0 : 0
    if (items.length && at > (S.pendAt || 0)) {
      S = { ...S, pending: items, pendAt: at }
      lastSynced = S.pending
      subs.forEach(fn => fn())
      saveSoon_()
    } else if (!items.length && !(S.pending || []).length) lastSynced = S.pending
    draftReady = true
    syncSoon_()
  }, () => { if (S.key === key) { draftReady = true; syncSoon_() } })
}
export function impForm(fn) { impSet(s => ({ form: { ...s.form, ...fn(s.form) } })) }
function subscribe(fn) { subs.add(fn); return () => subs.delete(fn) }
export function useImp(sel) {
  return useSyncExternalStore(subscribe, () => sel(S), () => sel(S))
}
/* Khoá phiên = tài khoản + công ty đang xem; khác khoá cũ thì làm mới toàn bộ */
export function impEnsureKey(key) {
  if (S.key !== key) { S = restore_(key) || initial(key); subs.forEach(fn => fn()); loadDraft_(key) }
}
/* Theo id người dùng, không theo token: hết phiên rồi đăng nhập lại đúng người đó thì bản gốc chỉ hiện màn đăng nhập
   (showLogin_, PUB/app.js:2456), form + danh sách chờ còn nguyên. Đăng xuất (me = null) = tải lại trang ở bản gốc -> xoá. */
const sessKey_ = q => (q.me ? String(q.me.id || q.me.username || '') + '|' + (q.viewAs || '') : '')
impEnsureKey(sessKey_(qsGet()))
/* Loại công ty đang xem có thể về sau form (tải lại trang, bản nhớ cũ): form còn trống thì điền thêm. Ô người dùng đã đụng tới (kể cả
   xoá trắng) có khoá trong vals nên giữ nguyên; đang sửa dòng chờ thì không đụng */
const co_ = v => !!v && !!String(v).trim()
const formTrong_ = f => !Object.values(f.vals || {}).some(co_) && !f.imgMain && !(f.imgList || []).length && !(f.combo || []).length
  && !(f.varRows || []).length && !(f.ghi && f.ghi.on)
let nccCt = null, nccKey = ''
function nccFill_() {
  const c = viewAsNcc_()
  if (c === nccCt && S.key === nccKey) return
  nccCt = c; nccKey = S.key
  if (!c || S.pendEdit || !formTrong_(S.form)) return
  const d = nccMacDinh_(), v = S.form.vals || {}
  if (Object.keys(d).some(lb => !(lb in v))) impForm(f => ({ vals: { ...d, ...f.vals } }))
}
qsSub(() => { impEnsureKey(sessKey_(qsGet())); nccFill_() })

/* renderImport của bản gốc dựng lại cả thẻ "Nhập hàng loạt": bảng xem trước mất, ô chọn file trống (PUB/nhap.js:851-862) */
export function bulkCleared_(b) {
  return { ...b, products: [], headers: [], nganh: '', res: null, msg: null, fileSeq: ((b && b.fileSeq) || 0) + 1 }
}

/* upBusy_ / waitUploads_ (PUB/nhap.js:1115-1117): đếm ảnh / file đang tải để nút Lưu đợi xong */
export function upBusy_(d) { impSet(s => ({ imgUploading: Math.max(0, (s.imgUploading || 0) + d) })) }
export async function waitUploads_(timeout) {
  const t0 = Date.now()
  while ((S.imgUploading || 0) > 0 && Date.now() - t0 < (timeout || 15000)) await new Promise(r => setTimeout(r, 250))
}

// thêm đuôi ngẫu nhiên: danh sách chờ đồng bộ giữa nhiều máy, bộ đếm của 2 máy không được trùng uid
export function pendUid_() { return 'p' + (++pendSeq) + Math.random().toString(36).slice(2, 6) }
export function pendingAdd_(items) {
  (items || []).forEach(x => { if (!x.uid) x.uid = pendUid_() })
  impSet(s => ({ pending: (items || []).concat(s.pending || []) }))
}
export function nowIsoClient_() { try { return new Date().toISOString() } catch (e) { return '' } }
export function sessionAdd_(o) {
  impSet(s => ({
    sessionAdded: [{ ten: o.ten || '', ma: o.ma || '', thuongHieu: o.thuongHieu || '', ncc: o.ncc || '',
      hinhAnh: o.hinhAnh || '', capNhat: o.capNhat || nowIsoClient_(), nhieuBienThe: !!o.nhieuBienThe }].concat(s.sessionAdded || []),
  }))
}
