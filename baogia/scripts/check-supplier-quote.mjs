// Kiểm phần tính của tab Bảng báo giá (nhà cung cấp): đọc đơn giá / số lượng (quote/quoteModel.js), biểu mẫu có dòng thêm, dòng không báo giá,
// ghép khi hai người cùng sửa, body gửi đi (quote/takeoff/quoteForm.js), cột và dữ liệu xuất Excel (quote/sheetModel.js), ghép vùng dán (gridModel.js).
// Chạy: node baogia/scripts/check-supplier-quote.mjs
import { priceText, qtyText, readPrice, readQty } from '../src/quote/quoteModel.js'
import { SEND_COLS, allCols, cellOf, colOn, exportName, exportSheet, sheetCols, toggleCol } from '../src/quote/sheetModel.js'
import { MAX_ADDED, addGroup, addLine, bodyOf, copyRows, editRows, formOf, groupsOf, isDirty, mergeForm, moveGroup, moveRow, orderRows, removeRows, restoreRows, rowOrder, rowsOf, savedKeys, sheetOf, totals } from '../src/quote/takeoff/quoteForm.js'
import { productToLine, typeCodes } from '../src/quote/takeoff/CatalogModel.js'
import { inNode, nodeList, nodeNamed, nodeOfType, rowIn } from '../src/quote/takeoff/nodeModel.js'
import { cleanValue, errCols, parseTable, pinPlan } from '../src/quote/takeoff/gridModel.js'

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

for (const [raw, want] of [['1', 1], ['1250', 1250], ['1.250', 1250], ['12,5', 12.5], ['12.5', 12.5], ['0.125', 0.125], ['0,5', 0.5], ['1.250,5', 1250.5], ['1,250.5', 1250.5], ['1,250', 1.25],
  ['1,234,567', 1234567], ['2,500', 2.5], [' 3 ', 3], ['1,2340', 1.234], ['', 'loi'], ['0', 'loi'], ['0,0', 'loi'], ['-2', 'loi'], ['1,2345', 'loi'], ['1.2.3', 'loi'], ['abc', 'loi'], ['9999999999', 'loi']]) {
  const p = readQty(raw)
  eq('số lượng "' + raw + '"', p.err ? 'loi' : p.v, want)
}
eq('số lượng: ghi ra đọc lại đúng số', [1.234, 1234, 1234.5, 0.001, 37].map(v => readQty(qtyText(v)).v), [1.234, 1234, 1234.5, 0.001, 37])

/* Dữ liệu mẫu */
const item = (id, unitPrice, note = '', more) => ({ id, added: false, excluded: false, productName: 'SP' + id, quantity: 1, sentQuantity: 1, unitPrice, note, ...more })
const add = (id, unitPrice, more) => item(id, unitPrice, '', { added: true, sentQuantity: null, ...more })
const quote = (version, items, more) => ({ version, items, vatPct: null, deliveryNote: '', validUntil: null, note: '', ...more })
const set = (f, id, field, value) => editRows(f, [{ key: String(id), field, value }])
const rowBy = (f, id) => rowsOf(f).find(r => r.key === String(id))
const line = (productName, more) => ({ productCode: '', productName, unitPrice: 1000, ...more })
const short = b => b.items.map(x => [x.id, x.unitPrice, x.note, x.quantity])

/* Hai người cùng sửa */
const old = quote(1, [item(1, null), item(2, null), item(3, 500)])
const mine = { ...set(formOf(old), 2, 'price', '2000'), note: 'của A' }
const now = quote(2, [item(1, 1000, 'của B'), item(2, null), item(3, 500)], { vatPct: 8 })
const m = mergeForm(old, mine, now), body = bodyOf(now, m.form, false)
eq('không đè giá người khác vừa lưu', short(body), [[1, 1000, 'của B', null], [2, 2000, '', null], [3, 500, '', null]])
eq('VAT theo bản mới, ghi chú giữ của mình', [body.vatPct, body.note, body.version, m.clash, isDirty(now, m.form)], [8, 'của A', 2, [], true])
const both = mergeForm(old, mine, quote(2, [item(1, null), item(2, 3000), item(3, 500)], { note: 'của A' }))
eq('cùng sửa một ô: giữ của mình và nêu tên ô', [rowBy(both.form, 2).price, both.clash], [2000, ['Đơn giá SP2']])
eq('xoá giá cũng là sửa', rowBy(mergeForm(old, set(formOf(old), 3, 'price', ''), now).form, 3).price, null)
eq('chưa sửa gì: theo hẳn bản mới', isDirty(now, mergeForm(old, formOf(old), now).form), false)
const doiSl = mergeForm(old, set(formOf(old), 1, 'qty', '5'), quote(2, [item(1, 900, '', { quantity: 1 }), item(2, null, '', { quantity: 7 }), item(3, 500, '', { excluded: true })]))
eq('ghép: giữ số lượng mình sửa, nhận số lượng / không báo giá của người khác', [rowsOf(doiSl.form).map(r => [r.quantity, r.price, r.excluded]), doiSl.clash], [[[5, 900, false], [7, null, false], [1, 500, true]], []])
const coThem = quote(1, [item(1, null), add(8, 100), add(9, 200)])
const sua8 = set(formOf(coThem), 8, 'productName', 'Tên mới'), bo9 = removeRows(formOf(coThem), ['9'])
eq('ghép: dòng mình sửa mà người khác xoá thì thành dòng mới', (r => [r.form.rows.map(x => [x.id, x.productName]), r.clash])(mergeForm(coThem, sua8, quote(2, [item(1, null)]))), [[[1, 'SP1'], [null, 'Tên mới']], ['Dòng người khác đã xoá Tên mới']])
eq('ghép: dòng không đụng tới mà người khác xoá thì bỏ', mergeForm(coThem, formOf(coThem), quote(2, [item(1, null)])).form.rows.length, 1)
eq('ghép: mình xoá thì vẫn xoá, người khác vừa sửa thì nêu tên', (r => [r.form.rows.map(x => x.id), r.clash, bodyOf(quote(2, [item(1, null), add(8, 100), add(9, 250)]), r.form, false).removedItems])(
  mergeForm(coThem, bo9, quote(2, [item(1, null), add(8, 100), add(9, 250)]))), [[1, 8], ['Dòng đã xoá SP9'], [9]])
const them = addLine(formOf(old), line('Đèn'), null).form
eq('ghép: dòng mới của mình và của người khác đều còn', mergeForm(old, them, quote(2, [...old.items, add(7, 5)])).form.rows.map(r => r.productName), ['SP1', 'SP2', 'SP3', 'SP7', 'Đèn'])
eq('ghép: lần lưu trước đã ghi dòng mới thì không thêm lần nữa', mergeForm(old, them, quote(2, [...old.items, add(7, 1000, { productName: 'Đèn' })])).form.rows.map(r => r.id), [1, 2, 3, 7])

/* Dòng thêm, số lượng, không báo giá */
const tang = quote(1, [item(1, 10, '', { floor: 'Tầng 1' }), item(2, null, '', { floor: 'Tầng 2', quantity: 4, sentQuantity: 4 })])
let f = formOf(tang)
eq('chưa sửa gì', isDirty(tang, f), false)
f = set(f, 2, 'qty', '6,5')
eq('đổi số lượng: gửi số mới, còn số gốc', [bodyOf(tang, f, false).items[1].quantity, rowBy(f, 2).sentQuantity, isDirty(tang, f)], [6.5, 4, true])
eq('xoá trắng số lượng = về số bên gửi', [rowBy(set(f, 2, 'qty', ' '), 2).quantity, isDirty(tang, set(f, 2, 'qty', ''))], [4, false])
eq('số lượng sai thì báo ở dòng và đếm', [rowBy(set(f, 2, 'qty', '0'), 2).qtyErr, totals(rowsOf(set(f, 2, 'qty', '0')), '').badQty], ['Số lượng phải lớn hơn 0', 1])
eq('không sửa được nội dung dòng của bên gửi', set(f, 1, 'productName', 'x') === f, true)
const sl0 = quote(1, [item(1, 10, '', { quantity: 0, sentQuantity: 0 })])
eq('bên gửi để số lượng 0: không báo lỗi, không gửi số', [rowsOf(formOf(sl0))[0].qtyErr, bodyOf(sl0, formOf(sl0), true).items[0].quantity, totals(rowsOf(formOf(sl0)), '').bad], ['', null, 0])
eq('máy chủ chưa có sentQuantity: lấy quantity', rowsOf(formOf(quote(1, [{ id: 1, quantity: 3, unitPrice: 2, note: '' }])))[0].sentQuantity, 3)

const a1 = addLine(f, line('Đèn', { productCode: 'D1', brand: 'B', quantity: 2 }), 'tang 2', true)
eq('thêm vào nhóm đang chọn', [rowsOf(a1.form).map(r => [r.stt, r.productName, r.floor]), a1.merged], [[['1.1', 'SP1', 'Tầng 1'], ['2.1', 'SP2', 'Tầng 2'], ['2.2', 'Đèn', 'Tầng 2']], false])
const a2 = addLine(a1.form, line('Đèn', { productCode: 'D1', brand: 'B' }), 'tang 2', true)
eq('cùng sản phẩm cùng nhóm: cộng số lượng', [a2.merged, a2.key === a1.key, rowsOf(a2.form).length, rowsOf(a2.form)[2].quantity], [true, true, 3, 3])
eq('khác nhóm hoặc khác biến thể: dòng riêng', [addLine(a1.form, line('Đèn', { productCode: 'D1', brand: 'B' }), 'tang 1', true).merged, addLine(a1.form, line('Đèn', { productCode: 'D1', dimensions: '10W' }), 'tang 2', true).merged], [false, false])
eq('không cộng vào dòng của bên gửi', addLine(f, line('SP2'), 'tang 2', true).merged, false)
const guiThem = bodyOf(tang, a1.form, true)
eq('body: dòng mới ở addedItems, đủ khoá', [guiThem.items.length, guiThem.addedItems, guiThem.removedItems], [2, [{ productCode: 'D1', productName: 'Đèn', brand: 'B', description: '', dimensions: '', image: '', unit: '', productType: '',
  floor: 'Tầng 2', room: '', drawingCode: '', quantity: 2, unitPrice: 1000, note: '' }], []])
eq('dòng mới chưa có tên thì tính là sai', totals(rowsOf(addLine(f, line(''), 'tang 1').form), '').noName, 1)
let day = formOf(quote(1, Array.from({ length: MAX_ADDED }, (_, i) => add(i + 1, 1))))
eq('đủ 500 dòng thêm thì thôi', [addLine(day, line('x'), null).key, addLine(day, line('x'), null).form === day], ['', true])
const cu = formOf(coThem), moi = addLine(cu, line('Đèn'), null)
eq('giữ định dạng dòng vừa lưu: key tạm -> mã mới', savedKeys(coThem, moi.form, quote(2, [...coThem.items, add(12, 1000)])), { [moi.key]: '12' })
eq('body: sửa dòng added đã có mã gửi đủ nội dung', (x => [x.productName, x.quantity, 'excluded' in x])(bodyOf(coThem, sua8, false).items[1]), ['Tên mới', 1, false])

const boDong = removeRows(formOf(coThem), ['1', '8'])
eq('bỏ dòng: của bên gửi thành không báo giá, dòng thêm xoá thật', [boDong.rows.map(r => [r.id, r.excluded]), bodyOf(coThem, boDong, false).removedItems], [[[1, true], [9, false]], [8]])
eq('dòng không báo giá: không sửa được, không tính tiền, không đếm', (t => [set(boDong, 1, 'price', '5') === boDong, t.itemCount, t.priced, t.subtotal, t.excluded])(totals(rowsOf(boDong), '')), [true, 1, 1, 200, 1])
eq('khôi phục', restoreRows(boDong, ['1']).rows[0].excluded, false)
eq('bỏ dòng đã bỏ: không đổi gì', removeRows(boDong, ['1']) === boDong, true)

/* Nhóm */
const ten = gs => gs.map(g => [g.key, g.name, g.rows.length])
eq('nhóm theo tầng, chưa ghi ở cuối', ten(groupsOf(formOf(quote(1, [item(1, null), item(2, null, '', { floor: 'Tầng 1' }), item(3, null, '', { floor: ' tầng  1' })])).rows)), [['tang 1', 'Tầng 1', 2], ['', 'Chưa ghi tầng', 1]])
eq('không có tầng: theo loại', ten(groupsOf(formOf(quote(1, [item(1, null, '', { productType: 'Sơn' })])).rows)), [['son', 'Sơn', 1]])
eq('không có gì: một nhóm', ten(groupsOf(formOf(old).rows)), [['*', 'Sản phẩm', 3]])
eq('thêm 1 sản phẩm có loại không làm cả bảng đổi cách nhóm', ten(groupsOf(addLine(formOf(old), line('x', { productType: 'Đèn' }), '*').form.rows)), [['*', 'Sản phẩm', 4]])
const g1 = addGroup(formOf(tang), ' Sân  thượng ')
eq('thêm nhóm trống: hiện nhưng chưa phải thay đổi cần lưu', [ten(sheetOf(g1.form).groups).at(-1), g1.key, isDirty(tang, g1.form)], [['san thuong', 'Sân thượng', 0], 'san thuong', false])
eq('thêm nhóm đã có: chọn nhóm đó', (r => [r.key, r.form === g1.form])(addGroup(g1.form, 'TẦNG 1')), ['tang 1', true])
const loai = quote(1, [item(1, null, '', { productType: 'Sơn' }), item(2, null, '', { productType: 'Keo' })])
const g2 = addGroup(formOf(loai), 'TẦNG 1'), g3 = addLine(g2.form, line('Đèn', { productType: 'Đèn' }), g2.key)
eq('đang chia theo loại mà thêm tầng: tên tầng vào ô Tầng, loại giữ nguyên', (x => [x.floor, x.productType])(bodyOf(loai, g3.form, false).addedItems[0]), ['TẦNG 1', 'Đèn'])
eq('... và bảng chuyển sang chia theo tầng', ten(sheetOf(g3.form).groups), [['tang 1', 'TẦNG 1', 1], ['', 'Chưa ghi tầng', 2]])
eq('chia theo loại: sản phẩm đã có loại không bị đổi loại theo nhóm đang chọn', addLine(formOf(loai), line('Đèn', { productType: 'Đèn' }), 'son').form.rows.at(-1).productType, 'Đèn')

/* Chèn, nhân bản, kéo đổi thứ tự */
const tt = f => rowsOf(f).map(r => r.stt + ' ' + r.productName)
const ba = quote(1, [item(1, 10, '', { floor: 'T1' }), item(2, 20, '', { floor: 'T1' }), item(3, 30, '', { floor: 'T2' }), add(9, 90, { floor: 'T2' })])
const chen = addLine(formOf(ba), line('Mới'), 't2', false, '1')
eq('chèn dưới dòng 1.1, cùng tầng với nó', tt(chen.form), ['1.1 SP1', '1.2 Mới', '1.3 SP2', '2.1 SP3', '2.2 SP9'])
const ban = copyRows(formOf(ba), ['1', '3'])
eq('nhân bản: ngay dưới dòng gốc, là dòng thêm, đủ giá', [ban.n, tt(ban.form), bodyOf(ba, ban.form, false).addedItems.map(x => [x.productName, x.floor, x.unitPrice, x.quantity])],
  [2, ['1.1 SP1', '1.2 SP1', '1.3 SP2', '2.1 SP3', '2.2 SP3', '2.3 SP9'], [['SP1', 'T1', 10, 1], ['SP3', 'T2', 30, 1]]])
eq('nhân bản quá 500 dòng thêm: không thêm dòng nào', [copyRows(day, ['1']).n, copyRows(day, ['1']).form === day], [0, true])
const doi = moveRow(formOf(ba), '2', { key: '1', before: true })
eq('kéo đổi thứ tự: đổi số thứ tự, không phải thay đổi cần lưu', [tt(doi.form).slice(0, 2), doi.err, isDirty(ba, doi.form)], [['1.1 SP2', '1.2 SP1'], '', false])
eq('kéo dòng bên gửi sang tầng khác: không cho', (r => [r.err !== '', tt(r.form)])(moveRow(formOf(ba), '1', { key: '3' })), [true, tt(formOf(ba))])
eq('kéo dòng thêm sang tầng khác: đổi tầng', (r => [tt(r.form), rowBy(r.form, 9).floor])(moveRow(formOf(ba), '9', { group: 't1' })), [['1.1 SP1', '1.2 SP2', '1.3 SP9', '2.1 SP3'], 'T1'])
eq('kéo cả tầng: xuống thì đứng sau, lên thì đứng trước', ['t1', 't2'].map((k, i) => ten(groupsOf(moveGroup(formOf(ba), k, ['t2', 't1'][i]).form.rows)).map(g => g[1])), [['T2', 'T1'], ['T2', 'T1']])
eq('kéo tầng trống: không cho', (g => [moveGroup(g.form, g.key, 't1').err !== '', moveGroup(g.form, g.key, 't1').form === g.form])(addGroup(formOf(ba), 'T9')), [true, true])
eq('hạng mục: tên cũ, hoa thường, tự thêm', ['Sơn nước test', ' thiết bị  ĐÈN ', 'Cây xanh', ''].map(t => nodeOfType(t)), ['3.2.2', '3.2.6.1', 'Cây xanh', ''])
eq('hạng mục cha gồm mục con, không nhầm mã cùng đầu', [inNode('3.2.6.1', '3.2.6'), inNode('3.2.6', '3.2.6.1'), inNode('3.2.61', '3.2.6'), rowIn({ productType: 'Cây Xanh' }, 'cây xanh'), rowIn({ productType: '' }, '3')], [true, false, false, true, false])
eq('danh sách hạng mục: cả cây, đếm cả mục con, kèm hạng mục tự thêm', (l => [l.length, l.find(n => n.code === '3').count, l.find(n => n.code === '3.2.2').count, l.slice(-2).map(n => [n.name, n.count])])(
  nodeList([{ productType: 'Sơn nước' }, { productType: 'Thiết bị đèn' }, { productType: 'Cây xanh' }, { productType: 'cây xanh' }], 'Hồ bơi')), [nodeList([], '').length + 2, 2, 1, [['Cây xanh', 2], ['Hồ bơi', 0]]])
const KHO = [{ hangMuc: 'Đèn âm trần', muc: 'Thiết bị đèn' }, { hangMuc: 'Khác', muc: 'Sơn nước' }, { hangMuc: 'Khác', muc: 'Ốp lát' }]
eq('loại chi tiết của danh mục về đúng hạng mục, loại chung nhiều hạng mục thì để nguyên', ['đèn Âm trần', 'Khác'].map(t => nodeOfType(t, typeCodes(KHO))), ['3.2.6.1', 'Khác'])
eq('dòng chưa ghi loại: có mục riêng', (l => [l.at(-1).name, l.at(-1).count, rowIn({ productType: '' }, l.at(-1).code)])(nodeList([{ productType: '' }], '')), ['Chưa ghi hạng mục', 1, true])
eq('gõ lại tên đã có, khác hoa thường', [nodeNamed('cây xanh', [{ productType: 'Cây Xanh' }]), nodeNamed('sơn NƯỚC', [])], ['Cây Xanh', '3.2.2'])
eq('cùng sản phẩm khác hạng mục: dòng riêng', addLine(addLine(f, line('Đèn', { productType: 'Thiết bị đèn' }), 'tang 2').form, line('Đèn', { productType: 'Cây xanh' }), 'tang 2', true).merged, false)
eq('sản phẩm danh mục vào đúng hạng mục như dòng bên gửi', [productToLine({ ten: 'a', muc: 'Sơn nước', hangMuc: 'Bả matit' }).productType, productToLine({ ten: 'a', hangMuc: 'Lạ' }).productType], ['Sơn nước', 'Lạ'])
eq('kéo về chỗ cũ: không đổi gì', (f => moveRow(f, '2', { key: '1', before: false }).form === f)(formOf(ba)), true)
eq('nhớ thứ tự: mặc định thì rỗng, đã kéo thì xếp lại đúng', [rowOrder(ba, formOf(ba)), tt(orderRows(formOf(ba), rowOrder(ba, doi.form)))], [[], tt(doi.form)])
eq('nhớ thứ tự: dòng lạ đứng sau dòng liền trước, mã đã mất bỏ qua', orderRows(formOf(ba), ['x', '2', '1']).rows.map(r => r.id), [2, 3, 9, 1])

/* Chữ quá dài: giữ nguyên và báo, không tự cắt */
const dai = set(set(formOf(ba), 1, 'note', 'x'.repeat(900)), 9, 'productCode', 'y'.repeat(300))
eq('quá dài: còn đủ chữ, báo ở ô, chặn lưu', [rowBy(dai, 1).note.length, errCols(rowBy(dai, 1)), errCols(rowBy(dai, 9)), totals(rowsOf(dai), '').tooLong], [900, ['note'], ['productCode'], 2])
eq('đúng giới hạn thì không báo', rowBy(set(formOf(ba), 1, 'note', 'x'.repeat(500)), 1).long, null)
const RONG = { stt: 86, room: 140, productCode: 122, productName: 300 }, ghim = (keys, avail, on = true) => pinPlan(keys.map(key => ({ key })), RONG, avail, on)
eq('cột ghim như Bóc tách: tới Tên khi đủ chỗ, không thì STT + cột kế, khung hẹp chỉ STT', [ghim(['stt', 'productCode', 'productName'], 1400), ghim(['stt', 'room', 'productCode', 'productName'], 1400), ghim(['stt', 'productName'], 450), ghim(['stt'], 0), ghim(['stt'], 900, false)], [[0, 86, 208], [0, 86], [0], [], []])
eq('dòng không đổi giữ nguyên object để bảng khỏi vẽ lại', rowsOf(set(f, 1, 'price', '99'))[1] === rowsOf(f)[1], true)

/* Tổng tiền: làm tròn từng dòng rồi cộng như máy chủ (jsval.Round) */
const le = quote(1, [item(1, 333, '', { quantity: 1.5, sentQuantity: 1.5 }), item(2, 1001, '', { quantity: 0.5, sentQuantity: 0.5 }), item(3, 0)])
eq('tổng: 499,5 -> 500; 500,5 -> 501; 0 đồng là có giá', (t => [t.subtotal, t.total, t.vatVnd, t.priced])(totals(rowsOf(formOf(le)), '8')), [1001, 1081, 80, 3])
eq('tổng: VAT sai', totals(rowsOf(formOf(le)), 'abc').vatErr !== '', true)

/* Tab Bảng báo giá: cột bên gửi chọn */
const CHON = ['image', 'productCode', 'brand', 'productType', 'description', 'dimensions', 'floor', 'room', 'drawingCode', 'unit']
const nhan = cs => cs.map(c => c.label), GIA = ['Số lượng', 'Đơn giá', 'Thành tiền', 'Ghi chú']
const MAC_DINH = ['STT', 'Mã sản phẩm', 'Tên sản phẩm', 'Thương hiệu', 'Thông tin chính', 'Thông số thiết kế', 'Hình ảnh', 'Đơn vị tính', ...GIA]
const DU = ['STT', 'Tầng', 'Phòng', 'Mã số bản vẽ', 'Loại sản phẩm', 'Mã sản phẩm', 'Tên sản phẩm', 'Thương hiệu', 'Thông tin chính', 'Thông số thiết kế', 'Hình ảnh', 'Đơn vị tính', ...GIA]
eq('cột: khai đủ, đúng thứ tự', nhan(SEND_COLS), DU)
eq('cột: khoá tuỳ chọn', SEND_COLS.filter(c => c.on !== undefined).map(c => c.key).sort(), [...CHON].sort())
for (const [ten, columns, want] of [['thiếu khoá', undefined, MAC_DINH], ['null', null, MAC_DINH], ['bỏ hết', [], ['STT', 'Tên sản phẩm', ...GIA]], ['đủ 10', CHON, DU],
  ['gửi lộn thứ tự', ['unit', 'floor'], ['STT', 'Tầng', 'Tên sản phẩm', 'Đơn vị tính', ...GIA]], ['khoá lạ bỏ qua', ['gia', 'brand'], ['STT', 'Tên sản phẩm', 'Thương hiệu', ...GIA]]]) {
  eq('cột: ' + ten, nhan(sheetCols({ columns })), want)
}
/* Cột thông số của danh mục sản phẩm */
const TS = [{ key: 'sp.kieu_lap_dat', label: 'Kiểu lắp đặt' }, { key: 'sp.ip', label: 'Chỉ số IP' }]
for (const [ten, d, want] of [['null', { columns: [], specColumns: null }, ['STT', 'Tên sản phẩm', ...GIA]], ['rỗng', { specColumns: [] }, MAC_DINH],
  ['ngay sau Thông số thiết kế', { columns: ['dimensions', 'floor'], specColumns: TS }, ['STT', 'Tầng', 'Tên sản phẩm', 'Thông số thiết kế', 'Kiểu lắp đặt', 'Chỉ số IP', ...GIA]],
  ['không có Thông số thiết kế vẫn đúng chỗ', { columns: ['description', 'unit'], specColumns: TS }, ['STT', 'Tên sản phẩm', 'Thông tin chính', 'Kiểu lắp đặt', 'Chỉ số IP', 'Đơn vị tính', ...GIA]]]) {
  eq('cột thông số: ' + ten, nhan(sheetCols(d)), want)
}
const d40 = { specColumns: Array.from({ length: 34 }, (_, i) => ({ key: 'sp.c' + i, label: 'x'.repeat(i + 1) })) }
eq('cột thông số: bề rộng trong khoảng, nhãn dài không kéo bảng', sheetCols(d40).filter(c => c.spec).every(c => c.px >= 110 && c.px <= 200 && c.w >= 14 && c.w <= 30), true)
eq('cột thông số: dòng thiếu specs hoặc thiếu khoá', [cellOf({}, sheetCols({ specColumns: TS })[6]), cellOf({ specs: {} }, sheetCols({ specColumns: TS })[6])], [undefined, undefined])

const V = { hide: [], show: [] }, ac = allCols({ columns: ['brand'] }), cotOf = k => ac.find(c => c.key === k)
eq('cột: đủ mọi cột, đánh dấu cột bên gửi gửi', [ac.length, ac.filter(c => c.sent).map(c => c.label), ac.filter(c => c.locked).length], [SEND_COLS.length, ['STT', 'Tên sản phẩm', 'Thương hiệu', ...GIA], 5])
eq('cột: mặc định hiện đúng cột của yêu cầu', ac.filter(c => colOn(c, V)).map(c => c.label), ['STT', 'Tên sản phẩm', 'Thương hiệu', ...GIA])
const v1 = toggleCol(cotOf('room'), toggleCol(cotOf('brand'), V))
eq('cột: ẩn cột của yêu cầu, bật thêm cột không gửi', [v1.hide, v1.show, colOn(cotOf('brand'), v1), colOn(cotOf('room'), v1)], [['brand'], ['room'], false, true])
eq('cột: bấm lại thì về như cũ', (v => [v.hide, v.show])(toggleCol(cotOf('room'), toggleCol(cotOf('brand'), v1))), [[], []])

/* Dán từ Excel */
eq('dán: ô có xuống dòng bên trong, dòng trống cuối', parseTable('1\t"a\n""b"""\r\n2\tc\r\n'), [['1', 'a\n"b"'], ['2', 'c']])
eq('dán: dấu " lẻ không nuốt dòng', parseTable('"5\r\n6'), [['"5'], ['6']])
eq('dán đơn giá: rõ thì viết lại, không rõ thì giữ chữ', [cleanValue('price', ' 1,250,000 '), cleanValue('price', '1.5')], [priceText(1250000), '1.5'])

/* Xuất Excel */
const than = b => b.rows.filter(r => r.cells).map(r => r.cells), cot = b => b.cols.map(c => c.label)
const xuatOf = (d, form, cols = sheetCols(d)) => exportSheet(d, sheetOf(form).groups, totals(rowsOf(form), form.vat), cols)
const xuat = quote(1, [item(1, 1500, '', { productCode: '=1+1', productName: '@SUM(A1)', brand: '-x', quantity: 2.5, sentQuantity: 2.5 }), item(2, null, '', { productName: 'Gạch' }), item(3, 0, '', { productName: 'Sơn' })], { projectName: 'Nhà A', vatPct: 8 })
const fx = editRows(formOf(xuat), [{ key: '1', field: 'price', value: '2.000' }, { key: '1', field: 'note', value: '+ghi chú' }])
const bx = xuatOf(xuat, fx), cx = than(bx)
eq('xuất: cột như bảng, không có Hình ảnh', cot(bx), MAC_DINH.filter(t => t !== 'Hình ảnh'))
eq('xuất: giá đang nhập, chữ giữ nguyên văn', cx[0], ['1.1', '=1+1', '@SUM(A1)', '-x', '', '', '', 2.5, 2000, 5000, '+ghi chú'])
eq('xuất: chưa có giá để trống, 0 đồng ghi 0', [cx[1].slice(8, 10), cx[2].slice(8, 10)], [['', ''], [0, 0]])
eq('xuất: cộng, VAT, tổng ở cột Thành tiền', cx.slice(3).map(c => [c[2], c[9]]), [['Cộng tiền hàng', 5000], ['VAT 8%', 400], ['Tổng cộng', 5400]])
eq('xuất: mọi dòng đủ số ô như số cột', cx.every(c => c.length === bx.cols.length), true)
for (const [ten, columns, want] of [['bỏ hết cột tuỳ chọn', [], ['STT', 'Tên sản phẩm', ...GIA]], ['đủ 10 cột', CHON, DU]]) {
  const b = xuatOf({ ...xuat, columns }, fx), rows = than(b), at = cot(b).indexOf('Thành tiền')
  eq('xuất ' + ten + ': cột', cot(b), want.filter(t => t !== 'Hình ảnh'))
  eq('xuất ' + ten + ': tổng đúng cột Thành tiền, nhãn ở cột Tên sản phẩm', rows.slice(3).map(c => [c[cot(b).indexOf('Tên sản phẩm')], c[at], c.filter(v => v !== '').length]),
    [['Cộng tiền hàng', 5000, 2], ['VAT 8%', 400, 2], ['Tổng cộng', 5400, 2]])
}
const mau = item(1, 10, 'g', { productCode: 'M', productName: 'Bồn', brand: 'T', productType: 'L', description: 'TT', dimensions: 'KT', floor: 'T1', room: 'P1', drawingCode: 'BV', unit: 'cái', quantity: 2, sentQuantity: 2 })
const qm = quote(1, [mau], { columns: CHON })
eq('xuất đủ 10 cột: đúng ô, có dòng tên nhóm', [xuatOf(qm, formOf(qm)).rows[0], than(xuatOf(qm, formOf(qm)))[0]], [{ group: 'I. T1' }, ['1.1', 'T1', 'P1', 'BV', 'L', 'M', 'Bồn', 'T', 'TT', 'KT', 'cái', 2, 10, 20, 'g']])
const qs = { ...qm, columns: ['dimensions', 'unit'], specColumns: TS, items: [{ ...mau, floor: '', productType: '', specs: { 'sp.kieu_lap_dat': '=1+1' } }] }, bs = xuatOf(qs, formOf(qs))
eq('xuất cột thông số: nhãn, ô thiếu để trống, chữ nguyên văn', [cot(bs), than(bs)[0]], [['STT', 'Tên sản phẩm', 'Thông số thiết kế', 'Kiểu lắp đặt', 'Chỉ số IP', 'Đơn vị tính', ...GIA], ['1.1', 'Bồn', 'KT', '=1+1', '', 'cái', 2, 10, 20, 'g']])
const bt = xuatOf(tang, removeRows(a1.form, ['1'])), ct = than(bt)
eq('xuất: dòng thêm, số lượng đang dùng, không báo giá, cột Tình trạng', [cot(bt).at(-1), ct.slice(0, 3).map(c => [c[2], c[7], c[8], c[9], c.at(-1)])],
  ['Tình trạng', [['SP1', 1, '', '', 'Không báo giá'], ['SP2', 6.5, '', '', 'Đổi số lượng, yêu cầu 4'], ['Đèn', 2, 1000, 2000, 'Dòng thêm']]])
eq('xuất: chưa có giá nào thì tổng để trống', than(xuatOf(old, set(formOf(old), 3, 'price', ''))).slice(3).map(c => c[9]), ['', '', ''])
eq('xuất: VAT sai kiểu thì VAT và tổng để trống', than(xuatOf(xuat, { ...fx, vat: 'abc' })).slice(3).map(c => c[9]), [5000, '', ''])
for (const [ten, want] of [['Nhà A/B: "tầng 1" <x>|?*', 'Báo giá - Nhà A B tầng 1 x.xlsx'], ['Lô 5\r\n\tQ.7. ', 'Báo giá - Lô 5 Q.7.xlsx'], ['///', 'Báo giá.xlsx'], [null, 'Báo giá.xlsx'],
  ['a'.repeat(300), 'Báo giá - ' + 'a'.repeat(100) + '.xlsx']]) {
  eq('tên file ' + JSON.stringify(ten).slice(0, 40), exportName({ projectName: ten }), want)
}

if (loi) { console.log('\n' + loi + ' lỗi'); process.exit(1) }
console.log('\nĐạt')
