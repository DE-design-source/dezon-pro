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

/* Chia chip khu vực thành 2 hàng {r1, r2, more}: hàng trên 11 chip (sau "Tất cả khu vực"), hàng dưới 7 chip + nút mở rộng (more = số chip đang ẩn).
   Không quá 18 chip hoặc đang mở rộng thì hiện hết. Thu gọn mà chip đang chọn bị ẩn thì đưa nó vào ô cuối hàng dưới */
export const KV_R1 = 11, KV_R2 = 7
export function kvRows_(chips, sel, mo) {
  if (mo || chips.length <= KV_R1 + KV_R2) return { r1: chips.slice(0, KV_R1), r2: chips.slice(KV_R1), more: 0 }
  const vis = chips.slice(0, KV_R1 + KV_R2)
  const c = sel && chips.find(x => x.k === sel)
  if (c && !vis.includes(c)) vis[vis.length - 1] = c
  return { r1: vis.slice(0, KV_R1), r2: vis.slice(KV_R1), more: chips.length - vis.length }
}
