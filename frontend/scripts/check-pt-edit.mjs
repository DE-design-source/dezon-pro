// Kiểm ptEdit / ptDgTuMk_ / ptGiaCsdl_ (lib/phantho.js): sửa giá 1 dòng Phần thô ở Bóc tách và ở danh sách công tác (CSDL).
// Chạy: node frontend/scripts/check-pt-edit.mjs
import { ptEdit, ptDgTuMk_, ptGiaCsdl_, ptAnCount_ } from '../src/pages/QS/lib/phantho.js'

const K = ['giaNCC', 'ckNT', 'dgnt', 'mkPct', 'dg', 'ckKH']
let loi = 0
const eq = (ten, got, want) => {
  const g = JSON.stringify(got), w = JSON.stringify(want)
  if (g === w) console.log('OK   ' + ten)
  else { loi++; console.log('SAI  ' + ten + '\n     được ' + g + '\n     cần  ' + w) }
}
const rong = v => (v == null ? '' : v)

// Bóc tách: sửa tại chỗ 1 dòng, trả các khoá giá sau khi sửa
function boc(it0, f, val) {
  const it = { ...it0 }
  ptEdit([{ mode: 'item', items: [it] }], 0, 0, f, val)
  const o = {}
  K.forEach(k => { if (it[k] !== undefined) o[k] = it[k] })
  return o
}
// Danh sách công tác: như ctEditPatch_ (products/pt/ptActions.js) khi đủ quyền - chỉ gửi khoá đổi + khoá vừa gõ
function thuVien(c, f, raw) {
  const it = {}
  K.forEach(k => { it[k] = rong(c[k]) })
  const truoc = { ...it }
  ptEdit([{ mode: 'item', items: [it] }], 0, 0, f, raw)
  const patch = {}
  K.forEach(k => { if (k === f || String(rong(it[k])) !== String(truoc[k])) patch[k] = it[k] })
  return { patch, loi: ptGiaCsdl_(patch, f) }
}

// 4. MROUND như Excel
eq('MROUND 100000 x 1.255 = 126000', ptDgTuMk_(100000, 25.5), 126000)
eq('MROUND 80000 x 1.25 = 100000', ptDgTuMk_(80000, 25), 100000)
eq('MROUND 123456 x 1.1 = 136000', ptDgTuMk_(123456, 10), 136000)
eq('MROUND Giá đại lý 0 = 0', ptDgTuMk_(0, 20), 0)

// 1. Có Đơn giá, chưa có Giá đại lý, %LN rỗng
const coDg = { giaNCC: '', ckNT: '', dgnt: '', mkPct: '', dg: 100000, ckKH: '' }
eq('Gõ Giá đại lý 80000 (dg 100000): giữ Đơn giá, %LN 25',
  thuVien(coDg, 'dgnt', '80000'), { patch: { dgnt: 80000, mkPct: 25 }, loi: '' })
eq('Gõ Giá cost 100000 (dg 150000): giữ Đơn giá, %LN 50',
  thuVien({ ...coDg, dg: 150000 }, 'giaNCC', '100000'), { patch: { giaNCC: 100000, dgnt: 100000, mkPct: 50 }, loi: '' })
eq('Gõ %LN 20 khi Giá đại lý 0: không đụng Đơn giá',
  thuVien(coDg, 'mkPct', '20'), { patch: { mkPct: 20 }, loi: '' })
eq('Gõ Đơn giá 110000 khi Giá đại lý 0: không đặt %LN',
  thuVien(coDg, 'dg', '110000'), { patch: { dg: 110000 }, loi: '' })
eq('Gõ Đơn giá khi Giá đại lý 0, %LN cũ 20: %LN về rỗng',
  thuVien({ ...coDg, mkPct: 20 }, 'dg', '110000'), { patch: { mkPct: '', dg: 110000 }, loi: '' })
eq('Đã có %LN 20, Giá đại lý 0, gõ Giá cost 100000: Đơn giá theo %LN',
  thuVien({ ...coDg, mkPct: 20 }, 'giaNCC', '100000'), { patch: { giaNCC: 100000, dgnt: 100000, dg: 120000 }, loi: '' })
eq('Bóc tách: gõ Giá đại lý 80000 (dg 100000): giữ Đơn giá, %LN 25',
  boc(coDg, 'dgnt', '80000'), { giaNCC: '', ckNT: '', dgnt: 80000, mkPct: 25, dg: 100000, ckKH: '' })
eq('Bóc tách: Giá đại lý cao hơn Đơn giá cũ: %LN âm hiện ra',
  boc(coDg, 'dgnt', '125000'), { giaNCC: '', ckNT: '', dgnt: 125000, mkPct: -20, dg: 100000, ckKH: '' })
eq('Dòng trống, gõ Giá cost: Đơn giá giữ 0, %LN rỗng',
  boc({ giaNCC: '', ckNT: '', dgnt: '', mkPct: '', dg: '', ckKH: '' }, 'giaNCC', '50000'),
  { giaNCC: 50000, ckNT: '', dgnt: 50000, mkPct: '', dg: '', ckKH: '' })

// Bình thường (Giá đại lý > 0): giữ %LN, tính lại Đơn giá; gõ Đơn giá tính lại %LN
const thuong = { giaNCC: 100000, ckNT: 10, dgnt: 90000, mkPct: 20, dg: 108000, ckKH: '' }
eq('Bóc tách: gõ Giá cost 200000: giữ %LN 20, Đơn giá 216000',
  boc(thuong, 'giaNCC', '200000'), { giaNCC: 200000, ckNT: 10, dgnt: 180000, mkPct: 20, dg: 216000, ckKH: '' })
eq('Bóc tách: gõ CK nhà thầu 20: Giá đại lý 80000, Đơn giá 96000',
  boc(thuong, 'ckNT', '20'), { giaNCC: 100000, ckNT: 20, dgnt: 80000, mkPct: 20, dg: 96000, ckKH: '' })
eq('Bóc tách: gõ Giá đại lý 95000: CK 5, Đơn giá 114000',
  boc(thuong, 'dgnt', '95000'), { giaNCC: 100000, ckNT: 5, dgnt: 95000, mkPct: 20, dg: 114000, ckKH: '' })
eq('Bóc tách: gõ %LN 25.5 (Giá đại lý 100000): Đơn giá 126000',
  boc({ ...thuong, ckNT: 0, dgnt: 100000 }, 'mkPct', '25,5'), { giaNCC: 100000, ckNT: 0, dgnt: 100000, mkPct: 25.5, dg: 126000, ckKH: '' })
eq('Bóc tách: gõ Đơn giá 117000: %LN 30',
  boc(thuong, 'dg', '117000'), { giaNCC: 100000, ckNT: 10, dgnt: 90000, mkPct: 30, dg: 117000, ckKH: '' })
eq('Bóc tách: %LN rỗng nhưng có Giá đại lý: suy từ Đơn giá rồi giữ',
  boc({ ...thuong, mkPct: '' }, 'giaNCC', '200000'), { giaNCC: 200000, ckNT: 10, dgnt: 180000, mkPct: 20, dg: 216000, ckKH: '' })
eq('Thư viện: gõ Giá cost 200000: gửi Giá đại lý + Đơn giá',
  thuVien(thuong, 'giaNCC', '200000'), { patch: { giaNCC: 200000, dgnt: 180000, dg: 216000 }, loi: '' })

// 2. Thư viện: %LN âm gửi rỗng; CK nhà thầu ngoài 0..100 không gửi
eq('Thư viện: gõ Đơn giá 99000 (Giá đại lý 100000): %LN gửi rỗng',
  thuVien({ giaNCC: '', ckNT: '', dgnt: 100000, mkPct: 10, dg: 110000, ckKH: '' }, 'dg', '99000'),
  { patch: { mkPct: '', dg: 99000 }, loi: '' })
eq('Bóc tách: gõ Đơn giá 99000 (Giá đại lý 100000): %LN -1 hiện ra',
  boc({ giaNCC: '', ckNT: '', dgnt: 100000, mkPct: 10, dg: 110000, ckKH: '' }, 'dg', '99000'),
  { giaNCC: '', ckNT: '', dgnt: 100000, mkPct: -1, dg: 99000, ckKH: '' })
eq('Thư viện: Giá đại lý lớn hơn Giá cost: báo lỗi, không gửi',
  thuVien(thuong, 'dgnt', '120000').loi, 'Giá đại lý lớn hơn Giá cost nhà thầu: CK nhà thầu không thể âm')
eq('Thư viện: gõ CK nhà thầu 120: báo lỗi',
  thuVien(thuong, 'ckNT', '120').loi, 'CK nhà thầu không thể lớn hơn 100%')
eq('Thư viện: gõ CK nhà thầu 100: gửi được',
  thuVien(thuong, 'ckNT', '100').loi, '')

eq('Đếm công tác bị ẩn giá: chỉ tính dòng có tham gia tiền',
  ptAnCount_([
    { mode: 'item', items: [{ _an: ['dg'] }, { _an: ['dgnt'] }, { _an: ['moTa'] }, {}] },
    { mode: 'area', _an: ['up'], items: [{ _an: ['dg'] }] },
    { mode: 'none', items: [{ _an: ['dg'] }] },
  ]), 3)

if (loi) { console.log('\n' + loi + ' kịch bản SAI'); process.exit(1) }
console.log('\nOK: mọi kịch bản đạt')
