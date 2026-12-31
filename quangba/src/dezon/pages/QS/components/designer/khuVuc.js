/* Khu vực của đơn vị thiết kế (chip lọc ở danh sách Đơn vị thiết kế): chuẩn hoá tên, lấy khu vực của một hồ sơ, đếm theo khu vực */
import { qbNorm_ } from '../../lib/format.js'

const s_ = v => String(v == null ? '' : v).trim()
// khoá gộp: bỏ dấu, chữ thường, bỏ dấu chấm và khoảng trắng ("TP. HCM" = "tphcm", "Đà Nẵng" = "Da Nang")
const kk_ = s => qbNorm_(s).replace(/[.\s]+/g, '')
const dau_ = s => /[^\x00-\x7f]/.test(s)
const ALIAS = { tphcm: 'Hồ Chí Minh', hcm: 'Hồ Chí Minh', saigon: 'Hồ Chí Minh', hochiminh: 'Hồ Chí Minh', hn: 'Hà Nội', hanoi: 'Hà Nội' }

/* Tên khu vực chuẩn: bỏ tiền tố "TP." / "Thành phố" / "Tỉnh", gộp các cách viết của Hồ Chí Minh, Hà Nội; còn lại giữ chữ người dùng gõ */
export function kvNorm_(s) {
  const t = s_(s).normalize('NFC').replace(/\s+/g, ' ').replace(/^(thành phố|tỉnh|tp\.?)\s*/iu, '').trim()
  return ALIAS[kk_(t)] || t
}

/* Khu vực của một hồ sơ [{k, ten}], lấy nguồn đầu tiên có dữ liệu: ô Khu vực hoạt động (tách dấu phẩy), khu vực ở kho Dezon (kvKho),
   khu vực của studio đang làm cùng (kvCty, chỉ KTS), đoạn cuối Địa điểm các dự án. Không trùng, giữ thứ tự gặp */
export function kvOf_(o) {
  const own = (s_(o.hs && o.hs.khuVuc) || s_(o.kvKho) || s_(o.kvCty)).split(',')
  const src = own.some(s_) ? own : o.projs.map(g => s_(g.diaChi).split(',').pop())
  const out = [], seen = {}
  src.forEach(x => {
    const ten = kvNorm_(x), k = kk_(ten)
    if (!k || seen[k]) return
    seen[k] = 1
    out.push({ k, ten })
  })
  return out
}

/* Gắn kvCty cho từng KTS: khu vực đã khai của các studio KTS là thành viên hoặc ghi chung dự án, studio chung nhiều dự án đứng trước.
   studioCua(g) = khoá studio của nhóm dự án g ('' = không ghi) */
export function ganKvCty_(kts, studio, studioCua) {
  const tv = {}
  Object.values(studio).forEach(st => (st.members || []).forEach(m => { (tv[m.key] || (tv[m.key] = [])).push(st.key) }))
  Object.values(kts).forEach(o => {
    const n = {}
    ;(tv[o.key] || []).forEach(k => { n[k] = 1e6 })   // thành viên: trước studio chỉ chung dự án
    o.projs.forEach(g => { const k = studioCua(g); if (k) n[k] = (n[k] || 0) + 1 })
    o.kvCty = Object.keys(n).sort((a, b) => n[b] - n[a])
      .map(k => studio[k] && (s_(studio[k].hs && studio[k].hs.khuVuc) || s_(studio[k].kvKho))).filter(Boolean).join(', ')
  })
}

/* Chip khu vực của tập hồ sơ [{k, ten, n}]: n = số hồ sơ thuộc khu vực; xếp số giảm dần rồi tên; tên ưu tiên cách viết có dấu */
export function kvChips_(pool) {
  const m = {}
  pool.forEach(o => kvOf_(o).forEach(({ k, ten }) => {
    const c = m[k] || (m[k] = { k, ten, n: 0 })
    c.n++
    if (!dau_(c.ten) && dau_(ten)) c.ten = ten
  }))
  return Object.values(m).sort((a, b) => b.n - a.n || a.ten.localeCompare(b.ten, 'vi'))
}

/* Chip khu vực vừa đúng một hàng khi thu gọn: {vis, more} (more = số chip đang ẩn sau nút "+N khu vực").
   d = bề rộng đo được {rong: cả hàng, gap, dau: chip "Tất cả khu vực", them: nút mở rộng, o: {khoá: chip}}; null = chưa đo.
   Chip đang chọn mà bị ẩn thì đứng cuối hàng; màn hẹp không đủ chỗ cho cả chip đó thì hep = true (CSS cắt tên bằng dấu ba chấm) */
export function kvHang_(chips, sel, d) {
  if (!d) return { vis: [], more: chips.length }
  const w = c => d.gap + (d.o[c.k] || 0)
  if (d.dau + chips.reduce((t, c) => t + w(c), 0) <= d.rong + .5) return { vis: chips, more: 0 }
  const lay = cho => { let n = 0; while (n < chips.length && w(chips[n]) <= cho) cho -= w(chips[n++]); return chips.slice(0, n) }
  const cho = d.rong + .5 - d.dau - d.gap - d.them
  const c = sel && chips.find(x => x.k === sel)
  let vis = lay(cho)
  if (c && !vis.includes(c)) vis = lay(cho - w(c)).concat(c)
  return { vis, more: chips.length - vis.length, hep: !!c && w(c) > cho }
}
