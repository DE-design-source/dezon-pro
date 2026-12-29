/* Hàm thuần cho ma trận phân quyền 3 cấp (N21, AccessMatrix.jsx). "Tập quyền" = {module: {tab: [thao tác]}} đã mở rộng
   (không có "*", theo thứ tự danh mục, bỏ ô rỗng). Danh mục: GET /api/v1/access/catalog
   (backend/internal/modules/access/catalog.json). Bản máy chủ: access/grants.go (expand, legacyCompany, legacyStaff).
   Cấp 4 (mục nhỏ trong tab, tab.items): mỗi module có khoá dành riêng "!" = danh sách BỎ {tab: {mục: [thao tác bị bỏ]}}.
   Không có = được theo quyền tab; bỏ "view" = bỏ luôn mọi thao tác của mục. Tab không được xem thì không tính (đếm, hiển thị) danh sách bỏ,
   nhưng đọc / sửa / lưu vẫn giữ để bật lại tab không tự mở lại mục đã ẩn. Danh sách bỏ của trần không chép vào tập đang lưu (clipOwn).
   Quyền theo hạng mục (tab có "cats": true, mã cây TREE): khoá dành riêng "^" = {tab: {mã: {"*": ["view"] (ẩn dòng), mục cột: [thao tác bị bỏ]}}},
   mã theo thứ tự cây; hạng mục không đặt riêng theo cha gần nhất có đặt, {} = đặt riêng không bỏ gì. Bản máy chủ: access/cats.go. */
import { GRANT_TABS } from '../../state/store'
import { CT_FEATURES } from './adminUtil'

const TAB_ALL = '*'
const DENY = '!'
const CAT = '^'
const CAT_ROW = '*'
const CAT_GROUP = 'Cột của bảng'
const CODE_RE = /^[0-9]{1,3}(\.[0-9]{1,3}){0,5}$/
// Module khoá theo tính năng công ty (grants.go legacyFeatureModules) + module QS (mỗi tab = 1 khoá cũ)
const FEATURE_MODULES = { kinhdoanh: 1, thietke: 1, thicong: 1, hr: 1, muahang: 1 }
const QS = 'qs'

// Trang phụ của QS dùng chung quyền cũ của tab (grants.go legacyQsAlias)
const QS_ALIAS = { dsduan: 'duan', dsntk: 'duan', dsncc: 'sanpham', guibaogia: 'boc' }

const arr = v => (Array.isArray(v) ? v : [])
const tabItems = t => arr(t && t.items)
const findTab = (cat, m, t) => {
  const mo = cat && cat.modules.find(x => x.key === m)
  return (mo && mo.tabs.find(x => x.key === t)) || null
}

/* Các thao tác bị bỏ của 1 mục, theo danh mục: bỏ "view" = bỏ hết */
const denyActs = (it, list) => (list.indexOf('view') >= 0 ? it.actions.slice() : it.actions.filter(a => list.indexOf(a) >= 0))

/* Danh sách bỏ của module m gộp (HỢP) từ các nguồn, theo thứ tự danh mục; tabOk(khoá tab) = có tính tab đó không. Không có -> null */
function normDeny(m, srcs, tabOk) {
  const out = {}
  m.tabs.forEach(t => {
    if (!tabOk(t.key)) return
    const to = {}
    tabItems(t).forEach(it => {
      const have = []
      srcs.forEach(s => arr(s && s[t.key] && s[t.key][it.key]).forEach(a => have.push(a)))
      const acts = have.length ? denyActs(it, have) : []
      if (acts.length) to[it.key] = acts
    })
    if (Object.keys(to).length) out[t.key] = to
  })
  return Object.keys(out).length ? out : null
}
const viewOk = mo => t => arr(mo[t]).indexOf('view') >= 0

/* ---------- Quyền theo hạng mục (khoá "^") ---------- */
const isObj = v => !!v && typeof v === 'object' && !Array.isArray(v)
const parentCode = c => (c.lastIndexOf('.') > 0 ? c.slice(0, c.lastIndexOf('.')) : '')
// Thứ tự cây: 3.2.10 sau 3.2.9, cha trước con (cats.go codeLess)
const codeCmp = (a, b) => {
  const pa = a.split('.'), pb = b.split('.')
  for (let i = 0; i < pa.length && i < pb.length; i++) if (+pa[i] !== +pb[i]) return +pa[i] - +pb[i]
  return pa.length - pb.length
}
const rowHidden = e => arr(e && e[CAT_ROW]).indexOf('view') >= 0

/* Các mục đặt được theo hạng mục của tab: mục nhóm "Cột của bảng" */
export const catCols = tab => (tab && tab.cats ? tabItems(tab).filter(it => it.group === CAT_GROUP) : [])

/* 1 mục hạng mục theo danh mục: ẩn dòng = chỉ {"*": ["view"]}; cột lạ / thao tác lạ bị bỏ; null = không phải object */
function normCatEntry(tab, e) {
  if (!isObj(e)) return null
  if (rowHidden(e)) return { [CAT_ROW]: ['view'] }
  const out = {}
  catCols(tab).forEach(it => {
    const l = arr(e[it.key])
    const acts = l.length ? denyActs(it, l) : []
    if (acts.length) out[it.key] = acts
  })
  return out
}

/* Mục đặt riêng gần nhất (chính nó hoặc cha) trong bảng mã của 1 tab: {code, entry} | null */
function resolveIn(tc, code) {
  if (!isObj(tc)) return null
  for (let c = String(code || ''); c; c = parentCode(c)) if (isObj(tc[c])) return { code: c, entry: tc[c] }
  return null
}

/* Thao tác a của mục item bị bỏ theo 1 bảng mã tc (dòng ẩn = bỏ hết) */
function catDeniedIn(tc, code, item, a) {
  const r = resolveIn(tc, code)
  if (!r) return false
  if (rowHidden(r.entry)) return true
  if (item === CAT_ROW) return false
  const l = arr(r.entry[item])
  return l.indexOf(a) >= 0 || l.indexOf('view') >= 0
}

/* Quyền hạng mục của module m gộp (HỢP phần bị bỏ, mỗi nguồn tự tính con theo cha) từ các nguồn, chỉ tab tabOk -> {tab: {mã: mục}} | null.
   1 nguồn = chuẩn hoá; nhiều nguồn = trải ra ở mọi mã có đặt ở bất kỳ nguồn nào (như cats.go addCats) */
function normCats(m, srcs, tabOk) {
  const out = {}
  m.tabs.forEach(t => {
    if (!t.cats || !tabOk(t.key)) return
    const tcs = srcs.map(s => (isObj(s) && isObj(s[t.key]) ? s[t.key] : null)).filter(Boolean)
    if (!tcs.length) return
    const codes = []
    tcs.forEach(tc => Object.keys(tc).forEach(c => { if (CODE_RE.test(c) && isObj(tc[c]) && codes.indexOf(c) < 0) codes.push(c) }))
    codes.sort(codeCmp)
    const to = {}
    codes.forEach(c => {
      if (tcs.length === 1) { to[c] = normCatEntry(t, tcs[0][c]); return }
      if (tcs.some(tc => catDeniedIn(tc, c, CAT_ROW, 'view'))) { to[c] = { [CAT_ROW]: ['view'] }; return }
      const e = {}
      catCols(t).forEach(it => {
        const acts = it.actions.filter(a => tcs.some(tc => catDeniedIn(tc, c, it.key, a)))
        if (acts.length) e[it.key] = acts
      })
      to[c] = e
    })
    if (codes.length) out[t.key] = to
  })
  return Object.keys(out).length ? out : null
}

/* Chuẩn hoá theo danh mục: bỏ module / tab / thao tác / mục lạ, giữ thứ tự danh mục, bỏ ô rỗng.
   keepDeny: giữ cả danh sách bỏ của tab đang tắt xem (sửa / so / lưu: tắt rồi bật lại tab không tự mở lại mục đã ẩn) */
export function normSet(s, cat, keepDeny = false) {
  const out = {}
  if (!s || !cat) return out
  cat.modules.forEach(m => {
    const sm = s[m.key]
    if (!sm) return
    const mo = {}
    m.tabs.forEach(t => {
      const have = arr(sm[t.key])
      const acts = t.actions.filter(a => have.indexOf(a) >= 0)
      if (acts.length) mo[t.key] = acts
    })
    const d = normDeny(m, [sm[DENY]], keepDeny ? () => true : viewOk(mo))
    if (d) mo[DENY] = d
    const c = normCats(m, [sm[CAT]], keepDeny ? () => true : viewOk(mo))
    if (c) mo[CAT] = c
    if (Object.keys(mo).length) out[m.key] = mo
  })
  return out
}

/* grants đã lưu ({module: {tab | "*": [...], "!": {...}}}) -> tập quyền; "*" áp cho mọi tab, trừ thao tác tab không có.
   Giữ danh sách bỏ của cả tab đang tắt */
export function expandGrants(raw, cat) {
  const out = {}
  if (!raw || typeof raw !== 'object' || !cat) return out
  cat.modules.forEach(m => {
    const g = raw[m.key]
    if (!g || typeof g !== 'object') return
    const star = arr(g[TAB_ALL])
    const mo = {}
    m.tabs.forEach(t => {
      const have = star.concat(arr(g[t.key]))
      const acts = t.actions.filter(a => have.indexOf(a) >= 0)
      if (acts.length) mo[t.key] = acts
    })
    const d = normDeny(m, [g[DENY]], () => true)
    if (d) mo[DENY] = d
    const c = normCats(m, [g[CAT]], () => true)
    if (c) mo[CAT] = c
    if (Object.keys(mo).length) out[m.key] = mo
  })
  return out
}

export const setHas = (s, m, t, a) => !!(s && s[m] && arr(s[m][t]).indexOf(a) >= 0)

/* ---------- Cấp 4: mục nhỏ trong tab ---------- */
export const itemDenied = (s, m, t, item, a = 'view') => {
  const d = s && s[m] && s[m][DENY] && s[m][DENY][t]
  const l = arr(d && d[item])
  return l.indexOf(a) >= 0 || l.indexOf('view') >= 0
}

/* Được thao tác (view / edit) ở mục: tab có thao tác đó và mục không bị bỏ */
export const itemHas = (s, m, t, item, a = 'view') => setHas(s, m, t, a) && !itemDenied(s, m, t, item, a)

/* Bật / tắt thao tác của 1 mục (hoặc nhiều mục cùng tab) -> tập quyền mới. Tắt Xem = tắt luôn Sửa, bật Sửa = bật luôn Xem,
   bật Xem không tự bật Sửa (bấm thêm ô Sửa); riêng khi ô Sửa đang không bấm được (tab chưa có Sửa hoặc trần ceil chặn) thì gỡ luôn
   phần bỏ Sửa, không để sót lại một mục chỉ xem không gỡ được */
export function setItem(s, cat, m, t, items, action, on, ceil = null) {
  const tab = findTab(cat, m, t)
  if (!tab) return s
  const keys = Array.isArray(items) ? items : [items]
  const next = JSON.parse(JSON.stringify(s || {}))
  const mo = next[m] = next[m] || {}
  const dm = mo[DENY] = mo[DENY] || {}
  const dt = dm[t] = dm[t] || {}
  tabItems(tab).forEach(it => {
    if (keys.indexOf(it.key) < 0 || it.actions.indexOf(action) < 0) return
    const cur = denyActs(it, arr(dt[it.key]))
    if (action === 'view') {
      const can = a => setHas(s, m, t, a) && (!ceil || itemHas(ceil, m, t, it.key, a))
      if (!on) dt[it.key] = it.actions.slice()
      else if (cur.indexOf('view') >= 0) dt[it.key] = cur.filter(a => a !== 'view' && can(a))
    }
    else if (on) dt[it.key] = cur.filter(a => a !== action && a !== 'view')
    else if (cur.indexOf(action) < 0) dt[it.key] = cur.concat(action)
  })
  return normSet(next, cat, true)
}

/* Đếm mục của 1 tab (t) hoặc cả module (t bỏ trống), chỉ tính tab được xem: total mục, shown đang xem được, hidden bị ẩn,
   readonly (xem được, tab được sửa nhưng riêng mục bị bỏ Sửa); hiddenLabels / readonlyLabels = nhãn các mục đó */
export function countItems(s, cat, m, t) {
  const out = { total: 0, shown: 0, hidden: 0, readonly: 0, hiddenLabels: [], readonlyLabels: [] }
  const mo = cat && cat.modules.find(x => x.key === m)
  if (!mo) return out
  mo.tabs.forEach(tb => {
    if ((t && tb.key !== t) || !setHas(s, m, tb.key, 'view')) return
    tabItems(tb).forEach(it => {
      out.total++
      if (itemDenied(s, m, tb.key, it.key)) { out.hidden++; out.hiddenLabels.push(it.label); return }
      out.shown++
      if (it.actions.indexOf('edit') >= 0 && setHas(s, m, tb.key, 'edit') && itemDenied(s, m, tb.key, it.key, 'edit')) { out.readonly++; out.readonlyLabels.push(it.label) }
    })
  })
  return out
}

/* Nhóm các mục của tab theo item.group, giữ thứ tự danh mục: [{label, items}] */
export function itemGroups(tab) {
  const out = []
  tabItems(tab).forEach(it => {
    const g = out.find(x => x.label === (it.group || ''))
    if (g) g.items.push(it)
    else out.push({ label: it.group || '', items: [it] })
  })
  return out
}

/* Giao với trần (ceil null = không giới hạn); mục nhỏ, hạng mục: HỢP phần bị bỏ của hai bên. Dùng để HIỂN THỊ / đếm, không dùng để lưu */
export function clipSet(s, ceil, cat) {
  const n = normSet(s, cat)
  if (!ceil) return n
  const out = {}
  Object.keys(n).forEach(m => {
    const mo = {}
    Object.keys(n[m]).forEach(t => {
      if (t === DENY || t === CAT) return
      const acts = n[m][t].filter(a => setHas(ceil, m, t, a))
      if (acts.length) mo[t] = acts
    })
    const cm = cat.modules.find(x => x.key === m)
    const d = normDeny(cm, [n[m][DENY], ceil[m] && ceil[m][DENY]], viewOk(mo))
    if (d) mo[DENY] = d
    const c = normCats(cm, [n[m][CAT], ceil[m] && ceil[m][CAT]], viewOk(mo))
    if (c) mo[CAT] = c
    if (Object.keys(mo).length) out[m] = mo
  })
  return out
}

/* Bản để LƯU: quyền tab giao với trần, danh sách bỏ và quyền hạng mục giữ nguyên của chính tập s (kể cả tab đang tắt / bị trần cắt), không chép danh
   sách bỏ của trần - máy chủ giao lại lúc đọc, chép vào thì mục vẫn kẹt ẩn sau khi trần được mở */
export function clipOwn(s, ceil, cat) {
  const n = normSet(s, cat, true)
  if (!ceil) return n
  const out = {}
  Object.keys(n).forEach(m => {
    const mo = {}
    Object.keys(n[m]).forEach(t => {
      if (t === DENY || t === CAT) { mo[t] = n[m][t]; return }
      const acts = n[m][t].filter(a => setHas(ceil, m, t, a))
      if (acts.length) mo[t] = acts
    })
    if (Object.keys(mo).length) out[m] = mo
  })
  return out
}

/* Chỉ phần quyền tab, không mang danh sách bỏ, quyền hạng mục */
export function tabsOnly(s) {
  const out = {}
  Object.keys(s || {}).forEach(m => {
    const mo = { ...s[m] }
    delete mo[DENY]
    delete mo[CAT]
    if (Object.keys(mo).length) out[m] = mo
  })
  return out
}

/* Bỏ quyền hạng mục, giữ quyền tab + danh sách bỏ: chế độ "Theo mặc định cũ" không có hạng mục đặt riêng (phần trong fallback là của trần) */
export function dropCats(s) {
  const out = {}
  Object.keys(s || {}).forEach(m => {
    const mo = { ...s[m] }
    delete mo[CAT]
    if (Object.keys(mo).length) out[m] = mo
  })
  return out
}

/* Đếm số ô (tab x thao tác), không tính mục nhỏ */
export function countSet(s) {
  let n = 0
  Object.keys(s || {}).forEach(m => Object.keys(s[m]).forEach(t => { n += arr(s[m][t]).length }))
  return n
}

/* Số module có ít nhất 1 tab được xem */
export const countModules = s => Object.keys(s || {}).filter(m => Object.keys(s[m]).some(t => setHas(s, m, t, 'view'))).length

export function sameSet(a, b, cat) {
  if (a == null || b == null) return a == null && b == null
  return JSON.stringify(normSet(a, cat, true)) === JSON.stringify(normSet(b, cat, true))
}

export function fullSet(cat) {
  const out = {}
  if (!cat) return out
  cat.modules.forEach(m => { out[m.key] = {}; m.tabs.forEach(t => { out[m.key][t.key] = t.actions.slice() }) })
  return out
}

/* Tập quyền -> grants gửi máy chủ. wildcard: module đủ mọi thao tác ở mọi tab ghi gọn {"*": [...]}
   (tab thêm vào danh mục sau này tự có) - dùng cho trần công ty.
   Module có mục nhỏ luôn gửi "!" (không bỏ mục nào = {}) để máy chủ thay danh sách bỏ đang lưu (không gửi = giữ); gửi cả mục bị bỏ
   của tab đang tắt. Module có tab đặt theo hạng mục cũng luôn gửi "^" (không có = {}) */
export function toGrants(s, cat, wildcard = false) {
  const n = normSet(s, cat, true)
  if (!cat) return n
  const out = {}
  cat.modules.forEach(m => {
    const hasItems = m.tabs.some(t => tabItems(t).length)
    const hasCats = m.tabs.some(t => t.cats)
    if (!n[m.key] && !hasItems && !hasCats) return
    let mo = { ...n[m.key] }
    const deny = mo[DENY] || {}
    const cats = mo[CAT] || {}
    delete mo[DENY]
    delete mo[CAT]
    if (wildcard && m.tabs.every(t => arr(mo[t.key]).length === t.actions.length)) {
      mo = { [TAB_ALL]: cat.actions.map(a => a.key).filter(a => m.tabs.some(t => t.actions.indexOf(a) >= 0)) }
    }
    if (hasItems) mo[DENY] = deny
    if (hasCats) mo[CAT] = cats
    out[m.key] = mo
  })
  return out
}

/* ---------- Quyền theo hạng mục: đọc / sửa 1 hạng mục (mã code) của tab t ---------- */
const catTab = (s, m, t) => (s && s[m] && isObj(s[m][CAT]) && isObj(s[m][CAT][t]) ? s[m][CAT][t] : null)

/* Mục đặt riêng gần nhất (chính nó hoặc cha) của hạng mục: {code, entry} | null (không có = không giới hạn) */
export const catEntry = (s, m, t, code) => resolveIn(catTab(s, m, t), code)

/* Hạng mục code ở tab t: dòng bị ẩn (item "*") / thao tác a của cột item bị bỏ - chỉ theo quyền hạng mục, không tính "!" của tab */
export const catDenied = (s, m, t, code, item = CAT_ROW, a = 'view') => catDeniedIn(catTab(s, m, t), code, item, a)

/* Trạng thái hiển thị: kind 'own' (đặt riêng) | 'inherit' (theo cha có đặt) | 'default' (không ai đặt);
   from = mã đang quyết định; entry = mục đang áp dụng ({} khi không có); hidden = dòng bị ẩn; cols = số cột bị bỏ;
   upHidden = hạng mục cha (theo cha gần nhất có đặt, mã upFrom) đang ẩn dòng */
export function catState(s, m, t, code) {
  const r = catEntry(s, m, t, code)
  const e = r ? r.entry : {}
  const up = resolveIn(catTab(s, m, t), parentCode(code))
  return {
    upHidden: !!up && rowHidden(up.entry),
    upFrom: up ? up.code : '',
    kind: !r ? 'default' : r.code === code ? 'own' : 'inherit',
    from: r ? r.code : '',
    entry: e,
    hidden: rowHidden(e),
    cols: rowHidden(e) ? 0 : Object.keys(e).filter(k => k !== CAT_ROW && arr(e[k]).length).length,
  }
}

const sameEntry = (tab, a, b) => JSON.stringify(normCatEntry(tab, a)) === JSON.stringify(normCatEntry(tab, b))

/* Sửa bảng mã của tab t trên bản sao của s: fn(tc) -> tập quyền mới đã chuẩn hoá (giữ cả tab đang tắt) */
function editCats(s, cat, m, t, fn) {
  const next = JSON.parse(JSON.stringify(s || {}))
  const mo = next[m] = next[m] || {}
  const cm = mo[CAT] = isObj(mo[CAT]) ? mo[CAT] : {}
  const tc = cm[t] = isObj(cm[t]) ? cm[t] : {}
  fn(tc)
  if (!Object.keys(tc).length) delete cm[t]
  if (!Object.keys(cm).length) delete mo[CAT]
  return normSet(next, cat, true)
}

/* Mục riêng của các hạng mục con (cả cháu) của code ở tab t: {mã: mục} (bản sao) - để giữ lại trước khi ẩn cả nhánh.
   self: lấy cả mục riêng của chính code (ẩn sẽ ghi đè mục đó) */
export function catBranch(s, m, t, code, self = false) {
  const tc = catTab(s, m, t) || {}
  const out = {}
  Object.keys(tc).forEach(c => {
    if ((c.indexOf(code + '.') === 0 || (self && c === code)) && isObj(tc[c])) out[c] = JSON.parse(JSON.stringify(tc[c]))
  })
  return out
}

/* Hiện / ẩn dòng của hạng mục. Ẩn: đặt riêng {"*": ["view"]} và bỏ mục riêng của các hạng mục con (cả nhánh ẩn theo).
   Hiện lại hạng mục đang ẩn riêng: bỏ mục riêng (về theo cha / mặc định); restore = {mã: mục} (catBranch(..., true) lúc ẩn):
   đặt lại mục riêng cũ của chính code (nếu không phải ẩn dòng) và của mã con chưa có mục riêng */
export function setCatRow(s, cat, m, t, code, on, restore = null) {
  return editCats(s, cat, m, t, tc => {
    if (!on) {
      Object.keys(tc).forEach(c => { if (c.indexOf(code + '.') === 0) delete tc[c] })
      tc[code] = { [CAT_ROW]: ['view'] }
      return
    }
    if (!isObj(tc[code]) || !rowHidden(tc[code])) return
    delete tc[code]
    const mine = restore && restore[code]
    if (isObj(mine) && !rowHidden(mine)) tc[code] = JSON.parse(JSON.stringify(mine))
    Object.keys(restore || {}).forEach(c => {
      if (c.indexOf(code + '.') === 0 && !isObj(tc[c]) && isObj(restore[c])) tc[c] = JSON.parse(JSON.stringify(restore[c]))
    })
  })
}

/* Bật / tắt thao tác action của cột item ở hạng mục code (cùng luật setItem: tắt Xem = tắt Sửa, bật Sửa = bật Xem, bật Xem không tự
   bật Sửa trừ khi ô Sửa không bấm được). Hạng mục đang theo cha: chép mục của cha thành mục riêng rồi mới sửa;
   sửa xong giống hệt phần nhận từ cha thì bỏ mục riêng. Dòng đang ẩn: không đổi.
   ceil: trần (cả quyền hạng mục của trần) để biết ô Sửa có bấm được không */
export function setCatItem(s, cat, m, t, code, item, action, on, ceil = null) {
  const tab = findTab(cat, m, t)
  const it = catCols(tab).find(x => x.key === item)
  if (!it || it.actions.indexOf(action) < 0) return s
  const can = a => setHas(s, m, t, a) && !itemDenied(s, m, t, item, a) &&
    (!ceil || (itemHas(ceil, m, t, item, a) && !catDenied(ceil, m, t, code, item, a)))
  let same = false
  const next = editCats(s, cat, m, t, tc => {
    if (!isObj(tc[code])) {
      const up = resolveIn(tc, code)
      tc[code] = up ? JSON.parse(JSON.stringify(up.entry)) : {}
    }
    const e = tc[code]
    if (rowHidden(e)) { same = true; return }
    const cur = denyActs(it, arr(e[item]))
    let l = cur
    if (action === 'view') {
      if (!on) l = it.actions.slice()
      else if (cur.indexOf('view') >= 0) l = cur.filter(a => a !== 'view' && can(a))
    }
    else if (on) l = cur.filter(a => a !== action && a !== 'view')
    else if (cur.indexOf(action) < 0) l = cur.concat(action)
    if (l.length) e[item] = l
    else delete e[item]
    // giống hệt phần nhận từ cha (không cha: không bỏ gì) -> bỏ mục riêng, về theo cha / mặc định
    const up = resolveIn(tc, parentCode(code))
    if (sameEntry(tab, e, up ? up.entry : {})) delete tc[code]
  })
  return same ? s : next
}

/* Bỏ mục riêng của hạng mục (về theo cha / mặc định) */
export const clearCat = (s, cat, m, t, code) => editCats(s, cat, m, t, tc => { delete tc[code] })

/* Mục riêng của hạng mục code là giới hạn từ trần, bỏ đi cũng không được: người lưu không phải super thì máy chủ gộp quyền hạng mục
   của người lưu vào tập được lưu (access/service.go prepare, cats.go addCats: mọi mã trần có đặt đều thành mục riêng). Đúng khi trần
   đặt riêng đúng mã code và phần bị bỏ sau khi gộp với trần như nhau dù giữ mục riêng hay về theo cha */
export function catCeilFixed(s, cat, ceil, m, t, code) {
  const tab = findTab(cat, m, t)
  const tc = catTab(s, m, t)
  const cc = catTab(ceil, m, t)
  if (!tab || !tc || !cc || !isObj(tc[code]) || !isObj(cc[code])) return false
  const rest = { ...tc }
  delete rest[code]
  const same = (item, a) => (catDeniedIn(cc, code, item, a) || catDeniedIn(tc, code, item, a)) ===
    (catDeniedIn(cc, code, item, a) || catDeniedIn(rest, code, item, a))
  return same(CAT_ROW, 'view') && catCols(tab).every(it => it.actions.every(a => same(it.key, a)))
}

/* Đếm mục riêng của tab t (hoặc mọi tab có hạng mục của module m khi t bỏ trống), chỉ tính tab được xem: own = số mã đặt riêng,
   limited = số mã đặt riêng có giới hạn (ẩn dòng / bỏ cột), hidden = số mã ẩn dòng, codes = các mã có giới hạn */
export function countCats(s, cat, m, t) {
  const out = { own: 0, limited: 0, hidden: 0, codes: [] }
  const mo = cat && cat.modules.find(x => x.key === m)
  if (!mo) return out
  mo.tabs.forEach(tb => {
    if (!tb.cats || (t && tb.key !== t) || !setHas(s, m, tb.key, 'view')) return
    const tc = catTab(s, m, tb.key) || {}
    Object.keys(tc).forEach(c => {
      if (!isObj(tc[c])) return
      out.own++
      const st = catState(s, m, tb.key, c)
      if (st.hidden) out.hidden++
      if (st.hidden || st.cols) { out.limited++; out.codes.push(c) }
    })
  })
  out.codes.sort(codeCmp)   // khoá dạng số ("3", "4") luôn đứng trước trong object JS: xếp lại theo cây
  return out
}

/* Tab QS bật theo khoá cũ: khoá của chính nó, hoặc của tab mà nó dùng chung quyền (grants.go putQsLegacy) */
const qsLegacyOn = (keys, tab) => keys.indexOf(tab) >= 0 || (!!QS_ALIAS[tab] && keys.indexOf(QS_ALIAS[tab]) >= 0)

/* Trần công ty khi chưa đặt riêng: suy từ tính năng công ty (grants.go legacyCompany). Rỗng = mọi thứ */
export function legacyCompanySet(feats, cat) {
  const list = arr(feats).filter(Boolean)
  if (!list.length) return fullSet(cat)
  const out = {}
  if (!cat) return out
  cat.modules.forEach(m => {
    const mo = {}
    m.tabs.forEach(t => {
      const ok = m.key === QS ? qsLegacyOn(list, t.key) : (!FEATURE_MODULES[m.key] || list.indexOf(m.key) >= 0)
      if (ok) mo[t.key] = t.actions.slice()
    })
    if (Object.keys(mo).length) out[m.key] = mo
  })
  return out
}

/* Tab mà quyền kiểu cũ của nhân viên chỉ được các thao tác này (grants.go legacyStaffLimit): Marketing > Nhiệm vụ "Tạo" = lead, phải tick riêng */
const LEGACY_STAFF_LIMIT = { marketing: { tasks: ['view'] } }

/* Quyền nhân viên khi chưa đặt riêng: suy từ users.perms (grants.go legacyStaff) */
export function legacyStaffSet(perms, cat) {
  const out = {}
  if (!cat) return out
  const ks = arr(perms)
  cat.modules.forEach(m => {
    const mo = {}
    m.tabs.forEach(t => {
      const ok = m.key === QS ? qsLegacyOn(ks, t.key) : ks.indexOf(m.key) >= 0
      const only = LEGACY_STAFF_LIMIT[m.key] && LEGACY_STAFF_LIMIT[m.key][t.key]
      if (ok) mo[t.key] = only ? t.actions.filter(a => only.indexOf(a) >= 0) : t.actions.slice()
    })
    if (Object.keys(mo).length) out[m.key] = mo
  })
  return out
}

/* Ngược của legacyCompanySet: khoá tính năng công ty (companies.features) suy từ trần quyền đã đặt riêng, để danh sách công ty, chế độ
   "xem như" và cổng cũ khớp với Phân quyền. Tab QS được xem -> khoá của nó (trang phụ: tab nó dùng chung quyền);
   module khoá theo tính năng có tab được xem -> khoá module */
export function companyFeats(s) {
  const on = {}
  Object.keys(s || {}).forEach(m => {
    if (m !== QS && !FEATURE_MODULES[m]) return
    Object.keys(s[m]).forEach(t => { if (setHas(s, m, t, 'view')) on[m === QS ? QS_ALIAS[t] || t : m] = 1 })
  })
  return CT_FEATURES.map(x => x[0]).filter(k => on[k])
}

/* Khoá quyền cũ (users.perms) suy từ tập quyền, để các cổng cũ (canTab / canPage, máy chủ) vẫn chạy:
   tab QS được xem -> khoá tab; module khác có tab được xem -> khoá module; 'muahang' = tab Mua hàng QS hoặc trang Mua hàng */
export function legacyKeys(s) {
  const on = {}
  Object.keys(s || {}).forEach(m => {
    Object.keys(s[m]).forEach(t => {
      if (!setHas(s, m, t, 'view')) return
      on[m === QS ? t : m] = 1
    })
  })
  return GRANT_TABS.map(t => t[0]).filter(k => on[k])
}
