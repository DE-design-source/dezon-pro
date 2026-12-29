/* Hàm thuần của Chỉ định sản phẩm kho Dezon cho từng tài khoản nhà cung cấp (components/congty/Supplier*.jsx).
   Giới hạn thương hiệu (N65): brands = {"<tên nhà cung cấp>": ["<thương hiệu>"]}; nhà cung cấp không có khoá = mọi thương hiệu
   (kể cả thương hiệu mới về sau), có khoá = chỉ sản phẩm ghi thương hiệu trong danh sách. So tên theo brandNorm như máy chủ (brandKey). */
import { brandNorm } from './brandScope.js'

const keyOf = v => v.slice().sort().join('\n')
const isObj = x => !!x && typeof x === 'object' && !Array.isArray(x)
const num = n => Number(n) || 0

/* Lựa chọn cho SearchSelect: nhãn cũng là chữ để tìm, nên chỉ gồm tên và thương hiệu (không ghi "n sản phẩm") */
export function nccOption(o) {
  const th = (Array.isArray(o.thuongHieu) ? o.thuongHieu : []).map(x => String(x || '').trim()).filter(Boolean)
  return [o.ten, o.ten + (th.length ? ' · thương hiệu ' + th.join(', ') : '')]
}

/* Giới hạn thương hiệu đã lưu của một tài khoản / công ty / kết quả PUT; máy chủ cũ thiếu khoá thì coi là không giới hạn */
export const brandsOf = x => (x && isObj(x.thuongHieuNcc) ? x.thuongHieuNcc : {})

/* Thương hiệu của một nhà cung cấp ở kho Dezon [{ten, soSp}] (GET supplier-options, thuongHieuSp); máy chủ cũ thiếu khoá -> null */
export function brandList(o) {
  if (!o || !Array.isArray(o.thuongHieuSp)) return null
  return o.thuongHieuSp.filter(b => b && String(b.ten || '').trim()).map(b => ({ ten: String(b.ten), soSp: num(b.soSp) }))
}

/* Thương hiệu được chỉ định của nhà cung cấp ncc trong brands; không giới hạn -> null */
export function limitOf(brands, ncc) {
  if (!isObj(brands)) return null
  const k = brandNorm(ncc)
  const key = Object.keys(brands).find(x => brandNorm(x) === k)
  const l = key == null || !Array.isArray(brands[key]) ? [] : brands[key].map(String).filter(x => brandNorm(x))
  return l.length ? l : null
}

/* Chỉ giữ khoá của nhà cung cấp còn trong value (đúng cách viết), bỏ danh sách rỗng; không đổi gì thì trả chính brands */
export function pruneBrands(brands, value) {
  const b = isObj(brands) ? brands : {}
  const ks = Object.keys(b)
  const keep = ks.filter(k => value.indexOf(k) >= 0 && Array.isArray(b[k]) && b[k].length > 0)
  if (keep.length === ks.length && isObj(brands)) return brands
  const out = {}
  keep.forEach(k => { out[k] = b[k] })
  return out
}

/* Giới hạn đã lưu (raw, tên như lúc lưu) -> theo cách viết hiện có ở kho Dezon cho các nhà cung cấp value (tên theo kho, từ
   splitSuppliers). {th, thMat: [{ncc, ten: [thương hiệu không còn sản phẩm], all: lưu lại là bỏ giới hạn}], thThua: [nhà cung cấp]};
   còn đủ mọi thương hiệu hoặc không còn thương hiệu nào thì không giới hạn. thThua = giới hạn đã lưu nay gồm đủ mọi thương hiệu hiện có:
   máy chủ vẫn cắt sản phẩm không ghi thương hiệu và thương hiệu mới, lưu lại sẽ bỏ giới hạn nên phải báo và cho lưu.
   Máy chủ cũ (không có thuongHieuSp) giữ nguyên danh sách đã lưu */
export function fitBrands(list, value, raw) {
  const th = {}, thMat = [], thThua = []
  value.forEach(v => {
    const lim = limitOf(raw, v)
    if (!lim) return
    const bl = brandList(list.find(o => o.ten === v))
    if (!bl) { th[v] = lim.slice(); return }
    const keep = [], lost = []
    lim.forEach(t => { const b = bl.find(x => brandNorm(x.ten) === brandNorm(t)); if (!b) lost.push(t); else if (keep.indexOf(b.ten) < 0) keep.push(b.ten) })
    const du = keep.length > 0 && keep.length >= bl.length
    if (lost.length) thMat.push({ ncc: v, ten: lost, all: !keep.length || du })
    else if (du) thThua.push(v)
    if (keep.length && !du) th[v] = bl.filter(b => keep.indexOf(b.ten) >= 0).map(b => b.ten)
  })
  return { th, thMat, thThua }
}

/* Khoá so sánh của brands: không phụ thuộc thứ tự khoá, thứ tự và cách viết hoa thường của tên */
export function brandsKey(brands) {
  const b = isObj(brands) ? brands : {}
  const m = {}
  Object.keys(b).forEach(k => {
    const l = Array.isArray(b[k]) ? [...new Set(b[k].map(brandNorm).filter(Boolean))].sort() : []
    if (l.length) m[brandNorm(k)] = l
  })
  return JSON.stringify(Object.keys(m).sort().map(k => [k, m[k]]))
}

/* Bật / tắt thương hiệu ten của nhà cung cấp o (một phần tử supplier-options): đủ mọi thương hiệu = bỏ khoá; không cho tắt thương hiệu
   cuối cùng (trả chính brands) */
export function toggleBrand(brands, o, ten) {
  const bl = brandList(o)
  if (!bl || !bl.length) return brands
  const all = bl.map(b => b.ten)
  const cur = (limitOf(brands, o.ten) || all).map(brandNorm)
  const k = brandNorm(ten)
  const next = cur.indexOf(k) >= 0 ? cur.filter(x => x !== k) : cur.concat(k)
  if (!next.length) return brands
  const out = {}
  Object.keys(isObj(brands) ? brands : {}).forEach(x => { if (brandNorm(x) !== brandNorm(o.ten)) out[x] = brands[x] })
  const keep = all.filter(t => next.indexOf(brandNorm(t)) >= 0)
  if (keep.length < all.length) out[o.ten] = keep
  return out
}

/* Số sản phẩm của nhà cung cấp o theo giới hạn trong brands (không giới hạn = mọi sản phẩm của họ) */
export function countOf(o, brands) {
  const lim = limitOf(brands, o && o.ten), bl = brandList(o)
  if (!lim || !bl) return num(o && o.soSp)
  const ks = lim.map(brandNorm)
  return bl.reduce((s, b) => s + (ks.indexOf(brandNorm(b.ten)) >= 0 ? b.soSp : 0), 0)
}

/* Tên nhà cung cấp kèm giới hạn để hiện: "Lyk (Lyk)", không giới hạn thì chỉ tên */
export const withBrands = (names, brands) => names.map(n => { const l = limitOf(brands, n); return l ? n + ' (' + l.join(', ') + ')' : n })

/* Có gì để lưu không: value đang chọn, ok / mat từ splitSuppliers, tat = kho Dezon của công ty đang tắt (lưu lại là bật);
   brands / okBrands = giới hạn đang chọn / đã lưu (theo cách viết ở kho, fitBrands), thMat = thương hiệu đã lưu không còn ở kho, thThua = nhà cung cấp có giới hạn đã lưu nay gồm đủ mọi thương hiệu */
export const assignChanged = ({ value, ok, mat, tat, brands, okBrands, thMat, thThua }) => mat.length > 0 || (!!thMat && thMat.length > 0)
  || (!!thThua && thThua.some(v => value.indexOf(v) >= 0))
  || keyOf(value) !== keyOf(ok) || brandsKey(pruneBrands(brands, value)) !== brandsKey(okBrands) || (tat && value.length > 0)

/* Nhà cung cấp chỉ định của một tài khoản hoặc công ty; máy chủ cũ thiếu khoá thì coi là rỗng */
export const assignedOf = x => (x && Array.isArray(x.nhaCungCap) ? x.nhaCungCap : [])

/* Tên gọi của tài khoản trên giao diện */
export const accName = u => String((u && (u.hoTen || u.username)) || '').trim()

/* Dòng phụ dưới tài khoản: {ten: 'A, B (B1)', them: '+1 · 12 sản phẩm', all: đủ tên}; chưa chỉ định -> null */
export function assignBrief(u, max = 2) {
  const v = withBrands(assignedOf(u), brandsOf(u))
  if (!v.length) return null
  return { ten: v.slice(0, max).join(', '), them: (v.length > max ? '+' + (v.length - max) + ' ' : '') + '· ' + num(u.soChiDinh).toLocaleString('vi-VN') + ' sản phẩm', all: v.join(', ') }
}

/* Vá kết quả PUT chỉ định của tài khoản userId vào dòng công ty id; r.congTy = hợp mọi tài khoản của công ty (thiếu thì giữ số cũ, chờ
   tải lại). Máy chủ bật kho Dezon khi danh sách có tên, bỏ hết thì giữ nguyên cờ */
export const patchAssign = (list, id, userId, r) => list.map(s => {
  if (String(s.id) !== String(id)) return s
  const ct = (r && r.congTy) || null, ten = assignedOf(r)
  return {
    ...s, ...(ct ? { nhaCungCap: assignedOf(ct), soChiDinh: num(ct.soChiDinh), thuongHieuNcc: brandsOf(ct) } : {}),
    dungSpDezon: ct && typeof ct.dungSpDezon === 'boolean' ? ct.dungSpDezon : ten.length > 0 || s.dungSpDezon,
    taiKhoan: (s.taiKhoan || []).map(u => (String(u.id) !== String(userId) ? u : { ...u, nhaCungCap: ten, soChiDinh: num(r && r.soChiDinh), thuongHieuNcc: brandsOf(r) })),
  }
})

/* Kho Dezon vừa bật / tắt ở form công ty: chép cờ từ danh sách công ty vào các dòng */
export function syncStoreFlag(list, companies) {
  const by = new Map(companies.filter(c => typeof c.dungSpDezon === 'boolean').map(c => [String(c.id), c.dungSpDezon]))
  const lech = s => by.has(String(s.id)) && by.get(String(s.id)) !== s.dungSpDezon
  return list.some(lech) ? list.map(s => (lech(s) ? { ...s, dungSpDezon: by.get(String(s.id)) } : s)) : list
}

/* Số sản phẩm có sẵn các tài khoản của công ty đang thấy (hợp, mỗi sản phẩm một lần): tắt kho Dezon thì không thấy gì */
export const storeCount = s => (s.dungSpDezon === false ? 0 : num(s.soChiDinh))

/* Trang Nhà cung cấp gom theo THƯƠNG HIỆU (tên trang = thương hiệu, sản phẩm không ghi thương hiệu thì theo nhà cung cấp), còn chỉ định lưu
   theo nhà cung cấp + giới hạn thương hiệu. Đích của trang ten: mọi nhà cung cấp trong kho Dezon có thương hiệu ten -> [{ncc, th, soSp, all}]
   (th = cách viết ở kho, all = mọi thương hiệu của nhà cung cấp đó); không có thì nhà cung cấp trùng tên (th = null: cả nhà cung cấp). */
export function brandTargets(list, ten) {
  const k = brandNorm(ten)
  if (!k || !Array.isArray(list)) return []
  const out = []
  list.forEach(o => {
    const bl = brandList(o) || []
    const b = bl.find(x => brandNorm(x.ten) === k)
    if (b) out.push({ ncc: o.ten, th: b.ten, soSp: b.soSp, all: bl.map(x => x.ten) })
  })
  if (out.length) return out
  const o = list.find(x => brandNorm(x.ten) === k)
  return o ? [{ ncc: o.ten, th: null, soSp: num(o.soSp), all: (brandList(o) || []).map(x => x.ten) }] : []
}

/* Tài khoản / kết quả PUT x có thấy sản phẩm của đích t không */
export function seesTarget(x, t) {
  if (!assignedOf(x).some(v => brandNorm(v) === brandNorm(t.ncc))) return false
  if (!t.th) return true
  const lim = limitOf(brandsOf(x), t.ncc)
  return !lim || lim.some(v => brandNorm(v) === brandNorm(t.th))
}

/* Danh sách gửi PUT khi bật (on) / tắt thương hiệu của trang cho tài khoản x: chỉ đổi phần của các đích, phần khác giữ đúng phạm vi đang thấy.
   Nhà cung cấp không còn ở kho bị bỏ (máy chủ không nhận tên lạ; tài khoản vốn không thấy gì của họ); giới hạn chỉ giữ thương hiệu còn ở kho,
   giới hạn mà không còn thương hiệu nào thì bỏ luôn nhà cung cấp đó (không nới thành mọi thương hiệu). -> {nhaCungCap, thuongHieuNcc} */
export function setBrandAccess(x, list, targets, on) {
  const by = new Map(list.map(o => [brandNorm(o.ten), o]))
  const raw = brandsOf(x)
  const nhaCungCap = [], thuongHieuNcc = {}
  assignedOf(x).forEach(v => {
    const o = by.get(brandNorm(v))
    if (!o || nhaCungCap.indexOf(o.ten) >= 0) return
    const lim = limitOf(raw, v)
    if (!lim) { nhaCungCap.push(o.ten); return }
    const bl = brandList(o)
    const keep = bl ? bl.filter(b => lim.some(t => brandNorm(t) === brandNorm(b.ten))).map(b => b.ten) : lim.slice()
    if (keep.length) { nhaCungCap.push(o.ten); thuongHieuNcc[o.ten] = keep }
  })
  targets.forEach(t => {
    const i = nhaCungCap.indexOf(t.ncc), lim = thuongHieuNcc[t.ncc]
    if (on) {
      if (i < 0) { nhaCungCap.push(t.ncc); if (t.th) thuongHieuNcc[t.ncc] = [t.th] } else if (t.th && lim && lim.indexOf(t.th) < 0) lim.push(t.th)
      return
    }
    if (i < 0) return
    const rest = !t.th ? [] : (lim || t.all).filter(b => brandNorm(b) !== brandNorm(t.th))
    if (rest.length) thuongHieuNcc[t.ncc] = rest
    else { nhaCungCap.splice(i, 1); delete thuongHieuNcc[t.ncc] }
  })
  return { nhaCungCap, thuongHieuNcc }
}

/* Hậu quả ngoài trang khi bật (on) / tắt thương hiệu của trang cho tài khoản x (để hỏi lại trước khi lưu), [câu]:
   bật làm giới hạn đủ mọi thương hiệu -> máy chủ bỏ giới hạn (thấy cả hàng không ghi thương hiệu, thương hiệu mới về sau);
   tắt khi đang không giới hạn -> mất hàng không ghi thương hiệu, thương hiệu mới về sau; đích không theo thương hiệu -> cả nhà cung cấp */
export function brandAccessNotes(x, targets, on) {
  const out = []
  targets.forEach(t => {
    const has = assignedOf(x).some(v => brandNorm(v) === brandNorm(t.ncc))
    const lim = has ? limitOf(brandsOf(x), t.ncc) : null
    if (!t.th) { out.push((on ? 'Thấy' : 'Không còn thấy') + ' mọi sản phẩm của nhà cung cấp ' + t.ncc + ' (mọi thương hiệu)'); return }
    const khac = t.all.filter(b => brandNorm(b) !== brandNorm(t.th))
    if (on && has && lim && !lim.some(b => brandNorm(b) === brandNorm(t.th)) && t.all.every(b => brandNorm(b) === brandNorm(t.th) || lim.some(l => brandNorm(l) === brandNorm(b)))) {
      out.push(t.ncc + ': đủ mọi thương hiệu nên bỏ giới hạn, thấy thêm sản phẩm không ghi thương hiệu và thương hiệu mới về sau')
    }
    if (!on && has && !lim) {
      out.push(t.ncc + ': ' + (khac.length ? 'chỉ còn thương hiệu ' + khac.join(', ') + ', không còn thấy' : 'bỏ hẳn nhà cung cấp này, không còn thấy') + ' sản phẩm không ghi thương hiệu và thương hiệu mới về sau')
    }
  })
  return out
}
