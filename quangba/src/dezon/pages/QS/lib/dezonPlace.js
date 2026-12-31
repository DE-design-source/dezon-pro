/* Mức thương hiệu Dezon theo nơi (chia sẻ Dezon, GET /dezon-share/mine): cắt dòng kho chung (spChung) ở Danh sách sản phẩm
   ("sanpham") và khung chọn sản phẩm của Bóc tách ("boc"). Máy chủ gửi dòng theo mức cao nhất của các nơi (ProductLevel); ở đây
   cắt tiếp theo đúng nơi: hidden = bỏ dòng, view = bản sao đã ẩn giá như máy chủ (catSP với giaChiaSe: số -> 0, chuỗi -> "",
   khoá "_an" liệt kê khoá đã ẩn), price = giữ nguyên. Nơi "ncc" (tab Nhà cung cấp): thương hiệu mức hidden không gom dòng kho chung
   vào thẻ nhà cung cấp, mức view thì ẩn giá. Dòng kho chung ghi nhà cung cấp được chỉ định cho tài khoản đang đăng nhập (ownNcc, N62) luôn giữ nguyên, có giá ở cả ba nơi;
   nhà cung cấp có giới hạn thương hiệu (ownNccBrands, N65) thì chỉ dòng ghi thương hiệu trong giới hạn.
   Chỉ là cách hiện; máy chủ là nơi quyết định. */
import { brandNorm, lvOk } from './brandScope.js'

const NOI_KEYS = ['sanpham', 'boc', 'ncc']
export const NOI_ALL = Object.freeze({ sanpham: true, boc: true, brand: null, own: null, ownTh: null })
const HIDE_ALL = Object.freeze({ default: 'hidden', levels: Object.freeze({}) })

/* {default, levels: {"<tên>": mức}} của máy chủ -> {default, levels: {brandNorm: mức}}; lặp tên giữ mục sau cùng */
function placeNorm(x) {
  if (!x || typeof x !== 'object') return null
  const levels = {}
  const l = x.levels && typeof x.levels === 'object' ? x.levels : {}
  Object.keys(l).forEach(k => { if (lvOk(l[k])) levels[brandNorm(k)] = l[k] })
  return { default: lvOk(x.default) ? x.default : 'price', levels }
}

/* Tên nhà cung cấp được chỉ định -> mảng khoá brandNorm đã sắp, bỏ trùng (so JSON ở dezonNoiSame không phụ thuộc thứ tự); không có -> null */
function ownNorm(x) {
  const ks = [...new Set((Array.isArray(x) ? x : []).map(brandNorm).filter(Boolean))].sort()
  return ks.length ? ks : null
}

/* {"<tên nhà cung cấp>": [thương hiệu]} -> {khoá brandNorm nhà cung cấp: [khoá brandNorm thương hiệu đã sắp, bỏ trùng]}, khoá sắp theo
   thứ tự (so JSON ổn định); chỉ nhà cung cấp có trong own và danh sách khác rỗng (rỗng = mọi thương hiệu); không có -> null */
function ownThNorm(x, own) {
  if (!own || !x || typeof x !== 'object' || Array.isArray(x)) return null
  const m = {}
  Object.keys(x).forEach(k => {
    const nk = brandNorm(k)
    if (!nk || own.indexOf(nk) < 0 || !Array.isArray(x[k])) return
    const l = x[k].map(brandNorm).filter(Boolean)
    if (l.length) m[nk] = (m[nk] || []).concat(l)
  })
  const ks = Object.keys(m).sort()
  if (!ks.length) return null
  const out = {}
  ks.forEach(k => { out[k] = [...new Set(m[k])].sort() })
  return out
}

/* Thân GET /dezon-share/mine -> store.dezonNoi {sanpham, boc, brand: {sanpham, boc, ncc} | null, own: [khoá nhà cung cấp] | null,
   ownTh: {khoá nhà cung cấp: [khoá thương hiệu]} | null}; máy chủ cũ (chưa có brandNoi / ownNcc / ownNccBrands) -> null */
export function dezonNoiOf(r) {
  const n = r && r.spNoi && typeof r.spNoi === 'object' ? r.spNoi : {}
  const b = r && r.brandNoi && typeof r.brandNoi === 'object' ? r.brandNoi : null
  const own = ownNorm(r && r.ownNcc)
  const out = { sanpham: n.sanpham !== false, boc: n.boc !== false, brand: null, own, ownTh: ownThNorm(r && r.ownNccBrands, own) }
  if (b) {
    const brand = {}
    NOI_KEYS.forEach(p => { const v = placeNorm(b[p]); if (v) brand[p] = v })
    if (Object.keys(brand).length) out.brand = brand
  }
  return out
}

/* Hai giá trị dezonNoi giống nhau (để store giữ nguyên đối tượng, useMemo không tính lại) */
export const dezonNoiSame = (a, b) => JSON.stringify(a || NOI_ALL) === JSON.stringify(b || NOI_ALL)

/* Cấu hình của 1 nơi để cắt; null = không cắt gì (chưa nạp, lỗi, mọi thương hiệu có giá). Nơi bị tắt hẳn = mọi thương hiệu Ẩn.
   own (Set khoá) = nhà cung cấp được chỉ định, không bị cắt (ownTh = giới hạn thương hiệu của họ, như dezonNoi.ownTh) */
export function placeCfg(noi, place) {
  const c = baseCfg(noi, place)
  return c && noi.own ? { ...c, own: new Set(noi.own), ownTh: noi.ownTh || null } : c
}

function baseCfg(noi, place) {
  if (!noi) return null
  if (noi[place] === false) return HIDE_ALL
  const c = noi.brand && noi.brand[place]
  if (!c) return null
  if (c.default === 'price' && Object.keys(c.levels).every(k => c.levels[k] === 'price')) return null
  return c
}

const brandOf = p => {
  const v = p.thuongHieu != null && p.thuongHieu !== '' ? p.thuongHieu : (p.raw && p.raw.thuong_hieu)
  return v == null ? '' : v
}
export const nccOf = p => (p.ncc != null && p.ncc !== '' ? p.ncc : (p.raw && p.raw.nha_cung_cap))

/* Dòng p thuộc phần được chỉ định: nhà cung cấp có trong own (hasNcc) và không giới hạn thương hiệu hoặc thương hiệu của dòng trong
   giới hạn (dòng không ghi thương hiệu của nhà cung cấp có giới hạn thì không thuộc), như máy chủ OwnProductOf */
function ownHit(p, hasNcc, ownTh) {
  const k = brandNorm(nccOf(p))
  if (!hasNcc(k)) return false
  const lim = ownTh && has(ownTh, k) ? ownTh[k] : null
  return !lim || lim.indexOf(brandNorm(brandOf(p))) >= 0
}

/* Dòng kho chung thuộc phần được chỉ định cho tài khoản đang đăng nhập */
export const isOwnRow = (p, noi) => !!(noi && noi.own && p && p.spChung === true && ownHit(p, k => noi.own.indexOf(k) >= 0, noi.ownTh))

/* Dòng được chỉ định mà công ty không được thấy thương hiệu ở nơi nào: chỉ xem, không "Tạo bản sao riêng" (máy chủ trả 403, CopySharedProduct) */
export const isCopyOff = (p, noi) => isOwnRow(p, noi) && NOI_KEYS.every(k => rowLevel(p, baseCfg(noi, k)) === 'hidden')

/* Mức của dòng p theo cấu hình nơi cfg: không cắt, dòng của công ty mình, dòng được chỉ định = "price"; còn lại theo thương hiệu */
export function rowLevel(p, cfg) {
  if (!cfg || !p || p.spChung !== true) return 'price'
  if (cfg.own && ownHit(p, k => cfg.own.has(k), cfg.ownTh)) return 'price'
  const k = brandNorm(brandOf(p))
  return has(cfg.levels, k) ? cfg.levels[k] : cfg.default
}

/* Khoá giá bị ẩn ở mức view (materials giaChiaSe qua khoaChu / mucCot): object, raw */
const GIA_TOP = ['giaBanLe', 'ckDaiLy', 'donGiaVon', 'donGiaBan']
const GIA_RAW = ['gia_ban_le', 'ck_dai_ly_pct', 'gia_dai_ly', 'gia_ban_bo_nguon']
const has = (o, k) => Object.prototype.hasOwnProperty.call(o, k)
const rong = v => (v == null ? v : typeof v === 'number' ? 0 : typeof v === 'boolean' ? false : '')

/* Bản sao của o đã ẩn các khoá keys (giữ "_an" đang có, thêm khoá mới); null = không có gì phải ẩn thêm */
function anKhoa(o, keys, always) {
  const an = Array.isArray(o._an) ? o._an.slice() : []
  const moi = keys.filter(k => k in o && an.indexOf(k) < 0)   // 'in': ô trống của raw nằm ở prototype (state/bootCache.js rawBlank_)
  if (!moi.length) return null
  const c = Object.assign(Object.create(Object.getPrototypeOf(o)), o)
  moi.forEach(k => { c[k] = rong(o[k]); an.push(k) })
  delete c._an
  if (an.length || always) c._an = an
  return c
}

const anGiaNho = new WeakMap()
const goc = new WeakMap()   // bản sao đã ẩn giá -> dòng máy chủ gửi
/* Bản sao đã ẩn giá của sản phẩm p (nhớ theo p); p đã ẩn đủ thì trả chính p */
export function hidePrice(p) {
  if (!p || typeof p !== 'object') return p
  const nho = anGiaNho.get(p)
  if (nho) return nho
  const top = anKhoa(p, GIA_TOP, true)
  const raw = p.raw && typeof p.raw === 'object' ? anKhoa(p.raw, GIA_RAW, false) : null
  let out = p
  if (top || raw) {
    out = top || { ...p }
    if (raw) out.raw = raw
    if (!top) { const an = Array.isArray(p._an) ? p._an.slice() : []; delete out._an; out._an = an }
  }
  anGiaNho.set(p, out)
  if (out !== p) goc.set(out, p)
  return out
}

/* Dòng máy chủ gửi của bản sao đã ẩn giá theo nơi (không phải bản sao thì trả chính nó): thêm vào dự án dùng dòng này, không thì
   dòng bóc tách nhận giá 0 dù nơi khác được thấy giá */
export const srcRow = p => (p && goc.get(p)) || p

/* Một dòng theo nơi: null = bỏ (hidden), dòng không thuộc kho chung giữ nguyên */
export function cutRow(p, cfg) {
  const lv = rowLevel(p, cfg)
  if (lv === 'hidden') return null
  return lv === 'view' ? hidePrice(p) : p
}

/* Dòng chỉ để xem (hộp chi tiết mở từ chỗ khác): mức dưới price thì ẩn giá, không bỏ dòng */
export function viewRow(p, cfg) {
  return rowLevel(p, cfg) === 'price' ? p : hidePrice(p)
}

const cutNho = new WeakMap()   // rows -> WeakMap(cfg -> kết quả)
/* Danh sách đã cắt theo nơi; không đổi gì thì trả chính rows. Nhớ theo (rows, cfg) */
export function cutRows(rows, cfg) {
  const ds = Array.isArray(rows) ? rows : []
  if (!cfg || !ds.length) return ds
  let m = cutNho.get(ds)
  if (!m) { m = new WeakMap(); cutNho.set(ds, m) }
  const nho = m.get(cfg)
  if (nho) return nho
  let doi = false
  const out = []
  ds.forEach(p => {
    const c = cutRow(p, cfg)
    if (c !== p) doi = true
    if (c) out.push(c)
  })
  const kq = doi ? out : ds
  m.set(cfg, kq)
  return kq
}
