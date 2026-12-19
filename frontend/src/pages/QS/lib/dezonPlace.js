/* Mức thương hiệu Dezon theo nơi (chia sẻ Dezon, GET /dezon-share/mine): cắt dòng kho chung (spChung) ở Danh sách sản phẩm
   ("sanpham") và khung chọn sản phẩm của Bóc tách ("boc"). Máy chủ gửi dòng theo mức cao hơn giữa hai nơi (ProductLevel); ở đây
   cắt tiếp theo đúng nơi: hidden = bỏ dòng, view = bản sao đã ẩn giá như máy chủ (catSP với giaChiaSe: số -> 0, chuỗi -> "",
   khoá "_an" liệt kê khoá đã ẩn), price = giữ nguyên. Nơi "ncc" (tab Nhà cung cấp): thương hiệu mức hidden không gom dòng kho chung
   vào thẻ nhà cung cấp. Chỉ là cách hiện; máy chủ là nơi quyết định. */
import { brandNorm, lvOk } from './brandScope.js'

const NOI_KEYS = ['sanpham', 'boc', 'ncc']
export const NOI_ALL = Object.freeze({ sanpham: true, boc: true, brand: null })
const HIDE_ALL = Object.freeze({ default: 'hidden', levels: Object.freeze({}) })

/* {default, levels: {"<tên>": mức}} của máy chủ -> {default, levels: {brandNorm: mức}}; lặp tên giữ mục sau cùng */
function placeNorm(x) {
  if (!x || typeof x !== 'object') return null
  const levels = {}
  const l = x.levels && typeof x.levels === 'object' ? x.levels : {}
  Object.keys(l).forEach(k => { if (lvOk(l[k])) levels[brandNorm(k)] = l[k] })
  return { default: lvOk(x.default) ? x.default : 'price', levels }
}

/* Thân GET /dezon-share/mine -> store.dezonNoi {sanpham, boc, brand: {sanpham, boc, ncc} | null}; máy chủ cũ (chưa có brandNoi) -> brand null */
export function dezonNoiOf(r) {
  const n = r && r.spNoi && typeof r.spNoi === 'object' ? r.spNoi : {}
  const b = r && r.brandNoi && typeof r.brandNoi === 'object' ? r.brandNoi : null
  const out = { sanpham: n.sanpham !== false, boc: n.boc !== false, brand: null }
  if (b) {
    const brand = {}
    NOI_KEYS.forEach(p => { const v = placeNorm(b[p]); if (v) brand[p] = v })
    if (Object.keys(brand).length) out.brand = brand
  }
  return out
}

/* Hai giá trị dezonNoi giống nhau (để store giữ nguyên đối tượng, useMemo không tính lại) */
export const dezonNoiSame = (a, b) => JSON.stringify(a || NOI_ALL) === JSON.stringify(b || NOI_ALL)

/* Cấu hình của 1 nơi để cắt; null = không cắt gì (chưa nạp, lỗi, mọi thương hiệu có giá). Nơi bị tắt hẳn = mọi thương hiệu Ẩn */
export function placeCfg(noi, place) {
  if (!noi) return null
  if (noi[place] === false) return HIDE_ALL
  const c = noi.brand && noi.brand[place]
  if (!c) return null
  if (c.default === 'price' && Object.keys(c.levels).every(k => c.levels[k] === 'price')) return null
  return c
}

/* Mức của thương hiệu brand theo cấu hình nơi cfg; null = "price" */
export function levelAt(cfg, brand) {
  if (!cfg) return 'price'
  const k = brandNorm(brand)
  return Object.prototype.hasOwnProperty.call(cfg.levels, k) ? cfg.levels[k] : cfg.default
}

const brandOf = p => {
  const v = p.thuongHieu != null && p.thuongHieu !== '' ? p.thuongHieu : (p.raw && p.raw.thuong_hieu)
  return v == null ? '' : v
}

/* Khoá giá bị ẩn ở mức view (materials giaChiaSe qua khoaChu / mucCot): object, raw */
const GIA_TOP = ['giaBanLe', 'ckDaiLy', 'donGiaVon', 'donGiaBan']
const GIA_RAW = ['gia_ban_le', 'ck_dai_ly_pct', 'gia_dai_ly', 'gia_ban_bo_nguon']
const has = (o, k) => Object.prototype.hasOwnProperty.call(o, k)
const rong = v => (v == null ? v : typeof v === 'number' ? 0 : typeof v === 'boolean' ? false : '')

/* Bản sao của o đã ẩn các khoá keys (giữ "_an" đang có, thêm khoá mới); null = không có gì phải ẩn thêm */
function anKhoa(o, keys, always) {
  const an = Array.isArray(o._an) ? o._an.slice() : []
  const moi = keys.filter(k => has(o, k) && an.indexOf(k) < 0)
  if (!moi.length) return null
  const c = { ...o }
  moi.forEach(k => { c[k] = rong(o[k]); an.push(k) })
  delete c._an
  if (an.length || always) c._an = an
  return c
}

const anGiaNho = new WeakMap()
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
  return out
}

/* Một dòng theo nơi: null = bỏ (hidden), dòng không thuộc kho chung giữ nguyên */
export function cutRow(p, cfg) {
  if (!cfg || !p || p.spChung !== true) return p
  const lv = levelAt(cfg, brandOf(p))
  if (lv === 'hidden') return null
  return lv === 'view' ? hidePrice(p) : p
}

/* Dòng chỉ để xem (hộp chi tiết mở từ chỗ khác): mức dưới price thì ẩn giá, không bỏ dòng */
export function viewRow(p, cfg) {
  if (!cfg || !p || p.spChung !== true) return p
  return levelAt(cfg, brandOf(p)) === 'price' ? p : hidePrice(p)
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
