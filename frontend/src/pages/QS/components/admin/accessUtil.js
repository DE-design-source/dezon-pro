/* Hàm thuần cho ma trận phân quyền 3 cấp (N21, AccessMatrix.jsx). "Tập quyền" = {module: {tab: [thao tác]}} đã mở rộng
   (không có "*", theo thứ tự danh mục, bỏ ô rỗng). Danh mục: GET /api/v1/access/catalog
   (backend/internal/modules/access/catalog.json). Bản máy chủ: access/grants.go (expand, legacyCompany, legacyStaff).
   Cấp 4 (mục nhỏ trong tab, tab.items): mỗi module có khoá dành riêng "!" = danh sách BỎ {tab: {mục: [thao tác bị bỏ]}}.
   Không có = được theo quyền tab; bỏ "view" = bỏ luôn mọi thao tác của mục. Tab không được xem thì không tính (đếm, hiển thị) danh sách bỏ,
   nhưng đọc / sửa / lưu vẫn giữ để bật lại tab không tự mở lại mục đã ẩn. Danh sách bỏ của trần không chép vào tập đang lưu (clipOwn). */
import { GRANT_TABS } from '../../state/store'

const TAB_ALL = '*'
const DENY = '!'
// Module khoá theo tính năng công ty (grants.go legacyFeatureModules) + module QS (mỗi tab = 1 khoá cũ)
const FEATURE_MODULES = { kinhdoanh: 1, thietke: 1, thicong: 1, hr: 1, muahang: 1 }
const QS = 'qs'

// Trang phụ của QS dùng chung quyền cũ của tab (grants.go legacyQsAlias)
const QS_ALIAS = { dsduan: 'duan', dsntk: 'duan', dsncc: 'sanpham' }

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

/* Giao với trần (ceil null = không giới hạn); mục nhỏ: HỢP danh sách bỏ của hai bên. Dùng để HIỂN THỊ / đếm, không dùng để lưu */
export function clipSet(s, ceil, cat) {
  const n = normSet(s, cat)
  if (!ceil) return n
  const out = {}
  Object.keys(n).forEach(m => {
    const mo = {}
    Object.keys(n[m]).forEach(t => {
      if (t === DENY) return
      const acts = n[m][t].filter(a => setHas(ceil, m, t, a))
      if (acts.length) mo[t] = acts
    })
    const d = normDeny(cat.modules.find(x => x.key === m), [n[m][DENY], ceil[m] && ceil[m][DENY]], viewOk(mo))
    if (d) mo[DENY] = d
    if (Object.keys(mo).length) out[m] = mo
  })
  return out
}

/* Bản để LƯU: quyền tab giao với trần, danh sách bỏ giữ nguyên của chính tập s (kể cả tab đang tắt / bị trần cắt), không chép danh
   sách bỏ của trần - máy chủ giao lại lúc đọc, chép vào thì mục vẫn kẹt ẩn sau khi trần được mở */
export function clipOwn(s, ceil, cat) {
  const n = normSet(s, cat, true)
  if (!ceil) return n
  const out = {}
  Object.keys(n).forEach(m => {
    const mo = {}
    Object.keys(n[m]).forEach(t => {
      if (t === DENY) { mo[DENY] = n[m][DENY]; return }
      const acts = n[m][t].filter(a => setHas(ceil, m, t, a))
      if (acts.length) mo[t] = acts
    })
    if (Object.keys(mo).length) out[m] = mo
  })
  return out
}

/* Chỉ phần quyền tab, không mang danh sách bỏ */
export function tabsOnly(s) {
  const out = {}
  Object.keys(s || {}).forEach(m => {
    const mo = { ...s[m] }
    delete mo[DENY]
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
   của tab đang tắt */
export function toGrants(s, cat, wildcard = false) {
  const n = normSet(s, cat, true)
  if (!cat) return n
  const out = {}
  cat.modules.forEach(m => {
    const hasItems = m.tabs.some(t => tabItems(t).length)
    if (!n[m.key] && !hasItems) return
    let mo = { ...n[m.key] }
    const deny = mo[DENY] || {}
    delete mo[DENY]
    if (wildcard && m.tabs.every(t => arr(mo[t.key]).length === t.actions.length)) {
      mo = { [TAB_ALL]: cat.actions.map(a => a.key).filter(a => m.tabs.some(t => t.actions.indexOf(a) >= 0)) }
    }
    if (hasItems) mo[DENY] = deny
    out[m.key] = mo
  })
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

/* Quyền nhân viên khi chưa đặt riêng: suy từ users.perms (grants.go legacyStaff) */
export function legacyStaffSet(perms, cat) {
  const out = {}
  if (!cat) return out
  const ks = arr(perms)
  cat.modules.forEach(m => {
    const mo = {}
    m.tabs.forEach(t => {
      const ok = m.key === QS ? qsLegacyOn(ks, t.key) : ks.indexOf(m.key) >= 0
      if (ok) mo[t.key] = t.actions.slice()
    })
    if (Object.keys(mo).length) out[m.key] = mo
  })
  return out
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
