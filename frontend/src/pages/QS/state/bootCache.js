/* Bản đệm dữ liệu khởi động của QS trong IndexedDB (dự án + danh mục SP + dòng bóc tách của dự án đang mở), để lần sau
   mở /qs (kể cả sau F5 / tab mới) vẽ ngay từ bản đệm rồi tải bản mới ở nền (store.js boot()).
   Chỉ giữ 1 bản, gắn với phiên + công ty "xem như" + danh sách mục bị bỏ (băm token|viewAs[|dấu vết quyền mục], không lưu token thô);
   quá 7 ngày bỏ. Quyền mục đổi giữa phiên thì xoá (store.js denyCheck_).
   Đăng xuất / hết phiên thì xoá (clearSession, qs:noauth). Mọi lỗi IndexedDB (trình duyệt chặn, ẩn danh...) coi như không có đệm.
   Lưu hai khoá ghi cùng một giao dịch: 'boot' nhỏ (k, id, savedAt, stamp, cur, lines) và 'boot:data' lớn (dự án + SP, ~25 MB).
   Hai bản phải cùng id mới dùng. stamp không đổi thì cachePut chỉ ghi lại phần nhỏ (không chép lại 25 MB, khỏi chặn luồng chính ~150 ms). */
const DB = 'qs-cache'
const STORE = 'kv'
const ID = 'boot'
const DATA = 'boot:data'
const MAX_AGE = 7 * 24 * 3600 * 1000

/* FNV-1a 32 bit, đủ để phân biệt phiên; không dùng để bảo mật */
export function cacheKey(s) {
  let h = 0x811c9dc5
  for (let i = 0; i < s.length; i++) { h ^= s.charCodeAt(i); h = Math.imul(h, 0x01000193) >>> 0 }
  return h.toString(16)
}

let dbp = null
function db() {
  if (!dbp) {
    dbp = new Promise((res, rej) => {
      if (typeof indexedDB === 'undefined') { rej(new Error('no indexedDB')); return }
      const r = indexedDB.open(DB, 1)
      r.onupgradeneeded = () => r.result.createObjectStore(STORE)
      r.onsuccess = () => res(r.result)
      r.onerror = () => rej(r.error)
    }).catch(e => { dbp = null; throw e })
  }
  return dbp
}

/* fn(store) -> hàm đọc kết quả khi giao dịch xong (hoặc không trả gì) */
function run(mode, fn) {
  return db().then(d => new Promise(res => {
    try {
      const tx = d.transaction(STORE, mode)
      const read = fn(tx.objectStore(STORE))
      tx.oncomplete = () => res(typeof read === 'function' ? read() : undefined)
      tx.onerror = tx.onabort = () => res(undefined)
    } catch (e) { res(undefined) }
  })).catch(() => undefined)
}

// IndexedDB treo / chậm bất thường thì coi như không có đệm (không để /qs kẹt chờ)
const withTimeout = p => Promise.race([p, new Promise(res => setTimeout(() => res(undefined), 1500))])
const fresh = (m, k) => !!m && m.k === k && !!m.id && Date.now() - m.savedAt < MAX_AGE

/* /bootstrap?v=3 bỏ ô trống trong raw của sản phẩm (nhẹ hơn nửa) và gửi kèm tên các cột đã bỏ (rawBlank).
   Gắn một object chung toàn '' làm prototype của raw: đọc raw[cột] vẫn ra '' như khi máy chủ gửi đủ.
   IndexedDB không giữ prototype nên đọc từ bản đệm phải gắn lại. */
export function rawBlank_(products, cols) {
  if (!Array.isArray(cols) || !cols.length) return
  const blank = {}
  cols.forEach(c => { blank[c] = '' })
  products.forEach(p => { if (p && p.raw) Object.setPrototypeOf(p.raw, blank) })
}

/* -> {k, savedAt, stamp, projects, products, rawBlank, cur, lines} hoặc null (không có / khác phiên / quá cũ / bản cũ một khoá) */
export async function cacheGet(k) {
  const r = await withTimeout(run('readonly', s => { const a = s.get(ID), b = s.get(DATA); return () => [a.result, b.result] }))
  const m = r && r[0], v = r && r[1]
  if (!fresh(m, k) || !v || v.k !== k || v.id !== m.id || !Array.isArray(v.projects) || !Array.isArray(v.products)) return null
  rawBlank_(v.products, v.rawBlank)
  return { k, savedAt: m.savedAt, stamp: m.stamp || '', projects: v.projects, products: v.products, rawBlank: v.rawBlank, cur: m.cur, lines: m.lines }
}

/* data = {projects, products, rawBlank, cur: mã dự án, lines, stamp?}; ghi khi trình duyệt rảnh (bản sao lớn không chặn lúc vẽ).
   stamp (băm phần dự án + SP máy chủ trả) trùng bản đang lưu của cùng khoá thì chỉ ghi phần nhỏ.
   valid(): lúc ghi phiên còn đúng không (đăng xuất / đổi công ty giữa chừng thì bỏ, không ghi sau cacheClear) */
let epoch = 0   // tăng mỗi lần cacheClear: bản ghi đang chờ lúc rảnh của phiên trước không được ghi lại sau khi xoá
export function cachePut(k, data, valid) {
  const e = epoch
  const go = () => {
    if (e !== epoch || (valid && !valid())) return
    const { projects, products, rawBlank, stamp, ...rest } = data
    run('readwrite', s => {
      const q = s.get(ID)
      q.onsuccess = () => {
        const m = q.result
        const same = !!stamp && fresh(m, k) && m.stamp === stamp
        const id = same ? m.id : Date.now().toString(36) + Math.random().toString(36).slice(2)
        if (!same) s.put({ k, id, projects, products, rawBlank }, DATA)
        s.put({ ...rest, k, id, savedAt: Date.now(), stamp: stamp || '' }, ID)
      }
    })
  }
  if (typeof requestIdleCallback === 'function') requestIdleCallback(go, { timeout: 3000 })
  else setTimeout(go, 500)
}

/* Số liệu gộp của 1 trang (Bảng điều khiển QS, Tổng quan Mua hàng): mở trang vẽ ngay số lần trước rồi tải bản mới ở nền.
   Cùng luật với bản khởi động: gắn khoá phiên k, quá 7 ngày bỏ, đăng xuất / đổi quyền thì xoá hết.
   -> {data, savedAt} hoặc null */
export async function viewGet(id, k) {
  const r = await withTimeout(run('readonly', s => { const q = s.get('view:' + id); return () => q.result }))
  return r && r.k === k && r.data && Date.now() - r.savedAt < MAX_AGE ? { data: r.data, savedAt: r.savedAt } : null
}
export function viewPut(id, k, data) {
  const e = epoch
  return db().then(() => { if (e === epoch) return run('readwrite', s => { s.put({ k, data, savedAt: Date.now() }, 'view:' + id) }) }).catch(() => undefined)
}

export function cacheClear() { epoch++; return run('readwrite', s => { s.clear() }) }
