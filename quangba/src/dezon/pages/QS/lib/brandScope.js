/* Mức xem theo thương hiệu ở hộp Tài khoản (khối BrandScope, bước lưu của UserModal) và ở trang Nhà cung cấp (me.brandScope).
   Mức: hidden (ẩn sản phẩm) < view (thấy, không giá) < price (thấy, có giá). Tên thương hiệu so như máy chủ (access nccNorm):
   NFC, gộp khoảng trắng, bỏ khoảng trắng đầu cuối, chữ thường; "" = Chưa ghi thương hiệu. */

export const LEVELS = ['hidden', 'view', 'price']
export const LEVEL_LABEL = { hidden: 'Ẩn', view: 'Thấy, không giá', price: 'Thấy, có giá' }
export const LEVEL_SHORT = { hidden: 'Ẩn', view: 'Không giá', price: 'Có giá' }
export const NO_BRAND = 'Chưa ghi thương hiệu'

export const brandNorm = v => String(v == null ? '' : v).normalize('NFC').replace(/\s+/g, ' ').trim().toLowerCase()
export const brandLabel = v => (brandNorm(v) === '' ? NO_BRAND : String(v))
export const lvOk = v => LEVELS.indexOf(v) >= 0
export const lvNorm = (v, d = 'view') => (lvOk(v) ? v : d)
export const lvRank = v => LEVELS.indexOf(lvNorm(v))

/* Danh sách [{name, level}] của máy chủ -> {khoá nccNorm: {name, level}}; lặp tên thì giữ mục sau cùng như máy chủ */
export function brandMap(list) {
  const m = {}
  ;(Array.isArray(list) ? list : []).forEach(x => {
    if (!x || !lvOk(x.level)) return
    const name = String(x.name == null ? '' : x.name)
    m[brandNorm(name)] = { name, level: x.level }
  })
  return m
}

/* Mức hiệu lực của thương hiệu: mục riêng, không có thì mặc định */
export const levelOf = (def, map, name) => { const e = map && map[brandNorm(name)]; return e ? e.level : lvNorm(def) }

/* Thân PUT: bỏ mục bằng mặc định, sắp theo khoá để so có đổi */
export function bsBrands(def, map) {
  return Object.keys(map || {}).filter(k => map[k].level !== def).sort()
    .map(k => ({ name: map[k].name, level: map[k].level }))
}
export const bsKey = (def, map) => JSON.stringify({ d: lvNorm(def), b: bsBrands(lvNorm(def), map).map(x => [brandNorm(x.name), x.level]) })

/* Danh sách hiện: options (cách viết trên sản phẩm) + thương hiệu đã đặt riêng không còn trên sản phẩm nào; gộp theo nccNorm, "" đứng đầu */
export function brandList(opts, map) {
  const seen = new Set()
  const rest = []
  ;(opts || []).map(String).concat(Object.keys(map || {}).map(k => map[k].name)).forEach(v => {
    const k = brandNorm(v)
    if (seen.has(k)) return
    seen.add(k)
    if (k !== '') rest.push(v)
  })
  return [''].concat(rest.sort((a, b) => a.localeCompare(b, 'vi')))
}

/* key0 không khớp lựa chọn nào: luôn gửi khi lưu */
export const BS_FORCE = '__force__'

/* Trần của Admin phụ đang sửa (GET brand-access của chính mình) -> {def, map}; null = không giới hạn */
export function bsCap(mine) {
  if (!mine) return null
  return { def: lvNorm(mine.defaultLevel), map: brandMap(mine.brands) }
}
/* Mức cao nhất cấp được cho thương hiệu name (null = mặc định) */
export const capLevel = (cap, name) => (!cap ? 'price' : name == null ? cap.def : levelOf(cap.def, cap.map, name))

/* Trạng thái đầu: r = GET của tài khoản đích (sửa), cap = trần của Admin phụ (tạo mới bắt đầu từ đó: máy chủ cho tài khoản mới
   kế thừa nên không đổi thì không gửi). Đích đang là quản trị công ty / super (GET trả price, không đọc dòng đã lưu): khối chỉ hiện
   khi đang hạ xuống nhân viên / Admin phụ -> bắt đầu từ mặc định "Thấy, không giá" và luôn gửi (ghi đè dòng cũ còn sót) */
export function bsInit(isEdit, tgtRole, r, cap) {
  if (isEdit && (tgtRole === 'admin' || tgtRole === 'super')) return { def0: 'view', map0: {}, key0: BS_FORCE }
  const def0 = isEdit ? lvNorm(r && r.defaultLevel) : cap ? cap.def : 'view'
  const map0 = isEdit ? brandMap(r && r.brands) : cap ? { ...cap.map } : {}
  return { def0, map0, key0: bsKey(def0, map0) }
}

/* Thân PUT brand-access khi lưu, null = không gửi. on: khối đang áp (đích là nhân viên / Admin phụ); wasAdm: tài khoản đang là
   quản trị công ty / super (đang hạ xuống) -> gửi cả khi chưa mở bước Phân quyền. ctMoved: super chuyển tài khoản sang công ty khác
   -> không gửi (danh sách thương hiệu đang hiện là của công ty cũ) */
export function bsPayload(on, phase, ctMoved, wasAdm, def, map, key0) {
  if (!on || ctMoved) return null
  if (phase !== 'ready') return wasAdm ? { defaultLevel: 'view', brands: [] } : null
  if (bsKey(def, map) === key0) return null
  return { defaultLevel: lvNorm(def), brands: bsBrands(lvNorm(def), map) }
}

/* me.brandScope ({defaultLevel, brands: {"<tên>": "<mức>"}}) -> hàm (tên) => mức; không có = không giới hạn (luôn price) */
export function scopeLevel(scope) {
  if (!scope || typeof scope !== 'object') return () => 'price'
  const def = lvNorm(scope.defaultLevel)
  const m = {}
  const b = scope.brands && typeof scope.brands === 'object' ? scope.brands : {}
  Object.keys(b).forEach(k => { if (lvOk(b[k])) m[brandNorm(k)] = b[k] })
  return name => { const k = brandNorm(name); return Object.prototype.hasOwnProperty.call(m, k) ? m[k] : def }
}
