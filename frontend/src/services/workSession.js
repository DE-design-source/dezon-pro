/* Phiên đăng nhập DUY NHẤT của cả ứng dụng (AppGate, mọi trang, QS, Chat).
   Token chung với trang QS (localStorage qs_token, http.js) nhưng KHÔNG nạp bootstrap 4 MB của QS:
   mỗi lần phiên sẵn sàng thì giao me / congTy cho store QS (adoptSession), store QS chỉ nạp dữ liệu khi /qs mở.
   useWorkSession() -> {auth, me, congTy, error, canTab(tab), canPage(perm), login, logout, retry, ...}.
   auth: 'unconfigured' | 'checking' | 'login' | 'unreachable' | 'ready'.
   Mỗi lần auth thành 'ready' / 'login' phát window CustomEvent 'dezon:auth' {state, me} (Chat nghe để đổi phiên chat). */
import { useSyncExternalStore } from 'react'
import { apiConfigured, readToken, writeToken, readViewAs, writeViewAs, ping } from '../pages/QS/api/http'
import { cacheClear } from '../pages/QS/state/bootCache'
import * as qsApi from '../pages/QS/api/qsApi'
import * as qsStore from '../pages/QS/state/store'
import { loadSysDefaults } from './systemDefaultsService'
import { splitPath } from './companyPath'
// vòng import với accessService chỉ dùng lúc gọi hàm (không dùng khi nạp module)
import { can, viewFor, subscribeAccess, accessSnap, earlyAccess } from './accessService'

let S = { auth: apiConfigured() ? 'checking' : 'unconfigured', me: null, congTy: null, error: '' }
const subs = new Set()
function emit(state) {
  try { window.dispatchEvent(new CustomEvent('dezon:auth', { detail: { state, me: S.me } })) } catch (e) { /* bỏ qua */ }
}
/* Người dùng của phiên sẵn sàng gần nhất (bộ nhớ + localStorage qs_user, clearSession của store QS xoá):
   hết phiên rồi đăng nhập tài khoản KHÁC thì bỏ "xem như" (qs_viewAs) / dự án đang mở (qs_cur) của người trước */
let lastUid = ''
const uidOf = me => (me && me.id != null ? String(me.id) : '')
function readLastUid() {
  if (lastUid) return lastUid
  try { return localStorage.getItem('qs_user') || '' } catch (e) { return '' }
}
function rememberUid(me) {
  lastUid = uidOf(me)
  try { if (lastUid) localStorage.setItem('qs_user', lastUid) } catch (e) { /* bỏ qua */ }
}
/* Chuyển nhanh tài khoản (phiếu IT #108): các phiên đã đăng nhập trên trình duyệt này {uid, token, name, role, cty}, mới nhất
   đứng đầu, tối đa ACC_MAX. Token nằm cùng chỗ với qs_token (localStorage); đăng xuất / hết phiên thì bỏ khỏi danh sách. */
const ACC_KEY = 'qs_accounts'
const ACC_MAX = 5
function readAccounts() {
  try {
    const a = JSON.parse(localStorage.getItem(ACC_KEY) || '[]')
    return Array.isArray(a) ? a.filter(x => x && x.uid && x.token) : []
  } catch (e) { return [] }
}
function writeAccounts(a) { try { localStorage.setItem(ACC_KEY, JSON.stringify(a.slice(0, ACC_MAX))) } catch (e) { /* bỏ qua */ } }
function saveAccount(me, congTy, token) {
  const uid = uidOf(me)
  if (!uid || !token) return
  const row = { uid, token, name: me.hoTen || me.username || '', role: me.mod ? 'mod' : me.dev ? 'dev' : me.role || '', cty: (congTy && congTy.ten) || '' }
  writeAccounts([row, ...readAccounts().filter(x => x.uid !== uid)])
}
const dropAccount = test => writeAccounts(readAccounts().filter(x => !test(x)))
/* Tài khoản khác đã đăng nhập trên trình duyệt này (để chuyển nhanh) */
export const otherAccounts = () => readAccounts().filter(x => x.uid !== uidOf(S.me))
/* Chuyển sang tài khoản uid: gửi hết hàng đợi của QS, đổi token rồi nạp lại trang (store QS / Chat bắt đầu lại theo người mới) */
export async function switchAccount(uid) {
  const acc = readAccounts().find(x => x.uid === uid)
  if (!acc) return
  try { await qsStore.flushBeforeLogout() } catch (e) { /* bỏ qua */ }
  writeToken(acc.token)
  window.location.reload()
}
/* Đăng nhập thêm tài khoản: giữ phiên hiện tại trong danh sách (không thu hồi ở máy chủ), về màn đăng nhập */
export async function addAccount() {
  try { await qsStore.flushBeforeLogout() } catch (e) { /* bỏ qua */ }
  writeToken('')
  curToken = ''
  startSeq++
  qsStore.clearSession()
  set({ auth: 'login', me: null, congTy: null, error: '' })
}

/* Mod của Dezon Pro: luôn gửi rõ công ty đang làm việc (x-view-company = qs_viewAs), không để máy chủ tự chọn giữa chừng.
   Gọi trước khi phiên sẵn sàng để store QS nhận đúng khoá công ty */
function pinModCompany(me, congTy) {
  if (me && me.mod && congTy && congTy.id != null) writeViewAs(String(congTy.id))
}
/* Mod đổi công ty làm việc: gửi hết hàng đợi của QS theo công ty CŨ rồi nạp lại cả trang ở công ty mới */
export async function switchModCompany(id) {
  const me = S.me
  if (!me || !me.mod || !id || String(id) === readViewAs()) return
  try { await qsStore.flushBeforeLogout() } catch (e) { /* bỏ qua */ }
  writeViewAs(String(id))
  reloadNoBase()
}
/* Nạp lại trang tại đường dẫn không tiền tố công ty: app tự gắn tiền tố của công ty hiệu lực */
export function reloadNoBase() {
  const l = window.location
  const rest = splitPath(l.pathname).rest
  if (rest === l.pathname) l.reload()   // không có tiền tố: replace cùng đường dẫn + #hash sẽ không tải lại
  else l.replace(rest + l.search + l.hash)
}

function forgetOtherUser(me) {
  const last = readLastUid()
  if (last && uidOf(me) && uidOf(me) !== last) qsStore.clearSession()
}
const set = patch => {
  const prev = S.auth
  S = { ...S, ...patch }
  subs.forEach(f => f())
  if (patch.auth === 'ready') { rememberUid(S.me); saveAccount(S.me, S.congTy, readToken()); qsStore.adoptSession(S.me, S.congTy); emit('ready') }
  else if (patch.auth === 'login' && prev !== 'login') emit('login')
}
let started = null
let startSeq = 0 // tăng khi token đổi (tab khác, đăng nhập): kết quả của lần kiểm tra cũ bị bỏ
let curToken = '' // token của phiên đang hiện
// chỉ khi chạy local (vite dev): tự đăng nhập bằng tài khoản thử trong .env.development.local, bản build luôn hiện màn đăng nhập
const DEV_USER = import.meta.env.DEV && import.meta.env.VITE_DEV_LOGIN_USER
const devLogin = () => (DEV_USER ? login(DEV_USER, import.meta.env.VITE_DEV_LOGIN_PASSWORD).then(() => true, () => false) : Promise.resolve(false))

function start() {
  if (started || !apiConfigured()) return started
  const seq = ++startSeq
  const live = () => seq === startSeq
  started = (async () => {
    let acc = null   // quyền gửi đi cùng lúc với /auth/me (accessService.earlyAccess)
    try {
      curToken = readToken()
      if (!curToken) { await ping(); if (live() && !(await devLogin()) && live()) set({ auth: 'login' }); return }
      acc = earlyAccess()
      const u = await qsApi.me()
      if (!live()) return
      forgetOtherUser(u)
      pinModCompany(u, u.congTy)
      set({ auth: 'ready', me: u, congTy: u.congTy || null, error: '' })
      loadSysDefaults()   // mặc định toàn hệ thống của Siêu quản trị viên (N17)
    } catch (e) {
      if (!live()) return
      if (e && e.name === 'QsUnreachableError') set({ auth: 'unreachable', error: e.message })
      else { writeToken(''); curToken = ''; cacheClear(); if (DEV_USER) await acc; if (!(await devLogin()) && live()) set({ auth: 'login', me: null, congTy: null }) }
    }
  })()
  return started
}

if (typeof window !== 'undefined') {
  // token hết hạn ở bất kỳ lệnh gọi nào (http.js phát 'qs:noauth') -> về màn đăng nhập chung (store QS tự dừng phần của nó)
  window.addEventListener('qs:noauth', e => { const t = curToken; if (t) dropAccount(x => x.token === t); curToken = ''; set({ auth: 'login', me: null, congTy: null, error: (e.detail && e.detail.message) || '' }) })
  /* Tab khác đăng xuất / đăng nhập (sự kiện 'storage' chỉ tới các tab KHÁC tab vừa ghi, không lặp qua lại):
     token bị xoá -> màn đăng nhập + dọn store QS; token đổi -> kiểm tra lại me / congTy, 'dezon:auth' ready báo người dùng mới */
  window.addEventListener('storage', e => {
    // Mod đổi công ty ở tab khác: tab này còn hiện dữ liệu công ty cũ mà request đã đi theo công ty mới -> nạp lại
    if (e.key === 'qs_viewAs' && e.newValue && S.auth === 'ready' && S.me && S.me.mod && S.congTy && e.newValue !== String(S.congTy.id)) { reloadNoBase(); return }
    if ((e.key !== 'qs_token' && e.key !== null) || !apiConfigured()) return
    const t = readToken()
    if (t === curToken) return
    startSeq++; started = null
    if (!t) {
      curToken = ''
      qsStore.clearSession()
      set({ auth: 'login', me: null, congTy: null, error: '' })
      return
    }
    set({ auth: 'checking', error: '' })
    start()
  })
}

export async function login(user, pw) {
  user = String(user || '').trim(); pw = String(pw || '')
  if (!user || !pw) throw new Error('Nhập tên đăng nhập và mật khẩu')
  const r = await qsApi.login(user, pw)
  writeToken(r.token)
  curToken = r.token || ''
  startSeq++
  forgetOtherUser(r.user)
  pinModCompany(r.user, r.congTy)
  set({ auth: 'ready', me: r.user, congTy: r.congTy || null, error: '' })
  loadSysDefaults()
  return r
}
/* Đăng xuất chung (Cài đặt > Tài khoản, menu tài khoản ở thanh trên, nút tài khoản của QS, thẻ thiếu quyền):
   gửi hết hàng đợi của QS khi token còn, thu hồi phiên phía máy chủ, rồi dọn store QS (qs_viewAs, qs_cur, qs_user...) */
let loggingOut = null
export function logout() {
  if (loggingOut) return loggingOut
  loggingOut = (async () => {
    try { await qsStore.flushBeforeLogout() } catch (e) { /* bỏ qua */ }
    try { await qsApi.logout() } catch (e) { /* phiên đã hết thì thôi */ }
    const uid = uidOf(S.me)
    dropAccount(x => x.uid === uid)
    writeToken('')
    qsStore.clearSession()
    set({ auth: 'login', me: null, congTy: null, error: '' })
  })().finally(() => { loggingOut = null })
  return loggingOut
}
// nơi nào gọi logout() của store QS (vd. bản thử Playwright) cũng đi qua đăng xuất chung
qsStore.setAppLogout(logout)

export function retry() { started = null; set({ auth: 'checking' }); start() }
export const getSession = () => S
/* Cài đặt > Tài khoản: tự sửa họ tên / email; giữ uiPrefs / congTy của phiên (máy chủ chỉ trả phần tài khoản) */
export async function saveProfile(fields) {
  const u = await qsApi.updateMe(fields)
  set({ me: { ...S.me, ...u } })
  return u
}
export const changePassword = (oldPw, newPw) => qsApi.changePassword(oldPw, newPw)

/* Quyền xem 1 phần nghiệp vụ (khoá module kinhdoanh / thietke / thicong / hr..., hoặc khoá tab QS).
   Phân quyền 3 cấp (N21) đã nạp xong -> theo quyền thực (accessService.viewFor); chưa nạp / lỗi / super -> legacyCanTab */
export function canTab(tab, me = S.me, congTy = S.congTy) {
  const v = viewFor(me, tab, 'page')
  return v === null ? legacyCanTab(tab, me, congTy) : v
}
/* Cách cũ, giống canTab của QS (state/store.js): tính năng công ty (rỗng = mọi tab), admin/super được hết, nhân viên cần perms.
   Super chỉ thấy dữ liệu khi đang "xem như" 1 công ty (hoặc có công ty) */
export function legacyCanTab(tab, me = S.me, congTy = S.congTy) {
  if (!me) return false
  // super "xem như" 1 công ty: công ty đó tắt tính năng nào thì cũng ẩn như người dùng công ty đó (qsStore.ctHasFeature_)
  if (me.role === 'super') return (!!readViewAs() || !!me.congTyId) && qsStore.ctHasFeature_(tab, me, null)
  const f = (congTy && congTy.tinhNang) || []
  if (f.length && f.indexOf(tab) < 0) return false
  if (me.role === 'admin') return true
  return (me.perms || []).indexOf(tab) >= 0
}

/* Tính năng công ty (CT_FEATURES = tab QS + trang nghiệp vụ): công ty tắt thì không ai thấy; các trang còn lại (PAGE_TABS) không bị khoá theo công ty */
const FEATURE_KEYS = new Set(qsStore.PERM_TABS.concat(qsStore.WORK_TABS).map(x => x[0]))
/* Quyền HIỆN 1 trang trên thanh bên / vào được route (data/navigation.js perm). Super thấy mọi trang
   (trang dữ liệu vẫn cần "Xem như công ty", WorkGate kiểm canTab). perm 'qs' = được ít nhất 1 tab QS. Mảng = được 1 trong số đó.
   Phân quyền 3 cấp (N21) đã nạp xong -> được xem ít nhất 1 tab của module (perm = khoá module); chưa nạp / lỗi -> legacyCanPage */
export function canPage(perm, me = S.me, congTy = S.congTy) {
  if (!me) return false
  if (!perm) return true
  if (Array.isArray(perm)) return perm.some(p => canPage(p, me, congTy))
  if (perm === 'baogia') return supplierSession(me, congTy) && can('qs', 'guibaogia')
  const v = viewFor(me, perm, 'page')
  return v === null ? legacyCanPage(perm, me, congTy) : v
}
/* Phiên của công ty nhà cung cấp (loại 'ncc'): theo companyType của GET /access/me; chưa nạp / máy chủ không gửi thì theo congTy.phanLoai */
export function supplierSession(me = S.me, congTy = S.congTy) {
  if (!me) return false
  const a = accessSnap()
  if (a.ready && a.companyType != null && a.uid === uidOf(me)) return a.companyType === 'ncc'
  return !!(congTy && congTy.phanLoai === 'ncc')
}
export function legacyCanPage(perm, me = S.me, congTy = S.congTy) {
  if (!me) return false
  if (!perm) return true
  if (Array.isArray(perm)) return perm.some(p => legacyCanPage(p, me, congTy))
  if (me.role === 'super') {
    // đang xem 1 công ty: 'qs' hiện khi công ty còn ít nhất 1 tab QS (như người dùng công ty đó)
    if (perm === 'qs') return !(readViewAs() && qsStore.viewAsFeatures_()) || qsStore.PERM_TABS.some(x => qsStore.ctHasFeature_(x[0], me, null))
    return !FEATURE_KEYS.has(perm) || qsStore.ctHasFeature_(perm, me, null)
  }
  if (perm === 'qs') return qsStore.PERM_TABS.some(x => qsStore.legacyCanTab(x[0], me, congTy))
  const f = (congTy && congTy.tinhNang) || []
  if (FEATURE_KEYS.has(perm) && f.length && f.indexOf(perm) < 0) return false
  if (me.role === 'admin') return true
  return (me.perms || []).indexOf(perm) >= 0
}

const subscribe = f => { subs.add(f); start(); return () => subs.delete(f) }
const snap = () => S
export function useWorkSession() {
  const s = useSyncExternalStore(subscribe, snap)
  useSyncExternalStore(subscribeAccess, accessSnap)   // vẽ lại khi quyền thực (N21) nạp xong / đổi
  qsStore.useQsStore(x => x.viewAsCt)                 // super "xem như": vẽ lại khi nạp xong tính năng công ty đang xem
  const viewAs = qsStore.useQsStore(x => x.viewAs)    // ... và khi đổi / thoát công ty đang xem
  return {
    ...s, canTab: tab => canTab(tab, s.me, s.congTy), canPage: perm => canPage(perm, s.me, s.congTy),
    // tên / màu công ty ở khung: super đang xem công ty khác công ty của mình -> null (qsStore.effCongTy_)
    congTy: qsStore.effCongTy_(s.me, s.congTy, viewAs), ownCongTy: s.congTy,   // ownCongTy: công ty của chính tài khoản
    login, logout, retry, saveProfile, changePassword,
  }
}
