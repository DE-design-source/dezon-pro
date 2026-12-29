// Kiểm readPrice / mergeForm (quote/quoteModel.js): đọc đơn giá nhà cung cấp gõ, ghép khi hai người cùng sửa;
// và sheetModel.js (tab Bảng báo giá): lọc dòng, dán đơn giá từ Excel, dữ liệu xuất Excel.
// Chạy: node baogia/scripts/check-supplier-quote.mjs
import { bodyOf, formOf, isDirty, mergeForm, readPrice, totals } from '../src/quote/quoteModel.js'
import { SEND_COLS, cellOf, exportBody, exportName, fillDown, findCols, pasteLines, sheetCols, visibleIds } from '../src/quote/sheetModel.js'

let loi = 0
const eq = (ten, got, want) => {
  const g = JSON.stringify(got), w = JSON.stringify(want)
  if (g === w) console.log('OK   ' + ten)
  else { loi++; console.log('SAI  ' + ten + '\n     được ' + g + '\n     cần  ' + w) }
}

for (const [raw, want] of [['', null], ['0', 0], ['1250000', 1250000], ['1.250.000', 1250000], ['1,250,000', 1250000], ['150,000', 150000], ['150.000 đ', 150000],
  ['1,250,000.00', 1250000], ['1,250.00', 1250], ['1,250,000.60', 1250001], ['1.250.000,00', 1250000], ['1.250,5', 1251], ['1250000.00', 1250000],
  ['1.250,', 1250], ['1,250,000.', 1250000],
  ['1250,000.00', 'loi'], ['1.250,000.00', 'loi'], ['1,250.000,5', 'loi'], ['-5', 'loi'], ['abc', 'loi']]) {
  const p = readPrice(raw)
  eq('đơn giá "' + raw + '"', p.err ? 'loi' : p.v, want)
}

const item = (id, unitPrice, note = '') => ({ id, productName: 'SP' + id, quantity: 1, unitPrice, note })
const quote = (version, items, more) => ({ version, items, vatPct: null, deliveryNote: '', validUntil: null, note: '', ...more })
const old = quote(1, [item(1, null), item(2, null), item(3, 500)])
const mine = formOf(old)
mine.prices[2] = '2000'; mine.note = 'của A'
const now = quote(2, [item(1, 1000, 'của B'), item(2, null), item(3, 500)], { vatPct: 8 })
const m = mergeForm(old, mine, now), body = bodyOf(now, m.form, false)
eq('không đè giá người khác vừa lưu', body.items, [{ id: 1, unitPrice: 1000, note: 'của B' }, { id: 2, unitPrice: 2000, note: '' }, { id: 3, unitPrice: 500, note: '' }])
eq('VAT theo bản mới, ghi chú giữ của mình', [body.vatPct, body.note, body.version, m.clash, isDirty(now, m.form)], [8, 'của A', 2, [], true])
const both = mergeForm(old, mine, quote(2, [item(1, null), item(2, 3000), item(3, 500)], { note: 'của A' }))
eq('cùng sửa một ô: giữ của mình và nêu tên ô', [both.form.prices[2], both.clash], ['2000', ['Đơn giá SP2']])
const gone = formOf(old)
gone.prices[3] = ''
eq('xoá giá cũng là sửa', mergeForm(old, gone, now).form.prices[3], '')
eq('chưa sửa gì: theo hẳn bản mới', isDirty(now, mergeForm(old, formOf(old), now).form), false)

/* Tab Bảng báo giá: cột bên gửi chọn */
const CHON = ['image', 'productCode', 'brand', 'productType', 'description', 'dimensions', 'floor', 'room', 'drawingCode', 'unit']
const nhan = cs => cs.map(c => c.label), GIA = ['Số lượng', 'Đơn giá (đ)', 'Thành tiền (đ)', 'Ghi chú']
const MAC_DINH = ['STT', 'Ảnh', 'Mã SP', 'Sản phẩm', 'Thương hiệu', 'Thông tin chính', 'Thông số thiết kế', 'ĐVT', ...GIA]
const DU = ['STT', 'Ảnh', 'Mã SP', 'Sản phẩm', 'Thương hiệu', 'Loại sản phẩm', 'Thông tin chính', 'Thông số thiết kế', 'Tầng', 'Phòng', 'Mã số bản vẽ', 'ĐVT', ...GIA]
eq('cột: khai đủ, đúng thứ tự', nhan(SEND_COLS), DU)
eq('cột: khoá tuỳ chọn', SEND_COLS.filter(c => c.on !== undefined).map(c => c.key), CHON)
for (const [ten, columns, want] of [['thiếu khoá', undefined, MAC_DINH], ['null', null, MAC_DINH], ['bỏ hết', [], ['STT', 'Sản phẩm', ...GIA]], ['đủ 10', CHON, DU],
  ['gửi lộn thứ tự', ['unit', 'floor'], ['STT', 'Sản phẩm', 'Tầng', 'ĐVT', ...GIA]], ['khoá lạ bỏ qua', ['gia', 'brand'], ['STT', 'Sản phẩm', 'Thương hiệu', ...GIA]]]) {
  eq('cột: ' + ten, nhan(sheetCols({ columns })), want)
}
/* Cột thông số của danh mục sản phẩm */
const TS = [{ key: 'sp.kieu_lap_dat', label: 'Kiểu lắp đặt' }, { key: 'sp.ip', label: 'Chỉ số IP' }]
for (const [ten, d, want] of [['null', { columns: [], specColumns: null }, ['STT', 'Sản phẩm', ...GIA]], ['rỗng', { specColumns: [] }, MAC_DINH],
  ['ngay sau Thông số thiết kế', { columns: ['dimensions', 'floor'], specColumns: TS }, ['STT', 'Sản phẩm', 'Thông số thiết kế', 'Kiểu lắp đặt', 'Chỉ số IP', 'Tầng', ...GIA]],
  ['không có Thông số thiết kế vẫn đúng chỗ', { columns: ['description', 'unit'], specColumns: TS }, ['STT', 'Sản phẩm', 'Thông tin chính', 'Kiểu lắp đặt', 'Chỉ số IP', 'ĐVT', ...GIA]]]) {
  eq('cột thông số: ' + ten, nhan(sheetCols(d)), want)
}
const d40 = { specColumns: Array.from({ length: 34 }, (_, i) => ({ key: 'sp.c' + i, label: 'x'.repeat(i + 1) })) }
eq('cột thông số: bề rộng trong khoảng, nhãn dài không kéo bảng', sheetCols(d40).filter(c => c.spec).every(c => c.px >= 110 && c.px <= 200 && c.w >= 14 && c.w <= 30), true)
eq('cột thông số: dòng thiếu specs hoặc thiếu khoá', [cellOf({}, sheetCols({ specColumns: TS })[7]), cellOf({ specs: {} }, sheetCols({ specColumns: TS })[7])], [undefined, undefined])

const sp = (id, productCode, productName, brand, unitPrice) => ({ ...item(id, unitPrice), productCode, productName, brand })
const bang = quote(1, [sp(1, 'BC-01', 'Bồn cầu', 'TOTO', 1000), sp(2, 'SEN-2', 'Sen tắm Đứng', 'Inax', null), sp(3, '', 'Lavabo', 'TOTO', 0)])
const fb = formOf(bang), tim = (columns, items) => findCols(sheetCols({ columns }), items)
for (const [ten, filter, q, want] of [['tất cả', '', '', [1, 2, 3]], ['chưa có giá', 'missing', '', [2]], ['đã có giá, 0 đồng là có giá', 'priced', '', [1, 3]],
  ['tìm bỏ dấu', '', ' tam  DUNG ', [2]], ['tìm theo mã', '', 'bc-01', [1]], ['tìm thương hiệu + lọc', 'priced', 'toto lava', [3]], ['không thấy', '', 'gạch', []]]) {
  eq('lọc: ' + ten, visibleIds(bang.items, fb, filter, q, tim(undefined, bang.items)), want)
}
eq('lọc: giá sai kiểu là chưa có giá', visibleIds(bang.items, { ...fb, prices: { 1: 'abc', 2: '5', 3: '' } }, 'missing', '', []), [1, 3])
const phong = [{ ...sp(1, 'BC-01', 'Bồn cầu', 'TOTO', null), room: 'WC Tầng 2', floor: '', drawingCode: 'A-101' }, { ...sp(2, '', 'Sen', '', null), room: '', floor: '', drawingCode: '' }]
const goiY = columns => tim(columns, phong).map(c => c.find)
eq('tìm: gợi ý chỉ nêu cột đang có và có dữ liệu', [goiY([]), goiY(undefined), goiY(CHON)], [['tên'], ['mã', 'tên', 'thương hiệu'], ['mã', 'tên', 'thương hiệu', 'phòng', 'mã bản vẽ']])
eq('tìm: theo phòng, mã bản vẽ', visibleIds(phong, formOf({ items: phong }), '', 'wc tang a-101', tim(CHON, phong)), [1])
eq('tìm: cột không hiện thì không tìm', visibleIds(phong, formOf({ items: phong }), '', 'wc', tim([], phong)), [])

const coTs = [{ ...sp(1, '', 'Bồn', '', null), specs: { 'sp.kieu_lap_dat': 'Đặt sàn', 'sp.ip': '' } }, sp(2, '', 'Sen', '', null)]
const timTs = findCols(sheetCols({ columns: [], specColumns: TS }), coTs)
eq('tìm: cột thông số, chỉ cột có dữ liệu', [timTs.map(c => c.key), visibleIds(coTs, formOf({ items: coTs }), '', 'dat san', timTs)], [['productName', 'sp.kieu_lap_dat'], [1]])

for (const [ten, text, want] of [['một giá trị', '1.000', null], ['một ô Excel có xuống dòng cuối', '1.000\r\n', null], ['rỗng', '', null], ['toàn dòng trống', '\r\n\r\n', null],
  ['nhiều dòng, dòng trống cuối', '1.000\r\n2.000\r\n\r\n', ['1.000', '2.000']], ['ô trống đầu và giữa', '\r\n1\r\n\r\n3\r\n', ['', '1', '', '3']],
  ['lấy cột đầu', '1.000\tA\r\n\tB\r\n3.000\tC\r\n', ['1.000', '', '3.000']], ['một dòng nhiều cột', '1.000\tghi chú', ['1.000']],
  ['ô bên cạnh có xuống dòng', '1\t"a\n""b"""\r\n2\tc\r\n', ['1', '2']], ['dấu " lẻ không nuốt dòng', '"5\r\n6', ['"5', '6']], ['xuống dòng kiểu \\n, có khoảng trắng', ' 1,000 \n2', ['1,000', '2']]]) {
  eq('dán: ' + ten, pasteLines(text), want)
}
eq('điền xuống theo dòng đang hiện, bỏ ô trống', fillDown([1, 3, 5, 7], 3, ['1,250,000', '', 'abc']), { prices: { 3: '1.250.000', 7: 'abc' }, filled: 2, extra: 0, bad: 1 })
eq('điền dư dòng, ô trống không tính là dư', fillDown([1, 3], 3, ['5', '6', '', '7']), { prices: { 3: '5' }, filled: 1, extra: 2, bad: 0 })
eq('dòng bắt đầu không còn hiện', fillDown([1], 9, ['5']), { prices: {}, filled: 0, extra: 1, bad: 0 })

const xuat = quote(1, [{ ...sp(1, '=1+1', '@SUM(A1)', '-x', 1500), quantity: 2.5 }, sp(2, 'B', 'Gạch', '', null), sp(3, 'C', 'Sơn', '', 0)], { projectName: 'Nhà A', vatPct: 8 })
const fx = formOf(xuat), than = b => b.rows.map(r => r.cells)
fx.prices[1] = '2.000'; fx.notes[1] = '+ghi chú'
const cot = b => b.cols.map(c => c.label)
const bx = exportBody(xuat, fx, totals(xuat, fx)), cx = than(bx)
eq('xuất: giá đang nhập, chữ giữ nguyên văn', cx[0], [1, '=1+1', '@SUM(A1)', '-x', '', '', '', 2.5, 2000, 5000, '+ghi chú'])
eq('xuất: chưa có giá để trống, 0 đồng ghi 0', [cx[1].slice(8, 10), cx[2].slice(8, 10)], [['', ''], [0, 0]])
eq('xuất: cộng, VAT, tổng ở cột Thành tiền', cx.slice(3).map(c => [c[2], c[9]]), [['Cộng tiền hàng', 5000], ['VAT 8%', 400], ['Tổng cộng', 5400]])
eq('xuất: mọi dòng đủ số ô như số cột', cx.every(c => c.length === bx.cols.length), true)
for (const [ten, columns, want] of [['thiếu khoá', undefined, MAC_DINH], ['bỏ hết cột tuỳ chọn', [], ['STT', 'Sản phẩm', ...GIA]], ['đủ 10 cột', CHON, DU]]) {
  const b = exportBody({ ...xuat, columns }, fx, totals(xuat, fx)), rows = than(b), at = cot(b).indexOf('Thành tiền (đ)')
  eq('xuất ' + ten + ': cột (không có Ảnh)', cot(b), want.filter(t => t !== 'Ảnh'))
  eq('xuất ' + ten + ': mọi dòng đủ ô, đủ rộng cột', [rows.every(c => c.length === b.cols.length), b.cols.every(c => c.w > 0)], [true, true])
  eq('xuất ' + ten + ': tổng nằm đúng cột Thành tiền, nhãn ở cột Sản phẩm', rows.slice(3).map(c => [c[cot(b).indexOf('Sản phẩm')], c[at], c.filter(v => v !== '').length]),
    [['Cộng tiền hàng', 5000, 2], ['VAT 8%', 400, 2], ['Tổng cộng', 5400, 2]])
}
const mau = { ...sp(1, 'M', 'Bồn', 'T', 10), productType: 'L', description: 'TT', dimensions: 'KT', floor: 'T1', room: 'P1', drawingCode: 'BV', unit: 'cái', quantity: 2, note: 'g' }
const qm = quote(1, [mau], { columns: CHON }), fm = formOf(qm)
eq('xuất đủ 10 cột: đúng ô', than(exportBody(qm, fm, totals(qm, fm)))[0], [1, 'M', 'Bồn', 'T', 'L', 'TT', 'KT', 'T1', 'P1', 'BV', 'cái', 2, 10, 20, 'g'])
const qs = { ...qm, columns: ['dimensions', 'unit'], specColumns: TS, items: [{ ...mau, specs: { 'sp.kieu_lap_dat': '=1+1' } }] }, bs = exportBody(qs, fm, totals(qs, fm))
eq('xuất cột thông số: nhãn, ô thiếu để trống, chữ nguyên văn', [cot(bs), than(bs)[0]],
  [['STT', 'Sản phẩm', 'Thông số thiết kế', 'Kiểu lắp đặt', 'Chỉ số IP', 'ĐVT', ...GIA], [1, 'Bồn', 'KT', '=1+1', '', 'cái', 2, 10, 20, 'g']])
eq('xuất cột thông số: dòng cộng đúng cột', [than(bs)[1][1], than(bs)[1][8], than(bs)[1].length], ['Cộng tiền hàng', 20, 10])
const trong = exportBody(xuat, { ...fx, prices: {} }, totals(xuat, { ...fx, prices: {} }))
eq('xuất: chưa có giá nào thì tổng để trống', than(trong).slice(3).map(c => c[9]), ['', '', ''])
const saiVat = { ...fx, vat: 'abc' }
eq('xuất: VAT sai kiểu thì VAT và tổng để trống', than(exportBody(xuat, saiVat, totals(xuat, saiVat))).slice(3).map(c => c[9]), [5000, '', ''])
for (const [ten, want] of [['Nhà A/B: "tầng 1" <x>|?*', 'Báo giá - Nhà A B tầng 1 x.xlsx'], ['Lô 5\r\n\tQ.7. ', 'Báo giá - Lô 5 Q.7.xlsx'], ['///', 'Báo giá.xlsx'], [null, 'Báo giá.xlsx'],
  ['a'.repeat(300), 'Báo giá - ' + 'a'.repeat(100) + '.xlsx']]) {
  eq('tên file ' + JSON.stringify(ten).slice(0, 40), exportName({ projectName: ten }), want)
}

if (loi) { console.log('\n' + loi + ' lỗi'); process.exit(1) }
console.log('\nĐạt')
