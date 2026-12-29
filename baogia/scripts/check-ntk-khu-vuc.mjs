// Kiểm khuVuc.js (danh sách Đơn vị thiết kế): chuẩn hoá tên khu vực, khu vực của một hồ sơ, chip đếm theo khu vực.
// Chạy: node baogia/scripts/check-ntk-khu-vuc.mjs
import { kvChips_, kvNorm_, kvOf_ } from '../src/dezon/pages/QS/components/designer/khuVuc.js'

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

if (loi) { console.log('\n' + loi + ' chỗ sai'); process.exit(1) }
console.log('\nĐạt hết')
