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

/* Khu vực của một hồ sơ [{k, ten}]: ô Khu vực hoạt động (tách dấu phẩy); trống thì đoạn cuối Địa điểm các dự án. Không trùng, giữ thứ tự gặp */
export function kvOf_(o) {
  const own = s_(o.hs && o.hs.khuVuc).split(',')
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
