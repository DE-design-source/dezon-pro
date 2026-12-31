// Kiểm khuVuc.js (danh sách Đơn vị thiết kế): chuẩn hoá tên khu vực, khu vực của một hồ sơ, chip đếm theo khu vực.
// Chạy: node baogia/scripts/check-ntk-khu-vuc.mjs
import { ganKvCty_, kvChips_, kvHang_, kvNorm_, kvOf_ } from '../src/dezon/pages/QS/components/designer/khuVuc.js'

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

// một hàng: chip rộng 90 + khe 10, "Tất cả" 90, nút mở rộng 90
const cs = n => Array.from({ length: n }, (_, i) => ({ k: 'k' + i, ten: 'K' + i, n: 100 - i }))
const d = (rong, doi = {}) => ({ rong, gap: 10, dau: 90, them: 90, o: { ...Object.fromEntries(cs(30).map(c => [c.k, 90])), ...doi } })
const hang = (n, sel, x) => { const r = kvHang_(cs(n), sel, x); return [r.vis.map(c => c.k.slice(1)).join(' '), r.more] }
eq('hàng: vừa khít thì hiện hết, không nút mở rộng', hang(5, '', d(590)), ['0 1 2 3 4', 0])
eq('hàng: thiếu 1px thì chừa chỗ cho nút mở rộng', hang(5, '', d(589)), ['0 1 2', 2])
eq('hàng: đang chọn mà không đủ chỗ thì báo hẹp', kvHang_(cs(5), 'k4', d(250)).hep, true)
eq('hàng: đang chọn mà đủ chỗ thì không hẹp', kvHang_(cs(25), 'k9', d(790)).hep, false)
eq('hàng: 25 chip', hang(25, '', d(790)), ['0 1 2 3 4 5', 19])
eq('hàng: chip đang chọn bị ẩn thì đứng cuối', hang(25, 'k22', d(790)), ['0 1 2 3 4 22', 19])
eq('hàng: chip đang chọn rất rộng thì bỏ bớt chip khác', hang(25, 'k22', d(790, { k22: 250 })), ['0 1 2 22', 21])
eq('hàng: chip đang chọn đã hiện thì giữ nguyên', hang(25, 'k3', d(790)), ['0 1 2 3 4 5', 19])
eq('hàng: màn rất hẹp vẫn còn nút mở rộng', hang(25, '', d(200)), ['', 25])
eq('hàng: chưa đo', hang(25, '', null), ['', 25])

if (loi) { console.log('\n' + loi + ' chỗ sai'); process.exit(1) }
console.log('\nĐạt hết')
