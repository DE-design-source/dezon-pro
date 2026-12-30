/* Store cấp module của trang QS (D11): nằm NGOÀI cây React nên rời /qs rồi quay lại không phải nạp lại 4,4 MB bootstrap.
   Khoá theo token + công ty "xem như": đổi khoá -> xoá dữ liệu (giữ dự án / hạng mục đang chọn để mở lại nếu còn).
   Đọc bằng useQsStore(selector) (useSyncExternalStore). Mọi thay đổi tạo object state mới.
   Port: boot() PUB/app.js:293-308 · authStart_/doLogin_/authLogout_ 2449-2474, 8-11 · canTab 2482-2503 ·
   hmGet_/hmSet_/hmInit_ 1358-1455 · openProject_ 2331-2341 · projReload_ dash.js:60-69 · syncProj app.js:2104 ·
   editLine 1988-2012 · addProdObj boc.js:291-342 (phần optimistic) · delLine/tkBulkDel_ boc.js:822-828, 1131-1143 ·
   tkMoveLine_ boc.js:803-820 · thông báo 2595-2599. */
import { useSyncExternalStore } from 'react'
import * as api from '../api/qsApi'
import {
  apiConfigured, readToken, writeToken, readViewAs, writeViewAs, isAbort, setErrorTab, ping, setWriteLock,
} from '../api/http'
import { qsToast, qsConfirm, qsCloseDialogs } from '../components/common/dialogs'
import { recalcLine_ } from '../lib/calc.js'
import { chuanNode_ } from '../lib/tree.js'
import { lineOwnerAn, lineAnChan, MSG_AN_DOI } from '../lib/lineOwner.js'
import { NOI_ALL, dezonNoiOf, dezonNoiSame } from '../lib/dezonPlace.js'
import { projDataLoad_, projDataFlush_, projDataReset_, projDataSet_, projDataFetch_, projDataApply_ } from './projData'
import { qbRecentPush_ } from './useRecentNodes'
import { cacheKey, cacheGet, cachePut, cacheClear, rawBlank_ } from './bootCache'

export const DEFAULT_NODE = '3.2.6.1'
export const PERM_TABS = [['dash', 'Bảng điều khiển'], ['boc', 'Bóc tách'], ['chiphi', 'Chi phí'], ['export', 'Xuất báo giá'],
  ['muahang', 'Mua hàng'], ['duan', 'Dự án'], ['sanpham', 'Danh sách sản phẩm'], ['import', 'Nhập dữ liệu']]
/* Quyền các trang nghiệp vụ ngoài QS (services/workSession.js canTab). Không nằm trong PERM_TABS vì firstAllowedTab_ chọn tab QS từ đó */
export const WORK_TABS = [['kinhdoanh', 'Kinh doanh'], ['thietke', 'Quản lý thiết kế'], ['thicong', 'Quản lý dự án (thi công)'], ['hr', 'Nhân sự (HR)']]
/* Quyền xem các trang còn lại trên thanh bên (services/workSession.js canPage). Không phải tính năng công ty (CT_FEATURES) */
export const PAGE_TABS = [['newsfeed', 'Newsfeed'], ['chat', 'Chat'], ['marketing', 'Marketing'], ['taichinh', 'Tài chính'], ['bim', 'BIM'],
  ['sanxuat', 'Sản xuất'], ['it', 'IT'], ['rd', 'R&D'], ['banlamviec', 'Bàn làm việc'], ['lich', 'Lịch'], ['wiki', 'Wiki']]
export const GRANT_TABS = PERM_TABS.concat(WORK_TABS, PAGE_TABS)
const HIST_LIMIT = 100

function readLs(k) { try { return localStorage.getItem(k) || '' } catch (e) { return '' } }
function writeLs(k, v) { try { if (v) localStorage.setItem(k, v); else localStorage.removeItem(k) } catch (e) { /* bỏ qua */ } }
function readSs(k) { try { return sessionStorage.getItem(k) || '' } catch (e) { return '' } }
function writeSs(k, v) { try { if (v) sessionStorage.setItem(k, v); else sessionStorage.removeItem(k) } catch (e) { /* bỏ qua */ } }

const dataInit = () => ({
  boot: 'idle', bootStep: '', bootError: '', bootErrorKind: '',
  projects: [], products: [], cur: null, lines: [],
  dezonNoi: NOI_ALL,   // sản phẩm Dezon (dòng spChung) của công ty phiên theo nơi (lib/dezonPlace.js): {sanpham, boc, brand, own, ownTh}; chưa nạp, lỗi = không cắt
  selFloor: null,   // S.selFloor: tầng đang chọn ở Bóc tách (null = chưa chọn); Bóc tách ghi, Danh sách SP đọc (requests/2-fixer-2C.txt)
  projData: {}, pdOk: null, pdErr: null, pdSeq: 0,
  congTac: [], ctStatus: 'idle', ctError: '',
  notifUnread: 0,
  notifSeq: 0,      // tăng mỗi lần đọc lại số chưa đọc (30 s, sau khi xem): số trên tab Yêu cầu báo giá đọc theo
  rfqUnread: [],    // mã các yêu cầu có báo giá mới chưa mở xem (rfq/RfqTabBadge)
  syncing: false,   // đang vẽ từ bản đệm, chờ bản mới (khoá ghi) - boot()
  bootOld: null,    // {at, busy}: đang xem bản đệm lưu lúc at mà tải bản mới lỗi (vẫn khoá ghi); busy = đang thử lại
  hist: {}, histVer: 0,
  poSeq: 0,         // tăng khi trạng thái đơn mua đổi ngoài tab Mua hàng (Dezbot) -> PurchaseTab tải lại "Đơn đã gửi"
})

let S = {
  key: '',
  auth: 'init',          // init | unconfigured | checking | login | unreachable | ready
  loginMsg: '',
  me: null, congTy: null, viewAs: readViewAs(), viewAsCt: null,
  node: DEFAULT_NODE, hmNode: '', hmFrom: '',
  tab: 'boc', visSeq: {}, intents: {},
  ...dataInit(),
}
const subs = new Set()

export function getState() { return S }
export function setState(patch) {
  S = { ...S, ...(typeof patch === 'function' ? patch(S) : patch) }
  subs.forEach(fn => fn())
}
export function subscribe(fn) { subs.add(fn); return () => subs.delete(fn) }
const ident = s => s
export function useQsStore(selector = ident) {
  return useSyncExternalStore(subscribe, () => selector(S), () => selector(S))
}

export const toast = msg => qsToast(msg)

/* Công ty của phiên dùng cho báo giá (bgOrg_), màu chủ đạo, tên công ty ở khung. Mọi tài khoản (kể cả super) thuộc 1 công ty;
   super đang "Xem như" công ty KHÁC công ty của mình -> null: không đem thông tin / màu của công ty mình sang dữ liệu công ty đang xem.
   S.congTy luôn là giá trị này; ownCt giữ công ty thật của tài khoản để thoát chế độ xem thì lấy lại. */
let ownCt = null
export function effCongTy_(me, congTy, viewAs = S.viewAs) {
  if (me && me.role === 'super' && viewAs && String(viewAs) !== String(me.congTyId || '')) return null
  return congTy || null
}
/* Công ty của phiên vừa được sửa (thẻ Thông tin công ty, M17.1): chỉ thay S.congTy -> màu / logo / tên đổi ngay, không tải lại.
   Chỉ gọi khi me.congTyId === id của công ty vừa lưu: super đang xem công ty khác thì S.congTy vẫn null (effCongTy_). */
export function setCongTyLocal(r) {
  if (r && typeof r === 'object' && r.id) { ownCt = r; setState({ congTy: effCongTy_(S.me, r) }) }
}

/* ---------- Quyền (port canTab / firstAllowedTab_ / ctHasFeature_) ---------- */
/* Super đang "Xem dữ liệu" 1 công ty: tính năng của công ty đó (null = không xem như / chưa nạp xong) - ẩn đúng những gì
   người dùng công ty đó không thấy (tab QS + trang nghiệp vụ Kinh doanh / Thiết kế / Thi công / HR) */
export function viewAsFeatures_() {
  const c = S.viewAs && S.viewAsCt
  return c && String(c.id) === String(S.viewAs) ? (c.tinhNang || []) : null
}
/* Bản nhớ trong máy {id, ten, tinhNang, ma, phanLoai} của công ty đang xem: tải lại trang thì có ngay (không lộ module trong lúc chờ
   GET /companies), rồi làm mới ở nền. Công ty không còn trong danh sách -> tinhNang rỗng = mọi tính năng (như công ty chưa đặt) */
const VA_LS = 'qs_viewAsCt'
const vaRead_ = () => { try { const o = JSON.parse(localStorage.getItem(VA_LS) || 'null'); return o && o.id != null && String(o.id) === String(readViewAs()) ? o : null } catch (e) { return null } }
const vaWrite_ = o => { try { if (o) localStorage.setItem(VA_LS, JSON.stringify(o)); else localStorage.removeItem(VA_LS) } catch (e) { /* bỏ qua */ } }
const vaOf_ = c => ({ id: c.id, ten: c.ten || '', tinhNang: Array.isArray(c.tinhNang) ? c.tinhNang : [], ma: c.ma || '', phanLoai: c.phanLoai || '' })
/* Super đang xem 1 công ty loại nhà cung cấp ('ncc') -> viewAsCt của công ty đó, không thì null (bản nhớ cũ chưa có phanLoai: null tới khi
   GET /companies về). Tab Nhập dữ liệu dùng để điền sẵn Thương hiệu / Nhà cung cấp */
export function viewAsNcc_() {
  const c = S.viewAs && S.me && S.me.role === 'super' ? S.viewAsCt : null
  return c && String(c.id) === String(S.viewAs) && c.phanLoai === 'ncc' && c.ten ? c : null
}
function vaApply_(o) {
  vaWrite_(o)
  setState({ viewAsCt: o })
  if (S.me && !canTab(S.tab)) { const f = firstAllowedTab_(); if (f) setState({ tab: f }) }
}
/* Có danh sách công ty mới (tab Công ty vừa tải / vừa lưu): cập nhật luôn tính năng công ty đang xem */
export function viewAsCtFromList_(list) {
  if (!S.viewAs || !S.me || S.me.role !== 'super') return
  const c = (list || []).filter(x => String(x.id) === String(S.viewAs))[0]
  if (c) vaApply_(vaOf_(c))
}
let vaSeq = 0
function loadViewAsCt_(tries = 0) {
  const id = S.viewAs
  const seq = ++vaSeq
  if (!id || !S.me || S.me.role !== 'super') { vaWrite_(null); if (S.viewAsCt) setState({ viewAsCt: null }); return }
  if (!S.viewAsCt || String(S.viewAsCt.id) !== String(id)) { const o = vaRead_(); if (o) setState({ viewAsCt: o }) }
  api.listCongTy().then(list => {
    if (seq !== vaSeq || S.viewAs !== id) return
    const c = (list || []).filter(x => String(x.id) === String(id))[0]
    vaApply_(c ? vaOf_(c) : { id, ten: '', tinhNang: [] })
  }, () => {
    // lỗi mạng: thử lại (2s, 4s, 8s...); trong lúc đó trang dữ liệu chờ (PageGuard) nếu chưa có bản nhớ
    if (seq === vaSeq && S.viewAs === id && tries < 5) setTimeout(() => { if (seq === vaSeq) loadViewAsCt_(tries + 1) }, 2000 * Math.pow(2, tries))
  })
}
/* Super đang xem 1 công ty mà chưa biết tính năng của công ty đó (đang nạp lần đầu) -> trang dữ liệu chờ, không lộ module */
export function viewAsPending_(me = S.me) {
  return !!(me && me.role === 'super' && S.viewAs && !viewAsFeatures_())
}
export function ctHasFeature_(tab, me, congTy) {
  me = me || {}
  if (me.role === 'super') { const f = viewAsFeatures_(); return !f || !f.length || f.indexOf(tab) >= 0 }
  if (!congTy) return true
  const f = congTy.tinhNang || []
  if (!f.length) return true
  return f.indexOf(tab) >= 0
}
export function isAdminRole_(me) { const r = (me || {}).role; return r === 'admin' || r === 'super' }
/* Vai trò 'subadmin' (nhãn "Admin"): chỉ quản lý tài khoản nhân viên của công ty mình; dữ liệu như nhân viên, isAdminRole_ vẫn false */
export function isSubAdminRole_(me) { return (me || {}).role === 'subadmin' }
/* Mod (bảng phân cấp 2026-12-15): tạo và phân quyền tài khoản Admin / Nhân viên ở công ty được giao, máy chủ kiểm phạm vi */
export function isModRole_(me) { return !!(me || {}).mod }
export function canManageUsers_(me) { return isAdminRole_(me) || isSubAdminRole_(me) || isModRole_(me) }
/* Dự án của công ty chính (Dezon) được chia sẻ cho công ty này (máy chủ gắn dungChung + phanChiaSe ở cuối đối tượng dự án): chỉ xem,
   máy chủ trả 403 khi ghi. qsAccess.qsCan coi các thao tác ghi trên dự án đang mở là không có quyền; sharedPart(p, phần) = phần
   gia / von / khach / boc / anh / taiLieu có được xem không (dự án của mình luôn true) */
export const SHARE_RO_MSG = 'Dự án chung chỉ được xem, không sửa được'
export const isSharedProj = p => !!(p && p.dungChung)
/* Dự án đã duyệt của công ty KHÁC (N63, duAnChung): cũng là dungChung (chỉ xem) nhưng không phải của Dezon, không có khách hàng và giá.
   Trùng tên với dự án của mình là chuyện thường nên không gom bản nháp, không báo trùng tên với các dự án này (ownProjs) */
export const isPeerProj = p => !!(p && p.duAnChung)
export const ownProjs = ps => (ps || []).filter(p => !isPeerProj(p))
/* Duyệt lên Danh sách dự án (N63): dự án của mình có duyetDS {trangThai: 'cho' | 'tuChoi' | 'daDuyet' | '', lyDo}; công ty chính không có
   khoá này. onList = hiện ở Danh sách dự án: dự án chung, dự án không cần duyệt, dự án đã duyệt */
export const dsState = p => (p && p.duyetDS && p.duyetDS.trangThai) || ''
export const onList = p => isSharedProj(p) || !p.duyetDS || dsState(p) === 'daDuyet'
export const sharedPart = (p, k) => !isSharedProj(p) || !!(p.phanChiaSe && p.phanChiaSe[k])
/* Dự án hiện ở Bảng điều khiển: của công ty mình (kể cả chưa duyệt lên Danh sách dự án), hoặc dự án Dezon được bật hiện ở đó
   (Chia sẻ Dezon); dự án chung của công ty khác không bao giờ hiện */
export const onDash = p => !isSharedProj(p) || (p.hienBangDK === true && !isPeerProj(p))
/* Dự án mở sẵn khi chưa chọn dự án nào: dự án của mình, rồi dự án Dezon được chia sẻ; không tự mở dự án của công ty khác */
const curDef_ = ps => ps.find(p => !isSharedProj(p)) || ps.find(p => !isPeerProj(p)) || null
export const isSharedRO = () => isSharedProj(S.cur)
export const isSharedMa = maDA => !!maDA && S.projects.some(x => x.maDA === maDA && isSharedProj(x))
/* Phân quyền 3 cấp (N21): services/accessService.js gắn hàm (me, tab) -> true / false theo quyền xem thực, null = chưa áp được
   (chưa nạp, lỗi, super, tài khoản khác) -> canTab theo cách cũ. Gắn từ ngoài để store không import ngược accessService */
let accessView = null
export function setAccessView(fn) { accessView = fn }
/* accessService gọi khi quyền thực nạp xong / đổi: tab QS đang mở không còn quyền xem thì sang tab được phép đầu tiên */
export function accessChanged() {
  setState(s => ({ accessVer: (s.accessVer || 0) + 1 }))
  if (S.me && !canTab(S.tab)) { const f = firstAllowedTab_(); if (f) setState({ tab: f }) }
  denyCheck_()
}
/* Mục bị bỏ (N21 cấp 4): accessService gắn hàm -> dấu vết danh sách bỏ ('' = không bỏ mục nào, null = chưa biết). Máy chủ bớt số nhạy cảm
   theo danh sách này nên bản đệm gắn với dấu vết (boot()), và dấu vết đổi giữa phiên thì bỏ bản đệm + tải lại dữ liệu */
let accessDeny = () => ''
export function setAccessDeny(fn) { accessDeny = fn }
let denyLast = null   // {key, sig} đã biết của phiên hiện tại
function denyCheck_() {
  const sig = S.me ? accessDeny() : null
  if (sig === null) return
  const last = denyLast
  denyLast = { key: keyNow(), sig }
  if (!last || last.key !== denyLast.key || last.sig === sig) return
  bootCacheClear_()
  reloadForDeny_()
}
let denySeq = 0
async function reloadForDeny_() {
  const my = ++denySeq, key = S.key
  const still = () => my === denySeq && S.key === key && S.auth === 'ready'
  await bootPromise   // lượt nạp đang chạy có thể mang dữ liệu theo quyền cũ: chờ xong rồi nạp lại
  if (!still() || S.boot === 'idle') return   // chưa nạp gì: lần mở /qs tới nạp theo quyền mới
  if (!mounted) { bootPromise = null; setState({ boot: 'idle' }); return }   // đang ở trang khác: mở lại /qs thì nạp lại
  await projDataFlush_()
  if (!still()) return
  if (!mounted) { bootPromise = null; setState({ boot: 'idle' }); return }
  boot(true, true)
}
const tabAlias = tab => (tab === 'dsduan' || tab === 'dsntk' ? 'duan' : tab === 'dsncc' ? 'sanpham' : tab === 'guibaogia' ? 'boc' : tab)
export function canTab(tab, me = S.me, congTy = S.congTy) {
  // N21: Danh sách dự án / Nhà cung cấp / Đơn vị thiết kế có quyền riêng trong bảng quyền; quyền cũ vẫn dùng chung tab (tabAlias)
  if (tab !== 'congty' && tab !== 'admin' && accessView) {
    const v = accessView(me, tab)
    if (v !== null && v !== undefined) return v
  }
  return legacyCanTab(tab, me, congTy)
}
export function legacyCanTab(tab, me = S.me, congTy = S.congTy) {
  me = me || {}
  tab = tabAlias(tab)   // dsduan / dsntk: trang Danh sách dự án, Nhà thiết kế dùng chung quyền tab Dự án; dsncc: Nhà cung cấp theo Danh sách sản phẩm; guibaogia: Gửi yêu cầu báo giá theo Bóc tách
  if (tab === 'congty') return me.role === 'super'
  if (tab === 'admin') return canManageUsers_(me)
  if (!ctHasFeature_(tab, me, congTy)) return false
  if (me.role === 'admin' || me.role === 'super') return true
  return (me.perms || []).indexOf(tab) >= 0
}
export function firstAllowedTab_(me = S.me, congTy = S.congTy) {
  if (isAdminRole_(me) && ctHasFeature_('boc', me, congTy) && (!accessView || accessView(me, 'boc') !== false)) return 'boc'
  for (let i = 0; i < PERM_TABS.length; i++) if (canTab(PERM_TABS[i][0], me, congTy)) return PERM_TABS[i][0]
  return null
}

/* ---------- Gắn / tháo khi trang /qs mount (StrictMode: tháo rồi gắn lại ngay -> không huỷ gì) ---------- */
let ctl = new AbortController()
let detachTimer = null
let mounted = 0
export const signal = () => ctl.signal

export function attach() {
  mounted++
  setErrorTab(S.tab)
  if (detachTimer) { clearTimeout(detachTimer); detachTimer = null }
  if (ctl.signal.aborted) ctl = new AbortController()
  startSession()
  if (S.auth === 'ready') {
    startNotifPoll()
    if (S.boot === 'idle') boot()   // lần trước rời /qs giữa lúc đang nạp (đã huỷ) -> nạp lại
  }
}
export function detach() {
  mounted = Math.max(0, mounted - 1)
  if (mounted) return
  if (detachTimer) clearTimeout(detachTimer)
  detachTimer = setTimeout(() => {
    detachTimer = null
    if (mounted) return
    stopNotifPoll()
    projDataFlush_()
    // đang xem bản đệm vì tải lỗi: rời trang thì mở khoá ghi cho các trang khác, lần mở /qs sau nạp lại
    if (S.bootOld && !S.bootOld.busy) { setWriteLock(''); bootPromise = null; setState({ boot: 'idle', syncing: false, bootOld: null }) }
    ctl.abort()
    qsCloseDialogs()
  }, 0)
}

/* ---------- Phiên ---------- */
const keyNow = () => readToken() + '|' + readViewAs()
/* Tài khoản + công ty + vai trò: quản trị chuyển tài khoản sang công ty / vai trò khác thì token vẫn giữ nguyên, nên khoá bản đệm
   phải có thêm phần này */
const whoOf_ = me => (me ? [me.id, me.congTyId, me.role].map(v => String(v == null ? '' : v)).join('|') : '')
/* GET /auth/me (hoặc đăng nhập) trả tài khoản / công ty / vai trò khác lần trước trên máy này: xoá bản đệm; trang đang mở mà cùng token
   thì bỏ cả dữ liệu đang giữ (resetForKey gọi ngay sau đó) */
const WHO_LS = 'qs_bootWho'
function whoCheck_(me) {
  const w = cacheKey(whoOf_(me)), cu = readLs(WHO_LS)
  if (cu !== w) { if (cu) bootCacheClear_(); writeLs(WHO_LS, w) }
  if (S.me && S.key === keyNow() && whoOf_(S.me) !== whoOf_(me)) setState({ key: '', me: null })
}

/* Đổi tài khoản / công ty xem: bỏ dữ liệu cũ, giữ mã dự án + hạng mục để mở lại nếu vẫn còn */
function resetForKey(keepCur) {
  const k = keyNow()
  if (S.key === k) return
  const curMa = keepCur && S.cur ? S.cur.maDA : ''
  projDataReset_()
  bootPromise = null
  editSeq = {}
  setWriteLock('')
  setState({ key: k, ...dataInit(), cur: curMa ? { maDA: curMa } : null })
}

let sessionPromise = null
export function startSession() {
  if (sessionPromise) return sessionPromise
  if (!apiConfigured()) { setState({ auth: 'unconfigured' }); return Promise.resolve() }
  if (S.auth === 'ready' && S.key === keyNow()) { return (sessionPromise = Promise.resolve().then(() => boot())) }
  const t = readToken()
  if (!t) {
    // chưa đăng nhập: thăm dò máy chủ trước, máy chủ không tới được thì hiện thẻ "Không kết nối được" (1.6)
    setState({ auth: 'checking' })
    sessionPromise = ping(ctl.signal).then(() => {
      sessionPromise = null
      setState({ auth: 'login', loginMsg: S.loginMsg || '' })
    }, e => {
      sessionPromise = null
      if (isAbort(e)) { setState({ auth: 'init' }); return }
      setState({ auth: 'unreachable', bootError: e.message })
    })
    return sessionPromise
  }
  setState({ auth: 'checking', bootStep: 'Đang xác thực tài khoản…' })
  sessionPromise = api.me(ctl.signal).then(u => {
    whoCheck_(u)
    resetForKey(true)
    ownCt = u.congTy || null
    setState({ me: u, congTy: effCongTy_(u, ownCt, readViewAs()), auth: 'ready', loginMsg: '', viewAs: readViewAs() })
    loadViewAsCt_()
    if (!canTab(S.tab)) { const f = firstAllowedTab_(); if (f) setState({ tab: f }) }
    startNotifPoll()
    return boot()
  }, e => {
    sessionPromise = null
    if (isAbort(e)) { setState({ auth: 'init' }); return }
    if (e && e.name === 'QsUnreachableError') { setState({ auth: 'unreachable', bootError: e.message }); return }
    writeToken('')
    bootCacheClear_()
    setState({ auth: 'login' })
  })
  return sessionPromise
}
export function retrySession() { sessionPromise = null; return startSession() }

/* Đăng nhập / đăng xuất do phiên chung (services/workSession.js) làm; store QS chỉ nhận kết quả.
   adoptSession: phiên chung vừa sẵn sàng (mở trang có token, đăng nhập, tự đăng nhập dev) -> nhận me / congTy,
   đổi token / công ty xem thì bỏ dữ liệu cũ; /qs đang mở thì nạp ngay, không thì lần attach() sau startSession() boot luôn */
export function adoptSession(me, congTy) {
  if (!me) return
  whoCheck_(me)
  if (S.key !== keyNow()) sessionPromise = null
  resetForKey(true)
  ownCt = congTy || null
  setState({ me, congTy: effCongTy_(me, ownCt, readViewAs()), auth: 'ready', loginMsg: '', viewAs: readViewAs() })
  loadViewAsCt_()
  if (!canTab(S.tab)) { const f = firstAllowedTab_(); if (f) setState({ tab: f }) }
  if (mounted) { startNotifPoll(); startSession() }
}

/* Port authLogout_ (phần của QS): gửi hết hàng đợi khi token còn, phiên chung thu hồi token rồi gọi clearSession */
export const flushBeforeLogout = () => projDataFlush_()
export function clearSession() {
  stopNotifPoll()
  writeViewAs(''); writeSs('qs_cur', ''); vaWrite_(null)
  try { localStorage.removeItem('qs_user') } catch (e) { /* bỏ qua */ }
  projDataReset_()
  bootCacheClear_()   // bản đệm khởi động (bootCache.js) không để lại sau khi đăng xuất
  setWriteLock('')
  bootPromise = null; sessionPromise = null; editSeq = {}
  ownCt = null
  qsCloseDialogs()
  setState({ key: '', ...dataInit(), me: null, congTy: null, viewAs: '', viewAsCt: null, auth: 'login', loginMsg: '' })
}
let appLogout = null
export function setAppLogout(fn) { appLogout = fn }
/* Đăng xuất từ trong QS: luôn đi qua phiên chung (workSession đăng ký appLogout khi nạp) để mọi trang + Chat cùng biết */
export async function logout() {
  if (appLogout) return appLogout()
  await projDataFlush_()
  try { await api.logout() } catch (e) { /* phiên đã hết thì thôi */ }
  writeToken('')
  clearSession()
}

export async function changePassword(oldPw, newPw) {
  return api.changePassword(oldPw, newPw)
}

/* NOAUTH ở bất kỳ request nào (http.js phát 'qs:noauth') -> màn đăng nhập với lời nhắc hết phiên.
   Dữ liệu giữ nguyên; đăng nhập lại thì boot lại và giữ dự án / hạng mục nếu còn. */
if (typeof window !== 'undefined' && !window.__qsNoauthBound) {
  window.__qsNoauthBound = true
  window.addEventListener('qs:noauth', e => {
    if (S.auth === 'login') return
    stopNotifPoll()
    bootCacheClear_()
    sessionPromise = null; bootPromise = null
    setState({ auth: 'login', loginMsg: (e.detail && e.detail.message) || 'Phiên đã hết, mời đăng nhập lại.' })
  })
}

/* Super "xem như" 1 công ty (PUB/congty.js:73-87).
   onSwitch: chạy ngay khi đã đổi công ty, trước lần vẽ đầu tiên (đổi tab + chuyển trang mà không nháy màn cũ, lib/openImport.js) */
export async function setViewAs(id, ct, onSwitch) {
  id = id || ''
  await projDataFlush_()   // hàng đợi phải đi với công ty CŨ: header x-view-company đọc lúc gửi
  writeViewAs(id)
  toast(id ? 'Đang xem dữ liệu công ty đã chọn' : 'Đã thoát chế độ xem')
  resetForKey(true)
  // ct: công ty bấm "Xem dữ liệu" (tab Công ty đã có tinhNang) -> áp ngay, không chờ GET /companies
  const o = id && ct && String(ct.id) === String(id) ? vaOf_(ct) : null
  vaWrite_(o)
  setState({ viewAs: id, viewAsCt: o, congTy: effCongTy_(S.me, ownCt, id) })
  if (onSwitch) onSwitch()
  loadViewAsCt_()
  return boot().catch(e => toast('Lỗi tải dữ liệu công ty: ' + e.message))
}

/* ---------- Boot (port boot()) ---------- */
/* Dấu (stamp) của bản đệm khởi động: máy chủ trả kèm /bootstrap, gửi lại lần sau để khỏi tải lại dự án + danh mục không đổi.
   Nhớ ở localStorage (đọc ngay, không chờ IndexedDB) theo khoá đệm; bản đệm cũng mang dấu và boot() đối chiếu hai bên */
const STAMP_LS = 'qs_bootStamp'
function stampGet_(k) {
  try { const o = JSON.parse(localStorage.getItem(STAMP_LS) || 'null'); return o && o.k === k && typeof o.s === 'string' ? o.s : '' } catch (e) { return '' }
}
function stampSet_(k, s) {
  try { if (s) localStorage.setItem(STAMP_LS, JSON.stringify({ k, s })); else localStorage.removeItem(STAMP_LS) } catch (e) { /* bỏ qua */ }
}
function bootCacheClear_() { stampSet_('', ''); return cacheClear() }
const settle_ = p => p.then(r => ({ r }), e => ({ e }))   // lời hứa chạy trước, chờ sau: không để lỗi "chưa ai bắt"
const unwrap_ = o => { if (o.e) throw o.e; return o.r }
/* Khoá bản đệm: k = token|công ty "xem như", me = tài khoản của phiên (whoOf_), d = dấu vết mục bị bỏ */
const ckOf_ = (k, me, d) => cacheKey(k + '|' + whoOf_(me) + (d ? '|' + d : ''))
/* Khoá của số liệu trang nhớ trong bản đệm (bootCache viewGet / viewPut): phiên + công ty đang xem + mục bị bỏ, như bản khởi động.
   null = chưa đăng nhập / chưa biết quyền: không đọc, không ghi bản đệm */
export function viewKey() {
  const d = S.me && S.key === keyNow() ? accessDeny() : null
  return d === null ? null : ckOf_(keyNow(), S.me, d)
}
/* Tab khác vừa đổi token / công ty "xem như": lời gọi của tab này đã đi theo phiên kia, không còn khớp khung đang hiện */
export const sessionMoved = () => !!S.key && S.key !== keyNow()
/* Lỗi do mạng / máy chủ bận (không phải bị từ chối): giữ được số cũ đang hiện */
const isDown_ = e => !!e && (e.name === 'QsUnreachableError' || e.status >= 500 || e.status === 429 || e.status === 408)
let bootPromise = null
export function boot(force, soft) {
  if (bootPromise && !force) return bootPromise
  const sig = ctl.signal
  const myKey = S.key, me = S.me
  // khoá đệm theo token + công ty THẬT đang gửi đi (keyNow), không theo S.key có thể đã cũ (đa tab, super đổi "xem như")
  const realKey = keyNow()
  // ... và theo danh sách mục bị bỏ (máy chủ bớt số nhạy cảm theo đó); chưa biết (null) thì không dùng bản đệm
  const deny = accessDeny()
  const ckOf = d => ckOf_(realKey, me, d)
  const mine = () => S.key === myKey && keyNow() === realKey && whoOf_(S.me) === whoOf_(me)
  /* Có bản đệm IndexedDB (bootCache.js) của đúng phiên + dự án đang nhớ -> vẽ ngay rồi tải bản mới ở nền. Trong lúc chờ:
     syncing = true (QS.jsx phủ lớp chặn bấm / gõ / phím tắt trên vùng nội dung) và KHOÁ GHI ở tầng API (http.js setWriteLock)
     để không thao tác nào dựa trên dữ liệu cũ. Bản mới về thì THAY TOÀN BỘ (dự án, danh mục, dòng của ĐÚNG dự án đang hiện,
     xoá lịch sử hoàn tác), mở khoá ghi, nạp projData, rồi mới bỏ lớp chặn. Huỷ -> 'idle' để lần mở /qs sau nạp lại.
     Mạng / máy chủ lỗi: giữ bản đệm đang vẽ, vẫn khoá, báo giờ lưu + Thử lại (bootOld); lỗi khác hoặc chưa vẽ được gì -> thẻ lỗi.
     Mọi bước kiểm phiên còn đúng (mine). */
  let shown = false
  let luuLuc = 0   // giờ lưu của bản đệm đang vẽ
  const unlock = () => { if (shown && mine()) { setWriteLock(''); setState({ syncing: false, bootOld: null }) } }
  bootPromise = (async () => {
    const remembered = (S.cur && S.cur.maDA) || readSs('qs_cur') || null
    if (soft && S.boot === 'ready') {   // tải lại ngầm khi quyền mục đổi (reloadForDeny_): giữ màn đang mở, chặn thao tác như khi vẽ từ đệm
      shown = true
      setWriteLock('Quyền vừa thay đổi, đang tải lại dữ liệu, thử lại sau giây lát')
      setState({ syncing: true, bootOld: null })
    } else if (S.boot === 'ready' && S.bootOld) {   // Thử lại khi đang xem bản đệm: giữ màn đang mở
      shown = true
      luuLuc = S.bootOld.at
      setState({ bootOld: { at: luuLuc, busy: true } })
    }
    /* Gửi /bootstrap NGAY, song song với đọc + vẽ bản đệm (vài chục MB, vài giây). Kèm stamp = dấu bản đệm đang có (nhớ ở
       localStorage để có trước khi đọc xong IndexedDB): máy chủ thấy dự án + danh mục không đổi thì chỉ trả {unchanged}.
       Không gửi maDA: dòng bóc tách tải riêng (/lines) nên máy chủ khỏi đọc dòng. */
    const useCache = !force && deny !== null
    const sent = useCache ? stampGet_(ckOf(deny)) : ''
    const bootP = settle_(api.bootstrap(null, sig, sent))
    dezonNoiLoad_(sig, mine)
    let fromCache = null   // bản đệm đang vẽ
    let kept = null        // bản đệm của dự án khác: không vẽ được (thiếu dòng) nhưng dự án + danh mục vẫn dùng lại khi {unchanged}
    if (useCache) {
      const c = await cacheGet(ckOf(deny))
      if (!mine()) return
      const cc = c && (c.projects.filter(p => p.maDA === (remembered || c.cur))[0] || null)
      if (c && cc && c.cur === cc.maDA && Array.isArray(c.lines)) {
        shown = true
        fromCache = c
        luuLuc = c.savedAt
        setWriteLock('Đang đồng bộ dữ liệu mới nhất, thử lại sau giây lát')
        setState({ projects: c.projects, products: c.products, cur: cc, lines: c.lines, syncing: true })
        writeSs('qs_cur', cc.maDA)
        hmInit_()
        setState({ boot: 'ready', bootStep: '', bootError: '', bootErrorKind: '' })
        bumpVisible(S.tab)
      } else if (!shown) kept = c
    }
    if (!shown) setState({ boot: 'loading', bootStep: 'Đang tải dự án & danh mục sản phẩm…', bootError: '', bootErrorKind: '' })
    // đã vẽ từ đệm thì giữ đúng dự án đang hiện (tab mới không có qs_cur: đệm vẽ c.cur, không được nhảy sang projects[0])
    const want = shown ? (S.cur && S.cur.maDA) : remembered
    // dự án sắp mở đã biết: tải dòng + dữ liệu dự án luôn, song song với /bootstrap (dự án không còn thì bỏ, tải theo dự án đúng)
    const pull = ma => ({ ma, lines: settle_(api.getLines(ma, sig)), pd: projDataFetch_(ma) })
    let pre = want ? pull(want) : null
    let b = unwrap_(await bootP)
    if (!mine()) return
    // {unchanged} chỉ dùng được khi đang giữ đúng bản đệm mang dấu đó; không thì tải đủ
    const held = fromCache || kept
    if (b && b.unchanged && !(held && sent && held.stamp === sent && b.stamp === sent)) {
      b = await api.bootstrap(null, sig, '')
      if (!mine()) return
    }
    const same = !!(b && b.unchanged)   // dự án + danh mục y như bản đệm đang vẽ: giữ nguyên mảng, không vẽ lại
    const stamp = (b && typeof b.stamp === 'string' && b.stamp) || ''
    const src = same ? (fromCache ? S : kept) : b
    const projects = (src && src.projects) || []
    const products = (src && src.products) || []
    const rawBlank = (same ? held : b || {}).rawBlank
    if (!same) rawBlank_(products, rawBlank)
    let cur = want ? projects.filter(p => p.maDA === want)[0] : null
    cur = cur || curDef_(projects)
    if (!shown && cur) setState({ bootStep: 'Đang tải bảng bóc tách “' + (cur.ten || cur.maDA) + '”…' })
    if (pre && (!cur || pre.ma !== cur.maDA)) pre = null
    if (!pre && cur) pre = pull(cur.maDA)
    const lines = pre ? (unwrap_(await pre.lines) || []) : []
    if (!mine()) return
    const pd = pre ? await pre.pd : null
    if (!mine()) return
    // dòng y như bản đệm đang vẽ thì giữ mảng cũ (bảng bóc tách không vẽ lại)
    const sameLines = same && fromCache && cur && fromCache.cur === cur.maDA && S.lines === fromCache.lines &&
      JSON.stringify(lines) === JSON.stringify(fromCache.lines)
    // từ đây tới unlock() chạy liền một mạch: mọi setState gộp vào MỘT lượt vẽ
    if (shown) {
      editSeq = {}
      const patch = { cur, lines: sameLines ? S.lines : lines, hist: {}, histVer: S.histVer + 1 }
      if (!same) { patch.projects = projects; patch.products = products }
      setState(patch)
    } else setState({ projects, products, cur, lines })
    writeSs('qs_cur', cur ? cur.maDA : '')
    if (cur) projDataApply_(cur.maDA, pd, true)
    if (!shown) {
      hmInit_()
      setState({ boot: 'ready', bootStep: '' })
      bumpVisible(S.tab)
    }
    unlock()
    if (cur) projDataFlush_()   // hàng đợi cũ (nếu có) gửi sau khi đã mở khoá ghi
    ctLoad(true)
    // bản đệm = đúng dữ liệu máy chủ vừa trả (chưa ai sửa được vì đang chặn); ghi khi rảnh, lúc đó phiên phải còn đúng
    // Quyền mục đổi trong lúc nạp (so với lúc bắt đầu, hoặc lúc ghi) thì không ghi: dữ liệu có thể theo quyền cũ.
    // Cùng dấu với bản đang lưu thì bootCache.js chỉ ghi lại phần nhỏ (dòng, dự án đang mở), không chép lại danh mục
    const deny2 = accessDeny()
    if (cur && deny2 !== null && (deny === null || deny === deny2)) {
      const k2 = ckOf(deny2)
      stampSet_(k2, '')   // dấu chỉ ghi lại khi bản đệm mới đã ghi xong: lệch giữa chừng thì lần sau tải đủ
      cachePut(k2, { projects, products, rawBlank, cur: cur.maDA, lines, stamp }, () => {
        if (!(mine() && accessDeny() === deny2)) return false
        stampSet_(k2, stamp)
        return true
      })
    }
    if (soft) bumpVisible(S.tab)   // tab đang mở tải lại dữ liệu riêng của nó theo quyền mới
  })().catch(e => {
    if (!mine()) return   // boot của phiên / công ty cũ: không đụng khoá, trạng thái của boot mới
    bootPromise = null
    if (luuLuc && S.boot === 'ready' && isDown_(e)) { setState({ bootOld: { at: luuLuc, busy: false } }); return }
    unlock()
    if (isAbort(e)) { setState({ boot: 'idle' }); return }
    if (e && e.name === 'QsAuthError') return
    setState({ boot: 'error', bootError: e.message, bootErrorKind: e.name === 'QsUnreachableError' ? 'unreachable' : 'error' })
  })
  return bootPromise
}
export function retryBoot() { bootPromise = null; return boot(true) }

/* ---------- Hạng mục: node (Bóc tách) và hmNode (lọc dùng chung, '' = tất cả, nhớ ở qs_hm) ---------- */
export function hmGet_() { return S.hmNode || '' }
/* from: 'sp' | 'bg' | 'init' | ... (tab gọi) — tab Xuất báo giá / Danh sách SP đọc hmFrom để làm đúng như hmSet_ */
export function setHmNode(code, from) {
  code = String(chuanNode_(code) || '')
  if (code) qbRecentPush_(code)
  writeLs('qs_hm', code)
  const patch = { hmNode: code, hmFrom: from || '' }
  if (code && S.node !== code) patch.node = code
  setState(patch)
}
/* Chọn đề mục trên cây Bóc tách (PUB/app.js:1592) */
export function setNode(code) {
  code = String(chuanNode_(code) || '') || DEFAULT_NODE
  qbRecentPush_(code)
  setState({ node: code })
}
function hmInit_() {
  const cu = readLs('qs_hm'), luu = chuanNode_(cu)
  if (luu !== cu) writeLs('qs_hm', luu)   // mã đề mục đã gộp (3.2.2.1 -> 3.2.2): ghi lại trước vì Danh sách SP đọc thẳng khoá này
  setState({ hmNode: luu || S.node || '' })
  if (luu) setHmNode(luu, 'init')
}

/* ---------- Tab đang mở / số lần hiện (re-fetch rule) / ý định điều hướng ---------- */
export function bumpVisible(tab) {
  setState(s => ({ visSeq: { ...s.visSeq, [tab]: (s.visSeq[tab] || 0) + 1 } }))
}
export function showTab(tab, intent) {
  if (S.me && !canTab(tab)) {
    const f = firstAllowedTab_()
    if (!f) { toast('Tài khoản chưa được cấp quyền vào phần nào'); return }
    tab = f
  }
  setErrorTab(tab)
  const patch = { tab }
  if (intent !== undefined) patch.intents = { ...S.intents, [tab]: intent }
  setState(patch)
  bumpVisible(tab)
}
/* Ghi ý định cho 1 tab mà không mở tab đó (tab nằm ở trang khác, vd Admin / Công ty ở Cài đặt) */
export function setIntent(tab, intent) {
  setState({ intents: { ...S.intents, [tab]: intent } })
}
export function consumeIntent(tab) {
  const v = S.intents[tab]
  if (v === undefined) return undefined
  const intents = { ...S.intents }; delete intents[tab]
  setState({ intents })
  return v
}

/* ---------- Dự án ---------- */
let openSeq = 0
/* Port openProject_: chỉ lần bấm CUỐI được áp; tải dòng xong mới gán cur + lines cùng lúc */
export async function selectProject(maDA) {
  const p = S.projects.filter(x => x.maDA === maDA)[0]
  if (!p) return false
  const seq = ++openSeq
  let lines
  try { lines = (await api.getLines(maDA, ctl.signal)) || [] } catch (e) {
    if (seq === openSeq && !isAbort(e)) toast('Không tải được dự án: ' + e.message)
    return false
  }
  if (seq !== openSeq) return false
  setState({ cur: p, lines })
  writeSs('qs_cur', maDA)
  await projDataLoad_(maDA)
  if (seq === openSeq) bumpVisible(S.tab)
  return seq === openSeq
}

export function syncProj(p) {
  if (!p) return
  // bản máy chủ trả khi sửa có thể không kèm duyetDS: giữ giá trị đang có, không thì dự án chưa duyệt bị coi là không cần duyệt
  const moi = x => (x.duyetDS && !p.duyetDS ? { ...p, duyetDS: x.duyetDS } : p)
  setState(s => ({
    cur: s.cur && s.cur.maDA === p.maDA ? moi(s.cur) : s.cur,
    projects: s.projects.map(x => (x.maDA === p.maDA ? moi(x) : x)),
  }))
}

/* Ghi trạng thái duyệt lên Danh sách dự án vào store: m = Map mã dự án -> duyetDS. Chỉ thay khoá này, dự án đang mở giữ nguyên */
export function setDuyetDS(m) {
  const moi = x => {
    const v = x && x.duyetDS && m.get(x.maDA)
    return v && (v.trangThai !== x.duyetDS.trangThai || v.lyDo !== x.duyetDS.lyDo) ? { ...x, duyetDS: v } : x
  }
  setState(s => ({ cur: moi(s.cur), projects: s.projects.map(moi) }))
}
/* Đọc lại trạng thái duyệt từ máy chủ (quản trị Dezon Pro vừa xử lý, hoặc bản đang giữ đã cũ) mà không nạp lại dự án đang mở */
export async function reloadDuyetDS() {
  const k = S.key
  try {
    const ps = (await api.getProjects(ctl.signal)) || []
    if (S.key === k) setDuyetDS(new Map(ps.filter(p => p.duyetDS).map(p => [p.maDA, p.duyetDS])))
  } catch (e) { /* giữ trạng thái đang có */ }
}

/* Port projReload_ (dash.js:60-69) */
export async function reloadProjects() {
  let projects = S.projects
  try { projects = (await api.getProjects(ctl.signal)) || [] } catch (e) { if (!isAbort(e)) toast('Lỗi tải danh sách dự án: ' + e.message); return }
  let cur = S.cur ? projects.filter(p => p.maDA === S.cur.maDA)[0] : null
  cur = cur || curDef_(projects)
  const changed = (cur ? cur.maDA : null) !== (S.cur ? S.cur.maDA : null)
  let lines = []
  try { lines = cur ? ((await api.getLines(cur.maDA, ctl.signal)) || []) : [] } catch (e) { lines = [] }
  setState({ projects, cur, lines })
  writeSs('qs_cur', cur ? cur.maDA : '')
  if ((cur ? cur.maDA : null) !== (S.pdOk || null) || changed) await projDataLoad_(cur ? cur.maDA : null)
  bumpVisible(S.tab)
}

/* Nạp sản phẩm Dezon theo nơi (GET /dezon-share/mine: spNoi + brandNoi hiệu lực, ownNcc) song song với danh mục;
   lỗi / máy chủ cũ thì giữ giá trị đang có (mặc định: không cắt). Không đổi thì giữ nguyên đối tượng (useMemo cắt của
   Danh sách SP / Bóc tách không tính lại). mine: phiên còn đúng */
function dezonNoiLoad_(sig, mine) {
  api.getMyDezonShare(sig).then(r => {
    if (!mine()) return
    const v = dezonNoiOf(r)
    if (!dezonNoiSame(v, S.dezonNoi)) setState({ dezonNoi: dezonNoiSame(v, NOI_ALL) ? NOI_ALL : v })
  }, () => { /* giữ giá trị đang có */ })
}

export async function reloadProducts() {
  const k = S.key
  dezonNoiLoad_(ctl.signal, () => S.key === k)
  try { setState({ products: (await api.getProducts(ctl.signal)) || [] }) } catch (e) { if (!isAbort(e) && !(e && e.name === 'QsAuthError')) toast('Lỗi tải danh mục sản phẩm: ' + e.message) }
}
export async function reloadLines() {
  const ma = S.cur && S.cur.maDA
  if (!ma) return
  try {
    const ls = (await api.getLines(ma, ctl.signal)) || []
    if (S.cur && S.cur.maDA === ma) setState({ lines: ls })
  } catch (e) { if (!isAbort(e)) toast('Lỗi tải bảng bóc tách: ' + e.message) }
}

export async function createProject(d) {
  const p = await api.createProject(d)
  try { setState({ projects: (await api.getProjects()) || [] }) } catch (e) { setState(s => ({ projects: [p, ...s.projects] })) }
  await selectProject(p.maDA)
  return p
}
export async function updateProject(maDA, fields) {
  const p = await api.updateProject(maDA, fields)
  if (p) syncProj(p)
  return p
}
export async function deleteProject(maDA) {
  await api.deleteProject(maDA)
  /* Không gán cur = null trước (bảng điều khiển sẽ nháy "Chưa chọn bản nháp"): reloadProjects tự bỏ bản đã xoá.
     Chỉ khi tải lại danh sách hỏng mà cur vẫn là bản đã xoá thì mới bỏ chọn, như removeProject (PUB/app.js:2347) */
  await reloadProjects()
  if (S.cur && S.cur.maDA === maDA) { setState({ cur: null, lines: [] }); writeSs('qs_cur', ''); await projDataLoad_(null) }
}
/* Như dupDo_ (PUB/dash.js:133-135): mở luôn dự án vừa nhân bản */
export async function duplicateProject(maDA, opts) {
  const p = await api.duplicateProject(maDA, opts)
  try { setState({ projects: (await api.getProjects(ctl.signal)) || [] }) } catch (e) { setState(s => ({ projects: [p, ...s.projects] })) }
  await selectProject(p.maDA)
  return p
}

/* ---------- Dòng bóc tách (optimistic như bản gốc) ---------- */
let tmpN = 0
export const newTmpId = () => 'tmp_' + (++tmpN)
export const isTmp = id => String(id || '').indexOf('tmp_') === 0
let editSeq = {}
const tmpQ = {}        // sửa trên dòng tạm, gửi khi có id thật
const pendingDel = {}  // dòng tạm bị xoá khi đang chờ server
const setLines = fn => setState(s => ({ lines: fn(s.lines) }))
const lineOf = id => S.lines.filter(l => l.lineId === id)[0]
export const lineOf_ = lineOf

async function resyncLines(ma) {
  try {
    const ls = await api.getLines(ma)
    if (ls && S.cur && S.cur.maDA === ma) setState({ lines: ls })
  } catch (e) { /* bỏ qua */ }
}

/* Port editLine: cập nhật + vẽ NGAY (recalcLine_), server chạy nền; chỉ phản hồi của lần sửa mới nhất được áp.
   Dòng tạm (tmp_) -> gom vào _q, gửi khi có id thật. Server trả null = dòng đã bị xoá nơi khác. */
export function updateLine(id, fields) {
  const l = lineOf(id)
  // dòng bị ẩn giá theo người tạo / NCC: dời hạng mục, đổi NCC / thương hiệu / nguồn thì máy chủ 403 -> chặn trước, không vẽ số tạm
  const chan = lineAnChan(l, fields)
  if (chan) { toast(chan); return Promise.resolve(null) }
  if (l) {
    const n = { ...l, ...fields }
    recalcLine_(n, fields)
    setLines(ls => ls.map(x => (x.lineId === id ? n : x)))
  }
  if (isTmp(id)) { tmpQ[id] = { ...(tmpQ[id] || {}), ...fields }; return Promise.resolve(null) }
  const seq = editSeq[id] = (editSeq[id] || 0) + 1
  const ma = S.cur && S.cur.maDA
  return api.updateLine(id, fields).then(u => {
    if (u) {
      if (editSeq[id] !== seq) return u
      setLines(ls => ls.map(x => (x.lineId === id ? u : x)))
      return u
    }
    setLines(ls => ls.filter(x => x.lineId !== id))
    dropHistoryFor([id])
    toast('Dòng này không còn tồn tại (đã bị xoá) — đã cập nhật lại bảng')
    return null
  }).catch(e => {
    if (e && e.name === 'QsAuthError') return null
    toast('Lỗi sửa: ' + e.message + ' — đã nạp lại số đang lưu')
    if (ma) resyncLines(ma)
    return null
  })
}

/* Thêm dòng (phần optimistic của addProdObj). prod = payload server, temp = dòng tạm hiện ngay (tuỳ chọn,
   lineId 'tmp_n' — lib/calc addProdBuild_ dựng sẵn cả hai). Trả Line thật, hoặc null nếu lỗi. */
export function addLine(prod, soLuong, temp) {
  if (!S.cur) { toast('Chưa chọn dự án — bấm Tạo dự án +'); return Promise.resolve(null) }
  const maDA = S.cur.maDA
  const tid = temp ? (temp.lineId && isTmp(temp.lineId) ? temp.lineId : newTmpId()) : null
  if (temp) setLines(ls => [...ls, { ...temp, lineId: tid, _pending: true }])
  return api.addLine(maDA, prod, soLuong).then(l => {
    const q = tid ? tmpQ[tid] : null
    if (tid) delete tmpQ[tid]
    if (tid && pendingDel[tid]) { delete pendingDel[tid]; api.deleteLine(l.lineId).catch(() => {}); return null }
    if (!S.cur || S.cur.maDA !== maDA) {
      if (q) api.updateLine(l.lineId, q).catch(() => {})
      return l
    }
    setLines(ls => (tid && ls.some(x => x.lineId === tid) ? ls.map(x => (x.lineId === tid ? l : x)) : [...ls, l]))
    if (q) updateLine(l.lineId, q)
    histAdd_(maDA, l.lineId)
    return l
  }).catch(e => {
    if (tid) { delete tmpQ[tid]; delete pendingDel[tid]; setLines(ls => ls.filter(x => x.lineId !== tid)) }
    if (!(e && e.name === 'QsAuthError')) toast('Lỗi thêm: ' + e.message)
    return null
  })
}

export async function addBlankLine(opts) {
  if (!S.cur) { toast('Chưa chọn dự án'); return null }
  const maDA = S.cur.maDA
  try {
    const l = await api.addBlankLine(maDA, opts || {})
    if (S.cur && S.cur.maDA === maDA) setLines(ls => [...ls, l])
    return l
  } catch (e) { if (!(e && e.name === 'QsAuthError')) toast('Lỗi: ' + e.message); return null }
}

/* Xoá dòng: 1 dòng không hỏi (delLine); nhiều dòng hỏi lại (tkBulkDel_), mỗi đợt 5 request; ghi lịch sử để hoàn tác (histDel_).
   Dòng tạm: đánh dấu _del (addLine xoá khi có id thật). Trả số dòng đã xoá. */
export async function deleteLines(ids, opts = {}) {
  ids = (ids || []).filter(Boolean)
  // dòng bị ẩn giá theo người tạo / NCC không xoá được (máy chủ 403): bỏ ra trước, báo số dòng bỏ qua
  const boQua = ids.filter(id => lineOwnerAn(lineOf(id))).length
  if (boQua) ids = ids.filter(id => !lineOwnerAn(lineOf(id)))
  const boQuaMsg = boQua ? (' · bỏ qua ' + boQua + ' dòng bị ẩn giá (không xoá được)') : ''
  if (!ids.length) { if (boQua) toast(MSG_AN_DOI); return 0 }
  const tam = ids.filter(isTmp)
  const real = ids.filter(id => !isTmp(id))
  const ask = opts.confirm !== undefined ? opts.confirm : ids.length > 1
  if (ask) {
    if (tam.length) toast(tam.length + ' dòng vừa thêm đang lưu — chưa xoá các dòng đó, thử lại sau 1–2 giây')
    if (!real.length) return 0
    if (!(await qsConfirm('Xoá ' + real.length + ' dòng đã chọn? Hoàn tác được bằng Ctrl+Z.'
      + (boQua ? (' ' + boQua + ' dòng bị ẩn giá không xoá được, sẽ được giữ lại.') : '')))) return 0
  } else if (tam.length) {
    tam.forEach(id => { pendingDel[id] = 1 })
    setLines(ls => ls.filter(l => tam.indexOf(l.lineId) < 0))
  }
  let loi = 0
  let loiMsg = ''
  const xong = {}
  const snaps = real.map(id => S.lines.find(l => l.lineId === id)).filter(Boolean).map(l => ({ ...l }))
  const maDel = S.cur && S.cur.maDA
  for (let i = 0; i < real.length; i += 5) {
    await Promise.all(real.slice(i, i + 5).map(id => api.deleteLine(id).then(() => { xong[id] = 1 }, e => { loi++; if (!loiMsg) loiMsg = (e && e.message) || String(e) })))
  }
  setLines(ls => ls.filter(l => !xong[l.lineId]))
  if (!histMute) dropHistoryFor(Object.keys(xong))
  histDel_(maDel, snaps.filter(l => xong[l.lineId]))
  const n =Object.keys(xong).length + (ask ? 0 : tam.length)
  if (ask) toast('Đã xoá ' + (real.length - loi) + ' dòng' + (loi ? (' · ' + loi + ' lỗi') : '') + boQuaMsg)
  else if (loi) toast('Lỗi xoá: ' + loiMsg + (loi > 1 ? ' (' + loi + ' dòng)' : '') + boQuaMsg)
  else toast('Đã xoá' + boQuaMsg)
  return n
}

/* Port tkMoveLine_: chuyển 1 dòng tới trước/sau targetId (hoặc cuối tầng floor), đánh lại STT 1..n CẢ DỰ ÁN,
   PATCH {stt,tang} cho mọi dòng đổi. Trả danh sách thay đổi [{lineId, old:{stt,tang}, new:{stt,tang}}]. */
export async function moveLine(dragId, floor, targetId, before) {
  const arr = S.lines.slice()
  const di = arr.findIndex(l => l.lineId === dragId)
  if (di < 0) return []
  if (isTmp(dragId)) { toast('Dòng vừa thêm đang lưu — thử lại sau 1–2 giây'); return [] }
  if (floor === 'CHƯA PHÂN TẦNG') floor = ''
  if (targetId === dragId) return []
  const oldOf = {}
  arr.forEach(l => { oldOf[l.lineId] = { stt: l.stt, tang: l.tang || '' } })
  const dragged = { ...arr[di], tang: floor }
  arr.splice(di, 1)
  let idx
  if (targetId) { const ti = arr.findIndex(l => l.lineId === targetId); idx = ti < 0 ? arr.length : (before ? ti : ti + 1) }
  else { let last = -1; arr.forEach((l, i) => { if ((l.tang || '') === floor) last = i }); idx = last >= 0 ? last + 1 : arr.length }
  arr.splice(idx, 0, dragged)
  return applyOrder_(arr, oldOf)
}

/* Áp thứ tự mới cho toàn bộ dòng của dự án (arr = mảng Line theo thứ tự mới, tang đã gán) */
export async function reorderLines(arr) {
  const oldOf = {}
  S.lines.forEach(l => { oldOf[l.lineId] = { stt: l.stt, tang: l.tang || '' } })
  return applyOrder_(arr.slice(), oldOf)
}
async function applyOrder_(arr, oldOf) {
  const changed = []
  const next = arr.map((l, i) => {
    const o = oldOf[l.lineId] || {}
    // so với STT / tầng ĐANG LƯU (oldOf), không so với l.stt: hoàn tác đổi chỗ truyền vào l.stt cũ
    if ((o.stt !== i + 1 || (o.tang || '') !== (l.tang || '')) && !isTmp(l.lineId))
      changed.push({ lineId: l.lineId, old: { stt: o.stt, tang: o.tang || '' }, new: { stt: i + 1, tang: l.tang || '' } })
    return l.stt === i + 1 ? l : { ...l, stt: i + 1 }
  })
  setState({ lines: next })
  try { await Promise.all(changed.map(c => api.updateLine(c.lineId, { stt: c.new.stt, tang: c.new.tang }))) }
  catch (e) { if (!(e && e.name === 'QsAuthError')) toast('Lỗi lưu thứ tự: ' + (e.message || e)) }
  return changed
}

/* ---------- Lịch sử hoàn tác theo dự án (D12): chỉ vá trường + đổi chỗ ---------- */
export function histOf(maDA) { return S.hist[maDA] || { past: [], future: [] } }
export function setHist(maDA, h) {
  setState(s => ({ hist: { ...s.hist, [maDA]: { past: h.past.slice(-HIST_LIMIT), future: h.future } }, histVer: s.histVer + 1 }))
}
/* Bỏ mọi bước có nhắc tới dòng đã xoá */
export function dropHistoryFor(ids) {
  if (!ids || !ids.length) return
  const gone = {}; ids.forEach(id => { gone[id] = 1 })
  const ref = e => (e.patches || []).some(p => gone[p.lineId]) || (e.moves || []).some(m => gone[m.lineId]) || (e.added || []).some(id => gone[id])
  const hist = {}
  Object.keys(S.hist).forEach(k => {
    const h = S.hist[k]
    hist[k] = { past: h.past.filter(e => !ref(e)), future: h.future.filter(e => !ref(e)) }
  })
  setState(s => ({ hist, histVer: s.histVer + 1 }))
}

/* Hoàn tác thêm / xoá dòng: bước lịch sử {label, patches:[], moves:[], added:[id] | removed:[bản chụp dòng]}.
   histMute_ = đang chạy hoàn tác / làm lại -> không ghi thêm bước. Thêm nhiều dòng liền nhau (< 1,5 giây, vd. combo) gộp 1 bước */
let histMute = 0
let lastAddAt = 0
function histAdd_(maDA, id) {
  if (histMute || !maDA || !id) return
  const h = histOf(maDA); const past = h.past.slice(); const last = past[past.length - 1]
  const now = Date.now()
  if (last && last.added && now - lastAddAt < 1500) past[past.length - 1] = { ...last, added: last.added.concat(id), label: 'Thêm ' + (last.added.length + 1) + ' dòng' }
  else past.push({ label: 'Thêm dòng', patches: [], moves: [], added: [id] })
  lastAddAt = now
  setHist(maDA, { past, future: [] })
}
function histDel_(maDA, snaps) {
  if (histMute || !maDA || !snaps.length) return
  const h = histOf(maDA)
  setHist(maDA, { past: [...h.past, { label: snaps.length > 1 ? 'Xoá ' + snaps.length + ' dòng' : 'Xoá dòng', patches: [], moves: [], removed: snaps }], future: [] })
}
/* đổi mã dòng cũ -> mới trong MỌI bước lịch sử (dòng được thêm lại sau hoàn tác xoá có mã mới) */
function histRemap_(map) {
  const f = id => map[id] || id
  const fix = e => ({ ...e,
    patches: (e.patches || []).map(p => ({ ...p, lineId: f(p.lineId) })),
    moves: (e.moves || []).map(m => ({ ...m, lineId: f(m.lineId) })),
    added: e.added && e.added.map(f),
    removed: e.removed && e.removed.map(l => ({ ...l, lineId: f(l.lineId) })) })
  const hist = {}
  Object.keys(S.hist).forEach(k => { const h = S.hist[k]; hist[k] = { past: h.past.map(fix), future: h.future.map(fix) } })
  setState(s => ({ hist, histVer: s.histVer + 1 }))
}
/* thêm lại các dòng đã chụp, đặt lại đúng tầng + thứ tự cũ; trả bản chụp mang mã mới */
async function restoreLines_(snaps) {
  const map = {}; const out = []
  for (const sn of snaps) {
    const prod = { ...sn, ma: sn.maSP }
    delete prod.lineId; delete prod.recordId; delete prod.fmt; delete prod._pending
    const l = await addLine(prod, Number(sn.soLuong) || 0)
    if (!l) continue
    map[sn.lineId] = l.lineId
    if (sn.fmt) updateLine(l.lineId, { fmt: sn.fmt })
    out.push({ ...sn, lineId: l.lineId })
  }
  const want = {}; out.forEach(sn => { want[sn.lineId] = sn })
  const arr = S.lines.map((l, i) => ({ l: want[l.lineId] ? { ...l, tang: want[l.lineId].tang || '', stt: want[l.lineId].stt } : l, i, w: want[l.lineId] ? 0 : 1 }))
    .sort((a, b) => ((Number(a.l.stt) || 0) - (Number(b.l.stt) || 0)) || (a.w - b.w) || (a.i - b.i)).map(x => x.l)
  if (out.length) await reorderLines(arr)
  histRemap_(map)
  return out
}
/* Bước lịch sử cho thao tác HIỂN THỊ (độ rộng / thứ tự / ẩn hiện cột, chiều cao hàng…): view = {undo(), redo()} chạy lại
   trạng thái trước / sau. Ghi vào lịch sử của dự án đang mở để Hoàn tác / Làm lại dùng chung một hàng với sửa dữ liệu */
export function histPushView(label, undo, redo) {
  if (histMute || !S.cur) return
  const ma = S.cur.maDA
  const h = histOf(ma)
  setHist(ma, { past: [...h.past, { label, patches: [], moves: [], view: { undo, redo } }], future: [] })
}

/* Hoàn tác / làm lại 1 bước thêm / xoá dòng (useLinesSheet.step gọi); trả bước đã cập nhật (mã dòng mới, bản chụp) */
export async function histRunAddDel(e, dir) {
  histMute++
  try {
    const delNow = (e.added && dir === 'undo') || (e.removed && dir === 'redo')
    if (delNow) {
      const ids = e.added || e.removed.map(l => l.lineId)
      const snaps = ids.map(id => S.lines.find(l => l.lineId === id)).filter(Boolean).map(l => ({ ...l }))
      await deleteLines(ids, { confirm: false })
      return e.added ? { ...e, snaps } : e
    }
    const snaps = e.added ? (e.snaps || []) : e.removed
    const out = await restoreLines_(snaps)
    return e.added ? { ...e, added: out.map(l => l.lineId), snaps: null } : { ...e, removed: out }
  } finally { histMute-- }
}

/* ---------- Công tác (cache dùng chung, PUB/phantho.js:644-660) ---------- */
let ctPromise = null, ctSeq = 0
/* fresh = gọi sau khi ghi: lần tải đang chạy có thể đã gửi TRƯỚC lần ghi nên luôn gửi yêu cầu mới (ctLoad_ bản gốc luôn tải lại);
   chỉ kết quả của lần gửi mới nhất được ghi vào store, lần cũ trả về lần mới nhất */
export function ctLoad(quiet, fresh) {
  if (ctPromise && !fresh) return ctPromise
  const my = ++ctSeq
  const stale = () => my !== ctSeq
  setState({ ctStatus: 'loading' })
  const p = api.ctList(ctl.signal).then(list => {
    if (stale()) return ctPromise || S.congTac
    setState({ congTac: list || [], ctStatus: 'ready', ctError: '' })
    return S.congTac
  }, e => {
    if (stale()) return ctPromise || S.congTac
    if (!isAbort(e)) {
      setState({ ctStatus: 'error', ctError: e.message })
      if (!quiet) toast('Không tải được công tác: ' + e.message)
    } else setState({ ctStatus: 'idle' })
    return S.congTac
  }).finally(() => { if (ctPromise === p) ctPromise = null })
  ctPromise = p
  return p
}

/* ---------- Thông báo: 1 interval trong store, dừng khi rời /qs ---------- */
let notifTimer = null
export async function refreshNotifCount() {
  if (!S.me) return
  try {
    const c = await api.notifCount(), n = (c && c.unread) || 0
    const them = n > S.notifUnread
    setState({ notifUnread: n, notifSeq: S.notifSeq + 1 })
    if (them && S.projects.some(p => dsState(p) === 'cho')) reloadDuyetDS()   // có thông báo mới: có thể là kết quả duyệt dự án
  } catch (e) { /* như bản gốc: im lặng */ }
}
export function startNotifPoll() {
  if (!mounted || S.auth !== 'ready' || notifTimer) return
  refreshNotifCount()
  notifTimer = setInterval(refreshNotifCount, 30000)
}
export function stopNotifPoll() { if (notifTimer) { clearInterval(notifTimer); notifTimer = null } }

/* Chỉ ở dev: cho kiểm thử (Playwright) đọc store và gọi vài action; bản build không có */
if (import.meta.env.DEV && typeof window !== 'undefined') {
  window.__qsStore = { getState: () => S, selectProject, setProjData: projDataSet_, setViewAs, setHmNode, setNode, reloadProjects,
    addLine, updateLine, deleteLines, moveLine, reloadLines, duplicateProject, deleteProject, logout }
}
