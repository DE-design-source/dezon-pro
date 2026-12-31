// Kiểm khuVuc.js (danh sách Đơn vị thiết kế): chuẩn hoá tên khu vực, khu vực của một hồ sơ, chip đếm theo khu vực.
// Chạy: node baogia/scripts/check-ntk-khu-vuc.mjs
import { ganKvCty_, kvChips_, kvNorm_, kvOf_, kvRows_ } from '../src/dezon/pages/QS/components/designer/khuVuc.js'

let loi = 0
const eq = (ten, got, want) => {
  const g = JSON.stringify(got), w = JSON.stringify(want)
  if (g === w) console.log('OK   ' + ten)
  else { loi++; console.log('SAI  ' + ten + '\n     được ' + g + '\n     cần  ' + w) }
}

for (const [raw, want] of [['TP.HCM', 'Hồ Chí Minh'], ['TPHCM', 'Hồ Chí Minh'], ['HCM', 'Hồ Chí Minh'], ['tp. hcm', 'Hồ Chí Minh'], ['Sài Gòn', 'Hồ Chí Minh'],
  ['TP Hồ Chí Minh', 'Hồ Chí Minh'], ['Thành phố Hồ Chí Minh', 'Hồ Chí Minh'], ['Ho Chi Minh', 'Hồ Chí Minh'], ['HN', 'Hà Nội'], ['TP Hà Nội', 'Hà Nội'],
  ['thành phố hà nội', 'Hà Nội'], ['Tỉnh Lâm Đồng', 'Lâm Đồng'], ['TP. Đà Nẵng', 'Đà Nẵng'], ['  Huế  ', 'Huế'], ['Bình  Dương', 'Bình Dương'],
  ['Ho\u0300 Chi\u0301 Minh', 'Hồ Chí Minh'], ['', ''], ['TP.', '']]) {
  eq('chuẩn hoá "' + raw + '"', kvNorm_(raw), want)
}

const p = diaChi => ({ diaChi })
const hs = (khuVuc, projs = []) => ({ hs: { khuVuc }, projs })
const ten = o => kvOf_(o).map(x => x.ten)
eq('ô khu vực tách dấu phẩy', ten(hs('Hồ Chí Minh, Hà Nội')), ['Hồ Chí Minh', 'Hà Nội'])
eq('trùng cách viết chỉ tính một', ten(hs('TP.HCM, Sài Gòn, HN')), ['Hồ Chí Minh', 'Hà Nội'])
eq('ô khu vực có thì không lấy theo dự án', ten(hs('Huế', [p('Q1, TP.HCM')])), ['Huế'])
eq('ô trống: đoạn cuối Địa điểm dự án', ten(hs(' , ', [p('Q9, TP.HCM'), p('Hoàn Kiếm, Hà Nội'), p('Thủ Đức, Hồ Chí Minh'), p('')])), ['Hồ Chí Minh', 'Hà Nội'])
eq('chưa có hồ sơ: theo dự án', ten({ hs: null, projs: [p('Đà Nẵng')] }), ['Đà Nẵng'])
eq('không khu vực nào', kvOf_({ hs: null, projs: [p(''), {}] }), [])

const pool = [hs('TP.HCM'), hs('Hồ Chí Minh, Hà Nội'), hs('Da Nang'), hs('Đà Nẵng'), hs('Huế'), hs('An Giang'), hs('')]
eq('chip: số giảm dần rồi tên, tên có dấu', kvChips_(pool).map(c => c.ten + ' ' + c.n), ['Đà Nẵng 2', 'Hồ Chí Minh 2', 'An Giang 1', 'Hà Nội 1', 'Huế 1'])
eq('chip: tập rỗng', kvChips_([]), [])

// KTS chưa ghi khu vực: lấy theo studio làm cùng
const da = (studio, diaChi = '') => ({ studio, diaChi })
const st = (key, khuVuc, members = [], kvKho = '') => ({ key, hs: { khuVuc }, kvKho, members, projs: [] })
const S = { a: st('a', '', [], 'Hà Nội'), b: st('b', 'TP.HCM'), c: st('c', ''), d: st('d', 'Huế', [{ key: 'k4' }]) }
const K = { k1: { key: 'k1', projs: [da('b'), da('a'), da('a')] }, k2: { key: 'k2', projs: [da('c', 'Quận 1, Đà Nẵng')] }, k3: { key: 'k3', hs: { khuVuc: 'Cần Thơ' }, projs: [da('a')] },
  k4: { key: 'k4', projs: [da('a', 'Phú Quốc'), da('a')] }, k5: { key: 'k5', projs: [da('')] } }
ganKvCty_(K, S, g => g.studio)
eq('KTS: theo studio, studio chung nhiều dự án đứng trước', ten(K.k1), ['Hà Nội', 'Hồ Chí Minh'])
eq('KTS: studio chưa có khu vực thì theo dự án', ten(K.k2), ['Đà Nẵng'])
eq('KTS: hồ sơ đã ghi khu vực thì không lấy của studio', ten(K.k3), ['Cần Thơ'])
eq('KTS: studio là thành viên đứng trước, hơn địa điểm dự án', ten(K.k4), ['Huế', 'Hà Nội'])
eq('KTS: không studio, không địa điểm', ten(K.k5), [])

const cs = n => Array.from({ length: n }, (_, i) => ({ k: 'k' + i, ten: 'K' + i, n: 100 - i }))
const sz = r => [r.r1.length, r.r2.length, r.more]
eq('hàng: 18 chip vừa 2 hàng, không nút mở rộng', sz(kvRows_(cs(18), '', false)), [11, 7, 0])
eq('hàng: 19 chip thì có nút mở rộng (ẩn 1)', sz(kvRows_(cs(19), '', false)), [11, 7, 1])
eq('hàng: 5 chip một hàng', sz(kvRows_(cs(5), '', false)), [5, 0, 0])
eq('hàng: 25 chip thu gọn 11 + 7 + nút (ẩn 7)', sz(kvRows_(cs(25), '', false)), [11, 7, 7])
eq('hàng: 25 chip mở rộng hiện hết', sz(kvRows_(cs(25), '', true)), [11, 14, 0])
eq('hàng: chip đang chọn bị ẩn thì vào ô cuối', kvRows_(cs(25), 'k22', false).r2.map(c => c.k), ['k11', 'k12', 'k13', 'k14', 'k15', 'k16', 'k22'])
eq('hàng: chip đang chọn đã hiện thì giữ nguyên', kvRows_(cs(25), 'k3', false).r2.map(c => c.k), ['k11', 'k12', 'k13', 'k14', 'k15', 'k16', 'k17'])

if (loi) { console.log('\n' + loi + ' chỗ sai'); process.exit(1) }
console.log('\nĐạt hết')
